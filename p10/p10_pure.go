package p10

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p4"
	"unsafe"
)

func Fn380(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, h, f, i, j, g, c, l, b, k, n int32
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 160 <= uint32(h-f) {
		goto a
	}
	i = 176
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = d - 1
	c = Fn4873(m, g)
	a = m.M
	d = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 176
	b = c + 16
e:
	base.MemoryCopy(m, b, l0, int32(156))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n & -129
	m.StepsLeft = d
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 160
	b = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = d
	return 0
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c8, f, c9, g9, ha, c, hb, d, h, e, w, hc, bs, hd, da, he int32
	var hf, db, dc, hg, I, hh, bt, hi, hj, x, hk, hl, hm, dd, hn, de int32
	var ho, df, dg, ax, hp, hq, J, aa, bu, hr, hs, ht, dh, hu, di, hv int32
	var dj, dk, ay, hw, hx, K, dl, hy, hz, dm, dn, hA, bv, az, hB, hC int32
	var do, dp, hD, dq, dr, hE, hF, ds, bw, hG, dt, du, hH, bx, dv, hI int32
	var hJ, hK, hL, hM, by, hN, dw, i, bz, bA, C, D, dx, bB, dy, dz int32
	var hO, bC, bD, hP, bE, hQ, hR, bF, bG, dA, hS, q, hT, u, hU, hV int32
	var hW, dB, hX, dC, bH, dD, bI, L, hY, hZ, bJ, h0, h1, h2, E, aA int32
	var h3, dE, dF, bK, bL, dG, dH, h4, h5, dI, aB, dJ, aC, dK, ab, h6 int32
	var dL, dM, bM, bN, dN, dO, h7, h8, dP, aD, dQ, aE, dR, dS, ac, h9 int32
	var ia, ib, ic, bO, id, ie, dT, ig, ih, ii, ij, ik, dU, il, dV, dW int32
	var im, in, bP, io, ip, iq, bQ, ir, is, it, iu, iv, iw, dX, ix, N int32
	var iy, dY, dZ, bR, bS, d0, d1, iz, iA, d2, aF, d3, aG, d4, iB, iC int32
	var iD, d5, iE, iF, iG, iH, ad, ae, iI, d6, iJ, iK, d7, aH, s, j int32
	var iL, d8, iM, bT, bU, d9, ea, eb, bV, ec, ed, ee, ef, iN, iO, bW int32
	var bX, iP, eg, bY, eh, aI, aJ, iQ, ei, iR, iS, ej, bZ, ek, b0, b1 int32
	var b2, el, iT, em, y, aK, iU, en, eo, b3, b4, ep, eq, iV, iW, er int32
	var aL, es, aM, et, eu, ev, iX, iY, b5, b6, iZ, ew, b7, ex, aN, aO int32
	var i0, ey, i1, i2, ez, b8, eA, b9, ca, cb, i3, i4, O, aP, eB, cc int32
	var i5, i6, i7, eC, eD, eE, i8, af, i9, eF, eG, eH, aQ, ag, eI, ja int32
	var eJ, jb, cd, eK, ah, eL, jc, jd, je, jf, ai, jg, jh, P, ji, eM int32
	var eN, ce, cf, eO, eP, jj, jk, eQ, aR, eR, aS, eS, jl, cg, jm, eT int32
	var jn, jo, jp, jq, aT, jr, aU, js, ch, Q, jt, ju, ci, jv, jw, jx int32
	var R, aV, aj, jy, eU, eV, cj, ck, eW, eX, jz, jA, eY, aW, eZ, aX int32
	var e0, e1, z, aY, cl, S, aZ, jB, jC, e2, jD, jE, jF, jG, jH, e3 int32
	var jI, jJ, cm, e4, jK, ak, jL, e5, e6, e7, a0, al, e8, jM, e9, jN int32
	var fa, jO, jP, fb, fc, fd, jQ, jR, jS, jT, fe, jU, jV, jW, ff, jX int32
	var fg, jY, jZ, j0, j1, o, j2, j3, fh, j4, j5, j6, fi, j7, fj, j8 int32
	var fk, j9, k, F, fl, G, fm, cn, fn, fo, ka, co, cp, kb, cq, kc int32
	var kd, cr, cs, fp, ke, r, fq, kf, v, kg, kh, ki, fr, kj, fs, ct int32
	var ft, cu, T, kk, kl, cv, km, kn, ko, H, a1, kp, fu, fv, cw, cx int32
	var fw, fx, kq, kr, fy, a2, fz, a3, fA, am, ks, fB, fC, cy, cz, fD int32
	var fE, kt, ku, fF, a4, fG, a5, fH, fI, an, kv, kw, kx, ky, cA, kz int32
	var kA, fJ, kB, kC, kD, kE, kF, kG, kH, fK, kI, U, kJ, fL, fM, cB int32
	var cC, fN, fO, kK, kL, fP, a6, fQ, a7, fR, kM, kN, kO, fS, kP, kQ int32
	var kR, kS, ao, ap, kT, fT, kU, kV, fU, t, a8, l, kW, fV, kX, cD int32
	var cE, fW, fX, fY, cF, fZ, f0, f1, f2, kY, kZ, cG, cH, k0, f3, cI int32
	var f4, a9, ba, k1, f5, k2, k3, f6, cJ, f7, cK, cL, cM, f8, k4, f9 int32
	var A, bb, k5, ga, gb, cN, cO, gc, gd, k6, k7, ge, bc, gf, bd, gg int32
	var gh, gi, k8, k9, cP, cQ, la, gj, cR, gk, be, bf, lb, gl, lc, ld int32
	var gm, cS, gn, cT, cU, cV, le, lf, V, bg, gp, cW, lg, lh, li, gq int32
	var gr, gs, lj, aq, lk, gt, gu, gv, bh, ar, gw, ll, gx, lm, cX, gy int32
	var as, gz, ln, lo, lp, lq, at, lr, ls, W, lt, gA, gB, cY, cZ, gC int32
	var gD, lu, lv, gE, bi, gF, bj, gG, lw, c0, lx, gH, ly, lz, lA, lB int32
	var bk, lC, bl, lD, c1, X, lE, lF, c2, lG, lH, lI, Y, bm, au, lJ int32
	var gI, gJ, c3, c4, gK, gL, lK, lL, gM, bn, gN, bo, gO, gP, B, bp int32
	var c5, Z, bq, lM, lN, gQ, lO, lP, lQ, lR, lS, gR, lT, lU, c6, gS int32
	var lV, av, lW, gT, gU, gV, br, aw, gW, lX, gX, lY, gY, lZ, l6, gZ int32
	var g0, g1, l7, l8, l9, ma, g2, mb, mc, md, g3, me, c7, mf, mg, mh int32
	var mi, p, mj, mk, g4, ml, mm, mn, g5, mo, g6, mp, g7, mq, g, mr int32
	var n, ms, mt int32
	var g8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ij, iE, iN, iX, jD, jI, jU, jY, j0, kE, kP, kY, k8, lO, lT, mb
	_, _ = mf, mh
	c8 = 11295648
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
	ha = m.G0
	c = ha - 272
	m.G0 = c
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+247)) = uint8(hb)
	if l5 != 0 {
		goto aO
	}
aP:
	if l4 != 0 {
		goto aQ
	}
	d = c + 248
aR:
	g8 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = g8
	h = d + 12
	e = d + 4
	w = l0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch hc - 6 {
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
	ir = Fn4881(m, 8457364)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ir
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
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if g9 != 1 {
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
	Fn697(m, d)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	n = g
	goto c
T:
	m.StepsLeft = b - 1
	l = Fn4626(m, t, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if a8&1 == 0 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	if fV == 0 {
		goto u
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if kX != 11 {
		goto u
	}
	cD = l + 16
	cE = 8409324
	fW = 11
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fX == fY {
		goto a0
	}
	f0 = fX - fY
a1:
	if f0 == 0 {
		goto a2
	}
u:
	f1 = fU + 44
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if f2 == 0 {
		goto a3
	}
	cG = f2
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cH+(k0|cG)<<2)))
	if f3 == -1 {
		goto U
	}
	cI = f3 + cH
	f4 = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	if f4 == l {
		cK = cI
		goto V
	}
	a9 = cI
	ba = f4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if base.B2i32(ba == 0)|base.B2i32(k1 != cG) != 0 {
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if f5 != k2 {
		goto W
	}
	m.StepsLeft = b - 1
	k3 = Fn6380(m, ba+16, l+16, f5)
	a = m.M
	b = m.StepsLeft
	if k3 == 0 {
		cK = a9
		goto V
	}
W:
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if f6 == -1 {
		goto U
	}
	cJ = f6 + cH
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if f7 != l {
		a9 = cJ
		ba = f7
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
	f8 = 0
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+4)))
	if (base.B2i32(f == f8)|base.B2i32(k4&8 == f8)|a8)&1 != 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if f9 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	if A == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if A != bb {
		goto a7
	}
a8:
	gh = A + 44
	gi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gi == 0 {
		goto a9
	}
	cP = gi
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(gh)+16))
	la = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(cQ+(la|cP)<<2)))
	if gj == -1 {
		goto Y
	}
	cR = gj + cQ
	gk = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	if gk == l {
		cT = cR
		goto Z
	}
	be = cR
	bf = gk
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(lb != cP) != 0 {
		goto aa
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gl != lc {
		goto aa
	}
	m.StepsLeft = b - 1
	ld = Fn6380(m, bf+16, l+16, gl)
	a = m.M
	b = m.StepsLeft
	if ld == 0 {
		cT = be
		goto Z
	}
aa:
	gm = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if gm == -1 {
		goto Y
	}
	cS = gm + cQ
	gn = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if gn != l {
		be = cS
		bf = gn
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
	le = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+4)))
	if le&4 == 0 {
		goto h
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if lf != A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
h:
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	gp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gp&1 != 0 {
		B = V
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW == 0 {
		B = V
		goto f
	}
	lg = *(*int32)(unsafe.Add(a, uint32(h)))
	if lg != 0 {
		goto bd
	}
	li = *(*int32)(unsafe.Add(a, uint32(cW)+220))
	if li == 0 {
		B = V
		goto f
	}
be:
	gq = 0
	if f == gq {
		aq = gq
		goto ab
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gs == gr {
		aq = gr
		goto ab
	}
	lj = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	aq = lj
ab:
	lk = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if aq == lk {
		B = V
		goto f
	}
	if gp&4 != 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if gt != 0 {
		goto bf
	}
	gu = bg
bg:
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	bh = gv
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
	gx = 1
bk:
	if gx != 0 {
		B = V
		goto f
	}
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	gy = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(gy == cX)|base.B2i32(as != k) == cX {
		goto bl
	}
	if as == 0 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(as)+260))
	if gH != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	lA = Fn4330(m, as, t, 0)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	bk = lA
bn:
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		goto j
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	if lC&4 == 0 {
		goto ac
	}
	bl = 1
	lD = *(*int32)(unsafe.Add(a, uint32(h)))
	if lD != 0 {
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
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if lE == 8 {
		goto bp
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if c2 != 0 {
		goto bq
	}
br:
	lI = *(*int32)(unsafe.Add(a, uint32(X)+32))
	X = lI
	goto bo
v:
	ao = fm - cr - 2
	m.StepsLeft = b - 1
	ap = Fn4873(m, ao&-8+24)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	fT = ap + 16
	if ao != 0 {
		goto bs
	}
bt:
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+fT))) = uint8(kU)
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	fU = U
	t = ap
	a8 = kV
	goto T
ad:
	if fq != 0 {
		goto v
	}
	kR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kR
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8506284, c+80)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto v
bu:
	kM = *(*int32)(unsafe.Add(a, uint32(e)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fS = 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = kO + fS
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = kN + fS
	m.StepsLeft = b - 1
	kP = Fn4346(m, l5, 8430957, c+96)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	g = 0
	goto b
m:
	g = 0
	goto b
ae:
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(fl)
	G = F + 16
	fm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cn = fm
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto bw
	}
	fn = cn - 1
	fo = fn + G
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if ka != 58 {
		cn = fn
		goto bv
	}
	co = fo
bx:
	if uint32(co) <= uint32(G) {
		goto af
	}
	cp = co - 1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if kb != 58 {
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
	fp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fp == 0 {
		r = cs
		goto w
	}
	ke = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	r = ke
w:
	fq = l2 & 2
	kf = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	v = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, G, cr, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kh&32 == 0 {
		goto x
	}
	ki = *(*int32)(unsafe.Add(a, _consts[2]))
	fr = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ki) <= uint32(int32(uint32(fr-1)>>2)) {
		goto x
	}
	kj = *(*int32)(unsafe.Add(a, _consts[3]))
	fs = *(*int32)(unsafe.Add(a, uint32(kj+fr)))
	if fs == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	ft = 0
	if ct|base.B2i32(r == ft) == ft {
		goto bz
	}
	if ct != 0 {
		goto bA
	}
	fI = e
bB:
	an = fI
n:
	kv = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kv
	kw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(kw)
bC:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kG&64 != 0 {
		goto ag
	}
	kH = *(*int32)(unsafe.Add(a, uint32(v)))
	fK = kH - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fK
	if fK != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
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
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if kJ&1 != 0 {
		goto bD
	}
	fP = k
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	fQ = base.B2i32(a6 == U)
	if a6 == U {
		a7 = fQ
		goto y
	}
	if a6 != 0 {
		fP = a6
		goto bE
	}
	a7 = fQ
y:
	fR = a7
bF:
	if fR != 0 {
		goto ad
	}
	if l5 != 0 {
		goto bu
	}
	goto m
ah:
	m.StepsLeft = b - 1
	j = Fn4626(m, s, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if aH&1 == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d8 == 0 {
		goto z
	}
	iM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iM != 11 {
		goto z
	}
	bT = j + 16
	bU = 8409324
	d9 = 11
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ea == eb {
		goto bH
	}
	ed = ea - eb
bI:
	if ed == 0 {
		goto bJ
	}
z:
	ee = d7 + 44
	ef = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ef == 0 {
		goto bK
	}
	bW = ef
bL:
	bX = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bX+(iP|bW)<<2)))
	if eg == -1 {
		goto ai
	}
	bY = eg + bX
	eh = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if eh == j {
		b0 = bY
		goto aj
	}
	aI = bY
	aJ = eh
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if base.B2i32(aJ == 0)|base.B2i32(iQ != bW) != 0 {
		goto ak
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ei != iR {
		goto ak
	}
	m.StepsLeft = b - 1
	iS = Fn6380(m, aJ+16, j+16, ei)
	a = m.M
	b = m.StepsLeft
	if iS == 0 {
		b0 = aI
		goto aj
	}
ak:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if ej == -1 {
		goto ai
	}
	bZ = ej + bX
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if ek != j {
		aI = bZ
		aJ = ek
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
	el = 0
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if (base.B2i32(f == el)|base.B2i32(iT&8 == el)|aH)&1 != 0 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if em == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(em)+12))
	if y == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if y != aK {
		goto bO
	}
bP:
	eu = y + 44
	ev = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ev == 0 {
		goto bQ
	}
	b5 = ev
bR:
	b6 = *(*int32)(unsafe.Add(a, uint32(eu)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b6+(iZ|b5)<<2)))
	if ew == -1 {
		goto am
	}
	b7 = ew + b6
	ex = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if ex == j {
		b9 = b7
		goto an
	}
	aN = b7
	aO = ex
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if base.B2i32(aO == 0)|base.B2i32(i0 != b5) != 0 {
		goto ao
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ey != i1 {
		goto ao
	}
	m.StepsLeft = b - 1
	i2 = Fn6380(m, aO+16, j+16, ey)
	a = m.M
	b = m.StepsLeft
	if i2 == 0 {
		b9 = aN
		goto an
	}
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if ez == -1 {
		goto am
	}
	b8 = ez + b6
	eA = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if eA != j {
		aN = b8
		aO = eA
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
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	if i3&4 == 0 {
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if i4 != y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
i:
	O = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	eB = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if eB&1 != 0 {
		z = O
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc == 0 {
		z = O
		goto g
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if i5 != 0 {
		goto bU
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cc)+220))
	if i7 == 0 {
		z = O
		goto g
	}
bV:
	eC = 0
	if f == eC {
		af = eC
		goto ap
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eE == eD {
		af = eD
		goto ap
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	af = i8
ap:
	i9 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if af == i9 {
		z = O
		goto g
	}
	if eB&4 != 0 {
		goto al
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if eF != 0 {
		goto bW
	}
	eG = aP
bX:
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	aQ = eH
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
	eJ = 1
b1:
	if eJ != 0 {
		z = O
		goto g
	}
al:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	eK = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(eK == cd)|base.B2i32(ah != i) == cd {
		goto b2
	}
	if ah == 0 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+260))
	if eT != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	jp = Fn4330(m, ah, s, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	aT = jp
b4:
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT == 0 {
		goto k
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+6)))
	if jr&4 == 0 {
		goto aq
	}
	aU = 1
	js = *(*int32)(unsafe.Add(a, uint32(h)))
	if js != 0 {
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
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if jt == 8 {
		goto b6
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ci != 0 {
		goto b7
	}
b8:
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	Q = jx
	goto b5
ar:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if iv&64 != 0 {
		goto as
	}
	iw = *(*int32)(unsafe.Add(a, uint32(u)))
	dX = iw - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dX
	if dX != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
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
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if iy&1 != 0 {
		goto b9
	}
	d2 = i
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	d3 = base.B2i32(aF == N)
	if aF == N {
		aG = d3
		goto B
	}
	if aF != 0 {
		d2 = aF
		goto ca
	}
	aG = d3
B:
	d4 = aG
cb:
	if d4 != 0 {
		goto at
	}
	if l5 == 0 {
		goto m
	}
	iB = *(*int32)(unsafe.Add(a, uint32(e)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = iD + d5
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = iC + d5
	m.StepsLeft = b - 1
	iE = Fn4346(m, l5, 8430957, c+224)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	g = 0
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	n = dw
	goto c
cd:
	it = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iu
	g = dW
	goto b
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(w)))
	w = iq + 8
	goto aS
aV:
	dU = *(*int32)(unsafe.Add(a, uint32(w)))
	il = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(il)+84))
	if dV != 0 {
		goto ce
	}
cf:
	bP = 0
	if l5 == bP {
		n = bP
		goto c
	}
	m.StepsLeft = b - 1
	io = Fn4881(m, 8457364)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = io
	n = bP
	goto c
aU:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	hh = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if hh != 2 {
		goto cg
	}
	x = 0
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if hk&4 != 0 {
		goto ch
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(I)+12))
	df = de + (ho|x)<<2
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
	hp = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if x == hp {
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
	hg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hg
	n = dc
	goto c
cl:
	bs = 1
	if l2&bs != 0 {
		n = bs
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	da = Fn3181(m, hd)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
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
	hf = *(*int32)(unsafe.Add(a, uint32(e)))
	k = hf
	goto ae
cg:
	bt = 0
	if l5 == bt {
		n = bt
		goto c
	}
	m.StepsLeft = b - 1
	hi = Fn4881(m, 8420015)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hi
	n = bt
	goto c
cn:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	bu = 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if hr&4 != 0 {
		goto co
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dj = di + (hv|bu)<<2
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
	hw = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if bu == hw {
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
	hl = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(hl) <= uint32(x) {
		goto C
	}
	hm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dd = hm + 0
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+8)))
	if hn != 0 {
		J = dd
		goto E
	}
	goto C
cj:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if hq == 0 {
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
	hB = Fn4881(m, 8409940)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hB
	n = x
	goto c
F:
	goto cs
D:
	K = 0
	goto F
co:
	hs = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(hs) <= uint32(bu) {
		goto D
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dh = ht + 16
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+8)))
	if hu != 0 {
		K = dh
		goto F
	}
	goto D
cq:
	hx = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if hx == 0 {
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
	hy = Fn4881(m, 8563217)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hy
	n = x
	goto c
cw:
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	bv = hA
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
	hM = *(*int32)(unsafe.Add(a, uint32(az)))
	by = *(*int32)(unsafe.Add(a, uint32(hM)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	hN = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h))) = hN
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
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if hO != 58 {
		bB = dy
		goto cE
	}
	bC = dz
cG:
	if uint32(bC) <= uint32(D) {
		goto au
	}
	bD = bC - 1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if hP != 58 {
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
	hS = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	q = hS
G:
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	u = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, D, bF, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if hV&32 == 0 {
		goto H
	}
	hW = *(*int32)(unsafe.Add(a, _consts[2]))
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(hW) <= uint32(int32(uint32(dB-1)>>2)) {
		goto H
	}
	hX = *(*int32)(unsafe.Add(a, _consts[3]))
	dC = *(*int32)(unsafe.Add(a, uint32(hX+dB)))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h9
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(ia)
	goto ar
cz:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+16)))
	dq = dp + 8
	dr = hD
	goto cA
cB:
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hE = Fn4881(m, 8496966)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hE
	n = x
	goto c
cC:
	ds = 1
	if l2&ds != 0 {
		n = ds
		goto c
	}
	bw = 0
	hG = *(*int32)(unsafe.Add(a, uint32(az)))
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
	hH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = hH
av:
	dv = l2 & 2
	m.StepsLeft = b - 1
	hI = Fn752(m, hG, bx, f, d, c+247, l5, int32(uint32(dv)>>1))
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI == 0 {
		n = bw
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(e)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+247)))
	i = hK
	bz = dv
	bA = hL
	goto cD
au:
	if i != 0 {
		goto cL
	}
	if l5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = D
	m.StepsLeft = b - 1
	ij = Fn4346(m, l5, 8487369, c+240)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	g = 0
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
	hQ = Fn4881(m, 8487396)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hQ
	g = bE
	goto b
H:
	m.StepsLeft = b - 1
	ib = Fn752(m, u, q, f, d, c+271, l5, base.B2i32(i|bz != 0))
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib != 0 {
		goto ar
	}
	bO = 0
	id = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if id&64 != 0 {
		g = bO
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(u)))
	dT = ie - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		g = bO
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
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
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	if hY == 8 {
		goto cN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bJ != 0 {
		goto cO
	}
cP:
	h2 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	L = h2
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
	hZ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	E = hZ
	goto q
cO:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if h0 != 1 {
		E = bI
		goto q
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if h1 != 0 {
		E = bI
		goto q
	}
	goto cP
cR:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if h3&1 != 0 {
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
	h4 = *(*int32)(unsafe.Add(a, uint32(aA)+288))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+bK)))
	if h5 != q {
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
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if h6&1 != 0 {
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
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+bM)))
	if h8 != ab {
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
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ih&64 == 0 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	d7 = i
	aH = bA
	s = C
	goto ah
c5:
	ii = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ii + 1
	goto c6
ce:
	dW = 1
	m.StepsLeft = b - 1
	im = m.T0[dV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dU, e, d, h, dW)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im != -1 {
		goto cd
	}
	goto cf
A:
	ad = dx - bF - 2
	m.StepsLeft = b - 1
	ae = Fn4873(m, ad&-8+24)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	d6 = ae + 16
	if ad != 0 {
		goto c7
	}
c8:
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+d6))) = uint8(iJ)
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	d7 = N
	aH = iK
	s = ae
	goto ah
at:
	if bz != 0 {
		goto A
	}
	iG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = iG
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8506284, c+208)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto A
b9:
	dY = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if dY == 0 {
		goto c9
	}
	dZ = dY + 1
	bR = 0
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = dZ - 1
	d0 = 0
	d1 = base.B2i32(bS != d0)
	if bS == d0 {
		aG = d1
		goto B
	}
	iz = *(*int32)(unsafe.Add(a, uint32(i)+288))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+bR)))
	if iA != N {
		dZ = bS
		bR = bR + 4
		goto da
	}
	aG = d1
	goto B
c9:
	d4 = 0
	goto cb
c7:
	base.MemoryCopy(m, d6, D+bF+2, ad)
	goto c8
e:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if j2&64 != 0 {
		goto aw
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j)))
	fh = j3 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
aw:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if j5&64 != 0 {
		goto ax
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(s)))
	fi = j6 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(h)))
	if fj == 0 {
		g = o
		goto b
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(fj)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j8
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if fk == 0 {
		g = o
		goto b
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+4)))
	if j9&16 == 0 {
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
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if ff != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s + 16
	m.StepsLeft = b - 1
	j0 = Fn4346(m, l5, 8400267, c+128)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	o = 0
	goto e
ay:
	m.StepsLeft = b - 1
	Fn697(m, d)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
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
	jF = *(*int32)(unsafe.Add(a, uint32(h)))
	if jF != 0 {
		goto az
	}
	if l5 == 0 {
		goto r
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e3 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = jH + e3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jG + e3
	m.StepsLeft = b - 1
	jI = Fn4346(m, l5, 8392145, c+160)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	o = 0
	goto e
aq:
	z = 0
	goto g
bJ:
	e1 = *(*int32)(unsafe.Add(a, uint32(d8)+188))
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 == 0 {
		goto k
	}
	goto aq
bH:
	bV = 1
	ec = d9 - bV
	if ec != 0 {
		bT = bT + bV
		bU = bU + bV
		d9 = ec
		goto bG
	}
	ed = 0
	goto bI
bK:
	m.StepsLeft = b - 1
	iN = Fn4386(m, j)
	a = m.M
	b = m.StepsLeft
	iO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bW = iO
	goto bL
ai:
	b1 = 0
	goto bN
bO:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if iU&1 != 0 {
		goto dd
	}
	er = aK
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = base.B2i32(aL == y)
	if aL == y {
		aM = es
		goto K
	}
	if aL != 0 {
		er = aL
		goto de
	}
	aM = es
K:
	et = aM
df:
	if et == 0 {
		goto i
	}
	goto bP
dd:
	en = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	if en == 0 {
		goto dg
	}
	eo = en + 1
	b3 = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = eo - 1
	ep = 0
	eq = base.B2i32(b4 != ep)
	if b4 == ep {
		aM = eq
		goto K
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+b3)))
	if iW != y {
		eo = b4
		b3 = b3 + 4
		goto dh
	}
	aM = eq
	goto K
dg:
	et = 0
	goto df
bQ:
	m.StepsLeft = b - 1
	iX = Fn4386(m, j)
	a = m.M
	b = m.StepsLeft
	iY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = iY
	goto bR
am:
	ca = 0
	goto bT
bU:
	i6 = *(*int32)(unsafe.Add(a, uint32(cc)+216))
	if i6 != 0 {
		goto bV
	}
	z = O
	goto g
bW:
	eG = eF
	goto bX
b0:
	jb = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aQ = jb
	goto bY
bZ:
	ag = af
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 0
	if base.B2i32(ag == eI)|base.B2i32(eH == ag) != 0 {
		eJ = base.B2i32(ag != eI)
		goto b1
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ag = ja
	goto di
b2:
	if aH&1 == 0 {
		goto aA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if eL == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	jc = Fn4322(m, eL, s)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jc
	o = 1
	goto e
aA:
	je = *(*int32)(unsafe.Add(a, uint32(eK)+20))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+60))
	m.StepsLeft = b - 1
	ai = m.T0[jf].(func(*base.Module, int32, int32, int32) int32)(m, h, s, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai == 0 {
		goto k
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	if jh != 1 {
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
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ji&1 != 0 {
		goto dj
	}
	eQ = i
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	eR = base.B2i32(aR == P)
	if aR == P {
		aS = eR
		goto L
	}
	if aR != 0 {
		eQ = aR
		goto dk
	}
	aS = eR
L:
	eS = aS
dl:
	if eS == 0 {
		goto ay
	}
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = jl
aB:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+6)))
	z = int32(uint32(jm&4) >> 2)
	goto g
dj:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if eM == 0 {
		goto dm
	}
	eN = eM + 1
	ce = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = eN - 1
	eO = 0
	eP = base.B2i32(cf != eO)
	if cf == eO {
		aS = eP
		goto L
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i)+288))
	jk = *(*int32)(unsafe.Add(a, uint32(jj+ce)))
	if jk != P {
		eN = cf
		ce = ce + 4
		goto dn
	}
	aS = eP
	goto L
dm:
	eS = 0
	goto dl
b3:
	m.StepsLeft = b - 1
	jn = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, ah, s)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	aT = jn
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
	ju = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = ju
	goto o
b7:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if jv != 1 {
		R = ch
		goto o
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if jw != 0 {
		R = ch
		goto o
	}
	goto b8
dp:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if jy&1 != 0 {
		goto dr
	}
	eY = aV
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	eZ = base.B2i32(aW == aj)
	if aW == aj {
		aX = eZ
		goto M
	}
	if aW != 0 {
		eY = aW
		goto ds
	}
	aX = eZ
M:
	e0 = aX
dt:
	if e0 == 0 {
		o = aU
		goto e
	}
	goto dq
dr:
	eU = *(*int32)(unsafe.Add(a, uint32(aV)+272))
	if eU == 0 {
		goto du
	}
	eV = eU + 1
	cj = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = eV - 1
	eW = 0
	eX = base.B2i32(ck != eW)
	if ck == eW {
		aX = eX
		goto M
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aV)+288))
	jA = *(*int32)(unsafe.Add(a, uint32(jz+cj)))
	if jA != aj {
		eV = ck
		cj = cj + 4
		goto dv
	}
	aX = eX
	goto M
du:
	e0 = 0
	goto dt
dc:
	if l5 == 0 {
		goto r
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e2 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = jC + e2
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = jB + e2
	m.StepsLeft = b - 1
	jD = Fn4346(m, l5, 8572149, c+192)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	o = 0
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
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e4 == 0 {
		ak = cm
		goto aC
	}
	jK = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	ak = jK
aC:
	jL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if jL == ak {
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
	fa = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fa != 0 {
		goto dy
	}
dz:
	jP = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	if fb&4 != 0 {
		goto dA
	}
	fc = 8503326
dB:
	if fb&1 != 0 {
		goto dC
	}
	fd = fc
dD:
	jQ = *(*int32)(unsafe.Add(a, uint32(e)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fd
	fe = 16
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = jT + fe
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = jR + fe
	m.StepsLeft = b - 1
	jU = Fn4346(m, l5, 8572186, c+176)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	o = 0
	goto e
dw:
	e5 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e5 != 0 {
		goto dE
	}
	e6 = S
dF:
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	a0 = e7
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
	e9 = 1
dJ:
	if e9 != 0 {
		o = aY
		goto e
	}
	goto dx
dE:
	e6 = e5
	goto dF
dI:
	jN = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a0 = jN
	goto dG
dH:
	al = ak
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 0
	if base.B2i32(al == e8)|base.B2i32(e7 == al) != 0 {
		e9 = base.B2i32(al != e8)
		goto dJ
	}
	jM = *(*int32)(unsafe.Add(a, uint32(al)+8))
	al = jM
	goto dK
dy:
	m.StepsLeft = b - 1
	Fn4827(m, fa)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto dz
dA:
	fc = 8480352
	goto dB
dC:
	fd = 8518399
	goto dD
db:
	jX = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fg = 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = s + fg
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = jX + fg
	m.StepsLeft = b - 1
	jY = Fn4346(m, l5, 8575051, c+144)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	o = 0
	goto e
af:
	if k != 0 {
		goto dL
	}
	if l5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = G
	m.StepsLeft = b - 1
	kE = Fn4346(m, l5, 8487369, c+112)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	g = 0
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
	kc = Fn4881(m, 8487396)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kc
	g = cq
	goto b
x:
	m.StepsLeft = b - 1
	kx = Fn752(m, v, r, f, d, c+271, l5, base.B2i32(k|fq != 0))
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if kx != 0 {
		goto bC
	}
	cA = 0
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kz&64 != 0 {
		g = cA
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, uint32(v)))
	fJ = kA - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fJ
	if fJ != 0 {
		g = cA
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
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
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if kk == 8 {
		goto dN
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cv != 0 {
		goto dO
	}
dP:
	ko = *(*int32)(unsafe.Add(a, uint32(T)+32))
	T = ko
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
	kl = *(*int32)(unsafe.Add(a, uint32(T)+16))
	H = kl
	goto s
dO:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if km != 1 {
		H = cu
		goto s
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if kn != 0 {
		H = cu
		goto s
	}
	goto dP
dR:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if kp&1 != 0 {
		goto dV
	}
	fy = a1
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fz = base.B2i32(a2 == r)
	if a2 == r {
		a3 = fz
		goto N
	}
	if a2 != 0 {
		fy = a2
		goto dW
	}
	a3 = fz
N:
	fA = a3
dX:
	if fA == 0 {
		an = e
		goto n
	}
	goto dS
dV:
	fu = *(*int32)(unsafe.Add(a, uint32(a1)+272))
	if fu == 0 {
		goto dY
	}
	fv = fu + 1
	cw = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = fv - 1
	fw = 0
	fx = base.B2i32(cx != fw)
	if cx == fw {
		a3 = fx
		goto N
	}
	kq = *(*int32)(unsafe.Add(a, uint32(a1)+288))
	kr = *(*int32)(unsafe.Add(a, uint32(kq+cw)))
	if kr != r {
		fv = cx
		cw = cw + 4
		goto dZ
	}
	a3 = fx
	goto N
dY:
	fA = 0
	goto dX
dT:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if ks&1 != 0 {
		goto d0
	}
	fF = r
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	fG = base.B2i32(a4 == am)
	if a4 == am {
		a5 = fG
		goto O
	}
	if a4 != 0 {
		fF = a4
		goto d1
	}
	a5 = fG
O:
	fH = a5
d2:
	if fH == 0 {
		an = e
		goto n
	}
	goto dU
d0:
	fB = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if fB == 0 {
		goto d3
	}
	fC = fB + 1
	cy = 0
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = fC - 1
	fD = 0
	fE = base.B2i32(cz != fD)
	if cz == fD {
		a5 = fE
		goto O
	}
	kt = *(*int32)(unsafe.Add(a, uint32(r)+288))
	ku = *(*int32)(unsafe.Add(a, uint32(kt+cy)))
	if ku != am {
		fC = cz
		cy = cy + 4
		goto d4
	}
	a5 = fE
	goto O
d3:
	fH = 0
	goto d2
bA:
	fI = ct + 16
	goto bB
dL:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if kC&64 == 0 {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	fU = k
	t = F
	a8 = 0
	goto T
d5:
	kD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kD + 1
	goto d6
bD:
	fL = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if fL == 0 {
		goto d7
	}
	fM = fL + 1
	cB = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = fM - 1
	fN = 0
	fO = base.B2i32(cC != fN)
	if cC == fN {
		a7 = fO
		goto y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(k)+288))
	kL = *(*int32)(unsafe.Add(a, uint32(kK+cB)))
	if kL != U {
		fM = cC
		cB = cB + 4
		goto d8
	}
	a7 = fO
	goto y
d7:
	fR = 0
	goto bF
bs:
	base.MemoryCopy(m, fT, G+cr+2, ao)
	goto bt
d:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if mj&64 != 0 {
		goto aD
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l)))
	g4 = mk - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
aD:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if mm&64 != 0 {
		goto aE
	}
	mn = *(*int32)(unsafe.Add(a, uint32(t)))
	g5 = mn - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = g5
	if g5 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
aE:
	g6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if g6 == 0 {
		g = p
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(g6)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mp
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g7 == 0 {
		g = p
		goto b
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+4)))
	if mq&16 == 0 {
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
	g3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g3 != 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 16
	m.StepsLeft = b - 1
	mh = Fn4346(m, l5, 8400267, c)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	p = 0
	goto d
aF:
	m.StepsLeft = b - 1
	Fn697(m, d)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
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
	lQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if lQ != 0 {
		goto aG
	}
	if l5 == 0 {
		goto t
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gR = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lS + gR
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lR + gR
	m.StepsLeft = b - 1
	lT = Fn4346(m, l5, 8392145, c+32)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	p = 0
	goto d
ac:
	B = 0
	goto f
a2:
	gP = *(*int32)(unsafe.Add(a, uint32(fV)+188))
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP == 0 {
		goto j
	}
	goto ac
a0:
	cF = 1
	fZ = fW - cF
	if fZ != 0 {
		cD = cD + cF
		cE = cE + cF
		fW = fZ
		goto aZ
	}
	f0 = 0
	goto a1
a3:
	m.StepsLeft = b - 1
	kY = Fn4386(m, l)
	a = m.M
	b = m.StepsLeft
	kZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = kZ
	goto a4
U:
	cL = 0
	goto a6
a7:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if k5&1 != 0 {
		goto eb
	}
	ge = bb
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	gf = base.B2i32(bc == A)
	if bc == A {
		bd = gf
		goto P
	}
	if bc != 0 {
		ge = bc
		goto ec
	}
	bd = gf
P:
	gg = bd
ed:
	if gg == 0 {
		goto h
	}
	goto a8
eb:
	ga = *(*int32)(unsafe.Add(a, uint32(bb)+272))
	if ga == 0 {
		goto ee
	}
	gb = ga + 1
	cN = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = gb - 1
	gc = 0
	gd = base.B2i32(cO != gc)
	if cO == gc {
		bd = gd
		goto P
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bb)+288))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6+cN)))
	if k7 != A {
		gb = cO
		cN = cN + 4
		goto ef
	}
	bd = gd
	goto P
ee:
	gg = 0
	goto ed
a9:
	m.StepsLeft = b - 1
	k8 = Fn4386(m, l)
	a = m.M
	b = m.StepsLeft
	k9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = k9
	goto ba
Y:
	cU = 0
	goto bc
bd:
	lh = *(*int32)(unsafe.Add(a, uint32(cW)+216))
	if lh != 0 {
		goto be
	}
	B = V
	goto f
bf:
	gu = gt
	goto bg
bj:
	lm = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bh = lm
	goto bh
bi:
	ar = aq
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 0
	if base.B2i32(ar == gw)|base.B2i32(gv == ar) != 0 {
		gx = base.B2i32(ar != gw)
		goto bk
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ar = ll
	goto eg
bl:
	if a8&1 == 0 {
		goto aH
	}
	gz = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if gz == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	ln = Fn4322(m, gz, t)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ln
	p = 1
	goto d
aH:
	lp = *(*int32)(unsafe.Add(a, uint32(gy)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+60))
	m.StepsLeft = b - 1
	at = m.T0[lq].(func(*base.Module, int32, int32, int32) int32)(m, h, t, 0)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		goto j
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	if ls != 1 {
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
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if lt&1 != 0 {
		goto eh
	}
	gE = k
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	gF = base.B2i32(bi == W)
	if bi == W {
		bj = gF
		goto Q
	}
	if bi != 0 {
		gE = bi
		goto ei
	}
	bj = gF
Q:
	gG = bj
ej:
	if gG == 0 {
		goto aF
	}
	lw = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = lw
aI:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+6)))
	B = int32(uint32(lx&4) >> 2)
	goto f
eh:
	gA = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if gA == 0 {
		goto ek
	}
	gB = gA + 1
	cY = 0
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = gB - 1
	gC = 0
	gD = base.B2i32(cZ != gC)
	if cZ == gC {
		bj = gD
		goto Q
	}
	lu = *(*int32)(unsafe.Add(a, uint32(k)+288))
	lv = *(*int32)(unsafe.Add(a, uint32(lu+cY)))
	if lv != W {
		gB = cZ
		cY = cY + 4
		goto el
	}
	bj = gD
	goto Q
ek:
	gG = 0
	goto ej
bm:
	m.StepsLeft = b - 1
	ly = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, as, t)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	bk = ly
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
	lF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = lF
	goto l
bq:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if lG != 1 {
		Y = c1
		goto l
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if lH != 0 {
		Y = c1
		goto l
	}
	goto br
en:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if lJ&1 != 0 {
		goto ep
	}
	gM = bm
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	gN = base.B2i32(bn == au)
	if bn == au {
		bo = gN
		goto R
	}
	if bn != 0 {
		gM = bn
		goto eq
	}
	bo = gN
R:
	gO = bo
er:
	if gO == 0 {
		p = bl
		goto d
	}
	goto eo
ep:
	gI = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if gI == 0 {
		goto es
	}
	gJ = gI + 1
	c3 = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = gJ - 1
	gK = 0
	gL = base.B2i32(c4 != gK)
	if c4 == gK {
		bo = gL
		goto R
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bm)+288))
	lL = *(*int32)(unsafe.Add(a, uint32(lK+c3)))
	if lL != au {
		gJ = c4
		c3 = c3 + 4
		goto et
	}
	bo = gL
	goto R
es:
	gO = 0
	goto er
ea:
	if l5 == 0 {
		goto t
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gQ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lN + gQ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lM + gQ
	m.StepsLeft = b - 1
	lO = Fn4346(m, l5, 8572149, c - -64)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	p = 0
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
	gS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gS == 0 {
		av = c6
		goto aJ
	}
	lV = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	av = lV
aJ:
	lW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if lW == av {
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
	gY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gY != 0 {
		goto ew
	}
ex:
	l6 = *(*int32)(unsafe.Add(a, uint32(d)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if gZ&4 != 0 {
		goto ey
	}
	g0 = 8503326
ez:
	if gZ&1 != 0 {
		goto eA
	}
	g1 = g0
eB:
	l7 = *(*int32)(unsafe.Add(a, uint32(e)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g1
	g2 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ma + g2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l8 + g2
	m.StepsLeft = b - 1
	mb = Fn4346(m, l5, 8572186, c+48)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	p = 0
	goto d
eu:
	gT = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if gT != 0 {
		goto eC
	}
	gU = Z
eD:
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	br = gV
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
	gX = 1
eH:
	if gX != 0 {
		p = bp
		goto d
	}
	goto ev
eC:
	gU = gT
	goto eD
eG:
	lY = *(*int32)(unsafe.Add(a, uint32(br)+8))
	br = lY
	goto eE
eF:
	aw = av
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = 0
	if base.B2i32(aw == gW)|base.B2i32(gV == aw) != 0 {
		gX = base.B2i32(aw != gW)
		goto eH
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aw = lX
	goto eI
ew:
	m.StepsLeft = b - 1
	Fn4827(m, gY)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto ex
ey:
	g0 = 8480352
	goto ez
eA:
	g1 = 8518399
	goto eB
d9:
	me = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	c7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t + c7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = me + c7
	m.StepsLeft = b - 1
	mf = Fn4346(m, l5, 8575051, c+c7)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	p = 0
	goto d
aX:
	m.StepsLeft = b - 1
	ms = Fn750(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ms
	goto aY
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, c, ag, bG, ah, N, aQ, aR, aS, O, aT, aU, ai, aV, aj, bH int32
	var aW, bI, ak, F, bJ, al, aX, bK, bL, bM, bN, bO, bP, P, aY, aZ int32
	var bQ, bR, bS, bT, bU, bV, Q, a0, a1, bW, bX, bY, bZ, b0, b1, am int32
	var b2, d, r, a2, g, a3, a4, b3, an, b4, f, ao, b5, R, b6, a5 int32
	var a6, b7, b8, b9, ca, cb, S, ap, cc, T, i, U, j, V, k, a7 int32
	var cd, ce, cf, aq, cg, ar, a8, y, l, a9, ba, ch, ci, cj, as, ck int32
	var cl, cm, at, cn, co, cp, cq, cr, cs, ct, cu, bb, cv, z, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var W, cO, cP, cQ, cR, au, cS, cT, cU, cV, s, n, av, bc, aw, G int32
	var t, bd, be, o, A, ax, bf, ay, H, X, bg, p, u, az, aA, bh int32
	var aB, aC, q, bi, cW, h, I, cX, bj, bk, bl, J, aD, aE, aF, v int32
	var Y, K, cY, L, aG, Z, bm, aa, ab, cZ, ac, aH, bn, aI, c0, c1 int32
	var bo, c2, bp, c3, c4, bq, c5, c6, br, c7, c8, c9, da, db, ad, dc int32
	var dd, de, df, aJ, dg, dh, di, dj, dk, dl, bs, ae, dm, dn, do, dp int32
	var dq, bt, bu, bv, B, bw, dr, C, ds, dt, du, dv, dw, dx, dy, e int32
	var af, dz, dA, aK, bx, aL, dB, aM, by, dC, dD, aN, aO, dE, bz, bA int32
	var dF, dG, dH, bB, bC, dI, dJ, bD, dK, aP, dL int32
	var bE, D, E, w, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, x, dZ, d0 int64
	bF = m.G0
	c = bF - 80
	m.G0 = c
	base.MemoryFill(m, c, int32(0), int32(76))
	m.StepsLeft = b - 1
	ag = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = bE
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	ah = l0 + l1 - 1
	if l1 != 0 {
		goto C
	}
	ai = l0
	aV = ah
D:
	aj = aV - ai
	if aj < 0 {
		goto E
	}
	ak = aj + 21
	m.StepsLeft = b - 1
	F = Fn4873(m, ak)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	if ak != 0 {
		goto F
	}
G:
	al = aj + 1
	if al != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al + F + 20
	m.StepsLeft = b - 1
	aX = Fn955(m)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	D = -9999999
	*(*int64)(unsafe.Add(a, uint32(aX))) = D
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = D
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bN)+24)) = D
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bO)+32)) = D
	bP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bP)+40)) = D
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+212)) = 4294967296
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = 0
	m.StepsLeft = b - 1
	aZ = Fn955(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	E = -9999999
	*(*int64)(unsafe.Add(a, uint32(aZ))) = E
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = E
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = E
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bT)+24)) = E
	bU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bU)+32)) = E
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bV)+40)) = E
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(Q)+212)) = 4294967296
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = 0
	m.StepsLeft = b - 1
	a1 = Fn959(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(a1))) = w
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bX)+16)) = w
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = w
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bZ)+24)) = w
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b0)+32)) = w
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b1)+40)) = w
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(am)+72)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	d = b2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = r - d
	if a2 < 20 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(g) <= 44 {
		goto J
	}
	if uint32(g) <= 79 {
		goto K
	}
	switch g - 80 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
h:
	aP = d + 1
q:
	m.StepsLeft = b - 1
	Fn972(m, c, 8439559)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL == 0 {
		d = aP
		goto o
	}
c:
	m.StepsLeft = b
	return
l:
	m.G0 = c + 80
	m.StepsLeft = b
	return
C:
	N = l0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = N + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(aR != 32)&base.B2i32(4 < uint32((aR-9)&255)) != 0 {
		goto O
	}
	if uint32(N) < uint32(ah) {
		N = aQ
		goto N
	}
O:
	aS = aQ - 1
	O = ah
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = O - 1
	if uint32(O) <= uint32(aS) {
		goto Q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(aU == 32)|base.B2i32(uint32((aU-9)&255) < 5) != 0 {
		O = aT
		goto P
	}
Q:
	ai = aS
	aV = aT + 1
	goto D
E:
	m.StepsLeft = b - 1
	Fn972(m, c, 8471168)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn965(m, aW)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aW
	goto l
F:
	base.MemoryFill(m, F, int32(0), ak)
	goto G
H:
	base.MemoryCopy(m, F, ai, al)
	goto I
m:
	d = d + 1
	goto o
b:
	aP = an
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	af = Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	aK = dA
	bx = 0
	aL = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&255 == 84 {
		goto T
	}
	aM = bx
	by = aK
U:
	if by&255 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	x = Fn974(m, c+76, 12)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch aO - 83 {
	case 0:
		goto W
	case 1, 2, 3, 5:
		goto r
	case 4:
		goto X
	case 6:
		goto Y
	default:
	}
	switch aO - 68 {
	case 0:
		goto Z
	case 1, 2, 3:
		goto r
	case 4:
		goto aa
	default:
	}
	if aO == 77 {
		goto ab
	}
r:
	m.StepsLeft = b - 1
	Fn972(m, c, 8440638)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
e:
	bC = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bC
	dI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if dJ != 0 {
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD != 0 {
		aK = bD
		bx = aM
		aL = aN
		goto S
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn4827(m, af)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto c
	}
	goto k
t:
	ae = d + bs
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if 6 <= uint32((dm-48)&255) {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if 10 <= uint32((dn-48)&255) {
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if do != 90 {
		aP = an
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = dp | dq
	if bt != 0 {
		goto ac
	}
	bu = 68
ad:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae + 4
	if bt != 0 {
		goto ae
	}
	bv = c + 40
af:
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	bw = Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bw
	C = c + 76
	m.StepsLeft = b - 1
	dT = Fn975(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = dT
	m.StepsLeft = b - 1
	dU = Fn975(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dU
	m.StepsLeft = b - 1
	dV = Fn975(m, C, 2)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dV
	m.StepsLeft = b - 1
	dW = Fn975(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dW
	m.StepsLeft = b - 1
	dX = Fn975(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dX
	m.StepsLeft = b - 1
	dY = Fn975(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	m.StepsLeft = b - 1
	Fn4827(m, bw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	goto k
u:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if db != 45 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(ad) < 48 {
		goto b
	}
	if ad != 48 {
		goto ag
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 9 <= uint32((dd-49)&255) {
		goto b
	}
v:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if df != 84 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if uint32(aJ) < 48 {
		goto b
	}
	if 50 <= uint32(aJ) {
		goto ah
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((dh-48)&255) {
		goto b
	}
ai:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if di != 58 {
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if 6 <= uint32((dj-48)&255) {
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 10 <= uint32((dk-48)&255) {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dl != 58 {
		goto b
	}
	bs = 16
	goto t
w:
	e = I
	goto a
x:
	e = K
	goto a
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4827(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn965(m, bo)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if c3 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn956(m, bp)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
am:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if c5 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn956(m, bq)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
ao:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c7 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn960(m, br)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if c9 == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = da
	goto l
J:
	if uint32(g) <= 10 {
		goto ar
	}
	if g == 32 {
		goto m
	}
	if g != 44 {
		goto h
	}
	goto m
ar:
	if g != 0 {
		goto as
	}
at:
	a3 = 1
	a4 = d + a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b3 + a3
	d = a4
	goto o
as:
	if uint32(g) < 9 {
		goto h
	}
	if g != 10 {
		goto m
	}
	goto at
i:
	I = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 9 < uint32((cX-48)&255) {
		goto w
	}
	bj = 4
	bk = 2
	bl = r - h
	J = h + bk
	aD = bl - bk
	aE = h + bj
	aF = bl - bj
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD < 2 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 72 < uint32(v) {
		goto av
	}
	if uint32(v) < 48 {
		goto w
	}
	Y = 1
	K = J + Y
	if uint32(v) < 58 {
		J = K
		aD = aD - Y
		aE = aE + Y
		aF = aF - Y
		goto au
	}
	if v != 72 {
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((cY-48)&255) <= 9 {
		goto aw
	}
	goto x
ax:
	if az != 84 {
		e = u
		goto a
	}
	h = u
	goto i
f:
	bi = q + 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cW != 84 {
		e = bi
		goto a
	}
	h = bi
	goto i
g:
	u = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(az) < 48 {
		e = u
		goto a
	}
	if 57 < uint32(az) {
		goto ax
	}
	aA = r - p - 2
	bh = u
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA < 3 {
		goto d
	}
	aB = bh + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32(aC) < 48 {
		e = u
		goto a
	}
	if uint32(aC) < 58 {
		aA = aA - 1
		bh = aB
		goto ay
	}
	if aC != 68 {
		e = u
		goto a
	}
	q = aB
	goto f
j:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(ax) < 48 {
		e = A
		goto a
	}
	if uint32(ax) <= 57 {
		goto az
	}
	if ax != 84 {
		e = A
		goto a
	}
	h = A
	goto i
n:
	n = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32(av) < 48 {
		e = n
		goto a
	}
	if uint32(av) <= 57 {
		goto aA
	}
	if av != 84 {
		e = n
		goto a
	}
	h = n
	goto i
y:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(W) < 48 {
		goto b
	}
	if W != 48 {
		goto aB
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 9 <= uint32((cP-49)&255) {
		goto b
	}
z:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR != 84 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(au) < 48 {
		goto b
	}
	if 50 <= uint32(au) {
		goto aC
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cT-48)&255) {
		goto b
	}
aD:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if 6 <= uint32((cU-48)&255) {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((cV-48)&255) {
		goto b
	}
	bs = 12
	goto t
A:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cj != 45 {
		e = f
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(as) < 48 {
		e = f
		goto a
	}
	if 51 <= uint32(as) {
		goto aE
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cl-48)&255) {
		e = f
		goto a
	}
aF:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if cm != 84 {
		e = f
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if uint32(at) < 48 {
		e = f
		goto a
	}
	if 50 <= uint32(at) {
		goto aG
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 10 <= uint32((co-48)&255) {
		e = f
		goto a
	}
aH:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if cp != 58 {
		e = f
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 6 <= uint32((cq-48)&255) {
		e = f
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uint32((cr-58)&255) < 246 {
		e = f
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if cs != 58 {
		e = f
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if uint32((ct-54)&255) < 250 {
		e = f
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32((cu-58)&255) < 246 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 20
	m.StepsLeft = b - 1
	bb = Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	z = c + 76
	m.StepsLeft = b - 1
	dN = Fn974(m, z, 4)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cx))) = dN
	cy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cy + 1
	m.StepsLeft = b - 1
	dO = Fn974(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = dO
	cB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cB + 1
	m.StepsLeft = b - 1
	dP = Fn974(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cD)+16)) = dP
	cE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cE + 1
	m.StepsLeft = b - 1
	dQ = Fn974(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cG)+24)) = dQ
	cH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cH + 1
	m.StepsLeft = b - 1
	dR = Fn974(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cJ)+32)) = dR
	cK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cK + 1
	m.StepsLeft = b - 1
	dS = Fn974(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cM)+40)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn4827(m, bb)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	goto k
aI:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((ci-48)&255) {
		e = f
		goto a
	}
	goto A
aJ:
	ar = a2 - 6
	a8 = a7
	y = d + 5
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = a8 & 255
	if 76 < uint32(l) {
		goto aL
	}
	if uint32(l) <= 57 {
		goto aM
	}
	if l != 68 {
		e = f
		goto a
	}
	q = y
	goto f
aN:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(aq) < 48 {
		e = f
		goto a
	}
	if aq == 48 {
		goto aI
	}
	if 50 <= uint32(aq) {
		e = f
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 3 <= uint32((cg-48)&255) {
		e = f
		goto a
	}
	goto A
aO:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 9 <= uint32((cf-49)&255) {
		goto b
	}
	goto u
aP:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 9 <= uint32((ce-49)&255) {
		goto b
	}
	goto y
aQ:
	if uint32(k) <= 87 {
		goto aR
	}
	if k != 89 {
		e = f
		goto a
	}
	s = V
	goto n
aS:
	if k != 68 {
		e = f
		goto a
	}
	q = V
	goto f
aT:
	if S == 48 {
		goto aP
	}
	if 50 <= uint32(S) {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 3 <= uint32((cd-48)&255) {
		goto b
	}
	goto y
aU:
	T = d + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(i) <= 76 {
		goto aV
	}
	if 87 < uint32(i) {
		goto aW
	}
	if i == 77 {
		o = T
		goto j
	}
	if i != 87 {
		e = f
		goto a
	}
	p = T
	goto g
aX:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 10 <= uint32((ca-48)&255) {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 10 <= uint32((cb-48)&255) {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 47 < uint32(S) {
		goto aT
	}
	if S != 45 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(ap) < 48 {
		goto b
	}
	if ap == 48 {
		goto aO
	}
	if 50 <= uint32(ap) {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 3 <= uint32((cc-48)&255) {
		goto b
	}
	goto u
M:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((b5-58)&255) < 246 {
		goto h
	}
	R = d + 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(R) {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a5 = R + 1
	if 245 < uint32((b6-58)&255) {
		R = a5
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5 - 1
	m.StepsLeft = b - 1
	a6 = Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6 + 1
	m.StepsLeft = b - 1
	dM = Fn974(m, c+76, 9)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(dM)
	m.StepsLeft = b - 1
	Fn4827(m, a6)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	goto k
L:
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(ao) < 48 {
		e = f
		goto a
	}
	if uint32(ao) < 58 {
		goto aU
	}
	if ao == 84 {
		h = f
		goto i
	}
	e = f
	goto a
aZ:
	an = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((b4-48)&255) < 10 {
		goto aX
	}
	goto b
K:
	if g == 45 {
		goto h
	}
	if uint32(g) < 48 {
		goto m
	}
	if uint32(g) < 58 {
		goto aZ
	}
	goto h
aW:
	if i != 89 {
		e = f
		goto a
	}
	s = T
	goto n
a0:
	if i != 68 {
		e = f
		goto a
	}
	q = T
	goto f
a1:
	if uint32(j) <= 87 {
		goto a2
	}
	if j != 89 {
		e = f
		goto a
	}
	s = U
	goto n
a3:
	if j != 68 {
		e = f
		goto a
	}
	q = U
	goto f
aV:
	if 57 < uint32(i) {
		goto a0
	}
	if uint32(i) < 48 {
		e = f
		goto a
	}
	U = d + 3
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 76 < uint32(j) {
		goto a1
	}
	if 57 < uint32(j) {
		goto a3
	}
	if uint32(j) < 48 {
		e = f
		goto a
	}
	V = d + 4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 76 < uint32(k) {
		goto aQ
	}
	if 57 < uint32(k) {
		goto aS
	}
	if uint32(k) < 48 {
		e = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if a7 == 45 {
		goto aN
	}
	goto aJ
a2:
	if j == 77 {
		o = U
		goto j
	}
	if j != 87 {
		e = f
		goto a
	}
	p = U
	goto g
aR:
	if k == 77 {
		o = V
		goto j
	}
	if k != 87 {
		e = f
		goto a
	}
	p = V
	goto g
aL:
	if uint32(l) <= 87 {
		goto a4
	}
	if l != 89 {
		e = f
		goto a
	}
	s = y
	goto n
aM:
	if uint32(l) < 48 {
		e = f
		goto a
	}
	if ar < 3 {
		goto d
	}
	a9 = 1
	ba = y + a9
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ar = ar - a9
	a8 = ch
	y = ba
	goto aK
a4:
	if l == 87 {
		p = y
		goto g
	}
	if l != 77 {
		e = f
		goto a
	}
	o = y
	goto j
aE:
	if as != 51 {
		e = f
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ck&254 != 48 {
		e = f
		goto a
	}
	goto aF
aG:
	if at != 50 {
		e = f
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 5 <= uint32((cn-48)&255) {
		e = f
		goto a
	}
	goto aH
a5:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((cQ-48)&255) {
		goto b
	}
	goto z
aB:
	if uint32(W) < 51 {
		goto a5
	}
	if W != 51 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cO&254 != 48 {
		goto b
	}
	goto z
aC:
	if au != 50 {
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 5 <= uint32((cS-48)&255) {
		goto b
	}
	goto aD
a6:
	if uint32(t) <= 77 {
		goto a7
	}
	if t != 87 {
		e = n
		goto a
	}
	p = G
	goto g
aA:
	bc = 2
	aw = r - s - bc
	G = s + bc
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw < 3 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 68 < uint32(t) {
		goto a6
	}
	if uint32(t) < 48 {
		e = n
		goto a
	}
	bd = 1
	be = G + bd
	if uint32(t) < 58 {
		aw = aw - bd
		G = be
		goto a8
	}
	if t != 68 {
		e = n
		goto a
	}
	q = be - 1
	goto f
a7:
	if t != 77 {
		e = n
		goto a
	}
	o = G
	goto j
az:
	bf = 2
	ay = r - o - bf
	H = o + bf
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay < 3 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(X) <= 67 {
		goto ba
	}
	if X == 87 {
		p = H
		goto g
	}
	if X != 68 {
		e = A
		goto a
	}
	q = H
	goto f
ba:
	bg = 1
	if 10 <= uint32((X-48)&255) {
		e = A
		goto a
	}
	ay = ay - bg
	H = H + bg
	goto a9
p:
	e = aI + 1
	goto a
B:
	ab = aa + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if 9 < uint32((cZ-48)&255) {
		e = ab
		goto a
	}
	ac = aa + 3
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ac) {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(aH) < 48 {
		e = ab
		goto a
	}
	bn = ac + 1
	if uint32(aH) < 58 {
		ac = bn
		goto bb
	}
	if aH != 83 {
		e = ab
		goto a
	}
	aI = bn - 1
	goto p
aw:
	L = aE
	aG = aF
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG < 2 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(Z) <= 76 {
		goto bd
	}
	if Z == 77 {
		goto be
	}
	if Z != 83 {
		e = K
		goto a
	}
	aI = L
	goto p
av:
	if uint32(v) <= 77 {
		goto bf
	}
	if v != 83 {
		e = I
		goto a
	}
	aI = J
	goto p
bf:
	if v != 77 {
		e = I
		goto a
	}
	aa = J - 1
	goto B
bd:
	bm = 1
	if 10 <= uint32((Z-48)&255) {
		goto x
	}
	L = L + bm
	aG = aG - bm
	goto bc
be:
	aa = L - 1
	goto B
aj:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bo
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bq
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = br
	goto aq
bg:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 10 <= uint32((de-48)&255) {
		goto b
	}
	goto v
ag:
	if uint32(ad) < 51 {
		goto bg
	}
	if ad != 51 {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dc&254 != 48 {
		goto b
	}
	goto v
ah:
	if aJ != 50 {
		goto b
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 5 <= uint32((dg-48)&255) {
		goto b
	}
	goto ai
ac:
	bu = 72
	goto ad
ae:
	bv = c + 44
	goto af
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aL + 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	aM = 1
	by = dB
	goto U
V:
	m.StepsLeft = b - 1
	Fn972(m, c, 8402564)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto c
	}
	goto s
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aM != 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = x
	goto e
W:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dG)+40)) = x
	goto e
aa:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dF)+24)) = x
	goto e
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d0 = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = d0 + x
	goto e
X:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = dZ + x*7
	goto e
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dE))) = x
	goto e
bh:
	*(*int64)(unsafe.Add(a, uint32(bB)+32)) = x
	goto e
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cB, d, c, ba, an, bb, g4, cC, g5, g6, g7, g8, g9, ha, E, ao int32
	var bc, bd, be, f, g, h, y, q, bf, bg, e, v, bh, hb, hc, cD int32
	var o, i, F, cE, cF, hd, bi, cG, he, hf, ap, bj, hg, hh, hi, hj int32
	var hk, hl, hm, cH, cI, cJ, hn, aq, bk, ho, cK, cL, cM, cN, bl, cO int32
	var bm, G, H, ar, cP, hp, cQ, cR, cS, hq, hr, hs, ht, hu, z, cT int32
	var hv, cU, cV, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, cW, cX, cY, hK, as, bn, hL, cZ, c0, c1, c2, bo, c3, bp, I int32
	var J, at, c4, hM, c5, c6, c7, hN, hO, hP, hQ, hR, bq, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, c8, c9, da, h0, au, br, h1, db, dc, dd, de int32
	var bs, df, bt, K, L, av, dg, h2, dh, di, dj, h3, h4, h5, h6, h7 int32
	var dk, h8, h9, dl, ia, ib, ic, id, ie, ig, dm, dn, do, ih, aw, bu int32
	var ii, dp, dq, dr, ds, bv, dt, bw, N, O, ax, du, ij, dv, dw, dx int32
	var ik, il, im, in, ay, io, ip, iq, ir, is, it, iu, dy, dz, dA, iv int32
	var az, bx, iw, dB, dC, dD, dE, by, dF, bz, P, Q, aA, dG, ix, dH int32
	var dI, dJ, iy, iz, iA, iB, iC, iD, iE, dK, dL, dM, iF, aB, bA, iG int32
	var dN, dO, dP, dQ, bB, dR, bC, bD, bE, aC, dS, iH, dT, dU, dV, iI int32
	var dW, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, dX, dY, dZ, iT, aD int32
	var bF, iU, d0, d1, d2, d3, bG, d4, bH, R, S, aE, d5, iV, d6, d7 int32
	var d8, iW, iX, iY, iZ, d9, i0, i1, i2, i3, i4, i5, i6, ea, eb, ec int32
	var i7, aF, bI, i8, ed, ee, ef, eg, bJ, eh, bK, T, U, aG, ei, i9 int32
	var ej, ek, el, ja, jb, jc, jd, je, em, jf, en, bL, bM, V, bN, eo int32
	var ep, eq, er, jg, aH, bO, jh, es, et, eu, ev, bP, ew, bQ, ex, ey int32
	var aI, ez, ji, eA, eB, eC, eD, aJ, bR, eE, jj, bS, jk, jl, jm, jn int32
	var jo, jp, jq, jr, eF, eG, eH, js, aK, bT, jt, eI, eJ, eK, eL, bU int32
	var eM, bV, W, X, aL, eN, ju, eO, eP, eQ, jv, jw, jx, jy, eR, jz int32
	var jA, jB, jC, jD, jE, eS, eT, eU, jF, aM, bW, jG, eV, eW, eX, eY int32
	var bX, eZ, bY, Y, Z, aN, e0, jH, e1, e2, e3, jI, jJ, jK, jL, e4 int32
	var jM, jN, jO, jP, jQ, jR, e5, e6, e7, jS, aO, bZ, jT, e8, e9, fa int32
	var fb, b0, fc, b1, aa, ab, aP, fd, jU, fe, ff, fg, jV, jW, jX, fh int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, fi, fj, fk, j6, aQ, b2, j7, fl int32
	var fm, fn, fo, b3, fp, b4, ac, ad, aR, fq, j8, fr, fs, ft, j9, ka int32
	var kb, fu, kc, kd, fv, ke, A, aS, kf, kg, kh, b5, fw, ki, kj, fx int32
	var fy, fz, kk, aT, b6, kl, fA, fB, fC, fD, b7, fE, b8, b9, ca, aU int32
	var fF, km, fG, fH, fI, kn, ko, p, fJ, ae, kp, af, kq, cb, kr, ks int32
	var fK, ag, fL, fM, kt, cc, ku, kv, t, r, fN, kw, fO, kx, aV, fP int32
	var fQ, fR, fS, ky, aW, cd, kz, fT, fU, fV, fW, ce, fX, cf, fY, fZ int32
	var aX, f0, kA, f1, f2, f3, kB, f4, kC, kD, kE, cg, kF, kG, kH, kI int32
	var ch, kJ, kK, kL, f5, kM, kN, kO, f6, kP, kQ, ci, aY, kR, kS, f7 int32
	var f8, kT, kU, f9, kV, kW, kX, ga, gb, gc, cj, ck, ah, gd, ge, kY int32
	var ai, gf, u, s, kZ, aZ, k0, w, k1, a0, k2, a1, k3, aj, cl, cm int32
	var k4, a2, k5, k6, B, gg, gh, gi, cn, gj, co, gk, cp, cq, k7, cr int32
	var gl, k8, cs, k9, ct, gm, la, gn, lb, lc, cu, gp, j, k, l, n int32
	var gq, gr, gs, gt, gu, ld, gv, gw int32
	var gx, x, gy, le, gz, lf, gA, gB, gC, ak, gD, gE, gF, lg, gG, gH int64
	var lh, al, gI, gJ, gK, gL, gM, gN, gO, gP, am, li, lj, gQ, a3, lk int64
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, gR, a4, lu, lv, lw, lx, ly int64
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, C, gS, gT int64
	var cv, gU, lM, lN, gV, a5, a6, D, a7, cw, lO, lP, cx, a8, gW, a9 int64
	var lQ, gX, gY, cy, gZ, g0, g1, g2, g3, cz, cA, lR int64
	var lS, lT float64
	_ = ks
	cB = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	base.MemoryFill(m, d+-52, cB, int32(48))
	m.StepsLeft = b - 1
	bb = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = gx
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bb
	m.StepsLeft = b - 1
	cC = Fn955(m)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cC
	x = -9999999
	*(*int64)(unsafe.Add(a, uint32(cC))) = x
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
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(ao)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(ao)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	bc = cB
	bd = l1
	be = l0
	f = E
	g = E
	h = E
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = be
	q = bd
	bf = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	e = base.I32_extend8_s(bg)
	v = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if v != 0 {
		goto R
	}
	if e == 0 {
		goto q
	}
	if bc&1 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 538, 8520162, l1, q)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
T:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ga == 0 {
		goto q
	}
	gb = ga
U:
	gc = 0
	cj = gb
	ck = y + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gc|base.B2i32(cj&255 == 0) != 0 {
		goto q
	}
	ah = ba
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = 15
	if ah == 0 {
		ai = gd
		goto x
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ge == 0 {
		ai = gd
		goto x
	}
	if base.I32_extend8_s(cj)&255 != ge {
		goto X
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = kY
x:
	switch ai - 23 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	if ai == 0 {
		aZ = ai
		goto r
	}
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 539, 8412126, l1, q)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	aZ = 1
r:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	gc = aZ
	cj = k0
	ck = ck + 1
	goto V
aa:
	m.StepsLeft = b
	return lc
a:
	m.StepsLeft = b
	return 0
y:
	y = y + 1
	q = gv
	bf = gw
	goto Q
z:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bc = gq
	bd = ld
	be = gr + 1
	f = gs
	g = gt
	h = gu
	goto P
b:
	gq = bc
	gr = j
	gs = k
	gt = l
	gu = n
	goto z
s:
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+184)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cu + gp
	if al == -9999999 {
		j = i
		k = f
		l = g
		n = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = al + gL
	j = i
	k = f
	l = g
	n = h
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lB = *(*int64)(unsafe.Add(a, uint32(w)+24))
	if lB == -9999999 {
		goto ab
	}
	a0 = w
ac:
	lF = *(*int64)(unsafe.Add(a, uint32(a0)+32))
	if lF == -9999999 {
		goto ad
	}
	a1 = a0
ae:
	lG = *(*int64)(unsafe.Add(a, uint32(a1)+40))
	if lG == -9999999 {
		goto af
	}
	aj = a1
ag:
	lH = *(*int64)(unsafe.Add(a, uint32(aj)+48))
	if lH != -9999999 {
		cl = aj
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+48)) = 0
	cl = aj
A:
	lI = *(*int64)(unsafe.Add(a, uint32(cl)))
	if lI != -9999999 {
		goto ah
	}
ai:
	if h == -9999999 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lJ = *(*int64)(unsafe.Add(a, uint32(a2)))
	if lJ != -9999999 {
		goto C
	}
	lK = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if lK != -9999999 {
		goto C
	}
	lL = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if lL == -9999999 {
		B = a2
		goto aj
	}
C:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 549, 8501033, l1, q)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = k6
aj:
	C = base.I64_extend_i32_s(h)
	if g == -9999999 {
		goto ak
	}
	gg = g
al:
	if f == -9999999 {
		goto am
	}
	gh = f
an:
	gS = 7
	gT = 1
	m.StepsLeft = b - 1
	cv = Fn940(m, C, gT, gT)
	a = m.M
	b = m.StepsLeft
	if 4 < cv {
		goto ao
	}
	gU = cv
ap:
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	gi = 0
	if base.B2i32(C&3 == 0) == gi {
		cn = gi
		goto D
	}
	lM = base.I64_rem_s(C, int64(100))
	if base.B2i32(lM == 0) == 0 {
		cn = 1
		goto D
	}
	lN = base.I64_rem_s(C, int64(400))
	cn = base.B2i32(lN == 0)
D:
	gV = 1
	gj = cn
	a5 = C + gV
	a6 = base.I64_extend_i32_s(gg)*gS + base.I64_extend_i32_s(gh) - gU - 7 + gV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < a6 {
		goto ar
	}
	a9 = a5 - 2
	*(*int64)(unsafe.Add(a, uint32(B))) = a9
	if base.B2i32(a9&3 == 0) == 0 {
		goto as
	}
	lQ = base.I64_rem_s(a9, int64(100))
	if base.B2i32(lQ == 0) == 0 {
		goto at
	}
	gX = base.I64_rem_s(a9, int64(400))
	k7 = base.B2i32(gX == 0)
	if gX == 0 {
		goto au
	}
	gY = 365
av:
	cr = k7
	cy = gY
E:
	gj = cr
	a5 = a5 - 1
	a6 = cy + a6
	goto aq
R:
	if e == 0 {
		gb = v
		goto U
	}
	if an != 0 {
		goto aw
	}
	o = bd
	i = be
ax:
	F = ba
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 15
	if F == 0 {
		bi = cE
		goto F
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cF == 0 {
		bi = cE
		goto F
	}
	if v&255 != cF {
		goto az
	}
	hd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bi = hd
F:
	switch bi {
	case 0:
		gq = 1
		gr = i
		gs = f
		gt = g
		gu = h
		goto z
	case 1:
		goto aA
	case 2, 3:
		goto aB
	case 4:
		goto aC
	default:
	case 6:
		goto aD
	case 7:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11, 12:
		goto aH
	case 13, 14:
		goto aI
	case 16:
		goto aJ
	case 17:
		goto aK
	case 18:
		goto aL
	case 19:
		goto aM
	case 20, 21:
		goto aN
	case 22:
		goto aO
	case 23:
		goto aP
	case 24:
		goto aQ
	case 25:
		goto aR
	case 26:
		goto aS
	case 27:
		goto aT
	case 28, 29:
		goto aU
	case 30, 31:
		goto aV
	case 32:
		goto aW
	case 33:
		goto aX
	case 34:
		goto aY
	case 36:
		goto aZ
	case 37:
		goto a0
	case 38:
		goto a1
	case 39:
		goto a2
	case 40:
		goto a3
	}
	if v != e {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	j = i
	k = f
	l = g
	n = h
	goto b
aw:
	bh = v & 255
	hb = base.B2i32(bh == an)
	if (bf|hb)&1 != 0 {
		goto a6
	}
a7:
	if v != e {
		goto a8
	}
a9:
	cD = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cD
	gv = cD
	gw = 0
	goto y
G:
	o = q
	i = y
	goto ax
ba:
	if bh == an {
		gv = q
		gw = 1
		goto y
	}
	goto G
a6:
	if bf&1 == 0 {
		goto ba
	}
	if an != bh {
		goto G
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 548, 8497188, l1, q)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto a9
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch bg - 43 {
	case 0, 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(ci)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 547, 8424622, l1, o)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aW:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	kN = Fn1013(m, d+-4, f5+68, f5, d+-56, kM)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f6)+56)) = kN
	kP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kP != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+192)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
aC:
	m.StepsLeft = b - 1
	lt = Fn1020(m, d+-4, 1)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ch = base.I32_wrap_i64(lt)
	if ch == -9999999 {
		goto be
	}
	if uint32(ch-8) <= 4294967288 {
		goto bf
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kL)+188)) = 1
bg:
	j = i
	k = ch
	l = g
	n = h
	goto b
aY:
	m.StepsLeft = b - 1
	ls = Fn1020(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	cg = base.I32_wrap_i64(ls)
	if cg == -9999999 {
		goto bh
	}
	if uint32(cg-54) <= 4294967242 {
		goto bi
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kH)+188)) = 1
bj:
	j = i
	k = f
	l = cg
	n = h
	goto b
a3:
	m.StepsLeft = b - 1
	lr = Fn1020(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	f4 = base.I32_wrap_i64(lr)
	if f4 == -9999999 {
		goto bk
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kD)+188)) = 1
	j = i
	k = f
	l = g
	n = f4
	goto b
aT:
	aV = o + 1
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	fP = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	fQ = 8558648
	fR = 19
	fS = fP & 255
	ky = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if base.B2i32(fS == ky)|0 == 0 {
		goto bm
	}
	fX = fQ
	cf = fR
bn:
	if cf == 0 {
		goto bo
	}
	fY = fX
	fZ = cf
bp:
	aX = fY
	f0 = fZ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if fP&255 == kA {
		goto br
	}
	f1 = 1
	f2 = f0 - f1
	if f2 != 0 {
		aX = aX + f1
		f0 = f2
		goto bq
	}
bo:
	f3 = 0
bs:
	if f3 == 0 {
		aV = aV + 1
		goto bl
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aG:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fN == 0 {
		goto bt
	}
	fO = i + 1
	if fN != e&255 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	j = fO
	k = f
	l = g
	n = h
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	j = i
	k = f
	l = g
	n = h
	goto b
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lk = *(*int64)(unsafe.Add(a, uint32(r)))
	if lk == -9999999 {
		goto bv
	}
bw:
	ll = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if ll == -9999999 {
		goto bx
	}
by:
	lm = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if lm == -9999999 {
		goto bz
	}
bA:
	ln = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if ln == -9999999 {
		goto bB
	}
bC:
	lo = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if lo == -9999999 {
		goto bD
	}
bE:
	lp = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if lp == -9999999 {
		goto bF
	}
bG:
	lq = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if lq == -9999999 {
		goto bH
	}
bI:
	j = i
	k = f
	l = g
	n = h
	goto b
aP:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 0
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = a3
	j = i
	k = f
	l = g
	n = h
	goto b
aS:
	if v != e {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	j = i
	k = f
	l = g
	n = h
	goto b
aA:
	ag = ba
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = 15
	if ag == 0 {
		cc = fL
		goto H
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fM == 0 {
		cc = fL
		goto H
	}
	if e&255 != fM {
		goto bL
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	cc = kt
H:
	if cc != 26 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o + 1
	j = i
	k = f
	l = g
	n = h
	goto b
aF:
	ki = 8558667
	kj = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if kj == e&255 {
		goto bN
	}
	fx = 12
	fy = 8558668
	fz = e & 255
	kk = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if base.B2i32(fz == kk)|0 == 0 {
		goto bO
	}
	fE = fy
	b8 = fx
bP:
	if b8 == 0 {
		goto bQ
	}
	b9 = fE
	ca = b8
I:
	aU = b9
	fF = ca
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e&255 == km {
		goto bS
	}
	fG = 1
	fH = fF - fG
	if fH != 0 {
		aU = aU + fG
		fF = fH
		goto bR
	}
bQ:
	fI = 0
bT:
	if fI == 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	am = Fn1022(m, d+-52, d+-4, 24)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fJ
	*(*int64)(unsafe.Add(a, uint32(p)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = am
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = ae
	kp = m.G0
	af = kp - 16
	m.G0 = af
	kq = *(*int32)(unsafe.Add(a, uint32(p)+216))
	switch kq - fJ {
	case 0, 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, p, am)
	a = m.M
	b = m.StepsLeft
J:
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(p)+212)) = fK
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fK
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = ae
	m.G0 = af + 16
	j = i
	k = f
	l = g
	n = h
	goto b
aZ:
	fv = d + -4
	ke = *(*int32)(unsafe.Add(a, uint32(fv)))
	A = ke
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aS == 9)|base.B2i32(aS == 32) != 0 {
		b5 = 1
		goto K
	}
	if aS != 194 {
		goto bZ
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if kh != 160 {
		goto c
	}
	b5 = 2
K:
	fw = b5 + A
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	A = fw
	goto bY
aL:
	j0 = 8558669
	j1 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if j1 == e&255 {
		goto b0
	}
	j2 = 8558670
	j3 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if j3 == e&255 {
		ac = j2
		ad = 10
		goto d
	}
	j4 = 8558671
	j5 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if j5 == e&255 {
		ac = j4
		ad = 9
		goto d
	}
	fi = 8
	fj = 8558672
	fk = e & 255
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(fk == j6)|0 == 0 {
		goto b1
	}
	fp = fj
	b4 = fi
b2:
	if b4 == 0 {
		goto b3
	}
	ac = fp
	ad = b4
d:
	aR = ac
	fq = ad
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if e&255 == j8 {
		goto b5
	}
	fr = 1
	fs = fq - fr
	if fs != 0 {
		aR = aR + fr
		fq = fs
		goto b4
	}
b3:
	ft = 0
b6:
	if ft == 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	gP = Fn1020(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if gP != -9999999 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 540, 8498333, l1, o)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aK:
	jM = 8558669
	jN = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if jN == e&255 {
		goto cb
	}
	jO = 8558670
	jP = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jP == e&255 {
		aa = jO
		ab = 10
		goto e
	}
	jQ = 8558671
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jR == e&255 {
		aa = jQ
		ab = 9
		goto e
	}
	e5 = 8
	e6 = 8558672
	e7 = e & 255
	jS = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(e7 == jS)|0 == 0 {
		goto cc
	}
	fc = e6
	b1 = e5
cd:
	if b1 == 0 {
		goto ce
	}
	aa = fc
	ab = b1
e:
	aP = aa
	fd = ab
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if e&255 == jU {
		goto cg
	}
	fe = 1
	ff = fd - fe
	if ff != 0 {
		aP = aP + fe
		fd = ff
		goto cf
	}
ce:
	fg = 0
ch:
	if fg == 0 {
		goto ci
	}
cj:
	m.StepsLeft = b - 1
	gO = Fn1020(m, d+-4, 6)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if gO != -9999999 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 533, 8498290, l1, o)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aR:
	jz = 8558669
	jA = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if jA == e&255 {
		goto cm
	}
	jB = 8558670
	jC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jC == e&255 {
		Y = jB
		Z = 10
		goto f
	}
	jD = 8558671
	jE = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jE == e&255 {
		Y = jD
		Z = 9
		goto f
	}
	eS = 8
	eT = 8558672
	eU = e & 255
	jF = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(eU == jF)|0 == 0 {
		goto cn
	}
	eZ = eT
	bY = eS
co:
	if bY == 0 {
		goto cp
	}
	Y = eZ
	Z = bY
f:
	aN = Y
	e0 = Z
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if e&255 == jH {
		goto cr
	}
	e1 = 1
	e2 = e0 - e1
	if e2 != 0 {
		aN = aN + e1
		e0 = e2
		goto cq
	}
cp:
	e3 = 0
cs:
	if e3 == 0 {
		goto ct
	}
cu:
	m.StepsLeft = b - 1
	gN = Fn1021(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if gN != -9999999 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 532, 8498378, l1, o)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aM:
	jm = 8558669
	jn = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if jn == e&255 {
		goto cx
	}
	jo = 8558670
	jp = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jp == e&255 {
		W = jo
		X = 10
		goto g
	}
	jq = 8558671
	jr = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jr == e&255 {
		W = jq
		X = 9
		goto g
	}
	eF = 8
	eG = 8558672
	eH = e & 255
	js = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(eH == js)|0 == 0 {
		goto cy
	}
	eM = eG
	bV = eF
cz:
	if bV == 0 {
		goto cA
	}
	W = eM
	X = bV
g:
	aL = W
	eN = X
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if e&255 == ju {
		goto cC
	}
	eO = 1
	eP = eN - eO
	if eP != 0 {
		aL = aL + eO
		eN = eP
		goto cB
	}
cA:
	eQ = 0
cD:
	if eQ == 0 {
		goto cE
	}
cF:
	m.StepsLeft = b - 1
	gM = Fn1021(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if gM != -9999999 {
		goto cG
	}
cH:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 531, 8498197, l1, o)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aJ:
	em = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gH = *(*int64)(unsafe.Add(a, uint32(em)+24))
	if gH == -9999999 {
		goto cI
	}
	bL = em
	al = gH
cJ:
	bM = 0
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = o + bM
	bN = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	eo = bN & 255
	if eo == 0 {
		goto t
	}
	ep = 8445940
	eq = 5
	er = bN & 255
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(er == jg)|0 == 0 {
		goto cL
	}
	ew = ep
	bQ = eq
cM:
	if bQ == 0 {
		goto cN
	}
	ex = ew
	ey = bQ
cO:
	aI = ex
	ez = ey
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bN&255 == ji {
		goto cQ
	}
	eA = 1
	eB = ez - eA
	if eB != 0 {
		aI = aI + eA
		ez = eB
		goto cP
	}
cN:
	eC = 0
cR:
	if eC == 0 {
		goto cS
	}
	if al == 12 {
		goto cT
	}
	gI = 0
cU:
	gJ = 12
	if al != gJ {
		goto cV
	}
	gK = 0
cW:
	if eo|32 == 97 {
		goto cX
	}
	gL = gK
cY:
	aJ = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aJ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bR != 46 {
		goto cZ
	}
	eE = V + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if jj|32 != 109 {
		goto t
	}
	bS = V + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bS
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if jk == 46 {
		cu = bS
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 530, 8497968, l1, o)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
aI:
	i1 = 8558669
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if i2 == e&255 {
		goto c0
	}
	i3 = 8558670
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if i4 == e&255 {
		T = i3
		U = 10
		goto h
	}
	i5 = 8558671
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if i6 == e&255 {
		T = i5
		U = 9
		goto h
	}
	ea = 8
	eb = 8558672
	ec = e & 255
	i7 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(ec == i7)|0 == 0 {
		goto c1
	}
	eh = eb
	bK = ea
c2:
	if bK == 0 {
		goto c3
	}
	T = eh
	U = bK
h:
	aG = T
	ei = U
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e&255 == i9 {
		goto c5
	}
	ej = 1
	ek = ei - ej
	if ek != 0 {
		aG = aG + ej
		ei = ek
		goto c4
	}
c3:
	el = 0
c6:
	if el == 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	gG = Fn1020(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jc)+24)) = gG
	if gG == -9999999 {
		goto c9
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(je)+184)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
aH:
	iN = 8558669
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if iO == e&255 {
		goto da
	}
	iP = 8558670
	iQ = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if iQ == e&255 {
		R = iP
		S = 10
		goto i
	}
	iR = 8558671
	iS = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if iS == e&255 {
		R = iR
		S = 9
		goto i
	}
	dX = 8
	dY = 8558672
	dZ = e & 255
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(dZ == iT)|0 == 0 {
		goto db
	}
	d4 = dY
	bH = dX
dc:
	if bH == 0 {
		goto dd
	}
	R = d4
	S = bH
i:
	aE = R
	d5 = S
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if e&255 == iV {
		goto df
	}
	d6 = 1
	d7 = d5 - d6
	if d7 != 0 {
		aE = aE + d6
		d5 = d7
		goto de
	}
dd:
	d8 = 0
dg:
	if d8 == 0 {
		goto dh
	}
di:
	m.StepsLeft = b - 1
	gF = Fn1020(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iY)+24)) = gF
	if gF == -9999999 {
		goto dj
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lg = *(*int64)(unsafe.Add(a, uint32(d9)+24))
	if 13 <= lg {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d9)+184)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
a2:
	iD = 8558667
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if iE == e&255 {
		goto dl
	}
	dK = 12
	dL = 8558668
	dM = e & 255
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if base.B2i32(dM == iF)|0 == 0 {
		goto dm
	}
	dR = dL
	bC = dK
dn:
	if bC == 0 {
		goto do
	}
	bD = dR
	bE = bC
L:
	aC = bD
	dS = bE
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if e&255 == iH {
		goto dq
	}
	dT = 1
	dU = dS - dT
	if dU != 0 {
		aC = aC + dT
		dS = dU
		goto dp
	}
do:
	dV = 0
dr:
	if dV == 0 {
		goto ds
	}
dt:
	dW = d + -52
	m.StepsLeft = b - 1
	gE = Fn1022(m, dW, d+-4, 19)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iK))) = gE
	if gE == -9999999 {
		goto du
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iM)+188)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
a1:
	ip = 8558669
	iq = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if iq == e&255 {
		goto dv
	}
	ir = 8558670
	is = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if is == e&255 {
		P = ir
		Q = 10
		goto j
	}
	it = 8558671
	iu = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if iu == e&255 {
		P = it
		Q = 9
		goto j
	}
	dy = 8
	dz = 8558672
	dA = e & 255
	iv = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(dA == iv)|0 == 0 {
		goto dw
	}
	dF = dz
	bz = dy
dx:
	if bz == 0 {
		goto dy
	}
	P = dF
	Q = bz
j:
	aA = P
	dG = Q
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if e&255 == ix {
		goto dA
	}
	dH = 1
	dI = dG - dH
	if dI != 0 {
		aA = aA + dH
		dG = dI
		goto dz
	}
dy:
	dJ = 0
dB:
	if dJ == 0 {
		goto dC
	}
dD:
	m.StepsLeft = b - 1
	gD = Fn1020(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iA))) = gD
	if gD == -9999999 {
		goto dE
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iC)+188)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ia = 8558669
	ib = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ib == e&255 {
		goto dF
	}
	ic = 8558670
	id = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if id == e&255 {
		N = ic
		O = 10
		goto k
	}
	ie = 8558671
	ig = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ig == e&255 {
		N = ie
		O = 9
		goto k
	}
	dm = 8
	dn = 8558672
	do = e & 255
	ih = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(do == ih)|0 == 0 {
		goto dG
	}
	dt = dn
	bw = dm
dH:
	if bw == 0 {
		goto dI
	}
	N = dt
	O = bw
k:
	ax = N
	du = O
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if e&255 == ij {
		goto dK
	}
	dv = 1
	dw = du - dv
	if dw != 0 {
		ax = ax + dv
		du = dw
		goto dJ
	}
dI:
	dx = 0
dL:
	if dx == 0 {
		goto dM
	}
dN:
	m.StepsLeft = b - 1
	gC = Fn1021(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(im))) = gC
	if gC == -9999999 {
		goto dO
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ay)+188)) = 1
	ak = *(*int64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(99 < ak)|base.B2i32(ak == -9999999) != 0 {
		j = i
		k = f
		l = g
		n = h
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < io {
		j = i
		k = f
		l = g
		n = h
		goto b
	}
	if ak <= 69 {
		goto dP
	}
	*(*int64)(unsafe.Add(a, uint32(ay))) = ak + 1900
	j = i
	k = f
	l = g
	n = h
	goto b
aV:
	m.StepsLeft = b - 1
	dk = Fn1029(m, d+-4)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if dk == 0 {
		goto dQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dl)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = base.I64_extend_i32_s(dk)
	j = i
	k = f
	l = g
	n = h
	goto b
aN:
	hU = 8558669
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if hV == e&255 {
		goto dR
	}
	hW = 8558670
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hX == e&255 {
		K = hW
		L = 10
		goto l
	}
	hY = 8558671
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if hZ == e&255 {
		K = hY
		L = 9
		goto l
	}
	c8 = 8
	c9 = 8558672
	da = e & 255
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(da == h0)|0 == 0 {
		goto dS
	}
	df = c9
	bt = c8
dT:
	if bt == 0 {
		goto dU
	}
	K = df
	L = bt
l:
	av = K
	dg = L
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if e&255 == h2 {
		goto dW
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		av = av + dh
		dg = di
		goto dV
	}
dU:
	dj = 0
dX:
	if dj == 0 {
		goto dY
	}
dZ:
	m.StepsLeft = b - 1
	gB = Fn1020(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(h5)+8)) = gB
	if gB == -9999999 {
		goto d0
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h7)+188)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
aD:
	hE = 8558669
	hF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if hF == e&255 {
		goto d1
	}
	hG = 8558670
	hH = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hH == e&255 {
		I = hG
		J = 10
		goto m
	}
	hI = 8558671
	hJ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if hJ == e&255 {
		I = hI
		J = 9
		goto m
	}
	cW = 8
	cX = 8558672
	cY = e & 255
	hK = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(cY == hK)|0 == 0 {
		goto d2
	}
	c3 = cX
	bp = cW
d3:
	if bp == 0 {
		goto d4
	}
	I = c3
	J = bp
m:
	at = I
	c4 = J
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if e&255 == hM {
		goto d6
	}
	c5 = 1
	c6 = c4 - c5
	if c6 != 0 {
		at = at + c5
		c4 = c6
		goto d5
	}
d4:
	c7 = 0
d7:
	if c7 == 0 {
		goto d8
	}
d9:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	le = *(*int64)(unsafe.Add(a, uint32(hO)))
	if le == -9999999 {
		goto ea
	}
eb:
	m.StepsLeft = b - 1
	gz = Fn1020(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if gz == -9999999 {
		goto ec
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lf = *(*int64)(unsafe.Add(a, uint32(bq)))
	if lf == -9999999 {
		j = i
		k = f
		l = g
		n = h
		goto b
	}
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(bq)+188)) = 1
	hS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hS)+16)) = gz + gA
	hT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn951(m, hT)
	a = m.M
	b = m.StepsLeft
	j = i
	k = f
	l = g
	n = h
	goto b
aE:
	z = d + -4
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = hv - 9
	if int32(1)<<(uint(cU)%32)&8388639 != 0 {
		goto ed
	}
	cV = 0
ee:
	if cV != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	hw = Fn970(m, cT, 8499420)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hy = Fn970(m, hx, 8496761)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hA = Fn970(m, hz, 8401810)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto u
	}
	hB = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hC = Fn970(m, hB, 8468769)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto M
	}
u:
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hD + 2
M:
	j = i
	k = f
	l = g
	n = h
	goto b
aB:
	hh = 8558669
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if hi == e&255 {
		goto ef
	}
	hj = 8558670
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hk == e&255 {
		G = hj
		H = 10
		goto n
	}
	hl = 8558671
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if hm == e&255 {
		G = hl
		H = 9
		goto n
	}
	cH = 8
	cI = 8558672
	cJ = e & 255
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(cJ == hn)|0 == 0 {
		goto eg
	}
	cO = cI
	bm = cH
eh:
	if bm == 0 {
		goto ei
	}
	G = cO
	H = bm
n:
	ar = G
	cP = H
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if e&255 == hp {
		goto ek
	}
	cQ = 1
	cR = cP - cQ
	if cR != 0 {
		ar = ar + cQ
		cP = cR
		goto ej
	}
ei:
	cS = 0
el:
	if cS == 0 {
		goto em
	}
en:
	m.StepsLeft = b - 1
	gy = Fn1020(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hs)+16)) = gy
	if gy == -9999999 {
		goto eo
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hu)+188)) = 1
	j = i
	k = f
	l = g
	n = h
	goto b
aU:
	m.StepsLeft = b - 1
	cG = Fn1030(m, d+-4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if cG == 0 {
		goto ep
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(ap)+196)) = bj
	*(*int32)(unsafe.Add(a, uint32(ap)+168)) = bj
	hg = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+128)) = hg
	*(*int32)(unsafe.Add(a, uint32(ap)+132)) = bj
	j = i
	k = f
	l = g
	n = h
	goto b
az:
	F = F + 8
	goto ay
ep:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 520, 8497600, l1, o)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
ef:
	G = hh
	H = 11
	goto n
eg:
	aq = cI
	bk = cH
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aq)))
	cK = ho ^ cJ*16843009
	cL = -2139062144
	if (16843008-cK|cK)&cL != cL {
		G = aq
		H = bk
		goto n
	}
	cM = 4
	cN = aq + cM
	bl = bk - cM
	if 3 < uint32(bl) {
		aq = cN
		bk = bl
		goto eq
	}
	cO = cN
	bm = bl
	goto eh
ek:
	cS = ar
	goto el
em:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 521, 8497565, l1, o)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
ed:
	cV = base.B2i32(uint32(cU) <= 23)
	goto ee
d1:
	I = hE
	J = 11
	goto m
d2:
	as = cX
	bn = cW
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(as)))
	cZ = hL ^ cY*16843009
	c0 = -2139062144
	if (16843008-cZ|cZ)&c0 != c0 {
		I = as
		J = bn
		goto m
	}
	c1 = 4
	c2 = as + c1
	bo = bn - c1
	if 3 < uint32(bo) {
		as = c2
		bn = bo
		goto er
	}
	c3 = c2
	bp = bo
	goto d3
d6:
	c7 = at
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 529, 8497475, l1, o)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 522, 8497767, l1, o)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
dR:
	K = hU
	L = 11
	goto l
dS:
	au = c9
	br = c8
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(au)))
	db = h1 ^ da*16843009
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		K = au
		L = br
		goto l
	}
	dd = 4
	de = au + dd
	bs = br - dd
	if 3 < uint32(bs) {
		au = de
		br = bs
		goto es
	}
	df = de
	bt = bs
	goto dT
dW:
	dj = av
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 523, 8498125, l1, o)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
dQ:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 524, 8498162, l1, o)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
dF:
	N = ia
	O = 11
	goto k
dG:
	aw = dn
	bu = dm
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aw)))
	dp = ii ^ do*16843009
	dq = -2139062144
	if (16843008-dp|dp)&dq != dq {
		N = aw
		O = bu
		goto k
	}
	dr = 4
	ds = aw + dr
	bv = bu - dr
	if 3 < uint32(bv) {
		aw = ds
		bu = bv
		goto et
	}
	dt = ds
	bw = bv
	goto dH
dK:
	dx = ax
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 525, 8497849, l1, o)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
dP:
	*(*int64)(unsafe.Add(a, uint32(ay))) = ak + 2000
	j = i
	k = f
	l = g
	n = h
	goto b
dv:
	P = ip
	Q = 11
	goto j
dw:
	az = dz
	bx = dy
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = *(*int32)(unsafe.Add(a, uint32(az)))
	dB = iw ^ dA*16843009
	dC = -2139062144
	if (16843008-dB|dB)&dC != dC {
		P = az
		Q = bx
		goto j
	}
	dD = 4
	dE = az + dD
	by = bx - dD
	if 3 < uint32(by) {
		az = dE
		bx = by
		goto eu
	}
	dF = dE
	bz = by
	goto dx
dA:
	dJ = aA
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 526, 8497812, l1, o)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
dl:
	bD = iD
	bE = 13
	goto L
dm:
	aB = dL
	bA = dK
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aB)))
	dN = iG ^ dM*16843009
	dO = -2139062144
	if (16843008-dN|dN)&dO != dO {
		bD = aB
		bE = bA
		goto L
	}
	dP = 4
	dQ = aB + dP
	bB = bA - dP
	if 3 < uint32(bB) {
		aB = dQ
		bA = bB
		goto ev
	}
	dR = dQ
	bC = bB
	goto dn
dq:
	dV = aC
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto dt
du:
	m.StepsLeft = b - 1
	Fn1032(m, dW, 526, 8497885, l1, o)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
da:
	R = iN
	S = 11
	goto i
db:
	aD = dY
	bF = dX
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aD)))
	d0 = iU ^ dZ*16843009
	d1 = -2139062144
	if (16843008-d0|d0)&d1 != d1 {
		R = aD
		S = bF
		goto i
	}
	d2 = 4
	d3 = aD + d2
	bG = bF - d2
	if 3 < uint32(bG) {
		aD = d3
		bF = bG
		goto ew
	}
	d4 = d3
	bH = bG
	goto dc
df:
	d8 = aE
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto di
dj:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 527, 8497690, l1, o)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
dk:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 528, 8562548, l1, o)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
c0:
	T = i1
	U = 11
	goto h
c1:
	aF = eb
	bI = ea
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ed = i8 ^ ec*16843009
	ee = -2139062144
	if (16843008-ed|ed)&ee != ee {
		T = aF
		U = bI
		goto h
	}
	ef = 4
	eg = aF + ef
	bJ = bI - ef
	if 3 < uint32(bJ) {
		aF = eg
		bI = bJ
		goto ex
	}
	eh = eg
	bK = bJ
	goto c2
c5:
	el = aG
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 527, 8497690, l1, o)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
cI:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 529, 8497423, l1, o)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lh = *(*int64)(unsafe.Add(a, uint32(en)+24))
	bL = en
	al = lh
	goto cJ
cL:
	aH = ep
	bO = eq
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aH)))
	es = jh ^ er*16843009
	et = -2139062144
	if (16843008-es|es)&et != et {
		ex = aH
		ey = bO
		goto cO
	}
	eu = 4
	ev = aH + eu
	bP = bO - eu
	if 3 < uint32(bP) {
		aH = ev
		bO = bP
		goto ey
	}
	ew = ev
	bQ = bP
	goto cM
cQ:
	eC = aI
	goto cR
cS:
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V + eD
	bM = bM + eD
	goto cK
cT:
	gI = -12
	goto cU
cV:
	gK = gJ
	goto cW
cX:
	gL = gI
	goto cY
cZ:
	if bR == 109 {
		cu = aJ
		goto s
	}
	if bR != 77 {
		goto t
	}
	cu = aJ
	goto s
cx:
	W = jm
	X = 11
	goto g
cy:
	aK = eG
	bT = eF
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aK)))
	eI = jt ^ eH*16843009
	eJ = -2139062144
	if (16843008-eI|eI)&eJ != eJ {
		W = aK
		X = bT
		goto g
	}
	eK = 4
	eL = aK + eK
	bU = bT - eK
	if 3 < uint32(bU) {
		aK = eL
		bT = bU
		goto ez
	}
	eM = eL
	bV = bU
	goto cz
cC:
	eQ = aL
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto cF
eA:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eR)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(eR)+32)) = gM
	j = i
	k = f
	l = g
	n = h
	goto b
cG:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jx == 2 {
		goto eA
	}
	goto cH
cm:
	Y = jz
	Z = 11
	goto f
cn:
	aM = eT
	bW = eS
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aM)))
	eV = jG ^ eU*16843009
	eW = -2139062144
	if (16843008-eV|eV)&eW != eW {
		Y = aM
		Z = bW
		goto f
	}
	eX = 4
	eY = aM + eX
	bX = bW - eX
	if 3 < uint32(bX) {
		aM = eY
		bW = bX
		goto eB
	}
	eZ = eY
	bY = bX
	goto co
cr:
	e3 = aN
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto cu
eC:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e4)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(e4)+40)) = gN
	j = i
	k = f
	l = g
	n = h
	goto b
cv:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jK == 2 {
		goto eC
	}
	goto cw
cb:
	aa = jM
	ab = 11
	goto e
cc:
	aO = e6
	bZ = e5
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aO)))
	e8 = jT ^ e7*16843009
	e9 = -2139062144
	if (16843008-e8|e8)&e9 != e9 {
		aa = aO
		ab = bZ
		goto e
	}
	fa = 4
	fb = aO + fa
	b0 = bZ - fa
	if 3 < uint32(b0) {
		aO = fb
		bZ = b0
		goto eD
	}
	fc = fb
	b1 = b0
	goto cd
cg:
	fg = aP
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto cj
eE:
	m.StepsLeft = b - 1
	lS = Fn6328(m, float64(10), base.F64_convert_i32_s(6-fh))
	a = m.M
	b = m.StepsLeft
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jZ)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(lS, base.F64_convert_i64_s(gO)))
	j = i
	k = f
	l = g
	n = h
	goto b
ck:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fh = jX - o
	if 0 < fh {
		goto eE
	}
	goto cl
b0:
	ac = j0
	ad = 11
	goto d
b1:
	aQ = fj
	b2 = fi
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fl = j7 ^ fk*16843009
	fm = -2139062144
	if (16843008-fl|fl)&fm != fm {
		ac = aQ
		ad = b2
		goto d
	}
	fn = 4
	fo = aQ + fn
	b3 = b2 - fn
	if 3 < uint32(b3) {
		aQ = fo
		b2 = b3
		goto eF
	}
	fp = fo
	b4 = b3
	goto b2
b5:
	ft = aR
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto b8
eG:
	m.StepsLeft = b - 1
	lT = Fn6328(m, float64(10), base.F64_convert_i32_s(3-fu))
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(kd)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(lT, base.F64_convert_i64_s(gP)), float64(1000)))
	j = i
	k = f
	l = g
	n = h
	goto b
b9:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fu = kb - o
	if 0 < fu {
		goto eG
	}
	goto ca
eH:
	j = i
	k = f
	l = g
	n = h
	goto b
c:
	goto eH
bZ:
	if aS != 226 {
		goto c
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if kf != 128 {
		goto c
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if kg != 175 {
		goto c
	}
	b5 = 3
	goto K
bN:
	b9 = ki
	ca = 13
	goto I
bO:
	aT = fy
	b6 = fx
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aT)))
	fA = kl ^ fz*16843009
	fB = -2139062144
	if (16843008-fA|fA)&fB != fB {
		b9 = aT
		ca = b6
		goto I
	}
	fC = 4
	fD = aT + fC
	b7 = b6 - fC
	if 3 < uint32(b7) {
		aT = fD
		b6 = b7
		goto eI
	}
	fE = fD
	b8 = b7
	goto bP
bS:
	fI = aU
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 519, 8566513, l1, o)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto bV
bX:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cb
	kr = *(*int32)(unsafe.Add(a, uint32(p)+64))
	m.StepsLeft = b - 1
	ks = Fn932(m, am, kr, af+12, cb, cb)
	a = m.M
	b = m.StepsLeft
	li = *(*int64)(unsafe.Add(a, uint32(p)+176))
	lj = int64(*(*int32)(unsafe.Add(a, uint32(af)+12)))
	m.StepsLeft = b - 1
	Fn935(m, p, li+lj)
	a = m.M
	b = m.StepsLeft
	goto J
bW:
	m.StepsLeft = b - 1
	Fn935(m, p, base.I64_extend_i32_s(int32(0))+(am+base.I64_extend_i32_s(ae)))
	a = m.M
	b = m.StepsLeft
	goto J
bL:
	ag = ag + 8
	goto bK
bM:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 534, 8498416, l1, o)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
bJ:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 534, 8497998, l1, o)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	goto by
bz:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	goto bG
bH:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	goto bI
bt:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 535, 8503520, l1, o)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
bu:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 536, 8497726, l1, o)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	j = fO
	k = f
	l = g
	n = h
	goto b
bm:
	aW = fQ
	cd = fR
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aW)))
	fT = kz ^ fS*16843009
	fU = -2139062144
	if (16843008-fT|fT)&fU != fU {
		fY = aW
		fZ = cd
		goto bp
	}
	fV = 4
	fW = aW + fV
	ce = cd - fV
	if 3 < uint32(ce) {
		aW = fW
		cd = ce
		goto eJ
	}
	fX = fW
	cf = ce
	goto bn
br:
	f3 = aX
	goto bs
bk:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 541, 8497927, l1, o)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = -9999999
	goto b
bh:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 542, 8498085, l1, o)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	j = i
	k = f
	l = -9999999
	n = h
	goto b
bi:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 543, 8561733, l1, o)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto bj
be:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 544, 8498039, l1, o)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	j = i
	k = -9999999
	l = g
	n = h
	goto b
bf:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 545, 8559920, l1, o)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto bg
bd:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 514, 8481667, l1, o)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	j = i
	k = f
	l = g
	n = h
	goto b
N:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+68)) = f8
	*(*int64)(unsafe.Add(a, uint32(ci)+212)) = 4294967297
	m.StepsLeft = b - 1
	kT = Fn6377(m, o+1, f8, 10)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f9)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(f9)+56)) = kT * f7
	j = i
	k = f
	l = g
	n = h
	goto b
eK:
	f7 = -60
	goto N
bb:
	aY = o + 1
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aY
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if uint32((kR-48)&255) < 10 {
		aY = aY + 1
		goto eL
	}
	switch bg - 43 {
	case 0:
		f7 = 60
		goto N
	default:
		goto bc
	case 2:
		goto eK
	}
a4:
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 537, 8469351, l1, o)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto a5
S:
	m.StepsLeft = b - 1
	Fn1035(m, d+-52, 282, 8520162, l1, q)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto T
Z:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lu = *(*int64)(unsafe.Add(a, uint32(s)))
	if lu == -9999999 {
		goto eM
	}
eN:
	lv = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if lv == -9999999 {
		goto eO
	}
eP:
	lw = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if lw == -9999999 {
		goto eQ
	}
eR:
	lx = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if lx == -9999999 {
		goto eS
	}
eT:
	ly = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if ly == -9999999 {
		goto eU
	}
eV:
	lz = *(*int64)(unsafe.Add(a, uint32(s)+40))
	if lz == -9999999 {
		goto eW
	}
eX:
	lA = *(*int64)(unsafe.Add(a, uint32(s)+48))
	if lA == -9999999 {
		goto eY
	}
eZ:
	aZ = 0
	goto r
Y:
	gf = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = gf
	gR = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gR
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gR
	*(*int64)(unsafe.Add(a, uint32(u))) = 1970
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = a4
	aZ = gf
	goto r
X:
	ah = ah + 8
	goto W
eM:
	*(*int64)(unsafe.Add(a, uint32(s))) = 1970
	goto eN
eO:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
	goto eP
eQ:
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
	goto eR
eS:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	goto eT
eU:
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	goto eV
eW:
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto eX
eY:
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 0
	goto eZ
ab:
	lC = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if lC != -9999999 {
		goto O
	}
	lD = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if lD != -9999999 {
		goto O
	}
	lE = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if lE == -9999999 {
		cl = w
		goto A
	}
O:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = k1
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(a0)+32)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a1 = k2
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(a1)+40)) = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aj = k3
	goto ag
v:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gZ = *(*int64)(unsafe.Add(a, uint32(cs)+24))
	if gZ == -9999999 {
		goto o
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(cs)+32))
	if g0 == -9999999 {
		goto o
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(cs)+40))
	if g1 == -9999999 {
		goto o
	}
	g2 = 60
	if base.B2i32(uint64(gZ) < 24)&base.B2i32(uint64(g0) < uint64(g2))&base.B2i32(uint64(g1) < uint64(g2)) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1035(m, d+-52, 258, 8499896, l1, q)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
o:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int64)(unsafe.Add(a, uint32(ct)))
	if g3 == -9999999 {
		goto p
	}
	cz = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	if cz == -9999999 {
		goto p
	}
	cA = *(*int64)(unsafe.Add(a, uint32(ct)+16))
	if cA == -9999999 {
		goto p
	}
	if base.B2i32(uint64(cz-13) < 18446744073709551604)|base.B2i32(cA <= 0) != 0 {
		goto e0
	}
	m.StepsLeft = b - 1
	lR = Fn944(m, g3, cz)
	a = m.M
	b = m.StepsLeft
	gm = base.B2i32(cA <= lR)
e1:
	if gm != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1035(m, d+-52, 259, 8499868, l1, q)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
p:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn965(m, gn)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
e3:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c - -64
	goto aa
B:
	gl = -9999999
	if base.B2i32(g == gl)&base.B2i32(f == gl) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1035(m, d+-52, 259, 8499868, l1, q)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto v
ah:
	cm = -9999999
	if base.B2i32(base.B2i32(g != cm)|base.B2i32(h != cm) == 0)&base.B2i32(f == cm) != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1032(m, d+-52, 549, 8501033, l1, q)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto ai
ak:
	gg = 1
	goto al
am:
	gh = 1
	goto an
ao:
	gU = cv - gS
	goto ap
ar:
	co = gj
	D = a5
	a7 = a6
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co&1 != 0 {
		goto e5
	}
	cw = 365
e6:
	if cw < a7 {
		goto e7
	}
	if co&1 != 0 {
		goto e8
	}
	gk = 9024340
e9:
	cp = gk
	cx = 1
	a8 = a7
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cx
	gW = int64(*(*int32)(unsafe.Add(a, uint32(cp))))
	if gW < a8 {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(B+16))) = a8
	goto v
w:
	co = cq
	D = D + 1
	a7 = a7 - cw
	goto e4
e5:
	cw = 366
	goto e6
e7:
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	if base.B2i32(D&3 == 0) == 0 {
		goto fc
	}
	lO = base.I64_rem_s(D, int64(100))
	if base.B2i32(lO == 0) == 0 {
		goto fd
	}
	lP = base.I64_rem_s(D, int64(400))
	cq = base.B2i32(lP == 0)
	goto w
fc:
	cq = 0
	goto w
fd:
	cq = 1
	goto w
e8:
	gk = 9024276
	goto e9
fb:
	cp = cp + 4
	cx = cx + 1
	a8 = a8 - gW
	goto fa
as:
	cr = 0
	cy = 365
	goto E
at:
	cr = 1
	cy = 366
	goto E
au:
	gY = 366
	goto av
e0:
	gm = 0
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn
	goto e3
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, gX, p, C, c0, gY, aG, gZ, g0, c1, c2, g1, P, aH, g2, g3 int32
	var c3, c4, g4, ac, c5, c6, c7, ad, g5, g6, c8, g7, g8, g9, Q, aI int32
	var ha, hb, c9, da, hc, D, aJ, hd, he, db, dc, hf, G, hg, dd, de int32
	var df, hh, H, hi, dg, dh, di, hj, dj, dk, dl, aK, aL, aM, I, J int32
	var K, L, hk, aN, aO, dm, hl, aP, hm, dn, do, dp, hn, aQ, dq, ho int32
	var hp, hq, dr, h, e, f, g, aR, k, l, n, hr, hs, j, ds, ht int32
	var aS, aT, dt, hu, aU, hv, du, dv, dw, hw, aV, dx, hx, dy, dz, dA int32
	var aW, aX, aY, aZ, hy, hz, dB, dC, a0, hA, hB, hC, hD, dD, hE, a1 int32
	var dE, dF, a2, a3, a4, a5, hF, hG, dG, dH, a6, hH, a7, ae, dI, a8 int32
	var a9, ba, bb, hI, hJ, dJ, dK, bc, dL, hK, dM, dN, hL, dO, hM, hN int32
	var R, hO, hP, hQ, hR, S, hS, hT, hU, hV, dP, dQ, bd, be, bf, bg int32
	var hW, hX, dR, dS, bh, hY, hZ, h0, af, ag, dT, bi, bj, bk, bl, h1 int32
	var h2, dU, dV, bm, h3, h4, dW, dX, bn, bo, bp, bq, h5, h6, dY, dZ int32
	var br, h7, bs, d0, d1, bt, bu, bv, bw, h8, h9, d2, d3, bx, ia, ib int32
	var d4, ic, d5, id, ie, T, ig, ih, ii, ij, by, bz, d6, ik, bA, il int32
	var d7, d8, d9, im, bB, ea, in, io, ip, q, r, s, t, u, v, o int32
	var w, x, y, bC, bD, bE, bF, ah, eb, ec, ed, iq, c, ee, ir, is int32
	var ai, it, ef, iu, eg, iv, eh, iw, ei, ix, ej, iy, ek, iz, el, iA int32
	var em, bG, bH, en, iB, bI, iC, eo, ep, eq, iD, bJ, er, iE, es, iF int32
	var et, iG, eu, bK, bL, ev, iH, bM, iI, ew, ex, ey, iJ, bN, ez, iK int32
	var eA, bO, bP, eB, iL, bQ, iM, eC, eD, eE, iN, bR, eF, iO, iP, eG int32
	var eH, eI, bS, bT, bU, bV, iQ, iR, eJ, eK, bW, iS, bX, eL, eM, bY int32
	var bZ, b0, b1, iT, iU, eN, eO, b2, iV, eP, eQ, eR, b3, b4, b5, b6 int32
	var iW, iX, eS, eT, b7, b8, b9, ca, eU, iY, cb, iZ, eV, eW, eX, i0 int32
	var cc, eY, i1, i2, eZ, e0, i3, i4, aj, i5, e1, e2, i6, i7, ak, al int32
	var i8, i9, e3, ja, e4, e5, e6, cd, jb, jc, jd, e7, je, ce, e8, e9 int32
	var fa, jf, jg, am, jh, fb, fc, ji, jj, an, cf, jk, jl, fd, jm, fe int32
	var ff, fg, N, jn, jo, jp, jq, fh, jr, fi, fj, ao, O, js, ap, cg int32
	var fk, ch, jt, aq, ju, jv, fl, jw, fm, fn, fo, fp, jx, fq, jy, jz int32
	var fr, jA, ar, U, jB, jC, fs, jD, as, jE, at, jF, jG, E, jH, ft int32
	var fu, jI, ci, jJ, jK, fv, jL, fw, cj, jM, ck, jN, jO, fx, jP, cl int32
	var fy, fz, fA, jQ, V, jR, au, cm, fB, cn, jS, co, jT, jU, fC, jV int32
	var fD, fE, fF, fG, jW, fH, jX, jY, av, jZ, cp, fI, cq, j0, cr, j1 int32
	var j2, fJ, j3, fK, fL, W, fM, j4, fN, cs, fO, aw, ct, fP, fQ, j5 int32
	var cu, j6, j7, ax, fR, cv, fS, fT, j8, cw, cx, fU, cy, j9, ka, kb int32
	var fV, kc, fW, fX, kd, ke, cz, fY, cA, kf, cB, kg, kh, fZ, ki, ay int32
	var f0, f1, f2, kj, kk, f3, cC, cD, kl, km, kn, f4, ko, f5, f6, f7 int32
	var kp, kq, cE, f8, cF, f9, cG, kr, ks, ga, kt, ku, az, aA, gb, gc int32
	var gd, kv, cH, cI, kw, kx, ge, ky, gf, gg, gh, kz, cJ, gi, cK, kA int32
	var cL, kB, kC, gj, kD, gk, gl, gm, kE, cM, gn, cN, kF, cO, kG, kH int32
	var gp, kI, cP, gq, gr, gs, kJ, kK, aB, kL, gt, cQ, gu, cR, kM, kN int32
	var gv, kO, kP, aC, aD, gw, gx, gy, kQ, cS, cT, kR, kS, gz, kT, gA int32
	var gB, gC, gD, F, kU, gE, cU, kV, cV, kW, kX, gF, kY, aE, cW, gG int32
	var gH, gI, gJ, aF, kZ, X, gK, k0, gL, k1, i, gM, z, A, B, gN int32
	var k2, gO, k3, gP, k4, gQ, k5, gR, k6, gS, k7, cX, cY, Y, Z, aa int32
	var ab, k8 int32
	var cZ, gT, k9, la, lb, lc, ld, gU, le, lf, lg, lh, li, lj int64
	var gV, gW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i3, i8, jc, jf, jk, jo, jN, jT, j1, ka, kg, km, kr, kw, kB, kG
	_, _, _ = kM, kR, kW
	d = 0
	gX = m.G0
	p = gX - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-8) <= 4294967288 {
		goto ah
	}
	aG = l0 + 48
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gZ == 6 {
		goto ai
	}
	c1 = 1
	m.StepsLeft = b - 1
	c2 = Fn678(m, aG, c1)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if c2 == 0 {
		cX = aG
		cY = c1
		goto l
	}
	P = c2
aj:
	if C == 1 {
		goto ak
	}
	aH = l0 - -64
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if g2 == 6 {
		goto al
	}
	c3 = 2
	m.StepsLeft = b - 1
	c4 = Fn678(m, aH, c3)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if c4 == 0 {
		cX = aH
		cY = c3
		goto l
	}
	ac = c4
am:
	if 3 <= uint32(C) {
		goto an
	}
	c5 = ac
	c6 = 1
	c7 = 0
ao:
	o = d
	w = c7
	x = d
	y = c5
	bC = d
	bD = d
	bE = c6
	bF = d
p:
	cZ = int64(*(*int32)(unsafe.Add(a, uint32(p)+44)))
	ah = 1
	eb = bC & ah
	ec = bF & ah
	ed = l2 ^ ah
	iq = m.G0
	c = iq - 112
	m.G0 = c
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ee
	gT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gT
	ir = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ir == ee {
		goto ap
	}
	ai = P + 16
	m.StepsLeft = b - 1
	it = Fn6388(m, ai, 8581094)
	a = m.M
	b = m.StepsLeft
	ef = it + ai
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if iu != 0 {
		goto aq
	}
	eg = 0
ar:
	if eg != 0 {
		goto as
	}
	if base.B2i32(y == 0)|ed != 0 {
		goto q
	}
	eh = y + 16
	m.StepsLeft = b - 1
	iw = Fn6388(m, eh, 8581095)
	a = m.M
	b = m.StepsLeft
	ei = iw + eh
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if ix != 0 {
		goto at
	}
	ej = 0
au:
	if ej == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn668(m, 2, 8576116, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = c + 112
	if i != 0 {
		goto av
	}
	gM = 3
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gM
	if bE != 0 {
		goto d
	}
	z = o
	A = w
	B = x
r:
	if A == 0 {
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if gN&64 != 0 {
		goto g
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(A)))
	gO = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto g
	}
	if gN&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4827(m, A)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
g:
	if B == 0 {
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gP&64 != 0 {
		goto h
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(B)))
	gQ = k4 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = gQ
	if gQ != 0 {
		goto h
	}
	if gP&128 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4827(m, B)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
h:
	if z == 0 {
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gR&64 != 0 {
		goto d
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(z)))
	gS = k6 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto d
	}
	if gR&128 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn4827(m, z)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
d:
	m.G0 = p + 48
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, Y, ab, 0, Z, aa)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto d
ah:
	c0 = 1
	m.StepsLeft = b - 1
	Fn660(m, c0, 7)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY == 0 {
		Y = c0
		Z = d
		aa = d
		ab = d
		goto e
	}
a:
	m.StepsLeft = b
	return
l:
	Y = 9
	Z = 4
	aa = cX
	ab = cY
	goto e
ai:
	g0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = g0
	goto aj
an:
	ad = l0 + 80
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch g5 - 4 {
	case 0:
		goto aA
	default:
	case 3:
		goto aB
	}
	c8 = 3
	m.StepsLeft = b - 1
	g7 = Fn685(m, ad, p+44, c8)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 != 0 {
		goto s
	}
	Y = 9
	Z = 8
	aa = ad
	ab = c8
	goto e
ak:
	c5 = d
	c6 = 1
	c7 = 0
	goto ao
al:
	g3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ac = g3
	goto am
t:
	if C == 3 {
		aK = d
		aL = d
		aM = d
		goto m
	}
	aI = l0 + 96
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ha == 6 {
		goto aC
	}
	c9 = 4
	m.StepsLeft = b - 1
	da = Fn678(m, aI, c9)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if da != 0 {
		D = da
		goto u
	}
	Y = 9
	Z = c9
	aa = aI
	ab = 4
	goto e
s:
	Q = 0
	goto t
aA:
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = g9
	goto s
aB:
	g6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	Q = g6
	goto t
f:
	if Q == 0 {
		goto aD
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(hk) {
		goto aE
	}
	hp = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dr = 0
	h = hq
	e = d
	f = I
	g = J
	aR = hp
	k = K
	l = L
	n = d
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		o = e
		w = f
		x = g
		y = ac
		bC = k
		bD = l
		bE = d
		bF = n
		goto p
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if hr&4 != 0 {
		goto aG
	}
	hs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = hs
	ds = h + 24
aH:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ht == 0 {
		q = e
		r = f
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	if j == 0 {
		goto aI
	}
	dy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dy == 7 {
		goto aJ
	}
	a1 = dy
aK:
	if a1 == 4 {
		goto aL
	}
	a7 = a1
aM:
	if a7 != 6 {
		af = a7
		goto n
	}
	ae = j + 16
	dI = 8455265
	if ae == dI {
		goto aN
	}
	a8 = ae
	a9 = dI
	ba = 6
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == 0 {
		goto aP
	}
	bb = 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+uint32(_consts[14]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[14]))))
	if dJ == dK {
		a8 = a8 + bb
		a9 = a9 + bb
		ba = ba - bb
		goto aO
	}
	bc = dJ - dK
v:
	if bc != 0 {
		goto aQ
	}
	if g == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dL&64 != 0 {
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, uint32(g)))
	dM = hK - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto i
	}
	if dL&128 == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
i:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hR == 6 {
		goto aS
	}
	m.StepsLeft = b - 1
	hU = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	q = e
	r = f
	s = hU
	t = k
	u = l
	v = n
c:
	dr = j
	h = ds
	e = q
	f = r
	g = s
	aR = aR - 1
	k = t
	l = u
	n = v
	goto aF
m:
	I = aK
	J = aL
	K = aM
	L = 0
	goto f
u:
	if uint32(C) < 5 {
		aK = D
		aL = d
		aM = d
		goto m
	}
	aJ = l0 + 112
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if hd == 6 {
		goto aT
	}
	db = 5
	m.StepsLeft = b - 1
	dc = Fn678(m, aJ, db)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if dc == 0 {
		cX = aJ
		cY = db
		goto l
	}
	G = dc
aU:
	if C == 5 {
		I = D
		J = G
		K = d
		L = d
		goto f
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch hg - 2 {
	case 0:
		goto aV
	case 1:
		H = 1
		goto w
	default:
	}
	dd = 6
	de = l0 + 128
	m.StepsLeft = b - 1
	df = Fn682(m, de, dd)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if df == 2 {
		dj = 2
		dk = de
		dl = dd
		goto x
	}
	H = base.B2i32(df != 0)
w:
	if C != 7 {
		I = D
		J = G
		K = H
		L = d
		goto f
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	switch hi - 2 {
	case 0:
		aK = D
		aL = G
		aM = H
		goto m
	case 1:
		I = D
		J = G
		K = H
		L = 1
		goto f
	default:
	}
	dg = 7
	dh = l0 + 144
	m.StepsLeft = b - 1
	di = Fn682(m, dh, dg)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if di == 2 {
		dj = 2
		dk = dh
		dl = dg
		goto x
	}
	I = D
	J = G
	K = H
	L = base.B2i32(di != 0)
	goto f
aC:
	hb = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = hb
	goto u
aT:
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = he
	goto aU
x:
	Y = 9
	Z = dj
	aa = dk
	ab = dl
	goto e
aV:
	H = 0
	goto w
aD:
	o = d
	w = I
	x = J
	y = ac
	bC = K
	bD = L
	bE = 1
	bF = d
	goto p
aE:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[15]))
	if aO == aN {
		aQ = aN
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hl == 1 {
		dp = dm
		goto z
	}
	m.StepsLeft = b - 1
	aP = Fn3091(m, aO)
	a = m.M
	b = m.StepsLeft
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	switch hm - 1 {
	case 0:
		dp = aP
		goto z
	case 1:
		goto aW
	default:
		aQ = aN
	}
y:
	dq = aQ
aX:
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	m.StepsLeft = b - 1
	Fn4374(m, 8394120, p)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto d
z:
	hn = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	aQ = hn + 16
	goto y
aW:
	dn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if dn != 0 {
		goto aY
	}
	do = 8455274
aZ:
	dq = do
	goto aX
aY:
	do = dn + 16
	goto aZ
aG:
	j = dr
	ds = h + 16
	goto aH
aI:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	if aT == aS {
		aV = aS
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if hu == 1 {
		dw = dt
		goto B
	}
	m.StepsLeft = b - 1
	aU = Fn3091(m, aT)
	a = m.M
	b = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	switch hv - 1 {
	case 0:
		dw = aU
		goto B
	case 1:
		goto a0
	default:
		aV = aS
	}
A:
	dx = aV
a1:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dx
	m.StepsLeft = b - 1
	Fn4375(m, 8412543, p+16)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	z = e
	A = f
	B = g
	goto r
B:
	hw = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	aV = hw + 16
	goto A
a0:
	du = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if du != 0 {
		goto a2
	}
	dv = 8455274
a3:
	dx = dv
	goto a1
a2:
	dv = du + 16
	goto a3
aJ:
	dz = j + 16
	dA = 8425164
	if dz == dA {
		goto a4
	}
	aW = dz
	aX = dA
	aY = 7
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto a6
	}
	aZ = 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[14]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[14]))))
	if dB == dC {
		aW = aW + aZ
		aX = aX + aZ
		aY = aY - aZ
		goto a5
	}
	a0 = dB - dC
C:
	if a0 == 0 {
		goto a7
	}
	hE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = hE
	goto aK
a4:
	a0 = 0
	goto C
a6:
	a0 = 0
	goto C
a7:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hA == 4 {
		goto a8
	}
	m.StepsLeft = b - 1
	hC = Fn4559(m, h, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dD = hC
a9:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = dD
	q = e
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
a8:
	hB = *(*int32)(unsafe.Add(a, uint32(h)))
	dD = hB
	goto a9
ba:
	m.StepsLeft = b - 1
	io = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	q = e
	r = io
	s = g
	t = k
	u = l
	v = n
	goto c
n:
	if af != 8 {
		bs = af
		goto D
	}
	ag = j + 16
	dT = 8391880
	if ag == dT {
		goto bb
	}
	bi = ag
	bj = dT
	bk = 8
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto bd
	}
	bl = 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[14]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+uint32(_consts[14]))))
	if dU == dV {
		bi = bi + bl
		bj = bj + bl
		bk = bk - bl
		goto bc
	}
	bm = dU - dV
E:
	if bm == 0 {
		goto be
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dW != 8 {
		bs = dW
		goto D
	}
	dX = 8479855
	if ag == dX {
		goto bf
	}
	bn = ag
	bo = dX
	bp = 8
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		goto bh
	}
	bq = 1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+uint32(_consts[14]))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+uint32(_consts[14]))))
	if dY == dZ {
		bn = bn + bq
		bo = bo + bq
		bp = bp - bq
		goto bg
	}
	br = dY - dZ
F:
	if br == 0 {
		goto bi
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = h7
D:
	if bs != 11 {
		goto G
	}
	d0 = j + 16
	d1 = 8508558
	if d0 == d1 {
		goto bj
	}
	bt = d0
	bu = d1
	bv = 11
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 0 {
		goto bl
	}
	bw = 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[14]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[14]))))
	if d2 == d3 {
		bt = bt + bw
		bu = bu + bw
		bv = bv - bw
		goto bk
	}
	bx = d2 - d3
H:
	if bx != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	ia = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = k
	u = l
	v = ia
	goto c
aQ:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dP != 6 {
		af = dP
		goto n
	}
	dQ = 8482168
	if ae == dQ {
		goto bm
	}
	bd = ae
	be = dQ
	bf = 6
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto bo
	}
	bg = 1
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[14]))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+uint32(_consts[14]))))
	if dR == dS {
		bd = bd + bg
		be = be + bg
		bf = bf - bg
		goto bn
	}
	bh = dR - dS
I:
	if bh == 0 {
		goto bp
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = h0
	goto n
aR:
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto i
bq:
	if f == 0 {
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dN&64 != 0 {
		goto j
	}
	hL = *(*int32)(unsafe.Add(a, uint32(f)))
	dO = hL - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto j
	}
	if dN&128 != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
j:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hN != 6 {
		goto ba
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if hO&64 != 0 {
		q = e
		r = R
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = hP + 1
	q = e
	r = R
	s = g
	t = k
	u = l
	v = n
	goto c
aL:
	dE = j + 16
	dF = 8468609
	if dE == dF {
		goto bs
	}
	a2 = dE
	a3 = dF
	a4 = 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto bu
	}
	a5 = 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[14]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[14]))))
	if dG == dH {
		a2 = a2 + a5
		a3 = a3 + a5
		a4 = a4 - a5
		goto bt
	}
	a6 = dG - dH
J:
	if a6 == 0 {
		goto bq
	}
	hH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = hH
	goto aM
bs:
	a6 = 0
	goto J
bu:
	a6 = 0
	goto J
aN:
	bc = 0
	goto v
aP:
	bc = 0
	goto v
br:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto j
aS:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if hS&64 != 0 {
		q = e
		r = f
		s = S
		t = k
		u = l
		v = n
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = hT + 1
	q = e
	r = f
	s = S
	t = k
	u = l
	v = n
	goto c
bm:
	bh = 0
	goto I
bo:
	bh = 0
	goto I
bp:
	m.StepsLeft = b - 1
	hY = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = hY
	u = l
	v = n
	goto c
G:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	if bz == by {
		bB = by
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ik == 1 {
		d9 = d6
		goto L
	}
	m.StepsLeft = b - 1
	bA = Fn3091(m, bz)
	a = m.M
	b = m.StepsLeft
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	switch il - 1 {
	case 0:
		d9 = bA
		goto L
	case 1:
		goto bv
	default:
		bB = by
	}
K:
	ea = bB
bw:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ea
	m.StepsLeft = b - 1
	Fn4375(m, 8499838, p+32)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	z = e
	A = f
	B = g
	goto r
bi:
	if e == 0 {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d4&64 != 0 {
		goto k
	}
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	d5 = ic - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5
	if d5 != 0 {
		goto k
	}
	if d4&128 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
k:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ie == 6 {
		goto by
	}
	m.StepsLeft = b - 1
	ii = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	q = ii
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
bb:
	bm = 0
	goto E
bd:
	bm = 0
	goto E
be:
	m.StepsLeft = b - 1
	h3 = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = k
	u = h3
	v = n
	goto c
bf:
	br = 0
	goto F
bh:
	br = 0
	goto F
bj:
	bx = 0
	goto H
bl:
	bx = 0
	goto H
bx:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto k
by:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if ig&64 != 0 {
		q = T
		r = f
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ih + 1
	q = T
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
L:
	im = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	bB = im + 16
	goto K
bv:
	d7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if d7 != 0 {
		goto bz
	}
	d8 = 8455274
bA:
	ea = d8
	goto bw
bz:
	d8 = d7 + 16
	goto bA
ap:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	i = -1
	goto b
aq:
	eg = ef
	goto ar
as:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8576182, 0)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	i = -1
	goto b
q:
	if w == 0 {
		goto M
	}
	ek = w + 16
	m.StepsLeft = b - 1
	iz = Fn6388(m, ek, 8581095)
	a = m.M
	b = m.StepsLeft
	el = iz + ek
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if iA != 0 {
		goto bB
	}
	em = 0
bC:
	if em == 0 {
		goto M
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[15]))
	if bH == bG {
		bJ = bG
		goto N
	}
	en = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if iB == 1 {
		eq = en
		goto O
	}
	m.StepsLeft = b - 1
	bI = Fn3091(m, bH)
	a = m.M
	b = m.StepsLeft
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	switch iC - 1 {
	case 0:
		eq = bI
		goto O
	case 1:
		goto bD
	default:
		bJ = bG
	}
N:
	er = bJ
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = er
	m.StepsLeft = b - 1
	Fn4375(m, 8576096, c+48)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	i = -1
	goto b
at:
	ej = ei
	goto au
M:
	if x == 0 {
		goto P
	}
	es = x + 16
	m.StepsLeft = b - 1
	iF = Fn6388(m, es, 8581095)
	a = m.M
	b = m.StepsLeft
	et = iF + es
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if iG != 0 {
		goto bF
	}
	eu = 0
bG:
	if eu == 0 {
		goto P
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[15]))
	if bL == bK {
		bN = bK
		goto Q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if iH == 1 {
		ey = ev
		goto R
	}
	m.StepsLeft = b - 1
	bM = Fn3091(m, bL)
	a = m.M
	b = m.StepsLeft
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	switch iI - 1 {
	case 0:
		ey = bM
		goto R
	case 1:
		goto bH
	default:
		bN = bK
	}
Q:
	ez = bN
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ez
	m.StepsLeft = b - 1
	Fn4375(m, 8576008, c+32)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	i = -1
	goto b
bB:
	em = el
	goto bC
O:
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	bJ = iD + 16
	goto N
bD:
	eo = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if eo != 0 {
		goto bJ
	}
	ep = 8455274
bK:
	er = ep
	goto bE
bJ:
	ep = eo + 16
	goto bK
P:
	eA = 0
	if eb|base.B2i32(ec == eA) == eA {
		goto bL
	}
	if o == 0 {
		goto o
	}
	iP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iP == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if eG == 6 {
		goto bM
	}
	bX = eG
bN:
	if bX == 3 {
		goto bO
	}
	eP = bX
bP:
	if eP != 4 {
		b8 = 0
		goto S
	}
	eQ = o + 16
	eR = 8485009
	if eQ == eR {
		goto bQ
	}
	b3 = eQ
	b4 = eR
	b5 = 4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 0 {
		goto bS
	}
	b6 = 1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[14]))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[14]))))
	if eS == eT {
		b3 = b3 + b6
		b4 = b4 + b6
		b5 = b5 - b6
		goto bR
	}
	b7 = eS - eT
T:
	b8 = base.B2i32(b7 == 0)
S:
	if b8 != 0 {
		goto o
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[15]))
	if ca == b9 {
		cc = b9
		goto U
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if iY == 1 {
		eX = eU
		goto V
	}
	m.StepsLeft = b - 1
	cb = Fn3091(m, ca)
	a = m.M
	b = m.StepsLeft
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	switch iZ - 1 {
	case 0:
		eX = cb
		goto V
	case 1:
		goto bT
	default:
		cc = b9
	}
U:
	eY = cc
bU:
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	m.StepsLeft = b - 1
	Fn4375(m, 8577709, c)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i = -1
	goto b
bF:
	eu = et
	goto bG
R:
	iJ = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	bN = iJ + 16
	goto Q
bH:
	ew = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if ew != 0 {
		goto bV
	}
	ex = 8455274
bW:
	ez = ex
	goto bI
bV:
	ex = ew + 16
	goto bW
bL:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[15]))
	if bP == bO {
		bR = bO
		goto W
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if iL == 1 {
		eE = eB
		goto X
	}
	m.StepsLeft = b - 1
	bQ = Fn3091(m, bP)
	a = m.M
	b = m.StepsLeft
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch iM - 1 {
	case 0:
		eE = bQ
		goto X
	case 1:
		goto bX
	default:
		bR = bO
	}
W:
	eF = bR
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eF
	m.StepsLeft = b - 1
	Fn4375(m, 8449468, c+16)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	i = -1
	goto b
X:
	iN = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	bR = iN + 16
	goto W
bX:
	eC = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if eC != 0 {
		goto bZ
	}
	eD = 8455274
b0:
	eF = eD
	goto bY
bZ:
	eD = eC + 16
	goto b0
o:
	if y != 0 {
		goto b1
	}
b2:
	eZ = 12
	e0 = c + 56
	m.StepsLeft = b - 1
	i3 = Fn4905(m, e0, eZ, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	e1 = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = e1
	e2 = aj + i5
	i6 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e2)+24)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k9 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(e2)+16)) = k9
	ak = *(*int32)(unsafe.Add(a, uint32(P)+12))
	al = ak + e1
	if uint32(i7) <= uint32(al) {
		goto b3
	}
	e4 = aj
	e5 = eZ
b4:
	if ak != 0 {
		goto b5
	}
b6:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = al
	cd = ak + 70
	jb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jb) <= uint32(cd) {
		goto b7
	}
	ce = e6
	e8 = al
b8:
	base.MemoryCopy(m, ce+e8+16, int32(8563459), int32(58))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = cd
Y:
	if w == 0 {
		goto Z
	}
	ke = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ke == 0 {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cz == 0 {
		goto b9
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = fY + 7
	kf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cA) < uint32(kf) {
		ay = cA
		f0 = cz
		f1 = fY
		goto ca
	}
	cB = cA
cb:
	m.StepsLeft = b - 1
	kg = Fn4905(m, c+56, cB, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ki = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	ay = cB
	f0 = fZ
	f1 = ki
ca:
	f2 = f0 + f1
	kj = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(f2)+19)) = kj
	kk = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(f2)+16)) = kk
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = ay
	cC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cD = cC + ay
	kl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(kl) <= uint32(cD) {
		goto cc
	}
	f5 = ay
	f6 = f3
cd:
	if cC != 0 {
		goto ce
	}
cf:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kp)+12)) = cD
Z:
	if x == 0 {
		goto aa
	}
	kq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if kq == 0 {
		goto aa
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cE == 0 {
		goto cg
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = f8 + 9
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cF) < uint32(f9) {
		az = cE
		aA = cF
		gb = f9
		gc = f8
		goto ch
	}
	cG = cF
ci:
	m.StepsLeft = b - 1
	kr = Fn4905(m, c+56, cG, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kt = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+60))
	az = ga
	aA = cG
	gb = ku
	gc = kt
ch:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	gd = az + gc
	kv = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(gd)+24)) = uint8(kv)
	lf = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(gd)+16)) = lf
	cH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cI = cH + aA
	if uint32(gb) <= uint32(cI) {
		goto cj
	}
	gf = az
	gg = aA
ck:
	if cH != 0 {
		goto cl
	}
cm:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kz)+12)) = cI
aa:
	if eb != 0 {
		goto cn
	}
co:
	if bD&ah != 0 {
		goto cp
	}
cq:
	if o == 0 {
		goto cr
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kL == 0 {
		F = aB
		goto ab
	}
	if aB == 0 {
		goto cs
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	cQ = gt + 11
	gu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cQ) < uint32(gu) {
		aC = aB
		aD = cQ
		gw = gu
		gx = gt
		goto ct
	}
	cR = cQ
cu:
	m.StepsLeft = b - 1
	kM = Fn4905(m, c+56, cR, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kO = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	kP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aC = gv
	aD = cR
	gw = kP
	gx = kO
ct:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	gy = aC + gx
	kQ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(gy)+23)) = kQ
	lh = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(gy)+16)) = lh
	cS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = cS + aD
	if uint32(gw) <= uint32(cT) {
		goto cv
	}
	gA = aC
	gB = aD
cw:
	if cS != 0 {
		goto cx
	}
cy:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = cT
	F = gD
ab:
	if ec == 0 {
		goto cz
	}
	if F == 0 {
		goto cA
	}
	gE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cU = gE + 13
	kV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cU) < uint32(kV) {
		aE = F
		cW = cU
		gG = gE
		goto cB
	}
	cV = cU
cC:
	m.StepsLeft = b - 1
	kW = Fn4905(m, c+56, cV, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kY = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	aE = gF
	cW = cV
	gG = kY
cB:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cW
	gH = aE + gG
	li = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(gH)+21)) = li
	lj = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(gH)+16)) = lj
	gI = aE
	gJ = cW
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gI + 16
	m.StepsLeft = b - 1
	aF = Fn1332(m, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if gK&64 != 0 {
		i = aF
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(X)))
	gL = k0 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		i = aF
		goto b
	}
	if gK&128 != 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn4827(m, X)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	i = aF
	goto b
ac:
	b8 = 1
	goto S
bM:
	eH = o + 16
	eI = 8409399
	if eH == eI {
		goto cF
	}
	bS = eH
	bT = eI
	bU = 6
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU == 0 {
		goto cH
	}
	bV = 1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[14]))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[14]))))
	if eJ == eK {
		bS = bS + bV
		bT = bT + bV
		bU = bU - bV
		goto cG
	}
	bW = eJ - eK
ad:
	if bW == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bX = iS
	goto bN
cF:
	bW = 0
	goto ad
cH:
	bW = 0
	goto ad
bO:
	eL = o + 16
	eM = 8395420
	if eL == eM {
		goto cI
	}
	bY = eL
	bZ = eM
	b0 = 3
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 0 {
		goto cK
	}
	b1 = 1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+uint32(_consts[14]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+uint32(_consts[14]))))
	if eN == eO {
		bY = bY + b1
		bZ = bZ + b1
		b0 = b0 - b1
		goto cJ
	}
	b2 = eN - eO
ae:
	if b2 == 0 {
		goto ac
	}
	iV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eP = iV
	goto bP
cI:
	b2 = 0
	goto ae
cK:
	b2 = 0
	goto ae
bQ:
	b7 = 0
	goto T
bS:
	b7 = 0
	goto T
V:
	i0 = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	cc = i0 + 16
	goto U
bT:
	eV = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if eV != 0 {
		goto cL
	}
	eW = 8455274
cM:
	eY = eW
	goto bU
cL:
	eW = eV + 16
	goto cM
cN:
	e9 = 12
	fa = c + 56
	m.StepsLeft = b - 1
	jf = Fn4905(m, fa, e9, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jh = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fb = 12
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = fb
	fc = jh + am
	ji = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(fc)+24)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	la = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = la
	an = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cf = an + fb
	if uint32(jj) <= uint32(cf) {
		goto cO
	}
	fe = e9
	ff = am
cP:
	if an != 0 {
		goto cQ
	}
cR:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = cf
	N = an + 13
	jn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jn) <= uint32(N) {
		goto cS
	}
	fh = fg
cT:
	jr = 61
	*(*uint8)(unsafe.Add(a, uint32(N+fh+15))) = uint8(jr)
	fi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = N
	fj = y + 16
	ao = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ed != 0 {
		goto cU
	}
	as = N + ao
	jE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jE) <= uint32(as) {
		goto cV
	}
	ft = N
	fu = fi
cW:
	if ao != 0 {
		goto cX
	}
cY:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jI)+12)) = as
cZ:
	if cZ <= 0 {
		goto Y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ci != 0 {
		goto c0
	}
	ck = 10
c1:
	m.StepsLeft = b - 1
	jN = Fn4905(m, c+56, ck, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jP = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	cl = fx
	fy = ck
	fz = jP
c2:
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = fy
	fA = cl + fz
	jQ = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(fA)+24)) = uint16(jQ)
	lb = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fA)+16)) = lb
	m.StepsLeft = b - 1
	V = Fn1090(m, 8523727, 21, cZ, 0)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cm != 0 {
		goto c3
	}
	co = au
c4:
	m.StepsLeft = b - 1
	jT = Fn4905(m, c+56, co, 0)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jV = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = co
	fE = fC
	fF = jV
c5:
	if au != 0 {
		goto c6
	}
c7:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jW)+12)) = fD
	fH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if fH&64 != 0 {
		goto af
	}
	if fH&128 != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	Fn4827(m, V)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
af:
	jY = m.G0
	av = jY - 16
	m.G0 = av
	m.StepsLeft = b - 1
	jZ = Fn6225(m, av)
	a = m.M
	b = m.StepsLeft
	if jZ != 0 {
		goto c9
	}
	ld = *(*int64)(unsafe.Add(a, uint32(av)))
	gU = ld
da:
	m.G0 = av + 16
	gV = base.F64_convert_i64_s(cZ - gU)
	if base.F64_lt(gV, float64(0)) != 0 {
		goto db
	}
	gW = gV
dc:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cp == 0 {
		goto dd
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = fI + 10
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cq) < uint32(j0) {
		fK = cq
		fL = fI
		W = cp
		goto de
	}
	cr = cq
df:
	m.StepsLeft = b - 1
	j1 = Fn4905(m, c+56, cr, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j3 = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fK = cr
	fL = j3
	W = fJ
de:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = fK
	fM = fL + W
	j4 = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(fM)+24)) = uint16(j4)
	le = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(fM)+16)) = le
	fN = c + 111
	cs = base.I32_trunc_sat_f64_s(gW)
	if cs < 0 {
		goto dg
	}
	j7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(j7)
	ax = cs
	fR = fN
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = fR - 1
	fS = 10
	fT = base.I32_div_u_s(ax, fS)
	j8 = ax - fT*fS | 48
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(j8)
	if 9 < uint32(ax) {
		ax = fT
		fR = cv
		goto dh
	}
	cw = cv
di:
	cx = fN - cw
	fU = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cy = cx + fU
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(j9) <= uint32(cy) {
		goto dj
	}
	fW = fU
	fX = W
dk:
	if cx != 0 {
		goto dl
	}
dm:
	kd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = cy
	goto Y
b1:
	i2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if i2 != 0 {
		goto cN
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	i8 = Fn4905(m, e0, al, 0)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e4 = e3
	e5 = ja
	goto b4
b5:
	base.MemoryCopy(m, e4+e5+16, ai, ak)
	goto b6
b7:
	m.StepsLeft = b - 1
	jc = Fn4905(m, c+56, cd, 0)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	je = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	ce = e7
	e8 = je
	goto b8
cO:
	m.StepsLeft = b - 1
	jk = Fn4905(m, fa, cf, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jm = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = jm
	ff = fd
	goto cP
cQ:
	base.MemoryCopy(m, fe+ff+16, ai, an)
	goto cR
cS:
	m.StepsLeft = b - 1
	jo = Fn4905(m, c+56, N, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fh = jq
	goto cT
c0:
	fw = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = fw + 10
	jM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cj) < uint32(jM) {
		cl = ci
		fy = cj
		fz = fw
		goto c2
	}
	ck = cj
	goto c1
dn:
	if E == 0 {
		i = at
		goto b
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if jJ&64 != 0 {
		i = at
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(E)))
	fv = jK - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = fv
	if fv != 0 {
		i = at
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, E)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	i = at
	goto b
cU:
	m.StepsLeft = b - 1
	O = Fn833(m, fj, ao)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cg != 0 {
		goto do
	}
	aq = ap
dp:
	m.StepsLeft = b - 1
	ju = Fn4905(m, c+56, aq, 1)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if base.B2i32(ju == 0)|base.B2i32(aq == -1) != 0 {
		fq = 0
		goto dq
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jw = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fm = fl
	fn = aq
	fo = jw
dr:
	if ap != 0 {
		goto ds
	}
dt:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jx)+12)) = fn
	fq = 1
dq:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if jy&64 != 0 {
		goto ag
	}
	jz = *(*int32)(unsafe.Add(a, uint32(O)))
	fr = jz - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = fr
	if fr != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
ag:
	if fq != 0 {
		goto cZ
	}
	ar = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if U == 0 {
		i = ar
		goto b
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if jB&64 != 0 {
		i = ar
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(U)))
	fs = jC - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = fs
	if fs != 0 {
		i = ar
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, U)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	i = ar
	goto b
do:
	fk = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = fk + ap
	jt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ch) < uint32(jt) {
		fm = cg
		fn = ch
		fo = fk
		goto dr
	}
	aq = ch
	goto dp
ds:
	fp = 16
	base.MemoryCopy(m, fm+fo+fp, O+fp, ap)
	goto dt
cV:
	at = -1
	m.StepsLeft = b - 1
	jF = Fn4905(m, c+56, as, 1)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(jF == 0)|base.B2i32(as == -1) != 0 {
		goto dn
	}
	jH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ft = jH
	fu = E
	goto cW
cX:
	base.MemoryCopy(m, ft+fu+16, fj, ao)
	goto cY
c3:
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = fB + au
	jS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cn) < uint32(jS) {
		fD = cn
		fE = cm
		fF = fB
		goto c5
	}
	co = cn
	goto c4
c6:
	fG = 16
	base.MemoryCopy(m, fE+fF+fG, V+fG, au)
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn6405(m, V)
	a = m.M
	b = m.StepsLeft
	goto af
c9:
	m.StepsLeft = b - 1
	lc = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	gU = lc
	goto da
db:
	gW = float64(0)
	goto dc
dd:
	cr = 10
	goto df
dg:
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(fO)
	aw = fO - cs
	ct = c + 110
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 10
	fQ = base.I32_div_u_s(aw, fP)
	j5 = aw - fQ*fP | 48
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(j5)
	cu = ct - 1
	if 9 < uint32(aw) {
		aw = fQ
		ct = cu
		goto du
	}
	j6 = 45
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(j6)
	cw = cu
	goto di
dj:
	m.StepsLeft = b - 1
	ka = Fn4905(m, c+56, cy, 0)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kc = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fW = kc
	fX = fV
	goto dk
dl:
	base.MemoryCopy(m, fW+fX+16, cw, cx)
	goto dm
b9:
	cB = 7
	goto cb
cc:
	m.StepsLeft = b - 1
	km = Fn4905(m, c+56, cD, 0)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ko = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = ko
	f6 = f4
	goto cd
ce:
	f7 = 16
	base.MemoryCopy(m, f5+f6+f7, w+f7, cC)
	goto cf
cg:
	cG = 9
	goto ci
cj:
	m.StepsLeft = b - 1
	kw = Fn4905(m, c+56, cI, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ky = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	gf = ge
	gg = ky
	goto ck
cl:
	gh = 16
	base.MemoryCopy(m, gf+gg+gh, x+gh, cH)
	goto cm
cn:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cJ == 0 {
		goto dv
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = gi + 8
	kA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cK) < uint32(kA) {
		gk = cJ
		gl = cK
		gm = gi
		goto dw
	}
	cL = cK
dx:
	m.StepsLeft = b - 1
	kB = Fn4905(m, c+56, cL, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kD = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	gk = gj
	gl = cL
	gm = kD
dw:
	*(*int64)(unsafe.Add(a, uint32(gk+gm)+16)) = 7310034214939992123
	kE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kE)+12)) = gl
	goto co
dv:
	cL = 8
	goto dx
cp:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cM == 0 {
		goto dy
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = gn + 10
	kF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cN) < uint32(kF) {
		cP = cM
		gq = cN
		gr = gn
		goto dz
	}
	cO = cN
dA:
	m.StepsLeft = b - 1
	kG = Fn4905(m, c+56, cO, 0)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kI = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	cP = gp
	gq = cO
	gr = kI
dz:
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = gq
	gs = cP + gr
	kJ = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(gs)+24)) = uint16(kJ)
	lg = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(gs)+16)) = lg
	goto cq
dy:
	cO = 10
	goto dA
cr:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = kK
	goto ab
cs:
	cR = 11
	goto cu
cv:
	m.StepsLeft = b - 1
	kR = Fn4905(m, c+56, cT, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kT = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	gA = gz
	gB = kT
	goto cw
cx:
	gC = 16
	base.MemoryCopy(m, gA+gB+gC, o+gC, cS)
	goto cy
cz:
	kU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gI = F
	gJ = kU
	goto cD
cA:
	cV = 13
	goto cC
cE:
	m.StepsLeft = b - 1
	Fn6405(m, X)
	a = m.M
	b = m.StepsLeft
	i = aF
	goto b
av:
	gM = 2
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6405(m, A)
	a = m.M
	b = m.StepsLeft
	goto g
ay:
	m.StepsLeft = b - 1
	Fn6405(m, B)
	a = m.M
	b = m.StepsLeft
	goto h
az:
	m.StepsLeft = b - 1
	Fn6405(m, z)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, N, i, O, n, P, o, Q, c, R, j, S, k, T, y, l int32
	var U, p, e, z, A, B, C, q, D, E, F, r, G, H, V, g int32
	var d, f, W, I, s, t, u, v, X, Y, J, K, w, L, Z, aa int32
	var h int32
	x = 0
	N = m.G0
	i = N - 16
	m.G0 = i
	if l0 != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(b, _consts[32]))
	if n != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(b, _consts[33]))
	if o == 0 {
		h = x
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Q == 0 {
		h = x
		goto a
	}
	c = o
d:
	if c&3 == 0 {
		e = c
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if R == 0 {
		goto j
	}
	j = c + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if S == 0 {
		g = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if T == 0 {
		g = k
		goto c
	}
	y = 3
	l = c + y
	if l&y == 0 {
		e = l
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		g = l
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
b:
	z = e - 5
	A = e - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto k
	}
	F = C
	r = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V != 0 {
		F = H
		r = r + G
		goto l
	}
	g = H
c:
	d = g - c
m:
	f = -396
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto o
	}
	L = 0
	if l1 != 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = c
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8559528, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto p
	}
	h = L
a:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
f:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O != 0 {
		c = l0
		goto d
	}
	goto g
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if P != 0 {
		c = n
		goto d
	}
	goto i
j:
	d = 0
	goto m
q:
	aa = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[34])))
	h = aa
	goto a
o:
	W = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[35])))
	if W == d {
		goto r
	}
s:
	f = f + 12
	goto n
r:
	I = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[36])))
	if c == I {
		goto t
	}
	s = c
	t = I
	u = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto v
	}
	v = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[14]))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[14]))))
	if J == K {
		s = s + v
		t = t + v
		u = u - v
		goto u
	}
	w = J - K
e:
	if w == 0 {
		goto q
	}
	goto s
t:
	w = 0
	goto e
v:
	w = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
p:
	m.StepsLeft = a
	return 0
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dK, e, J, C, dL, bR, dM, bS, a1, dN, a2, aB, a3, a4, S int32
	var dO, a5, aC, ae, dP, dQ, bT, bU, af, bV, a6, ag, bW, bX, bY, aD int32
	var i, K, j, x, a7, c, k, t, T, aE, ah, bZ, a8, b0, aF, b1 int32
	var b2, a9, dR, aG, b3, b4, ai, b5, b6, b7, dS, aj, b8, b9, ca, ba int32
	var cb, bb, bc, cc, bd, cd, be, ak, ce, al, cf, bf, aH, cg, ch, bg int32
	var ci, am, cj, ck, bh, aI, cl, cm, L, U, bi, bj, cn, aJ, co, dT int32
	var bk, cp, cq, cr, dU, l, n, u, bl, cs, ct, cu, r, dV, dW, V int32
	var dX, cv, dY, W, dZ, aK, cw, cx, cy, cz, d0, d1, cA, d2, cB, d3 int32
	var g, s, d4, an, ao, ap, d5, cC, N, d6, d7, aq, d8, d9, ea, y int32
	var bm, d, o, v, X, aL, ar, cD, bn, cE, aM, cF, cG, bo, eb, aN int32
	var cH, cI, as, cJ, cK, cL, ec, at, cM, cN, cO, bp, cP, bq, br, cQ int32
	var bs, cR, bt, au, cS, av, cT, bu, aO, cU, cV, bv, cW, aw, cX, cY int32
	var bw, aP, cZ, c0, O, Y, bx, by, c1, aQ, c2, ed, bz, c3, c4, c5 int32
	var ee, p, q, w, bA, c6, c7, c8, bB, ef, bC, eg, aR, bD, eh, ei int32
	var ej, c9, ek, el, z, bE, em, en, f, da, aS, db, dc, dd, Z, bF int32
	var eo, A, aT, de, ep, df, B, bG, ax, D, dg, eq, er, es, et, eu int32
	var ev, ew, ex, F, dh, aa, ey, di, bH, ez, dj, bI, eA, dk, bJ, eB int32
	var dl, bK, eC, dm, bL, eD, dn, do, eE, dp, eF, eG, eH, eI, ab, dq int32
	var eJ, eK, eL, eM, dr, eN, eO, eP, G, aU, eQ, eR, ay, eS, ds, eT int32
	var az, eU, aV, dt, du, dv, dw, eV, eW, aW, bM, bN, eX, dx, eY, dy int32
	var eZ, e0, dz, dA, e1, e2, dB, e3, e4, dC, e5, e6, aA, aX, aY, bO int32
	var e7, dD, bP, dE, e8, H, e9, fa, h, aZ, dF, dG, dH, ac, a0, dI int32
	var dJ, ad, I, fb, P, Q, R, fc, fd, bQ int32
	E = 0
	dK = m.G0
	e = dK - 32
	m.G0 = e
	J = l3 & 48
	m.StepsLeft = b - 1
	C = Fn1250(m, l4, l6)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto g
	}
	if l2 == 0 {
		goto v
	}
	if l6|base.B2i32(uint32(C) < 9) == 0 {
		goto ai
	}
	if J == 16 {
		goto v
	}
	if uint32(C) < 9 {
		goto aj
	}
v:
	if J != 0 {
		goto ak
	}
	bS = 9209248
al:
	a2 = base.B2i32(uint32(C) < 2)
	aB = 1
	a3 = bS
	a4 = E
	S = 0
C:
	if l5 == 0 {
		goto am
	}
	a5 = E
an:
	if 64 <= uint32(l1) {
		goto ao
	}
	aC = 128
ap:
	m.StepsLeft = b - 1
	ae = Fn4884(m, aC&-8+24)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto g
	}
	if ae == 0 {
		goto aq
	}
	if C != 0 {
		goto ar
	}
	bT = 3
as:
	bU = l3 & 136
	if bU != 0 {
		goto at
	}
	af = 0
au:
	if C != 0 {
		goto av
	}
	bV = 8388622
aw:
	if bU != 0 {
		goto ax
	}
	a6 = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aC
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	bW = 1
	bX = 4
	bY = l3 & 128
	aD = ag
	i = ae
	K = aC
	j = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(l1) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j)+16)) = uint8(d3)
	bQ = i
D:
	m.G0 = e + 32
	m.StepsLeft = b
	return bQ
g:
	m.StepsLeft = b
	return 0
aj:
	if J == 48 {
		goto aB
	}
	a1 = 9147168
aC:
	if uint32(C) < 2 {
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[37])))
	a2 = E
	aB = E
	a3 = E
	a4 = a1
	S = dN
	goto C
ai:
	bR = 0
	m.StepsLeft = b - 1
	Fn6150(m, bR, 8, 8420242, bR)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto g
	}
	goto v
ak:
	bS = 9144000
	goto al
aB:
	a1 = 9147040
	goto aC
aD:
	a2 = 1
	aB = E
	a3 = E
	a4 = a1
	S = 0
	goto C
am:
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l3&48)>>2))+uint32(_consts[38])))
	a5 = dO
	goto an
aE:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8426675
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8567564, e)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if l1 < 0 {
		goto aE
	}
	aC = l1 << 1
	goto ap
aq:
	dQ = *(*int32)(unsafe.Add(a, _consts[39]))
	bQ = dQ
	goto D
ar:
	bT = 8
	goto as
at:
	af = bT
	goto au
av:
	bV = 8558349
	goto aw
ax:
	a6 = bV
	goto ay
m:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = fc
	i = P
	K = Q
	j = R
	goto az
n:
	if 2 <= uint32(I) {
		goto aF
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(g+j)+16)) = uint8(fb)
	P = g
	Q = s
	R = j + 1
	goto m
w:
	if bY == 0 {
		ad = ap
		I = ao
		goto n
	}
	if a2 != 0 {
		h = H
		goto x
	}
	if S != 0 {
		goto aG
	}
	if 125 < uint32(H) {
		ad = ap
		I = ao
		goto n
	}
	h = H
x:
	aZ = 1
	switch base.I32_rotl(J, int32(28)) {
	case 0:
		goto aH
	case 1, 2:
		goto aI
	case 3:
		goto aJ
	default:
		ac = aZ
	}
o:
	a0 = ac
E:
	if a0 != 0 {
		goto aK
	}
	dI = af
aL:
	if a0 != 0 {
		goto aM
	}
	dJ = a6
aN:
	ad = dJ
	I = dI
	goto n
s:
	if aA == 0 {
		H = aX
		goto w
	}
	bO = g + 16
	e7 = 38
	*(*uint8)(unsafe.Add(a, uint32(bO+j))) = uint8(e7)
	dD = j + 1
	bP = aY & 65535
	if bP != 0 {
		goto aO
	}
aP:
	dE = dD + bP
	e8 = 59
	*(*uint8)(unsafe.Add(a, uint32(bO+dE))) = uint8(e8)
	P = g
	Q = s
	R = dE + 1
	goto m
h:
	dC = g + j
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(dC)+20)) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = e6
	P = g
	Q = s
	R = j + 5
	goto m
y:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(dB)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(dB)+8)))
	aA = e3
	aX = N
	aY = e4
	goto s
t:
	e2 = *(*int32)(unsafe.Add(a, _consts[39]))
	bQ = e2
	goto D
F:
	m.StepsLeft = b - 1
	Fn4827(m, dA)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto g
	}
	goto t
z:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d4 == -1 {
		goto aQ
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r != 38 {
		goto aR
	}
	if l5 != 0 {
		goto h
	}
	z = l0 + an
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bE == 35 {
		goto aS
	}
	A = 0
	aT = bE
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 255
	if base.B2i32(25 < uint32((aT&-33-65)&de))&base.B2i32(10 <= uint32((aT-48)&de)) == 0 {
		goto aU
	}
	if base.B2i32(A == 0)|base.B2i32(aT&255 != 59) != 0 {
		goto h
	}
	df = 0
	B = 5381
	bG = df
	ax = df
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = z + bG
	dg = A + ax
	if 8 <= uint32(dg) {
		goto aW
	}
	aa = z - ax
	switch dg - 1 {
	case 0:
		goto aX
	case 1:
		dm = B
		bL = aa
		goto G
	case 2:
		goto aY
	case 3:
		dk = B
		bJ = aa
		goto H
	case 4:
		goto aZ
	case 5:
		di = B
		bH = aa
		goto I
	case 6:
		goto a0
	default:
		dp = B
	}
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(a5)))
	eH = base.I32_rem_u_s(dp|-2147483648, eG)
	eI = *(*int32)(unsafe.Add(a, uint32(eF+eH<<2)))
	ab = eI
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dq == 0 {
		goto a3
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+4))))
	if A != eJ {
		goto J
	}
	m.StepsLeft = b - 1
	eK = Fn6380(m, z, dq, A)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = eM
	dr = 0
a4:
	if dr != -1 {
		G = A
		goto K
	}
	if base.B2i32(bE != 97)|base.B2i32(J != 32)|base.B2i32(A != 4) != 0 {
		goto h
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if eN != 112 {
		goto h
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if eO != 111 {
		goto h
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if eP != 115 {
		goto h
	}
	G = A
K:
	if uint32(G+2) <= uint32(s-j) {
		aW = g
		bM = s
		goto L
	}
	aU = G + 128
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eQ&64 != 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if eR != 1 {
		goto M
	}
	m.StepsLeft = b - 1
	ay = Fn4877(m, g, s, 1, aU&-8+24)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	ds = aU + s
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ds
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = eT & -513
	aW = ay
	bM = ds
L:
	bN = aW + 16
	eX = 38
	*(*uint8)(unsafe.Add(a, uint32(bN+j))) = uint8(eX)
	dx = j + 1
	if G != 0 {
		goto a5
	}
a6:
	dy = G + dx
	eZ = 59
	*(*uint8)(unsafe.Add(a, uint32(bN+dy))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G + e0 + dz
	P = aW
	Q = bM
	R = dy + dz
	goto m
N:
	g = W
	s = aK
	goto z
aA:
	x = e + 24
	a7 = e + 20
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	if l1 == c {
		goto a7
	}
	k = l1 - c
	switch C {
	case 0:
		goto a8
	default:
	case 9:
		goto a9
	case 10:
		goto ba
	case 11:
		goto bb
	case 12:
		goto bc
	case 13:
		goto bd
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	l = c + 1
	n = dU
a:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	r = n
O:
	if uint32(j) <= uint32(K-40) {
		g = i
		s = K
		goto z
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dV&64 != 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if dW != 1 {
		goto P
	}
	m.StepsLeft = b - 1
	V = Fn4889(m, i, K, 1, 152)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto g
	}
	if V == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	cv = K + 128
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cv
	dY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dY & -513
	g = V
	s = cv
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	r = 0
	goto O
a7:
	*(*int32)(unsafe.Add(a, uint32(x))) = l1 + 1
	goto i
R:
	cs = 2
	if bl != 255 {
		goto be
	}
	ct = cs
bf:
	if bl == 160 {
		goto bg
	}
	cu = ct
bh:
	*(*int32)(unsafe.Add(a, uint32(x))) = cu + c
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 4
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 3
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 2
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 1
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	r = 0
	goto O
bi:
	if aH == 255 {
		goto T
	}
	u = bf
	goto c
bj:
	if al != 255 {
		l = bg
		n = al
		goto a
	}
	u = bg
	goto c
bd:
	L = l0 + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((U+95)&255) <= 93 {
		goto bk
	}
	switch U - 142 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	if base.B2i32(U == 160)|base.B2i32(U == 255) != 0 {
		goto d
	}
	l = c + 1
	n = U
	goto a
bc:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	cj = 255
	if base.B2i32(31 <= uint32((am+127)&cj))&base.B2i32(28 < uint32((am+32)&cj)) == 0 {
		goto bn
	}
	cl = c + 1
	cm = base.I32_extend8_s(am)
	if base.B2i32(0 <= cm)|base.B2i32(uint32((cm+95)&255) < 63) != 0 {
		l = cl
		n = am
		goto a
	}
	u = cl
	goto c
ba:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((al+95)&255) <= 93 {
		goto bo
	}
	ch = 1
	bg = c + ch
	ci = al - 142
	if base.B2i32(18 < uint32(ci))|base.B2i32(ch<<(uint(ci)%32)&262147 == 0) != 0 {
		goto bj
	}
	u = bg
	goto c
bb:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((bd+127)&255) <= 125 {
		goto bp
	}
	l = c + 1
	n = bd
	goto a
a9:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((ba+127)&255) <= 125 {
		goto bq
	}
	l = c + 1
	n = ba
	goto a
a8:
	t = l0 + c
	T = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aE = T & 255
	if 0 <= T {
		goto br
	}
	if uint32(T) <= 4294967233 {
		goto d
	}
	if uint32(T) <= 4294967263 {
		goto bs
	}
	if uint32(T) <= 4294967279 {
		goto bt
	}
	if uint32(T) <= 4294967284 {
		goto bu
	}
	goto d
br:
	l = c + 1
	n = aE
	goto a
bs:
	if uint32(k) <= 1 {
		goto d
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -64 <= ah {
		goto bv
	}
	b0 = aE << 6 & 1984
	if uint32(b0) <= 127 {
		goto j
	}
	l = c + 2
	n = b0 | ah&63
	goto a
bv:
	if 0 <= ah {
		a8 = 1
		goto U
	}
	if uint32(ah) < 4294967234 {
		a8 = 2
		goto U
	}
	if uint32(ah) < 4294967285 {
		goto bw
	}
	bZ = 2
bx:
	a8 = bZ
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = a8 + c
	goto i
bw:
	bZ = 1
	goto bx
bt:
	if 3 <= uint32(k) {
		goto by
	}
	if k != 2 {
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aG = dR
V:
	if base.B2i32(uint32((aG+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aG)) != 0 {
		goto d
	}
	if uint32(k) < 3 {
		goto j
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(0 <= b3)|base.B2i32(uint32((b3+62)&255) <= 50) != 0 {
		goto j
	}
	goto p
bz:
	b4 = c + 3
	if base.B2i32(uint32(a9) < 55296)|base.B2i32(57343 < uint32(b2)) != 0 {
		l = b4
		n = a9 | b1&63
		goto a
	}
	u = b4
	goto c
by:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -65 < aF {
		aG = aF
		goto V
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if -64 <= b1 {
		aG = aF
		goto V
	}
	b2 = aE << 12 & 61440
	a9 = b2 | aF&63<<6
	if 2047 < uint32(a9) {
		goto bz
	}
	goto p
bu:
	if 4 <= uint32(k) {
		goto bA
	}
	if uint32(k) < 2 {
		goto d
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aj = dS
A:
	if base.B2i32(uint32((aj+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aj)) != 0 {
		goto d
	}
	if k == 2 {
		goto j
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(0 <= b8)|base.B2i32(uint32((b8+62)&255) <= 50) != 0 {
		goto j
	}
	if uint32(k) < 4 {
		goto p
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	if base.B2i32(0 <= b9)|base.B2i32(uint32((b9+62)&255) <= 50) != 0 {
		goto p
	}
	goto S
bB:
	ca = 63
	l = c + 4
	n = b6&ca | b5&ca<<6 | b7
	goto a
bA:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -65 < ai {
		aj = ai
		goto A
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if -65 < b5 {
		aj = ai
		goto A
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	if -64 <= b6 {
		aj = ai
		goto A
	}
	b7 = aE<<18&1835008 | ai&63<<12
	if 4293918719 < uint32(b7-1114112) {
		goto bB
	}
	goto S
bq:
	cb = 1
	bb = c + cb
	if uint32(k) <= uint32(cb) {
		u = bb
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+l0))))
	cc = 255
	if base.B2i32(63 <= uint32((bc+-64)&cc))&base.B2i32(93 < uint32((bc+95)&cc)) != 0 {
		u = bb
		goto c
	}
	l = c + 2
	n = ba<<8 | bc
	goto a
bp:
	cd = 1
	be = c + cd
	if uint32(k) <= uint32(cd) {
		u = be
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(be+l0))))
	ce = 255
	if base.B2i32(63 <= uint32((ak+-64)&ce))&base.B2i32(93 < uint32((ak+95)&ce)) == 0 {
		goto bC
	}
	if base.B2i32(ak == 128)|base.B2i32(ak == 255) == 0 {
		u = be
		goto c
	}
	goto j
bC:
	l = c + 2
	n = bd<<8 | ak
	goto a
bo:
	cf = 1
	bf = c + cf
	if uint32(k) <= uint32(cf) {
		u = bf
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+l0))))
	if uint32((aH+95)&255) <= 93 {
		goto bD
	}
	cg = aH - 142
	if base.B2i32(18 < uint32(cg))|base.B2i32(int32(1)<<(uint(cg)%32)&262147 == 0) != 0 {
		goto bi
	}
	goto T
bD:
	l = c + 2
	n = al<<8 | aH
	goto a
bn:
	ck = 1
	bh = c + ck
	if uint32(k) <= uint32(ck) {
		u = bh
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+l0))))
	if base.B2i32(aI == 127)|base.B2i32(188 < uint32((aI+-64)&255)) == 0 {
		goto bE
	}
	if uint32(aI) <= 252 {
		u = bh
		goto c
	}
	goto j
bE:
	l = c + 2
	n = am<<8 | aI
	goto a
bk:
	if uint32(k) <= 1 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 94 <= uint32((bi+95)&255) {
		bl = bi
		goto R
	}
	l = c + 2
	n = U<<8 | bi
	goto a
bm:
	if 3 <= uint32(k) {
		goto bF
	}
	if k != 2 {
		goto d
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	bk = dT
W:
	cp = 255
	cq = bk & cp
	if base.B2i32(cq == 160)|base.B2i32(cq == cp) == 0 {
		goto d
	}
	if 3 <= uint32(k) {
		goto bG
	}
bH:
	goto j
bl:
	if uint32(k) <= 1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 63 <= uint32((bj+95)&255) {
		bl = bj
		goto R
	}
	l = c + 2
	n = bj | 36352
	goto a
bF:
	cn = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+cn))))
	if uint32((aJ+cn)&255) < 162 {
		bk = aJ
		goto W
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if uint32((co+1)&255) < 162 {
		bk = aJ
		goto W
	}
	l = c + 3
	n = aJ<<8 | co | 9371648
	goto a
bG:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if base.B2i32(cr == 160)|base.B2i32(cr == 255) != 0 {
		goto p
	}
	goto bH
be:
	ct = 1
	goto bf
bg:
	cu = cs
	goto bh
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cA&64 != 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto t
	}
	if cA&128 == 0 {
		dA = i
		goto F
	}
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto t
P:
	m.StepsLeft = b - 1
	W = Fn4886(m, K, 1, 152)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto g
	}
	if W == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	aK = K + 128
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aK
	cw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aK) < uint32(cw) {
		goto bI
	}
	cx = cw
bJ:
	cy = cx + 1
	if cy != 0 {
		goto bK
	}
bL:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if d0&64 != 0 {
		goto N
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d1 - 1
	goto N
bI:
	cx = aK
	goto bJ
bK:
	cz = 16
	base.MemoryCopy(m, W+cz, i+cz, cy)
	goto bL
aQ:
	if l3&bX != 0 {
		P = g
		Q = s
		R = j
		goto m
	}
	if l3&8 == 0 {
		dA = g
		goto F
	}
	if af != 0 {
		goto bM
	}
bN:
	P = g
	Q = s
	R = j + af
	goto m
bM:
	base.MemoryCopy(m, g+j+16, a6, af)
	goto bN
aR:
	ao = an - aD
	ap = l0 + aD
	if base.B2i32(l3&bW == ag)&base.B2i32(r == 39)|base.B2i32(l3&2 == ag)&base.B2i32(r == 34) != 0 {
		ad = ap
		I = ao
		goto n
	}
	if aB == 0 {
		goto bO
	}
	if 63 < uint32(r) {
		H = r
		goto w
	}
	c9 = a3 + r*12
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c9)+8)))
	el = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aA = el
	aX = r
	aY = ek
	goto s
bO:
	if S != 0 {
		goto bP
	}
	if 122879 < uint32(r) {
		H = r
		goto w
	}
	N = r
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(a4+int32(uint32(N)>>10)&16380)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+int32(uint32(N)>>4)&252)))
	aq = d7 + N&63*12
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d8 == 0 {
		goto bR
	}
	if uint32(l1) <= uint32(an) {
		goto y
	}
	y = e + 24
	bm = e + 28
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	if l1 == d {
		goto bS
	}
	o = l1 - d
	switch C {
	case 0:
		goto bT
	default:
	case 9:
		goto bU
	case 10:
		goto bV
	case 11:
		goto bW
	case 12:
		goto bX
	case 13:
		goto bY
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	p = d + 1
	q = ee
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	bB = q
X:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ef == -1 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aR = bC
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aR + 12
	if uint32(bC+eg*12) < uint32(bD) {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	if eh != bB {
		aR = bD
		goto bZ
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aR+20))))
	ej = *(*int32)(unsafe.Add(a, uint32(bD)))
	aA = ej
	aX = N
	aY = ei
	goto s
bP:
	d5 = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(r)>>4)&12)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d5+r&63<<1))))
	if cC != 65535 {
		N = cC
		goto bQ
	}
	ad = ap
	I = ao
	goto n
bR:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+8)))
	ea = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aA = ea
	aX = N
	aY = d9
	goto s
k:
	*(*int32)(unsafe.Add(a, uint32(bm))) = -1
	bB = 0
	goto X
bS:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1 + 1
	goto k
Y:
	c6 = 2
	if bA != 255 {
		goto b0
	}
	c7 = c6
b1:
	if bA == 160 {
		goto b2
	}
	c8 = c7
b3:
	*(*int32)(unsafe.Add(a, uint32(y))) = c8 + d
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 4
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 3
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 2
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 1
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(bm))) = -1
	bB = 0
	goto X
b4:
	if aO == 255 {
		goto aa
	}
	w = bu
	goto e
b5:
	if av != 255 {
		p = bv
		q = av
		goto b
	}
	w = bv
	goto e
bY:
	O = l0 + d
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((Y+95)&255) <= 93 {
		goto b6
	}
	switch Y - 142 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	if base.B2i32(Y == 160)|base.B2i32(Y == 255) != 0 {
		goto f
	}
	p = d + 1
	q = Y
	goto b
bX:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	cX = 255
	if base.B2i32(31 <= uint32((aw+127)&cX))&base.B2i32(28 < uint32((aw+32)&cX)) == 0 {
		goto b9
	}
	cZ = d + 1
	c0 = base.I32_extend8_s(aw)
	if base.B2i32(0 <= c0)|base.B2i32(uint32((c0+95)&255) < 63) != 0 {
		p = cZ
		q = aw
		goto b
	}
	w = cZ
	goto e
bV:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((av+95)&255) <= 93 {
		goto ca
	}
	cV = 1
	bv = d + cV
	cW = av - 142
	if base.B2i32(18 < uint32(cW))|base.B2i32(cV<<(uint(cW)%32)&262147 == 0) != 0 {
		goto b5
	}
	w = bv
	goto e
bW:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bs+127)&255) <= 125 {
		goto cb
	}
	p = d + 1
	q = bs
	goto b
bU:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bp+127)&255) <= 125 {
		goto cc
	}
	p = d + 1
	q = bp
	goto b
bT:
	v = l0 + d
	X = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aL = X & 255
	if 0 <= X {
		goto cd
	}
	if uint32(X) <= 4294967233 {
		goto f
	}
	if uint32(X) <= 4294967263 {
		goto ce
	}
	if uint32(X) <= 4294967279 {
		goto cf
	}
	if uint32(X) <= 4294967284 {
		goto cg
	}
	goto f
cd:
	p = d + 1
	q = aL
	goto b
ce:
	if uint32(o) <= 1 {
		goto f
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -64 <= ar {
		goto ch
	}
	cE = aL << 6 & 1984
	if uint32(cE) <= 127 {
		goto l
	}
	p = d + 2
	q = cE | ar&63
	goto b
ch:
	if 0 <= ar {
		bn = 1
		goto ab
	}
	if uint32(ar) < 4294967234 {
		bn = 2
		goto ab
	}
	if uint32(ar) < 4294967285 {
		goto ci
	}
	cD = 2
cj:
	bn = cD
ab:
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + d
	goto k
ci:
	cD = 1
	goto cj
cf:
	if 3 <= uint32(o) {
		goto ck
	}
	if o != 2 {
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	aN = eb
ac:
	if base.B2i32(uint32((aN+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aN)) != 0 {
		goto f
	}
	if uint32(o) < 3 {
		goto l
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if base.B2i32(0 <= cH)|base.B2i32(uint32((cH+62)&255) <= 50) != 0 {
		goto l
	}
	goto q
cl:
	cI = d + 3
	if base.B2i32(uint32(bo) < 55296)|base.B2i32(57343 < uint32(cG)) != 0 {
		p = cI
		q = bo | cF&63
		goto b
	}
	w = cI
	goto e
ck:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -65 < aM {
		aN = aM
		goto ac
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -64 <= cF {
		aN = aM
		goto ac
	}
	cG = aL << 12 & 61440
	bo = cG | aM&63<<6
	if 2047 < uint32(bo) {
		goto cl
	}
	goto q
cg:
	if 4 <= uint32(o) {
		goto cm
	}
	if uint32(o) < 2 {
		goto f
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	at = ec
B:
	if base.B2i32(uint32((at+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(at)) != 0 {
		goto f
	}
	if o == 2 {
		goto l
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if base.B2i32(0 <= cM)|base.B2i32(uint32((cM+62)&255) <= 50) != 0 {
		goto l
	}
	if uint32(o) < 4 {
		goto q
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if base.B2i32(0 <= cN)|base.B2i32(uint32((cN+62)&255) <= 50) != 0 {
		goto q
	}
	goto Z
cn:
	cO = 63
	p = d + 4
	q = cK&cO | cJ&cO<<6 | cL
	goto b
cm:
	as = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -65 < as {
		at = as
		goto B
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -65 < cJ {
		at = as
		goto B
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if -64 <= cK {
		at = as
		goto B
	}
	cL = aL<<18&1835008 | as&63<<12
	if 4293918719 < uint32(cL-1114112) {
		goto cn
	}
	goto Z
cc:
	cP = 1
	bq = d + cP
	if uint32(o) <= uint32(cP) {
		w = bq
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+l0))))
	cQ = 255
	if base.B2i32(63 <= uint32((br+-64)&cQ))&base.B2i32(93 < uint32((br+95)&cQ)) != 0 {
		w = bq
		goto e
	}
	p = d + 2
	q = bp<<8 | br
	goto b
cb:
	cR = 1
	bt = d + cR
	if uint32(o) <= uint32(cR) {
		w = bt
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bt+l0))))
	cS = 255
	if base.B2i32(63 <= uint32((au+-64)&cS))&base.B2i32(93 < uint32((au+95)&cS)) == 0 {
		goto co
	}
	if base.B2i32(au == 128)|base.B2i32(au == 255) == 0 {
		w = bt
		goto e
	}
	goto l
co:
	p = d + 2
	q = bs<<8 | au
	goto b
ca:
	cT = 1
	bu = d + cT
	if uint32(o) <= uint32(cT) {
		w = bu
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bu+l0))))
	if uint32((aO+95)&255) <= 93 {
		goto cp
	}
	cU = aO - 142
	if base.B2i32(18 < uint32(cU))|base.B2i32(int32(1)<<(uint(cU)%32)&262147 == 0) != 0 {
		goto b4
	}
	goto aa
cp:
	p = d + 2
	q = av<<8 | aO
	goto b
b9:
	cY = 1
	bw = d + cY
	if uint32(o) <= uint32(cY) {
		w = bw
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bw+l0))))
	if base.B2i32(aP == 127)|base.B2i32(188 < uint32((aP+-64)&255)) == 0 {
		goto cq
	}
	if uint32(aP) <= 252 {
		w = bw
		goto e
	}
	goto l
cq:
	p = d + 2
	q = aw<<8 | aP
	goto b
b6:
	if uint32(o) <= 1 {
		goto f
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if 94 <= uint32((bx+95)&255) {
		bA = bx
		goto Y
	}
	p = d + 2
	q = Y<<8 | bx
	goto b
b8:
	if 3 <= uint32(o) {
		goto cr
	}
	if o != 2 {
		goto f
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	bz = ed
ad:
	c3 = 255
	c4 = bz & c3
	if base.B2i32(c4 == 160)|base.B2i32(c4 == c3) == 0 {
		goto f
	}
	if 3 <= uint32(o) {
		goto cs
	}
ct:
	goto l
b7:
	if uint32(o) <= 1 {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if 63 <= uint32((by+95)&255) {
		bA = by
		goto Y
	}
	p = d + 2
	q = by | 36352
	goto b
cr:
	c1 = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+c1))))
	if uint32((aQ+c1)&255) < 162 {
		bz = aQ
		goto ad
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if uint32((c2+1)&255) < 162 {
		bz = aQ
		goto ad
	}
	p = d + 3
	q = aQ<<8 | c2 | 9371648
	goto b
cs:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if base.B2i32(c5 == 160)|base.B2i32(c5 == 255) != 0 {
		goto q
	}
	goto ct
b0:
	c7 = 1
	goto b1
b2:
	c8 = c6
	goto b3
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z + 1
	m.StepsLeft = b - 1
	em = Fn1252(m, e+16, e+28)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto g
	}
	if em == -1 {
		goto h
	}
	if bY == 0 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	switch int32(uint32(J)>>(uint(bX)%32)) - 1 {
	case 0, 1:
		goto cu
	case 2:
		goto cv
	default:
	}
	if 1114112 <= uint32(f) {
		goto h
	}
u:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = eo - z
	goto K
cu:
	aS = 1
	switch base.I32_rotl(J, int32(28)) {
	case 0:
		goto cw
	case 1, 2:
		goto cx
	case 3:
		goto cy
	default:
		Z = aS
	}
r:
	bF = Z
ae:
	if bF == 0 {
		goto h
	}
	goto u
cv:
	if base.B2i32(f != 11)&base.B2i32(uint32(f-9) < 4)|base.B2i32(uint32(f-32) < 95) != 0 {
		goto u
	}
	da = 65534
	if base.B2i32(f&da == da)|base.B2i32(uint32(f-1114112) < 4293853344)|base.B2i32(uint32(f-64976) < 32) != 0 {
		goto h
	}
	goto u
cx:
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto cz
	}
	dd = 0
cA:
	if base.B2i32(uint32(f-32) < 55264)|dd != 0 {
		Z = aS
		goto r
	}
	Z = base.B2i32(uint32(f-65536) < 4294967294) & base.B2i32(uint32(f-57344) < 1056768)
	goto r
cy:
	if base.B2i32(f != 11)&base.B2i32(uint32(f-9) < 5)|(base.B2i32(uint32(f-32) < 95)|base.B2i32(uint32(f-160) < 55136)) != 0 {
		Z = aS
		goto r
	}
	dc = 65534
	if base.B2i32(f&dc == dc)|base.B2i32(uint32(f-1114112) < 4293910528) != 0 {
		Z = 0
		goto r
	}
	bF = base.B2i32(uint32(f-65008) < 4294967264)
	goto ae
cw:
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto cB
	}
	db = 0
cC:
	if base.B2i32(uint32(f-32) < 95)|db|base.B2i32(uint32(f-160) < 55136) != 0 {
		Z = aS
		goto r
	}
	bF = base.B2i32(uint32(f-57344) < 1056768)
	goto ae
cB:
	db = base.B2i32(uint32(f) <= 13)
	goto cC
cz:
	dd = base.B2i32(uint32(f) <= 13)
	goto cA
aU:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(A+(an+(l0+bW))))))
	A = A + 1
	aT = ep
	goto aT
aW:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(D+7))))
	er = int32(*(*int8)(unsafe.Add(a, uint32(D+6))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(D+5))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(D+4))))
	eu = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	ev = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	ew = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	ex = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	F = 33
	dh = 8
	B = eq + (er+(es+(et+(eu+(ev+(ew+(ex+B*F)*F)*F)*F)*F)*F)*F)*F
	bG = bG + dh
	ax = ax - dh
	goto aV
af:
	eE = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	dp = eE + dn*33
	goto a1
G:
	eD = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	dn = eD + dm*33
	do = bL + 1
	goto af
ag:
	eC = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	dm = eC + dl*33
	bL = bK + 1
	goto G
H:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	dl = eB + dk*33
	bK = bJ + 1
	goto ag
ah:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	dk = eA + dj*33
	bJ = bI + 1
	goto H
I:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	dj = ez + di*33
	bI = bH + 1
	goto ah
a0:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	di = ey + B*33
	bH = z - ax + 1
	goto I
aX:
	dn = B
	do = aa
	goto af
aY:
	dl = B
	bK = aa
	goto ag
aZ:
	dj = B
	bI = aa
	goto ah
a3:
	dr = -1
	goto a4
J:
	ab = ab + 16
	goto a2
M:
	m.StepsLeft = b - 1
	az = Fn4876(m, s, 1, aU&-8+24)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto g
	}
	aV = aU + s
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = 94489280513
	dt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aV) < uint32(dt) {
		goto cD
	}
	du = dt
cE:
	dv = du + 1
	if dv != 0 {
		goto cF
	}
cG:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eV&64 == 0 {
		goto cH
	}
cI:
	aW = az
	bM = aV
	goto L
cD:
	du = aV
	goto cE
cF:
	dw = 16
	base.MemoryCopy(m, az+dw, g+dw, dv)
	goto cG
cH:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eW - 1
	goto cI
a5:
	eY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	base.MemoryCopy(m, bN+dx, l0+eY, G)
	goto a6
aO:
	base.MemoryCopy(m, bO+dD, aA, bP)
	goto aP
aG:
	if aB == 0 {
		h = H
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(H)>>4)&12)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e9+H&63<<1))))
	h = fa
	goto x
aI:
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto cJ
	}
	dH = 0
cK:
	if base.B2i32(uint32(h-32) < 55264)|dH != 0 {
		ac = aZ
		goto o
	}
	ac = base.B2i32(uint32(h-65536) < 4294967294) & base.B2i32(uint32(h-57344) < 1056768)
	goto o
aJ:
	if base.B2i32(h != 11)&base.B2i32(uint32(h-9) < 5)|(base.B2i32(uint32(h-32) < 95)|base.B2i32(uint32(h-160) < 55136)) != 0 {
		ac = aZ
		goto o
	}
	dG = 65534
	if base.B2i32(h&dG == dG)|base.B2i32(uint32(h-1114112) < 4293910528) != 0 {
		ac = 0
		goto o
	}
	a0 = base.B2i32(uint32(h-65008) < 4294967264)
	goto E
aH:
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto cL
	}
	dF = 0
cM:
	if base.B2i32(uint32(h-32) < 95)|dF|base.B2i32(uint32(h-160) < 55136) != 0 {
		ac = aZ
		goto o
	}
	a0 = base.B2i32(uint32(h-57344) < 1056768)
	goto E
cL:
	dF = base.B2i32(uint32(h) <= 13)
	goto cM
cJ:
	dH = base.B2i32(uint32(h) <= 13)
	goto cK
aK:
	dI = ao
	goto aL
aM:
	dJ = ap
	goto aN
aF:
	if I != 0 {
		goto cN
	}
cO:
	P = g
	Q = s
	R = j + I
	goto m
cN:
	base.MemoryCopy(m, g+j+16, ad, I)
	goto cO
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cv, fX, fY, i, aM, cw, aN, cx, fZ, aO, cy, f0, f1, cz, f2 int32
	var cA, cB, cC, s, e, f3, cD, aP, f4, d, k, f5, O, aQ, P, aR int32
	var l, aS, cE, aT, cF, f6, aU, f7, f8, cG, f9, cH, cI, cJ, cK, ga int32
	var aV, cL, aW, cM, gb, aX, gc, gd, cN, ge, cO, cP, cQ, gf, cR, gg int32
	var gh, gi, gj, gk, Q, gl, gm, cS, gn, cT, R, gp, gq, cU, gr, cV int32
	var gs, gt, z, A, t, c, f, q, gu, al, gv, cW, cX, gw, cY, gx int32
	var gy, gz, aY, cZ, B, gA, gB, c0, c1, c2, aZ, c3, a0, c4, gC, am int32
	var gD, gE, c5, gF, c6, c7, c8, gG, an, a1, ao, c9, a2, da, db, dc int32
	var ap, dd, n, a3, S, r, de, gH, gI, gJ, gK, gL, gM, gN, gO, u int32
	var df, H, gP, dg, a4, gQ, dh, a5, gR, di, a6, gS, dj, a7, gT, dk int32
	var a8, gU, dl, dm, gV, a9, dn, gW, do, dp, aq, gX, ba, gY, gZ, bb int32
	var dq, dr, ds, g0, bc, g1, dt, du, bd, T, be, U, bf, dv, g2, g3 int32
	var bg, dw, dx, dy, bh, bi, g4, g5, g6, dz, dA, dB, g7, g8, dC, ar int32
	var bj, dD, g, C, g9, as, ha, dE, hb, dF, hc, bk, dG, hd, bl, dH int32
	var D, he, hf, dI, hg, dJ, I, dK, dL, bm, dM, bn, dN, hh, at, hi int32
	var hj, dO, hk, dP, dQ, dR, hl, dS, hm, bo, dT, dU, dV, bp, V, bq int32
	var W, br, dW, hn, ho, bs, dX, dY, dZ, bt, bu, hp, hq, hr, d0, d1 int32
	var d2, d3, d4, d5, hs, bv, ht, d6, d7, hu, hv, hw, bw, hx, d8, d9 int32
	var bx, X, by, Y, bz, ea, hy, hz, bA, eb, ec, ed, bB, bC, hA, hB int32
	var hC, ee, bD, ef, eg, eh, v, hD, bE, au, ei, ej, ek, bF, bG, bH int32
	var bI, hE, hF, el, em, bJ, en, hG, eo, ep, eq, er, bK, bL, bM, bN int32
	var hH, hI, es, et, bO, hJ, eu, ev, hK, hL, hM, E, ew, hN, hO, bP int32
	var bQ, hP, ex, bR, ey, av, aw, hQ, ez, hR, hS, eA, bS, eB, bT, ax int32
	var hT, eC, bU, bV, eD, o, j, Z, eE, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, w, eF, J, h2, eG, bW, h3, eH, bX, h4, eI, bY, h5, eJ, bZ int32
	var h6, eK, b0, h7, eL, eM, h8, b1, eN, h9, eO, eP, ay, ia, b2, ib int32
	var ic, az, id, eQ, eR, aa, x, ie, ab, eS, eT, eU, ig, aA, ih, b3 int32
	var eV, b4, ac, ad, b5, ii, ij, eW, eX, eY, aB, aC, ik, il, im, in int32
	var F, eZ, io, ip, b6, b7, iq, e0, b8, e1, aD, aE, ir, e2, is, it int32
	var e3, b9, e4, ca, e5, iu, iv, cb, ae, cc, e6, cd, e7, iw, ce, ix int32
	var iy, e8, iz, e9, fa, fb, iA, aF, fc, fd, cf, aG, iB, fe, ff, iC int32
	var aH, iD, aI, iE, fg, iF, fh, iG, fi, fj, fk, fl, cg, K, fm, iH int32
	var iI, ch, L, fn, iJ, N, iK, iL, y, fo, iM, aJ, fp, fq, fr, ci int32
	var h, fs, af, iN, ft, cj, p, ck, fu, cl, iO, iP, iQ, fv, cm, iR int32
	var ag, fw, fx, fy, aK, fz, cn, aL, fA, co, fB, iS, fC, iT, fD, fE int32
	var cp, fF, fG, fH, cq, iU, iV, fI, iW, fJ, fK, cr, fL, fM, fN, iX int32
	var ah, iY, iZ, i0, fO, i1, fP, cs, ai, i2, i3, fQ, i4, fR, ct, aj int32
	var i5, i6, fS, i7, fT, i8, fU, cu, i9, ja, jb, ak, jc, jd, fV, je int32
	var fW int32
	_, _, _, _, _, _, _, _, _, _, _ = f0, f7, gc, gD, hi, hL, hN, io, ix, iO, iU
	G = 0
	if l5 != 0 {
		goto aj
	}
	cv = 11291600
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(cv)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	if fY != 0 {
		goto al
	}
	if l5 != 0 {
		goto am
	}
	O = 936
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	if aQ == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if P == 0 {
		goto r
	}
	if l5 != 0 {
		goto ao
	}
	aR = 11291584
ap:
	if l5 != 0 {
		goto aq
	}
	l = 944
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	if aS != 0 {
		goto as
	}
	aU = P
at:
	m.StepsLeft = b - 1
	f7 = Fn4905(m, aR, aU, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = f9
	cI = cG
	cJ = aU
au:
	if P != 0 {
		goto av
	}
aw:
	ga = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = cJ
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	if aV != 0 {
		goto ax
	}
	aX = l1
ay:
	m.StepsLeft = b - 1
	gc = Fn4905(m, aR, aX, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	ge = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = cN
	cP = aX
	cQ = ge
az:
	if l1 != 0 {
		goto aA
	}
aB:
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = cP
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	gg = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	m.StepsLeft = b - 1
	gh = Fn4882(m, cR+16, gg)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gh
	gj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gk + l1
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	if Q != 0 {
		goto aC
	}
aD:
	if l5 != 0 {
		goto aE
	}
	cT = 11291580
aF:
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	if R != 0 {
		goto aG
	}
aH:
	if l5 != 0 {
		goto aI
	}
	cV = 11291588
aJ:
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	m.StepsLeft = b
	return
d:
	t = A
	c = aP
	f = z
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch t {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	default:
	}
	if d-f < 2 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[43]))))
	if iD&32 != 0 {
		goto aQ
	}
	if 33 <= uint32(aH) {
		goto aR
	}
aS:
	N = f + 1
i:
	m.StepsLeft = b - 1
	Fn1270(m, e, f, N)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	y = N
f:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = 2
	fr = y
aT:
	t = 3
	c = fr
	goto e
aU:
	z = aP
	A = 6
	goto d
aV:
	z = G
	A = 5
	goto d
aW:
	z = G
	A = 4
	goto d
aX:
	z = G
	A = 3
	goto d
aY:
	z = G
	A = 2
	goto d
aZ:
	z = G
	A = 1
	goto d
a0:
	z = G
	A = 0
	goto d
aj:
	cv = 11291464
	goto ak
al:
	if l5 != 0 {
		goto a1
	}
	i = 936
a2:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if aM != 0 {
		goto a3
	}
	aO = l1
a4:
	if l5 != 0 {
		goto a5
	}
	cy = 11291576
a6:
	m.StepsLeft = b - 1
	f0 = Fn4905(m, cy, aO, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = cz
	cB = aO
	cC = f2
a7:
	if l1 != 0 {
		goto a8
	}
a9:
	if l5 != 0 {
		goto ba
	}
	s = 912
bb:
	if l5 != 0 {
		goto bc
	}
	e = 11291552
bd:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = cB
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	aP = cD + 16
	f4 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	d = aP + f4
	if l5 != 0 {
		goto be
	}
	k = 976
bf:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	switch f5 {
	case 0:
		goto aZ
	case 1:
		goto aY
	case 2:
		goto aX
	case 3:
		goto aW
	case 4:
		goto aV
	case 5:
		goto aU
	default:
		goto a0
	}
a1:
	i = 800
	goto a2
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = cw + l1
	if l5 != 0 {
		goto bg
	}
	cx = 940
bh:
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[42])))
	if uint32(aN) < uint32(fZ) {
		cA = aM
		cB = aN
		cC = cw
		goto a7
	}
	aO = aN
	goto a4
bg:
	cx = 804
	goto bh
a5:
	cy = 11291440
	goto a6
a:
	m.StepsLeft = b
	return
a8:
	base.MemoryCopy(m, cA+cC+16, l0, l1)
	goto a9
ba:
	s = 776
	goto bb
bc:
	e = 11291416
	goto bd
be:
	k = 840
	goto bf
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	m.StepsLeft = b - 1
	gs = Fn4882(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gs
	m.StepsLeft = b
	return
am:
	O = 800
	goto an
ao:
	aR = 11291448
	goto ap
aq:
	l = 808
	goto ar
as:
	cE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = cE + P
	if l5 != 0 {
		goto bi
	}
	cF = 948
bj:
	f6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[42])))
	if uint32(aT) < uint32(f6) {
		cH = cE
		cI = aS
		cJ = aT
		goto au
	}
	aU = aT
	goto at
bi:
	cF = 812
	goto bj
av:
	cK = 16
	base.MemoryCopy(m, cH+cI+cK, aQ+cK, P)
	goto aw
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = cL + l1
	if l5 != 0 {
		goto bk
	}
	cM = 948
bl:
	gb = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[42])))
	if uint32(aW) < uint32(gb) {
		cO = aV
		cP = aW
		cQ = cL
		goto az
	}
	aX = aW
	goto ay
bk:
	cM = 812
	goto bl
aA:
	base.MemoryCopy(m, cO+cQ+16, l0, l1)
	goto aB
aC:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if gl&64 != 0 {
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Q)))
	cS = gm - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cS
	if cS != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4827(m, Q)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42]))) = 0
	goto aD
aE:
	cT = 11291444
	goto aF
aG:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if gp&64 != 0 {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(R)))
	cU = gq - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4827(m, R)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))) = 0
	goto aH
aI:
	cV = 11291452
	goto aJ
b:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if uint32(h) <= uint32(d) {
		goto bm
	}
	af = 0
bn:
	if af != 0 {
		goto bo
	}
	ft = fs
bp:
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = af
	if l5 != 0 {
		goto bq
	}
	cj = 11291584
br:
	if l5 != 0 {
		goto bs
	}
	p = 944
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if ck != 0 {
		goto bu
	}
	cl = 0
	m.StepsLeft = b - 1
	iO = Fn4905(m, cj, cl, cl)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(iQ)+12)) = fv
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if cm == fv {
		goto bv
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	ag = cl
	fw = iR
	fx = cm
bw:
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(fw+fx)+16)) = uint8(fy)
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if l4&12 == fy {
		fU = ag
		cu = aK
		goto bx
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	cn = fz + 16
	aL = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	if aK == 0 {
		fD = ag
		fE = cn
		cp = aL
		goto u
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	co = fA + aL
	if l5 != 0 {
		goto by
	}
	fB = 948
bz:
	iS = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[42])))
	if uint32(co) < uint32(iS) {
		fJ = ag
		fK = cn
		cr = aL
		fL = aK
		fM = fA
		fN = co
		goto bA
	}
	fF = ag
	fG = cn
	fH = aL
	cq = co
bB:
	m.StepsLeft = b - 1
	iU = Fn4905(m, cj, cq, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	iW = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = fF
	fK = fG
	cr = fH
	fL = fI
	fM = iW
	fN = cq
bA:
	if cr != 0 {
		goto bC
	}
bD:
	iX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(iX)+12)) = fN
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	iY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if iZ&64 != 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	fO = i0 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fO
	if fO != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, ah)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))) = 0
	if l5 != 0 {
		goto bE
	}
	fP = 11291580
bF:
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	if l5 != 0 {
		goto bG
	}
	cs = 928
bH:
	ai = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
	if ai != 0 {
		goto bI
	}
bJ:
	if l5 != 0 {
		goto bK
	}
	fR = 11291572
bL:
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	if l5 != 0 {
		goto bM
	}
	ct = 984
bN:
	aj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[42])))
	if aj != 0 {
		goto bO
	}
bP:
	if l5 != 0 {
		goto bQ
	}
	fT = 11291628
bR:
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	fU = fJ + iY
	cu = i8
bx:
	i9 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	m.StepsLeft = b - 1
	ja = Fn4882(m, cu+16, i9)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if ak != 0 {
		goto bS
	}
bT:
	if l5 != 0 {
		goto bU
	}
	fW = 11291588
bV:
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ja
	*(*int32)(unsafe.Add(a, uint32(l3))) = fU
	m.StepsLeft = b
	return
bW:
	h = f
	goto b
h:
	goto bW
k:
	t = 0
	c = ci
	goto e
bX:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = 1
	c = fq
	goto e
x:
	switch fp - 4 {
	case 0, 2, 3, 4:
		goto bX
	case 1:
		fr = aJ
		goto aT
	case 5:
		ci = aJ
		goto k
	default:
		fq = aJ
		goto w
	}
bY:
	fo = c + 1
	m.StepsLeft = b - 1
	Fn1270(m, e, c, fo)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	aJ = fo
	fp = 9
	goto x
l:
	aG = cf + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aG) {
		h = c
		goto b
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	fe = aG + 1
	if iB == 32 {
		aG = fe
		goto bZ
	}
	ff = fe - 1
	m.StepsLeft = b - 1
	Fn1270(m, e, c, ff)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = 5
	t = 6
	f = ff
	goto e
b0:
	if d4 != 32 {
		y = c
		goto f
	}
	aF = c + 2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aF) {
		h = c
		goto b
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	fd = aF + 1
	if fc == 32 {
		aF = fd
		goto b1
	}
	if fc != 61 {
		y = c
		goto f
	}
	cf = fd - 1
	goto l
y:
	d7 = d6 + 1
	m.StepsLeft = b - 1
	Fn1270(m, e, g, d7)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[42])))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	if hw == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	hx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if hx != 4 {
		goto c
	}
	d8 = 8460220
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if d9 != 0 {
		goto b2
	}
	ed = d8
b3:
	bB = ed
	bC = 0
z:
	m.StepsLeft = b - 1
	hA = Fn6299(m, bC)
	a = m.M
	b = m.StepsLeft
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	m.StepsLeft = b - 1
	hC = Fn6299(m, hB)
	a = m.M
	b = m.StepsLeft
	if hA-hC != 0 {
		goto c
	}
	if l5 != 0 {
		goto b4
	}
	ee = 11291624
b5:
	bD = *(*int32)(unsafe.Add(a, uint32(ee)))
	if bD == 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if ef == 0 {
		goto j
	}
	if l5 != 0 {
		goto b6
	}
	eg = 11291620
b7:
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.StepsLeft = b - 1
	v = Fn821(m, bD+16, ef)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	if eh != 0 {
		goto b8
	}
	bE = 11291644
b9:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au == 0 {
		goto m
	}
	ei = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ei == 4 {
		goto ca
	}
	eo = au
	ep = ei
cb:
	if ep == 5 {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	Fn820(m, v)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
c:
	ci = d7
	goto k
A:
	m.StepsLeft = b - 1
	Fn1270(m, e, g, bv)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	ci = bv
	goto k
ce:
	d5 = g + 1
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if hs == 62 {
		d6 = d5
		goto y
	}
	bv = d5
	goto A
n:
	bv = g + 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = 3
	t = 4
	c = g
	goto e
cf:
	if 26 <= uint32((C-97)&255) {
		goto n
	}
	goto B
aP:
	if d-c < 2 {
		h = c
		goto b
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d3 == 61 {
		cf = c
		goto l
	}
	if d3 != 32 {
		y = c
		goto f
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4 != 61 {
		goto b0
	}
	cf = c + 1
	goto l
aO:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(65 <= uint32(bk))&(base.B2i32(uint32(bk) < 91)|base.B2i32(uint32((bk-97)&255) <= 25)) == 0 {
		goto cg
	}
	bl = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bl + c + 1
	if uint32(d) <= uint32(dH) {
		h = c
		goto b
	}
	D = bl + 1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	hf = int32(*(*int8)(unsafe.Add(a, uint32(he)+uint32(_consts[44]))))
	if hf < 0 {
		bl = D
		goto ch
	}
	dI = D + c
	m.StepsLeft = b - 1
	Fn1270(m, e, c, dI)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if l5 != 0 {
		goto ci
	}
	dJ = 11291560
cj:
	if l5 != 0 {
		goto ck
	}
	I = 920
cl:
	dK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	if dK == 0 {
		at = D
		goto C
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = dL
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	if bm == dL {
		at = D
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = dM + D
	if l5 != 0 {
		goto cm
	}
	dN = 924
cn:
	hh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[42])))
	if uint32(bn) < uint32(hh) {
		dP = bn
		dQ = bm
		dR = dM
		goto co
	}
	at = bn
C:
	m.StepsLeft = b - 1
	hi = Fn4905(m, dJ, at, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	hk = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = at
	dQ = dO
	dR = hk
co:
	if D != 0 {
		goto cp
	}
cq:
	hl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(hl)+12)) = dP
	if l5 != 0 {
		goto cr
	}
	dS = 992
cs:
	hm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[42])))
	if hm == 1 {
		goto ct
	}
cu:
	d1 = 0
cv:
	if l5 != 0 {
		goto cw
	}
	d2 = 11291636
cx:
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = 4
	t = 5
	c = dI
	goto e
aN:
	if l5 != 0 {
		goto cy
	}
	ar = 944
cz:
	if l5 != 0 {
		goto cA
	}
	bj = 952
cB:
	if l5 != 0 {
		goto cC
	}
	dD = 11291584
cD:
	g = c
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d-g < 2 {
		h = g
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[45]))))
	if g9 < 0 {
		goto cF
	}
	if uint32(C) <= 62 {
		goto cG
	}
	if 90 < uint32(C) {
		goto cf
	}
	if uint32(C) <= 64 {
		goto n
	}
	goto B
aM:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gz = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[46]))))
	if 0 <= gz {
		goto bY
	}
	aY = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = aY + c + 1
	if uint32(d) <= uint32(cZ) {
		h = c
		goto b
	}
	B = aY + 1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(gA)+uint32(_consts[46]))))
	if gB < 0 {
		aY = B
		goto cH
	}
	c0 = B + c
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	if c1 == 0 {
		am = B
		goto D
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = c2
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	if aZ == c2 {
		am = B
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a0 = c3 + B
	if l5 != 0 {
		goto cI
	}
	c4 = 916
cJ:
	gC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[42])))
	if uint32(a0) < uint32(gC) {
		c6 = a0
		c7 = aZ
		c8 = c3
		goto cK
	}
	am = a0
D:
	m.StepsLeft = b - 1
	gD = Fn4905(m, e, am, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	gF = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = am
	c7 = c5
	c8 = gF
cK:
	if B != 0 {
		goto cL
	}
cM:
	gG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = c6
	an = 16
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	ao = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if uint32(an-16) < uint32(ao) {
		goto cO
	}
	if l5 != 0 {
		goto cP
	}
	db = 1000
cQ:
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[42])))
	ap = a1 + 16
	dd = 0
	n = 5381
	a3 = dd
	S = dd
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ap + a3
	de = ao + S
	if 8 <= uint32(de) {
		goto cS
	}
	H = ap - S
	switch de - 1 {
	case 0:
		goto cT
	case 1:
		dk = n
		a8 = H
		goto E
	case 2:
		goto cU
	case 3:
		di = n
		a6 = H
		goto F
	case 4:
		goto cV
	case 5:
		dg = n
		a4 = H
		goto G
	case 6:
		goto cW
	default:
		a9 = n
	}
cX:
	dn = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	do = dn + (gW|a9)<<2
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp == -1 {
		goto cZ
	}
	aq = dp + dn
	gX = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if gX != a9|-2147483648 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if ba == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if gY != ao {
		goto o
	}
	m.StepsLeft = b - 1
	gZ = Fn6380(m, ba+16, ap, ao)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		bb = aq
		goto H
	}
o:
	do = aq + 12
	goto cY
aL:
	q = c
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(q) {
		h = q
		goto b
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if gu != 60 {
		goto c1
	}
	cY = q + 1
	m.StepsLeft = b - 1
	Fn1270(m, e, q, cY)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = 1
	t = 2
	c = cY
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = 0
	fq = c
	goto w
c1:
	al = q + 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(al) {
		h = q
		goto b
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cW = al + 1
	if gv != 60 {
		al = cW
		goto c2
	}
	cX = cW - 1
	m.StepsLeft = b - 1
	Fn1270(m, e, q, cX)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	q = cX
	goto c0
cI:
	c4 = 780
	goto cJ
cL:
	base.MemoryCopy(m, c7+c8+16, c, B)
	goto cM
cO:
	c9 = a1 + an
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if uint32(a2-65) < 26 {
		goto c3
	}
	da = a2
c4:
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(da)
	an = an + 1
	goto cN
c3:
	da = a2 | 32
	goto c4
I:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = dB
	m.StepsLeft = b - 1
	Fn1270(m, e, c, c0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	if g8 != 0 {
		goto c5
	}
	dC = 3
c6:
	aJ = c0
	fp = dC
	goto x
cP:
	db = 864
	goto cQ
c7:
	if bb == 0 {
		goto c8
	}
	if l5 != 0 {
		goto c9
	}
	ds = 11291612
da:
	g0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = g0
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if g1 != 4 {
		goto J
	}
	dt = 8460220
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bc+16))))
	if du != 0 {
		goto db
	}
	dy = dt
dc:
	bh = dy
	bi = 0
K:
	m.StepsLeft = b - 1
	g4 = Fn6299(m, bi)
	a = m.M
	b = m.StepsLeft
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	m.StepsLeft = b - 1
	g6 = Fn6299(m, g5)
	a = m.M
	b = m.StepsLeft
	if g4-g6 != 0 {
		goto J
	}
	if l5 != 0 {
		goto dd
	}
	dz = 11291632
de:
	*(*int32)(unsafe.Add(a, uint32(dz))) = 1
df:
	dB = 2
	goto I
cS:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(r+7))))
	gI = int32(*(*int8)(unsafe.Add(a, uint32(r+6))))
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(r+5))))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(r+4))))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(r+3))))
	gM = int32(*(*int8)(unsafe.Add(a, uint32(r+2))))
	gN = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	gO = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	u = 33
	df = 8
	n = gH + (gI+(gJ+(gK+(gL+(gM+(gN+(gO+n*u)*u)*u)*u)*u)*u)*u)*u
	a3 = a3 + df
	S = S - df
	goto cR
L:
	gV = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	a9 = gV + dl*33
	goto cX
E:
	gU = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	dl = gU + dk*33
	dm = a8 + 1
	goto L
M:
	gT = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	dk = gT + dj*33
	a8 = a7 + 1
	goto E
F:
	gS = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	dj = gS + di*33
	a7 = a6 + 1
	goto M
N:
	gR = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	di = gR + dh*33
	a6 = a5 + 1
	goto F
G:
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	dh = gQ + dg*33
	a5 = a4 + 1
	goto N
cW:
	gP = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	dg = gP + n*33
	a4 = ap - S + 1
	goto G
cT:
	dl = n
	dm = H
	goto L
cU:
	dj = n
	a7 = H
	goto M
cV:
	dh = n
	a5 = H
	goto N
H:
	goto c7
cZ:
	bb = 0
	goto H
c8:
	if l5 != 0 {
		goto dg
	}
	dq = 11291612
dh:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	dB = dr
	goto I
dg:
	dq = 11291476
	goto dh
c9:
	ds = 11291476
	goto da
J:
	if l5 != 0 {
		goto di
	}
	dA = 11291632
dj:
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	goto df
db:
	bd = bc + 17
	T = dt
	be = 3
	U = du
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	dv = 0
	if base.B2i32(bf == dv)|base.B2i32(be == dv) != 0 {
		bh = T
		bi = U
		goto K
	}
	if U != bf {
		goto dl
	}
dm:
	bg = 1
	dw = T + bg
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if dx != 0 {
		bd = bd + bg
		T = dw
		be = be - bg
		U = dx
		goto dk
	}
	dy = dw
	goto dc
dl:
	m.StepsLeft = b - 1
	g2 = Fn6299(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g3 = Fn6299(m, bf)
	a = m.M
	b = m.StepsLeft
	if g2 != g3 {
		bh = T
		bi = U
		goto K
	}
	goto dm
dd:
	dz = 11291496
	goto de
di:
	dA = 11291496
	goto dj
c5:
	dC = 5
	goto c6
cy:
	ar = 808
	goto cz
cA:
	bj = 816
	goto cB
cC:
	dD = 11291448
	goto cD
cF:
	as = g + 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(as) {
		h = g
		goto b
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dE = as + 1
	hb = int32(*(*int8)(unsafe.Add(a, uint32(ha)+uint32(_consts[45]))))
	if hb < 0 {
		as = dE
		goto dn
	}
	dF = dE - 1
	m.StepsLeft = b - 1
	Fn1270(m, e, g, dF)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	g = dF
	goto cE
cG:
	if C == 47 {
		goto ce
	}
	if C != 62 {
		goto n
	}
	d6 = g
	goto y
cg:
	dG = c + 1
	m.StepsLeft = b - 1
	Fn1270(m, e, c, dG)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	y = dG
	goto f
ci:
	dJ = 11291424
	goto cj
ck:
	I = 784
	goto cl
cm:
	dN = 788
	goto cn
cp:
	base.MemoryCopy(m, dQ+dR+16, c, D)
	goto cq
cr:
	dS = 856
	goto cs
ct:
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	dT = 8451634
	dU = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if dU == 0 {
		goto do
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bo+16))))
	if dV != 0 {
		goto dp
	}
	dZ = dT
dq:
	bt = dZ
	bu = 0
O:
	m.StepsLeft = b - 1
	hp = Fn6299(m, bu)
	a = m.M
	b = m.StepsLeft
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	m.StepsLeft = b - 1
	hr = Fn6299(m, hq)
	a = m.M
	b = m.StepsLeft
	d0 = hp - hr
dr:
	if d0 == 0 {
		d1 = 1
		goto cv
	}
	goto cu
do:
	d0 = 0
	goto dr
dp:
	bp = bo + 17
	V = dT
	bq = dU - 1
	W = dV
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	dW = 0
	if base.B2i32(br == dW)|base.B2i32(bq == dW) != 0 {
		bt = V
		bu = W
		goto O
	}
	if W != br {
		goto dt
	}
du:
	bs = 1
	dX = V + bs
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if dY != 0 {
		bp = bp + bs
		V = dX
		bq = bq - bs
		W = dY
		goto ds
	}
	dZ = dX
	goto dq
dt:
	m.StepsLeft = b - 1
	hn = Fn6299(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ho = Fn6299(m, br)
	a = m.M
	b = m.StepsLeft
	if hn != ho {
		bt = V
		bu = W
		goto O
	}
	goto du
cw:
	d2 = 11291500
	goto cx
b2:
	bx = bw + 17
	X = d8
	by = 3
	Y = d9
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ea = 0
	if base.B2i32(bz == ea)|base.B2i32(by == ea) != 0 {
		bB = X
		bC = Y
		goto z
	}
	if Y != bz {
		goto dw
	}
dx:
	bA = 1
	eb = X + bA
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ec != 0 {
		bx = bx + bA
		X = eb
		by = by - bA
		Y = ec
		goto dv
	}
	ed = eb
	goto b3
dw:
	m.StepsLeft = b - 1
	hy = Fn6299(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hz = Fn6299(m, bz)
	a = m.M
	b = m.StepsLeft
	if hy != hz {
		bB = X
		bC = Y
		goto z
	}
	goto dx
j:
	cb = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[42])))
	if cb == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if ae == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[42])))
	if cc != 0 {
		goto dy
	}
	ce = ae
dz:
	m.StepsLeft = b - 1
	ix = Fn4905(m, dD, ce, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[42])))
	iz = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	e9 = ce
	fa = iz
	fb = e8
dA:
	if ae != 0 {
		goto dB
	}
dC:
	iA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(iA)+12)) = e9
	goto c
b4:
	ee = 11291488
	goto b5
b6:
	eg = 11291484
	goto b7
b8:
	bE = 11291508
	goto b9
m:
	eu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if eu == 0 {
		goto P
	}
	if eh != 0 {
		goto dD
	}
	ev = 1028
dE:
	hK = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[42])))
	if hK != 0 {
		goto g
	}
	hL = 11295496
	hM = *(*int32)(unsafe.Add(a, _consts[47]))
	E = *(*int32)(unsafe.Add(a, uint32(hM)+292))
	ew = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ew == 0 {
		goto dF
	}
	bP = ew
dG:
	bQ = *(*int32)(unsafe.Add(a, _consts[48]))
	hP = *(*int32)(unsafe.Add(a, _consts[49]))
	ex = *(*int32)(unsafe.Add(a, uint32(bQ+(hP|bP)<<2)))
	if ex == -1 {
		goto Q
	}
	bR = ex + bQ
	ey = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if ey == E {
		bT = bR
		goto R
	}
	av = bR
	aw = ey
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 0)|base.B2i32(hQ != bP) != 0 {
		goto S
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ez != hR {
		goto S
	}
	m.StepsLeft = b - 1
	hS = Fn6380(m, aw+16, E+16, ez)
	a = m.M
	b = m.StepsLeft
	if hS == 0 {
		bT = av
		goto R
	}
S:
	eA = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eA == -1 {
		goto Q
	}
	bS = eA + bQ
	eB = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if eB != E {
		av = bS
		aw = eB
		goto dH
	}
	bT = bS
R:
	ax = bT
dI:
	if ax == 0 {
		goto g
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if hT != 7 {
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ax)))
	bU = 8523950
	bV = 9
	eD = 0
	o = 5381
	j = eD
	Z = eD
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = bV + Z
	if 8 <= uint32(eE) {
		goto dK
	}
	J = bU - Z
	switch eE - 1 {
	case 0:
		goto dL
	case 1:
		eK = o
		b0 = J
		goto T
	case 2:
		goto dM
	case 3:
		eI = o
		bY = J
		goto U
	case 4:
		goto dN
	case 5:
		eG = o
		bW = J
		goto V
	case 6:
		goto dO
	default:
		b1 = o
	}
dP:
	eN = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	eO = eN + (h9|b1)<<2
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP == -1 {
		goto dR
	}
	ay = eP + eN
	ia = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if ia != b1|-2147483648 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if b2 == 0 {
		goto p
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ib != bV {
		goto p
	}
	m.StepsLeft = b - 1
	ic = Fn6380(m, b2+16, bU, bV)
	a = m.M
	b = m.StepsLeft
	if ic == 0 {
		az = ay
		goto W
	}
p:
	eO = ay + 12
	goto dQ
ca:
	ej = au + 16
	ek = 8444833
	if ej == ek {
		goto dS
	}
	bF = ej
	bG = ek
	bH = 4
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 0 {
		goto dU
	}
	bI = 1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[14]))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[14]))))
	if el == em {
		bF = bF + bI
		bG = bG + bI
		bH = bH - bI
		goto dT
	}
	bJ = el - em
X:
	if bJ == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	hG = *(*int32)(unsafe.Add(a, uint32(en)+12))
	eo = en
	ep = hG
	goto cb
dS:
	bJ = 0
	goto X
dU:
	bJ = 0
	goto X
cc:
	eq = eo + 16
	er = 8420451
	if eq == er {
		goto dV
	}
	bK = eq
	bL = er
	bM = 5
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 0 {
		goto dX
	}
	bN = 1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[14]))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[14]))))
	if es == et {
		bK = bK + bN
		bL = bL + bN
		bM = bM - bN
		goto dW
	}
	bO = es - et
Y:
	if bO == 0 {
		goto m
	}
	goto cd
dV:
	bO = 0
	goto Y
dX:
	bO = 0
	goto Y
P:
	m.StepsLeft = b - 1
	Fn820(m, v)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto j
g:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eZ == 0 {
		goto dY
	}
	b6 = eZ
dZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(b7+(iq|b6)<<2)))
	if e0 == -1 {
		goto Z
	}
	b8 = e0 + b7
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if e1 == F {
		ca = b8
		goto aa
	}
	aD = b8
	aE = e1
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if base.B2i32(aE == 0)|base.B2i32(ir != b6) != 0 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	is = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if e2 != is {
		goto ab
	}
	m.StepsLeft = b - 1
	it = Fn6380(m, aE+16, F+16, e2)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		ca = aD
		goto aa
	}
ab:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if e3 == -1 {
		goto Z
	}
	b9 = e3 + b7
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if e4 != F {
		aD = b9
		aE = e4
		goto d0
	}
	ca = b9
aa:
	e5 = ca
d1:
	m.StepsLeft = b - 1
	Fn820(m, v)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if e5 == 0 {
		goto c
	}
	goto j
dD:
	ev = 892
	goto dE
dF:
	m.StepsLeft = b - 1
	hN = Fn4386(m, E)
	a = m.M
	b = m.StepsLeft
	hO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bP = hO
	goto dG
Q:
	ax = 0
	goto dI
d2:
	if az == 0 {
		goto g
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if id != 6 {
		goto g
	}
	eQ = eu + 16
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	m.StepsLeft = b - 1
	x = Fn4873(m, aa&-8+24)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	ab = x + 16
	if aa != 0 {
		goto d3
	}
d4:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+aa))) = uint8(eS)
	eT = 58
	m.StepsLeft = b - 1
	eU = Fn6385(m, ab, eT)
	a = m.M
	b = m.StepsLeft
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if ig == eT {
		goto d5
	}
	aA = eS
d6:
	if aA != 0 {
		goto d7
	}
d8:
	b3 = 0
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eV == b3 {
		aB = eQ
		aC = b3
		goto q
	}
	b4 = x + 17
	ac = eQ
	ad = eV
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b5 == 0 {
		goto ea
	}
	if ad == b5 {
		goto ac
	}
	m.StepsLeft = b - 1
	ii = Fn6299(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ij = Fn6299(m, b5)
	a = m.M
	b = m.StepsLeft
	if ii == ij {
		goto ac
	}
	aB = ac
	aC = ad
q:
	m.StepsLeft = b - 1
	ik = Fn6299(m, aC)
	a = m.M
	b = m.StepsLeft
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	m.StepsLeft = b - 1
	im = Fn6299(m, il)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	m.StepsLeft = b - 1
	Fn4827(m, x)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if ik-im == 0 {
		goto P
	}
	goto g
dK:
	hU = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))))
	hW = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))))
	hX = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))))
	hY = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))))
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))))
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))))
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	w = 33
	eF = 8
	o = hU + (hV+(hW+(hX+(hY+(hZ+(h0+(h1+o*w)*w)*w)*w)*w)*w)*w)*w
	j = j + eF
	Z = Z - eF
	goto dJ
ad:
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	b1 = h8 + eL*33
	goto dP
T:
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	eL = h7 + eK*33
	eM = b0 + 1
	goto ad
ae:
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	eK = h6 + eJ*33
	b0 = bZ + 1
	goto T
U:
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	eJ = h5 + eI*33
	bZ = bY + 1
	goto ae
af:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eI = h4 + eH*33
	bY = bX + 1
	goto U
V:
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eH = h3 + eG*33
	bX = bW + 1
	goto af
dO:
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	eG = h2 + o*33
	bW = bU - Z + 1
	goto V
dL:
	eL = o
	eM = J
	goto ad
dM:
	eJ = o
	bZ = J
	goto ae
dN:
	eH = o
	bX = J
	goto af
W:
	goto d2
dR:
	az = 0
	goto W
d3:
	base.MemoryCopy(m, ab, eR+16, aa)
	goto d4
d5:
	aA = eU
	goto d6
d7:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ih)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA - ab
	goto d8
eb:
	aB = eX
	aC = b3
	goto q
ea:
	aB = ac
	aC = ad
	goto q
ac:
	eW = 1
	eX = ac + eW
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if eY != 0 {
		b4 = b4 + eW
		ac = eX
		ad = eY
		goto d9
	}
	goto eb
dY:
	m.StepsLeft = b - 1
	io = Fn4386(m, F)
	a = m.M
	b = m.StepsLeft
	ip = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b6 = ip
	goto dZ
Z:
	e5 = 0
	goto d1
dy:
	e6 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = e6 + ae
	if l5 != 0 {
		goto ec
	}
	e7 = 948
ed:
	iw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[42])))
	if uint32(cd) < uint32(iw) {
		e9 = cd
		fa = e6
		fb = cc
		goto dA
	}
	ce = cd
	goto dz
ec:
	e7 = 812
	goto ed
dB:
	base.MemoryCopy(m, fa+fb+16, cb+16, ae)
	goto dC
aQ:
	aI = f + 1
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aI) {
		goto h
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	fg = aI + 1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[43]))))
	if iF&32 != 0 {
		aI = fg
		goto ee
	}
	fh = fg - 1
	m.StepsLeft = b - 1
	Fn1271(m, e, f, fh, 0, 32)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	y = fh
	goto f
ef:
	m.StepsLeft = b - 1
	Fn1271(m, e, f, L, 1, 39)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	y = L
	goto f
eg:
	ch = fl
	L = f + 2
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = ch & 255
	if base.B2i32(fn == 39)|base.B2i32(fn == 62) == 0 {
		goto ei
	}
	if uint32(ch&255) <= 39 {
		goto ef
	}
	N = fk
	goto i
ej:
	cg = fj
	K = f + 2
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = cg & 255
	if base.B2i32(fm == 34)|base.B2i32(fm == 62) == 0 {
		goto el
	}
	if 34 < uint32(cg&255) {
		N = fi
		goto i
	}
	m.StepsLeft = b - 1
	Fn1271(m, e, f, K, 1, 34)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	y = K
	goto f
em:
	fk = f + 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fl == 62 {
		N = fk
		goto i
	}
	goto eg
en:
	fi = f + 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fj == 62 {
		N = fi
		goto i
	}
	goto ej
aR:
	if uint32(aH) < 35 {
		goto en
	}
	if uint32(aH) < 40 {
		goto em
	}
	goto aS
el:
	if uint32(d) <= uint32(K) {
		goto h
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cg = iH
	K = K + 1
	goto ek
ei:
	if uint32(d) <= uint32(L) {
		goto h
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ch = iJ
	L = L + 1
	goto eh
bm:
	af = d - h
	goto bn
bo:
	if af != 0 {
		goto eo
	}
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	ft = iN
	goto bp
eo:
	base.MemoryCopy(m, fs+16, h, af)
	goto ep
bq:
	cj = 11291448
	goto br
u:
	fF = fD
	fG = fE
	fH = cp
	cq = cp
	goto bB
bv:
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	iT = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = 0
	fE = fC + 16
	cp = iT
	goto u
bs:
	p = 808
	goto bt
bu:
	fu = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ag = fu
	fw = fu
	fx = ck
	goto bw
by:
	fB = 812
	goto bz
bC:
	base.MemoryCopy(m, fL+fM+16, fK, cr)
	goto bD
bE:
	fP = 11291444
	goto bF
bG:
	cs = 792
	goto bH
bI:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if i2&64 != 0 {
		goto ag
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	fQ = i3 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fQ
	if fQ != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4827(m, ai)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42]))) = 0
	goto bJ
bK:
	fR = 11291436
	goto bL
bM:
	ct = 848
	goto bN
bO:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if i5&64 != 0 {
		goto ah
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	fS = i6 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fS
	if fS != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4827(m, aj)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[42]))) = 0
	goto bP
bQ:
	fT = 11291492
	goto bR
bS:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if jc&64 != 0 {
		goto ai
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ak)))
	fV = jd - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fV
	if fV != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4827(m, ak)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42]))) = 0
	goto bT
bU:
	fW = 11291452
	goto bV
}
func Fn1494(m *base.Module, l0 int32, l1 int32) {
	ao := m.StepsLeft
	d := m.M
	var du, e, dk, ap, j, by, aq, k, dl, dm, l, ar, bz, n, bA, dn int32
	var c, o, as, bB, bC, p, q, at, do, r, au, bD, s, t, u, av int32
	var v, w, bE, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aw, am, an, ax, ay int32
	var az, aA, aB, bF, bG, bH, bI, bJ, dp, dq, dr, a, f, bK, b, aC int32
	var aD, bL, aE, bM, bN, aF, aG, bO, bP, aH, aI, bQ, aJ, bR, bS, aK int32
	var aL, bT, bU, aM, aN, bV, aO, bW, bX, aP, aQ, bY, bZ, aR, aS, aT int32
	var b0, b1, b2, b3, b4, b5, g, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aU, aV, cG, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, cH, bx, cI, cJ, i, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ds, di, dj, dt int32
	du = m.G0
	e = du + -64
	m.G0 = e
	dk = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(d, uint32(l0)))
	k = 0
	for {
		ao--
		if ao < 0 {
			ao = base.StepsOut(m, ao)
		}
		if k != 64 {
			dl = *(*int32)(unsafe.Add(d, uint32(l1+k)))
			dm = 16711935
			*(*int32)(unsafe.Add(d, uint32(k+e))) = base.I32_rotr(dl&dm, int32(8)) | base.I32_rotr(dl, int32(24))&dm
			k = k + 4
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(d, uint32(e)+56))
	ar = *(*int32)(unsafe.Add(d, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(d, uint32(e)+24))
	n = *(*int32)(unsafe.Add(d, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(d, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(d, uint32(e)))
	c = 1
	o = base.I32_rotl(n^(bA^dn^ar), c)
	as = *(*int32)(unsafe.Add(d, uint32(e)+44))
	bB = *(*int32)(unsafe.Add(d, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(d, uint32(e)+12))
	p = base.I32_rotl(o^(as^(bB^bC)), c)
	q = base.I32_rotl(l^(ar^bz)^p, c)
	at = *(*int32)(unsafe.Add(d, uint32(e)+36))
	do = *(*int32)(unsafe.Add(d, uint32(e)+4))
	r = base.I32_rotl(at^(bC^do)^l, c)
	au = *(*int32)(unsafe.Add(d, uint32(e)+48))
	bD = *(*int32)(unsafe.Add(d, uint32(e)+16))
	s = base.I32_rotl(r^(au^(bz^bD)), c)
	t = base.I32_rotl(at^as^r^q, c)
	u = base.I32_rotl(t^(l^au^s), c)
	av = *(*int32)(unsafe.Add(d, uint32(e)+40))
	v = *(*int32)(unsafe.Add(d, uint32(e)+60))
	w = base.I32_rotl(v^(bA^bD^av), c)
	bE = *(*int32)(unsafe.Add(d, uint32(e)+28))
	x = base.I32_rotl(w^(bE^bB^n), c)
	y = base.I32_rotl(av^ar^o^x, c)
	z = base.I32_rotl(y^(n^as^p), c)
	A = base.I32_rotl(z^(l^o^q), c)
	B = base.I32_rotl(A^(p^r^t), c)
	C = base.I32_rotl(q^s^u^B, c)
	D = base.I32_rotl(at^bE^v^s, c)
	E = base.I32_rotl(D^(av^au^w), c)
	F = base.I32_rotl(r^v^D^u, c)
	G = base.I32_rotl(E^(s^w)^F, c)
	H = base.I32_rotl(t^D^F^C, c)
	I = base.I32_rotl(H^(u^E^G), c)
	J = base.I32_rotl(n^v^x^E, c)
	K = base.I32_rotl(J^(o^w^y), c)
	L = base.I32_rotl(K^(p^x^z), c)
	N = base.I32_rotl(L^(q^y^A), c)
	O = base.I32_rotl(N^(t^z^B), c)
	P = base.I32_rotl(O^(u^A^C), c)
	Q = base.I32_rotl(P^(B^F^H), c)
	R = base.I32_rotl(C^G^I^Q, c)
	S = base.I32_rotl(x^D^J^G, c)
	T = base.I32_rotl(S^(y^E^K), c)
	U = base.I32_rotl(F^J^S^I, c)
	V = base.I32_rotl(T^(G^K)^U, c)
	W = base.I32_rotl(H^S^U^R, c)
	X = base.I32_rotl(W^(I^T^V), c)
	Y = base.I32_rotl(z^J^L^T, c)
	Z = base.I32_rotl(Y^(A^K^N), c)
	aa = base.I32_rotl(Z^(B^L^O), c)
	ab = base.I32_rotl(aa^(C^N^P), c)
	ac = base.I32_rotl(ab^(H^O^Q), c)
	ad = base.I32_rotl(ac^(I^P^R), c)
	ae = base.I32_rotl(ad^(Q^U^W), c)
	af = base.I32_rotl(R^V^X^ae, c)
	*(*int32)(unsafe.Add(d, uint32(e))) = af
	ag = base.I32_rotl(L^S^Y^V, c)
	ah = base.I32_rotl(N^T^Z^ag, c)
	ai = base.I32_rotl(ah^(O^Y^aa), c)
	aj = base.I32_rotl(U^Y^ag^X, c)
	ak = base.I32_rotl(aj^(V^Z^ah), c)
	al = base.I32_rotl(ag^aa^ai^ak, c)
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = al
	aw = base.I32_rotl(W^ag^aj^af, c)
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = aw
	am = base.I32_rotl(P^Z^ab^ai, c)
	an = base.I32_rotl(am^(Q^aa^ac), c)
	ax = base.I32_rotl(an^(R^ab^ad), c)
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = ax
	ay = base.I32_rotl(ab^ah^am^al, c)
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = ay
	az = base.I32_rotl(W^ac^ae^ax, c)
	*(*int32)(unsafe.Add(d, uint32(e)+20)) = az
	aA = base.I32_rotl(ac^ai^an^ay, c)
	*(*int32)(unsafe.Add(d, uint32(e)+28)) = aA
	aB = base.I32_rotl(X^ah^ak^aw, c)
	*(*int32)(unsafe.Add(d, uint32(e)+24)) = aB
	bF = base.I32_rotl(X^ad^af^az, c)
	*(*int32)(unsafe.Add(d, uint32(e)+32)) = bF
	bG = base.I32_rotl(ai^aj^al^aB, c)
	*(*int32)(unsafe.Add(d, uint32(e)+36)) = bG
	bH = base.I32_rotl(ae^aj^aw^bF, c)
	*(*int32)(unsafe.Add(d, uint32(e)+44)) = bH
	bI = base.I32_rotl(ad^am^ax^aA, c)
	*(*int32)(unsafe.Add(d, uint32(e)+40)) = bI
	bJ = base.I32_rotl(ak^am^ay^bG, c)
	*(*int32)(unsafe.Add(d, uint32(e)+48)) = bJ
	dp = base.I32_rotl(al^an^aA^bJ, c)
	*(*int32)(unsafe.Add(d, uint32(e)+60)) = dp
	dq = base.I32_rotl(af^ak^aB^bH, c)
	*(*int32)(unsafe.Add(d, uint32(e)+56)) = dq
	dr = base.I32_rotl(ae^an^az^bI, c)
	*(*int32)(unsafe.Add(d, uint32(e)+52)) = dr
	a = 5
	f = 1518500249
	bK = dn + (base.I32_rotl(aq, a) + dk + ((ap^j)&by ^ ap)) + f
	b = 30
	aC = base.I32_rotl(bK, b)
	aD = base.I32_rotl(by, b)
	bL = do + (ap + ((aD^j)&aq ^ j)) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(aq, b)
	bM = bA + j + (bK&(aD^aE) ^ aD) + base.I32_rotl(bL, a) + f
	bN = bC + aD + (bL&(aC^aE) ^ aE) + base.I32_rotl(bM, a) + f
	aF = base.I32_rotl(bM, b)
	aG = base.I32_rotl(bL, b)
	bO = aE + bD + (bM&(aC^aG) ^ aC) + base.I32_rotl(bN, a) + f
	bP = bB + aC + (bN&(aF^aG) ^ aG) + base.I32_rotl(bO, a) + f
	aH = base.I32_rotl(bP, b)
	aI = base.I32_rotl(bN, b)
	bQ = aG + bz + (bO&(aF^aI) ^ aF) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bO, b)
	bR = aF + bE + (bP&(aJ^aI) ^ aI) + base.I32_rotl(bQ, a) + f
	bS = ar + aI + (bQ&(aH^aJ) ^ aJ) + base.I32_rotl(bR, a) + f
	aK = base.I32_rotl(bR, b)
	aL = base.I32_rotl(bQ, b)
	bT = aJ + at + (bR&(aL^aH) ^ aH) + base.I32_rotl(bS, a) + f
	bU = av + aH + (bS&(aK^aL) ^ aL) + base.I32_rotl(bT, a) + f
	aM = base.I32_rotl(bU, b)
	aN = base.I32_rotl(bS, b)
	bV = aL + as + (bT&(aN^aK) ^ aK) + base.I32_rotl(bU, a) + f
	aO = base.I32_rotl(bT, b)
	bW = aK + au + (bU&(aO^aN) ^ aN) + base.I32_rotl(bV, a) + f
	bX = n + aN + (bV&(aM^aO) ^ aO) + base.I32_rotl(bW, a) + f
	aP = base.I32_rotl(bW, b)
	aQ = base.I32_rotl(bV, b)
	bY = l + aO + (bW&(aM^aQ) ^ aM) + base.I32_rotl(bX, a) + f
	bZ = v + aM + (bX&(aP^aQ) ^ aQ) + base.I32_rotl(bY, a) + f
	aR = base.I32_rotl(bZ, b)
	aS = base.I32_rotl(bY, b)
	aT = base.I32_rotl(bX, b)
	b0 = o + aQ + (bY&(aT^aP) ^ aP) + base.I32_rotl(bZ, a) + f
	b1 = r + aP + (bZ&(aS^aT) ^ aT) + base.I32_rotl(b0, a) + f
	b2 = base.I32_rotl(b1, b)
	b3 = base.I32_rotl(b0, b)
	b4 = aT + w + (b0&(aR^aS) ^ aS) + base.I32_rotl(b1, a) + f
	b5 = aS + p + (b1&(aR^b3) ^ aR) + base.I32_rotl(b4, a) + f
	g = 1859775393
	b6 = s + aR + (b2 ^ b3 ^ b4) + base.I32_rotl(b5, a) + g
	b7 = base.I32_rotl(b6, b)
	b8 = base.I32_rotl(b5, b)
	b9 = base.I32_rotl(b4, b)
	ca = b3 + x + (b9 ^ b2 ^ b5) + base.I32_rotl(b6, a) + g
	cb = q + b2 + (b8 ^ b9 ^ b6) + base.I32_rotl(ca, a) + g
	cc = base.I32_rotl(cb, b)
	cd = base.I32_rotl(ca, b)
	ce = b9 + D + (b8 ^ b7 ^ ca) + base.I32_rotl(cb, a) + g
	cf = b8 + y + (b7 ^ cd ^ cb) + base.I32_rotl(ce, a) + g
	cg = t + b7 + (cc ^ cd ^ ce) + base.I32_rotl(cf, a) + g
	ch = base.I32_rotl(cg, b)
	ci = base.I32_rotl(cf, b)
	cj = base.I32_rotl(ce, b)
	ck = cd + E + (cj ^ cc ^ cf) + base.I32_rotl(cg, a) + g
	cl = cc + z + (ci ^ cj ^ cg) + base.I32_rotl(ck, a) + g
	cm = base.I32_rotl(cl, b)
	cn = base.I32_rotl(ck, b)
	co = cj + u + (ci ^ ch ^ ck) + base.I32_rotl(cl, a) + g
	cp = ci + J + (ch ^ cn ^ cl) + base.I32_rotl(co, a) + g
	cq = A + ch + (cm ^ cn ^ co) + base.I32_rotl(cp, a) + g
	cr = base.I32_rotl(cq, b)
	cs = base.I32_rotl(cp, b)
	ct = base.I32_rotl(co, b)
	cu = cn + F + (ct ^ cm ^ cp) + base.I32_rotl(cq, a) + g
	cv = cm + K + (cs ^ ct ^ cq) + base.I32_rotl(cu, a) + g
	cw = base.I32_rotl(cv, b)
	cx = base.I32_rotl(cu, b)
	cy = ct + B + (cs ^ cr ^ cu) + base.I32_rotl(cv, a) + g
	cz = cs + G + (cr ^ cx ^ cv) + base.I32_rotl(cy, a) + g
	cA = L + cr + (cw ^ cx ^ cy) + base.I32_rotl(cz, a) + g
	cB = base.I32_rotl(cA, b)
	cC = base.I32_rotl(cy, b)
	cD = cx + C + (cC ^ cw ^ cz) + base.I32_rotl(cA, a) + g
	cE = base.I32_rotl(cz, b)
	cF = cw + S + (cC ^ cE ^ cA) + base.I32_rotl(cD, a) + g
	aU = N + cC + (cD ^ (cB ^ cE)) + base.I32_rotl(cF, a) + g
	aV = base.I32_rotl(cF, b)
	cG = base.I32_rotl(cD, b)
	aW = cE + H + (cB ^ cG ^ cF) + base.I32_rotl(aU, a) + g
	h = 1894007588
	aX = T + cB + ((aU|aV)&cG | aU&aV) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aX, b)
	aZ = base.I32_rotl(aU, b)
	a0 = base.I32_rotl(aW, b)
	a1 = cG + O + ((aZ|aW)&aV | aZ&aW) + base.I32_rotl(aX, a) - h
	a2 = aV + I + ((aX|a0)&aZ | aX&a0) + base.I32_rotl(a1, a) - h
	a3 = Y + aZ + (a0&(a1|aY) | a1&aY) + base.I32_rotl(a2, a) - h
	a4 = base.I32_rotl(a2, b)
	a5 = base.I32_rotl(a1, b)
	a6 = a0 + P + ((a2|a5)&aY | a2&a5) + base.I32_rotl(a3, a) - h
	a7 = U + aY + ((a3|a4)&a5 | a3&a4) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a7, b)
	a9 = base.I32_rotl(a3, b)
	ba = base.I32_rotl(a6, b)
	bb = a5 + Z + ((a6|a9)&a4 | a6&a9) + base.I32_rotl(a7, a) - h
	bc = a4 + Q + ((a7|ba)&a9 | a7&ba) + base.I32_rotl(bb, a) - h
	bd = V + a9 + (ba&(bb|a8) | bb&a8) + base.I32_rotl(bc, a) - h
	be = base.I32_rotl(bc, b)
	bf = base.I32_rotl(bb, b)
	bg = ba + aa + ((bf|bc)&a8 | bf&bc) + base.I32_rotl(bd, a) - h
	bh = R + a8 + ((bd|be)&bf | bd&be) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bh, b)
	bj = base.I32_rotl(bd, b)
	bk = base.I32_rotl(bg, b)
	bl = bf + ag + ((bg|bj)&be | bg&bj) + base.I32_rotl(bh, a) - h
	bm = be + ab + ((bh|bk)&bj | bh&bk) + base.I32_rotl(bl, a) - h
	bn = W + bj + (bk&(bl|bi) | bl&bi) + base.I32_rotl(bm, a) - h
	bo = base.I32_rotl(bm, b)
	bp = base.I32_rotl(bl, b)
	bq = bk + ah + ((bp|bm)&bi | bp&bm) + base.I32_rotl(bn, a) - h
	br = ac + bi + ((bn|bo)&bp | bn&bo) + base.I32_rotl(bq, a) - h
	bs = base.I32_rotl(br, b)
	bt = base.I32_rotl(bn, b)
	bu = base.I32_rotl(bq, b)
	bv = bp + X + ((bq|bt)&bo | bq&bt) + base.I32_rotl(br, a) - h
	bw = bo + ai + (bt&(br|bu) | br&bu) + base.I32_rotl(bv, a) - h
	cH = base.I32_rotl(bw, b)
	bx = base.I32_rotl(bv, b)
	cI = bt + ad + ((bv|bs)&bu | bv&bs) + base.I32_rotl(bw, a) - h
	cJ = bu + aj + ((bw|bx)&bs | bw&bx) + base.I32_rotl(cI, a) - h
	i = 899497514
	cK = am + bs + (cH ^ bx ^ cI) + base.I32_rotl(cJ, a) - i
	cL = base.I32_rotl(cK, b)
	cM = base.I32_rotl(cJ, b)
	cN = base.I32_rotl(cI, b)
	cO = bx + ae + (cN ^ cH ^ cJ) + base.I32_rotl(cK, a) - i
	cP = cH + ak + (cM ^ cN ^ cK) + base.I32_rotl(cO, a) - i
	cQ = base.I32_rotl(cP, b)
	cR = base.I32_rotl(cO, b)
	cS = cN + an + (cL ^ cM ^ cO) + base.I32_rotl(cP, a) - i
	cT = cM + af + (cR ^ cL ^ cP) + base.I32_rotl(cS, a) - i
	cU = al + cL + (cQ ^ cR ^ cS) + base.I32_rotl(cT, a) - i
	cV = base.I32_rotl(cU, b)
	cW = base.I32_rotl(cT, b)
	cX = base.I32_rotl(cS, b)
	cY = cR + ax + (cX ^ cQ ^ cT) + base.I32_rotl(cU, a) - i
	cZ = cQ + aw + (cW ^ cX ^ cU) + base.I32_rotl(cY, a) - i
	c0 = base.I32_rotl(cZ, b)
	c1 = base.I32_rotl(cY, b)
	c2 = cX + ay + (cV ^ cW ^ cY) + base.I32_rotl(cZ, a) - i
	c3 = cW + az + (c1 ^ cV ^ cZ) + base.I32_rotl(c2, a) - i
	c4 = aB + cV + (c0 ^ c1 ^ c2) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	c7 = base.I32_rotl(c2, b)
	c8 = c1 + aA + (c7 ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	c9 = c0 + bF + (c6 ^ c7 ^ c4) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	db = base.I32_rotl(c8, b)
	dc = c7 + bG + (c5 ^ c6 ^ c8) + base.I32_rotl(c9, a) - i
	dd = c6 + bI + (db ^ c5 ^ c9) + base.I32_rotl(dc, a) - i
	de = bH + c5 + (da ^ db ^ dc) + base.I32_rotl(dd, a) - i
	df = base.I32_rotl(de, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+16)) = dk + df
	dg = base.I32_rotl(dc, b)
	dh = db + bJ + (dg ^ da ^ dd) + base.I32_rotl(de, a) - i
	ds = base.I32_rotl(dh, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+12)) = ap + ds
	di = base.I32_rotl(dd, b)
	dj = da + dr + (di ^ dg ^ de) + base.I32_rotl(dh, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = j + base.I32_rotl(dj, b)
	dt = dg + dq + (df ^ di ^ dh) + base.I32_rotl(dj, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = dt + by
	*(*int32)(unsafe.Add(d, uint32(l0))) = aq + dp + di + (df ^ ds ^ dj) + base.I32_rotl(dt, a) - i
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e - -64
	m.StepsLeft = ao
	return
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eP, c, cx, eQ, e, aU, x, cy, u, eR, eS, bp, bq, br, bs int32
	var D, L, N, aV, an, E, aW, cz, bt, aX, bu, cA, ab, eT, bv, eU int32
	var cB, cC, cD, cE, bw, cF, cG, aY, aZ, ao, T, ac, a0, a1, cH, eV int32
	var eW, bx, cI, eX, ap, by, cJ, cK, cL, O, bz, cM, aq, cN, cO, a2 int32
	var cP, cQ, bA, cR, cS, cT, eY, eZ, cU, e0, e1, e2, cV, a3, cW, cX int32
	var e3, ar, cY, cZ, e4, c0, c1, c2, e5, c3, ad, c4, e6, e7, c5, ae int32
	var c6, c7, e8, as, e9, fa, fb, bB, c8, bC, bD, c9, da, fc, bE, bF int32
	var db, dc, fd, dd, fe, ff, fg, fh, fi, de, df, dg, dh, di, fj, fk int32
	var fl, fm, dj, dk, af, at, y, z, P, A, ag, au, bG, a4, fn, dl int32
	var bH, a5, dm, dn, fo, fp, bI, fq, do, a6, bJ, d, v, dp, fr, fs int32
	var dq, dr, ft, a7, av, w, ds, dt, fu, a8, ah, bK, du, dv, aw, fv int32
	var fw, fx, fy, dw, dx, dy, dz, q, i, t, g, h, dA, dB, dC, a9 int32
	var dD, dE, fz, f, bL, bM, bN, dF, dG, dH, dI, dJ, ax, dK, dL, ay int32
	var fA, fB, fC, az, aA, fD, dM, fE, fF, dN, dO, dP, ai, B, bO, bP int32
	var ba, bQ, bR, aB, aC, dQ, dR, fG, aj, ak, U, dS, bS, fH, dT, dU int32
	var bT, aD, dV, fI, dW, dX, aE, fJ, fK, fL, fM, aF, fN, fO, fP, dY int32
	var dZ, V, r, j, Q, I, bU, d0, d1, bb, bV, d2, bW, R, S, bX int32
	var bY, fQ, J, F, G, s, bZ, fR, d3, H, b0, b1, aG, fS, d4, fT int32
	var fU, d5, d6, b2, aH, fV, fW, fX, aI, fY, bc, fZ, bd, f0, be, f1 int32
	var b3, al, d7, d8, d9, ea, b4, eb, ec, ed, b5, ee, ef, f2, aJ, am int32
	var aK, f3, eg, f4, f5, eh, ei, b6, aL, f6, f7, f8, f9, ej, ga, b7 int32
	var gb, W, bf, b8, ek, bg, gc, b9, el, ca, cb, em, cc, aM, cd, ce int32
	var cf, en, eo, aN, gd, ep, ge, gf, aO, bh, eq, er, es, et, eu, K int32
	var cg, X, Y, Z, bi, bj, ev, gg, ch, gh, ew, ex, ey, ci, cj, ck int32
	var bk, ez, eA, eB, eC, aP, eD, bl, cl, cm, bm, cn, gi, eE, gj, co int32
	var gk, eF, eG, eH, eI, eJ, eK, aa, gl, gm, eL, eM, aQ, gn, gp, gq int32
	var aR, aS, gr, eN, gs, gt, bn, gu, k, l, n, o, p, eO, cp, cq int32
	var cr, cs, ct, cu, gv, bo, gw, cv, gx, aT int32
	var cw float64
	_, _, _, _, _ = eV, fg, fO, fT, gc
	C = 0
	eP = m.G0
	c = eP - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	cx = c + 88
	eQ = m.G0
	e = eQ - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l1
	if l2 < C {
		goto U
	}
	aU = C
V:
	x = l2 - aU
	cy = 0
	if cy < x {
		goto W
	}
	u = cy
X:
	if u < 17 {
		goto Y
	}
	m.StepsLeft = b - 1
	eR = Fn4876(m, 4, u, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bp = eR
	bq = u
Z:
	br = bq
	bs = bp
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != 0 {
		goto ab
	}
	D = l1
	L = bp
	N = bq
	aV = C
	an = C
	E = C
	aW = C
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cz != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = D
	if E != 0 {
		goto ad
	}
	cO = an
ae:
	if u != 0 {
		goto af
	}
	a2 = cO
ag:
	if cx != 0 {
		goto ah
	}
ai:
	cP = 0
	if cP < a2 {
		goto aj
	}
	cQ = cP
ak:
	bA = L
	cR = cQ + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = cR - 1
	if cS == 0 {
		goto am
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 2 <= cT {
		goto an
	}
	if cT|E != 0 {
		bA = bA + 4
		cR = cS
		goto al
	}
	m.StepsLeft = b - 1
	Fn4375(m, 8419630, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
e:
	c9 = -2
	if L == e - -64 {
		bE = c9
		goto u
	}
	da = c9
ao:
	m.StepsLeft = b - 1
	Fn4827(m, L)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bE = da
u:
	m.G0 = e + 144
	if bE != 0 {
		goto ap
	}
	fg = base.B2i32(x <= 0)
	if x <= 0 {
		goto aq
	}
	dj = aU - 1
ar:
	if x <= 0 {
		goto as
	}
	dk = aU
at:
	af = l1
	at = dk
	y = l0
	z = C
	P = C
	A = C
	ag = C
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if au == 0 {
		goto i
	}
	bG = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	if 5 <= uint32(au-9) {
		goto av
	}
aw:
	a4 = y
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	dl = fn - 9
	if base.B2i32(23 < uint32(dl))|base.B2i32(int32(1)<<(uint(dl)%32)&8388639 == 0) != 0 {
		cp = at
		cq = a4
		cr = z
		cs = P
		ct = A
		cu = ag
		goto o
	}
	a4 = a4 + 1
	goto ax
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return aT
U:
	aU = 256
	goto V
W:
	u = x
	goto X
Y:
	bp = e - -64
	bq = 16
	goto Z
a:
	m.StepsLeft = b
	return 0
ab:
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	br = br - 1
	bs = bs + 4
	goto aa
v:
	dc = bF + T<<2
	fd = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = fd + dd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = fe
	L = bF
	N = db
	aV = ao
	an = T + dd
	E = ac
	aW = a0
	goto h
w:
	if a1 != 0 {
		D = c5
		aV = ao
		an = T
		E = ac
		aW = a0
		goto h
	}
	if T < N {
		bF = L
		db = N
		goto v
	}
	if ac != 0 {
		goto ay
	}
	ae = N + 16
az:
	if e - -64 == L {
		goto aA
	}
	m.StepsLeft = b - 1
	fa = Fn4874(m, L, ae<<2)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bB = fa
aB:
	if N < ae {
		goto aC
	}
	c8 = N
aD:
	bC = c8 - N
	bD = bB + N<<2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC != 0 {
		goto aF
	}
	bF = bB
	db = ae
	goto v
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	c5 = ad
	goto w
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_extend8_s(aq)
	m.StepsLeft = b - 1
	Fn4375(m, 8575571, e+32)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn4375(m, 8471237, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto e
x:
	if cY&255 != 93 {
		goto aI
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if e4 == 0 {
		goto j
	}
	c0 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c0
	c1 = ar
	c2 = c0
aJ:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c3 = e5
	ad = c2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3&255 == 93 {
		goto aG
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c4 != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	goto j
aM:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ar = a3
	cY = e3
	cZ = O
	goto x
y:
	c5 = O
	goto w
aN:
	if base.B2i32(aq == 88)|base.B2i32(uint32(aq-68) < 2) != 0 {
		goto y
	}
	if aq != 91 {
		goto aH
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cV == 0 {
		goto j
	}
	a3 = O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = a3
	if cV != 94 {
		goto aM
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cW == 0 {
		goto j
	}
	cX = O + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cX
	ar = cX
	cY = cW
	cZ = a3
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8419745
	m.StepsLeft = b - 1
	Fn4375(m, 8432873, e+48)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto e
aO:
	m.StepsLeft = b - 1
	Fn4375(m, 8419792, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8491028
	m.StepsLeft = b - 1
	Fn4375(m, 8432873, e+16)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto e
aP:
	if ao == 0 {
		goto aO
	}
	goto p
ac:
	bt = D + 1
	if cz != 37 {
		D = bt
		goto h
	}
	aX = D + 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bu == 37 {
		D = aX
		goto h
	}
	if bu == 42 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aX
	if 9 < uint32((bu-48)&255) {
		goto A
	}
	m.StepsLeft = b - 1
	ab = Fn6376(m, bt, e+136, 10)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+136))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if eU != 36 {
		goto A
	}
	cB = bv + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cB
	if aW != 0 {
		goto z
	}
	cC = 0
	if base.B2i32(u != cC)&base.B2i32(u < ab)|base.B2i32(ab <= cC) != 0 {
		goto p
	}
	if u == 0 {
		goto aR
	}
	cE = E
aS:
	bw = 1
	cF = 0
	aY = cB
	aZ = bv + bw
	ao = bw
	T = ab - bw
	ac = cE
	a0 = cF
	a1 = cF
B:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((cH-48)&255) <= 9 {
		goto aT
	}
	ap = aY
	by = aZ
	cJ = cH
aU:
	cK = cJ & 255
	switch cK - 104 {
	case 0, 4:
		goto C
	case 1, 2, 3:
		O = ap
		bz = by
		goto D
	default:
	}
	if cK == 76 {
		goto C
	}
	O = ap
	bz = by
D:
	cM = 0
	if base.B2i32(base.B2i32(u == cM)|a1 == cM)&base.B2i32(u <= T) != 0 {
		goto aP
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cN = aq - 99
	if base.B2i32(21 < uint32(cN))|base.B2i32(int32(1)<<(uint(cN)%32)&2431071 == 0) != 0 {
		goto aN
	}
	goto y
aQ:
	cA = D + 3
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cA
	aY = cA
	aZ = aX
	ao = aV
	T = an
	ac = E
	a0 = aW
	a1 = 1
	goto B
A:
	if aV != 0 {
		goto z
	}
	cG = 0
	aY = aX
	aZ = bt
	ao = cG
	T = an
	ac = E
	a0 = 1
	a1 = cG
	goto B
aR:
	if 255 < uint32(ab) {
		goto p
	}
	if ab < E {
		goto aV
	}
	cD = ab
aW:
	cE = cD
	goto aS
aV:
	cD = E
	goto aW
aT:
	m.StepsLeft = b - 1
	eV = Fn6376(m, aY-1, e+140, 10)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+140))
	cI = bx + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cI
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	ap = cI
	by = bx
	cJ = eX
	goto aU
C:
	cL = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cL
	O = cL
	bz = ap
	goto D
ad:
	cO = E
	goto ae
af:
	a2 = u
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(cx))) = a2
	goto ai
aj:
	cQ = a2
	goto ak
am:
	cU = 0
	if L != e - -64 {
		da = cU
		goto ao
	}
	bE = cU
	goto u
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8419684
	m.StepsLeft = b - 1
	Fn4375(m, 8432873, e)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto e
aI:
	c1 = cZ
	c2 = ar
	goto aJ
aL:
	c3 = c4
	ad = ad + 1
	goto aK
ay:
	ae = ac
	goto az
aA:
	c6 = 0
	m.StepsLeft = b - 1
	c7 = Fn4876(m, ae, 4, c6)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	as = c6
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 64 {
		bB = c7
		goto aB
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e - -64 + as)))
	*(*int32)(unsafe.Add(a, uint32(as+c7))) = e9
	as = as + 4
	goto aX
aC:
	c8 = ae
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bC = bC - 1
	bD = bD + 4
	goto aE
ap:
	m.StepsLeft = b - 1
	Fn1520(m, u, l4)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aT = -2
	goto g
aq:
	m.StepsLeft = b - 1
	fh = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4))) = fh
	de = *(*int32)(unsafe.Add(a, uint32(c)+88))
	df = 0
	if df < de {
		goto aY
	}
	dg = df
aZ:
	dh = dg + 1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = dh - 1
	if di == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	fj = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	fk = Fn4451(m, fj, c+16)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk != 0 {
		dh = di
		goto a0
	}
	m.StepsLeft = b - 1
	Fn4561(m, l4)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aT = -1
	goto g
aY:
	dg = de
	goto aZ
a1:
	dj = -1
	goto ar
as:
	dk = 0
	goto at
i:
	cv = 0
	if x <= cv {
		aT = cv
		goto g
	}
	m.StepsLeft = b - 1
	Fn4547(m, l4)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	aT = cv
	goto g
a2:
	if base.B2i32(bo == 0)|ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1520(m, u, l4)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	aT = -1
	goto g
k:
	goto a2
o:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = gv
	at = cp
	y = cq
	z = cr
	P = cs
	A = ct
	ag = cu
	goto au
E:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eO == 0 {
		goto a3
	}
	if eO != au {
		goto i
	}
	cp = at
	cq = y + 1
	cr = z
	cs = P
	ct = A
	cu = ag
	goto o
a4:
	bH = af + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bH
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if a5 == 37 {
		goto E
	}
	if a5 == 42 {
		goto a5
	}
	dn = 0
	if 9 < uint32((a5-48)&255) {
		goto F
	}
	m.StepsLeft = b - 1
	fo = Fn6376(m, bG, c+84, 10)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if fq != 36 {
		goto F
	}
	do = bI + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = do
	a6 = do
	bJ = bI + 1
	d = fo + dj
	v = dn
G:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if uint32((dp-48)&255) <= 9 {
		goto a6
	}
	a7 = dp
	av = a6
	w = 0
a7:
	ds = a7 & 255
	switch ds - 104 {
	case 0, 4:
		goto a8
	case 1, 2, 3:
		a8 = a7
		ah = av
		goto H
	default:
	}
	if ds != 76 {
		a8 = a7
		ah = av
		goto H
	}
a8:
	dt = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dt
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	a8 = fu
	ah = dt
H:
	bK = a8 & 255
	switch bK - 91 {
	case 0:
		goto a9
	case 1, 2, 3, 4, 5, 6, 7, 13, 15, 16, 17, 18, 21, 22, 23, 25, 27, 28:
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	case 8:
		goto ba
	case 9:
		goto I
	case 10, 11, 12:
		goto J
	case 14:
		goto bb
	case 19:
		goto bc
	case 20:
		goto bd
	case 24:
		dw = z
		dx = A
		goto K
	case 26:
		goto be
	case 29:
		goto bf
	default:
	}
	switch bK - 68 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if bK != 88 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
bf:
	q = w
	i = 16
	t = v
	g = 105
	h = 538
c:
	dA = 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dB == 0 {
		bo = dA
		goto k
	}
	if t&1 != 0 {
		f = y
		goto q
	}
	dC = dB
	a9 = y
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = dC & 255
	switch dD {
	case 0:
		bo = dA
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = a9
		goto q
	case 9, 10, 11, 12, 13:
		goto bh
	default:
	}
	if dD != 32 {
		f = a9
		goto q
	}
bh:
	dE = a9 + 1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dC = fz
	a9 = dE
	goto bg
av:
	if au == 37 {
		goto a4
	}
	if au != 32 {
		goto E
	}
	goto aw
a5:
	dm = af + 3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dm
	a6 = dm
	bJ = bH
	d = at
	v = 2
	goto G
F:
	a6 = bH
	bJ = bG
	d = at
	v = dn
	goto G
a6:
	m.StepsLeft = b - 1
	fr = Fn6376(m, a6-1, c+92, 10)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dr = dq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dr
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	a7 = ft
	av = dr
	w = fr
	goto a7
b:
	cp = k
	cq = l
	cr = n
	cs = o
	ct = p
	cu = ag + 1
	goto o
a9:
	q = w
	i = z
	t = v | 1
	g = 91
	h = A
	goto c
ba:
	dy = 1
	if uint32(w) <= uint32(dy) {
		goto bi
	}
	dz = w
bj:
	q = dz
	i = z
	t = v | 1
	g = 115
	h = A
	goto c
K:
	q = w
	i = dw
	t = v
	g = a8
	h = dx
	goto c
bb:
	dw = 0
	dx = 538
	goto K
J:
	q = w
	i = z
	t = v
	g = 102
	h = A
	goto c
be:
	q = w
	i = 10
	t = v | 4
	g = 105
	h = 539
	goto c
bd:
	q = w
	i = 8
	t = v
	g = 105
	h = 538
	goto c
I:
	q = w
	i = 10
	t = v
	g = 105
	h = 538
	goto c
bc:
	if a5 == 42 {
		k = d
		l = y
		n = z
		o = P
		p = A
		goto b
	}
	du = 0
	dv = base.B2i32(x <= du)
	if base.B2i32(dv == du)&base.B2i32(l2 <= d) != 0 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
	if dv == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn718(m, l4, d, y-l0)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
L:
	k = d + 1
	l = y
	n = z
	o = P
	p = A
	goto b
bk:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fv = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if fv != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn4548(m, aw+8)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = y - l0
	goto L
bl:
	m.StepsLeft = b - 1
	Fn758(m, aw, y-l0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto L
bi:
	dz = dy
	goto bj
q:
	bL = g & 255
	switch bL - 99 {
	case 0:
		goto bm
	case 1, 2, 4, 5:
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	case 3:
		goto bn
	case 6:
		goto bo
	default:
	}
	if bL == 91 {
		goto bp
	}
	if bL != 115 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	if q != 0 {
		goto bq
	}
	bM = -1
br:
	bN = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = bN + f
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	dH = dG - 9
	if int32(1)<<(uint(dH)%32)&8388639 != 0 {
		goto bt
	}
	dI = 0
bu:
	if dI|base.B2i32(dG == 0) != 0 {
		ax = dF
		goto bv
	}
	dJ = bN + 1
	if bM != dJ {
		bN = dJ
		goto bs
	}
	ax = f + bM
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ax
	if t&2 != 0 {
		bn = d
		goto r
	}
	dK = 0
	dL = base.B2i32(x <= dK)
	if base.B2i32(dL == dK)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if dL == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn720(m, l4, d, f, ax-f)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
M:
	bn = d + 1
r:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	k = bn
	l = gu
	n = i
	o = g
	p = h
	goto b
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b7 != 94 {
		goto bx
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	W = ah + 1
	bf = gb
by:
	if q != 0 {
		goto bz
	}
	b8 = -1
bA:
	ek = W + 2
	bg = W + 1
	gc = base.B2i32(bf&255 == 93)
	if bf&255 == 93 {
		goto bB
	}
	b9 = bg
bC:
	if bf&255 == 93 {
		goto bD
	}
	el = W
bE:
	cb = b9
	cc = el
	cd = 0
	cf = b9 + (W ^ -1)
	ca = cb
	em = cc
	aM = cd
	ce = cf
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en != 45 {
		goto bG
	}
	eq = aM + 1
bH:
	er = 1
	cb = ca + er
	cc = ca
	cd = eq
	cf = ce + er
	ca = cb
	em = cc
	aM = cd
	ce = cf
	goto bF
N:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	bo = base.B2i32(ga == 0)
	goto k
bo:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dY)
	if uint32(q+-64) < 4294967233 {
		goto bI
	}
	dZ = q
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 16
	V = dY
	r = t | 112
	j = i
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = f + V
	I = c + 16 + V
	if V == dZ {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bU - 43 {
	case 0, 2:
		goto bL
	case 1, 3, 4, 15, 16, 17, 18, 19, 20, 21, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		J = I
		F = r
		G = Q
		s = j
		goto d
	case 5:
		goto bM
	case 6, 7, 8, 9, 10, 11, 12:
		goto bN
	case 13, 14:
		goto bO
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto bP
	case 45:
		goto bQ
	default:
	}
	if bU != 120 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
bQ:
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
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bU)
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I + bX
	bY = V + bX
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(V+f+bX))))
	if fQ != 0 {
		V = bY
		r = S
		j = R
		goto bK
	}
	J = c + 16 + bY
	F = S
	G = bY + f
	s = R
d:
	if F&32 != 0 {
		ej = G
		goto N
	}
	bZ = J - 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if fR|32 != 120 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bZ
	d3 = bZ
	H = G - 1
bS:
	if F&2 != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(b0)
	b1 = c + 16
	m.StepsLeft = b - 1
	aG = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, b1, b0, s)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	d4 = 0
	if base.B2i32(F&4 == b0)|base.B2i32(d4 <= aG) == d4 {
		goto bT
	}
	eh = 0
	ei = base.B2i32(x <= eh)
	if base.B2i32(ei == eh)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	b6 = d + 1
	if ei == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn718(m, l4, d, aG)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	k = b6
	l = H
	n = s
	o = g
	p = h
	goto b
bn:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dN)
	if uint32(q+-64) < 4294967233 {
		goto bV
	}
	dO = q
bW:
	dP = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dP
	ai = dN
	B = t | 816
	bO = dP
	bP = f
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == ai {
		goto l
	}
	ba = c + 16 + ai
	bQ = ai + f
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch bR - 43 {
	case 0, 2:
		goto bY
	case 1, 4, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		aj = ba
		ak = B
		U = bQ
		goto s
	case 3:
		goto bZ
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto b0
	case 26:
		goto b1
	default:
	}
	if bR != 101 {
		aj = ba
		ak = B
		U = bQ
		goto s
	}
b1:
	if B&544 != 512 {
		goto l
	}
	aB = B&-817 | 48
t:
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bR)
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ba + aC
	dQ = ai + aC
	dR = bP + aC
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(ai+f+aC))))
	if fG != 0 {
		ai = dQ
		B = aB
		bO = bO + aC
		bP = dR
		goto bX
	}
	aj = c + 16 + dQ
	ak = aB
	U = dR
s:
	if ak&32 == 0 {
		goto b2
	}
	if ak&512 != 0 {
		ej = U
		goto N
	}
	dS = 1
	bS = aj - dS
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bS
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fH|32 == 101 {
		bT = bS
		aD = U - dS
		goto O
	}
	dT = 2
	dU = aj - dT
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dU
	bT = dU
	aD = U - dT
O:
	if ak&2 != 0 {
		k = d
		l = aD
		n = i
		o = g
		p = h
		goto b
	}
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dV)
	m.StepsLeft = b - 1
	cw = Fn286(m, c+16, dV)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	dW = 0
	dX = base.B2i32(x <= dW)
	if base.B2i32(dX == dW)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = aD
		n = i
		o = g
		p = h
		goto b
	}
	if dX == 0 {
		goto b3
	}
	fM = m.G0
	aF = fM - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(aF))) = cw
	fN = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	fO = Fn4453(m, fN, d, aF)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.G0 = aF + 16
P:
	k = d + 1
	l = aD
	n = i
	o = g
	p = h
	goto b
bq:
	bM = q
	goto br
bt:
	dI = base.B2i32(uint32(dH) <= 23)
	goto bu
bw:
	ay = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fA = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if fA != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn4548(m, ay+8)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	az = ax - f
	m.StepsLeft = b - 1
	aA = Fn4873(m, az&-8+24)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	dM = aA + 16
	if az != 0 {
		goto b5
	}
b6:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(az+dM))) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aA
	goto M
b4:
	m.StepsLeft = b - 1
	Fn763(m, ay, f, ax-f)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto M
b5:
	base.MemoryCopy(m, dM, f, az)
	goto b6
bV:
	dO = 63
	goto bW
l:
	aj = bO
	ak = B
	U = bP
	goto s
bZ:
	if B&256 == 0 {
		goto l
	}
	aB = B & -273
	goto t
bY:
	if B&16 == 0 {
		goto l
	}
	aB = B & -17
	goto t
b0:
	aB = B & -49
	goto t
b2:
	bT = aj
	aD = U
	goto O
b3:
	aE = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if fJ != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn4548(m, aE+8)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(aE)+8)) = cw
	goto P
b7:
	m.StepsLeft = b - 1
	Fn759(m, aE, cw)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto P
bI:
	dZ = 63
	goto bJ
bL:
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
bP:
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
bO:
	if j != 0 {
		goto b8
	}
	bW = 10
b9:
	if bW < 9 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = bW
	S = r & -177
	goto f
bN:
	if j != 0 {
		goto ca
	}
	d2 = 10
cb:
	R = d2
	S = r & -177
	goto f
bM:
	d0 = r | 128
	if j == 16 {
		goto cc
	}
	d1 = r
cd:
	if j != 0 {
		goto ce
	}
	bb = d0
cf:
	if j != 0 {
		goto cg
	}
	bV = 8
ch:
	if bb&64 != 0 {
		R = bV
		S = bb & -113
		goto f
	}
	R = bV
	S = bb & -241
	goto f
cc:
	d1 = d0
	goto cd
ce:
	bb = d1
	goto cf
cg:
	bV = j
	goto ch
ca:
	d2 = j
	goto cb
b8:
	bW = j
	goto b9
bR:
	d3 = J
	H = G
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	m.StepsLeft = b - 1
	fT = Fn864(m, b1, 64, 8397990, c)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	d5 = 0
	d6 = base.B2i32(x <= d5)
	if base.B2i32(d6 == d5)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	b2 = d + 1
	if d6 == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn719(m, l4, d, c+16)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	k = b2
	l = H
	n = s
	o = g
	p = h
	goto b
ci:
	aH = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fV = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if fV != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn4548(m, aH+8)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aI = c + 16
	if aI&3 == 0 {
		al = aI
		goto m
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if fY == 0 {
		goto ck
	}
	bc = c + 17
	if bc&3 == 0 {
		al = bc
		goto m
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fZ == 0 {
		aJ = bc
		goto n
	}
	bd = c + 18
	if bd&3 == 0 {
		al = bd
		goto m
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if f0 == 0 {
		aJ = bd
		goto n
	}
	be = c + 19
	if be&3 == 0 {
		al = be
		goto m
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if f1 == 0 {
		aJ = be
		goto n
	}
	b3 = c + 20
	if b3&3 != 0 {
		aJ = b3
		goto n
	}
	al = b3
m:
	d7 = al - 5
	d8 = al - 4
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 4
	ea = d7 + d9
	b4 = d8 + d9
	eb = *(*int32)(unsafe.Add(a, uint32(b4)))
	ec = -2139062144
	if (16843008-eb|eb)&ec == ec {
		d7 = ea
		d8 = b4
		goto cl
	}
	ed = ea
	b5 = b4
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = 1
	ef = ed + ee
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if f2 != 0 {
		ed = ef
		b5 = b5 + ee
		goto cm
	}
	aJ = ef
n:
	am = aJ - aI
cn:
	m.StepsLeft = b - 1
	aK = Fn4873(m, am&-8+24)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	eg = aK + 16
	if am != 0 {
		goto co
	}
cp:
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(am+eg))) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aK
	k = b2
	l = H
	n = s
	o = g
	p = h
	goto b
cj:
	m.StepsLeft = b - 1
	Fn762(m, aH, b1)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	k = b2
	l = H
	n = s
	o = g
	p = h
	goto b
ck:
	am = 0
	goto cn
co:
	base.MemoryCopy(m, eg, aI, am)
	goto cp
bU:
	aL = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if f6 != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	Fn4548(m, aL+8)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aG
	k = b6
	l = H
	n = s
	o = g
	p = h
	goto b
cq:
	m.StepsLeft = b - 1
	Fn758(m, aL, aG)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	k = b6
	l = H
	n = s
	o = g
	p = h
	goto b
bx:
	W = ah
	bf = b7
	goto by
bz:
	b8 = q
	goto bA
bB:
	b9 = ek
	goto bC
bD:
	el = bg
	goto bE
Q:
	K = es
	cg = et
	X = 0
	Y = eu
	Z = bh
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if bi != 93 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Y
	ez = 0
	if ez < X {
		goto ct
	}
	eA = ez
cu:
	eB = 0
	if eB < K {
		goto cv
	}
	eC = eB
cw:
	aP = f
	eD = b8
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if bl == 0 {
		aa = aP
		goto R
	}
	cl = eC
	cm = aN
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl == 0 {
		goto cz
	}
	co = 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if gk != bl&255 {
		cl = cl - co
		cm = cm + co
		goto cy
	}
	eF = co
cA:
	eG = eF
	eH = 0
cB:
	if b7 == 94 {
		goto cC
	}
	eI = eG
cD:
	if eI == 0 {
		aa = aP
		goto R
	}
	eJ = 1
	eK = eD - eJ
	if eK != 0 {
		aP = aP + eJ
		eD = eK
		goto cx
	}
	aa = f + b8
R:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	m.StepsLeft = b - 1
	Fn4827(m, aN)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if aO != 0 {
		goto cE
	}
cF:
	if aa == f {
		goto i
	}
	if t&2 != 0 {
		bn = d
		goto r
	}
	eL = 0
	eM = base.B2i32(x <= eL)
	if base.B2i32(eM == eL)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if eM == 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn720(m, l4, d, f, aa-f)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
S:
	bn = d + 1
	goto r
cH:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bh)
	es = 1
	et = bg
	eu = ek
	goto Q
bG:
	if en != 93 {
		eq = aM
		goto bH
	}
	eo = 0
	m.StepsLeft = b - 1
	aN = Fn4876(m, 1, ce, eo)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ep = 0
	if ep < aM {
		goto cI
	}
	aO = ep
cJ:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(bh == 93)|base.B2i32(bh == 45) != 0 {
		goto cH
	}
	es = eo
	et = W
	eu = bg
	goto Q
cI:
	m.StepsLeft = b - 1
	ge = Fn4876(m, 2, aM, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	aO = ge
	goto cJ
cs:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if bj == 45 {
		goto cK
	}
	if bi == 45 {
		goto cL
	}
	*(*uint8)(unsafe.Add(a, uint32(K+aN))) = uint8(bi)
	ey = K + 1
cM:
	ci = ey
	cj = X
	ck = Z
	bk = Y
T:
	K = ci
	cg = bk
	X = cj
	Y = bk + 1
	Z = ck
	goto cr
cK:
	ci = K
	cj = X
	ck = bi
	bk = Y
	goto T
cL:
	if bj == 93 {
		goto cN
	}
	ch = aO + X<<1
	if base.I32_extend8_s(Z) < bj {
		goto cO
	}
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(bj)
	ew = Z
cP:
	*(*uint8)(unsafe.Add(a, uint32(ch)+1)) = uint8(ew)
	ex = 1
	ci = K
	cj = X + ex
	ck = Z
	bk = Y + ex
	goto T
cN:
	ev = K + aN
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(Z)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	*(*uint8)(unsafe.Add(a, uint32(ev+1))) = uint8(gg)
	ey = K + 2
	goto cM
cO:
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(Z)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ew = gh
	goto cP
ct:
	eA = X
	goto cu
cv:
	eC = K
	goto cw
cz:
	bm = aO
	cn = eA
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto cR
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	if gi <= bl {
		goto cS
	}
cT:
	bm = bm + 2
	cn = cn - 1
	goto cQ
cR:
	eG = 0
	eH = 1
	goto cB
cS:
	eE = 1
	gj = int32(*(*int8)(unsafe.Add(a, uint32(bm+eE))))
	if bl <= gj {
		eF = eE
		goto cA
	}
	goto cT
cC:
	eI = eH
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn4827(m, aO)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto cF
cG:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	gn = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if gn != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn4548(m, aQ+8)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	aR = aa - f
	m.StepsLeft = b - 1
	aS = Fn4873(m, aR&-8+24)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	eN = aS + 16
	if aR != 0 {
		goto cV
	}
cW:
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+eN))) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aS
	goto S
cU:
	m.StepsLeft = b - 1
	Fn763(m, aQ, f, aa-f)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto S
cV:
	base.MemoryCopy(m, eN, f, aR)
	goto cW
a3:
	bo = 1
	goto k
}
func Fn3105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cl, c, cm, aD, cn, co, cp, cq, cr, X, cs, aE, N, Y, aF int32
	var aG, ct, cu, cv, cw, aH, cx, x, cy, cz, cA, cB, cC, cD, cE, aI int32
	var aJ, cF, cG, q, d, aK, y, cH, cI, cJ, aL, e, Z, aM, cK, cL int32
	var cM, z, cN, aN, cO, O, cP, aO, cQ, cR, aP, aQ, aR, aa, cS, ab int32
	var cT, cU, t, aS, aT, cV, ac, aU, A, j, cW, l, aV, aW, k, aX int32
	var ad, aY, cX, ae, aZ, cY, a0, a1, cZ, c0, a2, c1, c2, c3, c4, c5 int32
	var c6, i, a3, c7, c8, a4, af, c9, da, a5, db, a6, dc, u, dd, de int32
	var df, dg, dh, a7, P, di, dj, dk, a8, h, ag, a9, ah, dl, dm, dn int32
	var B, ba, do, bb, dp, dq, bc, dr, ds, bd, dt, du, dv, be, bf, dw int32
	var bg, bh, v, ai, aj, ak, bi, dx, bj, bk, dy, dz, dA, bl, dB, dC int32
	var dD, dE, bm, dF, C, dG, dH, dI, dJ, dK, r, al, dL, bn, dM, bo int32
	var dN, bp, dO, am, Q, dP, dQ, dR, an, bq, D, br, dS, bs, dT, bt int32
	var dU, dV, bu, dW, ao, dX, dY, n, ap, dZ, d0, d1, bv, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, E, ef, bw, eg, aq, bx int32
	var eh, by, ei, ej, bz, ek, el, em, en, eo, g, ep, ar, eq, er, es int32
	var bA, bB, F, et, as, R, G, eu, ev, bC, ew, ex, bD, at, bE, ey int32
	var bF, H, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ez, bP, au, bQ, bR int32
	var av, eA, eB, bS, eC, eD, eE, eF, eG, eH, eI, aw, eJ, eK, eL, eM int32
	var eN, eO, bT, eP, bU, eQ, S, eR, eS, eT, eU, eV, w, eW, bV, I int32
	var bW, eX, bX, eY, bY, eZ, e0, bZ, e1, ax, e2, T, e3, e4, b0, e5 int32
	var e6, e7, e8, e9, fa, fb, b1, fc, fd, fe, ff, fg, fh, b2, fi, fj int32
	var b3, fk, J, fl, b4, fm, fn, fo, fp, b5, fq, fr, fs, b6, ft, fu int32
	var o, ay, fv, fw, fx, b7, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, s, fK, U, fL, b8, fM, b9, fN, fO, az, ca, K, cb, fP int32
	var cc, fQ, cd, fR, fS, ce, fT, V, cf, fU, fV, cg, fW, ch, ci, fX int32
	var p, aA, fY, fZ, f0, cj, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, L, ge, ck, gf, aB, gg, aC, gh, f int32
	var gi, gj, gk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dY, d3, d5, d9, eb, ek, eJ, fa, fu, fz, fB, fF, fH, fX, f2, f4
	_, _ = f8, ga
	W = 0
	cl = m.G0
	c = cl - 48
	m.G0 = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = W
	aD = -1
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cn != 1 {
		f = aD
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[59]))
	if co != 0 {
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, _consts[60]))
	if cr == 0 {
		goto K
	}
L:
	X = 0
	if l1 == X {
		f = X
		goto b
	}
	m.StepsLeft = b - 1
	Fn697(m, l1)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = X
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
K:
	if l1 == 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 0 {
		q = l1
		d = aE
		goto N
	}
	N = l1
O:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aF = 8
	aG = l0 + aF
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	cu = Fn753(m, aG, ct, Y, Y, N, c+aF)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	q = N
	d = cG
N:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK&16 == 0 {
		goto Q
	}
R:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = aK
	e = 0
	Z = 33685504
	aM = cH
S:
	if aL&2048 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[60]))
	if cL == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn697(m, q)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	z = 0
	if e == z {
		f = z
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = cN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN == 0 {
		aC = z
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cO&-1008 != 0 {
		f = z
		goto b
	}
	aB = z
r:
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = aB
	goto b
J:
	m.StepsLeft = b - 1
	Fn4901(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[60]))
	if cq != 0 {
		goto L
	}
	f = aD
	goto b
a:
	m.StepsLeft = b
	return 0
M:
	N = c + 24
	goto O
P:
	cw = *(*int32)(unsafe.Add(a, _consts[60]))
	if cw != 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	x = Fn750(m, aG, cx)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8432626, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4827(m, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cD&64 != 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = cE - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	aJ = x
U:
	m.StepsLeft = b - 1
	Fn4827(m, aJ)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
h:
	f = 0
	goto b
T:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		aJ = aH
		goto U
	}
	goto h
V:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cI + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = cJ
	e = y
	Z = 33686280
	aM = y
	goto S
Q:
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if y != 0 {
		goto V
	}
	goto R
g:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	f = aC
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aO = O + cP + 3
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cQ != 1 {
		goto W
	}
	aR = aO
X:
	aa = aR << 4
	cS = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(cS-ab) < uint32(aa) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ab + aa
	t = ab
	aS = Z
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aT != 0 {
		goto aa
	}
	ac = W
ab:
	aU = aT
	A = 0
	j = W
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(aU) {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P == 0 {
		Q = a7
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di + 1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+16))
	a8 = 0
	h = dk
	ag = a8
	a9 = a8
	ah = dj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto af
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if dm&4 != 0 {
		goto ag
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	B = dn
	ba = h + 24
ah:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if do == 0 {
		am = ag
		goto t
	}
	if B != 0 {
		goto ai
	}
	if ag&1 != 0 {
		goto aj
	}
	ds = *(*int32)(unsafe.Add(a, _consts[61]))
	bd = *(*int32)(unsafe.Add(a, _consts[62]))
	if 17 <= uint32(ds-bd) {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = 1
	m.StepsLeft = b - 1
	bf = Fn3185(m, du, dv-be, be)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	bg = bf
al:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bg + bh<<4 + 32
	ai = bh
am:
	aj = ai - 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = base.B2i32(uint32(aj) < uint32(ak))
	if bi == 0 {
		goto an
	}
	bj = aj
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bj*20)+11)))
	if dy&6 == 0 {
		goto u
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dz == 10 {
		r = h
		goto c
	}
	if bi == 0 {
		goto ap
	}
	bl = aj
aq:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bl*20)+11)))
	if dB&4 != 0 {
		r = h
		goto c
	}
ar:
	m.StepsLeft = b - 1
	Fn3160(m, d, ai)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[60]))
	if dD != 0 {
		goto f
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if dE != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	C = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 111669149697
	gj = *(*int64)(unsafe.Add(a, uint32(h)))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(v))) = C
v:
	if B != 0 {
		am = 1
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = dN + bp
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dO + bp
	am = 0
t:
	h = ba
	ag = am
	a9 = B
	ah = ah - 1
	goto ae
W:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aP) < uint32(O) {
		goto au
	}
	aQ = O
av:
	aR = cR + aO - aQ
	goto X
au:
	aQ = aP
	goto av
Y:
	m.StepsLeft = b - 1
	cT = Fn3126(m, aa)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	t = cT
	aS = Z | 262144
	goto Z
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = cV
	goto ab
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if ca != 0 {
		goto aw
	}
	V = az
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if cf&134217728 != 0 {
		goto ay
	}
	ch = V
	ci = cf
az:
	if ci&262144 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ch
i:
	m.StepsLeft = b - 1
	Fn697(m, q)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	L = 0
	if e == L {
		f = L
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = ge - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck == 0 {
		aC = L
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gf&-1008 != 0 {
		f = L
		goto b
	}
	aB = L
	goto r
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = cW + A
	aV = j + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aW + A
	aX = k + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ad == 0 {
		goto aB
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = base.B2i32(uint32(j) < uint32(ae))
	if aZ == 0 {
		goto aC
	}
	a0 = j
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a0*20)+11)))
	if cZ&6 == 0 {
		goto w
	}
	if ad == 10 {
		i = k
		goto d
	}
	if aZ == 0 {
		goto aE
	}
	a2 = j
aF:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2*20)+11)))
	if c1&4 != 0 {
		i = k
		goto d
	}
aG:
	m.StepsLeft = b - 1
	Fn3160(m, d, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if c3 == 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = j
	goto f
e:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = dh
	A = A + 16
	j = aV
	goto ac
aB:
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = cX | 67108864
	goto e
aH:
	a5 = A + aW
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a5+9))))
	if db != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	u = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 111669149697
	de = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	df = *(*int32)(unsafe.Add(a, uint32(aX)))
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 778
	*(*int32)(unsafe.Add(a, uint32(l+48))) = u
	goto e
d:
	a3 = 0
	if base.B2i32(int32(1)<<(uint(j)%32)&ac == a3)|(base.B2i32(ac == a3)|base.B2i32(31 < uint32(j))) != 0 {
		goto x
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c7 == 10 {
		goto x
	}
	if i == k {
		goto aK
	}
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = af
	*(*int32)(unsafe.Add(a, uint32(l+56))) = a4
	*(*int32)(unsafe.Add(a, uint32(l+52))) = c8
	if a4&65280 == 0 {
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = c9 + 1
	goto e
w:
	if ad != 10 {
		i = k
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if c5&4 != 0 {
		i = k
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	i = c6 + 8
	goto d
aC:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cY&64 == 0 {
		goto w
	}
	a0 = ae
	goto aD
aE:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if c0&64 == 0 {
		goto aG
	}
	a2 = ae
	goto aF
aK:
	gi = *(*int64)(unsafe.Add(a, uint32(i)+4))
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = da
	*(*int64)(unsafe.Add(a, uint32(l+52))) = gi
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto e
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dc + 1
	goto aJ
s:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+27)))
	if dP&4 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = 0
	m.StepsLeft = b - 1
	dQ = Fn3191(m, Q)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != -1 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if bq != 0 {
		goto aL
	}
	ao = an
aM:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+26)))
	if dX&4 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ao
j:
	m.StepsLeft = b - 1
	Fn697(m, q)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	E = 0
	if e == E {
		f = E
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = ef - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw == 0 {
		aC = E
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eg&-1008 == 0 {
		aB = E
		goto r
	}
	f = E
	goto b
af:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Q = dl
	goto s
ag:
	B = a9
	ba = h + 16
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	bb = Fn3190(m, c+44, B, c+20, c+8)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if bb == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bb
	ai = dq
	goto am
aj:
	bc = 0
	m.StepsLeft = b - 1
	Fn4371(m, bc, 8405016, bc)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto f
ak:
	*(*int32)(unsafe.Add(a, _consts[62])) = bd + 16
	dt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = dt
	goto al
c:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if bn&65280 == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dM + 1
	goto v
u:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dI != 10 {
		r = h
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if dJ&4 != 0 {
		r = h
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	r = dK + 8
	goto c
an:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dx&64 == 0 {
		goto u
	}
	bj = ak
	goto ao
ap:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if dA&64 == 0 {
		goto ar
	}
	bl = ak
	goto aq
as:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	dF = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dF + 1
	goto at
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&4194304 != 0 {
		goto aO
	}
	bz = aq
aP:
	if bz&262144 != 0 {
		goto aQ
	}
aR:
	ek = 11295652
	el = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if em == 2 {
		goto aS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eJ = 11295648
	eK = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = eK
	*(*int32)(unsafe.Add(a, _consts[15])) = aw
	eL = *(*int32)(unsafe.Add(a, _consts[64]))
	if eL != -1 {
		goto aT
	}
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bT = *(*int32)(unsafe.Add(a, _consts[65]))
	if bT != 0 {
		goto aV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bU = eP
aW:
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32, int32))(m, eN, eO)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eR = *(*int32)(unsafe.Add(a, _consts[64]))
	if eR == -1 {
		w = S
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, _consts[66]))
	if S != eS {
		w = S
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn144(m, S, eT)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = eV
z:
	eW = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = eW
	bV = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bV != 0 {
		goto aX
	}
	ax = w
aY:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+27)))
	if e2&8 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if e3&64 != 0 {
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	b0 = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4465(m, T)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
k:
	e6 = *(*int32)(unsafe.Add(a, _consts[60]))
	if e6 == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn4547(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = 0
A:
	fa = 11295686
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	b1 = 0
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(b1)
	if fb&1 == b1 {
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if fc == 1 {
		goto aZ
	}
	fd = *(*int32)(unsafe.Add(a, _consts[59]))
	if fd != 0 {
		goto a0
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[69]))
	if b2 == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, fi)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+26)))
	if fk&32 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(J)))
	b4 = fl - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 == 0 {
		goto a1
	}
	fn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fn&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4530(m, J)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[63])) = el
	if e == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = fp - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 == 0 {
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fr&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+26)))
	if ft&4 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = b6
o:
	s = 0
	fK = *(*int32)(unsafe.Add(a, _consts[60]))
	if fK == s {
		f = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	if U == 0 {
		goto a4
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if b8 == 0 {
		f = s
		goto b
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fM == 1 {
		f = s
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+24)))
	if fN == 149 {
		f = s
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = b9
	*(*int32)(unsafe.Add(a, uint32(U))) = 11296016
	f = s
	goto b
aL:
	D = an + 48
	br = bq
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	if dS == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	dT = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dT - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4546(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
B:
	bu = br - 1
	if bu != 0 {
		D = D + 16
		br = bu
		goto a5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = dW
	goto aM
aN:
	dY = 11295640
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, _consts[62])) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = d0
	*(*int32)(unsafe.Add(a, _consts[71])) = ap
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = d1 - n
	if bv == 16384 {
		goto a6
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[72]))
	if 31 < uint32(d7) {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[73]))
	if bv == d8 {
		d9 = 11296748
		ea = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = ea
		*(*int32)(unsafe.Add(a, _consts[74])) = n
		eb = 11296752
		ec = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, _consts[72])) = ec + 1
		goto j
	}
C:
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto j
a6:
	d2 = *(*int32)(unsafe.Add(a, _consts[75]))
	if 31 < uint32(d2) {
		goto C
	}
	d3 = 11296756
	d4 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d4
	*(*int32)(unsafe.Add(a, _consts[76])) = n
	d5 = 11296760
	d6 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = d6 + 1
	goto j
aO:
	bx = d - 48
	eh = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = eh + 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ei = *(*int32)(unsafe.Add(a, uint32(by)+24))
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = ei | aq&12582912
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = ej
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aR
aS:
	en = *(*int32)(unsafe.Add(a, _consts[77]))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ep = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ep
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ar&1 != 0 {
		goto a7
	}
	if ar != 0 {
		goto D
	}
a8:
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
D:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(et) < uint32(F) {
		goto a9
	}
	if bB&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + F*28
p:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(F) < uint32(bP) {
		goto ba
	}
bb:
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if av&1 != 0 {
		goto bc
	}
	bS = av
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*int32)(unsafe.Add(a, _consts[15])) = g
	eC = *(*int32)(unsafe.Add(a, _consts[64]))
	if eC != -1 {
		goto be
	}
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eG = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, eF)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = en
	goto A
a7:
	eq = *(*int32)(unsafe.Add(a, _consts[3]))
	er = *(*int32)(unsafe.Add(a, uint32(eq+ar)))
	if er == 0 {
		goto a8
	}
	goto D
a9:
	if bB&262144 != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+28))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(R)+20))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if eu&1 == 0 {
		goto bg
	}
bh:
	bC = as << 4
	ew = *(*int32)(unsafe.Add(a, uint32(R)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(R)+60))
	bD = ew + ex
	if G == bD {
		goto bi
	}
	H = g + bC
	bG = 0
	bH = G - as
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = H + (bD-G)<<4
	bJ = 40
	bK = H + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ))) = bL
	bM = 32
	gk = *(*int64)(unsafe.Add(a, uint32(H+bM)))
	*(*int64)(unsafe.Add(a, uint32(bI+bM))) = gk
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bN = bG | bL
	bO = bH + 1
	if bO != 0 {
		H = H - 16
		bG = bN
		bH = bO
		goto bj
	}
	if bN&65280 == 0 {
		goto E
	}
bk:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ez | 524288
E:
	goto p
bg:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ev + G*28
	goto bh
bi:
	at = g + bC + 41
	bE = G - as
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if ey != 0 {
		goto bk
	}
	bF = bE + 1
	if bF != 0 {
		at = at - 16
		bE = bF
		goto bl
	}
	goto E
ba:
	au = F<<4 + g + 56
	bQ = F - bP
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	bR = bQ + 1
	if bR != 0 {
		au = au + 16
		bQ = bR
		goto bm
	}
	goto bb
bc:
	eA = *(*int32)(unsafe.Add(a, _consts[3]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+av)))
	bS = eB
	goto bd
be:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn143(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto bf
aT:
	m.StepsLeft = b - 1
	Fn143(m, aw)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aU
aV:
	bU = bT
	goto aW
aX:
	I = w + 48
	bW = bV
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(I+9))))
	if eX == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eY - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4546(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
F:
	bZ = bW - 1
	if bZ != 0 {
		I = I + 16
		bW = bZ
		goto bn
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = e1
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3106(m)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn4901(m)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn4547(m, ff)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = 0
	goto l
a1:
	m.StepsLeft = b - 1
	Fn4270(m, J)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto m
a2:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto n
a3:
	fu = 11295640
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, _consts[62])) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = fw
	*(*int32)(unsafe.Add(a, _consts[71])) = ay
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = fx - o
	if b7 == 16384 {
		goto bo
	}
	fD = *(*int32)(unsafe.Add(a, _consts[72]))
	if 31 < uint32(fD) {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, _consts[73]))
	if b7 == fE {
		fF = 11296748
		fG = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = fG
		*(*int32)(unsafe.Add(a, _consts[74])) = o
		fH = 11296752
		fI = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, _consts[72])) = fI + 1
		goto o
	}
G:
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto o
bo:
	fy = *(*int32)(unsafe.Add(a, _consts[75]))
	if 31 < uint32(fy) {
		goto G
	}
	fz = 11296756
	fA = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fA
	*(*int32)(unsafe.Add(a, _consts[76])) = o
	fB = 11296760
	fC = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fC + 1
	goto o
a4:
	m.StepsLeft = b - 1
	Fn492(m, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	f = s
	goto b
aw:
	K = az + 48
	cb = ca
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K+9))))
	if fP == 0 {
		goto H
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		goto H
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4546(m, fR)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
H:
	ce = cb - 1
	if ce != 0 {
		K = K + 16
		cb = ce
		goto bp
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = fT
	goto ax
ay:
	fU = *(*int32)(unsafe.Add(a, uint32(V)+44))
	m.StepsLeft = b - 1
	Fn3188(m, fU)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	ch = cg
	ci = fW
	goto az
aA:
	fX = 11295640
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, _consts[62])) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = fZ
	*(*int32)(unsafe.Add(a, _consts[71])) = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = f0 - p
	if cj == 16384 {
		goto bq
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[72]))
	if 31 < uint32(f6) {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[73]))
	if cj == f7 {
		f8 = 11296748
		f9 = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = f9
		*(*int32)(unsafe.Add(a, _consts[74])) = p
		ga = 11296752
		gb = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, _consts[72])) = gb + 1
		goto i
	}
I:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto i
bq:
	f1 = *(*int32)(unsafe.Add(a, _consts[75]))
	if 31 < uint32(f1) {
		goto I
	}
	f2 = 11296756
	f3 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[76])) = p
	f4 = 11296760
	f5 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = f5 + 1
	goto i
}
func Fn5106(m *base.Module, l0 int32, l1 int32) {
	ac := m.StepsLeft
	a := m.M
	var bE, dj, o, e, f, g, h, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, u, G, v, H, I, J, K, L, ad int32
	var N, ae, O, af, ag, w, ah, ai, bj, bV, bW, aj, p, q, ak, n int32
	var r, al, d, am, P, an, ao, i, dk, bX, dl, j, b, dm, k, dn int32
	var l, do, bY, x, ap, aq, dp, dq, dr, ds, bZ, ar, as, dt, du, dv int32
	var dw, b0, at, au, dx, dy, dz, dA, b1, av, aw, ax, ay, az, aA, dB int32
	var dC, dD, dE, b2, aB, aC, dF, dG, dH, dI, b3, aD, aE, dJ, dK, dL int32
	var dM, b4, aF, aG, dN, dO, dP, dQ, b5, aH, dR, dS, dT, dU, b6, aI int32
	var dV, dW, dX, dY, b7, aJ, dZ, d0, d1, d2, b8, aK, d3, d4, d5, d6 int32
	var b9, aL, d7, d8, d9, ea, ca, aM, eb, ec, ed, ee, cb, aN, ef, eg int32
	var eh, ei, cc, aO, ej, ek, el, em, cd, aP, en, eo, ep, eq, ce, aQ int32
	var er, es, et, eu, cf, aR, ev, ew, ex, ey, cg, aS, ez, eA, eB, eC int32
	var ch, aT, eD, eE, eF, eG, ci, aU, eH, eI, eJ, eK, cj, aV, eL, eM int32
	var eN, eO, ck, aW, eP, eQ, eR, eS, cl, aX, eT, eU, eV, eW, cm, aY int32
	var eX, eY, eZ, e0, cn, aZ, e1, e2, e3, e4, co, a0, e5, e6, e7, e8 int32
	var cp, a1, e9, fa, fb, fc, cq, a2, fd, fe, ff, fg, cr, a3, fh, fi int32
	var fj, fk, cs, a4, fl, fm, fn, fo, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, s, c, a5, y, Q, cW, z, bk, bl, cX, bm int32
	var bn, bo, bp, A, bq, br, cY, a6, a7, bs, t, cZ, c0, a8, bt, a9 int32
	var c1, bu, c2, ba, c3, R, B, bb, bv, bc, bw, bx, c4, c5, by, bz int32
	var c6, bd, c7, bA, S, bB, c8, be, c9, da, db, dc, T, dd, de, C int32
	var bf, D, df, dg, bC, bg, dh, U, bD, V, W, X, bh, E, F, Y int32
	var Z, aa, ab, bi, di int32
	bE = 0
	dj = m.G0
	o = dj - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = bP
	G = bR
	v = bQ
	H = bU
	I = bJ
	J = bI
	K = bK
	L = bL
	ad = bO
	N = bT
	ae = bF
	O = bS
	af = bG
	ag = bH
	w = bE
	ah = bM
	ai = bN
	bj = bE
	for {
		ac--
		if ac < 0 {
			ac = base.StepsOut(m, ac)
		}
		if uint32(bj) <= 7 {
			bV = l0 + w
			bW = *(*int32)(unsafe.Add(a, uint32(bV)))
			aj = G ^ I
			p = 16
			q = 16711680
			ak = u ^ L
			n = 8
			r = 65280
			al = ae ^ ai
			d = 255
			am = N ^ ag
			P = 24
			an = aj<<(uint(p)%32)&q | (ak<<(uint(n)%32)&r | al&d) | am<<(uint(P)%32)
			ao = bW + an
			i = 2
			dk = *(*int32)(unsafe.Add(a, uint32(e+ao&d<<(uint(i)%32))))
			bX = 4
			dl = *(*int32)(unsafe.Add(a, uint32(bV+bX)))
			j = 6
			b = 1020
			dm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ao)>>(uint(j)%32))&b)))
			k = 14
			dn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ao)>>(uint(k)%32))&b)))
			l = 22
			do = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ao)>>(uint(l)%32))&b)))
			bY = dk ^ dl ^ dm ^ dn ^ do
			x = -16777216
			ap = am<<(uint(p)%32)&x | (aj<<(uint(n)%32)&q | (ak&r | int32(uint32(al)>>(uint(n)%32))&d))
			aq = bY + ap
			dp = *(*int32)(unsafe.Add(a, uint32(e+aq&d<<(uint(i)%32))))
			dq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aq)>>(uint(j)%32))&b)))
			dr = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aq)>>(uint(k)%32))&b)))
			ds = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aq)>>(uint(l)%32))&b)))
			bZ = dp ^ dq ^ dr ^ ds ^ bW
			ar = am<<(uint(n)%32)&x | (aj&q | (int32(uint32(ak)>>(uint(n)%32))&r | int32(uint32(al)>>(uint(p)%32))&d))
			as = bZ + ar
			dt = *(*int32)(unsafe.Add(a, uint32(e+as&d<<(uint(i)%32))))
			du = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(as)>>(uint(j)%32))&b)))
			dv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(as)>>(uint(k)%32))&b)))
			dw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(as)>>(uint(l)%32))&b)))
			b0 = dt ^ du ^ dv ^ dw ^ bY
			at = am&x | (int32(uint32(aj)>>(uint(n)%32))&q | (int32(uint32(ak)>>(uint(p)%32))&r | int32(uint32(al)>>(uint(P)%32))))
			au = b0 + at
			dx = *(*int32)(unsafe.Add(a, uint32(e+au&d<<(uint(i)%32))))
			dy = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(au)>>(uint(j)%32))&b)))
			dz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(au)>>(uint(k)%32))&b)))
			dA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(au)>>(uint(l)%32))&b)))
			b1 = dx ^ dy ^ dz ^ dA ^ bZ
			av = J ^ O
			aw = v ^ K
			ax = ad ^ ah
			ay = H ^ af
			az = av<<(uint(p)%32)&q | (aw<<(uint(n)%32)&r | ax&d) | ay<<(uint(P)%32)
			aA = b1 + az
			dB = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
			dC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
			dD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
			dE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
			b2 = dB ^ dC ^ dD ^ dE ^ b0
			aB = ay<<(uint(p)%32)&x | (av<<(uint(n)%32)&q | (aw&r | int32(uint32(ax)>>(uint(n)%32))&d))
			aC = b2 + aB
			dF = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
			dG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
			dH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
			dI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
			b3 = dF ^ dG ^ dH ^ dI ^ b1
			aD = ay<<(uint(n)%32)&x | (av&q | (int32(uint32(aw)>>(uint(n)%32))&r | int32(uint32(ax)>>(uint(p)%32))&d))
			aE = b3 + aD
			dJ = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
			dK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
			dL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
			dM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
			b4 = dJ ^ dK ^ dL ^ dM ^ b2
			aF = ay&x | (int32(uint32(av)>>(uint(n)%32))&q | (int32(uint32(aw)>>(uint(p)%32))&r | int32(uint32(ax)>>(uint(P)%32))))
			aG = b4 + aF
			dN = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
			dO = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
			dP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
			dQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
			b5 = dN ^ dO ^ dP ^ dQ ^ b3
			aH = b5 + an
			dR = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
			dS = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
			dT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
			dU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
			b6 = dR ^ dS ^ dT ^ dU ^ b4
			aI = b6 + ap
			dV = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
			dW = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
			dX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
			dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
			b7 = dV ^ dW ^ dX ^ dY ^ b5
			aJ = b7 + ar
			dZ = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
			d0 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
			d1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
			d2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
			b8 = dZ ^ d0 ^ d1 ^ d2 ^ b6
			aK = b8 + at
			d3 = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
			d4 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
			d5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
			d6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
			b9 = d3 ^ d4 ^ d5 ^ d6 ^ b7
			aL = b9 + az
			d7 = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
			d8 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
			d9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
			ea = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
			ca = d7 ^ d8 ^ d9 ^ ea ^ b8
			aM = ca + aB
			eb = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
			ec = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
			ed = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
			ee = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
			cb = eb ^ ec ^ ed ^ ee ^ b9
			aN = cb + aD
			ef = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
			eg = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
			eh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
			ei = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
			cc = ef ^ eg ^ eh ^ ei ^ ca
			aO = cc + aF
			ej = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
			ek = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
			el = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
			em = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
			cd = ej ^ ek ^ el ^ em ^ cb
			aP = cd + an
			en = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
			eo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
			ep = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
			eq = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
			ce = en ^ eo ^ ep ^ eq ^ cc
			aQ = ce + ap
			er = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
			es = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
			et = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
			eu = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
			cf = er ^ es ^ et ^ eu ^ cd
			aR = cf + ar
			ev = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
			ew = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
			ex = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
			ey = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
			cg = ev ^ ew ^ ex ^ ey ^ ce
			aS = cg + at
			ez = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
			eA = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
			eB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
			eC = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
			ch = ez ^ eA ^ eB ^ eC ^ cf
			aT = ch + az
			eD = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
			eE = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
			eF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
			eG = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
			ci = eD ^ eE ^ eF ^ eG ^ cg
			aU = ci + aB
			eH = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
			eI = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
			eJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
			eK = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
			cj = eH ^ eI ^ eJ ^ eK ^ ch
			aV = cj + aD
			eL = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
			eM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
			eN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
			eO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
			ck = eL ^ eM ^ eN ^ eO ^ ci
			aW = ck + aF
			eP = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
			eQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
			eR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
			eS = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
			cl = eP ^ eQ ^ eR ^ eS ^ cj
			aX = cl + aF
			eT = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
			eU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
			eV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
			eW = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
			cm = eT ^ eU ^ eV ^ eW ^ ck
			aY = cm + aD
			eX = *(*int32)(unsafe.Add(a, uint32(e+aY&d<<(uint(i)%32))))
			eY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aY)>>(uint(j)%32))&b)))
			eZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aY)>>(uint(k)%32))&b)))
			e0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aY)>>(uint(l)%32))&b)))
			cn = eX ^ eY ^ eZ ^ e0 ^ cl
			aZ = cn + aB
			e1 = *(*int32)(unsafe.Add(a, uint32(e+aZ&d<<(uint(i)%32))))
			e2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aZ)>>(uint(j)%32))&b)))
			e3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aZ)>>(uint(k)%32))&b)))
			e4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aZ)>>(uint(l)%32))&b)))
			co = e1 ^ e2 ^ e3 ^ e4 ^ cm
			a0 = co + az
			e5 = *(*int32)(unsafe.Add(a, uint32(e+a0&d<<(uint(i)%32))))
			e6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a0)>>(uint(j)%32))&b)))
			e7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a0)>>(uint(k)%32))&b)))
			e8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a0)>>(uint(l)%32))&b)))
			cp = e5 ^ e6 ^ e7 ^ e8 ^ cn
			a1 = cp + at
			e9 = *(*int32)(unsafe.Add(a, uint32(e+a1&d<<(uint(i)%32))))
			fa = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a1)>>(uint(j)%32))&b)))
			fb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a1)>>(uint(k)%32))&b)))
			fc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a1)>>(uint(l)%32))&b)))
			cq = e9 ^ fa ^ fb ^ fc ^ co
			a2 = cq + ar
			fd = *(*int32)(unsafe.Add(a, uint32(e+a2&d<<(uint(i)%32))))
			fe = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a2)>>(uint(j)%32))&b)))
			ff = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a2)>>(uint(k)%32))&b)))
			fg = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a2)>>(uint(l)%32))&b)))
			cr = fd ^ fe ^ ff ^ fg ^ cp
			a3 = cr + ap
			fh = *(*int32)(unsafe.Add(a, uint32(e+a3&d<<(uint(i)%32))))
			fi = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a3)>>(uint(j)%32))&b)))
			fj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a3)>>(uint(k)%32))&b)))
			fk = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a3)>>(uint(l)%32))&b)))
			cs = fh ^ fi ^ fj ^ fk ^ cq
			a4 = cs + an
			fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a4)>>(uint(l)%32))&b)))
			fm = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a4)>>(uint(k)%32))&b)))
			fn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a4)>>(uint(j)%32))&b)))
			fo = *(*int32)(unsafe.Add(a, uint32(e+a4&d<<(uint(i)%32))))
			ct = o + w
			*(*int32)(unsafe.Add(a, uint32(ct))) = cs
			*(*int32)(unsafe.Add(a, uint32(ct+bX))) = fl ^ (fm ^ (fo ^ fn)) ^ cr
			if w != P {
				cu = v ^ ad
				cv = u ^ ae
				if w != 8 {
					cy = G
					cz = N
					cA = O
					cB = cu
					cC = v
					cD = u
					cE = H
					cF = cv
				} else {
					cw = -16711936
					cx = 16711935
					cy = G ^ cx
					cz = N ^ 16776960
					cA = O ^ cx
					cB = cu ^ -16711681
					cC = v ^ cw
					cD = u ^ cw
					cE = H ^ -16776961
					cF = cv ^ 255
				}
				cG = cy
				cH = cz
				cI = cA
				cJ = cB
				cK = L ^ ai
				cL = K ^ ah
				cM = af
				cN = ag
				cO = cC
				cP = cF
				cQ = cD
				cR = cE
				cS = J ^ K
				cT = I ^ L
				cU = J
				cV = I
			} else {
				cG = u
				cH = G
				cI = v
				cJ = H
				cK = I
				cL = J
				cM = K
				cN = L
				cO = ad
				cP = N
				cQ = ae
				cR = O
				cS = af
				cT = ag
				cU = ah
				cV = ai
			}
			u = cG
			G = cH
			v = cI
			H = cJ
			I = cK
			J = cL
			K = cM
			L = cN
			ad = cO
			N = cP
			ae = cQ
			O = cR
			af = cS
			ag = cT
			w = w + 8
			ah = cU
			ai = cV
			bj = bj + 2
			continue
		}
		break
		break
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c = 16
	a5 = int32(uint32(s) >> (uint(c) % 32))
	y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(uint32(Q) >> (uint(c) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = z << (uint(c) % 32)
	bl = cW | bk
	cX = y ^ (bl ^ bL)
	bm = int32(uint32(z) >> (uint(c) % 32))
	bn = (a5^(cX^bm^z^Q))<<(uint(c)%32) ^ bO
	bo = s ^ bM
	bp = bn ^ int32(uint32(bo)>>(uint(c)%32))
	A = 65535
	bq = y ^ bN
	br = int32(uint32(bq)>>(uint(c)%32)) ^ bF
	cY = bo << (uint(c) % 32)
	a6 = br ^ cY
	a7 = int32(uint32(a6) >> (uint(c) % 32))
	bs = br << (uint(c) % 32)
	t = -65536
	cZ = a6 & t
	c0 = a7 | bs ^ cZ
	a8 = int32(uint32(y) >> (uint(c) % 32))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = bt << (uint(c) % 32)
	c1 = Q << (uint(c) % 32)
	bu = Q & A
	c2 = a9 ^ (c1 ^ (bu ^ (bK ^ z&A ^ bl ^ y)))
	ba = int32(uint32(bt) >> (uint(c) % 32))
	c3 = (a8^(c2^ba)^a5^s)<<(uint(c)%32) ^ bP
	R = y << (uint(c) % 32)
	B = c3 ^ int32(uint32(R^(a9^cX)^s)>>(uint(c)%32))
	bb = int32(uint32(c3) >> (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = bv << (uint(c) % 32)
	bw = z & t
	bx = int32(uint32(bv) >> (uint(c) % 32))
	c4 = bc ^ (bw ^ (s&t ^ bI ^ bk ^ bm) ^ bu ^ bt ^ ba) ^ bx
	c5 = a5 ^ a8
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = int32(uint32(by) >> (uint(c) % 32))
	c6 = (c4^(c5^bz))<<(uint(c)%32) ^ bR
	bd = int32(uint32(c6) >> (uint(c) % 32))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bA = c7 << (uint(c) % 32)
	S = s << (uint(c) % 32)
	bB = by << (uint(c) % 32)
	c8 = int32(uint32(bA^(S^(R^(c4^bB))))>>(uint(c)%32)) ^ bS
	be = c8 << (uint(c) % 32)
	c9 = int32(uint32(c7) >> (uint(c) % 32))
	da = c9 ^ (bG ^ (bw | s&A) ^ a8 ^ bk ^ bu ^ c1 ^ ba ^ bc ^ by ^ bz ^ bA)
	db = (da^a5)<<(uint(c)%32) ^ bT
	dc = y ^ bH ^ z ^ cW ^ a9 ^ bv ^ bx
	T = db ^ int32(uint32(R^(dc^bB^bA)^S)>>(uint(c)%32))
	dd = bl ^ Q&t ^ bJ ^ bw ^ bm ^ a9 ^ ba
	de = (dd^(s^c5^bx))<<(uint(c)%32) ^ bQ
	C = de ^ int32(uint32(R^(bc^c2)^S)>>(uint(c)%32))
	bf = C << (uint(c) % 32)
	D = T << (uint(c) % 32)
	df = (dc ^ bz ^ c9 ^ a8) << (uint(c) % 32)
	dg = S ^ da
	bC = bq&t ^ bq<<(uint(c)%32) | int32(uint32(dg)>>(uint(c)%32)) ^ bU
	bg = df ^ (cY ^ (dg^bo)&t) ^ bC
	dh = bg & t
	U = int32(uint32(bg) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp&A ^ c0 ^ B ^ bb ^ bd ^ be ^ T ^ bf ^ D ^ dh ^ U
	bD = bC & A
	V = B << (uint(c) % 32)
	W = c6 ^ int32(uint32(R^(dd^bc)^S^bB)>>(uint(c)%32))
	X = int32(uint32(bn) >> (uint(c) % 32))
	bh = bn & t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD ^ (V ^ (W ^ (X ^ (bh ^ c0) ^ bb ^ B ^ bd) ^ be) ^ bf ^ D) ^ U
	E = bC << (uint(c) % 32)
	F = int32(uint32(db) >> (uint(c) % 32))
	Y = df ^ c8
	Z = int32(uint32(Y) >> (uint(c) % 32))
	aa = W << (uint(c) % 32)
	ab = int32(uint32(de) >> (uint(c) % 32))
	bi = bp << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E ^ (F ^ (Z ^ (aa ^ (ab ^ (bi ^ (X ^ (br&A | bs) ^ bh) ^ V) ^ C)) ^ T) ^ bD) ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi | a7 ^ bp ^ bb ^ B ^ Y ^ ab ^ C ^ aa ^ Z ^ F ^ bf ^ D ^ E
	di = bs ^ cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = X ^ (di | a7) ^ bh ^ Y ^ V ^ ab ^ aa ^ Z ^ F ^ E ^ bD ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6 ^ a7 ^ X ^ bi ^ W ^ Y ^ V ^ ab ^ C ^ aa ^ Z ^ F ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B ^ a6 ^ bb ^ W ^ bd ^ be ^ Y ^ C ^ Z ^ F ^ T ^ bf ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi ^ di | X ^ bh ^ B ^ bd ^ W ^ be ^ V ^ ab ^ C ^ aa ^ F ^ T ^ D ^ E ^ U ^ dh
	m.StepsLeft = ac
	return
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dY, c, C, bw, D, dZ, E, d0, d1, bx, d2, by, bz, bA, d3 int32
	var d4, d5, F, d6, d7, bB, G, bC, H, v, bD, bE, d8, I, d9, ea int32
	var bF, w, J, bG, bH, eb, K, x, L, bI, N, ec, O, ed, ee, bJ int32
	var ef, bK, bL, bM, eg, eh, P, Q, bN, ei, R, S, ej, ek, bO, T int32
	var U, el, V, em, W, bP, en, eo, ep, X, bQ, Y, eq, er, bR, bS int32
	var h, s, e, d, bT, es, bU, y, Z, aa, bV, ab, et, ac, eu, ev int32
	var bW, ew, bX, bY, bZ, ex, ey, ez, z, ad, b0, ae, eA, af, eB, eC int32
	var b1, eD, b2, b3, b4, eE, eF, i, b5, j, eG, f, b6, ag, eH, ah int32
	var eI, eJ, b7, eK, b8, b9, ca, cb, eL, eM, eN, cc, ai, eO, aj, eP int32
	var eQ, cd, eR, ce, cf, cg, ch, eS, eT, eU, ak, ci, al, eV, am, eW int32
	var eX, cj, eY, ck, cl, cm, eZ, A, an, cn, ao, e0, ap, e1, e2, co int32
	var e3, cp, cq, cr, e4, cs, ct, cu, aq, cv, ar, e5, as, e6, e7, cw int32
	var e8, at, cx, cy, t, e9, au, fa, fb, fc, fd, k, av, cz, aw, fe int32
	var ax, ff, fg, cA, fh, ay, cB, cC, u, fi, az, fj, fk, fl, fm, cD int32
	var g, aA, l, cE, aB, fn, aC, fo, fp, cF, fq, cG, cH, cI, cJ, fr int32
	var fs, ft, cK, aD, fu, aE, fv, fw, cL, fx, cM, cN, cO, fy, fz, cP int32
	var aF, fA, aG, fB, fC, cQ, fD, cR, cS, cT, fE, fF, n, fG, aH, fH int32
	var aI, fI, fJ, fK, cU, aJ, fL, fM, cV, aK, fN, aL, fO, fP, cW, fQ int32
	var cX, cY, cZ, fR, fS, aM, c0, aN, fT, aO, fU, fV, c1, fW, c2, c3 int32
	var c4, fX, fY, aP, c5, aQ, fZ, aR, f0, f1, c6, f2, c7, c8, c9, f3 int32
	var f4, aS, da, aT, f5, aU, f6, f7, db, f8, dc, dd, de, f9, ga, aV int32
	var df, aW, gb, aX, gc, gd, dg, ge, dh, di, dj, gf, gg, aY, dk, aZ int32
	var gh, a0, gi, gj, dl, gk, dm, dn, do, gl, gm, o, dp, a1, gn, a2 int32
	var gp, gq, dq, gr, dr, ds, dt, du, gs, gt, gu, gv, a3, gw, a4, gx int32
	var gy, gz, dv, a5, gA, gB, p, dw, a6, gC, a7, gD, gE, dx, gF, dy int32
	var dz, dA, dB, gG, gH, gI, gJ, a8, gK, a9, gL, gM, gN, dC, ba, gO int32
	var gP, q, dD, bb, gQ, bc, gR, gS, dE, gT, dF, dG, dH, dI, gU, gV int32
	var gW, gX, bd, gY, be, gZ, g0, g1, dJ, bf, g2, g3, r, dK, bg, g4 int32
	var bh, g5, g6, dL, g7, dM, dN, dO, dP, g8, g9, ha, hb, bi, hc, bj int32
	var hd, he, hf, dQ, bk, hg, hh, bl, dR, bm, hi, bn, hj, hk, dS, hl int32
	var bo, dT, dU, bp, hm, hn, bq, dV, ho, br, hp, bs, hq, bt, hr, hs int32
	var ht, dW, bu, hu, hv, bv int32
	var dX float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, ed, en, eu, eB, eI, eP, eW, e1, e6, ff, fo, fv, fB, fI, fO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fU, f0, f6, gc, gi, gp, gx, gD, gL, gR, gZ, g5, hd, hj, hr
	B = 0
	dY = m.G0
	c = dY - 48
	m.G0 = c
	if l2 == B {
		goto l
	}
	if l3&32 == 0 {
		goto e
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < d5 {
		goto e
	}
	F = 0
	m.StepsLeft = b - 1
	d6 = Fn4553(m, l1, l2, c+4, c+8, F, F, F)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	switch d6 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bN = l2 + Q + 2
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bN) < uint32(ei) {
		T = P
		U = Q
		goto g
	}
	R = bN
	S = Q
p:
	m.StepsLeft = b - 1
	ej = Fn4905(m, l0, R, 1)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if base.B2i32(ej == 0)|base.B2i32(R == -1) != 0 {
		bv = -1
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO != 0 {
		T = bO
		U = S
		goto g
	}
	W = 1
	bP = S
q:
	m.StepsLeft = b - 1
	en = Fn4905(m, l0, W, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W
	bQ = ep
	Y = bP
r:
	eq = 34
	*(*uint8)(unsafe.Add(a, uint32(X+bQ+15))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bR = l3 & 256
	bS = l3 & 1
	h = l1
	s = l2
	e = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+d))))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>3)&28)+uint32(_consts[79])))
	if int32(uint32(es)>>(uint(bT)%32))&1 != 0 {
		goto u
	}
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + d + bU
	y = d + bU
	if s != y {
		d = y
		goto t
	}
	Z = e + y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto v
	}
	ac = Z
w:
	m.StepsLeft = b - 1
	eu = Fn4905(m, l0, ac, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = bW
	bY = ew
	bZ = ac
x:
	if Z != 0 {
		goto y
	}
z:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = bZ
A:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br == 0 {
		goto B
	}
	hp = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = hp + 1
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bs) < uint32(hq) {
		dW = br
		bu = bs
		goto C
	}
	bt = bs
D:
	m.StepsLeft = b - 1
	hr = Fn4905(m, l0, bt, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = ht
	bu = bt
C:
	hu = 34
	*(*uint8)(unsafe.Add(a, uint32(dW+bu+15))) = uint8(hu)
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hv)+12)) = bu
f:
	bv = 0
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return bv
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bw + 2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(dZ) {
		by = bw
		bz = D
		bA = C
		goto F
	}
	E = D
G:
	m.StepsLeft = b - 1
	d0 = Fn4905(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = d2
	bz = E
	bA = bx
F:
	d3 = 8738
	*(*uint16)(unsafe.Add(a, uint32(by+bA)+16)) = uint16(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = bz
	goto f
E:
	E = 2
	goto G
a:
	m.StepsLeft = b
	return 0
n:
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(dX)&9223372036854775807) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5241(m, l0, dX, l3)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto f
m:
	bB = c + 47
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < 0 {
		goto H
	}
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ea)
	bF = bB
	w = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = bF - 1
	bG = 10
	bH = base.I32_div_u_s(w, bG)
	eb = w - bH*bG | 48
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(eb)
	if 9 < uint32(w) {
		bF = J
		w = bH
		goto I
	}
	K = J
J:
	x = bB - K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto K
	}
	O = x
L:
	m.StepsLeft = b - 1
	ed = Fn4905(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = O
	bL = bJ
	bM = ef
M:
	if x != 0 {
		goto N
	}
O:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = bK
	goto f
H:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bC)
	H = c + 46
	v = bC - G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 10
	bE = base.I32_div_u_s(v, bD)
	d8 = v - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d8)
	I = H - 1
	if 9 < uint32(v) {
		H = I
		v = bE
		goto P
	}
	d9 = 45
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(d9)
	K = I
	goto J
K:
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bI + x
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(ec) {
		bK = N
		bL = L
		bM = bI
		goto M
	}
	O = N
	goto L
N:
	base.MemoryCopy(m, bL+bM+16, K, x)
	goto O
g:
	el = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = el + 1
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(em) {
		X = V
		bQ = T
		Y = U
		goto r
	}
	W = V
	bP = U
	goto q
o:
	R = l2 + 2
	S = B
	goto p
u:
	ey = *(*int32)(unsafe.Add(a, _consts[59]))
	if ey != 0 {
		goto Q
	}
	z = e + d
	if z != 0 {
		goto R
	}
	i = h
S:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= b5 {
		goto T
	}
	m.StepsLeft = b - 1
	j = Fn1248(m, 0, i, s-d, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eG == 0 {
		goto U
	}
	if l3&1048576 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	if l3&512 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto W
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ci + 4
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(eV) {
		ck = ci
		cl = al
		cm = ak
		goto X
	}
	am = al
Y:
	m.StepsLeft = b - 1
	eW = Fn4905(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = eY
	cl = am
	cm = cj
X:
	*(*int32)(unsafe.Add(a, uint32(ck+cm)+16)) = 1819047278
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = cl
i:
	bv = -1
	goto h
v:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bV + e + y
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(et) {
		bX = aa
		bY = bV
		bZ = ab
		goto x
	}
	ac = ab
	goto w
y:
	base.MemoryCopy(m, bX+bY+16, h, Z)
	goto z
j:
	if bq == 0 {
		goto A
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = dV
	s = bq
	e = ho
	goto s
T:
	g = b5 & 255
	switch g - 8 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto d
	case 4:
		goto ac
	case 5:
		goto ad
	default:
	}
	switch g - 34 {
	case 0:
		goto ae
	case 1, 2, 3:
		goto d
	case 4:
		goto af
	case 5:
		goto ag
	default:
	}
	switch g - 60 {
	case 0:
		goto ah
	case 1:
		goto d
	case 2:
		goto ai
	default:
	}
	if g == 47 {
		goto aj
	}
	if g != 92 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 0 {
		goto ak
	}
	aG = 2
al:
	m.StepsLeft = b - 1
	fB = Fn4905(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = cQ
	cS = aG
	cT = fD
am:
	fE = 23644
	*(*uint16)(unsafe.Add(a, uint32(cR+cT)+16)) = uint16(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cS
b:
	bq = d ^ -1 + s
	dV = i + 1
	goto j
c:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = s - cD - d
	dV = i + cD
	goto j
U:
	if bR != 0 {
		goto an
	}
	if uint32(j) < 65536 {
		k = j
		goto k
	}
	cs = j + 16711680
	ct = int32(uint32(cs) >> 10)
	cu = ct&10239 | 55296
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto ao
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = cv + 6
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(e5) {
		at = aq
		cx = ar
		cy = cv
		goto ap
	}
	as = ar
aq:
	m.StepsLeft = b - 1
	e6 = Fn4905(m, l0, as, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = cw
	cx = as
	cy = e8
ap:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cx
	t = at + cy
	e9 = 30044
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(e9)
	au = 15
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct&au)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>12))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs)>>14)&au)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>8)&au)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(fd)
	k = j&1023 | 56320
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = cz + 6
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(fe) {
		ay = av
		cB = aw
		cC = cz
		goto as
	}
	ax = aw
at:
	m.StepsLeft = b - 1
	ff = Fn4905(m, l0, ax, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ay = cA
	cB = ax
	cC = fh
as:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cB
	u = ay + cC
	fi = 30044
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(fi)
	az = 15
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(k&az)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&az)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&az)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(fm)
	goto c
Q:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = Y
	goto i
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto au
	}
	af = z
av:
	m.StepsLeft = b - 1
	eB = Fn4905(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = af
	b3 = b1
	b4 = eD
aw:
	if z != 0 {
		goto ax
	}
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = b2
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = h + eF
	goto S
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = e + b0 + d
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(eA) {
		b2 = ae
		b3 = ad
		b4 = b0
		goto aw
	}
	af = ae
	goto av
ax:
	base.MemoryCopy(m, b3+b4+16, h, z)
	goto ay
V:
	if bR != 0 {
		goto az
	}
	if f == 0 {
		goto aA
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = cc + 6
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(eO) {
		ce = f
		cf = ai
		cg = cc
		goto aB
	}
	aj = ai
aC:
	m.StepsLeft = b - 1
	eP = Fn4905(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = cd
	cf = aj
	cg = eR
aB:
	ch = ce + cg
	eS = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(ch)+20)) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = cf
	goto c
az:
	if f == 0 {
		goto aD
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = b6 + 3
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(eH) {
		b8 = f
		b9 = ag
		ca = b6
		goto aE
	}
	ah = ag
aF:
	m.StepsLeft = b - 1
	eI = Fn4905(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = ah
	ca = eK
aE:
	cb = b8 + ca
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+18)) = uint8(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(cb)+16)) = uint16(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = b9
	goto c
aD:
	ah = 3
	goto aF
aA:
	aj = 6
	goto aC
W:
	am = 4
	goto Y
an:
	if base.B2i32(l3&2048 == 0)&base.B2i32(4294967293 < uint32(j-8234)) != 0 {
		k = j
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 0 {
		goto aG
	}
	ap = A
aH:
	m.StepsLeft = b - 1
	e1 = Fn4905(m, l0, ap, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	e3 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = ap
	cq = co
	cr = e3
aI:
	if A != 0 {
		goto aJ
	}
aK:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = cp
	goto c
aG:
	cn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = cn + A
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(e0) {
		cp = ao
		cq = an
		cr = cn
		goto aI
	}
	ap = ao
	goto aH
aJ:
	base.MemoryCopy(m, cq+cr+16, i, A)
	goto aK
ao:
	as = 6
	goto aq
ar:
	ax = 6
	goto at
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		goto aL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = dR + 6
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bm) < uint32(hi) {
		bo = bl
		dT = bm
		dU = dR
		goto aM
	}
	bn = bm
aN:
	m.StepsLeft = b - 1
	hj = Fn4905(m, l0, bn, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	hl = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bo = dS
	dT = bn
	dU = hl
aM:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dT
	bp = bo + dU
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = 808482140
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+21)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(bp)+20)) = uint8(hn)
	goto b
ag:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 != 0 {
		goto aO
	}
	if r == 0 {
		goto aP
	}
	hb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bi = hb + 1
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) < uint32(hc) {
		dQ = r
		bk = bi
		goto aQ
	}
	bj = bi
aR:
	m.StepsLeft = b - 1
	hd = Fn4905(m, l0, bj, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = hf
	bk = bj
aQ:
	hg = 39
	*(*uint8)(unsafe.Add(a, uint32(dQ+bk+15))) = uint8(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = bk
	goto b
af:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 != 0 {
		goto aS
	}
	if q == 0 {
		goto aT
	}
	gX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = gX + 1
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bd) < uint32(gY) {
		dJ = q
		bf = bd
		goto aU
	}
	be = bd
aV:
	m.StepsLeft = b - 1
	gZ = Fn4905(m, l0, be, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = g1
	bf = be
aU:
	g2 = 38
	*(*uint8)(unsafe.Add(a, uint32(dJ+bf+15))) = uint8(g2)
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = bf
	goto b
ai:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS != 0 {
		goto aW
	}
	if p == 0 {
		goto aX
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = gJ + 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(gK) {
		dC = p
		ba = a8
		goto aY
	}
	a9 = a8
aZ:
	m.StepsLeft = b - 1
	gL = Fn4905(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = gN
	ba = a9
aY:
	gO = 62
	*(*uint8)(unsafe.Add(a, uint32(dC+ba+15))) = uint8(gO)
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gP)+12)) = ba
	goto b
ah:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS != 0 {
		goto a0
	}
	if o == 0 {
		goto a1
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = gv + 1
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(gw) {
		dv = o
		a5 = a3
		goto a2
	}
	a4 = a3
a3:
	m.StepsLeft = b - 1
	gx = Fn4905(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = gz
	a5 = a4
a2:
	gA = 60
	*(*uint8)(unsafe.Add(a, uint32(dv+a5+15))) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = a5
	goto b
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto a4
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dk + 2
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(gh) {
		dm = aY
		dn = aZ
		do = dk
		goto a5
	}
	a0 = aZ
a6:
	m.StepsLeft = b - 1
	gi = Fn4905(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = dl
	dn = a0
	do = gk
a5:
	gl = 29788
	*(*uint16)(unsafe.Add(a, uint32(dm+do)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = dn
	goto b
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == 0 {
		goto a7
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = df + 2
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(gb) {
		dh = aV
		di = aW
		dj = df
		goto a8
	}
	aX = aW
a9:
	m.StepsLeft = b - 1
	gc = Fn4905(m, l0, aX, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ge = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = dg
	di = aX
	dj = ge
a8:
	gf = 29276
	*(*uint16)(unsafe.Add(a, uint32(dh+dj)+16)) = uint16(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = di
	goto b
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS == 0 {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = da + 2
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aT) < uint32(f5) {
		dc = aS
		dd = aT
		de = da
		goto bb
	}
	aU = aT
bc:
	m.StepsLeft = b - 1
	f6 = Fn4905(m, l0, aU, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = db
	dd = aU
	de = f8
bb:
	f9 = 28252
	*(*uint16)(unsafe.Add(a, uint32(dc+de)+16)) = uint16(f9)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = dd
	goto b
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP == 0 {
		goto bd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = c5 + 2
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aQ) < uint32(fZ) {
		c7 = aP
		c8 = aQ
		c9 = c5
		goto be
	}
	aR = aQ
bf:
	m.StepsLeft = b - 1
	f0 = Fn4905(m, l0, aR, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = c6
	c8 = aR
	c9 = f2
be:
	f3 = 26204
	*(*uint16)(unsafe.Add(a, uint32(c7+c9)+16)) = uint16(f3)
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = c8
	goto b
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto bg
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = c0 + 2
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(fT) {
		c2 = aM
		c3 = aN
		c4 = c0
		goto bh
	}
	aO = aN
bi:
	m.StepsLeft = b - 1
	fU = Fn4905(m, l0, aO, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = c1
	c3 = aO
	c4 = fW
bh:
	fX = 25180
	*(*uint16)(unsafe.Add(a, uint32(c2+c4)+16)) = uint16(fX)
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = c3
	goto b
aj:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 != 0 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = cV + 2
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(fN) {
		cX = n
		cY = aK
		cZ = cV
		goto bl
	}
	aL = aK
bm:
	m.StepsLeft = b - 1
	fO = Fn4905(m, l0, aL, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = cW
	cY = aL
	cZ = fQ
bl:
	fR = 12124
	*(*uint16)(unsafe.Add(a, uint32(cX+cZ)+16)) = uint16(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fS)+12)) = cY
	goto b
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aF = cP + 2
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fA) {
		cR = aA
		cS = aF
		cT = cP
		goto am
	}
	aG = aF
	goto al
ae:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 != 0 {
		goto bn
	}
	if l == 0 {
		goto bo
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = cK + 2
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fu) {
		cM = l
		cN = aD
		cO = cK
		goto bp
	}
	aE = aD
bq:
	m.StepsLeft = b - 1
	fv = Fn4905(m, l0, aE, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = cL
	cN = aE
	cO = fx
bp:
	fy = 8796
	*(*uint16)(unsafe.Add(a, uint32(cM+cO)+16)) = uint16(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = cN
	goto b
bn:
	if l == 0 {
		goto br
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = cE + 6
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fn) {
		cG = l
		cH = aB
		cI = cE
		goto bs
	}
	aC = aB
bt:
	m.StepsLeft = b - 1
	fo = Fn4905(m, l0, aC, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = cF
	cH = aC
	cI = fq
bs:
	cJ = cG + cI
	fr = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(cJ)+20)) = uint16(fr)
	fs = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = cH
	goto b
br:
	aC = 6
	goto bt
bo:
	aE = 2
	goto bq
bj:
	if n == 0 {
		goto bu
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = fG + 1
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(fH) {
		cU = n
		aJ = aH
		goto bv
	}
	aI = aH
bw:
	m.StepsLeft = b - 1
	fI = Fn4905(m, l0, aI, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = fK
	aJ = aI
bv:
	fL = 47
	*(*uint8)(unsafe.Add(a, uint32(cU+aJ+15))) = uint8(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = aJ
	goto b
bu:
	aI = 1
	goto bw
bk:
	aL = 2
	goto bm
bg:
	aO = 2
	goto bi
bd:
	aR = 2
	goto bf
ba:
	aU = 2
	goto bc
a7:
	aX = 2
	goto a9
a4:
	a0 = 2
	goto a6
a0:
	if o == 0 {
		goto bx
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = dp + 6
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(gn) {
		dr = o
		ds = a1
		dt = dp
		goto by
	}
	a2 = a1
bz:
	m.StepsLeft = b - 1
	gp = Fn4905(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	dr = dq
	ds = a2
	dt = gr
by:
	du = dr + dt
	gs = int32(*(*uint16)(unsafe.Add(a, _consts[87])))
	*(*uint16)(unsafe.Add(a, uint32(du)+20)) = uint16(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = ds
	goto b
bx:
	a2 = 6
	goto bz
a1:
	a4 = 1
	goto a3
aW:
	if p == 0 {
		goto bA
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a6 = dw + 6
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a6) < uint32(gC) {
		dy = p
		dz = a6
		dA = dw
		goto bB
	}
	a7 = a6
bC:
	m.StepsLeft = b - 1
	gD = Fn4905(m, l0, a7, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = dx
	dz = a7
	dA = gF
bB:
	dB = dy + dA
	gG = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(dB)+20)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(dB)+16)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = dz
	goto b
bA:
	a7 = 6
	goto bC
aX:
	a9 = 1
	goto aZ
aS:
	if q == 0 {
		goto bD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = dD + 6
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(gQ) {
		dF = q
		dG = bb
		dH = dD
		goto bE
	}
	bc = bb
bF:
	m.StepsLeft = b - 1
	gR = Fn4905(m, l0, bc, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gT = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dF = dE
	dG = bc
	dH = gT
bE:
	dI = dF + dH
	gU = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+20)) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = dG
	goto b
bD:
	bc = 6
	goto bF
aT:
	be = 1
	goto aV
aO:
	if r == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = dK + 6
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(g4) {
		dM = r
		dN = bg
		dO = dK
		goto bH
	}
	bh = bg
bI:
	m.StepsLeft = b - 1
	g5 = Fn4905(m, l0, bh, 0)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	dM = dL
	dN = bh
	dO = g7
bH:
	dP = dM + dO
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(dP)+20)) = uint16(g8)
	g9 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(dP)+16)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = dN
	goto b
bG:
	bh = 6
	goto bI
aP:
	bj = 1
	goto aR
aL:
	bn = 6
	goto aN
B:
	bt = 1
	goto D
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eW, c, eX, eY, eZ, y, e0, z, e1, bO, A, e2, U, f, bP, bQ int32
	var bR, bS, V, bT, bU, bV, W, bW, bX, e3, o, p, X, bY, Y, e4 int32
	var Z, e5, e6, bZ, e7, b0, b1, b2, e8, b3, B, aa, b4, ab, e9, ac int32
	var fa, fb, b5, fc, b6, b7, b8, b9, fd, ad, fe, ae, ff, fg, fh, C int32
	var fi, D, fj, ca, E, fk, af, g, cb, cc, cd, ce, ag, cf, cg, ch int32
	var ah, ci, cj, fl, q, r, ai, ck, aj, fm, ak, fn, fo, cl, fp, cm int32
	var cn, co, fq, cp, F, al, cq, am, fr, an, fs, ft, cr, fu, cs, ct int32
	var cu, cv, fv, ao, fw, ap, fx, G, fy, fz, fA, H, aq, fB, fC, fD int32
	var I, fE, J, fF, cw, K, fG, ar, h, cx, cy, cz, cA, as, cB, cC int32
	var cD, at, cE, cF, fH, s, t, au, cG, av, fI, aw, fJ, fK, cH, fL int32
	var cI, cJ, cK, fM, fN, fO, cL, e, fP, L, fQ, N, fR, cM, O, fS int32
	var ax, i, cN, cO, cP, cQ, ay, cR, cS, cT, az, cU, cV, fT, u, v int32
	var aA, cW, aB, fU, aC, fV, fW, cX, fX, cY, cZ, c0, fY, aD, fZ, w int32
	var aE, c1, aF, f0, aG, f1, f2, c2, f3, c3, c4, c5, c6, f4, f5, aH int32
	var c7, aI, f6, aJ, f7, f8, c8, f9, c9, da, db, dc, ga, gb, gc, dd int32
	var gd, ge, P, de, gf, aK, gg, df, gh, gi, dg, dh, gj, gk, di, dj int32
	var gl, gm, gn, aL, dk, aM, gp, aN, gq, gr, dl, gs, dm, dn, do, dp int32
	var gt, gu, gv, aO, dq, aP, gw, aQ, gx, gy, dr, gz, ds, dt, du, gA int32
	var gB, dv, aR, dw, aS, gC, aT, gD, gE, dx, gF, dy, dz, dA, dB, gG int32
	var gH, gI, aU, aV, dC, aW, gJ, aX, gK, gL, dD, gM, dE, dF, dG, dH int32
	var gN, gO, gP, gQ, dI, aY, dJ, aZ, gR, a0, gS, gT, dK, gU, dL, dM int32
	var dN, dO, gV, gW, gX, gY, dP, d, gZ, dQ, a1, g0, a2, g1, g2, dR int32
	var g3, dS, dT, dU, dV, g4, g5, dW, a3, g6, a4, g7, g8, dX, g9, dY int32
	var dZ, d0, d1, a5, ha, a6, hb, hc, d2, hd, d3, d4, d5, d6, he, d7 int32
	var a7, hf, a8, hg, hh, d8, hi, d9, ea, eb, a9, hj, Q, hk, ba, ec int32
	var bb, hl, bc, hm, hn, ed, ho, ee, ef, eg, eh, hp, hq, bd, ei, be int32
	var hr, bf, hs, ht, ej, hu, ek, el, em, en, hv, eo, hw, hx, bg, hy int32
	var bh, hz, bi, hA, hB, hC, bj, ep, hD, hE, eq, R, bk, er, bl, hF int32
	var bm, hG, hH, es, hI, et, eu, ev, ew, hJ, bn, ex, bo, hK, bp, hL int32
	var hM, ey, hN, ez, eA, eB, eC, hO, hP, hQ, hR, hS, hT, hU, bq, hV int32
	var hW, hX, j, hY, hZ, h0, br, h1, h2, S, eD, bs, bt, h3, bu, h4 int32
	var bv, h5, h6, h7, bw, eE, h8, h9, ia, ib, eF, bx, by, bz, T, ic int32
	var id, ie, eG, bA, ig, ih, k, eH, bB, eI, ii, ij, eJ, ik, bC, il int32
	var bD, im, bE, in, io, ip, bF, eK, iq, ir, is, x, bG, it, iu, iv int32
	var iw, bH, ix, bI, iy, bJ, iz, iA, iB, bK, eL, iC, iD, l, iE, iF int32
	var eM, iG, iH, iI, iJ, eN, iK, eO, iL, n, iM, iN, eP, iO, eQ, iP int32
	var bL, eR, bM, iQ, bN, iR, iS, eS, iT, eT, eU, eV, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e5, fa, fn, fs, fy, fJ, fV, fZ, f1, f7, gq, gx, gD, gK, gS, g1
	_, _, _, _, _, _, _, _, _, _, _, _ = g7, hb, hg, hm, hs, hA, hG, hL, h5, in, iz, iR
	eW = m.G0
	c = eW - 224
	m.G0 = c
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch eX - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
m:
	if l3&3 == 0 {
		h = l3
		goto c
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if fD == 0 {
		goto x
	}
	I = l3 + 1
	if I&3 == 0 {
		h = I
		goto c
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if fE == 0 {
		s = I
		goto d
	}
	J = l3 + 2
	if J&3 == 0 {
		h = J
		goto c
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fF == 0 {
		s = J
		goto d
	}
	cw = 3
	K = l3 + cw
	if K&cw == 0 {
		h = K
		goto c
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if fG == 0 {
		s = K
		goto d
	}
	ar = l3 + 4
	if ar&3 != 0 {
		s = ar
		goto d
	}
	h = ar
c:
	cx = h - 5
	cy = h - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = 4
	cA = cx + cz
	as = cy + cz
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	cC = -2139062144
	if (16843008-cB|cB)&cC == cC {
		cx = cA
		cy = as
		goto y
	}
	cD = cA
	at = as
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 1
	cF = cD + cE
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fH != 0 {
		cD = cF
		at = at + cE
		goto z
	}
	s = cF
d:
	t = s - l3
A:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto B
	}
	aw = t
C:
	m.StepsLeft = b - 1
	fJ = Fn4905(m, l0, aw, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = aw
	cJ = cH
	cK = fL
D:
	if t != 0 {
		goto E
	}
F:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = cI
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if fN&64 == 0 {
		goto G
	}
	e = 8579763
H:
	if e&3 == 0 {
		i = e
		goto e
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fP == 0 {
		goto I
	}
	L = e + 1
	if L&3 == 0 {
		i = L
		goto e
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fQ == 0 {
		u = L
		goto f
	}
	N = e + 2
	if N&3 == 0 {
		i = N
		goto e
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if fR == 0 {
		u = N
		goto f
	}
	cM = 3
	O = e + cM
	if O&cM == 0 {
		i = O
		goto e
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if fS == 0 {
		u = O
		goto f
	}
	ax = e + 4
	if ax&3 != 0 {
		u = ax
		goto f
	}
	i = ax
e:
	cN = i - 5
	cO = i - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 4
	cQ = cN + cP
	ay = cO + cP
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	cS = -2139062144
	if (16843008-cR|cR)&cS == cS {
		cN = cQ
		cO = ay
		goto J
	}
	cT = cQ
	az = ay
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 1
	cV = cT + cU
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if fT != 0 {
		cT = cV
		az = az + cU
		goto K
	}
	u = cV
f:
	v = u - e
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 0 {
		goto M
	}
	aC = v
N:
	m.StepsLeft = b - 1
	fV = Fn4905(m, l0, aC, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	fX = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = aC
	cZ = cX
	c0 = fX
O:
	if v != 0 {
		goto P
	}
Q:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = cY
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	fZ = base.B2i32(aD == 2)
	if aD == 2 {
		goto R
	}
	w = 9
S:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto T
	}
	aG = w
U:
	m.StepsLeft = b - 1
	f1 = Fn4905(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = aG
	c4 = c2
	c5 = f3
V:
	if w != 0 {
		goto W
	}
X:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = c3
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if f5&8 != 0 {
		goto Y
	}
Z:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gc != 1 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dd == 0 {
		goto q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = gd
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8429249, c+208)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
q:
	if l2 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == 0 {
		goto b
	}
	if l2 != P {
		goto aa
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if de == 0 {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	aK = Fn4403(m, de+44, gf)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if df == gh {
		goto b
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if gi&4 != 0 {
		goto b
	}
	dg = df
	dh = 8528843
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = gj
	m.StepsLeft = b - 1
	Fn4908(m, l0, dh, c+192)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
b:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if di == 0 {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if dj == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gl
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8529961, c+176)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
r:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if gn&32 != 0 {
		goto ac
	}
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = dq + 2
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(gw) {
		ds = aO
		dt = aP
		du = dq
		goto af
	}
	aQ = aP
ag:
	m.StepsLeft = b - 1
	gx = Fn4905(m, l0, aQ, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = aQ
	du = gz
af:
	gA = 8254
	*(*uint16)(unsafe.Add(a, uint32(ds+du)+16)) = uint16(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = dt
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dv&64 != 0 {
		goto ah
	}
	aU = dv
ai:
	if aU&32 != 0 {
		goto aj
	}
	dI = aU
ak:
	if dI&16 != 0 {
		goto al
	}
am:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if gY != 0 {
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bd == 0 {
		goto ao
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = ei + 9
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) < uint32(hr) {
		ek = be
		el = bd
		em = ei
		goto ap
	}
	bf = be
aq:
	m.StepsLeft = b - 1
	hs = Fn4905(m, l0, bf, 0)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	hu = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = bf
	el = ej
	em = hu
ap:
	en = el + em
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint8)(unsafe.Add(a, uint32(en)+24)) = uint8(hv)
	i2 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(en)+16)) = i2
	eo = ek
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hw)+12)) = eo
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if hx&16 != 0 {
		goto as
	}
at:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bk != 0 {
		goto au
	}
	bm = R
av:
	m.StepsLeft = b - 1
	hG = Fn4905(m, l0, bm, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	hI = *(*int32)(unsafe.Add(a, uint32(es)+12))
	et = bm
	eu = es
	ev = hI
aw:
	if R != 0 {
		goto ax
	}
ay:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = et
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn == 0 {
		goto az
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = ex + 5
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) < uint32(hK) {
		ez = bn
		eA = bo
		eB = ex
		goto aA
	}
	bp = bo
aB:
	m.StepsLeft = b - 1
	hL = Fn4905(m, l0, bp, 0)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	hN = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ez = ey
	eA = bp
	eB = hN
aA:
	eC = ez + eB
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(eC)+20)) = uint8(hO)
	hP = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(eC)+16)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = eA
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hR == 2 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 0
	m.StepsLeft = b - 1
	Fn4908(m, c+216, 8581082, c+144)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if bq != 0 {
		goto aE
	}
	j = 0
aF:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if hY&64 == 0 {
		k = j
		goto g
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hZ != 2 {
		k = j
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if h0 == 0 {
		k = j
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if br&1 != 0 {
		goto aG
	}
	S = br
aH:
	eD = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if eD == 0 {
		k = j
		goto g
	}
	bs = j + 16
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto aI
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = h3 + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bu) < uint32(h4) {
		bw = bu
		eE = bt
		goto aJ
	}
	bv = bu
aK:
	m.StepsLeft = b - 1
	h5 = Fn4905(m, l0, bv, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = bv
	eE = h7
aJ:
	h8 = 10
	*(*uint8)(unsafe.Add(a, uint32(bw+eE+15))) = uint8(h8)
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h9)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bs
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582778, c+128)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(S)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bx = ib * 24
	by = eF
	bz = eF + 20
	T = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bs
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8581111, c+96)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+216))
	k = ih
g:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if eH == 0 {
		l = k
		goto s
	}
	bB = k + 16
	eI = 1
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eJ = ii + int32(uint32(ij)>>14)&eI
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bC != 0 {
		goto aN
	}
	bE = eI
aO:
	m.StepsLeft = b - 1
	in = Fn4905(m, l0, bE, 0)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = bE
	eK = ip
aP:
	iq = 10
	*(*uint8)(unsafe.Add(a, uint32(bF+eK+15))) = uint8(iq)
	ir = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ir)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bB
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582730, c+80)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	x = 0
	bG = eH
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == eJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8581082, c - -64)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5283(m, l0, l1, bG, x, base.B2i32(uint32(x) < uint32(ik)))
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH == 0 {
		goto aS
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = ix + 1
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bI) < uint32(iy) {
		bK = bI
		eL = bH
		goto aT
	}
	bJ = bI
aU:
	m.StepsLeft = b - 1
	iz = Fn4905(m, l0, bJ, 0)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = bJ
	eL = iB
aT:
	iC = 10
	*(*uint8)(unsafe.Add(a, uint32(bK+eL+15))) = uint8(iC)
	iD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iD)+12)) = bK
	x = x + 1
	bG = bG + 20
	goto aQ
n:
	fB = 10
	*(*uint8)(unsafe.Add(a, uint32(H+aq+15))) = uint8(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = H
	goto m
o:
	m.StepsLeft = b - 1
	fy = Fn4905(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = G
	aq = fA
	goto n
t:
	G = 1
	goto o
v:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if fg == 0 {
		goto m
	}
	if l3&3 == 0 {
		g = l3
		goto h
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if fh == 0 {
		goto aV
	}
	C = l3 + 1
	if C&3 == 0 {
		g = C
		goto h
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if fi == 0 {
		q = C
		goto i
	}
	D = l3 + 2
	if D&3 == 0 {
		g = D
		goto h
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if fj == 0 {
		q = D
		goto i
	}
	ca = 3
	E = l3 + ca
	if E&ca == 0 {
		g = E
		goto h
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if fk == 0 {
		q = E
		goto i
	}
	af = l3 + 4
	if af&3 != 0 {
		q = af
		goto i
	}
	g = af
h:
	cb = g - 5
	cc = g - 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = 4
	ce = cb + cd
	ag = cc + cd
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	cg = -2139062144
	if (16843008-cf|cf)&cg == cg {
		cb = ce
		cc = ag
		goto aW
	}
	ch = ce
	ah = ag
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 1
	cj = ch + ci
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if fl != 0 {
		ch = cj
		ah = ah + ci
		goto aX
	}
	q = cj
i:
	r = q - l3
aY:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto aZ
	}
	ak = r
a0:
	m.StepsLeft = b - 1
	fn = Fn4905(m, l0, ak, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = ak
	cn = cl
	co = fp
a1:
	if r != 0 {
		goto a2
	}
a3:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = cm
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto a4
	}
	an = F
a5:
	m.StepsLeft = b - 1
	fs = Fn4905(m, l0, an, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = an
	ct = cr
	cu = fu
a6:
	if F != 0 {
		goto a7
	}
a8:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = cs
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 0 {
		goto t
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = fw + 1
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(fx) {
		H = ap
		aq = ao
		goto n
	}
	G = ap
	goto o
w:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if eY == 0 {
		goto m
	}
	if l3&3 == 0 {
		f = l3
		goto j
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if eZ == 0 {
		goto a9
	}
	y = l3 + 1
	if y&3 == 0 {
		f = y
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if e0 == 0 {
		o = y
		goto k
	}
	z = l3 + 2
	if z&3 == 0 {
		f = z
		goto j
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if e1 == 0 {
		o = z
		goto k
	}
	bO = 3
	A = l3 + bO
	if A&bO == 0 {
		f = A
		goto j
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if e2 == 0 {
		o = A
		goto k
	}
	U = l3 + 4
	if U&3 != 0 {
		o = U
		goto k
	}
	f = U
j:
	bP = f - 5
	bQ = f - 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 4
	bS = bP + bR
	V = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = V
		goto ba
	}
	bV = bS
	W = V
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = bV + bW
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if e3 != 0 {
		bV = bX
		W = W + bW
		goto bb
	}
	o = bX
k:
	p = o - l3
bc:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto bd
	}
	Z = p
be:
	m.StepsLeft = b - 1
	e5 = Fn4905(m, l0, Z, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = Z
	b1 = bZ
	b2 = e7
bf:
	if p != 0 {
		goto bg
	}
bh:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e8)+12)) = b0
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto bi
	}
	ac = B
bj:
	m.StepsLeft = b - 1
	fa = Fn4905(m, l0, ac, 0)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = ac
	b7 = b5
	b8 = fc
bk:
	if B != 0 {
		goto bl
	}
bm:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = b6
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fe + 1
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ff) <= uint32(ae) {
		G = ae
		goto o
	}
	H = ae
	aq = ad
	goto n
a9:
	p = 0
	goto bc
bd:
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bY + p
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(e4) {
		b0 = Y
		b1 = X
		b2 = bY
		goto bf
	}
	Z = Y
	goto be
a:
	m.StepsLeft = b
	return
bg:
	base.MemoryCopy(m, b1+b2+16, l3, p)
	goto bh
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = b4 + B
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(e9) {
		b6 = ab
		b7 = aa
		b8 = b4
		goto bk
	}
	ac = ab
	goto bj
bl:
	b9 = 16
	base.MemoryCopy(m, b7+b8+b9, b3+b9, B)
	goto bm
aV:
	r = 0
	goto aY
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ck + r
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(fm) {
		cm = aj
		cn = ai
		co = ck
		goto a1
	}
	ak = aj
	goto a0
a2:
	base.MemoryCopy(m, cn+co+16, l3, r)
	goto a3
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = cq + F
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(fr) {
		cs = am
		ct = al
		cu = cq
		goto a6
	}
	an = am
	goto a5
a7:
	cv = 16
	base.MemoryCopy(m, ct+cu+cv, cp+cv, F)
	goto a8
x:
	t = 0
	goto A
B:
	cG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = cG + t
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fI) {
		cI = av
		cJ = au
		cK = cG
		goto D
	}
	aw = av
	goto C
E:
	base.MemoryCopy(m, cJ+cK+16, l3, t)
	goto F
G:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if fO != 0 {
		goto bn
	}
	cL = 8579725
bo:
	e = cL
	goto H
bn:
	cL = 8579774
	goto bo
I:
	v = 0
	goto L
M:
	cW = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = cW + v
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fU) {
		cY = aB
		cZ = aA
		c0 = cW
		goto O
	}
	aC = aB
	goto N
P:
	base.MemoryCopy(m, cZ+c0+16, e, v)
	goto Q
R:
	w = 5
	goto S
T:
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = c1 + w
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(f0) {
		c3 = aF
		c4 = aE
		c5 = c1
		goto V
	}
	aG = aF
	goto U
W:
	if aD == 2 {
		goto bp
	}
	c6 = 8465062
bq:
	base.MemoryCopy(m, c4+c5+16, c6, w)
	goto X
bp:
	c6 = 8439694
	goto bq
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		goto br
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = c7 + 12
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(f6) {
		c9 = aH
		da = aI
		db = c7
		goto bs
	}
	aJ = aI
bt:
	m.StepsLeft = b - 1
	f7 = Fn4905(m, l0, aJ, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	c9 = c8
	da = aJ
	db = f9
bs:
	dc = c9 + db
	ga = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(dc)+24)) = ga
	iX = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(dc)+16)) = iX
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = da
	goto Z
br:
	aJ = 12
	goto bt
aa:
	dg = P
	dh = 8528041
	goto ab
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		goto bu
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = dk + 6
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(gp) {
		dm = aL
		dn = aM
		do = dk
		goto bv
	}
	aN = aM
bw:
	m.StepsLeft = b - 1
	gq = Fn4905(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = dl
	dn = aN
	do = gs
bv:
	dp = dm + do
	gt = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(dp)+20)) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(dp)+16)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = dn
	goto ad
bu:
	aN = 6
	goto bw
ae:
	aQ = 2
	goto ag
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = dw + 9
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(gC) {
		dy = aR
		dz = aS
		dA = dw
		goto by
	}
	aT = aS
bz:
	m.StepsLeft = b - 1
	gD = Fn4905(m, l0, aT, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = dx
	dz = aT
	dA = gF
by:
	dB = dy + dA
	gG = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(dB)+24)) = uint8(gG)
	iY = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(dB)+16)) = iY
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = dz
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = gI
	goto ai
bx:
	aT = 9
	goto bz
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == 0 {
		goto bA
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = dC + 6
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(gJ) {
		dE = aV
		dF = aW
		dG = dC
		goto bB
	}
	aX = aW
bC:
	m.StepsLeft = b - 1
	gK = Fn4905(m, l0, aX, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	gM = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = aX
	dG = gM
bB:
	dH = dE + dG
	gN = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(dH)+20)) = uint16(gN)
	gO = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(dH)+16)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gP)+12)) = dF
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = gQ
	goto ak
bA:
	aX = 6
	goto bC
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto bD
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dJ + 7
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(gR) {
		dL = aY
		dM = aZ
		dN = dJ
		goto bE
	}
	a0 = aZ
bF:
	m.StepsLeft = b - 1
	gS = Fn4905(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dL = dK
	dM = a0
	dN = gU
bE:
	dO = dL + dN
	gV = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(dO)+19)) = gV
	gW = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gX)+12)) = dM
	goto am
bD:
	a0 = 7
	goto bF
an:
	dP = 7
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch gZ&dP - 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	case 3:
		goto bI
	}
	if d == 0 {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = d7 + 19
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a7) < uint32(hf) {
		d9 = d
		ea = a7
		eb = d7
		goto bK
	}
	a8 = a7
bL:
	m.StepsLeft = b - 1
	hg = Fn4905(m, l0, a8, 0)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	d9 = d8
	ea = a8
	eb = hi
bK:
	a9 = d9 + eb
	hj = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(a9)+31)) = hj
	i0 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = i1
	Q = ea
p:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = Q
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto bM
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = ec + 7
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(hl) {
		ee = bb
		ef = ba
		eg = ec
		goto bN
	}
	bc = bb
bO:
	m.StepsLeft = b - 1
	hm = Fn4905(m, l0, bc, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	ho = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = bc
	ef = ed
	eg = ho
bN:
	eh = ef + eg
	hp = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(eh)+19)) = hp
	hq = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(eh)+16)) = hq
	eo = ee
	goto ar
bH:
	if d == 0 {
		goto bP
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = d1 + 10
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(ha) {
		d3 = d
		d4 = a5
		d5 = d1
		goto bQ
	}
	a6 = a5
bR:
	m.StepsLeft = b - 1
	hb = Fn4905(m, l0, a6, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hd = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = a6
	d5 = hd
bQ:
	d6 = d3 + d5
	he = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(d6)+24)) = uint16(he)
	iZ = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(d6)+16)) = iZ
	Q = d4
	goto p
bI:
	if d == 0 {
		goto bS
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = dW + 8
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(g6) {
		dY = d
		dZ = a3
		d0 = dW
		goto bT
	}
	a4 = a3
bU:
	m.StepsLeft = b - 1
	g7 = Fn4905(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dY = dX
	dZ = a4
	d0 = g9
bT:
	*(*int64)(unsafe.Add(a, uint32(dY+d0)+16)) = 2334399943808742000
	Q = dZ
	goto p
bG:
	if d != 0 {
		goto bV
	}
	a2 = dP
bW:
	m.StepsLeft = b - 1
	g1 = Fn4905(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = dR
	dT = a2
	dU = g3
bX:
	dV = dS + dU
	g4 = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(dV)+19)) = g4
	g5 = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(dV)+16)) = g5
	Q = dT
	goto p
bV:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = dQ + 7
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(g0) {
		dS = d
		dT = a1
		dU = dQ
		goto bX
	}
	a2 = a1
	goto bW
bS:
	a4 = 8
	goto bU
bP:
	a6 = 10
	goto bR
bJ:
	a8 = 19
	goto bL
bM:
	bc = 7
	goto bO
ao:
	bf = 9
	goto aq
as:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto bY
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = hy + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(hz) {
		bj = bh
		ep = bg
		goto bZ
	}
	bi = bh
b0:
	m.StepsLeft = b - 1
	hA = Fn4905(m, l0, bi, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = bi
	ep = hC
bZ:
	hD = 38
	*(*uint8)(unsafe.Add(a, uint32(bj+ep+15))) = uint8(hD)
	hE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hE)+12)) = bj
	goto at
bY:
	bi = 1
	goto b0
au:
	er = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = er + R
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bl) < uint32(hF) {
		et = bl
		eu = bk
		ev = er
		goto aw
	}
	bm = bl
	goto av
ax:
	ew = 16
	base.MemoryCopy(m, eu+ev+ew, eq+ew, R)
	goto ay
az:
	bp = 5
	goto aB
aC:
	i3 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = hS
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = i3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8583121, c+160)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto aD
aE:
	hV = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	hW = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+hV)+16)) = uint8(hW)
	hX = *(*int32)(unsafe.Add(a, uint32(c)+216))
	j = hX
	goto aF
aG:
	h1 = *(*int32)(unsafe.Add(a, _consts[3]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+br)))
	S = h2
	goto aH
aI:
	bv = 1
	goto aK
aM:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(by)+8)))
	if ic != 0 {
		goto b1
	}
	eG = T
b2:
	bA = 24
	bx = bx - bA
	by = by + bA
	bz = bz + bA
	T = eG
	goto aL
b1:
	id = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = id
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = T
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8584206, c+112)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eG = T + 1
	goto b2
s:
	if l != 0 {
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if iH&32 != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8581111, c)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	m.G0 = c + 224
	m.StepsLeft = b
	return
aN:
	il = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = il + 1
	im = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bD) < uint32(im) {
		bF = bD
		eK = bC
		goto aP
	}
	bE = bD
	goto aO
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bB
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8581111, c+48)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+216))
	l = iu
	goto s
aS:
	bJ = 1
	goto aU
b3:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if iE&64 != 0 {
		goto u
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l)))
	eM = iF - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	goto b4
b5:
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	if iJ&536870912 != 0 {
		goto b7
	}
	eN = 8448276
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eN
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8579713, c+32)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	iL = *(*int32)(unsafe.Add(a, uint32(eO-12)))
	if iL&33554431 == 0 {
		goto l
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(eO-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i4
	m.StepsLeft = b - 1
	n = Fn4662(m, c+24)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8579784, c+16)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eP&64 != 0 {
		goto l
	}
	iO = *(*int32)(unsafe.Add(a, uint32(n)))
	eQ = iO - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto l
	}
	if eP&128 != 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
l:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bL == 0 {
		goto ca
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = eR + 2
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bM) < uint32(iQ) {
		eT = bL
		eU = bM
		eV = eR
		goto cb
	}
	bN = bM
cc:
	m.StepsLeft = b - 1
	iR = Fn4905(m, l0, bN, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	iT = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	eT = eS
	eU = bN
	eV = iT
cb:
	iU = 2653
	*(*uint16)(unsafe.Add(a, uint32(eT+eV)+16)) = uint16(iU)
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iV)+12)) = eU
	goto b6
b7:
	eN = 8448233
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn6405(m, n)
	a = m.M
	b = m.StepsLeft
	goto l
ca:
	bN = 2
	goto cc
}
func Fn5530(m *base.Module, l0 int32, l1 int32) {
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
	e8 = Fn4905(m, b1, b0, 0)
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
	fb = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fb
	iV = *(*int64)(unsafe.Add(a, _consts[119]))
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
	ce = 8542855
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	m.StepsLeft = c - 1
	Fn4908(m, b+144, 8582921, b+128)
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
	cR = *(*int32)(unsafe.Add(a, _consts[120]))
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
	Fn4827(m, B)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[121]))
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
	Fn4827(m, D)
	a = m.M
	c = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
d:
	ec = *(*int32)(unsafe.Add(a, _consts[122]))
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
	eo = *(*int32)(unsafe.Add(a, _consts[123]))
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
	Fn4827(m, I)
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
	iH = Fn4905(m, b+144, bU, 0)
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
	J = Fn4877(m, h, 1, i, 24)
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
	Fn659(m)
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
	bY = *(*int32)(unsafe.Add(a, _consts[60]))
	if bY != 0 {
		goto Z
	}
aa:
	bZ = 0
	m.StepsLeft = c - 1
	Fn4371(m, bZ, 8410174, bZ)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto f
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	e6 = *(*int32)(unsafe.Add(a, _consts[124]))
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
	fg = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = fg
	iW = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = iW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	b8 = K
	ab = b4
	b9 = fh
	goto v
ab:
	m.StepsLeft = c - 1
	fd = Fn4905(m, b1, 24, 0)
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
	fm = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(cc)+23)) = fm
	iX = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = iX
	goto x
ad:
	m.StepsLeft = c - 1
	fj = Fn4905(m, b+144, ac, 0)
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
	fr = Fn4905(m, b+144, ag, 0)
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
	fu = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = fu
	iY = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[131]))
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
	Fn4908(m, b+144, 8573194, b+112)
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
	fL = Fn4905(m, b+144, ar, 0)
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
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+20)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, _consts[133]))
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
	fU = Fn4905(m, b+144, au, 0)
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
	fH = Fn4905(m, b+144, ap, 0)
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
	fC = Fn4905(m, b+144, an, 0)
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
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	*(*uint8)(unsafe.Add(a, uint32(cv)+24)) = uint8(fF)
	i0 = *(*int64)(unsafe.Add(a, _consts[135]))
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
	fy = Fn4905(m, b+144, al, 0)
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
	Fn4908(m, b+144, 8432705, b+96)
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
	Fn4908(m, b+144, 8432705, b+80)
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
	fY = Fn4905(m, b+144, aw, 0)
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
	Fn4908(m, b+152, 8558291, b - -64)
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
	aH = 8593637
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
	gr = Fn4905(m, b+152, aL, 0)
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
	gM = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(aT)+31)) = gM
	i3 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[138]))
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
	g6 = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+31)) = g6
	i7 = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[141]))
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
	hb = int32(*(*uint16)(unsafe.Add(a, _consts[142])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+20)) = uint16(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[143]))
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
	ga = Fn4905(m, b+152, aB, 0)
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
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+18)) = uint8(gd)
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[145])))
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
	gg = Fn4905(m, b+152, aF, 0)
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
	aH = 8566907
	goto aK
a8:
	aF = 4
	goto ba
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	m.StepsLeft = c - 1
	Fn4908(m, b+152, 8533604, b+48)
	a = m.M
	c = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	c3 = 8566907
	c4 = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	m.StepsLeft = c - 1
	Fn4908(m, b+152, 8536454, b+32)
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
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+32)) = uint8(gz)
	i1 = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[148]))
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
	gv = Fn4905(m, b+152, u, 0)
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
	gA = Fn4905(m, b+152, v, 0)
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
	gE = Fn4905(m, b+152, aQ, 0)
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
	gJ = Fn4905(m, b+152, aR, 0)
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
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(gT)
	i5 = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[151]))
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
	gP = Fn4905(m, b+152, x, 0)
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
	gU = Fn4905(m, b+152, y, 0)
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
	gY = Fn4905(m, b+152, aW, 0)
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
	g3 = Fn4905(m, b+152, aX, 0)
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
	g8 = Fn4905(m, b+152, a3, 0)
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
	hf = Fn4905(m, b+144, a7, 0)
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
	hj = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(dM)+23)) = hj
	i9 = *(*int64)(unsafe.Add(a, _consts[153]))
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
	hl = Fn4905(m, b+144, U, 0)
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
	hp = Fn4905(m, b+144, a9, 0)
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
	Fn5531(m, b+152, hB, bb, 8581089)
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
	Fn4908(m, b+144, 8582707, b+16)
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
	hF = Fn4905(m, b+144, bg, 0)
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
	hK = Fn4905(m, b+144, bl, 0)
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
	Fn5282(m, b+144, bn, eh, 8581089)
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
	hX = Fn4905(m, b+144, bq, 0)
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
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+32)) = uint8(h0)
	ja = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[156]))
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
	h3 = Fn4905(m, b+144, bv, 0)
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
	ib = Fn6299(m, G)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ic = Fn6299(m, bz)
	a = m.M
	c = m.StepsLeft
	if ib == ic {
		goto p
	}
	Z = F
	aa = G
i:
	m.StepsLeft = c - 1
	id = Fn6299(m, aa)
	a = m.M
	c = m.StepsLeft
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	m.StepsLeft = c - 1
	ig = Fn6299(m, ie)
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
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[14]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[14]))))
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
	im = Fn4905(m, b+152, bH, 0)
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
	Fn5420(m, b+152, Y, 0, 8581089)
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
	Fn4908(m, b+144, 8388869, b)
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
	iu = Fn4905(m, b+144, bM, 0)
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
	iz = Fn4905(m, b+144, bR, 0)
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
	s = Fn4873(m, i&-8+24)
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
func Fn6149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, j, f, g, k, l, h int32
	d = 0
	e = 1
	m.StepsLeft = a - 1
	b = Fn1257(m, l0, l1, d, 2, d, e, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	f = 0
	g = 1
	m.StepsLeft = a - 1
	k = Fn1257(m, l0, l1, f, 10, f, g, g)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = k
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j != 0 {
		h = b
		goto d
	}
	goto b
	goto b
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ch, ag, ci, c, cj, t, ck, cl, cm, aU, cn, aV, co, cp, aW int32
	var j, cq, cr, cs, ah, aX, ct, ai, cu, aY, aZ, a0, cv, aj, ak, a1 int32
	var cw, al, cx, a2, a3, a4, cy, am, Q, cz, D, an, a5, cA, a6, cB int32
	var a7, a8, ao, a9, cC, ba, ap, k, l, u, cD, cE, e, R, bb, cF int32
	var S, cG, cH, cI, cJ, bc, cK, aq, ar, cL, f, n, cM, cN, cO, E int32
	var cP, cQ, v, cR, bd, be, bf, bg, cS, cT, cU, T, cV, cW, F, as int32
	var cX, cY, cZ, bh, c0, bi, c1, bj, bk, U, c2, c3, V, bl, c4, o int32
	var c5, G, at, bm, c6, bn, au, bo, W, X, c7, bp, c8, c9, bq, av int32
	var br, aw, ax, da, ay, az, db, g, p, dc, dd, de, H, df, dg, w int32
	var dh, bs, bt, bu, bv, di, dj, dk, x, aA, dl, q, h, dm, bw, I int32
	var dn, bx, do, by, dp, dq, bz, d, dr, Y, ds, Z, dt, bA, aa, du int32
	var aB, y, bB, bC, bD, bE, aC, bF, bG, bH, aD, bI, bJ, dv, J, aE int32
	var dw, dx, z, A, B, r, dy, dz, bK, dA, dB, dC, K, bL, dD, bM int32
	var bN, dE, bO, aF, bP, ab, dF, dG, dH, dI, dJ, dK, dL, bQ, aG, bR int32
	var bS, dM, aH, dN, L, dO, dP, dQ, s, N, bT, dR, aI, dS, bU, bV int32
	var aJ, ac, aK, aL, bW, bX, aM, bY, bZ, b0, b1, b2, b3, dT, O, dU int32
	var b4, dV, b5, dW, aN, aO, dX, dY, ad, ae, aP, dZ, d0, d1, d2, b6 int32
	var d3, b7, b8, aQ, b9, d4, d5, d6, d7, d8, d9, aR, aS, ea, eb, ec int32
	var ed, i, ca, ee, ef, eg, cb, eh, cc, ei, ej, C, P, cd, ek, el int32
	var em, en, eo, ep, ce, aT, eq, er, es, et, eu, ev, cf, ew, cg, ex int32
	_ = d0
	af = 0
	ch = m.G0
	ag = ch - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = l3
	ci = m.G0
	c = ci - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8593637
	cj = *(*int32)(unsafe.Add(a, _consts[59]))
	if cj != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn4347(m, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if cl == 1 {
		goto K
	}
	j = t
L:
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if cq == 0 {
		goto M
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if cr != 0 {
		goto N
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if cs != 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	if ah == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aX == 0 {
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ct == 1 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 0 {
		goto d
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+24)))
	if cu != 73 {
		goto d
	}
	aY = 8447702
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if base.I32_popcnt(aZ) != 1 {
		d = aY
		goto b
	}
	a0 = base.I32_ctz(aZ)
	if 5 <= uint32(a0) {
		d = aY
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[161])))
	k = cv
	l = 8593637
P:
	u = 1
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if cD == u {
		goto Q
	}
	h = af
R:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l
	dm = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = k
	if h != 0 {
		goto S
	}
	bw = 8593637
T:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bw
	m.StepsLeft = b - 1
	I = Fn4346(m, c+148, 8568774, c+128)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if h == 0 {
		z = k
		A = l
		B = I
		r = u
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bx&64 != 0 {
		z = k
		A = l
		B = I
		r = u
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	by = do - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		z = k
		A = l
		B = I
		r = u
		goto e
	}
	if bx&128 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	z = k
	A = l
	B = I
	r = u
e:
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if dy == 1 {
		goto V
	}
	K = 0
W:
	bL = 8593637
	if l0 != 0 {
		goto X
	}
	aF = bL
Y:
	if r == 0 {
		goto Z
	}
	bP = z - 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = bP + 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dF == 95 {
		bP = ab
		goto aa
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+152))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dH == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	m.StepsLeft = b - 1
	dK = Fn4346(m, c+156, 8429267, c+112)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bQ = dK
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bR = 95
	m.StepsLeft = b - 1
	bS = Fn6385(m, aG, bR)
	a = m.M
	b = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dM == bR {
		goto ac
	}
	aH = 0
ad:
	if aH != 0 {
		goto ae
	}
	L = aG
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < uint32(aG+bQ) {
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	s = dQ
	N = aF
s:
	bT = 0
	if base.B2i32(r == bT)|base.B2i32(s == bT) != 0 {
		goto k
	}
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if dR&1 == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[163]))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if dS == 0 {
		goto k
	}
	bU = 8565082
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bV == 0 {
		goto ah
	}
	aJ = s + 1
	ac = bU
	aK = 6
	aL = bV
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(aK == bW)|(base.B2i32(aL != bX)|base.B2i32(bX == bW)) != 0 {
		b0 = ac
		b1 = aL
		goto aj
	}
	aM = 1
	bY = ac + aM
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bZ != 0 {
		aJ = aJ + aM
		ac = bY
		aK = aK - aM
		aL = bZ
		goto ai
	}
	b0 = bY
	b1 = 0
aj:
	b2 = b0
	b3 = b1
ak:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if b3-dT == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	O = Fn4881(m, s)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if b4 != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = O
	b5 = 0
	m.StepsLeft = b - 1
	dW = Fn6393(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn6381(m, O, 35, dW+1)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		ad = b5
		ae = N
		goto t
	}
	m.StepsLeft = b - 1
	aO = Fn4881(m, aN)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if aO == 0 {
		ad = b5
		ae = N
		goto t
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dY)
	ad = aO
	ae = aO
t:
	aP = *(*int32)(unsafe.Add(a, _consts[164]))
	if aP == 0 {
		goto u
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dZ == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O
	m.StepsLeft = b - 1
	d0 = Fn4346(m, c+156, 8429042, c+80)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if d3 != 1 {
		goto ao
	}
	b7 = ad
	b8 = aI
	aQ = b6
	b9 = ae
ap:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c+36))) = j
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b9
	m.StepsLeft = b - 1
	d5 = Fn4348(m, 0, 8532760, c+16)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aR = b7
	aS = d5
aq:
	if aR == 0 {
		i = aS
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, aR)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	i = aS
v:
	if K != 0 {
		goto ar
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4827(m, ef)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
l:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if cb != 0 {
		goto as
	}
at:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cc&64 != 0 {
		goto w
	}
	if cc&128 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
w:
	ej = m.G0
	C = ej - 16
	m.G0 = C
	P = C + 12
	if base.I32_popcnt(l1) != 1 {
		goto m
	}
	cd = base.I32_ctz(l1)
	if base.B2i32(14 < uint32(cd))|base.B2i32(int32(1)<<(uint(cd)%32)&30671 == 0) != 0 {
		goto m
	}
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if ek != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	en = Fn3092(m)
	a = m.M
	b = m.StepsLeft
	if en == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	eo = Fn3099(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	m.StepsLeft = b - 1
	ep = Fn3100(m)
	a = m.M
	b = m.StepsLeft
	aT = ep
x:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aT
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if eq == 0 {
		goto aw
	}
ax:
	et = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn4360(m, l1, et, eu, i)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.G0 = C + 16
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cf&64 != 0 {
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = ew - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto g
	}
	if cf&128 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
g:
	m.G0 = c + 160
	m.G0 = ag + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
K:
	cm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	aU = Fn6149(m, t+16, cm)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aV&64 != 0 {
		goto y
	}
	if aV&128 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
y:
	cp = *(*int32)(unsafe.Add(a, _consts[39]))
	if aU != 0 {
		goto aA
	}
	aW = cp
aB:
	j = aW
	goto L
az:
	m.StepsLeft = b - 1
	Fn6405(m, t)
	a = m.M
	b = m.StepsLeft
	goto y
aA:
	aW = aU
	goto aB
b:
	if d&3 == 0 {
		y = d
		goto h
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dr == 0 {
		goto aC
	}
	Y = d + 1
	if Y&3 == 0 {
		y = Y
		goto h
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ds == 0 {
		J = Y
		goto i
	}
	Z = d + 2
	if Z&3 == 0 {
		y = Z
		goto h
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dt == 0 {
		J = Z
		goto i
	}
	bA = 3
	aa = d + bA
	if aa&bA == 0 {
		y = aa
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if du == 0 {
		J = aa
		goto i
	}
	aB = d + 4
	if aB&3 != 0 {
		J = aB
		goto i
	}
	y = aB
h:
	bB = y - 5
	bC = y - 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 4
	bE = bB + bD
	aC = bC + bD
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	bG = -2139062144
	if (16843008-bF|bF)&bG == bG {
		bB = bE
		bC = aC
		goto aD
	}
	bH = bE
	aD = aC
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = bH + bI
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dv != 0 {
		bH = bJ
		aD = aD + bI
		goto aE
	}
	J = bJ
i:
	aE = J - d
aF:
	m.StepsLeft = b - 1
	dw = Fn4882(m, d, aE)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dw
	z = d
	A = 8593637
	B = aE
	r = af
	goto e
M:
	d = 8444583
	goto b
N:
	d = 8447854
	goto b
O:
	d = 8444563
	goto b
z:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if dq&1 != 0 {
		goto aG
	}
	bz = 8447702
aH:
	d = bz
	goto b
d:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if ak == aj {
		am = aj
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cw == 1 {
		a4 = a1
		goto B
	}
	m.StepsLeft = b - 1
	al = Fn3091(m, ak)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch cx - 1 {
	case 0:
		a4 = al
		goto B
	case 1:
		goto aI
	default:
		am = aj
	}
A:
	Q = am
aJ:
	if Q == 0 {
		goto z
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cz == 0 {
		goto z
	}
	D = c + 152
	an = *(*int32)(unsafe.Add(a, _consts[15]))
	if an == 0 {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cA != 1 {
		goto aL
	}
	a8 = a5
aM:
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if D != 0 {
		goto aN
	}
aO:
	if ao == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = cC + 16
C:
	k = Q
	l = ap
	goto P
B:
	cy = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	am = cy + 16
	goto A
aI:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if a2 != 0 {
		goto aP
	}
	a3 = 8455274
aQ:
	Q = a3
	goto aJ
aP:
	a3 = a2 + 16
	goto aQ
n:
	ap = 8593637
	goto C
D:
	ba = 8593637
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	ap = ba
	goto C
aK:
	if D != 0 {
		goto D
	}
	goto n
aR:
	if D == 0 {
		goto n
	}
	goto D
aL:
	m.StepsLeft = b - 1
	a6 = Fn3091(m, an)
	a = m.M
	b = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = 1
	if uint32(a7) < uint32((cB-a7)&255) {
		goto aR
	}
	a8 = a6
	goto aM
aN:
	if ao != 0 {
		goto aS
	}
	a9 = 8593637
aT:
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	goto aO
aS:
	a9 = 8558608
	goto aT
Q:
	cE = m.G0
	e = cE - 16
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if R == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bb == 0 {
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cF == 1 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+24)))
	if cG != 73 {
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+25)))
	if cH == 1 {
		goto aU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bc = R + cJ
aV:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn512(m, bc, e)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 0 {
		goto aW
	}
	cU = *(*int32)(unsafe.Add(a, _consts[39]))
	q = cU
c:
	m.G0 = e + 16
	h = q
	goto R
j:
	T = 0
	m.StepsLeft = b - 1
	Fn483(m, e, T, T, 1)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cW != 7 {
		aA = T
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	as = 0
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if cX&4 != 0 {
		goto aX
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bj = bi + (c1|as)<<2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == -1 {
		goto p
	}
	U = bk + bi
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if as == c2 {
		goto aZ
	}
a0:
	bj = U + 12
	goto aY
aU:
	cI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bc = cI
	goto aV
aW:
	ar = 0
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+cL)+16)) = uint8(ar)
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == ar {
		q = ar
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(cM) <= uint32(n) {
		goto a1
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cN&64 != 0 {
		goto E
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if cO != 1 {
		goto E
	}
	m.StepsLeft = b - 1
	E = Fn4877(m, f, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cQ & -513
	q = E
	goto c
a1:
	q = f
	goto c
E:
	m.StepsLeft = b - 1
	v = Fn4873(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(n) < uint32(bd) {
		goto a2
	}
	be = bd
a3:
	bf = be + 1
	if bf != 0 {
		goto a4
	}
a5:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cS&64 != 0 {
		q = v
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cT - 1
	q = v
	goto c
a2:
	be = n
	goto a3
a4:
	bg = 16
	base.MemoryCopy(m, v+bg, f+bg, bf)
	goto a5
o:
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	q = aA
	goto c
a6:
	if V == 0 {
		aA = T
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	c4 = m.G0
	o = c4 - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[47]))
	G = *(*int32)(unsafe.Add(a, uint32(c5)+32))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(at+(bm|c6)<<2)))
	if bn == -1 {
		goto F
	}
	au = bn + at
	bo = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bo == G {
		aw = au
		goto G
	}
	W = au
	X = bo
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(c7 != bm) != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bp != c8 {
		goto H
	}
	m.StepsLeft = b - 1
	c9 = Fn6380(m, X+16, G+16, bp)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		aw = W
		goto G
	}
H:
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bq == -1 {
		goto F
	}
	av = bq + at
	br = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if br != G {
		W = av
		X = br
		goto a7
	}
	aw = av
G:
	ax = aw
a8:
	if ax == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn511(m, ax, o+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ay == 0 {
		goto I
	}
	az = 0
	db = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*uint8)(unsafe.Add(a, uint32(ay+db)+16)) = uint8(az)
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g == az {
		x = az
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(dc) <= uint32(p) {
		goto a9
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dd&64 != 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if de != 1 {
		goto J
	}
	m.StepsLeft = b - 1
	H = Fn4877(m, g, 1, p, 24)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	dg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dg & -513
	x = H
f:
	m.G0 = o + 16
	aA = x
	goto o
q:
	goto a6
p:
	V = 0
	goto q
aX:
	cY = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if uint32(cY) <= uint32(as) {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bh = cZ + 0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if c0 != 0 {
		V = bh
		goto q
	}
	goto p
aZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if c3 == 0 {
		V = U
		goto q
	}
	goto a0
I:
	dk = *(*int32)(unsafe.Add(a, _consts[39]))
	x = dk
	goto f
F:
	ax = 0
	goto a8
a9:
	x = g
	goto f
J:
	m.StepsLeft = b - 1
	w = Fn4873(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(p) < uint32(bs) {
		goto ba
	}
	bt = bs
bb:
	bu = bt + 1
	if bu != 0 {
		goto bc
	}
bd:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if di&64 != 0 {
		x = w
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dj - 1
	x = w
	goto f
ba:
	bt = p
	goto bb
bc:
	bv = 16
	base.MemoryCopy(m, w+bv, g+bv, bu)
	goto bd
S:
	bw = h + 16
	goto T
U:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	z = k
	A = l
	B = I
	r = u
	goto e
aG:
	bz = 8447833
	goto aH
aC:
	aE = 0
	goto aF
V:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	bK = Fn6149(m, dz, B)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4827(m, dB)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bK + 16
	K = bK
	goto W
X:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dD != 35 {
		s = l0
		N = bL
		goto s
	}
	bM = 35
	m.StepsLeft = b - 1
	bN = Fn6385(m, l0, bM)
	a = m.M
	b = m.StepsLeft
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dE == bM {
		goto be
	}
	bO = 0
bf:
	aF = bO
	goto Y
be:
	bO = bN
	goto bf
Z:
	s = 0
	N = aF
	goto s
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	m.StepsLeft = b - 1
	dI = Fn4346(m, c+156, 8429273, c+96)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bQ = dI
	goto r
ac:
	aH = bS
	goto ad
ae:
	dN = 45
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dN)
	goto r
ag:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(dP)
	L = L + 1
	goto af
k:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	ec = Fn4348(m, 0, 8532737, c)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i = ec
	goto v
ao:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = j
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	m.StepsLeft = b - 1
	d8 = Fn4348(m, 0, 8532744, c+48)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aR = ad
	aS = d8
	goto aq
ah:
	b2 = bU
	b3 = 0
	goto ak
al:
	b7 = 0
	b8 = 8593637
	aQ = s
	b9 = N
	goto ap
am:
	m.StepsLeft = b - 1
	Fn4827(m, b4)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto an
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ca&64 != 0 {
		goto l
	}
	if ca&128 != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto l
bg:
	m.StepsLeft = b - 1
	Fn6405(m, K)
	a = m.M
	b = m.StepsLeft
	goto l
as:
	m.StepsLeft = b - 1
	Fn4827(m, cb)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto w
m:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	aT = ce
	goto x
av:
	el = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(P))) = el
	em = *(*int32)(unsafe.Add(a, _consts[168]))
	aT = em
	goto x
aw:
	er = *(*int32)(unsafe.Add(a, _consts[47]))
	es = *(*int32)(unsafe.Add(a, uint32(er)+44))
	*(*int32)(unsafe.Add(a, uint32(P))) = es
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn6157(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, di, bm, c, bn, r, q, p, j, k, i, l, o, s, bo, dj int32
	var dk, dl, as, dm, dn, do, dp, dq, bp, dr, y, bq, br, bs, ds, dt int32
	var du, at, bt, bu, au, bv, dv, dw, dx, bw, bx, av, by, aw, bz, dy int32
	var ax, dz, dA, dB, ay, bA, bB, bC, az, aA, dC, bD, dD, z, bE, bF int32
	var bG, dE, dF, aB, bH, bI, aC, bJ, bK, dG, A, bL, bM, bN, dH, dI int32
	var dJ, aD, bO, bP, bQ, ad, dK, bR, dL, bS, dM, dN, bT, dO, bU, bV int32
	var aE, aF, dP, t, bW, bX, dQ, dR, dS, dT, dU, dV, dW, dX, bY, bZ int32
	var b0, aG, b1, aH, dY, b2, b3, dZ, b4, b5, aI, b6, aJ, b7, d0, aK int32
	var d1, d2, b8, b9, aL, ca, aM, cb, d3, aN, d4, aO, cc, cd, ce, Q int32
	var ae, d5, d6, d7, d8, d9, ea, aP, cf, cg, ch, af, B, ag, eb, ec int32
	var ed, ee, ef, eg, ci, aQ, cj, ck, cl, R, S, C, T, eh, ei, ej int32
	var ek, cm, el, D, cn, co, cp, em, en, eo, aR, cq, cr, cs, ah, ep int32
	var eq, er, es, et, ct, cu, aS, cv, aT, cw, eu, aU, ev, ew, cx, ex int32
	var ey, ez, eA, eB, aV, cy, cz, f, cA, E, F, G, H, v, I, ai int32
	var aj, eC, cB, eD, aW, eE, eF, cC, eG, eH, eI, aX, cD, cE, n, cF int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, cG, eJ, eK, eL, eM, ak, a6, eN int32
	var eO, cH, eP, eQ, cI, eR, cJ, w, U, cK, eS, cL, eT, al, eU, eV int32
	var eW, cM, eX, eY, eZ, cN, cO, cP, e0, e1, cQ, cR, cS, cT, cU, e2 int32
	var e3, e4, a7, cV, e5, e6, e7, a8, cW, cX, g, cY, V, W, am, X int32
	var J, Y, Z, an, e8, e9, cZ, fa, fb, fc, fd, a9, c0, c1, d, c2 int32
	var K, L, x, aa, N, O, P, ao, fe, c3, ff, fg, fh, c4, fi, fj int32
	var fk, c5, fl, fm, fn, ap, fo, fp, ab, fq, fr, c6, c7, fs, ft, fu int32
	var ac, fv, fw, fx, fy, c8, fz, fA, ba, bb, c9, fB, fC, fD, fE, fF int32
	var bc, da, db, h, dc, bd, be, bf, aq, bg, bh, bi, ar, dd, fG, fH int32
	var fI, fJ, fK, fL, fM, e, fN, de, df, bj, dg, bk, dh, fO, bl, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dj, dt, dA, dE, dI, dM, d9, en, eA, eH, eP, eY, e6, fc, fo, fE
	_ = fL
	u = 0
	di = m.G0
	bm = di - 1632
	m.G0 = bm
	c = bm
	bn = -1
	r = u
	q = u
	p = u
	j = u
	k = u
	i = u
	l = u
	o = u
	s = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bn - 1 {
	case 0:
		h = c
		dc = r
		bd = q
		be = p
		bf = j
		aq = k
		bg = i
		bh = l
		bi = o
		ar = s
		goto d
	case 1:
		d = c
		c2 = r
		K = q
		L = p
		x = j
		aa = k
		N = i
		O = l
		P = o
		ao = s
		goto e
	case 2:
		g = c
		cY = r
		V = q
		W = p
		am = j
		X = k
		J = i
		Y = l
		Z = o
		an = s
		goto f
	case 3:
		n = c
		cF = r
		aY = q
		aZ = p
		a0 = j
		a1 = k
		a2 = i
		a3 = l
		a4 = o
		a5 = s
		goto g
	case 4:
		f = c
		cA = r
		E = q
		F = p
		G = j
		H = k
		v = l
		I = o
		ai = s
		goto h
	case 5:
		cl = r
		R = q
		S = p
		C = o
		T = s
		goto i
	case 6:
		ch = r
		af = q
		B = p
		ag = s
		goto j
	case 7:
		ce = r
		Q = q
		ae = s
		goto k
	case 8:
		bC = r
		az = q
		aA = s
		goto l
	default:
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bo
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	dj = 11296105
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	dl = dk | 1
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(dl)
	as = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	dm = *(*int32)(unsafe.Add(a, _consts[64]))
	if dm != -1 {
		goto x
	}
y:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if dp == 1 {
		goto z
	}
A:
	dA = 11295584
	dB = *(*int32)(unsafe.Add(a, _consts[171]))
	ay = c + 1424
	*(*int32)(unsafe.Add(a, _consts[171])) = ay
	bA = c + 12
	bB = 0
	if 0|base.B2i32(bA == bB) == bB {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fY = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(fY)
	m.G0 = h + 1632
	m.StepsLeft = b
	return
a:
	fN = int32(m.ExcTag)
	f3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fN == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	m.StepsLeft = b
	return
d:
	if dc == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[171])) = aq
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bd
	fJ = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fJ)
	fK = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	fL = Fn4890(m, fK)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		e = h
		goto a
	}
	goto C
e:
	if c2 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[171])) = x
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = fA
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	bb = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	m.StepsLeft = b - 1
	Fn4827(m, ba)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		e = d
		goto a
	}
	if c9 != 0 {
		ba = c9
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	m.StepsLeft = b - 1
	Fn4463(m, 11295116)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	m.StepsLeft = b - 1
	Fn6158(m)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		e = d
		goto a
	}
	fE = 11295584
	fF = *(*int32)(unsafe.Add(a, _consts[171]))
	bc = d + 16
	*(*int32)(unsafe.Add(a, _consts[171])) = bc
	da = d + 12
	db = 0
	if 0|base.B2i32(da == db) == db {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if cY == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[171])) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	cZ = an & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cZ)
	m.StepsLeft = b - 1
	Fn1330(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cZ)
	m.StepsLeft = b - 1
	Fn1378(m)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		e = g
		goto a
	}
	fc = 11295584
	fd = *(*int32)(unsafe.Add(a, _consts[171]))
	a9 = g + 192
	*(*int32)(unsafe.Add(a, _consts[171])) = a9
	c0 = g + 12
	c1 = 0
	if 0|base.B2i32(c0 == c1) == c1 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if cF == 0 {
		goto O
	}
P:
	a8 = n + 368
	*(*int32)(unsafe.Add(a, _consts[171])) = a8
	cW = n + 12
	cX = 0
	if 0|base.B2i32(cW == cX) == cX {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if cA != 0 {
		goto m
	}
	aj = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 6 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	eC = ai & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(eC)
	cB = aj << 4
	m.StepsLeft = b - 1
	Fn4547(m, cB+11299048)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[173]))) = 0
	aj = aj + 1
	goto R
i:
	if cl == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[171])) = C
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if ej == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	ew = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ew)
	cx = *(*int32)(unsafe.Add(a, _consts[174]))
	if cx != 0 {
		goto W
	}
X:
	eA = 11295584
	eB = *(*int32)(unsafe.Add(a, _consts[171]))
	aV = c + 720
	*(*int32)(unsafe.Add(a, _consts[171])) = aV
	cy = c + 12
	cz = 0
	if 0|base.B2i32(cy == cz) == cz {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if ch == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[171])) = B
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if ed == 1 {
		goto ab
	}
	ci = B
ac:
	aQ = c + 896
	*(*int32)(unsafe.Add(a, _consts[171])) = aQ
	cj = c + 12
	ck = 0
	if 0|base.B2i32(cj == ck) == ck {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if ce == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[171])) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Q
	d7 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d7)
	m.StepsLeft = b - 1
	Fn72(m, 11299020)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		e = c
		goto a
	}
	d9 = 11295584
	ea = *(*int32)(unsafe.Add(a, _consts[171]))
	aP = c + 1072
	*(*int32)(unsafe.Add(a, _consts[171])) = aP
	cf = c + 12
	cg = 0
	if 0|base.B2i32(cf == cg) == cg {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if bC == 0 {
		goto ah
	}
ai:
	aO = c + 1248
	*(*int32)(unsafe.Add(a, _consts[171])) = aO
	cc = c + 12
	cd = 0
	if 0|base.B2i32(cc == cd) == cd {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	dn = as & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dn)
	m.StepsLeft = b - 1
	Fn146(m)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		e = c
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	dq = as & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dq)
	bp = 0
	dr = m.G0
	y = dr - 192
	m.G0 = y
	bq = bp
	br = bp
	bs = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != 1 {
		goto al
	}
	au = br
	bv = bq
am:
	if bv == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[171])) = au
ap:
	m.G0 = y + 192
	goto A
al:
	ds = *(*int32)(unsafe.Add(a, _consts[42]))
	if ds == 0 {
		goto ap
	}
	dt = 11295584
	du = *(*int32)(unsafe.Add(a, _consts[171]))
	at = y + 16
	*(*int32)(unsafe.Add(a, _consts[171])) = at
	bt = y + 12
	bu = 0
	if 0|base.B2i32(bt == bu) == bu {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	au = du
	bv = 0
	goto am
aq:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bt
	goto ar
an:
	dv = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn4468(m, dv, 1141)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw == 0 {
		goto ao
	}
	dx = int32(m.ExcTag)
	fZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dx != 0 {
		m.ExcPending = 1
		e = c
		goto a
	}
	bw = int32(fZ)
	m.G0 = y
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = y + 12
	aw = 0
	bz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if base.B2i32(bz == aw)|base.B2i32(by == aw) == aw {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if ax == 0 {
		goto au
	}
	bq = bx
	br = au
	bs = ax
	goto ak
as:
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if dy == by {
		goto av
	}
	ax = 0
aw:
	goto at
av:
	ax = bz
	goto aw
au:
	m.StepsLeft = b - 1
	Fn6208(m, av, bx)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bC = 0
	az = dB
	aA = as
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA
	goto ax
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = az
	dC = aA & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dC)
	bD = 0
	dD = m.G0
	z = dD - 192
	m.G0 = z
	bE = bD
	bF = bD
	bG = -1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG != 1 {
		goto az
	}
	aC = bF
	bJ = bE
aA:
	if bJ == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, _consts[171])) = aC
	m.G0 = z + 192
	goto ai
az:
	dE = 11295584
	dF = *(*int32)(unsafe.Add(a, _consts[171]))
	aB = z + 16
	*(*int32)(unsafe.Add(a, _consts[171])) = aB
	bH = z + 12
	bI = 0
	if 0|base.B2i32(bH == bI) == bI {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aC = dF
	bJ = 0
	goto aA
aD:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	goto aE
aB:
	bK = 0
	dG = m.G0
	A = dG - 192
	m.G0 = A
	bL = bK
	bM = -1
	bN = bK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM != 1 {
		goto aG
	}
	bQ = bL
	ad = bN
aH:
	if bQ == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = ad
	bY = *(*int32)(unsafe.Add(a, _consts[175]))
	if bY == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[176]))
	if uint32(bZ) < 2 {
		goto b
	}
	b0 = 4
	aG = bY + b0
	b1 = bZ<<2 - b0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH&1 == 0 {
		goto aK
	}
aL:
	b2 = 4
	b3 = b1 - b2
	if b3 != 0 {
		aG = aG + b2
		b1 = b3
		goto aJ
	}
b:
	*(*int32)(unsafe.Add(a, _consts[171])) = ad
	m.G0 = A + 192
	goto aC
n:
	d2 = int32(m.ExcTag)
	f1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if d2 == 0 {
		goto aM
	}
	m.ExcPending = 1
	e = c
	goto a
aG:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if dH == 1 {
		goto aN
	}
aO:
	dI = 11295584
	dJ = *(*int32)(unsafe.Add(a, _consts[171]))
	aD = A + 16
	*(*int32)(unsafe.Add(a, _consts[171])) = aD
	bO = A + 12
	bP = 0
	if 0|base.B2i32(bO == bP) == bP {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[178])) = 1724
	goto aO
aQ:
	bQ = 0
	ad = dJ
	goto aH
aP:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	goto aQ
o:
	dZ = int32(m.ExcTag)
	f0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dZ == 0 {
		goto aR
	}
	m.ExcPending = 1
	goto n
aI:
	dK = *(*int32)(unsafe.Add(a, _consts[179]))
	bR = dK
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4470(m, 11295496, 1725)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, _consts[179]))
	if bR != bS {
		bR = bS
		goto aS
	}
	dM = 11296105
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	bT = 2
	dO = dN | bT
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(dO)
	bU = *(*int32)(unsafe.Add(a, _consts[176]))
	if uint32(bU) < uint32(bT) {
		goto p
	}
	bV = bU
	aE = 4
	aF = 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bV) <= uint32(aF) {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[175]))
	t = *(*int32)(unsafe.Add(a, uint32(dP+aE)))
	if t&1 != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bW&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bW | 256
	bX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dQ == 2718 {
		goto aU
	}
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dT + 1
	dU = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dW - 1
c:
	dX = *(*int32)(unsafe.Add(a, _consts[176]))
	bV = dX
	aE = aE + 4
	aF = aF + 1
	goto aT
p:
	goto b
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+192))
	if dS == 0 {
		goto c
	}
	goto aV
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dY | 256
	goto aL
aR:
	b4 = int32(f0)
	m.G0 = A
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = A + 12
	aJ = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.B2i32(b7 == aJ)|base.B2i32(b6 == aJ) == aJ {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if aK == 0 {
		goto aY
	}
	bL = b5
	bM = aK
	bN = ad
	goto aF
aW:
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d0 == b6 {
		goto aZ
	}
	aK = 0
a0:
	goto aX
aZ:
	aK = b7
	goto a0
aY:
	m.StepsLeft = b - 1
	Fn6208(m, aI, b5)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	b8 = int32(f1)
	m.G0 = z
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = z + 12
	aM = 0
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if base.B2i32(cb == aM)|base.B2i32(ca == aM) == aM {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if aN == 0 {
		goto a3
	}
	bE = b9
	bF = aC
	bG = aN
	goto ay
a1:
	d3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d3 == ca {
		goto a4
	}
	aN = 0
a5:
	goto a2
a4:
	aN = cb
	goto a5
a3:
	m.StepsLeft = b - 1
	Fn6208(m, aL, b9)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ce = 0
	Q = az
	ae = aA
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	goto a6
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Q
	d5 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d5)
	m.StepsLeft = b - 1
	Fn1292(m)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		e = c
		goto a
	}
	goto af
a7:
	ch = 0
	af = Q
	B = ea
	ag = ae
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(aP))) = cf
	goto a7
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = af
	eb = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(eb)
	ec = 0
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(ec)
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = af
	ee = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ee)
	m.StepsLeft = b - 1
	Fn744(m)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		e = c
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[171]))
	ci = eg
	goto ac
a8:
	cl = 0
	R = af
	S = B
	C = ci
	T = ag
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj
	goto a8
S:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	eh = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(eh)
	m.StepsLeft = b - 1
	Fn1281(m)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		e = c
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	ek = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ek)
	cm = 0
	el = m.G0
	D = el - 192
	m.G0 = D
	cn = cm
	co = cm
	cp = -1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp != 1 {
		goto ba
	}
	cs = cn
	ah = co
bb:
	if cs == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = ah
bd:
	er = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn4870(m, er)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = ah
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
be:
	m.G0 = D + 192
	goto V
ba:
	em = *(*int32)(unsafe.Add(a, _consts[42]))
	if em == 0 {
		goto be
	}
	en = 11295584
	eo = *(*int32)(unsafe.Add(a, _consts[171]))
	aR = D + 16
	*(*int32)(unsafe.Add(a, _consts[171])) = aR
	cq = D + 12
	cr = 0
	if 0|base.B2i32(cq == cr) == cr {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cs = 0
	ah = eo
	goto bb
bf:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq
	goto bg
q:
	et = int32(m.ExcTag)
	f2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if et == 0 {
		goto bh
	}
	m.ExcPending = 1
	e = c
	goto a
bc:
	ep = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn4463(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto q
	}
	goto bd
bh:
	ct = int32(f2)
	m.G0 = D
	cu = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = D + 12
	aT = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if base.B2i32(cw == aT)|base.B2i32(cv == aT) == aT {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if aU == 0 {
		goto bk
	}
	cn = cu
	co = ah
	cp = aU
	goto a9
bi:
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eu == cv {
		goto bl
	}
	aU = 0
bm:
	goto bj
bl:
	aU = cw
	goto bm
bk:
	m.StepsLeft = b - 1
	Fn6208(m, aS, cu)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn4463(m, cx)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		e = c
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	Fn4870(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	goto X
bn:
	f = c
	cA = 0
	E = R
	F = S
	G = j
	H = k
	v = eB
	I = C
	ai = T
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy
	goto bn
m:
	*(*int32)(unsafe.Add(a, _consts[171])) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	aW = ai & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn4357(m)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn6158(m)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		e = f
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[180]))
	if cC != 0 {
		goto bo
	}
bp:
	*(*int64)(unsafe.Add(a, _consts[181])) = -4294967296
	eH = 11295584
	eI = *(*int32)(unsafe.Add(a, _consts[171]))
	aX = f + 544
	*(*int32)(unsafe.Add(a, _consts[171])) = aX
	cD = f + 12
	cE = 0
	if 0|base.B2i32(cD == cE) == cE {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn4827(m, cC)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 0
	goto bp
br:
	n = f
	cF = 0
	aY = E
	aZ = F
	a0 = G
	a1 = H
	a2 = eI
	a3 = v
	a4 = I
	a5 = ai
	goto g
bq:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = cD
	goto br
O:
	*(*int32)(unsafe.Add(a, uint32(n)+1604)) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+1600)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+1608)) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+1612)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+1616)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+1620)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+1624)) = aY
	cG = 1
	eJ = a5 & cG
	*(*uint8)(unsafe.Add(a, uint32(n)+1631)) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if eK == cG {
		goto bs
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[183]))
	a7 = e4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cV == 0 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	m.StepsLeft = b - 1
	e6 = m.T0[e5].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		e = n
		goto a
	}
	a7 = a7 + 4
	goto bt
r:
	goto P
s:
	*(*int32)(unsafe.Add(a, _consts[184])) = U
	goto r
bs:
	eL = *(*int32)(unsafe.Add(a, _consts[184]))
	eM = *(*int32)(unsafe.Add(a, _consts[185]))
	ak = eM
	a6 = eL * 24
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 0 {
		goto bv
	}
	eR = *(*int32)(unsafe.Add(a, _consts[185]))
	cJ = *(*int32)(unsafe.Add(a, _consts[184]))
	w = eR + cJ*24
	U = cJ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto s
	}
	cK = w - 24
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(w-16))))
	if eS == 0 {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+76)))
	if eT != 2 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(w-4)))
	m.StepsLeft = b - 1
	Fn742(m, cL)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		e = n
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if eV&64 != 0 {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	cM = eW - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		e = n
		goto a
	}
u:
	eY = 11202156
	eZ = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = eZ - 1
	cN = 24
	cO = U*cN - cN
	cP = *(*int32)(unsafe.Add(a, _consts[185]))
	e0 = *(*int32)(unsafe.Add(a, _consts[187]))
	e1 = *(*int32)(unsafe.Add(a, uint32(w-8)))
	cQ = cP + (e0|e1)<<2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cO != cR {
		goto bx
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e3
t:
	w = cK
	U = U - 1
	goto bw
bv:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if eN == 0 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	cH = *(*int32)(unsafe.Add(a, uint32(eO)+68))
	if cH == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	eP = m.T0[cH].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		e = n
		goto a
	}
v:
	cI = 24
	ak = ak + cI
	a6 = a6 - cI
	goto bu
bx:
	cS = cR
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS + cP
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if cU != cO {
		cS = cU
		goto by
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = e2
	goto t
bz:
	g = n
	cY = 0
	V = aY
	W = aZ
	am = a0
	X = a1
	J = a2
	Y = a3
	Z = a4
	an = a5
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	goto bz
L:
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	e8 = an & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(e8)
	m.StepsLeft = b - 1
	Fn1329(m)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		e = g
		goto a
	}
	goto M
bA:
	d = g
	c2 = 0
	K = V
	L = W
	x = fd
	aa = X
	N = J
	O = Y
	P = Z
	ao = an
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a9))) = c0
	goto bA
H:
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	fe = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(fe)
	*(*int32)(unsafe.Add(a, _consts[188])) = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[189]))
	if c3 != 0 {
		goto bB
	}
bC:
	c4 = *(*int32)(unsafe.Add(a, _consts[190]))
	if c4 != 0 {
		goto bD
	}
bE:
	c5 = *(*int32)(unsafe.Add(a, _consts[191]))
	if c5 != 0 {
		goto bF
	}
bG:
	*(*int64)(unsafe.Add(a, _consts[192])) = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, _consts[193]))
	if ap != 0 {
		goto bI
	}
	fu = *(*int32)(unsafe.Add(a, _consts[194]))
	ac = fu
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = 0
	*(*int64)(unsafe.Add(a, _consts[194])) = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[196]))
	if c8 != 0 {
		goto bL
	}
bM:
	goto I
bB:
	m.StepsLeft = b - 1
	Fn4463(m, c3)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		e = d
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, _consts[189]))
	m.StepsLeft = b - 1
	Fn4827(m, fg)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4463(m, c4)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		e = d
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	Fn4827(m, fj)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4463(m, c5)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		e = d
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[191]))
	m.StepsLeft = b - 1
	Fn4827(m, fm)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = 0
	goto bG
bI:
	fo = 11291772
	fp = *(*int32)(unsafe.Add(a, _consts[195]))
	ab = fp - 1
	*(*int32)(unsafe.Add(a, _consts[195])) = ab
	fq = *(*int32)(unsafe.Add(a, _consts[192]))
	if uint32(fq) < uint32(ab) {
		goto bN
	}
	c6 = 0
bO:
	c7 = c6
bP:
	*(*int32)(unsafe.Add(a, _consts[193])) = c7
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn2951(m, fs)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	goto bH
bN:
	if !(uint32(ab) <= 8) {
		fr = *(*int32)(unsafe.Add(a, _consts[196]))
		c6 = fr + ab*12 - 108
		goto bO
	}
	c7 = ab*12 + 11291780
	goto bP
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn2951(m, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, ac)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		e = d
		goto a
	}
	ac = fv
	goto bJ
bL:
	m.StepsLeft = b - 1
	Fn4827(m, c8)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		e = d
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[196])) = 0
	goto bM
bQ:
	h = d
	dc = 0
	bd = K
	be = L
	bf = x
	aq = fF
	bg = N
	bh = O
	bi = P
	ar = ao
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = da
	goto bQ
F:
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bd
	dd = 1
	fG = ar & dd
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fG)
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	m.StepsLeft = b - 1
	Fn4893(m, (fH|(ar^-1))&dd, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		e = h
		goto a
	}
	goto G
D:
	de = int32(f3)
	m.G0 = e
	df = *(*int32)(unsafe.Add(a, uint32(de+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = e + 12
	bk = 0
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if base.B2i32(dh == bk)|base.B2i32(dg == bk) == bk {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if bl != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn6208(m, bj, df)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fO == dg {
		goto bU
	}
	bl = 0
bV:
	goto bS
bU:
	bl = dh
	goto bV
bT:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1631)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+1624))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+1620))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+1616))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+1612))
	fU = *(*int32)(unsafe.Add(a, uint32(e)+1608))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+1604))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+1600))
	c = e
	bn = bl
	r = df
	q = fQ
	p = fR
	j = fV
	k = fW
	i = fU
	l = fT
	o = fS
	s = fP
	goto w
}
func Fn6311(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = x*-24 + bn
	k = *(*int32)(unsafe.Add(a, _consts[197]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[198])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 10456360
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+10456352+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[202])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
