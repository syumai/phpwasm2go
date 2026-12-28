package p49

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p43"
	"unsafe"
)

func Fn735(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, y, o, z, A, p, g, B, c, d, q, C, h int32
	var r, s, D, t, E, u, v, e, f, w, i, x int32
	var F, G int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == j {
		goto a
	}
	l = l0 + 32
	n = k << 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if y&2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+o)))
	p = A
c:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 1 {
		goto d
	}
	e = g
	f = l
	w = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	i = 16
	x = w - i
	if x != 0 {
		e = e + i
		f = f + i
		w = x
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	p = l1 + 32
	goto c
d:
	c = g
	d = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+q)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(d+r))) = s
	*(*int32)(unsafe.Add(a, uint32(d+q))) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if s&65280 != 0 {
		goto g
	}
h:
	t = 12
	E = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = E
	u = 16
	v = c + u
	if v != g+n {
		c = v
		d = d + u
		goto f
	}
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto h
}
func Fn1599(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d5, g5, i, d6, g6, cx, g7, g8, d7, d8, g9, g, cy, ha, hb, d9 int32
	var ea, hc, d, cz, hd, he, eb, hf, hg, ec, ed, ee, hh, hi, cA, hj int32
	var aJ, hk, hl, hm, hn, ho, cB, aK, u, v, n, w, j, ef, eg, eh int32
	var ei, hp, o, ac, z, a8, hq, ej, a9, cC, ba, hr, ek, bb, cD, bc int32
	var hs, cE, bd, cF, be, ht, el, em, H, I, aL, en, hu, bf, cG, hv int32
	var eo, ep, eq, er, cH, es, cI, ad, ae, bg, et, hw, eu, ev, af, hx int32
	var cJ, cK, cL, ew, ex, ey, cM, ez, cN, hy, aM, bh, bi, cO, hz, eA int32
	var eB, J, aN, hA, hB, hC, hD, eC, ag, bj, hE, bk, cP, bl, hF, bm int32
	var cQ, bn, hG, eD, bo, cR, bp, hH, eE, K, L, aO, eF, hI, bq, cS int32
	var hJ, eG, eH, eI, eJ, cT, eK, cU, ah, ai, br, eL, hK, eM, eN, eO int32
	var cV, hL, hM, eP, hN, hO, hP, cW, hQ, hR, c, hS, eQ, aP, p, bs int32
	var eR, cX, hT, hU, hV, hW, hX, hY, hZ, h0, bt, aj, aQ, h1, eS, h2 int32
	var h3, h4, h5, bu, h6, eT, h, e, ak, A, bv, h7, eU, bw, cY, bx int32
	var h8, eV, by, cZ, bz, h9, c0, bA, c1, bB, ia, eW, eX, N, O, aR int32
	var eY, ib, bC, c2, ic, eZ, e0, e1, e2, c3, e3, c4, al, am, bD, e4 int32
	var id, e5, e6, e7, c5, e8, e9, fa, fb, fc, ie, q, an, B, bE, ig int32
	var fd, bF, c6, bG, ih, fe, bH, c7, bI, ii, c8, bJ, c9, bK, ij, ff int32
	var fg, P, Q, aS, fh, ik, bL, da, il, fi, fj, fk, fl, db, fm, dc int32
	var ao, ap, bM, fn, im, fo, fp, aq, in, dd, de, df, fq, fr, fs, dg int32
	var ft, dh, io, aT, bN, bO, di, ip, fu, fv, R, aU, iq, ir, is, it int32
	var fw, C, ar, fx, iu, iv, iw, ix, iy, dj, as, aV, iz, fy, iA, iB int32
	var iC, iD, bP, iE, fz, dk, iF, iG, iH, dl, aW, x, y, r, D, k int32
	var fA, fB, fC, fD, iI, s, at, E, bQ, iJ, fE, bR, dm, bS, iK, fF int32
	var bT, dn, bU, iL, do, bV, dp, bW, iM, fG, fH, S, T, aX, fI, iN int32
	var bX, dq, iO, fJ, fK, fL, fM, dr, fN, ds, au, av, bY, fO, iP, fP int32
	var fQ, aw, iQ, dt, du, dv, fR, fS, fT, dw, fU, dx, iR, aY, bZ, b0 int32
	var dy, iS, fV, fW, U, aZ, iT, iU, iV, iW, fX, ax, b1, iX, b2, dz int32
	var b3, iY, b4, dA, b5, iZ, fY, b6, dB, b7, i0, fZ, V, W, a0, f0 int32
	var i1, b8, dC, i2, f1, f2, f3, f4, dD, f5, dE, ay, az, b9, f6, i3 int32
	var f7, f8, f9, dF, dG, ga, i4, a1, gb, ca, dH, i5, gc, i6, i7, aA int32
	var gd, i8, f, ge, l, aB, F, cb, i9, gf, cc, dI, cd, ja, gg, ce int32
	var dJ, cf, jb, dK, cg, dL, ch, jc, gh, gi, X, Y, a2, gj, jd, ci int32
	var dM, je, gk, gl, gm, gn, dN, gp, dO, aC, aD, cj, gq, jf, gr, gs int32
	var gt, gu, gv, gw, gx, gy, jg, t, aE, G, ck, jh, gz, cl, dP, cm int32
	var ji, gA, cn, dQ, co, jj, dR, cp, dS, cq, jk, gB, gC, Z, aa, a3 int32
	var gD, jl, cr, dT, jm, gE, gF, gG, gH, dU, gI, dV, aF, aG, cs, gJ int32
	var jn, gK, gL, aH, jo, dW, dX, dY, gM, gN, gO, dZ, gP, d0, jp, a4 int32
	var ct, cu, d1, jq, gQ, gR, ab, a5, jr, js, jt, ju, gS, a6, d2, d3 int32
	var jv, gT, jw, jx, gU, cv, aI, a7, jy, gV, jz, jA, jB, jC, cw, jD int32
	var gW, jE, jF, jG, d4, jH, jI, jJ, jK, gX, gY, jL, jM, gZ, g0, g1 int32
	var g2, g3, g4, jN int32
	_, _, _, _ = hm, hO, jF, jL
	d5 = 0
	g5 = m.G0
	i = g5 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 2147483647
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d6&-2 != 2 {
		goto ad
	}
	cx = l0 + 48
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g7 == 6 {
		goto ae
	}
	d7 = 1
	m.StepsLeft = b - 1
	d8 = Fn708(m, cx, d7)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if d8 == 0 {
		gZ = d7
		g0 = cx
		goto G
	}
	g = d8
af:
	cy = l0 - -64
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ha == 6 {
		goto ag
	}
	d9 = 2
	m.StepsLeft = b - 1
	ea = Fn708(m, cy, d9)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if ea == 0 {
		gZ = d9
		g0 = cy
		goto G
	}
	d = ea
ah:
	if d6 == 2 {
		goto x
	}
	cz = l0 + 80
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if hd == 4 {
		goto ai
	}
	eb = 3
	m.StepsLeft = b - 1
	hf = Fn715(m, cz, i+28, eb)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		goto x
	}
	ec = eb
	ed = cz
	ee = 9
aj:
	g1 = ee
	g2 = ec
	g3 = ed
	g4 = 0
ak:
	m.StepsLeft = b - 1
	Fn691(m, g1, g2, 0, g4, g3)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
c:
	m.G0 = i + 32
	m.StepsLeft = b
	return
G:
	g1 = 9
	g2 = gZ
	g3 = g0
	g4 = 4
	goto ak
x:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hh == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cA = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hk == 0 {
		goto am
	}
	if 2 <= aJ {
		goto an
	}
	if aJ < 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if jI&64 != 0 {
		goto ap
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jJ + 1
	jK = *(*int32)(unsafe.Add(a, uint32(l1)))
	gX = jK
	gY = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gY
	m.StepsLeft = b - 1
	jL = Fn4601(m, gX, 0, i+8)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 == 0 {
		ec = d5
		ed = d5
		ee = 1
		goto aj
	}
a:
	m.StepsLeft = b
	return
ae:
	g8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = g8
	goto af
ag:
	hb = *(*int32)(unsafe.Add(a, uint32(cy)))
	d = hb
	goto ah
ai:
	he = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = he
	goto x
al:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8481480, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto c
am:
	if aJ < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 6
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hl
	m.StepsLeft = b - 1
	hm = Fn4601(m, cA, 0, i+8)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto c
an:
	ho = m.G0
	cB = 16
	aK = ho - cB
	m.G0 = aK
	u = g + cB
	v = d + cB
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + n
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch j {
	case 0:
		cW = v
		goto y
	case 1:
		goto ar
	default:
	}
	if uint32(n) < uint32(j) {
		goto m
	}
	if base.B2i32(8 < uint32(j))&base.B2i32(1024 <= uint32(n)) == 0 {
		goto as
	}
	hy = m.G0
	aM = hy - 1024
	m.G0 = aM
	if uint32(w-v) <= uint32(j-1) {
		goto z
	}
	bh = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 1024 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bh+aM))) = j + 1
	bh = bh + 4
	goto at
A:
	m.G0 = aK + 16
	goto c
y:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4565(m, hQ)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = v
	p = eQ
	bs = cW
	eR = hS + eQ<<4
	cX = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, _consts[2]))
	if hT != 0 {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(hW) <= uint32(p) {
		goto ax
	}
	bt = eR
ay:
	aj = bs - aP
	if 2 <= uint32(aj) {
		goto az
	}
	if aP == bs {
		goto aA
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4<<2)+uint32(_consts[3])))
	bu = h5
H:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if h6&64 != 0 {
		goto aB
	}
	eT = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = eT
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = bs + h
	switch h {
	case 0:
		C = e
		goto b
	case 1:
		goto aD
	default:
	}
	c5 = 0
	e8 = w - e
	if uint32(e8) < uint32(h) {
		C = c5
		goto b
	}
	if base.B2i32(1023 < uint32(e8))&base.B2i32(9 <= uint32(h)) == 0 {
		goto aE
	}
	io = m.G0
	aT = io - 1024
	m.G0 = aT
	if uint32(w-e) <= uint32(h-1) {
		goto B
	}
	bN = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 1024 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bN+aT))) = h + 1
	bN = bN + 4
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if hL&64 != 0 {
		goto aH
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hM + 1
	eP = 262
aI:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = eP
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	hO = Fn4603(m, hN, aK)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto A
I:
	if cV != 0 {
		cW = cV
		goto y
	}
	goto m
ar:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	bj = 0
	if base.B2i32(v&3 == bj)|base.B2i32(n == bj) == bj {
		goto aJ
	}
	K = v
	L = n
	aO = base.B2i32(n != bj)
n:
	if aO == 0 {
		goto J
	}
	eF = ag & 255
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(eF == hI)|base.B2i32(uint32(L) < 4) == 0 {
		goto aK
	}
	eK = K
	cU = L
aL:
	if cU == 0 {
		goto J
	}
	ah = eK
	ai = cU
d:
	br = ah
	eL = ai
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ag&255 == hK {
		goto aN
	}
	eM = 1
	eN = eL - eM
	if eN != 0 {
		br = br + eM
		eL = eN
		goto aM
	}
J:
	eO = 0
aO:
	cV = eO
	goto I
as:
	ef = j - 2
	eg = w - j
	eh = 1
	ei = j - eh
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+ei))))
	o = v
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eg) < uint32(o) {
		goto m
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	z = eg + eh - o
	a8 = 0
	if base.B2i32(o&3 == a8)|base.B2i32(z == a8) == a8 {
		goto aQ
	}
	H = o
	I = z
	aL = base.B2i32(z != a8)
o:
	if aL == 0 {
		goto K
	}
	en = ac & 255
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(en == hu)|base.B2i32(uint32(I) < 4) == 0 {
		goto aR
	}
	es = H
	cI = I
aS:
	if cI == 0 {
		goto K
	}
	ad = es
	ae = cI
e:
	bg = ad
	et = ae
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ac&255 == hw {
		goto aU
	}
	eu = 1
	ev = et - eu
	if ev != 0 {
		bg = bg + eu
		et = ev
		goto aT
	}
K:
	af = 0
aV:
	if af == 0 {
		goto m
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	if hx == hp {
		goto aW
	}
aX:
	o = af + 1
	goto aP
aQ:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hq == ac&255 {
		goto aY
	}
	ej = 1
	a9 = z - ej
	cC = 0
	ba = o + ej
	if base.B2i32(ba&3 == cC)|base.B2i32(a9 == cC) != 0 {
		H = ba
		I = a9
		aL = base.B2i32(a9 != cC)
		goto o
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hr == ac&255 {
		ad = ba
		ae = a9
		goto e
	}
	ek = 2
	bb = z - ek
	cD = 0
	bc = o + ek
	if base.B2i32(bc&3 == cD)|base.B2i32(bb == cD) != 0 {
		H = bc
		I = bb
		aL = base.B2i32(bb != cD)
		goto o
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if hs == ac&255 {
		ad = bc
		ae = bb
		goto e
	}
	cE = 3
	bd = z - cE
	cF = 0
	be = o + cE
	if base.B2i32(be&cE == cF)|base.B2i32(bd == cF) != 0 {
		H = be
		I = bd
		aL = base.B2i32(bd != cF)
		goto o
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ht == ac&255 {
		ad = be
		ae = bd
		goto e
	}
	el = 4
	em = z - el
	H = o + el
	I = em
	aL = base.B2i32(em != 0)
	goto o
aY:
	ad = o
	ae = z
	goto e
aR:
	bf = H
	cG = I
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bf)))
	eo = hv ^ en*16843009
	ep = -2139062144
	if (16843008-eo|eo)&ep != ep {
		ad = bf
		ae = cG
		goto e
	}
	eq = 4
	er = bf + eq
	cH = cG - eq
	if 3 < uint32(cH) {
		bf = er
		cG = cH
		goto aZ
	}
	es = er
	cI = cH
	goto aS
aU:
	af = bg
	goto aV
aW:
	cJ = 0
	if ef == cJ {
		cN = cJ
		goto L
	}
	cK = g + 17
	cL = af + 1
	ew = ef
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if ex == ey {
		goto a1
	}
	cN = ex - ey
L:
	if cN == 0 {
		cW = af
		goto y
	}
	goto aX
a1:
	cM = 1
	ez = ew - cM
	if ez != 0 {
		cK = cK + cM
		cL = cL + cM
		ew = ez
		goto a0
	}
	cN = cJ
	goto L
a2:
	cV = eC
	goto I
M:
	m.G0 = aM + 1024
	goto a2
z:
	eC = 0
	goto M
au:
	bi = j
	cO = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 0 {
		goto a4
	}
	eB = w - j
	J = v
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eB) < uint32(J) {
		goto z
	}
	aN = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aN {
		eC = J
		goto M
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(u+aN))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(J+aN))))
	if hA == hB {
		aN = aN + 1
		goto a6
	}
	if J == eB {
		goto z
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(J+j))))
	hD = *(*int32)(unsafe.Add(a, uint32(aM+hC<<2)))
	J = J + hD
	goto a5
a4:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*int32)(unsafe.Add(a, uint32(aM+hz<<2))) = bi
	eA = 1
	bi = bi - eA
	cO = cO + eA
	goto a3
aJ:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if hE == ag&255 {
		goto a7
	}
	bk = n - 1
	cP = 0
	bl = d + 17
	if base.B2i32(bl&3 == cP)|base.B2i32(bk == cP) != 0 {
		K = bl
		L = bk
		aO = base.B2i32(bk != cP)
		goto n
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if hF == ag&255 {
		ah = bl
		ai = bk
		goto d
	}
	bm = n - 2
	cQ = 0
	bn = d + 18
	if base.B2i32(bn&3 == cQ)|base.B2i32(bm == cQ) != 0 {
		K = bn
		L = bm
		aO = base.B2i32(bm != cQ)
		goto n
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hG == ag&255 {
		ah = bn
		ai = bm
		goto d
	}
	eD = 3
	bo = n - eD
	cR = 0
	bp = d + 19
	if base.B2i32(bp&eD == cR)|base.B2i32(bo == cR) != 0 {
		K = bp
		L = bo
		aO = base.B2i32(bo != cR)
		goto n
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hH == ag&255 {
		ah = bp
		ai = bo
		goto d
	}
	eE = n - 4
	K = d + 20
	L = eE
	aO = base.B2i32(eE != 0)
	goto n
a7:
	ah = v
	ai = n
	goto d
aK:
	bq = K
	cS = L
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	eG = hJ ^ eF*16843009
	eH = -2139062144
	if (16843008-eG|eG)&eH != eH {
		ah = bq
		ai = cS
		goto d
	}
	eI = 4
	eJ = bq + eI
	cT = cS - eI
	if 3 < uint32(cT) {
		bq = eJ
		cS = cT
		goto a8
	}
	eK = eJ
	cU = cT
	goto aL
aN:
	eO = br
	goto aO
aH:
	eP = 6
	goto aI
a9:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(iu) <= uint32(ar) {
		goto ba
	}
	dj = fx
bb:
	as = w - e
	if 2 <= uint32(as) {
		goto bc
	}
	if e == w {
		goto bd
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	iD = *(*int32)(unsafe.Add(a, uint32(iC<<2)+uint32(_consts[3])))
	bP = iD
N:
	*(*int32)(unsafe.Add(a, uint32(dj))) = bP
	iE = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if iE&64 != 0 {
		goto be
	}
	fz = 262
bf:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = fz
	dk = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dk
	iG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iG + (dk - iF)
	goto A
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	hV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hV + (p - hU)
	goto A
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	hX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	hY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hY + (p - hX)
	m.StepsLeft = b - 1
	Fn4563(m, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = h0 + p<<4
	goto ay
az:
	m.StepsLeft = b - 1
	aQ = Fn5033(m, aj, 1, 24)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eS = aQ + 16
	if aj != 0 {
		goto bg
	}
bh:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+eS))) = uint8(h2)
	bu = aQ
	goto H
bg:
	base.MemoryCopy(m, eS, aP, aj)
	goto bh
aA:
	h3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = h3
	goto H
aB:
	eT = 6
	goto aC
b:
	ar = p + 1
	fx = bt + 16
	if C != 0 {
		goto bi
	}
bj:
	goto a9
aD:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	A = w - e
	bv = 0
	if base.B2i32(e&3 == bv)|base.B2i32(A == bv) == bv {
		goto bk
	}
	N = e
	O = A
	aR = base.B2i32(A != bv)
p:
	if aR == 0 {
		goto O
	}
	eY = ak & 255
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(eY == ib)|base.B2i32(uint32(O) < 4) == 0 {
		goto bl
	}
	e3 = N
	c4 = O
bm:
	if c4 == 0 {
		goto O
	}
	al = e3
	am = c4
f:
	bD = al
	e4 = am
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ak&255 == id {
		goto bo
	}
	e5 = 1
	e6 = e4 - e5
	if e6 != 0 {
		bD = bD + e5
		e4 = e6
		goto bn
	}
O:
	e7 = 0
bp:
	C = e7
	goto b
bk:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h7 == ak&255 {
		goto bq
	}
	eU = 1
	bw = A - eU
	cY = 0
	bx = e + eU
	if base.B2i32(bx&3 == cY)|base.B2i32(bw == cY) != 0 {
		N = bx
		O = bw
		aR = base.B2i32(bw != cY)
		goto p
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if h8 == ak&255 {
		al = bx
		am = bw
		goto f
	}
	eV = 2
	by = A - eV
	cZ = 0
	bz = e + eV
	if base.B2i32(bz&3 == cZ)|base.B2i32(by == cZ) != 0 {
		N = bz
		O = by
		aR = base.B2i32(by != cZ)
		goto p
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if h9 == ak&255 {
		al = bz
		am = by
		goto f
	}
	c0 = 3
	bA = A - c0
	c1 = 0
	bB = e + c0
	if base.B2i32(bB&c0 == c1)|base.B2i32(bA == c1) != 0 {
		N = bB
		O = bA
		aR = base.B2i32(bA != c1)
		goto p
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if ia == ak&255 {
		al = bB
		am = bA
		goto f
	}
	eW = 4
	eX = A - eW
	N = e + eW
	O = eX
	aR = base.B2i32(eX != 0)
	goto p
bq:
	al = e
	am = A
	goto f
bl:
	bC = N
	c2 = O
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bC)))
	eZ = ic ^ eY*16843009
	e0 = -2139062144
	if (16843008-eZ|eZ)&e0 != e0 {
		al = bC
		am = c2
		goto f
	}
	e1 = 4
	e2 = bC + e1
	c3 = c2 - e1
	if 3 < uint32(c3) {
		bC = e2
		c2 = c3
		goto br
	}
	e3 = e2
	c4 = c3
	goto bm
bo:
	e7 = bD
	goto bp
aE:
	e9 = h - 2
	fa = w - h
	fb = 1
	fc = h - fb
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(u+fc))))
	q = e
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fa) < uint32(q) {
		C = c5
		goto b
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	B = fa + fb - q
	bE = 0
	if base.B2i32(q&3 == bE)|base.B2i32(B == bE) == bE {
		goto bt
	}
	P = q
	Q = B
	aS = base.B2i32(B != bE)
q:
	if aS == 0 {
		goto P
	}
	fh = an & 255
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(fh == ik)|base.B2i32(uint32(Q) < 4) == 0 {
		goto bu
	}
	fm = P
	dc = Q
bv:
	if dc == 0 {
		goto P
	}
	ao = fm
	ap = dc
g:
	bM = ao
	fn = ap
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if an&255 == im {
		goto bx
	}
	fo = 1
	fp = fn - fo
	if fp != 0 {
		bM = bM + fo
		fn = fp
		goto bw
	}
P:
	aq = 0
by:
	if aq == 0 {
		C = c5
		goto b
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aq+fc))))
	if ie != in {
		goto Q
	}
	dd = 0
	if e9 == dd {
		dh = dd
		goto R
	}
	de = g + 17
	df = aq + 1
	fq = e9
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if fr == fs {
		goto bA
	}
	dh = fr - fs
R:
	if dh != 0 {
		goto Q
	}
	C = aq
	goto b
bt:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ig == an&255 {
		goto bB
	}
	fd = 1
	bF = B - fd
	c6 = 0
	bG = q + fd
	if base.B2i32(bG&3 == c6)|base.B2i32(bF == c6) != 0 {
		P = bG
		Q = bF
		aS = base.B2i32(bF != c6)
		goto q
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ih == an&255 {
		ao = bG
		ap = bF
		goto g
	}
	fe = 2
	bH = B - fe
	c7 = 0
	bI = q + fe
	if base.B2i32(bI&3 == c7)|base.B2i32(bH == c7) != 0 {
		P = bI
		Q = bH
		aS = base.B2i32(bH != c7)
		goto q
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ii == an&255 {
		ao = bI
		ap = bH
		goto g
	}
	c8 = 3
	bJ = B - c8
	c9 = 0
	bK = q + c8
	if base.B2i32(bK&c8 == c9)|base.B2i32(bJ == c9) != 0 {
		P = bK
		Q = bJ
		aS = base.B2i32(bJ != c9)
		goto q
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ij == an&255 {
		ao = bK
		ap = bJ
		goto g
	}
	ff = 4
	fg = B - ff
	P = q + ff
	Q = fg
	aS = base.B2i32(fg != 0)
	goto q
bB:
	ao = q
	ap = B
	goto g
bu:
	bL = P
	da = Q
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(bL)))
	fi = il ^ fh*16843009
	fj = -2139062144
	if (16843008-fi|fi)&fj != fj {
		ao = bL
		ap = da
		goto g
	}
	fk = 4
	fl = bL + fk
	db = da - fk
	if 3 < uint32(db) {
		bL = fl
		da = db
		goto bC
	}
	fm = fl
	dc = db
	goto bv
bx:
	aq = bM
	goto by
Q:
	q = aq + 1
	goto bs
bA:
	dg = 1
	ft = fq - dg
	if ft != 0 {
		de = de + dg
		df = df + dg
		fq = ft
		goto bz
	}
	dh = dd
	goto R
bD:
	C = fw
	goto b
S:
	m.G0 = aT + 1024
	goto bD
B:
	fw = 0
	goto S
aG:
	bO = h
	di = u
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO != 0 {
		goto bF
	}
	fv = w - h
	R = e
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fv) < uint32(R) {
		goto B
	}
	aU = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aU {
		fw = R
		goto S
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(u+aU))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(R+aU))))
	if iq == ir {
		aU = aU + 1
		goto bH
	}
	if R == fv {
		goto B
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(R+h))))
	it = *(*int32)(unsafe.Add(a, uint32(aT+is<<2)))
	R = R + it
	goto bG
bF:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	*(*int32)(unsafe.Add(a, uint32(aT+ip<<2))) = bO
	fu = 1
	bO = bO - fu
	di = di + fu
	goto bE
bi:
	if 2 < cX {
		aP = e
		p = ar
		bs = C
		eR = fx
		cX = cX - 1
		goto av
	}
	goto bj
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar
	iv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	iw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iw + (ar - iv)
	m.StepsLeft = b - 1
	Fn4563(m, c)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = iy + ar<<4
	goto bb
bc:
	m.StepsLeft = b - 1
	aV = Fn5033(m, as, 1, 24)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	fy = aV + 16
	if as != 0 {
		goto bI
	}
bJ:
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(as+fy))) = uint8(iA)
	bP = aV
	goto N
bI:
	base.MemoryCopy(m, fy, e, as)
	goto bJ
bd:
	iB = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = iB
	goto N
be:
	fz = 6
	goto bf
ao:
	iH = m.G0
	dl = 16
	aW = iH - dl
	m.G0 = aW
	x = g + dl
	y = d + dl
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = y + r
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch k {
	case 0:
		dG = y
		goto C
	case 1:
		goto bK
	default:
	}
	if uint32(r) < uint32(k) {
		goto h
	}
	if base.B2i32(8 < uint32(k))&base.B2i32(1024 <= uint32(r)) == 0 {
		goto bL
	}
	iR = m.G0
	aY = iR - 1024
	m.G0 = aY
	if uint32(D-y) <= uint32(k-1) {
		goto D
	}
	bZ = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 1024 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+aY))) = k + 1
	bZ = bZ + 4
	goto bM
h:
	m.G0 = aW + 16
	goto c
C:
	m.StepsLeft = b - 1
	ga = Fn5018(m)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = y
	a1 = 1
	gb = dG
	ca = ga
	dH = 64
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if i5 != 0 {
		d4 = ca
		goto E
	}
	if uint32(dH) <= uint32(a1) {
		goto bP
	}
	aA = ca
	gd = dH
bQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = gb + i8
	*(*int32)(unsafe.Add(a, uint32(aA+a1<<2))) = f
	ge = a1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch l {
	case 0:
		a6 = f
		goto r
	case 1:
		goto bR
	default:
	}
	gu = D - f
	if uint32(gu) < uint32(l) {
		goto s
	}
	if base.B2i32(1023 < uint32(gu))&base.B2i32(9 <= uint32(l)) == 0 {
		goto bS
	}
	jp = m.G0
	a4 = jp - 1024
	m.G0 = a4
	if uint32(D-f) <= uint32(l-1) {
		goto F
	}
	ct = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct == 1024 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ct+a4))) = l + 1
	ct = ct + 4
	goto bT
T:
	if dF == 0 {
		goto h
	}
	dG = dF
	goto C
bK:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	b1 = 0
	if base.B2i32(y&3 == b1)|base.B2i32(r == b1) == b1 {
		goto bV
	}
	V = y
	W = r
	a0 = base.B2i32(r != b1)
t:
	if a0 == 0 {
		goto U
	}
	f0 = ax & 255
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(f0 == i1)|base.B2i32(uint32(W) < 4) == 0 {
		goto bW
	}
	f5 = V
	dE = W
bX:
	if dE == 0 {
		goto U
	}
	ay = f5
	az = dE
i:
	b9 = ay
	f6 = az
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ax&255 == i3 {
		goto bZ
	}
	f7 = 1
	f8 = f6 - f7
	if f8 != 0 {
		b9 = b9 + f7
		f6 = f8
		goto bY
	}
U:
	f9 = 0
b0:
	dF = f9
	goto T
bL:
	fA = k - 2
	fB = D - k
	fC = 1
	fD = k - fC
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(x+fD))))
	s = y
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fB) < uint32(s) {
		goto h
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	E = fB + fC - s
	bQ = 0
	if base.B2i32(s&3 == bQ)|base.B2i32(E == bQ) == bQ {
		goto b2
	}
	S = s
	T = E
	aX = base.B2i32(E != bQ)
u:
	if aX == 0 {
		goto V
	}
	fI = at & 255
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(fI == iN)|base.B2i32(uint32(T) < 4) == 0 {
		goto b3
	}
	fN = S
	ds = T
b4:
	if ds == 0 {
		goto V
	}
	au = fN
	av = ds
j:
	bY = au
	fO = av
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if at&255 == iP {
		goto b6
	}
	fP = 1
	fQ = fO - fP
	if fQ != 0 {
		bY = bY + fP
		fO = fQ
		goto b5
	}
V:
	aw = 0
b7:
	if aw == 0 {
		goto h
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+fD))))
	if iQ == iI {
		goto b8
	}
b9:
	s = aw + 1
	goto b1
b2:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iJ == at&255 {
		goto ca
	}
	fE = 1
	bR = E - fE
	dm = 0
	bS = s + fE
	if base.B2i32(bS&3 == dm)|base.B2i32(bR == dm) != 0 {
		S = bS
		T = bR
		aX = base.B2i32(bR != dm)
		goto u
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if iK == at&255 {
		au = bS
		av = bR
		goto j
	}
	fF = 2
	bT = E - fF
	dn = 0
	bU = s + fF
	if base.B2i32(bU&3 == dn)|base.B2i32(bT == dn) != 0 {
		S = bU
		T = bT
		aX = base.B2i32(bT != dn)
		goto u
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if iL == at&255 {
		au = bU
		av = bT
		goto j
	}
	do = 3
	bV = E - do
	dp = 0
	bW = s + do
	if base.B2i32(bW&do == dp)|base.B2i32(bV == dp) != 0 {
		S = bW
		T = bV
		aX = base.B2i32(bV != dp)
		goto u
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if iM == at&255 {
		au = bW
		av = bV
		goto j
	}
	fG = 4
	fH = E - fG
	S = s + fG
	T = fH
	aX = base.B2i32(fH != 0)
	goto u
ca:
	au = s
	av = E
	goto j
b3:
	bX = S
	dq = T
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bX)))
	fJ = iO ^ fI*16843009
	fK = -2139062144
	if (16843008-fJ|fJ)&fK != fK {
		au = bX
		av = dq
		goto j
	}
	fL = 4
	fM = bX + fL
	dr = dq - fL
	if 3 < uint32(dr) {
		bX = fM
		dq = dr
		goto cb
	}
	fN = fM
	ds = dr
	goto b4
b6:
	aw = bY
	goto b7
b8:
	dt = 0
	if fA == dt {
		dx = dt
		goto W
	}
	du = g + 17
	dv = aw + 1
	fR = fA
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if fS == fT {
		goto cd
	}
	dx = fS - fT
W:
	if dx == 0 {
		dG = aw
		goto C
	}
	goto b9
cd:
	dw = 1
	fU = fR - dw
	if fU != 0 {
		du = du + dw
		dv = dv + dw
		fR = fU
		goto cc
	}
	dx = dt
	goto W
ce:
	dF = fX
	goto T
X:
	m.G0 = aY + 1024
	goto ce
D:
	fX = 0
	goto X
bN:
	b0 = k
	dy = x
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 != 0 {
		goto cg
	}
	fW = D - k
	U = y
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fW) < uint32(U) {
		goto D
	}
	aZ = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aZ {
		fX = U
		goto X
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(U+aZ))))
	if iT == iU {
		aZ = aZ + 1
		goto ci
	}
	if U == fW {
		goto D
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(U+k))))
	iW = *(*int32)(unsafe.Add(a, uint32(aY+iV<<2)))
	U = U + iW
	goto ch
cg:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*int32)(unsafe.Add(a, uint32(aY+iS<<2))) = b0
	fV = 1
	b0 = b0 - fV
	dy = dy + fV
	goto cf
bV:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if iX == ax&255 {
		goto cj
	}
	b2 = r - 1
	dz = 0
	b3 = d + 17
	if base.B2i32(b3&3 == dz)|base.B2i32(b2 == dz) != 0 {
		V = b3
		W = b2
		a0 = base.B2i32(b2 != dz)
		goto t
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if iY == ax&255 {
		ay = b3
		az = b2
		goto i
	}
	b4 = r - 2
	dA = 0
	b5 = d + 18
	if base.B2i32(b5&3 == dA)|base.B2i32(b4 == dA) != 0 {
		V = b5
		W = b4
		a0 = base.B2i32(b4 != dA)
		goto t
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if iZ == ax&255 {
		ay = b5
		az = b4
		goto i
	}
	fY = 3
	b6 = r - fY
	dB = 0
	b7 = d + 19
	if base.B2i32(b7&fY == dB)|base.B2i32(b6 == dB) != 0 {
		V = b7
		W = b6
		a0 = base.B2i32(b6 != dB)
		goto t
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if i0 == ax&255 {
		ay = b7
		az = b6
		goto i
	}
	fZ = r - 4
	V = d + 20
	W = fZ
	a0 = base.B2i32(fZ != 0)
	goto t
cj:
	ay = y
	az = r
	goto i
bW:
	b8 = V
	dC = W
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	f1 = i2 ^ f0*16843009
	f2 = -2139062144
	if (16843008-f1|f1)&f2 != f2 {
		ay = b8
		az = dC
		goto i
	}
	f3 = 4
	f4 = b8 + f3
	dD = dC - f3
	if 3 < uint32(dD) {
		b8 = f4
		dC = dD
		goto ck
	}
	f5 = f4
	dE = dD
	goto bX
bZ:
	f9 = b9
	goto b0
E:
	m.StepsLeft = b - 1
	Fn4982(m, d4)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto h
cl:
	d2 = aA
	d3 = 0
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ+ge <= d3 {
		d4 = aA
		goto E
	}
	jv = *(*int32)(unsafe.Add(a, _consts[2]))
	if jv != 0 {
		d4 = aA
		goto E
	}
	gT = d2 + 4
	jw = *(*int32)(unsafe.Add(a, uint32(gT)))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gU = jw - jx
	cv = *(*int32)(unsafe.Add(a, uint32(d2)))
	aI = gU - cv
	if 2 <= uint32(aI) {
		goto cn
	}
	if gU == cv {
		goto co
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	jC = *(*int32)(unsafe.Add(a, uint32(jB<<2)+uint32(_consts[3])))
	cw = jC
Y:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw
	jD = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if jD&64 != 0 {
		goto cp
	}
	gW = 262
cq:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = gW
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	jF = Fn4603(m, jE, aW)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	d2 = gT
	d3 = d3 + 1
	goto cm
bP:
	gc = a1 - -64
	m.StepsLeft = b - 1
	i6 = Fn5031(m, ca, gc<<2)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	aA = i6
	gd = gc
	goto bQ
s:
	goto cl
r:
	if a6 != 0 {
		a1 = ge
		gb = a6
		ca = aA
		dH = gd
		goto bO
	}
	goto s
bR:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	F = D - f
	cb = 0
	if base.B2i32(f&3 == cb)|base.B2i32(F == cb) == cb {
		goto cr
	}
	X = f
	Y = F
	a2 = base.B2i32(F != cb)
v:
	if a2 == 0 {
		goto Z
	}
	gj = aB & 255
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(gj == jd)|base.B2i32(uint32(Y) < 4) == 0 {
		goto cs
	}
	gp = X
	dO = Y
ct:
	if dO == 0 {
		goto Z
	}
	aC = gp
	aD = dO
k:
	cj = aC
	gq = aD
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aB&255 == jf {
		goto cv
	}
	gr = 1
	gs = gq - gr
	if gs != 0 {
		cj = cj + gr
		gq = gs
		goto cu
	}
Z:
	gt = 0
cw:
	a6 = gt
	goto r
cr:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i9 == aB&255 {
		goto cx
	}
	gf = 1
	cc = F - gf
	dI = 0
	cd = f + gf
	if base.B2i32(cd&3 == dI)|base.B2i32(cc == dI) != 0 {
		X = cd
		Y = cc
		a2 = base.B2i32(cc != dI)
		goto v
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ja == aB&255 {
		aC = cd
		aD = cc
		goto k
	}
	gg = 2
	ce = F - gg
	dJ = 0
	cf = f + gg
	if base.B2i32(cf&3 == dJ)|base.B2i32(ce == dJ) != 0 {
		X = cf
		Y = ce
		a2 = base.B2i32(ce != dJ)
		goto v
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if jb == aB&255 {
		aC = cf
		aD = ce
		goto k
	}
	dK = 3
	cg = F - dK
	dL = 0
	ch = f + dK
	if base.B2i32(ch&dK == dL)|base.B2i32(cg == dL) != 0 {
		X = ch
		Y = cg
		a2 = base.B2i32(cg != dL)
		goto v
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if jc == aB&255 {
		aC = ch
		aD = cg
		goto k
	}
	gh = 4
	gi = F - gh
	X = f + gh
	Y = gi
	a2 = base.B2i32(gi != 0)
	goto v
cx:
	aC = f
	aD = F
	goto k
cs:
	ci = X
	dM = Y
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(ci)))
	gk = je ^ gj*16843009
	gl = -2139062144
	if (16843008-gk|gk)&gl != gl {
		aC = ci
		aD = dM
		goto k
	}
	gm = 4
	gn = ci + gm
	dN = dM - gm
	if 3 < uint32(dN) {
		ci = gn
		dM = dN
		goto cy
	}
	gp = gn
	dO = dN
	goto ct
cv:
	gt = cj
	goto cw
bS:
	gv = l - 2
	gw = D - l
	gx = 1
	gy = l - gx
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(x+gy))))
	t = f
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gw) < uint32(t) {
		goto s
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	G = gw + gx - t
	ck = 0
	if base.B2i32(t&3 == ck)|base.B2i32(G == ck) == ck {
		goto cA
	}
	Z = t
	aa = G
	a3 = base.B2i32(G != ck)
w:
	if a3 == 0 {
		goto aa
	}
	gD = aE & 255
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(gD == jl)|base.B2i32(uint32(aa) < 4) == 0 {
		goto cB
	}
	gI = Z
	dV = aa
cC:
	if dV == 0 {
		goto aa
	}
	aF = gI
	aG = dV
l:
	cs = aF
	gJ = aG
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if aE&255 == jn {
		goto cE
	}
	gK = 1
	gL = gJ - gK
	if gL != 0 {
		cs = cs + gK
		gJ = gL
		goto cD
	}
aa:
	aH = 0
cF:
	if aH == 0 {
		goto s
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aH+gy))))
	if jo == jg {
		goto cG
	}
cH:
	t = aH + 1
	goto cz
cA:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if jh == aE&255 {
		goto cI
	}
	gz = 1
	cl = G - gz
	dP = 0
	cm = t + gz
	if base.B2i32(cm&3 == dP)|base.B2i32(cl == dP) != 0 {
		Z = cm
		aa = cl
		a3 = base.B2i32(cl != dP)
		goto w
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ji == aE&255 {
		aF = cm
		aG = cl
		goto l
	}
	gA = 2
	cn = G - gA
	dQ = 0
	co = t + gA
	if base.B2i32(co&3 == dQ)|base.B2i32(cn == dQ) != 0 {
		Z = co
		aa = cn
		a3 = base.B2i32(cn != dQ)
		goto w
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if jj == aE&255 {
		aF = co
		aG = cn
		goto l
	}
	dR = 3
	cp = G - dR
	dS = 0
	cq = t + dR
	if base.B2i32(cq&dR == dS)|base.B2i32(cp == dS) != 0 {
		Z = cq
		aa = cp
		a3 = base.B2i32(cp != dS)
		goto w
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jk == aE&255 {
		aF = cq
		aG = cp
		goto l
	}
	gB = 4
	gC = G - gB
	Z = t + gB
	aa = gC
	a3 = base.B2i32(gC != 0)
	goto w
cI:
	aF = t
	aG = G
	goto l
cB:
	cr = Z
	dT = aa
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cr)))
	gE = jm ^ gD*16843009
	gF = -2139062144
	if (16843008-gE|gE)&gF != gF {
		aF = cr
		aG = dT
		goto l
	}
	gG = 4
	gH = cr + gG
	dU = dT - gG
	if 3 < uint32(dU) {
		cr = gH
		dT = dU
		goto cJ
	}
	gI = gH
	dV = dU
	goto cC
cE:
	aH = cs
	goto cF
cG:
	dW = 0
	if gv == dW {
		d0 = dW
		goto ab
	}
	dX = g + 17
	dY = aH + 1
	gM = gv
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if gN == gO {
		goto cL
	}
	d0 = gN - gO
ab:
	if d0 == 0 {
		a6 = aH
		goto r
	}
	goto cH
cL:
	dZ = 1
	gP = gM - dZ
	if gP != 0 {
		dX = dX + dZ
		dY = dY + dZ
		gM = gP
		goto cK
	}
	d0 = dW
	goto ab
cM:
	a6 = gS
	goto r
ac:
	m.G0 = a4 + 1024
	goto cM
F:
	gS = 0
	goto ac
bU:
	cu = l
	d1 = x
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto cO
	}
	gR = D - l
	ab = f
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gR) < uint32(ab) {
		goto F
	}
	a5 = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == a5 {
		gS = ab
		goto ac
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(x+a5))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ab+a5))))
	if jr == js {
		a5 = a5 + 1
		goto cQ
	}
	if ab == gR {
		goto F
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ab+l))))
	ju = *(*int32)(unsafe.Add(a, uint32(a4+jt<<2)))
	ab = ab + ju
	goto cP
cO:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*int32)(unsafe.Add(a, uint32(a4+jq<<2))) = cu
	gQ = 1
	cu = cu - gQ
	d1 = d1 + gQ
	goto cN
cn:
	m.StepsLeft = b - 1
	a7 = Fn5033(m, aI, 1, 24)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = 94489280513
	gV = a7 + 16
	if aI != 0 {
		goto cR
	}
cS:
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(gV+aI))) = uint8(jz)
	cw = a7
	goto Y
cR:
	base.MemoryCopy(m, gV, cv, aI)
	goto cS
co:
	jA = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = jA
	goto Y
cp:
	gW = 6
	goto cq
ap:
	gX = cA
	gY = 6
	goto aq
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, e, c, bS, B, aB, bT, bU, aC, o, aD, p, aE, q, bV, bW int32
	var C, aF, D, f, r, bX, bY, bZ, k, d, aG, aH, aI, aJ, b0, s int32
	var aK, E, aL, b1, b2, b3, b4, b5, aM, aN, b6, b7, aO, aP, b8, g int32
	var aQ, b9, ca, cb, aR, cc, aS, aT, cd, ce, cf, cg, i, ch, ci, cj int32
	var ck, cl, cm, cn, aU, co, h, cp, cq, F, l, cr, G, H, aV, aW int32
	var cs, aX, ct, cu, cv, cw, cx, cy, cz, aY, cA, cB, cC, cD, t, cE int32
	var cF, I, aZ, J, cG, cH, a0, cI, cJ, cK, cL, cM, a1, K, L, a2 int32
	var cN, a3, cO, cP, a4, N, a5, O, P, cQ, cR, cS, a6, cT, a7, a8 int32
	var cU, u, Q, a9, R, cV, S, cW, cX, ba, cY, bb, bc, bd, cZ, c0 int32
	var T, be, U, c1, V, c2, c3, bf, c4, bg, bh, bi, c5, bj, v, W int32
	var bk, bl, c6, X, c7, c8, w, bm, Y, bn, bo, c9, Z, x, aa, bp int32
	var ab, da, ac, db, dc, bq, dd, br, bs, bt, de, ad, bu, ae, df, af int32
	var dg, dh, bv, di, bw, bx, by, bz, dj, dk, dl, ag, dm, ah, dn, ai int32
	var do, dp, dq, aj, bA, dr, ds, j, dt, ak, bB, al, y, bC, bD, du int32
	var am, dv, dw, bE, z, an, bF, bG, dx, ao, A, ap, bH, aq, dy, ar int32
	var dz, dA, bI, dB, bJ, bK, bL, dC, n, dD, dE, dF, bM, dG, as, dH int32
	var at, dI, au, dJ, dK, dL, bN, av, dM, dN, aw, dO, ax, dP, ay, dQ int32
	var dR, dS, bO, az, dT, dU, bP, bQ, dV, dW, dX, bR, dY, dZ int32
	var d0 float64
	_, _, _, _, _, _, _, _, _, _ = b6, cR, cW, c2, db, dg, do, dz, dJ, dQ
	aA = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bS&32 != 0 {
		goto d
	}
	B = 0
	if l6 == B {
		goto h
	}
	o = l6
i:
	aD = 16
	p = l4 + aD
	aE = e + -2
	q = e + -1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = base.B2i32(l7 == 2)
	aF = aA
	D = bV
	f = bW
	r = aA
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bX&4 != 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = bZ
	d = bY
	aG = r
	aH = f + 24
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aI != 12 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if b0 == 0 {
		goto b
	}
	s = aJ
	aK = 0
n:
	if d != 0 {
		goto o
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aO == 10 {
		goto p
	}
	g = s
	aQ = aO
q:
	switch aQ&255 - 1 {
	case 0, 8:
		goto b
	default:
	case 6:
		goto f
	case 7:
		goto r
	}
s:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 0 {
		goto t
	}
u:
	if l4 != 0 {
		goto v
	}
w:
	if a4 != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
z:
	if k < 0 {
		goto A
	}
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(c8)
	w = k
	bm = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bm - 1
	bn = 10
	bo = base.I32_div_u_s(w, bn)
	c9 = w - bo*bn | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(c9)
	if 9 < uint32(w) {
		w = bo
		bm = Y
		goto B
	}
	Z = Y
C:
	x = q - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != 0 {
		goto D
	}
	ac = x
E:
	m.StepsLeft = b - 1
	db = Fn5063(m, l1, ac, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = ac
	bs = bq
	bt = dd
F:
	if x != 0 {
		goto G
	}
H:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = br
I:
	if l4 != 0 {
		goto J
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto L
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = dm + 1
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < uint32(dn) {
		aj = ah
		bA = ag
		goto M
	}
	ai = ah
N:
	m.StepsLeft = b - 1
	do = Fn5063(m, l1, ai, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = ai
	bA = dq
M:
	dr = 61
	*(*uint8)(unsafe.Add(a, uint32(aj+bA+15))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = aj
	j = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch dt - 3 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as == 0 {
		goto V
	}
	dH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = dH + 1
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(at) < uint32(dI) {
		bN = as
		av = at
		goto W
	}
	au = at
X:
	m.StepsLeft = b - 1
	dJ = Fn5063(m, l1, au, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = dL
	av = au
W:
	dM = 48
	*(*uint8)(unsafe.Add(a, uint32(bN+av+15))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = av
b:
	aF = d
	D = D - 1
	f = aH
	r = aG
	goto j
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
h:
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bU != 0 {
		goto Y
	}
	aC = bT
Z:
	o = aC
	goto i
Y:
	aC = aB
	goto Z
k:
	k = r
	d = aF
	aG = r + 1
	aH = f + 16
	goto l
m:
	if aI == 0 {
		goto b
	}
	s = f
	aK = 1
	goto n
aa:
	m.StepsLeft = b - 1
	b6 = Fn4819(m, d, e+-32, e+-36, e+-40)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
o:
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	if l5 != 0 {
		goto ab
	}
	aM = aL
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto e
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	b2 = Fn4445(m, b1, d, aK)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b4 == 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = b5
	goto ac
a:
	m.StepsLeft = b
	return
f:
	if d != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	h = Fn4496(m, e+-32, 0, 8790467, e+-48)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if base.B2i32(l2 != B)&base.B2i32(l4 != B) != 0 {
		goto ae
	}
	if l4 != 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l2 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cC = Fn4549(m, aY, h, 8890279, 3)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	t = cC
c:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4982(m, cE)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	I = t
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aZ&64 == 0 {
		goto ai
	}
aj:
	J = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cG - 7 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		K = J
		L = J
	}
g:
	a2 = 0
	m.StepsLeft = b - 1
	Fn2904(m, K, l1, a2, a2, I, L, o, l7)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4982(m, I)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+19)))
	if cb&16 != 0 {
		goto s
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn23443(m, aR, 8192, 8984020, aR)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
p:
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	g = aP + 8
	aQ = b8
	goto q
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l7 == 2 {
		goto ao
	}
	m.StepsLeft = b - 1
	cf = Fn865(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = cf
ap:
	if l4 != 0 {
		goto aq
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cm = Fn4549(m, i+16, cl, 8890279, 3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aU = cm
ar:
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	I = aU
	goto ah
ao:
	m.StepsLeft = b - 1
	cd = Fn872(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = cd
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cj = Fn4550(m, p, ch, i+16, ci, 8890276, 6)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = cj
	goto ar
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	F = cq + (h + (l3 + 6))
	m.StepsLeft = b - 1
	l = Fn5030(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	G = l + 16
	H = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if H != 0 {
		goto as
	}
at:
	aV = G + H
	if l3 != 0 {
		goto au
	}
av:
	aW = l3 + aV
	if h != 0 {
		goto aw
	}
ax:
	aX = h + aW
	ct = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cu
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(G+F))) = uint8(cv)
	t = l
	goto c
as:
	base.MemoryCopy(m, G, p, H)
	goto at
au:
	base.MemoryCopy(m, aV, l2, l3)
	goto av
aw:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, aW, cs, h)
	goto ax
af:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	cy = Fn4550(m, p, cw, cx, h, 8890276, 6)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	t = cy
	goto c
ag:
	m.StepsLeft = b - 1
	cA = Fn4550(m, l2, l3, aY, h, 8890279, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ | 32
	goto aj
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cM == 8 {
		goto ay
	}
	a1 = 0
az:
	K = cK
	L = a1
	goto g
ak:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	K = cH
	L = J
	goto g
ay:
	a1 = g
	goto az
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3 & -97
	goto an
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = a5 + O
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cQ) <= uint32(P) {
		goto aA
	}
	a7 = a5
	a8 = N
aB:
	if O != 0 {
		goto aC
	}
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = P
	goto u
aA:
	m.StepsLeft = b - 1
	cR = Fn5063(m, l1, P, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = cT
	a8 = a6
	goto aB
aC:
	base.MemoryCopy(m, a7+a8+16, o+aD, O)
	goto aD
v:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q != 0 {
		goto aE
	}
	S = u
aF:
	m.StepsLeft = b - 1
	cW = Fn5063(m, l1, S, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = cY
	bc = S
	bd = ba
aG:
	if u != 0 {
		goto aH
	}
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bc
	goto w
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = a9 + u
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(R) < uint32(cV) {
		bb = a9
		bc = R
		bd = Q
		goto aG
	}
	S = R
	goto aF
aH:
	base.MemoryCopy(m, bb+bd+16, p, u)
	goto aI
x:
	m.StepsLeft = b - 1
	Fn873(m, l1, a4, cP, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto I
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T != 0 {
		goto aJ
	}
	V = l3
aK:
	m.StepsLeft = b - 1
	c2 = Fn5063(m, l1, V, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = V
	bh = bf
	bi = c4
aL:
	if l3 != 0 {
		goto aM
	}
aN:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bg
	goto z
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = be + l3
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(U) < uint32(c1) {
		bg = U
		bh = T
		bi = be
		goto aL
	}
	V = U
	goto aK
aM:
	base.MemoryCopy(m, bh+bi+16, l2, l3)
	goto aN
A:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bj)
	v = bj - k
	W = aE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 10
	bl = base.I32_div_u_s(v, bk)
	c6 = v - bl*bk | 48
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c6)
	X = W - 1
	if 9 < uint32(v) {
		v = bl
		W = X
		goto aO
	}
	c7 = 45
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c7)
	Z = X
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bp + x
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(da) {
		br = ab
		bs = aa
		bt = bp
		goto F
	}
	ac = ab
	goto E
G:
	base.MemoryCopy(m, bs+bt+16, Z, x)
	goto H
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		goto aP
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bu + 3
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) < uint32(df) {
		bw = ad
		bx = ae
		by = bu
		goto aQ
	}
	af = ae
aR:
	m.StepsLeft = b - 1
	dg = Fn5063(m, l1, af, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = af
	by = di
aQ:
	bz = bw + by
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+18)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(bz)+16)) = uint16(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bx
	goto K
aP:
	af = 3
	goto aR
L:
	ai = 1
	goto N
S:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	m.StepsLeft = b - 1
	Fn873(m, l1, bR+16, dY, C)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dW = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	m.StepsLeft = b - 1
	Fn4525(m, 8644968, c)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
U:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(bQ)+308))
	if dV != 0 {
		j = bP + 48
		goto O
	}
	goto aS
P:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto aT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = dO + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ax) < uint32(dP) {
		bO = aw
		az = ax
		goto aU
	}
	ay = ax
aV:
	m.StepsLeft = b - 1
	dQ = Fn5063(m, l1, ay, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = dS
	az = ay
aU:
	dT = 49
	*(*uint8)(unsafe.Add(a, uint32(bO+az+15))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = az
	goto b
R:
	d0 = *(*float64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	n = Fn4718(m, d0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn873(m, l1, n+16, dE, C)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bM&64 != 0 {
		goto b
	}
	if bM&128 != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn4982(m, n)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak < 0 {
		goto aX
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(dw)
	bE = q
	z = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bE - 1
	bF = 10
	bG = base.I32_div_u_s(z, bF)
	dx = z - bG*bF | 48
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dx)
	if 9 < uint32(z) {
		bE = an
		z = bG
		goto aY
	}
	ao = an
aZ:
	A = q - ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto a0
	}
	ar = A
a1:
	m.StepsLeft = b - 1
	dz = Fn5063(m, l1, ar, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = ar
	bK = bI
	bL = dB
a2:
	if A != 0 {
		goto a3
	}
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = bJ
	goto b
aX:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bB)
	al = aE
	y = bB - ak
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 10
	bD = base.I32_div_u_s(y, bC)
	du = y - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(du)
	am = al - 1
	if 9 < uint32(y) {
		al = am
		y = bD
		goto a5
	}
	dv = 45
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dv)
	ao = am
	goto aZ
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bH + A
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aq) < uint32(dy) {
		bJ = aq
		bK = ap
		bL = bH
		goto a2
	}
	ar = aq
	goto a1
a3:
	base.MemoryCopy(m, bK+bL+16, ao, A)
	goto a4
aW:
	m.StepsLeft = b - 1
	Fn23726(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	au = 1
	goto X
aT:
	ay = 1
	goto aV
}
func Fn4837(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bp, d, c, h, bq, br, ah, bs, ai, bt, aj, bu, bv, ak, bw int32
	var bx, by, al, bz, am, bA, an, bB, ao, ap, aq, ar, bC, bD, bE, bF int32
	var bG, bH, as, bI, at, bJ, I, bK, au, bL, av, aw, bM, ax, bN, bO int32
	var ay, az, bP, aA, bQ, bR, bS, bT, bU, aB, bV, bW, bX, bY, J, bZ int32
	var b0, b1, aC, b2, K, b3, b4, b5, b6, b7, b8, b9, aD, ca, aE, cb int32
	var cc, cd, ce, aF, cf, cg, aG, aH, ch, aI, aJ, ci, cj, ck, cl, aK int32
	var L, cm, N, cn, co, cp, cq, cr, o, cs, i, ct, cu, cv, p, x int32
	var cw, cx, cy, aL, cz, aM, cA, aN, aO, y, cB, cC, k, O, cD, aP int32
	var cE, j, f, P, Q, cF, aQ, z, aR, q, cG, R, S, aS, aT, l int32
	var A, cH, cI, aU, n, B, cJ, cK, cL, aV, cM, aW, cN, aX, aY, C int32
	var cO, cP, T, aZ, cQ, cR, U, V, cS, a0, W, a1, D, E, cT, a2 int32
	var cU, cV, a3, X, a4, Y, a5, r, Z, cW, a6, cX, cY, a7, aa, cZ int32
	var c0, ab, c1, c2, c3, F, a8, c4, c5, c6, c7, c8, c9, da, a9, db int32
	var dc, s, dd, de, df, dg, dh, di, ba, dj, bb, dk, dl, ac, dm, dn int32
	var bc, do, t, dp, dq, dr, ds, dt, du, bd, dv, dw, dx, dy, ad, ae int32
	var dz, dA, dB, dC, dD, be, af, dE, dF, dG, dH, dI, dJ, dK, bf, dL int32
	var g, bg, e, u, dM, dN, bh, dO, dP, v, dQ, dR, dS, dT, G, dU int32
	var bi, ag, dV, bj, dW, dX, dY, dZ, bk, H, bl, d0, d1, d2, d3, d4 int32
	var bm, bn, d5, d6, bo float64
	_, _, _ = bD, bF, cQ
	w = 0
	bp = m.G0
	d = bp - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == w {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch h - 512 {
	case 0:
		goto y
	case 1, 2:
		goto z
	case 3, 6, 7, 8, 14, 16, 17:
		goto b
	case 4:
		goto l
	case 5:
		goto A
	case 9:
		goto B
	case 10, 11:
		goto C
	case 12, 13:
		goto D
	case 15:
		goto E
	case 18:
		goto F
	default:
	}
	switch h - 257 {
	case 0:
		goto G
	case 1:
		goto b
	case 2, 3:
		goto H
	case 4:
		goto I
	default:
	}
	switch h - 128 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	switch h - 770 {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
	if h == 0 {
		goto M
	}
	if h == 269 {
		goto N
	}
	if h == 275 {
		goto O
	}
	if h == 549 {
		goto P
	}
	if h != 1028 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4837(m, c+20)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
Q:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8752239, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8650123, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn621(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d1 = Fn597(m, d+16)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1
	goto b
I:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if dJ == 1 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dL != 64 {
		goto b
	}
	g = d + 16
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = bf + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u != 5 {
		goto m
	}
	bm = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(bm, bm) != 0 {
		goto m
	}
	bl = 0
S:
	if bl == 0 {
		goto b
	}
	goto c
z:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
P:
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
l:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if dD != 516 {
		goto T
	}
	be = 12
U:
	af = *(*int32)(unsafe.Add(a, uint32(be+c)))
	if af == 0 {
		goto b
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if dE != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4837(m, af+16)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
J:
	ad = 0
	ae = c + 12
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dz) <= uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4837(m, ae)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ad = ad + 1
	ae = ae + 4
	goto V
O:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	dx = Fn4848(m, d+16, dw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto c
	}
	goto b
A:
	bb = c + 8
	m.StepsLeft = b - 1
	Fn4837(m, bb)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if dm != 64 {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if dn != 6 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if do != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4846(m, bc)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	dr = Fn4847(m, d+16, t, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dt&64 != 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = du - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4982(m, t)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
n:
	if dr != 0 {
		goto c
	}
	goto b
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+2)))
	m.StepsLeft = b - 1
	s = Fn4844(m, db, dc, d+12)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	df = Fn4845(m, d+16, s, de)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh&64 != 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = di - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
o:
	if df != 0 {
		goto c
	}
	goto b
M:
	m.StepsLeft = b - 1
	c9 = Fn4843(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto c
	}
	goto b
K:
	m.StepsLeft = b - 1
	c7 = Fn4842(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto c
	}
	goto b
y:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cl == 0 {
		goto R
	}
	aK = c + 12
	L = c + 8
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cm&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cn != 512 {
		goto p
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	cp = co | 1
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(cp)
p:
	m.StepsLeft = b - 1
	Fn4837(m, L)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4837(m, aK)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if cs != 64 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ct != 64 {
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	switch cu - 6 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto b
	}
L:
	aD = c + 8
	m.StepsLeft = b - 1
	Fn4837(m, aD)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if cb != 64 {
		goto Y
	}
	aF = 8
	m.StepsLeft = b - 1
	cf = Fn4737(m, aE+aF)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto Z
	}
	aG = aF
aa:
	aH = aD + aG
	ch = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ch != 0 {
		goto ab
	}
	aI = -4
ac:
	aJ = aH + aI
	ci = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	m.StepsLeft = b - 1
	Fn621(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
	m.StepsLeft = b - 1
	Fn4837(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
F:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bZ == 512 {
		goto ad
	}
ae:
	aC = c + 8
	m.StepsLeft = b - 1
	Fn4837(m, aC)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if b3 != 64 {
		goto af
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if b5 == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn621(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bV != 64 {
		goto b
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	bX = Fn4841(m, d+16, bW, aB+8)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto c
	}
	goto b
N:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bQ != 64 {
		goto b
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	bS = Fn4840(m, d+16, bR, aA+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto c
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = c + 12
	m.StepsLeft = b - 1
	Fn4837(m, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bJ != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4737(m, at+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bL = base.B2i32(au == 525)
	if I^bL == 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(as)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bM != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn4737(m, aw+8)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bO == 525 {
		goto ai
	}
	if I&ax != 0 {
		goto aj
	}
	az = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	goto c
C:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = c + 12
	m.StepsLeft = b - 1
	Fn4837(m, al)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bA != 64 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bB != 64 {
		goto b
	}
	ao = d + 16
	ap = 8
	aq = an + ap
	ar = am + ap
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bC == 522 {
		goto al
	}
	m.StepsLeft = b - 1
	bF = Fn4767(m, ao, aq, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
am:
	goto c
B:
	m.StepsLeft = b - 1
	Fn4837(m, c+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = c + 12
	m.StepsLeft = b - 1
	Fn4837(m, ah)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bt != 64 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bu != 64 {
		goto b
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ak = 8
	m.StepsLeft = b - 1
	bw = Fn4839(m, d+16, bv, ai+ak, aj+ak)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
al:
	m.StepsLeft = b - 1
	bD = Fn4766(m, ao, aq, ar)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto am
ah:
	if au == 525 {
		goto an
	}
	av = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	goto c
an:
	av = 3
	goto ao
ai:
	if (I|ax)&1 != 0 {
		goto ap
	}
	ay = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	goto c
ap:
	ay = 3
	goto aq
aj:
	az = 3
	goto ak
ad:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	b1 = b0 | 1
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(b1)
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn621(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cc != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn4837(m, c+16)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
ar:
	m.StepsLeft = b - 1
	Fn4837(m, c+12)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto as
Z:
	aG = 4
	goto aa
ab:
	aI = 0
	goto ac
W:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cY - 4 {
	case 0:
		goto at
	default:
		goto b
	case 2:
		goto au
	}
X:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cv - 4 {
	case 0:
		goto av
	default:
		goto b
	case 2:
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < P {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P <= 47 {
		goto aw
	}
ax:
	aQ = 16
	z = f + aQ
	aR = d + aQ
	q = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = base.B2i32(cG == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(z+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		n = q
		goto d
	}
	aS = Q - R
	aT = 10
	if base.B2i32(aT < aS)|base.B2i32(aS == aT)&base.B2i32(51 <= S) != 0 {
		n = q
		goto d
	}
	l = S - 48
	A = R + 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = l
	if Q == A {
		goto az
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aU = (cI - 48) & 255
	if 9 < uint32(aU) {
		n = q
		goto d
	}
	l = l*10 + aU
	A = A + 1
	goto ay
av:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cw&4 != 0 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = aM + (cA|x)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == -1 {
		goto g
	}
	y = aO + aM
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if x == cB {
		goto aC
	}
aD:
	aN = y + 12
	goto aB
aE:
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	if aP&65280 == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cE + 1
	goto c
h:
	goto aE
g:
	k = 0
	goto h
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(cx) <= uint32(x) {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = cy + x<<4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if cz != 0 {
		k = aL
		goto h
	}
	goto g
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cC == 0 {
		k = y
		goto h
	}
	goto aD
q:
	if r == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	if a6&65280 == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX + 1
	goto c
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ == 0 {
		goto aF
	}
	U = aZ
aG:
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(V+(cS|U)<<2)))
	if a0 == -1 {
		goto r
	}
	W = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if a1 == f {
		Y = W
		goto s
	}
	D = W
	E = a1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(cT != U) != 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a2 != cU {
		goto t
	}
	m.StepsLeft = b - 1
	cV = Fn23700(m, E+16, f+16, a2)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		Y = D
		goto s
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a3 == -1 {
		goto r
	}
	X = a3 + V
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a4 != f {
		D = X
		E = a4
		goto aH
	}
	Y = X
s:
	a5 = Y
aI:
	r = a5
	goto q
aw:
	if P != 45 {
		goto e
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((cF-58)&255) < 246 {
		goto e
	}
	goto ax
aJ:
	if n == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cJ&4 != 0 {
		goto aK
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = aW + (cN|B)<<2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == -1 {
		goto i
	}
	C = aY + aW
	cO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == cO {
		goto aM
	}
aN:
	aX = C + 12
	goto aL
d:
	goto aJ
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cH == 45 {
		goto aO
	}
	if l < 0 {
		n = q
		goto d
	}
aP:
	n = 1
	goto d
aO:
	if l-1 < 0 {
		n = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0 - l
	goto aP
aQ:
	r = T
	goto q
j:
	goto aQ
i:
	T = 0
	goto j
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(cK) <= uint32(B) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = cL + B<<4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if cM != 0 {
		T = aV
		goto j
	}
	goto i
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cP == 0 {
		T = C
		goto j
	}
	goto aN
aF:
	m.StepsLeft = b - 1
	cQ = Fn4536(m, f)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = cR
	goto aG
r:
	a5 = 0
	goto aI
u:
	if F < 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if uint32(c4) <= uint32(F) {
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+a8)+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c6
	goto c
au:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
	if 57 < cZ {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = 0
	m.StepsLeft = b - 1
	c1 = Fn4704(m, aa+16, c0, d+12, ab, 1, ab, ab)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 4 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = c3
	goto u
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	F = a7
	goto u
T:
	be = 16
	goto U
m:
	switch bg - 4 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	default:
	}
	if bg != 18 {
		H = w
		goto k
	}
	m.StepsLeft = b - 1
	dM = Fn4737(m, e)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto aV
	}
	bh = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
f:
	H = 1
k:
	bl = H
	goto S
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	goto f
w:
	m.StepsLeft = b - 1
	dY = Fn4711(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bk = dY
	goto v
aU:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if bj&65280 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn4721(m, g)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto f
aT:
	switch u - 5 {
	case 0, 2:
		H = w
		goto k
	case 1:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	dS = Fn4723(m, e)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	G = dS
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dU&64 != 0 {
		goto a0
	}
	bi = 262
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bi
	goto f
aS:
	if u == 5 {
		goto a2
	}
	m.StepsLeft = b - 1
	d6 = Fn4722(m, e)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bo = d6
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(g))) = bo
	goto f
aR:
	if u == 5 {
		goto a4
	}
	if u != 4 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = dO
	goto v
aV:
	bh = 3
	goto aW
a4:
	bn = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_gt(bn, float64(2.147483647e+09))|base.F64_lt(bn, float64(-2.147483648e+09)) != 0 {
		H = w
		goto k
	}
	goto w
a2:
	d5 = *(*float64)(unsafe.Add(a, uint32(e)))
	bo = d5
	goto a3
aZ:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dQ&64 != 0 {
		G = v
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
	G = v
	goto x
a0:
	bi = 6
	goto a1
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW + 1
	goto aY
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, a5, a6, cY, ax, cZ, l, c0, a7, c1, c2, a8, a9, c3, ba int32
	var e, bb, ay, bc, bd, be, c4, q, bf, H, bg, c5, bh, I, c6, az int32
	var c7, c8, bi, c9, bj, aA, bk, bl, bm, J, aB, da, bn, K, ae, r int32
	var db, L, dc, dd, bo, bp, bq, aC, s, de, br, bs, bt, bu, aD, df int32
	var N, dg, bv, n, bw, aE, dh, di, af, aF, x, o, ag, z, dj, bx int32
	var ah, by, O, bz, dk, dl, bA, aG, A, P, ai, bB, dm, dn, Q, R int32
	var aj, bC, t, do, bD, dp, S, aH, aI, bE, dq, bF, bG, dr, d, ds int32
	var ak, dt, du, dv, aJ, aK, bH, bI, dw, bJ, bK, dx, dy, bL, dz, bM int32
	var dA, c, dB, bN, dC, dD, dE, dF, dG, bO, dH, bP, dI, bQ, dJ, bR int32
	var dK, bS, dL, bT, dM, bU, dN, bV, dO, dP, bW, dQ, bX, dR, bY, dS int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, b3, dX, b4, dY, b5, dZ, b6, d0 int32
	var b7, d1, b8, d2, b9, ca, d3, cb, d4, cc, d5, cd, d6, ce, d7, cf int32
	var d8, cg, d9, ch, ea, ci, cj, eb, ec, ck, ed, ee, cl, ef, cm, eg int32
	var cn, eh, co, ei, ej, cp, ek, cq, el, cr, em, en, al, eo, ep, cs int32
	var eq, er, aL, ct, es, cu, et, aM, eu, cv, aN, ev, T, aO, cw, B int32
	var cx, aP, am, ew, ex, ey, cy, ez, aQ, aR, eA, u, eB, cz, cA, aS int32
	var eC, eD, eE, eF, cB, eG, cC, an, aT, ao, cD, eH, eI, cE, cF, cG int32
	var ap, eJ, aU, v, aV, eK, eL, aq, aW, y, p, ar, C, eM, cH, as int32
	var cI, U, cJ, eN, eO, cK, aX, D, V, at, cL, eP, eQ, W, X, au int32
	var cM, w, eR, cN, eS, cO, eT, cP, eU, eV, cQ, eW, cR, eX, cS, eY int32
	var cT, E, F, G, aY, g, h, i, j, k, eZ, aZ, a0, a1, a2, e0 int32
	var cU, cV, cW, e1, a3, a4, av, cX, Y, Z, aa, e2, e3, e4, e5 int32
	var ab, ac, ad int64
	_ = dv
	f = 0
	aw = 1
	if l2 == f {
		av = aw
		goto k
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if l0 == a5 {
		av = aw
		goto k
	}
	if l1 == 0 {
		goto T
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ax == 0 {
		e = f
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	l = m.T0[cZ].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if l == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l))) = ab
	m.StepsLeft = b - 1
	a7 = Fn5199(m, l, l0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a7 != 0 {
		goto V
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c2 == 0 {
		e = l
		goto s
	}
	a8 = 0
	m.StepsLeft = b - 1
	a9 = Fn5074(m, l0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if a9 != 0 {
		goto W
	}
	ba = -1
X:
	g = 0
	h = a8
	i = ba
	j = l
	k = a9
b:
	m.StepsLeft = b - 1
	Fn5200(m, j)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aZ = g
	a0 = h
	a1 = i
	a2 = k
Y:
	if aZ != 0 {
		goto Z
	}
t:
	if a0 == 0 {
		a3 = a1
		a4 = a2
		goto u
	}
	cU = a0
	cV = a1
	cW = a2
aa:
	m.StepsLeft = b - 1
	Fn5200(m, cU)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	a3 = cV
	a4 = cW
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	av = a3
k:
	m.StepsLeft = b
	return av
d:
	e2 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return aa
v:
	cX = 0
	Y = cX
	Z = cX
	aa = -1
	goto d
T:
	m.StepsLeft = b - 1
	a6 = Fn5074(m, l0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if a6 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b
	return -1
s:
	bb = 8961404
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ay = Fn23713(m, bb)
	a = m.M
	b = m.StepsLeft
	if ay <= 0 {
		goto ac
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc == 0 {
		goto l
	}
	bd = 0
	if bd < ay {
		goto ad
	}
	be = bd
ae:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	q = l1
	bf = bc
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf&255 != c4 {
		goto w
	}
	if q == bb {
		goto ag
	}
	H = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q+H))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[12]))))
	if bg != c5 {
		goto w
	}
	if H == be-1 {
		goto ai
	}
	if bg != 0 {
		H = H + 1
		goto ah
	}
	I = q
f:
	if I == 0 {
		goto aj
	}
	bG = -1
	dr = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	d = m.T0[dr].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if d == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	m.StepsLeft = b - 1
	ak = Fn5199(m, d, l1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ak != 0 {
		goto al
	}
	if ax == 0 {
		goto am
	}
	dA = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	c = m.T0[dA].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if c == 0 {
		E = d
		F = bG
		G = f
		goto e
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bN
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if dC == bN {
		goto an
	}
	m.StepsLeft = b - 1
	b8 = Fn5213(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if b8 != 0 {
		goto ao
	}
	b9 = -1
ap:
	g = d
	h = c
	i = b9
	j = e
	k = b8
	goto b
U:
	a3 = -1
	a4 = f
	goto u
V:
	cU = l
	cV = a7
	cW = f
	goto aa
W:
	ba = a8
	goto X
l:
	I = 0
	goto f
ac:
	I = l1
	goto f
ad:
	be = ay
	goto ae
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bh != 0 {
		q = q + 1
		bf = bh
		goto af
	}
	goto l
ag:
	I = q
	goto f
ai:
	I = q
	goto f
aj:
	m.StepsLeft = b - 1
	Fn5200(m, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c7 == az {
		goto aq
	}
	if l0 == 0 {
		goto x
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bj == 0 {
		goto x
	}
	aA = l0
	bk = bj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 35 == bk {
		goto as
	}
	bl = aA + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if bm != 0 {
		aA = bl
		bk = bm
		goto ar
	}
x:
	J = 0
at:
	if J != 0 {
		goto au
	}
	bn = l0
	K = az
av:
	ae = -1
	m.StepsLeft = b - 1
	r = Fn5208(m, bn, ae)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if r == 0 {
		Y = 0
		Z = K
		aa = ae
		goto d
	}
	L = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dc == L {
		S = L
		goto y
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dd == 47 {
		S = L
		goto y
	}
	if l1 == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	bo = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	bp = 0
	if bp < bo {
		goto ax
	}
	bq = bp
ay:
	aC = bq
az:
	if aC <= 0 {
		n = L
		goto m
	}
	s = aC
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1-1))))
	if de != 47 {
		goto aB
	}
	if r == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	bs = Fn23713(m, r)
	a = m.M
	b = m.StepsLeft
	bt = 0
	if bt < bs {
		goto aD
	}
	bu = bt
aE:
	aD = bu
aF:
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	N = m.T0[df].(func(*base.Module, int32) int32)(m, aD+s+1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if N == 0 {
		goto aG
	}
	if s != 0 {
		goto aH
	}
aI:
	bv = aD + 1
	if bv == 0 {
		n = N
		goto m
	}
	base.MemoryCopy(m, s+N, r, bv)
	n = N
m:
	bw = 0
	if n == bw {
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aE != 0 {
		goto aJ
	}
z:
	S = n
y:
	if S != 0 {
		goto aK
	}
	aH = 0
aL:
	if S != 0 {
		goto aM
	}
	aI = r
aN:
	if J != 0 {
		goto aO
	}
	bF = aI
aP:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF
	Y = aH
	Z = K
	aa = 0
	goto d
aq:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c8 == 0 {
		av = aw
		goto k
	}
	m.StepsLeft = b - 1
	bi = Fn5074(m, l1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bi == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi
	m.StepsLeft = b
	return 0
as:
	J = aA
	goto at
au:
	m.StepsLeft = b - 1
	aB = Fn5073(m, l0, J-l0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aB == 0 {
		goto v
	}
	bn = aB
	K = aB
	goto av
aw:
	aC = 0
	goto az
ax:
	bq = bo
	goto ay
aB:
	br = 1
	if br < s {
		s = s - br
		goto aA
	}
	n = L
	goto m
aC:
	aD = 0
	goto aF
aD:
	bu = bs
	goto aE
aG:
	Y = r
	Z = K
	aa = ae
	goto d
aH:
	base.MemoryCopy(m, N, l1, s)
	goto aI
aJ:
	if aE == 47 {
		goto aQ
	}
	af = n
	aF = aE
aR:
	if aF == 0 {
		t = af
		goto g
	}
	x = af
	o = af
	ag = aF
	z = bw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ag - 46 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
B:
	aG = z + 1
aU:
	A = x
	P = o + 1
	ai = ag
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aW
	}
	Q = A
	R = P - 1
	aj = aG
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC != 0 {
		x = Q
		o = R
		ag = bC
		z = aj
		goto A
	}
	t = Q
g:
	if 0|base.B2i32(uint32(n) < uint32(t)) != 0 {
		goto aX
	}
	do = 46
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(do)
	bD = t + 1
aY:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dp)
	goto z
aQ:
	dh = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dh)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	af = n + 1
	aF = di
	goto aR
aS:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch bx - 46 {
	case 0:
		goto aZ
	case 1:
		bA = 2
		goto C
	default:
	}
	if bx == 0 {
		t = x
		goto g
	}
	goto B
aT:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	o = o + 1
	ag = dj
	goto A
C:
	Q = x
	R = o + bA
	aj = z
	goto n
aZ:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ah != 0 {
		goto a0
	}
	by = 0
a1:
	if by != 0 {
		goto B
	}
	if 0 < z {
		goto a2
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dl != 47 {
		aG = z
		goto aU
	}
	if ah == 0 {
		t = x
		goto g
	}
	bA = 3
	goto C
a0:
	by = base.B2i32(ah != 47)
	goto a1
a2:
	O = x - 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = O + 1
	if uint32(n) < uint32(bz) {
		goto a4
	}
a5:
	if ah == 0 {
		goto a6
	}
	Q = bz
	R = o + 3
	aj = z - 1
	goto n
a4:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dk != 47 {
		O = O - 1
		goto a3
	}
	goto a5
a6:
	t = O + 1
	goto g
a7:
	dn = 47
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(dn)
	Q = A + 1
	R = P
	aj = aG
	goto n
aW:
	if ai == 47 {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ai)
	bB = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	A = A + bB
	P = P + bB
	ai = dm
	goto aV
aX:
	bD = t
	goto aY
aK:
	aH = r
	goto aL
aM:
	aI = S
	goto aN
aO:
	m.StepsLeft = b - 1
	bE = Fn5088(m, aI, J)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bE == 0 {
		Y = aH
		Z = K
		aa = ae
		goto d
	}
	bF = bE
	goto aP
e:
	aY = 0
	if e == aY {
		aZ = E
		a0 = aY
		a1 = F
		a2 = G
		goto Y
	}
	g = E
	h = aY
	i = F
	j = e
	k = G
	goto b
ak:
	E = 0
	F = bG
	G = f
	goto e
al:
	m.StepsLeft = b - 1
	Fn5200(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = base.B2i32(ak < 0)
	if ak < 0 {
		goto a8
	}
	aJ = 1
a9:
	if ak < 0 {
		goto ba
	}
	aK = 0
	if ax == aK {
		E = aK
		F = aJ
		G = f
		goto e
	}
	bH = 0
	m.StepsLeft = b - 1
	bI = Fn5213(m, e)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bI != 0 {
		goto bb
	}
	bJ = -1
bc:
	g = aK
	h = bH
	i = bJ
	j = e
	k = bI
	goto b
a8:
	aJ = -1
	goto a9
ba:
	E = 0
	F = aJ
	G = f
	goto e
bb:
	bJ = bH
	goto bc
am:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bK != 0 {
		goto bd
	}
be:
	m.StepsLeft = b - 1
	bL = Fn5213(m, d)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if bL != 0 {
		goto bf
	}
	bM = -1
bg:
	E = d
	F = bM
	G = bL
	goto e
bd:
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto be
bf:
	bM = 0
	goto bg
c:
	m.StepsLeft = b - 1
	cS = Fn5213(m, c)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if cS != 0 {
		goto bh
	}
	cT = -1
bi:
	g = d
	h = c
	i = cT
	j = e
	k = cS
	goto b
h:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cb = m.T0[d3].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto D
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
an:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dD != 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dE != 0 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dF != 0 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dG != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bP = m.T0[dH].(func(*base.Module, int32) int32)(m, bO)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ != 0 {
		goto bk
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bS == 0 {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bT = m.T0[dL].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	if bT != 0 {
		goto E
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
F:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bW == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bX = m.T0[dQ].(func(*base.Module, int32) int32)(m, bW)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX
	if bX != 0 {
		goto G
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bk:
	dJ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bR = m.T0[dJ].(func(*base.Module, int32) int32)(m, bQ)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	if bR != 0 {
		goto F
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bU == 0 {
		goto bl
	}
	dN = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bV = m.T0[dN].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	if bV == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
bl:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dP
	goto F
G:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bY != 0 {
		goto bm
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b0 != 0 {
		goto bn
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b2 != 0 {
		goto bo
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b4 == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b5 = m.T0[dY].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	if b5 == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if b6 == 0 {
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b7 = m.T0[d0].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b7
	if b7 != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bm:
	dS = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bZ = m.T0[dS].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	if bZ != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bn:
	dU = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b1 = m.T0[dU].(func(*base.Module, int32) int32)(m, b0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	if b1 != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bo:
	dW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	b3 = m.T0[dW].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b3
	if b3 != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
ao:
	b9 = 0
	goto ap
D:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cc != 0 {
		goto bp
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ce == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cf = m.T0[d7].(func(*base.Module, int32) int32)(m, ce)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	if cf == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
H:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cg == 0 {
		goto I
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ch = m.T0[d9].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	if ch != 0 {
		goto I
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bp:
	d5 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cd = m.T0[d5].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cd
	if cd != 0 {
		goto H
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
I:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ci == 0 {
		goto bq
	}
	ec = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ck = m.T0[ec].(func(*base.Module, int32) int32)(m, ci)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	if ck == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cQ == 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cR = m.T0[eW].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cR
	if cR != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
J:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cO == 0 {
		goto K
	}
	eT = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cP = m.T0[eT].(func(*base.Module, int32) int32)(m, cO)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	if cP != 0 {
		goto K
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bs:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 0 {
		goto bt
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if co == 0 {
		goto bu
	}
	ej = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cp = m.T0[ej].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	if cp != 0 {
		goto L
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bv:
	ee = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cl = m.T0[ee].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	if cl != 0 {
		goto J
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bq:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cj != 0 {
		goto bv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eb == 0 {
		goto bs
	}
	goto J
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if al != 0 {
		goto bw
	}
	aL = 2
bx:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ct != 0 {
		goto by
	}
	cu = aL
bz:
	et = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	aM = m.T0[et].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	if aM == 0 {
		goto bA
	}
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cv)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN == cv {
		u = f
		goto p
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ev == 0 {
		u = f
		goto p
	}
	T = f
	aO = aN
	cw = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = cw
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(B+aO))))
	if cx == 0 {
		u = T
		goto p
	}
	if cx != 47 {
		goto bD
	}
	aP = B + 1
	if T <= B {
		goto bE
	}
	aQ = T
	aR = aO
bF:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(B+aR+1))))
	if eA != 0 {
		T = aQ
		aO = aR
		cw = aP
		goto bB
	}
	u = aQ
p:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(eB+u))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cA == cz {
		ap = u
		goto q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if aS == 0 {
		ap = u
		goto q
	}
	if u != 0 {
		an = u
		aT = aS
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eC != 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eD != 0 {
		goto N
	}
	an = 0
	aT = aS
M:
	ao = 0
	cD = aT
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(eH+an+ao))) = uint8(cD)
	eI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = 1
	cF = ao + cE
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eI+ao+cE))))
	if cG != 0 {
		ao = cF
		cD = cG
		goto bG
	}
	ap = cF + an
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(eJ+ap))) = uint8(aU)
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == aU {
		goto O
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aV != 0 {
		goto bH
	}
O:
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cn = m.T0[eg].(func(*base.Module, int32) int32)(m, cm)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn
	if cn != 0 {
		goto o
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
L:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cq == 0 {
		goto P
	}
	el = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cr = m.T0[el].(func(*base.Module, int32) int32)(m, cq)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	if cr != 0 {
		goto P
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ei == 0 {
		goto o
	}
	goto L
P:
	en = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = en
	goto o
bw:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eo != 47 {
		m.StepsLeft = b - 1
		er = Fn23713(m, al)
		a = m.M
		b = m.StepsLeft
		aL = er + 2
		goto bx
	}
	ep = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cs = m.T0[ep].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	if cs != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
by:
	m.StepsLeft = b - 1
	es = Fn23713(m, ct)
	a = m.M
	b = m.StepsLeft
	cu = es + aL
	goto bz
bA:
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bD:
	B = B + 1
	goto bC
bE:
	am = T
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+am))))
	*(*uint8)(unsafe.Add(a, uint32(ew+am))) = uint8(ey)
	cy = am + 1
	if aP != cy {
		am = cy
		goto bI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = aP
	aR = ez
	goto bF
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = 47
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eF)
	cB = 1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if cC == 0 {
		ap = cB
		goto q
	}
	an = cB
	aT = cC
	goto M
bH:
	if aV == 47 {
		goto bJ
	}
	aq = v
	aW = aV
bK:
	if aW == 0 {
		w = aq
		goto j
	}
	y = aq
	p = aq
	ar = aW
	C = aU
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ar - 46 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
R:
	aX = C + 1
bN:
	D = y
	V = p + 1
	at = ar
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto bP
	}
	W = D
	X = V - 1
	au = aX
r:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cM != 0 {
		y = W
		p = X
		ar = cM
		C = au
		goto Q
	}
	w = W
j:
	if 1|base.B2i32(uint32(v) < uint32(w)) != 0 {
		goto bQ
	}
	eR = 46
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eR)
	cN = w + 1
bR:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(eS)
	goto O
bJ:
	eK = 47
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aq = v + 1
	aW = eL
	goto bK
bL:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch cH - 46 {
	case 0:
		goto bS
	case 1:
		cK = 2
		goto S
	default:
	}
	if cH == 0 {
		w = y
		goto j
	}
	goto R
bM:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	p = p + 1
	ar = eM
	goto Q
S:
	W = y
	X = p + cK
	au = C
	goto r
bS:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if as != 0 {
		goto bT
	}
	cI = 0
bU:
	if cI != 0 {
		goto R
	}
	if 0 < C {
		goto bV
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eO != 47 {
		aX = C
		goto bN
	}
	if as == 0 {
		w = y
		goto j
	}
	cK = 3
	goto S
bT:
	cI = base.B2i32(as != 47)
	goto bU
bV:
	U = y - 2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = U + 1
	if uint32(v) < uint32(cJ) {
		goto bX
	}
bY:
	if as == 0 {
		goto bZ
	}
	W = cJ
	X = p + 3
	au = C - 1
	goto r
bX:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eN != 47 {
		U = U - 1
		goto bW
	}
	goto bY
bZ:
	w = U + 1
	goto j
b0:
	eQ = 47
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(eQ)
	W = D + 1
	X = V
	au = aX
	goto r
bP:
	if at == 47 {
		goto b0
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	cL = 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	D = D + cL
	V = V + cL
	at = eP
	goto bO
bQ:
	cN = w
	goto bR
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eV
	goto br
bh:
	cT = 0
	goto bi
Z:
	m.StepsLeft = b - 1
	Fn5200(m, aZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bU, c, B, bV, bW, bX, w, bY, bZ, b0, b1, C, b2, x, b3 int32
	var b4, b5, aE, e, b6, b7, b8, b9, ca, D, cb, X, cc, cd, ce, cf int32
	var cg, ch, s, Y, ci, aF, aG, aH, aI, cj, ck, cl, cm, aJ, cn, co int32
	var aK, Z, cp, E, aa, aL, cq, y, cr, aM, ab, aN, cs, F, aO, aP int32
	var ac, aQ, ad, aR, ct, cu, cv, aS, g, cw, cx, aT, cy, cz, cA, ae int32
	var aU, cB, af, cC, aV, cD, cE, cF, ag, aW, cG, ah, aX, aY, cH, aZ int32
	var cI, cJ, cK, cL, cM, cN, cO, n, a0, ai, G, aj, ak, a1, cP, a2 int32
	var z, a3, cQ, a4, a5, cR, cS, cT, a6, cU, al, h, cV, H, a7, am int32
	var an, a8, cW, a9, I, cX, ao, ba, ap, aq, bb, cY, bc, J, cZ, c0 int32
	var bd, c1, c2, c3, ar, be, c4, K, bf, c5, c6, o, c7, bg, as, L int32
	var at, au, bh, c8, bi, A, bj, c9, da, db, dc, dd, de, bk, N, df int32
	var bl, bm, dg, O, d, bn, bo, P, bp, t, dh, di, dj, dk, dl, dm int32
	var dn, bq, br, do, dp, dq, dr, ds, dt, du, dv, dw, bs, av, bt, Q int32
	var dx, dy, aw, dz, dA, dB, ax, R, bu, dC, dD, dE, bv, bw, bx, S int32
	var by, u, dF, dG, dH, dI, dJ, dK, bz, bA, dL, dM, bB, dN, bC, dO int32
	var bD, dP, dQ, dR, dS, dT, bE, dU, dV, bF, j, dW, dX, dY, dZ, d0 int32
	var d1, d2, bG, d3, v, ay, d4, bH, bI, bJ, bK, d5, d6, d7, d8, bL int32
	var T, f, bM, d9, bN, p, ea, eb, bO, q, ec, bP, ed, ee, bQ, ef int32
	var eg, U, eh, az, k, l, ei, r, aA, ej, ek, aB, bR, el, V, em int32
	var en, W, eo, aC, ep, eq, er, es, bS, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, bT, i int32
	_ = ey
	aD = 0
	bU = m.G0
	c = bU - 112
	m.G0 = c
	if base.B2i32(l0 == aD)|base.B2i32(l1 == aD) != 0 {
		i = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		i = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bV == 0 {
		goto P
	}
	bF = 0
	m.StepsLeft = b - 1
	j = Fn5462(m, B, bF, l1, bF)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if j == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dY - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bG != 0 {
		v = bG
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = d3
p:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ay == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = j
U:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if d4 == 3 {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bH == 0 {
		goto A
	}
	bI = 65535
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	if uint32(bI) <= uint32(bJ) {
		goto V
	}
	bK = bJ
W:
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(bK)
A:
	m.StepsLeft = b - 1
	d5 = Fn6105(m, l0, j)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 < 0 {
		goto X
	}
	if l2 == 0 {
		i = c
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bL == 0 {
		i = c
		goto b
	}
	T = l2 + 4
	f = bL
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = 0
	m.StepsLeft = b - 1
	p = Fn5458(m, d9, bN, f, bN)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if p == 0 {
		goto Z
	}
	bO = 0
	if bM != 0 {
		aB = bO
		bR = bM
		goto B
	}
	q = 0
	if f == q {
		r = q
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ec | 32 - 99 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		r = q
	case 6:
		k = 8559839
		l = f
		goto c
	case 10:
		goto ac
	case 11:
		goto ad
	case 15:
		goto ae
	case 16:
		goto af
	}
d:
	if r == 0 {
		W = bO
		goto q
	}
	m.StepsLeft = b - 1
	aA = Fn5074(m, f)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if aA != 0 {
		aB = aA
		bR = aA
		goto B
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
r:
	bT = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bT != 0 {
		T = T + 8
		f = bT
		goto Y
	}
	i = c
b:
	m.G0 = i + 112
	m.StepsLeft = b
	return
P:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bW == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if bX != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if w != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	C = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 4, 94, 2, C, C, C, C, 9011136, c+32)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
f:
	m.StepsLeft = b - 1
	x = Fn5433(m, l1, c+44)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if x == 0 {
		goto ai
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = 0
	m.StepsLeft = b - 1
	e = Fn5462(m, b5, aE, x, aE)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D == 0 {
		goto ak
	}
	X = D
al:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch cc - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if D != 0 {
		s = D
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ch
s:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if Y == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = e
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ci == 3 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aF == 0 {
		goto C
	}
	aG = 65535
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if uint32(aG) <= uint32(aH) {
		goto aq
	}
	aI = aH
ar:
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(aI)
C:
	m.StepsLeft = b - 1
	cj = Fn6105(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj < 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if Z == 0 {
		goto at
	}
au:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = 0
	if Z == aa {
		y = aa
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if aL == 0 {
		y = aa
		goto D
	}
	m.StepsLeft = b - 1
	cq = Fn5162(m, aL, x, E)
	a = m.M
	b = m.StepsLeft
	y = cq
D:
	if y == 0 {
		goto av
	}
	aO = y
aw:
	aP = l2 + 8
	ac = aO
	aQ = base.B2i32(y != 0)
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)+40))
	if ct == 1 {
		goto ay
	}
	al = ad
az:
	if al != 0 {
		goto aA
	}
aB:
	if aQ == 0 {
		d = c
		goto j
	}
	N = 0
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(df)+48))
	if bl == N {
		O = N
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	if bm == 0 {
		O = N
		goto E
	}
	m.StepsLeft = b - 1
	dg = Fn5162(m, bm, x, E)
	a = m.M
	b = m.StepsLeft
	O = dg
E:
	if O != 0 {
		ac = O
		aQ = N
		goto ax
	}
	d = c
j:
	if l2 == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bo == 0 {
		goto k
	}
	P = l2 + 8
	bp = bo
	t = bn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dh != 120 {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if di != 109 {
		goto h
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if dj != 108 {
		goto h
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if dk != 110 {
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dl != 115 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn5249(m, l0, t, bp, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if br != 0 {
		P = P + 8
		bp = br
		t = bq
		goto aC
	}
k:
	do = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	dp = Fn5486(m, e, do, d+48)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp < 0 {
		goto aD
	}
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ds|base.B2i32(X == 0) != 0 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	du = Fn5486(m, X, dt, d+48)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if 0 <= du {
		goto F
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
F:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bt = 0
	if bs|base.B2i32(av == bt) == bt {
		goto aF
	}
	ax = bs
aG:
	if ax == 0 {
		goto i
	}
	R = ax
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bu == 0 {
		goto i
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dC == 0 {
		goto aI
	}
aJ:
	if e == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = 1
	if uint32(bv) < uint32(dE-bv) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = R
i:
	if l2 == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bw == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx == 0 {
		goto l
	}
	S = l2 + 8
	by = bx
	u = bw
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dF != 120 {
		goto m
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dG != 109 {
		goto m
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if dH != 108 {
		goto m
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if dI != 110 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dJ == 115 {
		goto aL
	}
m:
	m.StepsLeft = b - 1
	Fn5249(m, l0, u, by, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if bz == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if bA != 0 {
		S = S + 8
		by = bA
		u = bz
		goto aK
	}
l:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dL == 0 {
		goto G
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dM&1 != 0 {
		goto G
	}
	bB = l0 + 108
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bC = Fn5427(m, bB, dN)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if 0 < bC {
		goto H
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bD
	if bD <= bC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
H:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	dQ = Fn5423(m, bB, dP)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dQ & dS
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dT | 1
G:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bE == 0 {
		i = d
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	i = d
	goto b
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if bY != 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if bZ != 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if b0 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if b1 != 0 {
		goto f
	}
	goto ah
a:
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = c
	goto b
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	i = c
	goto b
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = cb
	goto al
an:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	s = cg
	goto s
am:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	s = ce
	goto s
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	goto ap
aq:
	aI = aG
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5482(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5443(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ == 0 {
		i = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	i = c
	goto b
at:
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	if cp == 0 {
		d = c
		goto j
	}
	goto au
av:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	ab = 0
	if aM == ab {
		F = ab
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	if aN == 0 {
		F = ab
		goto I
	}
	m.StepsLeft = b - 1
	cs = Fn5162(m, aN, x, E)
	a = m.M
	b = m.StepsLeft
	F = cs
I:
	if F == 0 {
		d = c
		goto j
	}
	aO = F
	goto aw
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if cu == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aS = 0
	if base.B2i32(cv == aS)|base.B2i32(ad == aS) != 0 {
		goto t
	}
	g = ad
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cw == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cx)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ae = 0
	if aT == ae {
		af = ae
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if aU == 0 {
		af = ae
		goto J
	}
	m.StepsLeft = b - 1
	cB = Fn5161(m, aU, cz, cA, cy)
	a = m.M
	b = m.StepsLeft
	af = cB
J:
	if af != g {
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ag = 0
	if aV == ag {
		ah = ag
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if aW == 0 {
		ah = ag
		goto K
	}
	m.StepsLeft = b - 1
	cG = Fn5161(m, aW, cE, cF, cD)
	a = m.M
	b = m.StepsLeft
	ah = cG
K:
	if ah != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if aX != 0 {
		goto aN
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cN = Fn5074(m, cM)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	n = cN
aO:
	if n == 0 {
		goto v
	}
	if l2 == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 == 0 {
		goto L
	}
	ai = aP
	G = a0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == n {
		goto aQ
	}
	if G == 0 {
		goto aR
	}
	if n == 0 {
		goto aS
	}
	aj = G
	ak = n
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a1 != cP {
		goto aU
	}
	a2 = 1
	if a1 != 0 {
		aj = aj + a2
		ak = ak + a2
		goto aT
	}
	z = 1
n:
	if z != 0 {
		goto aV
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a3 != 0 {
		ai = ai + 8
		G = a3
		goto aP
	}
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	a5 = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 4, 538, 2, n, a4, a5, a5, 9023862, c+16)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
aV:
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if a6 != 0 {
		g = a6
		goto aM
	}
t:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	al = cU
	goto az
v:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto t
aN:
	m.StepsLeft = b - 1
	aY = Fn5074(m, aX)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aY == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aZ = Fn5088(m, aY, 8913361)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aZ == 0 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cK = Fn5088(m, aZ, cJ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	n = cK
	goto aO
aQ:
	z = 1
	goto n
aR:
	z = 0
	goto n
aS:
	z = 0
	goto n
aU:
	z = 0
	goto n
aA:
	h = al
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cV == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if H != 0 {
		goto aX
	}
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = 8488963
	if ao == ba {
		goto aZ
	}
	if ao == 0 {
		goto a0
	}
	ap = ao
	aq = ba
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bb != cY {
		goto a2
	}
	bc = 1
	if bb != 0 {
		ap = ap + bc
		aq = aq + bc
		goto a1
	}
	J = 1
w:
	if J != 0 {
		goto M
	}
a3:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cZ&4 == 0 {
		goto g
	}
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ar = 0
	if bd == ar {
		K = ar
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if be == 0 {
		K = ar
		goto N
	}
	m.StepsLeft = b - 1
	c4 = Fn5161(m, be, c2, c3, c1)
	a = m.M
	b = m.StepsLeft
	K = c4
N:
	if K != 0 {
		goto a4
	}
	bf = 0
a5:
	if bf != 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	m.StepsLeft = b - 1
	o = Fn5430(m, c5, c6, c+48, 50)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if o != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = c
	goto j
g:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bk != 0 {
		h = bk
		goto aW
	}
	goto aB
aX:
	a7 = 8488963
	if H == a7 {
		goto a7
	}
	if H == 0 {
		goto a8
	}
	am = H
	an = a7
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a8 != cW {
		goto ba
	}
	a9 = 1
	if a8 != 0 {
		am = am + a9
		an = an + a9
		goto a9
	}
	I = 1
x:
	if I != 0 {
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if cX != 0 {
		goto a3
	}
	goto aY
a7:
	I = 1
	goto x
a8:
	I = 0
	goto x
ba:
	I = 0
	goto x
aZ:
	J = 1
	goto w
a0:
	J = 0
	goto w
a2:
	J = 0
	goto w
a4:
	bf = base.B2i32(h != K)
	goto a5
O:
	if o == c+48 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == dc {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto g
y:
	da = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	Fn5249(m, l0, o, da, E)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto O
a6:
	if l2 == 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bg == 0 {
		goto y
	}
	as = aP
	L = bg
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == o {
		goto bc
	}
	if L == 0 {
		goto bd
	}
	if o == 0 {
		goto be
	}
	at = L
	au = o
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bh != c8 {
		goto bg
	}
	bi = 1
	if bh != 0 {
		at = at + bi
		au = au + bi
		goto bf
	}
	A = 1
o:
	if A != 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if bj != 0 {
		as = as + 8
		L = bj
		goto bb
	}
	goto y
bc:
	A = 1
	goto o
bd:
	A = 0
	goto o
be:
	A = 0
	goto o
bg:
	A = 0
	goto o
aD:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aE
aF:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	m.StepsLeft = b - 1
	Fn6063(m, l0, 3, 201, 1, av, Q, Q, Q, 9039739, d)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	aw = Fn5437(m, e, 0, dy)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	if aw != 0 {
		R = aw
		goto aH
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ax = dB
	goto aG
aI:
	dD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dD == 0 {
		goto i
	}
	goto aJ
Q:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	i = c
	goto b
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+48))
	v = d2
	goto p
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	v = d0
	goto p
T:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	goto U
V:
	bK = bI
	goto W
X:
	m.StepsLeft = b - 1
	Fn5482(m, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5443(m, j)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	i = c
	goto b
Z:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto r
q:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if eo&8 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if ep != 3 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if eq != 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bS = Fn5399(m, er, es, p)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if bS < 0 {
		goto bh
	}
	if bS == 0 {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+40))
	m.StepsLeft = b - 1
	ey = Fn5397(m, l0+108, ev, ex, p)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
e:
	if W == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto r
B:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	V = Fn5452(m, el, bR)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	if V == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	W = aB
	goto q
c:
	m.StepsLeft = b - 1
	ei = Fn5080(m, l+1, k)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(ei == 0)
	goto d
z:
	k = az
	l = f
	goto c
af:
	az = 8756174
	goto z
ae:
	az = 8399248
	goto z
ad:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eg&223 != 79 {
		r = q
		goto d
	}
	U = f + 2
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch eh | 32 - 104 {
	case 0:
		k = 8654559
		l = U
		goto c
	default:
		r = q
		goto d
	case 10:
		goto bj
	case 11:
		goto bk
	case 15:
		goto bl
	}
ac:
	az = 8698251
	goto z
ab:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee | 32 - 101 {
	case 0:
		goto bm
	default:
		r = q
		goto d
	case 4:
		k = 8772443
		l = f + 1
		goto c
	}
aa:
	bP = f + 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ed | 32 - 104 {
	case 0:
		k = 8773266
		l = bP
		goto c
	default:
		r = q
		goto d
	case 7:
	}
	k = 8462210
	l = bP
	goto c
bm:
	bQ = f + 2
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch ef | 32 - 99 {
	case 0:
		k = 8680324
		l = bQ
		goto c
	default:
		r = q
		goto d
	case 3:
	}
	k = 8551470
	l = bQ
	goto c
bl:
	k = 8559780
	l = U
	goto c
bk:
	k = 8726162
	l = U
	goto c
bj:
	k = 8655407
	l = U
	goto c
bi:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	W = aB
	goto q
bh:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, ba, c, bb, E, bc, bd, ac, be, F, bf, bg, ad, bh, bi, n int32
	var bj, bk, bl, bm, ae, bn, bo, bp, af, G, H, f, o, bq, ag, br int32
	var ah, ai, aj, bs, bt, bu, bv, ak, bw, al, bx, by, am, bz, an, bA int32
	var ao, bB, bC, ap, bD, bE, bF, bG, I, bH, bI, bJ, aq, bK, ar, bL int32
	var bM, as, bN, at, au, bO, bP, av, bQ, v, aw, ax, ay, p, q, r int32
	var bR, bS, J, az, aA, i, bT, bU, bV, bW, bX, bY, aB, K, aC, L int32
	var N, O, w, bZ, aD, b0, aE, b1, P, aF, aG, Q, R, j, e, aH int32
	var aI, aJ, b2, aK, S, b3, b4, s, b5, b6, x, T, d, b7, b8, aL int32
	var b9, ca, cb, aM, cc, cd, t, ce, y, z, cf, aN, cg, aO, U, ch int32
	var h, ci, cj, ck, cl, aP, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var aQ, A, aR, cw, cx, cy, aS, cz, cA, cB, aT, cC, cD, cE, aU, cF int32
	var cG, cH, aV, cI, V, W, cJ, cK, cL, aW, cM, B, cN, cO, cP, cQ int32
	var cR, cS, aX, cT, cU, aY, X, aZ, a0, cV, g, Y, u, a1, cW, a2 int32
	var C, D, cX, a3, cY, cZ, a4, a5, c0, Z, aa, c1, c2, a6, c3, ab int32
	var c4, c5, a7, c6, c7, c8, c9, da, db, k, dc, dd, de, l int32
	var a8 int64
	_, _ = br, cr
	a9 = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(a9)
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bb != 5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	if l4 != -4 {
		f = l4
		o = -1
		goto v
	}
	F = -1
w:
	if l6 != 0 {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bi
	n = 0
	m.StepsLeft = b - 1
	bj = Fn6676(m, n, c+32, c+44, n, n, c+20, l2, -1, n, n, l7)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto y
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bo == 0 {
		goto z
	}
	af = -3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	G = F
	H = af
o:
	f = H
	o = G
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq
	ag = 0
	br = base.B2i32(o == -1)
	if o == -1 {
		goto A
	}
	ah = o
B:
	if o == -1 {
		goto C
	}
	ai = l5
D:
	m.StepsLeft = b - 1
	aj = Fn6676(m, c+28, ag, ag, c+26, c+27, c+20, l2, ah, ai, l6, l7)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	switch aj + 1 {
	case 0:
		l = aj
		goto d
	case 1:
		goto E
	default:
	}
	switch f + 3 {
	case 0:
		goto F
	default:
	case 19, 20:
		goto G
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if by != 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at + au
	Q = at
	R = au
p:
	j = Q
	e = R
	aH = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aI != 0 {
		goto J
	}
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b2 != -4 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto M
	}
	s = aK
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b5 != f {
		goto O
	}
P:
	x = s
	T = l0
	d = s + 4
Q:
	switch f - 1 {
	case 0:
		goto R
	case 1, 9:
		goto S
	case 2:
		goto T
	default:
	case 4:
		goto U
	case 5:
		goto V
	case 27:
		goto W
	case 29:
		goto X
	}
	if base.B2i32(f != 24)|base.B2i32(14 < e) == 0 {
		goto Y
	}
	if base.B2i32(f != 23)|base.B2i32(12 < e) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 233, aV, aV)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn6625(m, x)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
h:
	k = 0
e:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if dc == 0 {
		l = k
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11758(m, dd, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	l = k
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return l
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aw != 0 {
		goto Z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF + aG
	Q = v
	R = aG + (aF - v)
	goto p
f:
	l = 0
	goto d
u:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	if E != -4 {
		G = l4
		H = E
		goto o
	}
	if l4 < 0 {
		F = l4
		goto w
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8657269)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 127, ac, ac)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8657269)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 126, ad, ad)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
y:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8657269)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524554, ae, ae)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
z:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = F
	H = bp
	goto o
E:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8657269)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524554, av, av)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto f
A:
	ah = f
	goto B
C:
	ai = 0
	goto D
G:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if bu != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ak, 8657269)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 156, al, al)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	l = ak
	goto d
F:
	if l7 == 0 {
		goto i
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(bt)
	goto i
H:
	am = 0
	if base.B2i32(int32(1)<<(uint(f)%32)&1126 == am)|base.B2i32(10 < uint32(f)) == am {
		goto aa
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bC)
	ap = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c)+26)))
	m.StepsLeft = b - 1
	bF = Fn6678(m, c, c+20, bD, bE, ap)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		k = ap
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bH = Fn6660(m, c, I+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+I))) = uint8(as)
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = bN
	e = I
	aH = as
	goto I
aa:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, an, 8657269)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 195, ao, ao)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = an
	goto d
ab:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aq = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, aq, 8657269)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524295, ar, ar)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	k = aq
	goto e
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(aw)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay
	if ax <= 0 {
		w = 137
		goto j
	}
	p = ax
	q = 1
	r = ay
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 1 {
		goto k
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bR != 0 {
		goto k
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bS != 0 {
		goto k
	}
	J = r + 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	az = q - 1
	if az == 0 {
		P = J
		goto q
	}
	L = p - 2
	N = az
	O = J
ad:
	if 0 < L {
		p = L
		q = N
		r = O
		goto ac
	}
	if N == 0 {
		P = O
		goto q
	}
	w = 137
j:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, aD, 8738903)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, w, aE, aE)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	k = aD
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	Q = v
	R = P - v
	goto p
k:
	aA = 524554
	i = 0
	m.StepsLeft = b - 1
	bT = Fn6676(m, c+44, i, i, c+43, i, c+36, p, -1, i, i, i)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		w = aA
		goto j
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if bV != 0 {
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aB = bX + bY
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	K = aB
	aC = q
af:
	L = p + r - K
	N = aC
	O = K
	goto ad
ae:
	if q == -1 {
		w = aA
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = bW
	aC = q + 1
	goto af
c:
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = db
	k = 1
	goto e
ag:
	m.StepsLeft = b - 1
	c8 = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, e, f, c+25, l3)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto c
	}
	goto h
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if aJ != 0 {
		goto ag
	}
	goto K
L:
	x = 0
	T = 0
	d = l0
	goto Q
M:
	m.StepsLeft = b - 1
	S = Fn6600(m, 45636036)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = S
		s = S
		goto N
	}
	m.StepsLeft = b - 1
	Fn6625(m, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto h
O:
	m.StepsLeft = b - 1
	Fn6666(m, s, f, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto P
V:
	m.StepsLeft = b - 1
	c6 = Fn6560(m, d, c+44, e)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto c
	}
	goto b
T:
	aY = c + 44
	X = 0
	if e <= X {
		goto ah
	}
	if d != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	a0 = Fn6432(m, 3)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if a0 == 0 {
		goto l
	}
	g = a0
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(aY)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 7 < uint32(u) {
		goto al
	}
	a1 = Y + 1
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u&7 | cW&-16 | 8
	a2 = 1
	C = e - a2
	if e != a2 {
		goto am
	}
	a4 = X
	a5 = a1
an:
	m.StepsLeft = b - 1
	Fn6431(m, g, a4, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	if d != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a5
	a7 = g
aq:
	if a7 != 0 {
		goto c
	}
	goto b
r:
	if base.B2i32(x == 0)|base.B2i32(f != 5) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto r
g:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f
	B = V
at:
	if aH == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cP = Fn6427(m, B, j, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aX = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524301, aX, aX)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6430(m, B)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
W:
	if e&3 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 215, aT, aT)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
X:
	if e&1 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 214, aS, aS)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
S:
	t = 0
	ce = m.G0
	y = ce - 16
	m.G0 = y
	z = c + 44
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	aN = Fn6633(m, t, t, cf, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aN == 0 {
		A = t
		goto m
	}
	if d != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	U = Fn6432(m, 2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if U == 0 {
		A = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 2
	h = U
ax:
	m.StepsLeft = b - 1
	ci = Fn6427(m, h, 0, aN)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	cr = Fn6633(m, cp, y+12, cq, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ct + e
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cv != 0 {
		goto az
	}
	aQ = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cu&-257 | aQ
	if d != 0 {
		goto aB
	}
aC:
	A = h
m:
	m.G0 = y + 16
	if A == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cw&256 | f
	goto r
R:
	if e != 1 {
		goto aD
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	goto c
U:
	if e == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 144, aL, aL)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aD:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 106, aM, aM)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
av:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO != 0 {
		h = aO
		goto ax
	}
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8845201)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524301, aP, aP)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if d != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn6430(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aG:
	A = t
	goto m
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn == h {
		goto aG
	}
	goto aF
az:
	aQ = 256
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	goto aC
Y:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 232, aU, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = b - 1
	W = Fn6432(m, f)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = W
		B = W
		goto at
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8629072)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aW = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 524301, aW, aW)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
au:
	m.StepsLeft = b - 1
	Fn6431(m, B, j, e)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(cO)
	goto c
l:
	a7 = 0
	goto aq
s:
	if d != 0 {
		goto aH
	}
t:
	m.StepsLeft = b - 1
	Fn6430(m, ab)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto l
n:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8867674)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, aa, a6, a6)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ab = Z
	goto s
ah:
	Z = X
	aa = 152
	goto n
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != 0 {
		g = aZ
		goto ak
	}
	goto aj
al:
	Z = g
	aa = 220
	goto n
aI:
	if u == 0 {
		ab = g
		goto s
	}
	Z = g
	aa = u
	goto n
am:
	m.StepsLeft = b - 1
	D = Fn11754(m, C, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if D == 0 {
		goto aI
	}
	if C != 0 {
		goto aJ
	}
aK:
	a3 = e + D - 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cZ = cY & (int32(255) << (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cZ)
	a4 = D
	a5 = e + Y
	goto an
aJ:
	base.MemoryCopy(m, D, a1, C)
	goto aK
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto ap
aH:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c4 == ab {
		goto l
	}
	goto t
	goto t
}
func Fn7359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var aC, b, j, v, k, l, n, i int32
	var aD, aE, w, d, aF, aG, x, c, aH, aI, y, z, aJ, aK, A, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, p, aX, aY, q int64
	var aZ, a0, r, a1, a2, B, a3, a4, s, a5, a6, t, a7, a8, C, D int64
	var E, F, G, H, I, a9, ba, e, J, bb, bc, K, bd, be, L, N int64
	var bf, bg, u, O, bh, bi, P, bj, bk, bl, bm, bn, bo, Q, R, S int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, T, bD int64
	var bE, U, V, W, X, Y, Z, aa, ab, bF, g, ac, h, bG, ad, ae int64
	var bH, af, ag, bI, ah, bJ, ai, aj, bK, ak, al, bL, am, an, ao, ap int64
	var bM, aq, ar, as, bN, bO, bP, bQ, bR, bS, bT, at, bU, au, av, aw int64
	var ax, ay, az, aA, aB int64
	aC = m.G0
	b = aC - 256
	m.G0 = b
	j = -64
	m.StepsLeft = f - 1
	Fn7344(m, b-j, l1)
	a = m.M
	f = m.StepsLeft
	v = 192
	k = b + v
	m.StepsLeft = f - 1
	Fn7344(m, k, l1-j)
	a = m.M
	f = m.StepsLeft
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	w = aD + aE
	d = 72057594037927935
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	x = aF + aG
	c = 56
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w&d + int64(uint64(x)>>(uint(c)%64))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	y = aH + aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x&d + int64(uint64(y)>>(uint(c)%64))
	z = int64(uint64(w) >> (uint(c) % 64))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	A = z + (aJ + aK)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y&d + int64(uint64(A)>>(uint(c)%64))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	o = aT + aU
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = o
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	p = aV + aW
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	q = aX + aY
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = q
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	r = aZ + a0
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = r
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	B = a1 + a2
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	s = a3 + a4
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = s
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	t = a5 + a6
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = t
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = t&d + int64(uint64(s)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = r&d + int64(uint64(q)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = q&d + int64(uint64(p)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p&d + int64(uint64(o)>>(uint(c)%64))
	C = a7 + a8
	D = int64(uint64(C) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = D + o&d
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = C&d + int64(uint64(t)>>(uint(c)%64))
	E = D + B
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = s&d + int64(uint64(E)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = E&d + int64(uint64(r)>>(uint(c)%64))
	F = aR + aS
	G = aP + aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F&d + int64(uint64(G)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A&d + int64(uint64(F)>>(uint(c)%64))
	H = aN + aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G&d + int64(uint64(H)>>(uint(c)%64))
	I = aL + aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H&d + int64(uint64(I)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = I&d + z
	l = 128
	n = b + l
	i = l0 + v
	m.StepsLeft = f - 1
	Fn7344(m, n, i)
	a = m.M
	f = m.StepsLeft
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 144115188075855870
	J = a9 - ba + e
	bb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	K = bb - bc + e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J&d + int64(uint64(K)>>(uint(c)%64))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	L = bd - be + e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K&d + int64(uint64(L)>>(uint(c)%64))
	N = int64(uint64(J) >> (uint(c) % 64))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	u = 144115188075855868
	O = N + (bf - bg) + u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L&d + int64(uint64(O)>>(uint(c)%64))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	P = bh - bi + e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O&d + int64(uint64(P)>>(uint(c)%64))
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = bn - bo + e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P&d + int64(uint64(Q)>>(uint(c)%64))
	R = bm - bl + e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q&d + int64(uint64(R)>>(uint(c)%64))
	S = bk - bj + e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R&d + int64(uint64(S)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N + S&d
	bp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+200))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+224))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	T = bB - bC + e
	bD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	U = bD - bE + e
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = T&d + int64(uint64(U)>>(uint(c)%64))
	V = bA - bz + e
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = U&d + int64(uint64(V)>>(uint(c)%64))
	W = int64(uint64(T) >> (uint(c) % 64))
	X = W + (by - bx) + u
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = V&d + int64(uint64(X)>>(uint(c)%64))
	Y = bw - bv + e
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = X&d + int64(uint64(Y)>>(uint(c)%64))
	Z = bu - bt + e
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = Y&d + int64(uint64(Z)>>(uint(c)%64))
	aa = bs - br + e
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = Z&d + int64(uint64(aa)>>(uint(c)%64))
	ab = bq - bp + e
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = aa&d + int64(uint64(ab)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = W + ab&d
	m.StepsLeft = f - 1
	Fn7344(m, l0, l1+l)
	a = m.M
	f = m.StepsLeft
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	g = 1
	ac = bF << (uint(g) % 64)
	h = 72057594037927934
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ad = bG << (uint(g) % 64)
	ae = ac&h + int64(uint64(ad)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	af = bH << (uint(g) % 64)
	ag = ad&h + int64(uint64(af)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ah = bI << (uint(g) % 64)
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ai = bJ << (uint(g) % 64)
	aj = ah&h + int64(uint64(ai)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = aj
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ak = bK << (uint(g) % 64)
	al = ai&h + int64(uint64(ak)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = al
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	am = bL << (uint(g) % 64)
	an = ak&h + int64(uint64(am)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = an
	ao = int64(uint64(ac) >> (uint(c) % 64))
	ap = ao + am&h
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ap
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aq = bM<<(uint(g)%64) + ao
	ar = af&h + int64(uint64(aq)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = ar
	as = aq&d + int64(uint64(ah)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = as
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+224))
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+232))
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+200))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+216))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+208))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	at = ae - bT + e
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+240))
	au = ag - bU + e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at&d + int64(uint64(au)>>(uint(c)%64))
	av = aj - bR + e
	aw = al - bS + e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av&d + int64(uint64(aw)>>(uint(c)%64))
	ax = an - bQ + e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw&d + int64(uint64(ax)>>(uint(c)%64))
	ay = ap - bP + e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax&d + int64(uint64(ay)>>(uint(c)%64))
	az = int64(uint64(at) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az + ay&d
	aA = ar - bO + e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au&d + int64(uint64(aA)>>(uint(c)%64))
	aB = as - bN + az + u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA&d + int64(uint64(aB)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB&d + int64(uint64(av)>>(uint(c)%64))
	m.StepsLeft = f - 1
	Fn7342(m, l0, k, n)
	a = m.M
	f = m.StepsLeft
	m.StepsLeft = f - 1
	Fn7342(m, l0+l, i, k)
	a = m.M
	f = m.StepsLeft
	m.StepsLeft = f - 1
	Fn7342(m, l0-j, i, b)
	a = m.M
	f = m.StepsLeft
	if l2 == 0 {
		m.StepsLeft = f - 1
		Fn7342(m, i, n, b)
		a = m.M
		f = m.StepsLeft
	} else {
	}
	m.G0 = b + 256
	m.StepsLeft = f
	return
}
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, c, f, s, ai, t, u, v, i, aj, w, x, bo, bp, ak, bq int32
	var al, br, bs, bt, bu, bv, am, bw, an, bx, by, bz, ao, bA, bB, bC int32
	var bD, bE, y, ap, z, A, B, j, aq, C, D, bF, bG, ar, bH, as int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, at, bQ, au, bR, bS, bT, bU, bV int32
	var k, E, av, F, G, H, l, aw, I, J, e, K, L, bW, N, ax int32
	var ay, O, n, P, Q, az, aA, R, aB, aC, aD, aE, aF, aG, bX, o int32
	var bY, bZ, b0, b1, b2, aH, b3, b4, b5, S, b6, b7, b8, b9, ca, aI int32
	var aJ, cb, cc, cd, ce, aK, aL, cf, T, cg, ch, aM, ci, aN, cj, aO int32
	var aP, U, p, V, W, aQ, aR, X, aS, aT, aU, aV, aW, aX, ck, g int32
	var cl, aY, h, cm, cn, co, cp, cq, cr, cs, aZ, ct, cu, Y, cv, Z int32
	var cw, cx, a0, a1, cy, cz, cA, cB, cC, cD, aa, cE, a2, a3, cF, cG int32
	var cH, cI, a4, cJ, cK, cL, cM, cN, a5, a6, ab, q, ac, ad, a7, a8 int32
	var ae, a9, ba, bb, bc, bd, be, cO, cP, r, cQ, af, cR, ag, cS, cT int32
	var ah, cU, bf, cV, cW, cX, cY, bg, bh, cZ, c0, c1, c2, c3, c4, bi int32
	var c5, c6, c7, c8, c9, da, bj, db, bk, dc, dd, de, df, dg, dh, di int32
	var bl, dj, dk, dl, dm, dn, do, dp, bm, d int32
	bn = m.G0
	c = bn - 2480
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if base.B2i32(s == 0)|base.B2i32(s != ai) != 0 {
		w = s
		x = ai
		goto d
	}
	t = f + 1
	u = 8709348
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if i == 0 {
		w = i
		x = v
		goto d
	}
	aj = 1
	if i == v {
		t = t + aj
		u = u + aj
		goto h
	}
	w = i
	x = v
d:
	if w-x == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if base.B2i32(y == 0)|base.B2i32(y != ap) != 0 {
		C = y
		D = ap
		goto e
	}
	z = f + 1
	A = 8600817
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if j == 0 {
		C = j
		D = B
		goto e
	}
	aq = 1
	if j == B {
		z = z + aq
		A = A + aq
		goto j
	}
	C = j
	D = B
e:
	if C-D == 0 {
		goto k
	}
	k = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if base.B2i32(E == 0)|base.B2i32(E != av) != 0 {
		I = E
		J = av
		goto f
	}
	F = f + 1
	G = 8407103
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if l == 0 {
		I = l
		J = H
		goto f
	}
	aw = 1
	if l == H {
		F = F + aw
		G = G + aw
		goto l
	}
	I = l
	J = H
f:
	if I-J != 0 {
		d = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K == 0 {
		goto m
	}
	N = K
n:
	ax = 8912315
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ay == 0 {
		goto o
	}
	O = e + 1
	n = ax
	P = 3
	Q = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(P == az)|(base.B2i32(Q != aA)|base.B2i32(aA == az)) != 0 {
		aD = n
		aE = Q
		goto q
	}
	R = 1
	aB = n + R
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aC != 0 {
		O = O + R
		n = aB
		P = P - R
		Q = aC
		goto p
	}
	aD = aB
	aE = 0
q:
	aF = aD
	aG = aE
r:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG-bX == 0 {
		goto s
	}
	aO = 8913035
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aP == 0 {
		goto t
	}
	U = e + 1
	p = aO
	V = 4
	W = aP
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(V == aQ)|(base.B2i32(W != aR)|base.B2i32(aR == aQ)) != 0 {
		aU = p
		aV = W
		goto v
	}
	X = 1
	aS = p + X
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aT != 0 {
		U = U + X
		p = aS
		V = V - X
		W = aT
		goto u
	}
	aU = aS
	aV = 0
v:
	aW = aU
	aX = aV
w:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX-ck == 0 {
		goto x
	}
	a5 = 8912330
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a6 == 0 {
		goto y
	}
	ab = e + 1
	q = a5
	ac = 4
	ad = a6
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(ac == a7)|(base.B2i32(ad != a8)|base.B2i32(a8 == a7)) != 0 {
		bb = q
		bc = ad
		goto A
	}
	ae = 1
	a9 = q + ae
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ba != 0 {
		ab = ab + ae
		q = a9
		ac = ac - ae
		ad = ba
		goto z
	}
	bb = a9
	bc = 0
A:
	bd = bb
	be = bc
B:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be-cO == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8661018)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 152, bi, bi)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+404))) = c8
	*(*int32)(unsafe.Add(a, uint32(c+400))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+384)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
c:
	if K != 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn6430(m, do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = bm
	d = bm
b:
	m.G0 = c + 2480
	m.StepsLeft = b
	return d
i:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bo != 0 {
		goto E
	}
	am = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	an = Fn6575(m, bw, am)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	if an != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8661018)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 110, ao, ao)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bD
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(c))) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = am
	goto b
E:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ak, 8661018)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 155, al, al)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bu
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+32)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		d = ak
		goto b
	}
a:
	m.StepsLeft = b
	return 0
F:
	d = 1
	goto b
k:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bN = Fn8501(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, at, 8661018)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 156, au, au)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = bU
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c - -64)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = at
	goto b
G:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ar, 8661018)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 157, as, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+116))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+96)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = ar
	goto b
H:
	d = 1
	goto b
I:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8661018)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bl = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 524320, bl, bl)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+244))) = dm
	*(*int32)(unsafe.Add(a, uint32(c+240))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+224)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto c
J:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bj = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bj, 8661018)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 524301, bk, bk)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = df
	*(*int32)(unsafe.Add(a, uint32(c+144))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+128)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = bj
	goto b
m:
	m.StepsLeft = b - 1
	L = Fn6432(m, 4)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	if L == 0 {
		goto J
	}
	N = L
	goto n
o:
	aF = ax
	aG = 0
	goto r
s:
	m.StepsLeft = b - 1
	o = Fn6315(m, e+4, c+2476)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+2476))
	m.StepsLeft = b - 1
	S = Fn11757(m, b3, b4+b5+1, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if S == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = S
	aL = *(*int32)(unsafe.Add(a, uint32(c)+2476))
	if aL != 0 {
		goto M
	}
N:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+2476))
	aM = cg + ch
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	ci = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(ci+aM))) = uint8(aN)
	m.StepsLeft = b - 1
	Fn11758(m, o, 9059171, aN)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = k
	goto b
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+180))) = b1
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+160)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
L:
	m.StepsLeft = b - 1
	Fn11758(m, o, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	m.StepsLeft = b - 1
	Fn11758(m, b9, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+212))) = cd
	*(*int32)(unsafe.Add(a, uint32(c+208))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+192)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
M:
	cf = *(*int32)(unsafe.Add(a, uint32(aK)))
	base.MemoryCopy(m, S+cf, o, aL)
	goto N
t:
	aW = aO
	aX = 0
	goto w
x:
	m.StepsLeft = b - 1
	g = Fn6792(m, e+5, 8554562)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	aY = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn6335(m, g, c+416, 2048)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if h <= 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.StepsLeft = b - 1
	Y = Fn11757(m, ct, h+cu+1, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	if h != 0 {
		goto Q
	}
R:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	cE = *(*int32)(unsafe.Add(a, uint32(aa)))
	a2 = cE + h
	*(*int32)(unsafe.Add(a, uint32(aa))) = a2
	a3 = 0
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*uint8)(unsafe.Add(a, uint32(cF+a2))) = uint8(a3)
	aY = a3
	goto g
S:
	m.StepsLeft = b - 1
	Fn6352(m, g)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8661018)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 34, 524320, a4, a4)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+340))) = cM
	*(*int32)(unsafe.Add(a, uint32(c+336))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+320)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto c
O:
	if h != 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cn&8 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6352(m, g)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aY == 0 {
		d = k
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+308))) = cr
	*(*int32)(unsafe.Add(a, uint32(c+304))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+288)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
P:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	Fn11758(m, cw, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+276))) = cA
	*(*int32)(unsafe.Add(a, uint32(c+272))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+256)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6352(m, g)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	base.MemoryCopy(m, Y+cD, c+416, h)
	goto R
y:
	bd = a5
	be = 0
	goto B
C:
	cP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	r = Fn23713(m, e+5)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	af = Fn11757(m, cP, r+cQ+1, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af != 0 {
		goto T
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	Fn11758(m, cX, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c+372))) = c1
	*(*int32)(unsafe.Add(a, uint32(c+368))) = 8912859
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 8913019
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 8912663
	m.StepsLeft = b - 1
	Fn11748(m, 6, c+352)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	if r != 0 {
		goto U
	}
V:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = cU + r
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf
	cV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(cV+bf))) = uint8(cW)
	d = k
	goto b
U:
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, af+cS, cT+5, r)
	goto V
D:
	d = 0
	goto b
}
func Fn10060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bk, t, bl, E, bm, bn, bo, bp, bq, br, F, as, bs, d, bt int32
	var G, g, bu, bv, bw, at, au, bx, by, H, av, aw, ax, u, I, bz int32
	var ay, v, bA, bB, i, bC, bD, bE, bF, bG, bH, bI, w, az, bJ, aA int32
	var bK, e, aB, aC, aD, j, J, aE, K, bL, bM, bN, bO, aF, bP, aG int32
	var L, aH, bQ, bR, bS, N, bT, bU, aI, x, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, aJ, b8, b9, y, ca, c, z, O, aK int32
	var cb, r, A, cc, cd, B, ce, cf, cg, ch, ci, cj, ck, cl, P, Q int32
	var aL, cm, cn, co, aM, R, aN, cp, cq, cr, aO, aP, S, T, cs, ct int32
	var k, l, aQ, U, aR, n, o, V, p, aS, W, aT, X, aU, Y, aV int32
	var Z, aW, aa, aX, ab, aY, ac, aZ, ad, a0, ae, a1, af, a2, ag, a3 int32
	var ah, a4, ai, a5, aj, a6, ak, q, a7, a8, a9, ba, cu, bb, cv, cw int32
	var cx, cy, cz, cA, cB, cC, al, f, bc, cD, cE, s, C, cF, cG, cH int32
	var cI, cJ, bd, am, an, ao, be, bf, bg, ap, bh, aq, cK, cL, cM, cN int32
	var cO, cP, ar, cQ, cR, cS, D int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, bi, bj, dd int64
	_, _ = cy, cA
	h = 0
	bk = m.G0
	t = bk - 16
	m.G0 = t
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bl != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn11754(m, 32, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = E
	if E == 0 {
		D = h
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bo = Fn8534(m, bn, E, 32, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 < bo {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn11758(m, bq, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	D = h
d:
	m.G0 = t + 16
	m.StepsLeft = b
	return D
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = as
	bs = m.G0
	d = bs - 176
	m.G0 = d
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bt == as {
		s = h
		C = h
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	g = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if g == 0 {
		f = h
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bv != 0 {
		f = h
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	m.StepsLeft = b - 1
	au = Fn11754(m, at<<10, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = au
	if au == 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = at
	by = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if by != 0 {
		f = h
		goto b
	}
	H = l0 + 184
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+28))
	ax = aw << 10
	u = *(*int32)(unsafe.Add(a, uint32(av)+24))
	m.StepsLeft = b - 1
	I = Fn11754(m, ax+u<<11, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I == 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = u
	ay = I + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ay + u<<10
	v = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cT = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(v)+16))
	cV = *(*int64)(unsafe.Add(a, uint32(v)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = cW
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = cV
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = cU
	bB = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+161)) = uint8(bB)
	i = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bD = Fn8448(m, g, bC, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 1 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bF = Fn8454(m, g, d+128, 34)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 1 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bH = Fn8459(m, g, d, 128)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		f = i
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
	w = d + 96
	c1 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c4
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+32))
	aA = 0
	bK = m.G0
	e = bK - 80
	m.G0 = e
	aB = l0 + 176
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(aA)
	j = d + 32
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dc
	if bJ == 4 {
		goto k
	}
	J = 5317
l:
	if aD != 0 {
		goto m
	}
n:
	if aC == 0 {
		goto o
	}
	L = 0
	aH = aC
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	bR = Fn10048(m, g, az, J, e, bQ+L)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto q
	}
	N = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	bU = bT + N
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bU)
	aI = aH - N
	if aI != 0 {
		L = L + 1024
		aH = aI
		goto p
	}
	x = N
f:
	m.StepsLeft = b - 1
	Fn6420(m, e, 66)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.G0 = e + 80
	if x == 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bW = Fn10059(m, l0, g, l0+160, l0+168)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	bY = Fn10031(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		f = i
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	b4 = Fn8448(m, g, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 1 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	b6 = Fn8454(m, g, b0, b2)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 1 {
		f = i
		goto b
	}
	aJ = l0 + 48
	m.StepsLeft = b - 1
	b8 = Fn8459(m, g, aJ, 64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 1 {
		f = i
		goto b
	}
	y = 0
	ca = m.G0
	c = ca - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	O = *(*int32)(unsafe.Add(a, uint32(z)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	r = *(*int32)(unsafe.Add(a, uint32(z)+48))
	m.StepsLeft = b - 1
	A = Fn11754(m, r, 9059171, y)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if A == 0 {
		al = y
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	B = c + 8
	m.StepsLeft = b - 1
	ce = Fn6705(m, B, A, r)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cg = Fn6712(m, B, l0+16, 32)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ci = Fn6712(m, B, l0+112, 32)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ck = Fn6712(m, B, aJ, 64)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto c
	}
	if cd == 4 {
		goto r
	}
	P = 5307
s:
	if aK != 0 {
		goto t
	}
u:
	if O != 0 {
		goto v
	}
w:
	a9 = c + 8
	ba = c + 36
	if ba == 0 {
		goto x
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu
	bb = 1
y:
	if bb == 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cv != r {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn11760(m, cw, r, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = A
	m.StepsLeft = b - 1
	cy = Fn6709(m, a9)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	al = 1
h:
	m.G0 = c + 48
	f = al
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bc == 0 {
		s = f
		C = g
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+156)))
	if cD&2 != 0 {
		s = f
		C = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn11760(m, bc, 32, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	s = f
	C = g
e:
	m.StepsLeft = b - 1
	Fn8447(m, C)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, d+128, 34)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, d, 128)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.G0 = d + 176
	if F == 0 {
		goto z
	}
	if s == 0 {
		ar = h
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+48))
	am = 0
	if bd == am {
		aq = am
		goto j
	}
	an = cI
	ao = F
	be = bd
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bf == bg {
		goto B
	}
	aq = bf - bg
j:
	if aq == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10056(m, l0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8403162)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	m.StepsLeft = b - 1
	Fn11752(m, 57, 158, 8775856, t)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = h
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	m.StepsLeft = b - 1
	Fn11760(m, F, cR, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS == 0 {
		D = ar
		goto d
	}
a:
	m.StepsLeft = b
	return 0
k:
	J = 5316
	goto l
m:
	aE = aD
	K = aA
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	bM = Fn10048(m, g, az, J, e, bL+K)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto E
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	aF = 1
	bP = bO + aF
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bP)
	aG = aE - aF
	if aG != 0 {
		aE = aG
		K = K + 1024
		goto D
	}
	goto n
E:
	x = 0
	goto f
o:
	x = 1
	goto f
q:
	x = 0
	goto f
c:
	m.StepsLeft = b - 1
	cA = Fn6709(m, c+8)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11760(m, A, r, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	al = y
	goto h
r:
	P = 5306
	goto s
t:
	Q = 0
	aL = aK
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	cn = m.T0[P].(func(*base.Module, int32, int32) int32)(m, cm+Q, c+8)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto c
	}
	aM = aL - 1
	if aM != 0 {
		Q = Q + 1024
		aL = aM
		goto F
	}
	goto u
v:
	R = 0
	aN = O
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	cq = m.T0[P].(func(*base.Module, int32, int32) int32)(m, cp+R, c+8)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto c
	}
	aO = aN - 1
	if aO != 0 {
		R = R + 1024
		aN = aO
		goto G
	}
	aP = 0
	S = cb
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = -32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cs = Fn6700(m, c+8, 13, c+40)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto c
	}
	k = 4096
	l = T + S
	aQ = 32
	U = *(*int32)(unsafe.Add(a, uint32(l+aQ)))
	aR = k - U
	n = 8384514
	o = 31
	V = aR & (U - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	p = -1
	aS = V ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aS
	W = *(*int32)(unsafe.Add(a, uint32(l+36)))
	aT = k - W
	X = aT & (W - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aU = X ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aU
	Y = *(*int32)(unsafe.Add(a, uint32(l+40)))
	aV = k - Y
	Z = aV & (Y - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	aW = Z ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	aa = *(*int32)(unsafe.Add(a, uint32(l+44)))
	aX = k - aa
	ab = aX & (aa - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	aY = ab ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY
	ac = *(*int32)(unsafe.Add(a, uint32(l+48)))
	aZ = k - ac
	ad = aZ & (ac - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad
	a0 = ad ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	ae = *(*int32)(unsafe.Add(a, uint32(l+52)))
	a1 = k - ae
	af = a1 & (ae - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	a2 = af ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	ag = *(*int32)(unsafe.Add(a, uint32(l+56)))
	a3 = k - ag
	ah = a3 & (ag - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	a4 = ah ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a4
	ai = *(*int32)(unsafe.Add(a, uint32(l+60)))
	a5 = k - ai
	aj = a5 & (ai - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	a6 = aj ^ p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = 8384513
	bi = base.I64_extend_i32_u(aZ&a0 | ad&(q-ac))
	*(*int64)(unsafe.Add(a, uint32(ak))) = base.I64_extend_i32_u(aR&aS|V&(q-U)) | base.I64_extend_i32_u(aT&aU|X&(q-W))<<13 | base.I64_extend_i32_u(aV&aW|Z&(q-Y))<<26 | base.I64_extend_i32_u(aX&aY|ab&(q-aa))<<39 | bi<<52
	bj = base.I64_extend_i32_u(a1&a2|af&(q-ae))<<1 | int64(uint64(bi)>>12) | base.I64_extend_i32_u(a3&a4|ah&(q-ag))<<14 | base.I64_extend_i32_u(a5&a6|aj&(q-ai))<<27
	*(*uint32)(unsafe.Add(a, uint32(ak)+8)) = uint32(bj)
	dd = int64(uint64(bj) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(ak)+12)) = uint8(dd)
	a7 = T + aQ
	if uint32(a7) < 992 {
		T = a7
		goto I
	}
	a8 = aP + 1
	if a8 != O {
		aP = a8
		S = S + 1024
		goto H
	}
	goto w
x:
	bb = 0
	goto y
z:
	D = s
	goto d
B:
	ap = 1
	bh = be - ap
	if bh != 0 {
		an = an + ap
		ao = ao + ap
		be = bh
		goto A
	}
	aq = am
	goto j
C:
	ar = 1
	goto i
}
func Fn10617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, bS, F, ez, eA, c, eB, ar, as, W, bT, eC, r, eD, G int32
	var bU, bV, bW, H, X, bX, n, eE, s, g, bY, bZ, t, at, Y, u int32
	var eF, f, eG, I, Z, b0, b1, au, av, b2, b3, o, b4, eH, i, eI int32
	var J, eJ, b5, eK, b6, b7, aw, b8, eL, eM, eN, b9, eO, eP, ax, v int32
	var ca, aa, ab, ay, cb, az, aA, k, aB, aC, p, aD, aE, cc, aF, aG int32
	var cd, aH, ce, aI, aJ, cf, eQ, cg, ch, eR, j, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, ci, e2, e3, cj, e4, e5, e6, e7, e8, w, aK int32
	var K, L, ck, cl, ac, aL, aM, N, cm, cn, co, aN, aO, cp, x, aP int32
	var aQ, cq, cr, aR, cs, aS, ct, aT, cu, aU, cv, cw, cx, cy, cz, cA int32
	var e9, aV, aW, cB, ad, ae, cC, af, fa, ag, fb, fc, fd, cD, cE, cF int32
	var aX, aY, cG, fe, y, aZ, O, P, cH, cI, ah, a0, a1, Q, cJ, cK int32
	var cL, a2, a3, cM, z, a4, a5, cN, cO, a6, cP, a7, cQ, a8, cR, a9 int32
	var cS, cT, cU, cV, cW, ba, cX, ff, cY, ai, cZ, bb, c0, c1, bc, c2 int32
	var c3, c4, c5, c6, fg, c7, bd, c8, R, be, aj, c9, bf, da, db, ak int32
	var bg, dc, bh, dd, de, df, bi, dg, fh, fi, A, bj, S, T, dh, di int32
	var al, bk, bl, U, dj, dk, dl, bm, bn, dm, B, bo, bp, dn, do, bq int32
	var dp, br, dq, bs, dr, bt, ds, dt, du, dv, dw, fj, dx, fk, dy, fl int32
	var bu, dz, bv, am, dA, fm, fn, bw, dB, dC, bx, dD, dE, dF, dG, dH int32
	var by, dI, fo, dJ, fp, C, bz, D, bA, dK, dL, dM, an, bB, bC, fq int32
	var V, dN, dO, dP, dQ, bD, bE, dR, ao, dS, bF, dT, bG, dU, bH, dV int32
	var dW, dX, bI, bJ, dY, bK, dZ, d0, bL, d1, d2, d3, d4, d5, ap, d6 int32
	var fr, fs, aq, d7, d8, d9, ea, eb, ft, l, fu, ec, ed, ee, ef, eg int32
	var eh, ei, ej, bM, ek, el, fv, fw, q, fx, fy, fz, fA, fB, fC, fD int32
	var em, fE, fF, en, fG, fH, fI, fJ, fK, bN, bO, bP, eo, ep, eq, bQ int32
	var er, bR, e, fL, fM, es, fN, fO, E int32
	var fP, fQ, et, fR, fS, eu, fT, fU, ev, fV, fW, ew, ex, ey int64
	_ = ft
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	bS = *(*int32)(unsafe.Add(b, uint32(l0)+576))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	ez = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	eA = m.G0
	c = eA - 1264
	m.G0 = c
	eB = *(*int32)(unsafe.Add(b, uint32(h)+144))
	if eB == d {
		goto l
	}
	if bS != 0 {
		goto m
	}
	if ez != 0 {
		goto n
	}
	if l3 != 0 {
		G = l3
		bU = l4
		goto f
	}
	E = 0
d:
	m.G0 = c + 1264
	m.StepsLeft = a
	return E
l:
	E = 0
	goto d
g:
	n = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eE = *(*int32)(unsafe.Add(b, uint32(n)+12))
	s = *(*int32)(unsafe.Add(b, uint32(n)+28))
	g = *(*int32)(unsafe.Add(b, uint32(n)+24))
	bY = g * s
	bZ = g + s
	t = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if t == 95232 {
		goto o
	}
	at = 128
p:
	Y = at * g
	m.StepsLeft = a - 1
	u = Fn11754(m, (s+g<<1+bY+bZ)<<10+Y+1024, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if u != 0 {
		goto q
	}
	es = d
r:
	if H == l3 {
		goto e
	}
	if H != c {
		goto s
	}
	m.StepsLeft = a - 1
	Fn6420(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
e:
	E = es
	goto d
m:
	H = l3
	X = l4
	bX = 0
	goto g
f:
	if G != c {
		goto t
	}
	bV = 0
u:
	if G != l3 {
		goto v
	}
	bW = 0
w:
	H = G
	X = bU
	bX = bW
	goto g
n:
	ar = 0
	if 255 < uint32(F) {
		E = ar
		goto d
	}
	as = F + 2
	W = as + l4
	if uint32(W) < uint32(as) {
		E = ar
		goto d
	}
	if 1025 <= uint32(W) {
		goto x
	}
	r = c
y:
	*(*uint8)(unsafe.Add(b, uint32(r)+1)) = uint8(F)
	eD = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(eD)
	if F != 0 {
		goto z
	}
A:
	if l4 != 0 {
		goto B
	}
C:
	G = r
	bU = W
	goto f
x:
	m.StepsLeft = a - 1
	bT = Fn11754(m, W, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bT == 0 {
		E = ar
		goto d
	}
	r = bT
	goto y
a:
	m.StepsLeft = a
	return 0
z:
	base.MemoryCopy(m, r+2, l0+8, F)
	goto A
B:
	base.MemoryCopy(m, r+as, l3, l4)
	goto C
t:
	bV = G
	goto u
v:
	bW = bV
	goto w
o:
	at = 192
	goto p
q:
	m.StepsLeft = a - 1
	f = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+1260)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+1256)) = g
	I = eE >> 2
	*(*int32)(unsafe.Add(b, uint32(c)+1240)) = I
	*(*int32)(unsafe.Add(b, uint32(c)+1232)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+1224)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+1248)) = g
	Z = u + Y
	b0 = 1024
	b1 = Z + b0
	*(*int32)(unsafe.Add(b, uint32(c)+1252)) = b1
	au = 10
	av = b1 + bY<<(uint(au)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+1228)) = av
	b2 = g << (uint(au) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+1220)) = av + b2
	b3 = av + bZ<<(uint(au)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+1244)) = b3
	*(*int32)(unsafe.Add(b, uint32(c)+1236)) = c + b0
	o = c + 1220
	b4 = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eH = m.G0
	i = eH - 16
	m.G0 = i
	eI = *(*int32)(unsafe.Add(b, uint32(b4)+16))
	if l2 < 0 {
		j = d
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if uint32(l2) < uint32(J) {
		j = d
		goto c
	}
	if J != 0 {
		goto D
	}
E:
	b5 = l2 - J
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = b5
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = l1 + J
	eK = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if eK != 0 {
		goto F
	}
	ax = b5
G:
	v = *(*int32)(unsafe.Add(b, uint32(b4)+40))
	if uint32(ax) < uint32(v) {
		j = d
		goto c
	}
	ca = ax - v
	aa = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if uint32(ca) < uint32(aa) {
		j = d
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(b, uint32(i)+8))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = ca - aa
	cb = v + ay
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = cb + aa
	az = 0
	aA = aa << 10
	if base.B2i32(ab == az)|base.B2i32(aA == az) == az {
		goto H
	}
I:
	k = 0
	aB = ab
	aC = cb
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if base.B2i32(uint32(p) < uint32(k))|base.B2i32(uint32(v) < uint32(p)) != 0 {
		j = d
		goto c
	}
	if uint32(k) < uint32(p) {
		goto K
	}
	aH = k
L:
	ce = aB + 1024
	if uint32(ce) < uint32(aA+ab) {
		k = aH
		aB = ce
		aC = aC + 1
		goto J
	}
	if uint32(v) <= uint32(aH) {
		goto h
	}
	if uint32(p) < uint32(k) {
		goto M
	}
	aI = p
N:
	aJ = ay + aI
	cf = v - aI
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eQ == 0 {
		goto P
	}
	j = d
c:
	m.G0 = i + 16
	if j == 0 {
		e = d
		goto b
	}
	eS = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	eT = Fn10045(m, f, eS, h+16, c+1252)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 0 {
		e = d
		goto b
	}
	if bS != 0 {
		goto Q
	}
	eV = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	eW = Fn8448(m, f, eV, 0)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	eY = Fn8454(m, f, h+48, 64)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	e0 = Fn8454(m, f, H, X)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		e = d
		goto b
	}
	ci = c + 1152
	m.StepsLeft = a - 1
	e2 = Fn8459(m, f, ci, 64)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		e = d
		goto b
	}
	cj = ci
R:
	e4 = *(*int32)(unsafe.Add(b, uint32(h)+12))
	e5 = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	e6 = Fn10049(m, Z, c+1024, I, f, e4, e5)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		e = d
		goto b
	}
	e8 = m.G0
	w = e8 - 16
	aK = 256
	K = 1
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(uint32(aK) >> 1)
	if 0 < K {
		goto T
	}
U:
	cy = K << 1
	if cy < 256 {
		aK = L
		K = cy
		goto S
	}
	cz = *(*int32)(unsafe.Add(b, uint32(h)+164))
	if cz != 0 {
		goto V
	}
W:
	aX = b2 + b3
	if g != 0 {
		goto X
	}
Y:
	c5 = *(*int32)(unsafe.Add(b, uint32(c)+1224))
	if c5 == 0 {
		goto Z
	}
	c6 = 0
	fg = *(*int32)(unsafe.Add(b, uint32(c)+1220))
	c7 = c6
	bd = fg
	c8 = c6
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = c7
	be = 0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(be+bd)))
	c9 = 31
	bf = (4190208 - aj | aj) >> (uint(c9) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = bf
	da = -1
	db = bf ^ da
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = db
	ak = aj&db | bf&(8380417-aj)
	bg = (R - ak ^ ak | (R ^ ak) ^ R) >> (uint(c9) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = bg
	dc = bg ^ da
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = dc
	bh = dc&R | ak&bg
	dd = be + 4
	if dd != 1024 {
		R = bh
		be = dd
		goto ab
	}
	de = c8 + 1
	if de != c5 {
		c7 = bh
		bd = bd + 1024
		c8 = de
		goto aa
	}
	df = 0
	bi = df
	dg = df
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fh = *(*int32)(unsafe.Add(b, uint32(c)+1220))
	fi = m.G0
	A = fi - 16
	bj = 256
	S = 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(uint32(bj) >> 1)
	if 0 < S {
		goto ae
	}
af:
	dv = S << 1
	if dv < 256 {
		bj = T
		S = dv
		goto ad
	}
	dw = dg + 1
	fj = *(*int32)(unsafe.Add(b, uint32(c)+1224))
	if uint32(dw) < uint32(fj) {
		bi = bi + 1024
		dg = dw
		goto ac
	}
	dx = bh
ag:
	m.StepsLeft = a - 1
	Fn10053(m, c+1252, c+1220, c+1244)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(b, uint32(c)+1248))
	if dy == 0 {
		goto i
	}
	fl = *(*int32)(unsafe.Add(b, uint32(c)+1244))
	bu = aX
	dz = 0
	bv = fl
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dA = am + bv
	fm = *(*int32)(unsafe.Add(b, uint32(dA)))
	fn = *(*int32)(unsafe.Add(b, uint32(bu+am)))
	bw = fm - fn
	dB = bw + 8380417
	dC = -1
	bx = bw & (dB ^ dC) >> 31
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = bx
	dD = bx ^ dC
	*(*int32)(unsafe.Add(b, uint32(c)+1088)) = dD
	*(*int32)(unsafe.Add(b, uint32(dA))) = dD&bw | dB&bx
	dE = am + 4
	if dE != 1024 {
		am = dE
		goto ai
	}
	dF = 1024
	dG = dz + 1
	if dG != dy {
		bu = bu + dF
		dz = dG
		bv = bv + dF
		goto ah
	}
	dH = 0
	by = dH
	dI = dH
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = *(*int32)(unsafe.Add(b, uint32(c)+1244))
	dJ = fo + by
	fp = m.G0
	C = fp - 16
	bz = 256
	D = 1
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(uint32(bz) >> 1)
	if bA != 0 {
		goto al
	}
	bI = D << 1
am:
	if bI < 256 {
		bz = bA
		D = bI
		goto ak
	}
	bJ = 0
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = dJ + bJ
	ey = int64(*(*uint32)(unsafe.Add(b, uint32(dY))))
	bK = base.I32_wrap_i64(int64(uint64(ey*8395782&4294967294*8380417+ey*41978) >> 32))
	dZ = bK - 8380417
	d0 = -1
	bL = dZ & (bK ^ d0) >> 31
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = bL
	d1 = bL ^ d0
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = d1
	*(*int32)(unsafe.Add(b, uint32(dY))) = dZ&d1 | bK&bL
	d2 = bJ + 4
	if d2 != 1024 {
		bJ = d2
		goto an
	}
	d3 = dI + 1
	d4 = *(*int32)(unsafe.Add(b, uint32(c)+1248))
	if uint32(d3) < uint32(d4) {
		by = by + 1024
		dI = d3
		goto aj
	}
	if d4 == 0 {
		goto i
	}
	d5 = 0
	ap = d5
	d6 = d5
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fr = *(*int32)(unsafe.Add(b, uint32(c)+1228))
	fs = *(*int32)(unsafe.Add(b, uint32(c)+1244))
	aq = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d7 = aq + (fs + ap)
	d8 = *(*int32)(unsafe.Add(b, uint32(d7)))
	d9 = d8 + 127
	ea = int32(uint32(d9) >> 7)
	if uint32(d9) <= 8285311 {
		goto aq
	}
	eb = 0
ar:
	ft = base.B2i32(t == 261888)
	if t == 261888 {
		goto as
	}
	l = eb
at:
	fu = *(*int32)(unsafe.Add(b, uint32(aq+(fr+ap))))
	if fu != 0 {
		goto au
	}
	ej = l
av:
	bM = ej
j:
	*(*int32)(unsafe.Add(b, uint32(d7))) = bM
	ek = aq + 4
	if ek != 1024 {
		aq = ek
		goto ap
	}
	el = d6 + 1
	fv = *(*int32)(unsafe.Add(b, uint32(c)+1248))
	if uint32(el) < uint32(fv) {
		ap = ap + 1024
		d6 = el
		goto ao
	}
i:
	m.StepsLeft = a - 1
	Fn10042(m, c+1244, t, u, Y)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	q = 0
	fx = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	fy = Fn8448(m, f, fx, q)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 0 {
		e = q
		goto b
	}
	m.StepsLeft = a - 1
	fA = Fn8454(m, f, cj, 64)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		e = q
		goto b
	}
	m.StepsLeft = a - 1
	fC = Fn8454(m, f, u, Y)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		e = q
		goto b
	}
	em = 0
	m.StepsLeft = a - 1
	fE = Fn8454(m, f, em, em)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE == 0 {
		e = q
		goto b
	}
	en = c + 1088
	m.StepsLeft = a - 1
	fG = Fn8459(m, f, en, I)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		e = q
		goto b
	}
	fI = *(*int32)(unsafe.Add(b, uint32(n)+16))
	fJ = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if uint32(fI-fJ) <= uint32(dx) {
		e = q
		goto b
	}
	fK = *(*int32)(unsafe.Add(b, uint32(c)+1236))
	bN = 0
	if I == bN {
		bR = bN
		goto k
	}
	bO = en
	bP = fK
	eo = I
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = int32(*(*uint8)(unsafe.Add(b, uint32(bO))))
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	if ep == eq {
		goto ax
	}
	bR = ep - eq
k:
	e = base.B2i32(bR == 0)
b:
	m.StepsLeft = a - 1
	Fn11758(m, u, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, f)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	es = e
	goto r
D:
	eJ = *(*int32)(unsafe.Add(b, uint32(o)+16))
	base.MemoryCopy(m, eJ, l1, J)
	goto E
F:
	if eI == 524288 {
		goto ay
	}
	b6 = 5313
az:
	b7 = 0
	aw = b7
	b8 = b7
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eL = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	eM = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, eL+aw, i+8)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != 0 {
		goto aB
	}
	j = d
	goto c
ay:
	b6 = 5312
	goto az
aC:
	eP = *(*int32)(unsafe.Add(b, uint32(i)+12))
	ax = eP
	goto G
aB:
	b9 = b8 + 1
	eO = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if uint32(b9) < uint32(eO) {
		aw = aw + 1024
		b8 = b9
		goto aA
	}
	goto aC
H:
	base.MemoryFill(m, ab, int32(0), aA)
	goto I
K:
	aD = -1
	aE = k + ay
	cc = p - k
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if base.B2i32(aF <= aD)&base.B2i32(0 <= aD) != 0 {
		j = d
		goto c
	}
	aG = 1
	*(*int32)(unsafe.Add(b, uint32(aB+aF<<2))) = aG
	cd = cc - aG
	if cd != 0 {
		aD = aF
		aE = aE + aG
		cc = cd
		goto aD
	}
	aH = p
	goto L
h:
	eR = *(*int32)(unsafe.Add(b, uint32(i)+12))
	j = base.B2i32(eR == 0)
	goto c
M:
	aI = k
	goto N
P:
	cg = 1
	ch = cf - cg
	if ch != 0 {
		aJ = aJ + cg
		cf = ch
		goto O
	}
	goto h
Q:
	if X == 64 {
		cj = H
		goto R
	}
	e = d
	goto b
T:
	ck = 2
	cl = 0
	ac = cl
	aL = Z
	aM = cl
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L != 0 {
		goto aF
	}
aG:
	cx = aM + 1
	if cx != K {
		ac = ac + aK&510
		aL = aL + L<<3
		aM = cx
		goto aE
	}
	goto U
aF:
	fP = int64(*(*uint32)(unsafe.Add(b, uint32(K<<(uint(ck)%32)+10914528+aM<<2))))
	N = aL
	cm = ac
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = *(*int32)(unsafe.Add(b, uint32(N)))
	co = N + L<<(uint(ck)%32)
	fQ = int64(*(*uint32)(unsafe.Add(b, uint32(co))))
	et = fQ * fP
	aN = base.I32_wrap_i64(int64(uint64(et*4236238847&4294967295*8380417+et) >> 32))
	aO = 8380417
	cp = aN - aO
	x = -1
	aP = 31
	aQ = cp & (aN ^ x) >> (uint(aP) % 32)
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = aQ
	cq = aQ ^ x
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = cq
	cr = cp&cq | aN&aQ
	aR = cn + cr
	cs = aR - aO
	aS = cs & (aR ^ x) >> (uint(aP) % 32)
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = aS
	ct = aS ^ x
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = ct
	*(*int32)(unsafe.Add(b, uint32(N))) = ct&cs | aR&aS
	aT = cn - cr
	cu = aT + aO
	aU = aT & (cu ^ x) >> (uint(aP) % 32)
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = aU
	cv = aU ^ x
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = cv
	*(*int32)(unsafe.Add(b, uint32(co))) = cv&aT | cu&aU
	cw = cm + 1
	if uint32(cw) < uint32(L+ac) {
		N = N + 4
		cm = cw
		goto aH
	}
	goto aG
V:
	cA = s << 10
	e9 = *(*int32)(unsafe.Add(b, uint32(h)+160))
	aV = u + (g*(at|cA+2048) + cA)
	aW = e9
	cB = 0
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 0
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = aV + ad
	cC = 1024
	af = ad + aW
	fa = *(*int32)(unsafe.Add(b, uint32(af)))
	ag = 13
	*(*int32)(unsafe.Add(b, uint32(ae+cC))) = fa << (uint(ag) % 32)
	fb = *(*int32)(unsafe.Add(b, uint32(af+4)))
	*(*int32)(unsafe.Add(b, uint32(ae+1028))) = fb << (uint(ag) % 32)
	fc = *(*int32)(unsafe.Add(b, uint32(af+8)))
	*(*int32)(unsafe.Add(b, uint32(ae+1032))) = fc << (uint(ag) % 32)
	fd = *(*int32)(unsafe.Add(b, uint32(af+12)))
	*(*int32)(unsafe.Add(b, uint32(ae+1036))) = fd << (uint(ag) % 32)
	cD = ad + 16
	if cD != cC {
		ad = cD
		goto aJ
	}
	cE = 1024
	cF = cB + 1
	if cF != cz {
		aV = aV + cE
		aW = aW + cE
		cB = cF
		goto aI
	}
	goto W
X:
	aY = aX
	cG = g
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fe = m.G0
	y = fe - 16
	aZ = 256
	O = 1
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(uint32(aZ) >> 1)
	if 0 < O {
		goto aM
	}
aN:
	cV = O << 1
	if cV < 256 {
		aZ = P
		O = cV
		goto aL
	}
	cW = cG - 1
	if cW != 0 {
		aY = aY + 1024
		cG = cW
		goto aK
	}
	ba = aX
	cX = g
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ff = m.G0
	cY = ff - 16
	ai = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int64(*(*uint32)(unsafe.Add(b, uint32(Z+ai))))
	cZ = ba + ai
	fU = int64(*(*uint32)(unsafe.Add(b, uint32(cZ))))
	ev = fT * fU
	bb = base.I32_wrap_i64(int64(uint64(ev*4236238847&4294967295*8380417+ev) >> 32))
	c0 = bb - 8380417
	c1 = -1
	bc = c0 & (bb ^ c1) >> 31
	*(*int32)(unsafe.Add(b, uint32(cY)+8)) = bc
	c2 = bc ^ c1
	*(*int32)(unsafe.Add(b, uint32(cY)+12)) = c2
	*(*int32)(unsafe.Add(b, uint32(cZ))) = c0&c2 | bb&bc
	c3 = ai + 4
	if c3 != 1024 {
		ai = c3
		goto aP
	}
	c4 = cX - 1
	if c4 != 0 {
		ba = ba + 1024
		cX = c4
		goto aO
	}
	goto Y
aM:
	cH = 2
	cI = 0
	ah = cI
	a0 = aY
	a1 = cI
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P != 0 {
		goto aR
	}
aS:
	cU = a1 + 1
	if cU != O {
		ah = ah + aZ&510
		a0 = a0 + P<<3
		a1 = cU
		goto aQ
	}
	goto aN
aR:
	fR = int64(*(*uint32)(unsafe.Add(b, uint32(O<<(uint(cH)%32)+10914528+a1<<2))))
	Q = a0
	cJ = ah
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = *(*int32)(unsafe.Add(b, uint32(Q)))
	cL = Q + P<<(uint(cH)%32)
	fS = int64(*(*uint32)(unsafe.Add(b, uint32(cL))))
	eu = fS * fR
	a2 = base.I32_wrap_i64(int64(uint64(eu*4236238847&4294967295*8380417+eu) >> 32))
	a3 = 8380417
	cM = a2 - a3
	z = -1
	a4 = 31
	a5 = cM & (a2 ^ z) >> (uint(a4) % 32)
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = a5
	cN = a5 ^ z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = cN
	cO = cM&cN | a2&a5
	a6 = cK + cO
	cP = a6 - a3
	a7 = cP & (a6 ^ z) >> (uint(a4) % 32)
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = a7
	cQ = a7 ^ z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = cQ
	*(*int32)(unsafe.Add(b, uint32(Q))) = cQ&cP | a6&a7
	a8 = cK - cO
	cR = a8 + a3
	a9 = a8 & (cR ^ z) >> (uint(a4) % 32)
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = a9
	cS = a9 ^ z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = cS
	*(*int32)(unsafe.Add(b, uint32(cL))) = cS&a8 | cR&a9
	cT = cJ + 1
	if uint32(cT) < uint32(P+ah) {
		Q = Q + 4
		cJ = cT
		goto aT
	}
	goto aS
Z:
	dx = 0
	goto ag
ae:
	dh = 2
	di = 0
	al = di
	bk = fh + bi
	bl = di
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T != 0 {
		goto aV
	}
aW:
	du = bl + 1
	if du != S {
		al = al + bj&510
		bk = bk + T<<3
		bl = du
		goto aU
	}
	goto af
aV:
	fV = int64(*(*uint32)(unsafe.Add(b, uint32(S<<(uint(dh)%32)+10914528+bl<<2))))
	U = bk
	dj = al
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = *(*int32)(unsafe.Add(b, uint32(U)))
	dl = U + T<<(uint(dh)%32)
	fW = int64(*(*uint32)(unsafe.Add(b, uint32(dl))))
	ew = fW * fV
	bm = base.I32_wrap_i64(int64(uint64(ew*4236238847&4294967295*8380417+ew) >> 32))
	bn = 8380417
	dm = bm - bn
	B = -1
	bo = 31
	bp = dm & (bm ^ B) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = bp
	dn = bp ^ B
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = dn
	do = dm&dn | bm&bp
	bq = dk + do
	dp = bq - bn
	br = dp & (bq ^ B) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = br
	dq = br ^ B
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = dq
	*(*int32)(unsafe.Add(b, uint32(U))) = dq&dp | bq&br
	bs = dk - do
	dr = bs + bn
	bt = bs & (dr ^ B) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = bt
	ds = bt ^ B
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = ds
	*(*int32)(unsafe.Add(b, uint32(dl))) = ds&bs | dr&bt
	dt = dj + 1
	if uint32(dt) < uint32(T+al) {
		U = U + 4
		dj = dt
		goto aX
	}
	goto aW
al:
	dK = 2
	dL = D << 1
	dM = 0
	an = dM
	bB = dJ
	bC = dM
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fq = *(*int32)(unsafe.Add(b, uint32(bz&510<<(uint(dK)%32)+10914528+(bC^-1)<<2)))
	V = bB
	dN = an
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dO = V + D<<(uint(dK)%32)
	dP = *(*int32)(unsafe.Add(b, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(b, uint32(V)))
	bD = dP + dQ
	bE = 8380417
	dR = bD - bE
	ao = -1
	dS = 31
	bF = dR & (bD ^ ao) >> (uint(dS) % 32)
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = bF
	dT = bF ^ ao
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = dT
	*(*int32)(unsafe.Add(b, uint32(V))) = dT&dR | bF&bD
	ex = base.I64_extend_i32_u(dQ-dP+bE) * base.I64_extend_i32_u(8380417-fq)
	bG = base.I32_wrap_i64(int64(uint64(ex*4236238847&4294967295*8380417+ex) >> 32))
	dU = bG - bE
	bH = dU & (bG ^ ao) >> (uint(dS) % 32)
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = bH
	dV = bH ^ ao
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = dV
	*(*int32)(unsafe.Add(b, uint32(dO))) = dV&dU | bH&bG
	dW = dN + 1
	if dW < D+an {
		V = V + 4
		dN = dW
		goto aZ
	}
	dX = bC + 1
	if dX != bA {
		an = an + dL
		bB = bB + D<<3
		bC = dX
		goto aY
	}
	bI = dL
	goto am
aq:
	eb = int32(uint32(ea*11275+8388608) >> 24)
	goto ar
as:
	l = int32(uint32(ea*1025+2097152)>>22) & 15
	goto at
au:
	ec = 1
	ed = d8 - l*t<<(uint(ec)%32)
	if 4190208 < ed {
		goto a0
	}
	ee = 0
a1:
	ef = ee + ed
	if ef <= 0 {
		goto a2
	}
	eg = ec
a3:
	if t == 261888 {
		bM = (eg + l) & 15
		goto j
	}
	if l != 43 {
		goto a4
	}
	eh = 0
a5:
	if 0 < ef {
		bM = eh
		goto j
	}
	if l != 0 {
		goto a6
	}
	ei = 43
a7:
	ej = ei
	goto av
a0:
	ee = -8380417
	goto a1
a2:
	eg = 15
	goto a3
a4:
	eh = l + 1
	goto a5
a6:
	ei = l - 1
	goto a7
ax:
	bQ = 1
	er = eo - bQ
	if er != 0 {
		bO = bO + bQ
		bP = bP + bQ
		eo = er
		goto aw
	}
	bR = bN
	goto k
s:
	m.StepsLeft = a - 1
	Fn11760(m, bX, X, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bq, c, br, bs, bt, bu, bv, Q, bw, bx, by, bz, bA, R, S int32
	var ap, aq, ar, p, bB, as, bC, at, T, U, bD, bE, l, n, i, j int32
	var bF, bG, au, bH, V, bI, bJ, W, bK, bL, av, bM, bN, bO, bP, bQ int32
	var q, aw, bR, d, bS, bT, bU, bV, bW, bX, ax, bY, ay, az, bZ, b0 int32
	var aA, b1, D, b2, aB, b3, aC, h, b4, b5, aD, s, X, b6, b7, b8 int32
	var o, aE, b9, aF, aG, ca, aH, cb, cc, aI, aJ, cd, aK, ce, Y, f int32
	var cf, aL, t, Z, cg, ch, ci, e, cj, ck, cl, cm, cn, co, cp, cq int32
	var aM, cr, aN, cs, ct, aO, cu, E, cv, aP, cw, aQ, cx, cy, aa, cz int32
	var cA, cB, aR, cC, cD, aS, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var aT, aU, F, cO, cP, cQ, cR, cS, aV, cT, aW, cU, ab, aX, ac, cV int32
	var aY, aZ, cW, a0, G, r, a1, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, ad, a2, ae, c9, a3, a4, da, a5, H, db, dc, af, dd int32
	var a6, ag, ah, de, a7, df, a8, dg, ai, aj, dh, di, dj, dk, dl, dm int32
	var ak, al, a9, dn, do, I, dp, u, dq, dr, ds, ba, dt, J, du, dv int32
	var dw, dx, dy, dz, bb, dA, v, w, dB, bc, dC, dD, dE, dF, dG, dH int32
	var dI, K, dJ, dK, am, dL, dM, dN, dO, bd, dP, x, y, dQ, be, dR int32
	var dS, dT, dU, dV, dW, bf, dX, L, dY, an, bg, dZ, z, d0, bh, bi int32
	var N, O, ao, bj, bk, d1, d2, A, d3, d4, d5, d6, bl, d7, B, C int32
	var d8, bm, d9, ea, eb, bn, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, k, eo, ep, eq, er, bo, es, bp, et, P int32
	_, _, _, _, _, _, _, _ = cZ, c4, dG, dV, ea, ec, ef, eo
	g = 0
	bq = m.G0
	c = bq - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	m.StepsLeft = b - 1
	bs = Fn728(m, br, 8464171, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		P = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	bu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bu < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn6326(m, 45641732)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bz = Fn6338(m, Q, bx, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz <= 0 {
		goto f
	}
	R = 0
	S = c + 52
	if S == R {
		T = R
		U = g
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if ap != 0 {
		goto D
	}
	p = 0
E:
	if p == 0 {
		T = R
		U = g
		goto h
	}
	if p == 0 {
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	as = bB
G:
	if p == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	at = bC
I:
	T = as
	U = at
h:
	m.StepsLeft = b - 1
	bD = Fn7841(m, 45661732, Q, S, T, U)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+52))
	n = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = c + 48
	if i != 0 {
		goto J
	}
K:
	j = c + 44
	if j != 0 {
		goto L
	}
M:
	if l == 0 {
		goto N
	}
	V = c + 40
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bI != 0 {
		goto O
	}
	if n != 0 {
		goto P
	}
Q:
	q = 0
b:
	if j|V == 0 {
		d = g
		goto i
	}
	m.StepsLeft = b - 1
	aw = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aw != 0 {
		d = aw
		goto i
	}
	ag = 0
	ah = 524303
j:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, a7, 8673656)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, ah, a8, a8)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ai = a7
	aj = ag
k:
	if i != 0 {
		goto R
	}
S:
	if j != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn7818(m, ai)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7695(m, aj)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ak = 0
l:
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	a9 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if do == 10 {
		goto V
	}
	u = al
W:
	m.StepsLeft = b - 1
	Fn4699(m, u)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	ba = u
X:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ba
	dt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dt != 0 {
		goto Y
	}
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dI != 0 {
		goto aa
	}
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bf == 0 {
		goto ac
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = dX
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	an = 0
	if base.B2i32(dY == an)|base.B2i32(L == an) == an {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	k = c
c:
	m.StepsLeft = b - 1
	eo = Fn6327(m, Q)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(k)+48))
	m.StepsLeft = b - 1
	Fn8243(m, eq)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if bo != 0 {
		goto ag
	}
m:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if bp == 0 {
		P = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn8011(m, bp)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	P = k
e:
	m.G0 = P + 128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8639515, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	P = c
	goto e
f:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	k = c
	goto c
D:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq != 0 {
		goto ah
	}
	ar = 0
ai:
	p = ar
	goto E
ah:
	ar = aq + 24
	goto ai
F:
	as = 0
	goto G
H:
	at = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto M
N:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8673656)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 105, au, au)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ak = 0
	goto l
n:
	ag = g
	ah = 113
	goto j
O:
	if n != 0 {
		goto aj
	}
ak:
	W = 0
	m.StepsLeft = b - 1
	bK = Fn11780(m, l, W, W)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		q = W
		goto b
	}
	av = 9059171
	m.StepsLeft = b - 1
	bM = Fn11780(m, l, av, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		q = av
		goto b
	}
	goto n
al:
	m.StepsLeft = b - 1
	bO = Fn11780(m, l, n, -1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		q = n
		goto b
	}
	goto n
aj:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bJ != 0 {
		goto al
	}
	goto ak
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ != 0 {
		q = n
		goto b
	}
	goto Q
i:
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	m.StepsLeft = b - 1
	bU = Fn6581(m, bT)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 21 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if az == 0 {
		goto an
	}
	D = ay + 24
	if D == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = b2
ap:
	if D == 0 {
		goto aq
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aC = b3
ar:
	m.StepsLeft = b - 1
	h = Fn6664(m, az, 45662140, aB, aC)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if h != 0 {
		goto as
	}
at:
	Y = 0
o:
	f = Y
p:
	if f != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	af = Fn11744(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if af < 0 {
		goto aw
	}
	a6 = 8388607
ax:
	if base.B2i32(af&-8388608 == 50331648)|base.B2i32(a6&af == 156) != 0 {
		ai = 0
		aj = d
		goto k
	}
	ag = d
	ah = 114
	goto j
am:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8507155)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 121, ax, ax)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = 0
	goto p
an:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8507155)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 101, aA, aA)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f = 0
	goto p
ao:
	aB = 0
	goto ap
aq:
	aC = 0
	goto ar
as:
	if h == 0 {
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = b5
az:
	if aD <= 0 {
		Y = h
		goto o
	}
	s = g
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	if base.B2i32(h == X)|base.B2i32(s < X) != 0 {
		o = X
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b6 <= s {
		o = 0
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+s<<2)))
	o = b8
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = b9
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if aG != 0 {
		goto aB
	}
aC:
	if aF != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn7991(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aI = 1
aF:
	if aI != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn6276(m, h, 7588)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto at
ay:
	aD = -1
	goto az
aB:
	m.StepsLeft = b - 1
	Fn11758(m, aG, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto aC
aD:
	m.StepsLeft = b - 1
	aH = Fn6307(m, aF)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aH
	if aH == 0 {
		aI = 0
		goto aF
	}
	goto aE
aG:
	aJ = s + 1
	if h == 0 {
		goto aH
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = cd
aI:
	if aJ < aK {
		s = aJ
		goto aA
	}
	Y = h
	goto o
aH:
	aK = -1
	goto aI
au:
	if f == 0 {
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = cf
aK:
	if 0 < aL {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	Fn6276(m, f, 7588)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ab = 0
	if d == ab {
		G = ab
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		G = ab
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	aY = aX - 1
	if aY != 0 {
		goto aN
	}
	a0 = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	G = cV
r:
	if G != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	Fn6261(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ak = 1
	goto l
s:
	m.StepsLeft = b - 1
	Fn6276(m, f, 7588)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto av
aJ:
	aL = -1
	goto aK
aL:
	t = g
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(f == Z)|base.B2i32(t < Z) != 0 {
		e = Z
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg <= t {
		e = 0
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+t<<2)))
	e = ci
t:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	ck = Fn6581(m, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	switch ck - 21 {
	case 0:
		goto aS
	default:
	case 5:
		goto aT
	}
aU:
	aV = t + 1
	if f == 0 {
		goto aV
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = cT
aW:
	if aV < aW {
		t = aV
		goto aR
	}
	goto aM
u:
	if F == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	cQ = Fn11784(m, F, q, i, d, cO, cP)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6276(m, F, 7589)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cQ == 0 {
		goto s
	}
	goto aU
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cA = Fn6581(m, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 26 {
		goto aX
	}
	aU = 0
aY:
	F = aU
	goto u
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cn = Fn6581(m, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 21 {
		goto aZ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aN == 0 {
		goto a0
	}
	E = e + 24
	if E == 0 {
		goto a1
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = cv
a2:
	if E == 0 {
		goto a3
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aQ = cw
a4:
	m.StepsLeft = b - 1
	cx = Fn6664(m, aN, 45662092, aP, aQ)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aa = cx
v:
	F = aa
	goto u
aZ:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8801268)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 121, aM, aM)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aa = 0
	goto v
a0:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8801268)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 101, aO, aO)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aa = 0
	goto v
a1:
	aP = 0
	goto a2
a3:
	aQ = 0
	goto a4
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aR == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	cM = Fn10813(m, cG, 45662092, q, -1, cJ, cK, cL)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = cM
a6:
	aU = aT
	goto aY
a5:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8800348)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 101, aS, aS)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aT = 0
	goto a6
aV:
	aW = -1
	goto aW
aN:
	aZ = aY << 2
	if aZ != 0 {
		goto a7
	}
a8:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cW - 1
	goto aO
a7:
	base.MemoryCopy(m, ac, ac+4, aZ)
	goto a8
aP:
	r = G
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 0
	if base.B2i32(i == a1)|base.B2i32(j == a1) != 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if cX == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if cY != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cZ = Fn6322(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c2 = Fn8483(m, r, c1)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c4 = Fn6323(m)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r
w:
	ad = 0
	if d == ad {
		H = ad
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 0 {
		H = ad
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a3 = a2 - 1
	if a3 != 0 {
		goto ba
	}
	a5 = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	H = c9
x:
	if H != 0 {
		r = H
		goto a9
	}
	goto aQ
d:
	if V != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn7818(m, r)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto w
bc:
	m.StepsLeft = b - 1
	c6 = Fn8476(m, V, r, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		ai = r
		aj = d
		goto k
	}
	goto w
ba:
	a4 = a3 << 2
	if a4 != 0 {
		goto bd
	}
be:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = da - 1
	goto bb
bd:
	base.MemoryCopy(m, ae, ae+4, a4)
	goto be
aw:
	a6 = 2147483647
	goto ax
R:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn8243(m, dh)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto S
T:
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn7818(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto U
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn6276(m, el, 3584)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	k = c
	goto c
bg:
	m.StepsLeft = b - 1
	dr = Fn803(m, I, a9)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == -1 {
		goto bf
	}
	ba = I + 8
	goto X
V:
	I = *(*int32)(unsafe.Add(a, uint32(al)))
	dp = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if dp != 0 {
		goto bg
	}
	u = I + 8
	goto W
Y:
	m.StepsLeft = b - 1
	J = Fn6326(m, 45641732)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	dw = Fn11777(m, J, dv)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dy = Fn6341(m, J, 115, 0, c+104)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy <= 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	w = Fn5030(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bc = w + 16
	if v != 0 {
		goto bh
	}
bi:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(v+bc))) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	dD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn747(m, dD, 8432060, 4, c+88)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
bj:
	m.StepsLeft = b - 1
	dG = Fn6327(m, J)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto Z
g:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bj
bh:
	base.MemoryCopy(m, bc, dA, v)
	goto bi
aa:
	m.StepsLeft = b - 1
	K = Fn6326(m, 45641732)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if K == 0 {
		k = c
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	am = 0
	m.StepsLeft = b - 1
	dL = Fn10819(m, K, dK, am, am, am)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	dN = Fn6341(m, K, 115, 0, c+104)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN <= 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dP = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	x = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b - 1
	y = Fn5030(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	be = y + 16
	if x != 0 {
		goto bk
	}
bl:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(x+be))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y
	dS = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn747(m, dS, 8402261, 4, c+72)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
bm:
	m.StepsLeft = b - 1
	dV = Fn6327(m, K)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto ab
y:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bm
bk:
	base.MemoryCopy(m, be, dP, x)
	goto bl
ac:
	L = -1
	goto ad
ae:
	m.StepsLeft = b - 1
	bg = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bg
	m.StepsLeft = b - 1
	z = Fn6326(m, 45641732)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if z == 0 {
		k = c
		goto c
	}
	bh = 0
	if bh < L {
		goto bn
	}
	bi = bh
bo:
	N = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bi {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ao = 0
	if O == ao {
		A = ao
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if bj == 0 {
		A = ao
		goto A
	}
	bk = bj - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	d1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+bk<<2)))
	A = d2
A:
	if A == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	d3 = Fn11777(m, z, A)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	d5 = Fn6341(m, z, 115, 0, c+20)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 <= 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	C = Fn5030(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bm = C + 16
	if B != 0 {
		goto bq
	}
br:
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+bm))) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	ea = Fn4604(m, bg, N, c+24)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
B:
	bn = 0
	m.StepsLeft = b - 1
	ec = Fn6341(m, z, 1, bn, bn)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7818(m, A)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	N = N + 1
	goto bp
bn:
	bi = L
	goto bo
bs:
	m.StepsLeft = b - 1
	ef = Fn6327(m, z)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn6261(m, eh)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn747(m, ej, 8468323, 10, c+104)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto af
z:
	goto bs
bq:
	base.MemoryCopy(m, bm, d7, B)
	goto br
ag:
	m.StepsLeft = b - 1
	Fn7818(m, bo)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn12253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, O, h, x, y, P, z, Q, A, i, c, j, d, k, B, R int32
	var S, l, C, D, E, n, o, T, U, V, F, p, e, q, f, r int32
	var G, W, X, s, H, I, J, t, u, Y, Z, aa, K, L, g, ab int32
	var ac, ad, v, ae, af, N, ag, ah, ai, aj int32
	_ = ai
	w = 0
	O = m.G0
	h = O - 16
	m.G0 = h
	x = 43
	m.StepsLeft = a - 1
	y = Fn23705(m, l2, x)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if P == x {
		goto f
	}
	z = w
g:
	if z != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	if A != 0 {
		goto i
	}
	E = l1
j:
	n = E
	o = 0
b:
	m.StepsLeft = a - 1
	T = Fn23599(m, o)
	b = m.M
	a = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	V = Fn23599(m, U)
	b = m.M
	a = m.StepsLeft
	if T-V != 0 {
		goto k
	}
	L = 16
l:
	m.StepsLeft = a - 1
	g = Fn3211(m, L+l1, l2, l3|48, l4, l5)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	ac = Fn926(m, g, 1, h+12, 8)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto m
	}
d:
	m.StepsLeft = a - 1
	ai = Fn3171(m, g, 3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.G0 = h + 16
	m.StepsLeft = a
	return w
f:
	z = y
	goto g
h:
	m.StepsLeft = a - 1
	Fn3110(m, l0, l5, 8, 36, 9009761, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
i:
	i = 8961385
	c = l1
	j = 15
	d = A
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = 0
	if base.B2i32(k == B)|base.B2i32(j == B) != 0 {
		n = c
		o = d
		goto b
	}
	if d != k {
		goto o
	}
p:
	l = 1
	C = c + l
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D != 0 {
		i = i + l
		c = C
		j = j - l
		d = D
		goto n
	}
	E = C
	goto j
o:
	m.StepsLeft = a - 1
	R = Fn23599(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn23599(m, k)
	b = m.M
	a = m.StepsLeft
	if R != S {
		n = c
		o = d
		goto b
	}
	goto p
k:
	F = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if F != 0 {
		goto q
	}
	J = l1
r:
	t = J
	u = 0
e:
	m.StepsLeft = a - 1
	Y = Fn23599(m, u)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	aa = Fn23599(m, Z)
	b = m.M
	a = m.StepsLeft
	if Y-aa != 0 {
		goto s
	}
	K = 5
t:
	L = K
	goto l
q:
	p = 8913109
	e = l1
	q = 4
	f = F
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	G = 0
	if base.B2i32(r == G)|base.B2i32(q == G) != 0 {
		t = e
		u = f
		goto e
	}
	if f != r {
		goto v
	}
w:
	s = 1
	H = e + s
	I = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if I != 0 {
		p = p + s
		e = H
		q = q - s
		f = I
		goto u
	}
	J = H
	goto r
v:
	m.StepsLeft = a - 1
	W = Fn23599(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn23599(m, r)
	b = m.M
	a = m.StepsLeft
	if W != X {
		t = e
		u = f
		goto e
	}
	goto w
s:
	K = 0
	goto t
m:
	*(*int32)(unsafe.Add(b, _consts[19])) = 52
	m.StepsLeft = a - 1
	v = Fn5003(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = g
	af = m.G0
	N = af - 16
	m.G0 = N
	m.G0 = N + 16
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	m.StepsLeft = a - 1
	Fn4982(m, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3110(m, l0, l5, l3, 21, 8769601, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, e, C, g, aJ, aK, aL, h, D, aM, aN, aO, V, aP, aQ, aR int32
	var W, aS, cs, v, X, Y, w, ct, aT, aU, aV, aW, Z, aa, aX, aY int32
	var x, aZ, E, cu, F, G, ab, H, a0, a1, cv, cw, a2, a3, t, f int32
	var u, a4, a5, d, r, s, a6, c, cx, cy, cz, I, a7, ac, ad, a8 int32
	var cA, a9, cB, cC, ba, cD, J, bb, cE, bc, ae, K, bd, be, bf, cF int32
	var cG, af, bg, cH, bh, L, ag, ah, bi, bj, ai, aj, ak, al, am, an int32
	var bk, ao, cI, bl, bm, bn, bo, ap, bp, aq, i, j, bq, cJ, br, cK int32
	var bs, cL, bt, cM, bu, cN, bv, cO, bw, cP, bx, cQ, ar, by, bz, bA int32
	var bB, bC, N, O, y, P, cR, z, bD, bE, bF, bG, k, l, cS, bH int32
	var cT, bI, cU, bJ, cV, bK, cW, bL, cX, bM, cY, bN, cZ, as, bO, Q int32
	var at, au, bP, R, bQ, bR, bS, av, bT, c0, c1, c2, c3, c4, aw, bU int32
	var bV, bW, ax, ay, az, aA, aB, aC, bX, aD, c5, bY, bZ, b0, b1, aE int32
	var b2, aF, n, o, b3, c6, b4, c7, b5, c8, b6, c9, b7, da, b8, db int32
	var b9, dc, ca, dd, aG, cb, cc, cd, ce, cf, S, T, A, U, de, B int32
	var cg, ch, ci, cj, p, q, df, ck, dg, cl, dh, cm, di, cn, dj, co int32
	var dk, cp, dl, cq, dm, aH, cr int32
	aI = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+447)))
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8534558)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	aw = d - 4
	bU = 2
	bV = (int32(uint32(aw)>>(uint(bU)%32)) + 1) & 7
	bW = 28
	ax = f
	ay = r
	az = s
	aA = (h-Z)*t - c
	aB = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&bW == bW {
		goto k
	}
	aC = ay
	bX = bV
	aD = az
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5
	bY = 4
	bZ = aD + bY
	b0 = aC + bY
	b1 = bX - 1
	if b1 != 0 {
		aC = b0
		bX = b1
		aD = bZ
		goto l
	}
	aE = bZ
	b2 = d - bV<<(uint(bU)%32)
	aF = b0
m:
	if 28 <= uint32(aw) {
		goto n
	}
	ce = aF
	cf = aE
o:
	if uint32(ax) <= uint32(c) {
		goto a
	}
	S = cf + L
	T = ce + L
	A = ax - c
	if uint32(d) <= uint32(A) {
		ax = A
		ay = T
		az = S
		aA = aA - c
		aB = aB + 1
		goto j
	}
	if A&7 != 0 {
		goto p
	}
	cg = A
	ch = T
	ci = S
q:
	if 4294967288 < uint32(c-f+c*aB) {
		goto a
	}
	cj = cg
	p = ch
	q = ci
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(df)
	ck = 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p+ck))))
	*(*uint8)(unsafe.Add(a, uint32(q+ck))) = uint8(dg)
	cl = 2
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p+cl))))
	*(*uint8)(unsafe.Add(a, uint32(q+cl))) = uint8(dh)
	cm = 3
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p+cm))))
	*(*uint8)(unsafe.Add(a, uint32(q+cm))) = uint8(di)
	cn = 4
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p+cn))))
	*(*uint8)(unsafe.Add(a, uint32(q+cn))) = uint8(dj)
	co = 5
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+co))))
	*(*uint8)(unsafe.Add(a, uint32(q+co))) = uint8(dk)
	cp = 6
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p+cp))))
	*(*uint8)(unsafe.Add(a, uint32(q+cp))) = uint8(dl)
	cq = 7
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p+cq))))
	*(*uint8)(unsafe.Add(a, uint32(q+cq))) = uint8(dm)
	aH = 8
	cr = cj - aH
	if cr != 0 {
		cj = cr
		p = p + aH
		q = q + aH
		goto r
	}
	goto a
s:
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8629619)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8533386)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8532641)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aK = 3
	aL = int32(uint32(e) >> (uint(aK) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	D = h * e
	if 8 <= uint32(e) {
		goto v
	}
	aM = int32(uint32(D+7) >> (uint(aK) % 32))
w:
	if aJ != aM {
		goto x
	}
	aN = 0
y:
	if aN != 0 {
		goto u
	}
	if h == 0 {
		goto t
	}
	aO = 0
	V = D & 7
	if V == aO {
		v = aI
		X = aI
		Y = aO
		goto e
	}
	aP = 7
	if uint32(aP) < uint32(e) {
		goto z
	}
	aQ = int32(uint32(D+aP) >> 3)
A:
	aR = 1
	W = l1 + aQ - aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+226)))
	if cs&aR != 0 {
		v = W
		X = aS
		Y = int32(255) << (uint(V) % 32)
		goto e
	}
	v = W
	X = aS
	Y = int32(base.Ui32(int32(255)) >> (uint(V) % 32))
e:
	w = C + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if ct == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(aT&2 == 0)|base.B2i32(5 < uint32(g)) != 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
c:
	bR = 3
	bS = 7
	if uint32(bS) < uint32(e) {
		goto D
	}
	av = int32(uint32(D+bS) >> (uint(bR) % 32))
E:
	if av == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, w, av)
f:
	if v == 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	c0 = (X^bT)&Y ^ bT
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(c0)
	goto a
v:
	aM = aL * h
	goto w
x:
	aN = aJ
	goto y
z:
	aQ = h * aL
	goto A
g:
	aW = 1
	Z = aV << (uint(3-int32(uint32(g+aW)>>(uint(aW)%32))) % 32)
	aa = Z & 7
	if uint32(h) <= uint32(aa) {
		goto a
	}
	if uint32(e) <= 7 {
		goto F
	}
	if e&7 != 0 {
		goto s
	}
	t = int32(uint32(e) >> 3)
	f = t * (h - aa)
	u = t * aa
	if l2 != 0 {
		goto G
	}
	d = t
H:
	r = w + u
	s = l1 + u
	a6 = 1
	c = t << (uint(int32(uint32(7-g)>>(uint(a6)%32))) % 32)
	switch d - a6 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	bh = 1
	if int32(int64(r|d)|int64(c))&bh|(s&bh|base.B2i32(15 < uint32(d))) == 0 {
		goto L
	}
	if d != 0 {
		goto M
	}
N:
	if uint32(f) <= uint32(c) {
		goto a
	}
	Q = int32(int64(c) + int64(u))
	at = d
	au = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 0 - c + au
	if uint32(at) < uint32(bP) {
		goto P
	}
	R = bP
Q:
	if R != 0 {
		goto R
	}
S:
	bQ = au - c
	if uint32(c) < uint32(bQ) {
		Q = int32(int64(Q) + int64(c))
		at = R
		au = bQ
		goto O
	}
	goto a
C:
	aU = 1
	if g&aU == 0 {
		goto c
	}
	aV = aU
	goto g
B:
	aV = g & 1
	goto g
F:
	aX = 2
	if e == aX {
		goto T
	}
	aY = aX
U:
	if e != 1 {
		goto V
	}
	x = 0
W:
	aZ = base.I32_div_u_s(int32(8), e)
	if aT&65536 != 0 {
		goto X
	}
	if l2 != 0 {
		E = x*12 + g<<1&508 + 11409204
		goto d
	}
	E = x*24 + g<<2 + 11409096
d:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	F = cu
	G = l1
	ab = h
	H = w
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = F & 255
	if a0 != 0 {
		goto Z
	}
aa:
	if uint32(ab) <= uint32(aZ) {
		goto f
	}
	a3 = 1
	F = base.I32_rotl(F, int32(24))
	G = G + a3
	ab = ab - aZ
	H = H + a3
	goto Y
T:
	aY = 1
	goto U
V:
	x = aY
	goto W
X:
	if l2 != 0 {
		E = x*12 + g<<1&508 + 11409168
		goto d
	}
	E = x*24 + g<<2 + 11409024
	goto d
Z:
	if a0 != 255 {
		goto ab
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = cw
ac:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a2)
	goto aa
ab:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = F&(a1^cv) ^ a1
	goto ac
G:
	a4 = t << (uint(int32(uint32(6-g)>>1)) % 32)
	if uint32(a4) < uint32(f) {
		goto ad
	}
	a5 = f
ae:
	d = a5
	goto H
ad:
	a5 = a4
	goto ae
J:
	ae = f
	K = u
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = l1 + K
	be = K + C
	bf = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be+bf))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(be+2))))
	*(*uint8)(unsafe.Add(a, uint32(bd+bf))) = uint8(cG)
	if uint32(ae) <= uint32(c) {
		goto a
	}
	af = int32(int64(c) + int64(K))
	bg = ae - c
	if 1 < uint32(bg) {
		ae = bg
		K = af
		goto af
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af+C+1))))
	*(*uint8)(unsafe.Add(a, uint32(l1+af))) = uint8(cH)
	m.StepsLeft = b
	return
I:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cD)
	if uint32(f) <= uint32(c) {
		goto a
	}
	J = int32(int64(c) + int64(u))
	bb = f
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(J+w))))
	*(*uint8)(unsafe.Add(a, uint32(l1+J))) = uint8(cE)
	bc = bb - c
	if uint32(c) < uint32(bc) {
		J = int32(int64(J) + int64(c))
		bb = bc
		goto ag
	}
	goto a
K:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(cz)
	if uint32(f) <= uint32(c) {
		goto a
	}
	I = int32(int64(c) + int64(u))
	a7 = f
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l1 + I
	ad = I + C
	a8 = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cA)
	a9 = 2
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a9))))
	*(*uint8)(unsafe.Add(a, uint32(ac+a8))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	*(*uint8)(unsafe.Add(a, uint32(ac+a9))) = uint8(cC)
	ba = a7 - c
	if uint32(c) < uint32(ba) {
		I = int32(int64(I) + int64(c))
		a7 = ba
		goto ah
	}
	goto a
L:
	L = c - d
	if int32(int64(r|s|d)|int64(c))&2 == 0 {
		goto i
	}
	ag = d - 2
	ah = 1
	bi = (int32(uint32(ag)>>(uint(ah)%32)) + ah) & 7
	bj = 14
	ai = f
	aj = r
	ak = s
	al = (h-Z)*t - c
	am = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag&bj == bj {
		goto aj
	}
	an = aj
	bk = bi
	ao = ak
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cI)
	bl = 2
	bm = ao + bl
	bn = an + bl
	bo = bk - 1
	if bo != 0 {
		an = bn
		bk = bo
		ao = bm
		goto ak
	}
	ap = bm
	bp = d - bi<<(uint(ah)%32)
	aq = bn
al:
	if 14 <= uint32(ag) {
		goto am
	}
	bB = aq
	bC = ap
an:
	if uint32(ai) <= uint32(c) {
		goto a
	}
	N = bC + L
	O = bB + L
	y = ai - c
	if uint32(d) <= uint32(y) {
		ai = y
		aj = O
		ak = N
		al = al - c
		am = am + 1
		goto ai
	}
	if y&7 != 0 {
		goto ao
	}
	bD = y
	bE = O
	bF = N
ap:
	if 4294967288 < uint32(c-f+c*am) {
		goto a
	}
	bG = bD
	k = bE
	l = bF
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cS)
	bH = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k+bH))))
	*(*uint8)(unsafe.Add(a, uint32(l+bH))) = uint8(cT)
	bI = 2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k+bI))))
	*(*uint8)(unsafe.Add(a, uint32(l+bI))) = uint8(cU)
	bJ = 3
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(l+bJ))) = uint8(cV)
	bK = 4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(k+bK))))
	*(*uint8)(unsafe.Add(a, uint32(l+bK))) = uint8(cW)
	bL = 5
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k+bL))))
	*(*uint8)(unsafe.Add(a, uint32(l+bL))) = uint8(cX)
	bM = 6
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k+bM))))
	*(*uint8)(unsafe.Add(a, uint32(l+bM))) = uint8(cY)
	bN = 7
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bN))))
	*(*uint8)(unsafe.Add(a, uint32(l+bN))) = uint8(cZ)
	as = 8
	bO = bG - as
	if bO != 0 {
		bG = bO
		k = k + as
		l = l + as
		goto aq
	}
	goto a
aj:
	ap = ak
	bp = d
	aq = aj
	goto al
am:
	i = aq
	j = ap
	bq = bp
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cJ)
	br = 2
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(i+br))))
	*(*uint16)(unsafe.Add(a, uint32(j+br))) = uint16(cK)
	bs = 4
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(i+bs))))
	*(*uint16)(unsafe.Add(a, uint32(j+bs))) = uint16(cL)
	bt = 6
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(i+bt))))
	*(*uint16)(unsafe.Add(a, uint32(j+bt))) = uint16(cM)
	bu = 8
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(i+bu))))
	*(*uint16)(unsafe.Add(a, uint32(j+bu))) = uint16(cN)
	bv = 10
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(i+bv))))
	*(*uint16)(unsafe.Add(a, uint32(j+bv))) = uint16(cO)
	bw = 12
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(i+bw))))
	*(*uint16)(unsafe.Add(a, uint32(j+bw))) = uint16(cP)
	bx = 14
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+bx))))
	*(*uint16)(unsafe.Add(a, uint32(j+bx))) = uint16(cQ)
	ar = 16
	by = j + ar
	bz = i + ar
	bA = bq - ar
	if bA != 0 {
		i = bz
		j = by
		bq = bA
		goto ar
	}
	bB = bz
	bC = by
	goto an
ao:
	P = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(P+O))))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(cR)
	z = P + 1
	if al&7 != z {
		P = z
		goto as
	}
	bD = y - z
	bE = z + O
	bF = N + z
	goto ap
M:
	base.MemoryCopy(m, s, r, d)
	goto N
P:
	R = at
	goto Q
R:
	base.MemoryCopy(m, l1+Q, Q+w, R)
	goto S
D:
	av = h * int32(uint32(e)>>(uint(bR)%32))
	goto E
b:
	m.StepsLeft = b
	return
k:
	aE = az
	b2 = d
	aF = ay
	goto m
n:
	n = aF
	o = aE
	b3 = b2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	b4 = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(n+b4)))
	*(*int32)(unsafe.Add(a, uint32(o+b4))) = c7
	b5 = 8
	c8 = *(*int32)(unsafe.Add(a, uint32(n+b5)))
	*(*int32)(unsafe.Add(a, uint32(o+b5))) = c8
	b6 = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(n+b6)))
	*(*int32)(unsafe.Add(a, uint32(o+b6))) = c9
	b7 = 16
	da = *(*int32)(unsafe.Add(a, uint32(n+b7)))
	*(*int32)(unsafe.Add(a, uint32(o+b7))) = da
	b8 = 20
	db = *(*int32)(unsafe.Add(a, uint32(n+b8)))
	*(*int32)(unsafe.Add(a, uint32(o+b8))) = db
	b9 = 24
	dc = *(*int32)(unsafe.Add(a, uint32(n+b9)))
	*(*int32)(unsafe.Add(a, uint32(o+b9))) = dc
	ca = 28
	dd = *(*int32)(unsafe.Add(a, uint32(n+ca)))
	*(*int32)(unsafe.Add(a, uint32(o+ca))) = dd
	aG = 32
	cb = o + aG
	cc = n + aG
	cd = b3 - aG
	if cd != 0 {
		n = cc
		o = cb
		b3 = cd
		goto at
	}
	ce = cc
	cf = cb
	goto o
p:
	U = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(de)
	B = U + 1
	if aA&7 != B {
		U = B
		goto au
	}
	cg = A - B
	ch = B + T
	ci = S + B
	goto q
}
func Fn15074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, cO, i, v, w, ag, d, C, c, D, g, cP, cQ, cR, E, aX int32
	var ah, ai, aj, F, aY, aZ, a0, a1, ak, a2, a3, a4, a5, a6, al, a7 int32
	var a8, am, a9, G, ba, bb, bc, H, j, bd, k, cS, an, cT, be, cU int32
	var bf, cV, bg, cW, bh, cX, bi, cY, bj, bk, bl, bm, ao, ap, I, bn int32
	var cZ, c0, aq, ar, J, K, bo, L, c1, c2, as, c3, c4, at, bp, bq int32
	var o, au, br, c5, c6, e, bs, p, av, N, bt, bu, bv, O, bw, bx int32
	var by, bz, q, bA, aw, P, bB, bC, bD, Q, bE, bF, bG, bH, bI, bJ int32
	var ax, ay, x, bK, bL, c7, c8, bM, l, c9, da, db, dc, r, dd, de int32
	var az, aA, bN, bO, bP, y, bQ, R, bR, df, dg, aB, dh, di, bS, bT int32
	var bU, S, dj, bV, dk, bW, z, dl, dm, dn, do, h, T, U, bX, dp int32
	var dq, f, s, bY, aC, V, bZ, b0, b1, W, b2, b3, b4, b5, b6, X int32
	var t, b7, b8, b9, aD, aE, aF, ca, dr, ds, cb, cc, cd, aG, aH, aI int32
	var aJ, ce, cf, aK, cg, ch, ci, cj, ck, cl, cm, aL, cn, co, Y, aM int32
	var cp, cq, cr, cs, ct, Z, A, cu, B, dt, aN, cv, cw, cx, cy, cz int32
	var cA, aO, aP, aa, aQ, aR, ab, du, dv, aS, aT, ac, ad, ae, cB, dw int32
	var dx, cC, aU, dy, dz, aV, cD, n, dA, cE, cF, cG, cH, af, cI, dB int32
	var cJ, cK, cL, u, cM, cN, dC int32
	var dD, dE, dF int64
	aW = 0
	cO = m.G0
	i = cO - 16
	m.G0 = i
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if w <= v {
		goto l
	}
	ag = l2
	d = v
	C = l1
	c = w
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 0 <= d {
		goto n
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bq
	if c < bq {
		goto o
	}
	z = 0 - d
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dl < z {
		goto p
	}
	h = D
	T = g
q:
	U = z << 2
	if uint32(U) <= 32512 {
		goto r
	}
	m.StepsLeft = b - 1
	dp = Fn14981(m, i+12, U)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto d
	}
	f = dp
s:
	s = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bY - 1
	if bY == 0 {
		goto t
	}
	if base.B2i32(s == f)|base.B2i32(uint32(z) < 2) != 0 {
		goto a
	}
	b3 = (d ^ -1) << 2
	if b3 == 0 {
		goto a
	}
	b4 = 4
	base.MemoryCopy(m, f+b4, s+b4, b3)
a:
	b5 = -1
	b6 = *(*int32)(unsafe.Add(a, uint32(f+(d^b5)<<2)))
	if b6 != 0 {
		goto u
	}
	X = b5
v:
	t = X - d
	if t <= c {
		goto w
	}
	cd = c << 2
	aG = h + cd
	aH = cd + f
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = t + (c ^ -1)
	if aJ == 0 {
		aO = aG
		aP = aI
		goto f
	}
	ce = aJ & 7
	if ce != 0 {
		goto x
	}
	Y = aG
	aM = aI
	cp = aJ
	cq = aH
y:
	if b6 != 0 {
		goto z
	}
	cr = -3
A:
	if uint32(cr-(v+w)) < 7 {
		aO = Y
		aP = aM
		goto f
	}
	cs = aM
	ct = cp
	Z = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = Y + Z
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	cu = 4
	B = cq + Z
	dt = *(*int32)(unsafe.Add(a, uint32(B+cu)))
	*(*int32)(unsafe.Add(a, uint32(A+cu))) = dt
	aN = 8
	dD = *(*int64)(unsafe.Add(a, uint32(B+aN)))
	*(*int64)(unsafe.Add(a, uint32(A+aN))) = dD
	cv = 16
	dE = *(*int64)(unsafe.Add(a, uint32(B+cv)))
	*(*int64)(unsafe.Add(a, uint32(A+cv))) = dE
	cw = 24
	dF = *(*int64)(unsafe.Add(a, uint32(B+cw)))
	*(*int64)(unsafe.Add(a, uint32(A+cw))) = dF
	cx = 32
	cy = Z + cx
	cz = *(*int32)(unsafe.Add(a, uint32(B+cx)))
	cA = ct - aN
	if cA != 0 {
		cs = cz
		ct = cA
		Z = cy
		goto B
	}
	aO = Y + cy
	aP = cz
f:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aa = t
	aQ = c
C:
	if aa == 0 {
		goto D
	}
	if aQ == 0 {
		n = aa
		goto g
	}
	aR = aa
	ab = aQ
E:
	if ab&1 != 0 {
		goto F
	}
	aS = 0
G:
	if ab == 1 {
		n = aR
		goto g
	}
	aT = aS << 2
	ac = aT + T
	ad = f + aT
	ae = aT + h
	cB = ab - aS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ad)))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)))
	cC = -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dw & (dx ^ cC)
	aU = 4
	dy = *(*int32)(unsafe.Add(a, uint32(ad+aU)))
	dz = *(*int32)(unsafe.Add(a, uint32(ac+aU)))
	*(*int32)(unsafe.Add(a, uint32(ae+aU))) = dy & (dz ^ cC)
	aV = 8
	cD = cB - 2
	if cD != 0 {
		ac = ac + aV
		ad = ad + aV
		ae = ae + aV
		cB = cD
		goto H
	}
	n = aR
g:
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	cE = dA + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		u = n
		goto e
	}
	cF = 1
	if n <= cF {
		goto I
	}
	cG = n
J:
	cH = cG
	af = h + 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH - 1
	if cI != 0 {
		goto L
	}
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(h+n<<2))) = cK
	u = n + cK
e:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cM - u
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cN == cM {
		goto h
	}
	m.StepsLeft = b - 1
	Fn14982(m, cN)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto d
	}
h:
	m.G0 = i + 16
	m.StepsLeft = b
	return
l:
	ag = l1
	d = w
	C = l2
	c = v
	goto m
n:
	if D == g {
		I = D
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cP < c {
		goto M
	}
	E = D
N:
	if v == w {
		I = E
		goto i
	}
	aX = d << 2
	ah = E + aX
	ai = aX + g
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = c + (d ^ -1)
	if F == 0 {
		ao = aj
		ap = ah
		goto j
	}
	aY = F & 7
	if aY != 0 {
		goto O
	}
	am = aj
	a9 = F
	G = ah
	ba = ai
P:
	if uint32(c-d-2) < 7 {
		ao = am
		ap = G
		goto j
	}
	bb = am
	bc = a9
	H = aW
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = G + H
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bd = 4
	k = ba + H
	cS = *(*int32)(unsafe.Add(a, uint32(k+bd)))
	*(*int32)(unsafe.Add(a, uint32(j+bd))) = cS
	an = 8
	cT = *(*int32)(unsafe.Add(a, uint32(k+an)))
	*(*int32)(unsafe.Add(a, uint32(j+an))) = cT
	be = 12
	cU = *(*int32)(unsafe.Add(a, uint32(k+be)))
	*(*int32)(unsafe.Add(a, uint32(j+be))) = cU
	bf = 16
	cV = *(*int32)(unsafe.Add(a, uint32(k+bf)))
	*(*int32)(unsafe.Add(a, uint32(j+bf))) = cV
	bg = 20
	cW = *(*int32)(unsafe.Add(a, uint32(k+bg)))
	*(*int32)(unsafe.Add(a, uint32(j+bg))) = cW
	bh = 24
	cX = *(*int32)(unsafe.Add(a, uint32(k+bh)))
	*(*int32)(unsafe.Add(a, uint32(j+bh))) = cX
	bi = 28
	cY = *(*int32)(unsafe.Add(a, uint32(k+bi)))
	*(*int32)(unsafe.Add(a, uint32(j+bi))) = cY
	bj = 32
	bk = H + bj
	bl = *(*int32)(unsafe.Add(a, uint32(k+bj)))
	bm = bc - an
	if bm != 0 {
		bb = bl
		bc = bm
		H = bk
		goto Q
	}
	ao = bl
	ap = G + bk
j:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	I = E
i:
	if d == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if d&1 != 0 {
		goto R
	}
	aq = 0
S:
	if d == 1 {
		goto k
	}
	ar = aq << 2
	J = bn + ar
	K = g + ar
	bo = d - aq
	L = ar + I
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c1 | c2
	as = 4
	c3 = *(*int32)(unsafe.Add(a, uint32(J+as)))
	c4 = *(*int32)(unsafe.Add(a, uint32(K+as)))
	*(*int32)(unsafe.Add(a, uint32(L+as))) = c3 | c4
	at = 8
	bp = bo - 2
	if bp != 0 {
		J = J + at
		K = K + at
		bo = bp
		L = L + at
		goto T
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto h
M:
	m.StepsLeft = b - 1
	cQ = Fn14974(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR == 0 {
		E = cQ
		goto N
	}
d:
	m.StepsLeft = b
	return
O:
	aZ = aj
	a0 = aY
	a1 = F
	ak = ah
	a2 = ai
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ
	a3 = 1
	a4 = a1 - a3
	a5 = 4
	a6 = ak + a5
	al = a2 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	a8 = a0 - a3
	if a8 != 0 {
		aZ = a7
		a0 = a8
		a1 = a4
		ak = a6
		a2 = al
		goto U
	}
	am = a7
	a9 = a4
	G = a6
	ba = al
	goto P
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cZ | c0
	aq = 1
	goto S
o:
	o = 0 - c
	au = o << 3
	if uint32(au) <= 32512 {
		goto V
	}
	m.StepsLeft = b - 1
	c5 = Fn14981(m, i+12, au)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto d
	}
	e = c5
W:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bs - 1
	p = e + o<<2
	if bs == 0 {
		goto X
	}
	if base.B2i32(e == g)|base.B2i32(uint32(o) < 2) != 0 {
		goto b
	}
	by = (c ^ -1) << 2
	if by == 0 {
		goto b
	}
	bz = 4
	base.MemoryCopy(m, e+bz, g+bz, by)
b:
	q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bA - 1
	if bA == 0 {
		goto Y
	}
	if base.B2i32(c == -1)|base.B2i32(q == p) != 0 {
		goto c
	}
	bG = c << 2
	bH = bG ^ -4
	if bH == 0 {
		goto c
	}
	bI = 4
	base.MemoryCopy(m, e-bG+bI, q+bI, bH)
c:
	bJ = 4
	ax = e - c<<2 - bJ
	ay = e - c<<3 - bJ
	x = o
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 0
	if x <= bK {
		l = bK
		goto aa
	}
	bL = x - 1
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bM = 4
	if c7&c8 == 0 {
		ax = ax - bM
		ay = ay - bM
		x = bL
		goto Z
	}
	l = bL + 1
aa:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c9 <= l {
		goto ab
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = dc
ac:
	if l != 0 {
		goto ad
	}
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	u = bW
	goto e
V:
	br = i - (au+15)&-16
	m.G0 = br
	e = br
	goto W
X:
	av = -1
	N = 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == c {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N+g)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(N+e))) = bt - bu
	bv = av - bu
	O = N + 4
	if bt == 0 {
		av = bv
		N = O
		goto ae
	}
	if base.B2i32(e == g)|base.B2i32(o <= 0-bv) != 0 {
		goto b
	}
	bw = 0
	bx = bw - (c<<2 + O)
	if bx == bw {
		goto b
	}
	base.MemoryCopy(m, O+e, O+g, bx)
	goto b
Y:
	aw = -1
	P = 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == c {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P+q)))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(P+p))) = bB - bC
	bD = aw - bC
	Q = P + 4
	if bB == 0 {
		aw = bD
		P = Q
		goto af
	}
	if base.B2i32(q == p)|base.B2i32(o <= 0-bD) != 0 {
		goto c
	}
	bE = 0
	bF = bE - (c<<2 + Q)
	if bF == bE {
		goto c
	}
	base.MemoryCopy(m, Q+p, Q+q, bF)
	goto c
ab:
	m.StepsLeft = b - 1
	da = Fn14974(m, l0, l+1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	r = da
	goto ac
ad:
	if l&1 != 0 {
		goto ag
	}
	az = aW
ah:
	if l != 1 {
		goto ai
	}
aj:
	bU = l<<2 + r
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	S = r
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	bV = dj + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV == 0 {
		S = S + 4
		goto ak
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bU)))
	u = dk + l
	goto e
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dd & de
	az = 1
	goto ah
ai:
	aA = 0
	bN = 2
	bO = az << (uint(bN) % 32)
	if aA < x {
		goto al
	}
	bP = aA
am:
	y = e + bO
	bQ = bP - az
	R = r + bO
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = y + (aA - c<<(uint(bN)%32))
	df = *(*int32)(unsafe.Add(a, uint32(bR)))
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(R))) = df & dg
	aB = 4
	dh = *(*int32)(unsafe.Add(a, uint32(bR+aB)))
	di = *(*int32)(unsafe.Add(a, uint32(y+aB)))
	*(*int32)(unsafe.Add(a, uint32(R+aB))) = dh & di
	bS = 8
	bT = bQ - 2
	if bT != 0 {
		y = y + bS
		bQ = bT
		R = R + bS
		goto an
	}
	goto aj
al:
	bP = x
	goto am
p:
	m.StepsLeft = b - 1
	dm = Fn14974(m, l0, z)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	h = dm
	T = do
	goto q
r:
	bX = i - (U+15)&-16
	m.G0 = bX
	f = bX
	goto s
t:
	aC = -1
	V = 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == d {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V+s)))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(V+f))) = bZ - b0
	b1 = aC - b0
	W = V + 4
	if bZ == 0 {
		aC = b1
		V = W
		goto ao
	}
	if base.B2i32(s == f)|base.B2i32(z <= 0-b1) != 0 {
		goto a
	}
	b2 = U - W
	if b2 == 0 {
		goto a
	}
	base.MemoryCopy(m, W+f, W+s, b2)
	goto a
D:
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	u = cL
	goto e
u:
	X = 0
	goto v
w:
	b7 = 2
	b8 = X<<(uint(b7)%32) - d<<(uint(b7)%32) - 4
	b9 = t >> 31 & t
	aD = b8 + T
	aE = f + b8
	aF = t
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF <= 0 {
		goto aq
	}
	ca = aF - 1
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	ds = *(*int32)(unsafe.Add(a, uint32(aE)))
	cb = 4
	if ds&(dr^-1) == 0 {
		aD = aD - cb
		aE = aE - cb
		aF = ca
		goto ap
	}
	cc = ca + 1
	aR = cc
	ab = cc
	goto E
aq:
	aa = b9
	aQ = b9
	goto C
x:
	cf = d + c - X + 1
	aK = aG
	cg = aI
	ch = aH
	ci = ce
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg
	cj = 1
	ck = cf + cj
	cl = 4
	cm = aK + cl
	aL = ch + cl
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	co = ci - cj
	if co != 0 {
		cf = ck
		aK = cm
		cg = cn
		ch = aL
		ci = co
		goto ar
	}
	Y = cm
	aM = cn
	cp = 0 - ck
	cq = aL
	goto y
z:
	cr = -2
	goto A
F:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	dv = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = du & (dv ^ -1)
	aS = 1
	goto G
I:
	cG = cF
	goto J
L:
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	cJ = dB + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ == 0 {
		cH = cI
		af = af + 4
		goto K
	}
	u = n
	goto e
}
func Fn16708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, bL, c, T, bM, U, aO, j, k, V, aP, l, aQ, D, aR, e int32
	var h, aS, aT, as, aU, aV, aW, aX, bN, bO, bP, aY, bQ, v, E, aZ int32
	var a0, a1, a2, w, a3, W, at, au, av, aw, bR, a4, r, a5, a6, a7 int32
	var a8, i, n, s, a9, ba, F, bb, G, H, bc, X, Y, bd, be, Z int32
	var ax, bf, bg, bh, I, aa, ab, J, ay, bS, bi, bT, bj, az, K, bU int32
	var bk, bl, bm, aA, bn, bV, bW, ac, bX, x, bY, y, aB, bo, bp, ad int32
	var aC, bZ, aD, bq, br, L, N, ae, af, bs, aE, O, ag, ah, t, f int32
	var o, g, aF, bt, bu, b0, aG, bv, bw, bx, ai, by, z, b1, aH, bz int32
	var bA, p, bB, aI, bC, b2, P, aJ, aj, ak, al, am, an, ao, Q, d int32
	var A, q, ap, bD, u, aK, bE, b3, B, b4, aL, bF, bG, R, b5, bH int32
	var b6, C, b7, aM, bI, bJ, S, aq, b8, b9, bK int32
	var aN int64
	ar = 0
	bL = m.G0
	c = bL - 32
	m.G0 = c
	if l0 == 4 {
		goto C
	}
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = aN
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = aN
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(b, uint32(c))) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l6
	if l0 == 2 {
		goto D
	}
	bs = 43645232
E:
	aE = l1 & 16384
	O = 0
	ag = ar
	ah = ar
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l6 <= O {
		goto F
	}
	t = O
	f = ag
	o = ah
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l5+t<<1))))
	if uint32(g) <= 382 {
		goto H
	}
	if 55295 < uint32(g) {
		al = t
		am = g
		an = f
		ao = o
		goto c
	}
	bu = *(*int32)(unsafe.Add(b, _consts[20]))
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(bu+int32(uint32(g)>>4)&4094))))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(bu+b0<<3+g&31<<1))))
	if aG&8 != 0 {
		al = t
		am = g
		an = f
		ao = o
		goto c
	}
	bv = 1
	bw = t + bv
	bx = base.I32_extend16_s(aG) >> 7
	if base.B2i32(bx == 0)|base.B2i32(aG&3 != bv) != 0 {
		P = bw
		aJ = g
		aj = f
		ak = o
		goto h
	}
	ai = bw
	by = bx
I:
	z = ai + (o ^ -1)
	if z <= 0 {
		goto J
	}
	if l7 != 0 {
		goto K
	}
L:
	if aE != 0 {
		goto M
	}
	if uint32(f^2147483647) < uint32(z) {
		goto d
	}
	aH = f + z
	if l4 < aH {
		p = aH
		goto i
	}
	bz = 1
	if z <= 0 {
		goto s
	}
	bA = z << 1
	if bA == 0 {
		goto s
	}
	base.MemoryCopy(m, l3+f<<(uint(bz)%32), l5+o<<(uint(bz)%32), bA)
s:
	p = aH
i:
	if p < 0 {
		goto d
	}
	bB = g + by
	if p < l4 {
		goto N
	}
	if p == 2147483647 {
		aI = -1
		goto O
	}
P:
	aI = p + 1
O:
	if l7 != 0 {
		goto Q
	}
R:
	if 0 <= aI {
		P = ai
		aJ = bB
		aj = aI
		ak = ai
		goto h
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 8
	aq = 0
t:
	b8 = *(*int32)(unsafe.Add(b, uint32(l8)))
	if 0 < b8 {
		goto b
	}
	if l4 < aq {
		goto S
	}
	if l7 == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(l8)))
	if 0 < b9 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(b, uint32(l7)+20))
	if bK <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = bK
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return aq
C:
	T = 0
	bM = m.G0
	U = bM - 16
	m.G0 = U
	if l6 <= T {
		af = T
		goto j
	}
	aO = l1 & 16384
	j = T
	k = T
	V = ar
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = 1
	l = j + aP
	aQ = l5 + j<<(uint(aP)%32)
	D = int32(*(*uint16)(unsafe.Add(b, uint32(aQ))))
	if D&64512 != 55296 {
		e = D
		h = l
		goto k
	}
	if l6 == l {
		e = D
		h = l
		goto k
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(l5+l<<1))))
	if aR&64512 != 56320 {
		e = D
		h = l
		goto k
	}
	e = D<<10 + aR - 56613888
	h = j + 2
k:
	aS = V & 1
	m.StepsLeft = a - 1
	aT = Fn23877(m, e, 7)
	b = m.M
	a = m.StepsLeft
	if aT&4 != 0 {
		goto U
	}
	as = base.B2i32(aT != 0)
V:
	if base.B2i32(uint32(e-8487) < 4294959689)|base.B2i32(uint32(e-1024) < 6912) != 0 {
		goto l
	}
	if uint32(e) < 1024 {
		goto W
	}
	if 8192 <= uint32(e) {
		goto X
	}
	aU = 43677248
	aV = -15872
Y:
	aW = int32(*(*uint16)(unsafe.Add(b, uint32(aV+(aU+e<<1)))))
	if aW == 0 {
		goto l
	}
	v = aW
Z:
	E = v & 1023
	aZ = 0
	if base.B2i32(v&4096 == aZ)|base.B2i32(V&6 == aZ) != 0 {
		w = v
		goto u
	}
	a0 = E - 921
	if a0 != 12 {
		goto aa
	}
	a1 = 0
ab:
	if a1 != 0 {
		w = v
		goto u
	}
	if V&4 != 0 {
		goto ac
	}
	a2 = 65536
ad:
	w = a2 | v
u:
	a3 = int32(uint32(w)>>13) & 1
	W = w & 16384
	if l6 <= h {
		i = h
		n = w
		s = a3
		goto v
	}
	at = h
	au = l5 + h<<1
	av = w
	aw = a3
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint16)(unsafe.Add(b, uint32(au))))
	switch bR - 768 {
	case 0, 1, 2, 3, 17, 66:
		a4 = 16384
		goto af
	case 4, 6, 19, 20, 67:
		goto ag
	default:
	case 8:
		goto ah
	case 68:
		goto ai
	case 69:
		goto aj
	}
	a4 = 0
af:
	r = a4
e:
	if r == 0 {
		i = at
		n = av
		s = aw
		goto v
	}
	a5 = r | av
	a6 = 1
	a7 = int32(uint32(r)>>13)&a6 + aw
	a8 = at + a6
	if l6 != a8 {
		at = a8
		au = au + 2
		av = a5
		aw = a7
		goto ae
	}
	i = l6
	n = a5
	s = a7
v:
	if W != 0 {
		goto ak
	}
	a9 = 2
al:
	if n&53248 == 20480 {
		goto am
	}
	ba = 0
an:
	if base.B2i32(n&16384 == 0)|base.B2i32(E != 919)|(s|aS) != 0 {
		goto w
	}
	F = i
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l6 <= F {
		goto ap
	}
	bb = 1
	G = F + bb
	H = int32(*(*uint16)(unsafe.Add(b, uint32(l5+F<<(uint(bb)%32)))))
	if H&64512 != 55296 {
		X = H
		Y = G
		goto m
	}
	if l6 == G {
		X = H
		Y = G
		goto m
	}
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(l5+G<<1))))
	if bc&64512 != 56320 {
		X = H
		Y = G
		goto m
	}
	X = H<<10 + bc - 56613888
	Y = F + 2
m:
	m.StepsLeft = a - 1
	bd = Fn23877(m, X, 7)
	b = m.M
	a = m.StepsLeft
	if bd&4 != 0 {
		F = Y
		goto ao
	}
	if bd != 0 {
		goto w
	}
ap:
	if W != 0 {
		goto aq
	}
	be = 919
ar:
	I = n
	aa = base.B2i32(W != 0)
	ab = base.B2i32(W == 0)
	J = be
n:
	ay = as | ba
	if aO|l7 == 0 {
		goto f
	}
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(aQ))))
	bi = base.B2i32(J != bS) | base.B2i32(s != 0)
	if I&98304 != 0 {
		goto as
	}
	az = bi
	K = l
at:
	if aa == 0 {
		goto au
	}
	bl = az
	bm = K
av:
	aA = i - j
	bn = bm - j + s
	if bl|base.B2i32(aA != bn) != 0 {
		goto aw
	}
	if l7 != 0 {
		goto ax
	}
ay:
	if aO == 0 {
		goto f
	}
	L = i
	N = k
	ae = ay
o:
	if L < l6 {
		j = L
		k = N
		V = ae
		goto T
	}
	af = N
j:
	m.G0 = U + 16
	aq = af
	goto t
U:
	as = aS
	goto V
l:
	aX = 0
	m.StepsLeft = a - 1
	bN = Fn16697(m, e, aX, aX, U+12, 4)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(U)+12))
	m.StepsLeft = a - 1
	aY = Fn16705(m, l3, k, l4, bN, bP, h-j, l1, l7)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aY < 0 {
		goto az
	}
	L = h
	N = aY
	ae = as
	goto o
X:
	if e == 8486 {
		v = 5033
		goto Z
	}
	goto l
W:
	aU = 43676960
	aV = -1760
	goto Y
a:
	m.StepsLeft = a
	return 0
az:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 8
	af = 0
	goto j
aa:
	a1 = a0
	goto ab
ac:
	a2 = 32768
	goto ad
ag:
	r = 131072
	goto e
aj:
	r = 8192
	goto e
ai:
	r = 81920
	goto e
ah:
	r = 65536
	goto e
ak:
	a9 = 4
	goto al
am:
	ba = a9
	goto an
w:
	Z = 0
	ax = 1
	if n&32768 == Z {
		I = n
		aa = ax
		ab = Z
		J = E
		goto n
	}
	bf = E - 921
	if bf != 0 {
		goto aA
	}
	bg = 938
	bh = 0
aB:
	I = bh
	aa = ax
	ab = Z
	J = bg
	goto n
aq:
	be = 905
	goto ar
aC:
	bg = 939
	bh = 0
	goto aB
aA:
	if bf == 12 {
		goto aC
	}
	I = n
	aa = ax
	ab = Z
	J = E
	goto n
f:
	if k < l4 {
		goto aD
	}
	if k == 2147483647 {
		goto g
	}
aE:
	ac = k + 1
	if I&98304 != 0 {
		goto aF
	}
	x = ac
aG:
	if ab != 0 {
		goto aH
	}
	y = x
aI:
	aB = 0
	if base.B2i32(y < aB)|base.B2i32(s <= aB) == aB {
		goto aJ
	}
	if 0 <= y {
		L = i
		N = y
		ae = ay
		goto o
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 8
	af = 0
	goto j
as:
	if l < i {
		goto aK
	}
	bj = 1
aL:
	az = bi | bj
	K = j + 2
	goto at
aK:
	bT = int32(*(*uint16)(unsafe.Add(b, uint32(l5+l<<1))))
	bj = base.B2i32(bT != 776)
	goto aL
au:
	if K < i {
		goto aM
	}
	bk = 1
aN:
	bl = az | bk
	bm = K + 1
	goto av
aM:
	bU = int32(*(*uint16)(unsafe.Add(b, uint32(l5+K<<1))))
	bk = base.B2i32(bU != 769)
	goto aN
aw:
	if l7 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn15676(m, l7, aA, bn)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto f
ax:
	m.StepsLeft = a - 1
	Fn15675(m, l7, aA)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ay
aD:
	*(*uint16)(unsafe.Add(b, uint32(l3+k<<1))) = uint16(J)
	goto aE
aF:
	if ac < l4 {
		goto aO
	}
	if ac == 2147483647 {
		goto g
	}
aP:
	x = k + 2
	goto aG
aO:
	bX = 776
	*(*uint16)(unsafe.Add(b, uint32(l3+ac<<1))) = uint16(bX)
	goto aP
aH:
	if x < l4 {
		goto aQ
	}
	if x == 2147483647 {
		goto g
	}
aR:
	y = x + 1
	goto aI
aQ:
	bY = 769
	*(*uint16)(unsafe.Add(b, uint32(l3+x<<1))) = uint16(bY)
	goto aR
aJ:
	bo = 1
	bp = s + bo
	ad = y
	aC = l3 + y<<(uint(bo)%32)
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < l4 {
		goto aT
	}
	if ad == 2147483647 {
		goto g
	}
aU:
	aD = 1
	bq = ad + aD
	br = bp - aD
	if uint32(aD) < uint32(br) {
		bp = br
		ad = bq
		aC = aC + 2
		goto aS
	}
	L = i
	N = bq
	ae = ay
	goto o
aT:
	bZ = 921
	*(*uint16)(unsafe.Add(b, uint32(aC))) = uint16(bZ)
	goto aU
D:
	bs = 43645616
	goto E
aV:
	C = q - A
	if C <= 0 {
		goto aW
	}
	if l7 != 0 {
		goto aX
	}
aY:
	if aE != 0 {
		goto aZ
	}
	if uint32(d^2147483647) < uint32(C) {
		goto a0
	}
	aM = C + d
	if l4 < aM {
		S = aM
		goto p
	}
	bI = 1
	if C <= 0 {
		goto x
	}
	bJ = C << 1
	if bJ == 0 {
		goto x
	}
	base.MemoryCopy(m, l3+d<<(uint(bI)%32), l5+A<<(uint(bI)%32), bJ)
x:
	S = aM
p:
	if 0 <= S {
		aq = S
		goto t
	}
a0:
	goto d
y:
	if l6 <= q {
		goto aV
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = q
	ap = q + 1
	if base.B2i32(Q&64512 != 55296)|base.B2i32(l6 <= ap) != 0 {
		u = ap
		aK = Q
		goto z
	}
	bD = int32(*(*uint16)(unsafe.Add(b, uint32(l5+ap<<1))))
	if bD&64512 != 56320 {
		u = ap
		aK = Q
		goto z
	}
	u = q + 2
	aK = Q<<10 + bD - 56613888
z:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	m.StepsLeft = a - 1
	bE = Fn16697(m, aK, 10541, c, c+28, l0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if bE < 0 {
		O = u
		ag = d
		ah = A
		goto r
	}
	B = q - A
	if B <= 0 {
		goto a1
	}
	if l7 != 0 {
		goto a2
	}
a3:
	if aE != 0 {
		goto a4
	}
	if uint32(d^2147483647) < uint32(B) {
		goto A
	}
	aL = d + B
	if l4 < aL {
		R = aL
		goto q
	}
	bF = 1
	if B <= 0 {
		goto B
	}
	bG = B << 1
	if bG == 0 {
		goto B
	}
	base.MemoryCopy(m, l3+d<<(uint(bF)%32), l5+A<<(uint(bF)%32), bG)
B:
	R = aL
q:
	if R < 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	bH = Fn16705(m, l3, R, l4, bE, b5, u-q, l1, l7)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if 0 <= bH {
		O = u
		ag = bH
		ah = u
		goto r
	}
A:
	goto d
F:
	Q = 0
	d = ag
	A = ah
	q = O
	goto y
c:
	Q = am
	d = an
	A = ao
	q = al
	goto y
a5:
	al = P
	am = aJ & 65535
	an = aj
	ao = ak
	goto c
h:
	if P < l6 {
		t = P
		f = aj
		o = ak
		goto G
	}
	goto a5
H:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(g+bs))))
	if aF == 128 {
		al = t
		am = g
		an = f
		ao = o
		goto c
	}
	bt = t + 1
	if aF == 0 {
		P = bt
		aJ = g
		aj = f
		ak = o
		goto h
	}
	ai = bt
	by = base.I32_extend8_s(aF)
	goto I
J:
	p = f
	goto i
K:
	m.StepsLeft = a - 1
	Fn15675(m, l7, z)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto L
M:
	p = f
	goto i
N:
	*(*uint16)(unsafe.Add(b, uint32(l3+p<<1))) = uint16(bB)
	goto P
Q:
	bC = 1
	m.StepsLeft = a - 1
	Fn15676(m, l7, bC, bC)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto R
a1:
	R = d
	goto q
a2:
	m.StepsLeft = a - 1
	Fn15675(m, l7, B)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto a3
a4:
	R = d
	goto q
aW:
	S = d
	goto p
aX:
	m.StepsLeft = a - 1
	Fn15675(m, l7, C)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aY
aZ:
	S = d
	goto p
S:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 15
	goto b
}
func Fn16932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, fx, r, fy, U, a1, V, B, fz, fA, c, k, fB, W, cd, s int32
	var d, fC, t, at, au, ce, cf, cg, fD, fE, fF, ch, g, ci, C, fG int32
	var fH, fI, av, cj, fJ, ck, a2, a3, fK, cl, cm, fL, D, fM, cn, a4 int32
	var a5, fN, co, cp, a6, X, E, fO, a7, a8, cq, fP, fQ, fR, cr, Y int32
	var fS, a9, Z, fT, fU, fV, fW, fX, fY, fZ, f0, f1, x, y, f2, F int32
	var z, G, aa, cs, ct, f3, H, aw, cu, cv, f4, A, ax, I, cw, cx int32
	var cy, f5, l, ay, cz, cA, f6, cB, az, J, aA, aB, ba, cC, cD, cE int32
	var cF, aC, bb, cG, f7, cH, f8, cI, f9, ga, bc, ab, cJ, bd, be, cK int32
	var cL, bf, gb, gc, cM, cN, cO, cP, cQ, cR, cS, aD, K, aE, aF, bg int32
	var cT, cU, cV, cW, aG, bh, cX, gd, cY, ge, cZ, gf, gg, bi, ac, c0 int32
	var bj, bk, c1, c2, bl, gh, gi, c3, c4, c5, c6, c7, c8, c9, bm, ad int32
	var bn, da, db, dc, dd, de, df, dg, dh, ae, bo, aH, bp, di, dj, dk int32
	var dl, dm, L, dn, do, dp, dq, dr, j, ds, bq, dt, p, du, dv, u int32
	var gj, dw, gk, dx, gl, dy, gm, dz, gn, dA, gp, dB, gq, gr, dC, dD int32
	var dE, gs, dF, gt, dG, br, gu, gv, af, aI, dH, gw, gx, dI, aJ, gy int32
	var dJ, dK, dL, bs, aK, ag, bt, bu, e, dM, ah, ai, gz, aj, dN, bv int32
	var bw, ak, bx, dO, gA, gB, N, dP, gC, dQ, dR, gD, aL, by, dS, dT int32
	var bz, dU, aM, dV, bA, aN, al, am, dW, gE, gF, dX, dY, dZ, O, d0 int32
	var gG, d1, d2, gH, aO, bB, aP, an, d3, d4, aQ, gI, bC, bD, d5, d6 int32
	var bE, d7, aR, d8, d9, ea, bF, gJ, bG, eb, ec, gK, ed, f, ao, bH int32
	var bI, bJ, ee, ap, gL, bK, h, gM, gN, i, aS, P, bL, ef, bM, bN int32
	var eg, gO, bO, eh, ei, ej, ek, el, em, n, o, en, gP, eo, gQ, ep int32
	var gR, eq, gS, er, gT, es, gU, et, gV, eu, gW, aT, ev, gX, gY, gZ int32
	var g0, ew, aU, aV, ex, ey, ez, bP, eA, g1, bQ, eB, g2, g3, Q, eC int32
	var eD, g4, eE, eF, g5, eG, eH, g6, eI, eJ, g7, eK, aW, eL, eM, eN int32
	var eO, eP, eQ, bR, eR, g8, eS, bS, eT, eU, eV, eW, aq, bT, eX, ar int32
	var as, bU, eY, eZ, e0, R, e1, e2, e3, bV, e4, bW, bX, g9, e5, e6 int32
	var e7, e8, e9, fa, aX, v, w, fb, ha, fc, hb, fd, hc, fe, hd, ff int32
	var he, fg, hf, fh, hg, aY, hh, fi, fj, hi, bY, hj, fk, bZ, hk, aZ int32
	var fl, fm, fn, hl, fo, hm, hn, b0, fp, b1, b2, fq, b3, ho, b4, fr int32
	var fs, hp, hq, hr, hs, b5, b6, b7, ht, hu, hv, S, hw, b8, hx, hy int32
	var hz, hA, hB, hC, hD, b9, hE, a0, hF, hG, hH, ca int32
	var hI, hJ, hK, T, ft, cb, hL, fu, fv, fw, hM, cc int64
	_, _ = f2, gz
	q = 0
	fx = m.G0
	r = fx - 96
	m.G0 = r
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if fy == q {
		ca = r
		goto j
	}
	U = r + 8
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(U))) = r + 20
	V = r + 68
	*(*uint8)(unsafe.Add(a, uint32(V)+24)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = a1
	m.StepsLeft = b - 1
	B = Fn16929(m, l0, U, l2)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fA {
		a0 = r
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = m.G0
	W = fB - 16
	m.G0 = W
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cd
	s = B + 60
	d = W + 12
	fC = m.G0
	t = fC - 256
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+252)) = cd
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ce = (at ^ au) & 128
	cf = at | au
	if cf&112 != 0 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	f2 = base.B2i32(x < y)
	if x < y {
		goto x
	}
	F = c
y:
	if y < x {
		goto z
	}
	z = y
A:
	if x < y {
		goto B
	}
	G = k
C:
	if x < y {
		goto D
	}
	aa = y
E:
	if 3 <= aa {
		goto F
	}
	if z <= 49 {
		goto G
	}
	dF = z
H:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[21]))))
	dG = dF + gt
	if 146 <= uint32(dG) {
		goto I
	}
	af = t
	aI = z
	dH = q
J:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(gw)
	if aI <= 49 {
		goto K
	}
	dI = aI
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aJ <= 49 {
		goto M
	}
	dJ = aJ
N:
	dK = 9
	dL = F + dK
	bs = G + dK
	aK = 1
	ag = q
	bt = q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ag+bs))))
	if bu != 0 {
		goto P
	}
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(af+aK))) = uint8(gJ)
	bG = aK + 1
Q:
	eb = 1
	ec = ag + eb
	if uint32(bs+ec) < uint32(bs+dJ) {
		aK = bG
		ag = ec
		bt = bt - eb
		goto O
	}
	ed = bG
R:
	f = af
	ao = ed
	bH = dH
	bI = q
	bJ = q
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ce)
	if uint32(f+ao-1) < uint32(f) {
		h = ao
		goto m
	}
	ee = f - 1
	ap = ao
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(ap+ee))))
	if gL|base.B2i32(ap == 1) != 0 {
		h = ap
		goto m
	}
	bK = ap - 1
	if uint32(f) <= uint32(ee+bK) {
		ap = bK
		goto S
	}
	h = bK
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	gM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gM + gN
	i = t + 252
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	P = h - aS
	if P <= 0 {
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gZ + P
	g0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g0 | 2048
	ew = 1
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU <= ew {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	if aS < 0 {
		goto d
	}
	aV = ew
V:
	if P == 1 {
		aq = f
		bT = aV
		eX = 0
		goto W
	}
	ex = h + (aS ^ -1)
	ey = 3
	ez = ex & ey
	if uint32(ey) <= uint32(P-2) {
		goto X
	}
	eO = f
	eP = aV
Y:
	eQ = ez
	bR = eO
	eR = eP
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if g8 != 0 {
		goto aa
	}
	bS = eR
ab:
	eT = 1
	eU = eQ - eT
	if eU != 0 {
		eQ = eU
		bR = bR + eT
		eR = bS
		goto Z
	}
	eV = bS
ac:
	eW = P - 1
	aq = f + eW
	bT = eV
	eX = eW
W:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = P - eX
	bU = as - 1
	if bU == 0 {
		goto ad
	}
	fj = bU << 2
	hi = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[22])))
	bY = int32(uint32(hi*int32(uint32(ar)>>(uint(bU)%32))) >> 17)
	hj = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[23])))
	if ar != bY*hj {
		goto ae
	}
	fk = bT
af:
	bZ = int32(uint32(bY*6554) >> 16)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bY+bZ*-10)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = fk + hk
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aZ <= 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	fl = 1 - as
	if aZ-fl <= 0 {
		goto b
	}
	fm = 1
	fn = 2
	hl = *(*int32)(unsafe.Add(a, uint32(fl<<(uint(fn)%32))+uint32(_consts[23])))
	fo = as << (uint(fn) % 32)
	hm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[23])))
	hn = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[22])))
	b0 = aq + fm
	fp = bZ
	b1 = c + 9
	b2 = aZ - fm
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b3 = int32(uint32(int32(uint32(fq)>>(uint(as)%32))*hn) >> 17)
	ho = fp + (fq-b3*hm)*hl
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(ho)
	if b2 <= 0 {
		goto b
	}
	b4 = 1
	fr = b1 + b4
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(b3)
	fs = b2 - b4
	if 0 < as+fs {
		b0 = b0 + b4
		fp = b3
		b1 = fr
		b2 = fs
		goto ag
	}
b:
	hq = *(*int32)(unsafe.Add(a, uint32(i)))
	if hq == 0 {
		goto e
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hr | 32
e:
	m.StepsLeft = b - 1
	Fn16881(m, c, s, i, d)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	b5 = bH
	b6 = bI
	b7 = bJ
ah:
	if b5 != 0 {
		goto ai
	}
aj:
	if b7 != 0 {
		goto ak
	}
al:
	if b6 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15495(m, b6)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
c:
	m.G0 = t + 256
	S = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if S != 0 {
		goto am
	}
an:
	m.G0 = W + 16
	hy = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if hy != 0 {
		goto ao
	}
ap:
	hz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hz {
		a0 = r
		goto k
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if hA == 1 {
		goto aq
	}
ar:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b9
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cc
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cc
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(b9)
	m.StepsLeft = b - 1
	Fn16935(m, l0, B, l2)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	a0 = r
k:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if hF == 0 {
		ca = a0
		goto j
	}
	hG = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn15495(m, hG)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ca = a0
j:
	m.G0 = ca + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
w:
	if cf&48 != 0 {
		goto as
	}
	if au&64 != 0 {
		goto o
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if fV|au&48 != 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if fW == 1 {
		goto at
	}
o:
	if at&64 != 0 {
		goto h
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if fX|at&48 != 0 {
		goto h
	}
	fY = *(*int32)(unsafe.Add(a, uint32(k)))
	if fY != 1 {
		goto h
	}
at:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ | 128
	goto c
as:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cg&16 != 0 {
		goto au
	}
	if k == 0 {
		g = c
		goto i
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if fE&16 != 0 {
		goto av
	}
	if cg&32 != 0 {
		goto aw
	}
	ch = k
ax:
	g = ch
i:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if ci <= C {
		goto ay
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(fL)
	D = c + 9
	if C <= 49 {
		goto az
	}
	cn = C
aA:
	a4 = D
	a5 = g + 9
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(fN)
	co = 1
	cp = a4 + co
	if uint32(cp) < uint32(cn+D) {
		a4 = cp
		a5 = a5 + co
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 49 < a6 {
		Z = a6
		goto f
	}
	X = a6
aC:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[21]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E <= X {
		goto g
	}
	if X <= 0 {
		goto aD
	}
	a7 = 1
	a8 = E + D - a7
	cq = X - E + a7
	if cq != a7 {
		goto aE
	}
aF:
	if uint32(a8) < uint32(D) {
		goto aG
	}
	cr = c + 8
	Y = E
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+cr))))
	if fS|base.B2i32(Y == 1) != 0 {
		Z = Y
		goto f
	}
	a9 = Y - 1
	if uint32(D) <= uint32(cr+a9) {
		Y = a9
		goto aH
	}
	Z = a9
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	fU = fT&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(fU)
	goto c
au:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fD | 1073741952
	g = c
	goto i
av:
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fF | 1073741952
	g = k
	goto i
aw:
	ch = c
	goto ax
ay:
	if c == g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fH
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(fI)
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av < 2 {
		goto g
	}
	cj = 10
	if uint32(av) <= 49 {
		goto aI
	}
	ck = av
aJ:
	a2 = g + cj
	a3 = c + cj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fK)
	cl = 1
	cm = a2 + cl
	if uint32(cm) < uint32(ck+(g+9)) {
		a2 = cm
		a3 = a3 + cl
		goto aK
	}
	goto g
aI:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[21]))))
	ck = fJ
	goto aJ
az:
	if C == 0 {
		X = C
		goto aC
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))))
	cn = fM
	goto aA
aD:
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(fO)
	Z = 1
	goto f
aE:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	fQ = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[23])))
	fR = base.I32_rem_u_s(fP, fQ)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fR)
	goto aF
aG:
	Z = E
	goto f
h:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(f0)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	f1 = ce | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(f1)
	goto c
x:
	F = k
	goto y
z:
	z = x
	goto A
B:
	G = c
	goto C
D:
	aa = x
	goto E
F:
	cs = base.I32_div_s(z+8, int32(9))
	if 91 <= z {
		goto aL
	}
	H = t + 208
	aw = q
aM:
	cu = base.I32_div_u_s(aa+8, int32(9))
	if 91 <= uint32(aa) {
		goto aN
	}
	A = t + 160
	ax = q
aO:
	I = cs + cu
	cw = base.I32_div_s(I+7, int32(8))
	cx = (I + cw) << 3
	if cx < 161 {
		goto aP
	}
	m.StepsLeft = b - 1
	cy = Fn15493(m, cx)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	l = cy
	ay = cy
aQ:
	cz = 0
	if l != 0 {
		goto aR
	}
	cA = 1
aS:
	if cA != 0 {
		goto aT
	}
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < cB {
		goto aU
	}
	cR = H
aV:
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < cS {
		goto aW
	}
	c8 = A
aX:
	c9 = 3
	bm = cw << (uint(c9) % 32)
	ad = bm + l
	bn = c8 - 4
	da = I << (uint(c9) % 32)
	if I <= 0 {
		goto p
	}
	db = l + bm
	dc = db + da
	dd = db + 8
	if uint32(dd) < uint32(dc) {
		goto aY
	}
	de = dd
aZ:
	df = (l^-1+de-bm)&-8 + 8
	if df == 0 {
		goto p
	}
	base.MemoryFill(m, ad, int32(0), df)
p:
	dg = da + ad
	if uint32(A) <= uint32(bn) {
		goto a0
	}
a1:
	if I <= 0 {
		goto a2
	}
	j = l
	ds = l
	bq = ad
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 8
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	du = base.I32_div_u_s(p, int32(100000000))
	*(*uint8)(unsafe.Add(a, uint32(j+dt))) = uint8(du)
	dv = base.I32_div_u_s(p, int32(10000000))
	u = 246
	gj = dv + du*u
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(gj)
	dw = base.I32_div_u_s(p, int32(1000000))
	gk = dw + dv*u
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(gk)
	dx = base.I32_div_u_s(p, int32(100000))
	gl = dx + dw*u
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(gl)
	dy = base.I32_div_u_s(p, int32(10000))
	gm = dy + dx*u
	*(*uint8)(unsafe.Add(a, uint32(j+4))) = uint8(gm)
	dz = base.I32_div_u_s(p, int32(1000))
	gn = dz + dy*u
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(gn)
	dA = base.I32_div_u_s(p, int32(100))
	gp = dA + dz*u
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(gp)
	dB = base.I32_div_u_s(p, int32(10))
	gq = dB + dA*u
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(gq)
	gr = p + dB*u
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gr)
	dC = 9
	dD = ds + dC
	dE = bq + dt
	if uint32(dE) < uint32(dg) {
		j = j + dC
		ds = dD
		bq = dE
		goto a3
	}
	f = l
	ao = dD - l
	bH = ay
	bI = aw
	bJ = ax
	goto l
aL:
	m.StepsLeft = b - 1
	ct = Fn15493(m, cs<<2)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	H = ct
	aw = ct
	goto aM
aN:
	m.StepsLeft = b - 1
	cv = Fn15493(m, cu<<2)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	A = cv
	ax = cv
	goto aO
aP:
	l = t
	ay = 0
	goto aQ
aR:
	cA = base.B2i32(H == cz) | base.B2i32(A == cz)
	goto aS
aT:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f6 | 16
	b5 = ay
	b6 = aw
	b7 = ax
	goto ah
aU:
	az = cB
	J = H
	aA = F + 9
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	ba = az - 1
	if ba == aB {
		goto a5
	}
	cC = 8
	if uint32(cC) <= uint32(ba) {
		goto a6
	}
	cD = ba
a7:
	cE = 1
	cF = cD + cE
	aC = 43709552
	bb = 0
	cG = aB
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	cH = bb + aA
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cI = cG + f7*f8
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	f9 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cH+1))))
	bc = cI + f9*ga
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	ab = bb + 2
	if cF&30 != ab {
		aC = aC + 8
		bb = ab
		cG = bc
		goto a8
	}
	cJ = ab + aA
	bd = az - ab
	if cF&cE == 0 {
		goto a9
	}
	be = bd
	cK = ab
	cL = bc
	bf = cJ
ba:
	gb = *(*int32)(unsafe.Add(a, uint32(cK<<2)+uint32(_consts[23])))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*int32)(unsafe.Add(a, uint32(J))) = cL + gb*gc
	cM = 1
	cN = be
	cO = be - cM
	cP = bf + cM
bb:
	cQ = J + 4
	if 1 < cN {
		az = cO
		J = cQ
		aA = cP
		goto a4
	}
	cR = cQ
	goto aV
a9:
	cN = bd + 1
	cO = bd
	cP = cJ
	goto bb
a5:
	be = az
	cK = 0
	cL = aB
	bf = aA
	goto ba
a6:
	cD = cC
	goto a7
aW:
	aD = cS
	K = A
	aE = G + 9
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	bg = aD - 1
	if bg == aF {
		goto bd
	}
	cT = 8
	if uint32(cT) <= uint32(bg) {
		goto be
	}
	cU = bg
bf:
	cV = 1
	cW = cU + cV
	aG = 43709552
	bh = 0
	cX = aF
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aG)))
	cY = bh + aE
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	cZ = cX + gd*ge
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	gf = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	bi = cZ + gf*gg
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	ac = bh + 2
	if cW&30 != ac {
		aG = aG + 8
		bh = ac
		cX = bi
		goto bg
	}
	c0 = ac + aE
	bj = aD - ac
	if cW&cV == 0 {
		goto bh
	}
	bk = bj
	c1 = ac
	c2 = bi
	bl = c0
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(c1<<2)+uint32(_consts[23])))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*int32)(unsafe.Add(a, uint32(K))) = c2 + gh*gi
	c3 = 1
	c4 = bk
	c5 = bk - c3
	c6 = bl + c3
bj:
	c7 = K + 4
	if 1 < c4 {
		aD = c5
		K = c7
		aE = c6
		goto bc
	}
	c8 = c7
	goto aX
bh:
	c4 = bj + 1
	c5 = bj
	c6 = c0
	goto bj
bd:
	bk = aD
	c1 = 0
	c2 = aF
	bl = aE
	goto bi
be:
	cU = cT
	goto bf
aY:
	de = dc
	goto aZ
a0:
	dh = cR - 4
	ae = A
	bo = 18
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) <= uint32(dh) {
		goto bl
	}
bm:
	dj = 1
	dk = base.B2i32(bn != ae) & base.B2i32(dj < bo)
	if dk != 0 {
		goto bn
	}
	dl = 18
bo:
	dm = 0
	if dk|base.B2i32(I <= dm) == dm {
		goto bp
	}
	dq = dl
bq:
	dr = ae + 4
	if uint32(dr) <= uint32(bn) {
		ae = dr
		bo = dq
		goto bk
	}
	goto a1
bl:
	hI = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	aH = ad + (ae-A)<<1
	bp = H
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(aH)))
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(bp))))
	*(*int64)(unsafe.Add(a, uint32(aH))) = hJ + hI*hK
	di = bp + 4
	if uint32(di) <= uint32(dh) {
		aH = aH + 8
		bp = di
		goto br
	}
	goto bm
bn:
	dl = bo - dj
	goto bo
bp:
	L = ad
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int64)(unsafe.Add(a, uint32(L)))
	if 1000000000 <= uint64(T) {
		goto bt
	}
bu:
	dp = L + 8
	if uint32(dp) < uint32(dg) {
		L = dp
		goto bs
	}
	dq = 18
	goto bq
bt:
	ft = base.I64_div_u_s(T, int64(1000000000))
	if 1000000000000000000 <= uint64(T) {
		goto bv
	}
	fu = T
	fv = ft
bw:
	fw = fv & 4294967295
	*(*int64)(unsafe.Add(a, uint32(L))) = fw*-1000000000 + fu
	do = L + 8
	hM = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(do))) = hM + fw
	goto bu
bv:
	dn = L + 16
	cb = base.I64_div_u_s(T, int64(1000000000000000000))
	hL = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(dn))) = cb + hL
	fu = cb*-1000000000000000000 + T
	fv = cb*3294967296 + ft
	goto bw
a2:
	f = l
	ao = 0
	bH = ay
	bI = aw
	bJ = ax
	goto l
bx:
	ed = 1
	goto R
by:
	gK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gK | 16
	goto c
G:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[21]))))
	dF = gs
	goto H
I:
	m.StepsLeft = b - 1
	br = Fn15493(m, dG)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if br == 0 {
		goto by
	}
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	af = br
	aI = gv
	dH = br
	goto J
K:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[21]))))
	dI = gx
	goto L
M:
	if aJ == 0 {
		goto bx
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[21]))))
	dJ = gy
	goto N
P:
	e = af + ag
	dM = aK + bt
	ah = dI + e
	ai = dM + e
	gz = base.B2i32(uint32(ai) < uint32(ah))
	if uint32(ai) < uint32(ah) {
		goto bz
	}
	aj = ai
bA:
	dN = 0
	if uint32(ai) < uint32(ah) {
		goto bB
	}
	bv = ah
bC:
	if uint32(e) < uint32(bv) {
		goto bD
	}
	dU = dL
	aM = e
	dV = e
	bA = dN
bE:
	if uint32(aM) < uint32(aj) {
		goto bF
	}
	aP = aM
	an = bA
bG:
	if an != 0 {
		goto bH
	}
	d9 = aP
	ea = e
bI:
	bF = d9 - ea
q:
	bG = bF + ag
	goto Q
bz:
	aj = ah
	goto bA
bB:
	bv = ai
	goto bC
bD:
	bw = dL
	ak = e
	bx = e
	dO = dN
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	N = dO + gA + bu*gB
	if uint32(N) <= 9 {
		goto bK
	}
	if 0 <= N {
		goto bL
	}
	dQ = N + 100
	dR = int32(uint32(int32(uint32(dQ)>>1)*26215) >> 17)
	gD = dR*246 + dQ
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(gD)
	aL = dR - 10
r:
	by = 1
	dS = bw + by
	dT = bx + by
	bz = ak + by
	if uint32(bz) < uint32(bv) {
		bw = dS
		ak = bz
		bx = dT
		dO = aL
		goto bJ
	}
	dU = dS
	aM = bz
	dV = dT
	bA = aL
	goto bE
bK:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(N)
	aL = 0
	goto r
bL:
	dP = int32(uint32(int32(uint32(N)>>1)*26215) >> 17)
	gC = N + dP*246
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(gC)
	aL = dP
	goto r
bF:
	aN = dU
	al = aM
	am = dV
	dW = bA
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) < uint32(e+dM) {
		goto bN
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dX = bu * gF
	dY = aN + 1
	dZ = am
bO:
	O = dX + dW
	if uint32(O) <= 9 {
		goto bP
	}
	if 0 <= O {
		goto bQ
	}
	d1 = O + 100
	d2 = int32(uint32(int32(uint32(d1)>>1)*26215) >> 17)
	gH = d2*246 + d1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(gH)
	aO = d2 - 10
s:
	bB = al + 1
	if uint32(bB) < uint32(aj) {
		aN = dY
		al = bB
		am = dZ
		dW = aO
		goto bM
	}
	aP = bB
	an = aO
	goto bG
bN:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dX = gE
	dY = aN
	dZ = am + 1
	goto bO
bP:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(O)
	aO = 0
	goto s
bQ:
	d0 = int32(uint32(int32(uint32(O)>>1)*26215) >> 17)
	gG = d0*246 + O
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(gG)
	aO = d0
	goto s
bR:
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(an)
	bF = aP + 1 - e
	goto q
bH:
	if 0 < an {
		goto bR
	}
	d3 = 1
	if uint32(e) < uint32(aj) {
		goto bS
	}
	d7 = d3
	aR = e
bT:
	d8 = d7 + (an ^ -1)
	if d8 == 0 {
		goto bU
	}
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(d8)
	d9 = e
	ea = aR + 1
	goto bI
bS:
	d4 = d3
	aQ = e
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bC = 9
	bD = d4 - gI + bC
	d5 = base.B2i32(bC < bD)
	if bC < bD {
		goto bW
	}
	d6 = bD
bX:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(d6)
	bE = aQ + 1
	if uint32(bE) < uint32(aj) {
		d4 = d5
		aQ = bE
		goto bV
	}
	d7 = d5
	aR = bE
	goto bT
bW:
	d6 = 0
	goto bX
bU:
	bF = e - aR
	goto q
T:
	bL = c + 9
	if f != bL {
		goto bY
	}
bZ:
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if gX == 0 {
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gY | 2080
	goto e
bY:
	if h <= 0 {
		goto t
	}
	ef = h & 7
	if ef == 0 {
		goto b0
	}
	bM = f
	bN = bL
	eg = ef
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(gO)
	bO = 1
	eh = bM + bO
	ei = bN + bO
	ej = eg - bO
	if ej != 0 {
		bM = eh
		bN = ei
		eg = ej
		goto b1
	}
	ek = eh
	el = ei
	em = h & -8
b2:
	if uint32(h) < 8 {
		goto t
	}
	n = ek
	o = el
	en = em + 8
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(gP)
	eo = 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+eo))))
	*(*uint8)(unsafe.Add(a, uint32(o+eo))) = uint8(gQ)
	ep = 2
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(n+ep))))
	*(*uint8)(unsafe.Add(a, uint32(o+ep))) = uint8(gR)
	eq = 3
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(n+eq))))
	*(*uint8)(unsafe.Add(a, uint32(o+eq))) = uint8(gS)
	er = 4
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(n+er))))
	*(*uint8)(unsafe.Add(a, uint32(o+er))) = uint8(gT)
	es = 5
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(n+es))))
	*(*uint8)(unsafe.Add(a, uint32(o+es))) = uint8(gU)
	et = 6
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(n+et))))
	*(*uint8)(unsafe.Add(a, uint32(o+et))) = uint8(gV)
	eu = 7
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n+eu))))
	*(*uint8)(unsafe.Add(a, uint32(o+eu))) = uint8(gW)
	aT = 8
	ev = en - aT
	if aT < ev {
		n = n + aT
		o = o + aT
		en = ev
		goto b3
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto bZ
b0:
	ek = f
	el = bL
	em = h
	goto b2
X:
	Q = f
	eC = aV
	eD = ex & -4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if g4 != 0 {
		goto b5
	}
	eF = eC
b6:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if g5 != 0 {
		goto b7
	}
	eH = eF
b8:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if g6 != 0 {
		goto b9
	}
	eJ = eH
ca:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	if g7 != 0 {
		goto cb
	}
	aW = eJ
cc:
	eL = 4
	eM = Q + eL
	eN = eD - eL
	if eN != 0 {
		Q = eM
		eC = aW
		eD = eN
		goto b4
	}
	if ez == 0 {
		eV = aW
		goto ac
	}
	eO = eM
	eP = aW
	goto Y
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(g3)
	goto e
d:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g2 | 32
	goto u
cd:
	if aU == 1 {
		goto d
	}
	if 0 < h {
		goto ce
	}
cf:
	if aU == 0 {
		goto u
	}
	goto d
U:
	if aS < 0 {
		goto cd
	}
	aV = aU
	goto V
ce:
	bP = f
	eA = h + 1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if g1 != 0 {
		goto ch
	}
	bQ = 1
	eB = eA - bQ
	if bQ < eB {
		bP = bP + bQ
		eA = eB
		goto cg
	}
	goto cf
ch:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto d
b5:
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eE
	eF = eE
	goto b6
b7:
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	eH = eG
	goto b8
b9:
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	eJ = eI
	goto ca
cb:
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	aW = eK
	goto cc
aa:
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eS
	bS = eS
	goto ab
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(hp)
	goto b
ad:
	if 5 <= uint32(ar) {
		goto ci
	}
	if ar == 0 {
		goto cj
	}
	e0 = 3
ck:
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
cj:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	e1 = c + 9
	e2 = R & 7
	if e2 == 0 {
		goto cl
	}
	e3 = aq
	bV = e1
	e4 = e2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = e3 + bW
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(g9)
	e5 = bV + bW
	e6 = e4 - bW
	if e6 != 0 {
		e3 = bX
		bV = e5
		e4 = e6
		goto cm
	}
	e7 = bX
	e8 = e5
	e9 = R & -8
cn:
	if uint32(R) < 8 {
		goto b
	}
	fa = e9 + 8
	aX = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = e8 + aX
	w = e7 + aX
	fb = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(w+fb))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ha)
	fc = 2
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(w+fc))))
	*(*uint8)(unsafe.Add(a, uint32(v+fb))) = uint8(hb)
	fd = 3
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(w+fd))))
	*(*uint8)(unsafe.Add(a, uint32(v+fc))) = uint8(hc)
	fe = 4
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(w+fe))))
	*(*uint8)(unsafe.Add(a, uint32(v+fd))) = uint8(hd)
	ff = 5
	he = int32(*(*uint8)(unsafe.Add(a, uint32(w+ff))))
	*(*uint8)(unsafe.Add(a, uint32(v+fe))) = uint8(he)
	fg = 6
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(w+fg))))
	*(*uint8)(unsafe.Add(a, uint32(v+ff))) = uint8(hf)
	fh = 7
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(w+fh))))
	*(*uint8)(unsafe.Add(a, uint32(v+fg))) = uint8(hg)
	aY = 8
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(w+aY))))
	*(*uint8)(unsafe.Add(a, uint32(v+fh))) = uint8(hh)
	fi = fa - aY
	if aY < fi {
		fa = fi
		aX = aX + aY
		goto co
	}
	goto b
ci:
	eY = 5
	if ar != eY {
		goto cp
	}
	eZ = bT + eY
cq:
	e0 = eZ
	goto ck
cp:
	eZ = 7
	goto cq
cl:
	e7 = aq
	e8 = e1
	e9 = R
	goto cn
ae:
	fk = 1
	goto af
ai:
	m.StepsLeft = b - 1
	Fn15495(m, b5)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn15495(m, b7)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto al
am:
	if S&221 == 0 {
		b8 = S
		goto v
	}
	if S&1073741824 != 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	hw = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(hw)
	b8 = S
v:
	hx = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = hx | b8
	goto an
cr:
	b8 = S & -1073741825
	goto v
ao:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto ap
aq:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn15495(m, hB)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(hD)
	goto ar
}
func Fn17630(m *base.Module, l0 int32, l1 int32) {
	j := m.StepsLeft
	a := m.M
	var V, cM, K, cN, L, cO, f, n, aM, aN, bu, aO, bv, bw, bx, ax int32
	var ay, az, aA, b, G, c, H, ab, I, k, J, z, ac, A, ad, l int32
	var Q, N, ae, af, ag, W, ah, X, ai, O, aj, B, ak, h, al, aP int32
	var aQ, by, x, C, am, R, aB, bz, cP, an, bA, cQ, bB, cR, bC, bD int32
	var bE, bF, cS, bG, P, S, bH, aR, aC, aS, D, e, i, g, E, d int32
	var bI, bJ, bK, bL, bM, bN, aD, aE, aF, cT, bO, bP, bQ, bR, bS, Y int32
	var T, bT, bU, cU, cV, bV, cW, ao, bW, cX, bX, cY, bY, bZ, cZ, c0 int32
	var b0, b1, b2, c1, c2, b3, c3, aT, c4, b4, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, b5, b6, b7, ap, a3, U, a4, a5, a6, a7, a8, b8, c5 int32
	var c6, a9, aG, b9, ba, bb, bc, bd, be, bf, Z, F, aa, y, ca, cb int32
	var cc, aH, cd, ce, cf, c7, cg, ch, c8, ci, bg, bh, bi, bj, bk, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aq, ar, as, at, au, av, bl, bm, bn, bo, aI, bp, bq, br, cA, cB int32
	var bs, aJ, aK, aL, aw, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, bt int32
	var o, p, q, r, s, t, u, v, w int32
	V = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+68)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+67)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+66)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+65)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	if bv != 0 {
		goto u
	}
	bx = -1
	if aO&255 == 0 {
		goto v
	}
	ax = bx
	ay = V
	az = V
	aA = 3
g:
	G = cM
	H = cN
	I = aA
	J = cO
	ac = ax
	ad = V
	Q = ay
	ae = bu
	ag = bu
	ah = aO
	ai = aM
	aj = aN
	ak = V
	al = bv
	aQ = az
	b = G
	c = H
	ab = I
	k = J
	z = ac
	A = ad
	l = Q
	N = ae
	af = ag
	W = ah
	X = ai
	O = aj
	B = ak
	h = al
	aP = aQ
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	switch ab {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if uint32(L) <= uint32(k) {
		goto j
	}
	bf = W
	Z = 0
	F = X
z:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(K) <= uint32(c) {
		goto A
	}
	aa = k + Z
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	switch bf & 255 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		bj = bf
		bk = F
	}
E:
	cj = Z + 1
	if k+cj != L {
		bf = bj
		Z = cj
		F = bk
		goto z
	}
	ck = aa + 1
	cl = bk
	cm = bj
	cn = 0
F:
	co = ck
	cp = cm
	cq = cl
	cr = cn
G:
	aq = co
	ar = N
	as = cp
	at = cq
	au = O
	av = cr
d:
	bl = aq
	bm = b
	bn = c
	bo = ar
	aI = as
	bp = at
	bq = au
	br = av
k:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cA {
		goto H
	}
l:
	if aI&255 != 0 {
		bs = aI
		goto m
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(cB)
	bs = cB
m:
	*(*uint8)(unsafe.Add(a, uint32(n)+68)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(n)+67)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(n)+66)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(n)+65)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(n)+64)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	m.StepsLeft = j
	return
v:
	ax = bx
	ay = V
	az = V
	aA = 2
	goto g
I:
	ax = bw
	ay = aM
	az = aN
	aA = 1
	goto g
J:
	ax = bw
	ay = aM
	az = aN
	aA = 0
	goto g
u:
	bw = -1
	if aO&255 == 0 {
		goto J
	}
	goto I
a:
	G = o
	H = p
	I = 0
	J = q
	ad = r
	Q = s
	ag = t
	ai = u
	aj = v
	al = w
	b = G
	c = H
	ab = I
	k = J
	A = ad
	l = Q
	af = ag
	X = ai
	O = aj
	h = al
	goto c
K:
	bt = 1
	o = b
	p = c
	q = aa + bt
	r = Z + B + bt
	s = F
	t = N
	u = F
	v = ca
	w = bt
	goto a
n:
	G = cC
	H = cD
	I = 1
	J = cE
	ac = cF
	ad = cG
	Q = cH
	ae = cI
	ah = cJ
	al = cK
	aQ = cL
	b = G
	c = H
	ab = I
	k = J
	z = ac
	A = ad
	l = Q
	N = ae
	W = ah
	h = al
	aP = aQ
	goto c
e:
	cC = aJ
	cD = aK
	cE = aL
	cF = aw
	cG = aw
	cH = X
	cI = af
	cJ = by
	cK = h
	cL = O
	goto n
o:
	aq = k
	ar = N
	as = W
	at = l
	au = aP
	av = h
	goto d
p:
	G = cs
	H = ct
	I = 2
	J = cu
	Q = cv
	ag = cw
	ai = cx
	aj = cy
	ak = cz
	b = G
	c = H
	ab = I
	k = J
	l = Q
	af = ag
	X = ai
	O = aj
	B = ak
	goto c
y:
	b7 = 0
	if base.B2i32(uint32(c) < uint32(K))&base.B2i32(uint32(k+1) < uint32(L)) == b7 {
		goto L
	}
	a3 = b
	a4 = 0
	a6 = B
	ap = a3
	U = a4
	a5 = a6
M:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a7 = c + U
	a8 = U + k
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if 236 < uint32((b8+13)&255) {
		goto N
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+1))))
	c6 = c5 | b8<<8
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(c6)
	if ap != 0 {
		goto O
	}
	a9 = 0
P:
	aG = U + 2
	if uint32(U+k+3) < uint32(L) {
		goto Q
	}
R:
	b9 = aG + B
	ba = a9
	bb = c + aG
	bc = k + aG
	bd = b9 - 2
	be = b9
q:
	G = ba
	H = bb
	I = 3
	J = bc
	ac = bd
	ae = af
	ah = b7
	ak = be
	b = G
	c = H
	ab = I
	k = J
	z = ac
	N = ae
	W = ah
	B = ak
	goto c
x:
	if uint32(L) <= uint32(k) {
		goto o
	}
	aS = W
	D = 0
	e = N
	i = l
	g = aP
S:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(K) <= uint32(c) {
		goto T
	}
	E = k + D
	d = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch aS & 255 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	default:
		aZ = aS
		a0 = e
		a1 = i
		a2 = g
	}
ab:
	b5 = D + 1
	if k+b5 != L {
		aS = aZ
		D = b5
		e = a0
		i = a1
		g = a2
		goto S
	}
	aq = E + 1
	ar = a0
	as = aZ
	at = a1
	au = a2
	av = h
	goto d
w:
	by = 0
	if base.B2i32(uint32(L) <= uint32(k))|base.B2i32(uint32(K) <= uint32(c)) != 0 {
		aJ = b
		aK = c
		aL = k
		aw = A
		goto e
	}
	x = b
	C = c
	am = k
	R = A
ac:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(aB) < 32 {
		aJ = x
		aK = C
		aL = am
		aw = R
		goto e
	}
	if 0 <= base.I32_extend8_s(aB) {
		goto ad
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n+base.I32_extend8_s(O)<<2)))
	an = cP + aB&127
	if uint32(an) <= 65535 {
		goto ae
	}
	cQ = int32(uint32(an)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cQ)
	bB = C + 2
	if uint32(bB) < uint32(K) {
		goto af
	}
	if x != 0 {
		goto ag
	}
	bE = 0
ah:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+65)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	cS = an&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f)+116)) = uint16(cS)
	bl = am + bF
	bm = bE
	bn = bB
	bo = af
	aI = by
	bp = X
	bq = O
	br = h
	goto k
ai:
	aJ = S
	aK = P
	aL = aC
	aw = aR
	goto e
b:
	bH = 1
	aR = R + bH
	aC = am + bH
	if uint32(L) <= uint32(aC) {
		aJ = S
		aK = P
		aL = aC
		aw = aR
		goto e
	}
	if uint32(P) < uint32(K) {
		x = S
		C = P
		am = aC
		R = aR
		goto ac
	}
	goto ai
r:
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	P = bG
	S = x + 4
	goto b
ad:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aB)
	bz = C + 2
	if x != 0 {
		bG = bz
		goto r
	}
	P = bz
	S = 0
	goto b
ae:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(an)
	bA = C + 2
	if x != 0 {
		bG = bA
		goto r
	}
	P = bA
	S = 0
	goto b
af:
	cR = an&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(cR)
	bC = C + 4
	bD = 0
	if x == bD {
		P = bC
		S = bD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	P = bC
	S = x + 8
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	bE = x + 4
	goto ah
aj:
	b6 = 1
	cs = b
	ct = c
	cu = E + b6
	cv = l
	cw = e
	cx = i
	cy = g
	cz = D + A + b6
	goto p
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto o
h:
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aY)
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	goto ab
V:
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(d)
	b4 = 2
	aU = b4
	aV = e
	aW = d
	aX = g
	aY = b4
	goto h
aa:
	b2 = E + 1
	if d == 0 {
		goto ak
	}
	b3 = d << 7
	if uint32(d) <= 103 {
		aT = b3
		goto s
	}
	if uint32(d) <= 167 {
		aT = b3 + 44032
		goto s
	}
	if uint32(d) < 249 {
		goto al
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[25])))
	aT = c3
s:
	*(*int32)(unsafe.Add(a, uint32(n+base.I32_extend8_s(g)<<2))) = aT
	o = b
	p = c
	q = b2
	r = D + A + 1
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(n+base.I32_extend8_s(g)<<2))) = i&255<<15 | d<<7 + 65536
	b1 = 1
	o = b
	p = c
	q = E + b1
	r = D + A + b1
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
Y:
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(d)
	b0 = 5
	aU = b0
	aV = e
	aW = d & 31
	aX = int32(uint32(d) >> (uint(b0) % 32))
	aY = 2
	goto h
X:
	bS = 1
	Y = D + A + bS
	T = E + bS
	bT = base.I32_extend8_s(e)
	if 0 <= base.I32_extend8_s(d) {
		goto am
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n+bT<<2)))
	ao = cW + d&127
	if uint32(ao) <= 65535 {
		goto an
	}
	cX = int32(uint32(ao)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cX)
	bX = c + 2
	if uint32(bX) < uint32(K) {
		goto ao
	}
	if b != 0 {
		goto ap
	}
	bZ = 0
aq:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+65)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	c0 = ao&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f)+116)) = uint16(c0)
	bl = T
	bm = bZ
	bn = bX
	bo = e
	aI = 3
	bp = i
	bq = g
	br = h
	goto k
W:
	cT = i<<8 | d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cT)
	bO = c + 2
	bP = 1
	bQ = D + A + bP
	bR = E + bP
	if b == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	o = b + 4
	p = bO
	q = bR
	r = bQ
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
U:
	if int32(1)<<(uint(d)%32)&9729 != 0 {
		goto as
	}
	if 16 <= uint32(d) {
		goto at
	}
	if uint32(d) <= 8 {
		goto au
	}
	switch d - 11 {
	case 0:
		aD = 4
		aE = e
		aF = g
		goto f
	default:
	case 3:
		goto av
	case 4:
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(d)
	aq = E + bN
	ar = e
	as = 0
	at = i
	au = g
	av = h
	goto d
as:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	bI = c + 2
	bJ = 1
	bK = D + A + bJ
	bL = E + bJ
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		o = b + 4
		p = bI
		q = bL
		r = bK
		s = l
		t = e
		u = i
		v = g
		w = h
		goto a
	}
	o = 0
	p = bI
	q = bL
	r = bK
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(d)
	aU = aD
	aV = aE
	aW = i
	aX = aF
	aY = 1
	goto h
aw:
	aD = 6
	aE = e
	aF = d - 24
	goto f
at:
	if 23 < uint32(d) {
		goto aw
	}
	bM = 1
	o = b
	p = c
	q = E + bM
	r = D + A + bM
	s = l
	t = e
	u = i
	v = d - 16
	w = h
	goto a
au:
	aD = 3
	aE = d - 1
	aF = g
	goto f
av:
	aD = 1
	aE = e
	aF = g
	goto f
ar:
	o = 0
	p = bO
	q = bR
	r = bQ
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
am:
	bU = 2
	cU = *(*int32)(unsafe.Add(a, uint32(bT<<(uint(bU)%32))+uint32(_consts[26])))
	cV = cU + d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cV)
	bV = c + bU
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		o = b + 4
		p = bV
		q = T
		r = Y
		s = l
		t = e
		u = i
		v = g
		w = h
		goto a
	}
	o = 0
	p = bV
	q = T
	r = Y
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
an:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ao)
	bW = c + 2
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		o = b + 4
		p = bW
		q = T
		r = Y
		s = l
		t = e
		u = i
		v = g
		w = h
		goto a
	}
	o = 0
	p = bW
	q = T
	r = Y
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
ao:
	cY = ao&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cY)
	bY = c + 4
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		o = b + 8
		p = bY
		q = T
		r = Y
		s = l
		t = e
		u = i
		v = g
		w = h
		goto a
	}
	o = 0
	p = bY
	q = T
	r = Y
	s = l
	t = e
	u = i
	v = g
	w = h
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	bZ = b + 4
	goto aq
t:
	aq = b2
	ar = e
	as = 6
	at = i
	au = g
	av = h
	goto d
ak:
	c1 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(c1)
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(c2)
	goto t
al:
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(d)
	goto t
L:
	ba = b
	bb = c
	bc = k
	bd = B
	be = B
	goto q
N:
	ba = ap
	bb = a7
	bc = a8
	bd = a5
	be = U + B
	goto q
O:
	*(*int32)(unsafe.Add(a, uint32(ap))) = a5
	a9 = ap + 4
	goto P
Q:
	if uint32(a7+2) < uint32(K) {
		a3 = a9
		a4 = aG
		a6 = U + B
		ap = a3
		U = a4
		a5 = a6
		goto M
	}
	goto R
j:
	co = k
	cp = W
	cq = X
	cr = 0
	goto G
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto j
i:
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bh)
	bj = bi
	bk = bg
	goto E
ax:
	c8 = 240
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(c8)
	ci = 1
	bg = F
	bh = ci
	bi = ci
	goto i
D:
	c7 = F<<8 | y
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c7)
	cg = 1
	if b != 0 {
		goto ay
	}
	ch = 0
az:
	cs = ch
	ct = c + 2
	cu = aa + cg
	cv = F
	cw = N
	cx = F
	cy = O
	cz = Z + B + cg
	goto p
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(y)
	cf = 2
	bg = y
	bh = cf
	bi = cf
	goto i
B:
	ca = y + 32
	if 19 <= uint32(ca&255) {
		goto aA
	}
	if uint32(y) < 232 {
		goto K
	}
	if uint32(y) <= 239 {
		goto aB
	}
	if y == 240 {
		goto ax
	}
	if y != 241 {
		goto aC
	}
	cb = O
	cc = 4
aD:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(y)
	cC = b
	cD = c
	cE = aa + aH
	cF = z
	cG = Z + B + aH
	cH = F
	cI = N
	cJ = cc
	cK = aH
	cL = cb
	goto n
aA:
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(y)
	bg = y
	bh = 1
	bi = 2
	goto i
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(y)
	ce = 0
	ck = aa + cd
	cl = F
	cm = ce
	cn = ce
	goto F
aB:
	cb = y + 24
	cc = 6
	goto aD
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ch = b + 4
	goto az
H:
	if cA != 15 {
		bs = 0
		goto m
	}
	goto l
	goto l
}
func Fn17660(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eq, g, bH, er, o, d, h, es, bI, aa, bJ, bK, bL, K, aJ, p int32
	var j, t, aK, L, bM, b, bN, bO, bP, q, bQ, bR, r, bS, aL, bT int32
	var bU, bV, bW, aM, bX, ab, ac, bY, bZ, b0, b1, b2, aN, b3, b4, f int32
	var b5, et, ad, b6, b7, b8, u, s, v, e, eu, ae, ev, ew, af, ex int32
	var ey, aO, ez, b9, ca, eA, cb, cc, aP, aQ, cd, ce, cf, cg, ch, N int32
	var w, eB, ag, eC, eD, ah, eE, eF, aR, eG, ci, cj, eH, ck, cl, aS int32
	var aT, cm, cn, co, cp, cq, O, x, eI, ai, eJ, eK, aj, eL, eM, aU int32
	var eN, cr, cs, eO, ct, cu, aV, aW, cv, cw, cx, cy, cz, P, y, eP int32
	var ak, eQ, eR, al, eS, eT, aX, eU, cA, cB, eV, cC, cD, aY, aZ, cE int32
	var cF, cG, cH, cI, Q, z, eW, am, eX, eY, an, eZ, e0, a0, e1, cJ int32
	var cK, e2, cL, cM, a1, a2, cN, cO, cP, cQ, cR, R, A, e3, ao, e4 int32
	var e5, ap, e6, e7, a3, e8, cS, cT, e9, cU, cV, a4, a5, cW, cX, cY int32
	var cZ, c0, S, B, fa, aq, fb, fc, ar, fd, fe, a6, ff, c1, c2, fg int32
	var c3, c4, a7, a8, c5, c6, c7, c8, c9, T, C, fh, as, fi, fj, at int32
	var fk, fl, a9, fm, da, db, fn, dc, dd, ba, bb, de, df, dg, dh, di int32
	var U, D, fo, au, fp, fq, av, fr, fs, bc, ft, dj, dk, fu, dl, dm int32
	var bd, be, dn, do, dp, dq, dr, V, E, fv, aw, fw, fx, ax, fy, fz int32
	var bf, fA, ds, dt, fB, du, dv, bg, bh, dw, dx, dy, dz, dA, W, F int32
	var fC, ay, fD, fE, az, fF, fG, bi, fH, dB, dC, fI, dD, dE, bj, bk int32
	var dF, dG, dH, dI, dJ, X, k, i, dK, fJ, aA, dL, dM, dN, dO, dP int32
	var fK, bl, dQ, bm, fL, bn, dR, dS, G, bo, fM, aB, fN, fO, aC, fP int32
	var fQ, bp, fR, dT, dU, fS, dV, dW, bq, br, dX, dY, dZ, d0, d1, n int32
	var Y, d2, bs, d3, bt, fT, d4, d5, d6, bu, bv, d7, bw, H, aD, fU int32
	var d8, fV, fW, fX, bx, d9, ea, l, I, eb, ec, by, ed, bz, bA, aE int32
	var fY, aF, ee, ef, eg, bB, fZ, J, aG, eh, ei, bC, ej, f0, f1, bD int32
	var aH, ek, bE, el, bF, f2, em, f3, bG, en, f4, f5, eo, ep, Z, aI int32
	eq = m.G0
	g = eq - 16
	m.G0 = g
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*int8)(unsafe.Add(a, uint32(o)+35)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	es = *(*int32)(unsafe.Add(a, uint32(h)+80))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bJ) < uint32(aa) {
		goto F
	}
	bK = 0
G:
	bL = 0
	K = bI
	aJ = base.B2i32(base.B2i32(bK == bL) == bL)
	p = es
	j = er
	t = bJ
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aJ == 0 {
		goto H
	}
	if uint32(j) < uint32(bH) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = K
	Z = j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = p
	m.G0 = g + 16
	m.StepsLeft = c
	return
F:
	bK = bI
	goto G
e:
	K = b
	aJ = 0
	p = I
	j = bN
	t = aI
	goto D
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Z = j
	goto d
E:
	bO = 0
	if int32(1)<<(uint(b)%32)&1537 != 0 {
		goto K
	}
	bP = bO
L:
	if base.B2i32(uint32(b&-160-32) < 96)|bP != 0 {
		f = bO
		goto a
	}
	q = 16
	bQ = b - 258
	if base.B2i32(uint32(bQ) <= 15)&(int32(base.Ui32(int32(64575))>>(uint(bQ)%32))&1) != 0 {
		f = q
		goto a
	}
	bR = b & -6
	if bR == 336 {
		f = q
		goto a
	}
	r = b & -4
	if base.B2i32(r == 280)|base.B2i32(uint32(b&-5-313) < 2) != 0 {
		f = q
		goto a
	}
	bS = b - 321
	if base.B2i32(uint32(bS) <= 6)&(int32(base.Ui32(int32(79))>>(uint(bS)%32))&1)|base.B2i32(r == 344) != 0 {
		f = q
		goto a
	}
	aL = b & -2
	if aL == 350 {
		f = q
		goto a
	}
	bT = b - 352
	if int32(1)<<(uint(bT)%32)&2114175039 != 0 {
		goto M
	}
	bU = 0
N:
	if bU != 0 {
		f = q
		goto a
	}
	bV = b - 711
	if int32(1)<<(uint(bV)%32)&5636097 != 0 {
		goto O
	}
	bW = 0
P:
	if bW != 0 {
		f = q
		goto a
	}
	aM = 17
	if r == 264 {
		f = aM
		goto a
	}
	bX = b - 284
	if base.B2i32(uint32(bX) < 6)&int32(base.Ui32(int32(51))>>(uint(bX)%32))|base.B2i32(r == 292) != 0 {
		f = aM
		goto a
	}
	switch b - 308 {
	case 0, 1, 40, 41, 56, 57:
		f = aM
		goto a
	default:
	}
	ab = 18
	if r == 372 {
		f = ab
		goto a
	}
	switch b - 7690 {
	case 0, 1, 20, 21, 54, 55, 76, 77, 86, 87, 96, 97:
		f = ab
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 78, 79, 80, 81, 82, 83, 84, 85, 88, 89, 90, 91, 92, 93, 94, 95:
		goto Q
	default:
	}
	if uint32(b-7922) < 2 {
		f = ab
		goto a
	}
Q:
	if uint32(b-7808) < 6 {
		f = ab
		goto a
	}
	if base.B2i32(b == 376)|base.B2i32(uint32(b-338) < 2)|base.B2i32(b == 8364) != 0 {
		f = 19
		goto a
	}
	if base.B2i32(uint32(b-3585) < 58)|base.B2i32(uint32(b-3647) < 29) != 0 {
		f = 15
		goto a
	}
	ac = 14
	if bR == 274 {
		f = ac
		goto a
	}
	switch b - 256 {
	case 0, 1, 34, 35:
		f = ac
		goto a
	default:
	}
	if base.B2i32(r == 296)|base.B2i32(aL == 302) != 0 {
		f = ac
		goto a
	}
	switch b - 310 {
	case 0, 1, 2, 5, 6, 15, 16, 20, 21, 22, 23, 32, 33, 48, 49, 50, 51, 52, 53, 60, 61:
		f = ac
		goto a
	default:
	}
	if base.B2i32(aL == 700)|base.B2i32(b == 8213)|base.B2i32(uint32(b-900) < 75) != 0 {
		f = 2
		goto a
	}
	bY = 3
	bZ = 19
	b0 = b - 1548
	if int32(1)<<(uint(b0)%32)&557057 != 0 {
		goto R
	}
	b1 = 0
S:
	if base.B2i32(uint32(b-1569) < 26)|base.B2i32(uint32(b-1600) < uint32(bZ))|b1|(base.B2i32(b == 8203)|base.B2i32(uint32(b-1632) < 14)) != 0 {
		f = bY
		goto a
	}
	b2 = b - 65136
	if base.B2i32(uint32(b2) < 5)&int32(base.Ui32(int32(23))>>(uint(b2)%32))|base.B2i32(uint32(b-65142) < 73) != 0 {
		f = bY
		goto a
	}
	if base.B2i32(b == 8215)|base.B2i32(uint32(b-1488) < 27)|base.B2i32(b == 8254) != 0 {
		f = 13
		goto a
	}
	if base.B2i32(b == 8470)|base.B2i32(uint32(b-1025) < 95) != 0 {
		f = 12
		goto a
	}
	aN = 1
	b3 = b - 286
	if aN<<(uint(b3)%32)&786435 != 0 {
		goto T
	}
	b4 = 0
U:
	if b4 != 0 {
		f = aN
		goto a
	}
	if r != 536 {
		goto V
	}
	f = aN
a:
	if f != p {
		goto W
	}
	u = 0
	s = p
X:
	if s != 0 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(g+9+u))) = uint8(b)
	l = u + 1
	I = s
c:
	eb = 0
	if eb < l {
		goto Z
	}
	eg = eb
	bB = t
aa:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fZ != 15 {
		aI = bB
		goto e
	}
	J = eg
	aG = bB
ab:
	if l <= J {
		aI = aG
		goto e
	}
	eh = 1
	ei = J + eh
	if (l-J)&eh != 0 {
		goto ac
	}
	bD = J
ad:
	if l == ei {
		aI = aG
		goto e
	}
	aH = g + 9 + bD
	ek = l - bD
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = int32(*(*int8)(unsafe.Add(a, uint32(bE)+63)))
	bF = 1
	f2 = el + bF
	*(*uint8)(unsafe.Add(a, uint32(bE)+63)) = uint8(f2)
	em = 76
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(bE+el+em))) = uint8(f3)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = int32(*(*int8)(unsafe.Add(a, uint32(bG)+63)))
	f4 = en + bF
	*(*uint8)(unsafe.Add(a, uint32(bG)+63)) = uint8(f4)
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+bF))))
	*(*uint8)(unsafe.Add(a, uint32(bG+en+em))) = uint8(f5)
	eo = 2
	ep = ek - eo
	if ep != 0 {
		aH = aH + eo
		ek = ep
		goto ae
	}
	aI = aG
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = 0
	b = K<<10 + bM - 56613888
	bN = j + 2
	goto E
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	Z = aK
	goto d
H:
	if uint32(bH) <= uint32(j) {
		Z = j
		goto d
	}
	if uint32(aa) <= uint32(t) {
		goto J
	}
	aK = j + 2
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if L&63488 != 55296 {
		b = L
		bN = aK
		goto E
	}
	if L&1024 != 0 {
		goto ag
	}
	K = L
	aJ = 1
	j = aK
	goto D
I:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bM&64512 == 56320 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	Z = j
	goto d
Y:
	G = *(*int32)(unsafe.Add(a, uint32(h+s<<2)))
	bo = g + 4
	if 65536 <= b {
		goto ah
	}
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+52))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+200)))
	switch fN {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		d1 = -1
	}
al:
	n = d1
r:
	if n <= 0 {
		l = u
		I = s
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d2 = n & 3
	if d2 == 0 {
		goto am
	}
	bs = u
	d3 = d2
	bt = n<<3 - 8
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fT = int32(uint32(Y) >> (uint(bt) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g+9+bs))) = uint8(fT)
	d4 = 1
	d5 = bs + d4
	d6 = d3 - d4
	if d6 != 0 {
		bs = d5
		d3 = d6
		bt = bt - 8
		goto an
	}
	bu = d5
	bv = n & -4
ao:
	if uint32(n) < 4 {
		l = bu
		I = s
		goto c
	}
	d7 = bv + 4
	bw = bu
	H = bv<<3 - 16
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = g + 9 + bw
	fU = int32(uint32(Y) >> (uint(H-16) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+3))) = uint8(fU)
	d8 = 8
	fV = int32(uint32(Y) >> (uint(H-d8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+2))) = uint8(fV)
	fW = int32(uint32(Y) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+1))) = uint8(fW)
	fX = int32(uint32(Y) >> (uint(H+d8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fX)
	bx = 4
	d9 = bw + bx
	ea = d7 - bx
	if bx < ea {
		d7 = ea
		bw = d9
		H = H - 32
		goto ap
	}
	l = d9
	I = s
	goto c
V:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = g + 4
	if 65536 <= b {
		goto aq
	}
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+52))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(v)+200)))
	switch ev {
	case 0:
		goto as
	case 1:
		goto at
	default:
		ch = -1
	}
au:
	N = ch
s:
	if 0 < N {
		k = N
		i = 1
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 65536 <= b {
		goto av
	}
aw:
	ag = *(*int32)(unsafe.Add(a, uint32(w)+52))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+200)))
	switch eC {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
		cq = -1
	}
az:
	O = cq
t:
	if 0 < O {
		k = O
		i = 2
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 65536 <= b {
		goto aA
	}
aB:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+52))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+200)))
	switch eJ {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
		cz = -1
	}
aE:
	P = cz
u:
	if 0 < P {
		k = P
		i = 3
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 65536 <= b {
		goto aF
	}
aG:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+52))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+200)))
	switch eQ {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
		cI = -1
	}
aJ:
	Q = cI
v:
	if 0 < Q {
		k = Q
		i = 4
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 65536 <= b {
		goto aK
	}
aL:
	am = *(*int32)(unsafe.Add(a, uint32(z)+52))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+200)))
	switch eX {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		cR = -1
	}
aO:
	R = cR
w:
	if 0 < R {
		k = R
		i = 5
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if 65536 <= b {
		goto aP
	}
aQ:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+52))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+200)))
	switch e4 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
		c0 = -1
	}
aT:
	S = c0
x:
	if 0 < S {
		k = S
		i = 6
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if 65536 <= b {
		goto aU
	}
aV:
	aq = *(*int32)(unsafe.Add(a, uint32(B)+52))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+200)))
	switch fb {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
		c9 = -1
	}
aY:
	T = c9
y:
	if 0 < T {
		k = T
		i = 7
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if 65536 <= b {
		goto aZ
	}
a0:
	as = *(*int32)(unsafe.Add(a, uint32(C)+52))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+200)))
	switch fi {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
		di = -1
	}
a3:
	U = di
z:
	if 0 < U {
		k = U
		i = 8
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if 65536 <= b {
		goto a4
	}
a5:
	au = *(*int32)(unsafe.Add(a, uint32(D)+52))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+200)))
	switch fp {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
		dr = -1
	}
a8:
	V = dr
A:
	if 0 < V {
		k = V
		i = 9
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 65536 <= b {
		goto a9
	}
ba:
	aw = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+200)))
	switch fw {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		dA = -1
	}
bd:
	W = dA
B:
	if 0 < W {
		k = W
		i = 10
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if 65536 <= b {
		goto be
	}
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(F)+200)))
	switch fD {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
		dJ = -1
	}
bi:
	X = dJ
C:
	if X <= 0 {
		l = 0
		I = p
		goto c
	}
	k = X
	i = 11
b:
	if i != p {
		goto bj
	}
	dO = 0
	dP = p
bk:
	fK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = dO
	dQ = k + 1
	bm = k<<3 - 8
bl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fL = int32(uint32(fK) >> (uint(bm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g+9+bl))) = uint8(fL)
	bn = 1
	dR = bl + bn
	dS = dQ - bn
	if uint32(bn) < uint32(dS) {
		bl = dR
		dQ = dS
		bm = bm - 8
		goto bl
	}
	l = dR
	I = dP
	goto c
K:
	bP = base.B2i32(uint32(b) <= 10)
	goto L
M:
	bU = base.B2i32(uint32(bT) <= 30)
	goto N
O:
	bW = base.B2i32(uint32(bV) <= 22)
	goto P
R:
	b1 = base.B2i32(uint32(b0) <= uint32(bZ))
	goto S
T:
	b4 = base.B2i32(uint32(b3) <= 19)
	goto U
W:
	b5 = f * 5
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[27]))))
	ad = 0
	b6 = et
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+(g+9)))) = uint8(b6)
	b7 = ad + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(b5+43740689)))))
	if b8 != 0 {
		ad = b7
		b6 = b8
		goto bm
	}
	u = b7
	s = f
	goto X
f:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+224))
	if ce == 0 {
		goto bn
	}
	m.StepsLeft = c - 1
	cf = Fn17515(m, ce, b, e, d)
	a = m.M
	c = m.StepsLeft
	cg = cf >> 31
	ch = cf ^ cg - cg
	goto au
aq:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+201)))
	if eu&1 == 0 {
		goto f
	}
	goto ar
at:
	ez = *(*int32)(unsafe.Add(a, uint32(v)+188))
	b9 = 2
	ca = 1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ae+b>>10<<(uint(ca)%32)))))
	cb = *(*int32)(unsafe.Add(a, uint32(ae+int32(uint32(b)>>(uint(b9)%32))&252+eA<<(uint(b9)%32))))
	cc = b & 15
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ez+cb<<5&2097120+cc<<(uint(ca)%32)))))
	aQ = 0
	if base.B2i32(int32(uint32(cb)>>(uint(cc)%32))&65536 == aQ)&(base.B2i32(aP == aQ)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == aQ)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if uint32(aP) < 256 {
		goto bo
	}
	cd = 2
bp:
	N = cd
	goto s
as:
	ew = *(*int32)(unsafe.Add(a, uint32(v)+188))
	af = 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ae+b>>10<<(uint(af)%32)))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ae+int32(uint32(b)>>3)&126+ex<<(uint(af)%32)))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(ew+b&15<<(uint(af)%32)+ey<<(uint(af)%32)))))
	if d != 0 {
		goto bq
	}
	if uint32(aO) < 3072 {
		goto f
	}
br:
	*(*int32)(unsafe.Add(a, uint32(e))) = aO & 255
	N = 1
	goto s
bq:
	if 2047 < uint32(aO) {
		goto br
	}
	goto f
bo:
	cd = 1
	goto bp
bn:
	N = 0
	goto s
g:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+224))
	if cn == 0 {
		goto bs
	}
	m.StepsLeft = c - 1
	co = Fn17515(m, cn, b, e, d)
	a = m.M
	c = m.StepsLeft
	cp = co >> 31
	cq = co ^ cp - cp
	goto az
av:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+201)))
	if eB&1 == 0 {
		goto g
	}
	goto aw
ay:
	eG = *(*int32)(unsafe.Add(a, uint32(w)+188))
	ci = 2
	cj = 1
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b>>10<<(uint(cj)%32)))))
	ck = *(*int32)(unsafe.Add(a, uint32(ag+int32(uint32(b)>>(uint(ci)%32))&252+eH<<(uint(ci)%32))))
	cl = b & 15
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(eG+ck<<5&2097120+cl<<(uint(cj)%32)))))
	aT = 0
	if base.B2i32(int32(uint32(ck)>>(uint(cl)%32))&65536 == aT)&(base.B2i32(aS == aT)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == aT)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if uint32(aS) < 256 {
		goto bt
	}
	cm = 2
bu:
	O = cm
	goto t
ax:
	eD = *(*int32)(unsafe.Add(a, uint32(w)+188))
	ah = 1
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b>>10<<(uint(ah)%32)))))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ag+int32(uint32(b)>>3)&126+eE<<(uint(ah)%32)))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(eD+b&15<<(uint(ah)%32)+eF<<(uint(ah)%32)))))
	if d != 0 {
		goto bv
	}
	if uint32(aR) < 3072 {
		goto g
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(e))) = aR & 255
	O = 1
	goto t
bv:
	if 2047 < uint32(aR) {
		goto bw
	}
	goto g
bt:
	cm = 1
	goto bu
bs:
	O = 0
	goto t
h:
	cw = *(*int32)(unsafe.Add(a, uint32(x)+224))
	if cw == 0 {
		goto bx
	}
	m.StepsLeft = c - 1
	cx = Fn17515(m, cw, b, e, d)
	a = m.M
	c = m.StepsLeft
	cy = cx >> 31
	cz = cx ^ cy - cy
	goto aE
aA:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+201)))
	if eI&1 == 0 {
		goto h
	}
	goto aB
aD:
	eN = *(*int32)(unsafe.Add(a, uint32(x)+188))
	cr = 2
	cs = 1
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(ai+b>>10<<(uint(cs)%32)))))
	ct = *(*int32)(unsafe.Add(a, uint32(ai+int32(uint32(b)>>(uint(cr)%32))&252+eO<<(uint(cr)%32))))
	cu = b & 15
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(eN+ct<<5&2097120+cu<<(uint(cs)%32)))))
	aW = 0
	if base.B2i32(int32(uint32(ct)>>(uint(cu)%32))&65536 == aW)&(base.B2i32(aV == aW)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == aW)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if uint32(aV) < 256 {
		goto by
	}
	cv = 2
bz:
	P = cv
	goto u
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(x)+188))
	aj = 1
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+b>>10<<(uint(aj)%32)))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(ai+int32(uint32(b)>>3)&126+eL<<(uint(aj)%32)))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(eK+b&15<<(uint(aj)%32)+eM<<(uint(aj)%32)))))
	if d != 0 {
		goto bA
	}
	if uint32(aU) < 3072 {
		goto h
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(e))) = aU & 255
	P = 1
	goto u
bA:
	if 2047 < uint32(aU) {
		goto bB
	}
	goto h
by:
	cv = 1
	goto bz
bx:
	P = 0
	goto u
i:
	cF = *(*int32)(unsafe.Add(a, uint32(y)+224))
	if cF == 0 {
		goto bC
	}
	m.StepsLeft = c - 1
	cG = Fn17515(m, cF, b, e, d)
	a = m.M
	c = m.StepsLeft
	cH = cG >> 31
	cI = cG ^ cH - cH
	goto aJ
aF:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+201)))
	if eP&1 == 0 {
		goto i
	}
	goto aG
aI:
	eU = *(*int32)(unsafe.Add(a, uint32(y)+188))
	cA = 2
	cB = 1
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(ak+b>>10<<(uint(cB)%32)))))
	cC = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>(uint(cA)%32))&252+eV<<(uint(cA)%32))))
	cD = b & 15
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(eU+cC<<5&2097120+cD<<(uint(cB)%32)))))
	aZ = 0
	if base.B2i32(int32(uint32(cC)>>(uint(cD)%32))&65536 == aZ)&(base.B2i32(aY == aZ)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == aZ)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if uint32(aY) < 256 {
		goto bD
	}
	cE = 2
bE:
	Q = cE
	goto v
aH:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+188))
	al = 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(ak+b>>10<<(uint(al)%32)))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>3)&126+eS<<(uint(al)%32)))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(eR+b&15<<(uint(al)%32)+eT<<(uint(al)%32)))))
	if d != 0 {
		goto bF
	}
	if uint32(aX) < 3072 {
		goto i
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(e))) = aX & 255
	Q = 1
	goto v
bF:
	if 2047 < uint32(aX) {
		goto bG
	}
	goto i
bD:
	cE = 1
	goto bE
bC:
	Q = 0
	goto v
j:
	cO = *(*int32)(unsafe.Add(a, uint32(z)+224))
	if cO == 0 {
		goto bH
	}
	m.StepsLeft = c - 1
	cP = Fn17515(m, cO, b, e, d)
	a = m.M
	c = m.StepsLeft
	cQ = cP >> 31
	cR = cP ^ cQ - cQ
	goto aO
aK:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+201)))
	if eW&1 == 0 {
		goto j
	}
	goto aL
aN:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)+188))
	cJ = 2
	cK = 1
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(am+b>>10<<(uint(cK)%32)))))
	cL = *(*int32)(unsafe.Add(a, uint32(am+int32(uint32(b)>>(uint(cJ)%32))&252+e2<<(uint(cJ)%32))))
	cM = b & 15
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(e1+cL<<5&2097120+cM<<(uint(cK)%32)))))
	a2 = 0
	if base.B2i32(int32(uint32(cL)>>(uint(cM)%32))&65536 == a2)&(base.B2i32(a1 == a2)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == a2)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if uint32(a1) < 256 {
		goto bI
	}
	cN = 2
bJ:
	R = cN
	goto w
aM:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+188))
	an = 1
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(am+b>>10<<(uint(an)%32)))))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(am+int32(uint32(b)>>3)&126+eZ<<(uint(an)%32)))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(eY+b&15<<(uint(an)%32)+e0<<(uint(an)%32)))))
	if d != 0 {
		goto bK
	}
	if uint32(a0) < 3072 {
		goto j
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 & 255
	R = 1
	goto w
bK:
	if 2047 < uint32(a0) {
		goto bL
	}
	goto j
bI:
	cN = 1
	goto bJ
bH:
	R = 0
	goto w
k:
	cX = *(*int32)(unsafe.Add(a, uint32(A)+224))
	if cX == 0 {
		goto bM
	}
	m.StepsLeft = c - 1
	cY = Fn17515(m, cX, b, e, d)
	a = m.M
	c = m.StepsLeft
	cZ = cY >> 31
	c0 = cY ^ cZ - cZ
	goto aT
aP:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+201)))
	if e3&1 == 0 {
		goto k
	}
	goto aQ
aS:
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+188))
	cS = 2
	cT = 1
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b>>10<<(uint(cT)%32)))))
	cU = *(*int32)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>(uint(cS)%32))&252+e9<<(uint(cS)%32))))
	cV = b & 15
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(e8+cU<<5&2097120+cV<<(uint(cT)%32)))))
	a5 = 0
	if base.B2i32(int32(uint32(cU)>>(uint(cV)%32))&65536 == a5)&(base.B2i32(a4 == a5)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == a5)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if uint32(a4) < 256 {
		goto bN
	}
	cW = 2
bO:
	S = cW
	goto x
aR:
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+188))
	ap = 1
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b>>10<<(uint(ap)%32)))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>3)&126+e6<<(uint(ap)%32)))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(e5+b&15<<(uint(ap)%32)+e7<<(uint(ap)%32)))))
	if d != 0 {
		goto bP
	}
	if uint32(a3) < 3072 {
		goto k
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 & 255
	S = 1
	goto x
bP:
	if 2047 < uint32(a3) {
		goto bQ
	}
	goto k
bN:
	cW = 1
	goto bO
bM:
	S = 0
	goto x
l:
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+224))
	if c6 == 0 {
		goto bR
	}
	m.StepsLeft = c - 1
	c7 = Fn17515(m, c6, b, e, d)
	a = m.M
	c = m.StepsLeft
	c8 = c7 >> 31
	c9 = c7 ^ c8 - c8
	goto aY
aU:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(B)+201)))
	if fa&1 == 0 {
		goto l
	}
	goto aV
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(B)+188))
	c1 = 2
	c2 = 1
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(aq+b>>10<<(uint(c2)%32)))))
	c3 = *(*int32)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>(uint(c1)%32))&252+fg<<(uint(c1)%32))))
	c4 = b & 15
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ff+c3<<5&2097120+c4<<(uint(c2)%32)))))
	a8 = 0
	if base.B2i32(int32(uint32(c3)>>(uint(c4)%32))&65536 == a8)&(base.B2i32(a7 == a8)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == a8)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if uint32(a7) < 256 {
		goto bS
	}
	c5 = 2
bT:
	T = c5
	goto y
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(B)+188))
	ar = 1
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(aq+b>>10<<(uint(ar)%32)))))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>3)&126+fd<<(uint(ar)%32)))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(fc+b&15<<(uint(ar)%32)+fe<<(uint(ar)%32)))))
	if d != 0 {
		goto bU
	}
	if uint32(a6) < 3072 {
		goto l
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a6 & 255
	T = 1
	goto y
bU:
	if 2047 < uint32(a6) {
		goto bV
	}
	goto l
bS:
	c5 = 1
	goto bT
bR:
	T = 0
	goto y
m:
	df = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if df == 0 {
		goto bW
	}
	m.StepsLeft = c - 1
	dg = Fn17515(m, df, b, e, d)
	a = m.M
	c = m.StepsLeft
	dh = dg >> 31
	di = dg ^ dh - dh
	goto a3
aZ:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if fh&1 == 0 {
		goto m
	}
	goto a0
a2:
	fm = *(*int32)(unsafe.Add(a, uint32(C)+188))
	da = 2
	db = 1
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(as+b>>10<<(uint(db)%32)))))
	dc = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(b)>>(uint(da)%32))&252+fn<<(uint(da)%32))))
	dd = b & 15
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(fm+dc<<5&2097120+dd<<(uint(db)%32)))))
	bb = 0
	if base.B2i32(int32(uint32(dc)>>(uint(dd)%32))&65536 == bb)&(base.B2i32(ba == bb)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == bb)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if uint32(ba) < 256 {
		goto bX
	}
	de = 2
bY:
	U = de
	goto z
a1:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+188))
	at = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(as+b>>10<<(uint(at)%32)))))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(b)>>3)&126+fk<<(uint(at)%32)))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(fj+b&15<<(uint(at)%32)+fl<<(uint(at)%32)))))
	if d != 0 {
		goto bZ
	}
	if uint32(a9) < 3072 {
		goto m
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 & 255
	U = 1
	goto z
bZ:
	if 2047 < uint32(a9) {
		goto b0
	}
	goto m
bX:
	de = 1
	goto bY
bW:
	U = 0
	goto z
n:
	do = *(*int32)(unsafe.Add(a, uint32(D)+224))
	if do == 0 {
		goto b1
	}
	m.StepsLeft = c - 1
	dp = Fn17515(m, do, b, e, d)
	a = m.M
	c = m.StepsLeft
	dq = dp >> 31
	dr = dp ^ dq - dq
	goto a8
a4:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(D)+201)))
	if fo&1 == 0 {
		goto n
	}
	goto a5
a7:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+188))
	dj = 2
	dk = 1
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(au+b>>10<<(uint(dk)%32)))))
	dl = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(b)>>(uint(dj)%32))&252+fu<<(uint(dj)%32))))
	dm = b & 15
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(ft+dl<<5&2097120+dm<<(uint(dk)%32)))))
	be = 0
	if base.B2i32(int32(uint32(dl)>>(uint(dm)%32))&65536 == be)&(base.B2i32(bd == be)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == be)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if uint32(bd) < 256 {
		goto b2
	}
	dn = 2
b3:
	V = dn
	goto A
a6:
	fq = *(*int32)(unsafe.Add(a, uint32(D)+188))
	av = 1
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(au+b>>10<<(uint(av)%32)))))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(b)>>3)&126+fr<<(uint(av)%32)))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(fq+b&15<<(uint(av)%32)+fs<<(uint(av)%32)))))
	if d != 0 {
		goto b4
	}
	if uint32(bc) < 3072 {
		goto n
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc & 255
	V = 1
	goto A
b4:
	if 2047 < uint32(bc) {
		goto b5
	}
	goto n
b2:
	dn = 1
	goto b3
b1:
	V = 0
	goto A
o:
	dx = *(*int32)(unsafe.Add(a, uint32(E)+224))
	if dx == 0 {
		goto b6
	}
	m.StepsLeft = c - 1
	dy = Fn17515(m, dx, b, e, d)
	a = m.M
	c = m.StepsLeft
	dz = dy >> 31
	dA = dy ^ dz - dz
	goto bd
a9:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+201)))
	if fv&1 == 0 {
		goto o
	}
	goto ba
bc:
	fA = *(*int32)(unsafe.Add(a, uint32(E)+188))
	ds = 2
	dt = 1
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(aw+b>>10<<(uint(dt)%32)))))
	du = *(*int32)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>(uint(ds)%32))&252+fB<<(uint(ds)%32))))
	dv = b & 15
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(fA+du<<5&2097120+dv<<(uint(dt)%32)))))
	bh = 0
	if base.B2i32(int32(uint32(du)>>(uint(dv)%32))&65536 == bh)&(base.B2i32(bg == bh)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == bh)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if uint32(bg) < 256 {
		goto b7
	}
	dw = 2
b8:
	W = dw
	goto B
bb:
	fx = *(*int32)(unsafe.Add(a, uint32(E)+188))
	ax = 1
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(aw+b>>10<<(uint(ax)%32)))))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>3)&126+fy<<(uint(ax)%32)))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(fx+b&15<<(uint(ax)%32)+fz<<(uint(ax)%32)))))
	if d != 0 {
		goto b9
	}
	if uint32(bf) < 3072 {
		goto o
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(e))) = bf & 255
	W = 1
	goto B
b9:
	if 2047 < uint32(bf) {
		goto ca
	}
	goto o
b7:
	dw = 1
	goto b8
b6:
	W = 0
	goto B
p:
	dG = *(*int32)(unsafe.Add(a, uint32(F)+224))
	if dG == 0 {
		goto cb
	}
	m.StepsLeft = c - 1
	dH = Fn17515(m, dG, b, e, d)
	a = m.M
	c = m.StepsLeft
	dI = dH >> 31
	dJ = dH ^ dI - dI
	goto bi
be:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+201)))
	if fC&1 == 0 {
		goto p
	}
	goto bf
bh:
	fH = *(*int32)(unsafe.Add(a, uint32(F)+188))
	dB = 2
	dC = 1
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(ay+b>>10<<(uint(dC)%32)))))
	dD = *(*int32)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>(uint(dB)%32))&252+fI<<(uint(dB)%32))))
	dE = b & 15
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(fH+dD<<5&2097120+dE<<(uint(dC)%32)))))
	bk = 0
	if base.B2i32(int32(uint32(dD)>>(uint(dE)%32))&65536 == bk)&(base.B2i32(bj == bk)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == bk)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if uint32(bj) < 256 {
		goto cc
	}
	dF = 2
cd:
	X = dF
	goto C
bg:
	fE = *(*int32)(unsafe.Add(a, uint32(F)+188))
	az = 1
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(ay+b>>10<<(uint(az)%32)))))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>3)&126+fF<<(uint(az)%32)))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(fE+b&15<<(uint(az)%32)+fG<<(uint(az)%32)))))
	if d != 0 {
		goto ce
	}
	if uint32(bi) < 3072 {
		goto p
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(e))) = bi & 255
	X = 1
	goto C
ce:
	if 2047 < uint32(bi) {
		goto cf
	}
	goto p
cc:
	dF = 1
	goto cd
cb:
	X = 0
	goto C
bj:
	dK = i * 5
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[27]))))
	aA = 0
	dL = fJ
cg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(aA+(g+9)))) = uint8(dL)
	dM = aA + 1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dK+43740689+aA))))
	if dN != 0 {
		aA = dM
		dL = dN
		goto cg
	}
	dO = dM
	dP = i
	goto bk
q:
	dY = *(*int32)(unsafe.Add(a, uint32(G)+224))
	if dY == 0 {
		goto ch
	}
	m.StepsLeft = c - 1
	dZ = Fn17515(m, dY, b, bo, d)
	a = m.M
	c = m.StepsLeft
	d0 = dZ >> 31
	d1 = dZ ^ d0 - d0
	goto al
ah:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+201)))
	if fM&1 == 0 {
		goto q
	}
	goto ai
ak:
	fR = *(*int32)(unsafe.Add(a, uint32(G)+188))
	dT = 2
	dU = 1
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(aB+b>>10<<(uint(dU)%32)))))
	dV = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(b)>>(uint(dT)%32))&252+fS<<(uint(dT)%32))))
	dW = b & 15
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(fR+dV<<5&2097120+dW<<(uint(dU)%32)))))
	br = 0
	if base.B2i32(int32(uint32(dV)>>(uint(dW)%32))&65536 == br)&(base.B2i32(bq == br)|base.B2i32(d|base.B2i32(uint32(b-57344) < 6400) == br)&base.B2i32(131071 < uint32(b-983040))) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq
	if uint32(bq) < 256 {
		goto ci
	}
	dX = 2
cj:
	n = dX
	goto r
aj:
	fO = *(*int32)(unsafe.Add(a, uint32(G)+188))
	aC = 1
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(aB+b>>10<<(uint(aC)%32)))))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(aB+int32(uint32(b)>>3)&126+fP<<(uint(aC)%32)))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(fO+b&15<<(uint(aC)%32)+fQ<<(uint(aC)%32)))))
	if d != 0 {
		goto ck
	}
	if uint32(bp) < 3072 {
		goto q
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp & 255
	n = 1
	goto r
ck:
	if 2047 < uint32(bp) {
		goto cl
	}
	goto q
ci:
	dX = 1
	goto cj
ch:
	n = 0
	goto r
am:
	bu = u
	bv = n
	goto ao
cm:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	J = by
	aG = aE
	goto ab
Z:
	ec = aa - t
	if uint32(ec) <= uint32(aa) {
		goto cn
	}
	by = 0
co:
	ed = l
	bz = g + 9
	bA = by
	aE = t
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA == 0 {
		goto cm
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(fY)
	aF = 1
	ee = aE + aF
	ef = ed - aF
	if ef != 0 {
		ed = ef
		bz = bz + aF
		bA = bA - aF
		aE = ee
		goto cp
	}
	eg = l
	bB = ee
	goto aa
cn:
	by = ec
	goto co
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bC)+63)))
	f0 = ej + 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+63)) = uint8(f0)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+9+J))))
	*(*uint8)(unsafe.Add(a, uint32(bC+ej+76))) = uint8(f1)
	bD = ei
	goto ad
}
func Fn17703(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cq, cr, aX, gg, cs, ct, gh, aL, gi, gj, aY, aZ, gk, cu, cv, gl int32
	var cw, gm, gn, cx, cy, cz, cA, gp, gq, gr, gs, cB, gt, cC, a0, gu int32
	var cD, cE, cF, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var cG, a1, gI, cH, cI, gJ, aM, gK, gL, a2, a3, gM, cJ, cK, gN, cL int32
	var gO, gP, cM, cN, cO, cP, gQ, gR, gS, c, cQ, a4, gT, cR, cS, cT int32
	var az, aA, gU, a5, a6, gV, a7, cU, f, cV, cW, cX, F, a8, gW, gX int32
	var gY, gZ, g0, g1, g2, cY, g3, g4, g5, a9, g6, g7, g8, g9, ba, ha int32
	var hb, hc, A, G, hd, cZ, c0, he, bb, bc, hf, bd, c1, g, c2, c3 int32
	var c4, H, c5, hg, hh, B, I, hi, c6, c7, hj, be, bf, hk, bg, c8 int32
	var h, c9, da, db, J, dc, dd, hl, al, K, hm, de, df, hn, bh, bi int32
	var ho, bj, dg, i, dh, di, dj, L, dk, dl, hp, hq, aN, dm, dn, bk int32
	var hr, do, dp, dq, dr, am, hs, an, N, ds, bl, dt, du, ht, bm, bn int32
	var hu, bo, dv, j, dw, dx, dy, O, dz, P, C, aO, hv, ao, dA, dB int32
	var aB, dC, dD, hw, bp, bq, hx, br, dE, k, dF, dG, dH, Q, dI, aC int32
	var ap, hy, dJ, dK, hz, bs, bt, hA, bu, dL, l, dM, dN, dO, R, dP int32
	var dQ, hB, aD, aq, hC, dR, dS, hD, bv, bw, hE, bx, dT, n, dU, dV int32
	var dW, S, by, aP, hF, dX, hG, ar, as, hH, dY, dZ, hI, bz, bA, hJ int32
	var bB, d0, o, d1, d2, d3, T, d4, d5, hK, d6, d7, hL, d8, hM, bC int32
	var bD, hN, bE, d9, p, ea, eb, ec, U, ed, ee, hO, ef, eg, bF, eh int32
	var hP, ei, ej, bG, hQ, ek, el, d, aE, aF, aQ, hR, bH, bI, hS, bJ int32
	var em, q, en, eo, ep, V, bK, hT, aR, hU, hV, hW, hX, bL, hY, hZ int32
	var at, W, eq, bM, er, es, h0, bN, bO, h1, bP, et, r, eu, ev, ew int32
	var X, ex, bQ, ey, h2, h3, aG, ez, au, eA, eB, eC, h4, bR, bS, h5 int32
	var bT, eD, s, eE, eF, eG, Y, eH, eI, h6, bU, av, Z, h7, eJ, eK int32
	var h8, bV, bW, h9, bX, eL, t, eM, eN, eO, aa, eP, eQ, ia, ib, aS int32
	var eR, eS, bY, ic, eT, eU, id, aH, aw, ie, eV, eW, e, ig, bZ, b0 int32
	var ih, b1, eX, u, eY, eZ, e0, ab, e1, ax, ac, ii, e2, e3, ij, b2 int32
	var b3, ik, b4, e4, v, e5, e6, e7, ad, e8, e9, il, im, D, fa, fb int32
	var ae, in, io, fc, fd, ip, b5, b6, iq, b7, fe, w, ff, fg, fh, af int32
	var fi, E, ag, ir, fj, fk, is, b8, b9, it, ca, fl, x, fm, fn, fo int32
	var ah, fp, fq, iu, iv, fr, fs, ft, fu, fv, iw, aI, aT, ix, fw, fx int32
	var aJ, aK, iy, cb, cc, iz, cd, fy, y, fz, fA, fB, ai, fC, ay, aj int32
	var iA, fD, fE, iB, ce, cf, iC, cg, fF, z, fG, fH, fI, ak, fJ, fK int32
	var iD, iE, aU, fL, fM, ch, iF, fN, iG, iH, fO, fP, iI, fQ, ci, iJ int32
	var fR, fS, iK, aV, iL, iM, cj, ck, iN, fT, fU, iO, fV, iP, iQ, fW int32
	var fX, fY, fZ, iR, iS, iT, iU, f0, iV, f1, cl, iW, f2, f3, f4, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, f5, cm, ja, f6 int32
	var f7, jb, aW, jc, jd, cn, co, je, f8, f9, jf, ga, jg, jh, gb, gc int32
	var gd, ge, ji, jj int32
	var jk, jl, jm, jn, cp, gf, jo int64
	cq = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gg = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(aX)+4)))
	if cs < cq {
		goto L
	}
	ct = cs >> 5
M:
	if cr == ct {
		goto B
	}
	m.StepsLeft = b - 1
	gh = Fn15624(m, aX, cr)
	a = m.M
	b = m.StepsLeft
	if gh != 42 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+48)))
	if gi == 1 {
		goto N
	}
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+48)) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(aL)+52)) = cq
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(aZ)+4)))
	if cu < 0 {
		goto O
	}
	cv = cu >> 5
P:
	if aY != cv {
		goto Q
	}
	cx = aY
	cy = aL
	cz = 2
R:
	cA = cx + cz
	*(*int32)(unsafe.Add(a, uint32(cy)+152)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cA
	m.StepsLeft = b - 1
	Fn17717(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(gp)+156)) = gq
B:
	gr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gr {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cB = gs + 136
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(cB))) = gt
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gu = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(a0)+4)))
	if cD < 0 {
		goto T
	}
	cE = cD >> 5
U:
	if cC == cE {
		goto E
	}
	m.StepsLeft = b - 1
	cF = Fn15624(m, a0, cC)
	a = m.M
	b = m.StepsLeft
	switch cF + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto c
	case 38:
		goto V
	case 44:
		goto W
	case 46:
		goto X
	case 165:
		goto Y
	default:
	}
	if cF != 8240 {
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(gx)+129)) = uint8(gy)
c:
	m.StepsLeft = b - 1
	Fn17717(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gF <= 0 {
		goto S
	}
Z:
	gH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gH {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gI = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(a1)+4)))
	if cH < 0 {
		goto aa
	}
	cI = cH >> 5
ab:
	if cG == cI {
		goto C
	}
	m.StepsLeft = b - 1
	gJ = Fn15624(m, a1, cG)
	a = m.M
	b = m.StepsLeft
	if gJ != 42 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	if gK == 1 {
		goto ac
	}
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+48)) = uint8(gL)
	*(*int32)(unsafe.Add(a, uint32(aM)+52)) = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gM = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(a3)+4)))
	if cJ < 0 {
		goto ad
	}
	cK = cJ >> 5
ae:
	if a2 != cK {
		goto af
	}
	cM = a2
	cN = aM
	cO = 2
ag:
	cP = cM + cO
	*(*int32)(unsafe.Add(a, uint32(cN)+152)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cP
	m.StepsLeft = b - 1
	Fn17717(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(gQ)+156)) = gR
C:
	gS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gS {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gT = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(a4)+4)))
	if cR < 0 {
		goto ah
	}
	cS = cR >> 5
ai:
	if cQ == cS {
		goto F
	}
	cT = c + 56
	az = a4
	aA = cQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(az)+4)))
	if a5 < 0 {
		goto ak
	}
	a6 = a5 >> 5
al:
	if uint32(a6) <= uint32(aA) {
		F = 65535
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if a5&2 != 0 {
		goto am
	}
	a7 = gV
an:
	cU = a7 + aA<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	if f&63488 != 55296 {
		F = f
		goto d
	}
	if f&1024 == 0 {
		goto ao
	}
	if aA <= 0 {
		F = f
		goto d
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cU-2))))
	if cX&64512 != 55296 {
		F = f
		goto d
	}
	F = f + cX<<10 - 56613888
d:
	a8 = F
ap:
	if 10 <= uint32(a8-48) {
		goto aq
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < g8 {
		goto ar
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g9 + ba
	jn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = jn + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ha + ba
	hb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hb + ba
	hc = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if base.B2i32(hc == 0) == 0 {
		B = A
		I = G
		goto G
	}
	hd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if cZ < 0 {
		goto as
	}
	c0 = cZ >> 5
at:
	if G == c0 {
		B = A
		I = G
		goto G
	}
	he = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if bb < 0 {
		goto au
	}
	bc = bb >> 5
av:
	if uint32(bc) <= uint32(G) {
		H = 65535
		goto e
	}
	hf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bb&2 != 0 {
		goto aw
	}
	bd = hf
ax:
	c1 = bd + G<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	if g&63488 != 55296 {
		H = g
		goto e
	}
	if g&1024 == 0 {
		goto ay
	}
	if G <= 0 {
		H = g
		goto e
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c1-2))))
	if c4&64512 != 55296 {
		H = g
		goto e
	}
	H = g + c4<<10 - 56613888
e:
	c5 = H
az:
	if c5 == 48 {
		goto A
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	B = hg
	I = hh
G:
	hi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if c6 < 0 {
		goto aA
	}
	c7 = c6 >> 5
aB:
	if c7 != I {
		goto aC
	}
	dd = 207
aD:
	m.StepsLeft = b - 1
	Fn16960(m, cT, base.I32_extend8_s(dd), 0, 1)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto H
	}
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if de < 0 {
		goto aE
	}
	df = de >> 5
aF:
	if al != df {
		goto aG
	}
	aN = K
	dm = al
	dn = 2
aH:
	bk = dm + dn
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bk
	hr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	do = int32(*(*int16)(unsafe.Add(a, uint32(aN)+4)))
	if do < 0 {
		goto aI
	}
	dp = do >> 5
aJ:
	if bk != dp {
		az = aN
		aA = bk
		goto aj
	}
F:
	cp = *(*int64)(unsafe.Add(a, uint32(c)))
	dq = base.I32_wrap_i64(int64(uint64(cp) >> 16))
	dr = 65535
	if base.B2i32(dq&dr == dr)|base.B2i32(cp&65535 != 0) == 0 {
		goto aK
	}
	gf = 281470681743360
	if dq&65535|base.B2i32(cp&gf == gf) != 0 {
		goto aL
	}
	am = 65799
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
aL:
	hs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hs {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ds = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	dt = bl >> 5
	if bl < 0 {
		goto aM
	}
	du = dt
aN:
	if an != du {
		goto aO
	}
	ao = an
	dA = bl
	dB = dt
	aB = N
	dC = ds
aP:
	if dA < 0 {
		goto aQ
	}
	dD = dB
aR:
	if dD == ao {
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(aB)+4)))
	if bp < 0 {
		goto aS
	}
	bq = bp >> 5
aT:
	if uint32(bq) <= uint32(ao) {
		Q = 65535
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if bp&2 != 0 {
		goto aU
	}
	br = hx
aV:
	dE = br + ao<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	if k&63488 != 55296 {
		Q = k
		goto f
	}
	if k&1024 == 0 {
		goto aW
	}
	if ao <= 0 {
		Q = k
		goto f
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dE-2))))
	if dH&64512 != 55296 {
		Q = k
		goto f
	}
	Q = k + dH<<10 - 56613888
f:
	dI = Q
aX:
	if dI != 164 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hy = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if dJ < 0 {
		goto aY
	}
	dK = dJ >> 5
aZ:
	if aC == dK {
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if bs < 0 {
		goto a0
	}
	bt = bs >> 5
a1:
	if uint32(bt) <= uint32(aC) {
		R = 65535
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if bs&2 != 0 {
		goto a2
	}
	bu = hA
a3:
	dL = bu + aC<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if l&63488 != 55296 {
		R = l
		goto g
	}
	if l&1024 == 0 {
		goto a4
	}
	if aC <= 0 {
		R = l
		goto g
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dL-2))))
	if dO&64512 != 55296 {
		R = l
		goto g
	}
	R = l + dO<<10 - 56613888
g:
	dP = R
a5:
	if uint32(dP) < 65536 {
		goto a6
	}
	dQ = 2
a7:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aD = dQ + hB
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(aq)+4)))
	if dR < 0 {
		goto a8
	}
	dS = dR >> 5
a9:
	if aD == dS {
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(aq)+4)))
	if bv < 0 {
		goto ba
	}
	bw = bv >> 5
bb:
	if uint32(bw) <= uint32(aD) {
		S = 65535
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if bv&2 != 0 {
		goto bc
	}
	bx = hE
bd:
	dT = bx + aD<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if n&63488 != 55296 {
		S = n
		goto h
	}
	if n&1024 == 0 {
		goto be
	}
	if aD <= 0 {
		S = n
		goto h
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dT-2))))
	if dW&64512 != 55296 {
		S = n
		goto h
	}
	S = n + dW<<10 - 56613888
h:
	by = S
bf:
	if base.B2i32(10 <= uint32(by-48))&base.B2i32(by != 35) != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hF = 257
	*(*uint16)(unsafe.Add(a, uint32(aP)+130)) = uint16(hF)
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+40)) = uint8(dX)
	hG = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	*(*int32)(unsafe.Add(a, uint32(aP)+44)) = hG + dX
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(as)+4)))
	if dY < 0 {
		goto bg
	}
	dZ = dY >> 5
bh:
	if ar != dZ {
		goto bi
	}
	d6 = 2
	d7 = ar
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = d7 + d6
bk:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hQ = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ek = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if ek < ei {
		goto bl
	}
	el = ek >> 5
bm:
	if ej == el {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aE = bG
	aF = ej
	aQ = ei
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bH = int32(*(*int16)(unsafe.Add(a, uint32(aE)+4)))
	if bH < 0 {
		goto bo
	}
	bI = bH >> 5
bp:
	if uint32(bI) <= uint32(aF) {
		V = 65535
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if bH&2 != 0 {
		goto bq
	}
	bJ = hS
br:
	em = bJ + aF<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	if q&63488 != 55296 {
		V = q
		goto i
	}
	if q&1024 == 0 {
		goto bs
	}
	if aF <= 0 {
		V = q
		goto i
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(em-2))))
	if ep&64512 != 55296 {
		V = q
		goto i
	}
	V = q + ep<<10 - 56613888
i:
	bK = V
bt:
	if 10 <= uint32(bK-48) {
		goto bu
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 < hW {
		goto bv
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hX + bL
	hY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hY + bL
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hZ + bL
	at = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	eq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bM = int32(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	er = bM >> 5
	if bM < 0 {
		goto bw
	}
	es = er
bx:
	if at != es {
		goto by
	}
	aG = W
	ez = bM
	au = at
	eA = eq
	eB = er
bz:
	if ez < 0 {
		goto bA
	}
	eC = eB
bB:
	if eC != au {
		goto bC
	}
	eI = 207
bD:
	m.StepsLeft = b - 1
	Fn16960(m, d+56, base.I32_extend8_s(eI), aQ, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto H
	}
	bU = 0
I:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	h7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eJ = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if eJ < 0 {
		goto bE
	}
	eK = eJ >> 5
bF:
	if av != eK {
		goto bG
	}
	aS = Z
	eR = 2
	eS = av
bH:
	bY = eS + eR
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bY
	ic = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	eT = int32(*(*int16)(unsafe.Add(a, uint32(aS)+4)))
	if eT < 0 {
		goto bI
	}
	eU = eT >> 5
bJ:
	if bY != eU {
		aE = aS
		aF = bY
		aQ = bU
		goto bn
	}
b:
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < id {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ie = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(aw)+4)))
	if eV < 0 {
		goto bK
	}
	eW = eV >> 5
bL:
	if aH == eW {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(aw)+4)))
	if bZ < 0 {
		goto bM
	}
	b0 = bZ >> 5
bN:
	if uint32(b0) <= uint32(aH) {
		ab = 65535
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if bZ&2 != 0 {
		goto bO
	}
	b1 = ih
bP:
	eX = b1 + aH<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	if u&63488 != 55296 {
		ab = u
		goto j
	}
	if u&1024 == 0 {
		goto bQ
	}
	if aH <= 0 {
		ab = u
		goto j
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eX-2))))
	if e0&64512 != 55296 {
		ab = u
		goto j
	}
	ab = u + e0<<10 - 56613888
j:
	e1 = ab
bR:
	if e1 != 69 {
		goto z
	}
	jo = int64(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if jo<<16 != 4294901760 {
		goto bS
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ii = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e2 = int32(*(*int16)(unsafe.Add(a, uint32(ac)+4)))
	if e2 < 0 {
		goto bT
	}
	e3 = e2 >> 5
bU:
	if ax != e3 {
		goto bV
	}
	D = ac
	fa = 2
	fb = ax
bW:
	ae = fb + fa
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ae
	in = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = in + 1
	io = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fc = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if fc < 0 {
		goto bX
	}
	fd = fc >> 5
bY:
	if ae == fd {
		aI = D
		aT = ae
		goto J
	}
	ip = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if b5 < 0 {
		goto bZ
	}
	b6 = b5 >> 5
b0:
	if uint32(b6) <= uint32(ae) {
		af = 65535
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if b5&2 != 0 {
		goto b1
	}
	b7 = iq
b2:
	fe = b7 + ae<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(fe))))
	if w&63488 != 55296 {
		af = w
		goto k
	}
	if w&1024 == 0 {
		goto b3
	}
	if ae <= 0 {
		af = w
		goto k
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(fe-2))))
	if fh&64512 != 55296 {
		af = w
		goto k
	}
	af = w + fh<<10 - 56613888
k:
	fi = af
b4:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if fi != 43 {
		aI = E
		aT = ag
		goto J
	}
	ir = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fj = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if fj < 0 {
		goto b5
	}
	fk = fj >> 5
b6:
	if fk != ag {
		goto b7
	}
	fr = E
	fs = ag
	ft = 2
b8:
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+120)) = uint8(fu)
	fv = fs + ft
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = fv
	iw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iw + fu
	aI = fr
	aT = fv
J:
	ix = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fw = int32(*(*int16)(unsafe.Add(a, uint32(aI)+4)))
	if fw < 0 {
		goto b9
	}
	fx = fw >> 5
ca:
	if aT == fx {
		goto z
	}
	aJ = aI
	aK = aT
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cb = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+4)))
	if cb < 0 {
		goto cc
	}
	cc = cb >> 5
cd:
	if uint32(cc) <= uint32(aK) {
		ai = 65535
		goto l
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if cb&2 != 0 {
		goto ce
	}
	cd = iz
cf:
	fy = cd + aK<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	if y&63488 != 55296 {
		ai = y
		goto l
	}
	if y&1024 == 0 {
		goto cg
	}
	if aK <= 0 {
		ai = y
		goto l
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(fy-2))))
	if fB&64512 != 55296 {
		ai = y
		goto l
	}
	ai = y + fB<<10 - 56613888
l:
	fC = ai
ch:
	if fC != 48 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iA = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fD = int32(*(*int16)(unsafe.Add(a, uint32(aj)+4)))
	if fD < 0 {
		goto ci
	}
	fE = fD >> 5
cj:
	if ay != fE {
		goto ck
	}
	aU = aj
	fL = 2
	fM = ay
cl:
	ch = fM + fL
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ch
	iF = *(*int32)(unsafe.Add(a, uint32(e)+124))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = iF + fN
	iG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iG + fN
	iH = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fO = int32(*(*int16)(unsafe.Add(a, uint32(aU)+4)))
	if fO < 0 {
		goto cm
	}
	fP = fO >> 5
cn:
	if ch != fP {
		aJ = aU
		aK = ch
		goto cb
	}
z:
	iI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iI {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	fR = int32(*(*int16)(unsafe.Add(a, uint32(ci)+4)))
	if fR < 0 {
		goto co
	}
	fS = fR >> 5
cp:
	if fQ == fS {
		goto D
	}
	m.StepsLeft = b - 1
	iK = Fn15624(m, ci, fQ)
	a = m.M
	b = m.StepsLeft
	if iK != 42 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+48)))
	if iL == 1 {
		goto cq
	}
	iM = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+48)) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(aV)+52)) = 2
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iN = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	fT = int32(*(*int16)(unsafe.Add(a, uint32(ck)+4)))
	if fT < 0 {
		goto cr
	}
	fU = fT >> 5
cs:
	if cj != fU {
		goto ct
	}
	fW = cj
	fX = aV
	fY = 2
cu:
	fZ = fW + fY
	*(*int32)(unsafe.Add(a, uint32(fX)+152)) = fZ
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = fZ
	m.StepsLeft = b - 1
	Fn17717(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(iR)+156)) = iS
D:
	iT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iT {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	f0 = iU + 144
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(f0))) = iV
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iW = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	f2 = int32(*(*int16)(unsafe.Add(a, uint32(cl)+4)))
	if f2 < 0 {
		goto cw
	}
	f3 = f2 >> 5
cx:
	if f1 == f3 {
		goto K
	}
	m.StepsLeft = b - 1
	f4 = Fn15624(m, cl, f1)
	a = m.M
	b = m.StepsLeft
	switch f4 + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto m
	case 38:
		goto cy
	case 44:
		goto cz
	case 46:
		goto cA
	case 165:
		goto cB
	default:
	}
	if f4 != 8240 {
		goto m
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i0 = 1
	*(*uint8)(unsafe.Add(a, uint32(iZ)+129)) = uint8(i0)
m:
	m.StepsLeft = b - 1
	Fn17717(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i7 <= 0 {
		goto cv
	}
cC:
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < i9 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ja = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	f6 = int32(*(*int16)(unsafe.Add(a, uint32(cm)+4)))
	if f6 < 0 {
		goto cD
	}
	f7 = f6 >> 5
cE:
	if f5 == f7 {
		goto a
	}
	m.StepsLeft = b - 1
	jb = Fn15624(m, cm, f5)
	a = m.M
	b = m.StepsLeft
	if jb != 42 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+48)))
	if jc == 1 {
		goto cF
	}
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+48)) = uint8(jd)
	*(*int32)(unsafe.Add(a, uint32(aW)+52)) = 3
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	je = *(*int32)(unsafe.Add(a, uint32(co)+8))
	f8 = int32(*(*int16)(unsafe.Add(a, uint32(co)+4)))
	if f8 < 0 {
		goto cG
	}
	f9 = f8 >> 5
cH:
	if cn != f9 {
		goto cI
	}
	gb = cn
	gc = aW
	gd = 2
cJ:
	ge = gb + gd
	*(*int32)(unsafe.Add(a, uint32(gc)+152)) = ge
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ge
	m.StepsLeft = b - 1
	Fn17717(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(ji)+156)) = jj
a:
	m.StepsLeft = b
	return
L:
	ct = gg
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto B
O:
	cv = gk
	goto P
Q:
	m.StepsLeft = b - 1
	gl = Fn15624(m, aZ, aY)
	a = m.M
	b = m.StepsLeft
	if uint32(gl) < 65536 {
		goto cK
	}
	cw = 2
cL:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cx = gn
	cy = gm
	cz = cw
	goto R
cK:
	cw = 1
	goto cL
cM:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = gG
	goto Z
E:
	goto cM
T:
	cE = gu
	goto U
W:
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(gD)+133)) = uint8(gE)
	goto c
X:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(gB)+132)) = uint8(gC)
	goto c
Y:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz)+130)) = uint8(gA)
	goto c
V:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv)+128)) = uint8(gw)
	goto c
aa:
	cI = gI
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto C
ad:
	cK = gM
	goto ae
af:
	m.StepsLeft = b - 1
	gN = Fn15624(m, a3, a2)
	a = m.M
	b = m.StepsLeft
	if uint32(gN) < 65536 {
		goto cN
	}
	cL = 2
cO:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cM = gP
	cN = gO
	cO = cL
	goto ag
cN:
	cL = 1
	goto cO
ah:
	cS = gT
	goto ai
ak:
	a6 = gU
	goto al
am:
	a7 = az + 6
	goto an
ao:
	cV = aA + 1
	if cV == a6 {
		F = f
		goto d
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(a7+cV<<1))))
	if cW&64512 != 56320 {
		F = f
		goto d
	}
	a8 = f<<10 + cW - 56613888
	goto ap
aq:
	switch a8 - 35 {
	case 0:
		goto cP
	default:
		goto F
	case 9:
		goto cQ
	case 29:
	}
	cY = 65792
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < g3 {
		am = cY
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < g4 {
		am = cY
		goto y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g5 + a9
	jm = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = jm + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g6 + a9
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g7 + a9
	goto A
cP:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < gX {
		goto cR
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gY + 1
	jl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = jl + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < gZ {
		goto cS
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g1 + 1
cT:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g2 + 1
	goto A
cQ:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gW + 1
	jk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = jk << 16
	goto A
cR:
	am = 65792
	goto y
cS:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g0 + 1
	goto cT
ar:
	am = 65792
	goto y
as:
	c0 = hd
	goto at
au:
	bc = he
	goto av
aw:
	bd = A + 6
	goto ax
ay:
	c2 = G + 1
	if c2 == bc {
		H = g
		goto e
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+c2<<1))))
	if c3&64512 != 56320 {
		H = g
		goto e
	}
	c5 = g<<10 + c3 - 56613888
	goto az
aA:
	c7 = hi
	goto aB
aC:
	hj = *(*int32)(unsafe.Add(a, uint32(B)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if be < 0 {
		goto cU
	}
	bf = be >> 5
cV:
	if uint32(bf) <= uint32(I) {
		J = 65535
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if be&2 != 0 {
		goto cW
	}
	bg = hk
cX:
	c8 = bg + I<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	if h&63488 != 55296 {
		J = h
		goto n
	}
	if h&1024 == 0 {
		goto cY
	}
	if I <= 0 {
		J = h
		goto n
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c8-2))))
	if db&64512 != 55296 {
		J = h
		goto n
	}
	J = h + db<<10 - 56613888
n:
	dc = J
cZ:
	dd = dc - 48
	goto aD
cU:
	bf = hj
	goto cV
cW:
	bg = B + 6
	goto cX
cY:
	c9 = I + 1
	if c9 == bf {
		J = h
		goto n
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bg+c9<<1))))
	if da&64512 != 56320 {
		J = h
		goto n
	}
	dc = h<<10 + da - 56613888
	goto cZ
H:
	m.StepsLeft = b
	return
aE:
	df = hm
	goto aF
aG:
	hn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if bh < 0 {
		goto c0
	}
	bi = bh >> 5
c1:
	if uint32(bi) <= uint32(al) {
		L = 65535
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bh&2 != 0 {
		goto c2
	}
	bj = ho
c3:
	dg = bj + al<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	if i&63488 != 55296 {
		L = i
		goto o
	}
	if i&1024 == 0 {
		goto c4
	}
	if al <= 0 {
		L = i
		goto o
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(dg-2))))
	if dj&64512 != 55296 {
		L = i
		goto o
	}
	L = i + dj<<10 - 56613888
o:
	dk = L
c5:
	if uint32(dk) < 65536 {
		goto c6
	}
	dl = 2
c7:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aN = hq
	dm = hp
	dn = dl
	goto aH
c0:
	bi = hn
	goto c1
c2:
	bj = K + 6
	goto c3
c4:
	dh = al + 1
	if dh == bi {
		L = i
		goto o
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bj+dh<<1))))
	if di&64512 != 56320 {
		L = i
		goto o
	}
	dk = i<<10 + di - 56613888
	goto c5
c6:
	dl = 1
	goto c7
aI:
	dp = hr
	goto aJ
aK:
	am = 65792
	goto y
c8:
	hL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aO < 0 {
		goto c9
	}
	d8 = aO >> 5
da:
	if d8 != P {
		goto db
	}
	ef = 2
	eg = P
dc:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = eg + ef
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+40)) = uint8(eh)
	hP = *(*int32)(unsafe.Add(a, uint32(bF)+44))
	*(*int32)(unsafe.Add(a, uint32(bF)+44)) = hP + eh
	goto bk
aM:
	du = ds
	goto aN
aO:
	ht = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	if bm < 0 {
		goto dd
	}
	bn = bm >> 5
de:
	if uint32(bn) <= uint32(an) {
		O = 65535
		goto p
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bm&2 != 0 {
		goto df
	}
	bo = hu
dg:
	dv = bo + an<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if j&63488 != 55296 {
		O = j
		goto p
	}
	if j&1024 == 0 {
		goto dh
	}
	if an <= 0 {
		O = j
		goto p
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dv-2))))
	if dy&64512 != 55296 {
		O = j
		goto p
	}
	O = j + dy<<10 - 56613888
p:
	dz = O
di:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if dz == 46 {
		goto c8
	}
	hv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ao = P
	dA = aO
	dB = aO >> 5
	aB = C
	dC = hv
	goto aP
dd:
	bn = ht
	goto de
df:
	bo = N + 6
	goto dg
dh:
	dw = an + 1
	if dw == bn {
		O = j
		goto p
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bo+dw<<1))))
	if dx&64512 != 56320 {
		O = j
		goto p
	}
	dz = j<<10 + dx - 56613888
	goto di
aQ:
	dD = dC
	goto aR
aS:
	bq = hw
	goto aT
aU:
	br = aB + 6
	goto aV
aW:
	dF = ao + 1
	if dF == bq {
		Q = k
		goto f
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(br+dF<<1))))
	if dG&64512 != 56320 {
		Q = k
		goto f
	}
	dI = k<<10 + dG - 56613888
	goto aX
aY:
	dK = hy
	goto aZ
a0:
	bt = hz
	goto a1
a2:
	bu = ap + 6
	goto a3
a4:
	dM = aC + 1
	if dM == bt {
		R = l
		goto g
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bu+dM<<1))))
	if dN&64512 != 56320 {
		R = l
		goto g
	}
	dP = l<<10 + dN - 56613888
	goto a5
a6:
	dQ = 1
	goto a7
a8:
	dS = hC
	goto a9
ba:
	bw = hD
	goto bb
bc:
	bx = aq + 6
	goto bd
be:
	dU = aD + 1
	if dU == bw {
		S = n
		goto h
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bx+dU<<1))))
	if dV&64512 != 56320 {
		S = n
		goto h
	}
	by = n<<10 + dV - 56613888
	goto bf
bg:
	dZ = hH
	goto bh
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(as)+4)))
	if bz < 0 {
		goto dj
	}
	bA = bz >> 5
dk:
	if uint32(bA) <= uint32(ar) {
		T = 65535
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if bz&2 != 0 {
		goto dl
	}
	bB = hJ
dm:
	d0 = bB + ar<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	if o&63488 != 55296 {
		T = o
		goto q
	}
	if o&1024 == 0 {
		goto dn
	}
	if ar <= 0 {
		T = o
		goto q
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d0-2))))
	if d3&64512 != 55296 {
		T = o
		goto q
	}
	T = o + d3<<10 - 56613888
q:
	d4 = T
do:
	if uint32(d4) < 65536 {
		goto dp
	}
	d5 = 2
dq:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	d6 = d5
	d7 = hK
	goto bj
dj:
	bA = hI
	goto dk
dl:
	bB = as + 6
	goto dm
dn:
	d1 = ar + 1
	if d1 == bA {
		T = o
		goto q
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bB+d1<<1))))
	if d2&64512 != 56320 {
		T = o
		goto q
	}
	d4 = o<<10 + d2 - 56613888
	goto do
dp:
	d5 = 1
	goto dq
c9:
	d8 = hL
	goto da
db:
	hM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if bC < 0 {
		goto dr
	}
	bD = bC >> 5
ds:
	if uint32(bD) <= uint32(P) {
		U = 65535
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bC&2 != 0 {
		goto dt
	}
	bE = hN
du:
	d9 = bE + P<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if p&63488 != 55296 {
		U = p
		goto r
	}
	if p&1024 == 0 {
		goto dv
	}
	if P <= 0 {
		U = p
		goto r
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(d9-2))))
	if ec&64512 != 55296 {
		U = p
		goto r
	}
	U = p + ec<<10 - 56613888
r:
	ed = U
dw:
	if uint32(ed) < 65536 {
		goto dx
	}
	ee = 2
dy:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ef = ee
	eg = hO
	goto dc
dr:
	bD = hM
	goto ds
dt:
	bE = C + 6
	goto du
dv:
	ea = P + 1
	if ea == bD {
		U = p
		goto r
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(bE+ea<<1))))
	if eb&64512 != 56320 {
		U = p
		goto r
	}
	ed = p<<10 + eb - 56613888
	goto dw
dx:
	ee = 1
	goto dy
bl:
	el = hQ
	goto bm
bo:
	bI = hR
	goto bp
bq:
	bJ = aE + 6
	goto br
bs:
	en = aF + 1
	if en == bI {
		V = q
		goto i
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+en<<1))))
	if eo&64512 != 56320 {
		V = q
		goto i
	}
	bK = q<<10 + eo - 56613888
	goto bt
bu:
	if bK != 35 {
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hT + aR
	hU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = hU + aR
	hV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hV + aR
	bU = aQ + aR
	goto I
bv:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65792
	goto b
dz:
	bU = aQ + 1
	goto I
bw:
	es = eq
	goto bx
by:
	h0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	if bN < 0 {
		goto dA
	}
	bO = bN >> 5
dB:
	if uint32(bO) <= uint32(at) {
		X = 65535
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if bN&2 != 0 {
		goto dC
	}
	bP = h1
dD:
	et = bP + at<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	if r&63488 != 55296 {
		X = r
		goto s
	}
	if r&1024 == 0 {
		goto dE
	}
	if at <= 0 {
		X = r
		goto s
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(et-2))))
	if ew&64512 != 55296 {
		X = r
		goto s
	}
	X = r + ew<<10 - 56613888
s:
	ex = X
dF:
	if ex == 48 {
		goto dz
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ey = int32(*(*int16)(unsafe.Add(a, uint32(bQ)+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aG = bQ
	ez = ey
	au = h3
	eA = h2
	eB = ey >> 5
	goto bz
dA:
	bO = h0
	goto dB
dC:
	bP = W + 6
	goto dD
dE:
	eu = at + 1
	if eu == bO {
		X = r
		goto s
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(bP+eu<<1))))
	if ev&64512 != 56320 {
		X = r
		goto s
	}
	ex = r<<10 + ev - 56613888
	goto dF
bA:
	eC = eA
	goto bB
bC:
	h4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(aG)+4)))
	if bR < 0 {
		goto dG
	}
	bS = bR >> 5
dH:
	if uint32(bS) <= uint32(au) {
		Y = 65535
		goto t
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if bR&2 != 0 {
		goto dI
	}
	bT = h5
dJ:
	eD = bT + au<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	if s&63488 != 55296 {
		Y = s
		goto t
	}
	if s&1024 == 0 {
		goto dK
	}
	if au <= 0 {
		Y = s
		goto t
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(eD-2))))
	if eG&64512 != 55296 {
		Y = s
		goto t
	}
	Y = s + eG<<10 - 56613888
t:
	eH = Y
dL:
	eI = eH - 48
	goto bD
dG:
	bS = h4
	goto dH
dI:
	bT = aG + 6
	goto dJ
dK:
	eE = au + 1
	if eE == bS {
		Y = s
		goto t
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bT+eE<<1))))
	if eF&64512 != 56320 {
		Y = s
		goto t
	}
	eH = s<<10 + eF - 56613888
	goto dL
bE:
	eK = h7
	goto bF
bG:
	h8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if bV < 0 {
		goto dM
	}
	bW = bV >> 5
dN:
	if uint32(bW) <= uint32(av) {
		aa = 65535
		goto u
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if bV&2 != 0 {
		goto dO
	}
	bX = h9
dP:
	eL = bX + av<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	if t&63488 != 55296 {
		aa = t
		goto u
	}
	if t&1024 == 0 {
		goto dQ
	}
	if av <= 0 {
		aa = t
		goto u
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eL-2))))
	if eO&64512 != 55296 {
		aa = t
		goto u
	}
	aa = t + eO<<10 - 56613888
u:
	eP = aa
dR:
	if uint32(eP) < 65536 {
		goto dS
	}
	eQ = 2
dT:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aS = ia
	eR = eQ
	eS = ib
	goto bH
dM:
	bW = h8
	goto dN
dO:
	bX = Z + 6
	goto dP
dQ:
	eM = av + 1
	if eM == bW {
		aa = t
		goto u
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bX+eM<<1))))
	if eN&64512 != 56320 {
		aa = t
		goto u
	}
	eP = t<<10 + eN - 56613888
	goto dR
dS:
	eQ = 1
	goto dT
bI:
	eU = ic
	goto bJ
bK:
	eW = ie
	goto bL
bM:
	b0 = ig
	goto bN
bO:
	b1 = aw + 6
	goto bP
bQ:
	eY = aH + 1
	if eY == b0 {
		ab = u
		goto j
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(b1+eY<<1))))
	if eZ&64512 != 56320 {
		ab = u
		goto j
	}
	e1 = u<<10 + eZ - 56613888
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65795
	goto z
bT:
	e3 = ii
	goto bU
bV:
	ij = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(ac)+4)))
	if b2 < 0 {
		goto dU
	}
	b3 = b2 >> 5
dV:
	if uint32(b3) <= uint32(ax) {
		ad = 65535
		goto v
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if b2&2 != 0 {
		goto dW
	}
	b4 = ik
dX:
	e4 = b4 + ax<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e4))))
	if v&63488 != 55296 {
		ad = v
		goto v
	}
	if v&1024 == 0 {
		goto dY
	}
	if ax <= 0 {
		ad = v
		goto v
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(e4-2))))
	if e7&64512 != 55296 {
		ad = v
		goto v
	}
	ad = v + e7<<10 - 56613888
v:
	e8 = ad
dZ:
	if uint32(e8) < 65536 {
		goto d0
	}
	e9 = 2
d1:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	im = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	D = il
	fa = e9
	fb = im
	goto bW
dU:
	b3 = ij
	goto dV
dW:
	b4 = ac + 6
	goto dX
dY:
	e5 = ax + 1
	if e5 == b3 {
		ad = v
		goto v
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+e5<<1))))
	if e6&64512 != 56320 {
		ad = v
		goto v
	}
	e8 = v<<10 + e6 - 56613888
	goto dZ
d0:
	e9 = 1
	goto d1
bX:
	fd = io
	goto bY
bZ:
	b6 = ip
	goto b0
b1:
	b7 = D + 6
	goto b2
b3:
	ff = ae + 1
	if ff == b6 {
		af = w
		goto k
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(b7+ff<<1))))
	if fg&64512 != 56320 {
		af = w
		goto k
	}
	fi = w<<10 + fg - 56613888
	goto b4
b5:
	fk = ir
	goto b6
b7:
	is = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if b8 < 0 {
		goto d2
	}
	b9 = b8 >> 5
d3:
	if uint32(b9) <= uint32(ag) {
		ah = 65535
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b8&2 != 0 {
		goto d4
	}
	ca = it
d5:
	fl = ca + ag<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	if x&63488 != 55296 {
		ah = x
		goto w
	}
	if x&1024 == 0 {
		goto d6
	}
	if ag <= 0 {
		ah = x
		goto w
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fl-2))))
	if fo&64512 != 55296 {
		ah = x
		goto w
	}
	ah = x + fo<<10 - 56613888
w:
	fp = ah
d7:
	if uint32(fp) < 65536 {
		goto d8
	}
	fq = 2
d9:
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fr = iv
	fs = iu
	ft = fq
	goto b8
d2:
	b9 = is
	goto d3
d4:
	ca = E + 6
	goto d5
d6:
	fm = ag + 1
	if fm == b9 {
		ah = x
		goto w
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(ca+fm<<1))))
	if fn&64512 != 56320 {
		ah = x
		goto w
	}
	fp = x<<10 + fn - 56613888
	goto d7
d8:
	fq = 1
	goto d9
b9:
	fx = ix
	goto ca
cc:
	cc = iy
	goto cd
ce:
	cd = aJ + 6
	goto cf
cg:
	fz = aK + 1
	if fz == cc {
		ai = y
		goto l
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(cd+fz<<1))))
	if fA&64512 != 56320 {
		ai = y
		goto l
	}
	fC = y<<10 + fA - 56613888
	goto ch
ci:
	fE = iA
	goto cj
ck:
	iB = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(aj)+4)))
	if ce < 0 {
		goto ea
	}
	cf = ce >> 5
eb:
	if uint32(cf) <= uint32(ay) {
		ak = 65535
		goto x
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ce&2 != 0 {
		goto ec
	}
	cg = iC
ed:
	fF = cg + ay<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if z&63488 != 55296 {
		ak = z
		goto x
	}
	if z&1024 == 0 {
		goto ee
	}
	if ay <= 0 {
		ak = z
		goto x
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fF-2))))
	if fI&64512 != 55296 {
		ak = z
		goto x
	}
	ak = z + fI<<10 - 56613888
x:
	fJ = ak
ef:
	if uint32(fJ) < 65536 {
		goto eg
	}
	fK = 2
eh:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aU = iD
	fL = fK
	fM = iE
	goto cl
ea:
	cf = iB
	goto eb
ec:
	cg = aj + 6
	goto ed
ee:
	fG = ay + 1
	if fG == cf {
		ak = z
		goto x
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(cg+fG<<1))))
	if fH&64512 != 56320 {
		ak = z
		goto x
	}
	fJ = z<<10 + fH - 56613888
	goto ef
eg:
	fK = 1
	goto eh
cm:
	fP = iH
	goto cn
co:
	fS = iJ
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto D
cr:
	fU = iN
	goto cs
ct:
	m.StepsLeft = b - 1
	iO = Fn15624(m, ck, cj)
	a = m.M
	b = m.StepsLeft
	if uint32(iO) < 65536 {
		goto ei
	}
	fV = 2
ej:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	fW = iQ
	fX = iP
	fY = fV
	goto cu
ei:
	fV = 1
	goto ej
ek:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = i8
	goto cC
K:
	goto ek
cw:
	f3 = iW
	goto cx
cz:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i6 = 1
	*(*uint8)(unsafe.Add(a, uint32(i5)+133)) = uint8(i6)
	goto m
cA:
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(i3)+132)) = uint8(i4)
	goto m
cB:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i2 = 1
	*(*uint8)(unsafe.Add(a, uint32(i1)+130)) = uint8(i2)
	goto m
cy:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iY = 1
	*(*uint8)(unsafe.Add(a, uint32(iX)+128)) = uint8(iY)
	goto m
cD:
	f7 = ja
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto a
cG:
	f9 = je
	goto cH
cI:
	m.StepsLeft = b - 1
	jf = Fn15624(m, co, cn)
	a = m.M
	b = m.StepsLeft
	if uint32(jf) < 65536 {
		goto el
	}
	ga = 2
em:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	gb = jh
	gc = jg
	gd = ga
	goto cJ
el:
	ga = 1
	goto em
}
func Fn18129(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var cq, j, c, p, E, ac, ad, cr, aE, L, cs, ct, b, v, a3, cu int32
	var cv, U, ae, a4, w, V, a5, cw, aF, cx, cy, cz, a6, cA, W, af int32
	var a7, x, X, a8, aG, cB, a9, ba, ag, n, ah, cC, cD, cE, aH, bb int32
	var cF, cG, cH, y, aI, bc, cI, cJ, aJ, ai, z, bd, be, cK, aK, N int32
	var bf, bg, cL, bh, bi, cM, aj, q, cN, cO, f, r, Y, cP, bj, A int32
	var bk, bl, aL, ak, s, g, aM, bm, aN, aO, bn, cQ, al, am, h, t int32
	var an, bo, cR, bp, bq, cS, br, ao, cT, bs, bt, bu, bv, bw, ap, bx int32
	var cU, by, O, aq, bz, o, k, bA, bB, cV, bC, cW, ar, bD, aP, bE int32
	var bF, bG, as, at, aQ, bH, cX, aR, au, B, bI, bJ, cY, aS, P, bK int32
	var bL, cZ, bM, bN, c0, av, u, c1, e, F, c2, aT, bO, aU, aw, Q int32
	var ax, aV, Z, bP, aW, G, R, bQ, c3, c4, S, ay, az, l, bR, bS int32
	var bT, c5, bU, aA, H, bV, c6, aa, bW, bX, bY, bZ, c7, b0, b1, c8 int32
	var b2, b3, aB, b4, aX, C, c9, da, db, T, b5, dc, dd, aY, b6, de int32
	var aC, aZ, df, a0, ab, b7, b8, b9, ca, cb, cc, I, J, cd, ce, cf int32
	var cg, dg, ch, ci, aD, dh, di, D, a1, dj, dk, dl, cj, ck, cl, cm int32
	var i int32
	var cn, co, K, a2, dm, cp, dn int64
	cq = m.G0
	j = cq - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cn = 2147483647
	if uint64(cn) <= uint64(l1) {
		goto y
	}
	co = l1
z:
	if 0 <= l1 {
		goto A
	}
	p = 0
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p <= E {
		b = p
		v = E
		goto f
	}
	if 0 <= E {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p < ac {
		b = p
		v = E
		goto f
	}
	if p <= ac {
		L = ac
		goto m
	}
	ad = ac
D:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ad+c))))
	if cr == 0 {
		L = ad
		goto m
	}
	aE = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aE
	if aE != p {
		ad = aE
		goto D
	}
	L = p
m:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(L+c))))
	if cs != 0 {
		b = p
		v = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = L
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct & -3
	b = L
	v = L
f:
	K = base.I64_extend_i32_s(b)
	if l2 != 0 {
		goto E
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if K != cp {
		goto F
	}
	if b == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = *(*int32)(unsafe.Add(a, uint32(W)))
	if b <= af {
		x = W
		X = af
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if b <= a7 {
		ag = a7
		n = W
		ah = af
		goto g
	}
	x = W
	X = af
o:
	if X < b {
		goto G
	}
H:
	if b == 0 {
		goto I
	}
	if K <= cp {
		goto p
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if dn < K {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cB = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+(b-cB)+132))))
	ba = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a9 - ba
	i = base.B2i32(ba != a9)
a:
	m.G0 = j + 16
	m.StepsLeft = d
	return i
y:
	co = cn
	goto z
A:
	p = base.I32_wrap_i64(co)
	goto B
C:
	b = E
	v = E
	goto f
n:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cm
	i = cm
	goto a
k:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(a1)
	dk = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ck = dl - cj
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(cl)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D + cj<<1 + 24
	if cl != b {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ck
	i = 0
	goto a
q:
	cf = I - r
	*(*uint8)(unsafe.Add(a, uint32(J+aL))) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(cf+bl))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if ce == cg {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	ch = J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ch
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(I)
	aD = 1
	if ci <= Y {
		i = aD
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I <= dh {
		i = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I
	if cd == 0 {
		i = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = I
	di = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = di & -3
	i = aD
	goto a
L:
	cc = 1
	I = aq - cc
	J = g
	cd = cc
	ce = 0
	goto q
p:
	if b == v {
		e = x
		F = b
		goto r
	}
	cX = int32(*(*int8)(unsafe.Add(a, uint32(b+c))))
	if -65 < cX {
		e = x
		F = b
		goto r
	}
	if b <= 0 {
		u = b
		goto d
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if -65 < aR {
		u = b
		goto d
	}
	au = b - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+au))))
	if uint32((B+62)&255) <= 50 {
		goto M
	}
	if base.B2i32(au <= 0)|base.B2i32(-65 < base.I32_extend8_s(B)) != 0 {
		u = b
		goto d
	}
	aS = b - 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+aS))))
	if uint32((P+32)&255) <= 20 {
		goto N
	}
	if base.B2i32(aS <= 0)|base.B2i32(-65 < base.I32_extend8_s(P)) != 0 {
		u = b
		goto d
	}
	bK = b - 3
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+bK))))
	if 4 < uint32((bL+16)&255) {
		u = b
		goto d
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>4))+uint32(_consts[28]))))
	if int32(uint32(cZ)>>(uint(bL&7)%32))&1 != 0 {
		av = bK
		goto h
	}
	u = b
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = c1
	F = u
r:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	aT = 34
	*(*uint8)(unsafe.Add(a, uint32(e)+233)) = uint8(aT)
	bO = 101
	*(*uint8)(unsafe.Add(a, uint32(e)+130)) = uint8(bO)
	aU = e + 96
	aw = e + 24
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	Q = F - bO
	ax = aT
	aV = aT
O:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.B2i32(Z <= 0)|base.B2i32(Z-Q < 6) != 0 {
		a0 = Z
		ab = ax
		b7 = aV
		goto P
	}
	bP = 1
	aW = Z - bP
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aW
	G = ax - bP
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aW+c))))
	bQ = base.I32_extend8_s(R)
	if 0 <= bQ {
		goto Q
	}
	S = j + 12
	if R&192 != 128 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if ay <= 0 {
		goto b
	}
	az = ay - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	if uint32((l+62)&255) <= 50 {
		goto R
	}
	if base.B2i32(az <= 0)|base.B2i32(-65 < base.I32_extend8_s(l)) != 0 {
		goto b
	}
	bU = R & 63
	aA = ay - 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+aA))))
	if uint32((H+32)&255) <= 20 {
		goto S
	}
	if base.B2i32(aA <= 0)|base.B2i32(-65 < base.I32_extend8_s(H)) != 0 {
		goto b
	}
	b0 = ay - 3
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+b0))))
	if 4 < uint32((b1+16)&255) {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[28]))))
	b2 = b1 & 7
	if int32(uint32(c8)>>(uint(b2)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	b3 = H<<12&258048 | b2<<18
	aB = b3 | (l<<6&4032 | bU)
	b4 = 65534
	if base.B2i32(uint32(aB) < 64976)|1|(base.B2i32(aB&b4 != b4)|base.B2i32(1114111 < uint32(b3)))&base.B2i32(65008 <= uint32(aB)) != 0 {
		aX = aB
		goto l
	}
	C = 1114111
i:
	if 65536 <= C {
		goto T
	}
	T = G
	b5 = C
U:
	*(*uint16)(unsafe.Add(a, uint32(aw+T<<1))) = uint16(b5)
	dc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dd = dc - Q
	*(*uint8)(unsafe.Add(a, uint32(T+aU))) = uint8(dd)
	aY = Z
V:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*uint8)(unsafe.Add(a, uint32(aY+(e-F+232)))) = uint8(T)
	b6 = aY - 1
	de = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if de < b6 {
		aY = b6
		goto V
	}
	aC = T
	aZ = T
W:
	if 2 < aC {
		ax = aC
		aV = aZ
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = df
	ab = aC
	b7 = aZ
P:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	b8 = 34
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	b9 = b7 - ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b9
	ca = b8 - ab
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(F)
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw + ab<<(uint(cb)%32)
	i = cb
	goto a
s:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(b+c))))
	if cJ <= -65 {
		goto X
	}
	f = w
	r = b
	Y = v
Y:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	bj = 2147483647
	if uint32(bj) <= uint32(Y) {
		goto Z
	}
	A = Y
aa:
	bk = 132
	bl = f + bk
	aL = f + 96
	ak = f + 24
	s = r
	g = 0
	aM = 0
ab:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bm = s + c
	aN = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	if 0 < aN {
		goto ac
	}
	if aM&255 == 0 {
		goto ad
	}
	al = aN
ae:
	am = al & 255
	h = s + 1
	if 0 <= base.I32_extend8_s(al) {
		goto af
	}
	t = 65533
	if h == A {
		goto ag
	}
	an = al & 255
	if 224 <= uint32(an) {
		goto ah
	}
	if uint32(an) < 194 {
		goto ai
	}
	ap = h
	bx = am & 31
aj:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ap+c))))
	by = (cU ^ -128) & 255
	if 63 < uint32(by) {
		o = ap
		k = t
		goto c
	}
	O = bx<<6 | by
	aq = ap + 1
ak:
	bz = 0
	if base.B2i32(O == bz)&base.B2i32(Y < bz) != 0 {
		goto L
	}
	if 65535 < uint32(O) {
		goto al
	}
	o = aq
	k = O
c:
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(ak+g<<(uint(bA)%32)))) = uint16(k)
	ar = o
	bD = base.B2i32(k == 0)
	aP = g + bA
am:
	bE = aP - g
	if bE != 0 {
		goto an
	}
ao:
	if h < ar {
		goto ap
	}
	bF = h
aq:
	bG = bF - s
	if bG != 0 {
		goto ar
	}
as:
	as = ar
	at = aP
	aQ = 1
	bH = bD
at:
	if as < A {
		goto au
	}
av:
	I = as
	J = at
	cd = bH
	ce = base.B2i32(aQ&255 == 0)
	goto q
t:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+132)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(y)+96)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cI = *(*int32)(unsafe.Add(a, uint32(bc)))
	D = bc
	a1 = cI
	goto k
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b == cH {
		D = w
		a1 = V
		goto k
	}
	y = w
	goto t
g:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(ah)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(ag)
	cD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cE - aH
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n + aH<<(uint(bb)%32) + 24
	cF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b-cF)+132))))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cG - aH
	i = bb
	goto a
E:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if K != a2 {
		goto ax
	}
	if b == v {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(U)))
	if b < ae {
		w = U
		V = ae
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if b < a4 {
		ag = a4
		n = U
		ah = ae
		goto g
	}
	w = U
	V = ae
u:
	if V <= b {
		goto az
	}
aA:
	if b == v {
		goto aB
	}
	if a2 <= K {
		goto s
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if K < dm {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aF+(b-cx)+132))))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cy - cz
	i = 1
	goto a
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = a3
	V = cu
	goto u
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cv
	i = 0
	goto a
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b < a5 {
		ag = a5
		n = w
		ah = V
		goto g
	}
	goto aA
aB:
	if a2 != K {
		goto aw
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cw
	i = 0
	goto a
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	x = a6
	X = cA
	goto o
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if b <= a8 {
		ag = a8
		n = x
		ah = X
		goto g
	}
	goto H
I:
	if X != 0 {
		y = x
		goto t
	}
	D = x
	a1 = 0
	goto k
X:
	if b <= 0 {
		q = b
		goto e
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if -65 < aJ {
		q = b
		goto e
	}
	ai = b - 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+ai))))
	if uint32((z+62)&255) <= 50 {
		goto aC
	}
	if base.B2i32(ai <= 0)|base.B2i32(-65 < base.I32_extend8_s(z)) != 0 {
		q = b
		goto e
	}
	aK = b - 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+aK))))
	if uint32((N+32)&255) <= 20 {
		goto aD
	}
	if base.B2i32(aK <= 0)|base.B2i32(-65 < base.I32_extend8_s(N)) != 0 {
		q = b
		goto e
	}
	bf = b - 3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+bf))))
	if 4 < uint32((bg+16)&255) {
		q = b
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>4))+uint32(_consts[28]))))
	if int32(uint32(cL)>>(uint(bg&7)%32))&1 != 0 {
		aj = bf
		goto j
	}
	q = b
e:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = cN
	r = q
	Y = cO
	goto Y
j:
	q = aj
	goto e
aC:
	if uint32(z) < 224 {
		aj = ai
		goto j
	}
	if uint32(z) <= 239 {
		goto aE
	}
	bd = int32(uint32(aJ&240)>>4) + 11519472
	be = z & 7
aF:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if int32(uint32(cK)>>(uint(be)%32))&1 != 0 {
		aj = ai
		goto j
	}
	q = b
	goto e
aE:
	bd = z&15 + 8957455
	be = int32(uint32(aJ&224) >> 5)
	goto aF
v:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if int32(uint32(cM)>>(uint(bi)%32))&1 == 0 {
		q = b
		goto e
	}
	aj = aK
	goto j
aG:
	bh = int32(uint32(z)>>4) + 11519472
	bi = N & 7
	goto v
aD:
	if 239 < uint32(N) {
		goto aG
	}
	bh = N&15 + 8957455
	bi = int32(uint32(z) >> 5)
	goto v
Z:
	A = bj
	goto aa
ac:
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(ak+g<<(uint(aO)%32)))) = uint16(aN)
	bn = s - r
	*(*uint8)(unsafe.Add(a, uint32(g+aL))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(bn+bl))) = uint8(g)
	as = s + aO
	at = g + aO
	aQ = aM
	bH = 0
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	al = cQ
	goto ae
al:
	bB = ak + g<<1
	cV = int32(uint32(O)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(cV)
	bC = 2
	cW = O&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bB+bC))) = uint16(cW)
	ar = aq
	bD = 0
	aP = g + bC
	goto am
af:
	O = am
	aq = h
	goto ak
ag:
	o = A
	k = t
	goto c
ah:
	if uint32(an) <= 239 {
		goto aH
	}
	if 244 < uint32(an) {
		goto aI
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bq)>>4))+uint32(_consts[29]))))
	br = am - 240
	if int32(uint32(cS)>>(uint(br)%32))&1 == 0 {
		goto aJ
	}
	ao = s + 2
	if A == ao {
		goto aK
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ao+c))))
	bs = cT ^ -128
	if 63 < uint32(bs&255) {
		o = ao
		k = t
		goto c
	}
	bt = ao
	bu = bq&63 | br<<6
	bv = bs
aL:
	bw = bt + 1
	if A == bw {
		goto aM
	}
	ap = bw
	bx = bv&255 | bu<<6
	goto aj
aH:
	bo = am & 15
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[30]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	if int32(uint32(cR)>>(uint(int32(uint32(bp)>>5))%32))&1 != 0 {
		bt = h
		bu = bo
		bv = bp & 63
		goto aL
	}
	o = h
	k = t
	goto c
aI:
	o = h
	k = t
	goto c
aJ:
	o = h
	k = t
	goto c
aK:
	o = A
	k = t
	goto c
aM:
	o = A
	k = t
	goto c
ai:
	o = h
	k = t
	goto c
an:
	base.MemoryFill(m, g+aL, s-r, bE)
	goto ao
ap:
	bF = ar
	goto aq
ar:
	base.MemoryFill(m, s+(f-r+bk), g, bG)
	goto as
au:
	if at < 32 {
		s = as
		g = at
		aM = aQ
		goto ab
	}
	goto av
h:
	u = av
	goto d
M:
	if uint32(B) < 224 {
		av = au
		goto h
	}
	if uint32(B) <= 239 {
		goto aN
	}
	bI = int32(uint32(aR&240)>>4) + 11519472
	bJ = B & 7
aO:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if int32(uint32(cY)>>(uint(bJ)%32))&1 != 0 {
		av = au
		goto h
	}
	u = b
	goto d
aN:
	bI = B&15 + 8957455
	bJ = int32(uint32(aR&224) >> 5)
	goto aO
w:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if int32(uint32(c0)>>(uint(bN)%32))&1 == 0 {
		u = b
		goto d
	}
	av = aS
	goto h
aP:
	bM = int32(uint32(B)>>4) + 11519472
	bN = P & 7
	goto w
N:
	if 239 < uint32(P) {
		goto aP
	}
	bM = P&15 + 8957455
	bN = int32(uint32(B) >> 5)
	goto w
Q:
	*(*uint16)(unsafe.Add(a, uint32(aw+G<<1))) = uint16(bQ)
	*(*uint8)(unsafe.Add(a, uint32(e+132+(aW-Q)))) = uint8(G)
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c4 = c3 - Q
	*(*uint8)(unsafe.Add(a, uint32(G+aU))) = uint8(c4)
	aC = G
	aZ = aV
	goto W
x:
	C = 65533
	goto i
l:
	C = aX
	goto i
aQ:
	aX = 65533
	goto l
b:
	goto aQ
R:
	if uint32(l) <= 223 {
		goto aR
	}
	if uint32(l) <= 239 {
		goto aS
	}
	bS = l & 7
	bT = int32(uint32(R)>>4)&11 + 11519472
aT:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if int32(uint32(c5)>>(uint(bS)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az
	goto x
aR:
	*(*int32)(unsafe.Add(a, uint32(S))) = az
	C = R&63 | l<<6 - 12288
	goto i
aS:
	bR = 5
	bS = int32(uint32(R)>>(uint(bR)%32)) & bR
	bT = l&15 + 8957455
	goto aT
S:
	if uint32(H) <= 239 {
		goto aU
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[28]))))
	if int32(uint32(c7)>>(uint(H&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	goto x
aU:
	bV = H & 15
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[30]))))
	if int32(uint32(c6)>>(uint(int32(uint32(l)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	aa = l<<6&4032 | bV<<12 | bU
	if base.B2i32(uint32(aa) < 64976)|1 != 0 {
		aX = aa
		goto l
	}
	bW = 65535
	bX = 65534
	if aa&bX == bX {
		goto aV
	}
	bY = aa
aW:
	if uint32(aa) < 65008 {
		goto aX
	}
	bZ = bY
aY:
	C = bZ
	goto i
aV:
	bY = bW
	goto aW
aX:
	bZ = bW
	goto aY
T:
	c9 = C&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aw+G<<1))) = uint16(c9)
	da = *(*int32)(unsafe.Add(a, uint32(j)+12))
	db = da - Q
	*(*uint8)(unsafe.Add(a, uint32(G+aU))) = uint8(db)
	T = ax - 2
	b5 = int32(uint32(C)>>10) - 10304
	goto U
J:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ch = dg
	goto K
}
func Fn20674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, aP, aQ, b3, aR, R, aS, aT, u, b4, k, aU, aV, aW, S int32
	var b5, b6, b7, q, v, C, T, D, U, aX, b8, V, W, i, aY, E int32
	var X, Y, Z, aZ, a0, a1, a2, b9, ca, cb, cc, e, F, aa, cd, G int32
	var d, f, g, h, ab, H, w, ce, ac, ad, cf, a3, a4, cg, ch, ci int32
	var x, ae, af, cj, ag, ck, ah, cl, a5, cm, cn, a6, co, a7, ai, I int32
	var J, y, z, a8, r, cp, cq, a9, K, ba, l, cr, cs, ct, cu, cv int32
	var bb, aj, cw, bc, bd, be, bf, cx, cy, cz, L, ak, al, cA, am, bg int32
	var cB, cC, cD, an, cE, bh, bi, ao, N, O, bj, bk, cF, cG, bl, cH int32
	var cI, bm, cJ, cK, bn, cL, cM, bo, cN, cO, A, ap, aq, cP, ar, cQ int32
	var bp, cR, as, at, bq, br, cS, bs, au, bt, bu, av, aw, ax, bv, ay int32
	var bw, bx, by, cT, cU, cV, bz, bA, bB, bC, bD, cW, cX, cY, cZ, az int32
	var c0, c1, s, aA, aB, bE, bF, aC, bG, c2, bH, n, aD, P, aE, c3 int32
	var bI, c4, t, bJ, c5, c6, c7, c8, c9, bK, da, db, dc, bL, dd, bM int32
	var de, Q, aF, aG, bN, df, bO, bP, bQ, aH, bR, bS, bT, o, dg, dh int32
	var di, bU, dj, dk, dl, bV, p, dm, dn, do, dp, aI, bW, dq, dr, aJ int32
	var ds, dt, du, bX, dv, B, aK, aL, dw, aM, dx, bY, dy, bZ, aN, dz int32
	var aO, b0, b1, dA, dB, dC, j int32
	b2 = m.G0
	c = b2 - 448
	m.G0 = c
	aP = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = aQ
	if aQ == 0 {
		goto p
	}
	aR = 8
	if uint32(aR) <= uint32(l5) {
		goto q
	}
	R = l5
r:
	aS = 0
	if uint32(l6) <= 73 {
		goto s
	}
	aT = aS
t:
	u = aS
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != R {
		goto v
	}
	k = R
w:
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	aU = 1
	aV = aU
	aW = aU
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto y
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dA&64 != 0 {
		j = l0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dB + 1
	j = l0
b:
	m.G0 = c + 448
	m.StepsLeft = b
	return j
p:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	j = b3
	goto b
q:
	R = aR
	goto r
s:
	aT = l6
	goto t
z:
	u = u + 1
	goto u
v:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+u))))
	if b4 != 0 {
		goto z
	}
	k = u
	goto w
A:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+440))
	aV = dC
	aW = v
	goto x
y:
	S = c - -64
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, S, 90, c+436)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	q = S
	v = aW
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S+b6<<2) <= uint32(q) {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	T = q + 4
	D = v & base.B2i32(C == 32)
	if D != 0 {
		q = T
		v = D
		goto e
	}
	if uint32(C-127) < 4294967202 {
		goto f
	}
	switch C - 61 {
	case 0, 2:
		goto f
	case 1:
		q = T
		v = D
		goto e
	default:
	}
	if C != 95 {
		q = T
		v = D
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = U
	m.StepsLeft = b - 1
	aX = Fn5030(m, U+17)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	V = aX + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U + V
	W = k + 1
	i = c + 40
	aY = 0
	E = aY
	X = V
	Y = aT
	Z = aY
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c - -64 + E<<2
	a0 = X
	a1 = Y
	a2 = Z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if b9 != 0 {
		goto C
	}
	K = c + 36
	ba = 0
	l = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cr - l - 16
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ba)
	ct = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ct == 4 {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cu | 512
D:
	j = l
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	j = 0
	goto b
E:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = cG + 16
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cI = Fn23713(m, cH)
	a = m.M
	b = m.StepsLeft
	if 56 <= uint32(f+g-(h+bl)+cI) {
		goto F
	}
	if bl == f {
		as = g
		at = h
		goto h
	}
	bn = c + 36
	m.StepsLeft = b - 1
	cL = Fn20312(m, bn, bn, i, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cN = 32
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo + 1
	as = g
	at = h
h:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+440))
	m.StepsLeft = b - 1
	br = Fn5030(m, bq+17)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = br
	bs = br + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs + bq
	au = e - d
	bt = au >> 2
	if 5 <= uint32(bt-86) {
		goto G
	}
	bu = 1
H:
	av = bu
	aw = d
	ax = bt
	bv = as
	ay = e
	bw = at
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto I
	}
	if l3 != 0 {
		goto J
	}
	bz = 81
K:
	bA = aw
	bB = bv
	bC = bw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = c + 36
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cX = Fn23713(m, cW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cY = Fn20312(m, bD, bD, i, cX+5)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = 16189
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = az + 5
	aA = c1
	aB = az + bB - bC - 84
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = s - 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bF != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	bG = 63
	*(*uint8)(unsafe.Add(a, uint32(s-1))) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(s-2))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bG)
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bH = 12
	n = bA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = ay - n
	P = aD >> 2
	aE = bH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aE) < uint32(P) {
		goto Q
	}
	t = P
R:
	bJ = c + 8
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[c5].(func(*base.Module, int32, int32, int32, int32))(m, n, t, bJ, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = 0
	da = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32, int32, int32, int32))(m, bK, bK, bJ, 1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if l3 != 0 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = bM + 16
	aF = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(de) <= uint32(Q) {
		bQ = aF
		aH = bM
		goto j
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	bN = 0
	if base.B2i32(aG < bN)|base.B2i32(aG == 61) == bN {
		goto U
	}
	bP = 3
V:
	Q = Q + 1
	aF = bP + aF
	goto T
d:
	goto E
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if cv != 0 {
		goto X
	}
	if uint32(e) <= uint32(d) {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bc = cw + 16
	if f == bc {
		goto k
	}
	bd = 2
	be = (e - d) >> (uint(bd) % 32)
	if 75 <= uint32(g-h+ab>>(uint(bd)%32)+f-bc) {
		goto Y
	}
	bg = c + 36
	m.StepsLeft = b - 1
	cB = Fn20312(m, bg, bg, i, be+1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = cD
Z:
	cE = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cE)
	bh = an
	bi = 0
aa:
	ao = bi
	N = d
	O = bh
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto ab
	}
	if uint32(e) <= uint32(N) {
		a0 = O
		a1 = g
		a2 = h
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cF)
	ao = 0
	N = N + 4
	goto l
C:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, aZ, 90-E, c+436)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e = aZ + cb<<2
	F = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = c - -64 + F
	if base.B2i32(299 < F)|base.B2i32(uint32(e) <= uint32(aa)) != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cd != 32 {
		goto m
	}
	F = F + 4
	goto ac
ad:
	G = aa
	d = c - -64
	f = a0
	g = a1
	h = a2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = G - d
	H = G
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(H) {
		goto W
	}
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(w-127) < 4294967201 {
		goto d
	}
	switch w - 61 {
	case 0, 2:
		goto d
	case 1:
		goto af
	default:
	}
	if w == 95 {
		goto d
	}
af:
	ce = base.B2i32(w != 32)
	ac = ab + 4
	if base.B2i32(ce == 0)&base.B2i32(297 <= ac) != 0 {
		goto d
	}
	ad = H + 4
	if w != 32 {
		ab = ac
		H = ad
		goto ae
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a3 = cf + 16
	if 76 <= uint32(g-h+ac>>2+f-a3) {
		goto ag
	}
	if a3 == f {
		ai = f
		I = g
		J = h
		goto o
	}
	a5 = c + 36
	m.StepsLeft = b - 1
	cm = Fn20312(m, a5, a5, i, (e-d)>>2+1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = 32
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(co)
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7
	ai = a7
	I = g
	J = h
o:
	y = d
	z = ai
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad-4) <= uint32(y) {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cq)
	a9 = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a9
	y = y + 4
	z = a9
	goto ah
m:
	goto ad
ag:
	a4 = c + 36
	m.StepsLeft = b - 1
	cg = Fn20312(m, a4, a4, i, W+(e-d)>>2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	x = ci
	ae = l4
	af = k
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		ck = 32
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ck)
		ah = x + 1
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
		cl = *(*int32)(unsafe.Add(a, uint32(c)+60))
		ai = ah
		I = 0
		J = ah - cl - 16
		goto o
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cj)
	ag = 1
	x = x + ag
	ae = ae + ag
	af = af - ag
	goto aj
ai:
	a8 = y + 4
	r = ad
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(r) {
		G = r
		d = a8
		f = z
		g = I
		h = J
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp != 32 {
		G = r
		d = a8
		f = z
		g = I
		h = J
		goto n
	}
	r = r + 4
	goto ak
X:
	bb = c - -64
	if d-bb < 17 {
		goto d
	}
	if d == e {
		E = 0
		X = f
		Y = g
		Z = h
		goto g
	}
	aj = e - d
	if aj != 0 {
		goto al
	}
am:
	E = aj >> 2
	X = f
	Y = g
	Z = h
	goto g
al:
	base.MemoryCopy(m, bb, d, aj)
	goto am
k:
	bh = f
	bi = 1
	goto aa
Y:
	bf = c + 36
	m.StepsLeft = b - 1
	cx = Fn20312(m, bf, bf, i, be+W)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = cz
	ak = l4
	al = k
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		an = L
		goto Z
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cA)
	am = 1
	L = L + am
	ak = ak + am
	al = al - am
	goto an
ab:
	bj = 1
	bk = O + bj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	ao = bj
	O = bk
	goto l
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = cO
	ap = l4
	aq = k
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != 0 {
		goto aq
	}
	cQ = 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cQ)
	bp = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bp
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	as = 0
	at = bp - cR - 16
	goto h
F:
	bm = c + 36
	m.StepsLeft = b - 1
	cJ = Fn20312(m, bm, bm, i, W+(e-d)>>2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto ao
	}
	goto c
aq:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cP)
	ar = 1
	A = A + ar
	ap = ap + ar
	aq = aq - ar
	goto ap
G:
	if au != 0 {
		goto ar
	}
as:
	bu = 0
	goto H
ar:
	base.MemoryCopy(m, c - -64, d, au)
	goto as
I:
	bx = c - -64
	by = bx + ax<<2
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, by, 90-ax, c+436)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	av = 1
	aw = bx
	ay = cU<<2 + by
	goto i
J:
	bz = 66
	goto K
at:
	av = 0
	aw = n
	ax = P
	bv = aN
	bw = bZ
	goto i
N:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	aC = 1
	s = s + aC
	aA = aA + aC
	aB = aB + aC
	goto M
Q:
	t = aE
	goto R
j:
	if uint32(c2-aB) < uint32(bQ) {
		goto au
	}
av:
	bT = n + t<<2
	if ay == bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c9 - c8 + aH
	bH = t
	n = bT
	goto O
S:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = base.I32_div_u_s(dc-bL-14, int32(3))
	bQ = dd << 2
	aH = bL
	goto j
U:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[31]))))
	if df != 0 {
		goto ax
	}
	bO = 1
ay:
	bP = bO
	goto V
ax:
	bO = 3
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + (bI - bS) + 16
	if bR == 0 {
		goto aA
	}
	aO = 1
	b0 = int32(uint32(t) >> (uint(aO) % 32))
	if uint32(b0) <= uint32(aO) {
		goto aB
	}
	b1 = b0
aC:
	aE = b1
	goto P
au:
	bR = base.B2i32(t != 1)
	bS = c4 + 16
	if bR|base.B2i32(bS != bI) != 0 {
		goto az
	}
	goto av
aw:
	o = c + 36
	m.StepsLeft = b - 1
	Fn20676(m, c+8, o, l3)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn20312(m, o, o, i, 2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 0 {
		j = 0
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dj = 15679
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU + 2
	dk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4982(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bV = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dm - p - 16
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(bV)
	do = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if do == 4 {
		goto aD
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dp | 512
aD:
	j = p
	goto b
aA:
	aI = 0
	bW = c + 8
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32, int32, int32, int32))(m, aI, aI, bW, 1)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aJ = c + 36
	m.StepsLeft = b - 1
	Fn20676(m, bW, aJ, l3)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	dt = Fn20312(m, aJ, aJ, i, k+3)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		j = aI
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dv = 15679
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(dv)
	B = bX + 2
	aK = l4
	aL = k
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 0 {
		goto aF
	}
	dx = 32
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(dx)
	bY = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bY
	dy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bZ = bY - dy - 16
	aN = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if base.B2i32(dz == aN)|base.B2i32(4294967290 < uint32(P-91)) != 0 {
		bA = n
		bB = aN
		bC = bZ
		goto L
	}
	if aD != 0 {
		goto aG
	}
aH:
	goto at
aF:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(dw)
	aM = 1
	B = B + aM
	aK = aK + aM
	aL = aL - aM
	goto aE
aG:
	base.MemoryCopy(m, c - -64, n, aD)
	goto aH
aB:
	b1 = aO
	goto aC
}
func Fn21698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, b0, c, b1, b2, b3, y, b4, b5, aI, b6, aJ, b7, b8, b9, ca int32
	var cb, cc, cd, aK, ce, cf, aL, cg, aM, aN, ch, o, z, ci, cj, ck int32
	var aO, cl, A, cm, U, d, cn, co, aP, cp, cq, cr, cs, ct, cu, aQ int32
	var cv, cw, aR, cx, cy, p, V, g, aS, aT, W, B, C, cz, cA, X int32
	var cB, aU, aV, aW, cC, cD, cE, cF, aX, j, Y, aY, aZ, D, Z, aa int32
	var E, s, h, a0, q, cG, a1, ab, cH, cI, k, cJ, ac, cK, cL, cM int32
	var a2, cN, F, cO, cP, a3, cQ, cR, cS, cT, ad, ae, a4, a5, cU, a6 int32
	var a7, a8, cV, cW, cX, cY, cZ, a9, ba, bb, c0, c1, bc, bd, c2, c3 int32
	var c4, af, c5, G, be, H, ag, bf, ah, bg, bh, bi, bj, bk, bl, l int32
	var n, r, bm, ai, bn, t, c6, c7, i, bo, bp, I, c8, c9, aj, da int32
	var db, dc, ak, dd, J, bq, K, al, br, am, bs, bt, bu, bv, bw, bx int32
	var by, e, de, df, bz, L, N, dg, dh, di, an, O, bA, bB, ao, P int32
	var ap, bC, bD, bE, bF, bG, bH, dj, dk, bI, bJ, Q, aq, ar, as, bK int32
	var dl, at, au, dm, dn, av, bL, bM, bN, aw, ax, ay, bO, az, bP, aA int32
	var R, aB, bQ, bR, do, dp, aC, bS, bT, u, bU, aD, bV, dq, dr, aE int32
	var aF, bW, bX, ds, f, v, dt, S, du, dv, dw, aG, dx, bY, dy, T int32
	var dz, dA, bZ, w, dB, aH, dC, dD int64
	x = 0
	b0 = m.G0
	c = b0 - 192
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = l3
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+304))
	if b4 != 0 {
		goto p
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(y)+380))
	if aI == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+388))
	b8 = base.I32_rem_u_s(aJ, b7)
	if b8 != 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+384))
	m.StepsLeft = b - 1
	ca = m.T0[aI].(func(*base.Module, int32) int32)(m, b9)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cc + 1
d:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = 0
	if base.B2i32(cd == aK)|base.B2i32(l1 == aK) != 0 {
		T = x
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ce) <= uint32(l1-1) {
		goto r
	}
	aL = int32(1) << (uint(l1&7) % 32)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = cg + int32(uint32(l1)>>3)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aL&aN != 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ci = int32(int64(aL) | int64(aN))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 9015867
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	ck = cj + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ck)
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+220))
	m.StepsLeft = b - 1
	A = m.T0[cl].(func(*base.Module, int32, int32, int32, int32) int32)(m, aO, l1, c+160, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if A == 0 {
		goto t
	}
	if base.B2i32(A != 3082)&base.B2i32(A != 7) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cr != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8787071, c+112)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aG = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	bY = 1
	dy = dx - bY
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dy)
	T = aG + bY
e:
	m.G0 = c + 192
	m.StepsLeft = b
	return T
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b5 + 1
	goto q
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l1
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8418827, c+144)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	T = x
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l1
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8419019, c+128)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	T = x
	goto e
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if dt&32 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn21408(m, v)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aG = f
	goto h
v:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	m.StepsLeft = b - 1
	aQ = Fn21659(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if aQ != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aR = Fn21737(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aR != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 9015841
	p = *(*int32)(unsafe.Add(a, uint32(d)+56))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	g = p + V
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	aT = 8
	W = aS << (uint(aT) % 32)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	C = W | B
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 0 {
		goto y
	}
z:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = dz + base.I64_extend_i32_u(C)
A:
	if X == 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	j = aX
	Y = -1
	aY = 1
C:
	aZ = X << 2
	D = (cz | cA<<(uint(aT)%32) - 1) & 65535
	if C == 0 {
		goto D
	}
	Z = 1
	aa = z - 4
	E = V - aZ + p + C<<(uint(Z)%32) + 10
	s = Z
	h = Y
	a0 = B + W
	q = aY
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cG != 0 {
		goto F
	}
	bm = s
	ai = h
G:
	dD = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dD
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn
	if bm == bn {
		goto H
	}
	t = ai
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 <= 0 {
		f = t
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if c7 != 0 {
		e = j
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if C == bo {
		e = i
		goto i
	}
	bp = B + W
	I = aS<<9 | B<<1 + V - aZ + p + 10
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aj = c8 | c9<<8
	da = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, aj+p)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ak = 1
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	J = dd + ak
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i+J<<2))) = db + aj - ak | aj<<16
	bq = int32(uint32(J) >> (uint(ak) % 32))
	if bq == 0 {
		goto j
	}
	al = bq
	am = J
	K = al
	br = am
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 2
	bt = i + K<<(uint(bs)%32)
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = i + br<<(uint(bs)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bu) <= uint32(bw) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = bw
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	bx = int32(uint32(K) >> 1)
	if bx != 0 {
		al = bx
		am = K
		K = al
		br = am
		goto K
	}
j:
	by = bp - 1
	if 0 < by {
		bp = by
		I = I - 2
		goto J
	}
	e = i
i:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bz = de | df<<8
	if bz != 0 {
		goto L
	}
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ == 0 {
		goto N
	}
	Q = bJ
	aq = D
	ar = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = e + Q<<2
	dl = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dl
	at = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(bK))) = -1
	if uint32(Q) < 3 {
		u = at
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(dn) < uint32(dm) {
		goto P
	}
	av = 2
Q:
	bL = e + av<<2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(au) < uint32(bM) {
		u = at
		goto f
	}
	aw = bL
	ay = av
	az = 1
	aA = bM
	bN = aw
	ax = ay
	bO = az
	bP = aA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e+bO<<2))) = bP
	*(*int32)(unsafe.Add(a, uint32(bN))) = au
	R = ax << 1
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aB) < uint32(R) {
		u = aB
		goto f
	}
	bQ = R | 1
	bR = 2
	do = *(*int32)(unsafe.Add(a, uint32(e+R<<(uint(bR)%32))))
	dp = *(*int32)(unsafe.Add(a, uint32(e+bQ<<(uint(bR)%32))))
	if uint32(dp) < uint32(do) {
		goto S
	}
	aC = R
T:
	bS = e + aC<<2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(bT) <= uint32(au) {
		aw = bS
		ay = aC
		az = ax
		aA = bT
		bN = aw
		ax = ay
		bO = az
		bP = aA
		goto R
	}
	u = aB
f:
	bU = aq & 65535
	aD = int32(uint32(as) >> 16)
	if uint32(bU) < uint32(aD) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8419135, c+32)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if dr != 0 {
		f = t
		goto b
	}
	aE = aq
	aF = ar
k:
	bW = z + (aE ^ -1 | -65536) + aF
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if bW == bX {
		f = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bW
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8419044, c+16)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f = t
	goto b
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+160))
	d = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cn != l1 {
		goto V
	}
W:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if uint32(cp) < 21 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 20
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8788160, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = -1
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	co = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = co
	if l1 == 1 {
		goto X
	}
	aP = 0
Y:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aP)
	goto W
X:
	aP = 100
	goto Y
w:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8789391, c+96)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	f = -1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aR
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8571047, c+80)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f = -1
	goto b
y:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cB != 0 {
		goto A
	}
	goto z
B:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = 16711935
	aW = base.I32_rotr(aU&aV, int32(8)) | base.I32_rotr(aU, int32(24))&aV
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if cC != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	cE = Fn21698(m, l0, aW, c+184, l3)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = x
	Y = cE
	aY = 0
	goto C
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 9017177
	m.StepsLeft = b - 1
	Fn21791(m, l0, aW, 5, l1)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aa
H:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ct)
	f = ai
	goto b
D:
	dA = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dA
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	t = Y
	goto I
F:
	a1 = 1
	ab = a0 - a1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ab
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E+a1))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	k = cH | cI<<8
	if base.B2i32(uint32(D) < uint32(k))&base.B2i32(uint32(k) <= uint32(aa)) == 0 {
		goto ab
	}
	ac = k + p
	cK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32, int32))(m, d, ac, c+160)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	if uint32(z) < uint32(k+cM) {
		goto ac
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if F == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if 1 < uint32(cP) {
		goto l
	}
	a3 = 0
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8656064, a3)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	l = a3
	n = h
	r = q
c:
	if 0 < ab {
		E = E - 2
		s = l
		h = n
		a0 = ab
		q = r
		goto E
	}
	bm = l
	ai = n
	goto G
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D + Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8418793, c+48)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	l = 0
	n = h
	r = q
	goto c
ac:
	a2 = 0
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8710466, a2)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	l = a2
	n = h
	r = q
	goto c
l:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR != 0 {
		goto ad
	}
	ae = F
	a4 = q
ae:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+176)))
	if uint32(a5) < uint32(ae) {
		goto af
	}
ag:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cZ == 0 {
		goto ah
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	af = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	G = c5 + af
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j+G<<2))) = k + c4 - af | k<<16
	be = int32(uint32(G) >> (uint(af) % 32))
	if be == 0 {
		goto m
	}
	ag = be
	ah = G
	H = ag
	bf = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 2
	bh = j + H<<(uint(bg)%32)
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = j + bf<<(uint(bg)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bi) <= uint32(bk) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bk
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi
	bl = int32(uint32(H) >> 1)
	if bl != 0 {
		ag = bl
		ah = H
		H = ag
		bf = ah
		goto ai
	}
m:
	l = s
	n = h
	r = a4
	goto c
ad:
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+184))
	w = *(*int64)(unsafe.Add(a, uint32(c)+160))
	if q != 0 {
		goto aj
	}
	if w < bZ {
		aH = w
		ad = F
		goto n
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8548095, c - -64)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dB = *(*int64)(unsafe.Add(a, uint32(c)+160))
	aH = dB
	ad = cT
n:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aH
	ae = ad
	a4 = 0
	goto ae
aj:
	if bZ < w {
		goto ak
	}
	aH = w
	ad = F
	goto n
af:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+cU-4)))
	a7 = 16711935
	a8 = base.I32_rotr(a6&a7, int32(8)) | base.I32_rotr(a6, int32(24))&a7
	cV = base.I32_div_u_s(ae+(z-5)-a5, aa)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if cW != 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn21696(m, l0, 0, a8, cV)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ag
al:
	m.StepsLeft = b - 1
	Fn21791(m, l0, a8, 3, l1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto am
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ba = 16711935
	bb = base.I32_rotr(a9&ba, int32(8)) | base.I32_rotr(a9, int32(24))&ba
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if c0 != 0 {
		goto an
	}
ao:
	bc = 0
	dC = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	bd = Fn21698(m, l0, bb, c+184, dC)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bd == h {
		l = s
		n = h
		r = bc
		goto c
	}
	m.StepsLeft = b - 1
	Fn21697(m, l0, 8483661, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	l = s
	n = bd
	r = bc
	goto c
an:
	m.StepsLeft = b - 1
	Fn21791(m, l0, bb, 5, l1)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ao
L:
	L = bz
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + p
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	an = 1
	O = di + an
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e+O<<2))) = L + (dg | dh<<8) - an | L<<16
	bA = int32(uint32(O) >> (uint(an) % 32))
	if bA == 0 {
		goto o
	}
	ao = O
	ap = bA
	bB = ao
	P = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 2
	bD = e + P<<(uint(bC)%32)
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = e + bB<<(uint(bC)%32)
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(bE) <= uint32(bG) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bG
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	bH = int32(uint32(P) >> 1)
	if bH != 0 {
		ao = P
		ap = bH
		bB = ao
		P = ap
		goto aq
	}
o:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bI = dj | dk<<8
	if bI != 0 {
		L = bI
		goto ap
	}
	goto M
N:
	aE = D
	aF = 0
	goto k
P:
	av = 3
	goto Q
S:
	aC = bQ
	goto T
U:
	bV = ar + (bU ^ -1) + aD
	if u != 0 {
		Q = u
		aq = as
		ar = bV
		goto O
	}
	aE = as
	aF = bV
	goto k
u:
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	du = *(*int32)(unsafe.Add(a, uint32(S)+144))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(S)+128))
	*(*int32)(unsafe.Add(a, uint32(S)+128)) = dv - 1
	aG = f
	goto h
}
func Fn21705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aT, c3, b, aU, aV, c4, k, ad, aW, c5, ae, c6, aX, aY, aZ, a0 int32
	var a1, a2, E, a3, af, ag, a4, a5, ah, a6, ai, a7, c7, aj, c8, a8 int32
	var a9, ba, bb, bc, bd, F, be, ak, al, c9, bf, am, bg, bh, bi, da int32
	var bj, an, bk, bl, bm, bn, bo, ao, T, J, h, l, Q, U, p, bp int32
	var V, q, bq, br, bs, K, j, db, dc, dd, de, df, bt, bu, dg, dh int32
	var i, bv, L, r, bw, bx, W, d, g, by, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, bz, ds, bA, dt, du, dv, dw, bB, bC, bD, dx, ap int32
	var dy, n, bE, aq, bF, dz, ar, dA, bG, bH, bI, bJ, bK, bL, bM, as int32
	var dB, s, bN, bO, N, X, dC, dD, dE, R, dF, bP, dG, bQ, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, at, au, av, aw, ax, bR, bS, bT int32
	var ay, bU, Y, o, S, az, bV, dR, aA, dS, bW, bX, bY, bZ, b0, b1 int32
	var b2, aB, dT, G, b3, O, dU, dV, dW, aC, b4, dX, b5, b6, dY, dZ int32
	var aD, aE, aF, aG, aH, b7, b8, b9, aI, ca, Z, cb, cc, t, u, v int32
	var cd, ce, cf, w, cg, d0, d1, ch, ci, cj, aJ, d2, d3, d4, d5, d6 int32
	var d7, e, f, P, aa, d8, d9, aK, ea, ck, x int32
	var cl, aL, cm, cn, co, cp, cq, eb, y, cr, aM, cs, ct, cu, cv, cw int64
	var ec, z, ed, ee, ef, eg, eh, ei, ej, ek, ab, cx, aN, cy, cz, el int64
	var em, en, eo, ep, A, cA, cB, cC, cD, cE, cF, cG, B, eq, er, es int64
	var et, eu, ev, ew, ex, ac, cH, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aO, cI, aP, cJ int64
	var cK, aQ, cL, cM, cN, cO, cP, eT, C, cQ, aR, cR, cS, cT, cU, cV int64
	var eU, D, eV, eW, eX, eY, eZ, e0, e1, e2, aS, cW, cX, cY int64
	var H, cZ, c0, c1, I, c2 float64
	aT = 0
	c3 = m.G0
	b = c3 - 112
	m.G0 = b
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l3 != 0 {
		goto w
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= a6 {
		goto x
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	a7 = ai & 255
	if 0 <= ai {
		goto y
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= aj {
		goto z
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cr = base.I64_extend_i32_u(a8) & 255
	if 0 <= a8 {
		z = cr
		F = l1
		goto e
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	aM = 255
	cs = base.I64_extend_i32_u(a9)&aM ^ (base.I64_extend_i32_u(ai)&aM<<14 ^ base.I64_extend_i32_u(aj)&aM<<7 ^ cr<<21) ^ 270548992
	if 0 <= a9 {
		z = cs
		F = l1 + 3
		goto e
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	ct = base.I64_extend_i32_u(ba)&255 ^ cs<<7 ^ 16384
	if 0 <= ba {
		z = ct
		F = l1 + 4
		goto e
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	cu = base.I64_extend_i32_u(bb)&255 ^ ct<<7 ^ 16384
	if 0 <= bb {
		z = cu
		F = l1 + 5
		goto e
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	cv = base.I64_extend_i32_u(bc)&255 ^ cu<<7 ^ 16384
	if 0 <= bc {
		z = cv
		F = l1 + 6
		goto e
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	cw = base.I64_extend_i32_u(bd)&255 ^ cv<<7 ^ 16384
	if 0 <= bd {
		z = cw
		F = l1 + 7
		goto e
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	z = ec | cw<<8 ^ 32768
	F = l1 + 8
e:
	if 4294967296 <= uint64(z) {
		goto A
	}
	be = base.I32_wrap_i64(z)
B:
	ak = be
	al = F - l1 + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ak
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bf = al & 255
	am = c9
C:
	bl = bf
	bm = aU
	bn = am
	bo = aT
	ao = am
D:
	if uint32(ao) <= uint32(l0) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 93781
	*(*int32)(unsafe.Add(a, uint32(b))) = 8571027
	m.StepsLeft = c - 1
	Fn21352(m, 11, 8808890, b)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto f
	}
	d7 = 11
	*(*uint8)(unsafe.Add(a, uint32(l2)+23)) = uint8(d7)
	x = aT
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
l:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d9+Q))))
	if aK == 0 {
		x = P
		goto c
	}
	if aK&2 != 0 {
		goto F
	}
G:
	x = 0 - P
	goto c
a:
	P = f
	aa = base.B2i32(e == 0)
	goto l
n:
	bl = bj
	bm = aU + 40
	bn = an
	bo = 1
	ao = bk + an
	goto D
o:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[32]))))
	bj = bg
	an = bi
	bk = da
	goto n
w:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 0 <= aV {
		goto H
	}
	k = l1 + 1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	aW = ad & 255
	if 0 <= ad {
		goto I
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= ae {
		goto J
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	cl = base.I64_extend_i32_u(aX) & 255
	if 0 <= aX {
		y = cl
		E = k
		goto g
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	aL = 255
	cm = base.I64_extend_i32_u(aY)&aL ^ (base.I64_extend_i32_u(ad)&aL<<14 ^ base.I64_extend_i32_u(ae)&aL<<7 ^ cl<<21) ^ 270548992
	if 0 <= aY {
		y = cm
		E = l1 + 4
		goto g
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(k)+4)))
	cn = base.I64_extend_i32_u(aZ)&255 ^ cm<<7 ^ 16384
	if 0 <= aZ {
		y = cn
		E = l1 + 5
		goto g
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	co = base.I64_extend_i32_u(a0)&255 ^ cn<<7 ^ 16384
	if 0 <= a0 {
		y = co
		E = l1 + 6
		goto g
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	cp = base.I64_extend_i32_u(a1)&255 ^ co<<7 ^ 16384
	if 0 <= a1 {
		y = cp
		E = l1 + 7
		goto g
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	cq = base.I64_extend_i32_u(a2)&255 ^ cp<<7 ^ 16384
	if 0 <= a2 {
		y = cq
		E = l1 + 8
		goto g
	}
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	y = eb | cq<<8 ^ 32768
	E = l1 + 9
g:
	if 4294967296 <= uint64(y) {
		goto K
	}
	a3 = base.I32_wrap_i64(y)
L:
	af = a3
	ag = E - k + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = af
	a4 = ag&255 + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(ah) < 128 {
		bg = a4
		bh = ah
		bi = a5
		goto o
	}
	bj = a4
	an = a5
	bk = int32(uint32(ah-12) >> 1)
	goto n
H:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bg = 2
	bh = aV
	bi = c4
	goto o
I:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	af = c5&127<<7 | aW
	ag = 2
	goto p
J:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	af = ae&255 | (aW<<7&16256 | c6&127<<14)
	ag = 3
	goto p
K:
	a3 = -1
	goto L
x:
	bf = 1
	am = a6 & 255
	goto C
y:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = c7&127<<7 | a7
	al = 2
	goto m
z:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = aj&255 | (a7<<7&16256 | c8&127<<14)
	al = 3
	goto m
A:
	be = -1
	goto B
E:
	T = l2 + 23
	J = bl
	h = bm
	l = ao
	Q = bo
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if U&36 != 0 {
		goto N
	}
	if U&8 != 0 {
		goto O
	}
	if U&2 != 0 {
		goto P
	}
	o = l1 + J
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if U&16 != 0 {
		goto Q
	}
	cb = 1
	switch S {
	case 0, 10:
		w = S
		goto k
	default:
		e = S
		f = cb
		goto a
	case 7:
		goto R
	}
q:
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(d4)
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	x = d5
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93943
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8571027
	m.StepsLeft = c - 1
	Fn21352(m, 11, 8808890, b+16)
	a = m.M
	c = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto f
	}
	d3 = 11
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(d3)
	x = 0
	goto c
k:
	cg = Q + 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if cg == d0 {
		goto q
	}
	if 128 <= uint32(w) {
		goto T
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[32]))))
	ch = d1
U:
	ci = ch + l
	if uint32(l0) < uint32(ci) {
		goto q
	}
	cj = J
	cX = base.I64_extend_i32_u(w)
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = cj + 1
	cY = int64(uint64(cX) >> 7)
	if cY != 0 {
		cj = aJ
		cX = cY
		goto V
	}
	if uint32(aJ) < uint32(bn) {
		J = aJ
		h = h + 40
		l = ci
		Q = cg
		goto M
	}
	goto S
R:
	v = l1 + l
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	aS = eV<<48 | eW<<56 | eX<<40 | eY<<32 | eZ<<24 | e0<<16 | e1<<8 + e2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	cW = 9218868437227405312
	cd = base.B2i32(aS&4503599627370495 == 0) | base.B2i32(aS&cW != cW)
	if cd != 0 {
		goto W
	}
	ce = 1
X:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ce)
	cf = 7
	if cd != 0 {
		e = cf
		f = cb
		goto a
	}
	w = cf
	goto k
d:
	if u == 0 {
		w = t
		goto k
	}
	e = t
	f = u
	goto a
Y:
	if base.F64_lt(H, cZ) != 0 {
		goto Z
	}
	cc = 0
aa:
	t = K
	u = cc
	goto d
N:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 10 <= uint32(p) {
		goto ab
	}
	V = -1
	switch p {
	case 0:
		e = p
		f = V
		goto a
	default:
	case 7:
		goto ac
	}
	j = l1 + l
	cz = *(*int64)(unsafe.Add(a, uint32(h)))
	switch p - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	default:
	}
	B = base.I64_extend_i32_u(p - 8)
h:
	if B < cz {
		e = p
		f = V
		goto a
	}
	if B <= cz {
		w = p
		goto k
	}
	e = p
	f = 1
	goto a
ab:
	if p == 10 {
		goto aj
	}
	bp = 1
ak:
	P = bp
	aa = 0
	goto l
aj:
	bp = -1
	goto ak
ac:
	q = l1 + l
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	ab = ed<<48 | ee<<56 | ef<<40 | eg<<32 | eh<<24 | ei<<16 | ej<<8 + ek
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	bq = 8
	if ab&4503599627370495 != 0 {
		goto al
	}
	br = bq
am:
	cx = 9218868437227405312
	if ab&cx != cx {
		goto an
	}
	bs = br
ao:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bs)
	K = 7
	H = base.F64_reinterpret_i64(ab)
	if base.F64_ne(H, H)|base.F64_lt(H, float64(-9.223372036854776e+18)) != 0 {
		e = K
		f = V
		goto a
	}
	if base.F64_ge(H, float64(9.223372036854776e+18)) != 0 {
		goto ap
	}
	aN = *(*int64)(unsafe.Add(a, uint32(h)))
	cy = base.I64_trunc_sat_f64_s(H)
	if aN < cy {
		goto aq
	}
	if cy < aN {
		e = K
		f = V
		goto a
	}
	cZ = base.F64_convert_i64_s(aN)
	if base.F64_gt(H, cZ) == 0 {
		goto Y
	}
	e = K
	f = 1
	goto a
al:
	br = 1
	goto am
an:
	bs = bq
	goto ao
ap:
	e = K
	f = 1
	goto a
aq:
	e = K
	f = 1
	goto a
ai:
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	cA = 56
	cB = 65280
	cC = 40
	cD = 16711680
	cE = 24
	cF = 4278190080
	cG = 8
	B = A<<(uint(cA)%64) | A&cB<<(uint(cC)%64) | (A&cD<<(uint(cE)%64) | A&cF<<(uint(cG)%64)) | (int64(uint64(A)>>(uint(cG)%64))&cF | int64(uint64(A)>>(uint(cE)%64))&cD | (int64(uint64(A)>>(uint(cC)%64))&cB | int64(uint64(A)>>(uint(cA)%64))))
	goto h
ah:
	em = int64(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	en = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = em | (en<<16 | eo<<24 | ep<<8) | base.I64_extend_i32_u(dg|dh<<8)<<32
	goto h
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = 16711935
	B = base.I64_extend_i32_s(base.I32_rotr(bt&bu, int32(8)) | base.I32_rotr(bt, int32(24))&bu)
	goto h
af:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	df = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = base.I64_extend_i32_s(dd | (de<<8 | df<<16))
	goto h
ae:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dc = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = base.I64_extend_i32_s(db | dc<<8)
	goto h
ad:
	el = int64(*(*int8)(unsafe.Add(a, uint32(j))))
	B = el
	goto h
O:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 10 <= uint32(i) {
		goto ar
	}
	L = -1
	switch i {
	case 0:
		e = i
		f = L
		goto a
	default:
	case 7:
		goto as
	}
	d = l1 + l
	g = b - -64
	switch i {
	case 0, 11:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto aA
	case 8, 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = int32(uint32(i-12) >> (uint(ap) % 32))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(i&ap<<(uint(ap)%32))+uint32(_consts[33]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dy)
b:
	I = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_ne(I, I) != 0 {
		goto aD
	}
	if base.F64_lt(I, float64(-9.223372036854776e+18)) != 0 {
		goto aE
	}
	if base.F64_ge(I, float64(9.223372036854776e+18)) != 0 {
		e = i
		f = L
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cJ = base.I64_trunc_sat_f64_s(I)
	if aP < cJ {
		e = i
		f = L
		goto a
	}
	if cJ < aP {
		goto aF
	}
	c2 = base.F64_convert_i64_s(aP)
	if base.F64_gt(I, c2) != 0 {
		e = i
		f = L
		goto a
	}
	t = i
	u = base.F64_lt(I, c2)
	goto d
ar:
	if i == 10 {
		goto aG
	}
	bv = 1
aH:
	P = bv
	aa = 0
	goto l
aG:
	bv = -1
	goto aH
as:
	r = l1 + l
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	er = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	es = int64(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	et = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	ac = eq<<48 | er<<56 | es<<40 | et<<32 | eu<<24 | ev<<16 | ew<<8 + ex
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	cH = 9218868437227405312
	bw = base.B2i32(ac&4503599627370495 == 0) | base.B2i32(ac&cH != cH)
	if bw != 0 {
		goto aI
	}
	bx = 1
aJ:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bx)
	W = 7
	if bw == 0 {
		e = W
		f = L
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(h)))
	c1 = base.F64_reinterpret_i64(ac)
	if base.F64_gt(c0, c1) != 0 {
		e = W
		f = L
		goto a
	}
	if base.F64_lt(c0, c1) == 0 {
		w = W
		goto k
	}
	e = W
	f = 1
	goto a
aI:
	bx = 8
	goto aJ
aB:
	dx = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dx)
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(i - 8)
	goto b
aA:
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aO = eL + (eM<<48 | eN<<56 | eO<<40 | eP<<32 | eQ<<24 | eR<<16 | eS<<8)
	*(*int64)(unsafe.Add(a, uint32(g))) = aO
	bB = 8
	if aO&4503599627370495 != 0 {
		goto aK
	}
	bC = bB
aL:
	cI = 9218868437227405312
	if aO&cI != cI {
		goto aM
	}
	bD = bC
aN:
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bD)
	goto b
az:
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	dw = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dw)
	*(*int64)(unsafe.Add(a, uint32(g))) = eD + (eJ<<48 | eK<<56 | eI<<40 | eH<<32 | eG<<24 | eF<<16 | eE<<8)
	goto b
ay:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	du = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dv = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(g))) = ez | (eB<<16 | eC<<24 | eA<<8) | base.I64_extend_i32_u(dt|du<<8)<<32
	goto b
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ds)
	bA = 16711935
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(base.I32_rotr(bz, int32(24))&bA | base.I32_rotr(bz&bA, int32(8)))
	goto b
aw:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	dr = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dr)
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(do | (dp<<8 | dq<<16))
	goto b
av:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	dn = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dn)
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(dl | dm<<8)
	goto b
au:
	ey = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	dk = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dk)
	*(*int64)(unsafe.Add(a, uint32(g))) = ey
	goto b
at:
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dj)
	goto b
aC:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = by
	di = 1025
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	goto b
aK:
	bC = 1
	goto aL
aM:
	bD = bB
	goto aN
aD:
	e = i
	f = 1
	goto a
aE:
	e = i
	f = 1
	goto a
aF:
	e = i
	f = 1
	goto a
P:
	n = l1 + J
	bE = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= bE {
		goto aO
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	bF = aq & 255
	if 0 <= aq {
		goto aP
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if 0 <= ar {
		goto aQ
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	cK = base.I64_extend_i32_u(bG) & 255
	if 0 <= bG {
		C = cK
		goto i
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	aQ = 255
	cL = base.I64_extend_i32_u(bH)&aQ ^ (base.I64_extend_i32_u(aq)&aQ<<14 ^ base.I64_extend_i32_u(ar)&aQ<<7 ^ cK<<21) ^ 270548992
	if 0 <= bH {
		C = cL
		goto i
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(n)+4)))
	cM = base.I64_extend_i32_u(bI)&255 ^ cL<<7 ^ 16384
	if 0 <= bI {
		C = cM
		goto i
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(n)+5)))
	cN = base.I64_extend_i32_u(bJ)&255 ^ cM<<7 ^ 16384
	if 0 <= bJ {
		C = cN
		goto i
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(n)+6)))
	cO = base.I64_extend_i32_u(bK)&255 ^ cN<<7 ^ 16384
	if 0 <= bK {
		C = cO
		goto i
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(n)+7)))
	cP = base.I64_extend_i32_u(bL)&255 ^ cO<<7 ^ 16384
	if 0 <= bL {
		C = cP
		goto i
	}
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	C = eT | cP<<8 ^ 32768
i:
	if 4294967296 <= uint64(C) {
		goto aR
	}
	bM = base.I32_wrap_i64(C)
aS:
	as = bM
r:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = as
	dB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = dB
aT:
	if uint32(s) < 12 {
		goto aU
	}
	bN = 1
	bO = 7
	if s&bN == 0 {
		e = bO
		f = bN
		goto a
	}
	N = int32(uint32(s-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	if uint32(N+l) <= uint32(l0) {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 93862
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8571027
	m.StepsLeft = c - 1
	Fn21352(m, 11, 8808890, b+48)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto f
	}
	dE = 11
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dE)
	x = 0
	goto c
aO:
	s = bE & 255
	goto aT
aP:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	as = dz&127<<7 | bF
	goto r
aQ:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	as = ar&255 | (bF<<7&16256 | dA&127<<14)
	goto r
aR:
	bM = -1
	goto aS
aU:
	e = s
	f = -1
	goto a
aX:
	R = *(*int32)(unsafe.Add(a, uint32(X+Q<<2)+20))
	if R != 0 {
		goto aY
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N < at {
		goto aZ
	}
	au = at
a0:
	av = 0
	if au == av {
		Y = av
		goto s
	}
	aw = l1 + l
	ax = dQ
	bR = au
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bS == bT {
		goto a2
	}
	Y = bS - bT
s:
	if Y != 0 {
		e = bO
		f = Y
		goto a
	}
	t = s
	u = N - at
	goto d
aV:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(X)+8)))
	if uint32(Q) < uint32(dC) {
		goto aX
	}
	goto aW
f:
	m.StepsLeft = c
	return 0
aY:
	dF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(dF)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(bP)
	dG = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	bQ = l1 + l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if dH == bP {
		goto a3
	}
	m.StepsLeft = c - 1
	dO = Fn21744(m, b - -64, h, R, T)
	a = m.M
	c = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto f
	}
	t = s
	u = dO
	goto d
a3:
	dI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = c - 1
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dI, N, bQ, dJ, dK)
	a = m.M
	c = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto f
	}
	t = s
	u = dM
	goto d
aZ:
	au = N
	goto a0
a2:
	ay = 1
	bU = bR - ay
	if bU != 0 {
		aw = aw + ay
		ax = ax + ay
		bR = bU
		goto a1
	}
	Y = av
	goto s
Q:
	if base.I32_extend8_s(S) < 0 {
		goto a4
	}
	G = S
a5:
	if G&1|base.B2i32(uint32(G) < 12) != 0 {
		e = G
		f = -1
		goto a
	}
	b3 = G - 12
	O = int32(uint32(b3) >> 1)
	if uint32(l0) < uint32(O+l) {
		goto a6
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if dW&4 != 0 {
		goto a7
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O < aD {
		goto a8
	}
	aE = aD
a9:
	aF = 0
	if aE == aF {
		Z = aF
		goto t
	}
	aG = l1 + l
	aH = dZ
	b7 = aE
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b8 == b9 {
		goto bb
	}
	Z = b8 - b9
t:
	if Z != 0 {
		goto bc
	}
	t = G
	u = O - aD
	goto d
a4:
	az = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	bV = az & 255
	if 0 <= az {
		goto bd
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if 0 <= aA {
		goto be
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	cQ = base.I64_extend_i32_u(bW) & 255
	if 0 <= bW {
		D = cQ
		goto j
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	aR = 255
	cR = base.I64_extend_i32_u(bX)&aR ^ (base.I64_extend_i32_u(az)&aR<<14 ^ base.I64_extend_i32_u(aA)&aR<<7 ^ cQ<<21) ^ 270548992
	if 0 <= bX {
		D = cR
		goto j
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(o)+4)))
	cS = base.I64_extend_i32_u(bY)&255 ^ cR<<7 ^ 16384
	if 0 <= bY {
		D = cS
		goto j
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	cT = base.I64_extend_i32_u(bZ)&255 ^ cS<<7 ^ 16384
	if 0 <= bZ {
		D = cT
		goto j
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	cU = base.I64_extend_i32_u(b0)&255 ^ cT<<7 ^ 16384
	if 0 <= b0 {
		D = cU
		goto j
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cV = base.I64_extend_i32_u(b1)&255 ^ cU<<7 ^ 16384
	if 0 <= b1 {
		D = cV
		goto j
	}
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	D = eU | cV<<8 ^ 32768
j:
	if 4294967296 <= uint64(D) {
		goto bf
	}
	b2 = base.I32_wrap_i64(D)
bg:
	aB = b2
u:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aB
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = dT
	goto a5
bd:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aB = dR&127<<7 | bV
	goto u
be:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aB = aA&255 | (bV<<7&16256 | dS&127<<14)
	goto u
bf:
	b2 = -1
	goto bg
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 93892
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8571027
	m.StepsLeft = c - 1
	Fn21352(m, 11, 8808890, b+32)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto f
	}
	dV = 11
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dV)
	x = 0
	goto c
a7:
	if b3 == 0 {
		goto v
	}
	aC = l1 + l
	b4 = O
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dX == 0 {
		goto bi
	}
	P = 1
	aa = 0
	goto l
v:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	t = G
	u = O - dY
	goto d
bi:
	b5 = 1
	b6 = b4 - b5
	if b6 != 0 {
		aC = aC + b5
		b4 = b6
		goto bh
	}
	goto v
a8:
	aE = O
	goto a9
bb:
	aI = 1
	ca = b7 - aI
	if ca != 0 {
		aG = aG + aI
		aH = aH + aI
		b7 = ca
		goto ba
	}
	Z = aF
	goto t
bc:
	e = 7
	f = Z
	goto a
Z:
	cc = -1
	goto aa
W:
	ce = 8
	goto X
T:
	ch = int32(uint32(w-12) >> 1)
	goto U
F:
	if aa != 0 {
		goto bj
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	ck = ea & 1
bk:
	if ck == aK&1 {
		x = P
		goto c
	}
	goto G
bj:
	ck = 1
	goto bk
}
func Fn22007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bv, c, bw, bx, N, by, d, x, aa, ab, n, bz, bA, bB, bC int32
	var aG, bD, bE, bF, aH, D, ac, bG, bH, bI, bJ, E, aI, O, bK, ad int32
	var bL, j, y, bM, bN, bO, ae, bP, bQ, aJ, r, bR, aK, bS, aL, af int32
	var F, aM, bT, aN, aO, bU, aP, aQ, aR, h, bV, ag, bW, aS, aT, ah int32
	var bX, bY, bZ, b0, G, aU, P, b1, aV, b2, Q, aW, b3, aX, b4, aY int32
	var R, aZ, a0, ai, b5, b6, b7, b8, H, a1, a2, z, a3, b9, a4, a5 int32
	var ca, a6, a7, a8, A, a9, cb, e, aj, o, B, ak, ba, cc, bb, al int32
	var cd, ce, k, cf, I, S, am, cg, ch, ci, cj, J, bc, an, ck, cl int32
	var cm, cn, K, ao, co, cp, T, cq, cr, ap, aq, cs, ar, ct, bd, U int32
	var cu, cv, as, at, au, av, cw, cx, be, bf, bg, bh, bi, cy, cz, bj int32
	var V, bk, cA, cB, s, C, t, aw, u, cC, cD, bl, ax, cE, cF, cG int32
	var cH, W, f, l, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, bm, c3, bn, c4, ay, c5, c6 int32
	var g, i, bo, X, c7, c8, c9, da, db, dc, bp, dd, az, de, aA, aB int32
	var p, aC, Y, df, bq, dg, dh, di, Z, L, q, v, w, dj, dk, aD int32
	var aE, dl, dm, dn, do, br, dp, bs, bt, dq, dr, ds, bu int32
	_, _, _, _, _, _, _, _, _ = bH, bY, b6, ch, cl, cA, cF, cV, cX
	aF = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if 0 < bx {
		goto n
	}
o:
	az = 0
	if l1 == az {
		L = l0
		q = l2
		v = az
		w = c
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if de == 0 {
		L = l0
		q = l2
		v = az
		w = c
		goto e
	}
	aA = l0
	aB = l2
	p = c
	aC = l1
p:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+108))
	df = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if df <= Y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = Y + 1
	di = *(*int32)(unsafe.Add(a, uint32(p)+104))
	Z = di + Y*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z))) = 16
	L = aA
	q = aB
	v = Y
	w = p
e:
	dj = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if 0 < dj {
		goto r
	}
s:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bs)
	if v == bs {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bt-1 == v {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+83)))
	if dr != 0 {
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)+104))
	bu = ds + v*20
v:
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bt
d:
	m.StepsLeft = b
	return
n:
	N = l0 + 132
	by = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	d = by
	x = aF
	aa = aF
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+7)))
	if bz&1 == 0 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aG = 0
	if base.B2i32(bC == aG)|base.B2i32(l1 == aG) != 0 {
		O = x
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE&32 == 0 {
		O = x
		goto f
	}
	if x == 0 {
		goto y
	}
	D = x
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bG <= ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = bJ + ac*20
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = 81
	O = D
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = bK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
	m.StepsLeft = b - 1
	Fn22009(m, l0, bB, ad, 16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	j = O
	y = ad
B:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 <= bM {
		goto C
	}
	if n == 0 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == 1 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= a6 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a8 + z
	A = a8 + 1
g:
	a9 = 0
	m.StepsLeft = b - 1
	Fn22004(m, l0, n, A, a9, 1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = A
	aj = A
	o = z
	B = a9
i:
	ak = 0
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(n == ak)|base.B2i32(ba < ak) == ak {
		goto G
	}
	k = y
H:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 <= cf {
		goto I
	}
	T = d + 4
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if cr&32 == 0 {
		s = e
		C = o
		t = j
		aw = T
		u = k
		goto j
	}
	if o <= 0 {
		as = e
		at = o
		au = T
		av = k
		goto k
	}
	ap = 1
	aq = n + 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	ar = Fn21550(m, l0, cs)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if ar == 0 {
		goto K
	}
L:
	if ar != 0 {
		be = e
		bf = o
		bg = ar
		bh = T
		bi = k
		goto M
	}
	as = e
	at = o
	au = T
	av = k
k:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	be = as
	bf = at
	bg = cx
	bh = au
	bi = av
M:
	if j != 0 {
		V = j
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if cy == 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bj = cz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bj
	V = bj
l:
	bk = 0
	m.StepsLeft = b - 1
	cA = Fn21925(m, c, 86, V, bk, bk, bg, -2)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	s = be
	C = bf
	t = V
	aw = bh
	u = bi
j:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bl = cC + (cD + aa)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cE <= ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ax + 1
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	W = cH + ax*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(W))) = 166
P:
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if cI != 0 {
		goto Q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bm = c1 + c2*20
	*(*int32)(unsafe.Add(a, uint32(bm-4))) = f
	c3 = 248
	*(*uint8)(unsafe.Add(a, uint32(bm-19))) = uint8(c3)
c:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bn {
		goto R
	}
S:
	if C == 1 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C <= c6 {
		g = t
		i = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	g = t
	i = u
b:
	if i == 0 {
		goto m
	}
	bo = i ^ -1
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(X)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)+68))
	if c7+c8 < 0 {
		goto U
	}
	da = *(*int32)(unsafe.Add(a, uint32(X)+72))
	db = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(da+bo<<2))) = db
m:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dc != 0 {
		goto d
	}
	bp = aa + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if bp < dd {
		d = d + 24
		x = g
		aa = bp
		goto w
	}
	if g != 0 {
		aA = l0
		aB = l2
		p = c
		aC = g
		goto p
	}
	goto o
x:
	j = x
	y = 0
	goto B
y:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = bF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aH
	D = aH
	goto z
A:
	m.StepsLeft = b - 1
	bH = Fn21529(m, c, 81, l1, D, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI == 0 {
		O = D
		goto f
	}
a:
	m.StepsLeft = b
	return
D:
	bd = d + 4
	U = 0
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+4)))
	if cv&32 != 0 {
		as = U
		at = U
		au = bd
		av = y
		goto k
	}
	s = U
	C = U
	t = j
	aw = bd
	u = y
	goto j
C:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	aJ = 0
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bR != 0 {
		goto V
	}
	aK = aJ
W:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if bS != 0 {
		goto X
	}
	aL = 0
Y:
	af = bP + base.B2i32(bQ == aJ) + aK + aL
	F = af + 1
	if af == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af < aP {
		goto aa
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aR + F
	h = aR + 1
h:
	m.StepsLeft = b - 1
	Fn22004(m, l0, ae, h, 0, 1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if bW == 0 {
		goto ab
	}
	P = ag
ac:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b1 == 0 {
		goto ad
	}
	aV = h + P
	m.StepsLeft = b - 1
	Fn22004(m, l0, n, aV, 0, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Q = aV
	aW = P + r
ae:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	aX = 0
	if base.B2i32(b3 == aX)|base.B2i32(r <= aX) != 0 {
		e = h
		aj = Q
		o = r
		B = F
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b4 != 0 {
		goto af
	}
	aY = h
ag:
	R = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = R + (h + aW)
	a0 = R + aY
	ai = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if b5 <= ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = b8 + ai*20
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(H))) = 185
aj:
	a2 = R + 1
	if r != a2 {
		R = a2
		goto ah
	}
	e = h
	aj = Q
	o = r
	B = F
	goto i
V:
	aK = r
	goto W
X:
	aL = r
	goto Y
Z:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aM != 0 {
		aO = aM - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aO)
		bU = *(*int32)(unsafe.Add(a, uint32(N+aO&255<<2)))
		h = bU
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aN = bT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aN
	h = aN
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP - F
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ + F
	h = aQ
	goto h
ab:
	aS = h + ag
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bX <= ah {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ah + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	G = b0 + ah*20
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(G))) = 127
al:
	P = ag + 1
	goto ac
ak:
	m.StepsLeft = b - 1
	bY = Fn21529(m, c, 127, aT, aS, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto al
ad:
	Q = h
	aW = P
	goto ae
af:
	aY = Q
	goto ag
ai:
	m.StepsLeft = b - 1
	b6 = Fn21529(m, c, 185, a0, aZ, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aj
E:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if a3 != 0 {
		a5 = a3 - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a5)
		ca = *(*int32)(unsafe.Add(a, uint32(N+a5&255<<2)))
		A = ca
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a4
	A = a4
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a6 - z
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7 + z
	A = a7
	goto g
G:
	if y == 0 {
		goto am
	}
	al = y
an:
	m.StepsLeft = b - 1
	cd = Fn22178(m, l0, l3, ba, al, n, aj)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cd
	k = al
	goto H
am:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bb = cc - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bb
	al = bb
	goto an
I:
	I = B - 1
	S = I + e
	am = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cg <= am {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = cj + am*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J))) = 98
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ck <= an {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	K = cn + an*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(K))) = 64908
ar:
	if B == 1 {
		goto as
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B <= cp {
		g = j
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	g = j
	i = k
	goto b
ao:
	m.StepsLeft = b - 1
	ch = Fn21529(m, c, 98, e, I, S)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cl = Fn21517(m, c, 140, bc, S, e, I)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ar
as:
	if e == 0 {
		g = j
		i = k
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ao) {
		g = j
		i = k
		goto b
	}
	co = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(N+ao<<2))) = e
	g = j
	i = k
	goto b
K:
	if ap < o {
		ap = ap + 1
		aq = aq + 16
		goto J
	}
	goto L
N:
	V = 0
	goto l
O:
	m.StepsLeft = b - 1
	cF = Fn21529(m, c, 166, 0, s, bl)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto P
Q:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cJ&16 == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+364))
	if uint32(cK) <= uint32(f) {
		goto at
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(cL) <= uint32(f) {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+360))
	if !(uint32(f) < uint32(cN)) {
		cO = *(*int32)(unsafe.Add(a, uint32(l)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = cO
		*(*int32)(unsafe.Add(a, uint32(l)+344)) = f
		goto c
	}
at:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+536))
	if cP != 0 {
		goto av
	}
	cR = *(*int32)(unsafe.Add(a, _consts[34]))
	if cR != 0 {
		goto aw
	}
ax:
	cZ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
au:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	*(*int32)(unsafe.Add(a, uint32(l)+352)) = f
	goto c
av:
	m.StepsLeft = b - 1
	Fn21357(m, l, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aw:
	cS = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = 46129364
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cW - cT
	cX = 46129400
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cY - 1
	goto ax
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(c4+bn*20-18))) = uint16(C)
	goto S
T:
	if s == 0 {
		g = t
		i = u
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ay) {
		g = t
		i = u
		goto b
	}
	c5 = ay + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(N+ay<<2))) = s
	g = t
	i = u
	goto b
U:
	m.StepsLeft = b - 1
	Fn22073(m, X, c, bo)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto m
q:
	bq = 0
	m.StepsLeft = b - 1
	dg = Fn21529(m, p, 16, aC, bq, bq)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	L = aA
	q = aB
	v = dg
	w = p
	goto e
r:
	dk = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aD = 0
	aE = dk + 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn21927(m, L, dl, aD+dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if do != 0 {
		goto d
	}
	br = aD + 1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if br < dp {
		aD = br
		aE = aE + 20
		goto ay
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(w)+108)) = v
	m.StepsLeft = b
	return
u:
	bu = 46129776
	goto v
}
func Fn22130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bp, d, c, ag, t, C, bq, br, bs, bt, h, D, ah, u, E int32
	var i, n, bu, j, o, bv, F, ai, p, aj, bw, bx, ak, G, al, q int32
	var am, an, H, ao, r, I, by, J, ap, aq, ar, bz, bA, bB, k, l int32
	var v, K, as, bC, bD, w, L, at, bE, bF, bG, N, bH, bI, bJ, bK int32
	var x, au, bL, av, aw, e, ax, ay, O, az, aA, aB, P, aC, bM, bN int32
	var aD, aE, aF, aG, aH, aI, y, bO, bP, Q, R, S, aJ, bQ, bR, aK int32
	var aL, aM, aN, aO, aP, bS, bT, bU, bV, T, U, bW, V, aQ, aR, aS int32
	var aT, aU, bX, aV, aW, bY, z, bZ, b0, aX, b1, b2, aY, b3, b4, b5 int32
	var b6, b7, b8, b9, aZ, a0, a1, a2, a3, W, ca, a4, a5, X, Y, Z int32
	var aa, cb, cc, cd, ce, cf, cg, ch, ci, cj, a6, ck, a7, cl, a8, a9 int32
	var s, cm, ba, bb, ab, bc, ac, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, bd, A, be, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, bf, cH int32
	var ad, bg, g, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, bh, bi, bj, cZ, ae, f, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, bk, af int32
	var bl, bm, bn, bo int64
	_, _, _, _, _, _, _, _ = cr, ct, cB, cD, cT, cV, db, dd
	B = 0
	bl = 0
	bp = m.G0
	d = bp - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bl
	if l1 == B {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = t * 12
	bm = base.I64_extend_i32_u(C)
	if c != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bs = Fn21363(m, bm)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	h = bs
C:
	D = 0
	if base.B2i32(h == D)|base.B2i32(C == D) == D {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	ah = 32767
	if ah <= t {
		goto F
	}
	u = t
G:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(u)
	E = l0 + 40
	if t <= 0 {
		bi = h
		bj = E
		goto k
	}
	i = h
	n = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if bu != 0 {
		ab = n
		goto l
	}
	j = l1 + 8 + n<<4
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if o != 0 {
		goto I
	}
J:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ai&532480 == 0 {
		q = F
		goto m
	}
	p = F
	aj = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj&524288 != 0 {
		goto L
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bx != 114 {
		q = p
		goto m
	}
	ak = p + 12
M:
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al&532480 != 0 {
		p = G
		aj = al
		goto K
	}
	q = G
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 142 {
		goto N
	}
	r = q
	I = am
O:
	if I != 60 {
		goto P
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = bB
c:
	if k == 0 {
		goto f
	}
	l = k
n:
	v = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))))
	if K == as {
		goto R
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[40]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[40]))))
	if bC == bD {
		goto o
	}
	w = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[41]))))
	if L == at {
		goto T
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[40]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[40]))))
	if bE != bF {
		goto U
	}
V:
	w = w + 1
	goto S
g:
	m.G0 = af + 48
	m.StepsLeft = b
	return
h:
	if f == 0 {
		goto d
	}
	if c == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(c0) <= uint32(f) {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(c1) <= uint32(f) {
		goto W
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(f) < uint32(c3) {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = f
d:
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bk
	af = ae
	goto g
k:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cZ == 0 {
		af = d
		goto g
	}
	ae = d
	f = bi
	goto h
A:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ag)
	bi = B
	bj = l0 + 40
	goto k
B:
	m.StepsLeft = b - 1
	bq = Fn21377(m, c, bm)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br == 0 {
		h = bq
		goto C
	}
a:
	m.StepsLeft = b
	return
D:
	base.MemoryFill(m, h, int32(0), C)
	goto E
F:
	u = ah
	goto G
l:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac != 0 {
		goto X
	}
Y:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bd
	if bc != 0 {
		goto Z
	}
aa:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bf
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if cH == bf {
		af = d
		goto g
	}
	if ab == 0 {
		ae = d
		f = h
		goto h
	}
	ad = h
	bg = ab
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(cI) <= uint32(g) {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cJ) <= uint32(g) {
		goto ac
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(g) < uint32(cL) {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g
e:
	bh = bg - 1
	if bh != 0 {
		ad = ad + 12
		bg = bh
		goto ab
	}
	ae = d
	f = h
	goto h
ad:
	ab = u
	goto l
i:
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(Y)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if cb&2 != 0 {
		goto ae
	}
af:
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ce = Fn21562(m, d+24, Z, j)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != j {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cg != 0 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if ch != 0 {
		goto b
	}
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < cj {
		goto ag
	}
ah:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(a6)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ck + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if a7 == a6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21414(m, a7, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+164))
	if a9 == 0 {
		goto b
	}
	s = a9
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	cm = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = cm + 1
	ba = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if ba != 0 {
		s = ba
		goto ai
	}
b:
	bb = n + 1
	if bb != u {
		i = i + 12
		n = bb
		goto H
	}
	goto ad
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	Y = X
	Z = X
	aa = 1
	goto i
t:
	e = aw
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax == 0 {
		goto ak
	}
	ay = ax
	O = e + 1
	az = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aB != 0 {
		ay = aB
		O = O + 1
		az = aA
		goto al
	}
	P = aA
am:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aC != 0 {
		goto an
	}
	aE = d + 24 | 4
	aF = d + 32
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aG != 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, _consts[42]))
	if aO == 0 {
		goto u
	}
	aP = aO
aq:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+9)))
	if bS&128 != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bV = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	T = bV & 1073741823
	if T != 0 {
		goto at
	}
	aU = 0
au:
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aV = bX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	m.StepsLeft = b - 1
	aW = Fn21513(m, c, 8418776, d)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+304))
	if bZ != 0 {
		goto av
	}
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(z)+380))
	if aX == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b1 == 9 {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aY = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aY
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+388))
	if uint32(aY) < uint32(b3) {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+384))
	m.StepsLeft = b - 1
	b5 = m.T0[aX].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b7 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 4 <= uint32(b8) {
		goto ax
	}
ay:
	if aW == 0 {
		goto j
	}
	e = aW
	goto aj
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n + 1
	m.StepsLeft = b - 1
	au = Fn21513(m, c, 8786803, d+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = av
	if au == av {
		goto j
	}
	aw = au
	goto t
I:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if bv&3 == 0 {
		l = o
		goto n
	}
	goto J
L:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ak = bw + 8
	goto M
N:
	an = q
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao == 142 {
		an = H
		goto az
	}
	r = H
	I = ao
	goto O
P:
	if I != 168 {
		k = o
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	if by&3 != 0 {
		k = o
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if J == 0 {
		k = o
		goto c
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if 0 <= ap {
		ar = ap
		goto x
	}
	aq = int32(*(*int16)(unsafe.Add(a, uint32(J)+32)))
	if 0 <= aq {
		ar = aq
		goto x
	}
	l = 8743050
	goto n
x:
	bz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+ar*12)))
	k = bA
	goto c
o:
	v = v + 1
	goto Q
R:
	if K == 0 {
		goto f
	}
	goto o
U:
	m.StepsLeft = b - 1
	bG = Fn23713(m, l)
	a = m.M
	b = m.StepsLeft
	N = bG + 1
	bn = base.I64_extend_i32_u(N)
	if c != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	bJ = Fn21363(m, bn)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = bJ
aB:
	if x == 0 {
		goto aC
	}
	if N != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	aw = x
	goto t
T:
	if L != 0 {
		goto V
	}
	goto f
aA:
	m.StepsLeft = b - 1
	bH = Fn21377(m, c, bn)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	x = bH
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto j
aD:
	base.MemoryCopy(m, x, l, N)
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aZ == 0 {
		goto aG
	}
	a1 = 0
	a2 = aZ
	a3 = a1
	W = e + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a2&255)+uint32(_consts[40]))))
	a4 = ca + a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a5 != 0 {
		a2 = a5
		a3 = a4
		W = W + 1
		goto aH
	}
	Y = a4
	Z = e
	aa = a1
	goto i
ak:
	P = 0
	goto am
an:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = base.I32_rem_u_s(P, bM)
	aD = aC + bN<<3
	aE = aD
	aF = aD + 4
	goto ao
u:
	goto aF
ap:
	aH = aF
	aI = aG
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if P != bO {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Q = bP
	R = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aJ {
		goto aK
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[40]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40]))))
	if bQ != bR {
		goto y
	}
aL:
	aK = 1
	Q = Q + aK
	R = R + aK
	goto aJ
z:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN != 0 {
		aP = aN
		goto aq
	}
	goto u
aM:
	aM = 46129756
	goto z
y:
	aL = aI - 1
	if aL != 0 {
		aH = y
		aI = aL
		goto aI
	}
	goto aM
aK:
	if S != 0 {
		goto aL
	}
	aM = y
	goto z
ar:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	bU = bT | 1024
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(bU)
	goto as
at:
	U = T
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= 1 {
		goto aO
	}
	V = U - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V+e))))
	if 245 < uint32((aQ-58)&255) {
		U = V
		goto aN
	}
	aR = V
	aS = aQ
aP:
	if aS&255 == 58 {
		goto aQ
	}
	aT = T
aR:
	aU = aT
	goto au
aO:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aR = 0
	aS = bW
	goto aP
aQ:
	aT = aR
	goto aR
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b0 + 1
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn21384(m, 4, d+44)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ay
aG:
	a0 = 0
	Y = a0
	Z = e
	aa = a0
	goto i
ae:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cd = cc | 1024
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(cd)
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto ah
X:
	cn = *(*int32)(unsafe.Add(a, _consts[34]))
	if cn != 0 {
		goto aS
	}
aT:
	cv = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto Y
aS:
	co = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 46129364
	cs = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cs - cp
	ct = 46129400
	cu = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cu - 1
	goto aT
Z:
	A = bc
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, _consts[34]))
	if cx != 0 {
		goto aV
	}
aW:
	cF = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if be != 0 {
		A = be
		goto aU
	}
	goto aa
aV:
	cy = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 46129364
	cC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cC - cz
	cD = 46129400
	cE = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cE - 1
	goto aW
r:
	cP = *(*int32)(unsafe.Add(a, _consts[34]))
	if cP != 0 {
		goto aX
	}
aY:
	cX = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
s:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if cN == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, g)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto e
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = g
	goto e
aX:
	cQ = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = 46129364
	cU = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cU - cR
	cV = 46129400
	cW = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cW - 1
	goto aY
p:
	c7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if c7 != 0 {
		goto aZ
	}
a0:
	df = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[df].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto d
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if c5 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, f)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = f
	goto d
aZ:
	c8 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = 46129364
	dc = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = dc - c9
	dd = 46129400
	de = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = de - 1
	goto a0
}
func Fn22164(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ci, d, C, cj, e, ck, aP, t, V, D, u, j, W, E, aQ int32
	var aR, cl, p, aS, k, X, Y, cm, cn, co, aT, aU, aV, cp, cq, l int32
	var aW, Z, aX, F, aY, aa, G, f, aZ, q, a0, cr, cs, ct, cu, cv int32
	var a1, cw, cx, ab, cy, cz, cA, ac, cB, a2, a3, ad, a4, a5, a6, cC int32
	var a7, ae, a8, a9, af, ag, ah, ba, cD, cE, bb, bc, n, H, bd, cF int32
	var ai, aj, v, ak, be, cG, cH, cI, cJ, c, cK, al, am, cL, bf, I int32
	var cM, J, bg, bh, K, bi, bj, bk, bl, bm, bn, bo, an, bp, bq, br int32
	var bs, L, bt, ao, ap, N, O, aq, bu, cN, r, o, ar, g, bv, cO int32
	var bw, i, bx, w, cP, by, cQ, cR, cS, cT, cU, P, bz, cV, as, cW int32
	var bA, cX, cY, bB, at, bC, cZ, c0, h, au, av, aw, ax, bD, ay, bE int32
	var bF, x, Q, bG, B, az, bH, c1, c2, c3, c4, bI, c5, c6, bJ, c7 int32
	var R, bK, bL, c8, c9, bM, da, aA, db, dc, dd, de, bN, bO, df, dg int32
	var dh, bP, di, dj, aB, bQ, bR, bS, dk, aC, y, S, bT, dl, aD, aE int32
	var bU, bV, bW, aF, aG, bX, bY, bZ, dm, b0, b1, b2, dn, b3, do, b4 int32
	var T, aH, aI, b5, b6, dp, dq, dr, b7, aJ, b8, ds, dt, z, du, dv int32
	var aK int32
	var dw, b9, aL, ca, aM, cb, cc, aN, dx, cd, dy, ce, cf, cg, U, dz int64
	var aO, ch, s, dA int64
	_, _ = cs, c2
	A = 0
	ci = m.G0
	d = ci - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aP = cj + ck*48
	t = aP + 8
	V = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto q
	}
	F = A
r:
	aY = 0
	if D == aY {
		aj = A
		v = aY
		goto g
	}
	aa = 0
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G <= aa {
		n = aa
		goto c
	}
	f = aa
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = D + 8 + f<<4
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14133
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cr)
	if q == a0 {
		goto e
	}
	m.StepsLeft = b - 1
	cs = Fn21515(m, d+4, q)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if cu != 0 {
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if cv&2 != 0 {
		n = f
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 != 114 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cy != 168 {
		n = f
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cz != cA {
		n = f
		goto c
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+32)))
	*(*uint16)(unsafe.Add(a, uint32(q)+32)) = uint16(ac)
	if ac < 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a2 = cB + ac&65535*12
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+10)))
	if a3&512 != 0 {
		goto u
	}
	ae = 0
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a8 == 0 {
		n = f
		goto c
	}
	if ae != 0 {
		goto w
	}
	a9 = 44643680
x:
	af = a8
	ag = a9
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == ba {
		goto z
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[40]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[40]))))
	if cD != cE {
		n = f
		goto c
	}
A:
	bb = 1
	af = af + bb
	ag = ag + bb
	goto y
q:
	W = A
	E = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 0 < aQ {
		goto C
	}
	Z = W
D:
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aX != 0 {
		W = Z
		E = aX
		goto B
	}
	F = Z
	goto r
C:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+24))
	p = cl
	aS = aQ
	k = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = p + 10
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cm = Y & 65471
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if cn != aR {
		l = k
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(p+32)))
	if dw&l2 != 0 {
		l = k
		goto d
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(p+12))))
	if base.B2i32(co&63487 == 0)|Y&128 != 0 {
		l = k
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if aT&88 == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV&3 == 0 {
		l = k
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	if cp != aR {
		l = k
		goto d
	}
	if aT&24 == 0 {
		goto h
	}
	if aV&2 != 0 {
		l = k
		goto d
	}
h:
	cq = Y | 64
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cq)
	l = k + 1
d:
	aW = aS - 1
	if aW != 0 {
		p = p + 48
		aS = aW
		k = l
		goto E
	}
	Z = l
	goto D
g:
	ak = F*24 + v<<3 + 92
	b9 = base.I64_extend_i32_u(ak)
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cI = Fn21363(m, b9)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	c = cI
G:
	if c == 0 {
		goto H
	}
	if ak != 0 {
		goto I
	}
J:
	aL = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	al = c + F<<2 + 92
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	am = al + F*12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am + v<<3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	if cL&128 == 0 {
		goto i
	}
	bf = V + 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bf)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(I)+55)))
	if cM&3 != 2 {
		bf = I + 20
		goto K
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if J == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh = 0
	if J != 1 {
		goto L
	}
	cb = aL
	bp = bh
M:
	bq = 63
	br = int32(*(*int16)(unsafe.Add(a, uint32(bg+bp<<1))))
	if bq <= br {
		goto N
	}
	bs = br
O:
	cc = int64(1)<<(uint(base.I64_extend_i32_u(bs))%64) | cb
P:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
i:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	if j == L {
		goto Q
	}
	ao = 0
	ap = ao
	N = ao
	O = j
	aq = ao
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if 0 < bu {
		goto S
	}
	ax = ap
	bD = N
	ay = aq
T:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bE != 0 {
		ap = ax
		N = bD
		O = bE
		aq = ay
		goto R
	}
	bF = ax
	x = ay
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if 0 < v {
		goto V
	}
	bL = L
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	c9 = c8 & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(c9)
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1024
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bM)
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	db = Fn22195(m, da, e, aA)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto X
	}
	bN = x & 65535
	bO = d + 4
	m.StepsLeft = b - 1
	df = Fn22210(m, l0, l1, -1, 0, c, bN, bO, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if dh != 0 {
		goto Y
	}
	aB = df
Z:
	if aB != 0 {
		z = aB
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = l1 ^ -1
	dx = *(*int64)(unsafe.Add(a, uint32(e)))
	cd = aN & dx
	if cd == 0 {
		goto aa
	}
ab:
	if bQ != 0 {
		goto ac
	}
	aC = 0
	cf = 0
ad:
	cg = 0
	y = aC
	S = aC
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA <= 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = -1
	aD = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(dl+aD*12)+8))
	if bT <= aE {
		goto ag
	}
	bY = j
	bZ = aE
ah:
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	dz = *(*int64)(unsafe.Add(a, uint32(dm+bZ*48)+32))
	aO = dz & aN
	if uint64(aO) < uint64(U) {
		goto ai
	}
	ch = U
aj:
	if uint64(cg) < uint64(aO) {
		goto ak
	}
	s = U
al:
	b0 = aD + 1
	if b0 != aA {
		U = s
		aD = b0
		goto af
	}
	if s == -1 {
		goto j
	}
	if base.B2i32(s == cd)|base.B2i32(s == cf) != 0 {
		T = 0
		aH = y
		aI = S
		goto k
	}
	b1 = 0
	m.StepsLeft = b - 1
	b2 = Fn22210(m, l0, l1, l1|s, b1, c, x&65535, d+4, b1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(e)))
	if dA != l1 {
		T = b2
		aH = y
		aI = S
		goto k
	}
	b3 = 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if do != 0 {
		goto am
	}
	b4 = b3
an:
	T = b2
	aH = b4
	aI = b3
k:
	if T == 0 {
		cg = s
		y = aH
		S = aI
		goto ae
	}
	z = T
f:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn22209(m, du, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aK = z
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return aK
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(C)+40)))
	bd = int32(uint32(H)>>9) & 1
	if H&128 == 0 {
		goto n
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(t)+13)))
	if cF < 0 {
		goto n
	}
	ai = bd | 2
o:
	aj = ai
	v = G
	goto g
c:
	if G != n {
		aj = A
		v = 0
		goto g
	}
	goto m
e:
	bc = f + 1
	if bc != G {
		f = bc
		goto s
	}
	goto m
a:
	m.StepsLeft = b
	return 0
t:
	if a1 != 168 {
		n = f
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cw == cx {
		goto e
	}
	n = f
	goto c
u:
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	a4 = Fn23713(m, ad)
	a = m.M
	b = m.StepsLeft
	a5 = a4 + ad
	if a3&4 != 0 {
		goto ao
	}
	a7 = a5
ap:
	ae = a7 + 1
	goto v
ao:
	a6 = 1
	m.StepsLeft = b - 1
	cC = Fn23713(m, a5+a6)
	a = m.M
	b = m.StepsLeft
	a7 = cC + ad + a4 + a6
	goto ap
w:
	a9 = ae
	goto x
z:
	if ah != 0 {
		goto A
	}
	goto e
n:
	if H&64 != 0 {
		ai = base.B2i32(bd == 0)
		goto o
	}
	ai = H << 23 >> 31 & 3
	goto o
F:
	m.StepsLeft = b - 1
	cG = Fn21377(m, be, b9)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	c = cG
	goto G
H:
	m.StepsLeft = b - 1
	Fn21414(m, u, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aK = 7
	goto l
I:
	base.MemoryFill(m, c, int32(0), ak)
	goto J
L:
	ca = aL
	K = bg
	bi = bh
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 63
	bk = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if bj <= bk {
		goto ar
	}
	bl = bk
as:
	bm = 63
	bn = int32(*(*int16)(unsafe.Add(a, uint32(K+2))))
	if bm <= bn {
		goto at
	}
	bo = bn
au:
	aM = int64(1)<<(uint(base.I64_extend_i32_u(bl))%64) | ca | int64(1)<<(uint(base.I64_extend_i32_u(bo))%64)
	an = bi + 2
	if J&65534 != an {
		ca = aM
		K = K + 4
		bi = an
		goto aq
	}
	if J&1 == 0 {
		cc = aM
		goto P
	}
	cb = aM
	bp = an
	goto M
ar:
	bl = bj
	goto as
at:
	bo = bm
	goto au
N:
	bs = bq
	goto O
Q:
	bt = 0
	bF = bt
	x = bt
	goto U
S:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+24))
	r = cN
	o = ap
	ar = N
	g = aq
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(r+10))))
	if bv&64 != 0 {
		goto aw
	}
	au = o
	av = g
ax:
	aw = ar + 1
	if aw < bu+N {
		r = r + 48
		o = au
		ar = aw
		g = av
		goto av
	}
	ax = au
	bD = aw
	ay = av
	goto T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bw = 12
	i = al + o*bw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(r+bw))))
	w = bx & 16383
	if w == 1 {
		goto ay
	}
	if w == 64 {
		goto az
	}
	if w&384 != 0 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bx)
	if w&60 == 0 {
		h = g
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bz == 176 {
		goto aB
	}
	as = bz
aC:
	if as != 177 {
		goto aD
	}
	bA = P
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY < 2 {
		h = g
		goto b
	}
	if o < 16 {
		goto aF
	}
	bB = 0
aG:
	at = bB | g
	bC = w - 4
	if bC != 0 {
		goto aH
	}
	c0 = 32
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(c0)
	h = at
b:
	au = o + 1
	av = h
	goto ax
ay:
	if 0 <= base.I32_extend16_s(bv) {
		goto aI
	}
aJ:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cQ)
	h = g
	goto b
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if o < 32 {
		goto aK
	}
	by = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cP | by
	goto aJ
aK:
	by = int32(1) << (uint(o) % 32)
	goto aL
az:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r+15))))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cR)
	h = g
	goto b
aA:
	if w != 256 {
		cT = 72
		*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cT)
		h = g
		goto b
	}
	cS = 71
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cS)
	h = g
	goto b
aB:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	as = cV
	goto aC
aD:
	if as != 139 {
		h = g
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bA = cW
	goto aE
aF:
	bB = int32(1) << (uint(o) % 32)
	goto aG
aH:
	if bC != 12 {
		h = at
		goto b
	}
	cZ = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cZ)
	h = at
	goto b
V:
	Q = D + 16
	bG = v
	B = L
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14133
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(c1)
	if az == bH {
		R = B
		goto p
	}
	m.StepsLeft = b - 1
	c2 = Fn21515(m, d+4, az)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if c4 != 0 {
		R = B
		goto p
	}
	bI = am + B<<3
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(az)+32)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bJ = 1
	c7 = c6 & bJ
	*(*uint8)(unsafe.Add(a, uint32(bI)+4)) = uint8(c7)
	R = B + bJ
p:
	bK = bG - 1
	if bK != 0 {
		Q = Q + 16
		bG = bK
		B = R
		goto aM
	}
	bL = R
	goto W
X:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn22209(m, dd, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aK = 7
	goto l
Y:
	bP = 0
	m.StepsLeft = b - 1
	di = Fn22210(m, l0, l1, -1, bP, c, bN, bO, bP)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aB = di
	goto Z
aa:
	bR = 0
	if bQ == bR {
		z = bR
		goto f
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	bS = Fn22210(m, l0, l1, -1, 1, c, x&65535, d+4, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if bS != 0 {
		z = bS
		goto f
	}
	dy = *(*int64)(unsafe.Add(a, uint32(e)))
	ce = dy & aN
	aC = base.B2i32(ce == 0)
	cf = ce
	goto ad
aN:
	b5 = 0
	if S == b5 {
		goto aO
	}
	aJ = b5
	b8 = y
aP:
	if aJ|b8 != 0 {
		z = aJ
		goto f
	}
	m.StepsLeft = b - 1
	ds = Fn22210(m, l0, l1, l1, 1, c, x&65535, d+4, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	z = ds
	goto f
j:
	goto aN
ag:
	bU = j
	bV = bT
	bW = aE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bW - bV
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bX <= aF {
		bU = aG
		bV = bX
		bW = aF
		goto aQ
	}
	bY = aG
	bZ = aF
	goto ah
ai:
	ch = aO
	goto aj
ak:
	s = ch
	goto al
am:
	b4 = y
	goto an
aO:
	b6 = 0
	m.StepsLeft = b - 1
	dp = Fn22210(m, l0, l1, l1, b6, c, x&65535, d+4, b6)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dr != 0 {
		goto aR
	}
	b7 = 1
aS:
	aJ = dp
	b8 = b7
	goto aP
aR:
	b7 = y
	goto aS
}
func Fn22176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, d, aj, g, e, D, b, a2, t, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, ak, al, bg, v, u, bh, bi, o, p, bj int32
	var bk, bl, R, bm, am, an, ao, ap, aq, bn, ar, as, at, au, av, bo int32
	var q, h, aw, bp, bq, br, bs, w, ax, ay, S, bt, bu, bv, bw, x int32
	var az, T, bx, by, bz, bA, y, bB, aA, bC, bD, bE, bF, z, aB, aC int32
	var U, bG, bH, bI, bJ, A, V, bK, W, bL, bM, bN, bO, X, E, Y int32
	var Z, bP, bQ, bR, bS, F, bT, bU, aa, G, bV, aD, ab, bW, bX, bY int32
	var bZ, H, b0, b1, f, r, I, b2, b3, aE, b4, b5, b6, J, K, b7 int32
	var b8, j, aF, b9, ca, cb, cc, B, aG, L, cd, ac, ce, cf, aH, aI int32
	var cg, ch, ci, cj, C, aJ, ad, ae, ck, aK, cl, cm, cn, N, aL, co int32
	var O, cp, af, s, aM, aN, k, aO, aP, cq, aQ, aR, aS, cr, aT, aU int32
	var aV, i, l, cs, ct, cu, ag, cv, cw, n, ah, cx, aW, cy, cz, cA int32
	var P, aX, aY, aZ, Q, cB, cC, cD, cE, cF, a0 int32
	var a1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = be, bq, bu, by, bD, bH, bQ, bX, b4, ca, ch, cl, cy
	ai = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	g = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 2 {
		goto n
	}
o:
	if l2 <= 0 {
		u = ai
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 90 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd <= t {
		goto q
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + ak
	al = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = t*20 + bg
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(v))) = 60
	u = al
h:
	if l1 != 1 {
		o = u
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bh != 0 {
		o = u
		goto f
	}
	m.StepsLeft = c - 1
	Fn22173(m, l0, 0)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = u
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l2 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if bj != bk {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bl != 90 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if R == 0 {
		goto r
	}
	an = R - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(an)
	ao = d + 132
	ap = an & 255
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	if ap != 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ar = bn
	as = aq
t:
	at = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	q = at
	h = as
u:
	if l1 == 2 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bB == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bC <= p {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = bF + p*20
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(z))) = 136
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = bJ + U*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(A))) = 58
g:
	if h == 0 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(V) {
		goto i
	}
	bK = V + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(d+V<<2)+132)) = h
i:
	if q == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(W) {
		goto d
	}
	bL = W + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(d+W<<2)+132)) = q
d:
	switch l1 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bV != 0 {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn22222(m, l0, e, G, 0, b0)
	a = m.M
	c = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f = G
	r = aa
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != b2 {
		j = I
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = b6 + I*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J))) = 131
D:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K <= 0 {
		j = K
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b7+K*20-18))) = uint16(b8)
	j = K
j:
	if l3 != 0 {
		goto E
	}
	aH = j + 1
	aI = aH + base.B2i32(D != 77)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg <= j {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = cj + j*20
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C))) = 39
G:
	ad = 0
	if D == 77 {
		n = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck <= ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = cn + ae*20
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(N))) = 9
	s = ad
k:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM == 0 {
		goto I
	}
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	switch k {
	case 0:
		i = k
		l = k
		goto e
	case 1:
		goto J
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k <= aT {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV + k
	i = aV + 1
	l = k
e:
	m.StepsLeft = c - 1
	Fn22221(m, l0, f, i)
	a = m.M
	c = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	Fn22175(m, d, ct, i, r, p)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if l == 1 {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l <= cw {
		n = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	n = s
c:
	if o == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx <= ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = cA + ah*20
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(P))) = 9
l:
	aY = 0
	aZ = aY - aj
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	if cB+cC < aY {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cE+aZ<<2))) = cF
	a0 = n
O:
	m.StepsLeft = c
	return a0
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a2 == 91 {
		a0 = ai
		goto O
	}
	goto o
p:
	if l1 == 2 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	Fn22177(m, l0, 55, ba, l2, bb, g)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = t
	goto h
P:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a3 == 87 {
		goto Q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	Fn22177(m, l0, 58, a7, l2, a8, g)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = t
	goto f
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	Fn22177(m, l0, 56, a4, l2, a5, g)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		o = t
		goto f
	}
a:
	m.StepsLeft = c
	return 0
q:
	m.StepsLeft = c - 1
	be = Fn21529(m, b, 60, l2, g, 1)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = 0
	goto h
s:
	au = 2
	av = R - au
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(av)
	bo = *(*int32)(unsafe.Add(a, uint32(ao+av&255<<(uint(au)%32))))
	q = bo
	h = aq
	goto u
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	am = bm + 1
	ar = am
	as = am
	goto t
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp <= p {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = bs + p*20
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(w))) = 136
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt <= S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = bw + S*20
	az = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(x))) = 136
U:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx <= T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = bA + T*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y))) = 58
	goto g
R:
	m.StepsLeft = c - 1
	bq = Fn21529(m, b, 136, aw, h, 0)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = c - 1
	bu = Fn21529(m, b, 136, ay, q, 0)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = c - 1
	by = Fn21529(m, b, 58, q, g, h)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto g
w:
	m.StepsLeft = c - 1
	bD = Fn21529(m, b, 136, aA, h, 0)
	a = m.M
	c = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = c - 1
	bH = Fn21529(m, b, 58, aC, g, h)
	a = m.M
	c = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
A:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if Y != 0 {
		goto W
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn22222(m, l0, e, E, 1, bT)
	a = m.M
	c = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = E
	r = X
	goto b
z:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	Fn22174(m, l0)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = bN
	r = bM
	goto b
W:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bP <= Z) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
		bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
		F = bS + Z*20
		*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = Y
		*(*int32)(unsafe.Add(a, uint32(F))) = 87
		f = E
		r = X
		goto b
	}
	m.StepsLeft = c - 1
	bQ = Fn21529(m, b, 87, Y, 1, 0)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = E
	r = X
	goto b
B:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bW <= ab) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
		H = bZ + ab*20
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = aD
		*(*int32)(unsafe.Add(a, uint32(H))) = 87
		f = G
		r = aa
		goto b
	}
	m.StepsLeft = c - 1
	bX = Fn21529(m, b, 87, aD, 1, 0)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = G
	r = aa
	goto b
C:
	aE = 0
	m.StepsLeft = c - 1
	b4 = Fn21529(m, b, 131, f, aE, aE)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto D
m:
	if D == 77 {
		n = af
		goto c
	}
	s = af
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = co + L*20
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(O)+1)) = a1
	cp = 9
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(O)+9)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	af = L
	goto m
E:
	aF = j + 2
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b9 <= j {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = cc + j*20
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(B))) = 39
Z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L < cd {
		goto X
	}
	ac = 0
	m.StepsLeft = c - 1
	ce = Fn21529(m, b, 9, ac, ac, ac)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	af = ce
	goto m
Y:
	m.StepsLeft = c - 1
	ca = Fn21529(m, b, 39, f, aF, 0)
	a = m.M
	c = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto Z
F:
	m.StepsLeft = c - 1
	ch = Fn21529(m, b, 39, f, aI, 0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto G
H:
	aK = 0
	m.StepsLeft = c - 1
	cl = Fn21529(m, b, 9, aK, g, aK)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	s = ad
	goto k
I:
	aN = 0
	i = aN
	l = aN
	goto e
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aO != 0 {
		aR = 1
		aS = aO - aR
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aS)
		cr = *(*int32)(unsafe.Add(a, uint32(d+aS&255<<2)+132))
		i = cr
		l = aR
		goto e
	}
	aP = 1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aQ = cq + aP
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aQ
	i = aQ
	l = aP
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aT - k
	aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aU + k
	i = aU
	l = k
	goto e
L:
	if i == 0 {
		n = s
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(ag) {
		n = s
		goto c
	}
	cv = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(d+ag<<2)+132)) = i
	n = s
	goto c
M:
	aW = 0
	m.StepsLeft = c - 1
	cy = Fn21529(m, b, 9, aW, o, aW)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto l
N:
	m.StepsLeft = c - 1
	Fn22073(m, Q, b, aZ)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = c
	return n
}
func Fn22224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aB, c, k, W, X, Y, Z, aC, aD, aa, g, aE, r, aF, i int32
	var aG, ab, u, ac, aH, E, aI, aJ, aK, aL, F, aM, aN, aO, ad, aP int32
	var ae, af, aQ, aR, G, d, h, aS, o, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, H, ag, bd int32
	var be, bf, ah, ai, v, bg, bh, bi, bj, bk, I, bl, w, bm, x, aj int32
	var j, e, J, f, bn, ak, al, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, am, an, bz, bA, ao, bB, bC, K, bD, L, bE, bF, bG, y int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, N int32
	var bW, O, bX, bY, bZ, z, b0, b1, b2, b3, ap, aq, b4, b5, ar, b6 int32
	var P, b7, Q, b8, b9, ca, A, cb, cc, R, cd, ce, cf, cg, ch, as int32
	var at, B, ci, cj, ck, cl, cm, S, cn, T, co, cp, cq, C, cr, cs int32
	var ct, au, cu, l, p, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, av, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, n, q, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, D int32
	var U, V, s, aw, ax, ay, az, aA, df int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a5, a7, bq, bE, bX, b8, cf, co, cG, cI, c8, da
	t = 0
	aB = m.G0
	c = aB - 400
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = -1
	X = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = W + 1
	Z = *(*int32)(unsafe.Add(a, uint32(X)+164))
	if Z != 0 {
		W = Y
		X = Z
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+168))
	if aC <= Y {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	g = Fn21377(m, k, 24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if g == 0 {
		goto p
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	if aa != 0 {
		goto q
	}
	r = l0
r:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+120))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = g
	m.StepsLeft = b - 1
	i = Fn21377(m, k, 28)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if i == 0 {
		goto s
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	V = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+228))
	*(*int32)(unsafe.Add(a, uint32(ac)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aH
	E = c + 32
	base.MemoryFill(m, E|4, u, int32(128))
	base.MemoryFill(m, c+236, u, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	aI = *(*int32)(unsafe.Add(a, uint32(k)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = E
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if aJ != 0 {
		goto t
	}
	F = u
u:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = s
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aO
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ad
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(aP)
	ae = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = ae
	if F == 0 {
		goto v
	}
	G = ad
	d = F
w:
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	m.StepsLeft = b - 1
	h = Fn21513(m, k, 8518989, c+16)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+83)))
	if aT != 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+108))
	H = bb + bc*20
	ag = H - 19
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bd != 0 {
		goto y
	}
	if h == 0 {
		goto b
	}
	bf = 249
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(H-4))) = h
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ah == 0 {
		x = t
		goto g
	}
	ai = 0
	m.StepsLeft = b - 1
	v = Fn21947(m, k, ah, ai, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if bh != 0 {
		w = t
		goto h
	}
	m.StepsLeft = b - 1
	bi = Fn21938(m, c+336, v)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		w = t
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	I = bk - 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	m.StepsLeft = b - 1
	Fn22009(m, c+32, v, I, 16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = I
h:
	if v == 0 {
		x = w
		goto g
	}
	m.StepsLeft = b - 1
	Fn21358(m, k, v)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = w
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aj != 0 {
		goto z
	}
A:
	if x == 0 {
		goto i
	}
	at = x ^ -1
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+68))
	if ci+cj < 0 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(B)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(cl+at<<2))) = cm
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cn <= S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = S + 1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+104))
	C = cq + S*20
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(C)+1)) = aA
	cr = 71
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(C)+9)) = aA
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
D:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cs == 0 {
		goto E
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if p == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(cv) <= uint32(l) {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(cw) <= uint32(l) {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(l) < uint32(cy) {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = l
e:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = cM
G:
	if av == 0 {
		goto H
	}
I:
	df = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_rotl(df, int64(32))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cR
	m.StepsLeft = b - 1
	Fn21355(m, d)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn21432(m, c+32)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	D = g
f:
	m.G0 = c + 400
	m.StepsLeft = b
	return D
o:
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8559201, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		D = t
		goto f
	}
a:
	m.StepsLeft = b
	return 0
p:
	D = 0
	goto f
q:
	r = aa
	goto r
s:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	D = ab
	goto f
t:
	m.StepsLeft = b - 1
	Fn21414(m, E, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	F = aL
	goto u
J:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cT == 0 {
		goto K
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+364))
	if uint32(cX) <= uint32(n) {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)+356))
	if uint32(cY) <= uint32(n) {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+360))
	if uint32(n) < uint32(c0) {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+344))
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	*(*int32)(unsafe.Add(a, uint32(q)+344)) = n
	goto d
v:
	m.StepsLeft = b - 1
	af = Fn21516(m, ae)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if af == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = aR
	d = af
	goto w
x:
	if h == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if uint32(aU) <= uint32(h) {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(aV) <= uint32(h) {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+360))
	if !(uint32(h) < uint32(aX)) {
		aY = *(*int32)(unsafe.Add(a, uint32(o)+344))
		*(*int32)(unsafe.Add(a, uint32(h))) = aY
		*(*int32)(unsafe.Add(a, uint32(o)+344)) = h
		goto b
	}
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+536))
	if aZ != 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a1 != 0 {
		goto P
	}
Q:
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
N:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+352)) = h
	goto b
O:
	m.StepsLeft = b - 1
	Fn21357(m, o, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
P:
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 46129364
	a6 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = a6 - a3
	a7 = 46129400
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = a8 - 1
	goto Q
y:
	m.StepsLeft = b - 1
	Fn21519(m, d, H-20, h, -7)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
z:
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	J = c + 376
	f = aj
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 != 11 {
		goto S
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ak = bn
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if al != 0 {
		goto U
	}
V:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bs - 128 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	R = Fn21965(m, j, cc, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = az
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(ce)
	m.StepsLeft = b - 1
	cf = Fn21876(m, c+32, R, c+372)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn21759(m, j, R, 1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if as != 0 {
		f = as
		goto R
	}
	goto A
S:
	ak = l3
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	m.StepsLeft = b - 1
	bo = Fn21513(m, j, 8523075, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn21925(m, e, 188, 2147483647, 1, 0, bo, -7)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto V
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	b2 = Fn22078(m, j, b1, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ap != 0 {
		goto Z
	}
	ar = 0
aa:
	m.StepsLeft = b - 1
	Fn21890(m, c+32, b2, ar)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if b7 <= P {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = P + 1
	ca = *(*int32)(unsafe.Add(a, uint32(e)+104))
	A = ca + P*20
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = ay
	cb = 132
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	goto c
W:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	bJ = Fn22078(m, j, bI, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bM = Fn21965(m, j, bL, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	bP = Fn22126(m, j, bO)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	bT = Fn22230(m, j, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21895(m, c+32, bJ, bM, bP, bR, bT)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bW <= N {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = N + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = bZ + N*20
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(z)+1)) = ax
	b0 = 132
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(z)+9)) = ax
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	goto c
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	bu = Fn22078(m, j, bt, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	bx = Fn21966(m, j, bw, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am != 0 {
		goto ad
	}
	ao = 0
ae:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	m.StepsLeft = b - 1
	Fn21893(m, c+32, bu, bx, ao, bB, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bD <= K {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = K + 1
	bG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	y = bG + K*20
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(y)+1)) = aw
	bH = 132
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(y)+9)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	goto c
ad:
	an = 0
	m.StepsLeft = b - 1
	bz = Fn21947(m, j, am, an, an)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = bz
	goto ae
af:
	L = 0
	m.StepsLeft = b - 1
	bE = Fn21529(m, e, 132, L, L, L)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
ac:
	O = 0
	m.StepsLeft = b - 1
	bX = Fn21529(m, e, 132, O, O, O)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
Z:
	aq = 0
	m.StepsLeft = b - 1
	b4 = Fn21947(m, j, ap, aq, aq)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ar = b4
	goto aa
ab:
	Q = 0
	m.StepsLeft = b - 1
	b8 = Fn21529(m, e, 132, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn22073(m, B, d, at)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto i
C:
	T = 0
	m.StepsLeft = b - 1
	co = Fn21529(m, d, 71, T, T, T)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto D
E:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ct
	au = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = au
	cu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cu
	av = au
	goto G
j:
	cC = *(*int32)(unsafe.Add(a, _consts[34]))
	if cC != 0 {
		goto ag
	}
ah:
	cK = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto e
k:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if cA == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn21357(m, p, l)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto e
F:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = l
	goto e
ag:
	cD = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 46129364
	cH = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cH - cE
	cI = 46129400
	cJ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cJ - 1
	goto ah
H:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	Fn21534(m, d, r+96)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	cP = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cP
	goto I
K:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
	goto d
l:
	c4 = *(*int32)(unsafe.Add(a, _consts[34]))
	if c4 != 0 {
		goto ai
	}
aj:
	dc = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[dc].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto d
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+536))
	if c2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn21357(m, q, n)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto d
L:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+352))
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	*(*int32)(unsafe.Add(a, uint32(q)+352)) = n
	goto d
ai:
	c5 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = 46129364
	c9 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = c9 - c6
	da = 46129400
	db = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = db - 1
	goto aj
}
