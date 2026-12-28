//go:build !arm64 && !amd64

package p25

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p19"
	"unsafe"
)

func Fn4724(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, f4, p, cO, f5, cP, f6, bn, f7, f8, cQ, cR, f9, cS, cT, cU int32
	var cV, ga, bo, ai, cW, bp, cX, cY, gb, aw, cZ, O, gc, gd, ge, gf int32
	var bq, aQ, ax, u, d, gg, c0, c1, aR, gh, c2, gi, h, n, c3, gj int32
	var aj, gk, br, gl, f, ay, aS, gm, c4, v, gn, c5, aT, gp, c6, c7 int32
	var c8, bs, az, gq, c9, gr, da, gs, gt, gu, gv, gw, bt, aA, gx, gy int32
	var gz, bu, aU, gA, db, E, dc, gB, bv, aV, gC, dd, ak, gD, bw, aW int32
	var gE, de, al, gF, aB, bx, aX, gG, df, P, dg, dh, by, aY, gH, bz int32
	var bA, aC, am, gI, bB, gJ, aZ, bC, bD, a0, di, an, bE, a1, gK, dj int32
	var a2, aD, a3, gL, gM, gN, gO, gP, dk, gQ, gR, gS, gT, dl, gU, gV int32
	var gW, gX, gY, gZ, dm, g0, g1, g2, dn, g3, g4, aE, do, g5, g, g6 int32
	var g7, dp, g8, bF, bG, g9, ha, hb, hc, w, hd, he, dq, hf, hg, bH int32
	var hh, hi, dr, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ds, C, y int32
	var ht, e, c, hu, hv, hw, hx, hy, dt, hz, hA, hB, du, hC, dv, ao int32
	var hD, hE, hF, hG, hH, hI, r, hJ, aF, o, a4, a5, hK, hL, hM, F int32
	var dw, hN, hO, bI, dx, dy, hP, dz, dA, hQ, dB, hR, Q, dC, R, hS int32
	var bJ, dD, dE, hT, dF, dG, hU, dH, hV, S, dI, dJ, dK, hW, hX, hY int32
	var hZ, h0, h1, h2, dL, h3, dM, h4, bK, h5, dN, dO, ap, h6, h7, h8 int32
	var h9, ia, T, dP, bL, dQ, dR, ib, dS, dT, ic, dU, id, U, dV, ie int32
	var ig, dW, ih, ii, ij, ik, il, dX, aG, dY, bM, im, in, dZ, a6, d0 int32
	var d1, d2, d3, bN, io, a7, bO, d4, d5, d6, d7, V, d8, d9, ea, eb int32
	var ec, i, a8, G, ed, ee, ip, ef, eg, eh, aH, bP, bQ, ei, bR, iq int32
	var ir, is, bS, aI, it, iu, iv, iw, ix, iy, W, ej, bT, ek, el, iz int32
	var em, en, iA, eo, iB, X, ep, iC, iD, iE, eq, aq, iF, iG, iH, iI int32
	var er, iJ, iK, es, iL, iM, bU, iN, iO, iP, et, eu, ev, iQ, iR, iS int32
	var iT, iU, iV, iW, ew, iX, iY, ex, bV, iZ, l, ey, ez, i0, i1, i2 int32
	var i3, i4, bW, i5, i6, eA, z, Y, x, a9, bX, ar, bY, i7, q, i8 int32
	var i9, eB, ja, jb, jc, jd, je, jf, jg, jh, ji, eC, jj, jk, bZ, jl int32
	var jm, jn, jo, jp, jq, eD, jr, js, jt, ju, aJ, jv, jw, jx, jy, jz int32
	var jA, jB, jC, jD, eE, jE, jF, ba, bb, b0, jG, b1, eF, jH, bc, b2 int32
	var jI, jJ, jK, jL, jM, jN, eG, jO, jP, jQ, jR, as, eH, jS, eI, jT int32
	var eJ, jU, jV, aK, H, Z, aa, jW, eK, b3, jX, jY, jZ, eL, eM, b4 int32
	var aL, ab, j0, j1, j2, j3, j4, b5, j5, j6, j7, j8, j9, eN, ka, kb int32
	var I, eO, b6, kc, kd, ke, bd, b7, eP, b8, aM, ac, kf, kg, kh, ki int32
	var kj, b9, kk, kl, km, kn, ko, eQ, kp, kq, at, eR, kr, ca, be, ks int32
	var kt, ku, bf, kv, kw, kx, ky, kz, eS, kA, kB, kC, kD, cb, kE, kF int32
	var kG, kH, kI, kJ, kK, kL, kM, eT, kN, eU, kO, kP, kQ, kR, kS, kT int32
	var aN, k, kU, kV, kW, kX, kY, eV, kZ, eW, k0, k1, bg, k2, k3, k4 int32
	var k5, k6, ad, eX, cc, eY, eZ, k7, e0, e1, k8, e2, k9, ae, e3, la int32
	var t, A, j, e4, lb, s, lc, e5, ld, cd, bh, e6, le, lf, e7, lg int32
	var lh, e8, li, lj, ce, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, cf int32
	var lu, lv, lw, e9, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, cg, lH int32
	var lI, lJ, lK, ch, lL, lM, lN, fa, lO, lP, lQ, lR, fb, lS, fc, bi int32
	var lT, fd, fe, lU, lV, lW, lX, ff, lY, lZ, bj, l2, l3, l4, l5, l6 int32
	var af, fg, ci, fh, fi, l7, fj, fk, l8, fl, l9, ag, fm, ma, mb, fn int32
	var mc, md, me, mf, mg, fo, fp, mh, mi, mj, fq, mk, ml, fr, mm, fs int32
	var mn, ft, mo, mp, mq, fu, fv, fw, fx, fy, fz, mr, ms, cj, mt, mu int32
	var mv, bk, mw, mx, my, mz, fA, mA, mB, mC, fB, fC, fD, aO, J, fE int32
	var fF, mD, fG, mE, fH, fI, fJ, mF, ck, mG, mH, mI, cl, fK, fL, cm int32
	var fM, mJ, cn, mK, mL, mM, mN, co, fN, mO, mP, cp, fO, fP, cq, fQ int32
	var mQ, mR, fR, mS, mT, mU, mV, mW, mX, mY, cr, mZ, m0, m1, cs, ct int32
	var ah, cu, cv, cw, cx, cy, m2, m3, m4, cz, m5, m6, m7, cA, m8, m9 int32
	var na, cB, nb, nc, nd, cC, cD, cE, K, cF, cG, cH, fS, fT, fU, cI int32
	var fV, fW, ne, nf, cJ, ng, nh, ni, nj, cK, fX, fY, bl, nk, nl, nm int32
	var nn, no, np, au, L, D, cL, cM, nq, nr, ns, nt, nu, aP, nv, fZ int32
	var nw, nx, av int32
	var ny, f0, cN, nz, nA, nB, bm, f1, f2, f3, N int64
	_, _, _, _, _, _, _, _, _ = gs, gM, gW, g0, hb, hq, hy, ih, mc
	B = 0
	f4 = m.G0
	p = f4 - 192
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = B
	cO = 1
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f5 != cO {
		goto al
	}
	bn = l0 + 48
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f7 == 6 {
		goto am
	}
	cQ = 1
	m.StepsLeft = b - 1
	cR = Fn9628(m, bn, cQ)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if cR != 0 {
		bo = cR
		goto G
	}
	cS = cQ
	cT = bn
	cU = 9
	cV = 4
an:
	m.StepsLeft = b - 1
	Fn9611(m, cU, cS, 0, cV, cT)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	av = p
k:
	m.G0 = av + 192
	m.StepsLeft = b
	return
G:
	ai = bo + 16
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if 158 <= uint32(cW) {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	O = Fn23175(m, 0, p+188)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(p)+188))
	*(*int32)(unsafe.Add(a, _consts[0])) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if 0 < ge {
		goto aq
	}
	bq = p + 16
	aQ = p + 12
	ax = m.G0
	u = ax + -64
	m.G0 = u
	d = p + 188
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gg {
		au = l1
		L = B
		D = p
		cL = u
		cM = O
		goto H
	}
	c0 = 0
	if O != 0 {
		goto ar
	}
	c1 = 1
as:
	if c1 != 0 {
		goto at
	}
	aR = ax + -28
	*(*int32)(unsafe.Add(a, uint32(aR))) = ai
	if ai == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	gh = Fn26283(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gh
av:
	ny = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ny
	c2 = ax + -56
	gi = m.G0
	h = gi - 272
	m.G0 = h
	n = ax + -20
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = f0
	*(*int64)(unsafe.Add(a, uint32(n)+5)) = f0
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c3
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if c3 < gj {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn21879(m, 252)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if aj == 0 {
		goto aw
	}
	base.MemoryFill(m, aj+8, int32(0), int32(244))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(aj))) = aj + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	br = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = br
	gl = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	f = br + gl
	ay = br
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
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gm != 32 {
		v = aS
		goto J
	}
	c4 = aS + 1
	if c4 != f {
		aS = c4
		goto ax
	}
	v = f
J:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = v
	if v != f {
		goto ay
	}
az:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gP {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dk-gQ < 2 {
		goto c
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if gR&1 == 0 {
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	dl = 0
	m.StepsLeft = b - 1
	Fn22407(m, gT, dk, 12, 14314, dl, dl, d)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
c:
	dn = 272
	m.G0 = h + dn
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 25347824
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = g3 - g4
	aE = ax + -48
	do = 0
	g5 = m.G0
	g = g5 - dn
	m.G0 = g
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if do < g6 {
		cC = l1
		cD = do
		cE = g
		K = n
		cF = p
		cG = u
		cH = O
		goto K
	}
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = cN
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+252)) = uint8(g7)
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = 8589934591
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = cN
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = cN
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dp = Fn22771(m, O, 0, d)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if dp != 0 {
		goto aB
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < hs {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if ds <= 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
L:
	C = g + 8
	y = g + 232
	ht = m.G0
	e = ht - 176
	m.G0 = e
	c = g + 28
	m.StepsLeft = b - 1
	hu = Fn22027(m, d)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hu
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if hw <= 0 {
		goto aC
	}
	dM = 0
aD:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	nB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bm
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nB
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK < h5 {
		goto M
	}
	dN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = f1
	dO = 9104265
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 8760908
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = f1
	if dN != 0 {
		goto aE
	}
	dX = 0
	aG = B
aF:
	dY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dY == 0 {
		goto aG
	}
	bM = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bM
	if bM <= 0 {
		bf = aG
		goto m
	}
	m.StepsLeft = b - 1
	im = Fn21879(m, bM<<2)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = im
	dZ = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f2 = base.I64_extend_i32_u(a6) * 28
	d0 = base.I32_wrap_i64(f2)
	d1 = d0 + 4
	if uint32(d1) < uint32(d0) {
		goto aH
	}
	d2 = d1
aI:
	if base.I32_wrap_i64(int64(uint64(f2)>>32)) != 0 {
		goto aJ
	}
	d3 = d2
aK:
	m.StepsLeft = b - 1
	bN = Fn21879(m, d3)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if bN == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = a6
	a7 = bN + 4
	if a6 == 0 {
		goto N
	}
	bO = 28
	d4 = a6 * bO
	d5 = d4 - bO
	d6 = base.I32_div_u_s(d5, bO)
	d7 = 3
	if d6&d7 != d7 {
		goto aM
	}
	ec = a7
aN:
	if uint32(d5) < 84 {
		goto N
	}
	i = ec
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 8760908
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	N = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = N
	G = 9104265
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
	ed = i + 112
	if ed != a7+d4 {
		i = ed
		goto aO
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	ee = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ee != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
b:
	kS = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if kS == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn22037(m, e+148)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
M:
	m.G0 = e + 176
	aN = m.G0
	k = aN + -64
	m.G0 = k
	kU = *(*int32)(unsafe.Add(a, uint32(d)))
	if kU <= 0 {
		goto aR
	}
aS:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eV
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = kZ
v:
	m.G0 = k - -64
	bk = 0
	mw = *(*int32)(unsafe.Add(a, uint32(d)))
	if mw <= bk {
		goto aT
	}
	fJ = bk
aU:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if mF == 0 {
		goto O
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ck == 0 {
		goto O
	}
	mG = *(*int32)(unsafe.Add(a, uint32(ck)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	m.StepsLeft = b - 1
	m.T0[mH].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
O:
	cl = 0
	fK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cl < fK {
		goto aV
	}
aW:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn21881(m, mO)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cp != 0 {
		goto aX
	}
aY:
	mT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn22778(m, mT)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn21881(m, mV)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn21881(m, mX)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cr != 0 {
		goto aZ
	}
a0:
	cs = l1
	ct = fJ
	ah = g
	cu = n
	cv = p
	cw = u
	cx = O
a1:
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+236))
	if cy != 0 {
		goto a2
	}
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+248))
	if cz != 0 {
		goto a4
	}
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+264))
	if cA != 0 {
		goto a6
	}
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+268))
	if cB == 0 {
		cC = cs
		cD = ct
		cE = ah
		K = cu
		cF = cv
		cG = cw
		cH = cx
		goto K
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cB)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	m.StepsLeft = b - 1
	m.T0[nc].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	cC = cs
	cD = ct
	cE = ah
	K = cu
	cF = cv
	cG = cw
	cH = cx
K:
	m.G0 = cE + 272
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(K)))
	if fT == fS {
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 0 < fU {
		goto a8
	}
	bl = fT
a9:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if nk != 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn23071(m, bl)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
P:
	no = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	Fn22778(m, no)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	au = cC
	L = cD
	D = cF
	cL = cG
	cM = cH
H:
	m.G0 = cL - -64
	m.StepsLeft = b - 1
	Fn22766(m, cM)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = *(*int32)(unsafe.Add(a, uint32(D)+188))
	*(*int32)(unsafe.Add(a, _consts[0])) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(D)+188))
	if 0 < ns {
		goto bc
	}
	if 0 <= L {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 2
	av = D
	goto k
al:
	cP = 1
	m.StepsLeft = b - 1
	Fn9610(m, cP, cP)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 == 0 {
		cS = B
		cT = B
		cU = cO
		cV = 0
		goto an
	}
a:
	m.StepsLeft = b
	return
am:
	f8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = f8
	goto G
bf:
	m.StepsLeft = b - 1
	Fn4269(m, 1, 8657262)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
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
	cX = 44
	m.StepsLeft = b - 1
	cY = Fn26275(m, bp, cX)
	a = m.M
	b = m.StepsLeft
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if gb == cX {
		goto bh
	}
	aw = 0
bi:
	if aw != 0 {
		goto bj
	}
	cZ = cW + ai
bk:
	if 157 < uint32(cZ-bp) {
		goto bf
	}
	if aw != 0 {
		bp = aw + 1
		goto bg
	}
	goto ap
bh:
	aw = cY
	goto bi
bj:
	cZ = aw
	goto bk
aq:
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8430782)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	av = p
	goto k
ar:
	c1 = base.B2i32(bq == c0) | base.B2i32(ai == c0)
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	au = l1
	L = B
	D = p
	cL = u
	cM = O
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
	Fn21949(m, n, aA, a3, d)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dm = aD + 1
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = dm
	m.StepsLeft = b - 1
	g0 = Fn21981(m, aA)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, h+212)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	ay = dm
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	gW = Fn21981(m, aA)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, h+212)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto c
bm:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gV == 44 {
		goto bl
	}
	goto d
ay:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gn == 44 {
		goto bn
	}
	if uint32(v) < uint32(f) {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
bn:
	c5 = v + 1
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = c5
	ay = c5
	goto I
bq:
	az = h + 212
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+8)) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(az))) = h + 221
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = c9
	gr = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(c9)
	da = bs - v
	m.StepsLeft = b - 1
	gs = Fn21875(m, az, v, da, d)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gu {
		goto br
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)+212))
	bt = 0
	m.StepsLeft = b - 1
	aA = Fn21985(m, h+8, gw, bt, bt, bt)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+208)))
	if gy != 0 {
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(h)+268))
	bu = gz + da
	if uint32(f) <= uint32(bu) {
		E = bu
		goto Q
	}
	aU = bu
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if gA != 32 {
		E = aU
		goto Q
	}
	db = aU + 1
	if db != f {
		aU = db
		goto bs
	}
	E = f
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = E
	dc = 1000
	if E == f {
		aD = E
		a3 = dc
		goto R
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if gB != 59 {
		aD = E
		a3 = dc
		goto R
	}
	bv = E + 1
	if uint32(f) <= uint32(bv) {
		ak = bv
		goto S
	}
	aV = bv
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if gC != 32 {
		ak = aV
		goto S
	}
	dd = aV + 1
	if dd != f {
		aV = dd
		goto bt
	}
	ak = f
S:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = ak
	if ak == f {
		goto d
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if gD != 113 {
		goto d
	}
	bw = ak + 1
	if uint32(f) <= uint32(bw) {
		al = bw
		goto T
	}
	aW = bw
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gE != 32 {
		al = aW
		goto T
	}
	de = aW + 1
	if de != f {
		aW = de
		goto bu
	}
	al = f
T:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = al
	if al == f {
		goto d
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gF != 61 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = al + 1
	aB = h + 268
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(f) <= uint32(bx) {
		P = bx
		goto U
	}
	aX = bx
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gG != 32 {
		P = aX
		goto U
	}
	df = aX + 1
	if df != f {
		aX = df
		goto bv
	}
	P = f
U:
	*(*int32)(unsafe.Add(a, uint32(aB))) = P
	dg = -1
	if P == f {
		an = dg
		goto n
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32((dh-50)&255) < 254 {
		an = dg
		goto n
	}
	by = P + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = by
	aY = dh*1000 - 48000
	if f == by {
		an = aY
		goto n
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gH != 46 {
		an = aY
		goto n
	}
	bz = P + 2
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	if bz == f {
		a0 = aY
		goto V
	}
	bA = bz
	aC = aY
	am = 100
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bB = (gI - 48) & 255
	if 9 < uint32(bB) {
		a0 = aC
		goto V
	}
	if 0 < am {
		goto bx
	}
	if am != 0 {
		aZ = aC
		bC = am
		goto W
	}
	aZ = aC + base.B2i32(4 < uint32(bB))
	bC = -1
W:
	bD = bA + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bD
	if bD != f {
		bA = bD
		aC = aZ
		am = bC
		goto bw
	}
	a0 = aZ
V:
	if 1001 <= a0 {
		goto by
	}
	di = a0
bz:
	an = di
n:
	if an < 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(f) <= uint32(bE) {
		a2 = bE
		goto X
	}
	a1 = bE
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gK != 32 {
		a2 = a1
		goto X
	}
	dj = a1 + 1
	if dj != f {
		a1 = dj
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
	Fn21949(m, n, aA, a3, d)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gM = Fn21981(m, aA)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, h+212)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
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
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c6 = gp - 32
	if int32(1)<<(uint(c6)%32)&134221825 != 0 {
		goto bC
	}
	c7 = 0
bD:
	if c7 != 0 {
		bs = aT
		goto bE
	}
	c8 = aT + 1
	if c8 != f {
		aT = c8
		goto bB
	}
	bs = f
bE:
	if v != bs {
		goto bq
	}
	goto bp
bC:
	c7 = base.B2i32(uint32(c6) <= 27)
	goto bD
br:
	m.StepsLeft = b - 1
	Fn21831(m, az)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto c
bx:
	gJ = base.I32_div_u_s(am, int32(10))
	aZ = am*bB + aC
	bC = gJ
	goto W
by:
	di = -1
	goto bz
aB:
	bF = 0
	m.StepsLeft = b - 1
	bG = Fn21985(m, g+28, dp, bF, bF, bF)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g)+228)))
	if ha != 0 {
		goto bF
	}
	w = g + 232
	hd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hd {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if he == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	dr = Fn21989(m, bG)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if dr != 0 {
		goto Y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hk {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
Y:
	hl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	Fn23375(m, hl, dr, w)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	hq = Fn21981(m, bG)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto aA
bF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	hb = Fn21981(m, bG)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cs = l1
	ct = 0
	ah = g
	cu = n
	cv = p
	cw = u
	cx = O
	goto a1
bI:
	hn = *(*int32)(unsafe.Add(a, uint32(bH)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	m.StepsLeft = b - 1
	m.T0[ho].(func(*base.Module, int32))(m, bH)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto o
bG:
	m.StepsLeft = b - 1
	dq = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if dq == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	bH = Fn23368(m, dq, 14262, 0, w)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hi {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bH
	goto bH
bJ:
	hg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hg {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
	goto o
aC:
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	if hx == 2 {
		goto Z
	}
	hy = 75675996
	dt = 0
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if hz == dt {
		goto bK
	}
bL:
	hB = *(*int32)(unsafe.Add(a, _consts[1]))
	if hB == 0 {
		goto bM
	}
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	if hC != 1 {
		dv = dt
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	dM = h3
	goto aD
Z:
	dL = *(*int32)(unsafe.Add(a, _consts[4]))
	if dL <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	goto w
bN:
	if dv == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	ao = Fn22027(m, d)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if hE <= 0 {
		goto bO
	}
bP:
	h2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[4])) = h2
	*(*int32)(unsafe.Add(a, _consts[1])) = 2
	goto w
bK:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	hA = 1
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(hA)
	goto bL
aa:
	goto bN
bM:
	du = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	dv = du
	goto aa
bO:
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+268))
	if hF == 0 {
		goto x
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+272))
	if hG == 0 {
		goto x
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+276))
	if hH == 0 {
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+288))
	if hI != 0 {
		goto bQ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
ab:
	goto bP
bQ:
	m.StepsLeft = b - 1
	r = Fn21879(m, 56)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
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
	nz = *(*int64)(unsafe.Add(a, uint32(a4)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = nz
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = hM
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	F = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dw
	nA = *(*int64)(unsafe.Add(a, uint32(a4)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = nA
	hN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = hN
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = F
	hO = 8862296
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = hO
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 8580475
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 8616701
	bI = int32(*(*int8)(unsafe.Add(a, _consts[5])))
	if uint32((bI-48)&255) <= 9 {
		goto bS
	}
	dA = bI - 65
	if 25 < uint32(dA) {
		Q = F
		goto e
	}
	hQ = int32(*(*int8)(unsafe.Add(a, _consts[6])))
	dB = hQ - 65
	if 25 < uint32(dB) {
		Q = F
		goto e
	}
	hR = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if hR != 0 {
		Q = F
		goto e
	}
	Q = dA*26 + dB + 1001
e:
	dC = Q
bT:
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = dC
	R = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = R
	hS = 8925062
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = hS
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8580475
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 8616701
	bJ = int32(*(*int8)(unsafe.Add(a, _consts[8])))
	if uint32((bJ-48)&255) <= 9 {
		goto bU
	}
	dG = bJ - 65
	if 25 < uint32(dG) {
		S = R
		goto f
	}
	hU = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	dH = hU - 65
	if 25 < uint32(dH) {
		S = R
		goto f
	}
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if hV != 0 {
		S = R
		goto f
	}
	S = dG*26 + dH + 1001
f:
	dI = S
bV:
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = dI
	dJ = aF + -56
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dJ
	dK = 0
	m.StepsLeft = b - 1
	hW = Fn21972(m, r, aF+-28, aF+-60, 1, 400, dK, dK)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = int32(uint32(hW)>>3) & 127
	hY = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if hY != 0 {
		goto bW
	}
bX:
	h0 = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if h0 != 0 {
		goto bY
	}
bZ:
	m.G0 = o - -64
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = 14325
	goto ab
bR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto ab
bS:
	dx = int32(*(*int8)(unsafe.Add(a, _consts[6])))
	if uint32((dx-58)&255) < 246 {
		Q = F
		goto e
	}
	dy = int32(*(*int8)(unsafe.Add(a, _consts[7])))
	if uint32((dy-58)&255) < 246 {
		Q = F
		goto e
	}
	hP = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if hP != 0 {
		Q = F
		goto e
	}
	dz = 10
	dC = (bI*dz+dx)*dz + dy - 5327
	goto bT
bU:
	dD = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	if uint32((dD-58)&255) < 246 {
		S = R
		goto f
	}
	dE = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	if uint32((dE-58)&255) < 246 {
		S = R
		goto f
	}
	hT = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if hT != 0 {
		S = R
		goto f
	}
	dF = 10
	dI = (bJ*dF+dD)*dF + dE - 5327
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn22037(m, dJ)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn22037(m, aF+-28)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto bZ
aE:
	m.StepsLeft = b - 1
	ap = Fn21989(m, dN)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	if ap == 0 {
		goto b0
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < h7 {
		goto ac
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+200)))
	if h8 != 0 {
		goto ac
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if ia != 0 {
		goto b1
	}
ac:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = T
	dP = 9104265
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8760908
	bL = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((bL-48)&255) <= 9 {
		goto b2
	}
	dT = bL - 65
	if 25 < uint32(dT) {
		U = T
		goto g
	}
	ic = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	dU = ic - 65
	if 25 < uint32(dU) {
		U = T
		goto g
	}
	id = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if id != 0 {
		U = T
		goto g
	}
	U = dT*26 + dU + 1001
g:
	dV = U
b3:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dV
b4:
	dW = e + 36
	m.StepsLeft = b - 1
	ih = Fn22038(m, e+148, dW)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ij != 0 {
		goto b5
	}
b6:
	il = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < il {
		goto b
	}
	dX = e + 148
	aG = ap
	goto aF
b0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
b1:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn22028(m, e+36, ie, ap, 0, d)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto b4
b2:
	dQ = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if uint32((dQ-58)&255) < 246 {
		U = T
		goto g
	}
	dR = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if uint32((dR-58)&255) < 246 {
		U = T
		goto g
	}
	ib = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if ib != 0 {
		U = T
		goto g
	}
	dS = 10
	dV = (bL*dS+dQ)*dS + dR - 5327
	goto b3
b5:
	m.StepsLeft = b - 1
	Fn22037(m, dW)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto b6
m:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	kv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kv == 1 {
		goto b7
	}
b8:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= ky {
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if kz != 0 {
		goto b9
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kR
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bf = aG
	goto m
aP:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ef = ip << 2
	if ef != 0 {
		goto ca
	}
cb:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < eg {
		goto cc
	}
	ev = eg
cd:
	m.StepsLeft = b - 1
	iQ = Fn22775(m, 14307, 14308, 14309, ev, d)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iQ
	iS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iS {
		goto b
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	iU = Fn21879(m, iT<<2)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iU
	iW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	ew = Fn21879(m, iW<<2)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ew
	iY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ew != 0 {
		goto ce
	}
	ex = 0
cf:
	if ex == 0 {
		goto cg
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iZ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + 36
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 100
	*(*int32)(unsafe.Add(a, uint32(l))) = e + 45
	if base.B2i32(bV < 101)|base.B2i32(ey < iZ) != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	ez = Fn21879(m, bV)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if ez == 0 {
		goto ad
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if i1 != 0 {
		goto ch
	}
ci:
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(i4)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
ad:
	bW = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if i5 <= bW {
		goto cj
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kc == 0 {
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn21881(m, kd)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto b
aH:
	d2 = dZ
	goto aI
aJ:
	d3 = dZ
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto aQ
aM:
	V = a7
	d8 = 0 - (d6+1)&3
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 8760908
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(V+12))) = f3
	d9 = 9104265
	*(*int32)(unsafe.Add(a, uint32(V+8))) = d9
	*(*int32)(unsafe.Add(a, uint32(V+4))) = d9
	*(*int64)(unsafe.Add(a, uint32(V+20))) = f3
	ea = V + 28
	eb = d8 + 1
	if eb != 0 {
		V = ea
		d8 = eb
		goto ck
	}
	ec = ea
	goto aN
ca:
	base.MemoryFill(m, ee, int32(0), ef)
	goto cb
cc:
	eh = 0
	aH = eh
	bP = eh
	bQ = B
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bR = 0
	if aH < bR {
		bS = bR
		goto ae
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if iq <= aH {
		bS = bR
		goto ae
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	is = *(*int32)(unsafe.Add(a, uint32(ir+aH<<2)))
	bS = is
ae:
	m.StepsLeft = b - 1
	aI = Fn21989(m, bS)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(g+52)))
	*(*int32)(unsafe.Add(a, uint32(iu+bP))) = aI
	if aI == 0 {
		goto cm
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iv {
		goto af
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+200)))
	if iw != 0 {
		goto af
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	if iy != 0 {
		goto cn
	}
af:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	ej = 9104265
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8760908
	bT = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((bT-48)&255) <= 9 {
		goto co
	}
	en = bT - 65
	if 25 < uint32(en) {
		X = W
		goto h
	}
	iA = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	eo = iA - 65
	if 25 < uint32(eo) {
		X = W
		goto h
	}
	iB = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if iB != 0 {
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
	iE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eq = e + 36
	m.StepsLeft = b - 1
	aq = Fn22038(m, iE+bQ, eq)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if iG != 0 {
		goto cr
	}
cs:
	iI = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if iI == 0 {
		goto ct
	}
cu:
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iP {
		goto b
	}
	et = aH + 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if et < eu {
		aH = et
		bP = bP + 4
		bQ = bQ + 28
		goto cl
	}
	ev = eu
	goto cd
cm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
cn:
	iC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn22028(m, e+36, iC, aI, 0, d)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto cq
co:
	ek = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if uint32((ek-58)&255) < 246 {
		X = W
		goto h
	}
	el = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if uint32((el-58)&255) < 246 {
		X = W
		goto h
	}
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if iz != 0 {
		X = W
		goto h
	}
	em = 10
	ep = (bT*em+ek)*em + el - 5327
	goto cp
cr:
	m.StepsLeft = b - 1
	Fn22037(m, eq)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto cs
ct:
	er = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	iJ = Fn26283(m, er)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iK = Fn23284(m, er, iJ)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	iL = Fn26283(m, es)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iM = Fn23284(m, es, iL)
	a = m.M
	b = m.StepsLeft
	bU = 37
	iN = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = ((iM+iK*bU)*bU+iN)*bU + iO
	goto cu
ce:
	ex = iY
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
ch:
	i2 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn21881(m, i2)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto ci
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ks == 0 {
		bf = be
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn21881(m, kt)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	bf = be
	goto m
z:
	if b7 <= 0 {
		ca = bd
		be = Z
		goto y
	}
	eP = 0
	b8 = eP
	aM = eP
	ac = bd
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+aM))))
	if kg != 3 {
		at = ac
		goto p
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < kh {
		at = ac
		goto p
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b9 = kj + b8
	m.StepsLeft = b - 1
	kk = Fn22794(m, ki, b9)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk != 0 {
		at = ac
		goto p
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn22790(m, km, b9, aM, d)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ko {
		at = ac
		goto p
	}
	eQ = ac << 2
	kp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eQ+kp))) = b9
	kq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(kq+eQ))) = aM
	at = ac + 1
p:
	eR = aM + 1
	kr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eR < kr {
		b8 = b8 + 28
		aM = eR
		ac = at
		goto cv
	}
	ca = at
	be = Z
	goto y
cj:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i6 <= 0 {
		ca = bW
		be = aG
		goto y
	}
	eA = 0
	z = dX
	Y = eA
	x = bW
	a9 = aG
	bX = eA
	ar = B
	bY = B
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = i7 + bX
	if z != 0 {
		goto ag
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if i8&1 == 0 {
		goto ag
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(i9+bY)))
	ja = *(*int32)(unsafe.Add(a, uint32(l)))
	jb = 1
	*(*uint8)(unsafe.Add(a, uint32(ja+Y))) = uint8(jb)
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jc {
		goto A
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	je = Fn22794(m, jd, q)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je != 0 {
		goto cx
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn22790(m, jg, q, 0, d)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ji {
		goto A
	}
	eC = x << 2
	jj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eC+jj))) = q
	jk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jk+eC))) = 0
	aK = q
	H = x + 1
	Z = eB
	aa = ar
q:
	jW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jW {
		goto A
	}
	eK = Y + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eK < b3 {
		z = aK
		Y = eK
		x = H
		a9 = Z
		bX = bX + 28
		ar = aa
		bY = bY + 4
		goto cw
	}
	eL = 0
	if base.B2i32(b3 <= eL)|base.B2i32(aa <= eL) != 0 {
		bd = H
		b7 = b3
		goto z
	}
	eM = 0
	b4 = eM
	aL = eM
	ab = H
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+aL))))
	if j1 != 2 {
		I = ab
		goto r
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < j2 {
		I = ab
		goto r
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = j4 + b4
	m.StepsLeft = b - 1
	j5 = Fn22794(m, j3, b5)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 != 0 {
		I = ab
		goto r
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn22790(m, j7, b5, aL, d)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < j9 {
		I = ab
		goto r
	}
	eN = ab << 2
	ka = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eN+ka))) = b5
	kb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(kb+eN))) = aL
	I = ab + 1
r:
	eO = aL + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b6 <= eO {
		bd = I
		b7 = b6
		goto z
	}
	if I < H+aa {
		b4 = b4 + 28
		aL = eO
		ab = I
		goto cy
	}
	bd = I
	b7 = b6
	goto z
cz:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if jX == 0 {
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn21881(m, jY)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto b
A:
	goto cz
ag:
	if z == 0 {
		goto ah
	}
	bZ = 0
	jl = *(*int32)(unsafe.Add(a, uint32(q)))
	jm = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	jn = Fn26276(m, jl, jm)
	a = m.M
	b = m.StepsLeft
	if jn != 0 {
		aJ = bZ
		goto s
	}
	jo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	jq = Fn26276(m, jo, jp)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		aJ = bZ
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if eD != jr {
		aJ = bZ
		goto s
	}
	if 0 < eD {
		aJ = 1
		goto s
	}
	js = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	ju = Fn26276(m, js, jt)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(ju == 0)
s:
	if aJ == 0 {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l)))
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(jv+Y))) = uint8(jw)
	jx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jx {
		ba = x
		goto B
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	jz = Fn22794(m, jy, q)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz != 0 {
		ba = x
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn22790(m, jB, q, Y, d)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jD {
		ba = x
		goto B
	}
	eE = x << 2
	jE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eE+jE))) = q
	jF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jF+eE))) = Y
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
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	if jG <= bb {
		eI = bb
		goto cA
	}
	b1 = bb
	eF = bb
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b0)+28))
	bc = jH + b1
	b2 = 0
	jI = *(*int32)(unsafe.Add(a, uint32(q)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	jK = Fn26276(m, jI, jJ)
	a = m.M
	b = m.StepsLeft
	if jK != 0 {
		as = b2
		goto t
	}
	jL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	jN = Fn26276(m, jL, jM)
	a = m.M
	b = m.StepsLeft
	if jN != 0 {
		as = b2
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if eG != jO {
		as = b2
		goto t
	}
	if 0 < eG {
		as = 1
		goto t
	}
	jP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	jR = Fn26276(m, jP, jQ)
	a = m.M
	b = m.StepsLeft
	as = base.B2i32(jR == 0)
t:
	if as != 0 {
		goto cC
	}
	eH = eF + 1
	jS = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	if eH < jS {
		b1 = b1 + 28
		eF = eH
		goto cB
	}
cC:
	eI = base.B2i32(as != 0)
cA:
	jT = *(*int32)(unsafe.Add(a, uint32(l)))
	eJ = jT + Y
	if eI == 0 {
		jV = 3
		*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jV)
		aK = z
		H = x
		Z = a9
		aa = ar
		goto q
	}
	jU = 2
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jU)
	aK = z
	H = x
	Z = a9
	aa = ar + 1
	goto q
b7:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kx
	goto b8
b9:
	eS = e + 36
	kA = *(*int32)(unsafe.Add(a, uint32(c)))
	kB = *(*int32)(unsafe.Add(a, uint32(y)+36))
	m.StepsLeft = b - 1
	Fn21946(m, eS, kA, kB, d)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eS
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = e + 4
	kE = *(*int32)(unsafe.Add(a, uint32(c)))
	kF = *(*int32)(unsafe.Add(a, uint32(y)+32))
	m.StepsLeft = b - 1
	Fn21946(m, cb, kE, kF, d)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	kJ = Fn21972(m, kD, cb, e+32, 1, 800, kH, kI)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if kL != 0 {
		goto cD
	}
cE:
	eT = 0
	kN = *(*int32)(unsafe.Add(a, uint32(d)))
	if kN <= eT {
		goto cF
	}
	eU = eT
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eU
	kO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if kO == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn22037(m, e+36)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto b
cD:
	m.StepsLeft = b - 1
	Fn22037(m, cb)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto cE
cF:
	eU = int32(uint32(kJ)>>3)&127 + 1
	goto cG
cH:
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aE
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+12))
	m.StepsLeft = b - 1
	bg = m.T0[k1].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bg
	k3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < k3 {
		goto ai
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+200)))
	if k4 != 0 {
		goto ai
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	if k6 != 0 {
		goto cI
	}
ai:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ad
	eX = 9104265
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8760908
	cc = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((cc-48)&255) <= 9 {
		goto cJ
	}
	e1 = cc - 65
	if 25 < uint32(e1) {
		ae = ad
		goto i
	}
	k8 = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	e2 = k8 - 65
	if 25 < uint32(e2) {
		ae = ad
		goto i
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if k9 != 0 {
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
	e4 = 0
	lb = m.G0
	s = lb - 32
	m.G0 = s
	lc = *(*int32)(unsafe.Add(a, uint32(d)))
	if e4 < lc {
		goto cM
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = ld << 3
	bh = e4
	e6 = -1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if le == 0 {
		goto aj
	}
	lf = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if lf == 0 {
		goto cO
	}
cP:
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(lm)
	ln = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	lo = Fn22784(m, ln, A, s+4)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if lq == 0 {
		goto aj
	}
	if j == 0 {
		goto u
	}
	lr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lr {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	ls = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ls == 1 {
		goto cQ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cf != 0 {
		goto cR
	}
cS:
	m.StepsLeft = b - 1
	e9 = Fn21879(m, 204)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if e9 != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
u:
	lB = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(lB)
	*(*int32)(unsafe.Add(a, uint32(t))) = lo
l:
	m.G0 = s + 32
	mk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if mk != 0 {
		goto cU
	}
cV:
	fr = 0
	mm = *(*int32)(unsafe.Add(a, uint32(d)))
	if mm <= fr {
		goto cW
	}
cX:
	ft = -1
	fv = fr
	fw = 0
	fx = ft
	fy = ft
	fz = g + 84
cY:
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(C))) = fv
	mr = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if ms != 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if cj == 0 {
		goto v
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cj)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	m.StepsLeft = b - 1
	m.T0[mu].(func(*base.Module, int32))(m, cj)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto v
aR:
	kV = *(*int32)(unsafe.Add(a, uint32(aE)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	m.StepsLeft = b - 1
	kX = m.T0[kW].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX != 0 {
		goto cH
	}
	goto aS
cI:
	m.StepsLeft = b - 1
	Fn22028(m, aN+-60, eW, bg, 0, d)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto cL
cJ:
	eY = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if uint32((eY-58)&255) < 246 {
		ae = ad
		goto i
	}
	eZ = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if uint32((eZ-58)&255) < 246 {
		ae = ad
		goto i
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if k7 != 0 {
		ae = ad
		goto i
	}
	e0 = 10
	e3 = (cc*e0+eY)*e0 + eZ - 5327
	goto cK
cM:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e5)
	goto l
C:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fq)
	goto l
cZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	goto C
c0:
	if bi < 0 {
		goto c1
	}
	mh = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(mh)
	mi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mj = *(*int32)(unsafe.Add(a, uint32(mi+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = mj
	goto l
aj:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	cg = Fn21972(m, lC, A, lD, lE, cd, lF, lG)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if 0 <= cg {
		goto c2
	}
	fc = cd
	bi = e6
c3:
	if j == 0 {
		goto D
	}
	lT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fd = fc - lT<<3
	if fd <= 0 {
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(fe)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	m.StepsLeft = b - 1
	lW = m.T0[lV].(func(*base.Module, int32) int32)(m, fe)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if lW == 0 {
		goto D
	}
	ff = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(ff)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	m.StepsLeft = b - 1
	bj = m.T0[lZ].(func(*base.Module, int32) int32)(m, ff)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bj
	l3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < l3 {
		goto ak
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+200)))
	if l4 != 0 {
		goto ak
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if l6 != 0 {
		goto c4
	}
ak:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = af
	fg = 9104265
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = fg
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8760908
	ci = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((ci-48)&255) <= 9 {
		goto c5
	}
	fk = ci - 65
	if 25 < uint32(fk) {
		ag = af
		goto j
	}
	l8 = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	fl = l8 - 65
	if 25 < uint32(fl) {
		ag = af
		goto j
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if l9 != 0 {
		ag = af
		goto j
	}
	ag = fk*26 + fl + 1001
j:
	fm = ag
c6:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fm
c7:
	fn = s + 4
	m.StepsLeft = b - 1
	mc = Fn22038(m, A, fn)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if me != 0 {
		goto c8
	}
c9:
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mg {
		goto da
	}
	cd = fd
	bh = bh + 1
	e6 = bi
	goto cN
cO:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	lg = Fn26283(m, e7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lh = Fn23284(m, e7, lg)
	a = m.M
	b = m.StepsLeft
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	li = Fn26283(m, e8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lj = Fn23284(m, e8, li)
	a = m.M
	b = m.StepsLeft
	ce = 37
	lk = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ll = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ((lj+lh*ce)*ce+lk)*ce + ll
	goto cP
cQ:
	lt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = lt
	goto u
cR:
	lu = *(*int32)(unsafe.Add(a, uint32(cf)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	m.StepsLeft = b - 1
	m.T0[lv].(func(*base.Module, int32))(m, cf)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto cS
cT:
	ly = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	lz = Fn21986(m, e9, ly)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = lz
	goto u
c2:
	if j != 0 {
		goto db
	}
dc:
	fc = cg & 1023
	bi = int32(uint32(cg) >> 10)
	goto c3
db:
	lI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lI {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	lJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lJ == 1 {
		goto dd
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ch != 0 {
		goto de
	}
df:
	m.StepsLeft = b - 1
	fa = Fn21879(m, 204)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if fa == 0 {
		goto cZ
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	lQ = Fn21986(m, fa, lP)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	fb = lQ
dg:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = fb
	lS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lS {
		goto C
	}
	goto dc
dd:
	lK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fb = lK
	goto dg
de:
	lL = *(*int32)(unsafe.Add(a, uint32(ch)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+4))
	m.StepsLeft = b - 1
	m.T0[lM].(func(*base.Module, int32))(m, ch)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto df
D:
	goto c0
c4:
	ma = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn22028(m, s+4, ma, bj, 0, d)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto c7
c5:
	fh = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if uint32((fh-58)&255) < 246 {
		ag = af
		goto j
	}
	fi = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if uint32((fi-58)&255) < 246 {
		ag = af
		goto j
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if l7 != 0 {
		ag = af
		goto j
	}
	fj = 10
	fm = (ci*fj+fh)*fj + fi - 5327
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn22037(m, fn)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto c9
da:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fo)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fo)
	goto l
c1:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fp)
	goto l
cU:
	m.StepsLeft = b - 1
	Fn22037(m, A)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto cV
dh:
	mo = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(k)+60))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(k)+32))
	fv = mo
	fw = fs
	fx = mp
	fy = fu
	fz = mq + fu<<2
	goto cY
cW:
	fs = 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if mn&fs != 0 {
		goto dh
	}
	goto cX
aT:
	mx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 <= mx {
		goto di
	}
	if aQ == 0 {
		J = bk
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	J = bk
E:
	fE = 156
	fF = 0
	if base.B2i32(d == fF)|base.B2i32(J < fF) != 0 {
		goto F
	}
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mD {
		goto F
	}
	if J < fE {
		goto dj
	}
	if fE == J {
		goto dk
	}
	fH = 15
dl:
	fI = fH
dm:
	*(*int32)(unsafe.Add(a, uint32(d))) = fI
F:
	fJ = J
	goto aU
di:
	if aQ == 0 {
		goto dn
	}
	mz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mA = *(*int32)(unsafe.Add(a, uint32(fA)+32))
	mB = *(*int32)(unsafe.Add(a, uint32(mz)+32))
	m.StepsLeft = b - 1
	mC = Fn26276(m, mA, mB)
	a = m.M
	b = m.StepsLeft
	if mC == 0 {
		goto do
	}
	fB = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	fC = fA
dq:
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+32))
	m.StepsLeft = b - 1
	aO = Fn26283(m, fD)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(156 < aO)|base.B2i32(aO == 0) != 0 {
		J = aO
		goto E
	}
	base.MemoryCopy(m, bq, fD, aO)
	J = aO
	goto E
dn:
	my = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fC = my
	goto dq
do:
	fB = 1
	goto dp
dj:
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+J))) = uint8(fG)
	mE = *(*int32)(unsafe.Add(a, uint32(d)))
	if mE == -124 {
		fI = fG
		goto dm
	}
	goto F
dk:
	fH = -124
	goto dl
aV:
	fL = cl
	cm = cl
	fM = fK
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(mJ+cm)))
	if cn != 0 {
		goto ds
	}
	co = fM
dt:
	fN = fL + 1
	if fN < co {
		fL = fN
		cm = cm + 4
		fM = co
		goto dr
	}
	goto aW
ds:
	mK = *(*int32)(unsafe.Add(a, uint32(cn)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	m.StepsLeft = b - 1
	m.T0[mL].(func(*base.Module, int32))(m, cn)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	co = mN
	goto dt
aX:
	fO = cp - 4
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if fP != 0 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	Fn23071(m, fO)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto aY
du:
	cq = fP * 28
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = cp + cq
	mQ = *(*int32)(unsafe.Add(a, uint32(fQ-16)))
	if mQ != 0 {
		goto dx
	}
dy:
	fR = cq - 28
	if fR != 0 {
		cq = fR
		goto dw
	}
	goto dv
dx:
	m.StepsLeft = b - 1
	Fn22037(m, fQ-28)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto dy
aZ:
	mZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	m.StepsLeft = b - 1
	m.T0[m0].(func(*base.Module, int32))(m, cr)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto a0
a2:
	m2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+4))
	m.StepsLeft = b - 1
	m.T0[m3].(func(*base.Module, int32))(m, cy)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	goto a3
a4:
	m5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	m.StepsLeft = b - 1
	m.T0[m6].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto a5
a6:
	m8 = *(*int32)(unsafe.Add(a, uint32(cA)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	m.StepsLeft = b - 1
	m.T0[m9].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto a7
a8:
	cI = 0
	fV = fS
	fW = fU
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = *(*int32)(unsafe.Add(a, uint32(K)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	cJ = *(*int32)(unsafe.Add(a, uint32(nf+cI)))
	if cJ != 0 {
		goto dA
	}
	cK = fW
dB:
	fX = fV + 1
	if fX < cK {
		cI = cI + 12
		fV = fX
		fW = cK
		goto dz
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if fY == 0 {
		goto P
	}
	bl = fY
	goto a9
dA:
	ng = *(*int32)(unsafe.Add(a, uint32(cJ)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+4))
	m.StepsLeft = b - 1
	m.T0[nh].(func(*base.Module, int32))(m, cJ)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = nj
	goto dB
ba:
	nl = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	Fn21881(m, nl)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4265(m, 0, 8726781)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 2
	av = D
	goto k
dC:
	m.StepsLeft = b - 1
	aP = Fn9571(m, L&2147483640+24)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP))) = 94489280513
	fZ = aP + 16
	if L != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(au))) = aP
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(fZ+L))) = uint8(nw)
	av = D
	goto k
bd:
	nu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if nu != 0 {
		goto dC
	}
	goto be
dD:
	base.MemoryCopy(m, fZ, D+16, L)
	goto dE
}
func Fn13350(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, jc, a5, dy, dz, dA, dB, dC, dD, l, G, dE, bF, dF, dG, dH int32
	var dI, jd, je, dJ, dK, bG, dL, jf, dM, a6, jg, jh, dN, dO, ji, bH int32
	var jj, W, jk, dP, r, c, X, ay, a7, az, s, j, aA, n, dQ, dR int32
	var dS, dT, Y, dU, dV, dW, dX, aB, Z, dY, dZ, aa, d0, d1, aC, a8 int32
	var d2, d3, d4, bI, d5, d6, ab, d7, aD, a9, d8, d9, ea, bJ, eb, ec int32
	var z, ed, t, jl, ee, jm, ef, ac, bK, eg, ad, aE, eh, ei, ej, ek int32
	var el, jn, jo, em, en, eo, ep, eq, er, es, et, eu, jp, jq, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, jr, js, eE, eF, eG, eH, ba, bb, bc int32
	var bd, eI, o, eJ, p, eK, eL, A, bL, be, bf, aF, aG, jt, eM, ju int32
	var jv, u, jw, jx, eN, bM, jy, jz, jA, bN, ae, jB, eO, bO, eP, eQ int32
	var bP, eR, eS, bQ, jC, eT, jD, jE, eU, aH, eV, aI, aJ, eW, eX, eY int32
	var eZ, H, I, jF, e0, e1, af, e2, jG, jH, bR, jI, jJ, jK, e3, e4 int32
	var e5, bS, aK, jL, bg, jM, e6, jN, jO, e7, jP, jQ, e8, jR, jS, bT int32
	var e9, fa, bh, jT, jU, fb, fc, jV, v, jW, jX, bi, bj, bk, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, bl, j7, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, kh, fd, ki, kj, kk, kl, fe, km, kn, aL, ko, ff, fg, fh int32
	var fi, kp, bU, w, kq, bV, bm, bW, kr, bX, fj, bY, ag, ks, fk, fl int32
	var kt, fm, ku, fn, fo, kv, fp, kw, fq, kx, fr, ky, kz, kA, kB, kC int32
	var bZ, fs, ft, fu, b0, fv, aM, ah, bn, b1, kD, ai, B, fw, fx, J int32
	var fy, kE, fz, fA, kF, fB, fC, kG, kH, kI, kJ, aN, fD, fE, kK, b2 int32
	var kL, aj, C, fF, fG, K, fH, kM, fI, fJ, kN, fK, fL, kO, kP, kQ int32
	var kR, aO, fM, fN, b3, kS, ak, D, fO, fP, L, fQ, kT, fR, fS, kU int32
	var fT, fU, kV, kW, kX, kY, aP, fV, fW, kZ, fX, fY, fZ, b4, f0, k0 int32
	var b5, b6, f1, f2, k1, f3, f4, f5, E, e, g, k2, b7, b8, k3, k4 int32
	var q, al, b9, am, ca, f6, bo, f7, f8, bp, f9, k5, cb, ga, gb, gc int32
	var N, aQ, k6, aR, gd, k7, ge, k8, cc, k9, O, gf, cd, gg, bq, gh int32
	var la, ce, lb, gi, gj, gk, P, aS, lc, aT, br, gl, ld, gm, le, gn int32
	var lf, gp, lg, lh, li, lj, an, lk, ll, gq, lm, cf, ln, cg, gr, lo int32
	var gs, lp, gt, lq, ch, lr, ls, lt, lu, lv, gu, gv, gw, gx, gy, gz int32
	var gA, ao, ap, bs, gB, ci, gC, cj, gD, lw, lx, ck, cl, cm, bt, gE int32
	var cn, gF, co, gG, ly, lz, cp, cq, cr, cs, ct, cu, cv, bu, d, lA int32
	var lB, aU, bv, aV, lC, lD, gH, lE, cw, cx, cy, cz, lF, lG, gI, lH int32
	var lI, lJ, lK, lL, gJ, lM, lN, lO, lP, lQ, cA, x, cB, gK, aq, lR int32
	var gL, gM, lS, lT, gN, lU, gO, gP, lV, lW, gQ, lX, cC, lY, lZ, gR int32
	var l1, l2, gS, l3, l4, gT, l5, gU, l6, l7, l8, gV, gW, gX, gY, gZ int32
	var g0, g1, l9, g2, g3, g4, g5, g6, g7, g8, ma, mb, f, h, mc, md int32
	var aW, g9, me, ha, cD, mf, aX, hb, mg, hc, cE, mh, k, mi, mj, mk int32
	var hd, ml, he, cF, mm, aY, hf, mn, hg, cG, mo, aZ, hh, mp, hi, cH int32
	var mq, a0, hj, mr, hk, cI, ms, a1, hl, mt, hm, cJ, mu, a2, hn, mv int32
	var ho, cK, mw, cL, mx, my, mz, hp, a3, hq, y, hr, cM, Q, mA, mB int32
	var hs, mC, mD, ht, mE, mF, hu, mG, mH, hv, mI, mJ, hw, mK, mL, hx int32
	var hy, ar, mM, mN, mO, mP, mQ, mR, cN, R, mS, i, hz, hA, hB, hC int32
	var hD, bw, S, hE, mT, mU, hF, mV, mW, hG, mX, mY, hH, mZ, m0, cO int32
	var hI, hJ, bx, m1, m2, hK, hL, hM, hN, hO, hP, by, T, hQ, m3, m4 int32
	var hR, m5, m6, hS, m7, m8, hT, m9, na, cP, hU, hV, bz, nb, nc, hW int32
	var hX, hY, hZ, h0, h1, bA, h2, U, nd, ne, h3, nf, ng, h4, nh, ni int32
	var h5, nj, nk, cQ, h6, h7, bB, nl, nm, h8, nn, h9, ia, ib, ic, id int32
	var ie, no, np, nq, ig, nr, ih, as, ii, ij, ns, ik, cR, at, nt, nu int32
	var il, im, in, nv, nw, nx, au, ny, V, bC, io, nz, ip, iq, ir, av int32
	var nA, cS, is, it, iu, aw, nB, nC, iv, iw, ax, nD, cT, cU, ix, iy int32
	var a4, nE, nF, nG, nH, nI, iz, nJ, nK, nL, nM, nN, iA, iB, nO, iC int32
	var iD, iE, nP, iF, iG, nQ, iH, nR, nS, nT, nU, nV, nW, nX int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, bD, c7, bE, c8 float64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, iI, dl, iJ, dm float64
	var dn, do, iK, nY, dp, iL, nZ, dq, iM, n0, dr, iN, iO, iP, n1, ds float64
	var dt, iQ, n2, iR, n3, iS, n4, iT, n5, iU, n6, iV, n7, du, dv, dw float64
	var dx, iW, n8, iX, n9, iY, oa, iZ, ob, i0, oc, i1, od, i2, oe, i3 float64
	var of, i4, og, i5, oh, i6, oi, i7, oj, i8, ok, i9, ol, ja, om, jb float64
	var on float64
	var oo int64
	_ = mc
	F = 0
	jc = m.G0
	a5 = jc - 16
	m.G0 = a5
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if dy != 0 {
		l = dy
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if dz != 0 {
		l = dz
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if dA != 0 {
		l = dA
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if dB == 0 {
		goto u
	}
	cV = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(dB)), float64(0.5)))
	if base.F64_ge(cV, float64(-2.147483648e+09)) != 0 {
		goto ak
	}
	dC = 0
al:
	if base.F64_le(cV, float64(2.147483647e+09)) != 0 {
		goto am
	}
	dD = 0
an:
	l = dD
k:
	if l <= 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if 0 < G {
		goto ao
	}
	cX = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l)), float64(0.5)))
	if base.F64_ge(cX, float64(-2.147483648e+09)) != 0 {
		goto ap
	}
	dH = 0
aq:
	if base.F64_le(cX, float64(2.147483647e+09)) != 0 {
		goto ar
	}
	dI = 0
as:
	dK = l
	bG = dI
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = dK
	dL = bG
au:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dM = dL
	a6 = jf & -8193
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a6
	if a6&262272 == 262144 {
		goto aw
	}
ax:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(uint32(dM-105001) < 4294957295) == 0 {
		goto ay
	}
	bH = dN
az:
	if bH&6291456 != 0 {
		goto aA
	}
	u = bH
aB:
	if u&256 != 0 {
		goto aC
	}
	eN = 16512
	if u&eN != eN {
		goto e
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if bM != jy {
		goto e
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if bM != jz {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(bM)
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = jA | 2048
e:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if bN == 3 {
		goto aD
	}
	if bN&4 != 0 {
		goto aE
	}
	eT = u & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eT
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jD & -8193
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if jE != 0 {
		aH = eT
		goto v
	}
	eU = u & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eU
	aH = eU
v:
	eV = 4352
	if bN&2|base.B2i32(aH&eV != eV) != 0 {
		goto w
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+592)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if base.I32_popcnt(eW) != 1 {
		H = aI
		I = aJ
		goto g
	}
	switch base.I32_ctz(eW) {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		H = aI
		I = aJ
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(I)
	if aH&33554432 != 0 {
		goto w
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+590)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+586)) = uint16(H)
w:
	v = aH
l:
	if v&896 != 640 {
		goto x
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if jW == 16 {
		goto x
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bi = 255
	bj = 32895
	bk = 16
	jY = int32(uint32(jX*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jY)
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	j0 = int32(uint32(jZ*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(j0)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	j2 = int32(uint32(j1*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(j2)
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	j4 = int32(uint32(j3*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(j4)
x:
	if base.B2i32(v&67109888 == 0)|base.B2i32(v&384 != 128) != 0 {
		goto y
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if j5 != 16 {
		goto y
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bl = 257
	j7 = j6 * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(j7)
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	j9 = j8 * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(j9)
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	kb = ka * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(kb)
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	kd = kc * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(kd)
y:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(ke)
	oo = *(*int64)(unsafe.Add(a, uint32(l0)+460))
	*(*int64)(unsafe.Add(a, uint32(l0)+470)) = oo
	if v&8192 != 0 {
		goto d
	}
	if v&6291456 != 0 {
		goto aI
	}
	fd = v
aJ:
	if fd&128 == 0 {
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(ki-105001) < 4294957295 {
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(kj-105001) < 4294957295 {
		goto d
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	if kk != 3 {
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if uint32(kl-105001) < 4294957295 {
		goto d
	}
z:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if fe&8388608 != 0 {
		goto aK
	}
	aL = fe
aL:
	if aL&128 == 0 {
		R = aL
		goto f
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ko != 3 {
		R = aL
		goto f
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ff != 0 {
		goto aM
	}
	fr = aL
aN:
	cN = fr & -129
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cN
	R = cN
f:
	if R&4104 != 8 {
		goto h
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if mS != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = R & -4105
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hz-1)&255)) != 0 {
		goto A
	}
	hA = 8 - hz
	hB = i & 3
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hD = 0
	if 4 <= uint32(i) {
		goto aP
	}
	hI = hD
aQ:
	hJ = hB
	bx = hC + hI*3
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	m2 = int32(uint32(m1) >> (uint(hA&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(m2)
	hK = hJ - 1
	if hK != 0 {
		hJ = hK
		bx = bx + 3
		goto aR
	}
A:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hL-1)&255)) != 0 {
		goto B
	}
	hM = 8 - hL
	hN = i & 3
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hP = 0
	if 4 <= uint32(i) {
		goto aS
	}
	hU = hP
aT:
	hV = hN
	bz = hU*3 + hO + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	nc = int32(uint32(nb) >> (uint(hM&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(nc)
	hW = hV - 1
	if hW != 0 {
		hV = hW
		bz = bz + 3
		goto aU
	}
B:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hX-1)&255)) != 0 {
		goto h
	}
	hY = 8 - hX
	hZ = i & 3
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h1 = 0
	if 4 <= uint32(i) {
		goto aV
	}
	h6 = h1
aW:
	h7 = hZ
	bB = h6*3 + h0 + 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	nm = int32(uint32(nl) >> (uint(hY&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(nm)
	h8 = h7 - 1
	if h8 != 0 {
		h7 = h8
		bB = bB + 3
		goto aX
	}
h:
	m.G0 = a5 + 16
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if nn != 0 {
		goto aY
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = nq
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ig
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ih = ig
	as = nr
aZ:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	if as&4 != 0 {
		goto a0
	}
	cR = ii
a1:
	at = cR & 255
	if as&4096 != 0 {
		goto a2
	}
	if as&512 == 0 {
		V = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = as & -4609
	V = at
m:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	io = bC & 32768
	if io == 0 {
		av = V
		goto n
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch nz {
	case 0:
		goto a3
	default:
		av = V
	case 2, 3:
		goto a4
	}
n:
	if bC&16384 == 0 {
		aw = av
		goto o
	}
	if io != 0 {
		goto C
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if int32(uint32(bC)>>12)&base.B2i32(nA != 0) != 0 {
		goto C
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if cS != 4 {
		goto a5
	}
C:
	if uint32(av) < 17 {
		goto a6
	}
	is = 64
a7:
	aw = is
o:
	if bC&1048576 != 0 {
		goto a8
	}
	ax = aw
a9:
	nD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+447)) = uint8(nD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+446)) = uint8(ax)
	cT = 7
	cU = 3
	ix = (ih + cT) & -8
	if uint32(cT) < uint32(ax) {
		goto ba
	}
	iy = int32(uint32(ix*ax) >> (uint(cU) % 32))
bb:
	a4 = int32(uint32(ax+cT)>>(uint(cU)%32)) + iy + 49
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if uint32(nE) < uint32(a4) {
		goto bc
	}
bd:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if iF != -1 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn13309(m, l0, 8395720)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dJ = 100000
	dK = dJ
	bG = dJ
	goto at
ak:
	dC = base.I32_trunc_sat_f64_s(cV)
	goto al
am:
	dD = dC
	goto an
D:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dM = G
	a6 = je | 8192
	goto av
bf:
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = l
	if base.B2i32(uint32(jd-105001) < 4294957295) == 0 {
		dL = G
		goto au
	}
	goto D
ao:
	dE = 0
	if base.B2i32(l == dE)|base.B2i32(G == dE) != 0 {
		goto bg
	}
	bF = 0
	cW = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(l), base.F64_convert_i32_s(G)), float64(100000)), float64(0.5)))
	if base.B2i32(base.F64_le(cW, float64(2.147483647e+09)) == bF)|base.B2i32(base.F64_ge(cW, float64(-2.147483648e+09)) == bF) != 0 {
		dG = bF
		goto bh
	}
	dF = base.I32_trunc_sat_f64_s(cW)
bi:
	*(*int32)(unsafe.Add(a, uint32(a5+12))) = dF
	dG = 1
bh:
	if dG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = l
	goto D
bg:
	dF = 0
	goto bi
ap:
	dH = base.I32_trunc_sat_f64_s(cX)
	goto aq
ar:
	dI = dH
	goto as
aw:
	jg = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(jg)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a6 & -41943425
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jh & -8193
	goto ax
ay:
	dO = dN & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dO
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = ji & -8193
	bH = dO
	goto az
aA:
	jj = m.G0
	W = jj - 48
	m.G0 = W
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+733)))
	if jk != 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if base.B2i32(dP&65536 == 0)&base.B2i32(dP&8388672 != 64) != 0 {
		goto E
	}
	r = W + 12
	c = l0 + 492
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 110000 < uint32(X) {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(ay < 0)|base.B2i32(110000-X < ay) != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 110000 < uint32(a7) {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(az < 0)|base.B2i32(110000-a7 < az) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 110000 < uint32(s) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(j < 0)|base.B2i32(110000-s < j) != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 110000 < uint32(aA) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(n < 5)|base.B2i32(110000-aA < n) != 0 {
		goto a
	}
	dQ = ay - j
	dR = a7 - s
	dS = base.B2i32(s == a7)
	if dS|base.B2i32(j == ay) == 0 {
		goto bj
	}
	Y = F
bk:
	dU = X - s
	dV = az - j
	dW = base.B2i32(s == X)
	if dW|base.B2i32(j == az) != 0 {
		Z = Y
		goto F
	}
	cZ = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), base.F64_convert_i32_s(dV)), float64(0.125)), float64(0.5)))
	dX = 0
	if base.B2i32(base.F64_le(cZ, float64(2.147483647e+09)) == dX)|base.B2i32(base.F64_ge(cZ, float64(-2.147483648e+09)) == dX) != 0 {
		goto a
	}
	aB = base.I32_trunc_sat_f64_s(cZ)
	if 0 < aB {
		goto bl
	}
	if 0 <= aB {
		Z = Y
		goto F
	}
	if aB+2147483647 < Y {
		goto a
	}
bm:
	Z = Y - aB
F:
	dY = n - j
	if dS|base.B2i32(j == n) == 0 {
		goto bn
	}
	aa = F
bo:
	d0 = aA - s
	if base.B2i32(j == az)|base.B2i32(s == aA) != 0 {
		a8 = aa
		goto G
	}
	c1 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dV), base.F64_convert_i32_s(d0)), float64(0.125)), float64(0.5)))
	d1 = 0
	if base.B2i32(base.F64_le(c1, float64(2.147483647e+09)) == d1)|base.B2i32(base.F64_ge(c1, float64(-2.147483648e+09)) == d1) != 0 {
		goto a
	}
	aC = base.I32_trunc_sat_f64_s(c1)
	if 0 < aC {
		goto bp
	}
	if 0 <= aC {
		a8 = aa
		goto G
	}
	if aC+2147483647 < aa {
		goto H
	}
bq:
	a8 = aa - aC
G:
	if a8 == 0 {
		goto a
	}
	d2 = a8
	d3 = 1
br:
	if Z != 0 {
		goto bs
	}
	bI = 0
bt:
	if d3&base.B2i32(n < bI) == 0 {
		goto a
	}
	d5 = 0
	if base.B2i32(j == ay)|base.B2i32(s == aA) == d5 {
		goto bu
	}
	ab = d5
bv:
	if dW|base.B2i32(j == n) != 0 {
		a9 = ab
		goto I
	}
	c4 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), base.F64_convert_i32_s(dY)), float64(0.125)), float64(0.5)))
	d7 = 0
	if base.B2i32(base.F64_le(c4, float64(2.147483647e+09)) == d7)|base.B2i32(base.F64_ge(c4, float64(-2.147483648e+09)) == d7) != 0 {
		goto a
	}
	aD = base.I32_trunc_sat_f64_s(c4)
	if 0 < aD {
		goto bw
	}
	if 0 <= aD {
		a9 = ab
		goto I
	}
	if aD+2147483647 < ab {
		goto J
	}
bx:
	a9 = ab - aD
I:
	if a9 != 0 {
		d8 = a9
		d9 = 1
		goto K
	}
a:
	eH = 1
by:
	if eH != 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ba < 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(W)+28))
	bd = bb + (bc + ba)
	if bd <= 0 {
		goto c
	}
	if ba != 0 {
		goto bz
	}
	o = F
bA:
	if base.B2i32(bc < 0)|base.B2i32(32768 < uint32(o)) != 0 {
		goto c
	}
	if bc != 0 {
		goto bB
	}
	p = 0
bC:
	if base.B2i32(bb < 0)|base.B2i32(32768 < uint32(p)) != 0 {
		goto c
	}
	if bb == 0 {
		goto bD
	}
	dk = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bb), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eK = 0
	if base.B2i32(base.F64_le(dk, float64(2.147483647e+09)) == eK)|base.B2i32(base.F64_ge(dk, float64(-2.147483648e+09)) == eK) != 0 {
		goto c
	}
	eL = base.I32_trunc_sat_f64_s(dk)
	if 32768 < uint32(eL) {
		goto c
	}
	A = eL
bE:
	bL = p + o + A
	if 32769 < uint32(bL) {
		goto c
	}
	if bL == 32769 {
		goto bF
	}
	if 32767 < uint32(bL) {
		bf = A
		aF = p
		aG = o
		goto p
	}
	be = 1
bG:
	if base.B2i32(uint32(p) < uint32(o))|base.B2i32(uint32(p) < uint32(A)) == 0 {
		goto bH
	}
	if base.B2i32(uint32(o) < uint32(p))|base.B2i32(uint32(o) < uint32(A)) == 0 {
		goto bI
	}
	bf = be + A
	aF = p
	aG = o
p:
	if aF+aG+bf != 32768 {
		goto bJ
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(aG)
	eM = aF
bK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+736)) = uint16(eM)
c:
	m.G0 = W + 48
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	u = jv
	goto aB
bJ:
	m.StepsLeft = b - 1
	Fn13309(m, l0, 8478264)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jt = 6968
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(jt)
	eM = 23434
	goto bK
bj:
	cY = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dR), base.F64_convert_i32_s(dQ)), float64(0.125)), float64(0.5)))
	dT = 0
	if base.B2i32(base.F64_le(cY, float64(2.147483647e+09)) == dT)|base.B2i32(base.F64_ge(cY, float64(-2.147483648e+09)) == dT) != 0 {
		goto a
	}
	Y = base.I32_trunc_sat_f64_s(cY)
	goto bk
bl:
	if Y < aB-2147483647 {
		goto a
	}
	goto bm
bn:
	c0 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dR), base.F64_convert_i32_s(dY)), float64(0.125)), float64(0.5)))
	dZ = 0
	if base.B2i32(base.F64_le(c0, float64(2.147483647e+09)) == dZ)|base.B2i32(base.F64_ge(c0, float64(-2.147483648e+09)) == dZ) != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f64_s(c0)
	goto bo
H:
	d2 = 50000
	d3 = 0
	goto br
bp:
	if aC-2147483647 <= aa {
		goto bq
	}
	goto H
bs:
	c2 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(n), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(d2)), float64(0.5)))
	d4 = 0
	if base.B2i32(base.F64_le(c2, float64(2.147483647e+09)) == d4)|base.B2i32(base.F64_ge(c2, float64(-2.147483648e+09)) == d4) != 0 {
		goto a
	}
	bI = base.I32_trunc_sat_f64_s(c2)
	goto bt
bu:
	c3 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dQ), base.F64_convert_i32_s(d0)), float64(0.125)), float64(0.5)))
	d6 = 0
	if base.B2i32(base.F64_le(c3, float64(2.147483647e+09)) == d6)|base.B2i32(base.F64_ge(c3, float64(-2.147483648e+09)) == d6) != 0 {
		goto a
	}
	ab = base.I32_trunc_sat_f64_s(c3)
	goto bv
K:
	if Z != 0 {
		goto bL
	}
	bJ = 0
bM:
	if d9&base.B2i32(n < bJ) == 0 {
		goto a
	}
	eb = 0
	c6 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_u(n)), float64(0.5)))
	if base.F64_ge(c6, float64(-2.147483648e+09)) != 0 {
		goto bN
	}
	ec = eb
bO:
	if base.F64_le(c6, float64(2.147483647e+09)) != 0 {
		goto bP
	}
	z = 0
bQ:
	bD = base.F64_convert_i32_u(bI)
	c7 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bD), float64(0.5)))
	if base.F64_ge(c7, float64(-2.147483648e+09)) != 0 {
		goto bR
	}
	ed = 0
bS:
	if base.F64_le(c7, float64(2.147483647e+09)) != 0 {
		goto bT
	}
	t = 0
bU:
	if 0 < t {
		goto bV
	}
	if 0 <= t {
		ac = z
		bK = eb
		goto L
	}
	jm = base.B2i32(t+2147483647 < z)
	if t+2147483647 < z {
		goto bW
	}
	ef = z - t
bX:
	ac = ef
	bK = jm
L:
	bE = base.F64_convert_i32_u(bJ)
	c8 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bE), float64(0.5)))
	if base.F64_ge(c8, float64(-2.147483648e+09)) != 0 {
		goto bY
	}
	eg = 0
bZ:
	if base.F64_le(c8, float64(2.147483647e+09)) != 0 {
		goto b0
	}
	ad = 0
b1:
	if 0 < ad {
		goto b2
	}
	if 0 <= ad {
		aE = ac
		goto M
	}
	if ac <= ad+2147483647 {
		goto N
	}
	goto a
J:
	d8 = 50000
	d9 = 0
	goto K
bw:
	if aD-2147483647 <= ab {
		goto bx
	}
	goto J
bL:
	c5 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(n), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(d8)), float64(0.5)))
	ea = 0
	if base.B2i32(base.F64_le(c5, float64(2.147483647e+09)) == ea)|base.B2i32(base.F64_ge(c5, float64(-2.147483648e+09)) == ea) != 0 {
		goto a
	}
	bJ = base.I32_trunc_sat_f64_s(c5)
	goto bM
bN:
	ec = base.I32_trunc_sat_f64_s(c6)
	goto bO
bP:
	z = ec
	goto bQ
bR:
	ed = base.I32_trunc_sat_f64_s(c7)
	goto bS
bT:
	t = ed
	goto bU
bV:
	jl = base.B2i32(z < t-2147483647)
	if z < t-2147483647 {
		goto b3
	}
	ee = z - t
b4:
	ac = ee
	bK = jl
	goto L
b3:
	ee = 50000
	goto b4
bW:
	ef = 50000
	goto bX
M:
	if bK|base.B2i32(aE <= 0) != 0 {
		goto a
	}
	if X != 0 {
		goto b5
	}
	ei = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ej != 0 {
		goto b7
	}
	el = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = el
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	em = jn + jo
	if em != 100000 {
		goto b9
	}
	eo = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ep != 0 {
		goto cb
	}
	er = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != 0 {
		goto cd
	}
	eu = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eu
	jp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ev = jp + jq
	if ev != 100000 {
		goto cf
	}
	ex = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ey != 0 {
		goto ch
	}
	eA = 0
ci:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eB != 0 {
		goto cj
	}
	eD = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = eD
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	js = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eE = jr + js
	if eE != 100000 {
		goto cl
	}
	eG = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = eG
	eH = 0
	goto by
N:
	aE = ac - ad
	goto M
bY:
	eg = base.I32_trunc_sat_f64_s(c8)
	goto bZ
b0:
	ad = eg
	goto b1
b2:
	if ac < ad-2147483647 {
		goto a
	}
	goto N
b5:
	c9 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(X), float64(100000)), bD), float64(0.5)))
	eh = 0
	if base.B2i32(base.F64_le(c9, float64(2.147483647e+09)) == eh)|base.B2i32(base.F64_ge(c9, float64(-2.147483648e+09)) == eh) != 0 {
		goto a
	}
	ei = base.I32_trunc_sat_f64_s(c9)
	goto b6
b7:
	da = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(ej), float64(100000)), bD), float64(0.5)))
	ek = 0
	if base.B2i32(base.F64_le(da, float64(2.147483647e+09)) == ek)|base.B2i32(base.F64_ge(da, float64(-2.147483648e+09)) == ek) != 0 {
		goto a
	}
	el = base.I32_trunc_sat_f64_s(da)
	goto b8
b9:
	db = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-em), float64(100000)), bD), float64(0.5)))
	en = 0
	if base.B2i32(base.F64_le(db, float64(2.147483647e+09)) == en)|base.B2i32(base.F64_ge(db, float64(-2.147483648e+09)) == en) != 0 {
		goto a
	}
	eo = base.I32_trunc_sat_f64_s(db)
	goto ca
cb:
	dc = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(ep), float64(100000)), bE), float64(0.5)))
	eq = 0
	if base.B2i32(base.F64_le(dc, float64(2.147483647e+09)) == eq)|base.B2i32(base.F64_ge(dc, float64(-2.147483648e+09)) == eq) != 0 {
		goto a
	}
	er = base.I32_trunc_sat_f64_s(dc)
	goto cc
cd:
	dd = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(es), float64(100000)), bE), float64(0.5)))
	et = 0
	if base.B2i32(base.F64_le(dd, float64(2.147483647e+09)) == et)|base.B2i32(base.F64_ge(dd, float64(-2.147483648e+09)) == et) != 0 {
		goto a
	}
	eu = base.I32_trunc_sat_f64_s(dd)
	goto ce
cf:
	de = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-ev), float64(100000)), bE), float64(0.5)))
	ew = 0
	if base.B2i32(base.F64_le(de, float64(2.147483647e+09)) == ew)|base.B2i32(base.F64_ge(de, float64(-2.147483648e+09)) == ew) != 0 {
		goto a
	}
	ex = base.I32_trunc_sat_f64_s(de)
	goto cg
ch:
	df = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(ey)), float64(100000)), float64(0.5)))
	ez = 0
	if base.B2i32(base.F64_le(df, float64(2.147483647e+09)) == ez)|base.B2i32(base.F64_ge(df, float64(-2.147483648e+09)) == ez) != 0 {
		goto a
	}
	eA = base.I32_trunc_sat_f64_s(df)
	goto ci
cj:
	dg = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(eB)), float64(100000)), float64(0.5)))
	eC = 0
	if base.B2i32(base.F64_le(dg, float64(2.147483647e+09)) == eC)|base.B2i32(base.F64_ge(dg, float64(-2.147483648e+09)) == eC) != 0 {
		goto a
	}
	eD = base.I32_trunc_sat_f64_s(dg)
	goto ck
cl:
	dh = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(100000-eE)), float64(100000)), float64(0.5)))
	eF = 0
	if base.B2i32(base.F64_le(dh, float64(2.147483647e+09)) == eF)|base.B2i32(base.F64_ge(dh, float64(-2.147483648e+09)) == eF) != 0 {
		goto a
	}
	eG = base.I32_trunc_sat_f64_s(dh)
	goto cm
bz:
	di = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(ba), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eI = 0
	if base.B2i32(base.F64_le(di, float64(2.147483647e+09)) == eI)|base.B2i32(base.F64_ge(di, float64(-2.147483648e+09)) == eI) != 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(di)
	goto bA
bB:
	dj = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bc), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eJ = 0
	if base.B2i32(base.F64_le(dj, float64(2.147483647e+09)) == eJ)|base.B2i32(base.F64_ge(dj, float64(-2.147483648e+09)) == eJ) != 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_s(dj)
	goto bC
bD:
	A = 0
	goto bE
bF:
	be = -1
	goto bG
bH:
	bf = A
	aF = be + p
	aG = o
	goto p
bI:
	bf = A
	aF = p
	aG = be + o
	goto p
b:
	m.StepsLeft = b
	return
aC:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if jw&2 != 0 {
		goto e
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = jx | 2048
	goto e
q:
	e2 = 4352
	if af&e2 != e2 {
		v = af
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	bR = jG + jH*3
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jI)
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(jJ)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(jK)
	if base.B2i32(ae == 0)|base.B2i32(af&34078720 != 524288) != 0 {
		v = af
		goto l
	}
	e3 = ae & 3
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	e5 = 0
	if 4 <= uint32(ae) {
		goto cn
	}
	e9 = e5
co:
	fa = e3
	bh = e9 + e4
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	jU = jT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(jU)
	fb = 1
	fc = fa - fb
	if fc != 0 {
		fa = fc
		bh = bh + fb
		goto cp
	}
cq:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	v = jV
	goto l
O:
	e1 = e0 & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = e1
	af = e1
	goto q
cr:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jF & -8193
	e0 = u
	goto O
aD:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ae == 0 {
		goto cr
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	eO = ae
	bO = jB
	eP = F
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eQ != 255 {
		goto ct
	}
	bP = eP
cu:
	eR = 1
	eS = eO - eR
	if eS != 0 {
		eO = eS
		bO = bO + eR
		eP = bP
		goto cs
	}
	bQ = u & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bQ
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jC & -8193
	if bP != 0 {
		af = bQ
		goto q
	}
	e0 = bQ
	goto O
ct:
	if eQ != 0 {
		af = u
		goto q
	}
	bP = 1
	goto cu
aE:
	aH = u
	goto v
aH:
	eZ = 17
	H = aI * eZ
	I = aJ * eZ
	goto g
aG:
	eY = 85
	H = aI * eY
	I = aJ * eY
	goto g
aF:
	eX = 255
	H = aI * eX
	I = aJ * eX
	goto g
cn:
	bS = e5
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = bS + e4
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bg = -1
	jM = jL ^ bg
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(jM)
	e6 = aK + 1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	jO = jN ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(jO)
	e7 = aK + 2
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	jQ = jP ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(jQ)
	e8 = aK + 3
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	jS = jR ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(jS)
	bT = bS + 4
	if ae&65532 != bT {
		bS = bT
		goto cv
	}
	if e3 == 0 {
		goto cq
	}
	e9 = bT
	goto co
d:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if kz == 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn13311(m, l0, 8452997)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13307(m, l0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto b
	}
cy:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	iI = base.F64_convert_i32_s(bZ)
	dl = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), iI), float64(0.5)))
	if base.F64_ge(dl, float64(-2.147483648e+09)) != 0 {
		goto cz
	}
	fs = 0
cA:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ft <= 0 {
		goto cB
	}
	iJ = base.F64_convert_i32_u(ft)
	dm = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), iJ), float64(0.5)))
	if base.F64_ge(dm, float64(-2.147483648e+09)) != 0 {
		goto cC
	}
	fu = 0
cD:
	if base.F64_le(dm, float64(2.147483647e+09)) != 0 {
		goto cE
	}
	b0 = 0
cF:
	if bZ == 0 {
		goto P
	}
	dn = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), iJ), iI), float64(0.5)))
	fv = 0
	if base.B2i32(base.F64_le(dn, float64(2.147483647e+09)) == fv)|base.B2i32(base.F64_ge(dn, float64(-2.147483648e+09)) == fv) != 0 {
		goto P
	}
	aM = b0
	ah = base.I32_trunc_sat_f64_s(dn)
Q:
	if base.F64_le(dl, float64(2.147483647e+09)) != 0 {
		goto cG
	}
	bn = 0
cH:
	if uint32(ky) <= 8 {
		goto cI
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if kZ&2 != 0 {
		goto cJ
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+571)))
	b5 = k0
cK:
	if uint32((b5-1)&255) < 15 {
		goto cL
	}
	b6 = 0
cM:
	f1 = b6 & 255
	if uint32(f1) <= 5 {
		goto cN
	}
	f2 = f1
cO:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f3 = k1 & 67109888
	if f3 != 0 {
		goto cP
	}
	f4 = b6
cQ:
	f5 = f4 & 255
	if 8 <= uint32(f5) {
		goto cR
	}
	E = f5
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = E
	if f3 != 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn13308(m, l0, l0+548, E, ah)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto b
	}
r:
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if lh&6291584 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn13308(m, l0, l0+564, E, bn)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13308(m, l0, l0+560, E, aM)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto b
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if an&128 != 0 {
		goto cU
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if an&6291456 != 0 {
		goto cV
	}
	hp = 0
cW:
	if base.B2i32(mz != 3)|hp != 0 {
		R = an
		goto f
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if a3 == 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if a3 != 1 {
		goto cX
	}
	hy = F
cY:
	ar = hq + hy*3
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(y+mM))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(mN)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(y+mO))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(mP)
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(y+mQ))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(mR)
R:
	cN = an & -8321
	goto aO
aI:
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(kf-105001) < 4294957295 {
		goto d
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(kg-105001) < 4294957295 {
		goto d
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fd = kh
	goto aJ
aK:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(km-105001) < 4294957295 {
		goto d
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aL = kn
	goto aL
aM:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bU = 0
	w = kp
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	bV = kq + bU
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if bm == 255 {
		goto S
	}
	if bm == 0 {
		goto c0
	}
	bW = 255
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bX = 128
	fj = fi*(bm^bW) + kr*bm + bX
	bY = 65280
	ag = 8
	ks = int32(uint32(int32(uint32(fj&bY)>>(uint(ag)%32))+fj) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ks)
	fk = w + 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	fm = fh*(fl^bW) + fl*kt + bX
	ku = int32(uint32(int32(uint32(fm&bY)>>(uint(ag)%32))+fm) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(ku)
	fn = w + 2
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	fp = fg*(fo^bW) + fo*kv + bX
	kw = int32(uint32(int32(uint32(fp&bY)>>(uint(ag)%32))+fp) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(kw)
S:
	fq = bU + 1
	if ff != fq {
		bU = fq
		w = w + 3
		goto cZ
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fr = kx
	goto aN
c0:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(fh)
	goto S
cw:
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if kA == 0 {
		goto cy
	}
	goto cx
cz:
	fs = base.I32_trunc_sat_f64_s(dl)
	goto cA
cB:
	aM = bZ
	ah = 100000
	goto Q
cC:
	fu = base.I32_trunc_sat_f64_s(dm)
	goto cD
cE:
	b0 = fu
	goto cF
P:
	aM = b0
	ah = 0
	goto Q
cG:
	bn = fs
	goto cH
cI:
	m.StepsLeft = b - 1
	b1 = Fn13326(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = b1
	if uint32(ah-95000) <= 10000 {
		goto c1
	}
	aN = 0
	do = float64(0)
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aN-1) <= 253 {
		goto c3
	}
	fD = aN
c4:
	*(*uint8)(unsafe.Add(a, uint32(aN+b1))) = uint8(fD)
	fE = aN + 1
	if fE != 256 {
		aN = fE
		do = base.F64_add(do, float64(1))
		goto c2
	}
c5:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if kK&6291584 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	b2 = Fn13326(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = b2
	if uint32(bn-95000) <= 10000 {
		goto c6
	}
	aO = 0
	dp = float64(0)
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO-1) <= 253 {
		goto c8
	}
	fM = aO
c9:
	*(*uint8)(unsafe.Add(a, uint32(aO+b2))) = uint8(fM)
	fN = aO + 1
	if fN != 256 {
		aO = fN
		dp = base.F64_add(dp, float64(1))
		goto c7
	}
da:
	m.StepsLeft = b - 1
	b3 = Fn13326(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = b3
	if uint32(aM-95000) <= 10000 {
		goto db
	}
	aP = 0
	dq = float64(0)
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aP-1) <= 253 {
		goto dd
	}
	fV = aP
de:
	*(*uint8)(unsafe.Add(a, uint32(aP+b3))) = uint8(fV)
	fW = aP + 1
	if fW != 256 {
		aP = fW
		dq = base.F64_add(dq, float64(1))
		goto dc
	}
	goto i
c1:
	ai = 7
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = ai + b1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ai)
	fw = 1
	fx = 7
	J = ai - fx
	fy = 6
	kE = J + fy
	*(*uint8)(unsafe.Add(a, uint32(B-fw))) = uint8(kE)
	fz = 2
	fA = 5
	kF = J + fA
	*(*uint8)(unsafe.Add(a, uint32(B-fz))) = uint8(kF)
	fB = 3
	fC = 4
	kG = J + fC
	*(*uint8)(unsafe.Add(a, uint32(B-fB))) = uint8(kG)
	kH = J + fB
	*(*uint8)(unsafe.Add(a, uint32(B-fC))) = uint8(kH)
	kI = J + fz
	*(*uint8)(unsafe.Add(a, uint32(B-fA))) = uint8(kI)
	kJ = J + fw
	*(*uint8)(unsafe.Add(a, uint32(B-fy))) = uint8(kJ)
	*(*uint8)(unsafe.Add(a, uint32(B-fx))) = uint8(J)
	if ai != 255 {
		ai = ai + 8
		goto df
	}
	goto c5
c3:
	iK = float64(255)
	m.StepsLeft = b - 1
	nY = Fn26199(m, base.F64_div(do, iK), base.F64_mul(base.F64_convert_i32_s(ah), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nY, iK), float64(0.5))))
	goto c4
c6:
	aj = 7
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aj + b2
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aj)
	fF = 1
	fG = 7
	K = aj - fG
	fH = 6
	kM = K + fH
	*(*uint8)(unsafe.Add(a, uint32(C-fF))) = uint8(kM)
	fI = 2
	fJ = 5
	kN = K + fJ
	*(*uint8)(unsafe.Add(a, uint32(C-fI))) = uint8(kN)
	fK = 3
	fL = 4
	kO = K + fL
	*(*uint8)(unsafe.Add(a, uint32(C-fK))) = uint8(kO)
	kP = K + fK
	*(*uint8)(unsafe.Add(a, uint32(C-fL))) = uint8(kP)
	kQ = K + fI
	*(*uint8)(unsafe.Add(a, uint32(C-fJ))) = uint8(kQ)
	kR = K + fF
	*(*uint8)(unsafe.Add(a, uint32(C-fH))) = uint8(kR)
	*(*uint8)(unsafe.Add(a, uint32(C-fG))) = uint8(K)
	if aj != 255 {
		aj = aj + 8
		goto dg
	}
	goto da
c8:
	iL = float64(255)
	m.StepsLeft = b - 1
	nZ = Fn26199(m, base.F64_div(dp, iL), base.F64_mul(base.F64_convert_i32_s(bn), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fM = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nZ, iL), float64(0.5))))
	goto c9
db:
	ak = 7
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ak + b3
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ak)
	fO = 1
	fP = 7
	L = ak - fP
	fQ = 6
	kT = L + fQ
	*(*uint8)(unsafe.Add(a, uint32(D-fO))) = uint8(kT)
	fR = 2
	fS = 5
	kU = L + fS
	*(*uint8)(unsafe.Add(a, uint32(D-fR))) = uint8(kU)
	fT = 3
	fU = 4
	kV = L + fU
	*(*uint8)(unsafe.Add(a, uint32(D-fT))) = uint8(kV)
	kW = L + fT
	*(*uint8)(unsafe.Add(a, uint32(D-fU))) = uint8(kW)
	kX = L + fR
	*(*uint8)(unsafe.Add(a, uint32(D-fS))) = uint8(kX)
	kY = L + fO
	*(*uint8)(unsafe.Add(a, uint32(D-fQ))) = uint8(kY)
	*(*uint8)(unsafe.Add(a, uint32(D-fP))) = uint8(L)
	if base.B2i32(ak == 255) == 0 {
		ak = ak + 8
		goto dh
	}
	goto i
dd:
	iM = float64(255)
	m.StepsLeft = b - 1
	n0 = Fn26199(m, base.F64_div(dq, iM), base.F64_mul(base.F64_convert_i32_s(aM), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fV = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n0, iM), float64(0.5))))
	goto de
cJ:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if uint32(fZ) < uint32(fY) {
		goto di
	}
	b4 = fZ
dj:
	if uint32(b4) < uint32(fX) {
		goto dk
	}
	f0 = b4
dl:
	b5 = f0
	goto cK
di:
	b4 = fY
	goto dj
dk:
	f0 = fX
	goto dl
cL:
	b6 = 16 - b5
	goto cM
cN:
	f2 = 5
	goto cO
cP:
	f4 = f2
	goto cQ
cR:
	E = 8
	goto cS
cT:
	e = 8 - E
	m.StepsLeft = b - 1
	g = Fn13325(m, l0, int32(4)<<(uint(e)%32))
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = g
	b7 = g
	b8 = 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k3 = Fn13326(m, l0, 512)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = k3
	if int32(uint32(b8)>>(uint(e)%32)) == 0 {
		b7 = b7 + 4
		b8 = b8 + 1
		goto dm
	}
	dr = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(ah)), float64(0.5)))
	if base.F64_ge(dr, float64(-2.147483648e+09)) != 0 {
		goto dn
	}
	iN = float64(0)
do:
	if base.F64_le(dr, float64(2.147483647e+09)) != 0 {
		goto dp
	}
	iO = float64(0)
dq:
	q = int32(base.Ui32(int32(255)) >> (uint(E) % 32))
	al = 0
	b9 = F
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = b9 * 257
	ca = 65535
	iP = float64(65535)
	m.StepsLeft = b - 1
	n1 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(am&ca+128), iP), iO)
	a = m.M
	b = m.StepsLeft
	f6 = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n1, iP), float64(0.5)))) & ca
	bo = base.I32_div_u_s(f6<<(uint(16-E)%32)-f6+32768, ca)
	if uint32(al) <= uint32(bo) {
		goto ds
	}
	O = al
dt:
	gf = b9 + 1
	if gf != 255 {
		al = O
		b9 = gf
		goto dr
	}
	cd = int32(256) << (uint(e) % 32)
	if uint32(cd) <= uint32(O) {
		goto r
	}
	gg = (0 - O) & 3
	if gg != 0 {
		goto du
	}
	gk = O
dv:
	if 4294967292 < uint32(O-cd) {
		goto r
	}
	P = gk
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 2
	lc = *(*int32)(unsafe.Add(a, uint32(g+P&q<<(uint(aS)%32))))
	aT = 1
	br = 65535
	*(*uint16)(unsafe.Add(a, uint32(lc+int32(uint32(P)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gl = P + aT
	ld = *(*int32)(unsafe.Add(a, uint32(g+gl&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(ld+int32(uint32(gl)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gm = P + aS
	le = *(*int32)(unsafe.Add(a, uint32(g+gm&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(le+int32(uint32(gm)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gn = P + 3
	lf = *(*int32)(unsafe.Add(a, uint32(g+gn&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(lf+int32(uint32(gn)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gp = P + 4
	if gp != cd {
		P = gp
		goto dw
	}
	goto r
dn:
	iN = base.F64_mul(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dr)), float64(1e-05))
	goto do
dp:
	iO = iN
	goto dq
ds:
	f7 = bo - al
	f8 = (f7 + 1) & 3
	if f8 != 0 {
		goto dx
	}
	gc = al
dy:
	if 3 <= uint32(f7) {
		goto dz
	}
dA:
	O = bo + 1
	goto dt
dx:
	bp = al
	f9 = f8
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(g+bp&q<<2)))
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(k5+int32(uint32(bp)>>(uint(e)%32))<<(uint(cb)%32)))) = uint16(am)
	ga = bp + cb
	gb = f9 - cb
	if gb != 0 {
		bp = ga
		f9 = gb
		goto dB
	}
	gc = ga
	goto dy
dz:
	N = gc
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 2
	k6 = *(*int32)(unsafe.Add(a, uint32(g+N&q<<(uint(aQ)%32))))
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(k6+int32(uint32(N)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	gd = N + aR
	k7 = *(*int32)(unsafe.Add(a, uint32(g+gd&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k7+int32(uint32(gd)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	ge = N + aQ
	k8 = *(*int32)(unsafe.Add(a, uint32(g+ge&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k8+int32(uint32(ge)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	cc = N + 3
	k9 = *(*int32)(unsafe.Add(a, uint32(g+cc&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k9+int32(uint32(cc)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	if cc != bo {
		N = N + 4
		goto dC
	}
	goto dA
du:
	bq = O
	gh = gg
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = *(*int32)(unsafe.Add(a, uint32(g+bq&q<<2)))
	ce = 1
	lb = 65535
	*(*uint16)(unsafe.Add(a, uint32(la+int32(uint32(bq)>>(uint(e)%32))<<(uint(ce)%32)))) = uint16(lb)
	gi = bq + ce
	gj = gh - ce
	if gj != 0 {
		bq = gi
		gh = gj
		goto dD
	}
	gk = gi
	goto dv
cU:
	if an&6291456 != 0 {
		goto dE
	}
dF:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ll == 3 {
		goto dG
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch l7 - 1 {
	case 0:
		goto dH
	case 1:
		goto dI
	case 2:
		goto dJ
	default:
	}
	m.StepsLeft = b - 1
	Fn13309(m, l0, 8706633)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.StepsLeft = b - 1
	Fn13311(m, l0, 8410519)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto b
	}
	goto dF
dG:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	cf = 100000
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch ln - 1 {
	case 0:
		goto dK
	case 1:
		goto dL
	case 2:
		goto dM
	default:
		ao = cf
		ap = cf
	}
T:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ap-105001) < 4294957295 {
		goto dN
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	ck = lw
	cl = bs
	cm = lx
dO:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ao-105001) < 4294957295 {
		goto dP
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	cp = ly
	cq = bt
	cr = cm
	cs = ck
	ct = lz
	cu = cl
U:
	if gq != 0 {
		goto dQ
	}
dR:
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	gU = l5 & -8321
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = gU
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l6 & -8193
	R = gU
	goto f
dM:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	ds = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(lv)), float64(0.5)))
	if base.F64_ge(ds, float64(-2.147483648e+09)) != 0 {
		goto dS
	}
	gu = 0
dT:
	if base.F64_le(ds, float64(2.147483647e+09)) != 0 {
		goto dU
	}
	gv = 0
dV:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	gy = 0
	if base.B2i32(gw == gy)|base.B2i32(gx == gy) != 0 {
		goto V
	}
	dt = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gw)), base.F64_convert_i32_s(gx)), float64(0.5)))
	gz = 0
	if base.B2i32(base.F64_le(dt, float64(2.147483647e+09)) == gz)|base.B2i32(base.F64_ge(dt, float64(-2.147483648e+09)) == gz) != 0 {
		goto V
	}
	gA = base.I32_trunc_sat_f64_s(dt)
dW:
	ao = gv
	ap = gA
	goto T
dK:
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	ao = lu
	ap = cf
	goto T
dL:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gr))))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gs))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gt))))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(gr+ch))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ch+gs))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ch+gt))))
	cp = lo
	cq = lq
	cr = lr
	cs = ls
	ct = lp
	cu = lt
	goto U
dS:
	gu = base.I32_trunc_sat_f64_s(ds)
	goto dT
dU:
	gv = gu
	goto dV
V:
	gA = 0
	goto dW
dN:
	if uint32(bs-1) <= 253 {
		goto dX
	}
	gB = bs
dY:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(ci-1) <= 253 {
		goto dZ
	}
	gC = ci
d0:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(cj-1) <= 253 {
		goto d1
	}
	gD = cj
d2:
	ck = gC & 255
	cl = gB & 255
	cm = gD & 255
	goto dO
dX:
	iQ = float64(255)
	m.StepsLeft = b - 1
	n2 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(bs), iQ), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gB = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n2, iQ), float64(0.5))))
	goto dY
dZ:
	iR = float64(255)
	m.StepsLeft = b - 1
	n3 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(ci), iR), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gC = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n3, iR), float64(0.5))))
	goto d0
d1:
	iS = float64(255)
	m.StepsLeft = b - 1
	n4 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(cj), iS), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n4, iS), float64(0.5))))
	goto d2
dP:
	if uint32(bt-1) <= 253 {
		goto d3
	}
	gE = bt
d4:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(cn-1) <= 253 {
		goto d5
	}
	gF = cn
d6:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(co-1) <= 253 {
		goto d7
	}
	gG = co
d8:
	cp = gG & 255
	cq = gE & 255
	cr = cm
	cs = ck
	ct = gF & 255
	cu = cl
	goto U
d3:
	iT = float64(255)
	m.StepsLeft = b - 1
	n5 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(bt), iT), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n5, iT), float64(0.5))))
	goto d4
d5:
	iU = float64(255)
	m.StepsLeft = b - 1
	n6 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(cn), iU), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n6, iU), float64(0.5))))
	goto d6
d7:
	iV = float64(255)
	m.StepsLeft = b - 1
	n7 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(co), iV), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n7, iV), float64(0.5))))
	goto d8
dQ:
	cv = 255
	bu = 0
	d = lm
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if uint32(lA) <= uint32(bu) {
		goto W
	}
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	aU = lB + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if bv == 255 {
		goto W
	}
	if bv == 0 {
		goto ea
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lC))))
	gH = lD * bv
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if lE&32 != 0 {
		goto eb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	x = 255
	cB = 128
	gK = (bv^x)*(cq&cv) + gH + cB
	aq = 8
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gK)>>(uint(aq)%32))&x+gK)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lR)
	gL = d + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lS))))
	gN = (gM^x)*(ct&cv) + gM*lT + cB
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gN)>>(uint(aq)%32))&x+gN)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(gL))) = uint8(lU)
	gO = d + 2
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lV))))
	gQ = (gP^x)*(cp&cv) + gP*lW + cB
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gQ)>>(uint(aq)%32))&x+gQ)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(gO))) = uint8(lX)
s:
	gT = bu + 1
	if gq != gT {
		bu = gT
		d = d + 3
		goto d9
	}
	goto dR
W:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cC+lY))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lZ)
	gR = d + 1
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l1))))
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(l2)
	gS = d + 2
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l3))))
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(l4)
	goto s
ea:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(cs)
	goto s
eb:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	cx = 128
	cy = 65535
	cz = 255
	lF = base.I32_div_u_s((gH+cx)&cy, cz)
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lF))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lG)
	gI = d + 1
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lI))))
	lK = base.I32_div_u_s((lH*lJ+cx)&cy, cz)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lK))))
	*(*uint8)(unsafe.Add(a, uint32(gI))) = uint8(lL)
	gJ = d + 2
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lN))))
	lP = base.I32_div_u_s((lM*lO+cx)&cy, cz)
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lP))))
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(lQ)
	goto s
t:
	mc = base.B2i32(uint32(f-105001) < 4294957295)
	md = base.B2i32(uint32(h-105001) < 4294957295)
	if uint32(f-105001) < 4294957295 {
		goto ec
	}
ed:
	if uint32(h-105001) < 4294957295 {
		goto ee
	}
ef:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if k != mi {
		goto X
	}
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if k != mj {
		goto X
	}
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	if k == mk {
		goto eg
	}
X:
	if uint32(f-105001) < 4294957295 {
		goto eh
	}
ei:
	if md == 0 {
		goto Y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	hj = a0 - 1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mr == 8 {
		goto ej
	}
	if 65533 < uint32(hj) {
		cI = a0
		goto Z
	}
	i7 = float64(65535)
	m.StepsLeft = b - 1
	oj = Fn26199(m, base.F64_div(base.F64_convert_i32_u(a0), i7), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cI = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oj, i7), float64(0.5))))
Z:
	ms = cI & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(ms)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	hl = a1 - 1
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mt == 8 {
		goto ek
	}
	if 65533 < uint32(hl) {
		cJ = a1
		goto aa
	}
	i9 = float64(65535)
	m.StepsLeft = b - 1
	ol = Fn26199(m, base.F64_div(base.F64_convert_i32_u(a1), i9), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cJ = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ol, i9), float64(0.5))))
aa:
	mu = cJ & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(mu)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	hn = a2 - 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mv == 8 {
		goto el
	}
	if 65533 < uint32(hn) {
		cK = a2
		goto ab
	}
	jb = float64(65535)
	m.StepsLeft = b - 1
	on = Fn26199(m, base.F64_div(base.F64_convert_i32_u(a2), jb), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cK = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(on, jb), float64(0.5))))
ab:
	mw = cK & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(mw)
Y:
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+452)) = uint8(mx)
	my = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	R = my
	goto f
dH:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	f = mb
	h = 100000
	goto t
dJ:
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	dw = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l9)), float64(0.5)))
	if base.F64_ge(dw, float64(-2.147483648e+09)) != 0 {
		goto em
	}
	g2 = 0
en:
	if base.F64_le(dw, float64(2.147483647e+09)) != 0 {
		goto eo
	}
	g3 = 0
ep:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	g6 = 0
	if base.B2i32(g4 == g6)|base.B2i32(g5 == g6) != 0 {
		goto ac
	}
	dx = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(g4)), base.F64_convert_i32_s(g5)), float64(0.5)))
	g7 = 0
	if base.B2i32(base.F64_le(dx, float64(2.147483647e+09)) == g7)|base.B2i32(base.F64_ge(dx, float64(-2.147483648e+09)) == g7) != 0 {
		goto ac
	}
	g8 = base.I32_trunc_sat_f64_s(dx)
eq:
	f = g3
	h = g8
	goto t
dI:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	du = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l8)), float64(0.5)))
	if base.F64_ge(du, float64(-2.147483648e+09)) != 0 {
		goto er
	}
	gV = 0
es:
	if base.F64_le(du, float64(2.147483647e+09)) != 0 {
		goto et
	}
	gW = 0
eu:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	gZ = 0
	if base.B2i32(gX == gZ)|base.B2i32(gY == gZ) != 0 {
		goto ad
	}
	dv = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gX)), base.F64_convert_i32_s(gY)), float64(0.5)))
	g0 = 0
	if base.B2i32(base.F64_le(dv, float64(2.147483647e+09)) == g0)|base.B2i32(base.F64_ge(dv, float64(-2.147483648e+09)) == g0) != 0 {
		goto ad
	}
	g1 = base.I32_trunc_sat_f64_s(dv)
ev:
	f = gW
	h = g1
	goto t
er:
	gV = base.I32_trunc_sat_f64_s(du)
	goto es
et:
	gW = gV
	goto eu
ad:
	g1 = 0
	goto ev
em:
	g2 = base.I32_trunc_sat_f64_s(dw)
	goto en
eo:
	g3 = g2
	goto ep
ac:
	g8 = 0
	goto eq
ec:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	g9 = aW - 1
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if me == 8 {
		goto ew
	}
	if 65533 < uint32(g9) {
		cD = aW
		goto ae
	}
	iX = float64(65535)
	m.StepsLeft = b - 1
	n9 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aW), iX), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n9, iX), float64(0.5))))
ae:
	mf = cD & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(mf)
	goto ed
ew:
	if uint32(g9) <= 253 {
		goto ex
	}
	ha = aW
ey:
	cD = ha & 255
	goto ae
ex:
	iW = float64(255)
	m.StepsLeft = b - 1
	n8 = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aW), iW), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	ha = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n8, iW), float64(0.5))))
	goto ey
ee:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	hb = aX - 1
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mg == 8 {
		goto ez
	}
	if 65533 < uint32(hb) {
		cE = aX
		goto af
	}
	iZ = float64(65535)
	m.StepsLeft = b - 1
	ob = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aX), iZ), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ob, iZ), float64(0.5))))
af:
	mh = cE & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(mh)
	goto ef
ez:
	if uint32(hb) <= 253 {
		goto eA
	}
	hc = aX
eB:
	cE = hc & 255
	goto af
eA:
	iY = float64(255)
	m.StepsLeft = b - 1
	oa = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aX), iY), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hc = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oa, iY), float64(0.5))))
	goto eB
eg:
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(k)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(cL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(cL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(cL)
	goto Y
eh:
	hd = k - 1
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if ml == 8 {
		goto eC
	}
	if 65533 < uint32(hd) {
		cF = k
		goto ag
	}
	i1 = float64(65535)
	m.StepsLeft = b - 1
	od = Fn26199(m, base.F64_div(base.F64_convert_i32_u(k), i1), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(od, i1), float64(0.5))))
ag:
	mm = cF & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(mm)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	hf = aY - 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mn == 8 {
		goto eD
	}
	if 65533 < uint32(hf) {
		cG = aY
		goto ah
	}
	i3 = float64(65535)
	m.StepsLeft = b - 1
	of = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aY), i3), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(of, i3), float64(0.5))))
ah:
	mo = cG & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(mo)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	hh = aZ - 1
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mp == 8 {
		goto eE
	}
	if 65533 < uint32(hh) {
		cH = aZ
		goto ai
	}
	i5 = float64(65535)
	m.StepsLeft = b - 1
	oh = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aZ), i5), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cH = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oh, i5), float64(0.5))))
ai:
	mq = cH & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(mq)
	goto ei
eC:
	if uint32(hd) <= 253 {
		goto eF
	}
	he = k
eG:
	cF = he & 255
	goto ag
eF:
	i0 = float64(255)
	m.StepsLeft = b - 1
	oc = Fn26199(m, base.F64_div(base.F64_convert_i32_u(k), i0), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	he = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oc, i0), float64(0.5))))
	goto eG
eD:
	if uint32(hf) <= 253 {
		goto eH
	}
	hg = aY
eI:
	cG = hg & 255
	goto ah
eH:
	i2 = float64(255)
	m.StepsLeft = b - 1
	oe = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aY), i2), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hg = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oe, i2), float64(0.5))))
	goto eI
eE:
	if uint32(hh) <= 253 {
		goto eJ
	}
	hi = aZ
eK:
	cH = hi & 255
	goto ai
eJ:
	i4 = float64(255)
	m.StepsLeft = b - 1
	og = Fn26199(m, base.F64_div(base.F64_convert_i32_u(aZ), i4), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hi = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(og, i4), float64(0.5))))
	goto eK
ej:
	if uint32(hj) <= 253 {
		goto eL
	}
	hk = a0
eM:
	cI = hk & 255
	goto Z
eL:
	i6 = float64(255)
	m.StepsLeft = b - 1
	oi = Fn26199(m, base.F64_div(base.F64_convert_i32_u(a0), i6), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hk = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oi, i6), float64(0.5))))
	goto eM
ek:
	if uint32(hl) <= 253 {
		goto eN
	}
	hm = a1
eO:
	cJ = hm & 255
	goto aa
eN:
	i8 = float64(255)
	m.StepsLeft = b - 1
	ok = Fn26199(m, base.F64_div(base.F64_convert_i32_u(a1), i8), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hm = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ok, i8), float64(0.5))))
	goto eO
el:
	if uint32(hn) <= 253 {
		goto eP
	}
	ho = a2
eQ:
	cK = ho & 255
	goto ab
eP:
	ja = float64(255)
	m.StepsLeft = b - 1
	om = Fn26199(m, base.F64_div(base.F64_convert_i32_u(a2), ja), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	ho = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(om, ja), float64(0.5))))
	goto eQ
cV:
	hp = an & 4096
	goto cW
cX:
	hr = 1
	cM = F
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = hq + cM
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(y+mA))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(mB)
	hs = Q + 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(y+mC))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(mD)
	ht = Q + 2
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(y+mE))))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(mF)
	hu = Q + 3
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(y+mG))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(mH)
	hv = Q + 4
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+mI))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(mJ)
	hw = Q + 5
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(y+mK))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(mL)
	hx = cM + 6
	if int32(uint32(a3)>>(uint(hr)%32))*6 != hx {
		cM = hx
		goto eR
	}
	if a3&hr == 0 {
		goto R
	}
	hy = a3 & 65534
	goto cY
aP:
	bw = hA & 65535
	S = hC
	hE = hD
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	mU = int32(uint32(mT) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(mU)
	hF = S + 3
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	mW = int32(uint32(mV) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(mW)
	hG = S + 6
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	mY = int32(uint32(mX) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(mY)
	hH = S + 9
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	m0 = int32(uint32(mZ) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hH))) = uint8(m0)
	cO = hE + 4
	if i&65532 != cO {
		S = S + 12
		hE = cO
		goto eS
	}
	if hB == 0 {
		goto A
	}
	hI = cO
	goto aQ
aS:
	by = hM & 65535
	T = hO + 10
	hQ = hP
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	m4 = int32(uint32(m3) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(m4)
	hR = T - 9
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	m6 = int32(uint32(m5) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hR))) = uint8(m6)
	hS = T - 6
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	m8 = int32(uint32(m7) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(m8)
	hT = T - 3
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	na = int32(uint32(m9) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(na)
	cP = hQ + 4
	if i&65532 != cP {
		T = T + 12
		hQ = cP
		goto eT
	}
	if hN == 0 {
		goto B
	}
	hU = cP
	goto aT
aV:
	bA = hY & 65535
	h2 = h1
	U = h0 + 11
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ne = int32(uint32(nd) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ne)
	h3 = U - 9
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	ng = int32(uint32(nf) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(ng)
	h4 = U - 6
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	ni = int32(uint32(nh) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(ni)
	h5 = U - 3
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	nk = int32(uint32(nj) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(nk)
	cQ = h2 + 4
	if i&65532 != cQ {
		h2 = cQ
		U = U + 12
		goto eU
	}
	if hZ == 0 {
		goto h
	}
	h6 = cQ
	goto aW
aY:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ia&2 != 0 {
		goto eV
	}
	ib = int32(uint32(h9+7) >> 3)
eW:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[18]))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[19]))))
	np = base.I32_div_u_s(ic+ie+(no^-1), ie)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = np
	ih = ic
	as = ia
	goto aZ
eV:
	ib = h9
	goto eW
a0:
	ij = 8
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if uint32(ns) < uint32(ij) {
		goto eX
	}
	ik = ii
eY:
	cR = ik
	goto a1
eX:
	ik = ij
	goto eY
a2:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch nt {
	case 0:
		goto eZ
	default:
		au = at
	case 2:
		goto e0
	case 3:
		goto e1
	}
j:
	if as&512 == 0 {
		V = au
		goto m
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	V = au << (uint(base.B2i32(uint32(ny) < 16)) % 32)
	goto m
e0:
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if nw == 0 {
		au = at
		goto j
	}
	nx = base.I32_div_u_s(cR&255<<2, int32(3))
	au = nx
	goto j
eZ:
	im = 8
	if uint32(at) <= uint32(im) {
		goto e2
	}
	in = at
e3:
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	au = in << (uint(base.B2i32(nv != 0)) % 32)
	goto j
e1:
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if nu != 0 {
		goto e4
	}
	il = 24
e5:
	au = il
	goto j
e4:
	il = 32
	goto e5
e2:
	in = im
	goto e3
a4:
	iq = 32
	if uint32(iq) < uint32(V) {
		goto e6
	}
	ir = iq
e7:
	av = ir
	goto n
a3:
	if uint32(V) < 9 {
		goto e8
	}
	ip = 32
e9:
	av = ip
	goto n
e8:
	ip = 16
	goto e9
e6:
	ir = 64
	goto e7
a5:
	if uint32(av) <= 8 {
		goto fa
	}
	if cS == 6 {
		goto fb
	}
	iu = 48
fc:
	aw = iu
	goto o
a6:
	is = 32
	goto a7
fa:
	if cS == 6 {
		goto fd
	}
	it = 24
fe:
	aw = it
	goto o
fd:
	it = 32
	goto fe
fb:
	iu = 64
	goto fc
a8:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	iv = nB * nC
	if uint32(aw) < uint32(iv) {
		goto ff
	}
	iw = aw
fg:
	ax = iw
	goto a9
ff:
	iw = iv
	goto fg
ba:
	iy = ix * int32(uint32(ax)>>(uint(cU)%32))
	goto bb
bc:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	m.StepsLeft = b - 1
	Fn13324(m, l0, nF)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	m.StepsLeft = b - 1
	Fn13324(m, l0, nH)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto b
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = iz
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = iz
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if nJ != 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	nM = Fn13326(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto b
	}
	iA = nM
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = iA
	m.StepsLeft = b - 1
	iB = Fn13326(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = iB
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = a4
	iC = 32
	iD = -16
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = (iB+iC)&iD - iE
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = (nP+iC)&iD - iE
	goto bd
fh:
	m.StepsLeft = b - 1
	nK = Fn13325(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto b
	}
	iA = nK
	goto fi
fj:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn13309(m, l0, nW)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	iG = iF + 1
	if iG != 0 {
		goto fk
	}
fl:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if iH != 0 {
		goto fm
	}
aj:
	m.StepsLeft = b - 1
	nS = Fn13351(m, l0, 1229209940)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	if nS != 0 {
		goto fj
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = nU | 64
	m.StepsLeft = b
	return
fk:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	base.MemoryFill(m, nQ, int32(0), iG)
	goto fl
fm:
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn13324(m, l0, iH)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto b
	}
	goto aj
	goto aj
}
func Fn14650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, jW, j, fc, fd, bx, jX, jY, aG, fe, d, O, ff, fg, fh, dc int32
	var by, ap, aH, aI, fi, x, dd, y, z, bz, aJ, jZ, de, j0, j1, fj int32
	var fk, fl, fm, j2, fn, df, j3, aK, bA, j4, bB, aq, fo, fp, j5, bC int32
	var bD, bE, j6, j7, j8, dg, dh, fq, fr, di, fs, ft, j9, fu, fv, fw int32
	var bF, ka, kb, bG, ab, bH, kc, fx, kd, ke, kf, bI, fy, aL, dj, kg int32
	var dk, kh, ki, T, dl, kj, fz, kk, kl, km, aM, fA, kn, ko, bJ, kp int32
	var kq, kr, ks, kt, ku, kv, fB, fC, dm, kw, kx, ky, kz, p, kA, dn int32
	var kB, kC, kD, kE, bK, D, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, fD, kZ, fE, k0, k1, do int32
	var k2, k3, k4, k5, aN, fF, A, B, fG, fH, ar, aO, dp, bL, k6, k7 int32
	var aP, bM, k8, k9, fI, bN, aQ, fJ, dq, bO, la, lb, lc, dr, fK, ld int32
	var fL, fM, fN, le, lf, bP, lg, lh, li, ds, lj, fO, lk, ll, lm, bQ int32
	var fP, as, ln, fQ, lo, lp, lq, lr, ls, q, fR, dt, lt, lu, bR, lv int32
	var lw, lx, ly, bS, fS, du, lz, lA, lB, lC, fT, lD, fU, lE, lF, bT int32
	var fV, fW, bU, lG, lH, lI, lJ, lK, fX, dv, fY, lL, fZ, ac, aR, dw int32
	var lM, f0, f1, f2, dx, f3, f4, f5, f6, bV, f7, f8, f9, lN, lO, lP int32
	var lQ, U, ga, at, bW, lR, dy, dz, bX, gb, gc, dA, aS, bY, dB, gd int32
	var lS, ge, gf, bZ, gg, gh, gi, dC, b0, b1, lT, gj, gk, gl, E, aT int32
	var F, au, aU, lU, lV, lW, gm, lX, lY, gn, dD, lZ, ma, mb, b2, dE int32
	var gp, gq, gr, dF, gs, gt, dG, gu, mc, md, gv, gw, gx, gy, gz, gA int32
	var gB, b3, me, mf, dH, dI, dJ, gC, mg, mh, gD, gE, dK, mi, mj, gF int32
	var gG, mk, ml, b4, dL, gH, gI, gJ, dM, gK, gL, dN, gM, mm, mn, gN int32
	var gO, gP, gQ, gR, gS, gT, b5, mo, mp, dO, dP, dQ, gU, mq, mr, gV int32
	var gW, dR, ms, mt, gX, gY, dS, dT, av, gZ, mu, g0, dU, mv, g1, b6 int32
	var mw, b7, dV, mx, g2, my, mz, mA, b8, g3, mB, g4, b9, aw, ad, aV int32
	var g5, g6, aW, g7, g8, dW, V, mC, mD, g9, mE, ha, hb, mF, ax, ae int32
	var ay, ca, mG, dX, mH, mI, mJ, cb, mK, az, af, aA, ag, hc, mL, dY int32
	var mM, cc, mN, mO, hd, mP, cd, mQ, he, ah, ai, ce, mR, mS, mT, mU int32
	var aX, cf, mV, mW, aY, mX, mY, mZ, m0, aZ, hf, m1, hg, hh, hi, dZ int32
	var m2, d0, m3, m4, m5, hj, m6, cg, m7, hk, hl, m8, m9, na, d1, nb int32
	var hm, nc, nd, ne, ch, hn, P, Q, ho, hp, ci, nf, ng, nh, ni, nj int32
	var cj, nk, d2, nl, nm, nn, ck, no, hq, np, nq, nr, ns, hr, hs, ht int32
	var cl, nt, d3, nu, nv, nw, cm, nx, hu, cn, a0, a1, a2, a3, co, a4 int32
	var a5, ny, nz, d4, d5, a6, hv, d6, e, i, d7, W, d8, cp, X, hw int32
	var hx, hy, cq, cr, c, d9, hz, h, G, hA, n, a7, aB, cs, hB, H int32
	var hC, hD, nA, ea, r, hE, s, o, hF, nB, hG, hH, hI, hJ, nC, nD int32
	var nE, ct, nF, aC, nG, nH, hK, a8, nI, nJ, nK, hL, nL, l, a9, aj int32
	var nM, I, hM, nN, hN, hO, nO, eb, hP, ec, nP, hQ, nQ, nR, nS, cu int32
	var hR, ed, hS, hT, nT, nU, cv, nV, nW, nX, ee, cw, J, nY, ak, nZ int32
	var R, ef, n0, hU, hV, n1, n2, cx, n3, n4, n5, n6, hW, eg, n7, n8 int32
	var n9, oa, ba, hX, cy, ob, eh, cz, hY, aD, hZ, oc, cA, cB, cC, od int32
	var oe, of, ei, ej, h0, h1, ek, h2, h3, og, h4, h5, h6, cD, oh, oi int32
	var cE, h7, h8, el, oj, ok, ol, om, bb, h9, ia, ib, on, em, en, eo int32
	var oo, op, oq, or, bc, ic, id, ie, cF, os, ot, ou, ov, ow, ep, ig int32
	var ih, cG, ox, oy, oz, oA, oB, oC, ii, ij, ik, bd, oD, oE, oF, oG int32
	var il, oH, oI, im, oJ, oK, oL, eq, in, er, io, ip, iq, ir, es, cH int32
	var is, oM, oN, it, iu, iv, iw, ix, iy, iz, cI, oO, oP, et, eu, ev int32
	var iA, oQ, oR, iB, iC, ew, oS, iD, iE, cJ, oT, oU, oV, oW, oX, S int32
	var iF, cK, oY, oZ, o0, o1, be, ex, iG, iH, o2, iI, iJ, o3, iK, iL int32
	var iM, k, o4, o5, ey, o6, o7, o8, o9, bf, iN, cL, pa, pb, pc, pd int32
	var bg, cM, pe, pf, pg, cN, iO, iP, ph, pi, pj, ez, eA, pk, iQ, cO int32
	var iR, eB, pl, pm, pn, po, bh, iS, pp, eC, iT, pq, iU, Y, iV, iW int32
	var eD, iX, pr, iY, iZ, bi, ps, pt, pu, pv, eE, eF, pw, eG, eH, px int32
	var K, py, eI, cP, i0, aE, i1, pz, cQ, cR, cS, pA, pB, pC, eJ, eK int32
	var i2, i3, i4, eL, i5, pD, i6, i7, i8, cT, pE, pF, cU, pG, pH, eM int32
	var pI, pJ, i9, pK, C, pL, pM, pN, cV, pO, ja, pP, pQ, pR, cW, jb int32
	var jc, jd, je, eN, pS, jf, pT, pU, pV, cX, pW, eO, pX, jg, pY, pZ int32
	var jh, p0, cY, p1, al, am, eP, p2, p3, p4, p5, cZ, c0, p6, eQ, p7 int32
	var p8, p9, c1, qa, ji, jj, c2, qb, qc, qd, qe, qf, jk, qg, bj, qh int32
	var eR, qi, qj, qk, ql, bk, jl, eS, jm, qm, qn, qo, Z, qp, eT, qq int32
	var qr, qs, jn, qt, qu, qv, qw, qx, jo, qy, jp, jq, qz, qA, qB, qC int32
	var qD, jr, c3, js, jt, c4, qE, qF, qG, qH, qI, eU, qJ, qK, ju, jv int32
	var bl, qL, qM, qN, eV, qO, jw, qP, qQ, qR, c5, jx, qS, qT, qU, qV int32
	var jy, L, t, u, v, N, w, c6, jz, qW, qX, jA, jB, eW, jC, eX int32
	var eY, aF, eZ, c7, an, bm, e0, f, aa, bn, e1, e2, e3, bo, e4, bp int32
	var e5, e6, e7, e8, qY, jD, qZ, q0, q1, c8, jE, q2, q3, q4, q5, jF int32
	var e9, q6, q7, q8, q9, bq, jG, ao, ra, rb, rc, rd, br, c9, re, rf int32
	var bs, rg, rh, ri, rj, bt, rk, rl, jH, rm, rn, ro, da, jI, jJ, db int32
	var rp, rq, rr, rs, rt, ru, jK, jL, jM, fa, rv, rw, rx, ry, bu, rz int32
	var jN int32
	var jO, fb, jP, jQ, rA, rB, jR, jS, jT, jU, bv, rC, bw, jV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kk, kC, kR, kT, k3, la, lk, my, mS, mY, m4, nc, nQ, n8, ok, op
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o7, pb, pm, pw, pG, pP, pT, pY, p3, qj, qw, qP, qZ, q7, rb, rh
	_, _ = rm, rw
	g = 0
	jW = m.G0
	j = jW - 48
	m.G0 = j
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fc&128 != 0 {
		goto at
	}
	aG = g
	fe = 1
au:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fc&2048 == 0 {
		goto I
	}
	ff = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	fg = 1
	fh = l5 + fg
	dc = j + 24
	by = fg
	ap = g
	aH = g
	aI = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ff {
		goto av
	}
	ar = aH
	aO = aI
aw:
	if base.B2i32(ar|aO == 0)|ap != 0 {
		goto I
	}
	dp = 1
	bL = 0
	if ar <= bL {
		by = bL
		ap = dp
		aH = ar
		aI = aO
		goto q
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if k6&96 == 0 {
		by = bL
		ap = dp
		aH = ar
		aI = aO
		goto q
	}
	m.StepsLeft = b - 1
	Fn14648(m, l0, fh, l1)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	by = bL
	ap = dp
	aH = ar
	aI = aO
	goto q
at:
	fd = l1 + 8
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(fd)))
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+55)))
	if jX&3 != 2 {
		fd = bx + 20
		goto ax
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+50)))
	aG = bx
	fe = jY
	goto au
I:
	aP = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bM == aP {
		ac = aP
		goto J
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+33)))
	if k8&2 != 0 {
		ac = aP
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5 ^ -1
	k9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 0 < k9 {
		goto ay
	}
	fZ = aP
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ac = fZ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = 1
	if l12 == 0 {
		goto aA
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l12)))
	if lM == 0 {
		goto aB
	}
	if aR == 0 {
		E = l8
		aT = aR
		F = l12
		au = g
		aU = dw
		goto r
	}
	dx = 0
	f3 = aR
	f4 = dx
	f5 = dx
	f6 = dx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = f5 + 10
	f7 = f4 + 8
	f8 = f6 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	if f9 != 0 {
		f3 = f9
		f4 = f7
		f5 = bV
		f6 = f8
		goto aC
	}
	jP = base.I64_extend_i32_u(bV)
	if O != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	lP = Fn13928(m, jP)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	U = lP
aE:
	if U == 0 {
		jN = j
		goto K
	}
	if bV != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(l12)+24)) = U
	ga = f7 + U
	at = 0
	bW = l12
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if lR != 0 {
		goto aI
	}
	gh = at
aJ:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gi != 0 {
		goto aK
	}
aL:
	E = l8
	aT = f8
	F = l12
	au = U
	aU = 0
r:
	jQ = *(*int64)(unsafe.Add(a, uint32(O)+32))
	if jQ&24576 == 0 {
		b9 = g
		goto i
	}
	if base.B2i32(jQ&8192 == 0) == 0 {
		goto aM
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	rB = *(*int64)(unsafe.Add(a, uint32(mk)+32))
	if rB&16384 == 0 {
		goto s
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if ml != 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if gH == 0 {
		goto aN
	}
	gI = gH
	gJ = 0
	dM = dL + 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = (gJ + gI&223) * -1640531535
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if gL != 0 {
		gI = gL
		gJ = gK
		dM = dM + 1
		goto aO
	}
	dN = gK
aP:
	gM = *(*int32)(unsafe.Add(a, uint32(b4)+68))
	if gM != 0 {
		goto aQ
	}
	gO = b4 + 60
	gP = b4 - -64
aR:
	gQ = 75670044
	gR = *(*int32)(unsafe.Add(a, uint32(gO)))
	if gR == 0 {
		dR = gQ
		goto t
	}
	gS = gP
	gT = gR
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(gS)))
	mo = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if dN != mo {
		goto L
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	dO = mp
	dP = dL
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ == gU {
		goto aU
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[20]))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+uint32(_consts[20]))))
	if mq != mr {
		goto L
	}
aV:
	gV = 1
	dO = dO + gV
	dP = dP + gV
	goto aT
av:
	fi = 0
	x = fi
	dd = fi
	y = aH
	z = aI
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = bz + x*12
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	de = jZ & 15
	if de == 0 {
		A = y
		B = z
		goto b
	}
	j0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if x == j0 {
		A = y
		B = z
		goto b
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+10)))
	fj = j1 & 96
	fk = 0
	fl = base.B2i32(fj == fk)
	if fl|ap == fk {
		goto aX
	}
	fm = 0
	if base.B2i32(l11 == fm)|fj == fm {
		goto aY
	}
aZ:
	if de == 11 {
		goto a0
	}
	fn = de
a1:
	if l8 == 11 {
		goto a2
	}
	df = l8
a3:
	if df == 5 {
		goto a4
	}
	if fl&(by^-1) != 0 {
		A = y
		B = z
		goto b
	}
	aK = df
M:
	bA = base.I32_extend16_s(x)
	if bA < 0 {
		bG = bA
		goto u
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j4&32 == 0 {
		bG = bA
		goto u
	}
	if x&65535 == 0 {
		goto a5
	}
	bB = 0
	if 3 <= uint32(x-1) {
		goto a6
	}
	fq = bB
	fr = bB
a7:
	di = bz + fr*12 + 10
	fs = fq
	ft = dd & 3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	fu = 1
	fv = int32(uint32(j9^-1)>>5)&fu + fs
	fw = ft - fu
	if fw != 0 {
		di = di + 12
		fs = fv
		ft = fw
		goto a8
	}
	bF = fv
N:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(bz+bA*12)+10)))
	if ka&32 == 0 {
		goto a9
	}
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	bG = kb + (x - bF)
u:
	ab = fh + base.I32_extend16_s(bG)
	switch aK - 1 {
	case 0, 2:
		goto O
	case 1:
		goto ba
	default:
	case 4:
		goto bb
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+108))
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if k2 <= do {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = do + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aN = k5 + do*20
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aN))) = 51
	A = y
	B = z
b:
	fG = 1
	fH = x + fG
	if fH != ff {
		x = fH
		dd = dd + fG
		y = A
		z = B
		goto aW
	}
	ar = A
	aO = B
	goto aw
aX:
	A = y
	B = z + 1
	goto b
aY:
	j2 = *(*int32)(unsafe.Add(a, uint32(l11+x<<2)))
	if j2 < 0 {
		A = y
		B = z
		goto b
	}
	goto aZ
a0:
	fn = 2
	goto a1
a2:
	df = fn
	goto a3
a4:
	if ap == 0 {
		goto bd
	}
be:
	aK = 2
	goto M
bd:
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+8)))
	if j3 != 0 {
		aK = 5
		goto M
	}
	goto be
a5:
	bF = 0
	goto N
a6:
	aq = bz + 46
	fo = bB
	fp = bB
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-36))))
	bC = -1
	bD = 5
	bE = 1
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-24))))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-12))))
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	dg = int32(uint32(j5^bC)>>(uint(bD)%32))&bE + fo + int32(uint32(j6^bC)>>(uint(bD)%32))&bE + int32(uint32(j7^bC)>>(uint(bD)%32))&bE + int32(uint32(j8^bC)>>(uint(bD)%32))&bE
	dh = fp + 4
	if x&2147450876 != dh {
		aq = aq + 48
		fo = dg
		fp = dh
		goto bf
	}
	if x&3 == 0 {
		bF = dg
		goto N
	}
	fq = dg
	fr = dh
	goto a7
a9:
	bG = bF
	goto u
O:
	ky = *(*int32)(unsafe.Add(a, uint32(l1)))
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(j))) = ky
	m.StepsLeft = b - 1
	p = Fn14105(m, O, 8523819, j)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if kB <= dn {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = dn + 1
	kE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bK = kE + dn*20
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(bK))) = 5579162517574
bh:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+83)))
	if kF != 0 {
		goto bi
	}
	kX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fD = kX + kY*20
	*(*int32)(unsafe.Add(a, uint32(fD-4))) = p
	kZ = 249
	*(*uint8)(unsafe.Add(a, uint32(fD-19))) = uint8(kZ)
f:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fE <= 0 {
		A = y
		B = z
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	k1 = 1
	*(*uint16)(unsafe.Add(a, uint32(k0+fE*20-18))) = uint16(k1)
	A = y
	B = z
	goto b
ba:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if fC != 0 {
		goto bj
	}
	dm = l0
bk:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(dm)+27)))
	kx = kw | 2
	*(*uint16)(unsafe.Add(a, uint32(dm)+27)) = uint16(kx)
	goto O
bb:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if kc <= bH {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH + 1
	kf = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bI = kf + bH*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bI))) = 52
	fy = bH
bm:
	aL = 0
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+8)))
	if dj == aL {
		T = aL
		goto j
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if kg != 0 {
		T = aL
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dk == 0 {
		T = aL
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(dk)))
	if kh < dj {
		T = aL
		goto j
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dk+dj<<4-8)))
	T = ki
j:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	kj = *(*int32)(unsafe.Add(a, uint32(dl)+372))
	if kj == 0 {
		aM = dl
		goto P
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = fz
	jO = 0
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = jO
	*(*int64)(unsafe.Add(a, uint32(dc))) = jO
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 8620
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l0
	if T == fz {
		aM = dl
		goto P
	}
	m.StepsLeft = b - 1
	kk = Fn14107(m, j+16, T)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = km
P:
	if T != 0 {
		goto bn
	}
	bJ = 0
bo:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+83)))
	if kp == 0 {
		goto bp
	}
bq:
	if bJ != 0 {
		goto br
	}
bs:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+83)))
	if ku != 0 {
		goto bt
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fB = kv + fy*20
bu:
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = ks
	A = y + 1
	B = z
	goto b
bl:
	fx = 0
	m.StepsLeft = b - 1
	kd = Fn14121(m, d, 52, ab, fx, fx)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke == 0 {
		fy = kd
		goto bm
	}
a:
	m.StepsLeft = b
	return
bn:
	fA = 0
	m.StepsLeft = b - 1
	kn = Fn14547(m, aM, T, fA, fA)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	bJ = kn
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn14527(m, l0, bJ, ab)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn13923(m, aM, bJ)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto bs
bt:
	fB = 75670064
	goto bu
bj:
	dm = fC
	goto bk
bg:
	m.StepsLeft = b - 1
	kC = Fn14121(m, d, 70, 1299, aK, ab)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto bh
bi:
	if p == 0 {
		goto f
	}
	kG = *(*int32)(unsafe.Add(a, uint32(D)+364))
	if uint32(kG) <= uint32(p) {
		goto bv
	}
	kH = *(*int32)(unsafe.Add(a, uint32(D)+356))
	if uint32(kH) <= uint32(p) {
		goto bw
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(D)+360))
	if !(uint32(p) < uint32(kJ)) {
		kK = *(*int32)(unsafe.Add(a, uint32(D)+344))
		*(*int32)(unsafe.Add(a, uint32(p))) = kK
		*(*int32)(unsafe.Add(a, uint32(D)+344)) = p
		goto f
	}
bv:
	kL = *(*int32)(unsafe.Add(a, uint32(D)+536))
	if kL != 0 {
		goto bx
	}
	kN = *(*int32)(unsafe.Add(a, _consts[21]))
	if kN != 0 {
		goto by
	}
bz:
	kV = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	m.T0[kV].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto f
bw:
	kI = *(*int32)(unsafe.Add(a, uint32(D)+352))
	*(*int32)(unsafe.Add(a, uint32(p))) = kI
	*(*int32)(unsafe.Add(a, uint32(D)+352)) = p
	goto f
bx:
	m.StepsLeft = b - 1
	Fn13922(m, D, p)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto f
by:
	kO = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	kP = m.T0[kO].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = 75669648
	kS = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = kS - kP
	kT = 75669684
	kU = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = kU - 1
	goto bz
bc:
	m.StepsLeft = b - 1
	k3 = Fn14121(m, d, 51, ab, l9, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	A = y
	B = z
	goto b
ay:
	if l8 == 11 {
		goto bA
	}
	fI = l8
bB:
	bN = bM + 12
	aQ = fI
	fJ = 0
	dq = aP
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN-4)))
	if l11 != 0 {
		goto bD
	}
bE:
	if dq == 0 {
		goto bF
	}
bG:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fM = fL - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fM
	if bO != 0 {
		goto bH
	}
	bP = 0
bI:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+83)))
	if lg == 0 {
		goto bJ
	}
bK:
	if bP != 0 {
		goto bL
	}
bM:
	if aQ == 4 {
		goto bN
	}
	if aQ == 5 {
		goto bO
	}
	as = aQ
bP:
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fQ == 0 {
		goto bQ
	}
	q = fQ
bR:
	if as == 2 {
		goto bS
	}
bT:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+108))
	lv = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if lv <= bR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = bR + 1
	ly = *(*int32)(unsafe.Add(a, uint32(q)+104))
	bS = ly + bR*20
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(bS))) = 1181116006471
	du = bR
bV:
	lz = *(*int32)(unsafe.Add(a, uint32(q)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz)+83)))
	if lA == 0 {
		goto bW
	}
bX:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if fU <= 0 {
		bT = as
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(q)+104))
	lF = 3
	*(*uint16)(unsafe.Add(a, uint32(lE+fU*20-18))) = uint16(lF)
	bT = as
v:
	fV = 0
	fW = fV - fL
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	lH = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	if lG+lH < fV {
		goto bY
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	lK = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(lJ+fW<<2))) = lK
bZ:
	fX = bT
	dv = 1
b0:
	fY = fJ + 1
	lL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fY < lL {
		bN = bN + 16
		aQ = fX
		fJ = fY
		dq = dv
		goto bC
	}
	fZ = dv
	goto az
bA:
	fI = 2
	goto bB
bD:
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fb
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fb
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fb
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = l11
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 8643
	if bO != 0 {
		goto b1
	}
	dr = 0
b2:
	if l7 != 0 {
		goto b3
	}
	fK = dr & 65533
b4:
	if fK&65535 == 0 {
		fX = aQ
		dv = dq
		goto b0
	}
	goto bE
b1:
	m.StepsLeft = b - 1
	la = Fn14107(m, j+16, bO)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	dr = lc
	goto b2
b3:
	fK = dr
	goto b4
bF:
	m.StepsLeft = b - 1
	Fn14542(m, d, l1, l5+1)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto bG
bH:
	fN = 0
	m.StepsLeft = b - 1
	le = Fn14547(m, O, bO, fN, fN)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	bP = le
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn14674(m, l0, bP, fM, 16)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn13923(m, O, bP)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto bM
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+108))
	lj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(lj <= ds) {
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = ds + 1
		lm = *(*int32)(unsafe.Add(a, uint32(d)+104))
		bQ = lm + ds*20
		fP = 0
		*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fP
		*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = fP
		*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = l9
		*(*int64)(unsafe.Add(a, uint32(bQ))) = 9
		bT = 4
		goto v
	}
	fO = 0
	m.StepsLeft = b - 1
	lk = Fn14121(m, d, 9, fO, l9, fO)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	bT = 4
	goto v
bO:
	as = 2
	goto bP
bQ:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if lo == 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	lr = Fn14108(m, l0)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	q = lr
	goto bR
b5:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	lq = lp | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(lq)
	goto b6
bS:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if fR != 0 {
		goto b7
	}
	dt = l0
b8:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+27)))
	lu = lt | 2
	*(*uint16)(unsafe.Add(a, uint32(dt)+27)) = uint16(lu)
	goto bT
b7:
	dt = fR
	goto b8
bU:
	m.StepsLeft = b - 1
	lw = Fn14121(m, q, 71, 275, as, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	du = lw
	goto bV
bW:
	lB = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if du < 0 {
		goto b9
	}
	fT = du
ca:
	m.StepsLeft = b - 1
	Fn14111(m, q, lB+fT*20, ln, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto bX
b9:
	lC = *(*int32)(unsafe.Add(a, uint32(q)+108))
	fT = lC - 1
	goto ca
bY:
	m.StepsLeft = b - 1
	Fn14673(m, bU, d, fW)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto bZ
K:
	m.G0 = jN + 48
	m.StepsLeft = b
	return
aA:
	E = l8
	aT = aR
	F = 0
	au = g
	aU = dw
	goto r
aB:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l12)+20)))
	if f0 != 0 {
		goto cb
	}
	f1 = 4
cc:
	if f0 != 0 {
		goto cd
	}
	f2 = 0
ce:
	E = f1
	aT = aR
	F = f2
	au = g
	aU = dw
	goto r
cb:
	f1 = 6
	goto cc
cd:
	f2 = l12
	goto ce
aD:
	m.StepsLeft = b - 1
	lN = Fn13942(m, O, jP)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	U = lN
	goto aE
aF:
	base.MemoryFill(m, U, int32(0), bV)
	goto aG
aI:
	dy = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	if dy == 0 {
		bZ = at
		goto Q
	}
	dz = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(bX == dz)|base.B2i32(bX == dy) != 0 {
		bY = dz
		dB = bX
		goto R
	}
	gb = dz
	gc = bX
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = gb + 1
	aS = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	if aS == 0 {
		bY = dA
		dB = aS
		goto R
	}
	if aS != dy {
		gb = dA
		gc = aS
		goto cf
	}
	bY = dA
	dB = aS
R:
	gd = ga + bY
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	if lS != 0 {
		bZ = at
		goto Q
	}
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(gd))) = uint8(ge)
	gf = U + at<<3
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(gf))) = dB
	bZ = at + ge
Q:
	gg = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if gg != 0 {
		at = bZ
		bW = gg
		goto aH
	}
	gh = bZ
	goto aJ
aK:
	dC = gi
	b0 = 0
	b1 = gh
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(ga+b0))))
	if lT == 0 {
		goto ch
	}
	gk = b1
ci:
	gl = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	if gl != 0 {
		dC = gl
		b0 = b0 + 1
		b1 = gk
		goto cg
	}
	goto aL
ch:
	gj = U + b1<<3
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(gj))) = dC
	gk = b1 + 1
	goto ci
w:
	g5 = 0
	if base.B2i32(l7 == g5)|aG == g5 {
		goto cj
	}
	cn = 0
	a0 = ac
	a1 = g
	a2 = g
	a3 = g
	co = g
	a4 = g
	a5 = g
x:
	if aU == 0 {
		goto ck
	}
	d4 = 0
	d5 = aT
cl:
	if d5 == 0 {
		goto cm
	}
	a6 = 0
	hv = base.B2i32(l6 != a6)
	d6 = 1
	e = l0
	i = l1
	d7 = l2
	W = l3
	d8 = l4
	cp = l5
	X = l6
	hw = E
	hx = l9
	hy = l10
	cq = aT
	cr = F
	c = d
	d9 = cn
	hz = aw
	h = d5
	G = aw
	hA = j
	n = aG
	a7 = d4
	aB = ad
	cs = a0
	hB = a1
	H = fe
	hC = O
	hD = a2
	nA = au
	ea = a6
	r = a3
	hE = aV
	s = co
	o = a4
	hF = a5
	nB = aU
	hG = a1 + d6
	hH = l0 + 132
	hI = l5 ^ -1
	hJ = l5 + d6
	nC = hv & base.B2i32(aV != a6)
	nD = l6 + d6
	nE = base.B2i32(base.B2i32(l7 == a6)&hv == a6)
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = d7 + a7<<2
	nF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if nF == 0 {
		L = d9
		t = G
		u = cs
		v = r
		N = s
		w = o
		goto c
	}
	if cr == 0 {
		l = d9
		goto S
	}
	aC = cr
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if nG == 0 {
		a8 = aC
		goto T
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if nH == h {
		a8 = aC
		goto T
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if hK != 0 {
		aC = hK
		goto co
	}
	a8 = 0
T:
	if base.B2i32(hB == 0)|base.B2i32(cr != a8) != 0 {
		l = a8
		goto S
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+83)))
	if nJ != 0 {
		goto cp
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hL = nK + hB*20
cq:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = nL
	l = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aj = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aj
	if cs == 0 {
		goto cr
	}
	I = cs
cs:
	hM = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if r != 0 {
		goto ct
	}
cu:
	eb = h + 36
	if hM == 0 {
		ee = eb
		goto U
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ct)))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+108))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nP <= ec {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ec + 1
	nS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cu = nS + ec*20
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = hR
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = hP
	*(*int64)(unsafe.Add(a, uint32(cu))) = 76
cw:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = hI
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	hS = *(*int32)(unsafe.Add(a, uint32(eb)))
	if hS != 0 {
		goto cx
	}
	cv = 0
cy:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+83)))
	if nV == 0 {
		goto cz
	}
cA:
	if cv != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	ee = eb
U:
	cw = *(*int32)(unsafe.Add(a, uint32(ct)))
	J = cw + 1
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(h)+52)))
	if nY == 0 {
		goto cD
	}
	ak = 0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(nZ+ak<<1))))
	switch R - 65534 {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
	}
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+32)))
	if R != n6 {
		goto cH
	}
cG:
	hW = ak + J
	eg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n7 <= eg {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eg + 1
	oa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ba = oa + eg*20
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = hX
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = hW
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ba))) = 83
k:
	ia = ak + 1
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(h)+52)))
	if uint32(ia) < uint32(ib) {
		ak = ia
		goto cE
	}
	on = *(*int32)(unsafe.Add(a, uint32(ct)))
	em = ib
	en = on
cJ:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oo <= eo {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eo + 1
	or = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bc = or + eo*20
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(bc))) = 98
cL:
	ic = base.B2i32(h != n)
	if ic|nE == 0 {
		goto cM
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	if ep == 0 {
		goto cN
	}
	if l != 0 {
		goto cO
	}
	if ep == 11 {
		goto cP
	}
	ij = ep
cQ:
	if hw == 11 {
		goto cR
	}
	ik = hw
cS:
	bd = ik
cT:
	if a7 != 0 {
		goto g
	}
	oD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if oD|ic|base.B2i32(bd != 5) != 0 {
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(hC)+32))
	if bv&8192 == 0 {
		bw = bv
		goto l
	}
	oE = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if oE == 0 {
		goto cU
	}
cV:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if oI&1 != 0 {
		bw = bv
		goto l
	}
	im = 0
	m.StepsLeft = b - 1
	oJ = Fn14630(m, e, i, 129, im, im)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ != 0 {
		goto g
	}
	rC = *(*int64)(unsafe.Add(a, uint32(hC)+32))
	bw = rC
l:
	if base.B2i32(bw&16384 == 0) == 0 {
		goto cW
	}
cX:
	iD = 0
	iE = iD - a9
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	oU = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	if oT+oU < iD {
		goto cY
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(oW+iE<<2))) = oX
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
c:
	if nB == 0 {
		goto cZ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	jB = jA
	eW = jA
	jC = ea
	eX = a7 + 1
c0:
	if eW != 0 {
		cq = jB
		d9 = L
		h = eW
		G = t
		a7 = eX
		cs = u
		ea = jC
		r = v
		s = N
		o = w
		goto cn
	}
	eY = e
	aF = i
	eZ = d7
	c7 = W
	an = cp
	bm = X
	e0 = hy
	f = c
	aa = hz
	bn = t
	e1 = hA
	e2 = n
	e3 = eX
	bo = aB
	e4 = u
	bp = hD
	e5 = v
	e6 = w
	e7 = hF
V:
	if bp != 0 {
		goto c1
	}
c2:
	if e6 == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	q6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if q6 <= e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = e9 + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bq = q9 + e9*20
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = jG
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = jG
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq))) = 17
c4:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if e2 == 0 {
		goto c5
	}
	rl = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if rl <= ao {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ao + 1
	ro = *(*int32)(unsafe.Add(a, uint32(f)+104))
	da = ro + ao*20
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = jI
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = jI
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(da))) = 9
y:
	if bo == 0 {
		goto W
	}
	jJ = bn ^ -1
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(db)+64))
	rq = *(*int32)(unsafe.Add(a, uint32(db)+68))
	if rp+rq < 0 {
		goto c7
	}
	rs = *(*int32)(unsafe.Add(a, uint32(db)+72))
	rt = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(rs+jJ<<2))) = rt
W:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+28)))
	if ru&128 != 0 {
		goto X
	}
	jK = an + 1
	jL = *(*int32)(unsafe.Add(a, uint32(eZ+e3<<2)))
	jM = int32(*(*int16)(unsafe.Add(a, uint32(aF)+36)))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+108))
	rv = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if rv <= fa {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = fa + 1
	ry = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bu = ry + fa*20
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = jM
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = jK
	*(*int32)(unsafe.Add(a, uint32(bu))) = 98
Y:
	if e4 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn14542(m, f, aF, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(e0))) = e5
	jN = e1
	goto K
i:
	aw = 0
	ad = g
	aV = b9
	goto w
m:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b7 = mw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b7
	dV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mx <= dV {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = dV + 1
	mA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b8 = mA + dV*20
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = g3
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = g3
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b8))) = 72
da:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g4 = mB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g4
	aw = g4
	ad = b7
	aV = b6
	goto w
Z:
	if E != 11 {
		b9 = av
		goto i
	}
	gZ = 0
	if base.B2i32(l7 == gZ)|aG == gZ {
		goto db
	}
dc:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g0 == 0 {
		b9 = av
		goto i
	}
	dU = g0
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+54)))
	if mv == 5 {
		b6 = av
		goto m
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if g1 != 0 {
		dU = g1
		goto dd
	}
	b9 = av
	goto i
de:
	if E == 5 {
		b6 = dD
		goto m
	}
	av = dD
	goto Z
aa:
	if E != 5 {
		goto df
	}
dg:
	dT = 0
	if dS != 0 {
		b6 = dT
		goto m
	}
	aw = dT
	ad = g
	aV = dT
	goto w
aM:
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if lU == 0 {
		goto dh
	}
di:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if lY&1 != 0 {
		goto z
	}
	gn = 0
	m.StepsLeft = b - 1
	dD = Fn14630(m, l0, l1, 129, gn, gn)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if dD != 0 {
		goto de
	}
z:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)))
	rA = *(*int64)(unsafe.Add(a, uint32(ma)+32))
	if rA&16384 == 0 {
		goto A
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if mb != 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if gp == 0 {
		goto dj
	}
	gq = gp
	gr = 0
	dF = dE + 1
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = (gr + gq&223) * -1640531535
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if gt != 0 {
		gq = gt
		gr = gs
		dF = dF + 1
		goto dk
	}
	dG = gs
dl:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	if gu != 0 {
		goto dm
	}
	gw = b2 + 60
	gx = b2 - -64
dn:
	gy = 75670044
	gz = *(*int32)(unsafe.Add(a, uint32(gw)))
	if gz == 0 {
		dK = gy
		goto B
	}
	gA = gx
	gB = gz
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(gA)))
	me = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if dG != me {
		goto ab
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	dH = mf
	dI = dE
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if dJ == gC {
		goto dq
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[20]))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[20]))))
	if mg != mh {
		goto ab
	}
dr:
	gD = 1
	dH = dH + gD
	dI = dI + gD
	goto dp
dh:
	lV = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(lW)+28))
	if gm == 0 {
		goto z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(gm)+48))
	if lX == 0 {
		goto z
	}
	goto di
ac:
	dS = base.B2i32(gG != 0)
	goto aa
ad:
	gG = gF
	goto ac
A:
	gF = 0
	goto ad
ds:
	if mj != 0 {
		gF = 1
		goto ad
	}
	goto A
dj:
	dG = 0
	goto dl
dm:
	mc = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	md = base.I32_rem_u_s(dG, mc)
	gv = gu + md<<3
	gw = gv
	gx = gv + 4
	goto dn
B:
	mi = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if mi != 0 {
		goto dt
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto ds
du:
	dK = gy
	goto B
ab:
	gE = gB - 1
	if gE != 0 {
		gA = b3
		gB = gE
		goto do
	}
	goto du
dq:
	if dJ != 0 {
		goto dr
	}
	dK = b3
	goto B
dt:
	gG = 1
	goto ac
ae:
	dS = gY
	goto aa
af:
	gY = gX
	goto ae
s:
	gX = 0
	goto af
dv:
	if mt != 0 {
		gX = 1
		goto af
	}
	goto s
aN:
	dN = 0
	goto aP
aQ:
	mm = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	mn = base.I32_rem_u_s(dN, mm)
	gN = gM + mn<<3
	gO = gN
	gP = gN + 4
	goto aR
t:
	ms = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if ms != 0 {
		goto dw
	}
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto dv
dx:
	dR = gQ
	goto t
L:
	gW = gT - 1
	if gW != 0 {
		gS = b5
		gT = gW
		goto aS
	}
	goto dx
aU:
	if dQ != 0 {
		goto aV
	}
	dR = b5
	goto t
dw:
	gY = 1
	goto ae
df:
	if dS != 0 {
		av = 0
		goto Z
	}
	goto dg
db:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if mu == 5 {
		b6 = av
		goto m
	}
	goto dc
c9:
	g2 = 0
	m.StepsLeft = b - 1
	my = Fn14121(m, d, 72, g2, b7, g2)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto da
cj:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aW = g6 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aW
	if E == 11 {
		goto dy
	}
	dW = E
dz:
	if F == 0 {
		goto dA
	}
	V = F
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(V)))
	if mC == 0 {
		goto ag
	}
	mD = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if mD == 0 {
		goto ag
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if g9 != 0 {
		V = g9
		goto dB
	}
	ax = dW
	ae = 0
	ay = ac
C:
	if F == ae {
		az = ax
		af = ae
		aA = ay
		ag = g
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mG <= ca {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ca + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cb = mJ + ca*20
	jR = 0
	*(*int64)(unsafe.Add(a, uint32(cb)+1)) = jR
	mK = 9
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(mK)
	*(*int64)(unsafe.Add(a, uint32(cb)+9)) = jR
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = 0
	az = ax
	af = ae
	aA = ay
	ag = ca
D:
	hc = 5
	if base.B2i32(E == hc)|base.B2i32(az != hc) != 0 {
		ah = ag
		ai = g
		goto n
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if mL == 0 {
		ah = ag
		ai = g
		goto n
	}
	if ag != 0 {
		goto dD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mM <= dY {
		goto dE
	}
	hd = dY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = hd
	mP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cd = mP + dY*20
	jS = 0
	*(*int64)(unsafe.Add(a, uint32(cd)+1)) = jS
	mQ = 9
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(mQ)
	*(*int64)(unsafe.Add(a, uint32(cd)+9)) = jS
	he = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = he
	ah = he
	ai = hd
n:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if l6 == 0 {
		aY = ce
		goto ah
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mR <= ce {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ce + 1
	mU = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aX = mU + ce*20
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(aX))) = 54
dG:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cf <= 0 {
		aY = cf
		goto ah
	}
	mV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	mW = 144
	*(*uint16)(unsafe.Add(a, uint32(mV+cf*20-18))) = uint16(mW)
	aY = cf
ah:
	mX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if mX <= aY {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aY + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aZ = m0 + aY*20
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 30
dI:
	switch az - 1 {
	case 0, 1, 2:
		hf = az
		goto dJ
	case 3:
		goto ai
	case 4:
		goto dK
	case 5:
		goto dL
	default:
	}
	hf = 2
dJ:
	m.StepsLeft = b - 1
	Fn14837(m, l0, hf, l1)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	P = g
	Q = g
d:
	ho = 0
	hp = ho - g6
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(ci)+64))
	ng = *(*int32)(unsafe.Add(a, uint32(ci)+68))
	if nf+ng < ho {
		goto dM
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	nj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(ni+hp<<2))) = nj
dN:
	if ai != 0 {
		goto dO
	}
	ht = 0
	if base.B2i32(F == ht)|base.B2i32(F == af) == ht {
		goto dP
	}
	cn = af
	a0 = aA
	a1 = ah
	a2 = 0
	a3 = P
	co = g
	a4 = Q
	a5 = g
	goto x
dy:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if g7 == 11 {
		goto dQ
	}
	g8 = g7
dR:
	dW = g8
	goto dz
dQ:
	g8 = 2
	goto dR
dA:
	az = dW
	af = 0
	aA = ac
	ag = g
	goto D
ag:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+20)))
	if mE == 0 {
		goto dS
	}
	ha = 6
	hb = 1
	if ac != 0 {
		ax = ha
		ae = V
		ay = hb
		goto C
	}
	m.StepsLeft = b - 1
	Fn14542(m, d, l1, l5+1)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	ax = ha
	ae = V
	ay = hb
	goto C
dS:
	ax = 4
	ae = V
	ay = ac
	goto C
dC:
	dX = 0
	m.StepsLeft = b - 1
	mH = Fn14121(m, d, 9, dX, dX, dX)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	az = ax
	af = ae
	aA = ay
	ag = mH
	goto D
dD:
	ah = 0
	ai = ag + 1
	goto n
dE:
	cc = 0
	m.StepsLeft = b - 1
	mN = Fn14121(m, d, 9, cc, cc, cc)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	ah = cc
	ai = mN + 1
	goto n
dF:
	m.StepsLeft = b - 1
	mS = Fn14121(m, d, 54, l5, aW, l6)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	mY = Fn14121(m, d, 30, l3, aW, l5)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dI
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nb = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if nb <= d1 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = d1 + 1
	ne = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ch = ne + d1*20
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = hn
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = hn
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = l9
	*(*int64)(unsafe.Add(a, uint32(ch))) = 9
	P = g
	Q = g
	goto d
dL:
	m.StepsLeft = b - 1
	Fn14838(m, l0, F, l1, 0, l3)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto ai
dK:
	if ad != 0 {
		goto dU
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if m7 == 0 {
		goto dV
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hk != 0 {
		goto dW
	}
	hl = l0
dX:
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(hl)+20)) = uint8(m8)
	m.StepsLeft = b - 1
	Fn14652(m, l0, l1, l3, l4, 0, -1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	P = 1
	Q = g
	goto d
dU:
	hg = 1
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hh != 0 {
		goto dY
	}
	hi = l0
dZ:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(hi)+20)) = uint8(dZ)
	m.StepsLeft = b - 1
	Fn14639(m, l0, l1, aV, l3, l4, l5, dZ, 0, 5, dZ, -1)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if m3 <= d0 {
		goto d0
	}
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = d0 + hj
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cg = m6 + d0*20
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(cg))) = 87
	P = hj
	Q = hg
	goto d
dY:
	hi = hh
	goto dZ
d0:
	m.StepsLeft = b - 1
	m4 = Fn14121(m, d, 87, ad, 1, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	P = 1
	Q = hg
	goto d
dV:
	P = 1
	Q = g
	goto d
dW:
	hl = hk
	goto dX
dT:
	hm = 0
	m.StepsLeft = b - 1
	nc = Fn14121(m, d, 9, hm, l9, hm)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	P = g
	Q = g
	goto d
dM:
	m.StepsLeft = b - 1
	Fn14673(m, ci, d, hp)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto dN
dO:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nk = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if nk <= cj {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cj + 1
	nn = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ck = nn + cj*20
	jT = 0
	*(*int64)(unsafe.Add(a, uint32(ck)+1)) = jT
	no = 9
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(no)
	*(*int64)(unsafe.Add(a, uint32(ck)+9)) = jT
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = 0
	hq = cj
d2:
	np = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nq = *(*int32)(unsafe.Add(a, uint32(d)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+83)))
	if nr != 0 {
		goto d3
	}
	ns = *(*int32)(unsafe.Add(a, uint32(d)+104))
	hr = 20
	hs = ns + ai*hr - hr
d4:
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = np
	cn = af
	a0 = aA
	a1 = ah
	a2 = ai
	a3 = P
	co = g
	a4 = Q
	a5 = hq
	goto x
d1:
	d2 = 0
	m.StepsLeft = b - 1
	nl = Fn14121(m, d, 9, d2, d2, d2)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	hq = nl
	goto d2
d3:
	hs = 75670064
	goto d4
dP:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if nt <= cl {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cl + 1
	nw = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cm = nw + cl*20
	jU = 0
	*(*int64)(unsafe.Add(a, uint32(cm)+1)) = jU
	nx = 9
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(nx)
	*(*int64)(unsafe.Add(a, uint32(cm)+9)) = jU
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = 0
	hu = cl
d6:
	cn = af
	a0 = aA
	a1 = ah
	a2 = 0
	a3 = P
	co = hu
	a4 = Q
	a5 = g
	goto x
d5:
	d3 = 0
	m.StepsLeft = b - 1
	nu = Fn14121(m, d, 9, d3, d3, d3)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	hu = nu
	goto d6
ck:
	ny = *(*int32)(unsafe.Add(a, uint32(au)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(au)))
	d4 = ny
	d5 = nz
	goto cl
cm:
	eY = l0
	aF = l1
	eZ = l2
	c7 = l3
	an = l5
	bm = l6
	e0 = l10
	f = d
	aa = aw
	bn = aw
	e1 = j
	e2 = aG
	e3 = d4
	bo = ad
	e4 = a0
	bp = a2
	e5 = a3
	e6 = a4
	e7 = a5
	goto V
cp:
	hL = 75670064
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn14542(m, c, i, hJ)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	I = 1
	goto cs
ct:
	if hM != 0 {
		goto d7
	}
	nN = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if nN == 0 {
		ee = h + 36
		goto U
	}
d7:
	hN = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if hN != 0 {
		goto d8
	}
	hO = e
d9:
	nO = 1
	*(*uint8)(unsafe.Add(a, uint32(hO)+20)) = uint8(nO)
	goto cu
d8:
	hO = hN
	goto d9
cv:
	hQ = 0
	m.StepsLeft = b - 1
	nQ = Fn14121(m, c, 76, hQ, hP, hQ)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto cw
cx:
	hT = 0
	m.StepsLeft = b - 1
	nT = Fn14547(m, ed, hS, hT, hT)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	cv = nT
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn14609(m, e, cv, aj, 16)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn13923(m, ed, cv)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto cC
cD:
	em = 0
	en = cw
	goto cJ
cH:
	cy = base.I32_extend16_s(R)
	if cy < 0 {
		cE = R
		goto E
	}
	ob = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if ob&32 == 0 {
		cE = R
		goto E
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R == 0 {
		goto ea
	}
	cz = 0
	if 4 <= uint32(R) {
		goto eb
	}
	h0 = cz
	h1 = cz
ec:
	ek = eh + h0*12 + 10
	h2 = h1
	h3 = cy & 3
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	h4 = 1
	h5 = int32(uint32(og^-1)>>5)&h4 + h2
	h6 = h3 - h4
	if h6 != 0 {
		ek = ek + 12
		h2 = h5
		h3 = h6
		goto ed
	}
	cD = h5
aj:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(eh+cy*12)+10)))
	if oh&32 == 0 {
		goto ee
	}
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(i)+36)))
	cE = oi + (R - cD)
E:
	h7 = ak + J
	h8 = hJ + base.I32_extend16_s(cE)
	el = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oj <= el {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = el + 1
	om = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bb = om + el*20
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = h9
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = h7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = h8
	*(*int32)(unsafe.Add(a, uint32(bb))) = 82
	goto k
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = hI
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	hU = *(*int32)(unsafe.Add(a, uint32(n0+ak<<4)+8))
	if hU != 0 {
		goto eg
	}
	cx = 0
eh:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+83)))
	if n3 == 0 {
		goto ei
	}
ej:
	if cx != 0 {
		goto ek
	}
el:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto k
eg:
	hV = 0
	m.StepsLeft = b - 1
	n1 = Fn14547(m, ef, hU, hV, hV)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	cx = n1
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn14527(m, e, cx, ak+J)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn13923(m, ef, cx)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto el
cI:
	m.StepsLeft = b - 1
	n8 = Fn14121(m, c, 83, cp, hW, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto k
ea:
	cD = 0
	goto aj
eb:
	hY = cz
	aD = eh + 46
	hZ = cz
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(aD-36))))
	cA = -1
	cB = 5
	cC = 1
	od = int32(*(*uint16)(unsafe.Add(a, uint32(aD-24))))
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(aD-12))))
	of = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	ei = int32(uint32(oc^cA)>>(uint(cB)%32))&cC + hZ + int32(uint32(od^cA)>>(uint(cB)%32))&cC + int32(uint32(oe^cA)>>(uint(cB)%32))&cC + int32(uint32(of^cA)>>(uint(cB)%32))&cC
	ej = hY + 4
	if cy&32764 != ej {
		hY = ej
		aD = aD + 48
		hZ = ei
		goto em
	}
	if R&3 == 0 {
		cD = ei
		goto aj
	}
	h0 = ej
	h1 = ei
	goto ec
ee:
	cE = cD
	goto E
ef:
	m.StepsLeft = b - 1
	ok = Fn14121(m, c, 82, h8, h7, 0)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto k
cK:
	m.StepsLeft = b - 1
	op = Fn14121(m, c, 98, J, em, en)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	goto cL
cM:
	id = 0
	ie = id - a9
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	os = *(*int32)(unsafe.Add(a, uint32(cF)+64))
	ot = *(*int32)(unsafe.Add(a, uint32(cF)+68))
	if !(os+ot < id) {
		ov = *(*int32)(unsafe.Add(a, uint32(cF)+72))
		ow = *(*int32)(unsafe.Add(a, uint32(c)+108))
		*(*int32)(unsafe.Add(a, uint32(ov+ie<<2))) = ow
		L = l
		t = G
		u = I
		v = r
		N = s
		w = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn14673(m, cF, c, ie)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
	goto c
cN:
	ig = 0
	ih = ig - a9
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	oy = *(*int32)(unsafe.Add(a, uint32(cG)+68))
	if !(ox+oy < ig) {
		oA = *(*int32)(unsafe.Add(a, uint32(cG)+72))
		oB = *(*int32)(unsafe.Add(a, uint32(c)+108))
		*(*int32)(unsafe.Add(a, uint32(oA+ih<<2))) = oB
		L = l
		t = G
		u = I
		v = r
		N = s
		w = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn14673(m, cG, c, ih)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
	goto c
cO:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if oC != 0 {
		goto en
	}
	ii = 4
eo:
	bd = ii
	goto cT
en:
	ii = 6
	goto eo
cP:
	ij = 2
	goto cQ
cR:
	ik = ij
	goto cS
g:
	S = d8 + a7
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oY <= cK {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cK + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	be = o1 + cK*20
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = iF
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(be))) = 64794
	ex = cK
eq:
	iG = base.B2i32(h == n)
	if h == n {
		k = J
		goto o
	}
	if H == 1 {
		goto er
	}
	iK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if H <= iK {
		goto es
	}
	iM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iM + H
	k = iM + 1
o:
	if X|base.B2i32(bd == 5) == 0 {
		goto et
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if o5&128 == 0 {
		goto eu
	}
	if h == n {
		goto ak
	}
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if pg == 0 {
		goto ak
	}
	cN = 0
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = -1
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(h)+52)))
	if iP == 0 {
		cO = iO
		goto al
	}
	ph = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(pi+cN<<1))))
	ez = 0
	eA = ph
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	if pk == pj {
		goto ex
	}
	iQ = ez + 1
	if iP != iQ {
		ez = iQ
		eA = eA + 2
		goto ew
	}
	cO = iO
al:
	iR = cN + k
	eB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pl <= eB {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eB + 1
	po = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = po + eB*20
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = iR
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bh))) = 95
ez:
	iS = cN + 1
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if uint32(iS) < uint32(pp) {
		cN = iS
		goto ev
	}
ak:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if X == 0 {
		C = eC
		goto e
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if iT == 0 {
		C = eC
		goto e
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+55)))
	if pq&3 == 2 {
		goto eA
	}
	iU = k
eB:
	Y = 0
	iV = 53
	iW = iT + eC
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+80)))
	pr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(pr+Y<<2)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+201)))
	m.StepsLeft = b - 1
	bi = Fn14170(m, eD, iX, iY, iZ)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	if iZ != 0 {
		eE = bi
		goto am
	}
	if bi != 0 {
		goto eD
	}
eE:
	m.StepsLeft = b - 1
	pu = Fn14460(m, e, iX, bi, iY)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	eE = pu
am:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	pw = base.B2i32(Y == eF-1)
	if Y == eF-1 {
		goto eF
	}
	eG = iV
eG:
	if Y == eF-1 {
		goto eH
	}
	eH = iW
eI:
	px = *(*int32)(unsafe.Add(a, uint32(n)+4))
	K = int32(*(*int16)(unsafe.Add(a, uint32(px+Y<<1))))
	if K < 0 {
		cU = K
		goto F
	}
	py = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if py&32 == 0 {
		cU = K
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if K == 0 {
		goto eJ
	}
	cP = 0
	if 4 <= uint32(K) {
		goto eK
	}
	i2 = cP
	i3 = cP
eL:
	i4 = i2
	eL = eI + i3*12 + 10
	i5 = K & 3
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	i6 = 1
	i7 = int32(uint32(pD^-1)>>5)&i6 + i4
	i8 = i5 - i6
	if i8 != 0 {
		i4 = i7
		eL = eL + 12
		i5 = i8
		goto eM
	}
	cT = i7
an:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eI+K*12)+10)))
	if pE&32 == 0 {
		goto eN
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+36)))
	cU = pF + (K - cT)
F:
	m.StepsLeft = b - 1
	pG = Fn14525(m, c, eG, nD+base.I32_extend16_s(cU), eH, Y+iU, eE, -2)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < eM {
		goto eO
	}
eP:
	i9 = Y + 1
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(n)+50)))
	if uint32(i9) < uint32(pK) {
		Y = i9
		iV = eG
		iW = eH
		goto eC
	}
	C = eM
e:
	switch bd - 1 {
	case 0, 1, 2:
		goto eQ
	case 3:
		cV = C
		goto ao
	default:
	case 5:
		goto eR
	}
	if aB != 0 {
		goto eS
	}
	eN = o
eT:
	if nC != 0 {
		goto eU
	}
	m.StepsLeft = b - 1
	Fn14639(m, e, i, hE, W, d8, k, base.I32_extend16_s(H), 0, 5, iG, S)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
eV:
	al = 1
	am = eN
p:
	if aB != 0 {
		goto eW
	}
	c3 = G
eX:
	js = 0
	jt = js - a9
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	qF = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	if qE+qF < js {
		goto eY
	}
	qH = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	qI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(qH+jt<<2))) = qI
eZ:
	if k == J {
		goto h
	}
	if H == 1 {
		goto e0
	}
	qK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if H <= qK {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
h:
	ju = 0
	if base.B2i32(l == ju)|base.B2i32(s == ju) != 0 {
		L = l
		t = c3
		u = I
		v = al
		N = s
		w = am
		goto c
	}
	jv = l
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(jv)+16))
	if bl == 0 {
		goto G
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if qL == 0 {
		goto G
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if qM == 0 {
		goto G
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+21)))
	if qN != 0 {
		jv = bl
		goto e1
	}
	L = l
	t = c3
	u = I
	v = al
	N = s
	w = am
	goto c
cU:
	oF = *(*int32)(unsafe.Add(a, uint32(e)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+16))
	il = *(*int32)(unsafe.Add(a, uint32(oG)+28))
	if il == 0 {
		bw = bv
		goto l
	}
	oH = *(*int32)(unsafe.Add(a, uint32(il)+48))
	if oH == 0 {
		bw = bv
		goto l
	}
	goto cV
cW:
	oL = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if oL != 0 {
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if in == 0 {
		goto e2
	}
	er = eq + 1
	io = in
	ip = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = (ip + io&223) * -1640531535
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if ir != 0 {
		er = er + 1
		io = ir
		ip = iq
		goto e3
	}
	es = iq
e4:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+60))
	is = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	if is != 0 {
		goto e5
	}
	iu = cH + 60
	iv = cH - -64
e6:
	iw = 75670044
	ix = *(*int32)(unsafe.Add(a, uint32(iu)))
	if ix == 0 {
		ew = iw
		goto H
	}
	iy = iv
	iz = ix
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(iy)))
	oO = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	if es != oO {
		goto ap
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	et = eq
	eu = oP
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if ev == iA {
		goto e9
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[20]))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[20]))))
	if oQ != oR {
		goto ap
	}
fa:
	iB = 1
	et = et + iB
	eu = eu + iB
	goto e8
e2:
	es = 0
	goto e4
e5:
	oM = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	oN = base.I32_rem_u_s(es, oM)
	it = is + oN<<3
	iu = it
	iv = it + 4
	goto e6
H:
	oS = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if oS != 0 {
		goto g
	}
	goto cX
fb:
	ew = iw
	goto H
ap:
	iC = iz - 1
	if iC != 0 {
		iy = cI
		iz = iC
		goto e7
	}
	goto fb
e9:
	if ev != 0 {
		goto fa
	}
	ew = cI
	goto H
cY:
	m.StepsLeft = b - 1
	Fn14673(m, cJ, c, iE)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	L = l
	t = G
	u = I
	v = r
	N = s
	w = o
	goto c
ep:
	m.StepsLeft = b - 1
	oZ = Fn14109(m, c, 26, S, aj, J, iF)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ex = oZ
	goto eq
er:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if iH != 0 {
		iJ = iH - 1
		*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(iJ)
		o3 = *(*int32)(unsafe.Add(a, uint32(hH+iJ&255<<2)))
		k = o3
		goto o
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	iI = o2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iI
	k = iI
	goto o
es:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = iK - H
	iL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iL + H
	k = iL
	goto o
et:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	C = o4
	goto e
eu:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+108))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if o6 <= ey {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ey + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bf = o9 + ey*20
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bf))) = 144
fd:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if X == 0 {
		C = cL
		goto e
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pa <= cL {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cL + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bg = pd + cL*20
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bg))) = 54
ff:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cM <= 0 {
		C = cM
		goto e
	}
	pe = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pf = 144
	*(*uint16)(unsafe.Add(a, uint32(pe+cM*20-18))) = uint16(pf)
	C = cM
	goto e
fc:
	m.StepsLeft = b - 1
	o7 = Fn14121(m, c, 144, S, k, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto fd
fe:
	m.StepsLeft = b - 1
	pb = Fn14121(m, c, 54, k, aj, X)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto ff
ex:
	cO = ez
	goto al
ey:
	m.StepsLeft = b - 1
	pm = Fn14121(m, c, 95, S, cO, iR)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto ez
eA:
	iU = J
	goto eB
eD:
	pt = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if pt != 0 {
		eE = bi
		goto am
	}
	goto eE
eF:
	eG = 54
	goto eG
eH:
	eH = aj
	goto eI
eJ:
	cT = 0
	goto an
eK:
	i0 = cP
	aE = eI + 46
	i1 = cP
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(aE-36))))
	cQ = -1
	cR = 5
	cS = 1
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(aE-24))))
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(aE-12))))
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	eJ = int32(uint32(pz^cQ)>>(uint(cR)%32))&cS + i0 + int32(uint32(pA^cQ)>>(uint(cR)%32))&cS + int32(uint32(pB^cQ)>>(uint(cR)%32))&cS + int32(uint32(pC^cQ)>>(uint(cR)%32))&cS
	eK = i1 + 4
	if K&32764 != eK {
		i0 = eJ
		aE = aE + 48
		i1 = eK
		goto fg
	}
	if K&3 == 0 {
		cT = eJ
		goto an
	}
	i2 = eJ
	i3 = eK
	goto eL
eN:
	cU = cT
	goto F
eO:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pJ = 144
	*(*uint16)(unsafe.Add(a, uint32(pI+eM*20-18))) = uint16(pJ)
	goto eP
ao:
	pO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pO <= cV {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cV + 1
	pR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cW = pR + cV*20
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = jb
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(cW))) = 9
	al = r
	am = o
	goto p
eR:
	m.StepsLeft = b - 1
	Fn14838(m, e, cr, i, h, S)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cV = pN
	goto ao
eQ:
	m.StepsLeft = b - 1
	Fn14753(m, e, bd, h)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	al = r
	am = o
	goto p
fh:
	ja = 0
	m.StepsLeft = b - 1
	pP = Fn14121(m, c, 9, ja, hx, ja)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	al = r
	am = o
	goto p
eS:
	jc = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if jc != 0 {
		goto fi
	}
	jd = e
fj:
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(jd)+20)) = uint8(je)
	eN = o + je
	goto eT
fi:
	jd = jc
	goto fj
eU:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pS <= C {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + 1
	pV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cX = pV + C*20
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(cX))) = 171
fl:
	m.StepsLeft = b - 1
	Fn14639(m, e, i, hE, W, d8, k, base.I32_extend16_s(H), 0, 5, iG, S)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if pX <= eO {
		goto fm
	}
	jh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eO + jh
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cY = p0 + eO*20
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(cY))) = 172
	al = jh
	am = eN
	goto p
fk:
	jf = 0
	m.StepsLeft = b - 1
	pT = Fn14121(m, c, 171, W, jf, jf)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	goto fl
fm:
	jg = 0
	m.StepsLeft = b - 1
	pY = Fn14121(m, c, 172, W, jg, jg)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto eV
eW:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p2 <= eP {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eP + 1
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cZ = p5 + eP*20
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 87
fo:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if p6 <= c0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c0 + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c1 = p9 + c0*20
	jV = 0
	*(*int64)(unsafe.Add(a, uint32(c1)+1)) = jV
	qa = 9
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(qa)
	*(*int64)(unsafe.Add(a, uint32(c1)+9)) = jV
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = 0
	ji = c0
fq:
	jj = G ^ -1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qb = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	qc = *(*int32)(unsafe.Add(a, uint32(c2)+68))
	if qb+qc < 0 {
		goto fr
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	qf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(qe+jj<<2))) = qf
fs:
	jk = C - ex
	qg = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bj = qg - 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bj
	qh = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qh == 0 {
		goto aq
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if qi <= eR {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eR + 1
	ql = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bk = ql + eR*20
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = jl
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = jl
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bk))) = 51
aq:
	if 0 < jk {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	Fn14753(m, e, 2, h)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qB = *(*int32)(unsafe.Add(a, uint32(c)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(qB)+83)))
	if qC != 0 {
		goto fw
	}
	qD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jr = qD + ji*20
fx:
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = qA
	c3 = bj
	goto eX
fn:
	m.StepsLeft = b - 1
	p3 = Fn14121(m, c, 87, aB, 1, 0)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto fo
fp:
	eQ = 0
	m.StepsLeft = b - 1
	p7 = Fn14121(m, c, 9, eQ, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	ji = p7
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn14673(m, c2, c, jj)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto fs
ft:
	m.StepsLeft = b - 1
	qj = Fn14121(m, c, 51, cw, bj, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto aq
fu:
	eS = ex * 20
	jm = jk + 1
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+83)))
	if qn == 0 {
		goto fz
	}
	Z = 75670064
fA:
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(X == 0)&base.B2i32(eT == 144) != 0 {
		goto ar
	}
	qq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[26]))))
	if qs&1 != 0 {
		goto fB
	}
	jn = qr
fC:
	qt = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	qv = int32(*(*int8)(unsafe.Add(a, uint32(Z)+1)))
	m.StepsLeft = b - 1
	qw = Fn14525(m, c, eT, qq, jn, qt, qu, qv)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if jo <= 0 {
		goto ar
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(qy+jo*20-18))) = uint16(qp)
ar:
	jp = 1
	jq = jm - jp
	if jp < jq {
		eS = eS + 20
		jm = jq
		goto fy
	}
	goto fv
fz:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = qo + eS
	goto fA
fB:
	jn = bj
	goto fC
fw:
	jr = 75670064
	goto fx
eY:
	m.StepsLeft = b - 1
	Fn14673(m, c4, c, jt)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto eZ
e0:
	if k == 0 {
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if 7 < uint32(eU) {
		goto h
	}
	qJ = eU + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(qJ)
	*(*int32)(unsafe.Add(a, uint32(hH+eU<<2))) = k
	goto h
fD:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if qO <= eV {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eV + 1
	qR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c5 = qR + eV*20
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = jx
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = jx
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(c5))) = 9
fF:
	qS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qT = *(*int32)(unsafe.Add(a, uint32(c)))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(qT)+83)))
	if qU != 0 {
		goto fG
	}
	qV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jy = qV + s*20
fH:
	*(*int32)(unsafe.Add(a, uint32(jy)+8)) = qS
	L = l
	t = c3
	u = I
	v = al
	N = 0
	w = am
	goto c
G:
	goto fD
fE:
	jw = 0
	m.StepsLeft = b - 1
	qP = Fn14121(m, c, 9, jw, hG, jw)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	goto fF
fG:
	jy = 75670064
	goto fH
cZ:
	c6 = ea + 1
	if !(cq <= c6) {
		jz = nA + c6<<3
		qW = *(*int32)(unsafe.Add(a, uint32(jz)))
		qX = *(*int32)(unsafe.Add(a, uint32(jz)+4))
		jB = cq
		eW = qW
		jC = c6
		eX = qX
		goto c0
	}
	eY = e
	aF = i
	eZ = d7
	c7 = W
	an = cp
	bm = X
	e0 = hy
	f = c
	aa = hz
	bn = t
	e1 = hA
	e2 = n
	e3 = c6
	bo = aB
	e4 = u
	bp = hD
	e5 = v
	e6 = w
	e7 = hF
	goto V
c1:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	qY = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if qY <= e8 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = e8 + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	c8 = q1 + e8*20
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = jE
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = jE
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(c8))) = 9
fJ:
	q2 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	q3 = *(*int32)(unsafe.Add(a, uint32(f)))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(q3)+83)))
	if q4 != 0 {
		goto fK
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	jF = q5 + e7*20
fL:
	*(*int32)(unsafe.Add(a, uint32(jF)+8)) = q2
	goto c2
fI:
	jD = 0
	m.StepsLeft = b - 1
	qZ = Fn14121(m, f, 9, jD, bp, jD)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto fJ
fK:
	jF = 75670064
	goto fL
c3:
	m.StepsLeft = b - 1
	q7 = Fn14121(m, f, 17, bo, bn, 0)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	goto c4
c5:
	if bm == 0 {
		bs = ao
		goto as
	}
	ra = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ra <= ao {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ao + 1
	rd = *(*int32)(unsafe.Add(a, uint32(f)+104))
	br = rd + ao*20
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(br))) = 54
fN:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if c9 <= 0 {
		bs = c9
		goto as
	}
	re = *(*int32)(unsafe.Add(a, uint32(f)+104))
	rf = 144
	*(*uint16)(unsafe.Add(a, uint32(re+c9*20-18))) = uint16(rf)
	bs = c9
as:
	rg = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if rg <= bs {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bs + 1
	rj = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bt = rj + bs*20
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bt))) = 30
fP:
	m.StepsLeft = b - 1
	Fn14837(m, eY, 2, aF)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto y
fM:
	m.StepsLeft = b - 1
	rb = Fn14121(m, f, 54, an, aa, bm)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	goto fN
fO:
	m.StepsLeft = b - 1
	rh = Fn14121(m, f, 30, c7, aa, an)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	goto fP
c6:
	jH = 0
	m.StepsLeft = b - 1
	rm = Fn14121(m, f, 9, jH, aa, jH)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto y
c7:
	m.StepsLeft = b - 1
	Fn14673(m, db, f, jJ)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	goto W
c8:
	m.StepsLeft = b - 1
	rw = Fn14121(m, f, 98, jK, jM, jL)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	goto Y
	goto Y
}
func Fn18106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, gO, nQ, nR, gP, nS, nT, nU, nV, gQ, nW, a4, nX, nY, nZ, gR int32
	var n0, n1, dK, gS, gT, n2, n3, n4, gU, gV, dL, dM, n5, n6, n7, dN int32
	var gW, n8, n9, oa, gX, gY, ob, gZ, W, a5, oc, od, oe, dO, of, og int32
	var oh, oi, oj, ok, g0, ol, om, g1, on, g2, dP, dQ, oo, op, oq, dR int32
	var g3, g4, or, os, ot, ou, ov, ow, ox, oy, oz, g5, oA, oB, g6, oC int32
	var g7, dS, dT, oD, oE, oF, dU, g8, g9, oG, oH, oI, ha, dV, dW, oJ int32
	var oK, oL, dX, hb, oM, oN, oO, A, oP, hc, B, O, oQ, o, q, hd int32
	var oR, he, oS, hf, hg, hh, hi, oT, hj, dY, dZ, d0, oU, hk, hl, oV int32
	var oW, hm, oX, hn, oY, cj, a6, ck, cl, ho, oZ, hp, hq, o0, o1, o2 int32
	var o3, hr, o4, by, p, cm, cn, o5, o6, o7, o8, o9, hs, pa, ht, hu int32
	var hv, hw, bz, pb, aB, C, t, hx, hy, pc, aC, co, d1, hz, hA, d2 int32
	var d3, pd, pe, pf, at, pg, ph, hB, pi, pj, pk, pl, pm, hC, pn, po int32
	var pp, pq, hD, pr, ps, cp, hE, cq, d4, hF, hG, pt, pu, d5, pv, hH int32
	var hI, pw, hJ, px, py, pz, pA, hK, pB, hL, pC, pD, bA, bB, pE, pF int32
	var pG, pH, cr, pI, pJ, pK, hM, pL, pM, pN, pO, pP, hN, pQ, pR, pS int32
	var pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, hO, d6, hP, p4, hQ int32
	var p5, hR, hS, X, ak, hT, cs, P, al, hU, p6, bC, p7, d7, d8, d9 int32
	var p8, p9, qa, a7, qb, qc, qd, qe, hV, qf, qg, qh, qi, ea, qj, hW int32
	var hX, hY, ct, qk, bD, cu, cv, ql, qm, hZ, h0, h1, qn, qo, qp, qq int32
	var aD, cw, h2, h3, qr, eb, ec, qs, qt, qu, cx, h4, qv, h5, h6, au int32
	var av, aE, Q, qw, cy, h7, qx, R, h8, qy, a8, h9, qz, ed, ia, ee int32
	var ib, ic, cz, cA, ef, qA, qB, qC, cB, id, bE, eg, eh, qD, qE, qF int32
	var aF, qG, qH, qI, qJ, qK, qL, qM, qN, ei, ie, ig, qO, ej, ih, cC int32
	var ek, ii, ij, qP, qQ, el, qR, ik, il, cD, em, qS, qT, qU, cE, cF int32
	var en, qV, qW, qX, qY, im, qZ, in, q0, q1, q2, q3, eo, bF, ep, q4 int32
	var q5, q6, eq, q7, q8, io, q9, ra, rb, ip, rc, rd, re, rf, am, rg int32
	var rh, iq, ri, cG, ir, is, it, iu, iv, iw, ix, iy, rj, c, S, Y int32
	var Z, aa, ab, g, ac, iz, rk, a9, rl, iA, rm, rn, cH, iB, an, f int32
	var er, bG, cI, es, et, ro, rp, rq, e, rr, rs, rt, iC, ru, rv, rw int32
	var rx, iD, ry, rz, rA, iE, rB, rC, ba, iF, rD, iG, cJ, rE, iH, rF int32
	var bH, bb, rG, rH, eu, ev, rI, rJ, rK, ew, iI, iJ, rL, rM, rN, ex int32
	var ey, rO, rP, rQ, ez, iK, iL, rR, rS, rT, rU, rV, eA, eB, rW, rX int32
	var rY, eC, iM, iN, rZ, r0, r1, eD, r2, r3, r4, ad, aG, eE, r5, r6 int32
	var r7, r8, iO, iP, eF, eG, r9, sa, sb, eH, iQ, iR, sc, sd, se, sf int32
	var eI, eJ, sg, sh, si, eK, iS, iT, sj, sk, sl, sm, sn, so, sp, iU int32
	var sq, sr, ss, st, iV, su, sv, sw, iW, iX, sx, sy, sz, sA, eL, iY int32
	var sB, sC, sD, sE, iZ, sF, sG, sH, i0, sI, i1, i2, i3, i4, i5, sJ int32
	var sK, sL, sM, sN, sO, i6, sP, i7, i8, i9, ja, jb, sQ, sR, sS, jc int32
	var sT, jd, je, jf, jg, sU, sV, jh, sW, sX, sY, eM, sZ, ji, jj, s0 int32
	var s1, s2, jk, jl, s3, s4, jm, jn, jo, jp, s5, eN, jq, s6, s7, s8 int32
	var s9, ta, jr, tb, tc, td, te, tf, js, tg, th, ti, tj, tk, jt, tl int32
	var ju, tm, tn, to, tp, tq, jv, tr, ts, tt, jw, tu, jx, jy, tv, tw int32
	var tx, ty, jz, tz, tA, tB, tC, tD, tE, tF, tG, eO, eP, tH, tI, tJ int32
	var eQ, jA, jB, tK, tL, tM, jC, jD, tN, tO, tP, tQ, jE, jF, jG, eR int32
	var jH, tR, tS, tT, tU, eS, jI, jJ, jK, jL, tV, cK, tW, tX, eT, w int32
	var eU, eV, tY, tZ, t0, ae, jM, t1, t2, eW, jN, jO, t3, t4, t5, eX int32
	var eY, t6, t7, t8, eZ, jP, jQ, t9, ua, ub, uc, e0, jR, jS, ud, ue int32
	var uf, ug, uh, jT, jU, ui, e1, e2, uj, uk, ul, e3, jV, jW, um, un int32
	var uo, jX, up, uq, ur, us, ut, uu, jY, uv, jZ, uw, ux, uy, j0, uz int32
	var e4, e5, e6, uA, uB, uC, e7, uD, uE, uF, j1, uG, uH, uI, uJ, e8 int32
	var j2, uK, e9, x, bc, bd, fa, aw, fb, uL, uM, uN, aH, j3, j4, fc int32
	var cL, T, uO, j5, j6, j7, cM, uP, j8, j9, ka, kb, uQ, kc, kd, ke int32
	var kf, D, uR, uS, uT, uU, kg, kh, uV, fd, uW, uX, uY, uZ, ki, kj int32
	var u0, aI, u1, u2, u3, kk, u4, kl, u5, u6, bI, cN, fe, km, u7, u8 int32
	var u9, kn, va, vb, ff, ko, vc, kp, kq, cO, cP, vd, kr, ve, vf, vg int32
	var vh, ks, kt, vi, vj, cQ, ku, vk, vl, vm, kv, vn, fg, af, fh, kw int32
	var ax, kx, fi, fj, bJ, fk, vo, vp, vq, fl, aJ, vr, ay, ao, vs, ky int32
	var kz, kA, fm, fn, kB, vt, fo, kC, fp, fq, fr, fs, kD, vu, ft, kE int32
	var vv, fu, kF, fv, fw, fx, kG, vw, vx, kH, kI, kJ, kK, kL, vy, kM int32
	var bK, vz, vA, vB, vC, vD, kN, fy, vE, fz, vF, kO, vG, kP, vH, kQ int32
	var bL, fA, fB, vI, vJ, vK, fC, kR, vL, kS, kT, kU, vM, kV, ag, vN int32
	var kW, ah, vO, vP, kX, bM, fD, vQ, vR, vS, fE, vT, kY, vU, kZ, vV int32
	var vW, vX, E, bN, k0, k1, vY, bO, vZ, v0, v1, v2, k2, fF, v3, k3 int32
	var fG, v4, fH, v, cR, v5, k4, u, cS, v6, k5, cT, fI, cU, v7, k6 int32
	var cV, fJ, cW, v8, fK, cX, fL, cY, v9, k7, k8, aK, aL, bP, k9, wa int32
	var cZ, fM, wb, la, lb, lc, ld, fN, le, fO, be, bf, c0, lf, wc, lg int32
	var lh, li, fP, fQ, lj, lk, bg, ll, bQ, lm, ln, lo, wd, lp, lq, we int32
	var wf, lr, wg, wh, ls, wi, bR, c1, lt, wj, wk, wl, c2, fR, fS, c3 int32
	var d, ai, y, fT, wm, lu, wn, lv, z, wo, lw, wp, fU, wq, wr, ws int32
	var bh, bS, wt, wu, wv, ww, wx, wy, lx, wz, ly, wA, fV, fW, wB, wC int32
	var c4, c5, fX, wD, wE, c6, c7, fY, wF, lz, fZ, aM, bT, bU, U, aN int32
	var f0, wG, wH, wI, s, lA, f1, lB, lC, wJ, lD, wK, wL, wM, wN, wO int32
	var wP, wQ, lE, lF, lG, wR, lH, wS, lI, lJ, lK, wT, lL, wU, lM, wV int32
	var lN, bi, f2, bV, bW, V, wW, bX, f3, lO, wX, f4, f5, c8, wY, lP int32
	var lQ, wZ, w0, lR, lS, w1, c9, da, w2, lT, lU, w3, w4, lV, lW, w5 int32
	var lX, w6, lY, lZ, w7, l1, w8, aO, l2, w9, l3, l4, xa, db, f6, dc int32
	var l5, l6, xb, l7, xc, f7, xd, l8, l9, ma, mb, xe, mc, xf, xg, xh int32
	var md, bj, bY, aj, bk, bZ, bl, xi, b0, f8, me, xj, f9, ga, dd, xk int32
	var mf, mg, xl, xm, mh, mi, xn, de, df, xo, mj, mk, xp, xq, ml, mm int32
	var xr, mn, xs, mo, mp, xt, mq, xu, aP, xv, xw, mr, xx, gb, xy, ms int32
	var xz, aQ, bm, bn, bo, bp, gc, xA, mt, mu, b1, dg, gd, dh, mv, xB int32
	var mw, xC, mx, xD, xE, ge, di, my, mz, mA, xF, xG, xH, F, bq, gf int32
	var gg, xI, mB, xJ, ap, xK, mC, mD, xL, gh, xM, xN, xO, b2, br, xP int32
	var mE, xQ, xR, xS, mF, xT, dj, xU, xV, xW, mG, xX, xY, gi, xZ, mH int32
	var k, b3, n, aq, G, gj, x0, x1, x2, H, x3, x4, mI, x5, x6, x7 int32
	var dk, x8, mJ, dl, b4, gk, x9, ya, yb, dm, yc, yd, ye, yf, mK, yg int32
	var mL, yh, yi, yj, mM, yk, yl, ym, yn, mN, bs, gl, yo, yp, yq, bt int32
	var yr, gm, ys, gn, gp, yt, yu, yv, bu, yw, yx, mO, yy, yz, yA, mP int32
	var mQ, yB, yC, yD, mR, yE, mS, yF, ar, as, gq, yG, yH, mT, mU, mV int32
	var r, gr, b5, aR, mW, yI, mX, b6, gs, gt, yJ, yK, yL, az, bv, aS int32
	var yM, b7, dn, mY, yN, mZ, yO, m0, m1, yP, yQ, yR, do, m2, dp, dq int32
	var m3, yS, yT, yU, b8, dr, m4, yV, m5, yW, m6, m7, yX, yY, yZ, ds int32
	var m8, y0, dt, du, m9, y1, y2, gu, gv, na, nb, y3, y4, y5, b9, nc int32
	var aT, y6, nd, bw, gw, y7, y8, y9, aA, aU, ca, aV, za, cb, dv, ne int32
	var zb, nf, zc, ng, nh, zd, ze, zf, dw, ni, dx, dy, nj, zg, zh, zi int32
	var cc, dz, nk, zj, nl, zk, nm, nn, zl, zm, zn, dA, no, zo, dB, dC int32
	var np, zp, zq, gx, gy, nq, nr, zr, zs, zt, cd, ns, aW, gz, gA, gB int32
	var nt, nu, nv, gC, nw, gD, dD, gE, gF, nx, ny, nz, gG, nA, gH, nB int32
	var nC, zu, nD, nE, zv, nF, ce, zw, zx, nG, zy, zz, zA, nH, zB, nI int32
	var gI, zC, nJ, I, cf, aX, nK, bx, gJ, zD, nL, gK, cg, gL, gM, zE int32
	var zF, zG, ch, zH, zI, zJ, zK, zL, zM, zN, zO, zP, nM, nN, zQ, nO int32
	var J, K, L, N, zR, zS, dE, dF, dG, zT, aY, aZ, a0, a1, dH, dI int32
	var zU, zV, zW, zX, zY, h, i, j, gN, ci, a2, a3, zZ, dJ int32
	var nP, z0, z1 int64
	_, _, _ = p2, ud, zw
	l = 0
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gO == l {
		goto bT
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if nT != 0 {
		goto bU
	}
	a4 = l0 + 80
	m.StepsLeft = b - 1
	nX = Fn18045(m, a4, gO, 1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	gR = Fn18050(m, nZ)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(n1)+36))
	if dK <= 0 {
		goto ak
	}
	if gR != 0 {
		goto bW
	}
bX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gV == gU {
		goto bY
	}
	gW = gV
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = gW
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	n9 = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if n9 == 0 {
		dJ = l
		goto O
	}
ak:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if gX == 0 {
		goto z
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gY == 0 {
		goto b0
	}
	ob = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = ob
b1:
	if gZ <= 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	oc = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	m.StepsLeft = b - 1
	Fn18212(m, oc)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dO = Fn18107(m, l0, oe, 0)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if dO == 0 {
		goto b2
	}
b3:
	oi = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	oj = Fn18108(m, oi)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	if oj == 0 {
		goto b4
	}
	if 0 < dO {
		goto b5
	}
	if dO < 0 {
		goto b6
	}
	g5 = 0
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+20))
	m.StepsLeft = b - 1
	g6 = Fn18053(m, g5, W, g5, oB)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if g6 != 0 {
		goto b7
	}
b8:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ha
	if W == ha {
		goto b9
	}
	hb = W
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 65
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = hb
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	oN = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	gN = l0
	ci = oN
al:
	if 0 < ci {
		dJ = ci
		goto O
	}
	a2 = gN
	a3 = ci
t:
	zZ = *(*int32)(unsafe.Add(a, uint32(a2)+96))
	if zZ != 0 {
		dJ = a3
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+96)) = 1
	dJ = a3
O:
	m.StepsLeft = b
	return dJ
bT:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8950038)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	gP = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 105, gP, gP)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 69
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
bU:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8950038)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	gQ = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786689, gQ, gQ)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 69
	m.StepsLeft = b
	return -1
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 17
	m.StepsLeft = b
	return -1
bW:
	gS = 5
	if uint32(gS) <= uint32(dK) {
		goto cb
	}
	gT = dK
cc:
	n2 = *(*int32)(unsafe.Add(a, uint32(gT<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	n3 = Fn16617(m, gR)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if n2 <= n3 {
		goto ak
	}
	goto bX
cb:
	gT = gS
	goto cc
bY:
	dL = *(*int32)(unsafe.Add(a, uint32(a4)))
	dM = 0
	if base.B2i32(dL == dM)|0 != 0 {
		dN = dM
		goto am
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if n5 <= dM {
		dN = 0
		goto am
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+0)))
	dN = n7
am:
	gW = dN
	goto bZ
z:
	A = 0
	oP = m.G0
	hc = 16
	B = oP - hc
	m.G0 = B
	O = 1
	oQ = m.G0
	o = oQ - hc
	m.G0 = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hd == A {
		goto cd
	}
	oR = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = oR
ce:
	if he != 1 {
		am = l
		goto f
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if oS != 1 {
		am = l
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hg = 0
	hh = base.B2i32(hf != hg)
	if q == hg {
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if hi&3 != 0 {
		goto an
	}
	if hi&12 != 0 {
		goto cf
	}
an:
	if hf != 0 {
		goto cg
	}
ch:
	dY = 1
	dZ = hh | 2
ci:
	m.StepsLeft = b - 1
	d0 = Fn17702(m, 0)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if d0 == 0 {
		goto ao
	}
	if q == 0 {
		by = dZ
		p = d0
		cm = l
		cn = dY
		goto A
	}
	cj = dZ
	a6 = d0
	ck = l
	cl = dY
cj:
	ho = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ho == 0 {
		goto ck
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = oZ
cl:
	if hp <= 0 {
		by = cj
		p = a6
		cm = ck
		cn = cl
		goto A
	}
	hq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hq == 0 {
		by = cj
		p = a6
		cm = ck
		cn = cl
		goto A
	}
	m.StepsLeft = b - 1
	o0 = Fn18047(m, a6, hq)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if o0 != 0 {
		by = cj
		p = a6
		cm = ck
		cn = cl
		goto A
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8607229)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524299, hr, hr)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	cG = a6
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 17
	ir = l0
	is = l
	it = cG
	iu = A
	iv = o
	iw = O
	ix = B
	iy = l
cm:
	m.StepsLeft = b - 1
	Fn15244(m, it)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	c = ir
	S = -1
	Y = is
	Z = iu
	aa = iv
	ab = iw
	g = ix
	ac = iy
g:
	m.G0 = aa + 16
	if S <= 0 {
		h = c
		i = S
		j = g
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if iz == 0 {
		goto cn
	}
	rk = *(*int32)(unsafe.Add(a, uint32(iz)))
	a9 = rk
co:
	rl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if rl == 0 {
		goto cp
	}
	cH = 6
	iB = ab
cq:
	an = c + 92
	if 0 < a9 {
		goto cr
	}
cs:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if jL == 0 {
		goto ct
	}
	tV = *(*int32)(unsafe.Add(a, uint32(jL)))
	cK = tV
cu:
	tW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+36))
	eT = 0
	if base.B2i32(tX <= eT)|base.B2i32(cK <= eT) == eT {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	up = Fn18109(m, c)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	if up == 0 {
		goto cx
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	us = Fn18108(m, ur)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	if us == 0 {
		goto cy
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	jY = m.T0[uu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	if jY <= 0 {
		h = c
		i = jY
		j = g
		goto b
	}
	jZ = 0
	uw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ux = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+20))
	m.StepsLeft = b - 1
	j0 = Fn18053(m, an, jZ, uw, uy)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if j0 != 0 {
		goto cz
	}
cA:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j1 != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	uI = Fn18128(m, c)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	e8 = uI
cC:
	if e8 <= 0 {
		h = c
		i = e8
		j = g
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if j2 == 0 {
		goto cD
	}
	uK = *(*int32)(unsafe.Add(a, uint32(j2)))
	e9 = uK
cE:
	if 0 < e9 {
		goto cF
	}
	d = c
	ai = g
cG:
	y = 0
	fT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if fT == y {
		goto ap
	}
	if fT == 0 {
		goto cH
	}
	wm = *(*int32)(unsafe.Add(a, uint32(fT)))
	lu = wm
cI:
	if lu == 0 {
		goto ap
	}
	wn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if wn != 0 {
		goto cJ
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	gf = 0
cK:
	if gf <= 0 {
		h = d
		i = gf
		j = ai
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if gg == 0 {
		goto aq
	}
	if gg == 0 {
		goto cL
	}
	xI = *(*int32)(unsafe.Add(a, uint32(gg)))
	mB = xI
cM:
	if mB == 0 {
		goto aq
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if xJ != 0 {
		goto cN
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	a1 = d
	dH = ai
	dI = 0
cO:
	if dI <= 0 {
		h = a1
		i = dI
		j = dH
		goto b
	}
	zU = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(zU)+20)))
	if zV&128 == 0 {
		h = a1
		i = dI
		j = dH
		goto b
	}
	zW = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	m.StepsLeft = b - 1
	zX = m.T0[zW].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	b = m.StepsLeft
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	h = a1
	i = zX
	j = dH
b:
	m.G0 = j + 16
	gN = h
	ci = i
	goto al
b0:
	gZ = -1
	goto b1
b2:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+20)))
	if og&5 != 0 {
		goto z
	}
	oh = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if 0 <= oh {
		goto z
	}
	goto b3
b4:
	a2 = l0
	a3 = -1
	goto t
b5:
	g0 = 0
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+20))
	m.StepsLeft = b - 1
	g1 = Fn18053(m, g0, W, g0, om)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if g1 != 0 {
		goto cP
	}
cQ:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+32)))
	if ou&1 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	ov = Fn18109(m, l0)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	if ov != 0 {
		goto ar
	}
	a2 = l0
	a3 = 0
	goto t
cP:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g2
	if W == g2 {
		goto cR
	}
	g3 = W
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g3
	g4 = 0
	or = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	os = m.T0[or].(func(*base.Module, int32, int32) int32)(m, g4, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os == 0 {
		a2 = l0
		a3 = g4
		goto t
	}
	goto cQ
cR:
	dP = *(*int32)(unsafe.Add(a, uint32(a4)))
	dQ = 0
	if base.B2i32(dP == dQ)|0 != 0 {
		dR = dQ
		goto as
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if oo <= dQ {
		dR = 0
		goto as
	}
	op = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(op+0)))
	dR = oq
as:
	g3 = dR
	goto cS
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	oy = m.T0[ox].(func(*base.Module, int32, int32) int32)(m, 1, l0)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	gN = l0
	ci = oy
	goto al
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = 73014444032
	a2 = l0
	a3 = -1
	goto t
b7:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g7
	if W == g7 {
		goto cT
	}
	g8 = W
cU:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g6
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g8
	g9 = 0
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	oH = m.T0[oG].(func(*base.Module, int32, int32) int32)(m, g9, l0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH == 0 {
		a2 = l0
		a3 = g9
		goto t
	}
	goto b8
cT:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	dT = 0
	if base.B2i32(dS == dT)|0 != 0 {
		dU = dT
		goto at
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dS)))
	if oD <= dT {
		dU = 0
		goto at
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+0)))
	dU = oF
at:
	g8 = dU
	goto cU
b9:
	dV = *(*int32)(unsafe.Add(a, uint32(a4)))
	dW = 0
	if base.B2i32(dV == dW)|0 != 0 {
		dX = dW
		goto au
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if oJ <= dW {
		dX = 0
		goto au
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(oK+0)))
	dX = oL
au:
	hb = dX
	goto ca
f:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8607229)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	iq = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 786691, iq, iq)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
	ir = l0
	is = l
	it = am
	iu = A
	iv = o
	iw = O
	ix = B
	iy = l
	goto cm
cd:
	he = -1
	goto ce
A:
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	o6 = Fn18047(m, p, o5)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if o6 == 0 {
		goto cV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+32))
	if 1073741824 <= hu {
		goto cW
	}
	hw = hu
cX:
	bz = hw + 1
	if by == 0 {
		goto cY
	}
	aB = 3
	C = by
	t = l
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hy == hx {
		goto cZ
	}
	pc = *(*int32)(unsafe.Add(a, uint32(hy)))
	aC = pc
c0:
	co = aC - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = co
	if C&2 == 0 {
		cs = aB
		P = C
		al = t
		goto av
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hz = C & 4
	if hz != 0 {
		goto c1
	}
	hA = aC
c2:
	d2 = hA - 1
	d3 = 0
	if base.B2i32(d1 == d3)|base.B2i32(d2 < d3) != 0 {
		at = d3
		goto aw
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d1)))
	if pd <= d2 {
		at = 0
		goto aw
	}
	pe = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+d2<<2)))
	at = pf
aw:
	if bz < aC {
		X = aB
		ak = C
		goto R
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	hB = m.T0[ph].(func(*base.Module, int32, int32, int32) int32)(m, o+12, l0, at)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = pg
	if hB < 0 {
		goto c3
	}
	if hB == 0 {
		X = aB
		ak = C
		goto R
	}
	m.StepsLeft = b - 1
	pj = Fn18050(m, at)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	po = Fn17943(m, at)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if po == 0 {
		goto ax
	}
	pq = *(*int32)(unsafe.Add(a, uint32(at)+132))
	hD = int32(uint32(pq)>>13) & 1
	if hz != 0 {
		goto c5
	}
	if hD != 0 {
		goto c6
	}
	bA = C
	bB = aC
B:
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	pF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	pG = Fn17710(m, pE, pF)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if pG == 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	pM = Fn18050(m, cr)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if pM == 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	pR = Fn17943(m, cr)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR == 0 {
		am = p
		goto f
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+133)))
	hO = bA
	d6 = bB
	hP = int32(uint32(pT&32) >> 5)
c9:
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d6 < p4 {
		am = p
		goto f
	}
	m.StepsLeft = b - 1
	hQ = Fn18133(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if hQ != 3 {
		Q = hQ
		goto i
	}
	hR = hO & -2
	hS = 3
	if hP == 0 {
		au = hS
		av = hR
		aE = t
		goto m
	}
	X = hS
	ak = hR
R:
	if ak&1 != 0 {
		cs = X
		P = ak
		al = t
		goto av
	}
	if ak&4 != 0 {
		goto da
	}
	if cn != 0 {
		Q = X
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if hT < 2 {
		Q = X
		goto i
	}
	cs = X
	P = ak | 4
	al = hT - 1
av:
	if P&1 == 0 {
		au = cs
		av = P
		aE = al
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hU == 0 {
		goto db
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(hU)))
	bC = p6
dc:
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bC != p7 {
		am = p
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d8 = bC - 1
	d9 = 0
	if base.B2i32(d7 == d9)|base.B2i32(d8 < d9) != 0 {
		a7 = d9
		goto ay
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if p8 <= d8 {
		a7 = 0
		goto ay
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(p9+d8<<2)))
	a7 = qa
ay:
	m.StepsLeft = b - 1
	qb = Fn18050(m, a7)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	if qb == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	qg = Fn17943(m, a7)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if qg == 0 {
		goto az
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+133)))
	if qi&32|base.B2i32(bz < bC) != 0 {
		goto aA
	}
de:
	m.StepsLeft = b - 1
	ea = Fn18113(m, l0, 1, p, a7)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ea
	if ea != 0 {
		goto df
	}
aA:
	hW = P & -2
	if cm != 0 {
		goto dg
	}
	hX = hW | 2
dh:
	au = cs
	av = hX
	aE = al
m:
	if av != 0 {
		aB = au
		C = av
		t = aE
		goto Q
	}
	Q = au
i:
	m.StepsLeft = b - 1
	Fn15244(m, p)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	if Q < 0 {
		c = l0
		S = Q
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
	cy = Q
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h7 == 0 {
		goto dj
	}
	qx = *(*int32)(unsafe.Add(a, uint32(h7)))
	R = qx
dk:
	if bz < R {
		cE = cy
		goto aB
	}
	h8 = 0
	if base.B2i32(q == h8)|base.B2i32(cy != 3) == h8 {
		goto dl
	}
	em = cy
dm:
	if em != 3 {
		cE = em
		goto aB
	}
dn:
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R != qS {
		goto do
	}
	m.StepsLeft = b - 1
	qT = Fn18133(m, l0, R)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	cE = qT
aB:
	switch cE - 1 {
	case 0:
		c = l0
		S = cE
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	case 1:
		goto dp
	default:
	}
do:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cF) <= 14 {
		goto dq
	}
dr:
	m.StepsLeft = b - 1
	qV = Fn18115(m, l0, R-1, cF)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	c = l0
	S = qV
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
ao:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	hm = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, hm, 8607229)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	hn = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524303, hn, hn)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	cG = hm
	goto P
cf:
	hk = 1
	m.StepsLeft = b - 1
	hl = Fn17702(m, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if hl != 0 {
		cj = hh
		a6 = hl
		ck = hk
		cl = hk
		goto cj
	}
	goto ao
ds:
	dY = int32(uint32(hj&1048576) >> 20)
	dZ = 1
	goto ci
cg:
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(oT)+20))
	if hj&32768 == 0 {
		goto ds
	}
	goto ch
ck:
	hp = -1
	goto cl
cV:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8607229)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	hs = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524299, hs, hs)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	cG = p
	goto P
cW:
	hv = 1073741823
	*(*int32)(unsafe.Add(a, uint32(ht)+32)) = hv
	hw = hv
	goto cX
ax:
	re = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn18212(m, re)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	am = p
	goto f
cY:
	m.StepsLeft = b - 1
	Fn15244(m, p)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	cy = 3
	goto di
cZ:
	aC = -1
	goto c0
c1:
	hA = t
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 70
	Q = -1
	goto i
c4:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8792189)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	hC = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 108, hC, hC)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto ax
c6:
	pU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	pV = Fn18044(m, at, pU)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if pV != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn18212(m, at)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = co
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p2 = Fn17716(m, p0, co, p1)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	hO = C
	d6 = co
	hP = 1
	goto c9
c5:
	if base.B2i32(t <= 0)|base.B2i32(aC <= t)|hD != 0 {
		goto du
	}
	cp = C & -5
	hE = aC
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d4 = 0
	if cq == d4 {
		d5 = d4
		goto aC
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if hF == 0 {
		d5 = d4
		goto aC
	}
	hG = hF - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hG
	pt = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(pt+hG<<2)))
	d5 = pu
aC:
	m.StepsLeft = b - 1
	Fn18212(m, d5)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	hH = hE - 1
	if uint32(t) < uint32(hH) {
		hE = hH
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = t
	if q == 0 {
		bA = cp
		bB = t
		goto B
	}
	hI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if hI == 0 {
		goto dw
	}
	pw = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = pw
dx:
	if hJ <= 0 {
		goto aD
	}
	px = *(*int32)(unsafe.Add(a, uint32(q)+24))
	py = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if px < py {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -1
	pz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn18212(m, pz)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
aD:
	hK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if hK == 0 {
		goto dy
	}
	pB = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = pB
dz:
	if hL <= 0 {
		bA = cp
		bB = t
		goto B
	}
	pC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if pC < pD {
		bA = cp
		bB = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = -1
	bA = cp
	bB = t
	goto B
du:
	pr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn18212(m, pr)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	am = p
	goto f
dw:
	hJ = -1
	goto dx
dy:
	hL = -1
	goto dz
c7:
	m.StepsLeft = b - 1
	Fn18212(m, cr)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8607229)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	hM = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524303, hM, hM)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	cG = p
	goto P
c8:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8792189)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	hN = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 108, hN, hN)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	am = p
	goto f
dt:
	pX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn18212(m, pX)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	X = aB
	ak = C
	goto R
da:
	if t <= 1 {
		Q = X
		goto i
	}
	if ak != 0 {
		aB = X
		C = ak
		t = t - 1
		goto Q
	}
	Q = X
	goto i
db:
	bC = -1
	goto dc
df:
	hY = 0
	if p == hY {
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if ct <= 0 {
		goto S
	}
	qk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = qk
	cu = ct<<2 - 4
	cv = hY
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ea == ql {
		goto dB
	}
	h0 = 4
	h1 = cv + 1
	if ct != h1 {
		bD = bD + h0
		cu = cu - h0
		cv = h1
		goto dA
	}
S:
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	qo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	qp = Fn18046(m, qn, qo, 1)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if qp == 0 {
		am = p
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aD + 1
	cw = 3
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h3 = 0
	if base.B2i32(h2 == h3)|base.B2i32(aD == h3) != 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	qr = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	if qr&5 == 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ec = 0
	if base.B2i32(eb == ec)|base.B2i32(aD < ec) != 0 {
		cx = ec
		goto aE
	}
	qs = *(*int32)(unsafe.Add(a, uint32(eb)))
	if qs <= aD {
		cx = 0
		goto aE
	}
	qt = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	qu = *(*int32)(unsafe.Add(a, uint32(qt+aD<<2)))
	cx = qu
aE:
	if cx == 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	m.StepsLeft = b - 1
	h4 = Fn18107(m, l0, cx, aD)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if h4 < 0 {
		goto dC
	}
	if h4 == 0 {
		au = cw
		av = P
		aE = al
		goto m
	}
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aD - h6
	Q = h6
	goto i
az:
	if bz < bC {
		goto aA
	}
	goto de
dd:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8792189)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	hV = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 108, hV, hV)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto az
dg:
	hX = hW
	goto dh
dB:
	if cv != ct-1 {
		goto dD
	}
	hZ = cv
dE:
	*(*int32)(unsafe.Add(a, uint32(p))) = hZ
	goto S
dD:
	if cu != 0 {
		goto dF
	}
dG:
	qm = *(*int32)(unsafe.Add(a, uint32(p)))
	hZ = qm - 1
	goto dE
dF:
	base.MemoryCopy(m, bD, bD+4, cu)
	goto dG
dC:
	h5 = -1
	if P != 0 {
		aB = h5
		C = P
		t = al
		goto Q
	}
	Q = h5
	goto i
dj:
	R = -1
	goto dk
dl:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	if qy&4 == 0 {
		goto dn
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if h9 == 0 {
		goto dH
	}
	qz = *(*int32)(unsafe.Add(a, uint32(h9)))
	ed = qz
dI:
	ia = 3
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ib = 1
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ic <= ib {
		goto dJ
	}
	cz = ic
dK:
	cA = cz - 1
	ef = 0
	if base.B2i32(ee == ef)|base.B2i32(cA < ef) != 0 {
		cB = ef
		goto aF
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qA <= cA {
		cB = 0
		goto aF
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(qB+cA<<2)))
	cB = qC
aF:
	id = 0
	if base.B2i32(cB == id)|base.B2i32(ed <= id) != 0 {
		cD = ia
		goto T
	}
	bE = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eh = 0
	if base.B2i32(eg == eh)|base.B2i32(bE < eh) != 0 {
		aF = eh
		goto aG
	}
	qD = *(*int32)(unsafe.Add(a, uint32(eg)))
	if qD <= bE {
		aF = 0
		goto aG
	}
	qE = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(qE+bE<<2)))
	aF = qF
aG:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if qG != 2 {
		goto C
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if qH != 1 {
		goto C
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	if qI != 0 {
		goto C
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.StepsLeft = b - 1
	qK = Fn18149(m, cB, qJ)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if qK <= 0 {
		goto C
	}
	qM = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	m.StepsLeft = b - 1
	Fn18212(m, qM)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ei
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = ie
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aF
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ig == ie {
		goto dM
	}
	qO = *(*int32)(unsafe.Add(a, uint32(ig)))
	ej = qO
dN:
	if ej <= cz {
		cD = ei
		goto T
	}
	ih = ej
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ek = 0
	if cC == ek {
		el = ek
		goto aH
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ii == 0 {
		el = ek
		goto aH
	}
	ij = ii - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ij
	qP = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP+ij<<2)))
	el = qQ
aH:
	m.StepsLeft = b - 1
	Fn18212(m, el)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	ik = ih - 1
	if cz < ik {
		ih = ik
		goto dO
	}
	cD = ei
T:
	em = cD
	goto dm
dH:
	ed = -1
	goto dI
dJ:
	cz = ib
	goto dK
dP:
	cD = ia
	goto T
C:
	il = bE + 1
	if ed != il {
		bE = il
		goto dL
	}
	goto dP
dM:
	ej = -1
	goto dN
dp:
	c = l0
	S = 0
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
dQ:
	if bz < R {
		goto dR
	}
dS:
	if q == 0 {
		goto U
	}
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if im == 0 {
		goto dT
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(im)))
	in = qZ
dU:
	if in <= 0 {
		goto U
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	if q0&3 != 0 {
		goto dV
	}
dW:
	m.StepsLeft = b - 1
	q2 = Fn18115(m, l0, R-1, 65)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if q2 == 0 {
		c = l0
		S = en
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
U:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bF = R - 1
	ep = 0
	if base.B2i32(eo == ep)|base.B2i32(bF < ep) != 0 {
		eq = ep
		goto aI
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if q4 <= bF {
		eq = 0
		goto aI
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5+bF<<2)))
	eq = q6
aI:
	m.StepsLeft = b - 1
	q7 = Fn18104(m, eq)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	if 0 < q7 {
		goto dX
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if rb < R {
		goto dY
	}
	ip = 20
dZ:
	m.StepsLeft = b - 1
	rc = Fn18115(m, l0, bF, ip)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	c = l0
	S = rc
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
dq:
	en = 0
	if int32(1)<<(uint(cF)%32)&26112 != 0 {
		c = l0
		S = en
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
	if cF == 0 {
		goto dQ
	}
	goto dr
dR:
	m.StepsLeft = b - 1
	qX = Fn18115(m, l0, R-1, 22)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX == 0 {
		c = l0
		S = en
		Y = l
		Z = A
		aa = o
		ab = O
		g = B
		ac = l
		goto g
	}
	goto dS
dT:
	in = -1
	goto dU
dV:
	q1 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if q1 < 0 {
		goto U
	}
	goto dW
dX:
	if R == 1 {
		goto d0
	}
	io = 19
d1:
	m.StepsLeft = b - 1
	q9 = Fn18115(m, l0, bF, io)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	c = l0
	S = q9
	Y = l
	Z = A
	aa = o
	ab = O
	g = B
	ac = l
	goto g
d0:
	io = 18
	goto d1
dY:
	ip = 2
	goto dZ
cn:
	a9 = -1
	goto co
cp:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+20)))
	rn = *(*int32)(unsafe.Add(a, uint32(iA)+24))
	cH = rn
	iB = base.B2i32(rm&64 == 0)
	goto cq
cr:
	f = Y
	er = -1
	bG = Z
	cI = ac
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+80))
	et = 0
	if base.B2i32(es == et)|base.B2i32(f < et) != 0 {
		e = et
		goto aJ
	}
	ro = *(*int32)(unsafe.Add(a, uint32(es)))
	if ro <= f {
		e = 0
		goto aJ
	}
	rp = *(*int32)(unsafe.Add(a, uint32(es)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(rp+f<<2)))
	e = rq
aJ:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(rr)+20)))
	if rs&16 != 0 {
		goto aK
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+133)))
	if rt&2 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 34
	iC = 0
	ru = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rv = m.T0[ru].(func(*base.Module, int32, int32) int32)(m, iC, c)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if rv == 0 {
		h = c
		i = iC
		j = g
		goto b
	}
aK:
	if iB == 0 {
		goto aL
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+133)))
	if rx&4 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 40
	iD = 0
	ry = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rz = m.T0[ry].(func(*base.Module, int32, int32) int32)(m, iD, c)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 0 {
		h = c
		i = iD
		j = g
		goto b
	}
aL:
	iE = 0
	m.StepsLeft = b - 1
	rB = Fn17943(m, e)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	if rB == 0 {
		bH = iE
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+132))
	iF = ba & 2
	if iF != 0 {
		goto d3
	}
d4:
	iG = 1
	if ba&iG != 0 {
		bb = int32(uint32(ba)>>4) & iG
		goto d5
	}
	cJ = 8256
	rE = base.B2i32(ba&cJ == cJ)
	if ba&cJ == cJ {
		goto d6
	}
	iH = 4
d7:
	if iF|rE != 0 {
		bH = iH
		goto D
	}
	if ba&8 != 0 {
		goto d8
	}
d9:
	bH = 0
D:
	bb = bH
d5:
	switch er + 1 {
	case 0:
		goto ea
	case 1:
		goto eb
	default:
	}
	if bb == 0 {
		goto aM
	}
	if a9 <= f+1 {
		goto ec
	}
	if bb == 1 {
		goto k
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto ed
	}
	iM = e
ee:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 79
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iM
	iN = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	r0 = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, iN, c)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	if r0 == 0 {
		h = c
		i = iN
		j = g
		goto b
	}
k:
	if a9 == 1 {
		goto l
	}
	m.StepsLeft = b - 1
	eD = Fn18050(m, e)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if eD != 0 {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto eh
	}
	iQ = e
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iQ
	iR = 0
	sc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sd = m.T0[sc].(func(*base.Module, int32, int32) int32)(m, iR, c)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	if sd != 0 {
		goto E
	}
	h = c
	i = iR
	j = g
	goto b
d3:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if rD&4 == 0 {
		bH = iE
		goto D
	}
	goto d4
d6:
	iH = 3
	goto d7
d8:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	if rF&7 != 0 {
		bH = 5
		goto D
	}
	goto d9
eb:
	if bb == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto ej
	}
	iK = e
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iK
	iL = 0
	rR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rS = m.T0[rR].(func(*base.Module, int32, int32) int32)(m, iL, c)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if rS != 0 {
		goto k
	}
	h = c
	i = iL
	j = g
	goto b
ea:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(rG)+20)))
	if base.B2i32(rH&32 == 0)|base.B2i32(uint32(bb) < 2) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto el
	}
	iI = e
em:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 79
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iI
	iJ = 0
	rL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	rM = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, iJ, c)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if rM != 0 {
		goto k
	}
	h = c
	i = iJ
	j = g
	goto b
el:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ev = 0
	if base.B2i32(eu == ev)|base.B2i32(f < ev) != 0 {
		ew = ev
		goto aN
	}
	rI = *(*int32)(unsafe.Add(a, uint32(eu)))
	if rI <= f {
		ew = 0
		goto aN
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ+f<<2)))
	ew = rK
aN:
	iI = ew
	goto em
ej:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ey = 0
	if base.B2i32(ex == ey)|base.B2i32(f < ey) != 0 {
		ez = ey
		goto aO
	}
	rO = *(*int32)(unsafe.Add(a, uint32(ex)))
	if rO <= f {
		ez = 0
		goto aO
	}
	rP = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP+f<<2)))
	ez = rQ
aO:
	iK = ez
	goto ek
ec:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+20)))
	if rV&32 == 0 {
		goto k
	}
	if bb != 1 {
		goto aM
	}
	goto k
ed:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eB = 0
	if base.B2i32(eA == eB)|base.B2i32(f < eB) != 0 {
		eC = eB
		goto aP
	}
	rW = *(*int32)(unsafe.Add(a, uint32(eA)))
	if rW <= f {
		eC = 0
		goto aP
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(rX+f<<2)))
	eC = rY
aP:
	iM = eC
	goto ee
l:
	if cH <= 0 {
		goto F
	}
	ty = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f < ty {
		goto aQ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(jz)+24))
	if cH != tz {
		goto aQ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(jz)+28))
	m.StepsLeft = b - 1
	tB = Fn18090(m, e, tA, 4)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	switch tB - 1 {
	case 0:
		goto F
	case 1:
		goto aR
	default:
	}
aQ:
	m.StepsLeft = b - 1
	tD = Fn17942(m, e, cH, base.B2i32(0 < er))
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	switch tD {
	case 0:
		goto aR
	case 1:
		goto F
	default:
	}
	tF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(tF)+20)))
	if tG&32 == 0 {
		goto F
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto en
	}
	jA = e
eo:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 26
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jA
	jB = 0
	tK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tL = m.T0[tK].(func(*base.Module, int32, int32) int32)(m, jB, c)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if tL == 0 {
		h = c
		i = jB
		j = g
		goto b
	}
F:
	if 2 <= uint32(f) {
		goto ep
	}
	if f != 0 {
		goto V
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(e)+132))
	jF = tQ
	jG = cI
eq:
	if jF&1024 != 0 {
		goto er
	}
	jI = 1
	jJ = bG
es:
	jK = f + 1
	if a9 != jK {
		f = jK
		er = jI
		bG = jJ
		cI = jG
		goto d2
	}
	goto cs
E:
	sm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(sm)+20)))
	if sn&32 == 0 {
		goto l
	}
	so = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if so == -1 {
		goto aS
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if sp&16 == 0 {
		goto et
	}
eu:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if st&4 != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 81
	iV = 0
	su = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sv = m.T0[su].(func(*base.Module, int32, int32) int32)(m, iV, c)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	if sv == 0 {
		h = c
		i = iV
		j = g
		goto b
	}
aS:
	iW = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if iW&65553 == 17 {
		goto ev
	}
	eL = iW
ew:
	if eL&16 != 0 {
		goto ex
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if sE&4 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 82
	iZ = 0
	sF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sG = m.T0[sF].(func(*base.Module, int32, int32) int32)(m, iZ, c)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if sG == 0 {
		h = c
		i = iZ
		j = g
		goto b
	}
W:
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if i0 == 0 {
		goto ey
	}
	sI = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.StepsLeft = b - 1
	i1 = Fn17714(m, sI)
	a = m.M
	b = m.StepsLeft
	i2 = 0
	if i2 < i1 {
		goto ez
	}
	i3 = i2
eA:
	i4 = i3
eB:
	if i4 == 0 {
		goto eC
	}
eD:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if sM&16 != 0 {
		goto aT
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+136)))
	if sN&2 != 0 {
		goto aT
	}
	sO = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if sO != 0 {
		goto aU
	}
aT:
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if i6 == 0 {
		goto eE
	}
	sP = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.StepsLeft = b - 1
	i7 = Fn17714(m, sP)
	a = m.M
	b = m.StepsLeft
	i8 = 0
	if i8 < i7 {
		goto eF
	}
	i9 = i8
eG:
	ja = i9
eH:
	if ja != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 84
	jb = 0
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sR = m.T0[sQ].(func(*base.Module, int32, int32) int32)(m, jb, c)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR == 0 {
		h = c
		i = jb
		j = g
		goto b
	}
aU:
	jc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if jc == 0 {
		goto eI
	}
	sT = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.StepsLeft = b - 1
	jd = Fn17714(m, sT)
	a = m.M
	b = m.StepsLeft
	je = 0
	if je < jd {
		goto eJ
	}
	jf = je
eK:
	jg = jf
eL:
	if jg != 0 {
		goto X
	}
	sU = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if sU == 0 {
		goto X
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+134)))
	if sV&8 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 88
	jh = 0
	sW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sX = m.T0[sW].(func(*base.Module, int32, int32) int32)(m, jh, c)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	if sX == 0 {
		h = c
		i = jh
		j = g
		goto b
	}
X:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if eM == 0 {
		goto aV
	}
	if eM == 0 {
		goto eM
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(eM)))
	ji = sZ
eN:
	if 0 < ji {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 87
	jj = 0
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	s1 = m.T0[s0].(func(*base.Module, int32, int32) int32)(m, jj, c)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	if s1 == 0 {
		h = c
		i = jj
		j = g
		goto b
	}
aV:
	jk = e + 72
	jl = e + 20
	s3 = *(*int32)(unsafe.Add(a, uint32(jk)))
	s4 = *(*int32)(unsafe.Add(a, uint32(jl)))
	m.StepsLeft = b - 1
	jm = Fn17285(m, s3, s4)
	a = m.M
	b = m.StepsLeft
	if jm != 0 {
		eN = jm
		goto aW
	}
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if jo|jp == jn {
		eN = jn
		goto aW
	}
	m.StepsLeft = b - 1
	s5 = Fn15060(m, jo, jp)
	a = m.M
	b = m.StepsLeft
	eN = s5
aW:
	if eN != 0 {
		goto eO
	}
eP:
	s9 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if s9 == 0 {
		goto aX
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(e)+134)))
	if ta&2 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 90
	jr = 0
	tb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tc = m.T0[tb].(func(*base.Module, int32, int32) int32)(m, jr, c)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if tc == 0 {
		h = c
		i = jr
		j = g
		goto b
	}
aX:
	te = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if te == 0 {
		goto aY
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+134)))
	if tf&4 == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 91
	js = 0
	tg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	th = m.T0[tg].(func(*base.Module, int32, int32) int32)(m, js, c)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	if th == 0 {
		h = c
		i = js
		j = g
		goto b
	}
aY:
	m.StepsLeft = b - 1
	tj = Fn18081(m, e)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	if 2 <= tj {
		goto eQ
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if jw == 0 {
		goto eR
	}
	tu = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = tu
eS:
	if jx <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 93
	jy = 0
	tv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tw = m.T0[tv].(func(*base.Module, int32, int32) int32)(m, jy, c)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if tw == 0 {
		h = c
		i = jy
		j = g
		goto b
	}
	goto l
eT:
	sf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if sf == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	if e == 0 {
		goto eU
	}
	iS = e
eV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 94
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iS
	iT = 0
	sj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, iT, c)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk == 0 {
		h = c
		i = iT
		j = g
		goto b
	}
	goto E
ef:
	r3 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if r3 != 408 {
		goto E
	}
	r4 = m.G0
	ad = r4 - 80
	m.G0 = ad
	aG = ad + 32
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = 8455569
	eE = ad + 12
	*(*int32)(unsafe.Add(a, uint32(eE)+16)) = 0
	nP = 0
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = nP
	*(*int64)(unsafe.Add(a, uint32(eE))) = nP
	r5 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	*(*int32)(unsafe.Add(a, uint32(ad)+68)) = r5
	z0 = *(*int64)(unsafe.Add(a, uint32(ad)+20))
	*(*int64)(unsafe.Add(a, uint32(ad)+60)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	*(*int64)(unsafe.Add(a, uint32(ad)+52)) = z1
	m.StepsLeft = b - 1
	r6 = Fn16646(m, eD, aG)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if r6 != 0 {
		goto eW
	}
	iP = 0
eX:
	m.G0 = ad + 80
	if iP == 1 {
		goto eT
	}
	goto eg
eW:
	if aG == 0 {
		goto eY
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	iO = base.B2i32(r8 != -1)
eZ:
	iP = base.B2i32(iO != 0)
	goto eX
eY:
	iO = 0
	goto eZ
eh:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eG = 0
	if base.B2i32(eF == eG)|base.B2i32(f < eG) != 0 {
		eH = eG
		goto aZ
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if r9 <= f {
		eH = 0
		goto aZ
	}
	sa = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(sa+f<<2)))
	eH = sb
aZ:
	iQ = eH
	goto ei
eU:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eJ = 0
	if base.B2i32(eI == eJ)|base.B2i32(f < eJ) != 0 {
		eK = eJ
		goto a0
	}
	sg = *(*int32)(unsafe.Add(a, uint32(eI)))
	if sg <= f {
		eK = 0
		goto a0
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	si = *(*int32)(unsafe.Add(a, uint32(sh+f<<2)))
	eK = si
a0:
	iS = eK
	goto eV
et:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 80
	iU = 0
	sq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sr = m.T0[sq].(func(*base.Module, int32, int32) int32)(m, iU, c)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if sr == 0 {
		h = c
		i = iU
		j = g
		goto b
	}
	goto eu
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 89
	iX = 0
	sx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sy = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, iX, c)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if sy == 0 {
		h = c
		i = iX
		j = g
		goto b
	}
	sA = *(*int32)(unsafe.Add(a, uint32(e)+132))
	eL = sA
	goto ew
ex:
	if eL&2 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 92
	iY = 0
	sB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sC = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, iY, c)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	if sC != 0 {
		goto W
	}
	h = c
	i = iY
	j = g
	goto b
ey:
	i4 = 0
	goto eB
ez:
	i3 = i1
	goto eA
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 83
	i5 = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sK = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, i5, c)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	if sK == 0 {
		h = c
		i = i5
		j = g
		goto b
	}
	goto eD
eE:
	ja = 0
	goto eH
eF:
	i9 = i7
	goto eG
eI:
	jg = 0
	goto eL
eJ:
	jf = jd
	goto eK
eM:
	ji = -1
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 78
	jq = 0
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	s7 = m.T0[s6].(func(*base.Module, int32, int32) int32)(m, jq, c)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	if s7 == 0 {
		h = c
		i = jq
		j = g
		goto b
	}
	goto eP
eQ:
	if a9 <= f+1 {
		goto a1
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if jt != 0 {
		goto e0
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 85
	ju = 0
	tm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tn = m.T0[tm].(func(*base.Module, int32, int32) int32)(m, ju, c)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	if tn == 0 {
		h = c
		i = ju
		j = g
		goto b
	}
a1:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if tp&16 == 0 {
		goto l
	}
	tq = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if tq != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 86
	jv = 0
	tr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ts = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, jv, c)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	if ts != 0 {
		goto l
	}
	h = c
	i = jv
	j = g
	goto b
e0:
	tl = *(*int32)(unsafe.Add(a, uint32(jt)))
	if tl != 0 {
		goto a1
	}
	goto e1
eR:
	jx = -1
	goto eS
en:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eP = 0
	if base.B2i32(eO == eP)|base.B2i32(f < eP) != 0 {
		eQ = eP
		goto a2
	}
	tH = *(*int32)(unsafe.Add(a, uint32(eO)))
	if tH <= f {
		eQ = 0
		goto a2
	}
	tI = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI+f<<2)))
	eQ = tJ
a2:
	jA = eQ
	goto eo
V:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+132))
	jF = jE
	jG = int32(uint32(jE^-1)>>5)&1 + cI
	goto eq
ep:
	jC = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if base.B2i32(jC == -1)|base.B2i32(cI <= jC+bG) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25
	jD = 0
	tN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tO = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, jD, c)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	if tO == 0 {
		h = c
		i = jD
		j = g
		goto b
	}
	goto V
er:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if eR == -1 {
		goto e2
	}
	if bG <= eR {
		eS = eR
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 38
	jH = 0
	tR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	tS = m.T0[tR].(func(*base.Module, int32, int32) int32)(m, jH, c)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if tS == 0 {
		h = c
		i = jH
		j = g
		goto b
	}
	tU = *(*int32)(unsafe.Add(a, uint32(e)+128))
	eS = tU
a3:
	jI = 0
	jJ = eS + 1
	goto es
e2:
	eS = bG
	goto a3
ct:
	cK = -1
	goto cu
cv:
	w = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eV = 0
	if base.B2i32(eU == eV)|base.B2i32(w < eV) != 0 {
		ae = eV
		goto a4
	}
	tY = *(*int32)(unsafe.Add(a, uint32(eU)))
	if tY <= w {
		ae = 0
		goto a4
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ+w<<2)))
	ae = t0
a4:
	if w == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	jM = Fn18050(m, ae)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(t2)+36))
	if eW <= 0 {
		goto Y
	}
	if jM != 0 {
		goto e4
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	if ae == 0 {
		goto e6
	}
	jP = ae
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 67
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jP
	jQ = 0
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ua = m.T0[t9].(func(*base.Module, int32, int32) int32)(m, jQ, c)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if ua == 0 {
		h = c
		i = jQ
		j = g
		goto b
	}
Y:
	if cK-1 <= w {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	uc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(uc)+36))
	if e0 <= 0 {
		goto Z
	}
	jR = g + 12
	jS = -1
	m.StepsLeft = b - 1
	ud = Fn17942(m, ae, jS, jS)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	if jR != 0 {
		goto e8
	}
e9:
	ug = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	if ug&1 != 0 {
		goto fa
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	if ae == 0 {
		goto fc
	}
	jV = ae
fd:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 68
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jV
	jW = 0
	um = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	un = m.T0[um].(func(*base.Module, int32, int32) int32)(m, jW, c)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if un == 0 {
		h = c
		i = jW
		j = g
		goto b
	}
Z:
	jX = w + 1
	if cK != jX {
		w = jX
		goto e3
	}
	goto cw
e4:
	jN = 5
	if uint32(jN) <= uint32(eW) {
		goto fe
	}
	jO = eW
ff:
	t3 = *(*int32)(unsafe.Add(a, uint32(jO<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	t4 = Fn16617(m, jM)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	if t3 <= t4 {
		goto Y
	}
	goto e5
fe:
	jO = jN
	goto ff
e6:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eY = 0
	if base.B2i32(eX == eY)|base.B2i32(w < eY) != 0 {
		eZ = eY
		goto a5
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if t6 <= w {
		eZ = 0
		goto a5
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7+w<<2)))
	eZ = t8
a5:
	jP = eZ
	goto e7
e8:
	uf = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	*(*int32)(unsafe.Add(a, uint32(jR))) = uf
	goto e9
fa:
	uh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jT = 5
	if uint32(jT) <= uint32(e0) {
		goto fg
	}
	jU = e0
fh:
	ui = *(*int32)(unsafe.Add(a, uint32(jU<<2)+uint32(_consts[27])))
	if ui <= uh {
		goto Z
	}
	goto fb
fg:
	jU = jT
	goto fh
fc:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e2 = 0
	if base.B2i32(e1 == e2)|base.B2i32(w < e2) != 0 {
		e3 = e2
		goto a6
	}
	uj = *(*int32)(unsafe.Add(a, uint32(e1)))
	if uj <= w {
		e3 = 0
		goto a6
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(uk+w<<2)))
	e3 = ul
a6:
	jV = e3
	goto fd
cx:
	h = c
	i = 0
	j = g
	goto b
cy:
	h = c
	i = -1
	j = g
	goto b
cz:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	e6 = 0
	if base.B2i32(e4 == e6)|base.B2i32(e5 < e6) != 0 {
		e7 = e6
		goto a7
	}
	uA = *(*int32)(unsafe.Add(a, uint32(e4)))
	if uA <= e5 {
		e7 = 0
		goto a7
	}
	uB = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+e5<<2)))
	e7 = uC
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e7
	uD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	uE = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	if uE == 0 {
		h = c
		i = jZ
		j = g
		goto b
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	uG = m.T0[j1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	e8 = uG
	goto cC
cD:
	e9 = -1
	goto cE
cF:
	x = c
	bc = e9
	bd = g
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(x)+80))
	aw = bc - 1
	fb = 0
	if base.B2i32(fa == fb)|base.B2i32(aw < fb) != 0 {
		aH = fb
		goto a8
	}
	uL = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uL <= aw {
		aH = 0
		goto a8
	}
	uM = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(uM+aw<<2)))
	aH = uN
a8:
	j3 = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	if j3&32 != 0 {
		goto fj
	}
	j4 = 0
fk:
	if j4 != 0 {
		c2 = x
		fR = aw
		fS = bc
		c3 = bd
		goto a9
	}
	if j3&1024 == 0 {
		goto ba
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	cL = 72
	T = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	if T == 0 {
		goto fl
	}
	uO = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	j5 = Fn17714(m, uO)
	a = m.M
	b = m.StepsLeft
	j6 = 0
	if j6 < j5 {
		goto fm
	}
	j7 = j6
fn:
	cM = j7
fo:
	if cM < 2 {
		cQ = cL
		goto aa
	}
	if T == 0 {
		goto fp
	}
	uP = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	j8 = Fn17714(m, uP)
	a = m.M
	b = m.StepsLeft
	j9 = 0
	if j9 < j8 {
		goto fq
	}
	ka = j9
fr:
	kb = ka
fs:
	if fc == 0 {
		goto ft
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.StepsLeft = b - 1
	kc = Fn17714(m, uQ)
	a = m.M
	b = m.StepsLeft
	kd = 0
	if kd < kc {
		goto fu
	}
	ke = kd
fv:
	kf = ke
fw:
	if kb != kf+1 {
		cQ = cL
		goto aa
	}
	D = cM - 1
	if T == 0 {
		goto fx
	}
	uR = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uS = Fn17714(m, uR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D < 0)|base.B2i32(uS <= D) != 0 {
		goto fy
	}
	uT = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uU = Fn17715(m, uT, D)
	a = m.M
	b = m.StepsLeft
	kg = uU
fz:
	kh = kg
fA:
	uV = *(*int32)(unsafe.Add(a, uint32(kh)+8))
	fd = cM - 2
	if T == 0 {
		goto fB
	}
	uW = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uX = Fn17714(m, uW)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(fd < 0)|base.B2i32(uX <= fd) != 0 {
		goto fC
	}
	uY = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uZ = Fn17715(m, uY, fd)
	a = m.M
	b = m.StepsLeft
	ki = uZ
fD:
	kj = ki
fE:
	u0 = *(*int32)(unsafe.Add(a, uint32(kj)+8))
	if uV == u0 {
		cQ = cL
		goto aa
	}
	m.StepsLeft = b - 1
	aI = Fn18174(m, T)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	if aI == 0 {
		goto fF
	}
	kl = 0
	if aI == kl {
		goto fG
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	u6 = Fn17714(m, u5)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D < 0)|base.B2i32(u6 <= D) != 0 {
		cO = kl
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	cN = Fn17706(m, bI, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fe = Fn17714(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1
	if D == fe {
		cO = cN
		goto ab
	}
	if D != 0 {
		goto fH
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	kn = u9
fI:
	m.StepsLeft = b - 1
	va = Fn17715(m, bI, D)
	a = m.M
	b = m.StepsLeft
	vb = *(*int32)(unsafe.Add(a, uint32(va)+8))
	if base.B2i32(vb <= kn)|base.B2i32(fe <= D) != 0 {
		cO = cN
		goto ab
	}
	ff = D
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ko = Fn17715(m, bI, ff)
	a = m.M
	b = m.StepsLeft
	vc = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	kp = 1
	*(*int32)(unsafe.Add(a, uint32(ko)+8)) = vc - kp
	kq = ff + kp
	if fe != kq {
		ff = kq
		goto fJ
	}
	cO = cN
ab:
	cP = cO
fK:
	if cP == 0 {
		goto fL
	}
	vd = *(*int32)(unsafe.Add(a, uint32(cP)))
	kr = vd
fM:
	m.StepsLeft = b - 1
	ve = Fn17277(m, kr)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	if ve != 13 {
		goto bb
	}
	m.StepsLeft = b - 1
	vg = Fn18039(m, aI, fc)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if vg != 0 {
		goto bb
	}
	ks = 0
	kt = 1
fN:
	m.StepsLeft = b - 1
	Fn18169(m, cP)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18173(m, aI)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	if kt != 0 {
		goto ba
	}
	cQ = ks
aa:
	*(*int32)(unsafe.Add(a, uint32(x)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(x)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+96)) = cQ
	ku = 0
	vk = *(*int32)(unsafe.Add(a, uint32(x)+28))
	m.StepsLeft = b - 1
	vl = m.T0[vk].(func(*base.Module, int32, int32) int32)(m, ku, x)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	if vl == 0 {
		h = x
		i = ku
		j = bd
		goto b
	}
ba:
	kv = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if kv == 0 {
		goto fO
	}
	vn = *(*int32)(unsafe.Add(a, uint32(kv)))
	fg = vn
fP:
	if fg <= bc {
		c2 = x
		fR = aw
		fS = bc
		c3 = bd
		goto a9
	}
	af = x
	fh = aw
	kw = fg
	ax = aH
	kx = bc
	fi = bd
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(af)+80))
	bJ = kw - 1
	fk = 0
	if base.B2i32(fj == fk)|base.B2i32(bJ < fk) != 0 {
		fl = fk
		goto bc
	}
	vo = *(*int32)(unsafe.Add(a, uint32(fj)))
	if vo <= bJ {
		fl = 0
		goto bc
	}
	vp = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	vq = *(*int32)(unsafe.Add(a, uint32(vp+bJ<<2)))
	fl = vq
bc:
	aJ = *(*int32)(unsafe.Add(a, uint32(fl)+168))
	if aJ == 0 {
		goto G
	}
	vr = m.G0
	ay = vr - 16
	m.G0 = ay
	ao = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	if ao == 0 {
		goto fR
	}
	vs = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	ky = Fn17714(m, vs)
	a = m.M
	b = m.StepsLeft
	kz = 0
	if kz < ky {
		goto fS
	}
	kA = kz
fT:
	fm = kA
fU:
	fn = 1
	kB = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if kB == 0 {
		goto fV
	}
	vt = *(*int32)(unsafe.Add(a, uint32(kB)))
	fo = vt
fW:
	kC = 0
	if kC < fo {
		goto fX
	}
	fp = kC
fY:
	fq = 0
	if fq < fm {
		goto fZ
	}
	fr = fq
f0:
	fs = fp + fr
	if base.B2i32(fp < fq)^base.B2i32(fs < fr) != 0 {
		ag = fn
		goto j
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if kD == 0 {
		goto f1
	}
	vu = *(*int32)(unsafe.Add(a, uint32(kD)))
	ft = vu
f2:
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if kE == 0 {
		goto f3
	}
	vv = *(*int32)(unsafe.Add(a, uint32(kE)))
	fu = vv
f4:
	kF = 0
	if kF < fu {
		goto f5
	}
	fv = kF
f6:
	fw = 0
	if fw < ft {
		goto f7
	}
	fx = fw
f8:
	kG = fx + fv
	if base.B2i32(fv < fw)^base.B2i32(kG < fx) != 0 {
		ag = fn
		goto j
	}
	if 0 < fs {
		goto f9
	}
ga:
	if ao == 0 {
		goto gb
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	kH = Fn17714(m, vx)
	a = m.M
	b = m.StepsLeft
	kI = 0
	if kI < kH {
		goto gc
	}
	kJ = kI
gd:
	kK = kJ
ge:
	if kK <= 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 4
	m.StepsLeft = b - 1
	kL = Fn17921(m, ay+8, aJ)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	if kL != 0 {
		ag = kL
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 1
	kM = -1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bK = Fn18143(m, ao, 48, kM)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	if bK == -1 {
		goto bd
	}
	if ao == 0 {
		goto gg
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	vB = Fn17714(m, vA)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bK < 0)|base.B2i32(vB <= bK) != 0 {
		goto gh
	}
	vC = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	vD = Fn17715(m, vC, bK)
	a = m.M
	b = m.StepsLeft
	kN = vD
gi:
	fy = kN
gj:
	if fy == 0 {
		goto gk
	}
	vE = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fz = vE
gl:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fz
	vF = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if vF != 22 {
		goto gm
	}
	m.StepsLeft = b - 1
	kO = Fn17921(m, ay+8, aJ)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	if kO == 0 {
		kM = bK
		goto gf
	}
	ag = kO
j:
	m.G0 = ay + 16
	if fh|ag == 0 {
		goto gn
	}
	c1 = ag
gp:
	if c1 == 0 {
		goto G
	}
	if c1 == 17 {
		h = af
		i = -1
		j = fi
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(af)+92)) = fh
	*(*int32)(unsafe.Add(a, uint32(af)+96)) = c1
	lt = 0
	wj = *(*int32)(unsafe.Add(a, uint32(af)+28))
	m.StepsLeft = b - 1
	wk = m.T0[wj].(func(*base.Module, int32, int32) int32)(m, lt, af)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	if wk == 0 {
		h = af
		i = lt
		j = fi
		goto b
	}
G:
	if kx < bJ {
		kw = bJ
		goto fQ
	}
	c2 = af
	fR = fh
	fS = kx
	c3 = fi
a9:
	if 1 < fS {
		x = c2
		bc = fR
		bd = c3
		goto fi
	}
	d = c2
	ai = c3
	goto cG
fj:
	j4 = aw
	goto fk
fl:
	cM = 0
	goto fo
fm:
	j7 = j5
	goto fn
fp:
	kb = 0
	goto fs
fq:
	ka = j8
	goto fr
ft:
	kf = 0
	goto fw
fu:
	ke = kc
	goto fv
fx:
	kh = 0
	goto fA
fy:
	kg = 0
	goto fz
fB:
	kj = 0
	goto fE
fC:
	ki = 0
	goto fD
fF:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8475470)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	kk = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524301, kk, kk)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+96)) = 17
	h = x
	i = -1
	j = bd
	goto b
bb:
	ks = cL
	kt = 0
	goto fN
fG:
	cP = 0
	goto fK
fH:
	km = 1
	m.StepsLeft = b - 1
	u7 = Fn17715(m, bI, D-km)
	a = m.M
	b = m.StepsLeft
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+8))
	kn = u8 + km
	goto fI
fL:
	kr = 0
	goto fM
fO:
	fg = -1
	goto fP
fR:
	fm = 0
	goto fU
fS:
	kA = ky
	goto fT
fV:
	fo = -1
	goto fW
fX:
	fp = fo
	goto fY
fZ:
	fr = fm
	goto f0
f1:
	ft = -1
	goto f2
f3:
	fu = -1
	goto f4
f5:
	fv = fu
	goto f6
f7:
	fx = ft
	goto f8
f9:
	vw = base.I32_div_u_s(int32(1048576), fs)
	if vw < kG {
		ag = fn
		goto j
	}
	goto ga
bd:
	kP = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if kP == 0 {
		goto gq
	}
	vH = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = vH
gr:
	if kQ <= 0 {
		goto gs
	}
	bL = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	fB = 0
	if base.B2i32(fA == fB)|base.B2i32(bL < fB) != 0 {
		fC = fB
		goto be
	}
	vI = *(*int32)(unsafe.Add(a, uint32(fA)))
	if vI <= bL {
		fC = 0
		goto be
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ+bL<<2)))
	fC = vK
be:
	m.StepsLeft = b - 1
	kR = Fn17921(m, fC, aJ)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	if kR != 0 {
		ag = kR
		goto j
	}
	kS = 0
	kT = bL + 1
	kU = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if kU == kS {
		goto gu
	}
	vM = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = vM
gv:
	if kT < kV {
		bL = kT
		goto gt
	}
	ag = kS
	goto j
gb:
	kK = 0
	goto ge
gc:
	kJ = kH
	goto gd
gg:
	fy = 0
	goto gj
gh:
	kN = 0
	goto gi
gk:
	fz = 0
	goto gl
gm:
	ag = 53
	goto j
gq:
	kQ = -1
	goto gr
gs:
	ag = 0
	goto j
gu:
	kV = -1
	goto gv
gn:
	vN = *(*int32)(unsafe.Add(a, uint32(af)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(vN)+48))
	if kW&32 != 0 {
		goto G
	}
	if kW&1 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	ah = Fn18061(m, ax, 85, 0)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	if ah == 0 {
		goto ac
	}
	if ah == 0 {
		goto gw
	}
	vP = *(*int32)(unsafe.Add(a, uint32(ah)))
	kX = vP
gx:
	if kX <= 0 {
		goto bf
	}
	bM = 0
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = 0
	if base.B2i32(ah == fD)|base.B2i32(bM < fD) != 0 {
		fE = fD
		goto bg
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if vQ <= bM {
		fE = 0
		goto bg
	}
	vR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	vS = *(*int32)(unsafe.Add(a, uint32(vR+bM<<2)))
	fE = vS
bg:
	vT = *(*int32)(unsafe.Add(a, uint32(fE)))
	if vT != 2 {
		goto gz
	}
	m.StepsLeft = b - 1
	Fn17783(m, ah)
	a = m.M
	b = m.StepsLeft
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	goto G
ac:
	vX = m.G0
	E = vX - 32
	m.G0 = E
	bN = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = k0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 22
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = E + 12
	m.StepsLeft = b - 1
	k1 = Fn18143(m, bN, 13, -1)
	a = m.M
	b = m.StepsLeft
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	if k1 == -1 {
		bR = k0
		goto H
	}
	bO = k1
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 0 {
		goto gB
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = b - 1
	v0 = Fn17714(m, vZ)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bO < 0)|base.B2i32(v0 <= bO) != 0 {
		goto gC
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = b - 1
	v2 = Fn17715(m, v1, bO)
	a = m.M
	b = m.StepsLeft
	k2 = v2
gD:
	fF = k2
gE:
	if fF == 0 {
		goto gF
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	k3 = v3
gG:
	m.StepsLeft = b - 1
	fG = Fn15053(m, E+28, k3)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	if fG < 0 {
		goto gH
	}
	fH = 0
	v = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if fG == fH {
		u = fH
		goto bh
	}
	cR = fG
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+(v-1)))))
	if v5 != 0 {
		goto gJ
	}
	k4 = cR - 1
	if k4 != 0 {
		cR = k4
		goto gI
	}
	u = fH
bh:
	cS = 0
	if base.B2i32(v&3 == cS)|base.B2i32(u == cS) == cS {
		goto gK
	}
	aK = v
	aL = u
	bP = base.B2i32(u != cS)
I:
	if bP == 0 {
		goto bi
	}
	k9 = 0
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if base.B2i32(k9 == wa)|base.B2i32(uint32(aL) < 4) == k9 {
		goto gL
	}
	le = aK
	fO = aL
gM:
	if fO == 0 {
		goto bi
	}
	be = le
	bf = fO
u:
	c0 = be
	lf = bf
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if 0 == wc {
		goto gO
	}
	lg = 1
	lh = lf - lg
	if lh != 0 {
		c0 = c0 + lg
		lf = lh
		goto gN
	}
bi:
	li = 0
gP:
	if li == 0 {
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn17007(m, v, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	bR = 53
H:
	m.G0 = E + 32
	c1 = bR
	goto gp
bf:
	m.StepsLeft = b - 1
	Fn17783(m, ah)
	a = m.M
	b = m.StepsLeft
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	goto ac
gw:
	kX = -1
	goto gx
gz:
	kY = bM + 1
	if ah == 0 {
		goto gR
	}
	vU = *(*int32)(unsafe.Add(a, uint32(ah)))
	kZ = vU
gS:
	if kY < kZ {
		bM = kY
		goto gy
	}
	goto bf
gR:
	kZ = -1
	goto gS
gT:
	bR = 0
	goto H
gB:
	fF = 0
	goto gE
gC:
	k2 = 0
	goto gD
gF:
	k3 = 0
	goto gG
gH:
	bR = 17
	goto H
gJ:
	u = cR
	goto bh
bj:
	m.StepsLeft = b - 1
	ls = Fn18143(m, bN, 13, bO)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	if ls != -1 {
		bO = ls
		goto gA
	}
	goto gT
bk:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	m.StepsLeft = b - 1
	lr = Fn17921(m, E+4, aJ)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17007(m, v, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	if lr != 0 {
		bR = lr
		goto H
	}
	goto bj
gK:
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if v6 == 0 {
		goto gU
	}
	k5 = 1
	cT = u - k5
	fI = 0
	cU = v + k5
	if base.B2i32(cU&3 == fI)|base.B2i32(cT == fI) != 0 {
		aK = cU
		aL = cT
		bP = base.B2i32(cT != fI)
		goto I
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if v7 == 0 {
		be = cU
		bf = cT
		goto u
	}
	k6 = 2
	cV = u - k6
	fJ = 0
	cW = v + k6
	if base.B2i32(cW&3 == fJ)|base.B2i32(cV == fJ) != 0 {
		aK = cW
		aL = cV
		bP = base.B2i32(cV != fJ)
		goto I
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if v8 == 0 {
		be = cW
		bf = cV
		goto u
	}
	fK = 3
	cX = u - fK
	fL = 0
	cY = v + fK
	if base.B2i32(cY&fK == fL)|base.B2i32(cX == fL) != 0 {
		aK = cY
		aL = cX
		bP = base.B2i32(cX != fL)
		goto I
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if v9 == 0 {
		be = cY
		bf = cX
		goto u
	}
	k7 = 4
	k8 = u - k7
	aK = v + k7
	aL = k8
	bP = base.B2i32(k8 != 0)
	goto I
gU:
	be = v
	bf = u
	goto u
gL:
	cZ = aK
	fM = aL
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	la = wb ^ 0
	lb = -2139062144
	if (16843008-la|la)&lb != lb {
		be = cZ
		bf = fM
		goto u
	}
	lc = 4
	ld = cZ + lc
	fN = fM - lc
	if 3 < uint32(fN) {
		cZ = ld
		fM = fN
		goto gV
	}
	le = ld
	fO = fN
	goto gM
gO:
	li = c0
	goto gP
gQ:
	if u <= 0 {
		goto h
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 26 <= uint32((fP&223-65)&255) {
		goto gW
	}
	if u == 1 {
		goto h
	}
gX:
	fQ = 1
	lj = fQ
	lk = fQ
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = lj + 1
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = bg - 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ll+v))))
	lm = 255
	if base.B2i32(uint32((bQ&223-65)&lm) < 26)|base.B2i32(bQ == 95)|base.B2i32(uint32((bQ-48)&lm) < 10) != 0 {
		goto bl
	}
	if u-fQ <= ll {
		goto h
	}
	if bQ == 45 {
		goto bl
	}
	if bQ != 46 {
		goto h
	}
	ln = bg + v
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if base.B2i32(lo == 46)|base.B2i32(lo == 45) != 0 {
		goto h
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(ln-2))))
	if wd == 45 {
		goto h
	}
	if bg != u {
		lj = bg
		lk = 0
		goto gY
	}
	goto bk
h:
	m.StepsLeft = b - 1
	Fn17007(m, v, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	goto bj
gW:
	if u == 1 {
		goto h
	}
	if base.B2i32(fP != 95)&base.B2i32(uint32((fP-58)&255) < 246) == 0 {
		goto gX
	}
	goto h
g0:
	if lk == 0 {
		goto bk
	}
	goto h
bl:
	lp = 1
	lq = bg + lp
	if 0-u+lq != lp {
		bg = lq
		goto gZ
	}
	goto g0
cJ:
	lv = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if z == lv {
		goto bm
	}
	if z == 0 {
		goto g1
	}
	wo = *(*int32)(unsafe.Add(a, uint32(z)))
	lw = wo
g2:
	if lw <= 0 {
		goto bm
	}
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto bn
	}
	wp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if wp != 0 {
		goto bn
	}
g3:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	bq = 0
v:
	gf = bq
	goto cK
cH:
	lu = -1
	goto cI
c:
	bq = 0
	goto v
bn:
	fU = 0
	if base.B2i32(z == fU)|0 != 0 {
		bh = fU
		goto bo
	}
	wq = *(*int32)(unsafe.Add(a, uint32(z)))
	if wq <= fU {
		bh = 0
		goto bo
	}
	wr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(wr+0)))
	bh = ws
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(bh)+176))
	if bS == 0 {
		bq = 1
		goto v
	}
	wt = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.StepsLeft = b - 1
	wu = Fn17854(m, wt)
	a = m.M
	b = m.StepsLeft
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	if wu != 0 {
		goto g4
	}
g5:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bh
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = lx
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 41
	wz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ly = m.T0[wz].(func(*base.Module, int32, int32) int32)(m, lx, d)
	a = m.M
	b = m.StepsLeft
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	if ly == 0 {
		F = lv
		goto d
	}
	fV = ly
g6:
	fW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fW == 0 {
		c4 = y
		c5 = y
		goto ad
	}
	wB = *(*int32)(unsafe.Add(a, uint32(fW)))
	switch wB {
	case 0:
		goto g7
	case 1:
		goto g8
	default:
		c4 = y
		c5 = y
	}
ad:
	fX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if fX == 0 {
		c6 = y
		c7 = y
		goto ae
	}
	wD = *(*int32)(unsafe.Add(a, uint32(fX)))
	switch wD {
	case 0:
		goto g9
	case 1:
		goto ha
	default:
		c6 = y
		c7 = y
	}
ae:
	fY = 1
	if z == 0 {
		goto hb
	}
	wF = *(*int32)(unsafe.Add(a, uint32(z)))
	lz = wF
hc:
	if fY < lz {
		goto hd
	}
	if bh != 0 {
		b1 = bh
		dg = fV
		gd = fY
		goto bp
	}
	mu = 0
	if d == mu {
		F = mu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	goto c
bm:
	if d != 0 {
		goto g3
	}
	goto c
g1:
	lw = -1
	goto g2
d:
	bq = F
	goto v
g4:
	ww = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.StepsLeft = b - 1
	wx = Fn17854(m, ww)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	if wx != 0 {
		fV = 1
		goto g6
	}
	goto g5
g8:
	wC = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	c4 = y
	c5 = wC
	goto ad
g7:
	c4 = 1
	c5 = y
	goto ad
ha:
	wE = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	c6 = wE
	c7 = y
	goto ae
g9:
	c6 = y
	c7 = 1
	goto ae
bp:
	dh = *(*int32)(unsafe.Add(a, uint32(b1)+176))
	if dh == 0 {
		bq = dg
		goto v
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dh)))
	if mv == 0 {
		ge = dh
		di = dg
		goto bq
	}
	xB = *(*int32)(unsafe.Add(a, uint32(mv)))
	if xB != 0 {
		ge = dh
		di = dg
		goto bq
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	mw = 0
	xC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	mx = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, mw, d)
	a = m.M
	b = m.StepsLeft
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	if mx == 0 {
		F = mw
		goto d
	}
	xE = *(*int32)(unsafe.Add(a, uint32(b1)+176))
	ge = xE
	di = mx
bq:
	my = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	if my == 0 {
		bq = di
		goto v
	}
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	if mz != 0 {
		goto he
	}
	mA = 0
hf:
	if base.B2i32(d == 0)|mz != 0 {
		F = mA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	xF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	xG = m.T0[xF].(func(*base.Module, int32, int32) int32)(m, 0, d)
	a = m.M
	b = m.StepsLeft
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	F = xG
	goto d
hb:
	lz = -1
	goto hc
hd:
	fZ = fV
	aM = c6
	bT = c4
	bU = c7
	U = fY
	aN = c5
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 0
	if base.B2i32(z == f0)|base.B2i32(U < f0) != 0 {
		s = f0
		goto br
	}
	wG = *(*int32)(unsafe.Add(a, uint32(z)))
	if wG <= U {
		s = 0
		goto br
	}
	wH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wI = *(*int32)(unsafe.Add(a, uint32(wH+U<<2)))
	s = wI
br:
	if s == 0 {
		goto hh
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+176))
	if f1 == 0 {
		goto hi
	}
	wL = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.StepsLeft = b - 1
	wM = Fn17854(m, wL)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	if wM != 0 {
		goto hj
	}
hk:
	if d != 0 {
		goto hl
	}
	goto c
hh:
	lA = 0
	if d == lA {
		F = lA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	goto c
n:
	gc = U + 1
	if z == 0 {
		goto hm
	}
	xA = *(*int32)(unsafe.Add(a, uint32(z)))
	mt = xA
hn:
	if gc < mt {
		fZ = aQ
		aM = bm
		bT = bn
		bU = bo
		U = gc
		aN = bp
		goto hg
	}
	b1 = s
	dg = aQ
	gd = gc
	goto bp
hi:
	if aM|aN == 0 {
		goto ho
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	lC = 0
	wJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	lD = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, lC, d)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	if lD != 0 {
		aQ = lD
		bm = aM
		bn = bT
		bo = bU
		bp = aN
		goto n
	}
	F = lC
	goto d
ho:
	lB = 0
	aQ = fZ
	bm = lB
	bn = bT
	bo = bU
	bp = lB
	goto n
af:
	if bi == 0 {
		db = bV
		f6 = bW
		dc = V
		goto bs
	}
	wW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if wW != 1 {
		db = bV
		f6 = bW
		dc = V
		goto bs
	}
	if bV != 0 {
		goto hp
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	f3 = 0
	lO = 1
	if base.B2i32(V == f3)|base.B2i32(bX == V) != 0 {
		aO = lO
		goto o
	}
	if bX == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	wX = Fn17714(m, V)
	a = m.M
	b = m.StepsLeft
	if wX <= 0 {
		aO = lO
		goto o
	}
	f4 = f3
	f5 = f3
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c8 = Fn17715(m, V, f5)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto w
	}
	wY = *(*int32)(unsafe.Add(a, uint32(c8)))
	switch wY {
	case 0:
		goto hr
	case 1:
		goto hs
	default:
		aO = 0
	}
o:
	if aO == 0 {
		goto ht
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(s)+176))
	w9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = l2
	l4 = w9
hu:
	xa = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	db = 0
	f6 = l3
	dc = xa
bs:
	l5 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if l5|base.B2i32(aM == 0) != 0 {
		bj = l5
		bY = f2
		aj = aM
		bk = db
		bZ = bU
		bl = dc
		goto ag
	}
	if d != 0 {
		l9 = db
		ma = dc
		goto bt
	}
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	lK = 0
	wT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	lL = m.T0[wT].(func(*base.Module, int32, int32) int32)(m, lK, d)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	if lL == 0 {
		F = lK
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(s)+176))
	wV = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = 0
	bi = wV
	f2 = lL
	bV = lN
	bW = lM
	V = lN
	goto af
hl:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 41
	lG = 0
	wR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	lH = m.T0[wR].(func(*base.Module, int32, int32) int32)(m, lG, d)
	a = m.M
	b = m.StepsLeft
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	if lH == 0 {
		F = lG
		goto d
	}
	lI = *(*int32)(unsafe.Add(a, uint32(s)+176))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	if lJ|base.B2i32(aN == 0) != 0 {
		bi = lJ
		f2 = lH
		bV = bT
		bW = lI
		V = aN
		goto af
	}
	goto bu
hv:
	lE = *(*int32)(unsafe.Add(a, uint32(s)+176))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	if lF|base.B2i32(aN == 0) != 0 {
		bi = lF
		f2 = fZ
		bV = bT
		bW = lE
		V = aN
		goto af
	}
	if d != 0 {
		goto bu
	}
	goto c
hj:
	wO = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	m.StepsLeft = b - 1
	wP = Fn17854(m, wO)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	if wP != 0 {
		goto hv
	}
	goto hk
ag:
	if bj == 0 {
		aQ = bY
		bm = aj
		bn = bk
		bo = bZ
		bp = bl
		goto n
	}
	xi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if xi != 1 {
		aQ = bY
		bm = aj
		bn = bk
		bo = bZ
		bp = bl
		goto n
	}
	if bZ != 0 {
		goto hw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	f8 = 0
	me = 1
	if base.B2i32(aj == f8)|base.B2i32(b0 == aj) != 0 {
		aP = me
		goto p
	}
	if b0 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	xj = Fn17714(m, aj)
	a = m.M
	b = m.StepsLeft
	if xj <= 0 {
		aP = me
		goto p
	}
	f9 = f8
	ga = f8
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dd = Fn17715(m, aj, ga)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		goto x
	}
	xk = *(*int32)(unsafe.Add(a, uint32(dd)))
	switch xk {
	case 0:
		goto hy
	case 1:
		goto hz
	default:
		aP = 0
	}
p:
	if aP == 0 {
		goto hA
	}
	xv = *(*int32)(unsafe.Add(a, uint32(s)+176))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+4))
	mr = xw
hB:
	xx = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	aQ = bY
	bm = xx
	bn = bk
	bo = 0
	bp = bl
	goto n
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	mb = 0
	xe = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	mc = m.T0[xe].(func(*base.Module, int32, int32) int32)(m, mb, d)
	a = m.M
	b = m.StepsLeft
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	if mc == 0 {
		F = mb
		goto d
	}
	xg = *(*int32)(unsafe.Add(a, uint32(s)+176))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+4))
	md = 0
	bj = xh
	bY = mc
	aj = md
	bk = l9
	bZ = md
	bl = ma
	goto ag
ht:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	l6 = 0
	xb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	l7 = m.T0[xb].(func(*base.Module, int32, int32) int32)(m, l6, d)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	if l7 == 0 {
		F = l6
		goto d
	}
	f7 = 0
	xd = *(*int32)(unsafe.Add(a, uint32(s)+176))
	l8 = *(*int32)(unsafe.Add(a, uint32(xd)+4))
	if l8|base.B2i32(aM == f7) != 0 {
		bj = l8
		bY = l7
		aj = aM
		bk = f7
		bZ = bU
		bl = V
		goto ag
	}
	l9 = f7
	ma = V
	goto bt
hp:
	l3 = bW
	l4 = bi
	goto hu
w:
	aO = 0
	goto o
bv:
	m.StepsLeft = b - 1
	w1 = Fn17714(m, bX)
	a = m.M
	b = m.StepsLeft
	if w1 <= f4 {
		goto w
	}
	c9 = f4
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	da = Fn17715(m, bX, c9)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto w
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(da)))
	switch w2 {
	case 0:
		goto hD
	case 1:
		goto hE
	default:
		aO = 0
		goto o
	}
hs:
	lQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(lQ)+4))
	w0 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = w0
	lS = wZ
	goto bv
hr:
	lP = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	lR = lP
	lS = lP
	goto bv
bw:
	m.StepsLeft = b - 1
	w5 = Fn15019(m, lW, lS)
	a = m.M
	b = m.StepsLeft
	if 0 <= w5 {
		goto hF
	}
	l1 = c9 + 1
	m.StepsLeft = b - 1
	w8 = Fn17714(m, bX)
	a = m.M
	b = m.StepsLeft
	if l1 < w8 {
		c9 = l1
		goto hC
	}
	goto w
hE:
	lU = *(*int32)(unsafe.Add(a, uint32(da)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	w4 = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = w4
	lW = w3
	goto bw
hD:
	lT = *(*int32)(unsafe.Add(a, uint32(da)+4))
	lV = lT
	lW = lT
	goto bw
hF:
	lX = 0
	m.StepsLeft = b - 1
	w6 = Fn15019(m, lV, lR)
	a = m.M
	b = m.StepsLeft
	if lX < w6 {
		aO = lX
		goto o
	}
	lY = 1
	lZ = f5 + lY
	m.StepsLeft = b - 1
	w7 = Fn17714(m, V)
	a = m.M
	b = m.StepsLeft
	if w7 <= lZ {
		aO = lY
		goto o
	}
	f4 = c9
	f5 = lZ
	goto hq
hA:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 46
	gb = 0
	xy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ms = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, gb, d)
	a = m.M
	b = m.StepsLeft
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	if ms == 0 {
		F = gb
		goto d
	}
	aQ = ms
	bm = aj
	bn = bk
	bo = gb
	bp = bl
	goto n
hw:
	mr = bj
	goto hB
x:
	aP = 0
	goto p
bx:
	m.StepsLeft = b - 1
	xn = Fn17714(m, b0)
	a = m.M
	b = m.StepsLeft
	if xn <= f9 {
		goto x
	}
	de = f9
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	df = Fn17715(m, b0, de)
	a = m.M
	b = m.StepsLeft
	if df == 0 {
		goto x
	}
	xo = *(*int32)(unsafe.Add(a, uint32(df)))
	switch xo {
	case 0:
		goto hH
	case 1:
		goto hI
	default:
		aP = 0
		goto p
	}
hz:
	mg = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	xl = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = xm
	mi = xl
	goto bx
hy:
	mf = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	mh = mf
	mi = mf
	goto bx
by:
	m.StepsLeft = b - 1
	xr = Fn15019(m, mm, mi)
	a = m.M
	b = m.StepsLeft
	if 0 <= xr {
		goto hJ
	}
	mq = de + 1
	m.StepsLeft = b - 1
	xu = Fn17714(m, b0)
	a = m.M
	b = m.StepsLeft
	if mq < xu {
		de = mq
		goto hG
	}
	goto x
hI:
	mk = *(*int32)(unsafe.Add(a, uint32(df)+4))
	xp = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	xq = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = xq
	mm = xp
	goto by
hH:
	mj = *(*int32)(unsafe.Add(a, uint32(df)+4))
	ml = mj
	mm = mj
	goto by
hJ:
	mn = 0
	m.StepsLeft = b - 1
	xs = Fn15019(m, ml, mh)
	a = m.M
	b = m.StepsLeft
	if mn < xs {
		aP = mn
		goto p
	}
	mo = 1
	mp = ga + mo
	m.StepsLeft = b - 1
	xt = Fn17714(m, aj)
	a = m.M
	b = m.StepsLeft
	if xt <= mp {
		aP = mo
		goto p
	}
	f9 = de
	ga = mp
	goto hx
hm:
	mt = -1
	goto hn
he:
	mA = di
	goto hf
cN:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ap == 0 {
		goto bz
	}
	if ap == 0 {
		goto hK
	}
	xK = *(*int32)(unsafe.Add(a, uint32(ap)))
	mC = xK
hL:
	if mC <= 0 {
		goto bz
	}
	mD = 0
	if d == mD {
		aY = d
		aZ = ai
		a0 = mD
		goto q
	}
	if d == 0 {
		goto bA
	}
	xL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if xL != 0 {
		goto bA
	}
hM:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	aY = d
	aZ = ai
	a0 = 0
q:
	a1 = aY
	dH = aZ
	dI = a0
	goto cO
cL:
	mB = -1
	goto cM
J:
	m.StepsLeft = b - 1
	Fn15244(m, dF)
	a = m.M
	b = m.StepsLeft
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	aY = dE
	aZ = dG
	a0 = 0
	goto q
ah:
	m.StepsLeft = b - 1
	Fn15244(m, 0)
	a = m.M
	b = m.StepsLeft
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	aY = d
	aZ = ai
	a0 = 0
	goto q
bA:
	gh = 0
	if base.B2i32(ap == gh)|0 != 0 {
		b2 = gh
		goto bB
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if xM <= gh {
		b2 = 0
		goto bB
	}
	xN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	xO = *(*int32)(unsafe.Add(a, uint32(xN+0)))
	b2 = xO
bB:
	br = *(*int32)(unsafe.Add(a, uint32(b2)+172))
	if br == 0 {
		aY = d
		aZ = ai
		a0 = 1
		goto q
	}
	m.StepsLeft = b - 1
	xP = Fn17841(m, br)
	a = m.M
	b = m.StepsLeft
	if xP != 0 {
		goto bC
	}
	if d == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b2
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = mE
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 41
	xQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	xR = m.T0[xQ].(func(*base.Module, int32, int32) int32)(m, mE, d)
	a = m.M
	b = m.StepsLeft
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	if xR != 0 {
		goto bC
	}
	goto ah
bz:
	if d != 0 {
		goto hM
	}
	aY = d
	aZ = ai
	a0 = 0
	goto q
hK:
	mC = -1
	goto hL
bD:
	goto ah
bC:
	mF = 10169
	xT = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if mF != xT {
		goto hN
	}
hO:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = mF
	m.StepsLeft = b - 1
	dj = Fn17698(m, br)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	if dj == 0 {
		goto hP
	}
	m.StepsLeft = b - 1
	Fn17717(m, dj)
	a = m.M
	b = m.StepsLeft
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	gi = 1
	if ap == 0 {
		goto hQ
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	mH = xZ
hR:
	if gi < mH {
		goto hS
	}
	I = d
	cf = b2
	aX = dj
	nK = gi
	bx = ai
hT:
	gJ = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	if gJ != 0 {
		goto hU
	}
hV:
	J = I
	K = 1
	L = aX
	N = bx
e:
	m.StepsLeft = b - 1
	Fn15244(m, L)
	a = m.M
	b = m.StepsLeft
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	aY = J
	aZ = N
	a0 = K
	goto q
hN:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	goto hO
hP:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8636211)
	a = m.M
	b = m.StepsLeft
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	mG = 0
	m.StepsLeft = b - 1
	Fn16181(m, 34, 524303, mG, mG)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	if d == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 17
	goto bD
hQ:
	mH = -1
	goto hR
hS:
	k = d
	b3 = ap
	n = dj
	aq = gi
	G = ai
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = 0
	if base.B2i32(b3 == gj)|base.B2i32(aq < gj) != 0 {
		H = gj
		goto bE
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if x0 <= aq {
		H = 0
		goto bE
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1+aq<<2)))
	H = x2
bE:
	x3 = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	x4 = Fn17841(m, x3)
	a = m.M
	b = m.StepsLeft
	if x4 == 0 {
		goto hX
	}
hY:
	dk = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if dk == 0 {
		goto hZ
	}
	mM = 10169
	yk = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if mM != yk {
		goto h0
	}
h1:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = mM
	yl = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	Fn17717(m, yl)
	a = m.M
	b = m.StepsLeft
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	if n == 0 {
		goto h2
	}
	yn = *(*int32)(unsafe.Add(a, uint32(n)))
	mN = yn
h3:
	if mN <= 0 {
		goto y
	}
	bs = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = 0
	if base.B2i32(n == gl)|base.B2i32(bs < gl) != 0 {
		bt = gl
		goto bF
	}
	yo = *(*int32)(unsafe.Add(a, uint32(n)))
	if yo <= bs {
		bt = 0
		goto bF
	}
	yp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yq = *(*int32)(unsafe.Add(a, uint32(yp+bs<<2)))
	bt = yq
bF:
	yr = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	gm = Fn17707(m, yr, bt)
	a = m.M
	b = m.StepsLeft
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(H)+172))
	gp = 0
	if base.B2i32(gn == gp)|base.B2i32(gm < gp) != 0 {
		bu = gp
		goto bG
	}
	yt = *(*int32)(unsafe.Add(a, uint32(gn)))
	if yt <= gm {
		bu = 0
		goto bG
	}
	yu = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(yu+gm<<2)))
	bu = yv
bG:
	if bu == 0 {
		goto h5
	}
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	yB = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if yB&-2 != 2 {
		J = k
		K = mP
		L = n
		N = G
		goto e
	}
	yC = *(*int32)(unsafe.Add(a, uint32(bu)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	if yD&-2 != 2 {
		J = k
		K = mP
		L = n
		N = G
		goto e
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	yE = *(*int32)(unsafe.Add(a, uint32(mR)))
	if yE != 1 {
		goto ai
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	yF = *(*int32)(unsafe.Add(a, uint32(mS)))
	if yF != 0 {
		goto h6
	}
h7:
	m.StepsLeft = b - 1
	zw = Fn17716(m, n, bs, bu)
	a = m.M
	b = m.StepsLeft
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
ai:
	nH = bs + 1
	if n == 0 {
		goto h8
	}
	zB = *(*int32)(unsafe.Add(a, uint32(n)))
	nI = zB
h9:
	if nH < nI {
		bs = nH
		goto h4
	}
y:
	gI = aq + 1
	if b3 == 0 {
		goto ia
	}
	zC = *(*int32)(unsafe.Add(a, uint32(b3)))
	nJ = zC
ib:
	if gI < nJ {
		aq = gI
		goto hW
	}
	I = k
	cf = H
	aX = n
	nK = gI
	bx = G
	goto hT
hX:
	if k == 0 {
		dE = k
		dF = n
		dG = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 41
	mI = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	x6 = m.T0[x5].(func(*base.Module, int32, int32) int32)(m, mI, k)
	a = m.M
	b = m.StepsLeft
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	if x6 == 0 {
		J = k
		K = mI
		L = n
		N = G
		goto e
	}
	goto hY
hZ:
	if n == 0 {
		goto ic
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(n)))
	mJ = x8
id:
	if mJ <= 0 {
		goto y
	}
	dl = 0
	b4 = dl
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 0
	if base.B2i32(n == gk)|base.B2i32(b4 < gk) != 0 {
		dm = gk
		goto bH
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if x9 <= b4 {
		dm = 0
		goto bH
	}
	ya = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(ya+b4<<2)))
	dm = yb
bH:
	yc = *(*int32)(unsafe.Add(a, uint32(dm)))
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	if yd&-2 != 2 {
		J = k
		K = dl
		L = n
		N = G
		goto e
	}
	ye = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	if yf == 0 {
		goto ig
	}
	if k == 0 {
		J = k
		K = dl
		L = n
		N = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 46
	yh = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	yi = m.T0[yh].(func(*base.Module, int32, int32) int32)(m, 0, k)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	if yi != 0 {
		goto y
	}
	J = k
	K = dl
	L = n
	N = G
	goto e
ic:
	mJ = -1
	goto id
ig:
	mK = b4 + 1
	if n == 0 {
		goto ih
	}
	yg = *(*int32)(unsafe.Add(a, uint32(n)))
	mL = yg
ii:
	if mL <= mK {
		goto y
	}
	b4 = mK
	goto ie
ih:
	mL = -1
	goto ii
h0:
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = 0
	goto h1
h2:
	mN = -1
	goto h3
h5:
	yw = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	if yx != 1 {
		goto ai
	}
	if k == 0 {
		dE = k
		dF = n
		dG = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 46
	mO = 0
	yy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	yz = m.T0[yy].(func(*base.Module, int32, int32) int32)(m, mO, k)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	if yz != 0 {
		goto y
	}
	J = k
	K = mO
	L = n
	N = G
	goto e
ij:
	if k == 0 {
		dE = k
		dF = n
		dG = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 46
	nG = 0
	zy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	zz = m.T0[zy].(func(*base.Module, int32, int32) int32)(m, nG, k)
	a = m.M
	b = m.StepsLeft
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	if zz == 0 {
		J = k
		K = nG
		L = n
		N = G
		goto e
	}
	goto ai
h6:
	ar = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	as = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mQ)+8))
	if gq != 0 {
		goto ik
	}
	r = 0
il:
	gr = 0
	b5 = m.G0
	aR = b5 + -64
	m.G0 = aR
	mW = 1
	if base.B2i32(as == gr)|base.B2i32(ar == as) != 0 {
		ce = mW
		goto K
	}
	if ar == 0 {
		goto L
	}
	if as == 0 {
		goto im
	}
	yI = *(*int32)(unsafe.Add(a, uint32(as)))
	mX = yI
in:
	if mX <= 0 {
		ce = mW
		goto K
	}
	b6 = gr
	gs = gr
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 0
	if base.B2i32(as == gt)|base.B2i32(b6 < gt) != 0 {
		az = gt
		goto bI
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if yJ <= b6 {
		az = 0
		goto bI
	}
	yK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	yL = *(*int32)(unsafe.Add(a, uint32(yK+b6<<2)))
	az = yL
bI:
	bv = b5 + -48
	aS = 0
	if az == aS {
		aT = aS
		goto r
	}
	yM = *(*int32)(unsafe.Add(a, uint32(az)))
	switch yM {
	case 0:
		goto ip
	case 1:
		goto iq
	default:
		aT = aS
	}
r:
	if aT == 0 {
		goto L
	}
	if ar == 0 {
		goto ir
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	nd = y6
is:
	if nd <= gs {
		goto L
	}
	bw = gs
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 0
	if base.B2i32(ar == gw)|base.B2i32(bw < gw) != 0 {
		aA = gw
		goto bJ
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if y7 <= bw {
		aA = 0
		goto bJ
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8+bw<<2)))
	aA = y9
bJ:
	aU = b5 + -16
	ca = b5 + -32
	aV = 0
	if aA == aV {
		aW = aV
		goto s
	}
	za = *(*int32)(unsafe.Add(a, uint32(aA)))
	switch za {
	case 0:
		goto iu
	case 1:
		goto iv
	default:
		aW = aV
	}
s:
	if aW == 0 {
		goto L
	}
	gz = 0
	if r == gz {
		gD = gz
		goto bK
	}
	gA = ca
	gB = aR
	nt = r
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if nu == nv {
		goto ix
	}
	gD = nu - nv
bK:
	if 0 <= gD {
		goto iy
	}
	nE = bw + 1
	if ar == 0 {
		goto iz
	}
	zv = *(*int32)(unsafe.Add(a, uint32(ar)))
	nF = zv
iA:
	if nE < nF {
		bw = nE
		goto it
	}
L:
	ce = 0
K:
	m.G0 = aR - -64
	if ce == 0 {
		goto ij
	}
	goto h7
ik:
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+1)))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	mT = yG | yH<<8
	if mT == 2 {
		goto iB
	}
	mU = 0
iC:
	if mT == 1 {
		goto iD
	}
	mV = mU
iE:
	r = mV
	goto il
iB:
	mU = 16
	goto iC
iD:
	mV = 4
	goto iE
im:
	mX = -1
	goto in
M:
	nc = r - b9
	if nc != 0 {
		goto iF
	}
iG:
	aT = 1
	goto r
bL:
	na = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv == 0 {
		b9 = na
		goto M
	}
	nb = aR + na - 1
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	y4 = y3 | int32(base.Ui32(int32(255))>>(uint(8-gv)%32))
	*(*uint8)(unsafe.Add(a, uint32(nb))) = uint8(y4)
	y5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	b9 = y5
	goto M
iq:
	yU = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(yU)))
	dr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(r) < uint32(dr) {
		aT = aS
		goto r
	}
	m4 = 0
	if dr == m4 {
		ds = m4
		goto bM
	}
	if dr != 0 {
		goto iH
	}
iI:
	m5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	yW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m6 = yW & 7
	if m6 == 0 {
		ds = m5
		goto bM
	}
	m7 = bv + m5 - 1
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	yY = yX & (int32(-256) >> (uint(8-m6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(yY)
	yZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	ds = yZ
bM:
	m8 = r - ds
	if m8 != 0 {
		goto iJ
	}
iK:
	y0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(y0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(r) < uint32(du) {
		aT = aS
		goto r
	}
	m9 = 0
	if du == m9 {
		b9 = m9
		goto M
	}
	if du != 0 {
		goto iL
	}
iM:
	y2 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	gu = dt
	gv = y2 & 7
	goto bL
ip:
	b7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(r) < uint32(dn) {
		aT = aS
		goto r
	}
	mY = 0
	if dn == mY {
		do = mY
		goto bN
	}
	if dn != 0 {
		goto iN
	}
iO:
	mZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	yO = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	m0 = yO & 7
	if m0 == 0 {
		do = mZ
		goto bN
	}
	m1 = bv + mZ - 1
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	yQ = yP & (int32(-256) >> (uint(8-m0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m1))) = uint8(yQ)
	yR = *(*int32)(unsafe.Add(a, uint32(b7)))
	do = yR
bN:
	m2 = r - do
	if m2 != 0 {
		goto iP
	}
iQ:
	dp = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(r) < uint32(dq) {
		aT = aS
		goto r
	}
	m3 = 0
	if dq == m3 {
		b9 = m3
		goto M
	}
	if dq != 0 {
		goto iR
	}
iS:
	yT = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	gu = dp
	gv = yT & 7
	goto bL
iN:
	yN = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	base.MemoryCopy(m, bv, yN, dn)
	goto iO
iP:
	base.MemoryFill(m, bv+do, int32(0), m2)
	goto iQ
iR:
	yS = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	base.MemoryCopy(m, aR, yS, dq)
	goto iS
iH:
	yV = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	base.MemoryCopy(m, bv, yV, dr)
	goto iI
iJ:
	base.MemoryFill(m, bv+ds, int32(0), m8)
	goto iK
iL:
	y1 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	base.MemoryCopy(m, aR, y1, du)
	goto iM
iF:
	base.MemoryFill(m, b9+aR, int32(255), nc)
	goto iG
ir:
	nd = -1
	goto is
N:
	ns = r - cd
	if ns != 0 {
		goto iT
	}
iU:
	aW = 1
	goto s
bO:
	nq = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy == 0 {
		cd = nq
		goto N
	}
	nr = ca + nq - 1
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	zs = zr | int32(base.Ui32(int32(255))>>(uint(8-gy)%32))
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(zs)
	zt = *(*int32)(unsafe.Add(a, uint32(gx)))
	cd = zt
	goto N
iv:
	zi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(zi)))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if uint32(r) < uint32(dz) {
		aW = aV
		goto s
	}
	nk = 0
	if dz == nk {
		dA = nk
		goto bP
	}
	if dz != 0 {
		goto iV
	}
iW:
	nl = *(*int32)(unsafe.Add(a, uint32(cc)))
	zk = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	nm = zk & 7
	if nm == 0 {
		dA = nl
		goto bP
	}
	nn = aU + nl - 1
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(nn))))
	zm = zl & (int32(-256) >> (uint(8-nm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(zm)
	zn = *(*int32)(unsafe.Add(a, uint32(cc)))
	dA = zn
bP:
	no = r - dA
	if no != 0 {
		goto iX
	}
iY:
	zo = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(zo)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if uint32(r) < uint32(dC) {
		aW = aV
		goto s
	}
	np = 0
	if dC == np {
		cd = np
		goto N
	}
	if dC != 0 {
		goto iZ
	}
i0:
	zq = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	gx = dB
	gy = zq & 7
	goto bO
iu:
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if uint32(r) < uint32(dv) {
		aW = aV
		goto s
	}
	ne = 0
	if dv == ne {
		dw = ne
		goto bQ
	}
	if dv != 0 {
		goto i1
	}
i2:
	nf = *(*int32)(unsafe.Add(a, uint32(cb)))
	zc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ng = zc & 7
	if ng == 0 {
		dw = nf
		goto bQ
	}
	nh = aU + nf - 1
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	ze = zd & (int32(-256) >> (uint(8-ng) % 32))
	*(*uint8)(unsafe.Add(a, uint32(nh))) = uint8(ze)
	zf = *(*int32)(unsafe.Add(a, uint32(cb)))
	dw = zf
bQ:
	ni = r - dw
	if ni != 0 {
		goto i3
	}
i4:
	dx = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if uint32(r) < uint32(dy) {
		aW = aV
		goto s
	}
	nj = 0
	if dy == nj {
		cd = nj
		goto N
	}
	if dy != 0 {
		goto i5
	}
i6:
	zh = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	gx = dx
	gy = zh & 7
	goto bO
i1:
	zb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	base.MemoryCopy(m, aU, zb, dv)
	goto i2
i3:
	base.MemoryFill(m, aU+dw, int32(0), ni)
	goto i4
i5:
	zg = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	base.MemoryCopy(m, ca, zg, dy)
	goto i6
iV:
	zj = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	base.MemoryCopy(m, aU, zj, dz)
	goto iW
iX:
	base.MemoryFill(m, aU+dA, int32(0), no)
	goto iY
iZ:
	zp = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	base.MemoryCopy(m, ca, zp, dC)
	goto i0
iT:
	base.MemoryFill(m, cd+ca, int32(255), ns)
	goto iU
ix:
	gC = 1
	nw = nt - gC
	if nw != 0 {
		gA = gA + gC
		gB = gB + gC
		nt = nw
		goto iw
	}
	gD = gz
	goto bK
iy:
	dD = 0
	if r == dD {
		gH = dD
		goto bR
	}
	gE = aU
	gF = b5 + -48
	nx = r
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if ny == nz {
		goto i8
	}
	gH = ny - nz
bR:
	if 0 < gH {
		ce = dD
		goto K
	}
	nB = 1
	nC = b6 + nB
	if as == 0 {
		goto i9
	}
	zu = *(*int32)(unsafe.Add(a, uint32(as)))
	nD = zu
ja:
	if nD <= nC {
		ce = nB
		goto K
	}
	b6 = nC
	gs = bw
	goto io
i8:
	gG = 1
	nA = nx - gG
	if nA != 0 {
		gE = gE + gG
		gF = gF + gG
		nx = nA
		goto i7
	}
	gH = dD
	goto bR
i9:
	nD = -1
	goto ja
iz:
	nF = -1
	goto iA
h8:
	nI = -1
	goto h9
ia:
	nJ = -1
	goto ib
hU:
	if gJ == 0 {
		goto jb
	}
	zD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	nL = zD
jc:
	if nL <= 0 {
		J = I
		K = 1
		L = aX
		N = bx
		goto e
	}
	gK = 0
	cg = gK
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	gM = 0
	if base.B2i32(gL == gM)|base.B2i32(cg < gM) != 0 {
		ch = gM
		goto bS
	}
	zE = *(*int32)(unsafe.Add(a, uint32(gL)))
	if zE <= cg {
		ch = 0
		goto bS
	}
	zF = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(zF+cg<<2)))
	ch = zG
bS:
	zH = *(*int32)(unsafe.Add(a, uint32(ch)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	if zI&-2 != 2 {
		J = I
		K = gK
		L = aX
		N = bx
		goto e
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	if zK != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	zL = Fn17707(m, aX, ch)
	a = m.M
	b = m.StepsLeft
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	if zL < 0 {
		goto aj
	}
	if I == 0 {
		J = I
		K = gK
		L = aX
		N = bx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I)+100)) = cf
	*(*int32)(unsafe.Add(a, uint32(I)+92)) = nK
	*(*int32)(unsafe.Add(a, uint32(I)+96)) = 46
	zN = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m.StepsLeft = b - 1
	zO = m.T0[zN].(func(*base.Module, int32, int32) int32)(m, 0, I)
	a = m.M
	b = m.StepsLeft
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	if zO != 0 {
		goto aj
	}
	dE = I
	dF = aX
	dG = bx
	goto J
jb:
	nL = -1
	goto jc
aj:
	nM = cg + 1
	nN = *(*int32)(unsafe.Add(a, uint32(cf)+172))
	if nN == 0 {
		goto je
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = zQ
jf:
	if nM < nO {
		cg = nM
		goto jd
	}
	goto hV
je:
	nO = -1
	goto jf
}
func Fn20947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, mR, h, fc, mS, V, fd, fe, bZ, mT, ff, mU, mV, fg, mW, af int32
	var mX, r, mY, aV, fh, fi, b0, mZ, fj, m0, m1, fk, m2, k, aW, fl int32
	var fm, b1, m3, fn, m4, m5, fo, m6, aB, m7, s, m8, fp, m9, na, o int32
	var nb, nc, fq, nd, ne, nf, ng, fr, nh, fs, ni, ft, nj, fu, aX, nk int32
	var aY, nl, fv, fw, nm, b2, nn, fx, fy, no, i, j, p, c, np, fz int32
	var nq, e, fA, fB, W, fC, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, fD, fE, fF, nC, nD, fG, fH, nE, fI, fJ, nF, fK, fL, nG, fM int32
	var nH, fN, fO, fP, nI, fQ, fR, nJ, fS, nK, fT, nL, nM, nN, nO, fU int32
	var fV, nP, b3, fW, fX, nQ, nR, fY, nS, fZ, nT, nU, R, f0, nV, t int32
	var ag, f1, nW, f2, nX, f3, nY, nZ, n0, b4, n1, n2, n3, al, n4, n5 int32
	var f4, I, n6, n7, b5, n8, n9, oa, f5, f6, ob, b6, oc, od, oe, b7 int32
	var of, og, b8, oh, oi, oj, ok, f7, b9, ol, f8, f9, ga, om, on, oo int32
	var op, oq, ca, gb, or, cb, os, ot, ou, ov, ow, ox, oy, oz, oA, cc int32
	var gc, cd, gd, ge, gf, gg, gh, gi, ce, gj, gk, gl, gm, gn, gp, gq int32
	var aZ, oB, oC, oD, a0, oE, oF, gr, oG, gs, oH, aC, gt, gu, oI, oJ int32
	var gv, oK, oL, oM, oN, oO, gw, cf, gx, oP, oQ, oR, oS, gy, oT, gz int32
	var a1, a2, F, oU, oV, oW, oX, cg, oY, gA, oZ, gB, o0, ch, gC, gD int32
	var o1, o2, a3, gE, am, an, gF, gG, ci, cj, ck, gH, cl, gI, gJ, cm int32
	var cn, o3, gK, o4, gL, gM, gN, gO, co, o5, o6, o7, ah, cp, o8, gP int32
	var o9, gQ, gR, pa, gS, cq, pb, pc, ao, aa, cr, pd, pe, pf, pg, ph int32
	var pi, pj, pk, gT, gU, pl, E, l, a4, pm, pn, D, ai, gV, gW, po int32
	var gX, pp, pq, pr, gY, gZ, ps, pt, pu, pv, g0, pw, cs, g1, px, a5 int32
	var g2, g3, g4, g5, py, pz, g6, pA, aD, g7, ct, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, cu, g8, g9, pK, cv, cw, cx, ha, hb, cy, hc, hd int32
	var pL, pM, he, hf, hg, pN, pO, hh, hi, hj, pP, pQ, hk, hl, pR, hm int32
	var hn, a6, ap, ho, hp, hq, hr, hs, ht, hu, cz, cA, cB, a7, cC, hv int32
	var hw, cD, hx, hy, hz, hA, cE, hB, cF, hC, hD, pS, hE, hF, pT, cG int32
	var cH, pU, hG, hH, a8, pV, hI, pW, pX, pY, pZ, p0, cI, p1, S, L int32
	var a9, hJ, p2, J, p3, aq, hK, cJ, p4, hL, p5, p6, hM, ab, p7, hN int32
	var aE, p8, cK, p9, hO, cL, aF, ba, hP, hQ, qa, hR, qb, qc, aG, hS int32
	var qd, hT, qe, qf, bb, hU, qg, hV, hW, qh, qi, qj, hX, ac, hY, hZ int32
	var cM, qk, h0, bc, ql, h1, cN, h2, h3, cO, h4, h5, qm, qn, h6, cP int32
	var cQ, h7, h8, h9, ar, aH, bd, ia, qo, qp, ib, ic, id, qq, qr, ie int32
	var ig, qs, qt, ih, qu, ii, ij, ik, qv, qw, il, im, qx, in, io, qy int32
	var cR, cS, qz, ip, iq, ir, cT, qA, is, be, it, iu, iv, as, iw, ix int32
	var iy, iz, iA, iB, iC, cU, cV, cW, bf, cX, iD, iE, cY, iF, iG, iH int32
	var iI, cZ, iJ, aI, iK, iL, qB, iM, iN, qC, c0, c1, qD, iO, iP, iQ int32
	var aJ, c2, iR, c3, qE, iS, iT, iU, O, bg, at, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, qF, qG, v, d, n, f, g, w, q, x, u int32
	var y, z, A, c4, qH, qI, qJ, qK, qL, c5, qM, iV, qN, qO, qP, qQ int32
	var qR, qS, c6, qT, qU, qV, iW, iX, qW, c7, iY, G, qX, c8, c9, qY int32
	var da, iZ, db, dc, qZ, dd, i0, de, df, q0, dg, i1, dh, di, q1, dj int32
	var i2, dk, dl, q2, dm, i3, dn, do, q3, dp, i4, dq, dr, q4, ds, i5 int32
	var i6, q5, dt, U, du, i7, B, q6, q7, dv, dw, i8, i9, C, dx, Y int32
	var au, aK, ja, q8, av, dy, jb, dz, jc, dA, aw, aL, dB, dC, dD, jd int32
	var dE, ad, je, dF, jf, dG, q9, jg, ax, dH, jh, dI, ra, ji, jj, aM int32
	var jk, dJ, br, bs, dK, dL, jl, jm, ay, jn, jo, jp, jq, jr, js, jt int32
	var ju, dM, az, rb, bt, jv, dN, rc, jw, jx, jy, dO, jz, jA, jB, rd int32
	var jC, dP, jD, jE, jF, dQ, dR, dS, jG, jH, aN, dT, dU, aO, jI, re int32
	var bu, dV, dW, dX, jJ, dY, jK, jL, dZ, aP, jM, d0, bv, d1, jN, d2 int32
	var rf, jO, jP, d3, jQ, d4, d5, d6, jR, jS, d7, d8, d9, ea, jT, jU int32
	var eb, ec, bw, rg, ed, ee, jV, ef, jW, jX, rh, jY, ri, eg, jZ, H int32
	var rj, eh, ei, rk, ej, j0, ek, el, rl, em, j1, en, eo, rm, ep, j2 int32
	var eq, er, rn, es, j3, et, eu, ro, ev, j4, ew, ex, rp, ey, j5, ez int32
	var eA, rq, eB, j6, j7, rr, j8, j9, rs, rt, ru, ka, rv, eC, kb, rw int32
	var rx, eD, kc, ry, eE, kd, ke, kf, kg, kh, rz, rA, rB, rC, aA, rD int32
	var rE, Z, T, rF, rG, rH, rI, rJ, rK, ki, eF, rL, ae, aj, rM, kj int32
	var rN, rO, eG, rP, kk, kl, km, aQ, bx, eH, kn, ko, kp, kq, kr, eI int32
	var ks, aR, rQ, aS, rR, rS, by, eJ, eK, rT, kt, ku, rU, kv, rV, kw int32
	var kx, bz, ky, kz, kA, rW, kB, kC, kD, rX, kE, rY, rZ, r0, r1, r2 int32
	var kF, r3, eL, r4, kG, r5, eM, r6, aT, r7, eN, kH, eO, eP, eQ, bA int32
	var kI, eR, eS, eT, kJ, eU, eV, eW, bB, kK, eX, eY, ak, aU, kL, kM int32
	var eZ, bC, e0, e1, kN, kO, e2, kP, kQ, kR, kS, kT, kU, r8, kV, kW int32
	var e3, bD, e4, e5, kX, kY, e6, kZ, k0, k1, k2, k3, k4, r9, bE, sa int32
	var bF, sb, sc, e7, bG, sd, k5, e8, k6, se, sf, k7, k8, e9, sg, k9 int32
	var sh, si, sj, sk, sl, sm, sn, fa, fb, la, so, sp, sq, P, Q, lb int32
	var bH, bI, bJ, lc, bK, ld, le, sr, lf, bL, lg, lh, ss, li, bM, lj int64
	var lk, st, ll, bN, lm, ln, su, lo, bO, lp, lq, sv, lr, bP, ls, lt int64
	var sw, lu, bQ, lv, lw, sx, lx, K, ly, lz, lA, lB, sy, lC, lD, lE int64
	var lF, sz, lG, lH, lI, lJ, sA, lK, lL, lM, lN, sB, lO, lP, lQ, lR int64
	var sC, lS, lT, lU, lV, sD, lW, lX, lY, lZ, l5, sE, l6, l7, l8, l9 int64
	var sF, ma, X, mb, mc, md, me, sG, mf, mg, mh, mi, sH, mj, mk, ml int64
	var mm, sI, mn, mo, mp, mq, sJ, mr, bR, ms, mt, mu, mv, sK, sL, sM int64
	var sN, mw, bS, mx, my, sO, mz, bT, mA, mB, sP, mC, bU, mD, mE, sQ int64
	var mF, bV, mG, mH, sR, mI, bW, mJ, mK, sS, mL, bX, mM, mN, sT, mO int64
	var bY, mP, mQ, sU int64
	_, _, _, _, _, _, _, _, _ = q8, q9, ra, rb, rc, rd, re, rf, rg
	N = 0
	mR = m.G0
	h = mR - 16
	m.G0 = h
	fc = 11
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	V = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	if base.B2i32(V == N)|0 != 0 {
		af = N
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fd == 0 {
		af = N
		goto p
	}
	fe = V + 20
	bZ = fe
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ff = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	m.StepsLeft = b - 1
	mV = Fn26276(m, mU, 8442849)
	a = m.M
	b = m.StepsLeft
	if mV != 0 {
		goto aa
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	af = mW
p:
	if af == 0 {
		P = fc
		Q = h
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = b - 1
	r = Fn20783(m, mX, 8492823, 1)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	aV = 0
	if base.B2i32(V == aV)|0 != 0 {
		k = aV
		goto q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fh == 0 {
		k = aV
		goto q
	}
	fi = V + 20
	b0 = fi
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	fj = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	m.StepsLeft = b - 1
	m1 = Fn26276(m, m0, 8550563)
	a = m.M
	b = m.StepsLeft
	if m1 != 0 {
		goto ac
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(fj)+20))
	k = m2
q:
	aW = 0
	if base.B2i32(V == aW)|0 != 0 {
		aB = aW
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fl == 0 {
		aB = aW
		goto r
	}
	fm = V + 20
	b1 = fm
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	fn = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	m.StepsLeft = b - 1
	m5 = Fn26276(m, m4, 8411193)
	a = m.M
	b = m.StepsLeft
	if m5 != 0 {
		goto ae
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	aB = m6
r:
	if aB == 0 {
		P = fc
		Q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = aB
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = b - 1
	s = Fn20783(m, m7, 8804894, 1)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fp = Fn20793(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	if fp != 0 {
		P = fp
		Q = h
		goto d
	}
	na = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	o = m.T0[na].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if o == 0 {
		goto af
	}
	fx = 0
	m.StepsLeft = b - 1
	fy = Fn20793(m, l0, fx)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if fy != 0 {
		P = fy
		Q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	i = fx
	j = 1
z:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	m.StepsLeft = b - 1
	c = Fn20718(m, p, 3132, h+12)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fz != 0 {
		P = fz
		Q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+760)) = c
	nq = m.G0
	e = nq - 80
	m.G0 = e
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fB = 0
	base.MemoryFill(m, c, fB, int32(3132))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = fB
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bH
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	m.StepsLeft = b - 1
	fC = Fn20813(m, l0, 25236112, c)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fC
	if fC != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	ny = Fn20809(m, l0, e+76)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if nA != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if nB != 1 {
		goto A
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(fD) < 4 {
		goto A
	}
	if uint32(ny) < 5 {
		fE = fD
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if c4 != 0 {
		goto ah
	}
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.G0 = n + 80
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c5
	if c5 != 0 {
		P = c5
		Q = g
		goto d
	}
	if v < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+3084)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+3080)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+3076)) = y
	iV = v & 65535
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = iV
	if w == 0 {
		goto C
	}
	qN = *(*int32)(unsafe.Add(a, uint32(f)+936))
	if qN == 0 {
		goto C
	}
	qO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+272)))
	if uint32(qO) <= uint32(qP) {
		goto ak
	}
C:
	qQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = qQ
ak:
	qR = *(*int32)(unsafe.Add(a, uint32(d)+1500))
	if qR == 65535 {
		goto al
	}
am:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if qS&1 != 0 {
		goto an
	}
ao:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1432)))
	if qU == 0 {
		goto ap
	}
aq:
	iX = *(*int32)(unsafe.Add(a, uint32(d)+1428))
	if iX == 0 {
		goto ar
	}
	c7 = iX
as:
	iY = c7 >> 31
	G = c7 ^ iY - iY
	if G == 65536 {
		goto at
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	c9 = 0
	lc = base.I64_extend_i32_s(G)
	qY = base.B2i32(G < c9)
	if G < c9 {
		goto au
	}
	bK = lc
av:
	if bK == 0 {
		goto aw
	}
	ld = base.I64_extend_i32_s(c8)
	if c8 < 0 {
		goto ax
	}
	le = ld
ay:
	sr = base.I64_div_u_s(le<<16+int64(uint64(bK)>>1), bK)
	da = base.I32_wrap_i64(sr)
az:
	if base.B2i32(c8 < 0)^qY != 0 {
		goto aA
	}
	iZ = da
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+1436)) = iZ
	db = *(*int32)(unsafe.Add(a, uint32(d)+1416))
	dc = 0
	lf = base.I64_extend_i32_s(G)
	qZ = base.B2i32(G < dc)
	if G < dc {
		goto aC
	}
	bL = lf
aD:
	if bL == 0 {
		goto aE
	}
	lg = base.I64_extend_i32_s(db)
	if db < 0 {
		goto aF
	}
	lh = lg
aG:
	ss = base.I64_div_u_s(lh<<16+int64(uint64(bL)>>1), bL)
	dd = base.I32_wrap_i64(ss)
aH:
	if base.B2i32(db < 0)^qZ != 0 {
		goto aI
	}
	i0 = dd
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+1416)) = i0
	de = *(*int32)(unsafe.Add(a, uint32(d)+1424))
	df = 0
	li = base.I64_extend_i32_s(G)
	q0 = base.B2i32(G < df)
	if G < df {
		goto aK
	}
	bM = li
aL:
	if bM == 0 {
		goto aM
	}
	lj = base.I64_extend_i32_s(de)
	if de < 0 {
		goto aN
	}
	lk = lj
aO:
	st = base.I64_div_u_s(lk<<16+int64(uint64(bM)>>1), bM)
	dg = base.I32_wrap_i64(st)
aP:
	if base.B2i32(de < 0)^q0 != 0 {
		goto aQ
	}
	i1 = dg
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+1424)) = i1
	dh = *(*int32)(unsafe.Add(a, uint32(d)+1420))
	di = 0
	ll = base.I64_extend_i32_s(G)
	q1 = base.B2i32(G < di)
	if G < di {
		goto aS
	}
	bN = ll
aT:
	if bN == 0 {
		goto aU
	}
	lm = base.I64_extend_i32_s(dh)
	if dh < 0 {
		goto aV
	}
	ln = lm
aW:
	su = base.I64_div_u_s(ln<<16+int64(uint64(bN)>>1), bN)
	dj = base.I32_wrap_i64(su)
aX:
	if base.B2i32(dh < 0)^q1 != 0 {
		goto aY
	}
	i2 = dj
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+1420)) = i2
	dk = *(*int32)(unsafe.Add(a, uint32(d)+1428))
	dl = 0
	lo = base.I64_extend_i32_s(G)
	q2 = base.B2i32(G < dl)
	if G < dl {
		goto a0
	}
	bO = lo
a1:
	if bO == 0 {
		goto a2
	}
	lp = base.I64_extend_i32_s(dk)
	if dk < 0 {
		goto a3
	}
	lq = lp
a4:
	sv = base.I64_div_u_s(lq<<16+int64(uint64(bO)>>1), bO)
	dm = base.I32_wrap_i64(sv)
a5:
	if base.B2i32(dk < 0)^q2 != 0 {
		goto a6
	}
	i3 = dm
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+1428)) = i3
	dn = *(*int32)(unsafe.Add(a, uint32(d)+1440))
	do = 0
	lr = base.I64_extend_i32_s(G)
	q3 = base.B2i32(G < do)
	if G < do {
		goto a8
	}
	bP = lr
a9:
	if bP == 0 {
		goto ba
	}
	ls = base.I64_extend_i32_s(dn)
	if dn < 0 {
		goto bb
	}
	lt = ls
bc:
	sw = base.I64_div_u_s(lt<<16+int64(uint64(bP)>>1), bP)
	dp = base.I32_wrap_i64(sw)
bd:
	if base.B2i32(dn < 0)^q3 != 0 {
		goto be
	}
	i4 = dp
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+1440)) = i4
	dq = *(*int32)(unsafe.Add(a, uint32(d)+1444))
	dr = 0
	lu = base.I64_extend_i32_s(G)
	q4 = base.B2i32(G < dr)
	if G < dr {
		goto bg
	}
	bQ = lu
bh:
	if bQ == 0 {
		goto bi
	}
	lv = base.I64_extend_i32_s(dq)
	if dq < 0 {
		goto bj
	}
	lw = lv
bk:
	sx = base.I64_div_u_s(lw<<16+int64(uint64(bQ)>>1), bQ)
	ds = base.I32_wrap_i64(sx)
bl:
	if base.B2i32(dq < 0)^q4 != 0 {
		goto bm
	}
	i5 = ds
bn:
	i6 = i5
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+1444)) = i6 >> 16
	q5 = int32(*(*int16)(unsafe.Add(a, uint32(d)+1442)))
	*(*int32)(unsafe.Add(a, uint32(d)+1440)) = q5
	dt = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if dt != 0 {
		goto bp
	}
bq:
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+1500))
	if q != 0 {
		goto br
	}
	bF = j9
bs:
	if w|base.B2i32(bF != 65535) == 0 {
		goto bt
	}
	if base.B2i32(q == 0)|base.B2i32(bF == 65535) != 0 {
		e7 = q
		goto D
	}
	sc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sc | 4096
	e7 = 1
D:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if 0 < bG {
		goto bu
	}
bv:
	if base.B2i32(bF != 65535)&e7 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 281489831782755
	k8 = 0
	m.StepsLeft = b - 1
	e9 = Fn20777(m, 25232904, k8, g, k8)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e9
	if e9 == 0 {
		goto E
	}
	k9 = e9 & 255
	if k9 == 163 {
		goto E
	}
	if k9 != 7 {
		goto s
	}
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	sh = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if sh != 0 {
		goto l
	}
	si = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bG == si {
		goto l
	}
	sj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	sk = *(*int32)(unsafe.Add(a, uint32(sj+bG<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = sk
l:
	sl = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if sl == 0 {
		goto s
	}
	sm = 7
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(sm)
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	sn = *(*int32)(unsafe.Add(a, uint32(d)+148))
	switch sn {
	case 0:
		fa = 1094995778
		fb = 0
		goto F
	case 1:
		goto bw
	default:
	}
	fa = 1094992451
	fb = 2
F:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fa
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(fb)
	la = 0
	m.StepsLeft = b - 1
	so = Fn20777(m, 25232864, la, g, la)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = so
s:
	sq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = sq
	Q = g
d:
	m.G0 = Q + 16
	m.StepsLeft = b
	return P
aa:
	fg = bZ + 4
	if uint32(fg) < uint32(fe+fd<<2) {
		bZ = fg
		goto Z
	}
	af = N
	goto p
a:
	m.StepsLeft = b
	return 0
ac:
	fk = b0 + 4
	if uint32(fk) < uint32(fi+fh<<2) {
		b0 = fk
		goto ab
	}
	k = aV
	goto q
ae:
	fo = b1 + 4
	if uint32(fo) < uint32(fm+fl<<2) {
		b1 = fo
		goto ad
	}
	aB = aW
	goto r
af:
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if nc != 1330926671 {
		P = 2
		Q = h
		goto d
	}
	fq = 0
	if l2 < fq {
		P = fq
		Q = h
		goto d
	}
	nd = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	ne = m.T0[nd].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1751474532, l0, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne == 0 {
		goto bx
	}
	fs = 1
	ni = *(*int32)(unsafe.Add(a, uint32(af)+32))
	m.StepsLeft = b - 1
	ft = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	fu = ft & 255
	if fu == 142 {
		aX = fs
		goto G
	}
	if fu != 0 {
		P = ft
		Q = h
		goto d
	}
	aX = fs
G:
	nk = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	aY = m.T0[nk].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1128678962, l0, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aY
	if aY == 0 {
		goto by
	}
	if aY&255 != 142 {
		P = aY
		Q = h
		goto d
	}
	fw = 0
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	b2 = m.T0[nm].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1128678944, l0, fw)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b2
	if b2 == 0 {
		i = fw
		j = aX
		goto z
	}
	P = b2
	Q = h
	goto d
bx:
	ng = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.StepsLeft = b - 1
	fr = m.T0[ng].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if fr == 0 {
		aX = N
		goto G
	}
	P = fr
	Q = h
	goto d
by:
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+780)) = uint8(fv)
	i = fv
	j = aX
	goto z
B:
	m.StepsLeft = b - 1
	fF = Fn20793(m, l0, W+fE&255)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fF
	if fF != 0 {
		goto bz
	}
	if i != 0 {
		goto bA
	}
	fK = 0
	m.StepsLeft = b - 1
	fL = Fn21016(m, c+36, l0, fK, fK)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fL
	if fL != 0 {
		goto bB
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(fM) < 2 {
		goto H
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(fM) <= uint32(nH) {
		goto H
	}
	if j != 0 {
		goto bC
	}
	fN = 3
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fN
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
ag:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ns == 2 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bG:
	m.StepsLeft = b - 1
	nu = Fn20792(m, l0, e+76)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = nu
	nw = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if nw != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	fE = nx
	goto B
bE:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if 4 < uint32(nt) {
		goto bG
	}
	goto bF
bz:
	if j == 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
I:
	nO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+1356)) = nO
	if j != 0 {
		goto bH
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(nP) < 2 {
		b3 = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+1272)) = 0
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1264)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+1256)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = bI
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = nD
	fG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = fG
	m.StepsLeft = b - 1
	fH = Fn20794(m, l0, fG)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fH
	if fH != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	fI = 1
	m.StepsLeft = b - 1
	fJ = Fn21016(m, c+108, l0, fI, fI)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fJ
	if fJ != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	goto I
bB:
	if j == 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
H:
	fO = 0
	m.StepsLeft = b - 1
	fP = Fn21016(m, c+1240, l0, fO, fO)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fP
	if fP != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	fQ = e + 40
	m.StepsLeft = b - 1
	fR = Fn21016(m, fQ, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fR
	if fR != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	fS = Fn21016(m, c+108, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fS
	if fS != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	fT = Fn21017(m, fQ, c+1360, c+1364, c+1368)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fT
	if fT != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nN = *(*int32)(unsafe.Add(a, uint32(c)+1252))
	if uint32(nM) <= uint32(nN) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bC:
	fN = 2
	goto bD
J:
	if l2 < 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i != 0 {
		goto bI
	}
	fW = 4096
bJ:
	m.StepsLeft = b - 1
	fX = Fn21018(m, c+1372, c+1240, b3, l0, W, fW, c, l1)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fX
	if fX != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	m.StepsLeft = b - 1
	fY = Fn20793(m, l0, nR+W)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fY
	if fY != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	fZ = Fn21016(m, c+1204, l0, 0, i)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fZ
	if fZ != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i == 0 {
		goto bK
	}
bL:
	R = c + 3108
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	nV = m.G0
	t = nV - 16
	m.G0 = t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f0 == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	f1 = Fn20793(m, l0, f0+W)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f1
	if f1 != 0 {
		F = N
		goto c
	}
	m.StepsLeft = b - 1
	f2 = Fn20794(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f2
	if f2 != 0 {
		F = N
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	nY = Fn20792(m, l0, t+12)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n0 != 0 {
		F = N
		goto c
	}
	if nY != 1 {
		goto bN
	}
	b4 = t + 12
	m.StepsLeft = b - 1
	n1 = Fn20796(m, l0, b4)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n3 != 0 {
		F = N
		goto c
	}
	m.StepsLeft = b - 1
	al = Fn20792(m, l0, b4)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n5 != 0 {
		F = N
		goto c
	}
	f4 = 0
	m.StepsLeft = b - 1
	I = Fn20776(m, ag, 4, f4, al, f4, b4)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if n7 != 0 {
		F = I
		goto c
	}
	if al != 0 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	f6 = Fn20793(m, l0, n1+f3)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f6
	if f6 != 0 {
		F = I
		goto c
	}
	b6 = t + 12
	m.StepsLeft = b - 1
	oc = Fn20792(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(R)+8)) = uint16(oc)
	oe = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oe != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	b7 = Fn20792(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if og != 0 {
		F = I
		goto c
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b8
	m.StepsLeft = b - 1
	oh = Fn20776(m, ag, 4, b8, b7, b8, b6)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = oh
	oj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oj != 0 {
		F = I
		goto c
	}
	if b7 != 0 {
		goto bQ
	}
bR:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ
	m.StepsLeft = b - 1
	oB = Fn20776(m, ag, 8, aZ, al, aZ, t+12)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = oB
	oD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oD != 0 {
		F = I
		goto c
	}
	if al == 0 {
		a1 = aZ
		a2 = I
		goto t
	}
	a0 = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(I+a0<<2)))
	m.StepsLeft = b - 1
	gr = Fn20793(m, l0, oF+f3)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gr
	if gr != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	gs = Fn20794(m, l0, 4)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gs
	if gs != 0 {
		F = I
		goto c
	}
	aC = oE + a0<<3
	gt = t + 12
	m.StepsLeft = b - 1
	gu = Fn20792(m, l0, gt)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gu
	oJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oJ != 0 {
		F = I
		goto c
	}
	gv = 0
	m.StepsLeft = b - 1
	oK = Fn20776(m, ag, 4, gv, gu, gv, gt)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = oK
	oM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oM != 0 {
		F = I
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = oN + 1
	oO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if oO != 0 {
		goto bT
	}
bU:
	gz = a0 + 1
	if gz != al {
		a0 = gz
		goto bS
	}
	a1 = 0
	a2 = I
t:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a1
	F = a2
c:
	m.StepsLeft = b - 1
	Fn20720(m, ag, F)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oV != 0 {
		goto bV
	}
	cg = 0
bW:
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cg
	if cg != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c)+1532))
	m.StepsLeft = b - 1
	gA = Fn20793(m, l0, oY+W)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gA
	if gA != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	m.StepsLeft = b - 1
	gB = Fn21016(m, e+4, l0, 0, i)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gB
	if gB != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 256 < uint32(ch) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2020)) = ch
	gC = 0
	m.StepsLeft = b - 1
	gD = Fn20723(m, fA, 648, gC, ch, gC, e+76)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if o2 != 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a3 != 0 {
		goto bX
	}
	gN = 0
bY:
	if gN != 0 {
		goto bZ
	}
	gO = i
b0:
	if gO != 0 {
		goto m
	}
	co = c + 3048
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	o7 = m.G0
	ah = o7 - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	cp = Fn20793(m, l0, o6+W)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cp
	if cp != 0 {
		ao = cp
		goto j
	}
	m.StepsLeft = b - 1
	gP = Fn20809(m, l0, ah+12)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if gQ != 0 {
		ao = gQ
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = 0
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(gP)
	switch gP {
	case 0:
		cq = o5
		goto K
	default:
		ao = 3
	case 3:
		goto b1
	}
j:
	m.G0 = ah + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ao
m:
	aa = e + 4
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cr != 0 {
		goto b2
	}
b3:
	pi = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if pi == 0 {
		goto L
	}
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fV
	b3 = fU
	goto J
bH:
	fU = l2 & 65535
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(uint32(fU) < uint32(fV))|base.B2i32(l2 <= 0) != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 6
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
bI:
	fW = 12288
	goto bJ
L:
	pj = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	if pj == 0 {
		goto b5
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c)+1216))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pk
	gT = 0
	m.StepsLeft = b - 1
	gU = Fn21017(m, c+108, c+1352, gT, gT)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gU
	if gU != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	if i != 0 {
		bg = l2
		at = c
		bh = e
		bi = l1
		bj = h
		bk = i
		bl = j
		bm = r
		bn = p
		bo = k
		bp = s
		bq = o
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		bg = l2
		at = c
		bh = e
		bi = l1
		bj = h
		bk = i
		bl = j
		bm = r
		bn = p
		bo = k
		bp = s
		bq = o
		goto u
	}
	l = c + 1180
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+1472))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+1500))
	pn = m.G0
	D = pn - 16
	m.G0 = D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	if 3 <= uint32(a4) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4
	switch a4 - 1 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	if 229 < uint32(E) {
		goto v
	}
	hc = 0
	m.StepsLeft = b - 1
	hd = Fn20776(m, ai, 2, hc, E, hc, D+8)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hd
	pM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pM != 0 {
		goto k
	}
	he = E << 1
	if he == 0 {
		goto h
	}
	base.MemoryCopy(m, hd, int32(25236144), he)
h:
	if j&base.B2i32(pm != 65535) == 0 {
		goto f
	}
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = hl
	pR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if pR != 0 {
		a8 = hl
		goto M
	}
	hm = E & 3
	hn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = 0
	if 4 <= uint32(E) {
		goto b9
	}
	hv = a6
	hw = a6
ca:
	cD = hn + hw<<1
	hx = hm
	hy = hv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	hA = hy & 65535
	if uint32(hA) < uint32(hz) {
		goto cc
	}
	cE = hA
cd:
	hB = hx - 1
	if hB != 0 {
		cD = cD + 2
		hx = hB
		hy = cE
		goto cb
	}
	cF = cE
ce:
	hC = 0
	m.StepsLeft = b - 1
	hD = Fn20723(m, ai, 2, hC, cF+1, hC, D+12)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if hE != 0 {
		a8 = hE
		goto M
	}
	hF = 1
	pT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = E - hF
	cH = pT + E<<(uint(hF)%32) - 2
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	hG = 1
	*(*uint16)(unsafe.Add(a, uint32(hD+pU<<(uint(hG)%32)))) = uint16(cG)
	hH = cG - hG
	if uint32(hH) < uint32(E) {
		cG = hH
		cH = cH - 2
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cF
	a8 = 0
M:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a8
	hI = a8
cg:
	if hI != 0 {
		goto k
	}
	cI = 0
ch:
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cI
	if cI != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+1500))
	if p1 != 65535 {
		bg = l2
		at = c
		bh = e
		bi = l1
		bj = h
		bk = i
		bl = j
		bm = r
		bn = p
		bo = k
		bp = s
		bq = o
		goto u
	}
	S = c + 144
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+1476))
	hJ = 0
	p2 = m.G0
	J = p2 - 16
	m.G0 = J
	p3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if p3 == hJ {
		O = 3
		goto e
	}
	if 2 <= uint32(a9) {
		goto ci
	}
	ir = c + 156
	if a9&1 == 0 {
		goto cj
	}
	base.MemoryCopy(m, ir, int32(25237120), int32(512))
ck:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a9
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cT
	is = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if is == cT {
		goto cl
	}
	iQ = is
cm:
	aJ = c + 668
	c2 = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = aJ - 512
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	if base.B2i32(c3 == 0)|base.B2i32(uint32(iQ) < uint32(c3)) != 0 {
		goto N
	}
	qE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(qE+c3<<1))))
	if iS == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c2
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(iS)
co:
	iU = c2 + 1
	if iU != 257 {
		aJ = aJ + 2
		c2 = iU
		goto cn
	}
	O = 0
e:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	if O != 0 {
		v = l2
		d = c
		n = e
		f = l1
		g = h
		w = i
		q = j
		x = r
		u = p
		y = k
		z = s
		A = o
		goto b
	}
	bg = l2
	at = c
	bh = e
	bi = l1
	bj = h
	bk = i
	bl = j
	bm = r
	bn = p
	bo = k
	bp = s
	bq = o
u:
	m.StepsLeft = b - 1
	qF = Fn20949(m, at, b3)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at)+1348)) = qF
	v = bg
	d = at
	n = bh
	f = bi
	g = bj
	w = bk
	q = bl
	x = bm
	u = bn
	y = bo
	z = bp
	A = bq
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+2020)) = 0
	goto L
bK:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+1500))
	if nU == 65535 {
		goto cp
	}
	goto bL
bM:
	a1 = 0
	a2 = N
	goto t
bN:
	a1 = 3
	a2 = N
	goto t
bO:
	b5 = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n8 = Fn20796(m, l0, t+12)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b5+I))) = n8
	oa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oa != 0 {
		F = I
		goto c
	}
	f5 = b5 + 4
	if al<<2 != f5 {
		b5 = f5
		goto cq
	}
	goto bP
bQ:
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	f7 = ok
	b9 = N
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f8 = ol + b9<<2
	f9 = 12
	ga = 0
	m.StepsLeft = b - 1
	om = Fn20776(m, ag, f9, ga, f7, ga, t+f9)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = om
	oo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oo != 0 {
		F = I
		goto c
	}
	op = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = op + 1
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if oq == 0 {
		goto cs
	}
	ca = 8
	gb = 0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(f8)))
	cb = t + 12
	m.StepsLeft = b - 1
	os = Fn20792(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ou != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	ov = Fn20792(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ox != 0 {
		F = I
		goto c
	}
	m.StepsLeft = b - 1
	oy = Fn20792(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oA != 0 {
		F = I
		goto c
	}
	cc = ca + or
	gc = base.I32_extend16_s(os)
	cd = 2
	*(*int32)(unsafe.Add(a, uint32(cc-8))) = gc << (uint(cd) % 32)
	gd = base.I32_extend16_s(oy)
	*(*int32)(unsafe.Add(a, uint32(cc))) = gd << (uint(cd) % 32)
	ge = base.I32_extend16_s(ov)
	gf = base.I32_extend16_s(ge)
	gg = base.I32_extend16_s(gd)
	if gf <= gg {
		goto cu
	}
	gh = 0
cv:
	gi = base.I32_extend16_s(gc)
	if gi <= gf {
		goto cw
	}
	ce = 0
cx:
	gj = 0
	if gg <= gj {
		goto cy
	}
	gk = gj
cz:
	if gi < 0 {
		goto cA
	}
	gl = ce
cB:
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = gl
	gm = gb + 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if uint32(gm) < uint32(gn) {
		ca = ca + 12
		gb = gm
		goto ct
	}
	gp = gn
cC:
	gq = b9 + 1
	if gq != b7 {
		f7 = gp
		b9 = gq
		goto cr
	}
	goto bR
cs:
	gp = 0
	goto cC
cu:
	gh = ge << (uint(cd) % 32)
	goto cv
cw:
	ce = gh
	goto cx
cy:
	gk = ce
	goto cz
cA:
	gl = gk
	goto cB
bT:
	gw = 0
	cf = gw
	gx = gw
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oP = Fn20792(m, l0, t+12)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(oR+cf))) = oP
	oS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if oS != 0 {
		F = I
		goto c
	}
	gy = gx + 1
	oT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(gy) < uint32(oT) {
		cf = cf + 4
		gx = gy
		goto cD
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn20952(m, R, ag)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = oX
	goto bW
bX:
	gE = a3 & 3
	if 4 <= uint32(a3) {
		goto cE
	}
	cj = N
cF:
	ck = gD + cj*648
	gH = gE
	cl = cj<<2 + c + 2024
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck
	gI = gH - 1
	if gI != 0 {
		ck = ck + 648
		gH = gI
		cl = cl + 4
		goto cG
	}
cH:
	if i != 0 {
		goto cI
	}
	gJ = 4096
cJ:
	cm = c + 2024
	cn = 0
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.StepsLeft = b - 1
	gK = Fn21018(m, o3, e+4, cn, l0, W, gJ, c, l1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = gK
	if gK != 0 {
		goto m
	}
	gL = cn + 1
	gM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(gL) < uint32(gM) {
		cm = cm + 4
		cn = gL
		goto cK
	}
	gN = base.B2i32(1 < uint32(gM))
	goto bY
cE:
	am = c + 2036
	an = gD + 1944
	gF = N
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(am-gG))) = an - 648
	*(*int32)(unsafe.Add(a, uint32(am-8))) = an - 1296
	*(*int32)(unsafe.Add(a, uint32(am-12))) = an - 1944
	ci = gF + gG
	if a3&-4 != ci {
		am = am + 16
		an = an + 2592
		gF = ci
		goto cL
	}
	if gE == 0 {
		goto cH
	}
	cj = ci
	goto cF
cI:
	gJ = 16384
	goto cJ
bZ:
	gO = 0
	goto b0
K:
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = cq
	m.StepsLeft = b - 1
	pb = Fn20800(m, l0, cq, c+3056)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	ao = pb
	goto j
b1:
	m.StepsLeft = b - 1
	gR = Fn20792(m, l0, ah+12)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if gS != 0 {
		ao = gS
		goto j
	}
	if gR == 0 {
		ao = 3
		goto j
	}
	cq = gR*3 + 2
	goto K
b2:
	pd = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	pe = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if pe != 0 {
		goto cM
	}
cN:
	pg = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	m.StepsLeft = b - 1
	Fn20720(m, pd, pg)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 0
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aa))) = bJ
	goto b3
cM:
	m.StepsLeft = b - 1
	Fn20802(m, cr, e+36)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	goto cN
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 3
	v = l2
	d = c
	n = e
	f = l1
	g = h
	w = i
	q = j
	x = r
	u = p
	y = k
	z = s
	A = o
	goto b
k:
	pW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn20720(m, ai, pW)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	pY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn20720(m, ai, pY)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cI = p0
	goto ch
f:
	pV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hI = pV
	goto cg
b6:
	gV = a4 + W
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = gV
	m.StepsLeft = b - 1
	gW = Fn20793(m, l0, gV)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gW
	if gW != 0 {
		goto f
	}
	gX = D + 8
	m.StepsLeft = b - 1
	pp = Fn20809(m, l0, gX)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pp
	pr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pr != 0 {
		goto f
	}
	gY = 0
	m.StepsLeft = b - 1
	gZ = Fn20776(m, ai, 2, gY, E, gY, gX)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gZ
	pt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pt != 0 {
		goto f
	}
	pu = 0
	*(*uint16)(unsafe.Add(a, uint32(gZ))) = uint16(pu)
	pv = *(*int32)(unsafe.Add(a, uint32(l)))
	switch pv {
	case 0:
		goto cO
	case 1, 2:
		goto cP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 3
	goto f
cP:
	if uint32(E) < 2 {
		goto h
	}
	aD = 1
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = D + 8
	m.StepsLeft = b - 1
	ct = Fn20792(m, l0, g7)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pC != 0 {
		goto f
	}
	pD = *(*int32)(unsafe.Add(a, uint32(l)))
	if pD == 2 {
		goto cR
	}
	m.StepsLeft = b - 1
	pH = Fn20809(m, l0, D+8)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pJ != 0 {
		goto f
	}
	cu = pH
cS:
	if uint32(aD) < uint32(E) {
		goto cT
	}
	cy = aD
cU:
	if uint32(cy) < uint32(E) {
		aD = cy
		goto cQ
	}
	goto h
cO:
	m.StepsLeft = b - 1
	g0 = Fn20801(m, l0, E<<1-2)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g0
	if g0 != 0 {
		goto f
	}
	if 2 <= uint32(E) {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn20803(m, l0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto h
cV:
	cs = 2
	g1 = E - 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(a5+1) < uint32(px) {
		goto cY
	}
	g4 = 0
	g5 = a5
cZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g5
	py = g4 & 65535
	pz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*uint16)(unsafe.Add(a, uint32(pz+cs))) = uint16(py)
	g6 = g1 - 1
	if g6 != 0 {
		cs = cs + 2
		g1 = g6
		goto cX
	}
	goto cW
cY:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	g3 = 8
	g4 = g2<<(uint(g3)%32) | int32(uint32(g2)>>(uint(g3)%32))
	g5 = a5 + 2
	goto cZ
cR:
	m.StepsLeft = b - 1
	pE = Fn20792(m, l0, g7)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pG == 0 {
		cu = pE
		goto cS
	}
	goto f
cT:
	g8 = 65535
	if uint32(cu^g8) < uint32(ct) {
		goto c0
	}
	g9 = cu
c1:
	pK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = ct
	cw = 0
	cx = pK + aD<<1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(cv)
	ha = cw + 1
	hb = ha + aD
	if uint32(E) <= uint32(hb) {
		goto c3
	}
	if uint32(cw) < uint32(g9) {
		cv = cv + 1
		cw = ha
		cx = cx + 2
		goto c2
	}
c3:
	cy = hb
	goto cU
c0:
	g9 = ct ^ g8
	goto c1
v:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 3
	goto k
b8:
	if 87 < uint32(E) {
		goto v
	}
	hi = 0
	m.StepsLeft = b - 1
	hj = Fn20776(m, ai, 2, hi, E, hi, D+8)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hj
	pQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pQ != 0 {
		goto k
	}
	hk = E << 1
	if hk == 0 {
		goto h
	}
	base.MemoryCopy(m, hj, int32(25236944), hk)
	goto h
b7:
	if 166 < uint32(E) {
		goto v
	}
	hf = 0
	m.StepsLeft = b - 1
	hg = Fn20776(m, ai, 2, hf, E, hf, D+8)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hg
	pO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pO != 0 {
		goto k
	}
	hh = E << 1
	if hh == 0 {
		goto h
	}
	base.MemoryCopy(m, hg, int32(25236608), hh)
	goto h
b9:
	ap = hn
	ho = a6
	hp = a6
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ap+6))))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(ap+4))))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(ap+2))))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	hu = ho & 65535
	if uint32(hu) < uint32(ht) {
		goto c5
	}
	cz = hu
c6:
	if uint32(cz) < uint32(hs) {
		goto c7
	}
	cA = cz
c8:
	if uint32(cA) < uint32(hr) {
		goto c9
	}
	cB = cA
da:
	if uint32(cB) < uint32(hq) {
		goto db
	}
	a7 = cB
dc:
	cC = hp + 4
	if E&-4 != cC {
		ap = ap + 8
		ho = a7
		hp = cC
		goto c4
	}
	if hm == 0 {
		cF = a7
		goto ce
	}
	hv = a7
	hw = cC
	goto ca
c5:
	cz = ht
	goto c6
c7:
	cA = hs
	goto c8
c9:
	cB = hr
	goto da
db:
	a7 = hq
	goto dc
cc:
	cE = hz
	goto cd
ci:
	aq = c + 156
	base.MemoryFill(m, aq, int32(0), int32(1024))
	hK = a9 + W
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = hK
	m.StepsLeft = b - 1
	cJ = Fn20793(m, l0, hK)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cJ
	if cJ != 0 {
		O = cJ
		goto e
	}
	hL = J + 8
	m.StepsLeft = b - 1
	p5 = Fn20809(m, l0, hL)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = p5
	hM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hM != 0 {
		O = hM
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn20809(m, l0, hL)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hN != 0 {
		O = hN
		goto e
	}
	aE = c + 668
	p8 = *(*int32)(unsafe.Add(a, uint32(S)))
	switch p8 & 127 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
		O = 3
		goto e
	}
n:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if qs&128 == 0 {
		goto df
	}
	m.StepsLeft = b - 1
	ih = Fn20809(m, l0, J+8)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ii|base.B2i32(ih == 0) != 0 {
		O = ii
		goto e
	}
	ij = 0
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = J + 8
	m.StepsLeft = b - 1
	qv = Fn20809(m, l0, ik)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if il != 0 {
		O = il
		goto e
	}
	m.StepsLeft = b - 1
	im = Fn20792(m, l0, ik)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if in != 0 {
		O = in
		goto e
	}
	io = qv << 1
	*(*uint16)(unsafe.Add(a, uint32(aq+io))) = uint16(im)
	if L == 0 {
		goto O
	}
	qy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cR = qy
	cS = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if im == qz {
		goto di
	}
	ip = cS + 1
	if L != ip {
		cR = cR + 2
		cS = ip
		goto dh
	}
O:
	iq = ij + 1
	if iq != ih {
		ij = iq
		goto dg
	}
	O = 0
	goto e
de:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = hX
	if ab == hX {
		goto n
	}
	ac = 1
	hY = hJ
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = J + 8
	m.StepsLeft = b - 1
	cM = Fn20809(m, l0, hZ)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h0 != 0 {
		O = h0
		goto e
	}
	m.StepsLeft = b - 1
	bc = Fn20809(m, l0, hZ)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h1 != 0 {
		O = h1
		goto e
	}
	cN = bc + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(h2) <= uint32(bc) {
		goto dk
	}
	h3 = h2
dl:
	cO = cN + ac
	if uint32(cO) <= uint32(ac) {
		goto P
	}
	if bc&1 == 0 {
		goto dm
	}
	cP = ac
	cQ = cM
dn:
	if bc == 0 {
		goto P
	}
	h7 = 1
	h8 = cP << (uint(h7) % 32)
	h9 = S + cQ<<(uint(h7)%32)
	ar = 0
	aH = cP
	bd = cQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(255 < uint32(bd))|base.B2i32(uint32(L) <= uint32(aH)) == 0 {
		goto dp
	}
dq:
	ib = 1
	ic = aH + ib
	if base.B2i32(255 < uint32(bd+ib))|base.B2i32(uint32(L) <= uint32(ic)) == 0 {
		goto dr
	}
ds:
	lb = 2
	ie = aH + lb
	if ie != cO {
		ar = ar + 4
		aH = ie
		bd = bd + lb
		goto do
	}
P:
	ig = hY + 1
	if ig != ab {
		ac = cO
		hY = ig
		goto dj
	}
	if uint32(h3) < 257 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 256
	goto n
dd:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ab + 1
	m.StepsLeft = b - 1
	cK = Fn20801(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cK
	if cK != 0 {
		O = cK
		goto e
	}
	if ab == 0 {
		goto w
	}
	hO = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ab != hO {
		goto dt
	}
	bb = hO
	hU = cL
du:
	if uint32(L) <= uint32(bb) {
		goto w
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	hV = 1
	hW = qg << (uint(hV) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aE+hW))) = uint16(bb)
	qh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(qh+bb<<(uint(hV)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(hW+aq))) = uint16(qi)
w:
	m.StepsLeft = b - 1
	Fn20803(m, l0)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	goto n
dt:
	aF = 0
	ba = 2
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = aF + cL
	hQ = aF + 1
	if uint32(hQ) < uint32(L) {
		goto dw
	}
dx:
	aG = aF + 2
	if uint32(aG) < uint32(L) {
		goto dy
	}
dz:
	if aG != ab&254 {
		aF = aG
		ba = ba + 4
		goto dv
	}
	if ab&1 == 0 {
		goto w
	}
	bb = aF + 3
	hU = aG + cL
	goto du
dw:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	hR = qa << 1
	*(*uint16)(unsafe.Add(a, uint32(aE+hR))) = uint16(hQ)
	qb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+ba))))
	*(*uint16)(unsafe.Add(a, uint32(aq+hR))) = uint16(qc)
	goto dx
dy:
	hS = 1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(hP+hS))))
	hT = qd << (uint(hS) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aE+hT))) = uint16(aG)
	qe = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(qe+ba+2))))
	*(*uint16)(unsafe.Add(a, uint32(hT+aq))) = uint16(qf)
	goto dz
dk:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cN
	h3 = cN
	goto dl
dm:
	if uint32(ac) < uint32(L) {
		goto dA
	}
dB:
	h6 = 1
	cP = ac + h6
	cQ = cM + h6
	goto dn
dA:
	h4 = 1
	h5 = cM << (uint(h4) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aE+h5))) = uint16(ac)
	qm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(qm+ac<<(uint(h4)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h5+aq))) = uint16(qn)
	goto dB
dp:
	ia = ar + h9
	*(*uint16)(unsafe.Add(a, uint32(ia+524))) = uint16(aH)
	qo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo+h8+ar))))
	*(*uint16)(unsafe.Add(a, uint32(ia+12))) = uint16(qp)
	goto dq
dr:
	id = ar + h9
	*(*uint16)(unsafe.Add(a, uint32(id+526))) = uint16(ic)
	qq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(qq+h8+ar+2))))
	*(*uint16)(unsafe.Add(a, uint32(id+14))) = uint16(qr)
	goto ds
df:
	qt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	O = qt
	goto e
di:
	*(*uint16)(unsafe.Add(a, uint32(io+aE))) = uint16(cS)
	goto O
cj:
	base.MemoryCopy(m, ir, int32(25233344), int32(512))
	goto ck
cl:
	be = 0
	if L == be {
		aI = be
		goto Q
	}
	it = L & 3
	iu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	iv = 0
	if 4 <= uint32(L) {
		goto dC
	}
	iD = be
	iE = iv
dD:
	cY = iu + iE<<1
	iF = it
	iG = iD
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	iI = iG & 65535
	if uint32(iI) < uint32(iH) {
		goto dF
	}
	cZ = iI
dG:
	iJ = iF - 1
	if iJ != 0 {
		cY = cY + 2
		iF = iJ
		iG = cZ
		goto dE
	}
	aI = cZ
Q:
	iK = 0
	m.StepsLeft = b - 1
	iL = Fn20723(m, qA, 2, iK, aI+1, iK, J+12)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if iM != 0 {
		O = iM
		goto e
	}
	if L != 0 {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aI
	iQ = aI
	goto cm
dC:
	as = iu
	iw = be
	ix = iv
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(as+6))))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(as+4))))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(as+2))))
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	iC = iw & 65535
	if uint32(iC) < uint32(iB) {
		goto dK
	}
	cU = iC
dL:
	if uint32(cU) < uint32(iA) {
		goto dM
	}
	cV = cU
dN:
	if uint32(cV) < uint32(iz) {
		goto dO
	}
	cW = cV
dP:
	if uint32(cW) < uint32(iy) {
		goto dQ
	}
	bf = cW
dR:
	cX = ix + 4
	if L&-4 != cX {
		as = as + 8
		iw = bf
		ix = cX
		goto dJ
	}
	if it == 0 {
		aI = bf
		goto Q
	}
	iD = bf
	iE = cX
	goto dD
dK:
	cU = iB
	goto dL
dM:
	cV = iA
	goto dN
dO:
	cW = iz
	goto dP
dQ:
	bf = iy
	goto dR
dF:
	cZ = iH
	goto dG
dH:
	iN = 1
	qC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c0 = L - iN
	c1 = qC + L<<(uint(iN)%32) - 2
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	iO = 1
	*(*uint16)(unsafe.Add(a, uint32(iL+qD<<(uint(iO)%32)))) = uint16(c0)
	iP = c0 - iO
	if uint32(iP) < uint32(L) {
		c0 = iP
		c1 = c1 - 2
		goto dS
	}
	goto dI
N:
	iT = 0
	*(*uint16)(unsafe.Add(a, uint32(iR))) = uint16(iT)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(iT)
	goto co
ah:
	qH = *(*int32)(unsafe.Add(a, uint32(c4)+28))
	qI = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if qI != 0 {
		goto dT
	}
dU:
	qK = *(*int32)(unsafe.Add(a, uint32(n)+68))
	m.StepsLeft = b - 1
	Fn20720(m, qH, qK)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto ai
dT:
	m.StepsLeft = b - 1
	Fn20802(m, c4, n+72)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	goto dU
aj:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = qM
	P = 0
	Q = g
	goto d
al:
	if x == 0 {
		P = 11
		Q = g
		goto d
	}
	goto am
an:
	m.StepsLeft = b - 1
	c6 = Fn21577(m, f, int32(uint32(v)>>16))
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c6
	if c6 != 0 {
		P = c6
		Q = g
		goto d
	}
	goto ao
ap:
	if q != 0 {
		goto dV
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	iW = qV
dW:
	*(*int32)(unsafe.Add(a, uint32(d)+1436)) = iW
	goto aq
dV:
	iW = 1000
	goto dW
ar:
	qW = *(*int32)(unsafe.Add(a, uint32(d)+1424))
	c7 = qW
	goto as
at:
	qX = *(*int32)(unsafe.Add(a, uint32(d)+1444))
	i6 = qX
	goto bo
au:
	bK = 0 - lc
	goto av
aw:
	da = 2147483647
	goto az
ax:
	le = 0 - ld
	goto ay
aA:
	iZ = c9 - da
	goto aB
aC:
	bL = 0 - lf
	goto aD
aE:
	dd = 2147483647
	goto aH
aF:
	lh = 0 - lg
	goto aG
aI:
	i0 = dc - dd
	goto aJ
aK:
	bM = 0 - li
	goto aL
aM:
	dg = 2147483647
	goto aP
aN:
	lk = 0 - lj
	goto aO
aQ:
	i1 = df - dg
	goto aR
aS:
	bN = 0 - ll
	goto aT
aU:
	dj = 2147483647
	goto aX
aV:
	ln = 0 - lm
	goto aW
aY:
	i2 = di - dj
	goto aZ
a0:
	bO = 0 - lo
	goto a1
a2:
	dm = 2147483647
	goto a5
a3:
	lq = 0 - lp
	goto a4
a6:
	i3 = dl - dm
	goto a7
a8:
	bP = 0 - lr
	goto a9
ba:
	dp = 2147483647
	goto bd
bb:
	lt = 0 - ls
	goto bc
be:
	i4 = do - dp
	goto bf
bg:
	bQ = 0 - lu
	goto bh
bi:
	ds = 2147483647
	goto bl
bj:
	lw = 0 - lv
	goto bk
bm:
	i5 = dr - ds
	goto bn
bp:
	U = d + 1416
	du = dt<<2 + d + 2020
	i7 = dt
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(du)))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+60)))
	if q6 != 0 {
		goto dY
	}
	sL = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+52)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(d)+1440))
	*(*int64)(unsafe.Add(a, uint32(B)+68)) = sN
	rh = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = rh
R:
	jY = *(*int32)(unsafe.Add(a, uint32(B)+56))
	if jY == 0 {
		goto dZ
	}
	eg = jY
d0:
	jZ = eg >> 31
	H = eg ^ jZ - jZ
	if H == 65536 {
		goto d1
	}
	eh = *(*int32)(unsafe.Add(a, uint32(B)+64))
	ei = 0
	mw = base.I64_extend_i32_s(H)
	rk = base.B2i32(H < ei)
	if H < ei {
		goto d2
	}
	bS = mw
d3:
	if bS == 0 {
		goto d4
	}
	mx = base.I64_extend_i32_s(eh)
	if eh < 0 {
		goto d5
	}
	my = mx
d6:
	sO = base.I64_div_u_s(my<<16+int64(uint64(bS)>>1), bS)
	ej = base.I32_wrap_i64(sO)
d7:
	if base.B2i32(eh < 0)^rk != 0 {
		goto d8
	}
	j0 = ej
d9:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = j0
	ek = *(*int32)(unsafe.Add(a, uint32(B)+44))
	el = 0
	mz = base.I64_extend_i32_s(H)
	rl = base.B2i32(H < el)
	if H < el {
		goto ea
	}
	bT = mz
eb:
	if bT == 0 {
		goto ec
	}
	mA = base.I64_extend_i32_s(ek)
	if ek < 0 {
		goto ed
	}
	mB = mA
ee:
	sP = base.I64_div_u_s(mB<<16+int64(uint64(bT)>>1), bT)
	em = base.I32_wrap_i64(sP)
ef:
	if base.B2i32(ek < 0)^rl != 0 {
		goto eg
	}
	j1 = em
eh:
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = j1
	en = *(*int32)(unsafe.Add(a, uint32(B)+52))
	eo = 0
	mC = base.I64_extend_i32_s(H)
	rm = base.B2i32(H < eo)
	if H < eo {
		goto ei
	}
	bU = mC
ej:
	if bU == 0 {
		goto ek
	}
	mD = base.I64_extend_i32_s(en)
	if en < 0 {
		goto el
	}
	mE = mD
em:
	sQ = base.I64_div_u_s(mE<<16+int64(uint64(bU)>>1), bU)
	ep = base.I32_wrap_i64(sQ)
en:
	if base.B2i32(en < 0)^rm != 0 {
		goto eo
	}
	j2 = ep
ep:
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = j2
	eq = *(*int32)(unsafe.Add(a, uint32(B)+48))
	er = 0
	mF = base.I64_extend_i32_s(H)
	rn = base.B2i32(H < er)
	if H < er {
		goto eq
	}
	bV = mF
er:
	if bV == 0 {
		goto es
	}
	mG = base.I64_extend_i32_s(eq)
	if eq < 0 {
		goto et
	}
	mH = mG
eu:
	sR = base.I64_div_u_s(mH<<16+int64(uint64(bV)>>1), bV)
	es = base.I32_wrap_i64(sR)
ev:
	if base.B2i32(eq < 0)^rn != 0 {
		goto ew
	}
	j3 = es
ex:
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = j3
	et = *(*int32)(unsafe.Add(a, uint32(B)+56))
	eu = 0
	mI = base.I64_extend_i32_s(H)
	ro = base.B2i32(H < eu)
	if H < eu {
		goto ey
	}
	bW = mI
ez:
	if bW == 0 {
		goto eA
	}
	mJ = base.I64_extend_i32_s(et)
	if et < 0 {
		goto eB
	}
	mK = mJ
eC:
	sS = base.I64_div_u_s(mK<<16+int64(uint64(bW)>>1), bW)
	ev = base.I32_wrap_i64(sS)
eD:
	if base.B2i32(et < 0)^ro != 0 {
		goto eE
	}
	j4 = ev
eF:
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = j4
	ew = *(*int32)(unsafe.Add(a, uint32(B)+68))
	ex = 0
	mL = base.I64_extend_i32_s(H)
	rp = base.B2i32(H < ex)
	if H < ex {
		goto eG
	}
	bX = mL
eH:
	if bX == 0 {
		goto eI
	}
	mM = base.I64_extend_i32_s(ew)
	if ew < 0 {
		goto eJ
	}
	mN = mM
eK:
	sT = base.I64_div_u_s(mN<<16+int64(uint64(bX)>>1), bX)
	ey = base.I32_wrap_i64(sT)
eL:
	if base.B2i32(ew < 0)^rp != 0 {
		goto eM
	}
	j5 = ey
eN:
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = j5
	ez = *(*int32)(unsafe.Add(a, uint32(B)+72))
	eA = 0
	mO = base.I64_extend_i32_s(H)
	rq = base.B2i32(H < eA)
	if H < eA {
		goto eO
	}
	bY = mO
eP:
	if bY == 0 {
		goto eQ
	}
	mP = base.I64_extend_i32_s(ez)
	if ez < 0 {
		goto eR
	}
	mQ = mP
eS:
	sU = base.I64_div_u_s(mQ<<16+int64(uint64(bY)>>1), bY)
	eB = base.I32_wrap_i64(sU)
eT:
	if base.B2i32(ez < 0)^rq != 0 {
		goto eU
	}
	j6 = eB
eV:
	j7 = j6
eW:
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = j7 >> 16
	rr = int32(*(*int16)(unsafe.Add(a, uint32(B)+70)))
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = rr
	j8 = i7 - 1
	if j8 != 0 {
		du = du - 4
		i7 = j8
		goto dX
	}
	goto bq
dY:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1432)))
	if q7 == 0 {
		goto R
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	if 2 <= uint32(dv) {
		goto eX
	}
	C = 1
eY:
	dx = 0
	Y = B + 44
	if base.B2i32(U == dx)|base.B2i32(Y == dx) == dx {
		goto eZ
	}
e0:
	aN = B + 68
	dT = 0
	if base.B2i32(aN == dT)|base.B2i32(U == dT) == dT {
		goto e1
	}
e2:
	eb = *(*int32)(unsafe.Add(a, uint32(B)+64))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	bw = 0
	mr = base.I64_extend_i32_s(C)
	rg = base.B2i32(C < bw)
	if C < bw {
		goto e3
	}
	bR = mr
e4:
	if bR == 0 {
		goto e5
	}
	ms = base.I64_extend_i32_s(ec)
	if ec < 0 {
		goto e6
	}
	mt = ms
e7:
	mu = base.I64_extend_i32_s(eb)
	if eb < 0 {
		goto e8
	}
	mv = mu
e9:
	sK = base.I64_div_u_s(mt*mv+int64(uint64(bR)>>1), bR)
	ed = base.I32_wrap_i64(sK)
fa:
	ee = 0
	jV = eb>>31 | 1
	if ec < ee {
		goto fb
	}
	ef = jV
fc:
	if C < bw {
		goto fd
	}
	jW = ef
fe:
	if jW < 0 {
		goto ff
	}
	jX = ed
fg:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = jX
	goto R
eX:
	dw = *(*int32)(unsafe.Add(a, uint32(B)+64))
	if uint32(dv) < uint32(dw) {
		goto fh
	}
	i8 = dw
fi:
	if uint32(dw) <= 1 {
		goto fj
	}
	i9 = i8
fk:
	C = i9
	goto eY
fh:
	i8 = dv
	goto fi
fj:
	i9 = 1
	goto fk
eZ:
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	ja = 2147483647
	lx = base.I64_extend_i32_s(C << 16)
	q8 = base.B2i32(C < 0)
	if C < 0 {
		goto fl
	}
	K = lx
fm:
	av = base.B2i32(K == 0)
	if av == 0 {
		goto fn
	}
	dy = ja
fo:
	jb = 0
	dz = aK>>31 | 1
	jc = jb - dz
	if au < jb {
		goto fp
	}
	dA = dz
fq:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if av == 0 {
		goto fr
	}
	dB = ja
fs:
	dC = 0
	dD = aL>>31 | 1
	jd = dC - dD
	if aw < dC {
		goto ft
	}
	dE = dD
fu:
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	je = 2147483647
	if av == 0 {
		goto fv
	}
	dF = je
fw:
	jf = 0
	if ad < jf {
		goto fx
	}
	dG = dz
fy:
	q9 = base.B2i32(C < 0)
	if C < 0 {
		goto fz
	}
	jg = dG
fA:
	ax = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if av == 0 {
		goto fB
	}
	dH = je
fC:
	jh = 0
	if ax < jh {
		goto fD
	}
	dI = dD
fE:
	ra = base.B2i32(C < 0)
	if C < 0 {
		goto fF
	}
	ji = dI
fG:
	jj = 0
	aM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jk = 2147483647
	if av == jj {
		goto fH
	}
	dJ = jk
fI:
	br = 0
	bs = aM>>31 | 1
	dK = br - bs
	if au < br {
		goto fJ
	}
	dL = bs
fK:
	if C < 0 {
		goto fL
	}
	jl = dL
fM:
	if jl < 0 {
		goto fN
	}
	jm = dJ
fO:
	ay = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jn = 0
	if C < 0 {
		goto fP
	}
	jo = dA
fQ:
	if jo < 0 {
		goto fR
	}
	jp = dy
fS:
	if C < 0 {
		goto fT
	}
	jq = dE
fU:
	if jq < 0 {
		goto fV
	}
	jr = dB
fW:
	js = 0
	if jg < js {
		goto fX
	}
	jt = dF
fY:
	if ji < jj {
		goto fZ
	}
	ju = dH
f0:
	if av == 0 {
		goto f1
	}
	dM = jk
f2:
	az = 0
	rb = base.B2i32(ay < az)
	if ay < az {
		goto f3
	}
	bt = 1
f4:
	jv = az - bt
	if aw < 0 {
		goto f5
	}
	dN = bt
f6:
	rc = base.B2i32(C < 0)
	if C < 0 {
		goto f7
	}
	jw = dN
f8:
	if jw < 0 {
		goto f9
	}
	jx = dM
ga:
	if K == 0 {
		goto gb
	}
	jB = 0
	lW = int64(uint64(K) >> 1)
	lX = base.I64_extend_i32_s(aM)
	if aM < jB {
		goto gc
	}
	lY = lX
gd:
	lZ = base.I64_extend_i32_s(ad)
	rd = base.B2i32(ad < 0)
	if ad < 0 {
		goto ge
	}
	l5 = lZ
gf:
	sE = base.I64_div_u_s(lW+lY*l5, K)
	jC = base.I32_wrap_i64(sE)
	if ad < 0 {
		goto gg
	}
	dP = bs
gh:
	if C < 0 {
		goto gi
	}
	jD = dP
gj:
	if jD < 0 {
		goto gk
	}
	jE = jC
gl:
	l6 = base.I64_extend_i32_s(ay)
	if ay < az {
		goto gm
	}
	l7 = l6
gn:
	l8 = base.I64_extend_i32_s(ax)
	if ax < 0 {
		goto gp
	}
	l9 = l8
gq:
	sF = base.I64_div_u_s(lW+l7*l9, K)
	jF = jE
	dQ = base.I32_wrap_i64(sF)
gr:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = jm + jx
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jt + ju
	*(*int32)(unsafe.Add(a, uint32(Y))) = jp + jr
	dR = 0
	if ax < dR {
		goto gs
	}
	dS = bt
gt:
	if C < 0 {
		goto gu
	}
	jG = dS
gv:
	if jG < 0 {
		goto gw
	}
	jH = dQ
gx:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = jH + jF
	goto e0
fl:
	K = 0 - lx
	goto fm
fn:
	ly = base.I64_extend_i32_s(au)
	if au < 0 {
		goto gy
	}
	lz = ly
gz:
	lA = base.I64_extend_i32_s(aK)
	if aK < 0 {
		goto gA
	}
	lB = lA
gB:
	sy = base.I64_div_u_s(lz*lB+int64(uint64(K)>>1), K)
	dy = base.I32_wrap_i64(sy)
	goto fo
gy:
	lz = 0 - ly
	goto gz
gA:
	lB = 0 - lA
	goto gB
fp:
	dA = jc
	goto fq
fr:
	lC = base.I64_extend_i32_s(aw)
	if aw < 0 {
		goto gC
	}
	lD = lC
gD:
	lE = base.I64_extend_i32_s(aL)
	if aL < 0 {
		goto gE
	}
	lF = lE
gF:
	sz = base.I64_div_u_s(lD*lF+int64(uint64(K)>>1), K)
	dB = base.I32_wrap_i64(sz)
	goto fs
gC:
	lD = 0 - lC
	goto gD
gE:
	lF = 0 - lE
	goto gF
ft:
	dE = jd
	goto fu
fv:
	lG = base.I64_extend_i32_s(ad)
	if ad < 0 {
		goto gG
	}
	lH = lG
gH:
	lI = base.I64_extend_i32_s(aK)
	if aK < 0 {
		goto gI
	}
	lJ = lI
gJ:
	sA = base.I64_div_u_s(lH*lJ+int64(uint64(K)>>1), K)
	dF = base.I32_wrap_i64(sA)
	goto fw
gG:
	lH = 0 - lG
	goto gH
gI:
	lJ = 0 - lI
	goto gJ
fx:
	dG = jc
	goto fy
fz:
	jg = jf - dG
	goto fA
fB:
	lK = base.I64_extend_i32_s(ax)
	if ax < 0 {
		goto gK
	}
	lL = lK
gL:
	lM = base.I64_extend_i32_s(aL)
	if aL < 0 {
		goto gM
	}
	lN = lM
gN:
	sB = base.I64_div_u_s(lL*lN+int64(uint64(K)>>1), K)
	dH = base.I32_wrap_i64(sB)
	goto fC
gK:
	lL = 0 - lK
	goto gL
gM:
	lN = 0 - lM
	goto gN
fD:
	dI = jd
	goto fE
fF:
	ji = jh - dI
	goto fG
fH:
	lO = base.I64_extend_i32_s(aM)
	if aM < 0 {
		goto gO
	}
	lP = lO
gP:
	lQ = base.I64_extend_i32_s(au)
	if au < 0 {
		goto gQ
	}
	lR = lQ
gR:
	sC = base.I64_div_u_s(lP*lR+int64(uint64(K)>>1), K)
	dJ = base.I32_wrap_i64(sC)
	goto fI
gO:
	lP = 0 - lO
	goto gP
gQ:
	lR = 0 - lQ
	goto gR
fJ:
	dL = dK
	goto fK
fL:
	jl = br - dL
	goto fM
fN:
	jm = br - dJ
	goto fO
fP:
	jo = jn - dA
	goto fQ
fR:
	jp = jn - dy
	goto fS
fT:
	jq = dC - dE
	goto fU
fV:
	jr = 0 - dB
	goto fW
fX:
	jt = js - dF
	goto fY
fZ:
	ju = 0 - dH
	goto f0
f1:
	lS = base.I64_extend_i32_s(ay)
	if ay < 0 {
		goto gS
	}
	lT = lS
gT:
	lU = base.I64_extend_i32_s(aw)
	if aw < 0 {
		goto gU
	}
	lV = lU
gV:
	sD = base.I64_div_u_s(lT*lV+int64(uint64(K)>>1), K)
	dM = base.I32_wrap_i64(sD)
	goto f2
gS:
	lT = 0 - lS
	goto gT
gU:
	lV = 0 - lU
	goto gV
f3:
	bt = -1
	goto f4
f5:
	dN = jv
	goto f6
f7:
	jw = az - dN
	goto f8
f9:
	jx = az - dM
	goto ga
gb:
	jy = 0
	if ad < jy {
		goto gW
	}
	dO = bs
gX:
	if C < 0 {
		goto gY
	}
	jz = dO
gZ:
	if jz < 0 {
		goto g0
	}
	jA = 2147483647
g1:
	jF = jA
	dQ = 2147483647
	goto gr
gW:
	dO = dK
	goto gX
gY:
	jz = jy - dO
	goto gZ
g0:
	jA = -2147483647
	goto g1
gc:
	lY = 0 - lX
	goto gd
ge:
	l5 = 0 - lZ
	goto gf
gg:
	dP = dK
	goto gh
gi:
	jD = 0 - dP
	goto gj
gk:
	jE = jB - jC
	goto gl
gm:
	l7 = 0 - l6
	goto gn
gp:
	l9 = 0 - l8
	goto gq
gs:
	dS = jv
	goto gt
gu:
	jG = dR - dS
	goto gv
gw:
	jH = dR - dQ
	goto gx
e1:
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	jI = 2147483647
	ma = base.I64_extend_i32_s(C << 16)
	re = base.B2i32(C < 0)
	if C < 0 {
		goto g2
	}
	X = ma
g3:
	bu = base.B2i32(X == 0)
	if bu == 0 {
		goto g4
	}
	dV = jI
g5:
	dW = 0
	dX = aO>>31 | 1
	jJ = dW - dX
	if dU < dW {
		goto g6
	}
	dY = dX
g7:
	if C < 0 {
		goto g8
	}
	jK = dY
g9:
	jL = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if jK < jL {
		goto ha
	}
	jM = dV
hb:
	if bu == 0 {
		goto hc
	}
	d0 = jI
hd:
	bv = 0
	d1 = aP>>31 | 1
	jN = bv - d1
	if dZ < bv {
		goto he
	}
	d2 = d1
hf:
	rf = base.B2i32(C < 0)
	if C < 0 {
		goto hg
	}
	jO = d2
hh:
	if jO < 0 {
		goto hi
	}
	jP = d0
hj:
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jQ = 2147483647
	if bu == 0 {
		goto hk
	}
	d4 = jQ
hl:
	d5 = 0
	if d3 < d5 {
		goto hm
	}
	d6 = dX
hn:
	if C < 0 {
		goto ho
	}
	jR = d6
hp:
	if jR < 0 {
		goto hq
	}
	jS = d4
hr:
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bu == 0 {
		goto hs
	}
	d8 = jQ
ht:
	*(*int32)(unsafe.Add(a, uint32(aN))) = jM + jP
	d9 = 0
	if d7 < d9 {
		goto hu
	}
	ea = d1
hv:
	if C < 0 {
		goto hw
	}
	jT = ea
hx:
	if jT < 0 {
		goto hy
	}
	jU = d8
hz:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = jU + jS
	goto e2
g2:
	X = 0 - ma
	goto g3
g4:
	mb = base.I64_extend_i32_s(dU)
	if dU < 0 {
		goto hA
	}
	mc = mb
hB:
	md = base.I64_extend_i32_s(aO)
	if aO < 0 {
		goto hC
	}
	me = md
hD:
	sG = base.I64_div_u_s(mc*me+int64(uint64(X)>>1), X)
	dV = base.I32_wrap_i64(sG)
	goto g5
hA:
	mc = 0 - mb
	goto hB
hC:
	me = 0 - md
	goto hD
g6:
	dY = jJ
	goto g7
g8:
	jK = dW - dY
	goto g9
ha:
	jM = jL - dV
	goto hb
hc:
	mf = base.I64_extend_i32_s(dZ)
	if dZ < 0 {
		goto hE
	}
	mg = mf
hF:
	mh = base.I64_extend_i32_s(aP)
	if aP < 0 {
		goto hG
	}
	mi = mh
hH:
	sH = base.I64_div_u_s(mg*mi+int64(uint64(X)>>1), X)
	d0 = base.I32_wrap_i64(sH)
	goto hd
hE:
	mg = 0 - mf
	goto hF
hG:
	mi = 0 - mh
	goto hH
he:
	d2 = jN
	goto hf
hg:
	jO = bv - d2
	goto hh
hi:
	jP = bv - d0
	goto hj
hk:
	mj = base.I64_extend_i32_s(d3)
	if d3 < 0 {
		goto hI
	}
	mk = mj
hJ:
	ml = base.I64_extend_i32_s(aO)
	if aO < 0 {
		goto hK
	}
	mm = ml
hL:
	sI = base.I64_div_u_s(mk*mm+int64(uint64(X)>>1), X)
	d4 = base.I32_wrap_i64(sI)
	goto hl
hI:
	mk = 0 - mj
	goto hJ
hK:
	mm = 0 - ml
	goto hL
hm:
	d6 = jJ
	goto hn
ho:
	jR = d5 - d6
	goto hp
hq:
	jS = d5 - d4
	goto hr
hs:
	mn = base.I64_extend_i32_s(d7)
	if d7 < 0 {
		goto hM
	}
	mo = mn
hN:
	mp = base.I64_extend_i32_s(aP)
	if aP < 0 {
		goto hO
	}
	mq = mp
hP:
	sJ = base.I64_div_u_s(mo*mq+int64(uint64(X)>>1), X)
	d8 = base.I32_wrap_i64(sJ)
	goto ht
hM:
	mo = 0 - mn
	goto hN
hO:
	mq = 0 - mp
	goto hP
hu:
	ea = jN
	goto hv
hw:
	jT = d9 - ea
	goto hx
hy:
	jU = d9 - d8
	goto hz
e3:
	bR = 0 - mr
	goto e4
e5:
	ed = 2147483647
	goto fa
e6:
	mt = 0 - ms
	goto e7
e8:
	mv = 0 - mu
	goto e9
fb:
	ef = ee - jV
	goto fc
fd:
	jW = ee - ef
	goto fe
ff:
	jX = bw - ed
	goto fg
dZ:
	ri = *(*int32)(unsafe.Add(a, uint32(B)+52))
	eg = ri
	goto d0
d1:
	rj = *(*int32)(unsafe.Add(a, uint32(B)+72))
	j7 = rj
	goto eW
d2:
	bS = 0 - mw
	goto d3
d4:
	ej = 2147483647
	goto d7
d5:
	my = 0 - mx
	goto d6
d8:
	j0 = ei - ej
	goto d9
ea:
	bT = 0 - mz
	goto eb
ec:
	em = 2147483647
	goto ef
ed:
	mB = 0 - mA
	goto ee
eg:
	j1 = el - em
	goto eh
ei:
	bU = 0 - mC
	goto ej
ek:
	ep = 2147483647
	goto en
el:
	mE = 0 - mD
	goto em
eo:
	j2 = eo - ep
	goto ep
eq:
	bV = 0 - mF
	goto er
es:
	es = 2147483647
	goto ev
et:
	mH = 0 - mG
	goto eu
ew:
	j3 = er - es
	goto ex
ey:
	bW = 0 - mI
	goto ez
eA:
	ev = 2147483647
	goto eD
eB:
	mK = 0 - mJ
	goto eC
eE:
	j4 = eu - ev
	goto eF
eG:
	bX = 0 - mL
	goto eH
eI:
	ey = 2147483647
	goto eL
eJ:
	mN = 0 - mM
	goto eK
eM:
	j5 = ex - ey
	goto eN
eO:
	bY = 0 - mO
	goto eP
eQ:
	eB = 2147483647
	goto eT
eR:
	mQ = 0 - mP
	goto eS
eU:
	j6 = eA - eB
	goto eV
br:
	rs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = rs
	if j9 != 65535 {
		goto hQ
	}
	ru = *(*int32)(unsafe.Add(a, uint32(d)+1216))
	ka = ru
hR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ka
	rv = int32(*(*int16)(unsafe.Add(a, uint32(d)+1454)))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = rv
	eC = int32(*(*int16)(unsafe.Add(a, uint32(d)+1458)))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = eC
	*(*uint16)(unsafe.Add(a, uint32(f)+72)) = uint16(eC)
	kb = *(*int32)(unsafe.Add(a, uint32(d)+1436))
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(kb)
	rw = *(*int32)(unsafe.Add(a, uint32(d)+1404))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(d)+1460))
	eD = 65535
	kc = 16
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = (rx + eD) >> (uint(kc) % 32)
	ry = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	eE = (ry + eD) >> (uint(kc) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = eE
	*(*uint16)(unsafe.Add(a, uint32(f)+70)) = uint16(eE)
	kd = eE - eC
	ke = base.I32_div_u_s(kb&eD*12, int32(10))
	if base.I32_extend16_s(ke) < kd {
		goto hS
	}
	kf = ke
hT:
	*(*uint16)(unsafe.Add(a, uint32(f)+74)) = uint16(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(d)+1388))
	if kg == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	kh = Fn20948(m, d, kg)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	if kh == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	rA = Fn20822(m, u, kh, g)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = rA
S:
	rC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if rC == 0 {
		goto hU
	}
hV:
	rO = *(*int32)(unsafe.Add(a, uint32(d)+1384))
	m.StepsLeft = b - 1
	eG = Fn20948(m, d, rO)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	if eG == 0 {
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if kk == 0 {
		goto g
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if kl == 0 {
		goto g
	}
	km = kl
	aQ = kk
	bx = eG
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = km & 255
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if eH == kn {
		kB = aQ
		goto T
	}
	ko = kn
	kp = aQ
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = eH - 32
	if base.B2i32(kq == 0)|base.B2i32(kq == 13) != 0 {
		kC = aQ
		goto U
	}
	kr = ko & 255
	switch kr - 32 {
	case 0, 13:
		goto hY
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto g
	default:
	}
	if kr != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aR = Fn20822(m, u, bx, g)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if aR == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	rR = Fn26283(m, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rS = Fn26283(m, aR)
	a = m.M
	b = m.StepsLeft
	by = rR
	eJ = rS + aR
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eJ) <= uint32(aR) {
		goto h0
	}
	if by == 0 {
		goto o
	}
	kt = 1
	ku = eJ - kt
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kv = by - kt
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(kv+aS))))
	if rU == rV {
		by = kv
		eJ = ku
		goto hZ
	}
o:
	kF = aR
h1:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = kF
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A != 0 {
		goto h2
	}
	eL = 2073
h3:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1396)))
	if r4 != 0 {
		goto h4
	}
	kG = eL
h5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r3 | kG
	r5 = *(*int32)(unsafe.Add(a, uint32(d)+1400))
	eM = base.B2i32(r5 != 0)
	r6 = *(*int32)(unsafe.Add(a, uint32(d)+1392))
	m.StepsLeft = b - 1
	aT = Fn20948(m, d, r6)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if aT == 0 {
		ak = eM
		goto V
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	kH = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(eN == 0)|base.B2i32(eN != kH) != 0 {
		eR = eN
		eS = kH
		goto W
	}
	eO = aT + 1
	eP = 8762885
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if bA == 0 {
		eR = bA
		eS = eQ
		goto W
	}
	kI = 1
	if bA == eQ {
		eO = eO + kI
		eP = eP + kI
		goto h6
	}
	eR = bA
	eS = eQ
W:
	if eR-eS != 0 {
		goto h7
	}
h8:
	ak = eM | 2
V:
	if ak&2 != 0 {
		bE = ak
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aU == 0 {
		bE = ak
		goto x
	}
	kL = 8762884
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kM == 0 {
		goto h9
	}
	eZ = aU + 1
	bC = kL
	e0 = 3
	e1 = kM
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = 0
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if base.B2i32(e0 == kN)|(base.B2i32(e1 != kO)|base.B2i32(kO == kN)) != 0 {
		kR = bC
		kS = e1
		goto ib
	}
	e2 = 1
	kP = bC + e2
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if kQ != 0 {
		eZ = eZ + e2
		bC = kP
		e0 = e0 - e2
		e1 = kQ
		goto ia
	}
	kR = kP
	kS = 0
ib:
	kT = kR
	kU = kS
ic:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if kU-r8 != 0 {
		goto id
	}
ie:
	bE = ak | 2
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bE
	sa = *(*int32)(unsafe.Add(a, uint32(d)+1500))
	bF = sa
	goto bs
hQ:
	rt = *(*int32)(unsafe.Add(a, uint32(d)+1196))
	ka = rt + 1
	goto hR
hS:
	kf = kd
	goto hT
g:
	m.StepsLeft = b - 1
	r1 = Fn20822(m, u, 8564184, g)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	kF = r1
	goto h1
X:
	rX = *(*int32)(unsafe.Add(a, uint32(d)+1540))
	m.StepsLeft = b - 1
	kE = Fn20948(m, d, rX)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	if kE == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	rZ = Fn20822(m, u, kE, g)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = rZ
	goto g
hU:
	m.StepsLeft = b - 1
	aA = Fn20949(m, d, iV)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	if aA == 0 {
		goto X
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 25 < uint32((rE-65)&255) {
		goto y
	}
	Z = 0
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aA + Z
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	if 25 < uint32((rF-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	if 25 < uint32((rG-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	if 25 < uint32((rH-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(T+4))))
	if 25 < uint32((rI-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(T+5))))
	if 25 < uint32((rJ-65)&255) {
		ae = T
		aj = Z
		goto i
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	if rK != 43 {
		ae = T
		aj = Z
		goto i
	}
	ki = 7
	eF = Z + ki
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(T+ki))))
	if uint32((rL-65)&255) < 26 {
		Z = eF
		goto ig
	}
	ae = aA + eF
	aj = eF
i:
	if aj == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	rM = Fn26283(m, ae)
	a = m.M
	b = m.StepsLeft
	kj = rM + 1
	if kj == 0 {
		goto y
	}
	base.MemoryCopy(m, aA, ae, kj)
y:
	rN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if rN == 0 {
		goto X
	}
	goto hV
U:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	if kD != 0 {
		km = kD
		aQ = kC
		bx = bx + 1
		goto hW
	}
	goto g
T:
	kC = kB + 1
	goto U
hY:
	eI = kp + 1
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if eH == ks {
		kB = eI
		goto T
	}
	ko = ks
	kp = eI
	goto hX
ih:
	kw = eK
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = 1
	bz = kw - kx
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	kz = ky - 32
	if kx<<(uint(kz)%32)&10241 != 0 {
		goto ij
	}
	kA = 0
ik:
	if base.B2i32(kA == 0)&base.B2i32(ky != 95) != 0 {
		goto o
	}
	rW = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(rW)
	if uint32(aS) < uint32(bz) {
		kw = bz
		goto ii
	}
	goto o
h0:
	eK = by + aS
	rT = 0
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(rT)
	if uint32(eK) <= uint32(aS) {
		goto o
	}
	goto ih
ij:
	kA = base.B2i32(uint32(kz) <= 13)
	goto ik
h2:
	eL = 2065
	goto h3
h4:
	kG = eL | 4
	goto h5
h7:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	kJ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(eT == 0)|base.B2i32(eT != kJ) != 0 {
		eX = eT
		eY = kJ
		goto Y
	}
	eU = aT + 1
	eV = 8641941
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if bB == 0 {
		eX = bB
		eY = eW
		goto Y
	}
	kK = 1
	if bB == eW {
		eU = eU + kK
		eV = eV + kK
		goto il
	}
	eX = bB
	eY = eW
Y:
	if eX-eY != 0 {
		ak = eM
		goto V
	}
	goto h8
h9:
	kT = kL
	kU = 0
	goto ic
id:
	kV = 8641940
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kW == 0 {
		goto im
	}
	e3 = aU + 1
	bD = kV
	e4 = 4
	e5 = kW
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = 0
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if base.B2i32(e4 == kX)|(base.B2i32(e5 != kY)|base.B2i32(kY == kX)) != 0 {
		k1 = bD
		k2 = e5
		goto io
	}
	e6 = 1
	kZ = bD + e6
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if k0 != 0 {
		e3 = e3 + e6
		bD = kZ
		e4 = e4 - e6
		e5 = k0
		goto in
	}
	k1 = kZ
	k2 = 0
io:
	k3 = k1
	k4 = k2
ip:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	if k4-r9 != 0 {
		bE = ak
		goto x
	}
	goto ie
im:
	k3 = kV
	k4 = 0
	goto ip
bt:
	sb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sb | 512
	e7 = q
	goto D
bu:
	sd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	k5 = bG
	e8 = sd
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(e8)))
	se = int32(*(*uint16)(unsafe.Add(a, uint32(k6)+8)))
	switch se {
	case 0:
		goto l
	default:
	case 3:
		goto ir
	}
is:
	k7 = k5 - 1
	if k7 != 0 {
		k5 = k7
		e8 = e8 + 4
		goto iq
	}
	goto bv
ir:
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(k6)+10)))
	if sf == 1 {
		goto l
	}
	goto is
bw:
	fa = 1094992453
	fb = 1
	goto F
}
func Fn21641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, D7, h, n, jQ, g, jR, r, bm, D8, jS, D9, Ea, Eb, Ec, jT int32
	var jU, el, em, Ed, Ee, jV, jW, jX, Ef, Eg, ap, aq, U, F, jY, jZ int32
	var Eh, j0, q, k, Ei, bn, en, Ej, Ek, l, j1, aF, j2, j3, j4, El int32
	var Em, j5, En, j6, eo, bo, Eo, j7, ep, G, Ep, j8, Eq, j9, ka, eq int32
	var er, es, kb, kc, kd, ke, V, et, kf, eu, kg, ev, Er, kh, ki, ew int32
	var kj, ex, ey, kk, bp, bq, Es, ez, Et, kl, Eu, km, Ev, kn, ko, kp int32
	var kq, eA, kr, ks, Ew, Ex, kt, Ey, ku, kv, eB, eC, eD, kw, kx, ky int32
	var kz, W, eE, kA, eF, kB, eG, Ez, kC, kD, eH, kE, eI, eJ, kF, br int32
	var bs, EA, eK, EB, kG, EC, kH, ED, kI, kJ, kK, eL, eM, kL, kM, EE int32
	var eN, bt, kN, kO, kP, kQ, kR, eO, kS, kT, kU, kV, kW, eP, kX, kY int32
	var eQ, kZ, bu, k0, k1, bv, k2, X, k3, Y, EF, eR, EG, k4, EH, k5 int32
	var EI, k6, EJ, k7, EK, k8, EL, k9, la, lb, lc, ld, le, eS, lf, lg int32
	var bw, bx, eT, lh, li, lj, lk, ll, aG, lm, au, eU, eV, EM, EN, EO int32
	var z, av, ln, EP, aH, by, EQ, H, aI, ER, eW, bz, lo, eX, lp, lq int32
	var lr, ls, lt, eY, lu, lv, lw, lx, ly, lz, eZ, lA, e0, lB, aw, ax int32
	var lC, lD, lE, lF, e1, lG, lH, lI, lJ, lK, lL, lM, lN, e2, e3, ES int32
	var bA, lO, bB, lP, lQ, bC, e4, bD, e5, lR, lS, e6, bE, e7, lT, lU int32
	var c, e8, lV, f, lW, o, e9, aJ, lX, lY, fa, fb, ET, EU, d, bF int32
	var ay, aK, e, EV, w, EW, EX, I, lZ, bG, l4, l5, bH, l6, bI, fc int32
	var l7, az, bJ, l8, l9, fd, EY, ma, aA, mb, mc, fe, EZ, md, aL, ff int32
	var me, E0, mf, mg, E1, mh, mi, fg, E2, mj, bK, mk, ml, bL, fh, i int32
	var mm, fi, mn, mo, mp, mq, bM, bN, mr, ms, mt, mu, bO, aM, mv, fj int32
	var mw, fk, mx, aN, bP, bQ, my, bR, mz, mA, mB, mC, mD, mE, fl, mF int32
	var mG, mH, mI, fm, bS, mJ, fn, mK, mL, mM, mN, mO, mP, fo, mQ, mR int32
	var mS, mT, mU, fp, fq, mV, fr, mW, E3, bT, mX, bU, mY, mZ, fs, E4 int32
	var m0, m1, aO, s, m2, m3, bV, aP, m4, ft, m5, fu, m6, aQ, bW, bX int32
	var m7, m8, bY, m9, na, nb, nc, nd, ne, bZ, nf, fv, fw, fx, b0, ng int32
	var nh, ni, nj, nk, nl, nm, nn, fy, no, np, nq, fz, nr, ns, nt, nu int32
	var fA, fB, nv, b1, fC, fD, nw, nx, ny, nz, nA, nB, nC, fE, nD, nE int32
	var nF, nG, nH, nI, nJ, fF, nK, nL, b2, fG, nM, fH, nN, fI, nO, nP int32
	var fJ, nQ, b3, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, fK, n1, E5 int32
	var fL, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, fM, oe, of int32
	var fN, og, E6, E7, fO, E8, aR, b4, oh, fP, oi, E9, fQ, fR, oj, Fa int32
	var J, ok, ol, fS, om, b5, fT, on, fU, oo, op, oq, or, Fb, Fc, os int32
	var fV, fW, fX, fY, ot, ou, Fd, Fe, ov, fZ, b6, ow, ox, oy, f0, oz int32
	var b7, f1, oA, f2, oB, oC, oD, oE, oF, oG, oH, Ff, oI, Fg, Fh, Fi int32
	var aS, oJ, Fj, Fk, oK, oL, oM, f3, Fl, oN, b8, b9, ca, oO, f4, oP int32
	var oQ, oR, f5, oS, oT, oU, oV, oW, f6, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, Fm, Fn, cb, o5, o6, o7, o8, o9, cc, cd, ce, pa, f7, pb, pc int32
	var pd, f8, pe, pf, pg, ph, pi, f9, pj, pk, pl, pm, pn, po, pp, pq int32
	var Fo, Fp, pr, cf, Fq, Fr, aT, ga, aU, ps, Fs, gb, gc, pt, pu, pv int32
	var pw, gd, ge, px, py, cg, pz, ch, pA, pB, pC, pD, pE, pF, pG, pH int32
	var gf, gg, pI, ci, cj, ck, pJ, gh, pK, pL, pM, gi, pN, pO, pP, pQ int32
	var pR, gj, pS, pT, pU, pV, pW, pX, pY, pZ, Ft, Fu, p0, Fv, Fw, aV int32
	var p1, Fx, Fy, p2, p3, p4, gk, Fz, p5, cl, cm, cn, p6, gl, p7, p8 int32
	var p9, gm, qa, qb, qc, qd, qe, gn, qf, qg, qh, qi, qj, qk, ql, qm int32
	var FA, FB, co, qn, qo, qp, qq, qr, cp, cq, cr, qs, gp, qt, qu, qv int32
	var gq, qw, qx, qy, qz, qA, gr, qB, qC, qD, qE, qF, qG, qH, qI, FC int32
	var FD, qJ, cs, FE, FF, aW, gs, aX, qK, FG, gt, gu, qL, qM, qN, qO int32
	var gv, gw, qP, qQ, ct, qR, cu, qS, qT, qU, qV, qW, qX, qY, qZ, gx int32
	var gy, q0, cv, cw, cx, q1, gz, q2, q3, q4, gA, q5, q6, q7, q8, q9 int32
	var gB, ra, rb, rc, rd, re, rf, rg, rh, FH, FI, ri, FJ, FK, cy, rj int32
	var rk, rl, rm, rn, cz, cA, cB, ro, gC, rp, rq, rr, gD, rs, rt, ru int32
	var rv, rw, gE, rx, ry, rz, rA, rB, rC, rD, rE, FL, FM, rF, cC, FN int32
	var FO, aY, gF, aZ, rG, FP, gG, gH, rH, rI, rJ, rK, gI, gJ, rL, rM int32
	var cD, rN, cE, rO, rP, rQ, rR, rS, rT, rU, rV, gK, gL, rW, cF, cG int32
	var cH, rX, gM, rY, rZ, r0, gN, r1, r2, r3, r4, r5, gO, r6, r7, r8 int32
	var r9, sa, sb, sc, sd, FQ, FR, gP, se, sf, sg, sh, gQ, si, sj, sk int32
	var sl, sm, gR, sn, so, gS, sp, cI, sq, cJ, sr, ss, Z, st, aa, FS int32
	var gT, FT, su, FU, sv, FV, sw, FW, sx, FX, sy, FY, sz, sA, sB, sC int32
	var sD, sE, gU, FZ, gV, F0, a0, sF, F1, F2, sG, sH, sI, gW, F3, sJ int32
	var cK, cL, cM, sK, gX, sL, sM, sN, gY, sO, sP, sQ, sR, sS, gZ, sT int32
	var sU, sV, sW, sX, sY, sZ, s0, F4, F5, cN, s1, s2, s3, s4, s5, cO int32
	var cP, cQ, s6, g0, s7, s8, s9, g1, ta, tb, tc, td, te, g2, tf, tg int32
	var th, ti, tj, tk, tl, tm, F6, F7, tn, F8, cR, to, tp, g3, F9, a1 int32
	var g4, tq, j, Ga, ar, tr, g5, ts, tt, g6, g7, Gb, Gc, tu, g8, Gd int32
	var tv, p, g9, tw, Ge, Gf, K, Gg, Gh, Gi, a2, tx, Gj, Gk, ty, tz int32
	var tA, ha, Gl, tB, cS, cT, cU, tC, hb, tD, tE, tF, hc, tG, tH, tI int32
	var tJ, tK, hd, tL, tM, tN, tO, tP, tQ, tR, tS, Gm, Gn, Go, tT, aB int32
	var tU, he, tV, tW, a3, tX, tY, tZ, t0, t1, hf, t2, t3, t4, hg, Gp int32
	var t5, hh, t6, hi, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, Gq, L int32
	var Gr, a4, uh, Gs, Gt, ui, uj, uk, hj, Gu, ul, cV, cW, cX, um, hk int32
	var un, uo, up, hl, uq, ur, us, ut, uu, hm, uv, uw, ux, uy, uz, uA int32
	var uB, uC, Gv, Gw, Gx, cY, uD, uE, Gy, cZ, uF, Gz, uG, uH, GA, uI int32
	var uJ, uK, uL, uM, A, GB, a5, c0, GC, hn, ab, uN, ho, c1, c2, uO int32
	var hp, uP, uQ, uR, uS, uT, uU, uV, uW, hq, uX, uY, c3, uZ, hr, u0 int32
	var u1, u2, c4, ac, u3, ad, GD, hs, GE, u4, GF, u5, GG, u6, GH, u7 int32
	var GI, u8, GJ, u9, va, vb, vc, vd, ve, N, vf, c5, GK, GL, O, vg int32
	var vh, ht, vi, c6, hu, vj, hv, vk, vl, vm, vn, GM, GN, vo, hw, hx int32
	var hy, hz, vp, vq, GO, GP, vr, hA, c7, vs, vt, vu, hB, vv, c8, hC int32
	var vw, hD, vx, vy, vz, vA, vB, vC, vD, GQ, vE, GR, GS, GT, a6, vF int32
	var GU, GV, vG, vH, vI, hE, GW, vJ, c9, da, db, vK, hF, vL, vM, vN int32
	var hG, vO, vP, vQ, vR, vS, hH, vT, vU, vV, vW, vX, vY, vZ, v0, GX int32
	var GY, hI, GZ, hJ, v1, G1, v2, v3, G2, v4, v5, v6, B, G3, a7, dc int32
	var G4, dd, v7, G5, P, v8, v9, hK, wa, de, hL, wb, hM, wc, wd, we int32
	var wf, G6, G7, wg, hN, hO, hP, hQ, wh, wi, G8, G9, wj, hR, df, wk int32
	var wl, wm, hS, wn, dg, hT, wo, hU, wp, wq, wr, ws, wt, wu, wv, Ha int32
	var ww, Hb, Hc, Hd, a8, wx, He, Hf, wy, wz, wA, hV, Hg, wB, dh, di int32
	var dj, wC, hW, wD, wE, wF, hX, wG, wH, wI, wJ, wK, hY, wL, wM, wN int32
	var wO, wP, wQ, wR, wS, Hh, Hi, wT, hZ, wU, wV, Hj, Hk, wW, dk, h0 int32
	var wX, Hl, Hm, wY, wZ, w0, Hn, a9, w1, Ho, Hp, w2, w3, w4, h1, Hq int32
	var w5, dl, dm, dn, w6, h2, w7, w8, w9, h3, xa, xb, xc, xd, xe, h4 int32
	var xf, xg, xh, xi, xj, xk, xl, xm, Hr, Hs, Q, xn, do, Ht, Hu, Hv int32
	var ba, xo, Hw, Hx, xp, xq, xr, h5, Hy, xs, dp, dq, dr, xt, h6, xu int32
	var xv, xw, h7, xx, xy, xz, xA, xB, h8, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, Hz, HA, h9, HB, ia, xK, HC, xL, xM, HD, xN, xO, xP, C, HE int32
	var bb, ds, HF, dt, xQ, HG, HH, bc, xR, HI, HJ, xS, xT, xU, ib, HK int32
	var xV, du, dv, dw, xW, ic, xX, xY, xZ, id, x0, x1, x2, x3, x4, ie int32
	var x5, x6, x7, x8, x9, ya, yb, yc, HL, HM, yd, HN, ye, HO, bd, yf int32
	var HP, HQ, yg, yh, yi, ig, HR, yj, dx, dy, dz, yk, ih, yl, ym, yn int32
	var ii, yo, yp, yq, yr, ys, ij, yt, yu, yv, yw, yx, yy, yz, yA, HS int32
	var HT, R, yB, dA, HU, HV, HW, ik, HX, il, yC, HY, yD, yE, HZ, yF int32
	var yG, yH, D, H0, be, dB, H1, dC, yI, H2, H3, yJ, H4, H5, yK, H6 int32
	var H7, S, bf, yL, dD, H8, im, yM, dE, in, yN, io, yO, yP, yQ, ip int32
	var H9, yR, iq, yS, ir, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3 int32
	var is, Ia, it, y4, Ib, y5, y6, Ic, y7, y8, y9, E, Id, bg, dF, Ie int32
	var dG, za, iu, iv, zb, dH, iw, zc, ix, zd, ze, zf, iy, iz, zg, If int32
	var zh, iA, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, dI, zt, zu int32
	var iB, zv, bh, zw, zx, zy, zz, zA, iC, zB, zC, zD, iD, Ig, zE, iE int32
	var zF, iF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT int32
	var iG, dJ, zU, iH, zV, zW, zX, zY, zZ, z0, z1, z2, iI, z3, z4, dK int32
	var z5, iJ, z6, z7, z8, dL, ae, z9, af, Ih, iK, Ii, Aa, Ij, Ab, Ik int32
	var Ac, Il, Ad, Im, Ae, In, Af, Ag, Ah, Ai, Aj, Ak, iL, Io, Al, iM int32
	var Ip, bi, Am, Iq, Ir, An, Ao, Ap, iN, Is, Aq, dM, dN, dO, Ar, iO int32
	var As, At, Au, iP, Av, Aw, Ax, Ay, Az, iQ, AA, AB, AC, AD, AE, AF int32
	var AG, AH, It, Iu, AI, dP, AJ, AK, AL, AM, dQ, dR, dS, AN, iR, AO int32
	var AP, AQ, iS, AR, AS, AT, AU, AV, iT, AW, AX, AY, AZ, A0, A1, A2 int32
	var A3, Iv, Iw, A4, Ix, dT, iU, Iy, Iz, ag, dU, iV, dV, A5, A6, A7 int32
	var iW, A8, A9, Ba, Bb, Bc, Bd, Be, iX, Bf, Bg, dW, Bh, iY, Bi, dX int32
	var Bj, Bk, ah, Bl, ai, IA, iZ, IB, Bm, IC, Bn, ID, Bo, IE, Bp, IF int32
	var Bq, IG, Br, Bs, Bt, Bu, i0, i1, Bv, Bw, Bx, bj, dY, By, Bz, IH int32
	var BA, II, IJ, i2, BB, IK, IL, aj, i3, dZ, BC, BD, BE, BF, BG, i4 int32
	var BH, BI, BJ, BK, i5, BL, BM, i6, BN, BO, d0, BP, BQ, d1, ak, BR int32
	var al, IM, i7, IN, BS, IO, BT, IP, BU, IQ, BV, IR, BW, IS, BX, BY int32
	var BZ, B0, i8, i9, B1, aC, B2, bk, IT, as, B3, d2, d3, d4, B4, ja int32
	var B5, B6, B7, jb, B8, B9, Ca, Cb, jc, jd, Cc, Cd, Ce, Cf, Cg, Ch int32
	var Ci, je, Cj, Ck, Cl, Cm, Cn, d5, Co, Cp, IU, Cq, IV, Cr, IW, IX int32
	var IY, IZ, Cs, d6, d7, d8, Ct, Cu, Cv, I0, jf, Cw, jg, Cx, I1, jh int32
	var Cy, ji, jj, Cz, CA, CB, CC, CD, CE, CF, CG, CH, I2, jk, CI, CJ int32
	var CK, jl, d9, I3, CL, CM, CN, am, CO, jm, jn, CP, ea, I4, CQ, jo int32
	var aD, CR, jp, CS, I5, CT, I6, CU, CV, CW, jq, eb, I7, CX, CY, u int32
	var I8, CZ, I9, aE, C0, ec, ed, ee, C1, jr, C2, C3, C4, js, C5, C6 int32
	var C7, C8, jt, ju, C9, Da, Db, Dc, Dd, De, Df, jv, Dg, Dh, Di, Dj int32
	var Dk, Dl, jw, jx, jy, Dm, Dn, Do, Dp, at, Dq, jz, jA, Dr, jB, jC int32
	var Ds, Ja, Dt, Du, jD, Dv, jE, jF, Dw, ef, eg, Jb, jG, Jc, Dx, Jd int32
	var Dy, Je, Dz, DA, DB, DC, jH, eh, Jf, DD, DE, DF, DG, v, t, x int32
	var y, Jg, Jh, Ji, jI, jJ, ei, DH, DI, DJ, DK, jK, DL, DM, DN, DO int32
	var DP, jL, DQ, DR, jM, DS, ej, DT, ek, DU, DV, an, DW, ao, Jj, jN int32
	var Jk, DX, Jl, DY, Jm, DZ, Jn, D0, Jo, D1, Jp, D2, D3, D4, D5, jO int32
	var jP, D6, Jq, bl, Jr int32
	var Js int64
	_, _, _ = IW, IY, Jh
	T = 0
	D7 = m.G0
	h = D7 - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n == T {
		goto B
	}
	jQ = n >> 31
	g = n ^ jQ - jQ
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = jR
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bm <= jR {
		goto ah
	}
	ap = l1
	aq = h
	U = bm
ai:
	F = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if F == 0 {
		goto aj
	}
	j0 = F >> 31
	q = F ^ j0 - j0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 1 {
		goto C
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if Ei != 1 {
		goto C
	}
	bn = g << 2
	if uint32(bn) <= 32512 {
		goto ak
	}
	m.StepsLeft = b - 1
	Ej = Fn21602(m, h, bn)
	a = m.M
	b = m.StepsLeft
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	l = Ej
	j1 = aq
al:
	aF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(g) <= uint32(q) {
		goto am
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if Ex < 0 {
		goto an
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aF)))
	bt = q - 1
	if bt == 0 {
		goto ao
	}
	kN = F >> 31
	kO = bt & 7
	if kO == 0 {
		goto ap
	}
	kP = kO
	kQ = eN
	kR = aF
	eO = l
	kS = bt
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = kQ
	kT = 1
	kU = kS - kT
	kV = 4
	kW = eO + kV
	eP = kR + kV
	kX = *(*int32)(unsafe.Add(a, uint32(eP)))
	kY = kP - kT
	if kY != 0 {
		kP = kY
		kQ = kX
		kR = eP
		eO = kW
		kS = kU
		goto aq
	}
	eQ = kX
	kZ = eP
	bu = kW
	k0 = kU
ar:
	if 7 <= uint32(F^kN-kN-2) {
		goto as
	}
	ld = eQ
	le = bu
at:
	*(*int32)(unsafe.Add(a, uint32(le))) = ld
	v = l0
	t = q
	x = l
	y = h
b:
	Jg = *(*int32)(unsafe.Add(a, uint32(v)))
	if Jg < t {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	if t != 0 {
		goto aw
	}
ax:
	D6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if D6 == 0 {
		bl = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn21603(m, D6)
	a = m.M
	b = m.StepsLeft
	Jq = m.ExcPending
	if Jq != 0 {
		goto a
	}
	bl = y
d:
	m.G0 = bl + 16
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	Fn21634(m)
	a = m.M
	b = m.StepsLeft
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if bm == 0 {
		goto ay
	}
	jU = g + 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = jU
	el = jU << 2
	if uint32(el) <= 32512 {
		goto az
	}
	m.StepsLeft = b - 1
	Ed = Fn21602(m, h, el)
	a = m.M
	b = m.StepsLeft
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	jV = Ed
	jW = h
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = jV
	jX = h + 4
	m.StepsLeft = b - 1
	Ef = Fn21627(m, jX, l1, l3)
	a = m.M
	b = m.StepsLeft
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	if Ef == 0 {
		goto B
	}
	ap = jX
	aq = jW
	U = 0 - bm
	goto ai
ay:
	if g == 1 {
		goto aB
	}
	jS = 1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jS
	D9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D9 <= 0 {
		goto aD
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jT = Ec
aE:
	*(*int32)(unsafe.Add(a, uint32(jT))) = 1
	bl = h
	goto d
aB:
	D8 = *(*int32)(unsafe.Add(a, uint32(r)))
	jS = base.B2i32(D8 != 1)
	goto aC
aD:
	m.StepsLeft = b - 1
	Ea = Fn21644(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Eb = m.ExcPending
	if Eb == 0 {
		jT = Ea
		goto aE
	}
a:
	m.StepsLeft = b
	return
az:
	em = h - (el+15)&-16
	m.G0 = em
	jV = em
	jW = em
	goto aA
aj:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if jZ == jY {
		bl = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn21603(m, jZ)
	a = m.M
	b = m.StepsLeft
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	bl = h
	goto d
D:
	v = DE
	t = 0
	x = DF
	y = DG
	goto b
C:
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if eS == 0 {
		goto aF
	}
	lk = 1
	if eS&lk != 0 {
		goto aG
	}
	ll = eS
	aG = r
	lm = T
	au = g
aH:
	eU = au << 2
	if uint32(eU) <= 32512 {
		goto aI
	}
	m.StepsLeft = b - 1
	EM = Fn21602(m, h, eU)
	a = m.M
	b = m.StepsLeft
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	EO = *(*int32)(unsafe.Add(a, uint32(aG)))
	z = EO
	av = EM
	ln = aq
aJ:
	if z&255 == 0 {
		goto aK
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(z&(0-z))+uint32(_consts[30]))))
	H = EP - 2
aL:
	aI = 32 - H
	ER = *(*int32)(unsafe.Add(a, uint32(aG)))
	eW = int32(uint32(ER) >> (uint(H) % 32))
	bz = au - 1
	if bz == 0 {
		e2 = av
		e3 = eW
		goto E
	}
	lo = bz & 3
	if lo != 0 {
		goto aM
	}
	eZ = av
	lA = aG
	e0 = eW
	lB = bz
aN:
	if uint32(au-2) < 3 {
		e2 = eZ
		e3 = e0
		goto E
	}
	aw = eZ
	ax = lA + 16
	lC = e0
	lD = lB
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = 12
	lF = *(*int32)(unsafe.Add(a, uint32(ax-lE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(int64(lF<<(uint(aI)%32)) + int64(lC))
	e1 = 4
	lG = 8
	lH = *(*int32)(unsafe.Add(a, uint32(ax-lG)))
	*(*int32)(unsafe.Add(a, uint32(aw+e1))) = int32(int64(lH<<(uint(aI)%32)) | int64(int32(uint32(lF)>>(uint(H)%32))))
	lI = *(*int32)(unsafe.Add(a, uint32(ax-e1)))
	*(*int32)(unsafe.Add(a, uint32(aw+lG))) = int32(int64(lI<<(uint(aI)%32)) | int64(int32(uint32(lH)>>(uint(H)%32))))
	lJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw+lE))) = int32(int64(lJ<<(uint(aI)%32)) | int64(int32(uint32(lI)>>(uint(H)%32))))
	lK = 16
	lL = aw + lK
	lM = int32(uint32(lJ) >> (uint(H) % 32))
	lN = lD - e1
	if lN != 0 {
		aw = lL
		ax = ax + lK
		lC = lM
		lD = lN
		goto aO
	}
	e2 = lL
	e3 = lM
E:
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	ES = *(*int32)(unsafe.Add(a, uint32(av+au<<2-4)))
	bA = au - base.B2i32(ES == 0)
	lO = av
	bB = lm + 1
	lP = ln
	lQ = H
aP:
	if bA < bB {
		goto aQ
	}
	bC = bA
aR:
	m.StepsLeft = b - 1
	e4 = Fn21774(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	e5 = e4 >> (uint(bD) % 32)
	if e5 < (bC+bD)>>(uint(bD)%32) {
		goto aS
	}
	lR = e5
aT:
	if e5 < bC {
		goto aU
	}
	lS = 0
aV:
	c = bA
	e8 = e4<<(uint(bD)%32) + lS + 4
	lV = g * 3
	f = lO
	lW = 0
	o = bB
	e9 = lP
	aJ = lQ
aW:
	lX = g << 1
	if lX < e8 {
		goto aX
	}
	lY = lX
aY:
	fa = (lV + lY) << 2
	if uint32(fa) <= 32512 {
		goto aZ
	}
	m.StepsLeft = b - 1
	ET = Fn21602(m, h, fa)
	a = m.M
	b = m.StepsLeft
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	d = ET
	bF = e9
a0:
	ay = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aK = g << 2
	e = d + aK
	EV = m.G0
	w = EV - 16
	m.G0 = w
	if q != 1 {
		goto F
	}
	EW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if EW != 2 {
		goto F
	}
	EX = m.G0
	I = EX - 16
	m.G0 = I
	lZ = U << 5
	bG = *(*int32)(unsafe.Add(a, uint32(k+U<<2-4)))
	if uint32(bG) < 256 {
		goto a1
	}
	l4 = 9
a2:
	if uint32(bG) < 16777216 {
		goto a3
	}
	l5 = 25
a4:
	if uint32(bG) < 65536 {
		goto a5
	}
	bH = l5
a6:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(bH)%32)))+uint32(_consts[30]))))
	bI = lZ + l6 + bH - 33
	fc = 1
	l7 = 9
	az = c - fc
	bJ = *(*int32)(unsafe.Add(a, uint32(f+az<<2)))
	if uint32(bJ) < 256 {
		goto a7
	}
	l8 = l7
a8:
	if uint32(bJ) < 16777216 {
		goto a9
	}
	l9 = 25
ba:
	if uint32(bJ) < 65536 {
		goto bb
	}
	fd = l9
bc:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(fd)%32)))+uint32(_consts[30]))))
	ma = fd + EY
	aA = ma + c<<5 - 33
	if uint32(aA) < 256 {
		goto bd
	}
	mb = l7
be:
	if uint32(aA) < 16777216 {
		goto bf
	}
	mc = 25
bg:
	if uint32(aA) < 65536 {
		goto bh
	}
	fe = mc
bi:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(fe)%32)))+uint32(_consts[30]))))
	md = fe + EZ
	aL = md - 1
	if uint32(aL) < uint32(bI) {
		goto bj
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(k)))
	mj = -1
	bK = E2 & int32(int64(mj<<(uint(bI)%32))^int64(mj))
	if uint32(bK) < uint32(aA) {
		goto bk
	}
	mk = bK
bl:
	bL = int32(uint32(mk) >> 1)
	fh = md - 2
bm:
	if c == 1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	if c <= 99 {
		goto bo
	}
	fN = c << 2
	if uint32(fN) <= 32512 {
		goto bp
	}
	m.StepsLeft = b - 1
	E6 = Fn21602(m, I+4, fN)
	a = m.M
	b = m.StepsLeft
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	fO = E6
bq:
	m.StepsLeft = b - 1
	Fn21761(m, fO, f, c, e)
	a = m.M
	b = m.StepsLeft
	E8 = m.ExcPending
	if E8 != 0 {
		goto a
	}
	aR = fO
br:
	b4 = int32(uint32(bL) >> 5)
	if b4 == 0 {
		goto G
	}
	oh = b4 << 2
	if oh == 0 {
		goto G
	}
	base.MemoryFill(m, e, int32(0), oh)
G:
	fP = bI - fh
	oi = 1
	*(*int32)(unsafe.Add(a, uint32(e+b4<<2))) = oi << (uint(bL) % 32)
	m.StepsLeft = b - 1
	Fn21811(m, d, e, b4+oi, f, c)
	a = m.M
	b = m.StepsLeft
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	fQ = (ma + 30) & 31
	fR = d + az<<2
	if c <= 29 {
		goto bs
	}
	if c <= 99 {
		goto bt
	}
	ri = fP
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21678(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	FJ = m.ExcPending
	if FJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, aR)
	a = m.M
	b = m.StepsLeft
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	cy = c<<2 - 4
	rj = c + 1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = rj - 1
	if rk <= 0 {
		goto bw
	}
	rl = *(*int32)(unsafe.Add(a, uint32(cy+d)))
	rm = *(*int32)(unsafe.Add(a, uint32(cy+f)))
	if rl == rm {
		cy = cy - 4
		rj = rk
		goto bv
	}
	if uint32(rl) <= uint32(rm) {
		goto H
	}
bw:
	rn = 0
	if c != 1 {
		goto bx
	}
	rB = d
	rC = d
	rD = f
	rE = rn
by:
	FL = *(*int32)(unsafe.Add(a, uint32(rC)))
	FM = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = FL - FM - rE
H:
	rF = 1
	cC = ri - rF
	FN = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>3)&536870908)))
	if int32(uint32(FN)>>(uint(cC)%32))&rF == 0 {
		goto n
	}
	FO = *(*int32)(unsafe.Add(a, uint32(fR)))
	aY = 1
	gF = 31
	aZ = d + c<<2
	rG = aZ - 4
	FP = *(*int32)(unsafe.Add(a, uint32(rG)))
	gG = FP << (uint(aY) % 32)
	gH = c - aY
	if gH == 0 {
		gK = gG
		gL = aZ
		goto I
	}
	if gH&1 != 0 {
		goto bz
	}
	rK = rG
	gI = gG
	gJ = aZ
	rL = gH
bA:
	if c == 2 {
		gK = gI
		gL = gJ
		goto I
	}
	rM = 8
	cD = rK - rM
	rN = gI
	cE = gJ - rM
	rO = rL
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = 4
	rQ = *(*int32)(unsafe.Add(a, uint32(cD+rP)))
	*(*int32)(unsafe.Add(a, uint32(cE+rP))) = rN | int32(uint32(rQ)>>(uint(gF)%32))
	rR = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = rQ<<(uint(aY)%32) | int32(uint32(rR)>>(uint(gF)%32))
	rS = 8
	rT = cE - rS
	rU = rR << (uint(aY) % 32)
	rV = rO - 2
	if rV != 0 {
		cD = cD - rS
		rN = rU
		cE = rT
		rO = rV
		goto bB
	}
	gK = rU
	gL = rT + 8
I:
	*(*int32)(unsafe.Add(a, uint32(gL-4))) = gK
	if int32(uint32(FO)>>(uint(fQ)%32)) == 0 {
		goto n
	}
	rW = 0
	if c != 1 {
		goto bC
	}
	sa = d
	sb = d
	sc = f
	sd = rW
bD:
	FQ = *(*int32)(unsafe.Add(a, uint32(sb)))
	FR = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = FQ - FR - sd
n:
	if cC != 0 {
		ri = cC
		goto bu
	}
J:
	if c != 0 {
		goto bE
	}
bF:
	gV = c << 2
	if gV == 0 {
		goto K
	}
	base.MemoryFill(m, gV+e, int32(0), gV)
K:
	F0 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 0 < c {
		goto bG
	}
	gW = e
bH:
	m.StepsLeft = b - 1
	F3 = Fn21663(m, d, gW, gW-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if F3 == 0 {
		goto o
	}
	sJ = 0
	if c != 1 {
		goto bI
	}
	sX = d
	sY = d
	sZ = f
	s0 = sJ
bJ:
	F4 = *(*int32)(unsafe.Add(a, uint32(sY)))
	F5 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = F4 - F5 - s0
o:
	cN = c<<2 - 4
	s1 = c + 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s2 = s1 - 1
	if s2 <= 0 {
		goto bL
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cN+d)))
	s4 = *(*int32)(unsafe.Add(a, uint32(cN+f)))
	if s3 == s4 {
		cN = cN - 4
		s1 = s2
		goto bK
	}
	if uint32(s3) <= uint32(s4) {
		goto L
	}
bL:
	s5 = 0
	if c != 1 {
		goto bM
	}
	tj = d
	tk = d
	tl = f
	tm = s5
bN:
	F6 = *(*int32)(unsafe.Add(a, uint32(tk)))
	F7 = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = F6 - F7 - tm
L:
	tn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if tn == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn21603(m, tn)
	a = m.M
	b = m.StepsLeft
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
p:
	m.G0 = I + 16
M:
	m.G0 = w + 16
	if lW != 0 {
		goto e
	}
	if o <= q {
		goto bO
	}
	dT = o << 2
	if uint32(dT) <= 32512 {
		goto bP
	}
	m.StepsLeft = b - 1
	Iy = Fn21602(m, h, dT)
	a = m.M
	b = m.StepsLeft
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
	ag = Iy
	dU = bF
bQ:
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	dV = q - 1
	if dV == 0 {
		goto bR
	}
	A5 = F >> 31
	A6 = dV & 7
	if A6 == 0 {
		goto bS
	}
	A7 = A6
	iW = ag
	A8 = dV
	A9 = iV
	Ba = ay
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = A9
	Bb = 1
	Bc = A8 - Bb
	Bd = 4
	Be = iW + Bd
	iX = Ba + Bd
	Bf = *(*int32)(unsafe.Add(a, uint32(iX)))
	Bg = A7 - Bb
	if Bg != 0 {
		A7 = Bg
		iW = Be
		A8 = Bc
		A9 = Bf
		Ba = iX
		goto bT
	}
	dW = Be
	Bh = Bc
	iY = Bf
	Bi = iX
bU:
	if uint32(F^A5-A5-2) < 7 {
		i0 = dW
		i1 = iY
		goto N
	}
	dX = 0
	Bj = Bh
	Bk = iY
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = dX + dW
	*(*int32)(unsafe.Add(a, uint32(ah))) = Bk
	Bl = 4
	ai = dX + Bi
	IA = *(*int32)(unsafe.Add(a, uint32(ai+Bl)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bl))) = IA
	iZ = 8
	IB = *(*int32)(unsafe.Add(a, uint32(ai+iZ)))
	*(*int32)(unsafe.Add(a, uint32(ah+iZ))) = IB
	Bm = 12
	IC = *(*int32)(unsafe.Add(a, uint32(ai+Bm)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bm))) = IC
	Bn = 16
	ID = *(*int32)(unsafe.Add(a, uint32(ai+Bn)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bn))) = ID
	Bo = 20
	IE = *(*int32)(unsafe.Add(a, uint32(ai+Bo)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bo))) = IE
	Bp = 24
	IF = *(*int32)(unsafe.Add(a, uint32(ai+Bp)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bp))) = IF
	Bq = 28
	IG = *(*int32)(unsafe.Add(a, uint32(ai+Bq)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bq))) = IG
	Br = 32
	Bs = dX + Br
	Bt = *(*int32)(unsafe.Add(a, uint32(ai+Br)))
	Bu = Bj - iZ
	if Bu != 0 {
		dX = Bs
		Bj = Bu
		Bk = Bt
		goto bV
	}
	i0 = Bs + dW
	i1 = Bt
N:
	*(*int32)(unsafe.Add(a, uint32(i0))) = i1
	if o == q {
		bj = ag
		dY = dU
		goto q
	}
	Bv = F >> 31
	Bw = (F ^ Bv - Bv) << 2
	Bx = dT - Bw
	if Bx == 0 {
		bj = ag
		dY = dU
		goto q
	}
	base.MemoryFill(m, ag+Bw, int32(0), Bx)
	bj = ag
	dY = dU
q:
	By = *(*int32)(unsafe.Add(a, uint32(bj)))
	if By&1 != 0 {
		goto O
	}
	if 2 <= uint32(U) {
		goto bW
	}
	IH = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(IH*(int32(base.Ui32(int32(4627))>>(uint(By<<1&12)%32))&3)) < uint32((o-base.B2i32(aJ != 0))<<5+aJ) {
		goto O
	}
	BA = o << 2
	if BA == 0 {
		goto f
	}
	base.MemoryFill(m, e, int32(0), BA)
f:
	IJ = base.B2i32(o <= c)
	if o <= c {
		goto bX
	}
	i2 = o << 2
	if uint32(i2) <= 32512 {
		goto bY
	}
	m.StepsLeft = b - 1
	IK = Fn21602(m, h, i2)
	a = m.M
	b = m.StepsLeft
	IL = m.ExcPending
	if IL != 0 {
		goto a
	}
	aj = IK
bZ:
	if c != 0 {
		goto b0
	}
b1:
	if c == o {
		aC = aj
		goto r
	}
	B1 = (o - c) << 2
	if B1 == 0 {
		aC = aj
		goto r
	}
	base.MemoryFill(m, aj+c<<2, int32(0), B1)
	aC = aj
r:
	B2 = e + g<<2
	bk = e + g<<3
	m.StepsLeft = b - 1
	Fn21761(m, B2, aC, o, bk)
	a = m.M
	b = m.StepsLeft
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	if c < o {
		goto b2
	}
	as = o
b3:
	if as == 0 {
		goto s
	}
	B3 = 0
	if as != 1 {
		goto b4
	}
	Cg = e
	Ch = e
	Ci = d
	je = B3
b5:
	Cj = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Ck = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Cl = Cj - Ck
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Cl - je
	Cm = base.B2i32(uint32(Cj) < uint32(Ck)) | base.B2i32(uint32(Cl) < uint32(je))
b6:
	if Cm == 0 {
		goto s
	}
	Cn = o - as + 1
	d5 = d + (as<<2 + aK)
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Co = Cn - 1
	if Co == 0 {
		goto s
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = Cp - 1
	if Cp == 0 {
		Cn = Co
		d5 = d5 + 4
		goto b7
	}
s:
	m.StepsLeft = b - 1
	Fn21734(m, bk, B2, e, o)
	a = m.M
	b = m.StepsLeft
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
	if aJ != 0 {
		goto b8
	}
b9:
	if IJ == 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	IY = Fn21676(m, e, aC, c, bk, o)
	a = m.M
	b = m.StepsLeft
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
cb:
	if c == 0 {
		goto cc
	}
	Cs = 0
	if c != 1 {
		goto cd
	}
	CD = d
	CE = e
	CF = d
	CG = Cs
ce:
	CH = *(*int32)(unsafe.Add(a, uint32(CF)))
	I2 = *(*int32)(unsafe.Add(a, uint32(CE)))
	jk = CH + I2
	CI = jk + CG
	*(*int32)(unsafe.Add(a, uint32(CD))) = CI
	CJ = base.B2i32(uint32(jk) < uint32(CH)) | base.B2i32(uint32(CI) < uint32(jk))
cf:
	if CJ == 0 {
		am = c
		goto P
	}
	if g < c {
		goto cg
	}
	CK = g
ch:
	jl = c
	d9 = d + c<<2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jl == CK {
		goto e
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(d9+aK)))
	CL = 1
	CM = I3 + CL
	*(*int32)(unsafe.Add(a, uint32(d9))) = CM
	CN = jl + CL
	if CM == 0 {
		jl = CN
		d9 = d9 + 4
		goto ci
	}
	am = CN
P:
	if g <= am {
		goto e
	}
	CO = n >> 31
	jm = n ^ CO - CO
	jn = (jm - am) & 3
	if jn != 0 {
		goto cj
	}
	jo = am
ck:
	if 4294967292 < uint32(am-jm) {
		goto e
	}
	aD = d + jo<<2
	CR = jm - jo
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = aD + aK
	Js = *(*int64)(unsafe.Add(a, uint32(jp)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = Js
	CS = 8
	I5 = *(*int32)(unsafe.Add(a, uint32(jp+CS)))
	CT = 12
	I6 = *(*int32)(unsafe.Add(a, uint32(jp+CT)))
	*(*int32)(unsafe.Add(a, uint32(aD+CT))) = I6
	*(*int32)(unsafe.Add(a, uint32(aD+CS))) = I5
	CU = CR - 4
	if CU != 0 {
		aD = aD + 16
		CR = CU
		goto cl
	}
e:
	CV = 0 - n
	if CV < n {
		goto cm
	}
	CW = CV
cn:
	jq = CW<<2 + d - 4
	eb = g
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if I7 != 0 {
		goto cp
	}
	CX = 1
	CY = eb - CX
	if CX < eb {
		jq = jq - 4
		eb = CY
		goto co
	}
	u = CY
cq:
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	CZ = 0
	if base.B2i32(I8&1 == CZ)|base.B2i32(u == CZ) != 0 {
		v = l0
		t = u
		x = d
		y = h
		goto b
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 0 <= I9 {
		v = l0
		t = u
		x = d
		y = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C0 = 0
	if u != 1 {
		goto cr
	}
	Dd = d
	De = aE
	Df = d
	jv = C0
cs:
	Dg = *(*int32)(unsafe.Add(a, uint32(De)))
	Dh = *(*int32)(unsafe.Add(a, uint32(Df)))
	Di = Dg - Dh
	*(*int32)(unsafe.Add(a, uint32(Dd))) = Di - jv
	Dj = base.B2i32(uint32(Dg) < uint32(Dh)) | base.B2i32(uint32(Di) < uint32(jv))
ct:
	if Dj != 0 {
		goto cu
	}
	at = u
cv:
	if base.B2i32(aE == d)|base.B2i32(g <= at) != 0 {
		goto t
	}
	Dq = n >> 31
	jz = n ^ Dq - Dq
	jA = (jz - at) & 3
	if jA != 0 {
		goto cw
	}
	jD = at
cx:
	if 4294967292 < uint32(at-jz) {
		goto t
	}
	Dv = jD << 2
	jE = d
	jF = aE
	Dw = jz - jD
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = Dv + jE
	eg = Dv + jF
	Jb = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = Jb
	jG = 4
	Jc = *(*int32)(unsafe.Add(a, uint32(eg+jG)))
	*(*int32)(unsafe.Add(a, uint32(ef+jG))) = Jc
	Dx = 8
	Jd = *(*int32)(unsafe.Add(a, uint32(eg+Dx)))
	*(*int32)(unsafe.Add(a, uint32(ef+Dx))) = Jd
	Dy = 12
	Je = *(*int32)(unsafe.Add(a, uint32(eg+Dy)))
	*(*int32)(unsafe.Add(a, uint32(ef+Dy))) = Je
	Dz = 16
	DA = Dw - jG
	if DA != 0 {
		jE = jE + Dz
		jF = jF + Dz
		Dw = DA
		goto cy
	}
t:
	DB = 0 - n
	if DB < n {
		goto cz
	}
	DC = DB
cA:
	jH = DC<<2 + d - 4
	eh = g
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(jH)))
	if Jf != 0 {
		goto cC
	}
	DD = 1
	if DD < eh {
		jH = jH - 4
		eh = eh - DD
		goto cB
	}
	DE = l0
	DF = d
	DG = h
	goto D
ak:
	en = aq - (bn+15)&-16
	m.G0 = en
	l = en
	j1 = en
	goto al
am:
	j2 = (q - g) << 2
	j3 = j2 + 4
	if uint32(j3) <= 32512 {
		goto cD
	}
	m.StepsLeft = b - 1
	El = Fn21602(m, h, j3)
	a = m.M
	b = m.StepsLeft
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	j5 = El
cE:
	m.StepsLeft = b - 1
	Fn21712(m, j5, l, aF, q, r, g)
	a = m.M
	b = m.StepsLeft
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	j6 = bn + l
	eo = j6 - 4
	bo = g
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(eo)))
	if Eo != 0 {
		goto cG
	}
	j7 = 1
	ep = bo - j7
	if j7 < bo {
		eo = eo - 4
		bo = ep
		goto cF
	}
	if ep == 0 {
		DE = l0
		DF = l
		DG = h
		goto D
	}
	G = ep
cH:
	Ep = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 0 <= Ep {
		v = l0
		t = G
		x = l
		y = h
		goto b
	}
	j8 = 0
	if G == j8 {
		V = j8
		goto Q
	}
	m.StepsLeft = b - 1
	Eq = Fn21665(m, l, r, l, G)
	a = m.M
	b = m.StepsLeft
	if Eq == 0 {
		goto cI
	}
	if g < G {
		goto cJ
	}
	j9 = g
cK:
	ka = G << 2
	eq = l + ka
	er = G
	es = r + ka
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er == j9 {
		goto u
	}
	kb = *(*int32)(unsafe.Add(a, uint32(es)))
	kc = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = kb - kc
	kd = 4
	ke = er + kc
	if kb == 0 {
		eq = eq + kd
		er = ke
		es = es + kd
		goto cL
	}
	V = ke
Q:
	if base.B2i32(l == r)|base.B2i32(g <= V) != 0 {
		goto u
	}
	et = (g - V) & 3
	if et != 0 {
		goto cM
	}
	ew = V
cN:
	if 4294967292 < uint32(V-g) {
		goto u
	}
	kj = ew << 2
	ex = l
	ey = r
	kk = g - ew
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = ex + kj
	bq = ey + kj
	Es = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = Es
	ez = 4
	Et = *(*int32)(unsafe.Add(a, uint32(bq+ez)))
	*(*int32)(unsafe.Add(a, uint32(bp+ez))) = Et
	kl = 8
	Eu = *(*int32)(unsafe.Add(a, uint32(bq+kl)))
	*(*int32)(unsafe.Add(a, uint32(bp+kl))) = Eu
	km = 12
	Ev = *(*int32)(unsafe.Add(a, uint32(bq+km)))
	*(*int32)(unsafe.Add(a, uint32(bp+km))) = Ev
	kn = 16
	ko = kk - ez
	if ko != 0 {
		ex = ex + kn
		ey = ey + kn
		kk = ko
		goto cO
	}
u:
	kp = 0 - n
	if kp < n {
		goto cP
	}
	kq = kp
cQ:
	eA = j6 - 4
	kr = kq + 1
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = kr - 1
	Ew = *(*int32)(unsafe.Add(a, uint32(eA)))
	if Ew == 0 {
		eA = eA - 4
		kr = ks
		goto cR
	}
	v = l0
	t = ks
	x = l
	y = h
	goto b
cD:
	j4 = j1 - (j2+19)&-16
	m.G0 = j4
	j5 = j4
	goto cE
cG:
	G = bo
	goto cH
cI:
	V = G
	goto Q
cJ:
	j9 = G
	goto cK
cM:
	kf = V << 2
	eu = r + kf
	kg = et
	ev = l + kf
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Er = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = Er
	kh = 4
	ki = kg - 1
	if ki != 0 {
		eu = eu + kh
		kg = ki
		ev = ev + kh
		goto cS
	}
	ew = et + V
	goto cN
cP:
	kq = n
	goto cQ
an:
	kt = 0
	if q == kt {
		W = kt
		goto R
	}
	m.StepsLeft = b - 1
	Ey = Fn21665(m, l, r, aF, q)
	a = m.M
	b = m.StepsLeft
	if Ey == 0 {
		goto cT
	}
	if g < q {
		goto cU
	}
	ku = g
cV:
	kv = q << 2
	eB = l + kv
	eC = q
	eD = r + kv
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC == ku {
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(eD)))
	kx = 1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kw - kx
	ky = 4
	kz = eC + kx
	if kw == 0 {
		eB = eB + ky
		eC = kz
		eD = eD + ky
		goto cW
	}
	W = kz
R:
	if base.B2i32(l == r)|base.B2i32(g <= W) != 0 {
		goto v
	}
	eE = (g - W) & 3
	if eE != 0 {
		goto cX
	}
	eH = W
cY:
	if 4294967292 < uint32(W-g) {
		goto v
	}
	kE = eH << 2
	eI = l
	eJ = r
	kF = g - eH
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = eI + kE
	bs = eJ + kE
	EA = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = EA
	eK = 4
	EB = *(*int32)(unsafe.Add(a, uint32(bs+eK)))
	*(*int32)(unsafe.Add(a, uint32(br+eK))) = EB
	kG = 8
	EC = *(*int32)(unsafe.Add(a, uint32(bs+kG)))
	*(*int32)(unsafe.Add(a, uint32(br+kG))) = EC
	kH = 12
	ED = *(*int32)(unsafe.Add(a, uint32(bs+kH)))
	*(*int32)(unsafe.Add(a, uint32(br+kH))) = ED
	kI = 16
	kJ = kF - eK
	if kJ != 0 {
		eI = eI + kI
		eJ = eJ + kI
		kF = kJ
		goto cZ
	}
v:
	kK = 0 - n
	if kK < n {
		goto c0
	}
	eL = kK
c1:
	eM = eL<<2 + l - 4
	kL = eL + 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = kL - 1
	EE = *(*int32)(unsafe.Add(a, uint32(eM)))
	if EE == 0 {
		eM = eM - 4
		kL = kM
		goto c2
	}
	v = l0
	t = kM
	x = l
	y = h
	goto b
cT:
	W = q
	goto R
cU:
	ku = q
	goto cV
cX:
	kA = W << 2
	eF = r + kA
	kB = eE
	eG = l + kA
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = Ez
	kC = 4
	kD = kB - 1
	if kD != 0 {
		eF = eF + kC
		kB = kD
		eG = eG + kC
		goto c3
	}
	eH = eE + W
	goto cY
c0:
	eL = n
	goto c1
ao:
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	v = l0
	t = q
	x = l
	y = h
	goto b
ap:
	eQ = eN
	kZ = aF
	bu = l
	k0 = bt
	goto ar
as:
	k1 = eQ
	bv = T
	k2 = k0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = bv + bu
	*(*int32)(unsafe.Add(a, uint32(X))) = k1
	k3 = 4
	Y = kZ + bv
	EF = *(*int32)(unsafe.Add(a, uint32(Y+k3)))
	*(*int32)(unsafe.Add(a, uint32(X+k3))) = EF
	eR = 8
	EG = *(*int32)(unsafe.Add(a, uint32(Y+eR)))
	*(*int32)(unsafe.Add(a, uint32(X+eR))) = EG
	k4 = 12
	EH = *(*int32)(unsafe.Add(a, uint32(Y+k4)))
	*(*int32)(unsafe.Add(a, uint32(X+k4))) = EH
	k5 = 16
	EI = *(*int32)(unsafe.Add(a, uint32(Y+k5)))
	*(*int32)(unsafe.Add(a, uint32(X+k5))) = EI
	k6 = 20
	EJ = *(*int32)(unsafe.Add(a, uint32(Y+k6)))
	*(*int32)(unsafe.Add(a, uint32(X+k6))) = EJ
	k7 = 24
	EK = *(*int32)(unsafe.Add(a, uint32(Y+k7)))
	*(*int32)(unsafe.Add(a, uint32(X+k7))) = EK
	k8 = 28
	EL = *(*int32)(unsafe.Add(a, uint32(Y+k8)))
	*(*int32)(unsafe.Add(a, uint32(X+k8))) = EL
	k9 = 32
	la = bv + k9
	lb = *(*int32)(unsafe.Add(a, uint32(Y+k9)))
	lc = k2 - eR
	if lc != 0 {
		k1 = lb
		bv = la
		k2 = lc
		goto c4
	}
	ld = lb
	le = la + bu
	goto at
aG:
	m.StepsLeft = b - 1
	e6 = Fn21774(m, g)
	a = m.M
	b = m.StepsLeft
	bE = 1
	e7 = e6 >> (uint(bE) % 32)
	if e7 < (g+bE)>>(uint(bE)%32) {
		goto c5
	}
	lT = e7
c6:
	if e7 < g {
		goto c7
	}
	lU = 0
c8:
	c = g
	e8 = e6<<(uint(bE)%32) + lU + 4
	lV = g
	f = r
	lW = lk
	o = T
	e9 = aq
	aJ = T
	goto aW
aF:
	lf = r
	lg = T
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = lg + 1
	bx = lf + 4
	eT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eT == 0 {
		lf = bx
		lg = bw
		goto c9
	}
	lh = 0 - n
	if lh < n {
		goto da
	}
	li = lh
db:
	lj = li - bw
	if eT&1 == 0 {
		ll = eT
		aG = bx
		lm = bw
		au = lj
		goto aH
	}
	bA = lj
	lO = bx
	bB = bw
	lP = aq
	lQ = T
	goto aP
da:
	li = n
	goto db
aI:
	eV = aq - (eU+15)&-16
	m.G0 = eV
	z = ll
	av = eV
	ln = eV
	goto aJ
g:
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH&(0-aH))+uint32(_consts[30]))))
	H = by + EQ
	goto aL
dc:
	if z&16711680 != 0 {
		goto dd
	}
	if z != 0 {
		goto de
	}
	aH = 0
	by = 30
	goto g
aK:
	if z&65280 == 0 {
		goto dc
	}
	aH = int32(uint32(z) >> 8)
	by = 6
	goto g
dd:
	aH = int32(uint32(z) >> 16)
	by = 14
	goto g
de:
	aH = int32(uint32(z) >> 24)
	by = 22
	goto g
aM:
	eX = av
	lp = aG
	lq = lo
	lr = eW
	ls = bz
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = 4
	eY = lp + lt
	lu = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = int32(int64(lr) + int64(lu<<(uint(aI)%32)))
	lv = 1
	lw = ls - lv
	lx = eX + lt
	ly = int32(uint32(lu) >> (uint(H) % 32))
	lz = lq - lv
	if lz != 0 {
		eX = lx
		lp = eY
		lq = lz
		lr = ly
		ls = lw
		goto df
	}
	eZ = lx
	lA = eY
	e0 = ly
	lB = lw
	goto aN
aQ:
	bC = bB
	goto aR
aS:
	lR = e4
	goto aT
aU:
	lS = lR
	goto aV
c5:
	lT = e6
	goto c6
c7:
	lU = lT
	goto c8
aX:
	lY = e8
	goto aY
aZ:
	fb = e9 - (fa+15)&-16
	m.G0 = fb
	d = fb
	bF = fb
	goto a0
F:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(k+U<<2-4)))
	if uint32(cR) < 256 {
		goto dg
	}
	to = 9
dh:
	if uint32(cR) < 16777216 {
		goto di
	}
	tp = 25
dj:
	if uint32(cR) < 65536 {
		goto dk
	}
	g3 = tp
dl:
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cR)>>(uint(g3)%32)))+uint32(_consts[30]))))
	a1 = F9 + U<<5 + g3 - 33
	g4 = 25318880
	tq = T
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = tq + 1
	Ga = *(*int32)(unsafe.Add(a, uint32(g4)))
	if uint32(Ga) < uint32(a1) {
		g4 = g4 + 4
		tq = j
		goto dm
	}
	ar = j - 1
	if c <= 99 {
		goto dn
	}
	g6 = c << 2
	if uint32(g6) <= 32512 {
		goto do
	}
	m.StepsLeft = b - 1
	Gb = Fn21602(m, w+4, g6)
	a = m.M
	b = m.StepsLeft
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	tu = w
	g8 = Gb
dp:
	m.StepsLeft = b - 1
	Fn21761(m, g8, f, c, e)
	a = m.M
	b = m.StepsLeft
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	tv = tu
	p = g8
dq:
	g9 = c << (uint(ar) % 32) << 2
	if uint32(g9) <= 32512 {
		goto dr
	}
	m.StepsLeft = b - 1
	Ge = Fn21602(m, w+4, g9)
	a = m.M
	b = m.StepsLeft
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	K = Ge
ds:
	m.StepsLeft = b - 1
	Fn21811(m, K, ay, q, f, c)
	a = m.M
	b = m.StepsLeft
	Gg = m.ExcPending
	if Gg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21678(m, e, K, c)
	a = m.M
	b = m.StepsLeft
	Gh = m.ExcPending
	if Gh != 0 {
		goto a
	}
	if c <= 99 {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
S:
	if j != 1 {
		goto du
	}
dv:
	if uint32(a1) <= uint32(j) {
		goto dw
	}
	cZ = a1 - j
	uF = k + int32(uint32(cZ)>>3)&536870908
	Gz = *(*int32)(unsafe.Add(a, uint32(uF)))
	uG = int32(uint32(Gz) >> (uint(cZ) % 32))
	uH = 32 - cZ&31
	if uint32(uH) <= uint32(ar) {
		goto dx
	}
	uI = uG
dy:
	uJ = cZ
	uK = j
	uL = uI
dz:
	uM = -1
	A = uL & int32(int64(uM<<(uint(uK)%32))^int64(uM))
	if A&255 == 0 {
		goto dA
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(A&(0-A))+uint32(_consts[30]))))
	hn = GB - 2
dB:
	ab = uJ + hn
	if c != 0 {
		goto dC
	}
dD:
	if ab == 0 {
		goto c
	}
	N = ab
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = 1
	c5 = N - vf
	GK = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(c5)>>3)&536870908)))
	if int32(uint32(GK)>>(uint(c5)%32))&vf == 0 {
		goto dE
	}
	if uint32(N) < uint32(j) {
		goto dF
	}
	hI = j
dG:
	if uint32(N) <= uint32(j) {
		goto dH
	}
	hJ = N + (0 - j)
	v1 = k + int32(uint32(hJ)>>3)&536870908
	G1 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = int32(uint32(G1) >> (uint(hJ) % 32))
	v3 = 32 - hJ&31
	if uint32(v3) <= uint32(ar) {
		goto dI
	}
	v4 = v2
dJ:
	v5 = v4
	v6 = j
dK:
	B = int32(int64(int32(-1)<<(uint(v6)%32))^int64(int32(-1))) & v5
	if B&255 == 0 {
		goto dL
	}
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(B&(0-B))+uint32(_consts[30]))))
	dd = G3 - 2
dM:
	v7 = hI
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = m.G0
	P = G5 - 400
	m.G0 = P
	if c == 1 {
		goto dO
	}
	we = c - 1
	wf = d + 4
	G6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	G7 = Fn21667(m, P, wf, we, G6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P+we<<2))) = G7
	if 3 <= c {
		goto dP
	}
	if c <= 0 {
		goto dQ
	}
dR:
	hR = d
	df = e
	wk = c
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wl = *(*int32)(unsafe.Add(a, uint32(hR)))
	wm = 65535
	hS = wl & wm
	wn = hS * hS
	dg = 16
	hT = int32(uint32(wl) >> (uint(dg) % 32))
	wo = hS * hT
	hU = int32(uint32(wn)>>(uint(dg)%32)) + wo<<1
	*(*int32)(unsafe.Add(a, uint32(df))) = hU<<(uint(dg)%32) | wn&wm
	wp = hT * hT
	if uint32(hU) < uint32(wo) {
		goto dT
	}
	wq = wp
dU:
	*(*int32)(unsafe.Add(a, uint32(df+4))) = int32(uint32(hU)>>(uint(dg)%32)) + wq
	wr = wk - 1
	if wr != 0 {
		hR = hR + 4
		df = df + 8
		wk = wr
		goto dS
	}
dQ:
	ws = 4
	wt = e + c<<3 - ws
	wu = 1
	wv = c<<(uint(wu)%32) - 2
	m.StepsLeft = b - 1
	Ha = Fn21670(m, P, P, wv, wu)
	a = m.M
	b = m.StepsLeft
	ww = e + ws
	m.StepsLeft = b - 1
	Hb = Fn21663(m, ww, ww, P, wv)
	a = m.M
	b = m.StepsLeft
	Hc = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = Ha + Hb + Hc
dV:
	m.G0 = P + 400
	Hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto dW
	}
	hV = e
dX:
	m.StepsLeft = b - 1
	Hg = Fn21663(m, d, hV, hV-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Hg != 0 {
		goto dY
	}
dZ:
	wT = v7 - 1
	if dd != wT {
		v7 = wT
		goto dN
	}
	hZ = 2
	wU = K + int32(uint32(int32(uint32(B)>>(uint(dd)%32)))>>1)*c<<(uint(hZ)%32)
	wV = c << (uint(hZ) % 32)
	Hj = *(*int32)(unsafe.Add(a, uint32(wU)))
	m.StepsLeft = b - 1
	Hk = Fn21667(m, e, d, c, Hj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+wV))) = Hk
	if hZ <= c {
		goto d0
	}
d1:
	w0 = N - (hI - dd)
	Hn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto d2
	}
	h1 = e
d3:
	m.StepsLeft = b - 1
	Hq = Fn21663(m, d, h1, h1-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Hq != 0 {
		goto d4
	}
d5:
	if w0 != 0 {
		N = w0
		goto T
	}
c:
	if c == 0 {
		goto h
	}
	zS = *(*int32)(unsafe.Add(a, uint32(d)))
	zT = c - 1
	if zT == 0 {
		Al = zS
		goto U
	}
	iG = zS
	dJ = zT
d6:
	zU = dJ & 7
	if zU == 0 {
		goto d7
	}
	iH = e
	zV = d
	zW = iG
	zX = zU
	zY = dJ
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = zW
	zZ = 1
	z0 = zY - zZ
	z1 = 4
	z2 = iH + z1
	iI = zV + z1
	z3 = *(*int32)(unsafe.Add(a, uint32(iI)))
	z4 = zX - zZ
	if z4 != 0 {
		iH = z2
		zV = iI
		zW = z3
		zX = z4
		zY = z0
		goto d8
	}
	dK = z2
	z5 = iI
	iJ = z3
	z6 = z0
d9:
	if 7 <= uint32(c-2) {
		goto ea
	}
	Aj = iJ
	Ak = dK
eb:
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Aj
	iL = c << 2
	if iL != 0 {
		goto ec
	}
ed:
	if c <= 99 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	Io = m.ExcPending
	if Io != 0 {
		goto a
	}
V:
	AI = c + 1
	dP = c<<2 - 4
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AJ = AI - 1
	if AJ <= 0 {
		goto ef
	}
	AK = *(*int32)(unsafe.Add(a, uint32(d+dP)))
	AL = *(*int32)(unsafe.Add(a, uint32(dP+f)))
	if AK == AL {
		AI = AJ
		dP = dP - 4
		goto ee
	}
	if uint32(AK) <= uint32(AL) {
		goto W
	}
ef:
	AM = 0
	if c != 1 {
		goto eg
	}
	A0 = d
	A1 = d
	A2 = f
	A3 = AM
eh:
	Iv = *(*int32)(unsafe.Add(a, uint32(A1)))
	Iw = *(*int32)(unsafe.Add(a, uint32(A2)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = Iv - Iw - A3
W:
	A4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if A4 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn21603(m, A4)
	a = m.M
	b = m.StepsLeft
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	goto M
bk:
	ml = c << 2
	if ml != 0 {
		goto ei
	}
ej:
	*(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bK)>>3)&268435452))) = int32(1) << (uint(bK) % 32)
	goto p
a1:
	l4 = 1
	goto a2
a3:
	l5 = 17
	goto a4
a5:
	bH = l4
	goto a6
a7:
	l8 = fc
	goto a8
a9:
	l9 = 17
	goto ba
bb:
	fd = l8
	goto bc
bd:
	mb = fc
	goto be
bf:
	mc = 17
	goto bg
bh:
	fe = mb
	goto bi
bj:
	ff = bI - aL
	me = k + int32(uint32(ff)>>3)&536870908
	E0 = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = int32(uint32(E0) >> (uint(ff) % 32))
	mg = 32 - ff&31
	if uint32(mg) < uint32(aL) {
		goto ek
	}
	mh = mf
el:
	mi = -1
	fg = mh & int32(int64(mi<<(uint(aL)%32))^int64(mi))
	if uint32(aA) <= uint32(fg) {
		mk = fg
		goto bl
	}
	bL = fg
	fh = aL
	goto bm
ek:
	E1 = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mh = int32(int64(E1<<(uint(mg)%32)) | int64(mf))
	goto el
ei:
	base.MemoryFill(m, d, int32(0), ml)
	goto ej
bn:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	mm = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = mm << (uint(bL) % 32)
	fi = 2
	mn = int32(uint32(i) >> (uint(mm) % 32))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(mn&127)+uint32(_consts[31]))))
	mp = (fi - i*mo) * mo
	mq = mp * (fi - mp*i)
	bM = int32(uint32(i) >> 16)
	bN = i & 65535
	if i < 0 {
		goto em
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e+8-4)))
	if uint32(i) <= uint32(fr) {
		goto en
	}
	mW = 4
	E3 = *(*int32)(unsafe.Add(a, uint32(e+mW-mW)))
	bT = 1
	mX = fr
	bU = E3
eo:
	if uint32(i) < 256 {
		goto ep
	}
	mY = 9
eq:
	if uint32(i) < 16777216 {
		goto er
	}
	mZ = 25
es:
	if uint32(i) < 65536 {
		goto et
	}
	fs = mZ
eu:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(fs)%32)))+uint32(_consts[30]))))
	m0 = fs + E4
	m1 = m0 - 1
	aO = 33 - m0
	s = i << (uint(aO) % 32)
	m2 = int32(int64(s) ^ int64(int32(-1)))
	m3 = 16
	bV = int32(uint32(s) >> (uint(m3) % 32))
	aP = base.I32_div_u_s(m2, bV)
	m4 = 65535
	ft = (m2-bV*aP)<<(uint(m3)%32) | m4
	m5 = s & m4
	fu = m5 * aP
	if uint32(fu) <= uint32(ft) {
		bW = aP
		bX = ft
		goto w
	}
	m6 = aP - 1
	aQ = int32(int64(ft) + int64(s))
	if uint32(aQ) < uint32(s) {
		goto ev
	}
	if uint32(fu) <= uint32(aQ) {
		goto ew
	}
	bW = aP - 2
	bX = int32(int64(aQ) + int64(s))
w:
	m7 = int32(int64(mX<<(uint(aO)%32)) | int64(int32(uint32(bU)>>(uint(m1)%32))))
	m8 = bX - fu
	bY = base.I32_div_u_s(m8, bV)
	m9 = (m8-bY*bV)<<16 | 65535
	na = bY * m5
	if uint32(m9) < uint32(na) {
		goto ex
	}
	bZ = bY
ey:
	nf = bZ | bW<<16
	if bT <= 1 {
		goto ez
	}
	fv = int32(uint32(nf) >> 16)
	fw = bZ & 65535
	fx = bT<<2 + e - 8
	b0 = m7
	ng = bU
	nh = bT - 1
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = 16
	nj = int32(uint32(b0) >> (uint(ni) % 32))
	nk = nj * fv
	nl = nj * fw
	nm = b0 & 65535
	nn = nm * fw
	fy = nl + nm*fv + int32(uint32(nn)>>(uint(ni)%32))
	if uint32(fy) < uint32(nl) {
		goto eB
	}
	no = nk
eC:
	np = 16
	nq = nn&65535 | fy<<(uint(np)%32)
	fz = *(*int32)(unsafe.Add(a, uint32(fx)))
	nr = int32(int64(ng<<(uint(aO)%32)) | int64(int32(uint32(fz)>>(uint(m1)%32))))
	ns = nq + nr
	nt = (b0+(no+int32(uint32(fy)>>(uint(np)%32)))^-1-base.B2i32(uint32(ns) < uint32(nq)))*s + nr
	if uint32(ns) < uint32(nt) {
		goto eD
	}
	nu = 0
eE:
	fA = nu + nt
	if uint32(s) <= uint32(fA) {
		goto eF
	}
	fB = fA
eG:
	nv = nh - 1
	if 0 < nv {
		fx = fx - 4
		b0 = fB
		ng = fz
		nh = nv
		goto eA
	}
	b1 = fB
	fC = fv
	fD = fw
	nw = fz
eH:
	nx = 16
	ny = int32(uint32(b1) >> (uint(nx) % 32))
	nz = ny * fC
	nA = ny * fD
	nB = b1 & 65535
	nC = nB * fD
	fE = nA + nB*fC + int32(uint32(nC)>>(uint(nx)%32))
	if uint32(fE) < uint32(nA) {
		goto eI
	}
	nD = nz
eJ:
	nE = 16
	nF = nC&65535 | fE<<(uint(nE)%32)
	nG = nw << (uint(aO) % 32)
	nH = int32(int64(nF) + int64(nG))
	nI = int32(int64((b1+(nD+int32(uint32(fE)>>(uint(nE)%32)))^-1-base.B2i32(uint32(nH) < uint32(nF)))*s) + int64(nG))
	if uint32(nH) < uint32(nI) {
		goto eK
	}
	nJ = 0
eL:
	fF = nJ + nI
	if uint32(s) <= uint32(fF) {
		goto eM
	}
	nK = fF
eN:
	nL = int32(uint32(nK) >> (uint(aO) % 32))
eO:
	b2 = bH + lZ + l6 - fh - 34
	fG = nL
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = 16
	fH = int32(uint32(fG) >> (uint(nM) % 32))
	nN = fH * fH
	fI = fG & 65535
	nO = fI * fI
	nP = fI * fH
	fJ = int32(uint32(nO)>>(uint(nM)%32)) + nP<<1
	if uint32(fJ) < uint32(nP) {
		goto eQ
	}
	nQ = nN
eR:
	b3 = 16
	nR = nQ + int32(uint32(fJ)>>(uint(b3)%32))
	nS = (nO&65533 | fJ<<(uint(b3)%32)) * mq
	nT = int32(uint32(nS) >> (uint(b3) % 32))
	nU = nT * bM
	nV = nS & 65535
	nW = nV * bM
	nX = nW + bN*nT + int32(uint32(nV*bN)>>(uint(b3)%32))
	if uint32(nX) < uint32(nW) {
		goto eS
	}
	nY = nU
eT:
	nZ = nY + int32(uint32(nX)>>16)
	if uint32(nR) < uint32(nZ) {
		goto eU
	}
	n0 = 0
eV:
	fK = n0 + (nR - nZ)
	if uint32(mn) < uint32(fK) {
		goto eW
	}
	n1 = 0
eX:
	E5 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(b2)>>3)&536870908)))
	if int32(uint32(E5)>>(uint(b2)%32))&1 != 0 {
		goto eY
	}
	fL = fK
eZ:
	n2 = b2 - 1
	if n2 != -1 {
		b2 = n2
		fG = fL
		goto eP
	}
	n3 = fL * mq
	n4 = 16
	n5 = int32(uint32(n3) >> (uint(n4) % 32))
	n6 = n5 * bM
	n7 = n3 & 65535
	n8 = n7 * bM
	n9 = n8 + n5*bN + int32(uint32(n7*bN)>>(uint(n4)%32))
	if uint32(n9) < uint32(n8) {
		goto e0
	}
	oa = n6
e1:
	ob = oa + int32(uint32(n9)>>16)
	if ob != 0 {
		goto e2
	}
	oc = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(d))) = oc
	goto p
em:
	mr = *(*int32)(unsafe.Add(a, uint32(e+8-4)))
	if uint32(i) <= uint32(mr) {
		goto e4
	}
	ms = 0
e5:
	mt = i ^ -1
	mu = 16
	bO = int32(uint32(i) >> (uint(mu) % 32))
	aM = base.I32_div_u_s(mt, bO)
	mv = 65535
	fj = (mt-aM*bO)<<(uint(mu)%32) | mv
	mw = i & mv
	fk = aM * mw
	if uint32(fk) <= uint32(fj) {
		bP = aM
		bQ = fj
		goto x
	}
	mx = aM - 1
	aN = i + fj
	if uint32(aN) < uint32(i) {
		goto e6
	}
	if uint32(fk) <= uint32(aN) {
		goto e7
	}
	bP = aM - 2
	bQ = i + aN
x:
	my = bQ - fk
	bR = base.I32_div_u_s(my, bO)
	mz = (my-bR*bO)<<16 | 65535
	mA = bR * mw
	if uint32(mz) < uint32(mA) {
		goto e8
	}
	fl = bR
e9:
	mF = fl & 65535
	mG = 8
	mH = 16
	mI = int32(uint32(fl|bP<<(uint(mH)%32)) >> (uint(mH) % 32))
	fm = mG + e - mG
	bS = mr - ms
	mJ = 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	mK = 16
	mL = int32(uint32(bS) >> (uint(mK) % 32))
	mM = mL * mI
	mN = mL * mF
	mO = bS & 65535
	mP = mO * mF
	fo = mN + mO*mI + int32(uint32(mP)>>(uint(mK)%32))
	if uint32(fo) < uint32(mN) {
		goto fb
	}
	mQ = mM
fc:
	mR = 16
	mS = fn + (mP&65535 | fo<<(uint(mR)%32))
	mT = fn - (bS+(mQ+int32(uint32(fo)>>(uint(mR)%32)))+base.B2i32(uint32(mS) < uint32(fn))+1)*i
	if uint32(mS) < uint32(mT) {
		goto fd
	}
	mU = 0
fe:
	fp = mU + mT
	if uint32(i) <= uint32(fp) {
		goto ff
	}
	fq = fp
fg:
	mV = mJ - 1
	if 0 < mV {
		fm = fm - 4
		bS = fq
		mJ = mV
		goto fa
	}
	nL = fq
	goto eO
e4:
	ms = i
	goto e5
e6:
	bP = mx
	bQ = aN
	goto x
e7:
	bP = mx
	bQ = aN
	goto x
e8:
	mB = -1
	mC = i + mz
	if uint32(mC) < uint32(mA) {
		goto fh
	}
	mD = mB
fi:
	if uint32(mC) < uint32(i) {
		goto fj
	}
	mE = mD
fk:
	fl = bR + mE
	goto e9
fh:
	mD = -2
	goto fi
fj:
	mE = mB
	goto fk
fb:
	mQ = mM + 65536
	goto fc
fd:
	mU = i
	goto fe
ff:
	fq = fp - i
	goto fg
en:
	bT = fi
	mX = 0
	bU = fr
	goto eo
ep:
	mY = 1
	goto eq
er:
	mZ = 17
	goto es
et:
	fs = mY
	goto eu
ev:
	bW = m6
	bX = aQ
	goto w
ew:
	bW = m6
	bX = aQ
	goto w
ex:
	nb = -1
	nc = int32(int64(m9) + int64(s))
	if uint32(nc) < uint32(na) {
		goto fl
	}
	nd = nb
fm:
	if uint32(nc) < uint32(s) {
		goto fn
	}
	ne = nd
fo:
	bZ = bY + ne
	goto ey
fl:
	nd = -2
	goto fm
fn:
	ne = nb
	goto fo
ez:
	b1 = m7
	fC = int32(uint32(nf) >> 16)
	fD = bZ & 65535
	nw = bU
	goto eH
eB:
	no = nk + 65536
	goto eC
eD:
	nu = s
	goto eE
eF:
	fB = fA - s
	goto eG
eI:
	nD = nz + 65536
	goto eJ
eK:
	nJ = s
	goto eL
eM:
	nK = fF - s
	goto eN
eQ:
	nQ = nN + 65536
	goto eR
eS:
	nY = nU + 65536
	goto eT
eU:
	n0 = i
	goto eV
eW:
	n1 = i
	goto eX
eY:
	fL = fK<<1 - n1
	goto eZ
e0:
	oa = n6 + 65536
	goto e1
e2:
	oc = i - ob
	goto e3
bo:
	od = 2
	fM = *(*int32)(unsafe.Add(a, uint32(f)))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fM)>>1)&127)+uint32(_consts[31]))))
	of = (od - fM*oe) * oe
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = (of*fM - od) * of
	aR = I + 8
	goto br
bp:
	og = I - (fN+15)&-16
	m.G0 = og
	fO = og
	goto bq
bs:
	oj = fP
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = m.G0
	J = Fa - 400
	m.G0 = J
	if c == 1 {
		goto fq
	}
	oq = c - 1
	or = d + 4
	Fb = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fc = Fn21667(m, J, or, oq, Fb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J+oq<<2))) = Fc
	if 3 <= c {
		goto fr
	}
	if c <= 0 {
		goto fs
	}
ft:
	fZ = d
	b6 = e
	ow = c
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fZ)))
	oy = 65535
	f0 = ox & oy
	oz = f0 * f0
	b7 = 16
	f1 = int32(uint32(ox) >> (uint(b7) % 32))
	oA = f0 * f1
	f2 = int32(uint32(oz)>>(uint(b7)%32)) + oA<<1
	*(*int32)(unsafe.Add(a, uint32(b6))) = f2<<(uint(b7)%32) | oz&oy
	oB = f1 * f1
	if uint32(f2) < uint32(oA) {
		goto fv
	}
	oC = oB
fw:
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = int32(uint32(f2)>>(uint(b7)%32)) + oC
	oD = ow - 1
	if oD != 0 {
		fZ = fZ + 4
		b6 = b6 + 8
		ow = oD
		goto fu
	}
fs:
	oE = 4
	oF = e + c<<3 - oE
	oG = 1
	oH = c<<(uint(oG)%32) - 2
	m.StepsLeft = b - 1
	Ff = Fn21670(m, J, J, oH, oG)
	a = m.M
	b = m.StepsLeft
	oI = e + oE
	m.StepsLeft = b - 1
	Fg = Fn21663(m, oI, oI, J, oH)
	a = m.M
	b = m.StepsLeft
	Fh = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = Ff + Fg + Fh
fx:
	m.G0 = J + 400
	Fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 0 < c {
		goto fy
	}
	f3 = e
fz:
	m.StepsLeft = b - 1
	Fl = Fn21663(m, d, f3, f3-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Fl != 0 {
		goto fA
	}
fB:
	cb = c<<2 - 4
	o5 = c + 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = o5 - 1
	if o6 <= 0 {
		goto fD
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(cb+d)))
	o8 = *(*int32)(unsafe.Add(a, uint32(cb+f)))
	if o7 == o8 {
		cb = cb - 4
		o5 = o6
		goto fC
	}
	if uint32(o7) <= uint32(o8) {
		goto X
	}
fD:
	o9 = 0
	if c != 1 {
		goto fE
	}
	pn = d
	po = d
	pp = f
	pq = o9
fF:
	Fo = *(*int32)(unsafe.Add(a, uint32(po)))
	Fp = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = Fo - Fp - pq
X:
	pr = 1
	cf = oj - pr
	Fq = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cf)>>3)&536870908)))
	if int32(uint32(Fq)>>(uint(cf)%32))&pr == 0 {
		goto y
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(fR)))
	aT = 1
	ga = 31
	aU = d + c<<2
	ps = aU - 4
	Fs = *(*int32)(unsafe.Add(a, uint32(ps)))
	gb = Fs << (uint(aT) % 32)
	gc = c - aT
	if gc == 0 {
		gf = gb
		gg = aU
		goto Y
	}
	if gc&1 != 0 {
		goto fG
	}
	pw = ps
	gd = gb
	ge = aU
	px = gc
fH:
	if c == 2 {
		gf = gd
		gg = ge
		goto Y
	}
	py = 8
	cg = pw - py
	pz = gd
	ch = ge - py
	pA = px
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = 4
	pC = *(*int32)(unsafe.Add(a, uint32(cg+pB)))
	*(*int32)(unsafe.Add(a, uint32(ch+pB))) = pz | int32(uint32(pC)>>(uint(ga)%32))
	pD = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = pC<<(uint(aT)%32) | int32(uint32(pD)>>(uint(ga)%32))
	pE = 8
	pF = ch - pE
	pG = pD << (uint(aT) % 32)
	pH = pA - 2
	if pH != 0 {
		cg = cg - pE
		pz = pG
		ch = pF
		pA = pH
		goto fI
	}
	gf = pG
	gg = pF + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(gg-4))) = gf
	if int32(uint32(Fr)>>(uint(fQ)%32)) == 0 {
		goto y
	}
	pI = 0
	if c != 1 {
		goto fJ
	}
	pW = d
	pX = d
	pY = f
	pZ = pI
fK:
	Ft = *(*int32)(unsafe.Add(a, uint32(pX)))
	Fu = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = Ft - Fu - pZ
y:
	if cf != 0 {
		oj = cf
		goto fp
	}
	goto J
fq:
	ok = *(*int32)(unsafe.Add(a, uint32(d)))
	ol = 65535
	fS = ok & ol
	om = fS * fS
	b5 = 16
	fT = int32(uint32(ok) >> (uint(b5) % 32))
	on = fS * fT
	fU = int32(uint32(om)>>(uint(b5)%32)) + on<<1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU<<(uint(b5)%32) | om&ol
	oo = fT * fT
	if uint32(fU) < uint32(on) {
		goto fL
	}
	op = oo
fM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(fU)>>(uint(b5)%32)) + op
	goto fx
fL:
	op = oo + 65536
	goto fM
fr:
	os = 2
	fV = or
	fW = c - os
	fX = J + c<<(uint(os)%32)
	fY = J | 8
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = 4
	ou = fV + ot
	Fd = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.StepsLeft = b - 1
	Fe = Fn21668(m, fY, ou, fW, Fd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fX))) = Fe
	ov = fW - 1
	if ov != 0 {
		fV = ou
		fW = ov
		fX = fX + ot
		fY = fY + 8
		goto fN
	}
	goto ft
fv:
	oC = oB + 65536
	goto fw
fy:
	aS = e
	oJ = c + 1
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fk = Fn21668(m, aS, f, c, Fj*Fi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS))) = Fk
	oK = aS + 4
	oL = 1
	oM = oJ - oL
	if uint32(oL) < uint32(oM) {
		aS = oK
		oJ = oM
		goto fO
	}
	f3 = oK
	goto fz
fA:
	oN = 0
	if c != 1 {
		goto fP
	}
	o1 = d
	o2 = d
	o3 = f
	o4 = oN
fQ:
	Fm = *(*int32)(unsafe.Add(a, uint32(o2)))
	Fn = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = Fm - Fn - o4
fR:
	goto fB
fP:
	b8 = d
	b9 = d
	ca = f
	oO = c & -2
	f4 = oN
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b9)))
	oQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	oR = oP - oQ
	*(*int32)(unsafe.Add(a, uint32(b8))) = oR - f4
	f5 = 4
	oS = *(*int32)(unsafe.Add(a, uint32(b9+f5)))
	oT = *(*int32)(unsafe.Add(a, uint32(ca+f5)))
	oU = oS - oT
	oV = base.B2i32(uint32(oP) < uint32(oQ)) | base.B2i32(uint32(oR) < uint32(f4))
	*(*int32)(unsafe.Add(a, uint32(b8+f5))) = oU - oV
	oW = base.B2i32(uint32(oS) < uint32(oT)) | base.B2i32(uint32(oU) < uint32(oV))
	f6 = 8
	oX = b8 + f6
	oY = ca + f6
	oZ = b9 + f6
	o0 = oO - 2
	if o0 != 0 {
		b8 = oX
		b9 = oZ
		ca = oY
		oO = o0
		f4 = oW
		goto fS
	}
	if c&1 == 0 {
		goto fR
	}
	o1 = oX
	o2 = oZ
	o3 = oY
	o4 = oW
	goto fQ
fE:
	cc = d
	cd = d
	ce = f
	pa = c & -2
	f7 = o9
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = *(*int32)(unsafe.Add(a, uint32(cd)))
	pc = *(*int32)(unsafe.Add(a, uint32(ce)))
	pd = pb - pc
	*(*int32)(unsafe.Add(a, uint32(cc))) = pd - f7
	f8 = 4
	pe = *(*int32)(unsafe.Add(a, uint32(cd+f8)))
	pf = *(*int32)(unsafe.Add(a, uint32(ce+f8)))
	pg = pe - pf
	ph = base.B2i32(uint32(pb) < uint32(pc)) | base.B2i32(uint32(pd) < uint32(f7))
	*(*int32)(unsafe.Add(a, uint32(cc+f8))) = pg - ph
	pi = base.B2i32(uint32(pe) < uint32(pf)) | base.B2i32(uint32(pg) < uint32(ph))
	f9 = 8
	pj = cc + f9
	pk = ce + f9
	pl = cd + f9
	pm = pa - 2
	if pm != 0 {
		cc = pj
		cd = pl
		ce = pk
		pa = pm
		f7 = pi
		goto fT
	}
	if c&1 == 0 {
		goto X
	}
	pn = pj
	po = pl
	pp = pk
	pq = pi
	goto fF
fG:
	pt = aU - 4
	pu = aU - 8
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = gb | int32(uint32(pv)>>(uint(ga)%32))
	pw = pu
	gd = pv << (uint(aT) % 32)
	ge = pt
	px = c - 2
	goto fH
fJ:
	ci = d
	cj = d
	ck = f
	pJ = c & -2
	gh = pI
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cj)))
	pL = *(*int32)(unsafe.Add(a, uint32(ck)))
	pM = pK - pL
	*(*int32)(unsafe.Add(a, uint32(ci))) = pM - gh
	gi = 4
	pN = *(*int32)(unsafe.Add(a, uint32(cj+gi)))
	pO = *(*int32)(unsafe.Add(a, uint32(ck+gi)))
	pP = pN - pO
	pQ = base.B2i32(uint32(pK) < uint32(pL)) | base.B2i32(uint32(pM) < uint32(gh))
	*(*int32)(unsafe.Add(a, uint32(ci+gi))) = pP - pQ
	pR = base.B2i32(uint32(pN) < uint32(pO)) | base.B2i32(uint32(pP) < uint32(pQ))
	gj = 8
	pS = ci + gj
	pT = ck + gj
	pU = cj + gj
	pV = pJ - 2
	if pV != 0 {
		ci = pS
		cj = pU
		ck = pT
		pJ = pV
		gh = pR
		goto fU
	}
	if c&1 == 0 {
		goto y
	}
	pW = pS
	pX = pU
	pY = pT
	pZ = pR
	goto fK
bt:
	p0 = fP
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21678(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 0 < c {
		goto fW
	}
	gk = e
fX:
	m.StepsLeft = b - 1
	Fz = Fn21663(m, d, gk, gk-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Fz != 0 {
		goto fY
	}
fZ:
	co = c<<2 - 4
	qn = c + 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = qn - 1
	if qo <= 0 {
		goto f1
	}
	qp = *(*int32)(unsafe.Add(a, uint32(co+d)))
	qq = *(*int32)(unsafe.Add(a, uint32(co+f)))
	if qp == qq {
		co = co - 4
		qn = qo
		goto f0
	}
	if uint32(qp) <= uint32(qq) {
		goto Z
	}
f1:
	qr = 0
	if c != 1 {
		goto f2
	}
	qF = d
	qG = d
	qH = f
	qI = qr
f3:
	FC = *(*int32)(unsafe.Add(a, uint32(qG)))
	FD = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = FC - FD - qI
Z:
	qJ = 1
	cs = p0 - qJ
	FE = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cs)>>3)&536870908)))
	if int32(uint32(FE)>>(uint(cs)%32))&qJ == 0 {
		goto z
	}
	FF = *(*int32)(unsafe.Add(a, uint32(fR)))
	aW = 1
	gs = 31
	aX = d + c<<2
	qK = aX - 4
	FG = *(*int32)(unsafe.Add(a, uint32(qK)))
	gt = FG << (uint(aW) % 32)
	gu = c - aW
	if gu == 0 {
		gx = gt
		gy = aX
		goto aa
	}
	if gu&1 != 0 {
		goto f4
	}
	qO = qK
	gv = gt
	gw = aX
	qP = gu
f5:
	if c == 2 {
		gx = gv
		gy = gw
		goto aa
	}
	qQ = 8
	ct = qO - qQ
	qR = gv
	cu = gw - qQ
	qS = qP
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = 4
	qU = *(*int32)(unsafe.Add(a, uint32(ct+qT)))
	*(*int32)(unsafe.Add(a, uint32(cu+qT))) = qR | int32(uint32(qU)>>(uint(gs)%32))
	qV = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = qU<<(uint(aW)%32) | int32(uint32(qV)>>(uint(gs)%32))
	qW = 8
	qX = cu - qW
	qY = qV << (uint(aW) % 32)
	qZ = qS - 2
	if qZ != 0 {
		ct = ct - qW
		qR = qY
		cu = qX
		qS = qZ
		goto f6
	}
	gx = qY
	gy = qX + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(gy-4))) = gx
	if int32(uint32(FF)>>(uint(fQ)%32)) == 0 {
		goto z
	}
	q0 = 0
	if c != 1 {
		goto f7
	}
	re = d
	rf = d
	rg = f
	rh = q0
f8:
	FH = *(*int32)(unsafe.Add(a, uint32(rf)))
	FI = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(re))) = FH - FI - rh
z:
	if cs != 0 {
		p0 = cs
		goto fV
	}
	goto J
fW:
	aV = e
	p1 = c + 1
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	Fy = Fn21668(m, aV, f, c, Fx*Fw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV))) = Fy
	p2 = aV + 4
	p3 = 1
	p4 = p1 - p3
	if uint32(p3) < uint32(p4) {
		aV = p2
		p1 = p4
		goto f9
	}
	gk = p2
	goto fX
fY:
	p5 = 0
	if c != 1 {
		goto ga
	}
	qj = d
	qk = d
	ql = f
	qm = p5
gb:
	FA = *(*int32)(unsafe.Add(a, uint32(qk)))
	FB = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = FA - FB - qm
gc:
	goto fZ
ga:
	cl = d
	cm = d
	cn = f
	p6 = c & -2
	gl = p5
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	p8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	p9 = p7 - p8
	*(*int32)(unsafe.Add(a, uint32(cl))) = p9 - gl
	gm = 4
	qa = *(*int32)(unsafe.Add(a, uint32(cm+gm)))
	qb = *(*int32)(unsafe.Add(a, uint32(cn+gm)))
	qc = qa - qb
	qd = base.B2i32(uint32(p7) < uint32(p8)) | base.B2i32(uint32(p9) < uint32(gl))
	*(*int32)(unsafe.Add(a, uint32(cl+gm))) = qc - qd
	qe = base.B2i32(uint32(qa) < uint32(qb)) | base.B2i32(uint32(qc) < uint32(qd))
	gn = 8
	qf = cl + gn
	qg = cn + gn
	qh = cm + gn
	qi = p6 - 2
	if qi != 0 {
		cl = qf
		cm = qh
		cn = qg
		p6 = qi
		gl = qe
		goto gd
	}
	if c&1 == 0 {
		goto gc
	}
	qj = qf
	qk = qh
	ql = qg
	qm = qe
	goto gb
f2:
	cp = d
	cq = d
	cr = f
	qs = c & -2
	gp = qr
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cq)))
	qu = *(*int32)(unsafe.Add(a, uint32(cr)))
	qv = qt - qu
	*(*int32)(unsafe.Add(a, uint32(cp))) = qv - gp
	gq = 4
	qw = *(*int32)(unsafe.Add(a, uint32(cq+gq)))
	qx = *(*int32)(unsafe.Add(a, uint32(cr+gq)))
	qy = qw - qx
	qz = base.B2i32(uint32(qt) < uint32(qu)) | base.B2i32(uint32(qv) < uint32(gp))
	*(*int32)(unsafe.Add(a, uint32(cp+gq))) = qy - qz
	qA = base.B2i32(uint32(qw) < uint32(qx)) | base.B2i32(uint32(qy) < uint32(qz))
	gr = 8
	qB = cp + gr
	qC = cr + gr
	qD = cq + gr
	qE = qs - 2
	if qE != 0 {
		cp = qB
		cq = qD
		cr = qC
		qs = qE
		gp = qA
		goto ge
	}
	if c&1 == 0 {
		goto Z
	}
	qF = qB
	qG = qD
	qH = qC
	qI = qA
	goto f3
f4:
	qL = aX - 4
	qM = aX - 8
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = gt | int32(uint32(qN)>>(uint(gs)%32))
	qO = qM
	gv = qN << (uint(aW) % 32)
	gw = qL
	qP = c - 2
	goto f5
f7:
	cv = d
	cw = d
	cx = f
	q1 = c & -2
	gz = q0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	q3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	q4 = q2 - q3
	*(*int32)(unsafe.Add(a, uint32(cv))) = q4 - gz
	gA = 4
	q5 = *(*int32)(unsafe.Add(a, uint32(cw+gA)))
	q6 = *(*int32)(unsafe.Add(a, uint32(cx+gA)))
	q7 = q5 - q6
	q8 = base.B2i32(uint32(q2) < uint32(q3)) | base.B2i32(uint32(q4) < uint32(gz))
	*(*int32)(unsafe.Add(a, uint32(cv+gA))) = q7 - q8
	q9 = base.B2i32(uint32(q5) < uint32(q6)) | base.B2i32(uint32(q7) < uint32(q8))
	gB = 8
	ra = cv + gB
	rb = cx + gB
	rc = cw + gB
	rd = q1 - 2
	if rd != 0 {
		cv = ra
		cw = rc
		cx = rb
		q1 = rd
		gz = q9
		goto gf
	}
	if c&1 == 0 {
		goto z
	}
	re = ra
	rf = rc
	rg = rb
	rh = q9
	goto f8
bx:
	cz = d
	cA = d
	cB = f
	ro = c & -2
	gC = rn
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = *(*int32)(unsafe.Add(a, uint32(cA)))
	rq = *(*int32)(unsafe.Add(a, uint32(cB)))
	rr = rp - rq
	*(*int32)(unsafe.Add(a, uint32(cz))) = rr - gC
	gD = 4
	rs = *(*int32)(unsafe.Add(a, uint32(cA+gD)))
	rt = *(*int32)(unsafe.Add(a, uint32(cB+gD)))
	ru = rs - rt
	rv = base.B2i32(uint32(rp) < uint32(rq)) | base.B2i32(uint32(rr) < uint32(gC))
	*(*int32)(unsafe.Add(a, uint32(cz+gD))) = ru - rv
	rw = base.B2i32(uint32(rs) < uint32(rt)) | base.B2i32(uint32(ru) < uint32(rv))
	gE = 8
	rx = cz + gE
	ry = cB + gE
	rz = cA + gE
	rA = ro - 2
	if rA != 0 {
		cz = rx
		cA = rz
		cB = ry
		ro = rA
		gC = rw
		goto gg
	}
	if c&1 == 0 {
		goto H
	}
	rB = rx
	rC = rz
	rD = ry
	rE = rw
	goto by
bz:
	rH = aZ - 4
	rI = aZ - 8
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = gG | int32(uint32(rJ)>>(uint(gF)%32))
	rK = rI
	gI = rJ << (uint(aY) % 32)
	gJ = rH
	rL = c - 2
	goto bA
bC:
	cF = d
	cG = d
	cH = f
	rX = c & -2
	gM = rW
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rY = *(*int32)(unsafe.Add(a, uint32(cG)))
	rZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	r0 = rY - rZ
	*(*int32)(unsafe.Add(a, uint32(cF))) = r0 - gM
	gN = 4
	r1 = *(*int32)(unsafe.Add(a, uint32(cG+gN)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cH+gN)))
	r3 = r1 - r2
	r4 = base.B2i32(uint32(rY) < uint32(rZ)) | base.B2i32(uint32(r0) < uint32(gM))
	*(*int32)(unsafe.Add(a, uint32(cF+gN))) = r3 - r4
	r5 = base.B2i32(uint32(r1) < uint32(r2)) | base.B2i32(uint32(r3) < uint32(r4))
	gO = 8
	r6 = cF + gO
	r7 = cH + gO
	r8 = cG + gO
	r9 = rX - 2
	if r9 != 0 {
		cF = r6
		cG = r8
		cH = r7
		rX = r9
		gM = r5
		goto gh
	}
	if c&1 == 0 {
		goto n
	}
	sa = r6
	sb = r8
	sc = r7
	sd = r5
	goto bD
bE:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = gP
		goto bF
	}
	se = az & 7
	if se == 0 {
		goto gi
	}
	sf = se
	sg = gP
	sh = d
	gQ = e
	si = az
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = sg
	sj = 1
	sk = si - sj
	sl = 4
	sm = gQ + sl
	gR = sh + sl
	sn = *(*int32)(unsafe.Add(a, uint32(gR)))
	so = sf - sj
	if so != 0 {
		sf = so
		sg = sn
		sh = gR
		gQ = sm
		si = sk
		goto gj
	}
	gS = sn
	sp = gR
	cI = sm
	sq = sk
gk:
	if 7 <= uint32(c-2) {
		goto gl
	}
	sD = gS
	sE = cI
gm:
	*(*int32)(unsafe.Add(a, uint32(sE))) = sD
	gU = c << 2
	if gU != 0 {
		goto gn
	}
gp:
	if c <= 99 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, aR)
	a = m.M
	b = m.StepsLeft
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	goto o
gi:
	gS = gP
	sp = d
	cI = e
	sq = az
	goto gk
gl:
	cJ = 0
	sr = gS
	ss = sq
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = cJ + cI
	*(*int32)(unsafe.Add(a, uint32(Z))) = sr
	st = 4
	aa = cJ + sp
	FS = *(*int32)(unsafe.Add(a, uint32(aa+st)))
	*(*int32)(unsafe.Add(a, uint32(Z+st))) = FS
	gT = 8
	FT = *(*int32)(unsafe.Add(a, uint32(aa+gT)))
	*(*int32)(unsafe.Add(a, uint32(Z+gT))) = FT
	su = 12
	FU = *(*int32)(unsafe.Add(a, uint32(aa+su)))
	*(*int32)(unsafe.Add(a, uint32(Z+su))) = FU
	sv = 16
	FV = *(*int32)(unsafe.Add(a, uint32(aa+sv)))
	*(*int32)(unsafe.Add(a, uint32(Z+sv))) = FV
	sw = 20
	FW = *(*int32)(unsafe.Add(a, uint32(aa+sw)))
	*(*int32)(unsafe.Add(a, uint32(Z+sw))) = FW
	sx = 24
	FX = *(*int32)(unsafe.Add(a, uint32(aa+sx)))
	*(*int32)(unsafe.Add(a, uint32(Z+sx))) = FX
	sy = 28
	FY = *(*int32)(unsafe.Add(a, uint32(aa+sy)))
	*(*int32)(unsafe.Add(a, uint32(Z+sy))) = FY
	sz = 32
	sA = cJ + sz
	sB = *(*int32)(unsafe.Add(a, uint32(aa+sz)))
	sC = ss - gT
	if sC != 0 {
		cJ = sA
		sr = sB
		ss = sC
		goto gq
	}
	sD = sB
	sE = sA + cI
	goto gm
gn:
	base.MemoryFill(m, gU+e, int32(0), gU)
	goto gp
bG:
	a0 = e
	sF = c + 1
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	F2 = Fn21668(m, a0, f, c, F1*F0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0))) = F2
	sG = a0 + 4
	sH = 1
	sI = sF - sH
	if uint32(sH) < uint32(sI) {
		a0 = sG
		sF = sI
		goto gr
	}
	gW = sG
	goto bH
bI:
	cK = d
	cL = d
	cM = f
	sK = c & -2
	gX = sJ
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sL = *(*int32)(unsafe.Add(a, uint32(cL)))
	sM = *(*int32)(unsafe.Add(a, uint32(cM)))
	sN = sL - sM
	*(*int32)(unsafe.Add(a, uint32(cK))) = sN - gX
	gY = 4
	sO = *(*int32)(unsafe.Add(a, uint32(cL+gY)))
	sP = *(*int32)(unsafe.Add(a, uint32(cM+gY)))
	sQ = sO - sP
	sR = base.B2i32(uint32(sL) < uint32(sM)) | base.B2i32(uint32(sN) < uint32(gX))
	*(*int32)(unsafe.Add(a, uint32(cK+gY))) = sQ - sR
	sS = base.B2i32(uint32(sO) < uint32(sP)) | base.B2i32(uint32(sQ) < uint32(sR))
	gZ = 8
	sT = cK + gZ
	sU = cM + gZ
	sV = cL + gZ
	sW = sK - 2
	if sW != 0 {
		cK = sT
		cL = sV
		cM = sU
		sK = sW
		gX = sS
		goto gs
	}
	if c&1 == 0 {
		goto o
	}
	sX = sT
	sY = sV
	sZ = sU
	s0 = sS
	goto bJ
bM:
	cO = d
	cP = d
	cQ = f
	s6 = c & -2
	g0 = s5
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	s8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	s9 = s7 - s8
	*(*int32)(unsafe.Add(a, uint32(cO))) = s9 - g0
	g1 = 4
	ta = *(*int32)(unsafe.Add(a, uint32(cP+g1)))
	tb = *(*int32)(unsafe.Add(a, uint32(cQ+g1)))
	tc = ta - tb
	td = base.B2i32(uint32(s7) < uint32(s8)) | base.B2i32(uint32(s9) < uint32(g0))
	*(*int32)(unsafe.Add(a, uint32(cO+g1))) = tc - td
	te = base.B2i32(uint32(ta) < uint32(tb)) | base.B2i32(uint32(tc) < uint32(td))
	g2 = 8
	tf = cO + g2
	tg = cQ + g2
	th = cP + g2
	ti = s6 - 2
	if ti != 0 {
		cO = tf
		cP = th
		cQ = tg
		s6 = ti
		g0 = te
		goto gt
	}
	if c&1 == 0 {
		goto L
	}
	tj = tf
	tk = th
	tl = tg
	tm = te
	goto bN
dg:
	to = 1
	goto dh
di:
	tp = 17
	goto dj
dk:
	g3 = to
	goto dl
dn:
	tr = 2
	g5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g5)>>1)&127)+uint32(_consts[31]))))
	tt = (tr - g5*ts) * ts
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = (tt*g5 - tr) * tt
	tv = w
	p = w + 8
	goto dq
do:
	g7 = w - (g6+15)&-16
	m.G0 = g7
	tu = g7
	g8 = g7
	goto dp
dr:
	tw = tv - (g9+15)&-16
	m.G0 = tw
	K = tw
	goto ds
dt:
	Gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto gu
	}
	ha = e
gv:
	m.StepsLeft = b - 1
	Gl = Fn21663(m, d, ha, ha-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Gl == 0 {
		goto S
	}
	tB = 0
	if c != 1 {
		goto gw
	}
	tP = d
	tQ = d
	tR = f
	tS = tB
gx:
	Gm = *(*int32)(unsafe.Add(a, uint32(tQ)))
	Gn = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = Gm - Gn - tS
gy:
	goto S
gu:
	a2 = e
	tx = c + 1
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	Gk = Fn21668(m, a2, f, c, Gj*Gi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2))) = Gk
	ty = a2 + 4
	tz = 1
	tA = tx - tz
	if uint32(tz) < uint32(tA) {
		a2 = ty
		tx = tA
		goto gz
	}
	ha = ty
	goto gv
gw:
	cS = d
	cT = d
	cU = f
	tC = c & -2
	hb = tB
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(cT)))
	tE = *(*int32)(unsafe.Add(a, uint32(cU)))
	tF = tD - tE
	*(*int32)(unsafe.Add(a, uint32(cS))) = tF - hb
	hc = 4
	tG = *(*int32)(unsafe.Add(a, uint32(cT+hc)))
	tH = *(*int32)(unsafe.Add(a, uint32(cU+hc)))
	tI = tG - tH
	tJ = base.B2i32(uint32(tD) < uint32(tE)) | base.B2i32(uint32(tF) < uint32(hb))
	*(*int32)(unsafe.Add(a, uint32(cS+hc))) = tI - tJ
	tK = base.B2i32(uint32(tG) < uint32(tH)) | base.B2i32(uint32(tI) < uint32(tJ))
	hd = 8
	tL = cS + hd
	tM = cU + hd
	tN = cT + hd
	tO = tC - 2
	if tO != 0 {
		cS = tL
		cT = tN
		cU = tM
		tC = tO
		hb = tK
		goto gA
	}
	if c&1 == 0 {
		goto gy
	}
	tP = tL
	tQ = tN
	tR = tM
	tS = tK
	goto gx
du:
	tT = 0 - int32(-1)<<(uint(ar)%32)
	aB = K
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c != 1) == 0 {
		goto gC
	}
	m.StepsLeft = b - 1
	Fn21677(m, e, aB, d, c)
	a = m.M
	b = m.StepsLeft
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	L = aB + c<<2
	if base.B2i32(99 < c) == 0 {
		goto gD
	}
	m.StepsLeft = b - 1
	Fn21810(m, L, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	cY = L
A:
	uD = 1
	uE = tT - uD
	if uD < uE {
		tT = uE
		aB = cY
		goto gB
	}
	goto dv
gC:
	tU = *(*int32)(unsafe.Add(a, uint32(d)))
	he = 65535
	tV = tU & he
	tW = *(*int32)(unsafe.Add(a, uint32(aB)))
	a3 = 16
	tX = int32(uint32(tW) >> (uint(a3) % 32))
	tY = tV * tX
	tZ = int32(uint32(tU) >> (uint(a3) % 32))
	t0 = tW & he
	t1 = t0 * tV
	hf = tY + tZ*t0 + int32(uint32(t1)>>(uint(a3)%32))
	t2 = hf<<(uint(a3)%32) | t1&he
	*(*int32)(unsafe.Add(a, uint32(e))) = t2
	t3 = tX * tZ
	if uint32(hf) < uint32(tY) {
		goto gE
	}
	t4 = t3
gF:
	hg = int32(uint32(hf)>>(uint(a3)%32)) + t4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hg
	Gp = *(*int32)(unsafe.Add(a, uint32(p)))
	t5 = 0 - Gp*t2
	hh = 16
	t6 = int32(uint32(t5) >> (uint(hh) % 32))
	hi = *(*int32)(unsafe.Add(a, uint32(f)))
	t7 = int32(uint32(hi) >> (uint(hh) % 32))
	t8 = t6 * t7
	t9 = 65535
	ua = t5 & t9
	ub = ua * t7
	uc = hi & t9
	ud = ub + t6*uc + int32(uint32(ua*uc)>>(uint(hh)%32))
	if uint32(ud) < uint32(ub) {
		goto gG
	}
	ue = t8
gH:
	uf = ue + int32(uint32(ud)>>16)
	if uint32(hg) < uint32(uf) {
		goto gI
	}
	ug = 0
gJ:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = hg - uf + ug
	cY = aB + 4
	goto A
gE:
	t4 = t3 + 65536
	goto gF
gG:
	ue = t8 + 65536
	goto gH
gI:
	ug = hi
	goto gJ
gD:
	Gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto gK
	}
	hj = e
gL:
	m.StepsLeft = b - 1
	Gu = Fn21663(m, L, hj, hj-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Gu == 0 {
		cY = L
		goto A
	}
	ul = 0
	if c != 1 {
		goto gM
	}
	uz = L
	uA = L
	uB = f
	uC = ul
gN:
	Gv = *(*int32)(unsafe.Add(a, uint32(uA)))
	Gw = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = Gv - Gw - uC
gO:
	cY = L
	goto A
gK:
	a4 = e
	uh = c + 1
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	Gt = Fn21668(m, a4, f, c, Gs*Gr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4))) = Gt
	ui = a4 + 4
	uj = 1
	uk = uh - uj
	if uint32(uj) < uint32(uk) {
		a4 = ui
		uh = uk
		goto gP
	}
	hj = ui
	goto gL
gM:
	cV = L
	cW = L
	cX = f
	um = c & -2
	hk = ul
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int32)(unsafe.Add(a, uint32(cW)))
	uo = *(*int32)(unsafe.Add(a, uint32(cX)))
	up = un - uo
	*(*int32)(unsafe.Add(a, uint32(cV))) = up - hk
	hl = 4
	uq = *(*int32)(unsafe.Add(a, uint32(cW+hl)))
	ur = *(*int32)(unsafe.Add(a, uint32(cX+hl)))
	us = uq - ur
	ut = base.B2i32(uint32(un) < uint32(uo)) | base.B2i32(uint32(up) < uint32(hk))
	*(*int32)(unsafe.Add(a, uint32(cV+hl))) = us - ut
	uu = base.B2i32(uint32(uq) < uint32(ur)) | base.B2i32(uint32(us) < uint32(ut))
	hm = 8
	uv = cV + hm
	uw = cX + hm
	ux = cW + hm
	uy = um - 2
	if uy != 0 {
		cV = uv
		cW = ux
		cX = uw
		um = uy
		hk = uu
		goto gQ
	}
	if c&1 == 0 {
		goto gO
	}
	uz = uv
	uA = ux
	uB = uw
	uC = uu
	goto gN
dw:
	Gy = *(*int32)(unsafe.Add(a, uint32(k)))
	uJ = a1 - j
	uK = a1
	uL = Gy
	goto dz
dx:
	GA = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	uI = int32(int64(GA<<(uint(uH)%32)) | int64(uG))
	goto dy
i:
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(a5&(0-a5))+uint32(_consts[30]))))
	hn = c0 + GC
	goto dB
gR:
	if A&16711680 != 0 {
		goto gS
	}
	if A != 0 {
		goto gT
	}
	a5 = 0
	c0 = 30
	goto i
dA:
	if A&65280 == 0 {
		goto gR
	}
	a5 = int32(uint32(A) >> 8)
	c0 = 6
	goto i
gS:
	a5 = int32(uint32(A) >> 16)
	c0 = 14
	goto i
gT:
	a5 = int32(uint32(A) >> 24)
	c0 = 22
	goto i
h:
	Ip = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto gU
	}
	iN = e
gV:
	m.StepsLeft = b - 1
	Is = Fn21663(m, d, iN, iN-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Is == 0 {
		goto V
	}
	Aq = 0
	if c != 1 {
		goto gW
	}
	AE = d
	AF = d
	AG = f
	AH = Aq
gX:
	It = *(*int32)(unsafe.Add(a, uint32(AF)))
	Iu = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = It - Iu - AH
gY:
	goto V
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = Al
	iM = c << 2
	if iM == 0 {
		goto h
	}
	base.MemoryFill(m, iM+e, int32(0), iM)
	goto h
gZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if ab == 0 {
		goto g0
	}
	S = ab
	bf = c1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = 1
	dD = S - yL
	H8 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(dD)>>3)&536870908)))
	if int32(uint32(H8)>>(uint(dD)%32))&yL == 0 {
		goto g1
	}
	if uint32(S) < uint32(j) {
		goto g2
	}
	is = j
g3:
	if uint32(S) <= uint32(j) {
		goto g4
	}
	it = S + (0 - j)
	y4 = k + int32(uint32(it)>>3)&536870908
	Ib = *(*int32)(unsafe.Add(a, uint32(y4)))
	y5 = int32(uint32(Ib) >> (uint(it) % 32))
	y6 = 32 - it&31
	if uint32(y6) <= uint32(ar) {
		goto g5
	}
	y7 = y5
g6:
	y8 = y7
	y9 = j
g7:
	E = int32(int64(int32(-1)<<(uint(y9)%32))^int64(int32(-1))) & y8
	if E&255 == 0 {
		goto g8
	}
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(E&(0-E))+uint32(_consts[30]))))
	dG = Id - 2
g9:
	za = is
	iu = bf
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = iu & 65535
	zb = iv * iv
	dH = 16
	iw = int32(uint32(iu) >> (uint(dH) % 32))
	zc = iv * iw
	ix = int32(uint32(zb)>>(uint(dH)%32)) + zc<<1
	zd = ix<<(uint(dH)%32) | zb&65533
	*(*int32)(unsafe.Add(a, uint32(e))) = zd
	ze = iw * iw
	if uint32(ix) < uint32(zc) {
		goto hb
	}
	zf = ze
hc:
	iy = int32(uint32(ix)>>(uint(dH)%32)) + zf
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(f)))
	zg = 0
	If = *(*int32)(unsafe.Add(a, uint32(p)))
	zh = zg - If*zd
	iA = 16
	zi = int32(uint32(zh) >> (uint(iA) % 32))
	zj = int32(uint32(iz) >> (uint(iA) % 32))
	zk = zi * zj
	zl = 65535
	zm = zh & zl
	zn = zm * zj
	zo = iz & zl
	zp = zn + zi*zo + int32(uint32(zo*zm)>>(uint(iA)%32))
	if uint32(zp) < uint32(zn) {
		goto hd
	}
	zq = zk
he:
	zr = zq + int32(uint32(zp)>>16)
	if uint32(iy) < uint32(zr) {
		goto hf
	}
	zs = zg
hg:
	dI = zs + (iy - zr)
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	zt = za - 1
	if dG != zt {
		za = zt
		iu = dI
		goto ha
	}
	zu = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(int32(uint32(E)>>(uint(dG)%32)))>>1)*c<<2)))
	iB = 65535
	zv = zu & iB
	bh = 16
	zw = int32(uint32(dI) >> (uint(bh) % 32))
	zx = zv * zw
	zy = int32(uint32(zu) >> (uint(bh) % 32))
	zz = dI & iB
	zA = zz * zv
	iC = zx + zy*zz + int32(uint32(zA)>>(uint(bh)%32))
	zB = iC<<(uint(bh)%32) | zA&iB
	*(*int32)(unsafe.Add(a, uint32(e))) = zB
	zC = zw * zy
	if uint32(iC) < uint32(zx) {
		goto hh
	}
	zD = zC
hi:
	iD = int32(uint32(iC)>>(uint(bh)%32)) + zD
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iD
	Ig = *(*int32)(unsafe.Add(a, uint32(p)))
	zE = 0 - Ig*zB
	iE = 16
	zF = int32(uint32(zE) >> (uint(iE) % 32))
	iF = *(*int32)(unsafe.Add(a, uint32(f)))
	zG = int32(uint32(iF) >> (uint(iE) % 32))
	zH = zF * zG
	zI = 65535
	zJ = zE & zI
	zK = zJ * zG
	zL = iF & zI
	zM = zK + zF*zL + int32(uint32(zJ*zL)>>(uint(iE)%32))
	if uint32(zM) < uint32(zK) {
		goto hj
	}
	zN = zH
hk:
	zO = zN + int32(uint32(zM)>>16)
	if uint32(iD) < uint32(zO) {
		goto hl
	}
	zP = 0
hm:
	zQ = iD - zO + zP
	*(*int32)(unsafe.Add(a, uint32(d))) = zQ
	zR = S - (is - dG)
	if zR != 0 {
		S = zR
		bf = zQ
		goto ab
	}
	goto c
hn:
	if c <= 99 {
		goto ho
	}
	if ab == 0 {
		goto ac
	}
	R = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yB = 1
	dA = R - yB
	HU = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(dA)>>3)&536870908)))
	if int32(uint32(HU)>>(uint(dA)%32))&yB == 0 {
		goto hp
	}
	if uint32(R) < uint32(j) {
		goto hq
	}
	ik = j
hr:
	if uint32(R) <= uint32(j) {
		goto hs
	}
	il = R + (0 - j)
	yC = k + int32(uint32(il)>>3)&536870908
	HY = *(*int32)(unsafe.Add(a, uint32(yC)))
	yD = int32(uint32(HY) >> (uint(il) % 32))
	yE = 32 - il&31
	if uint32(yE) <= uint32(ar) {
		goto ht
	}
	yF = yD
hu:
	yG = yF
	yH = j
hv:
	D = int32(int64(int32(-1)<<(uint(yH)%32))^int64(int32(-1))) & yG
	if D&255 == 0 {
		goto hw
	}
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(D&(0-D))+uint32(_consts[30]))))
	dC = H0 - 2
hx:
	yI = ik
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21678(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	H2 = m.ExcPending
	if H2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	yJ = yI - 1
	if dC != yJ {
		yI = yJ
		goto hy
	}
	m.StepsLeft = b - 1
	Fn21677(m, e, d, K+int32(uint32(int32(uint32(D)>>(uint(dC)%32)))>>1)*c<<2, c)
	a = m.M
	b = m.StepsLeft
	H4 = m.ExcPending
	if H4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	yK = R - (ik - dC)
	if yK != 0 {
		R = yK
		goto ad
	}
	goto c
dC:
	uN = 1
	ho = K + int32(uint32(int32(uint32(A)>>(uint(hn)%32)))>>(uint(uN)%32))*c<<2
	c1 = *(*int32)(unsafe.Add(a, uint32(ho)))
	c2 = c - uN
	if c2 == 0 {
		goto gZ
	}
	uO = c2 & 7
	if uO == 0 {
		goto hz
	}
	hp = d
	uP = ho
	uQ = uO
	uR = c1
	uS = c2
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = uR
	uT = 1
	uU = uS - uT
	uV = 4
	uW = hp + uV
	hq = uP + uV
	uX = *(*int32)(unsafe.Add(a, uint32(hq)))
	uY = uQ - uT
	if uY != 0 {
		hp = uW
		uP = hq
		uQ = uY
		uR = uX
		uS = uU
		goto hA
	}
	c3 = uW
	uZ = hq
	hr = uX
	u0 = uU
hB:
	if 7 <= uint32(c-2) {
		goto hC
	}
	vd = hr
	ve = c3
hD:
	*(*int32)(unsafe.Add(a, uint32(ve))) = vd
	if 29 < c {
		goto hn
	}
	goto dD
hz:
	c3 = d
	uZ = ho
	hr = c1
	u0 = c2
	goto hB
hC:
	u1 = hr
	u2 = u0
	c4 = 0
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = c3 + c4
	*(*int32)(unsafe.Add(a, uint32(ac))) = u1
	u3 = 4
	ad = uZ + c4
	GD = *(*int32)(unsafe.Add(a, uint32(ad+u3)))
	*(*int32)(unsafe.Add(a, uint32(ac+u3))) = GD
	hs = 8
	GE = *(*int32)(unsafe.Add(a, uint32(ad+hs)))
	*(*int32)(unsafe.Add(a, uint32(ac+hs))) = GE
	u4 = 12
	GF = *(*int32)(unsafe.Add(a, uint32(ad+u4)))
	*(*int32)(unsafe.Add(a, uint32(ac+u4))) = GF
	u5 = 16
	GG = *(*int32)(unsafe.Add(a, uint32(ad+u5)))
	*(*int32)(unsafe.Add(a, uint32(ac+u5))) = GG
	u6 = 20
	GH = *(*int32)(unsafe.Add(a, uint32(ad+u6)))
	*(*int32)(unsafe.Add(a, uint32(ac+u6))) = GH
	u7 = 24
	GI = *(*int32)(unsafe.Add(a, uint32(ad+u7)))
	*(*int32)(unsafe.Add(a, uint32(ac+u7))) = GI
	u8 = 28
	GJ = *(*int32)(unsafe.Add(a, uint32(ad+u8)))
	*(*int32)(unsafe.Add(a, uint32(ac+u8))) = GJ
	u9 = 32
	va = c4 + u9
	vb = *(*int32)(unsafe.Add(a, uint32(ad+u9)))
	vc = u2 - hs
	if vc != 0 {
		u1 = vb
		u2 = vc
		c4 = va
		goto hE
	}
	vd = vb
	ve = c3 + va
	goto hD
dE:
	GL = m.G0
	O = GL - 400
	m.G0 = O
	if c == 1 {
		goto hF
	}
	vm = c - 1
	vn = d + 4
	GM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	GN = Fn21667(m, O, vn, vm, GM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O+vm<<2))) = GN
	if 3 <= c {
		goto hG
	}
	if c <= 0 {
		goto hH
	}
hI:
	hA = d
	c7 = e
	vs = c
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = *(*int32)(unsafe.Add(a, uint32(hA)))
	vu = 65535
	hB = vt & vu
	vv = hB * hB
	c8 = 16
	hC = int32(uint32(vt) >> (uint(c8) % 32))
	vw = hB * hC
	hD = int32(uint32(vv)>>(uint(c8)%32)) + vw<<1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hD<<(uint(c8)%32) | vv&vu
	vx = hC * hC
	if uint32(hD) < uint32(vw) {
		goto hK
	}
	vy = vx
hL:
	*(*int32)(unsafe.Add(a, uint32(c7+4))) = int32(uint32(hD)>>(uint(c8)%32)) + vy
	vz = vs - 1
	if vz != 0 {
		hA = hA + 4
		c7 = c7 + 8
		vs = vz
		goto hJ
	}
hH:
	vA = 4
	vB = e + c<<3 - vA
	vC = 1
	vD = c<<(uint(vC)%32) - 2
	m.StepsLeft = b - 1
	GQ = Fn21670(m, O, O, vD, vC)
	a = m.M
	b = m.StepsLeft
	vE = e + vA
	m.StepsLeft = b - 1
	GR = Fn21663(m, vE, vE, O, vD)
	a = m.M
	b = m.StepsLeft
	GS = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = GQ + GR + GS
hM:
	m.G0 = O + 400
	GT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto hN
	}
	hE = e
hO:
	m.StepsLeft = b - 1
	GW = Fn21663(m, d, hE, hE-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if GW != 0 {
		goto hP
	}
hQ:
	if c5 != 0 {
		N = c5
		goto T
	}
	goto c
hF:
	vg = *(*int32)(unsafe.Add(a, uint32(d)))
	vh = 65535
	ht = vg & vh
	vi = ht * ht
	c6 = 16
	hu = int32(uint32(vg) >> (uint(c6) % 32))
	vj = ht * hu
	hv = int32(uint32(vi)>>(uint(c6)%32)) + vj<<1
	*(*int32)(unsafe.Add(a, uint32(e))) = hv<<(uint(c6)%32) | vi&vh
	vk = hu * hu
	if uint32(hv) < uint32(vj) {
		goto hR
	}
	vl = vk
hS:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(hv)>>(uint(c6)%32)) + vl
	goto hM
hR:
	vl = vk + 65536
	goto hS
hG:
	vo = 2
	hw = vn
	hx = c - vo
	hy = O + c<<(uint(vo)%32)
	hz = O | 8
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = 4
	vq = hw + vp
	GO = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.StepsLeft = b - 1
	GP = Fn21668(m, hz, vq, hx, GO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hy))) = GP
	vr = hx - 1
	if vr != 0 {
		hw = vq
		hx = vr
		hy = hy + vp
		hz = hz + 8
		goto hT
	}
	goto hI
hK:
	vy = vx + 65536
	goto hL
hN:
	a6 = e
	vF = c + 1
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GU = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	GV = Fn21668(m, a6, f, c, GU*GT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6))) = GV
	vG = a6 + 4
	vH = 1
	vI = vF - vH
	if uint32(vH) < uint32(vI) {
		a6 = vG
		vF = vI
		goto hU
	}
	hE = vG
	goto hO
hP:
	vJ = 0
	if c != 1 {
		goto hV
	}
	vX = d
	vY = d
	vZ = f
	v0 = vJ
hW:
	GX = *(*int32)(unsafe.Add(a, uint32(vY)))
	GY = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = GX - GY - v0
hX:
	goto hQ
hV:
	c9 = d
	da = d
	db = f
	vK = c & -2
	hF = vJ
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = *(*int32)(unsafe.Add(a, uint32(da)))
	vM = *(*int32)(unsafe.Add(a, uint32(db)))
	vN = vL - vM
	*(*int32)(unsafe.Add(a, uint32(c9))) = vN - hF
	hG = 4
	vO = *(*int32)(unsafe.Add(a, uint32(da+hG)))
	vP = *(*int32)(unsafe.Add(a, uint32(db+hG)))
	vQ = vO - vP
	vR = base.B2i32(uint32(vL) < uint32(vM)) | base.B2i32(uint32(vN) < uint32(hF))
	*(*int32)(unsafe.Add(a, uint32(c9+hG))) = vQ - vR
	vS = base.B2i32(uint32(vO) < uint32(vP)) | base.B2i32(uint32(vQ) < uint32(vR))
	hH = 8
	vT = c9 + hH
	vU = db + hH
	vV = da + hH
	vW = vK - 2
	if vW != 0 {
		c9 = vT
		da = vV
		db = vU
		vK = vW
		hF = vS
		goto hY
	}
	if c&1 == 0 {
		goto hX
	}
	vX = vT
	vY = vV
	vZ = vU
	v0 = vS
	goto hW
dF:
	hI = N
	goto dG
j:
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7&(0-a7))+uint32(_consts[30]))))
	dd = dc + G4
	goto dM
hZ:
	if B&16711680 != 0 {
		goto h0
	}
	if B != 0 {
		goto h1
	}
	a7 = 0
	dc = 30
	goto j
dH:
	GZ = *(*int32)(unsafe.Add(a, uint32(k)))
	v5 = GZ
	v6 = N
	goto dK
dI:
	G2 = *(*int32)(unsafe.Add(a, uint32(v1)+4))
	v4 = int32(int64(G2<<(uint(v3)%32)) | int64(v2))
	goto dJ
dL:
	if B&65280 == 0 {
		goto hZ
	}
	a7 = int32(uint32(B) >> 8)
	dc = 6
	goto j
h0:
	a7 = int32(uint32(B) >> 16)
	dc = 14
	goto j
h1:
	a7 = int32(uint32(B) >> 24)
	dc = 22
	goto j
dO:
	v8 = *(*int32)(unsafe.Add(a, uint32(d)))
	v9 = 65535
	hK = v8 & v9
	wa = hK * hK
	de = 16
	hL = int32(uint32(v8) >> (uint(de) % 32))
	wb = hK * hL
	hM = int32(uint32(wa)>>(uint(de)%32)) + wb<<1
	*(*int32)(unsafe.Add(a, uint32(e))) = hM<<(uint(de)%32) | wa&v9
	wc = hL * hL
	if uint32(hM) < uint32(wb) {
		goto h2
	}
	wd = wc
h3:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(hM)>>(uint(de)%32)) + wd
	goto dV
h2:
	wd = wc + 65536
	goto h3
dP:
	wg = 2
	hN = wf
	hO = c - wg
	hP = P + c<<(uint(wg)%32)
	hQ = P | 8
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wh = 4
	wi = hN + wh
	G8 = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.StepsLeft = b - 1
	G9 = Fn21668(m, hQ, wi, hO, G8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hP))) = G9
	wj = hO - 1
	if wj != 0 {
		hN = wi
		hO = wj
		hP = hP + wh
		hQ = hQ + 8
		goto h4
	}
	goto dR
dT:
	wq = wp + 65536
	goto dU
dW:
	a8 = e
	wx = c + 1
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	He = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	Hf = Fn21668(m, a8, f, c, He*Hd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8))) = Hf
	wy = a8 + 4
	wz = 1
	wA = wx - wz
	if uint32(wz) < uint32(wA) {
		a8 = wy
		wx = wA
		goto h5
	}
	hV = wy
	goto dX
dY:
	wB = 0
	if c != 1 {
		goto h6
	}
	wP = d
	wQ = d
	wR = f
	wS = wB
h7:
	Hh = *(*int32)(unsafe.Add(a, uint32(wQ)))
	Hi = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = Hh - Hi - wS
h8:
	goto dZ
h6:
	dh = d
	di = d
	dj = f
	wC = c & -2
	hW = wB
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wD = *(*int32)(unsafe.Add(a, uint32(di)))
	wE = *(*int32)(unsafe.Add(a, uint32(dj)))
	wF = wD - wE
	*(*int32)(unsafe.Add(a, uint32(dh))) = wF - hW
	hX = 4
	wG = *(*int32)(unsafe.Add(a, uint32(di+hX)))
	wH = *(*int32)(unsafe.Add(a, uint32(dj+hX)))
	wI = wG - wH
	wJ = base.B2i32(uint32(wD) < uint32(wE)) | base.B2i32(uint32(wF) < uint32(hW))
	*(*int32)(unsafe.Add(a, uint32(dh+hX))) = wI - wJ
	wK = base.B2i32(uint32(wG) < uint32(wH)) | base.B2i32(uint32(wI) < uint32(wJ))
	hY = 8
	wL = dh + hY
	wM = dj + hY
	wN = di + hY
	wO = wC - 2
	if wO != 0 {
		dh = wL
		di = wN
		dj = wM
		wC = wO
		hW = wK
		goto h9
	}
	if c&1 == 0 {
		goto h8
	}
	wP = wL
	wQ = wN
	wR = wM
	wS = wK
	goto h7
d0:
	wW = 4
	dk = e + wW
	h0 = wU + wW
	wX = c + 1
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.StepsLeft = b - 1
	Hm = Fn21668(m, dk, d, c, Hl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dk+wV))) = Hm
	wY = 4
	wZ = wX - 1
	if 2 < uint32(wZ) {
		dk = dk + wY
		h0 = h0 + wY
		wX = wZ
		goto ia
	}
	goto d1
d2:
	a9 = e
	w1 = c + 1
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	Hp = Fn21668(m, a9, f, c, Ho*Hn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9))) = Hp
	w2 = a9 + 4
	w3 = 1
	w4 = w1 - w3
	if uint32(w3) < uint32(w4) {
		a9 = w2
		w1 = w4
		goto ib
	}
	h1 = w2
	goto d3
d4:
	w5 = 0
	if c != 1 {
		goto ic
	}
	xj = d
	xk = d
	xl = f
	xm = w5
id:
	Hr = *(*int32)(unsafe.Add(a, uint32(xk)))
	Hs = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = Hr - Hs - xm
ie:
	goto d5
ic:
	dl = d
	dm = d
	dn = f
	w6 = c & -2
	h2 = w5
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	w8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	w9 = w7 - w8
	*(*int32)(unsafe.Add(a, uint32(dl))) = w9 - h2
	h3 = 4
	xa = *(*int32)(unsafe.Add(a, uint32(dm+h3)))
	xb = *(*int32)(unsafe.Add(a, uint32(dn+h3)))
	xc = xa - xb
	xd = base.B2i32(uint32(w7) < uint32(w8)) | base.B2i32(uint32(w9) < uint32(h2))
	*(*int32)(unsafe.Add(a, uint32(dl+h3))) = xc - xd
	xe = base.B2i32(uint32(xa) < uint32(xb)) | base.B2i32(uint32(xc) < uint32(xd))
	h4 = 8
	xf = dl + h4
	xg = dn + h4
	xh = dm + h4
	xi = w6 - 2
	if xi != 0 {
		dl = xf
		dm = xh
		dn = xg
		w6 = xi
		h2 = xe
		goto ig
	}
	if c&1 == 0 {
		goto ie
	}
	xj = xf
	xk = xh
	xl = xg
	xm = xe
	goto id
ac:
	H6 = *(*int32)(unsafe.Add(a, uint32(d)))
	iG = H6
	dJ = c - 1
	goto d6
ho:
	if ab == 0 {
		goto ac
	}
	Q = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xn = 1
	do = Q - xn
	Ht = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(do)>>3)&536870908)))
	if int32(uint32(Ht)>>(uint(do)%32))&xn == 0 {
		goto ih
	}
	if uint32(Q) < uint32(j) {
		goto ii
	}
	h9 = j
ij:
	if uint32(Q) <= uint32(j) {
		goto ik
	}
	ia = Q + (0 - j)
	xK = k + int32(uint32(ia)>>3)&536870908
	HC = *(*int32)(unsafe.Add(a, uint32(xK)))
	xL = int32(uint32(HC) >> (uint(ia) % 32))
	xM = 32 - ia&31
	if uint32(xM) <= uint32(ar) {
		goto il
	}
	xN = xL
im:
	xO = xN
	xP = j
in:
	C = int32(int64(int32(-1)<<(uint(xP)%32))^int64(int32(-1))) & xO
	if C&255 == 0 {
		goto io
	}
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(C&(0-C))+uint32(_consts[30]))))
	dt = HE - 2
ip:
	xQ = h9
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21678(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	HH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto ir
	}
	ib = e
is:
	m.StepsLeft = b - 1
	HK = Fn21663(m, d, ib, ib-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if HK != 0 {
		goto it
	}
iu:
	yd = xQ - 1
	if dt != yd {
		xQ = yd
		goto iq
	}
	m.StepsLeft = b - 1
	Fn21677(m, e, d, K+int32(uint32(int32(uint32(C)>>(uint(dt)%32)))>>1)*c<<2, c)
	a = m.M
	b = m.StepsLeft
	HN = m.ExcPending
	if HN != 0 {
		goto a
	}
	ye = Q - (h9 - dt)
	HO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto iv
	}
	ig = e
iw:
	m.StepsLeft = b - 1
	HR = Fn21663(m, d, ig, ig-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if HR != 0 {
		goto ix
	}
iy:
	if ye != 0 {
		Q = ye
		goto ae
	}
	goto c
ih:
	m.StepsLeft = b - 1
	Fn21678(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	Hu = m.ExcPending
	if Hu != 0 {
		goto a
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto iz
	}
	h5 = e
iA:
	m.StepsLeft = b - 1
	Hy = Fn21663(m, d, h5, h5-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Hy != 0 {
		goto iB
	}
iC:
	if do != 0 {
		Q = do
		goto ae
	}
	goto c
iz:
	ba = e
	xo = c + 1
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Hx = Fn21668(m, ba, f, c, Hw*Hv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba))) = Hx
	xp = ba + 4
	xq = 1
	xr = xo - xq
	if uint32(xq) < uint32(xr) {
		ba = xp
		xo = xr
		goto iD
	}
	h5 = xp
	goto iA
iB:
	xs = 0
	if c != 1 {
		goto iE
	}
	xG = d
	xH = d
	xI = f
	xJ = xs
iF:
	Hz = *(*int32)(unsafe.Add(a, uint32(xH)))
	HA = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = Hz - HA - xJ
iG:
	goto iC
iE:
	dp = d
	dq = d
	dr = f
	xt = c & -2
	h6 = xs
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = *(*int32)(unsafe.Add(a, uint32(dq)))
	xv = *(*int32)(unsafe.Add(a, uint32(dr)))
	xw = xu - xv
	*(*int32)(unsafe.Add(a, uint32(dp))) = xw - h6
	h7 = 4
	xx = *(*int32)(unsafe.Add(a, uint32(dq+h7)))
	xy = *(*int32)(unsafe.Add(a, uint32(dr+h7)))
	xz = xx - xy
	xA = base.B2i32(uint32(xu) < uint32(xv)) | base.B2i32(uint32(xw) < uint32(h6))
	*(*int32)(unsafe.Add(a, uint32(dp+h7))) = xz - xA
	xB = base.B2i32(uint32(xx) < uint32(xy)) | base.B2i32(uint32(xz) < uint32(xA))
	h8 = 8
	xC = dp + h8
	xD = dr + h8
	xE = dq + h8
	xF = xt - 2
	if xF != 0 {
		dp = xC
		dq = xE
		dr = xD
		xt = xF
		h6 = xB
		goto iH
	}
	if c&1 == 0 {
		goto iG
	}
	xG = xC
	xH = xE
	xI = xD
	xJ = xB
	goto iF
ii:
	h9 = Q
	goto ij
k:
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(bb&(0-bb))+uint32(_consts[30]))))
	dt = ds + HF
	goto ip
iI:
	if C&16711680 != 0 {
		goto iJ
	}
	if C != 0 {
		goto iK
	}
	bb = 0
	ds = 30
	goto k
ik:
	HB = *(*int32)(unsafe.Add(a, uint32(k)))
	xO = HB
	xP = Q
	goto in
il:
	HD = *(*int32)(unsafe.Add(a, uint32(xK)+4))
	xN = int32(int64(HD<<(uint(xM)%32)) | int64(xL))
	goto im
io:
	if C&65280 == 0 {
		goto iI
	}
	bb = int32(uint32(C) >> 8)
	ds = 6
	goto k
iJ:
	bb = int32(uint32(C) >> 16)
	ds = 14
	goto k
iK:
	bb = int32(uint32(C) >> 24)
	ds = 22
	goto k
ir:
	bc = e
	xR = c + 1
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HI = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	HJ = Fn21668(m, bc, f, c, HI*HH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc))) = HJ
	xS = bc + 4
	xT = 1
	xU = xR - xT
	if uint32(xT) < uint32(xU) {
		bc = xS
		xR = xU
		goto iL
	}
	ib = xS
	goto is
it:
	xV = 0
	if c != 1 {
		goto iM
	}
	x9 = d
	ya = d
	yb = f
	yc = xV
iN:
	HL = *(*int32)(unsafe.Add(a, uint32(ya)))
	HM = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = HL - HM - yc
iO:
	goto iu
iM:
	du = d
	dv = d
	dw = f
	xW = c & -2
	ic = xV
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = *(*int32)(unsafe.Add(a, uint32(dv)))
	xY = *(*int32)(unsafe.Add(a, uint32(dw)))
	xZ = xX - xY
	*(*int32)(unsafe.Add(a, uint32(du))) = xZ - ic
	id = 4
	x0 = *(*int32)(unsafe.Add(a, uint32(dv+id)))
	x1 = *(*int32)(unsafe.Add(a, uint32(dw+id)))
	x2 = x0 - x1
	x3 = base.B2i32(uint32(xX) < uint32(xY)) | base.B2i32(uint32(xZ) < uint32(ic))
	*(*int32)(unsafe.Add(a, uint32(du+id))) = x2 - x3
	x4 = base.B2i32(uint32(x0) < uint32(x1)) | base.B2i32(uint32(x2) < uint32(x3))
	ie = 8
	x5 = du + ie
	x6 = dw + ie
	x7 = dv + ie
	x8 = xW - 2
	if x8 != 0 {
		du = x5
		dv = x7
		dw = x6
		xW = x8
		ic = x4
		goto iP
	}
	if c&1 == 0 {
		goto iO
	}
	x9 = x5
	ya = x7
	yb = x6
	yc = x4
	goto iN
iv:
	bd = e
	yf = c + 1
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HP = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b - 1
	HQ = Fn21668(m, bd, f, c, HP*HO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd))) = HQ
	yg = bd + 4
	yh = 1
	yi = yf - yh
	if uint32(yh) < uint32(yi) {
		bd = yg
		yf = yi
		goto iQ
	}
	ig = yg
	goto iw
ix:
	yj = 0
	if c != 1 {
		goto iR
	}
	yx = d
	yy = d
	yz = f
	yA = yj
iS:
	HS = *(*int32)(unsafe.Add(a, uint32(yy)))
	HT = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = HS - HT - yA
iT:
	goto iy
iR:
	dx = d
	dy = d
	dz = f
	yk = c & -2
	ih = yj
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yl = *(*int32)(unsafe.Add(a, uint32(dy)))
	ym = *(*int32)(unsafe.Add(a, uint32(dz)))
	yn = yl - ym
	*(*int32)(unsafe.Add(a, uint32(dx))) = yn - ih
	ii = 4
	yo = *(*int32)(unsafe.Add(a, uint32(dy+ii)))
	yp = *(*int32)(unsafe.Add(a, uint32(dz+ii)))
	yq = yo - yp
	yr = base.B2i32(uint32(yl) < uint32(ym)) | base.B2i32(uint32(yn) < uint32(ih))
	*(*int32)(unsafe.Add(a, uint32(dx+ii))) = yq - yr
	ys = base.B2i32(uint32(yo) < uint32(yp)) | base.B2i32(uint32(yq) < uint32(yr))
	ij = 8
	yt = dx + ij
	yu = dz + ij
	yv = dy + ij
	yw = yk - 2
	if yw != 0 {
		dx = yt
		dy = yv
		dz = yu
		yk = yw
		ih = ys
		goto iU
	}
	if c&1 == 0 {
		goto iT
	}
	yx = yt
	yy = yv
	yz = yu
	yA = ys
	goto iS
hp:
	m.StepsLeft = b - 1
	Fn21678(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21810(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	if dA != 0 {
		R = dA
		goto ad
	}
	goto c
hq:
	ik = R
	goto hr
l:
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(be&(0-be))+uint32(_consts[30]))))
	dC = dB + H1
	goto hx
iV:
	if D&16711680 != 0 {
		goto iW
	}
	if D != 0 {
		goto iX
	}
	be = 0
	dB = 30
	goto l
hs:
	HX = *(*int32)(unsafe.Add(a, uint32(k)))
	yG = HX
	yH = R
	goto hv
ht:
	HZ = *(*int32)(unsafe.Add(a, uint32(yC)+4))
	yF = int32(int64(HZ<<(uint(yE)%32)) | int64(yD))
	goto hu
hw:
	if D&65280 == 0 {
		goto iV
	}
	be = int32(uint32(D) >> 8)
	dB = 6
	goto l
iW:
	be = int32(uint32(D) >> 16)
	dB = 14
	goto l
iX:
	be = int32(uint32(D) >> 24)
	dB = 22
	goto l
g0:
	H7 = *(*int32)(unsafe.Add(a, uint32(d)))
	Al = H7
	goto U
g1:
	im = bf & 65535
	yM = im * im
	dE = 16
	in = int32(uint32(bf) >> (uint(dE) % 32))
	yN = im * in
	io = int32(uint32(yM)>>(uint(dE)%32)) + yN<<1
	yO = io<<(uint(dE)%32) | yM&65533
	*(*int32)(unsafe.Add(a, uint32(e))) = yO
	yP = in * in
	if uint32(io) < uint32(yN) {
		goto iY
	}
	yQ = yP
iZ:
	ip = int32(uint32(io)>>(uint(dE)%32)) + yQ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ip
	H9 = *(*int32)(unsafe.Add(a, uint32(p)))
	yR = 0 - H9*yO
	iq = 16
	yS = int32(uint32(yR) >> (uint(iq) % 32))
	ir = *(*int32)(unsafe.Add(a, uint32(f)))
	yT = int32(uint32(ir) >> (uint(iq) % 32))
	yU = yS * yT
	yV = 65535
	yW = yR & yV
	yX = yW * yT
	yY = ir & yV
	yZ = yX + yS*yY + int32(uint32(yW*yY)>>(uint(iq)%32))
	if uint32(yZ) < uint32(yX) {
		goto i0
	}
	y0 = yU
i1:
	y1 = y0 + int32(uint32(yZ)>>16)
	if uint32(ip) < uint32(y1) {
		goto i2
	}
	y2 = 0
i3:
	y3 = ip - y1 + y2
	*(*int32)(unsafe.Add(a, uint32(d))) = y3
	if dD != 0 {
		S = dD
		bf = y3
		goto ab
	}
	goto c
iY:
	yQ = yP + 65536
	goto iZ
i0:
	y0 = yU + 65536
	goto i1
i2:
	y2 = ir
	goto i3
g2:
	is = S
	goto g3
m:
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(bg&(0-bg))+uint32(_consts[30]))))
	dG = dF + Ie
	goto g9
i4:
	if E&16711680 != 0 {
		goto i5
	}
	if E != 0 {
		goto i6
	}
	bg = 0
	dF = 30
	goto m
g4:
	Ia = *(*int32)(unsafe.Add(a, uint32(k)))
	y8 = Ia
	y9 = S
	goto g7
g5:
	Ic = *(*int32)(unsafe.Add(a, uint32(y4)+4))
	y7 = int32(int64(Ic<<(uint(y6)%32)) | int64(y5))
	goto g6
g8:
	if E&65280 == 0 {
		goto i4
	}
	bg = int32(uint32(E) >> 8)
	dF = 6
	goto m
i5:
	bg = int32(uint32(E) >> 16)
	dF = 14
	goto m
i6:
	bg = int32(uint32(E) >> 24)
	dF = 22
	goto m
hb:
	zf = ze + 65536
	goto hc
hd:
	zq = zk + 65536
	goto he
hf:
	zs = iz
	goto hg
hh:
	zD = zC + 65536
	goto hi
hj:
	zN = zH + 65536
	goto hk
hl:
	zP = iF
	goto hm
d7:
	dK = e
	z5 = d
	iJ = iG
	z6 = dJ
	goto d9
ea:
	z7 = iJ
	z8 = z6
	dL = 0
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = dK + dL
	*(*int32)(unsafe.Add(a, uint32(ae))) = z7
	z9 = 4
	af = z5 + dL
	Ih = *(*int32)(unsafe.Add(a, uint32(af+z9)))
	*(*int32)(unsafe.Add(a, uint32(ae+z9))) = Ih
	iK = 8
	Ii = *(*int32)(unsafe.Add(a, uint32(af+iK)))
	*(*int32)(unsafe.Add(a, uint32(ae+iK))) = Ii
	Aa = 12
	Ij = *(*int32)(unsafe.Add(a, uint32(af+Aa)))
	*(*int32)(unsafe.Add(a, uint32(ae+Aa))) = Ij
	Ab = 16
	Ik = *(*int32)(unsafe.Add(a, uint32(af+Ab)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ab))) = Ik
	Ac = 20
	Il = *(*int32)(unsafe.Add(a, uint32(af+Ac)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ac))) = Il
	Ad = 24
	Im = *(*int32)(unsafe.Add(a, uint32(af+Ad)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ad))) = Im
	Ae = 28
	In = *(*int32)(unsafe.Add(a, uint32(af+Ae)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ae))) = In
	Af = 32
	Ag = dL + Af
	Ah = *(*int32)(unsafe.Add(a, uint32(af+Af)))
	Ai = z8 - iK
	if Ai != 0 {
		z7 = Ah
		z8 = Ai
		dL = Ag
		goto i7
	}
	Aj = Ah
	Ak = dK + Ag
	goto eb
ec:
	base.MemoryFill(m, iL+e, int32(0), iL)
	goto ed
gU:
	bi = e
	Am = c + 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	Ir = Fn21668(m, bi, f, c, Iq*Ip)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ir
	An = bi + 4
	Ao = 1
	Ap = Am - Ao
	if uint32(Ao) < uint32(Ap) {
		bi = An
		Am = Ap
		goto i8
	}
	iN = An
	goto gV
gW:
	dM = d
	dN = d
	dO = f
	Ar = c & -2
	iO = Aq
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	As = *(*int32)(unsafe.Add(a, uint32(dN)))
	At = *(*int32)(unsafe.Add(a, uint32(dO)))
	Au = As - At
	*(*int32)(unsafe.Add(a, uint32(dM))) = Au - iO
	iP = 4
	Av = *(*int32)(unsafe.Add(a, uint32(dN+iP)))
	Aw = *(*int32)(unsafe.Add(a, uint32(dO+iP)))
	Ax = Av - Aw
	Ay = base.B2i32(uint32(As) < uint32(At)) | base.B2i32(uint32(Au) < uint32(iO))
	*(*int32)(unsafe.Add(a, uint32(dM+iP))) = Ax - Ay
	Az = base.B2i32(uint32(Av) < uint32(Aw)) | base.B2i32(uint32(Ax) < uint32(Ay))
	iQ = 8
	AA = dM + iQ
	AB = dO + iQ
	AC = dN + iQ
	AD = Ar - 2
	if AD != 0 {
		dM = AA
		dN = AC
		dO = AB
		Ar = AD
		iO = Az
		goto i9
	}
	if c&1 == 0 {
		goto gY
	}
	AE = AA
	AF = AC
	AG = AB
	AH = Az
	goto gX
eg:
	dQ = d
	dR = d
	dS = f
	AN = c & -2
	iR = AM
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AO = *(*int32)(unsafe.Add(a, uint32(dR)))
	AP = *(*int32)(unsafe.Add(a, uint32(dS)))
	AQ = AO - AP
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AQ - iR
	iS = 4
	AR = *(*int32)(unsafe.Add(a, uint32(dR+iS)))
	AS = *(*int32)(unsafe.Add(a, uint32(dS+iS)))
	AT = AR - AS
	AU = base.B2i32(uint32(AO) < uint32(AP)) | base.B2i32(uint32(AQ) < uint32(iR))
	*(*int32)(unsafe.Add(a, uint32(dQ+iS))) = AT - AU
	AV = base.B2i32(uint32(AR) < uint32(AS)) | base.B2i32(uint32(AT) < uint32(AU))
	iT = 8
	AW = dQ + iT
	AX = dS + iT
	AY = dR + iT
	AZ = AN - 2
	if AZ != 0 {
		dQ = AW
		dR = AY
		dS = AX
		AN = AZ
		iR = AV
		goto ja
	}
	if c&1 == 0 {
		goto W
	}
	A0 = AW
	A1 = AY
	A2 = AX
	A3 = AV
	goto eh
bO:
	bj = ay
	dY = bF
	goto q
bP:
	iU = bF - (dT+15)&-16
	m.G0 = iU
	ag = iU
	dU = iU
	goto bQ
bR:
	i0 = ag
	i1 = iV
	goto N
bS:
	dW = ag
	Bh = dV
	iY = iV
	Bi = ay
	goto bU
O:
	m.StepsLeft = b - 1
	Fn21812(m, e, bj, k, U, o, e+o<<2)
	a = m.M
	b = m.StepsLeft
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	goto f
bW:
	Bz = o << 2
	if Bz == 0 {
		goto f
	}
	base.MemoryFill(m, e, int32(0), Bz)
	goto f
bX:
	aC = f
	goto r
bY:
	BB = dY - (i2+15)&-16
	m.G0 = BB
	aj = BB
	goto bZ
b0:
	i3 = *(*int32)(unsafe.Add(a, uint32(f)))
	dZ = c - 1
	if dZ == 0 {
		goto jb
	}
	BC = dZ & 7
	if BC == 0 {
		goto jc
	}
	BD = i3
	BE = BC
	BF = dZ
	BG = f
	i4 = aj
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = BD
	BH = 1
	BI = BF - BH
	BJ = 4
	BK = i4 + BJ
	i5 = BG + BJ
	BL = *(*int32)(unsafe.Add(a, uint32(i5)))
	BM = BE - BH
	if BM != 0 {
		BD = BL
		BE = BM
		BF = BI
		BG = i5
		i4 = BK
		goto jd
	}
	i6 = BL
	BN = BI
	BO = i5
	d0 = BK
je:
	if uint32(c-2) < 7 {
		i8 = i6
		i9 = d0
		goto af
	}
	BP = i6
	BQ = BN
	d1 = 0
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = d1 + d0
	*(*int32)(unsafe.Add(a, uint32(ak))) = BP
	BR = 4
	al = d1 + BO
	IM = *(*int32)(unsafe.Add(a, uint32(al+BR)))
	*(*int32)(unsafe.Add(a, uint32(ak+BR))) = IM
	i7 = 8
	IN = *(*int32)(unsafe.Add(a, uint32(al+i7)))
	*(*int32)(unsafe.Add(a, uint32(ak+i7))) = IN
	BS = 12
	IO = *(*int32)(unsafe.Add(a, uint32(al+BS)))
	*(*int32)(unsafe.Add(a, uint32(ak+BS))) = IO
	BT = 16
	IP = *(*int32)(unsafe.Add(a, uint32(al+BT)))
	*(*int32)(unsafe.Add(a, uint32(ak+BT))) = IP
	BU = 20
	IQ = *(*int32)(unsafe.Add(a, uint32(al+BU)))
	*(*int32)(unsafe.Add(a, uint32(ak+BU))) = IQ
	BV = 24
	IR = *(*int32)(unsafe.Add(a, uint32(al+BV)))
	*(*int32)(unsafe.Add(a, uint32(ak+BV))) = IR
	BW = 28
	IS = *(*int32)(unsafe.Add(a, uint32(al+BW)))
	*(*int32)(unsafe.Add(a, uint32(ak+BW))) = IS
	BX = 32
	BY = d1 + BX
	BZ = *(*int32)(unsafe.Add(a, uint32(al+BX)))
	B0 = BQ - i7
	if B0 != 0 {
		BP = BZ
		BQ = B0
		d1 = BY
		goto jf
	}
	i8 = BZ
	i9 = BY + d0
af:
	*(*int32)(unsafe.Add(a, uint32(i9))) = i8
	goto b1
jb:
	i8 = i3
	i9 = aj
	goto af
jc:
	i6 = i3
	BN = dZ
	BO = f
	d0 = aj
	goto je
b2:
	as = c
	goto b3
b4:
	d2 = e
	d3 = e
	d4 = d
	B4 = as & -2
	ja = B3
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	B6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	B7 = B5 - B6
	*(*int32)(unsafe.Add(a, uint32(d2))) = B7 - ja
	jb = 4
	B8 = *(*int32)(unsafe.Add(a, uint32(d3+jb)))
	B9 = *(*int32)(unsafe.Add(a, uint32(d4+jb)))
	Ca = B8 - B9
	Cb = base.B2i32(uint32(B5) < uint32(B6)) | base.B2i32(uint32(B7) < uint32(ja))
	*(*int32)(unsafe.Add(a, uint32(d2+jb))) = Ca - Cb
	jc = base.B2i32(uint32(B8) < uint32(B9)) | base.B2i32(uint32(Ca) < uint32(Cb))
	jd = 8
	Cc = d2 + jd
	Cd = d4 + jd
	Ce = d3 + jd
	Cf = B4 - 2
	if Cf != 0 {
		d2 = Cc
		d3 = Ce
		d4 = Cd
		B4 = Cf
		ja = jc
		goto jg
	}
	if as&1 == 0 {
		Cm = jc
		goto b6
	}
	Cg = Cc
	Ch = Ce
	Ci = Cd
	je = jc
	goto b5
b8:
	Cq = bk + o<<2 - 4
	IV = *(*int32)(unsafe.Add(a, uint32(Cq)))
	Cr = -1
	*(*int32)(unsafe.Add(a, uint32(Cq))) = IV & int32(int64(Cr<<(uint(aJ)%32))^int64(Cr))
	goto b9
ca:
	m.StepsLeft = b - 1
	IW = Fn21676(m, e, bk, o, aC, c)
	a = m.M
	b = m.StepsLeft
	IX = m.ExcPending
	if IX != 0 {
		goto a
	}
	goto cb
cc:
	am = 0
	goto P
cd:
	d6 = d
	d7 = e
	d8 = d
	Ct = c & -2
	Cu = Cs
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(d8)))
	I0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	jf = Cv + I0
	Cw = Cu + jf
	*(*int32)(unsafe.Add(a, uint32(d6))) = Cw
	jg = 4
	Cx = *(*int32)(unsafe.Add(a, uint32(d8+jg)))
	I1 = *(*int32)(unsafe.Add(a, uint32(d7+jg)))
	jh = Cx + I1
	Cy = jh + (base.B2i32(uint32(jf) < uint32(Cv)) | base.B2i32(uint32(Cw) < uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(d6+jg))) = Cy
	ji = base.B2i32(uint32(jh) < uint32(Cx)) | base.B2i32(uint32(Cy) < uint32(jh))
	jj = 8
	Cz = d6 + jj
	CA = d8 + jj
	CB = d7 + jj
	CC = Ct - 2
	if CC != 0 {
		d6 = Cz
		d7 = CB
		d8 = CA
		Ct = CC
		Cu = ji
		goto jh
	}
	if c&1 == 0 {
		CJ = ji
		goto cf
	}
	CD = Cz
	CE = CB
	CF = CA
	CG = ji
	goto ce
cg:
	CK = c
	goto ch
cj:
	CP = jn
	ea = d + am<<2
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(ea+aK)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = I4
	CQ = CP - 1
	if CQ != 0 {
		CP = CQ
		ea = ea + 4
		goto ji
	}
	jo = am + jn
	goto ck
cm:
	CW = n
	goto cn
cp:
	u = eb
	goto cq
cr:
	ec = d
	ed = aE
	ee = d
	C1 = u & -2
	jr = C0
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	C3 = *(*int32)(unsafe.Add(a, uint32(ee)))
	C4 = C2 - C3
	*(*int32)(unsafe.Add(a, uint32(ec))) = C4 - jr
	js = 4
	C5 = *(*int32)(unsafe.Add(a, uint32(ed+js)))
	C6 = *(*int32)(unsafe.Add(a, uint32(ee+js)))
	C7 = C5 - C6
	C8 = base.B2i32(uint32(C2) < uint32(C3)) | base.B2i32(uint32(C4) < uint32(jr))
	*(*int32)(unsafe.Add(a, uint32(ec+js))) = C7 - C8
	jt = base.B2i32(uint32(C5) < uint32(C6)) | base.B2i32(uint32(C7) < uint32(C8))
	ju = 8
	C9 = ec + ju
	Da = ee + ju
	Db = ed + ju
	Dc = C1 - 2
	if Dc != 0 {
		ec = C9
		ed = Db
		ee = Da
		C1 = Dc
		jr = jt
		goto jj
	}
	if u&1 == 0 {
		Dj = jt
		goto ct
	}
	Dd = C9
	De = Db
	Df = Da
	jv = jt
	goto cs
cu:
	if g < u {
		goto jk
	}
	Dk = g
jl:
	Dl = u << 2
	jw = d + Dl
	jx = u
	jy = Dl + aE
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Dk == jx {
		goto t
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(jy)))
	Dn = 1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Dm - Dn
	Do = 4
	Dp = jx + Dn
	if Dm == 0 {
		jw = jw + Do
		jx = Dp
		jy = jy + Do
		goto jm
	}
	at = Dp
	goto cv
jk:
	Dk = u
	goto jl
cw:
	Dr = at << 2
	jB = aE + Dr
	jC = Dr + d
	Ds = jA
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = Ja
	Dt = 4
	Du = Ds - 1
	if Du != 0 {
		jB = jB + Dt
		jC = jC + Dt
		Ds = Du
		goto jn
	}
	jD = at + jA
	goto cx
cz:
	DC = n
	goto cA
cC:
	v = l0
	t = eh
	x = d
	y = h
	goto b
au:
	m.StepsLeft = b - 1
	Jh = Fn21644(m, v, t)
	a = m.M
	b = m.StepsLeft
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	goto av
aw:
	jI = *(*int32)(unsafe.Add(a, uint32(x)))
	jJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ei = t - 1
	if ei == 0 {
		jO = jI
		jP = jJ
		goto ag
	}
	DH = ei & 7
	if DH != 0 {
		goto jo
	}
	jM = jI
	DS = x
	ej = jJ
	DT = ei
jp:
	if uint32(t-2) < 7 {
		jO = jM
		jP = ej
		goto ag
	}
	ek = 0
	DU = jM
	DV = DT
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = ek + ej
	*(*int32)(unsafe.Add(a, uint32(an))) = DU
	DW = 4
	ao = ek + DS
	Jj = *(*int32)(unsafe.Add(a, uint32(ao+DW)))
	*(*int32)(unsafe.Add(a, uint32(an+DW))) = Jj
	jN = 8
	Jk = *(*int32)(unsafe.Add(a, uint32(ao+jN)))
	*(*int32)(unsafe.Add(a, uint32(an+jN))) = Jk
	DX = 12
	Jl = *(*int32)(unsafe.Add(a, uint32(ao+DX)))
	*(*int32)(unsafe.Add(a, uint32(an+DX))) = Jl
	DY = 16
	Jm = *(*int32)(unsafe.Add(a, uint32(ao+DY)))
	*(*int32)(unsafe.Add(a, uint32(an+DY))) = Jm
	DZ = 20
	Jn = *(*int32)(unsafe.Add(a, uint32(ao+DZ)))
	*(*int32)(unsafe.Add(a, uint32(an+DZ))) = Jn
	D0 = 24
	Jo = *(*int32)(unsafe.Add(a, uint32(ao+D0)))
	*(*int32)(unsafe.Add(a, uint32(an+D0))) = Jo
	D1 = 28
	Jp = *(*int32)(unsafe.Add(a, uint32(ao+D1)))
	*(*int32)(unsafe.Add(a, uint32(an+D1))) = Jp
	D2 = 32
	D3 = ek + D2
	D4 = *(*int32)(unsafe.Add(a, uint32(ao+D2)))
	D5 = DV - jN
	if D5 != 0 {
		ek = D3
		DU = D4
		DV = D5
		goto jq
	}
	jO = D4
	jP = D3 + ej
ag:
	*(*int32)(unsafe.Add(a, uint32(jP))) = jO
	goto ax
jo:
	DI = DH
	DJ = jI
	DK = x
	jK = jJ
	DL = ei
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = DJ
	DM = 1
	DN = DL - DM
	DO = 4
	DP = jK + DO
	jL = DK + DO
	DQ = *(*int32)(unsafe.Add(a, uint32(jL)))
	DR = DI - DM
	if DR != 0 {
		DI = DR
		DJ = DQ
		DK = jL
		jK = DP
		DL = DN
		goto jr
	}
	jM = DQ
	DS = jL
	ej = DP
	DT = DN
	goto jp
}
func Fn22042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var gM, cQ, gN, gO, D, E, oA, cR, oB, gP, gQ, cS, cT, gR, gS, oC int32
	var oD, oE, oF, oG, oH, gT, gU, cU, bB, oI, aU, b, j, F, aV, d int32
	var f, gV, gW, gX, bC, oJ, cV, ad, y, oK, cW, aF, ae, G, oL, cX int32
	var oM, gY, gZ, cY, cZ, g0, g1, oN, oO, oP, oQ, oR, c0, g2, oS, c1 int32
	var g3, af, H, oT, c2, oU, g4, g5, c3, c4, g6, g7, oV, oW, oX, oY int32
	var oZ, c5, g8, g9, o0, c6, bD, o1, ag, I, o2, c7, o3, ha, hb, c8 int32
	var c9, hc, hd, o4, o5, o6, o7, o8, da, he, o9, db, hf, ah, J, pa int32
	var dc, pb, hg, hh, dd, de, hi, hj, pc, pd, pe, pf, pg, df, hk, ph int32
	var hl, dg, aW, pi, aG, pj, o, K, pk, dh, pl, hm, hn, di, dj, ho int32
	var hp, pm, pn, po, pp, pq, pr, hq, hr, dk, hs, bE, ps, aX, ht, hu int32
	var dl, pt, bF, dm, pu, hv, dn, hw, aH, hx, bG, pv, hy, hz, aY, q int32
	var pw, bH, do, dp, e, aZ, dq, px, hA, hB, py, hC, bI, dr, hD, hE int32
	var ds, hF, hG, pz, dt, du, hH, pA, hI, pB, hJ, a0, hK, bJ, pC, hL int32
	var hM, pD, hN, bK, dv, hO, hP, hQ, hR, dw, hS, pE, pF, bL, dx, dy int32
	var hT, bM, hU, L, pG, pH, pI, dz, hV, hW, dA, hX, ai, pJ, dB, dC int32
	var dD, pK, dE, dF, dG, dH, hY, dI, dJ, dK, hZ, dL, h0, h1, h2, bN int32
	var dM, h3, pL, pM, aj, N, pN, dN, pO, h4, h5, dO, dP, h6, h7, pP int32
	var pQ, pR, pS, pT, h8, dQ, pU, a1, pV, bO, h9, ia, ib, pW, dR, ic int32
	var id, pX, ie, pY, ig, a2, dS, ih, pZ, dT, dU, ii, ij, ik, p0, il int32
	var p1, im, bP, dV, p2, in, p3, p4, p5, bQ, io, ip, iq, p6, dW, ir int32
	var is, p7, it, p8, iu, a3, dX, iv, p9, dY, dZ, iw, ix, iy, qa, iz int32
	var qb, iA, bR, d0, qc, qd, bS, iB, iC, iD, qe, d1, iE, iF, qf, iG int32
	var qg, iH, a4, d2, iI, qh, d3, d4, iJ, iK, iL, qi, iM, qj, iN, bT int32
	var d5, qk, iO, d6, ql, bU, d7, qm, iP, d8, iQ, aI, iR, bV, qn, iS int32
	var iT, a5, iU, bW, qo, d9, ea, a6, eb, qp, iV, iW, qq, iX, bX, ec int32
	var iY, iZ, ed, i0, i1, qr, ee, ef, i2, qs, i3, qt, i4, a7, i5, bY int32
	var qu, i6, i7, qv, i8, bZ, eg, i9, ja, jb, jc, eh, jd, qw, ei, qx int32
	var je, jf, qy, b0, jg, jh, ji, qz, ej, jj, jk, qA, jl, qB, jm, a8 int32
	var ek, jn, qC, el, em, jo, jp, jq, qD, jr, qE, js, b1, en, qF, jt int32
	var ju, eo, qG, b2, qH, jv, qI, g, qJ, ep, aJ, qK, jw, eq, er, qL int32
	var es, aK, jx, et, qM, b3, qN, jy, qO, z, qP, eu, ev, a9, qQ, b4 int32
	var jz, ew, ex, qR, ey, ez, jA, jB, qS, jC, qT, jD, b5, eA, qU, qV int32
	var jE, aL, qW, b6, jF, jG, jH, qX, eB, jI, jJ, qY, jK, qZ, jL, ba int32
	var eC, jM, q0, eD, eE, jN, jO, jP, q1, jQ, q2, jR, b7, eF, q3, eG int32
	var q4, b8, jS, jT, jU, q5, eH, jV, jW, q6, jX, q7, jY, bb, eI, jZ int32
	var q8, eJ, eK, j0, j1, j2, q9, j3, ra, j4, b9, eL, rb, r, rc, eM int32
	var ak, rd, al, re, j5, rf, j6, rg, j7, rh, j8, ri, j9, rj, s, t int32
	var rk, eN, am, rl, an, rm, ka, rn, kb, ro, kc, rp, kd, rq, ke, rr int32
	var u, eO, rs, rt, v, ru, eP, ao, rv, ap, rw, kf, rx, kg, ry, kh int32
	var rz, ki, rA, kj, rB, p, kk, w, rC, eQ, aq, rD, ar, rE, kl, rF int32
	var km, rG, kn, rH, ko, rI, kp, rJ, x, rK, rL, rM, kq, k, rN, eR int32
	var O, kr, rO, P, rP, ks, rQ, kt, rR, ku, rS, kv, rT, kw, rU, kx int32
	var rV, i, rW, rX, ky, kz, kA, rY, rZ, kB, r0, r1, A, kC, r2, ca int32
	var r3, kD, eS, r4, cb, eT, r5, kE, eU, kF, aM, kG, cc, r6, kH, kI int32
	var bc, kJ, cd, r7, ce, bd, be, r8, kK, r9, kL, l, cf, sa, kM, eV int32
	var bf, aN, kN, eW, Q, sb, cg, kO, kP, kQ, sc, eX, kR, kS, sd, kT int32
	var se, kU, bg, eY, kV, sf, eZ, e0, kW, kX, kY, sg, kZ, sh, k0, ch int32
	var e1, si, sj, k1, sk, sl, ci, k2, e2, e3, sm, k3, e4, k4, aO, k5 int32
	var cj, sn, k6, k7, bh, k8, ck, so, e5, e6, sp, k9, e7, sq, as, R int32
	var sr, e8, ss, la, lb, e9, fa, lc, ld, st, su, sv, sw, sx, fb, le int32
	var sy, fc, lf, at, sz, sA, sB, fd, fe, sC, lg, sD, sE, sF, sG, lh int32
	var li, ff, sH, cl, sI, lj, sJ, fg, sK, fh, cm, sL, cn, lk, ll, lm int32
	var sM, fi, ln, lo, sN, lp, sO, lq, bi, fj, lr, sP, fk, fl, ls, lt int32
	var lu, lv, sQ, lw, sR, lx, co, fm, sS, ly, bj, lz, aP, fn, sT, lA int32
	var lB, sU, lC, cp, fo, lD, lE, fp, lF, lG, sV, fq, fr, lH, sW, lI int32
	var sX, lJ, bk, lK, cq, sY, lL, lM, sZ, lN, cr, fs, lO, lP, lQ, lR int32
	var ft, lS, s0, cs, au, s1, ct, lT, lU, lV, s2, fu, lW, lX, s3, lY int32
	var s4, lZ, bl, fv, l7, s5, fw, fx, l8, l9, ma, s6, mb, s7, mc, cu int32
	var fy, s8, fz, s9, ta, tb, md, h, fA, tc, cv, td, B, me, cw, mf int32
	var te, fB, C, av, mg, S, mh, aw, mi, aQ, tf, mj, mk, ml, bm, mm int32
	var fC, tg, mn, fD, th, mo, cx, mp, mq, fE, mr, ti, fF, ms, mt, mu int32
	var fG, cy, mv, tj, mw, mx, cz, fH, tk, cA, my, mz, mA, tl, fI, mB int32
	var mC, tm, mD, tn, mE, bn, fJ, mF, to, fK, fL, mG, mH, mI, mJ, tp int32
	var mK, tq, mL, cB, fM, tr, mM, ts, cC, mN, mO, mP, tt, fN, mQ, mR int32
	var tu, mS, tv, mT, bo, fO, mU, tw, fP, fQ, mV, mW, mX, mY, tx, mZ int32
	var ty, m0, cD, fR, tz, tA, ax, T, tB, fS, tC, m1, m2, fT, fU, m3 int32
	var m4, tD, tE, tF, tG, tH, m5, fV, tI, bp, m6, tJ, tK, ay, az, aR int32
	var aA, fW, m7, tL, fX, bq, fY, tM, m8, m9, tN, na, cE, fZ, nb, nc int32
	var f0, nd, ne, tO, f1, f2, nf, tP, ng, tQ, nh, br, ni, cF, tR, nj int32
	var nk, tS, nl, cG, f3, nm, nn, no, np, f4, nq, tT, bs, bt, aS, U int32
	var nr, V, tU, tV, f5, tW, ns, nt, f6, f7, nu, nv, tX, tY, tZ, t0 int32
	var t1, t2, f8, nw, nx, bu, n, ny, W, nz, X, t3, f9, t4, nA, nB int32
	var ga, gb, nC, nD, t5, t6, t7, t8, t9, ua, gc, nE, nF, bv, ub, uc int32
	var ud, nG, ue, nH, nI, uf, cH, ug, cI, nJ, gd, ge, uh, gf, gg, nK int32
	var nL, ui, nM, uj, nN, cJ, gh, uk, nO, bw, gi, cK, nP, ul, nQ, nR int32
	var nS, gj, nT, nU, nV, bx, nW, gk, um, nX, gl, un, nY, cL, nZ, n0 int32
	var gm, n1, uo, gn, n2, n3, n4, gp, cM, n5, up, n6, n7, cN, cO, aB int32
	var uq, gq, n8, ur, n9, us, ut, aC, Y, uu, gr, uv, oa, ob, gs, gt int32
	var oc, od, uw, ux, uy, uz, uA, gu, oe, uB, gv, of, uC, aD, Z, uD int32
	var gw, uE, og, oh, gx, gy, oi, oj, uF, uG, uH, uI, uJ, gz, ok, uK int32
	var gA, uL, ol, cP, uM, aE, aa, uN, gB, uO, om, on, gC, gD, oo, op int32
	var uP, uQ, uR, uS, uT, gE, oq, uU, gF, uV, uW, gG, ab, gH, ac, uX int32
	var gI, uY, or, os, gJ, gK, ot, ou, uZ, u0, u1, u2, u3, u4, gL, ov int32
	var ow, by, ox, bz, oy, u5, aT, oz, u6, bA int32
	gM = l2
	cQ = l3
	gN = 0
	gO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if gN < gO {
		bA = gN
		goto m
	}
	if 1024 <= cQ {
		goto aY
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	oA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if D < oA {
		goto aZ
	}
	if D <= 0 {
		goto K
	}
	m.StepsLeft = c - 1
	cR = Fn21879(m, D<<5)
	a = m.M
	c = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if cR == 0 {
		goto K
	}
	gP = *(*int32)(unsafe.Add(a, uint32(E)))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if D < gQ {
		goto a0
	}
	cS = gQ
a1:
	cT = D << 1
	if cS < cT {
		goto a2
	}
	gR = cT
a3:
	gS = gR << 4
	if gS != 0 {
		goto a4
	}
a5:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if oC != 0 {
		goto a6
	}
a7:
	oE = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(oE)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	oF = *(*int32)(unsafe.Add(a, uint32(l6)))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gT = oF
	gU = oG
	cU = oH
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cU + 1
	bB = 0
	oI = *(*int32)(unsafe.Add(a, uint32(gU)))
	aU = oI + cU<<4
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bB
	*(*uint16)(unsafe.Add(a, uint32(aU)+10)) = uint16(cQ)
	*(*uint16)(unsafe.Add(a, uint32(aU)+8)) = uint16(gM)
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB
	if bB < gT {
		bA = bB
		goto m
	}
	b = l0
	j = l1 + gM
	F = cQ
	aV = l4
	d = l5
	f = l6
	gV = D
	gW = base.B2i32(l4 == 3) | base.B2i32(l4 == 5)
	gX = l0 + 14
	bC = l0 + 8
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cV = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cV < 0 {
		goto ba
	}
	ad = cV >> 5
bb:
	if j < ad {
		goto bc
	}
	if F <= 0 {
		goto bd
	}
	if base.B2i32(F != 1)|base.B2i32(aV != 2) == 0 {
		goto be
	}
bf:
	cH = 0
	ug = m.G0
	cI = ug - 16
	m.G0 = cI
	if d != 0 {
		goto bg
	}
bh:
	m.G0 = cI + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	m.StepsLeft = c
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	m.StepsLeft = c
	return 0
m:
	m.StepsLeft = c
	return bA
aY:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8
	m.StepsLeft = c
	return 0
aZ:
	gT = gO
	gU = E
	cU = D
	goto a8
a:
	m.StepsLeft = c
	return 0
a0:
	cS = D
	goto a1
a2:
	gR = cS
	goto a3
a4:
	base.MemoryCopy(m, cR, gP, gS)
	goto a5
a6:
	m.StepsLeft = c - 1
	Fn21881(m, gP)
	a = m.M
	c = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto a7
bi:
	bA = oz
	goto m
j:
	oz = 0
	u6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if u6 <= oz {
		j = aT
		goto a9
	}
	goto bi
L:
	u5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u5)
	aT = ad
	goto j
M:
	if aV == 2 {
		goto bj
	}
	oy = y
bk:
	m.StepsLeft = c
	return oy
n:
	aT = bz
	goto j
N:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(gH+gV<<4)+12)) = ac
	uX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uX <= ac {
		goto bl
	}
	gL = ac
	ov = gH
bm:
	ow = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gL + ow
	by = ov + gL<<4
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ox
	*(*uint16)(unsafe.Add(a, uint32(by)+10)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(by)+8)) = uint16(ox)
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(by))) = ow
bn:
	bA = j
	goto m
O:
	bw = y
	gi = nO
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if gi == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	gG = bw
Q:
	bw = gG
	gi = 0
	goto P
R:
	nO = 1
	goto O
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto M
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto L
ba:
	ad = oJ
	goto bb
bc:
	y = j + 1
	if uint32(ad) <= uint32(j) {
		bz = y
		goto n
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cV&2 != 0 {
		goto bp
	}
	cW = oK
bq:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(cW+j<<1))))
	if aF == 39 {
		goto br
	}
	hf = 0
	if base.B2i32(gW == hf)|base.B2i32(aF != 35) == hf {
		goto bs
	}
	if aF == 123 {
		goto bt
	}
	ny = 0
	if base.B2i32(aF == 125)&base.B2i32(ny < F)|base.B2i32(aV == 2)&base.B2i32(aF == 124) == ny {
		bz = y
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nz = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(nz+gV<<4)+12)) = X
	t3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if t3 <= X {
		goto bu
	}
	gc = X
	nE = nz
bv:
	nF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gc + nF
	bv = nE + gc<<4
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bv)+10)) = uint16(F)
	ub = base.B2i32(aV != 2) | base.B2i32(aF != 125)
	*(*uint16)(unsafe.Add(a, uint32(bv)+8)) = uint16(ub)
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(bv))) = nF
	goto M
bw:
	m.StepsLeft = c - 1
	Fn22047(m, b, 3, y, 0, 39, f)
	a = m.M
	c = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	ud = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(ud)
	bz = y
	goto n
bp:
	cW = gX
	goto bq
br:
	if y == ad {
		goto bx
	}
	if uint32(ad) <= uint32(y) {
		bD = 65535
		goto U
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(cW+y<<1))))
	if g3 != 39 {
		bD = g3
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if oT <= af {
		goto by
	}
	c5 = af
	g8 = H
bz:
	g9 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 1
	o0 = *(*int32)(unsafe.Add(a, uint32(g8)))
	c6 = o0 + c5<<4
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c6))) = g9
	aT = j + g9
	goto j
bx:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if oL <= ae {
		goto bA
	}
	c0 = ae
	g2 = G
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0 + 1
	oS = *(*int32)(unsafe.Add(a, uint32(g2)))
	c1 = oS + c0<<4
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c1))) = 3
	goto L
bA:
	if ae <= 0 {
		goto T
	}
	m.StepsLeft = c - 1
	cX = Fn21879(m, ae<<5)
	a = m.M
	c = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if cX == 0 {
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(G)))
	gZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ae < gZ {
		goto bC
	}
	cY = gZ
bD:
	cZ = ae << 1
	if cY < cZ {
		goto bE
	}
	g0 = cZ
bF:
	g1 = g0 << 4
	if g1 != 0 {
		goto bG
	}
bH:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if oN != 0 {
		goto bI
	}
bJ:
	oP = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(oP)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c0 = oR
	g2 = oQ
	goto bB
bC:
	cY = ae
	goto bD
bE:
	g0 = cY
	goto bF
bG:
	base.MemoryCopy(m, cX, gY, g1)
	goto bH
bI:
	m.StepsLeft = c - 1
	Fn21881(m, gY)
	a = m.M
	c = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	goto bJ
U:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o1 == 1 {
		goto x
	}
	switch bD - 123 {
	case 0, 2:
		goto x
	default:
	}
	if base.B2i32(aV == 2)&base.B2i32(bD == 124) != 0 {
		goto x
	}
	if gW&base.B2i32(bD == 35) == 0 {
		goto bw
	}
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if o2 <= ag {
		goto bK
	}
	da = ag
	he = I
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(he)))
	db = o9 + da<<4
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	nO = 0
	goto O
by:
	if af <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	c2 = Fn21879(m, af<<5)
	a = m.M
	c = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if c2 == 0 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(H)))
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if af < g5 {
		goto bM
	}
	c3 = g5
bN:
	c4 = af << 1
	if c3 < c4 {
		goto bO
	}
	g6 = c4
bP:
	g7 = g6 << 4
	if g7 != 0 {
		goto bQ
	}
bR:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if oV != 0 {
		goto bS
	}
bT:
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(oX)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	oY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c5 = oZ
	g8 = oY
	goto bz
bM:
	c3 = af
	goto bN
bO:
	g6 = c3
	goto bP
bQ:
	base.MemoryCopy(m, c2, g4, g7)
	goto bR
bS:
	m.StepsLeft = c - 1
	Fn21881(m, g4)
	a = m.M
	c = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto bT
bK:
	if ag <= 0 {
		goto R
	}
	m.StepsLeft = c - 1
	c7 = Fn21879(m, ag<<5)
	a = m.M
	c = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	if c7 == 0 {
		goto R
	}
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	hb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ag < hb {
		goto bU
	}
	c8 = hb
bV:
	c9 = ag << 1
	if c8 < c9 {
		goto bW
	}
	hc = c9
bX:
	hd = hc << 4
	if hd != 0 {
		goto bY
	}
bZ:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if o4 != 0 {
		goto b0
	}
b1:
	o6 = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(o6)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	da = o8
	he = o7
	goto bL
bU:
	c8 = ag
	goto bV
bW:
	hc = c8
	goto bX
bY:
	base.MemoryCopy(m, c7, ha, hd)
	goto bZ
b0:
	m.StepsLeft = c - 1
	Fn21881(m, ha)
	a = m.M
	c = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto b1
bs:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if pa <= ah {
		goto b2
	}
	df = ah
	hk = J
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + 1
	ph = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = 4
	dg = ph + df<<(uint(hl)%32)
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(dg))) = hl
	bz = y
	goto n
b2:
	if ah <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	dc = Fn21879(m, ah<<5)
	a = m.M
	c = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if dc == 0 {
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(J)))
	hh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ah < hh {
		goto b4
	}
	dd = hh
b5:
	de = ah << 1
	if dd < de {
		goto b6
	}
	hi = de
b7:
	hj = hi << 4
	if hj != 0 {
		goto b8
	}
b9:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pc != 0 {
		goto ca
	}
cb:
	pe = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(pe)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	pf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	df = pg
	hk = pf
	goto b3
b4:
	dd = ah
	goto b5
b6:
	hi = dd
	goto b7
b8:
	base.MemoryCopy(m, dc, hg, hj)
	goto b9
ca:
	m.StepsLeft = c - 1
	Fn21881(m, hg)
	a = m.M
	c = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto cb
bt:
	aW = 0
	pi = m.G0
	aG = pi - 16
	m.G0 = aG
	pj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW < pj {
		n = aW
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if o < pk {
		goto cc
	}
	if o <= 0 {
		goto V
	}
	m.StepsLeft = c - 1
	dh = Fn21879(m, o<<5)
	a = m.M
	c = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if dh == 0 {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(K)))
	hn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if o < hn {
		goto cd
	}
	di = hn
ce:
	dj = o << 1
	if di < dj {
		goto cf
	}
	ho = dj
cg:
	hp = ho << 4
	if hp != 0 {
		goto ch
	}
ci:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if pm != 0 {
		goto cj
	}
ck:
	po = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(po)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	pp = *(*int32)(unsafe.Add(a, uint32(f)))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hq = pq
	hr = base.B2i32(pp <= 0)
	dk = pr
cl:
	hs = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk + hs
	bE = 0
	ps = *(*int32)(unsafe.Add(a, uint32(hq)))
	aX = ps + dk<<4
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bE
	*(*uint16)(unsafe.Add(a, uint32(aX)+10)) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(aX)+8)) = uint16(hs)
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aX))) = 5
	if hr == bE {
		n = bE
		goto b
	}
	ht = j + 1
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	dl = base.I32_extend16_s(hu)
	if hu&17 != 0 {
		bF = 0
		goto W
	}
	if dl&2 != 0 {
		bF = b + 14
		goto W
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = pt
W:
	dm = bF + ht<<1
	pu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dl < 0 {
		goto cm
	}
	hv = dl >> 5
cn:
	dn = hv - ht
	if dn <= 0 {
		aY = dm
		goto q
	}
	hw = 1
	aH = dm
	hx = dn + hw
co:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if 256 <= uint32(bG) {
		goto cp
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[32]))))
	if pv&4 == 0 {
		aY = aH
		goto q
	}
cq:
	hy = 1
	hz = hx - hy
	if hy < hz {
		aH = aH + 2
		hx = hz
		goto co
	}
	aY = dm + dn<<(uint(hw)%32)
q:
	q = b + 8
	pw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if bH < 0 {
		goto cr
	}
	do = bH >> 5
cs:
	dp = aY - bF
	e = dp >> 1
	if do == e {
		goto ct
	}
	if bH&17 != 0 {
		bL = 0
		goto X
	}
	if bH&2 != 0 {
		bL = b + 14
		goto X
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = pF
X:
	dx = dp + bL
	dy = do - e
	if dy <= 0 {
		dA = dx
		goto Y
	}
	hT = 1
	bM = dx
	hU = dy + hT
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if uint32(L) <= 255 {
		goto cv
	}
	if uint32(L) < 8206 {
		goto Z
	}
	if uint32(L) <= 12336 {
		goto cw
	}
	if 264 < uint32((L+706)&65535) {
		goto Z
	}
	dz = base.B2i32(uint32((L+443)&65535) < 65275)
aa:
	if dz != 0 {
		dA = bM
		goto Y
	}
Z:
	hV = 1
	hW = hU - hV
	if hV < hW {
		bM = bM + 2
		hU = hW
		goto cu
	}
	dA = dx + dy<<(uint(hT)%32)
Y:
	hX = dA - bL
	ai = hX >> 1
	if ai <= e {
		goto y
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dB < 0 {
		goto cx
	}
	dC = dB >> 5
cy:
	if uint32(dC) <= uint32(e) {
		goto o
	}
	dD = e + 1
	pK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dB&2 != 0 {
		goto cz
	}
	dE = pK
cA:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dp+dE))))
	if dF == 48 {
		goto cB
	}
	if 8 < uint32((dF-49)&65535) {
		goto o
	}
	dG = dF - 48
	dH = 0
cC:
	if dD < ai {
		goto cD
	}
	h2 = dH
	bN = dG
cE:
	if h2&255 != 0 {
		goto y
	}
	if bN < 0 {
		goto cF
	}
	dM = bN
cG:
	h3 = ai - e
	if base.B2i32(65535 < h3)|base.B2i32(32767 < uint32(dM)) == 0 {
		goto cH
	}
	pV = m.G0
	bO = pV - 16
	m.G0 = bO
	if d != 0 {
		goto cI
	}
cJ:
	m.G0 = bO + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	n = 0
b:
	m.G0 = aG + 16
	aT = n
	goto j
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nr = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(nr+o<<4)+12)) = V
	tU = *(*int32)(unsafe.Add(a, uint32(f)))
	if tU <= 0 {
		goto cK
	}
ab:
	n = aS + 1
	goto b
z:
	m.StepsLeft = c - 1
	Fn22047(m, b, 9, g, eG, 0, f)
	a = m.M
	c = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	if aL == 125 {
		goto cL
	}
	md = 1
	h = z + md
	fA = 0
	tc = m.G0
	cv = tc - 16
	m.G0 = cv
	td = *(*int32)(unsafe.Add(a, uint32(f)))
	if fA < td {
		bs = fA
		goto r
	}
	B = b + 8
	me = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	mf = cw >> 5
	te = base.B2i32(cw < 0)
	if cw < 0 {
		goto cM
	}
	fB = mf
cN:
	if h < fB {
		goto cO
	}
cP:
	if d != 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
ac:
	bs = 0
r:
	m.G0 = cv + 16
	bt = md
	aS = bs
	goto p
ad:
	m.StepsLeft = c - 1
	s9 = Fn22051(m, b, fz, z+1, F, d, f)
	a = m.M
	c = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	bt = fz
	aS = s9
	goto p
A:
	s1 = m.G0
	ct = s1 - 16
	m.G0 = ct
	if d != 0 {
		goto cS
	}
cT:
	m.G0 = ct + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	n = aW
	goto b
cc:
	hq = K
	hr = 1
	dk = o
	goto cl
cd:
	di = o
	goto ce
cf:
	ho = di
	goto cg
ch:
	base.MemoryCopy(m, dh, hm, hp)
	goto ci
cj:
	m.StepsLeft = c - 1
	Fn21881(m, hm)
	a = m.M
	c = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto ck
cm:
	hv = pu
	goto cn
cp:
	if uint32((bG-8234)&65535) < 65508 {
		aY = aH
		goto q
	}
	if 24 <= uint32((bG-8208)&65535) {
		goto cq
	}
	aY = aH
	goto q
cr:
	do = pw
	goto cs
ct:
	if d != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	n = 0
	goto b
cU:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
	dq = d + 8
	px = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if hA&2 != 0 {
		goto cW
	}
	hB = px
cX:
	py = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hC = base.I32_extend16_s(hA)
	if hC < 0 {
		goto cY
	}
	bI = hC >> 5
cZ:
	if aZ < bI {
		goto c0
	}
	dr = bI
c1:
	hD = hB + dr<<1
	if dq == hD {
		goto B
	}
	hE = bI - dr
	if aZ < hE {
		goto c2
	}
	ds = hE
c3:
	if ds <= 0 {
		goto B
	}
	hF = ds << 1
	if hF == 0 {
		goto B
	}
	base.MemoryCopy(m, dq, hD, hF)
B:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dq
	hG = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(hG)
	pz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dt < hG {
		goto c4
	}
	du = dt >> 5
c5:
	if 16 <= du {
		goto c6
	}
	a0 = du
c7:
	hK = 0
	bJ = d + 40
	pC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if hL&2 != 0 {
		goto c8
	}
	hM = pC
c9:
	pD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hN = base.I32_extend16_s(hL)
	if hN < 0 {
		goto da
	}
	bK = hN >> 5
db:
	if hK < bK {
		goto dc
	}
	dv = bK
dd:
	hO = hM + dv<<1
	if bJ == hO {
		goto C
	}
	hP = bK - dv
	if a0 < hP {
		goto de
	}
	hQ = hP
df:
	hR = 0
	if hR <= a0 {
		goto dg
	}
	dw = hR
dh:
	if dw <= 0 {
		goto C
	}
	hS = dw << 1
	if hS == 0 {
		goto C
	}
	base.MemoryCopy(m, bJ, hO, hS)
C:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ
	pE = 0
	*(*uint16)(unsafe.Add(a, uint32(bJ+a0<<1))) = uint16(pE)
	goto cV
cW:
	hB = b + 14
	goto cX
cY:
	bI = py
	goto cZ
c0:
	dr = aZ
	goto c1
c2:
	ds = aZ
	goto c3
c4:
	du = pz
	goto c5
c6:
	hH = 14
	pA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dt&2 != 0 {
		goto di
	}
	hI = pA
dj:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(hI)+28)))
	if pB&64512 == 55296 {
		goto dk
	}
	hJ = 15
dl:
	a0 = hJ
	goto c7
di:
	hI = b + hH
	goto dj
dk:
	hJ = hH
	goto dl
c8:
	hM = b + 14
	goto c9
da:
	bK = pD
	goto db
dc:
	dv = hK
	goto dd
de:
	hQ = a0
	goto df
dg:
	dw = hQ
	goto dh
s:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	d6 = base.I32_extend16_s(iO)
	if iO&17 != 0 {
		bU = 0
		goto ae
	}
	if d6&2 != 0 {
		bU = b + 14
		goto ae
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bU = ql
ae:
	d7 = hX + bU
	qm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d6 < 0 {
		goto dm
	}
	iP = d6 >> 5
dn:
	d8 = iP - ai
	if d8 <= 0 {
		a5 = d7
		goto t
	}
	iQ = 1
	aI = d7
	iR = d8 + iQ
do:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if 256 <= uint32(bV) {
		goto dp
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[32]))))
	if qn&4 == 0 {
		a5 = aI
		goto t
	}
dq:
	iS = 1
	iT = iR - iS
	if iS < iT {
		aI = aI + 2
		iR = iT
		goto do
	}
	a5 = d7 + d8<<(uint(iQ)%32)
t:
	iU = a5 - bU
	bW = iU >> 1
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d9 < 0 {
		goto dr
	}
	ea = d9 >> 5
ds:
	if bW == ea {
		goto dt
	}
	if uint32(ea) <= uint32(bW) {
		goto af
	}
	ei = b + 14
	qx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d9&2 != 0 {
		goto du
	}
	je = qx
dv:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(je+iU))))
	if jf == 44 {
		goto dw
	}
	if jf != 125 {
		goto af
	}
	bt = 0
	aS = bW
	goto p
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto s
y:
	qd = m.G0
	bS = qd - 16
	m.G0 = bS
	if d != 0 {
		goto dx
	}
dy:
	m.G0 = bS + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
cv:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[32]))))
	dz = pG & 1
	goto aa
cw:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+-8192)>>5))+uint32(_consts[33]))))
	pI = *(*int32)(unsafe.Add(a, uint32(pH<<2)+uint32(_consts[34])))
	dz = int32(uint32(pI)>>(uint(L)%32)) & 1
	goto aa
o:
	in = ai - e
	if in <= 65535 {
		goto dz
	}
	p5 = m.G0
	bQ = p5 - 16
	m.G0 = bQ
	if d != 0 {
		goto dA
	}
dB:
	m.G0 = bQ + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	n = 0
	goto b
cx:
	dC = pJ
	goto cy
cF:
	if bN != -1 {
		goto y
	}
	goto o
cz:
	dE = b + 14
	goto cA
cB:
	if ai != dD {
		dG = aW
		dH = 1
		goto cC
	}
	dM = aW
	goto cG
cD:
	hY = dH
	dI = dD
	dJ = dG
	dK = e<<1 + dE + 2
dC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(dC) <= uint32(dI) {
		goto o
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if 9 < uint32((hZ-48)&65535) {
		goto o
	}
	if 214748363 < dJ {
		goto dD
	}
	dL = hY
dE:
	h0 = dJ*10 + hZ - 48
	h1 = dI + 1
	if ai != h1 {
		hY = dL
		dI = h1
		dJ = h0
		dK = dK + 2
		goto dC
	}
	h2 = dL
	bN = h0
	goto cE
dD:
	dL = 1
	goto dE
cH:
	pL = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(pL)
	pM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < pM {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if pN <= aj {
		goto dF
	}
	h8 = N
	dQ = aj
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ + 1
	pU = *(*int32)(unsafe.Add(a, uint32(h8)))
	a1 = pU + dQ<<4
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(a1)+10)) = uint16(dM)
	*(*uint16)(unsafe.Add(a, uint32(a1)+8)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a1))) = 7
	goto s
dF:
	if aj <= 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	dN = Fn21879(m, aj<<5)
	a = m.M
	c = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if dN == 0 {
		goto ag
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(N)))
	h5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aj < h5 {
		goto dH
	}
	dO = h5
dI:
	dP = aj << 1
	if dO < dP {
		goto dJ
	}
	h6 = dP
dK:
	h7 = h6 << 4
	if h7 != 0 {
		goto dL
	}
dM:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if pP != 0 {
		goto dN
	}
dO:
	pR = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(pR)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	pS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h8 = pT
	dQ = pS
	goto dG
dH:
	dO = aj
	goto dI
dJ:
	h6 = dO
	goto dK
dL:
	base.MemoryCopy(m, dN, h4, h7)
	goto dM
dN:
	m.StepsLeft = c - 1
	Fn21881(m, h4)
	a = m.M
	c = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto dO
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	h9 = b + 8
	if e < 16 {
		a2 = e
		goto ah
	}
	ia = 15
	ib = e - ia
	pW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dR < 0 {
		goto dP
	}
	ic = dR >> 5
dQ:
	if uint32(ic) <= uint32(ib) {
		a2 = ia
		goto ah
	}
	id = 14
	pX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR&2 != 0 {
		goto dR
	}
	ie = pX
dS:
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1+ie))))
	if pY&64512 == 56320 {
		goto dT
	}
	ig = 15
dU:
	a2 = ig
ah:
	dS = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, h9, e-a2, a2, dS)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dS
	ih = 0
	*(*uint16)(unsafe.Add(a, uint32(dS+a2<<1))) = uint16(ih)
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dT < ih {
		goto dV
	}
	dU = dT >> 5
dW:
	ii = dU - e
	if ii < 16 {
		bP = ii
		goto ai
	}
	ij = e + 14
	if uint32(dU) <= uint32(ij) {
		bP = 15
		goto ai
	}
	ik = 14
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dT&2 != 0 {
		goto dX
	}
	il = p0
dY:
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(ij<<1+il))))
	if p1&64512 == 55296 {
		goto dZ
	}
	im = 15
d0:
	bP = im
ai:
	dV = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, h9, e, bP, dV)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dV
	p2 = 0
	*(*uint16)(unsafe.Add(a, uint32(dV+bP<<1))) = uint16(p2)
	goto cJ
dP:
	ic = pW
	goto dQ
dR:
	ie = b + id
	goto dS
dT:
	ig = id
	goto dU
dV:
	dU = pZ
	goto dW
dX:
	il = b + ik
	goto dY
dZ:
	im = ik
	goto d0
dz:
	p3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(p3)
	m.StepsLeft = c - 1
	Fn22047(m, b, 8, e, in, 0, f)
	a = m.M
	c = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto s
dA:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	io = b + 8
	if e < 16 {
		a3 = e
		goto aj
	}
	ip = 15
	iq = e - ip
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dW < 0 {
		goto d1
	}
	ir = dW >> 5
d2:
	if uint32(ir) <= uint32(iq) {
		a3 = ip
		goto aj
	}
	is = 14
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dW&2 != 0 {
		goto d3
	}
	it = p7
d4:
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(iq<<1+it))))
	if p8&64512 == 56320 {
		goto d5
	}
	iu = 15
d6:
	a3 = iu
aj:
	dX = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, io, e-a3, a3, dX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = dX
	iv = 0
	*(*uint16)(unsafe.Add(a, uint32(dX+a3<<1))) = uint16(iv)
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dY < iv {
		goto d7
	}
	dZ = dY >> 5
d8:
	iw = dZ - e
	if iw < 16 {
		bR = iw
		goto ak
	}
	ix = e + 14
	if uint32(dZ) <= uint32(ix) {
		bR = 15
		goto ak
	}
	iy = 14
	qa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dY&2 != 0 {
		goto d9
	}
	iz = qa
ea:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(ix<<1+iz))))
	if qb&64512 == 55296 {
		goto eb
	}
	iA = 15
ec:
	bR = iA
ak:
	d0 = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, io, e, bR, d0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = d0
	qc = 0
	*(*uint16)(unsafe.Add(a, uint32(d0+bR<<1))) = uint16(qc)
	goto dB
d1:
	ir = p6
	goto d2
d3:
	it = b + is
	goto d4
d5:
	iu = is
	goto d6
d7:
	dZ = p9
	goto d8
d9:
	iz = b + iy
	goto ea
eb:
	iA = iy
	goto ec
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	iB = b + 8
	if e < 16 {
		a4 = e
		goto al
	}
	iC = 15
	iD = e - iC
	qe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d1 < 0 {
		goto ed
	}
	iE = d1 >> 5
ee:
	if uint32(iE) <= uint32(iD) {
		a4 = iC
		goto al
	}
	iF = 14
	qf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d1&2 != 0 {
		goto ef
	}
	iG = qf
eg:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(iD<<1+iG))))
	if qg&64512 == 56320 {
		goto eh
	}
	iH = 15
ei:
	a4 = iH
al:
	d2 = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, iB, e-a4, a4, d2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = d2
	iI = 0
	*(*uint16)(unsafe.Add(a, uint32(d2+a4<<1))) = uint16(iI)
	qh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d3 < iI {
		goto ej
	}
	d4 = d3 >> 5
ek:
	iJ = d4 - e
	if iJ < 16 {
		bT = iJ
		goto am
	}
	iK = e + 14
	if uint32(d4) <= uint32(iK) {
		bT = 15
		goto am
	}
	iL = 14
	qi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d3&2 != 0 {
		goto el
	}
	iM = qi
em:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<1+iM))))
	if qj&64512 == 55296 {
		goto en
	}
	iN = 15
eo:
	bT = iN
am:
	d5 = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, iB, e, bT, d5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = d5
	qk = 0
	*(*uint16)(unsafe.Add(a, uint32(d5+bT<<1))) = uint16(qk)
	goto dy
ed:
	iE = qe
	goto ee
ef:
	iG = b + iF
	goto eg
eh:
	iH = iF
	goto ei
ej:
	d4 = qh
	goto ek
el:
	iM = b + iL
	goto em
en:
	iN = iL
	goto eo
dm:
	iP = qm
	goto dn
dp:
	if uint32((bV-8234)&65535) < 65508 {
		a5 = aI
		goto t
	}
	if 24 <= uint32((bV-8208)&65535) {
		goto dq
	}
	a5 = aI
	goto t
dr:
	ea = qo
	goto ds
dt:
	if d != 0 {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	n = 0
	goto b
ep:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6
	eb = d + 8
	qp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if iV&2 != 0 {
		goto er
	}
	iW = qp
es:
	qq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	iX = base.I32_extend16_s(iV)
	if iX < 0 {
		goto et
	}
	bX = iX >> 5
eu:
	if a6 < bX {
		goto ev
	}
	ec = bX
ew:
	iY = iW + ec<<1
	if eb == iY {
		goto D
	}
	iZ = bX - ec
	if a6 < iZ {
		goto ex
	}
	ed = iZ
ey:
	if ed <= 0 {
		goto D
	}
	i0 = ed << 1
	if i0 == 0 {
		goto D
	}
	base.MemoryCopy(m, eb, iY, i0)
D:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eb
	i1 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i1)
	qr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ee < i1 {
		goto ez
	}
	ef = ee >> 5
eA:
	if 16 <= ef {
		goto eB
	}
	a7 = ef
eC:
	i5 = 0
	bY = d + 40
	qu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if i6&2 != 0 {
		goto eD
	}
	i7 = qu
eE:
	qv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i8 = base.I32_extend16_s(i6)
	if i8 < 0 {
		goto eF
	}
	bZ = i8 >> 5
eG:
	if i5 < bZ {
		goto eH
	}
	eg = bZ
eI:
	i9 = i7 + eg<<1
	if bY == i9 {
		goto E
	}
	ja = bZ - eg
	if a7 < ja {
		goto eJ
	}
	jb = ja
eK:
	jc = 0
	if jc <= a7 {
		goto eL
	}
	eh = jc
eM:
	if eh <= 0 {
		goto E
	}
	jd = eh << 1
	if jd == 0 {
		goto E
	}
	base.MemoryCopy(m, bY, i9, jd)
E:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bY
	qw = 0
	*(*uint16)(unsafe.Add(a, uint32(bY+a7<<1))) = uint16(qw)
	goto eq
er:
	iW = b + 14
	goto es
et:
	bX = qq
	goto eu
ev:
	ec = a6
	goto ew
ex:
	ed = a6
	goto ey
ez:
	ef = qr
	goto eA
eB:
	i2 = 14
	qs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ee&2 != 0 {
		goto eN
	}
	i3 = qs
eO:
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+28)))
	if qt&64512 == 55296 {
		goto eP
	}
	i4 = 15
eQ:
	a7 = i4
	goto eC
eN:
	i3 = b + i2
	goto eO
eP:
	i4 = i2
	goto eQ
eD:
	i7 = b + 14
	goto eE
eF:
	bZ = qv
	goto eG
eH:
	eg = i5
	goto eI
eJ:
	jb = a7
	goto eK
eL:
	eh = jb
	goto eM
dw:
	jt = bW + 1
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	eo = base.I32_extend16_s(ju)
	if ju&17 != 0 {
		b2 = 0
		goto an
	}
	if eo&2 != 0 {
		b2 = b + 14
		goto an
	}
	qG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b2 = qG
an:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eo < 0 {
		goto eR
	}
	jv = eo >> 5
eS:
	m.StepsLeft = c - 1
	qI = Fn22148(m, b2+jt<<1, jv-jt)
	a = m.M
	c = m.StepsLeft
	g = (qI - b2) >> 1
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ep < 0 {
		goto eT
	}
	aJ = ep >> 5
eU:
	if base.B2i32(aJ <= g)|base.B2i32(uint32(aJ) <= uint32(g)) != 0 {
		aK = g
		goto ao
	}
	qK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ep&2 != 0 {
		goto eV
	}
	jw = qK
eW:
	eq = g
	er = g<<1 + jw
eX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	if uint32((qL&65503-91)&65535) < 65510 {
		aK = eq
		goto ao
	}
	es = eq + 1
	if base.B2i32(es < aJ)&base.B2i32(uint32(es) < uint32(aJ)) != 0 {
		eq = es
		er = er + 2
		goto eX
	}
	aK = aJ
ao:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	et = base.I32_extend16_s(jx)
	if jx&17 != 0 {
		b3 = 0
		goto ap
	}
	if et&2 != 0 {
		b3 = b + 14
		goto ap
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = qM
ap:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if et < 0 {
		goto eY
	}
	jy = et >> 5
eZ:
	m.StepsLeft = c - 1
	qO = Fn22148(m, b3+aK<<1, jy-aK)
	a = m.M
	c = m.StepsLeft
	z = (qO - b3) >> 1
	qP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eu < 0 {
		goto e0
	}
	ev = eu >> 5
e1:
	if z == ev {
		goto e2
	}
	if base.B2i32(aK == g)|base.B2i32(uint32(ev) <= uint32(z)) == 0 {
		goto e3
	}
e4:
	qW = m.G0
	b6 = qW - 16
	m.G0 = b6
	if d != 0 {
		goto e5
	}
e6:
	m.G0 = b6 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
af:
	qy = m.G0
	b0 = qy - 16
	m.G0 = b0
	if d != 0 {
		goto e7
	}
e8:
	m.G0 = b0 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
du:
	je = ei
	goto dv
e7:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	jg = b + 8
	if e < 16 {
		a8 = e
		goto aq
	}
	jh = 15
	ji = e - jh
	qz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ej < 0 {
		goto e9
	}
	jj = ej >> 5
fa:
	if uint32(jj) <= uint32(ji) {
		a8 = jh
		goto aq
	}
	jk = 14
	qA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ej&2 != 0 {
		goto fb
	}
	jl = qA
fc:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1+jl))))
	if qB&64512 == 56320 {
		goto fd
	}
	jm = 15
fe:
	a8 = jm
aq:
	ek = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, jg, e-a8, a8, ek)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ek
	jn = 0
	*(*uint16)(unsafe.Add(a, uint32(ek+a8<<1))) = uint16(jn)
	qC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	el = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if el < jn {
		goto ff
	}
	em = el >> 5
fg:
	jo = em - e
	if jo < 16 {
		b1 = jo
		goto ar
	}
	jp = e + 14
	if uint32(em) <= uint32(jp) {
		b1 = 15
		goto ar
	}
	jq = 14
	qD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if el&2 != 0 {
		goto fh
	}
	jr = qD
fi:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(jp<<1+jr))))
	if qE&64512 == 55296 {
		goto fj
	}
	js = 15
fk:
	b1 = js
ar:
	en = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, jg, e, b1, en)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = en
	qF = 0
	*(*uint16)(unsafe.Add(a, uint32(en+b1<<1))) = uint16(qF)
	goto e8
e9:
	jj = qz
	goto fa
fb:
	jl = b + jk
	goto fc
fd:
	jm = jk
	goto fe
ff:
	em = qC
	goto fg
fh:
	jr = b + jq
	goto fi
fj:
	js = jq
	goto fk
eR:
	jv = qH
	goto eS
eT:
	aJ = qJ
	goto eU
eV:
	jw = ei
	goto eW
eY:
	jy = qN
	goto eZ
e0:
	ev = qP
	goto e1
e2:
	a9 = 0
	qQ = m.G0
	b4 = qQ - 16
	m.G0 = b4
	if d != 0 {
		goto fl
	}
fm:
	m.G0 = b4 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	n = a9
	goto b
fl:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	jz = b + 8
	ew = 0
	ex = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, jz, ew, a9, ex)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = ex
	*(*uint16)(unsafe.Add(a, uint32(ex))) = uint16(ew)
	qR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ey = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ey < ew {
		goto fn
	}
	ez = ey >> 5
fo:
	jA = ez - a9
	if jA < 16 {
		b5 = jA
		goto as
	}
	if uint32(ez) <= 14 {
		b5 = 15
		goto as
	}
	jB = 14
	qS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ey&2 != 0 {
		goto fp
	}
	jC = qS
fq:
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(28+jC))))
	if qT&64512 == 55296 {
		goto fr
	}
	jD = 15
fs:
	b5 = jD
as:
	eA = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, jz, a9, b5, eA)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = eA
	qU = 0
	*(*uint16)(unsafe.Add(a, uint32(eA+b5<<1))) = uint16(qU)
	goto fm
fn:
	ez = qR
	goto fo
fp:
	jC = b + jB
	goto fq
fr:
	jD = jB
	goto fs
ft:
	eG = aK - g
	if 65536 <= eG {
		goto fu
	}
	switch eG - 6 {
	case 0:
		goto fv
	default:
	case 7:
		goto fw
	}
fx:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = 1
	*(*uint16)(unsafe.Add(a, uint32(rL+o<<4)+10)) = uint16(rM)
	goto z
e3:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eu&2 != 0 {
		goto fy
	}
	jE = qV
fz:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+jE))))
	if base.B2i32(aL == 44)|base.B2i32(aL == 125) != 0 {
		goto ft
	}
	goto e4
fy:
	jE = ei
	goto fz
e5:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	jF = b + 8
	if e < 16 {
		ba = e
		goto at
	}
	jG = 15
	jH = e - jG
	qX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eB < 0 {
		goto fA
	}
	jI = eB >> 5
fB:
	if uint32(jI) <= uint32(jH) {
		ba = jG
		goto at
	}
	jJ = 14
	qY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eB&2 != 0 {
		goto fC
	}
	jK = qY
fD:
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(jH<<1+jK))))
	if qZ&64512 == 56320 {
		goto fE
	}
	jL = 15
fF:
	ba = jL
at:
	eC = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, jF, e-ba, ba, eC)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = eC
	jM = 0
	*(*uint16)(unsafe.Add(a, uint32(eC+ba<<1))) = uint16(jM)
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eD = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eD < jM {
		goto fG
	}
	eE = eD >> 5
fH:
	jN = eE - e
	if jN < 16 {
		b7 = jN
		goto au
	}
	jO = e + 14
	if uint32(eE) <= uint32(jO) {
		b7 = 15
		goto au
	}
	jP = 14
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eD&2 != 0 {
		goto fI
	}
	jQ = q1
fJ:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1+jQ))))
	if q2&64512 == 55296 {
		goto fK
	}
	jR = 15
fL:
	b7 = jR
au:
	eF = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, jF, e, b7, eF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = eF
	q3 = 0
	*(*uint16)(unsafe.Add(a, uint32(eF+b7<<1))) = uint16(q3)
	goto e6
fA:
	jI = qX
	goto fB
fC:
	jK = b + jJ
	goto fD
fE:
	jL = jJ
	goto fF
fG:
	eE = q0
	goto fH
fI:
	jQ = b + jP
	goto fJ
fK:
	jR = jP
	goto fL
fu:
	q4 = m.G0
	b8 = q4 - 16
	m.G0 = b8
	if d != 0 {
		goto fM
	}
fN:
	m.G0 = b8 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	n = 0
	goto b
fM:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	jS = b + 8
	if e < 16 {
		bb = e
		goto av
	}
	jT = 15
	jU = e - jT
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eH = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eH < 0 {
		goto fO
	}
	jV = eH >> 5
fP:
	if uint32(jV) <= uint32(jU) {
		bb = jT
		goto av
	}
	jW = 14
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eH&2 != 0 {
		goto fQ
	}
	jX = q6
fR:
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(jU<<1+jX))))
	if q7&64512 == 56320 {
		goto fS
	}
	jY = 15
fT:
	bb = jY
av:
	eI = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, jS, e-bb, bb, eI)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = eI
	jZ = 0
	*(*uint16)(unsafe.Add(a, uint32(eI+bb<<1))) = uint16(jZ)
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eJ < jZ {
		goto fU
	}
	eK = eJ >> 5
fV:
	j0 = eK - e
	if j0 < 16 {
		b9 = j0
		goto aw
	}
	j1 = e + 14
	if uint32(eK) <= uint32(j1) {
		b9 = 15
		goto aw
	}
	j2 = 14
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eJ&2 != 0 {
		goto fW
	}
	j3 = q9
fX:
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(j1<<1+j3))))
	if ra&64512 == 55296 {
		goto fY
	}
	j4 = 15
fZ:
	b9 = j4
aw:
	eL = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, jS, e, b9, eL)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = eL
	rb = 0
	*(*uint16)(unsafe.Add(a, uint32(eL+b9<<1))) = uint16(rb)
	goto fN
fO:
	jV = q5
	goto fP
fQ:
	jX = b + jW
	goto fR
fS:
	jY = jW
	goto fT
fU:
	eK = q8
	goto fV
fW:
	j3 = b + j2
	goto fX
fY:
	j4 = j2
	goto fZ
f0:
	kB = 2
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*uint16)(unsafe.Add(a, uint32(r1+o<<4)+10)) = uint16(kB)
	if aL == 125 {
		goto A
	}
	A = z + 1
	kC = 0
	r2 = m.G0
	ca = r2 - 16
	m.G0 = ca
	r3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if kC < r3 {
		au = kC
		goto k
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	eS = base.I32_extend16_s(kD)
	if kD&17 != 0 {
		cb = 0
		goto ax
	}
	if eS&2 != 0 {
		cb = b + 14
		goto ax
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cb = r4
ax:
	eT = cb + A<<1
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eS < 0 {
		goto f1
	}
	kE = eS >> 5
f2:
	eU = kE - A
	if eU <= 0 {
		bc = eT
		goto u
	}
	kF = 1
	aM = eT
	kG = eU + kF
f3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if 256 <= uint32(cc) {
		goto f4
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[32]))))
	if r6&4 == 0 {
		bc = aM
		goto u
	}
f5:
	kH = 1
	kI = kG - kH
	if kH < kI {
		aM = aM + 2
		kG = kI
		goto f3
	}
	bc = eT + eU<<(uint(kF)%32)
u:
	kJ = bc - cb
	cd = kJ >> 1
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ce < 0 {
		goto f6
	}
	bd = ce >> 5
f7:
	if cd == bd {
		goto ay
	}
	if uint32(bd) <= uint32(cd) {
		goto h
	}
	be = b + 14
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ce&2 != 0 {
		goto f8
	}
	kK = r8
f9:
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(kK+kJ))))
	if r9 == 125 {
		goto ay
	}
	if bd <= cd {
		goto h
	}
	kL = ce
	l = cd
	cf = bd
ga:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kL&2 != 0 {
		goto gb
	}
	kM = sa
gc:
	eV = l<<1 + kM
	bf = l
gd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	if uint32(aN) <= 47 {
		goto ge
	}
	if base.B2i32(aN == 69)|base.B2i32(uint32(aN) < 58)|base.B2i32(aN == 8734) != 0 {
		goto az
	}
	if aN != 101 {
		Q = bf
		goto F
	}
az:
	eW = bf + 1
	if base.B2i32(eW < cf)&base.B2i32(uint32(eW) < uint32(cf)) != 0 {
		eV = eV + 2
		bf = eW
		goto gd
	}
	Q = cf
F:
	if Q == l {
		goto h
	}
	if 65536 <= Q-l {
		goto gf
	}
	m.StepsLeft = c - 1
	Fn22049(m, b, l, Q, 1, d, f)
	a = m.M
	c = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	k1 = 0
	sk = *(*int32)(unsafe.Add(a, uint32(f)))
	if k1 < sk {
		au = k1
		goto k
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ci&2 != 0 {
		goto gg
	}
	k2 = sl
gh:
	if ci&17 != 0 {
		goto gi
	}
	e2 = k2
gj:
	e3 = e2 + Q<<1
	sm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ci < 0 {
		goto gk
	}
	k3 = ci >> 5
gl:
	e4 = k3 - Q
	if e4 <= 0 {
		bh = e3
		goto v
	}
	k4 = 1
	aO = e3
	k5 = e4 + k4
gm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if 256 <= uint32(cj) {
		goto gn
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[32]))))
	if sn&4 == 0 {
		bh = aO
		goto v
	}
gp:
	k6 = 1
	k7 = k5 - k6
	if k6 < k7 {
		aO = aO + 2
		k5 = k7
		goto gm
	}
	bh = e3 + e4<<(uint(k4)%32)
v:
	k8 = bh - e2
	ck = k8 >> 1
	so = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if e5 < 0 {
		goto gq
	}
	e6 = e5 >> 5
gr:
	if base.B2i32(ck == e6)|base.B2i32(uint32(e6) <= uint32(ck)) != 0 {
		goto h
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e5&2 != 0 {
		goto gs
	}
	k9 = sp
gt:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(k9+k8))))
	if base.B2i32(base.B2i32(e7 == 35)|base.B2i32(e7 == 60) == 0)&base.B2i32(e7 != 8804) != 0 {
		goto h
	}
	sq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < sq {
		goto aA
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if sr <= as {
		goto gu
	}
	fb = as
	le = R
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fb + 1
	sy = *(*int32)(unsafe.Add(a, uint32(le)))
	fc = sy + fb<<4
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(fc))) = 11
aA:
	lf = 0
	m.StepsLeft = c - 1
	at = Fn22042(m, b, ck+1, lf, F+1, 2, d, f)
	a = m.M
	c = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	sA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < sA {
		au = lf
		goto k
	}
	sB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fd < 0 {
		goto gw
	}
	fe = fd >> 5
gx:
	if fe == at {
		goto gy
	}
	if uint32(fe) <= uint32(at) {
		goto aB
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fd&2 != 0 {
		goto gz
	}
	lg = sC
gA:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1+lg))))
	if sD != 125 {
		goto aB
	}
	if 0 < F {
		goto gB
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	if sG != 0 {
		goto h
	}
	au = at
k:
	m.G0 = ca + 16
	bt = kB
	aS = au
	goto p
gC:
	kA = 3
	rY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*uint16)(unsafe.Add(a, uint32(rZ+o<<4)+10)) = uint16(kA)
	if aL != 125 {
		fz = kA
		goto ad
	}
	goto A
aC:
	if aL == 125 {
		goto A
	}
	fz = kz
	goto ad
gD:
	kq = 5
	k = 0
	rN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eR < k {
		goto gE
	}
	O = eR >> (uint(kq) % 32)
gF:
	kr = g + 6
	if uint32(O) <= uint32(kr) {
		i = k
		goto c
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eR&2 != 0 {
		goto gG
	}
	P = rO
gH:
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(P+kr<<1))))
	if rP&65503 != 79 {
		i = k
		goto c
	}
	ks = g + 7
	if uint32(O) <= uint32(ks) {
		i = k
		goto c
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(P+ks<<1))))
	if rQ&65503 != 82 {
		i = k
		goto c
	}
	kt = g + 8
	if uint32(O) <= uint32(kt) {
		i = k
		goto c
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(P+kt<<1))))
	if rR&65503 != 68 {
		i = k
		goto c
	}
	ku = g + 9
	if uint32(O) <= uint32(ku) {
		i = k
		goto c
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(P+ku<<1))))
	if rS&65503 != 73 {
		i = k
		goto c
	}
	kv = g + 10
	if uint32(O) <= uint32(kv) {
		i = k
		goto c
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(P+kv<<1))))
	if rT&65503 != 78 {
		i = k
		goto c
	}
	kw = g + 11
	if uint32(O) <= uint32(kw) {
		i = k
		goto c
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(P+kw<<1))))
	if rU&65503 != 65 {
		i = k
		goto c
	}
	kx = g + 12
	if uint32(O) <= uint32(kx) {
		i = k
		goto c
	}
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(P+kx<<1))))
	i = base.B2i32(rV&65503 == 76)
c:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	if i != 0 {
		goto gI
	}
	ky = 1
gJ:
	*(*uint16)(unsafe.Add(a, uint32(rX+o<<4)+10)) = uint16(ky)
	if i == 0 {
		goto z
	}
	kz = kq
	goto aC
fw:
	w = 0
	rC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eQ < w {
		goto gK
	}
	aq = eQ >> 5
gL:
	if uint32(aq) <= uint32(g) {
		x = w
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eQ&2 != 0 {
		goto gM
	}
	ar = rD
gN:
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(ar+g<<1))))
	if rE&65503 != 83 {
		x = w
		goto d
	}
	kl = g + 1
	if uint32(aq) <= uint32(kl) {
		x = w
		goto d
	}
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kl<<1))))
	if rF&65503 != 69 {
		x = w
		goto d
	}
	km = g + 2
	if uint32(aq) <= uint32(km) {
		x = w
		goto d
	}
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(ar+km<<1))))
	if rG&65503 != 76 {
		x = w
		goto d
	}
	kn = g + 3
	if uint32(aq) <= uint32(kn) {
		x = w
		goto d
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kn<<1))))
	if rH&65503 != 69 {
		x = w
		goto d
	}
	ko = g + 4
	if uint32(aq) <= uint32(ko) {
		x = w
		goto d
	}
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(ar+ko<<1))))
	if rI&65503 != 67 {
		x = w
		goto d
	}
	kp = g + 5
	if uint32(aq) <= uint32(kp) {
		x = w
		goto d
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kp<<1))))
	x = base.B2i32(rJ&65503 == 84)
d:
	if x != 0 {
		goto gD
	}
	goto fx
fv:
	r = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eM < r {
		goto gO
	}
	ak = eM >> 5
gP:
	if uint32(ak) <= uint32(g) {
		s = r
		goto e
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eM&2 != 0 {
		goto gQ
	}
	al = rd
gR:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(al+g<<1))))
	if re&65503 != 67 {
		s = r
		goto e
	}
	j5 = g + 1
	if uint32(ak) <= uint32(j5) {
		s = r
		goto e
	}
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(al+j5<<1))))
	if rf&65503 != 72 {
		s = r
		goto e
	}
	j6 = g + 2
	if uint32(ak) <= uint32(j6) {
		s = r
		goto e
	}
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(al+j6<<1))))
	if rg&65503 != 79 {
		s = r
		goto e
	}
	j7 = g + 3
	if uint32(ak) <= uint32(j7) {
		s = r
		goto e
	}
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(al+j7<<1))))
	if rh&65503 != 73 {
		s = r
		goto e
	}
	j8 = g + 4
	if uint32(ak) <= uint32(j8) {
		s = r
		goto e
	}
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(al+j8<<1))))
	if ri&65503 != 67 {
		s = r
		goto e
	}
	j9 = g + 5
	if uint32(ak) <= uint32(j9) {
		s = r
		goto e
	}
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(al+j9<<1))))
	s = base.B2i32(rj&65503 == 69)
e:
	if s != 0 {
		goto f0
	}
	t = 0
	rk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eN < t {
		goto gS
	}
	am = eN >> 5
gT:
	if uint32(am) <= uint32(g) {
		u = t
		goto f
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eN&2 != 0 {
		goto gU
	}
	an = rl
gV:
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(an+g<<1))))
	if rm&65503 != 80 {
		u = t
		goto f
	}
	ka = g + 1
	if uint32(am) <= uint32(ka) {
		u = t
		goto f
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(an+ka<<1))))
	if rn&65503 != 76 {
		u = t
		goto f
	}
	kb = g + 2
	if uint32(am) <= uint32(kb) {
		u = t
		goto f
	}
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(an+kb<<1))))
	if ro&65503 != 85 {
		u = t
		goto f
	}
	kc = g + 3
	if uint32(am) <= uint32(kc) {
		u = t
		goto f
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(an+kc<<1))))
	if rp&65503 != 82 {
		u = t
		goto f
	}
	kd = g + 4
	if uint32(am) <= uint32(kd) {
		u = t
		goto f
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(an+kd<<1))))
	if rq&65503 != 65 {
		u = t
		goto f
	}
	ke = g + 5
	if uint32(am) <= uint32(ke) {
		u = t
		goto f
	}
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(an+ke<<1))))
	u = base.B2i32(rr&65503 == 76)
f:
	if u != 0 {
		goto gC
	}
	eO = 4
	rs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	v = 0
	ru = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eP = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eP < v {
		goto gW
	}
	ao = eP >> 5
gX:
	if uint32(ao) <= uint32(g) {
		p = v
		goto g
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eP&2 != 0 {
		goto gY
	}
	ap = rv
gZ:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(ap+g<<1))))
	if rw&65503 != 83 {
		p = v
		goto g
	}
	kf = g + 1
	if uint32(ao) <= uint32(kf) {
		p = v
		goto g
	}
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kf<<1))))
	if rx&65503 != 69 {
		p = v
		goto g
	}
	kg = g + 2
	if uint32(ao) <= uint32(kg) {
		p = v
		goto g
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kg<<1))))
	if ry&65503 != 76 {
		p = v
		goto g
	}
	kh = g + 3
	if uint32(ao) <= uint32(kh) {
		p = v
		goto g
	}
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kh<<1))))
	if rz&65503 != 69 {
		p = v
		goto g
	}
	ki = g + 4
	if uint32(ao) <= uint32(ki) {
		p = v
		goto g
	}
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ki<<1))))
	if rA&65503 != 67 {
		p = v
		goto g
	}
	kj = g + 5
	if uint32(ao) <= uint32(kj) {
		p = v
		goto g
	}
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kj<<1))))
	p = base.B2i32(rB&65503 == 84)
g:
	if p != 0 {
		goto g0
	}
	kk = 1
g1:
	*(*uint16)(unsafe.Add(a, uint32(rt+o<<(uint(eO)%32))+10)) = uint16(kk)
	if p != 0 {
		kz = eO
		goto aC
	}
	goto z
gO:
	ak = rc
	goto gP
gQ:
	al = b + 14
	goto gR
gS:
	am = rk
	goto gT
gU:
	an = b + 14
	goto gV
gW:
	ao = ru
	goto gX
gY:
	ap = b + 14
	goto gZ
g0:
	kk = eO
	goto g1
gK:
	aq = rC
	goto gL
gM:
	ar = b + 14
	goto gN
gE:
	O = rN
	goto gF
gG:
	P = b + 14
	goto gH
gI:
	ky = 5
	goto gJ
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	au = 0
	goto k
ay:
	ly = 65799
	if d == 0 {
		cs = ly
		goto w
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj
	lz = 8
	aP = b + lz
	fn = d + lz
	sT = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	if lA&2 != 0 {
		goto g2
	}
	lB = sT
g3:
	sU = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	lC = base.I32_extend16_s(lA)
	if lC < 0 {
		goto g4
	}
	cp = lC >> 5
g5:
	if bj < cp {
		goto g6
	}
	fo = cp
g7:
	lD = lB + fo<<1
	if fn == lD {
		goto G
	}
	lE = cp - fo
	if bj < lE {
		goto g8
	}
	fp = lE
g9:
	if fp <= 0 {
		goto G
	}
	lF = fp << 1
	if lF == 0 {
		goto G
	}
	base.MemoryCopy(m, fn, lD, lF)
G:
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = fn
	lG = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(lG)
	sV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fq = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fq < lG {
		goto ha
	}
	fr = fq >> 5
hb:
	if 16 <= fr {
		goto hc
	}
	bk = fr
hd:
	lK = 0
	cq = d + 40
	sY = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	if lL&2 != 0 {
		goto he
	}
	lM = sY
hf:
	sZ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	lN = base.I32_extend16_s(lL)
	if lN < 0 {
		goto hg
	}
	cr = lN >> 5
hh:
	if lK < cr {
		goto hi
	}
	fs = cr
hj:
	lO = lM + fs<<1
	if cq == lO {
		goto H
	}
	lP = cr - fs
	if bk < lP {
		goto hk
	}
	lQ = lP
hl:
	lR = 0
	if lR <= bk {
		goto hm
	}
	ft = lR
hn:
	if ft <= 0 {
		goto H
	}
	lS = ft << 1
	if lS == 0 {
		goto H
	}
	base.MemoryCopy(m, cq, lO, lS)
H:
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = cq
	s0 = 0
	*(*uint16)(unsafe.Add(a, uint32(cq+bk<<1))) = uint16(s0)
	cs = ly
	goto w
f1:
	kE = r5
	goto f2
f4:
	if uint32((cc-8234)&65535) < 65508 {
		bc = aM
		goto u
	}
	if 24 <= uint32((cc-8208)&65535) {
		goto f5
	}
	bc = aM
	goto u
f6:
	bd = r7
	goto f7
h:
	sL = m.G0
	cn = sL - 16
	m.G0 = cn
	if d != 0 {
		goto ho
	}
hp:
	m.G0 = cn + 16
	cs = 65799
	goto w
f8:
	kK = be
	goto f9
gb:
	kM = be
	goto gc
ge:
	kN = aN - 43
	if 3 < uint32(kN) {
		Q = bf
		goto F
	}
	if kN != 1 {
		goto az
	}
	Q = bf
	goto F
gf:
	sb = m.G0
	cg = sb - 16
	m.G0 = cg
	if d != 0 {
		goto hq
	}
hr:
	m.G0 = cg + 16
	cs = 8
	goto w
hq:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	kO = b + 8
	if l < 16 {
		bg = l
		goto aD
	}
	kP = 15
	kQ = l - kP
	sc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eX < 0 {
		goto hs
	}
	kR = eX >> 5
ht:
	if uint32(kR) <= uint32(kQ) {
		bg = kP
		goto aD
	}
	kS = 14
	sd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eX&2 != 0 {
		goto hu
	}
	kT = sd
hv:
	se = int32(*(*uint16)(unsafe.Add(a, uint32(kQ<<1+kT))))
	if se&64512 == 56320 {
		goto hw
	}
	kU = 15
hx:
	bg = kU
aD:
	eY = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, kO, l-bg, bg, eY)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = eY
	kV = 0
	*(*uint16)(unsafe.Add(a, uint32(eY+bg<<1))) = uint16(kV)
	sf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eZ < kV {
		goto hy
	}
	e0 = eZ >> 5
hz:
	kW = e0 - l
	if kW < 16 {
		ch = kW
		goto aE
	}
	kX = l + 14
	if uint32(e0) <= uint32(kX) {
		ch = 15
		goto aE
	}
	kY = 14
	sg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eZ&2 != 0 {
		goto hA
	}
	kZ = sg
hB:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(kX<<1+kZ))))
	if sh&64512 == 55296 {
		goto hC
	}
	k0 = 15
hD:
	ch = k0
aE:
	e1 = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, kO, l, ch, e1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = e1
	si = 0
	*(*uint16)(unsafe.Add(a, uint32(e1+ch<<1))) = uint16(si)
	goto hr
hs:
	kR = sc
	goto ht
hu:
	kT = b + kS
	goto hv
hw:
	kU = kS
	goto hx
hy:
	e0 = sf
	goto hz
hA:
	kZ = b + kY
	goto hB
hC:
	k0 = kY
	goto hD
gg:
	k2 = be
	goto gh
gi:
	e2 = 0
	goto gj
gk:
	k3 = sm
	goto gl
gn:
	if uint32((cj-8234)&65535) < 65508 {
		bh = aO
		goto v
	}
	if 24 <= uint32((cj-8208)&65535) {
		goto gp
	}
	bh = aO
	goto v
gq:
	e6 = so
	goto gr
gs:
	k9 = be
	goto gt
aF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aA
gu:
	if as <= 0 {
		goto aF
	}
	m.StepsLeft = c - 1
	e8 = Fn21879(m, as<<5)
	a = m.M
	c = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if e8 == 0 {
		goto aF
	}
	la = *(*int32)(unsafe.Add(a, uint32(R)))
	lb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as < lb {
		goto hE
	}
	e9 = lb
hF:
	fa = as << 1
	if e9 < fa {
		goto hG
	}
	lc = fa
hH:
	ld = lc << 4
	if ld != 0 {
		goto hI
	}
hJ:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if st != 0 {
		goto hK
	}
hL:
	sv = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(sv)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(R))) = e8
	sw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fb = sx
	le = sw
	goto gv
hE:
	e9 = as
	goto hF
hG:
	lc = e9
	goto hH
hI:
	base.MemoryCopy(m, e8, la, ld)
	goto hJ
hK:
	m.StepsLeft = c - 1
	Fn21881(m, la)
	a = m.M
	c = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto hL
gw:
	fe = sB
	goto gx
gy:
	au = at
	goto k
aB:
	lh = at + 1
	li = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ff = base.I32_extend16_s(li)
	if li&17 != 0 {
		cl = 0
		goto aG
	}
	if ff&2 != 0 {
		cl = b + 14
		goto aG
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = sH
aG:
	sI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ff < 0 {
		goto hM
	}
	lj = ff >> 5
hN:
	m.StepsLeft = c - 1
	sJ = Fn22148(m, cl+lh<<1, lj-lh)
	a = m.M
	c = m.StepsLeft
	fg = (sJ - cl) >> 1
	sK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fh < 0 {
		goto hO
	}
	cm = fh >> 5
hP:
	if base.B2i32(fg < cm)&base.B2i32(uint32(fg) < uint32(cm)) != 0 {
		kL = fh
		l = fg
		cf = cm
		goto ga
	}
	goto h
gz:
	lg = be
	goto gA
gB:
	au = at
	goto k
hM:
	lj = sI
	goto hN
hO:
	cm = sK
	goto hP
ho:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	lk = b + 8
	if A < 16 {
		bi = A
		goto aH
	}
	ll = 15
	lm = A - ll
	sM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fi < 0 {
		goto hQ
	}
	ln = fi >> 5
hR:
	if uint32(ln) <= uint32(lm) {
		bi = ll
		goto aH
	}
	lo = 14
	sN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fi&2 != 0 {
		goto hS
	}
	lp = sN
hT:
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(lm<<1+lp))))
	if sO&64512 == 56320 {
		goto hU
	}
	lq = 15
hV:
	bi = lq
aH:
	fj = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, lk, A-bi, bi, fj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = fj
	lr = 0
	*(*uint16)(unsafe.Add(a, uint32(fj+bi<<1))) = uint16(lr)
	sP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fk = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fk < lr {
		goto hW
	}
	fl = fk >> 5
hX:
	ls = fl - A
	if ls < 16 {
		co = ls
		goto aI
	}
	lt = 15
	lu = z + lt
	if uint32(fl) <= uint32(lu) {
		co = lt
		goto aI
	}
	lv = 14
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fk&2 != 0 {
		goto hY
	}
	lw = sQ
hZ:
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(lu<<1+lw))))
	if sR&64512 == 55296 {
		goto h0
	}
	lx = 15
h1:
	co = lx
aI:
	fm = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, lk, A, co, fm)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = fm
	sS = 0
	*(*uint16)(unsafe.Add(a, uint32(fm+co<<1))) = uint16(sS)
	goto hp
hQ:
	ln = sM
	goto hR
hS:
	lp = b + lo
	goto hT
hU:
	lq = lo
	goto hV
hW:
	fl = sP
	goto hX
hY:
	lw = b + lv
	goto hZ
h0:
	lx = lv
	goto h1
g2:
	lB = b + 14
	goto g3
g4:
	cp = sU
	goto g5
g6:
	fo = bj
	goto g7
g8:
	fp = bj
	goto g9
ha:
	fr = sV
	goto hb
hc:
	lH = 14
	sW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fq&2 != 0 {
		goto h2
	}
	lI = sW
h3:
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(lI)+28)))
	if sX&64512 == 55296 {
		goto h4
	}
	lJ = 15
h5:
	bk = lJ
	goto hd
h2:
	lI = b + lH
	goto h3
h4:
	lJ = lH
	goto h5
he:
	lM = b + 14
	goto hf
hg:
	cr = sZ
	goto hh
hi:
	fs = lK
	goto hj
hk:
	lQ = bk
	goto hl
hm:
	ft = lQ
	goto hn
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	lT = b + 8
	if e < 16 {
		bl = e
		goto aJ
	}
	lU = 15
	lV = e - lU
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fu < 0 {
		goto h6
	}
	lW = fu >> 5
h7:
	if uint32(lW) <= uint32(lV) {
		bl = lU
		goto aJ
	}
	lX = 14
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fu&2 != 0 {
		goto h8
	}
	lY = s3
h9:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(lV<<1+lY))))
	if s4&64512 == 56320 {
		goto ia
	}
	lZ = 15
ib:
	bl = lZ
aJ:
	fv = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, lT, e-bl, bl, fv)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = fv
	l7 = 0
	*(*uint16)(unsafe.Add(a, uint32(fv+bl<<1))) = uint16(l7)
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fw = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fw < l7 {
		goto ic
	}
	fx = fw >> 5
id:
	l8 = fx - e
	if l8 < 16 {
		cu = l8
		goto aK
	}
	l9 = e + 14
	if uint32(fx) <= uint32(l9) {
		cu = 15
		goto aK
	}
	ma = 14
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fw&2 != 0 {
		goto ie
	}
	mb = s6
ig:
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(l9<<1+mb))))
	if s7&64512 == 55296 {
		goto ih
	}
	mc = 15
ii:
	cu = mc
aK:
	fy = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, lT, e, cu, fy)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = fy
	s8 = 0
	*(*uint16)(unsafe.Add(a, uint32(fy+cu<<1))) = uint16(s8)
	goto cT
h6:
	lW = s2
	goto h7
h8:
	lY = b + lX
	goto h9
ia:
	lZ = lX
	goto ib
ic:
	fx = s5
	goto id
ie:
	mb = b + ma
	goto ig
ih:
	mc = ma
	goto ii
cL:
	bt = 1
	aS = z
	goto p
aL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	bs = C
	goto r
cM:
	fB = me
	goto cN
cO:
	C = h
	av = cw
	mg = fB
	S = fA
	mh = mf
	aw = me
	mi = te
ij:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = C + 1
	if uint32(mg) <= uint32(C) {
		ay = aQ
		az = av
		aR = S
		aA = aw
		goto l
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av&2 != 0 {
		goto ik
	}
	mj = tf
il:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1+mj))))
	switch mk - 123 {
	case 0:
		goto im
	case 1:
		ay = aQ
		az = av
		aR = S
		aA = aw
		goto l
	case 2:
		goto in
	default:
	}
	if mk != 39 {
		ay = aQ
		az = av
		aR = S
		aA = aw
		goto l
	}
	ml = 39
	if -1 <= C {
		goto io
	}
	bm = 0
ip:
	if mi != 0 {
		goto iq
	}
	mm = mh
ir:
	fC = mm - bm
	tg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if mn&2 != 0 {
		goto is
	}
	fD = tg
it:
	th = *(*int32)(unsafe.Add(a, uint32(B)+8))
	mo = base.I32_extend16_s(mn)
	if mo < 0 {
		goto iu
	}
	cx = mo >> 5
iv:
	if bm < cx {
		goto iw
	}
	mp = cx
ix:
	mq = 0
	if mq <= bm {
		goto iy
	}
	fE = mq
iz:
	mr = 0
	ti = m.G0
	fF = ti - 16
	m.G0 = fF
	*(*uint16)(unsafe.Add(a, uint32(fF)+14)) = uint16(ml)
	ms = cx - fE
	if fC < ms {
		goto iA
	}
	mt = ms
iB:
	mu = 0
	if mu <= fC {
		goto iC
	}
	fG = mu
iD:
	if fG <= 0 {
		cz = mr
		goto aM
	}
	cy = fD + fE<<1
	mv = fG << 1
iE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if ml == tj {
		goto iF
	}
	mw = 2
	mx = mv - mw
	if mx != 0 {
		cy = cy + mw
		mv = mx
		goto iE
	}
	cz = mr
aM:
	m.G0 = fF + 16
	if cz != 0 {
		goto iG
	}
	fH = -1
iH:
	if 0 <= fH {
		goto iI
	}
	tk = m.G0
	cA = tk - 16
	m.G0 = cA
	if d != 0 {
		goto iJ
	}
iK:
	m.G0 = cA + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	goto ac
l:
	fW = base.I32_extend16_s(az)
	m7 = fW >> 5
	tL = base.B2i32(fW < 0)
	if fW < 0 {
		goto iL
	}
	fX = m7
iM:
	if ay < fX {
		C = ay
		av = az
		mg = fX
		S = aR
		mh = m7
		aw = aA
		mi = tL
		goto ij
	}
	goto cP
iI:
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ay = fH + 1
	az = tK
	aR = S
	aA = tJ
	goto l
in:
	if 0 < S {
		goto iN
	}
	mM = C - h
	if 65536 <= mM {
		goto iO
	}
	tA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < tA {
		bs = C
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if tB <= ax {
		goto iP
	}
	m5 = T
	fV = ax
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fV + 1
	tI = *(*int32)(unsafe.Add(a, uint32(m5)))
	bp = tI + fV<<4
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = m6
	*(*uint16)(unsafe.Add(a, uint32(bp)+10)) = uint16(m6)
	*(*uint16)(unsafe.Add(a, uint32(bp)+8)) = uint16(mM)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bp))) = 10
	bs = C
	goto r
im:
	ay = aQ
	az = av
	aR = S + 1
	aA = aw
	goto l
ik:
	mj = b + 14
	goto il
io:
	bm = aQ
	goto ip
iq:
	mm = aw
	goto ir
is:
	fD = b + 14
	goto it
iu:
	cx = th
	goto iv
iw:
	mp = bm
	goto ix
iy:
	fE = mp
	goto iz
iA:
	mt = fC
	goto iB
iC:
	fG = mt
	goto iD
iF:
	cz = cy
	goto aM
iG:
	fH = (cz - fD) >> 1
	goto iH
iJ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	my = b + 8
	if h < 16 {
		bn = h
		goto aN
	}
	mz = 15
	mA = h - mz
	tl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fI = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fI < 0 {
		goto iR
	}
	mB = fI >> 5
iS:
	if uint32(mB) <= uint32(mA) {
		bn = mz
		goto aN
	}
	mC = 14
	tm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fI&2 != 0 {
		goto iT
	}
	mD = tm
iU:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(mA<<1+mD))))
	if tn&64512 == 56320 {
		goto iV
	}
	mE = 15
iW:
	bn = mE
aN:
	fJ = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, my, h-bn, bn, fJ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = fJ
	mF = 0
	*(*uint16)(unsafe.Add(a, uint32(fJ+bn<<1))) = uint16(mF)
	to = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fK < mF {
		goto iX
	}
	fL = fK >> 5
iY:
	mG = fL - h
	if mG < 16 {
		cB = mG
		goto aO
	}
	mH = 15
	mI = z + mH
	if uint32(fL) <= uint32(mI) {
		cB = mH
		goto aO
	}
	mJ = 14
	tp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fK&2 != 0 {
		goto iZ
	}
	mK = tp
i0:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(mI<<1+mK))))
	if tq&64512 == 55296 {
		goto i1
	}
	mL = 15
i2:
	cB = mL
aO:
	fM = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, my, h, cB, fM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = fM
	tr = 0
	*(*uint16)(unsafe.Add(a, uint32(fM+cB<<1))) = uint16(tr)
	goto iK
iR:
	mB = tl
	goto iS
iT:
	mD = b + mC
	goto iU
iV:
	mE = mC
	goto iW
iX:
	fL = to
	goto iY
iZ:
	mK = b + mJ
	goto i0
i1:
	mL = mJ
	goto i2
iN:
	ay = aQ
	az = av
	aR = S - 1
	aA = aw
	goto l
iO:
	ts = m.G0
	cC = ts - 16
	m.G0 = cC
	if d != 0 {
		goto i3
	}
i4:
	m.G0 = cC + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	goto ac
i3:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	mN = b + 8
	if h < 16 {
		bo = h
		goto aP
	}
	mO = 15
	mP = h - mO
	tt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fN < 0 {
		goto i5
	}
	mQ = fN >> 5
i6:
	if uint32(mQ) <= uint32(mP) {
		bo = mO
		goto aP
	}
	mR = 14
	tu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fN&2 != 0 {
		goto i7
	}
	mS = tu
i8:
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(mP<<1+mS))))
	if tv&64512 == 56320 {
		goto i9
	}
	mT = 15
ja:
	bo = mT
aP:
	fO = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, mN, h-bo, bo, fO)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = fO
	mU = 0
	*(*uint16)(unsafe.Add(a, uint32(fO+bo<<1))) = uint16(mU)
	tw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fP = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fP < mU {
		goto jb
	}
	fQ = fP >> 5
jc:
	mV = fQ - h
	if mV < 16 {
		cD = mV
		goto aQ
	}
	mW = 15
	mX = z + mW
	if uint32(fQ) <= uint32(mX) {
		cD = mW
		goto aQ
	}
	mY = 14
	tx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fP&2 != 0 {
		goto jd
	}
	mZ = tx
je:
	ty = int32(*(*uint16)(unsafe.Add(a, uint32(mX<<1+mZ))))
	if ty&64512 == 55296 {
		goto jf
	}
	m0 = 15
jg:
	cD = m0
aQ:
	fR = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, mN, h, cD, fR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = fR
	tz = 0
	*(*uint16)(unsafe.Add(a, uint32(fR+cD<<1))) = uint16(tz)
	goto i4
i5:
	mQ = tt
	goto i6
i7:
	mS = b + mR
	goto i8
i9:
	mT = mR
	goto ja
jb:
	fQ = tw
	goto jc
jd:
	mZ = b + mY
	goto je
jf:
	m0 = mY
	goto jg
iP:
	if ax <= 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	fS = Fn21879(m, ax<<5)
	a = m.M
	c = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	if fS == 0 {
		goto aL
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(T)))
	m2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ax < m2 {
		goto jh
	}
	fT = m2
ji:
	fU = ax << 1
	if fT < fU {
		goto jj
	}
	m3 = fU
jk:
	m4 = m3 << 4
	if m4 != 0 {
		goto jl
	}
jm:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if tD != 0 {
		goto jn
	}
jo:
	tF = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(tF)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(T))) = fS
	tG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	tH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m5 = tH
	fV = tG
	goto iQ
jh:
	fT = ax
	goto ji
jj:
	m3 = fT
	goto jk
jl:
	base.MemoryCopy(m, fS, m1, m4)
	goto jm
jn:
	m.StepsLeft = c - 1
	Fn21881(m, m1)
	a = m.M
	c = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	goto jo
iL:
	fX = aA
	goto iM
cQ:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	fY = d + 8
	tM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if m8&2 != 0 {
		goto jp
	}
	m9 = tM
jq:
	tN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	na = base.I32_extend16_s(m8)
	if na < 0 {
		goto jr
	}
	cE = na >> 5
js:
	if bq < cE {
		goto jt
	}
	fZ = cE
ju:
	nb = m9 + fZ<<1
	if fY == nb {
		goto I
	}
	nc = cE - fZ
	if bq < nc {
		goto jv
	}
	f0 = nc
jw:
	if f0 <= 0 {
		goto I
	}
	nd = f0 << 1
	if nd == 0 {
		goto I
	}
	base.MemoryCopy(m, fY, nb, nd)
I:
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = fY
	ne = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(ne)
	tO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if f1 < ne {
		goto jx
	}
	f2 = f1 >> 5
jy:
	if 16 <= f2 {
		goto jz
	}
	br = f2
jA:
	ni = 0
	cF = d + 40
	tR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if nj&2 != 0 {
		goto jB
	}
	nk = tR
jC:
	tS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	nl = base.I32_extend16_s(nj)
	if nl < 0 {
		goto jD
	}
	cG = nl >> 5
jE:
	if ni < cG {
		goto jF
	}
	f3 = cG
jG:
	nm = nk + f3<<1
	if cF == nm {
		goto J
	}
	nn = cG - f3
	if br < nn {
		goto jH
	}
	no = nn
jI:
	np = 0
	if np <= br {
		goto jJ
	}
	f4 = np
jK:
	if f4 <= 0 {
		goto J
	}
	nq = f4 << 1
	if nq == 0 {
		goto J
	}
	base.MemoryCopy(m, cF, nm, nq)
J:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cF
	tT = 0
	*(*uint16)(unsafe.Add(a, uint32(cF+br<<1))) = uint16(tT)
	goto cR
jp:
	m9 = b + 14
	goto jq
jr:
	cE = tN
	goto js
jt:
	fZ = bq
	goto ju
jv:
	f0 = bq
	goto jw
jx:
	f2 = tO
	goto jy
jz:
	nf = 14
	tP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f1&2 != 0 {
		goto jL
	}
	ng = tP
jM:
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(ng)+28)))
	if tQ&64512 == 55296 {
		goto jN
	}
	nh = 15
jO:
	br = nh
	goto jA
jL:
	ng = b + nf
	goto jM
jN:
	nh = nf
	goto jO
jB:
	nk = b + 14
	goto jC
jD:
	cG = tS
	goto jE
jF:
	f3 = ni
	goto jG
jH:
	no = br
	goto jI
jJ:
	f4 = no
	goto jK
aR:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto ab
cK:
	tV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if tV <= V {
		goto jP
	}
	f8 = V
	nw = nr
jQ:
	nx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8 + nx
	bu = nw + f8<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bu)+10)) = uint16(bt)
	*(*uint16)(unsafe.Add(a, uint32(bu)+8)) = uint16(nx)
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bu))) = 6
	goto ab
jP:
	if V <= 0 {
		goto aR
	}
	m.StepsLeft = c - 1
	f5 = Fn21879(m, V<<5)
	a = m.M
	c = m.StepsLeft
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if f5 == 0 {
		goto aR
	}
	ns = *(*int32)(unsafe.Add(a, uint32(U)))
	nt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V < nt {
		goto jR
	}
	f6 = nt
jS:
	f7 = V << 1
	if f6 < f7 {
		goto jT
	}
	nu = f7
jU:
	nv = nu << 4
	if nv != 0 {
		goto jV
	}
jW:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if tX != 0 {
		goto jX
	}
jY:
	*(*int32)(unsafe.Add(a, uint32(U))) = f5
	tZ = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(tZ)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f7
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f8 = t2
	nw = t1
	goto jQ
jR:
	f6 = V
	goto jS
jT:
	nu = f6
	goto jU
jV:
	base.MemoryCopy(m, f5, ns, nv)
	goto jW
jX:
	m.StepsLeft = c - 1
	Fn21881(m, ns)
	a = m.M
	c = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	goto jY
bu:
	if X <= 0 {
		goto S
	}
	m.StepsLeft = c - 1
	f9 = Fn21879(m, X<<5)
	a = m.M
	c = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	if f9 == 0 {
		goto S
	}
	nA = *(*int32)(unsafe.Add(a, uint32(W)))
	nB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X < nB {
		goto jZ
	}
	ga = nB
j0:
	gb = X << 1
	if ga < gb {
		goto j1
	}
	nC = gb
j2:
	nD = nC << 4
	if nD != 0 {
		goto j3
	}
j4:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if t5 != 0 {
		goto j5
	}
j6:
	*(*int32)(unsafe.Add(a, uint32(W))) = f9
	t7 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(t7)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = gb
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gc = ua
	nE = t9
	goto bv
jZ:
	ga = X
	goto j0
j1:
	nC = ga
	goto j2
j3:
	base.MemoryCopy(m, f9, nA, nD)
	goto j4
j5:
	m.StepsLeft = c - 1
	Fn21881(m, nA)
	a = m.M
	c = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	goto j6
bd:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ue = *(*int32)(unsafe.Add(a, uint32(nG)))
	ab = nG
	gH = ue
	goto N
be:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	uf = *(*int32)(unsafe.Add(a, uint32(nI)))
	if uf != 0 {
		ab = nH
		gH = nI
		goto N
	}
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cH
	nJ = b + 8
	gd = 0
	ge = d + 8
	m.StepsLeft = c - 1
	Fn23039(m, nJ, gd, cH, ge)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = ge
	*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(gd)
	uh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gf = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gf < gd {
		goto j7
	}
	gg = gf >> 5
j8:
	nK = gg - cH
	if nK < 16 {
		cJ = nK
		goto aS
	}
	if uint32(gg) <= 14 {
		cJ = 15
		goto aS
	}
	nL = 14
	ui = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gf&2 != 0 {
		goto j9
	}
	nM = ui
ka:
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(28+nM))))
	if uj&64512 == 55296 {
		goto kb
	}
	nN = 15
kc:
	cJ = nN
aS:
	gh = d + 40
	m.StepsLeft = c - 1
	Fn23039(m, nJ, cH, cJ, gh)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = gh
	uk = 0
	*(*uint16)(unsafe.Add(a, uint32(gh+cJ<<1))) = uint16(uk)
	goto bh
j7:
	gg = uh
	goto j8
j9:
	nM = b + nL
	goto ka
kb:
	nN = nL
	goto kc
aT:
	bw = aB
	gi = 1
	goto P
aU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	uW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(uW)
	aT = cP
	goto j
bo:
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	nP = 39
	if bw <= -2 {
		goto kd
	}
	nQ = bw + 1
	nR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nS = cK >> 5
	if cK < 0 {
		goto ke
	}
	gj = nS
kf:
	if nQ < gj {
		goto kg
	}
	nT = gj
kh:
	nU = nS
	nV = nR
	bx = nT
ki:
	if cK < 0 {
		goto kj
	}
	nW = nU
kk:
	gk = nW - bx
	um = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
	if nX&2 != 0 {
		goto kl
	}
	gl = um
km:
	un = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	nY = base.I32_extend16_s(nX)
	if nY < 0 {
		goto kn
	}
	cL = nY >> 5
ko:
	if bx < cL {
		goto kp
	}
	nZ = cL
kq:
	n0 = 0
	if n0 <= bx {
		goto kr
	}
	gm = n0
ks:
	n1 = 0
	uo = m.G0
	gn = uo - 16
	m.G0 = gn
	*(*uint16)(unsafe.Add(a, uint32(gn)+14)) = uint16(nP)
	n2 = cL - gm
	if gk < n2 {
		goto kt
	}
	n3 = n2
ku:
	n4 = 0
	if n4 <= gk {
		goto kv
	}
	gp = n4
kw:
	if gp <= 0 {
		cN = n1
		goto aV
	}
	cM = gl + gm<<1
	n5 = gp << 1
kx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	up = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	if nP == up {
		goto ky
	}
	n6 = 2
	n7 = n5 - n6
	if n7 != 0 {
		cM = cM + n6
		n5 = n7
		goto kx
	}
	cN = n1
aV:
	m.G0 = gn + 16
	if cN != 0 {
		goto kz
	}
	cO = -1
kA:
	if 0 <= cO {
		goto kB
	}
	uL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ol = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ol < 0 {
		goto kC
	}
	cP = ol >> 5
kD:
	uM = *(*int32)(unsafe.Add(a, uint32(f)))
	if uM <= 0 {
		goto kE
	}
kF:
	uV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(uV)
	aT = cP
	goto j
kd:
	ul = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nU = cK >> 5
	nV = ul
	bx = 0
	goto ki
ke:
	gj = nR
	goto kf
kg:
	nT = nQ
	goto kh
kj:
	nW = nV
	goto kk
kl:
	gl = bC + 6
	goto km
kn:
	cL = un
	goto ko
kp:
	nZ = bx
	goto kq
kr:
	gm = nZ
	goto ks
kt:
	n3 = gk
	goto ku
kv:
	gp = n3
	goto kw
ky:
	cN = cM
	goto aV
kz:
	cO = (cN - gl) >> 1
	goto kA
kB:
	aB = cO + 1
	uq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gq < 0 {
		goto kG
	}
	n8 = gq >> 5
kH:
	if uint32(n8) <= uint32(aB) {
		goto aW
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gq&2 != 0 {
		goto kI
	}
	n9 = ur
kJ:
	us = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1+n9))))
	if us != 39 {
		goto aW
	}
	ut = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ut {
		gG = aB
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uu <= aC {
		goto kK
	}
	gu = aC
	oe = Y
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gu + 1
	uB = *(*int32)(unsafe.Add(a, uint32(oe)))
	gv = uB + gu<<4
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(gv))) = 2
	gG = aB
	goto Q
aW:
	of = 0
	uC = *(*int32)(unsafe.Add(a, uint32(f)))
	if of < uC {
		bA = of
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uD <= aD {
		goto kM
	}
	gz = aD
	ok = Z
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gz + 1
	uK = *(*int32)(unsafe.Add(a, uint32(ok)))
	gA = uK + gz<<4
	*(*int64)(unsafe.Add(a, uint32(gA)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(gA))) = 2
	bz = aB
	goto n
kG:
	n8 = uq
	goto kH
kI:
	n9 = gX
	goto kJ
kK:
	if aC <= 0 {
		goto aT
	}
	m.StepsLeft = c - 1
	gr = Fn21879(m, aC<<5)
	a = m.M
	c = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	if gr == 0 {
		goto aT
	}
	oa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ob = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aC < ob {
		goto kO
	}
	gs = ob
kP:
	gt = aC << 1
	if gs < gt {
		goto kQ
	}
	oc = gt
kR:
	od = oc << 4
	if od != 0 {
		goto kS
	}
kT:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if uw != 0 {
		goto kU
	}
kV:
	uy = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(uy)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(Y))) = gr
	uz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gu = uA
	oe = uz
	goto kL
kO:
	gs = aC
	goto kP
kQ:
	oc = gs
	goto kR
kS:
	base.MemoryCopy(m, gr, oa, od)
	goto kT
kU:
	m.StepsLeft = c - 1
	Fn21881(m, oa)
	a = m.M
	c = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	goto kV
kM:
	if aD <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	gw = Fn21879(m, aD<<5)
	a = m.M
	c = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if gw == 0 {
		goto i
	}
	og = *(*int32)(unsafe.Add(a, uint32(Z)))
	oh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aD < oh {
		goto kW
	}
	gx = oh
kX:
	gy = aD << 1
	if gx < gy {
		goto kY
	}
	oi = gy
kZ:
	oj = oi << 4
	if oj != 0 {
		goto k0
	}
k1:
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if uF != 0 {
		goto k2
	}
k3:
	uH = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(uH)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	uI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gz = uJ
	ok = uI
	goto kN
kW:
	gx = aD
	goto kX
kY:
	oi = gx
	goto kZ
k0:
	base.MemoryCopy(m, gw, og, oj)
	goto k1
k2:
	m.StepsLeft = c - 1
	Fn21881(m, og)
	a = m.M
	c = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto k3
kC:
	cP = uL
	goto kD
kE:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uN <= aE {
		goto k4
	}
	gE = aE
	oq = aa
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gE + 1
	uU = *(*int32)(unsafe.Add(a, uint32(oq)))
	gF = uU + gE<<4
	*(*int64)(unsafe.Add(a, uint32(gF)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(gF))) = 3
	goto kF
k4:
	if aE <= 0 {
		goto aU
	}
	m.StepsLeft = c - 1
	gB = Fn21879(m, aE<<5)
	a = m.M
	c = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	if gB == 0 {
		goto aU
	}
	om = *(*int32)(unsafe.Add(a, uint32(aa)))
	on = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aE < on {
		goto k6
	}
	gC = on
k7:
	gD = aE << 1
	if gC < gD {
		goto k8
	}
	oo = gD
k9:
	op = oo << 4
	if op != 0 {
		goto la
	}
lb:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if uP != 0 {
		goto lc
	}
ld:
	uR = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(uR)
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(aa))) = gB
	uS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gE = uT
	oq = uS
	goto k5
k6:
	gC = aE
	goto k7
k8:
	oo = gC
	goto k9
la:
	base.MemoryCopy(m, gB, om, op)
	goto lb
lc:
	m.StepsLeft = c - 1
	Fn21881(m, om)
	a = m.M
	c = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto ld
aX:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto bn
bl:
	if ac <= 0 {
		goto aX
	}
	m.StepsLeft = c - 1
	gI = Fn21879(m, ac<<5)
	a = m.M
	c = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	if gI == 0 {
		goto aX
	}
	or = *(*int32)(unsafe.Add(a, uint32(ab)))
	os = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac < os {
		goto le
	}
	gJ = os
lf:
	gK = ac << 1
	if gJ < gK {
		goto lg
	}
	ot = gK
lh:
	ou = ot << 4
	if ou != 0 {
		goto li
	}
lj:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if uZ != 0 {
		goto lk
	}
ll:
	*(*int32)(unsafe.Add(a, uint32(ab))) = gI
	u1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+8)) = uint8(u1)
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = gK
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gL = u4
	ov = u3
	goto bm
le:
	gJ = ac
	goto lf
lg:
	ot = gJ
	goto lh
li:
	base.MemoryCopy(m, gI, or, ou)
	goto lj
lk:
	m.StepsLeft = c - 1
	Fn21881(m, or)
	a = m.M
	c = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	goto ll
bj:
	oy = j
	goto bk
}
func Fn22051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d8, W, d9, bF, e, g, X, av, A, ea, Y, bG, aw, ax, eb int32
	var bH, ay, bI, p, bJ, Z, ec, bK, bL, B, ed, q, f, aa, c, bM int32
	var ee, ef, bN, eg, eh, ei, ej, bO, az, ek, r, C, aA, s, bP, aB int32
	var h, aC, el, l, i, em, aD, en, bQ, bR, aE, aF, bS, bT, eo, ep int32
	var eq, er, es, bU, aG, et, D, bV, eu, bW, aH, aI, aJ, bX, ab, bY int32
	var j, ev, ew, ex, aK, bZ, b0, aL, E, t, ey, b1, b2, u, b3, ez int32
	var aM, ac, b4, b5, aN, b6, F, eA, b7, eB, aO, aP, b8, b9, aQ, ca int32
	var aR, cb, cc, cd, ce, cf, G, eC, ad, cg, aS, ch, ci, aT, eD, cj int32
	var aU, ck, v, cl, ae, eE, cm, cn, H, d, eF, aV, w, eG, co, I int32
	var aW, x, cp, aX, n, eH, af, cq, cr, cs, eI, aY, ct, cu, eJ, cv int32
	var eK, cw, J, aZ, cx, eL, a0, a1, cy, cz, cA, eM, cB, eN, cC, ag int32
	var a2, eO, cD, eP, eQ, eR, o, k, eS, a3, eT, cE, cF, a4, a5, cG int32
	var cH, eU, eV, eW, eX, eY, a6, cI, eZ, K, cJ, e0, cK, ah, cL, e1 int32
	var a7, ai, cM, cN, a8, cO, cP, cQ, L, e2, cR, e3, a9, ba, cS, cT int32
	var bb, cU, bc, cV, cW, cX, cY, cZ, N, c0, aj, bd, be, e4, e5, ak int32
	var c1, bf, bg, e6, c2, bh, c3, y, c4, al, e7, c5, c6, O, c7, c8 int32
	var e8, bi, c9, e9, da, fa, fb, am, db, dc, dd, fc, bj, de, df, fd int32
	var dg, fe, dh, P, bk, di, ff, bl, bm, dj, dk, dl, fg, dm, fh, dn int32
	var an, bn, fi, do, fj, fk, fl, fm, ao, dp, dq, dr, fn, bo, ds, dt int32
	var fo, du, fp, dv, Q, bp, dw, fq, bq, br, dx, dy, dz, fr, dA, fs int32
	var dB, ap, bs, ft, fu, aq, dC, dD, dE, fv, bt, dF, dG, fw, dH, fx int32
	var dI, R, bu, dJ, fy, bv, bw, dK, dL, dM, fz, dN, fA, dO, ar, bx int32
	var fB, dP, S, by, fC, dQ, dR, fD, dS, as, bz, dT, dU, bA, dV, dW int32
	var fE, bB, bC, fF, dX, fG, dY, T, dZ, at, fH, d0, d1, fI, d2, au int32
	var bD, d3, d4, d5, d6, bE, d7, fJ, U, z int32
	_ = ee
	V = 0
	d8 = m.G0
	W = d8 - 16
	m.G0 = W
	d9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if V < d9 {
		z = V
		goto c
	}
	bF = 3
	e = l0 + 8
	g = l0 + 14
	X = l2
	av = V
	A = V
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if Y&2 != 0 {
		goto K
	}
	bG = ea
L:
	if Y&17 != 0 {
		goto M
	}
	aw = bG
N:
	ax = aw + X<<1
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y < 0 {
		goto O
	}
	bH = Y >> 5
P:
	ay = bH - X
	if ay <= 0 {
		B = ax
		goto d
	}
	bI = 1
	p = ax
	bJ = ay + bI
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 256 <= uint32(Z) {
		goto R
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[32]))))
	if ec&4 == 0 {
		B = p
		goto d
	}
S:
	bK = 1
	bL = bJ - bK
	if bK < bL {
		p = p + 2
		bJ = bL
		goto Q
	}
	B = ax + ay<<(uint(bI)%32)
d:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if q < 0 {
		goto T
	}
	f = q >> 5
U:
	aa = B - aw
	c = aa >> 1
	bM = base.B2i32(f == c)
	if bM == 0 {
		goto V
	}
W:
	if 0 < l3 {
		goto X
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if bM^base.B2i32(ej == 0) != 0 {
		goto o
	}
b:
	fu = m.G0
	aq = fu - 16
	m.G0 = aq
	if l4 != 0 {
		goto Y
	}
Z:
	m.G0 = aq + 16
aa:
	U = 65799
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = U
	z = 0
c:
	m.G0 = W + 16
	m.StepsLeft = b
	return z
o:
	if A&255 != 0 {
		z = c
		goto c
	}
	dP = 65807
	if l4 == 0 {
		U = dP
		goto e
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = S
	by = l4 + 8
	fC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dQ&2 != 0 {
		goto ab
	}
	dR = fC
ac:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dS = base.I32_extend16_s(dQ)
	if dS < 0 {
		goto ad
	}
	as = dS >> 5
ae:
	if S < as {
		goto af
	}
	bz = as
ag:
	dT = dR + bz<<1
	if by == dT {
		goto k
	}
	dU = as - bz
	if S < dU {
		goto ah
	}
	bA = dU
ai:
	if bA <= 0 {
		goto k
	}
	dV = bA << 1
	if dV == 0 {
		goto k
	}
	base.MemoryCopy(m, by, dT, dV)
k:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = by
	dW = 0
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(dW)
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bB < dW {
		goto aj
	}
	bC = bB >> 5
ak:
	if 16 <= bC {
		goto al
	}
	T = bC
am:
	dZ = 0
	at = l4 + 40
	fH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if d0&2 != 0 {
		goto an
	}
	d1 = fH
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d2 = base.I32_extend16_s(d0)
	if d2 < 0 {
		goto ap
	}
	au = d2 >> 5
aq:
	if dZ < au {
		goto ar
	}
	bD = au
as:
	d3 = d1 + bD<<1
	if at == d3 {
		goto l
	}
	d4 = au - bD
	if T < d4 {
		goto at
	}
	d5 = d4
au:
	d6 = 0
	if d6 <= T {
		goto av
	}
	bE = d6
aw:
	if bE <= 0 {
		goto l
	}
	d7 = bE << 1
	if d7 == 0 {
		goto l
	}
	base.MemoryCopy(m, at, d3, d7)
l:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	fJ = 0
	*(*uint16)(unsafe.Add(a, uint32(at+T<<1))) = uint16(fJ)
	U = dP
	goto e
ax:
	fm = m.G0
	ao = fm - 16
	m.G0 = ao
	if l4 != 0 {
		goto ay
	}
az:
	m.G0 = ao + 16
	U = 8
	goto e
K:
	bG = g
	goto L
M:
	aw = 0
	goto N
O:
	bH = eb
	goto P
R:
	if uint32((Z-8234)&65535) < 65508 {
		B = p
		goto d
	}
	if 24 <= uint32((Z-8208)&65535) {
		goto S
	}
	B = p
	goto d
p:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch l1 - bF {
	case 0, 2:
		goto aA
	default:
	}
q:
	if q&2 != 0 {
		goto aB
	}
	bW = bO
aC:
	if q&17 != 0 {
		goto aD
	}
	aH = bW
aE:
	aI = aH + aa
	aJ = f - c
	if aJ <= 0 {
		aL = aI
		goto r
	}
	bX = 1
	ab = aI
	bY = aJ + bX
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(j) <= 255 {
		goto aG
	}
	if uint32(j) < 8206 {
		goto s
	}
	if uint32(j) <= 12336 {
		goto aH
	}
	if 264 < uint32((j+706)&65535) {
		goto s
	}
	aK = base.B2i32(uint32((j+443)&65535) < 65275)
t:
	if aK != 0 {
		aL = ab
		goto r
	}
s:
	bZ = 1
	b0 = bY - bZ
	if bZ < b0 {
		ab = ab + 2
		bY = b0
		goto aF
	}
	aL = aI + aJ<<(uint(bX)%32)
r:
	E = (aL - aH) >> 1
	if E == c {
		goto b
	}
	t = E - c
	if base.B2i32(t == 6)&(base.B2i32(l1 == bF)|base.B2i32(l1 == 5)) != 0 {
		goto aI
	}
	if 65536 <= t {
		goto u
	}
v:
	eR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eR {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eS <= o {
		goto aJ
	}
	a6 = o
	cI = k
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a6 + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	K = eZ + a6<<4
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(K)+10)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(K)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = 11
w:
	cK = 1
	ah = 5
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cL&cK != 0 {
		N = 255
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = base.I32_extend16_s(cL)
	if a7 < 0 {
		goto aL
	}
	ai = a7 >> 5
aM:
	if c < ai {
		goto aN
	}
	cM = ai
aO:
	cN = 0
	if cN <= c {
		goto aP
	}
	a8 = cN
aQ:
	cO = ai - a8
	if t < cO {
		goto aR
	}
	cP = cO
aS:
	cQ = 0
	if cQ <= t {
		goto aT
	}
	L = cQ
aU:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cR = 25349722
	e3 = base.B2i32(L < ah)
	a9 = base.B2i32(ah < L) - e3
	if L < ah {
		goto aV
	}
	ba = ah
aW:
	if ba <= 0 {
		N = a9
		goto f
	}
	if a7&2 != 0 {
		goto aX
	}
	cS = e2
aY:
	cT = a8<<1 + cS
	if cT == cR {
		N = a9
		goto f
	}
	bb = cT
	cU = ba + 1
	bc = cR
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if cV == cW {
		goto a0
	}
	N = int32(uint32(cV-cW)>>15) | 1
f:
	if base.I32_extend8_s(N) != 0 {
		goto a1
	}
	c0 = cK
a2:
	aj = E
	bd = c0
x:
	be = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if be < e4 {
		z = be
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if ak&2 != 0 {
		goto a3
	}
	c1 = e5
a4:
	if ak&17 != 0 {
		goto a5
	}
	bf = c1
a6:
	bg = bf + aj<<1
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak < 0 {
		goto a7
	}
	c2 = ak >> 5
a8:
	bh = c2 - aj
	if bh <= 0 {
		O = bg
		goto g
	}
	c3 = 1
	y = bg
	c4 = bh + c3
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 256 <= uint32(al) {
		goto ba
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[32]))))
	if e7&4 == 0 {
		O = y
		goto g
	}
bb:
	c5 = 1
	c6 = c4 - c5
	if c5 < c6 {
		y = y + 2
		c4 = c6
		goto a9
	}
	O = bg + bh<<(uint(c3)%32)
g:
	c7 = O - bf
	c8 = c7 >> 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bi < 0 {
		goto bc
	}
	c9 = bi >> 5
bd:
	if uint32(c8) < uint32(c9) {
		goto be
	}
bf:
	fb = m.G0
	am = fb - 16
	m.G0 = am
	if l4 != 0 {
		goto bg
	}
bh:
	m.G0 = am + 16
	goto aa
T:
	f = ed
	goto U
V:
	ee = base.B2i32(uint32(f) <= uint32(c))
	if uint32(f) <= uint32(c) {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q&2 != 0 {
		goto bi
	}
	bN = ef
bj:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bN+aa))))
	if eg != 125 {
		goto p
	}
	goto W
bi:
	bN = g
	goto bj
X:
	if f == c {
		goto b
	}
	goto o
u:
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	m.StepsLeft = b - 1
	Fn22049(m, l0, r, h, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aj = h
	bd = A
	goto x
aA:
	if uint32(f) <= uint32(c) {
		goto q
	}
	if q&2 != 0 {
		goto bk
	}
	az = bO
bl:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(az+aa))))
	if ek != 61 {
		goto q
	}
	r = c + 1
	if base.B2i32(f <= r)|base.B2i32(uint32(f) <= uint32(r)) != 0 {
		h = r
		goto h
	}
	C = r
	aA = az + c<<1 + 2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if uint32(s) <= 47 {
		goto bn
	}
	if base.B2i32(s == 69)|base.B2i32(uint32(s) < 58)|base.B2i32(s == 8734) != 0 {
		goto A
	}
	if s != 101 {
		h = C
		goto h
	}
A:
	aB = C + 1
	if base.B2i32(aB < f)&base.B2i32(uint32(aB) < uint32(f)) != 0 {
		C = aB
		aA = aA + 2
		goto bm
	}
	h = f
h:
	aC = h - c
	if aC == 1 {
		goto b
	}
	if 65536 <= aC {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(l5)))
	if el <= 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn22049(m, l0, r, h, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aj = h
	bd = A
	goto x
bk:
	az = g
	goto bl
bn:
	bP = s - 43
	if 3 < uint32(bP) {
		h = C
		goto h
	}
	if bP != 1 {
		goto A
	}
	h = C
	goto h
bo:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if em <= l {
		goto bq
	}
	bU = i
	aG = l
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aG + 1
	et = *(*int32)(unsafe.Add(a, uint32(bU)))
	D = et + aG<<4
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bV
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(bV)
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = 11
	goto bp
bq:
	if l <= 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aD = Fn21879(m, l<<5)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if aD == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l < bR {
		goto bs
	}
	aE = bR
bt:
	aF = l << 1
	if aE < aF {
		goto bu
	}
	bS = aF
bv:
	bT = bS << 4
	if bT != 0 {
		goto bw
	}
bx:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if eo != 0 {
		goto by
	}
bz:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	er = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = er
	aG = es
	goto br
a:
	m.StepsLeft = b
	return 0
bs:
	aE = l
	goto bt
bu:
	bS = aE
	goto bv
bw:
	base.MemoryCopy(m, aD, bQ, bT)
	goto bx
by:
	m.StepsLeft = b - 1
	Fn21881(m, bQ)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto bz
aB:
	bW = g
	goto aC
aD:
	aH = 0
	goto aE
aG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))))
	aK = ev & 1
	goto t
aH:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+-8192)>>5))+uint32(_consts[33]))))
	ex = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[34])))
	aK = int32(uint32(ex)>>(uint(j)%32)) & 1
	goto t
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b1 < 0 {
		goto bA
	}
	b2 = b1 >> 5
bB:
	if b2 <= E {
		goto v
	}
	u = 7
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if b3&1 != 0 {
		G = 255
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = base.I32_extend16_s(b3)
	if aM < 0 {
		goto bC
	}
	ac = aM >> 5
bD:
	if c < ac {
		goto bE
	}
	b4 = ac
bF:
	b5 = 0
	if b5 <= c {
		goto bG
	}
	aN = b5
bH:
	b6 = ac - aN
	if u < b6 {
		goto bI
	}
	F = b6
bJ:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = 25349708
	eB = base.B2i32(F < u)
	aO = base.B2i32(u < F) - eB
	if F < u {
		goto bK
	}
	aP = u
bL:
	if aP <= 0 {
		G = aO
		goto i
	}
	if aM&2 != 0 {
		goto bM
	}
	b8 = eA
bN:
	b9 = aN<<1 + b8
	if b9 == b7 {
		G = aO
		goto i
	}
	aQ = b9
	ca = aP + 1
	aR = b7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if cb == cc {
		goto bP
	}
	G = int32(uint32(cb-cc)>>15) | 1
i:
	if base.I32_extend8_s(G) != 0 {
		goto v
	}
	if av != 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if ad&2 != 0 {
		goto bQ
	}
	cg = eC
bR:
	if ad&17 != 0 {
		goto bS
	}
	aS = cg
bT:
	ch = 1
	ci = E + ch
	aT = aS + ci<<(uint(ch)%32)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad < 0 {
		goto bU
	}
	cj = ad >> 5
bV:
	aU = cj - ci
	if aU <= 0 {
		H = aT
		goto j
	}
	ck = 1
	v = aT
	cl = aU + ck
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 256 <= uint32(ae) {
		goto bX
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[32]))))
	if eE&4 == 0 {
		H = v
		goto j
	}
bY:
	cm = 1
	cn = cl - cm
	if cm < cn {
		v = v + 2
		cl = cn
		goto bW
	}
	H = aT + aU<<(uint(ck)%32)
j:
	d = (H - aS) >> 1
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aV < 0 {
		goto bZ
	}
	w = aV >> 5
b0:
	if base.B2i32(w <= d)|base.B2i32(uint32(w) <= uint32(d)) != 0 {
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aV&2 != 0 {
		goto b1
	}
	co = eG
b2:
	I = d
	aW = d<<1 + co
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if uint32(x) <= 47 {
		goto b4
	}
	if base.B2i32(x == 69)|base.B2i32(uint32(x) < 58)|base.B2i32(x == 8734) != 0 {
		goto B
	}
	if x != 101 {
		n = I
		goto m
	}
B:
	aX = I + 1
	if base.B2i32(aX < w)&base.B2i32(uint32(aX) < uint32(w)) != 0 {
		I = aX
		aW = aW + 2
		goto b3
	}
	n = w
m:
	if n == d {
		goto b
	}
	if 65536 <= n-d {
		goto b5
	}
	cD = 0
	m.StepsLeft = b - 1
	Fn22049(m, l0, d, n, cD, l4, l5)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if eQ <= 0 {
		X = n
		av = 1
		goto n
	}
	z = cD
	goto c
bA:
	b2 = ey
	goto bB
bC:
	ac = ez
	goto bD
bE:
	b4 = c
	goto bF
bG:
	aN = b4
	goto bH
bI:
	F = u
	goto bJ
bK:
	aP = F
	goto bL
bM:
	b8 = l0 + 14
	goto bN
bP:
	cd = 2
	ce = 1
	cf = ca - ce
	if ce < cf {
		aQ = aQ + cd
		ca = cf
		aR = aR + cd
		goto bO
	}
	G = aO
	goto i
bQ:
	cg = g
	goto bR
bS:
	aS = 0
	goto bT
bU:
	cj = eD
	goto bV
bX:
	if uint32((ae-8234)&65535) < 65508 {
		H = v
		goto j
	}
	if 24 <= uint32((ae-8208)&65535) {
		goto bY
	}
	H = v
	goto j
bZ:
	w = eF
	goto b0
b1:
	co = g
	goto b2
b4:
	cp = x - 43
	if 3 < uint32(cp) {
		n = I
		goto m
	}
	if cp != 1 {
		goto B
	}
	n = I
	goto m
b5:
	eH = m.G0
	af = eH - 16
	m.G0 = af
	if l4 != 0 {
		goto b6
	}
b7:
	m.G0 = af + 16
	U = 8
	goto e
b6:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = d
	cq = l0 + 8
	if d < 16 {
		J = d
		goto C
	}
	cr = 15
	cs = d - cr
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aY < 0 {
		goto b8
	}
	ct = aY >> 5
b9:
	if uint32(ct) <= uint32(cs) {
		J = cr
		goto C
	}
	cu = 14
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY&2 != 0 {
		goto ca
	}
	cv = eJ
cb:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1+cv))))
	if eK&64512 == 56320 {
		goto cc
	}
	cw = 15
cd:
	J = cw
C:
	aZ = l4 + 8
	m.StepsLeft = b - 1
	Fn23039(m, cq, d-J, J, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aZ
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(aZ+J<<1))) = uint16(cx)
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if a0 < cx {
		goto ce
	}
	a1 = a0 >> 5
cf:
	cy = a1 - d
	if cy < 16 {
		ag = cy
		goto D
	}
	cz = d + 14
	if uint32(a1) <= uint32(cz) {
		ag = 15
		goto D
	}
	cA = 14
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a0&2 != 0 {
		goto cg
	}
	cB = eM
ch:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1+cB))))
	if eN&64512 == 55296 {
		goto ci
	}
	cC = 15
cj:
	ag = cC
D:
	a2 = l4 + 40
	m.StepsLeft = b - 1
	Fn23039(m, cq, d, ag, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a2
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(a2+ag<<1))) = uint16(eO)
	goto b7
b8:
	ct = eI
	goto b9
ca:
	cv = l0 + cu
	goto cb
cc:
	cw = cu
	goto cd
ce:
	a1 = eL
	goto cf
cg:
	cB = l0 + cA
	goto ch
ci:
	cC = cA
	goto cj
aJ:
	if o <= 0 {
		goto y
	}
	m.StepsLeft = b - 1
	a3 = Fn21879(m, o<<5)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if a3 == 0 {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if o < cF {
		goto ck
	}
	a4 = cF
cl:
	a5 = o << 1
	if a4 < a5 {
		goto cm
	}
	cG = a5
cn:
	cH = cG << 4
	if cH != 0 {
		goto co
	}
cp:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if eU != 0 {
		goto cq
	}
cr:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a6 = eY
	cI = eX
	goto aK
ck:
	a4 = o
	goto cl
cm:
	cG = a4
	goto cn
co:
	base.MemoryCopy(m, a3, cE, cH)
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn21881(m, cE)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto cr
aL:
	ai = e1
	goto aM
aN:
	cM = c
	goto aO
aP:
	a8 = cM
	goto aQ
aR:
	cP = t
	goto aS
aT:
	L = cP
	goto aU
aV:
	ba = L
	goto aW
aX:
	cS = l0 + 14
	goto aY
a0:
	cX = 2
	cY = 1
	cZ = cU - cY
	if cY < cZ {
		bb = bb + cX
		cU = cZ
		bc = bc + cX
		goto aZ
	}
	N = a9
	goto f
a1:
	c0 = A
	goto a2
cs:
	do = 1
	m.StepsLeft = b - 1
	fj = Fn22042(m, l0, c8, do, l3+1, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fl <= 0 {
		X = fj
		av = do
		A = bd
		goto n
	}
	z = be
	goto c
a3:
	c1 = g
	goto a4
a5:
	bf = 0
	goto a6
a7:
	c2 = e6
	goto a8
ba:
	if uint32((al-8234)&65535) < 65508 {
		O = y
		goto g
	}
	if 24 <= uint32((al-8208)&65535) {
		goto bb
	}
	O = y
	goto g
bc:
	c9 = e8
	goto bd
be:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bi&2 != 0 {
		goto ct
	}
	da = e9
cu:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(da+c7))))
	if fa == 123 {
		goto cs
	}
	goto bf
ct:
	da = g
	goto cu
bg:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	db = l0 + 8
	if c < 16 {
		P = c
		goto E
	}
	dc = 15
	dd = c - dc
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bj < 0 {
		goto cv
	}
	de = bj >> 5
cw:
	if uint32(de) <= uint32(dd) {
		P = dc
		goto E
	}
	df = 14
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bj&2 != 0 {
		goto cx
	}
	dg = fd
cy:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1+dg))))
	if fe&64512 == 56320 {
		goto cz
	}
	dh = 15
cA:
	P = dh
E:
	bk = l4 + 8
	m.StepsLeft = b - 1
	Fn23039(m, db, c-P, P, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bk
	di = 0
	*(*uint16)(unsafe.Add(a, uint32(bk+P<<1))) = uint16(di)
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bl < di {
		goto cB
	}
	bm = bl >> 5
cC:
	dj = bm - c
	if dj < 16 {
		an = dj
		goto F
	}
	dk = c + 14
	if uint32(bm) <= uint32(dk) {
		an = 15
		goto F
	}
	dl = 14
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bl&2 != 0 {
		goto cD
	}
	dm = fg
cE:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1+dm))))
	if fh&64512 == 55296 {
		goto cF
	}
	dn = 15
cG:
	an = dn
F:
	bn = l4 + 40
	m.StepsLeft = b - 1
	Fn23039(m, db, c, an, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bn
	fi = 0
	*(*uint16)(unsafe.Add(a, uint32(bn+an<<1))) = uint16(fi)
	goto bh
cv:
	de = fc
	goto cw
cx:
	dg = l0 + df
	goto cy
cz:
	dh = df
	goto cA
cB:
	bm = ff
	goto cC
cD:
	dm = l0 + dl
	goto cE
cF:
	dn = dl
	goto cG
ay:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	dp = l0 + 8
	if c < 16 {
		Q = c
		goto G
	}
	dq = 15
	dr = c - dq
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bo < 0 {
		goto cH
	}
	ds = bo >> 5
cI:
	if uint32(ds) <= uint32(dr) {
		Q = dq
		goto G
	}
	dt = 14
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo&2 != 0 {
		goto cJ
	}
	du = fo
cK:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1+du))))
	if fp&64512 == 56320 {
		goto cL
	}
	dv = 15
cM:
	Q = dv
G:
	bp = l4 + 8
	m.StepsLeft = b - 1
	Fn23039(m, dp, c-Q, Q, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bp
	dw = 0
	*(*uint16)(unsafe.Add(a, uint32(bp+Q<<1))) = uint16(dw)
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bq < dw {
		goto cN
	}
	br = bq >> 5
cO:
	dx = br - c
	if dx < 16 {
		ap = dx
		goto H
	}
	dy = c + 14
	if uint32(br) <= uint32(dy) {
		ap = 15
		goto H
	}
	dz = 14
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq&2 != 0 {
		goto cP
	}
	dA = fr
cQ:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(dy<<1+dA))))
	if fs&64512 == 55296 {
		goto cR
	}
	dB = 15
cS:
	ap = dB
H:
	bs = l4 + 40
	m.StepsLeft = b - 1
	Fn23039(m, dp, c, ap, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bs
	ft = 0
	*(*uint16)(unsafe.Add(a, uint32(bs+ap<<1))) = uint16(ft)
	goto az
cH:
	ds = fn
	goto cI
cJ:
	du = l0 + dt
	goto cK
cL:
	dv = dt
	goto cM
cN:
	br = fq
	goto cO
cP:
	dA = l0 + dz
	goto cQ
cR:
	dB = dz
	goto cS
Y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l2
	dC = l0 + 8
	if l2 < 16 {
		R = l2
		goto I
	}
	dD = 15
	dE = l2 - dD
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bt < 0 {
		goto cT
	}
	dF = bt >> 5
cU:
	if uint32(dF) <= uint32(dE) {
		R = dD
		goto I
	}
	dG = 14
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bt&2 != 0 {
		goto cV
	}
	dH = fw
cW:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1+dH))))
	if fx&64512 == 56320 {
		goto cX
	}
	dI = 15
cY:
	R = dI
I:
	bu = l4 + 8
	m.StepsLeft = b - 1
	Fn23039(m, dC, l2-R, R, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bu
	dJ = 0
	*(*uint16)(unsafe.Add(a, uint32(bu+R<<1))) = uint16(dJ)
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bv < dJ {
		goto cZ
	}
	bw = bv >> 5
c0:
	dK = bw - l2
	if dK < 16 {
		ar = dK
		goto J
	}
	dL = l2 + 14
	if uint32(bw) <= uint32(dL) {
		ar = 15
		goto J
	}
	dM = 14
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bv&2 != 0 {
		goto c1
	}
	dN = fz
c2:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(dL<<1+dN))))
	if fA&64512 == 55296 {
		goto c3
	}
	dO = 15
c4:
	ar = dO
J:
	bx = l4 + 40
	m.StepsLeft = b - 1
	Fn23039(m, dC, l2, ar, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bx
	fB = 0
	*(*uint16)(unsafe.Add(a, uint32(bx+ar<<1))) = uint16(fB)
	goto Z
cT:
	dF = fv
	goto cU
cV:
	dH = l0 + dG
	goto cW
cX:
	dI = dG
	goto cY
cZ:
	bw = fy
	goto c0
c1:
	dN = l0 + dM
	goto c2
c3:
	dO = dM
	goto c4
ab:
	dR = l0 + 14
	goto ac
ad:
	as = fD
	goto ae
af:
	bz = S
	goto ag
ah:
	bA = S
	goto ai
aj:
	bC = fE
	goto ak
al:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bB&2 != 0 {
		goto c5
	}
	dX = fF
c6:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+28)))
	if fG&64512 == 55296 {
		goto c7
	}
	dY = 15
c8:
	T = dY
	goto am
c5:
	dX = g
	goto c6
c7:
	dY = 14
	goto c8
an:
	d1 = l0 + 14
	goto ao
ap:
	au = fI
	goto aq
ar:
	bD = dZ
	goto as
at:
	d5 = T
	goto au
av:
	bE = d5
	goto aw
}
