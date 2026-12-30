//go:build !arm64 && !amd64

package p24

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p18"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var fp, lC, c, B, fq, fr, am, z, fs, ft, fu, h, j, k, l, f int32
	var fv, ay, fw, fx, bR, cI, lD, fy, cJ, lE, T, cK, bS, fz, lF, lG int32
	var fA, fB, cL, fC, lH, lI, aX, aY, az, aZ, cM, fD, fE, fF, a0, fG int32
	var cN, cO, fH, fI, fJ, fK, L, a1, U, lJ, cP, lK, lL, fL, fM, fN int32
	var fO, lM, cQ, bT, cR, fP, fQ, aA, aB, bU, bV, lN, cS, lO, fR, fS int32
	var lP, fT, fU, lQ, fV, fW, fX, fY, fZ, f0, f1, f2, f3, N, cT, lR int32
	var f4, t, an, d, i, lS, f5, lT, cU, lU, f6, f7, f8, f9, ga, gb int32
	var gc, gd, cV, cW, ge, gf, cX, cY, lV, gg, ao, O, e, cZ, bW, gh int32
	var gi, n, aC, gj, gk, c0, bX, g, gl, c1, gm, C, V, lW, lX, lY int32
	var lZ, l5, l6, l7, gn, gp, bY, a2, c2, gq, gr, gs, bZ, l8, l9, gt int32
	var c3, ma, b0, c4, gu, gv, gw, gx, gy, a3, a4, gz, c5, mb, c6, b1 int32
	var gA, c7, gB, gC, mc, W, G, X, Y, Z, c8, gD, gE, md, gF, gG int32
	var gH, gI, gJ, me, mf, mg, gK, gL, aD, gM, c9, gN, b2, da, db, gO int32
	var mh, mi, gP, mj, gQ, dc, dd, a5, de, gR, gS, mk, b3, df, H, ml int32
	var gT, dg, gU, dh, mm, di, dj, mn, mo, ap, mp, gV, mq, dk, gW, aa int32
	var aE, b4, gX, gY, gZ, g0, a6, g1, dl, g2, g3, aF, a7, dm, mr, dn int32
	var g4, ms, mt, do, mu, g5, dp, mv, mw, b5, mx, my, g6, g7, g8, g9 int32
	var ha, mz, a8, dq, mA, dr, hb, mB, mC, ds, hc, mD, mE, hd, he, a9 int32
	var mF, ab, hf, hg, dt, mG, mH, hh, hi, hj, hk, hl, ba, hm, hn, ho int32
	var mI, hp, hq, hr, aq, b6, ar, b7, mJ, hs, D, du, ht, mK, bb, dv int32
	var bc, mL, as, hu, hv, mM, bd, hw, hx, mN, hy, be, dw, hz, hA, hB int32
	var hC, bf, dx, dy, aG, hD, dz, hE, b8, hF, hG, bg, bh, hH, mO, mP int32
	var b9, dA, dB, dC, mQ, hI, at, hJ, aH, hK, hL, bi, mR, hM, hN, ca int32
	var hO, hP, dD, hQ, mS, dE, cb, dF, mT, dG, dH, dI, hR, dJ, ac, I int32
	var hS, hT, hU, hV, hW, hX, aI, hY, hZ, h0, h1, h2, h3, h4, dK, P int32
	var dL, dM, h5, h6, h7, h8, h9, dN, ia, ib, ic, id, ie, ig, au, dO int32
	var ih, cc, ii, mU, ij, mV, ik, il, im, in, io, ip, dP, bj, iq, aJ int32
	var cd, ir, dQ, mW, is, it, bk, dR, iu, iv, iw, ix, iy, iz, ce, cf int32
	var cg, iA, iB, dS, J, A, K, dT, mX, iC, iD, mY, iE, dU, iF, iG int32
	var bl, iH, ch, iI, iJ, dV, iK, mZ, iL, iM, iN, iO, m0, bm, iP, dW int32
	var iQ, dX, iR, dY, iS, dZ, iT, u, aK, bn, d0, iU, iV, d1, m1, iW int32
	var iX, iY, ci, iZ, i0, i1, d2, i2, i3, m2, i4, d3, cj, d4, i5, ck int32
	var d5, i6, i7, i8, d6, i9, d7, ad, bo, d8, m3, d9, ja, m4, m5, ea int32
	var jb, m6, m7, m8, m9, bp, eb, na, ec, jc, nb, nc, ed, jd, nd, ne int32
	var cl, bq, je, cm, ee, jf, jg, jh, nf, cn, ji, jj, jk, ng, ef, eg int32
	var jl, br, jm, aL, nh, ni, co, nj, nk, eh, bs, jn, cp, jo, jp, jq int32
	var bt, jr, js, nl, jt, ju, ei, jv, ej, jw, ek, nm, jx, jy, nn, el int32
	var jz, cq, jA, no, jB, cr, bu, jC, cs, jD, em, en, jE, np, nq, aM int32
	var eo, jF, nr, ns, ep, nt, nu, aN, eq, nv, jG, nw, ct, jH, er, jI int32
	var nx, ny, nz, bv, es, nA, et, jJ, nB, nC, eu, jK, nD, nE, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, nF, jY, nG, jZ, bw int32
	var j0, nH, j1, bx, cu, j2, cv, j3, ev, ew, j4, nI, nJ, ex, j5, j6 int32
	var ey, nK, j7, j8, by, nL, bz, ez, bA, j9, ka, av, kb, nM, nN, kc int32
	var nO, bB, kd, ke, kf, eA, kg, nP, bC, kh, ki, kj, kk, bD, kl, km int32
	var kn, nQ, eB, ko, kp, kq, kr, bE, ks, kt, eC, ku, bF, kv, eD, ae int32
	var bG, eE, nR, eF, kw, nS, nT, eG, kx, nU, nV, nW, nX, bH, eH, nY int32
	var eI, ky, nZ, n0, eJ, kz, n1, n2, n3, n4, aO, eK, n5, eL, kA, n6 int32
	var n7, eM, kB, n8, n9, oa, ob, bI, eN, oc, eO, kC, od, oe, eP, kD int32
	var of, og, kE, kF, aP, aw, af, ag, aQ, aR, bJ, cw, ah, ai, eQ, bK int32
	var eR, oh, eS, kG, oi, oj, eT, kH, ok, ol, om, on, bL, eU, oo, eV int32
	var kI, op, oq, eW, kJ, or, os, bM, eX, ot, eY, kK, ou, ov, eZ, kL int32
	var ow, ox, oy, oz, bN, e0, oA, e1, kM, oB, oC, e2, kN, oD, oE, aS int32
	var oF, oG, oH, kO, e3, kP, kQ, e4, kR, cx, kS, aT, cy, kT, e5, e6 int64
	var kU, kV, q, cz, o, aU, Q, e7, kW, kX, kY, kZ, k0, k1, k2, oI int64
	var oJ, oK, oL, cA, cB, k3, k4, E, v, w, e8, k5, oM, oN, k6, k7 int64
	var bO, cC, cD, k8, e9, fa, oO, oP, k9, la, oQ, oR, oS, oT, oU, oV int64
	var r, ax, R, fb, lb, lc, oW, fc, ld, fd, oX, le, lf, S, cE, lg int64
	var lh, li, cF, F, fe, lj, aV, aj, ff, lk, fg, ll, lm, ln, lo, lp int64
	var fh, fi, lq, lr, ak, al, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int64
	var o8, o9, pa, pb, ls, lt, bP, bQ, lu, pc, pd, pe, pf, pg, ph, pi int64
	var pj, pk, pl, pm, pn, fj, fk, aW, cG, cH, lv, fl, fm, lw, po, lx int64
	var pp, ly, lz, pq, pr, ps, pt, pu, pv, s, x, p, fn, lA, y, fo int64
	var lB int64
	_, _, _ = lN, mJ, mX
	fp = 0
	lC = m.G0
	c = lC - 8128
	m.G0 = c
	B = c + 448
	fq = c + 447
	fr = B | 8
	am = B | 9
	z = c + 408
	fs = l1
	ft = fp
	fu = fp
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = fs
	j = 0
	k = ft
	l = fu
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k^2147483647 < j {
		goto c
	}
	f = j + k
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if fv != 0 {
		goto aw
	}
	if l0 != 0 {
		aS = f
		goto i
	}
	if l == 0 {
		goto ax
	}
	fV = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	if fV == 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+16, fV, l2)
	b = m.M
	a = m.StepsLeft
	fW = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if fW == 0 {
		goto az
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+32, fW, l2)
	b = m.M
	a = m.StepsLeft
	fX = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	if fX == 0 {
		goto aA
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+48, fX, l2)
	b = m.M
	a = m.StepsLeft
	fY = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	if fY == 0 {
		goto aB
	}
	m.StepsLeft = a - 1
	Fn38(m, l3 - -64, fY, l2)
	b = m.M
	a = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	if fZ == 0 {
		goto aC
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+80, fZ, l2)
	b = m.M
	a = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(b, uint32(l4)+24))
	if f0 == 0 {
		goto aD
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+96, f0, l2)
	b = m.M
	a = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(b, uint32(l4)+28))
	if f1 == 0 {
		goto aE
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+112, f1, l2)
	b = m.M
	a = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	if f2 == 0 {
		goto aF
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+128, f2, l2)
	b = m.M
	a = m.StepsLeft
	f3 = *(*int32)(unsafe.Add(b, uint32(l4)+36))
	if f3 == 0 {
		goto aG
	}
	m.StepsLeft = a - 1
	Fn38(m, l3+144, f3, l2)
	b = m.M
	a = m.StepsLeft
	aS = 1
i:
	m.G0 = c + 8128
	m.StepsLeft = a
	return aS
l:
	aS = -1
	goto i
aH:
	*(*int32)(unsafe.Add(b, _consts[0])) = 61
	goto l
c:
	goto aH
f:
	bJ = aP - aw
	if bJ < ag {
		goto aI
	}
	cw = bJ
aJ:
	if af^2147483647 < cw {
		goto c
	}
	ah = af + cw
	if ah < d {
		goto aK
	}
	ai = ah
aL:
	if uint32(fz) < uint32(ai) {
		goto c
	}
	eQ = aQ & 73728
	if eQ|base.B2i32(d <= ah) != 0 {
		goto D
	}
	bK = ai - ah
	eR = 256
	oh = base.B2i32(uint32(bK) < uint32(eR))
	if uint32(bK) < uint32(eR) {
		goto aM
	}
	eS = eR
aN:
	if eS != 0 {
		goto aO
	}
aP:
	if oh == 0 {
		goto aQ
	}
	kH = bK
aR:
	ok = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ok&32 != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+496, kH, l0)
	b = m.M
	a = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
D:
	om = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if om&32 == 0 {
		goto aS
	}
aT:
	if base.B2i32(eQ != 65536)|base.B2i32(d <= ah) != 0 {
		goto E
	}
	bL = ai - ah
	eU = 256
	oo = base.B2i32(uint32(bL) < uint32(eU))
	if uint32(bL) < uint32(eU) {
		goto aU
	}
	eV = eU
aV:
	if eV != 0 {
		goto aW
	}
aX:
	if oo == 0 {
		goto aY
	}
	kJ = bL
aZ:
	or = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if or&32 != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+496, kJ, l0)
	b = m.M
	a = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
E:
	if ag <= bJ {
		goto F
	}
	bM = cw - bJ
	eX = 256
	ot = base.B2i32(uint32(bM) < uint32(eX))
	if uint32(bM) < uint32(eX) {
		goto a0
	}
	eY = eX
a1:
	if eY != 0 {
		goto a2
	}
a3:
	if ot == 0 {
		goto a4
	}
	kL = bM
a5:
	ow = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ow&32 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+496, kL, l0)
	b = m.M
	a = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
F:
	oy = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oy&32 == 0 {
		goto a6
	}
a7:
	if base.B2i32(eQ != 8192)|base.B2i32(d <= ah) != 0 {
		h = n
		j = ai
		k = f
		l = i
		goto b
	}
	bN = ai - ah
	e0 = 256
	oA = base.B2i32(uint32(bN) < uint32(e0))
	if uint32(bN) < uint32(e0) {
		goto a8
	}
	e1 = e0
a9:
	if e1 != 0 {
		goto ba
	}
bb:
	if oA == 0 {
		goto bc
	}
	kN = bN
bd:
	oD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oD&32 != 0 {
		h = n
		j = ai
		k = f
		l = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+496, kN, l0)
	b = m.M
	a = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	h = n
	j = ai
	k = f
	l = i
	goto b
G:
	*(*uint8)(unsafe.Add(b, uint32(c)+407)) = uint8(kF)
	aP = z
	aw = c + 407
	af = 0
	ag = 1
	aQ = bX
	aR = 8414141
	goto f
H:
	jM = 26
	jN = aE + C<<(uint(jM)%32)>>31&9
	if uint32(jM) < uint32(e) {
		fj = v
		fk = E
		goto I
	}
	jO = 27 - e
	jP = jO & 7
	if jP == 0 {
		goto be
	}
	jQ = e - 27
	jR = jP
	lm = 4612530443357519872
	ln = 0
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn24582(m, c+240, ln, lm, 0, 4612530443357519872)
	b = m.M
	a = m.StepsLeft
	jS = 1
	jT = jQ + jS
	lo = *(*int64)(unsafe.Add(b, uint32(c)+248))
	lp = *(*int64)(unsafe.Add(b, uint32(c)+240))
	jU = jR - jS
	if jU != 0 {
		jQ = jT
		jR = jU
		lm = lo
		ln = lp
		goto bf
	}
	jV = 0 - jT
	fh = lo
	fi = lp
bg:
	if uint32(e) <= 19 {
		goto bh
	}
	bP = fh
	bQ = fi
bi:
	nF = int32(*(*uint8)(unsafe.Add(b, uint32(jN))))
	if nF == 45 {
		goto bj
	}
	m.StepsLeft = a - 1
	Fn24574(m, c+96, E, v, bQ, bP)
	b = m.M
	a = m.StepsLeft
	j0 = c + 80
	pi = *(*int64)(unsafe.Add(b, uint32(c)+96))
	pj = *(*int64)(unsafe.Add(b, uint32(c)+104))
	nH = m.G0
	j1 = 16
	bx = nH - j1
	m.G0 = bx
	m.StepsLeft = a - 1
	Fn24574(m, bx, pi, pj, bQ, bP^int64(-9223372036854775807-1))
	b = m.M
	a = m.StepsLeft
	pk = *(*int64)(unsafe.Add(b, uint32(bx)+8))
	pl = *(*int64)(unsafe.Add(b, uint32(bx)))
	*(*int64)(unsafe.Add(b, uint32(j0))) = pl
	*(*int64)(unsafe.Add(b, uint32(j0)+8)) = pk
	m.G0 = bx + j1
	pm = *(*int64)(unsafe.Add(b, uint32(c)+88))
	pn = *(*int64)(unsafe.Add(b, uint32(c)+80))
	fj = pm
	fk = pn
I:
	cu = *(*int32)(unsafe.Add(b, uint32(c)+492))
	if cu != 0 {
		goto bk
	}
	nJ = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+447)) = uint8(nJ)
	ex = fq
bl:
	j5 = 2
	j6 = aa | j5
	ey = ex - j5
	nK = C + 15
	*(*uint8)(unsafe.Add(b, uint32(ey))) = uint8(nK)
	if cu < 0 {
		goto bm
	}
	j7 = 43
bn:
	*(*uint8)(unsafe.Add(b, uint32(ex-1))) = uint8(j7)
	j8 = 0
	by = c + 448
	aW = fj
	cG = fk
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nL = m.G0
	bz = nL - 16
	m.G0 = bz
	ez = base.I32_wrap_i64(int64(uint64(aW)>>48)) & 32767
	if uint32(ez) < 16383 {
		av = 0
		goto J
	}
	if uint32(ez-16415) <= 4294967263 {
		av = base.I32_wrap_i64(aW>>63) ^ 2147483647
		goto J
	}
	cH = aW&281474976710655 | 281474976710656
	bA = 16495 - ez
	if bA&64 != 0 {
		goto bp
	}
	if bA == 0 {
		fl = cG
		fm = cH
		goto K
	}
	lv = base.I64_extend_i32_u(bA)
	fl = cH<<(uint(base.I64_extend_i32_u(64-bA))%64) | int64(uint64(cG)>>(uint(lv)%64))
	fm = int64(uint64(cH) >> (uint(lv) % 64))
K:
	*(*int64)(unsafe.Add(b, uint32(bz))) = fl
	*(*int64)(unsafe.Add(b, uint32(bz)+8)) = fm
	j9 = *(*int32)(unsafe.Add(b, uint32(bz)))
	if 0 <= aW {
		goto bq
	}
	ka = 0 - j9
br:
	av = ka
J:
	kb = 16
	m.G0 = bz + kb
	nM = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[1]))))
	nN = nM | C&32
	*(*uint8)(unsafe.Add(b, uint32(by))) = uint8(nN)
	kc = c + 32
	nO = m.G0
	bB = nO - kb
	m.G0 = bB
	if av != 0 {
		goto bs
	}
	ly = 0
	lz = 0
bt:
	*(*int64)(unsafe.Add(b, uint32(kc))) = lz
	*(*int64)(unsafe.Add(b, uint32(kc)+8)) = ly
	m.G0 = bB + 16
	eA = 16
	kg = c + eA
	pq = *(*int64)(unsafe.Add(b, uint32(c)+32))
	pr = *(*int64)(unsafe.Add(b, uint32(c)+40))
	nP = m.G0
	bC = nP - eA
	m.G0 = bC
	m.StepsLeft = a - 1
	Fn24574(m, bC, cG, aW, pq, pr^int64(-9223372036854775807-1))
	b = m.M
	a = m.StepsLeft
	ps = *(*int64)(unsafe.Add(b, uint32(bC)+8))
	pt = *(*int64)(unsafe.Add(b, uint32(bC)))
	*(*int64)(unsafe.Add(b, uint32(kg))) = pt
	*(*int64)(unsafe.Add(b, uint32(kg)+8)) = ps
	m.G0 = bC + eA
	pu = *(*int64)(unsafe.Add(b, uint32(c)+16))
	pv = *(*int64)(unsafe.Add(b, uint32(c)+24))
	s = 0
	m.StepsLeft = a - 1
	Fn24582(m, c, pu, pv, s, 4612530443357519872)
	b = m.M
	a = m.StepsLeft
	x = *(*int64)(unsafe.Add(b, uint32(c)))
	p = *(*int64)(unsafe.Add(b, uint32(c)+8))
	fn = p & 9223372036854775807
	lA = 9223090561878065152
	if fn == lA {
		goto bu
	}
	kh = base.B2i32(uint64(lA) < uint64(fn))
bv:
	if kh != 0 {
		kk = 1
		goto bw
	}
	if x|s|(fn|0) == 0 {
		goto bx
	}
	if 0 <= p&s {
		goto by
	}
	if p == s {
		goto bz
	}
	kj = base.B2i32(s < p)
bA:
	if kj != 0 {
		goto bB
	}
	kk = base.B2i32(x^s|(p^s) != 0)
bw:
	bD = kk
m:
	kl = 0
	km = 1
	kn = by + km
	if base.B2i32(g&8 == j8)&base.B2i32(e <= j8)&base.B2i32(bD == kl)|base.B2i32(kn-(c+448) != km) == kl {
		goto bC
	}
	eB = kn
bD:
	y = 0
	fo = p & 9223372036854775807
	lB = 9223090561878065152
	if fo == lB {
		goto bE
	}
	ko = base.B2i32(uint64(lB) < uint64(fo))
bF:
	if ko != 0 {
		kr = 1
		goto bG
	}
	if x|y|(fo|0) == 0 {
		goto bH
	}
	if 0 <= p&y {
		goto bI
	}
	if p == y {
		goto bJ
	}
	kq = base.B2i32(y < p)
bK:
	if kq != 0 {
		goto bL
	}
	kr = base.B2i32(x^y|(p^y) != 0)
bG:
	bE = kr
n:
	if bE != 0 {
		by = eB
		aW = p
		cG = x
		goto bo
	}
	ks = B - ey
	kt = ks + j6
	if 2147483645-kt < e {
		goto c
	}
	eC = g & 73728
	ku = 2
	bF = eB - (c + 448)
	if bF-ku < e {
		goto bM
	}
	kv = bF
bN:
	if e != 0 {
		goto bO
	}
	eD = bF
bP:
	ae = eD + kt
	if eC|base.B2i32(d <= ae) != 0 {
		goto L
	}
	bG = d - ae
	eE = 256
	nR = base.B2i32(uint32(bG) < uint32(eE))
	if uint32(bG) < uint32(eE) {
		goto bQ
	}
	eF = eE
bR:
	if eF != 0 {
		goto bS
	}
bT:
	if nR == 0 {
		goto bU
	}
	kx = bG
bV:
	nU = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nU&32 != 0 {
		goto L
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, kx, l0)
	b = m.M
	a = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
L:
	nW = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nW&32 == 0 {
		goto bW
	}
bX:
	if base.B2i32(eC != 65536)|base.B2i32(d <= ae) != 0 {
		goto M
	}
	bH = d - ae
	eH = 256
	nY = base.B2i32(uint32(bH) < uint32(eH))
	if uint32(bH) < uint32(eH) {
		goto bY
	}
	eI = eH
bZ:
	if eI != 0 {
		goto b0
	}
b1:
	if nY == 0 {
		goto b2
	}
	kz = bH
b3:
	n1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n1&32 != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, kz, l0)
	b = m.M
	a = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
M:
	n3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n3&32 == 0 {
		goto b4
	}
b5:
	aO = eD - bF
	if aO <= 0 {
		goto N
	}
	eK = 256
	n5 = base.B2i32(uint32(aO) < uint32(eK))
	if uint32(aO) < uint32(eK) {
		goto b6
	}
	eL = eK
b7:
	if eL != 0 {
		goto b8
	}
b9:
	if n5 == 0 {
		goto ca
	}
	kB = aO
cb:
	n8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n8&32 != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, kB, l0)
	b = m.M
	a = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
N:
	oa = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oa&32 == 0 {
		goto cc
	}
cd:
	if base.B2i32(eC != 8192)|base.B2i32(d <= ae) != 0 {
		goto O
	}
	bI = d - ae
	eN = 256
	oc = base.B2i32(uint32(bI) < uint32(eN))
	if uint32(bI) < uint32(eN) {
		goto ce
	}
	eO = eN
cf:
	if eO != 0 {
		goto cg
	}
ch:
	if oc == 0 {
		goto ci
	}
	kD = bI
cj:
	of = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if of&32 != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, kD, l0)
	b = m.M
	a = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
O:
	if ae < d {
		goto ck
	}
	kE = ae
cl:
	h = n
	j = kE
	k = f
	l = i
	goto b
v:
	if base.B2i32(d7 != 8192)|base.B2i32(d <= ad) != 0 {
		goto P
	}
	bv = d - ad
	es = 256
	nA = base.B2i32(uint32(bv) < uint32(es))
	if uint32(bv) < uint32(es) {
		goto cm
	}
	et = es
cn:
	if et != 0 {
		goto co
	}
cp:
	if nA == 0 {
		goto cq
	}
	jK = bv
cr:
	nD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nD&32 != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, jK, l0)
	b = m.M
	a = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
P:
	if ad < d {
		goto cs
	}
	jL = ad
ct:
	h = n
	j = jL
	k = f
	l = i
	goto b
cu:
	if u < 0 {
		er = u
		goto Q
	}
	if uint32(J) < uint32(K) {
		goto cv
	}
	jB = J + 4
cw:
	cr = J
	bu = u
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jC = *(*int32)(unsafe.Add(b, uint32(cr)))
	if jC != 0 {
		goto cy
	}
	nq = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+456)) = uint8(nq)
	aM = fr
cz:
	if J != cr {
		goto cA
	}
	nr = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nr&32 == 0 {
		goto cB
	}
cC:
	ep = aM + 1
	if bu|bn == 0 {
		aN = ep
		goto o
	}
	nt = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nt&32 != 0 {
		aN = ep
		goto o
	}
	m.StepsLeft = a - 1
	Fn24519(m, 8980623, 1, l0)
	b = m.M
	a = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	aN = ep
o:
	eq = am - aN
	nv = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nv&32 == 0 {
		goto cD
	}
cE:
	ct = bu - eq
	jH = cr + 4
	if uint32(jB) <= uint32(jH) {
		er = ct
		goto Q
	}
	if 0 <= ct {
		cr = jH
		bu = ct
		goto cx
	}
	er = ct
Q:
	jI = 18
	m.StepsLeft = a - 1
	Fn39(m, l0, 48, er+jI, jI, 0)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ny&32 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn24519(m, d6, B-d6, l0)
	b = m.M
	a = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	goto v
cF:
	aP = z
	aw = h
	af = 0
	ag = e
	aQ = g
	aR = 8414141
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[0])) = 28
	goto l
j:
	lS = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if lS != 46 {
		goto cG
	}
	f5 = int32(*(*int8)(unsafe.Add(b, uint32(t)+1)))
	if f5 == 42 {
		goto cH
	}
	gb = t + 1
	gc = f5 - 48
	if 9 < uint32(gc) {
		goto cI
	}
	gd = gb
	cV = 0
	cW = gc
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(cV) <= 214748364 {
		goto cK
	}
	cX = -1
cL:
	cY = gd + 1
	lV = int32(*(*int8)(unsafe.Add(b, uint32(cY))))
	gg = lV - 48
	if uint32(gg) < 10 {
		gd = cY
		cV = cX
		cW = gg
		goto cJ
	}
	ao = cY
	O = 1
	e = cX
h:
	cZ = ao
	bW = 0
cM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gh = int32(*(*int8)(unsafe.Add(b, uint32(cZ))))
	if uint32(gh-123) < 4294967238 {
		goto g
	}
	gi = 1
	n = cZ + gi
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(bW*58+gh)+uint32(_consts[2]))))
	if uint32((aC-gi)&255) < 8 {
		cZ = n
		bW = aC
		goto cM
	}
	if aC != 27 {
		goto cN
	}
	if 0 <= az {
		goto g
	}
	gk = 0
	if l0 == gk {
		h = n
		j = gk
		k = f
		l = i
		goto b
	}
R:
	c0 = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c0&32 != 0 {
		goto l
	}
	bX = an & -65537
	if an&8192 != 0 {
		goto cO
	}
	g = an
cP:
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(n-1))))
	c1 = base.I32_extend8_s(gl)
	if gl&15 == 3 {
		goto cQ
	}
	gm = c1
cR:
	if bW != 0 {
		goto cS
	}
	C = c1
cT:
	switch C - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cU
	default:
		goto cF
	case 2:
		goto cV
	case 18:
		goto cW
	case 23, 55:
		bY = e
		a2 = g
		c2 = C
		goto S
	case 34:
		goto cX
	case 35, 40:
		goto cY
	case 44:
		goto cZ
	case 45:
		goto c0
	case 46:
		goto c1
	case 47:
		goto c2
	case 50:
		goto c3
	case 52:
		goto c4
	}
aw:
	ay = h
	fw = fv
c5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fx = fw & 255
	if fx != 0 {
		goto c6
	}
	T = ay
	cK = ay
T:
	bS = cK - h
	fz = f ^ 2147483647
	if fz < bS {
		goto c
	}
	if l0 == 0 {
		goto U
	}
	lF = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if lF&32 != 0 {
		goto U
	}
	m.StepsLeft = a - 1
	Fn24519(m, h, bS, l0)
	b = m.M
	a = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
U:
	if bS != 0 {
		h = T
		j = bS
		k = f
		goto b
	}
	fA = T + 1
	fB = -1
	cL = int32(*(*int8)(unsafe.Add(b, uint32(T)+1)))
	fC = cL - 48
	if 9 < uint32(fC) {
		aX = fA
		aY = cL
		az = fB
		aZ = l
		goto V
	}
	lH = int32(*(*uint8)(unsafe.Add(b, uint32(T)+2)))
	if lH != 36 {
		aX = fA
		aY = cL
		az = fB
		aZ = l
		goto V
	}
	lI = int32(*(*int8)(unsafe.Add(b, uint32(T)+3)))
	aX = T + 3
	aY = lI
	az = fC
	aZ = 1
V:
	cM = 0
	fD = aY - 32
	if 31 < uint32(fD) {
		goto c7
	}
	fE = int32(1) << (uint(fD) % 32)
	if fE&75913 == 0 {
		goto c8
	}
	fF = fE
	a0 = aX + 1
	fG = cM
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cN = fF | fG
	cO = int32(*(*int8)(unsafe.Add(b, uint32(a0))))
	fH = 32
	fI = cO - fH
	if uint32(fH) <= uint32(fI) {
		L = a0
		a1 = cO
		U = cN
		goto w
	}
	fJ = 1
	fK = fJ << (uint(fI) % 32)
	if fK&75913 != 0 {
		fF = fK
		a0 = a0 + fJ
		fG = cN
		goto c9
	}
	L = a0
	a1 = cO
	U = cN
w:
	if a1 == 42 {
		goto da
	}
	fP = 0
	fQ = a1 - 48
	if 9 < uint32(fQ) {
		t = L
		an = U
		d = fP
		i = aZ
		goto j
	}
	aA = L
	aB = fQ
	bU = fP
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bU) <= 214748364 {
		goto db
	}
	lP = int32(*(*int8)(unsafe.Add(b, uint32(aA)+1)))
	fT = lP - 48
	if uint32(fT) < 10 {
		aA = aA + 1
		aB = fT
		bU = -1
		goto W
	}
	goto c
dc:
	fU = ay + 1
	lQ = int32(*(*uint8)(unsafe.Add(b, uint32(fU))))
	ay = fU
	fw = lQ
	goto c5
c6:
	if fx != 37 {
		goto dc
	}
	bR = ay
	cI = ay
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lD = int32(*(*uint8)(unsafe.Add(b, uint32(bR+1))))
	if lD != 37 {
		T = bR
		cK = cI
		goto T
	}
	fy = cI + 1
	cJ = bR + 2
	lE = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if lE == 37 {
		bR = cJ
		cI = fy
		goto dd
	}
	T = cJ
	cK = fy
	goto T
a:
	m.StepsLeft = a
	return 0
c7:
	L = aX
	a1 = aY
	U = cM
	goto w
c8:
	L = aX
	a1 = aY
	U = cM
	goto w
da:
	lJ = int32(*(*int8)(unsafe.Add(b, uint32(L)+1)))
	cP = lJ - 48
	if 9 < uint32(cP) {
		goto X
	}
	lK = int32(*(*uint8)(unsafe.Add(b, uint32(L)+2)))
	if lK != 36 {
		goto X
	}
	if l0 == 0 {
		goto de
	}
	lL = *(*int32)(unsafe.Add(b, uint32(l3+cP<<4)))
	fL = lL
df:
	cQ = L + 3
	bT = fL
	cR = 1
dg:
	if 0 <= bT {
		t = cQ
		an = U
		d = bT
		i = cR
		goto j
	}
	t = cQ
	an = U | 8192
	d = 0 - bT
	i = cR
	goto j
X:
	if aZ != 0 {
		goto g
	}
	fM = L + 1
	if l0 == 0 {
		goto dh
	}
	fO = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = fO + 4
	lM = *(*int32)(unsafe.Add(b, uint32(fO)))
	cQ = fM
	bT = lM
	cR = 0
	goto dg
de:
	*(*int32)(unsafe.Add(b, uint32(l4+cP<<2))) = 10
	fL = 0
	goto df
dh:
	fN = 0
	t = fM
	an = U
	d = fN
	i = fN
	goto j
db:
	bV = bU * 10
	lN = base.B2i32(uint32(bV^2147483647) < uint32(aB))
	if uint32(bV^2147483647) < uint32(aB) {
		goto di
	}
	cS = bV + aB
dj:
	lO = int32(*(*int8)(unsafe.Add(b, uint32(aA)+1)))
	fR = aA + 1
	fS = lO - 48
	if uint32(fS) < 10 {
		aA = fR
		aB = fS
		bU = cS
		goto W
	}
	if uint32(bV^2147483647) < uint32(aB) {
		goto c
	}
	t = fR
	an = U
	d = cS
	i = aZ
	goto j
di:
	cS = -1
	goto dj
ax:
	aS = 0
	goto i
d:
	cT = N << 2
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lR = *(*int32)(unsafe.Add(b, uint32(cT+l4)))
	if lR != 0 {
		goto g
	}
	f4 = cT + 4
	if f4 != 40 {
		cT = f4
		goto dk
	}
	aS = 1
	goto i
ay:
	N = 1
	goto d
az:
	N = 2
	goto d
aA:
	N = 3
	goto d
aB:
	N = 4
	goto d
aC:
	N = 5
	goto d
aD:
	N = 6
	goto d
aE:
	N = 7
	goto d
aF:
	N = 8
	goto d
aG:
	N = 9
	goto d
cG:
	ao = t
	O = 0
	e = -1
	goto h
cH:
	lT = int32(*(*int8)(unsafe.Add(b, uint32(t)+2)))
	cU = lT - 48
	if 9 < uint32(cU) {
		goto Y
	}
	lU = int32(*(*uint8)(unsafe.Add(b, uint32(t)+3)))
	if lU != 36 {
		goto Y
	}
	if l0 == 0 {
		goto dl
	}
	f6 = 4
	f7 = *(*int32)(unsafe.Add(b, uint32(l3+cU<<(uint(f6)%32))))
	ao = t + f6
	O = base.B2i32(0 <= f7)
	e = f7
	goto h
Y:
	if i != 0 {
		goto g
	}
	f8 = t + 2
	if l0 == 0 {
		goto dm
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = f9 + 4
	ga = *(*int32)(unsafe.Add(b, uint32(f9)))
	ao = f8
	O = base.B2i32(0 <= ga)
	e = ga
	goto h
dl:
	*(*int32)(unsafe.Add(b, uint32(l4+cU<<2))) = 10
	ao = t + 4
	O = 1
	e = 0
	goto h
dm:
	ao = f8
	O = 1
	e = 0
	goto h
cI:
	ao = gb
	O = 1
	e = 0
	goto h
cK:
	ge = cV * 10
	if uint32(ge^2147483647) < uint32(cW) {
		goto dn
	}
	gf = ge + cW
do:
	cX = gf
	goto cL
dn:
	gf = -1
	goto do
cN:
	if aC == 0 {
		goto g
	}
	if 0 <= az {
		goto dp
	}
	if l0 == 0 {
		goto dq
	}
	m.StepsLeft = a - 1
	Fn38(m, c+416, aC, l2)
	b = m.M
	a = m.StepsLeft
	goto R
dp:
	if l0 != 0 {
		gj = l3 + az<<4
		oF = *(*int64)(unsafe.Add(b, uint32(gj)+8))
		*(*int64)(unsafe.Add(b, uint32(c)+424)) = oF
		oG = *(*int64)(unsafe.Add(b, uint32(gj)))
		*(*int64)(unsafe.Add(b, uint32(c)+416)) = oG
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l4+az<<2))) = aC
	fs = n
	ft = f
	fu = i
	goto av
dq:
	aS = 0
	goto i
cO:
	g = bX
	goto cP
cU:
	mq = base.B2i32(e < 0)
	if O&mq != 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(b, uint32(c)+416))
	cz = *(*int64)(unsafe.Add(b, uint32(c)+424))
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = 0
	if cz < 0 {
		goto dr
	}
	if g&2048 != 0 {
		goto ds
	}
	dk = g & 1
	if dk != 0 {
		goto dt
	}
	gW = 8414156
du:
	aa = dk
	aE = gW
	o = cz
	b4 = base.B2i32(dk == 0)
Z:
	aU = 0
	Q = 9223090561878065152
	e7 = o & 9223372036854775807
	if e7 == Q {
		goto dv
	}
	gX = base.B2i32(uint64(Q) < uint64(e7))
dw:
	if gX != 0 {
		g0 = 1
		goto dx
	}
	if q|aU|(e7|9223090561878065152) == 0 {
		goto dy
	}
	if 0 <= o&Q {
		goto dz
	}
	if o == Q {
		goto dA
	}
	gZ = base.B2i32(Q < o)
dB:
	if gZ != 0 {
		goto dC
	}
	g0 = base.B2i32(q^aU|(o^Q) != 0)
dx:
	a6 = g0
p:
	kW = 9223090561878065152
	kX = o & 9223372036854775807
	if kX == kW {
		goto dD
	}
	g1 = base.B2i32(uint64(kW) < uint64(kX))
dE:
	dl = 0
	if base.B2i32(g1|0 == dl)&base.B2i32(a6 != dl) == dl {
		goto dF
	}
	he = c + 352
	a9 = c + 492
	mF = m.G0
	ab = mF - 32
	m.G0 = ab
	hf = base.I32_wrap_i64(int64(uint64(o) >> 48))
	hg = 32767
	dt = hf & hg
	if dt == hg {
		cA = q
		cB = o
		goto x
	}
	if dt == 0 {
		goto dG
	}
	hh = 16382
	*(*int32)(unsafe.Add(b, uint32(a9))) = dt - hh
	cA = q
	cB = o&281474976710655 | base.I64_extend_i32_u(hf&32768|hh)<<48
x:
	*(*int64)(unsafe.Add(b, uint32(he))) = cA
	*(*int64)(unsafe.Add(b, uint32(he)+8)) = cB
	m.G0 = ab + 32
	k3 = *(*int64)(unsafe.Add(b, uint32(c)+352))
	k4 = *(*int64)(unsafe.Add(b, uint32(c)+360))
	m.StepsLeft = a - 1
	Fn24574(m, c+336, k3, k4, k3, k4)
	b = m.M
	a = m.StepsLeft
	E = *(*int64)(unsafe.Add(b, uint32(c)+336))
	v = *(*int64)(unsafe.Add(b, uint32(c)+344))
	w = 0
	e8 = v & 9223372036854775807
	k5 = 9223090561878065152
	if e8 == k5 {
		goto dH
	}
	hi = base.B2i32(uint64(k5) < uint64(e8))
dI:
	if hi != 0 {
		hl = 1
		goto dJ
	}
	if E|w|(e8|0) == 0 {
		goto dK
	}
	if 0 <= v&w {
		goto dL
	}
	if v == w {
		goto dM
	}
	hk = base.B2i32(w < v)
dN:
	if hk != 0 {
		goto dO
	}
	hl = base.B2i32(E^w|(v^w) != 0)
dJ:
	ba = hl
q:
	if ba != 0 {
		goto dP
	}
	ho = C | 32
	if ho == 97 {
		goto H
	}
	mI = *(*int32)(unsafe.Add(b, uint32(c)+492))
	if e < 0 {
		goto dQ
	}
	hp = e
dR:
	aq = mI
	b6 = ho
	k6 = v
	k7 = E
	ar = hp
dS:
	b7 = 0
	mJ = base.B2i32(aq < b7)
	if aq < b7 {
		goto dT
	}
	hs = 6912
dU:
	D = c + 496 + hs
	du = D
	bO = k6
	cC = k7
dV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ht = 0
	mK = m.G0
	bb = mK - 16
	m.G0 = bb
	if bO < 0 {
		as = ht
		goto y
	}
	dv = base.I32_wrap_i64(int64(uint64(bO)>>48)) & 32767
	if uint32(dv) < 16383 {
		as = ht
		goto y
	}
	if uint32(dv-16415) < 4294967264 {
		as = -1
		goto y
	}
	cD = bO&281474976710655 | 281474976710656
	bc = 16495 - dv
	if bc&64 != 0 {
		goto dW
	}
	if bc == 0 {
		e9 = cC
		fa = cD
		goto aa
	}
	k8 = base.I64_extend_i32_u(bc)
	e9 = cD<<(uint(base.I64_extend_i32_u(64-bc))%64) | int64(uint64(cC)>>(uint(k8)%64))
	fa = int64(uint64(cD) >> (uint(k8) % 64))
aa:
	*(*int64)(unsafe.Add(b, uint32(bb))) = e9
	*(*int64)(unsafe.Add(b, uint32(bb)+8)) = fa
	mL = *(*int32)(unsafe.Add(b, uint32(bb)))
	as = mL
y:
	hu = 16
	m.G0 = bb + hu
	*(*int32)(unsafe.Add(b, uint32(du))) = as
	hv = c + 304
	mM = m.G0
	bd = mM - hu
	m.G0 = bd
	if as != 0 {
		goto dX
	}
	k9 = 0
	la = 0
dY:
	*(*int64)(unsafe.Add(b, uint32(hv))) = la
	*(*int64)(unsafe.Add(b, uint32(hv)+8)) = k9
	m.G0 = bd + 16
	hx = c + 288
	oQ = *(*int64)(unsafe.Add(b, uint32(c)+304))
	oR = *(*int64)(unsafe.Add(b, uint32(c)+312))
	mN = m.G0
	hy = 16
	be = mN - hy
	m.G0 = be
	m.StepsLeft = a - 1
	Fn24574(m, be, cC, bO, oQ, oR^int64(-9223372036854775807-1))
	b = m.M
	a = m.StepsLeft
	oS = *(*int64)(unsafe.Add(b, uint32(be)+8))
	oT = *(*int64)(unsafe.Add(b, uint32(be)))
	*(*int64)(unsafe.Add(b, uint32(hx))) = oT
	*(*int64)(unsafe.Add(b, uint32(hx)+8)) = oS
	m.G0 = be + hy
	oU = *(*int64)(unsafe.Add(b, uint32(c)+288))
	oV = *(*int64)(unsafe.Add(b, uint32(c)+296))
	r = 0
	m.StepsLeft = a - 1
	Fn24582(m, c+272, oU, oV, r, 4619810130798575616)
	b = m.M
	a = m.StepsLeft
	dw = du + 4
	ax = *(*int64)(unsafe.Add(b, uint32(c)+272))
	R = *(*int64)(unsafe.Add(b, uint32(c)+280))
	fb = R & 9223372036854775807
	lb = 9223090561878065152
	if fb == lb {
		goto dZ
	}
	hz = base.B2i32(uint64(lb) < uint64(fb))
d0:
	if hz != 0 {
		hC = 1
		goto d1
	}
	if ax|r|(fb|0) == 0 {
		goto d2
	}
	if 0 <= R&r {
		goto d3
	}
	if R == r {
		goto d4
	}
	hB = base.B2i32(r < R)
d5:
	if hB != 0 {
		goto d6
	}
	hC = base.B2i32(ax^r|(R^r) != 0)
d1:
	bf = hC
r:
	if bf != 0 {
		du = dw
		bO = R
		cC = ax
		goto dV
	}
	if aq <= 0 {
		goto d7
	}
	dx = dw
	dy = aq
	aG = D
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hD = 29
	if uint32(hD) <= uint32(dy) {
		goto d9
	}
	dz = dy
ea:
	hE = dx - 4
	if uint32(hE) < uint32(aG) {
		bg = aG
		goto ab
	}
	b8 = hE
	lc = 0
eb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oW = int64(*(*uint32)(unsafe.Add(b, uint32(b8))))
	fc = oW<<(uint(base.I64_extend_i32_u(dz))%64) + lc
	ld = 1000000000
	fd = base.I64_div_u_s(fc, ld)
	oX = fc - fd*ld
	*(*uint32)(unsafe.Add(b, uint32(b8))) = uint32(oX)
	hF = b8 - 4
	if uint32(aG) <= uint32(hF) {
		b8 = hF
		lc = fd
		goto eb
	}
	if uint64(fc) < 1000000000 {
		bg = aG
		goto ab
	}
	hG = aG - 4
	*(*uint32)(unsafe.Add(b, uint32(hG))) = uint32(fd)
	bg = hG
ab:
	bh = dx
ec:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bg) < uint32(bh) {
		goto ed
	}
ee:
	mP = *(*int32)(unsafe.Add(b, uint32(c)+492))
	b9 = mP - dz
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = b9
	if 0 < b9 {
		dx = bh
		dy = b9
		aG = bg
		goto d8
	}
	dA = bh
	dB = b9
	dC = bg
ef:
	if dB < 0 {
		goto eg
	}
	ac = dA
	I = dC
eh:
	if uint32(ac) <= uint32(I) {
		aI = 0
		goto ac
	}
	hS = (D - I) >> 2 * 9
	hT = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(hT) < 10 {
		aI = hS
		goto ac
	}
	hU = 10
	hV = hS
ei:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hW = hV + 1
	hX = hU * 10
	if uint32(hX) <= uint32(hT) {
		hU = hX
		hV = hW
		goto ei
	}
	aI = hW
ac:
	if b6 != 102 {
		goto ej
	}
	hY = 0
ek:
	hZ = base.B2i32(b6 == 103)
	h0 = ar - hY - hZ&base.B2i32(ar != 0)
	h1 = 9
	if h0 < (ac-D)>>2*h1-h1 {
		goto el
	}
	dS = ac
	J = I
	A = aI
em:
	K = dS
	dT = dS - D
en:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mX = base.B2i32(uint32(K) <= uint32(J))
	if uint32(K) <= uint32(J) {
		goto eo
	}
	iC = 4
	iD = K - iC
	mY = *(*int32)(unsafe.Add(b, uint32(iD)))
	if mY == 0 {
		K = iD
		dT = dT - iC
		goto en
	}
eo:
	if hZ == 0 {
		goto ep
	}
	iE = -1
	if ar != 0 {
		goto eq
	}
	dU = 1
er:
	iF = base.B2i32(A < dU) & base.B2i32(-5 < A)
	if iF != 0 {
		goto es
	}
	iG = iE
et:
	bl = iG + dU
	if iF != 0 {
		goto eu
	}
	iH = -2
ev:
	ch = iH + C
	iI = g & 8
	if iI != 0 {
		u = bl
		aK = ch
		bn = iI
		goto z
	}
	iJ = -9
	if uint32(K) <= uint32(J) {
		bm = iJ
		goto A
	}
	dV = *(*int32)(unsafe.Add(b, uint32(K-4)))
	if dV == 0 {
		bm = iJ
		goto A
	}
	iK = 0
	mZ = base.I32_rem_u_s(dV, int32(10))
	if mZ != 0 {
		bm = iK
		goto A
	}
	iL = iK
	iM = 10
ew:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iN = iL - 1
	iO = iM * 10
	m0 = base.I32_rem_u_s(dV, iO)
	if m0 == 0 {
		iL = iN
		iM = iO
		goto ew
	}
	bm = iN
A:
	iP = dT >> 2 * 9
	if ch&-33 == 70 {
		goto ex
	}
	dY = 0
	iS = iP + A + bm - 9
	if dY < iS {
		goto ey
	}
	dZ = dY
ez:
	if bl < dZ {
		goto eA
	}
	iT = dZ
eB:
	u = iT
	aK = ch
	bn = dY
z:
	d0 = u | bn
	if d0 != 0 {
		goto eC
	}
	iU = 2147483646
eD:
	if iU < u {
		goto c
	}
	iV = 0
	d1 = u + base.B2i32(d0 != iV) + 1
	m1 = base.B2i32(aK&-33 != 70)
	if m1 == iV {
		goto eE
	}
	if A == 0 {
		goto eF
	}
	iY = A >> 31
	ci = A ^ iY - iY
	iZ = B
	i0 = B
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i1 = 1
	d2 = iZ - i1
	i2 = 10
	i3 = base.I32_div_u_s(ci, i2)
	m2 = ci - i3*i2 | 48
	*(*uint8)(unsafe.Add(b, uint32(d2))) = uint8(m2)
	i4 = i0 - i1
	if 9 < uint32(ci) {
		ci = i3
		iZ = d2
		i0 = i4
		goto eG
	}
	d3 = d2
	cj = i4
eH:
	if 1 < B-cj {
		ck = d3
		goto ad
	}
	d4 = d3 + (c + 446 - cj)
	i5 = cj - c - 446
	if i5 == 0 {
		ck = d4
		goto ad
	}
	base.MemoryFill(m, d4, int32(48), i5)
	ck = d4
ad:
	d5 = ck - 2
	*(*uint8)(unsafe.Add(b, uint32(d5))) = uint8(aK)
	if A < 0 {
		goto eI
	}
	i6 = 43
eJ:
	*(*uint8)(unsafe.Add(b, uint32(ck-1))) = uint8(i6)
	i7 = B - d5
	if d1^2147483647 < i7 {
		goto c
	}
	i8 = i7
	d6 = d5
eK:
	i9 = i8 + d1
	if aa^2147483647 < i9 {
		goto c
	}
	d7 = g & 73728
	ad = i9 + aa
	if d7|base.B2i32(d <= ad) != 0 {
		goto ae
	}
	bo = d - ad
	d8 = 256
	m3 = base.B2i32(uint32(bo) < uint32(d8))
	if uint32(bo) < uint32(d8) {
		goto eL
	}
	d9 = d8
eM:
	if d9 != 0 {
		goto eN
	}
eO:
	if m3 == 0 {
		goto eP
	}
	jb = bo
eQ:
	m6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if m6&32 != 0 {
		goto ae
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, jb, l0)
	b = m.M
	a = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
ae:
	m8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if m8&32 == 0 {
		goto eR
	}
eS:
	if base.B2i32(d7 != 65536)|base.B2i32(d <= ad) != 0 {
		goto af
	}
	bp = d - ad
	eb = 256
	na = base.B2i32(uint32(bp) < uint32(eb))
	if uint32(bp) < uint32(eb) {
		goto eT
	}
	ec = eb
eU:
	if ec != 0 {
		goto eV
	}
eW:
	if na == 0 {
		goto eX
	}
	jd = bp
eY:
	nd = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nd&32 != 0 {
		goto af
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, jd, l0)
	b = m.M
	a = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
af:
	if aK&-33 != 70 {
		goto cu
	}
	if uint32(D) < uint32(J) {
		goto eZ
	}
	cl = J
e0:
	bq = cl
e1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	je = *(*int32)(unsafe.Add(b, uint32(bq)))
	if je != 0 {
		goto e2
	}
	if bq != cl {
		ef = 9
		goto ag
	}
e3:
	ng = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+456)) = uint8(ng)
	aL = fr
s:
	nh = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nh&32 == 0 {
		goto e4
	}
e5:
	co = bq + 4
	if uint32(co) <= uint32(D) {
		bq = co
		goto e1
	}
	if d0 == 0 {
		goto ah
	}
	nj = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nj&32 != 0 {
		goto ah
	}
	m.StepsLeft = a - 1
	Fn24519(m, 8980623, 1, l0)
	b = m.M
	a = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
ah:
	if u <= 0 {
		goto e6
	}
	if uint32(K) <= uint32(co) {
		goto e7
	}
	eh = co
	bs = u
e8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jn = *(*int32)(unsafe.Add(b, uint32(eh)))
	if jn == 0 {
		goto e9
	}
	cp = jn
	jo = am
	jp = am
fa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jq = 1
	bt = jo - jq
	jr = 10
	js = base.I32_div_u_s(cp, jr)
	nl = cp - js*jr | 48
	*(*uint8)(unsafe.Add(b, uint32(bt))) = uint8(nl)
	jt = jp - jq
	if 9 < uint32(cp) {
		cp = js
		jo = bt
		jp = jt
		goto fa
	}
	if uint32(bt) <= uint32(c+448) {
		ek = bt
		goto ai
	}
	ju = bt
	ei = jt
fb:
	jv = c + 448
	ej = ju + jv - ei
	jw = ei - jv
	if jw == 0 {
		ek = ej
		goto ai
	}
	base.MemoryFill(m, ej, int32(48), jw)
	ek = ej
ai:
	nm = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nm&32 == 0 {
		goto fc
	}
fd:
	el = bs - 9
	jz = eh + 4
	if uint32(K) <= uint32(jz) {
		cq = el
		goto B
	}
	if 9 < bs {
		eh = jz
		bs = el
		goto e8
	}
	cq = el
B:
	jA = 9
	m.StepsLeft = a - 1
	Fn39(m, l0, 48, cq+jA, jA, 0)
	b = m.M
	a = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	goto v
k:
	m.StepsLeft = a - 1
	Fn39(m, l0, 32, d, ap, g^8192)
	b = m.M
	a = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if ap < d {
		goto fe
	}
	gV = ap
ff:
	h = n
	j = gV
	k = f
	l = i
	goto b
aj:
	a5 = 0
	de = dd
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gR = *(*int32)(unsafe.Add(b, uint32(de)))
	if gR == 0 {
		H = a5
		goto ak
	}
	gS = c + 372
	if gS == 0 {
		goto fh
	}
	m.StepsLeft = a - 1
	mk = Fn24487(m, gS, gR)
	b = m.M
	a = m.StepsLeft
	b3 = mk
fi:
	if b3 < 0 {
		goto l
	}
	if uint32(dc-a5) < uint32(b3) {
		H = a5
		goto ak
	}
	df = a5 + b3
	if uint32(df) < uint32(dc) {
		a5 = df
		de = de + 4
		goto fg
	}
	H = df
ak:
	if H < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn39(m, l0, 32, d, H, g)
	b = m.M
	a = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if H == 0 {
		goto fj
	}
	gT = 0
	dg = dd
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gU = *(*int32)(unsafe.Add(b, uint32(dg)))
	if gU == 0 {
		ap = H
		goto k
	}
	dh = c + 372
	if dh == 0 {
		goto fl
	}
	m.StepsLeft = a - 1
	mm = Fn24487(m, dh, gU)
	b = m.M
	a = m.StepsLeft
	di = mm
fm:
	dj = di + gT
	if uint32(H) < uint32(dj) {
		ap = H
		goto k
	}
	mn = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mn&32 == 0 {
		goto fn
	}
fo:
	if uint32(dj) < uint32(H) {
		gT = dj
		dg = dg + 4
		goto fk
	}
	ap = H
	goto k
fp:
	*(*int32)(unsafe.Add(b, uint32(c)+380)) = 0
	*(*uint32)(unsafe.Add(b, uint32(c)+376)) = uint32(kV)
	gQ = c + 376
	*(*int32)(unsafe.Add(b, uint32(c)+416)) = gQ
	dc = -1
	dd = gQ
	goto aj
cW:
	if e != 0 {
		goto fq
	}
	gP = 0
	m.StepsLeft = a - 1
	Fn39(m, l0, 32, d, gP, g)
	b = m.M
	a = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	ap = gP
	goto k
cV:
	kV = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if base.B2i32(kV == 0) == 0 {
		goto fp
	}
	kF = 0
	goto G
al:
	gM = 2147483647
	if uint32(gM) <= uint32(e) {
		goto fr
	}
	c9 = e
fs:
	m.StepsLeft = a - 1
	gN = Fn24542(m, aD, 0, c9)
	b = m.M
	a = m.StepsLeft
	if gN != 0 {
		goto ft
	}
	b2 = c9
fu:
	da = b2 + aD
	db = 0
	gO = 8414141
	if db <= e {
		aP = da
		aw = aD
		af = db
		ag = b2
		aQ = bX
		aR = gO
		goto f
	}
	mh = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	if mh == 0 {
		aP = da
		aw = aD
		af = db
		ag = b2
		aQ = bX
		aR = gO
		goto f
	}
	goto c
c3:
	gK = *(*int32)(unsafe.Add(b, uint32(c)+416))
	if gK != 0 {
		goto fv
	}
	gL = 8987592
fw:
	aD = gL
	goto al
cZ:
	gF = *(*int32)(unsafe.Add(b, _consts[0]))
	gG = *(*int32)(unsafe.Add(b, _consts[3]))
	if gG == 0 {
		goto fx
	}
	gI = gG
fy:
	if uint32(gF) <= 76 {
		goto fz
	}
	gJ = 0
fA:
	me = int32(*(*uint16)(unsafe.Add(b, uint32(gJ<<1)+uint32(_consts[4]))))
	mf = *(*int32)(unsafe.Add(b, uint32(gI)+20))
	m.StepsLeft = a - 1
	mg = Fn24444(m, me+56375288, mf)
	b = m.M
	a = m.StepsLeft
	aD = mg
	goto al
cX:
	md = int32(*(*uint8)(unsafe.Add(b, uint32(c)+416)))
	kF = md
	goto G
e:
	if O&base.B2i32(G < 0) != 0 {
		goto c
	}
	if O != 0 {
		goto fB
	}
	c8 = Z
fC:
	kU = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if kU != 0 {
		goto am
	}
	if G != 0 {
		goto am
	}
	aP = z
	aw = z
	af = X
	ag = 0
	aQ = c8
	aR = Y
	goto f
t:
	if uint64(aT) < 4294967296 {
		goto fD
	}
	gz = z
	cy = aT
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = gz - 1
	kT = 10
	e5 = base.I64_div_u_s(cy, kT)
	mb = base.I32_wrap_i64(cy-e5*kT) | 48
	*(*uint8)(unsafe.Add(b, uint32(c5))) = uint8(mb)
	if 42949672959 < uint64(cy) {
		gz = c5
		cy = e5
		goto fE
	}
	c6 = c5
	e6 = e5
fF:
	if e6 == 0 {
		W = c6
		G = e
		X = a3
		Y = a4
		Z = g
		goto e
	}
	b1 = base.I32_wrap_i64(e6)
	gA = c6
fG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c7 = gA - 1
	gB = 10
	gC = base.I32_div_u_s(b1, gB)
	mc = b1 - gC*gB | 48
	*(*uint8)(unsafe.Add(b, uint32(c7))) = uint8(mc)
	if 9 < uint32(b1) {
		b1 = gC
		gA = c7
		goto fG
	}
	W = c7
	G = e
	X = a3
	Y = a4
	Z = g
	goto e
cY:
	cx = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if cx < 0 {
		goto fH
	}
	if g&2048 != 0 {
		goto fI
	}
	gx = g & 1
	if gx != 0 {
		goto fJ
	}
	gy = 8414141
fK:
	a3 = gx
	aT = cx
	a4 = gy
	goto t
c1:
	kQ = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if base.B2i32(kQ == 0) == 0 {
		goto fL
	}
	b0 = z
fM:
	c4 = 0
	gu = 8414141
	if g&8 == c4 {
		W = b0
		G = e
		X = c4
		Y = gu
		Z = g
		goto e
	}
	gv = c + 409 - b0
	if gv < e {
		goto fN
	}
	gw = gv
fO:
	W = b0
	G = gw
	X = c4
	Y = gu
	Z = g
	goto e
S:
	gq = 0
	gr = 8414141
	kO = *(*int64)(unsafe.Add(b, uint32(c)+416))
	if kO == 0 {
		goto fP
	}
	gs = z
	e3 = kO
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = gs - 1
	l8 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(e3)&15)+uint32(_consts[1]))))
	l9 = l8 | c2&32
	*(*uint8)(unsafe.Add(b, uint32(bZ))) = uint8(l9)
	kP = int64(uint64(e3) >> 4)
	if kP != 0 {
		gs = bZ
		e3 = kP
		goto fQ
	}
	if a2&8 == 0 {
		W = bZ
		G = bY
		X = gq
		Y = gr
		Z = a2
		goto e
	}
	W = bZ
	G = bY
	X = 2
	Y = int32(uint32(c2)>>4) + 8414141
	Z = a2
	goto e
c2:
	gn = 8
	if uint32(e) <= uint32(gn) {
		goto fR
	}
	gp = e
fS:
	bY = gp
	a2 = g | 8
	c2 = 120
	goto S
c0:
	V = 0
	switch bW {
	case 0:
		goto fT
	case 1:
		goto fU
	case 2:
		goto fV
	case 3:
		goto fW
	case 4:
		goto fX
	default:
		h = n
		j = V
		k = f
		l = i
		goto b
	case 6:
		goto fY
	case 7:
		goto fZ
	}
c4:
	oH = *(*int64)(unsafe.Add(b, uint32(c)+416))
	a3 = 0
	aT = oH
	a4 = 8414141
	goto t
cQ:
	gm = c1 & -45
	goto cR
cS:
	C = gm
	goto cT
fZ:
	l7 = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int64)(unsafe.Add(b, uint32(l7))) = base.I64_extend_i32_s(f)
	h = n
	j = V
	k = f
	l = i
	goto b
fY:
	l6 = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int32)(unsafe.Add(b, uint32(l6))) = f
	h = n
	j = V
	k = f
	l = i
	goto b
fX:
	l5 = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(f)
	h = n
	j = V
	k = f
	l = i
	goto b
fW:
	lZ = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*uint16)(unsafe.Add(b, uint32(lZ))) = uint16(f)
	h = n
	j = V
	k = f
	l = i
	goto b
fV:
	lY = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int64)(unsafe.Add(b, uint32(lY))) = base.I64_extend_i32_s(f)
	h = n
	j = V
	k = f
	l = i
	goto b
fU:
	lX = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int32)(unsafe.Add(b, uint32(lX))) = f
	h = n
	j = V
	k = f
	l = i
	goto b
fT:
	lW = *(*int32)(unsafe.Add(b, uint32(c)+416))
	*(*int32)(unsafe.Add(b, uint32(lW))) = f
	h = n
	j = V
	k = f
	l = i
	goto b
fR:
	gp = gn
	goto fS
fP:
	W = z
	G = bY
	X = gq
	Y = gr
	Z = a2
	goto e
fL:
	gt = z
	e4 = kQ
f0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = gt - 1
	ma = base.I32_wrap_i64(e4)&7 | 48
	*(*uint8)(unsafe.Add(b, uint32(c3))) = uint8(ma)
	kR = int64(uint64(e4) >> 3)
	if kR != 0 {
		gt = c3
		e4 = kR
		goto f0
	}
	b0 = c3
	goto fM
fN:
	gw = e
	goto fO
fH:
	kS = 0 - cx
	*(*int64)(unsafe.Add(b, uint32(c)+416)) = kS
	a3 = 1
	aT = kS
	a4 = 8414141
	goto t
fI:
	a3 = 1
	aT = cx
	a4 = 8414142
	goto t
fJ:
	gy = 8414143
	goto fK
fD:
	c6 = z
	e6 = aT
	goto fF
fB:
	c8 = Z & -65537
	goto fC
am:
	gD = base.B2i32(kU == 0) + (z - W)
	if gD < G {
		goto f1
	}
	gE = gD
f2:
	aP = z
	aw = W
	af = X
	ag = gE
	aQ = c8
	aR = Y
	goto f
f1:
	gE = G
	goto f2
fx:
	gH = 74433188
	*(*int32)(unsafe.Add(b, _consts[3])) = gH
	gI = gH
	goto fy
fz:
	gJ = gF
	goto fA
fv:
	gL = gK
	goto fw
fr:
	c9 = gM
	goto fs
ft:
	b2 = gN - aD
	goto fu
fq:
	mi = *(*int32)(unsafe.Add(b, uint32(c)+416))
	dc = e
	dd = mi
	goto aj
fh:
	b3 = 0
	goto fi
fj:
	ap = 0
	goto k
fl:
	di = 0
	goto fm
fn:
	m.StepsLeft = a - 1
	Fn24519(m, dh, di, l0)
	b = m.M
	a = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto fo
fe:
	gV = d
	goto ff
dr:
	aa = 1
	aE = 8414155
	o = cz ^ int64(-9223372036854775807-1)
	b4 = 0
	goto Z
ds:
	aa = 1
	aE = 8414158
	o = cz
	b4 = 0
	goto Z
dt:
	gW = 8414161
	goto du
dv:
	gX = base.B2i32(q != aU)
	goto dw
dy:
	a6 = 0
	goto p
dz:
	if o == Q {
		goto f3
	}
	gY = base.B2i32(o < Q)
f4:
	if gY != 0 {
		goto f5
	}
	a6 = base.B2i32(q^aU|(o^Q) != 0)
	goto p
f3:
	gY = base.B2i32(uint64(q) < uint64(aU))
	goto f4
f5:
	a6 = -1
	goto p
dA:
	gZ = base.B2i32(uint64(aU) < uint64(q))
	goto dB
dC:
	a6 = -1
	goto p
dD:
	g1 = base.B2i32(q != 0)
	goto dE
dF:
	kY = o & 9223372036854775807
	kZ = 9223090561878065152
	if kY == kZ {
		goto f6
	}
	g2 = base.B2i32(uint64(kZ) < uint64(kY))
f7:
	k0 = o & 9223372036854775807
	k1 = 9223090561878065152
	if k0 == k1 {
		goto f8
	}
	g3 = base.B2i32(uint64(k1) < uint64(k0))
f9:
	aF = aa + 3
	if g&8192|base.B2i32(uint32(d) <= uint32(aF)) != 0 {
		b5 = c0
		goto an
	}
	a7 = d - aF
	dm = 256
	mr = base.B2i32(uint32(a7) < uint32(dm))
	if uint32(a7) < uint32(dm) {
		goto ga
	}
	dn = dm
gb:
	if dn != 0 {
		goto gc
	}
gd:
	if mr == 0 {
		goto ge
	}
	g5 = a7
	dp = c0
gf:
	if dp&32 != 0 {
		b5 = dp
		goto an
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, g5, l0)
	b = m.M
	a = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	mw = *(*int32)(unsafe.Add(b, uint32(l0)))
	b5 = mw
an:
	if b5&32 != 0 {
		goto gg
	}
	m.StepsLeft = a - 1
	Fn24519(m, aE, aa, l0)
	b = m.M
	a = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(b, uint32(l0)))
	g6 = my
gh:
	if g6&32 == 0 {
		goto gi
	}
gj:
	if base.B2i32(g&73728 != 8192)|base.B2i32(uint32(d) <= uint32(aF)) != 0 {
		goto ao
	}
	a8 = d - aF
	dq = 256
	mA = base.B2i32(uint32(a8) < uint32(dq))
	if uint32(a8) < uint32(dq) {
		goto gk
	}
	dr = dq
gl:
	if dr != 0 {
		goto gm
	}
gn:
	if mA == 0 {
		goto gp
	}
	hc = a8
gq:
	mD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mD&32 != 0 {
		goto ao
	}
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, hc, l0)
	b = m.M
	a = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
ao:
	if uint32(aF) < uint32(d) {
		goto gr
	}
	hd = aF
gs:
	h = n
	j = hd
	k = f
	l = i
	goto b
f6:
	g2 = base.B2i32(q != 0)
	goto f7
f8:
	g3 = base.B2i32(q != 0)
	goto f9
ga:
	dn = a7
	goto gb
gc:
	base.MemoryFill(m, c+7872, int32(32), dn)
	goto gd
ge:
	g4 = a7
gt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ms = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ms&32 == 0 {
		goto gu
	}
gv:
	do = g4 - 256
	if 255 < uint32(do) {
		g4 = do
		goto gt
	}
	mu = *(*int32)(unsafe.Add(b, uint32(l0)))
	g5 = do
	dp = mu
	goto gf
gu:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto gv
gg:
	g6 = b5
	goto gh
gi:
	g7 = C & 32
	if g7 != 0 {
		goto gw
	}
	g8 = 8866706
gx:
	if g7 != 0 {
		goto gy
	}
	g9 = 8883189
gz:
	if g2|g3 != 0 {
		goto gA
	}
	ha = g9
gB:
	m.StepsLeft = a - 1
	Fn24519(m, ha, 3, l0)
	b = m.M
	a = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto gj
gw:
	g8 = 8607281
	goto gx
gy:
	g9 = 8659847
	goto gz
gA:
	ha = g8
	goto gB
gk:
	dr = a8
	goto gl
gm:
	base.MemoryFill(m, c+7872, int32(32), dr)
	goto gn
gp:
	hb = a8
gC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if mB&32 == 0 {
		goto gD
	}
gE:
	ds = hb - 256
	if 255 < uint32(ds) {
		hb = ds
		goto gC
	}
	hc = ds
	goto gq
gD:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	goto gE
gr:
	hd = d
	goto gs
dG:
	k2 = 0
	m.StepsLeft = a - 1
	mG = Fn24575(m, q, o, k2, k2)
	b = m.M
	a = m.StepsLeft
	if mG != 0 {
		m.StepsLeft = a - 1
		Fn24582(m, ab, q, o, 0, 4645181540655955968)
		b = m.M
		a = m.StepsLeft
		oI = *(*int64)(unsafe.Add(b, uint32(ab)))
		oJ = *(*int64)(unsafe.Add(b, uint32(ab)+8))
		m.StepsLeft = a - 1
		Fn24469(m, ab+16, oI, oJ, a9)
		b = m.M
		a = m.StepsLeft
		oK = *(*int64)(unsafe.Add(b, uint32(ab)+24))
		oL = *(*int64)(unsafe.Add(b, uint32(ab)+16))
		mH = *(*int32)(unsafe.Add(b, uint32(a9)))
		*(*int32)(unsafe.Add(b, uint32(a9))) = mH - 120
		cA = oL
		cB = oK
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(a9))) = 0
	cA = q
	cB = o
	goto x
gF:
	m.StepsLeft = a - 1
	Fn24582(m, c+320, E, v, 0, 4619285842798575616)
	b = m.M
	a = m.StepsLeft
	hq = hm - 29
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = hq
	oM = *(*int64)(unsafe.Add(b, uint32(c)+328))
	oN = *(*int64)(unsafe.Add(b, uint32(c)+320))
	if e < 0 {
		goto gG
	}
	hr = e
gH:
	aq = hq
	b6 = hn
	k6 = oM
	k7 = oN
	ar = hr
	goto dS
dH:
	hi = base.B2i32(E != w)
	goto dI
dK:
	ba = 0
	goto q
dL:
	if v == w {
		goto gI
	}
	hj = base.B2i32(v < w)
gJ:
	if hj != 0 {
		goto gK
	}
	ba = base.B2i32(E^w|(v^w) != 0)
	goto q
gI:
	hj = base.B2i32(uint64(E) < uint64(w))
	goto gJ
gK:
	ba = -1
	goto q
dM:
	hk = base.B2i32(uint64(w) < uint64(E))
	goto dN
dO:
	ba = -1
	goto q
dP:
	hm = *(*int32)(unsafe.Add(b, uint32(c)+492))
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = hm - 1
	hn = C | 32
	if hn != 97 {
		goto gF
	}
	goto H
dQ:
	hp = 6
	goto dR
gG:
	hr = 6
	goto gH
dT:
	hs = b7
	goto dU
dW:
	e9 = int64(uint64(cD) >> (uint(base.I64_extend_i32_u(bc+-64)) % 64))
	fa = 0
	goto aa
dX:
	hw = base.I32_clz(as)
	m.StepsLeft = a - 1
	Fn24585(m, bd, base.I64_extend_i32_u(as), 0, 112-(hw^31))
	b = m.M
	a = m.StepsLeft
	oO = *(*int64)(unsafe.Add(b, uint32(bd)+8))
	oP = *(*int64)(unsafe.Add(b, uint32(bd)))
	k9 = oO ^ 281474976710656 + base.I64_extend_i32_u(16414-hw)<<48
	la = oP
	goto dY
dZ:
	hz = base.B2i32(ax != r)
	goto d0
d2:
	bf = 0
	goto r
d3:
	if R == r {
		goto gL
	}
	hA = base.B2i32(R < r)
gM:
	if hA != 0 {
		goto gN
	}
	bf = base.B2i32(ax^r|(R^r) != 0)
	goto r
gL:
	hA = base.B2i32(uint64(ax) < uint64(r))
	goto gM
gN:
	bf = -1
	goto r
d4:
	hB = base.B2i32(uint64(r) < uint64(ax))
	goto d5
d6:
	bf = -1
	goto r
d7:
	dA = dw
	dB = aq
	dC = D
	goto ef
d9:
	dz = hD
	goto ea
ed:
	hH = bh - 4
	mO = *(*int32)(unsafe.Add(b, uint32(hH)))
	if mO == 0 {
		bh = hH
		goto ec
	}
	goto ee
eg:
	mQ = base.I32_div_u_s(ar+45, int32(9))
	hI = mQ + 1
	at = dA
	hJ = dB
	aH = dC
gO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hK = 9
	hL = 0 - hJ
	if uint32(hK) <= uint32(hL) {
		goto gP
	}
	bi = hL
gQ:
	if uint32(at) <= uint32(aH) {
		goto gR
	}
	hN = -1
	ca = aH
	hO = 0
gS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hP = *(*int32)(unsafe.Add(b, uint32(ca)))
	*(*int32)(unsafe.Add(b, uint32(ca))) = hO + int32(uint32(hP)>>(uint(bi)%32))
	dD = int32(int64(hN<<(uint(bi)%32))^int64(hN)) & hP * int32(base.Ui32(int32(1000000000))>>(uint(bi)%32))
	hQ = ca + 4
	if uint32(hQ) < uint32(at) {
		ca = hQ
		hO = dD
		goto gS
	}
	mS = *(*int32)(unsafe.Add(b, uint32(aH)))
	if mS != 0 {
		goto gT
	}
	dE = 4
gU:
	if dD == 0 {
		cb = at
		dF = dE
		goto ap
	}
	*(*int32)(unsafe.Add(b, uint32(at))) = dD
	cb = at + 4
	dF = dE
ap:
	mT = *(*int32)(unsafe.Add(b, uint32(c)+492))
	dG = mT + bi
	*(*int32)(unsafe.Add(b, uint32(c)+492)) = dG
	dH = dF + aH
	if b6 == 102 {
		goto gV
	}
	dI = dH
gW:
	hR = 2
	if hI < (cb-dI)>>(uint(hR)%32) {
		goto gX
	}
	dJ = cb
gY:
	if dG < 0 {
		at = dJ
		hJ = dG
		aH = dH
		goto gO
	}
	ac = dJ
	I = dH
	goto eh
gP:
	bi = hK
	goto gQ
gR:
	mR = *(*int32)(unsafe.Add(b, uint32(aH)))
	if mR != 0 {
		goto gZ
	}
	hM = 4
g0:
	cb = at
	dF = hM
	goto ap
gZ:
	hM = 0
	goto g0
gT:
	dE = 0
	goto gU
gV:
	dI = D
	goto gW
gX:
	dJ = dI + hI<<(uint(hR)%32)
	goto gY
ej:
	hY = aI
	goto ek
el:
	h2 = h0 + 147456
	h3 = base.I32_div_s(h2, int32(9))
	h4 = h3 << 2
	if aq < b7 {
		goto g1
	}
	dK = -58620
g2:
	P = h4 + (dK + (c + 496))
	dL = 10
	dM = h2 - h3*9
	if 7 < dM {
		au = dL
		goto aq
	}
	h5 = 8 - dM
	h6 = 7
	h7 = h5 & h6
	if uint32(h6) <= uint32(dM-1) {
		goto g3
	}
	ib = dL
g4:
	ic = ib
	id = h7
g5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ie = ic * 10
	ig = id - 1
	if ig != 0 {
		ic = ie
		id = ig
		goto g5
	}
	au = ie
aq:
	dO = *(*int32)(unsafe.Add(b, uint32(P)))
	ih = base.I32_div_u_s(dO, au)
	cc = dO - ih*au
	ii = P + 4
	if base.B2i32(cc == 0)&base.B2i32(ii == ac) != 0 {
		ce = I
		cf = aI
		cg = P
		goto C
	}
	if ih&1 == 0 {
		goto g6
	}
g7:
	S = 1
	cE = 4643211215818981376
ar:
	lg = 4611545280939032576
	if ac == ii {
		goto g8
	}
	lh = lg
g9:
	ij = int32(uint32(au) >> 1)
	if cc != ij {
		goto ha
	}
	li = lh
hb:
	if uint32(cc) < uint32(ij) {
		goto hc
	}
	cF = li
hd:
	if b4 != 0 {
		F = cE
		fe = cF
		goto as
	}
	mV = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if mV != 45 {
		F = cE
		fe = cF
		goto as
	}
	F = -4580160821035794432
	fe = cF | int64(-9223372036854775807-1)
as:
	ik = dO - cc
	*(*int32)(unsafe.Add(b, uint32(P))) = ik
	lj = 0
	m.StepsLeft = a - 1
	Fn24574(m, c+256, S, F, lj, fe)
	b = m.M
	a = m.StepsLeft
	aV = *(*int64)(unsafe.Add(b, uint32(c)+256))
	aj = *(*int64)(unsafe.Add(b, uint32(c)+264))
	il = 1
	ff = aj & 9223372036854775807
	lk = 9223090561878065152
	if ff == lk {
		goto he
	}
	im = base.B2i32(uint64(lk) < uint64(ff))
hf:
	if im != 0 {
		dP = il
		goto at
	}
	fg = F & 9223372036854775807
	ll = 9223090561878065152
	if fg == ll {
		goto hg
	}
	in = base.B2i32(uint64(ll) < uint64(fg))
hh:
	if in != 0 {
		dP = il
		goto at
	}
	if aV|S|(ff|fg) == 0 {
		goto hi
	}
	if 0 <= aj&F {
		goto hj
	}
	if aj == F {
		goto hk
	}
	ip = base.B2i32(F < aj)
hl:
	if ip != 0 {
		goto hm
	}
	dP = base.B2i32(aV^S|(aj^F) != 0)
at:
	bj = dP
u:
	if bj == 0 {
		ce = I
		cf = aI
		cg = P
		goto C
	}
	iq = au + ik
	*(*int32)(unsafe.Add(b, uint32(P))) = iq
	if 1000000000 <= uint32(iq) {
		goto hn
	}
	bk = I
	dR = P
ho:
	iu = (D - bk) >> 2 * 9
	iv = *(*int32)(unsafe.Add(b, uint32(bk)))
	if uint32(iv) < 10 {
		ce = bk
		cf = iu
		cg = dR
		goto C
	}
	iw = 10
	ix = iu
hp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iy = ix + 1
	iz = iw * 10
	if uint32(iz) <= uint32(iv) {
		iw = iz
		ix = iy
		goto hp
	}
	ce = bk
	cf = iy
	cg = dR
C:
	iA = cg + 4
	if uint32(iA) < uint32(ac) {
		goto hq
	}
	iB = ac
hr:
	dS = iB
	J = ce
	A = cf
	goto em
g1:
	dK = -65532
	goto g2
g3:
	h8 = dL
	h9 = h5 & -8
hs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dN = h8 * 100000000
	ia = h9 - 8
	if ia != 0 {
		h8 = dN
		h9 = ia
		goto hs
	}
	if h7 == 0 {
		au = dN
		goto aq
	}
	ib = dN
	goto g4
g6:
	le = 4643211215818981376
	lf = 0
	if base.B2i32(au != 1000000000)|base.B2i32(uint32(P) <= uint32(I)) != 0 {
		S = lf
		cE = le
		goto ar
	}
	mU = int32(*(*uint8)(unsafe.Add(b, uint32(P-4))))
	if mU&1 == 0 {
		S = lf
		cE = le
		goto ar
	}
	goto g7
g8:
	lh = 4611404543450677248
	goto g9
ha:
	li = lg
	goto hb
hc:
	cF = 4611123068473966592
	goto hd
he:
	im = base.B2i32(aV != lj)
	goto hf
hg:
	in = base.B2i32(S != 0)
	goto hh
hi:
	bj = 0
	goto u
hj:
	if aj == F {
		goto ht
	}
	io = base.B2i32(aj < F)
hu:
	if io != 0 {
		goto hv
	}
	bj = base.B2i32(aV^S|(aj^F) != 0)
	goto u
ht:
	io = base.B2i32(uint64(aV) < uint64(S))
	goto hu
hv:
	bj = -1
	goto u
hk:
	ip = base.B2i32(uint64(S) < uint64(aV))
	goto hl
hm:
	bj = -1
	goto u
hn:
	aJ = c + 492 + (dK + h4)
	cd = I
hw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(aJ+4))) = 0
	if uint32(aJ) < uint32(cd) {
		goto hx
	}
	dQ = cd
hy:
	mW = *(*int32)(unsafe.Add(b, uint32(aJ)))
	is = mW + 1
	*(*int32)(unsafe.Add(b, uint32(aJ))) = is
	it = aJ - 4
	if 999999999 < uint32(is) {
		aJ = it
		cd = dQ
		goto hw
	}
	bk = dQ
	dR = it + 4
	goto ho
hx:
	ir = cd - 4
	*(*int32)(unsafe.Add(b, uint32(ir))) = 0
	dQ = ir
	goto hy
hq:
	iB = iA
	goto hr
ep:
	u = ar
	aK = C
	bn = g & 8
	goto z
eq:
	dU = ar
	goto er
es:
	iG = A ^ iE
	goto et
eu:
	iH = -1
	goto ev
ex:
	dW = 0
	iQ = bm + iP - 9
	if dW < iQ {
		goto hz
	}
	dX = dW
hA:
	if bl < dX {
		goto hB
	}
	iR = dX
hC:
	u = iR
	aK = ch
	bn = dW
	goto z
hz:
	dX = iQ
	goto hA
hB:
	iR = bl
	goto hC
ey:
	dZ = iS
	goto ez
eA:
	iT = bl
	goto eB
eC:
	iU = 2147483645
	goto eD
eE:
	if d1^2147483647 < A {
		goto c
	}
	iW = 0
	if iW < A {
		goto hD
	}
	iX = iW
hE:
	i8 = iX
	d6 = b4
	goto eK
hD:
	iX = A
	goto hE
eF:
	d3 = B
	cj = B
	goto eH
eI:
	i6 = 45
	goto eJ
eL:
	d9 = bo
	goto eM
eN:
	base.MemoryFill(m, c+7872, int32(32), d9)
	goto eO
eP:
	ja = bo
hF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m4 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if m4&32 == 0 {
		goto hG
	}
hH:
	ea = ja - 256
	if 255 < uint32(ea) {
		ja = ea
		goto hF
	}
	jb = ea
	goto eQ
hG:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto hH
eR:
	m.StepsLeft = a - 1
	Fn24519(m, aE, aa, l0)
	b = m.M
	a = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto eS
eT:
	ec = bp
	goto eU
eV:
	base.MemoryFill(m, c+7872, int32(48), ec)
	goto eW
eX:
	jc = bp
hI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nb = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nb&32 == 0 {
		goto hJ
	}
hK:
	ed = jc - 256
	if 255 < uint32(ed) {
		jc = ed
		goto hI
	}
	jd = ed
	goto eY
hJ:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto hK
eZ:
	cl = D
	goto e0
ag:
	eg = c + 448
	jl = ef + fq
	if uint32(eg) < uint32(jl) {
		goto hL
	}
	br = jl
hM:
	jm = ef + eg - br
	if jm == 0 {
		aL = br
		goto s
	}
	base.MemoryFill(m, br, int32(48), jm)
	aL = br
	goto s
e2:
	cm = je
	ee = 8
hN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jf = c + 448
	jg = 10
	jh = base.I32_div_u_s(cm, jg)
	nf = cm - jh*jg | 48
	*(*uint8)(unsafe.Add(b, uint32(jf+ee))) = uint8(nf)
	cn = ee - 1
	if 9 < uint32(cm) {
		cm = jh
		ee = cn
		goto hN
	}
	ji = cn + 1
	jj = jf + ji
	if bq != cl {
		goto hO
	}
	if cn != 8 {
		aL = jj
		goto s
	}
	goto e3
hO:
	jk = 2
	if cn+jk < jk {
		aL = jj
		goto s
	}
	ef = ji
	goto ag
hL:
	br = eg
	goto hM
e4:
	m.StepsLeft = a - 1
	Fn24519(m, aL, am-aL, l0)
	b = m.M
	a = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	goto e5
e6:
	cq = u
	goto B
e7:
	cq = u
	goto B
e9:
	ju = am
	ei = am
	goto fb
fc:
	jx = 9
	if uint32(jx) <= uint32(bs) {
		goto hP
	}
	jy = bs
hQ:
	m.StepsLeft = a - 1
	Fn24519(m, ek, jy, l0)
	b = m.M
	a = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto fd
hP:
	jy = jx
	goto hQ
cv:
	jB = K
	goto cw
cy:
	cs = jC
	jD = am
hR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	em = jD - 1
	en = 10
	jE = base.I32_div_u_s(cs, en)
	np = cs - jE*en | 48
	*(*uint8)(unsafe.Add(b, uint32(em))) = uint8(np)
	if base.B2i32(uint32(cs) < uint32(en)) == 0 {
		cs = jE
		jD = em
		goto hR
	}
	aM = em
	goto cz
cA:
	eo = c + 448
	if uint32(aM) <= uint32(eo) {
		aN = aM
		goto o
	}
	jF = aM - eo
	if jF != 0 {
		goto hS
	}
hT:
	aN = c + 448
	goto o
hS:
	base.MemoryFill(m, eo, int32(48), jF)
	goto hT
cB:
	m.StepsLeft = a - 1
	Fn24519(m, aM, 1, l0)
	b = m.M
	a = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto cC
cD:
	if eq < bu {
		goto hU
	}
	jG = bu
hV:
	m.StepsLeft = a - 1
	Fn24519(m, aN, jG, l0)
	b = m.M
	a = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto cE
hU:
	jG = eq
	goto hV
cm:
	et = bv
	goto cn
co:
	base.MemoryFill(m, c+7872, int32(32), et)
	goto cp
cq:
	jJ = bv
hW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nB&32 == 0 {
		goto hX
	}
hY:
	eu = jJ - 256
	if 255 < uint32(eu) {
		jJ = eu
		goto hW
	}
	jK = eu
	goto cr
hX:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto hY
cs:
	jL = d
	goto ct
be:
	jV = jO
	fh = 4612530443357519872
	fi = 0
	goto bg
bh:
	jW = jV
	lq = fh
	lr = fi
hZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 0
	al = 4612530443357519872
	m.StepsLeft = a - 1
	Fn24582(m, c+224, lr, lq, ak, al)
	b = m.M
	a = m.StepsLeft
	oY = *(*int64)(unsafe.Add(b, uint32(c)+224))
	oZ = *(*int64)(unsafe.Add(b, uint32(c)+232))
	m.StepsLeft = a - 1
	Fn24582(m, c+208, oY, oZ, ak, al)
	b = m.M
	a = m.StepsLeft
	o0 = *(*int64)(unsafe.Add(b, uint32(c)+208))
	o1 = *(*int64)(unsafe.Add(b, uint32(c)+216))
	m.StepsLeft = a - 1
	Fn24582(m, c+192, o0, o1, ak, al)
	b = m.M
	a = m.StepsLeft
	o2 = *(*int64)(unsafe.Add(b, uint32(c)+192))
	o3 = *(*int64)(unsafe.Add(b, uint32(c)+200))
	m.StepsLeft = a - 1
	Fn24582(m, c+176, o2, o3, ak, al)
	b = m.M
	a = m.StepsLeft
	o4 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	o5 = *(*int64)(unsafe.Add(b, uint32(c)+184))
	m.StepsLeft = a - 1
	Fn24582(m, c+160, o4, o5, ak, al)
	b = m.M
	a = m.StepsLeft
	o6 = *(*int64)(unsafe.Add(b, uint32(c)+160))
	o7 = *(*int64)(unsafe.Add(b, uint32(c)+168))
	m.StepsLeft = a - 1
	Fn24582(m, c+144, o6, o7, ak, al)
	b = m.M
	a = m.StepsLeft
	o8 = *(*int64)(unsafe.Add(b, uint32(c)+144))
	o9 = *(*int64)(unsafe.Add(b, uint32(c)+152))
	m.StepsLeft = a - 1
	Fn24582(m, c+128, o8, o9, ak, al)
	b = m.M
	a = m.StepsLeft
	pa = *(*int64)(unsafe.Add(b, uint32(c)+128))
	pb = *(*int64)(unsafe.Add(b, uint32(c)+136))
	m.StepsLeft = a - 1
	Fn24582(m, c+112, pa, pb, ak, al)
	b = m.M
	a = m.StepsLeft
	ls = *(*int64)(unsafe.Add(b, uint32(c)+120))
	lt = *(*int64)(unsafe.Add(b, uint32(c)+112))
	jX = jW - 8
	if jX != 0 {
		jW = jX
		lq = ls
		lr = lt
		goto hZ
	}
	bP = ls
	bQ = lt
	goto bi
bj:
	jY = c - -64
	lu = int64(-9223372036854775807 - 1)
	nG = m.G0
	jZ = 16
	bw = nG - jZ
	m.G0 = bw
	m.StepsLeft = a - 1
	Fn24574(m, bw, E, v^lu, bQ, bP^lu)
	b = m.M
	a = m.StepsLeft
	pc = *(*int64)(unsafe.Add(b, uint32(bw)+8))
	pd = *(*int64)(unsafe.Add(b, uint32(bw)))
	*(*int64)(unsafe.Add(b, uint32(jY))) = pd
	*(*int64)(unsafe.Add(b, uint32(jY)+8)) = pc
	m.G0 = bw + jZ
	pe = *(*int64)(unsafe.Add(b, uint32(c)+64))
	pf = *(*int64)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	Fn24574(m, c+48, bQ, bP, pe, pf)
	b = m.M
	a = m.StepsLeft
	pg = *(*int64)(unsafe.Add(b, uint32(c)+56))
	ph = *(*int64)(unsafe.Add(b, uint32(c)+48))
	fj = pg ^ int64(-9223372036854775807-1)
	fk = ph
	goto I
bk:
	j2 = cu >> 31
	cv = cu ^ j2 - j2
	j3 = B
h0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ev = j3 - 1
	ew = 10
	j4 = base.I32_div_u_s(cv, ew)
	nI = cv - j4*ew | 48
	*(*uint8)(unsafe.Add(b, uint32(ev))) = uint8(nI)
	if base.B2i32(uint32(cv) < uint32(ew)) == 0 {
		cv = j4
		j3 = ev
		goto h0
	}
	ex = ev
	goto bl
bm:
	j7 = 45
	goto bn
bp:
	fl = int64(uint64(cH) >> (uint(base.I64_extend_i32_u(bA+-64)) % 64))
	fm = 0
	goto K
bq:
	ka = j9
	goto br
bs:
	kd = av >> 31
	ke = av ^ kd - kd
	lw = 0
	kf = base.I32_clz(ke)
	m.StepsLeft = a - 1
	Fn24585(m, bB, base.I64_extend_i32_u(ke), lw, kf+81)
	b = m.M
	a = m.StepsLeft
	po = *(*int64)(unsafe.Add(b, uint32(bB)+8))
	if av < 0 {
		goto h1
	}
	lx = lw
h2:
	pp = *(*int64)(unsafe.Add(b, uint32(bB)))
	ly = po ^ 281474976710656 + base.I64_extend_i32_u(16414-kf)<<48 | lx
	lz = pp
	goto bt
h1:
	lx = int64(-9223372036854775807 - 1)
	goto h2
bu:
	kh = base.B2i32(x != s)
	goto bv
bx:
	bD = 0
	goto m
by:
	if p == s {
		goto h3
	}
	ki = base.B2i32(p < s)
h4:
	if ki != 0 {
		goto h5
	}
	bD = base.B2i32(x^s|(p^s) != 0)
	goto m
h3:
	ki = base.B2i32(uint64(x) < uint64(s))
	goto h4
h5:
	bD = -1
	goto m
bz:
	kj = base.B2i32(uint64(s) < uint64(x))
	goto bA
bB:
	bD = -1
	goto m
bC:
	nQ = 46
	*(*uint8)(unsafe.Add(b, uint32(by)+1)) = uint8(nQ)
	eB = by + 2
	goto bD
bE:
	ko = base.B2i32(x != y)
	goto bF
bH:
	bE = 0
	goto n
bI:
	if p == y {
		goto h6
	}
	kp = base.B2i32(p < y)
h7:
	if kp != 0 {
		goto h8
	}
	bE = base.B2i32(x^y|(p^y) != 0)
	goto n
h6:
	kp = base.B2i32(uint64(x) < uint64(y))
	goto h7
h8:
	bE = -1
	goto n
bJ:
	kq = base.B2i32(uint64(y) < uint64(x))
	goto bK
bL:
	bE = -1
	goto n
bM:
	kv = e + ku
	goto bN
bO:
	eD = kv
	goto bP
bQ:
	eF = bG
	goto bR
bS:
	base.MemoryFill(m, c+7872, int32(32), eF)
	goto bT
bU:
	kw = bG
h9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nS = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nS&32 == 0 {
		goto ia
	}
ib:
	eG = kw - 256
	if 255 < uint32(eG) {
		kw = eG
		goto h9
	}
	kx = eG
	goto bV
ia:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	goto ib
bW:
	m.StepsLeft = a - 1
	Fn24519(m, jN, j6, l0)
	b = m.M
	a = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto bX
bY:
	eI = bH
	goto bZ
b0:
	base.MemoryFill(m, c+7872, int32(48), eI)
	goto b1
b2:
	ky = bH
ic:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	nZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if nZ&32 == 0 {
		goto id
	}
ie:
	eJ = ky - 256
	if 255 < uint32(eJ) {
		ky = eJ
		goto ic
	}
	kz = eJ
	goto b3
id:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto ie
b4:
	m.StepsLeft = a - 1
	Fn24519(m, c+448, bF, l0)
	b = m.M
	a = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto b5
b6:
	eL = aO
	goto b7
b8:
	base.MemoryFill(m, c+7872, int32(48), eL)
	goto b9
ca:
	kA = aO
ig:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n6&32 == 0 {
		goto ih
	}
ii:
	eM = kA - 256
	if 255 < uint32(eM) {
		kA = eM
		goto ig
	}
	kB = eM
	goto cb
ih:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	goto ii
cc:
	m.StepsLeft = a - 1
	Fn24519(m, ey, ks, l0)
	b = m.M
	a = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	goto cd
ce:
	eO = bI
	goto cf
cg:
	base.MemoryFill(m, c+7872, int32(32), eO)
	goto ch
ci:
	kC = bI
ij:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	od = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if od&32 == 0 {
		goto ik
	}
il:
	eP = kC - 256
	if 255 < uint32(eP) {
		kC = eP
		goto ij
	}
	kD = eP
	goto cj
ik:
	m.StepsLeft = a - 1
	Fn24519(m, c+7872, 256, l0)
	b = m.M
	a = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	goto il
ck:
	kE = d
	goto cl
aI:
	cw = ag
	goto aJ
aK:
	ai = d
	goto aL
aM:
	eS = bK
	goto aN
aO:
	base.MemoryFill(m, c+496, int32(32), eS)
	goto aP
aQ:
	kG = bK
im:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oi = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oi&32 == 0 {
		goto in
	}
io:
	eT = kG - 256
	if 255 < uint32(eT) {
		kG = eT
		goto im
	}
	kH = eT
	goto aR
in:
	m.StepsLeft = a - 1
	Fn24519(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto io
aS:
	m.StepsLeft = a - 1
	Fn24519(m, aR, af, l0)
	b = m.M
	a = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto aT
aU:
	eV = bL
	goto aV
aW:
	base.MemoryFill(m, c+496, int32(48), eV)
	goto aX
aY:
	kI = bL
ip:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	op = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if op&32 == 0 {
		goto iq
	}
ir:
	eW = kI - 256
	if 255 < uint32(eW) {
		kI = eW
		goto ip
	}
	kJ = eW
	goto aZ
iq:
	m.StepsLeft = a - 1
	Fn24519(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	goto ir
a0:
	eY = bM
	goto a1
a2:
	base.MemoryFill(m, c+496, int32(48), eY)
	goto a3
a4:
	kK = bM
is:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ou = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ou&32 == 0 {
		goto it
	}
iu:
	eZ = kK - 256
	if 255 < uint32(eZ) {
		kK = eZ
		goto is
	}
	kL = eZ
	goto a5
it:
	m.StepsLeft = a - 1
	Fn24519(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto iu
a6:
	m.StepsLeft = a - 1
	Fn24519(m, aw, bJ, l0)
	b = m.M
	a = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	goto a7
a8:
	e1 = bN
	goto a9
ba:
	base.MemoryFill(m, c+496, int32(32), e1)
	goto bb
bc:
	kM = bN
iv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if oB&32 == 0 {
		goto iw
	}
au:
	e2 = kM - 256
	if 255 < uint32(e2) {
		kM = e2
		goto iv
	}
	kN = e2
	goto bd
iw:
	m.StepsLeft = a - 1
	Fn24519(m, c+496, 256, l0)
	b = m.M
	a = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto au
	goto au
}
func Fn5655(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, f, c, k, z, A, B, C, g, l, n, o, p, j, D, E int32
	var F, h, G, q, r, H, I, J, K, d, L, N, O, i, s, t int32
	var u, v, w, P, x, Q, e, R, S, T int32
	_, _ = L, R
	y = m.G0
	f = y - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn5657(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = C
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = l - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	if l != 111 {
		goto c
	}
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if D != 114 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	h = j + 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = G - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5657(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+12))
	d = 0
	m.StepsLeft = a - 1
	L = Fn5658(m, l0, F, K, 2, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = O
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	t = s - 9
	u = 0
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == u) == u {
		goto m
	}
	if s == 111 {
		j = i
		goto i
	}
c:
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(P+x*40)))
	if Q == 11 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	R = Fn5658(m, l0, x, -1, 17, e, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+212))
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = T - 10
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if !(5000 <= k) {
		*(*int32)(unsafe.Add(b, uint32(c)+212)) = k + 10
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 8787036
	m.StepsLeft = a - 1
	Fn5573(m, l0, 26, 9048617, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	p = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	g = p
	goto g
k:
	h = h + 1
	goto j
m:
	v = i + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	i = v
	goto l
}
func Fn5657(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, d, h, i, j, k, e, v, w, x, y, f, z, l int32
	var n, A, B, C, D, c, E, F, G, g, o, p, q, r int32
	_ = E
	m.StepsLeft = a - 1
	Fn5664(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	if h != 97 {
		goto a
	}
	e = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if w != 100 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(x)+12))
	f = e + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	l = z - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5664(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	c = 0
	m.StepsLeft = a - 1
	E = Fn5658(m, l0, y, D, 1, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = G
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	p = o - 9
	q = 0
	if base.B2i32(23 < uint32(p))|base.B2i32(int32(1)<<(uint(p)%32)&8388627 == q) == q {
		goto i
	}
	if o == 97 {
		e = g
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	k = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	d = k
	goto c
g:
	f = f + 1
	goto f
i:
	r = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	g = r
	goto h
}
func Fn5664(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, c, k, l, n, o, d, p, q, I, J, r, K, h int32
	var L, s, i, N, t, u, v, w, x, y, z, j, e, O, A, B int32
	var P, Q, R, S, f, T, U, V, g, C, D, E int32
	_ = T
	m.StepsLeft = a - 1
	Fn5665(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = H
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto f
	}
	d = c
	p = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p & 255
	if q != 33 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if K != 61 {
		goto a
	}
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(b, uint32(L)+12))
	i = 0
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == i {
		goto i
	}
	t = s
	u = 2
	v = i
j:
	w = d + u
	x = t
	y = v
	z = 0
k:
	j = z
	e = w
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = O - 9
	B = 0
	if base.B2i32(23 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&8388627 == B) == B {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5665(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(b, uint32(R)+12))
	f = 0
	m.StepsLeft = a - 1
	T = Fn5658(m, l0, x, S, 3, y, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = C - 9
	if base.B2i32(23 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&8388627 == 0) != 0 {
		d = g
		p = C
		goto g
	}
	E = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	g = E
	goto m
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto e
i:
	w = h
	x = s
	y = i
	z = 1
	goto k
h:
	if q != 61 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(b, uint32(I)+12))
	r = 1
	t = J
	u = r
	v = r
	goto j
l:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	j = 1
	goto c
d:
	j = 0
	e = e + 1
	goto c
	goto d
}
func Fn5665(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, c, k, l, n, o, d, g, p, h, A, B, C, D int32
	var q, r, i, e, E, s, t, F, G, H, I, j, J, K, L, f int32
	var u, v, w int32
	_ = J
	m.StepsLeft = a - 1
	Fn5666(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	d = c
	g = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 60 {
	case 0, 2:
		goto i
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto f
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	C = base.B2i32(p != 61)
	if p != 61 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		goto c
	}
	q = d + 2
	r = 0
j:
	i = r
	e = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = E - 9
	t = 0
	if base.B2i32(23 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&8388627 == t) == t {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5666(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	j = 0
	m.StepsLeft = a - 1
	J = Fn5658(m, l0, B, I, 4, base.B2i32(g == 60), C, j, j, j)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = u - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		d = f
		g = u
		goto h
	}
	w = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	f = w
	goto l
c:
	q = h
	r = 1
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = 1
	goto d
e:
	i = 0
	e = e + 1
	goto d
	goto e
}
func Fn5666(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, c, h, i, j, k, l, g, v, w, d, x, n, o int32
	var y, z, A, B, e, C, D, E, f, p, q, r int32
	_ = C
	m.StepsLeft = a - 1
	Fn5667(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	l = c
	g = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	c = k
	goto c
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	d = l + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = x - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5667(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	e = 0
	m.StepsLeft = a - 1
	C = Fn5658(m, l0, w, B, 5, base.B2i32(g == 43), e, e, e, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = E
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	q = p - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		l = f
		g = p
		goto e
	}
	r = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	f = r
	goto i
h:
	d = d + 1
	goto g
}
func Fn5667(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, d, i, j, k, l, c, h, y, z, A, B, n, o int32
	var p, C, D, e, E, q, r, F, G, H, I, f, J, K, L, g int32
	var s, t, u int32
	_ = J
	m.StepsLeft = a - 1
	Fn5668(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = x
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = i - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388627 == k) == k {
		goto e
	}
	c = d
	h = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h - 100 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto h
	default:
	}
	if h != 42 {
		goto a
	}
	o = 0
	p = 1
i:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	e = p + c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = E - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5668(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	f = 0
	m.StepsLeft = a - 1
	J = Fn5658(m, l0, D, I, 6, o, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = s - 9
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == 0) != 0 {
		c = g
		h = s
		goto f
	}
	u = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	goto l
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	l = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	d = l
	goto d
c:
	o = n
	p = 3
	goto i
h:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if B != 100 {
		goto a
	}
	n = 2
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y != 105 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if z != 118 {
		goto a
	}
	n = 1
	goto c
k:
	e = e + 1
	goto j
}
func Fn5668(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, h, o, p, q, r, i, s, f, t, u, v, w, N, O int32
	var P, j, x, y, z, A, Q, R, B, c, S, T, C, U, k, l int32
	var D, E, V, F, G, W, X, Y, d, Z, aa, ab, n, H, I, J int32
	var ac, K, ad, ae, g, af, ag int32
	_, _, _ = S, Z, af
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = L
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = h - 9
	if int32(1)<<(uint(o)%32)&8388627 != 0 {
		goto f
	}
	p = 0
g:
	if p != 0 {
		goto h
	}
	if h != 45 {
		w = 3
		goto i
	}
	r = e
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = t - 9
	if 23 < uint32(u) {
		goto l
	}
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		s = f
		goto k
	}
l:
	if t == 45 {
		r = f
		i = i ^ 1
		goto j
	}
	if i == 1 {
		goto m
	}
	v = 2
n:
	w = v
i:
	m.StepsLeft = a - 1
	Fn5669(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = P
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = x - 9
	z = 0
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == z) == z {
		goto p
	}
	if x == 124 {
		goto c
	}
	K = 0
q:
	if K|base.B2i32(h != 45) != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	g = 0
	m.StepsLeft = a - 1
	af = Fn5658(m, l0, ae, -1, 5, w, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	p = base.B2i32(uint32(o) <= 23)
	goto g
h:
	q = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	e = q
	goto e
m:
	v = 3
	goto n
a:
	m.StepsLeft = a
	return
p:
	A = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	j = A
	goto o
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	B = -1
	c = 0
	m.StepsLeft = a - 1
	S = Fn5658(m, l0, B, B, 9, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	k = base.B2i32(U == 0)
	l = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	F = V - 9
	if int32(1)<<(uint(F)%32)&8388627 != 0 {
		goto s
	}
	G = 0
t:
	if G == 0 {
		goto u
	}
	k = 0
	goto d
v:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = base.B2i32(ac != 0)
	goto q
w:
	if H == 124 {
		goto c
	}
	goto v
r:
	D = 1
	E = l + D
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	k = D
	l = E
	goto d
s:
	G = base.B2i32(uint32(F) <= 23)
	goto t
u:
	m.StepsLeft = a - 1
	Fn5669(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+12))
	d = 0
	m.StepsLeft = a - 1
	Z = Fn5658(m, l0, R, Y, 7, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = ab
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	I = H - 9
	if base.B2i32(23 < uint32(I))|base.B2i32(int32(1)<<(uint(I)%32)&8388627 == 0) != 0 {
		goto w
	}
	J = n + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	n = J
	goto x
}
func Fn5669(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, bo, bp, I, bq, br, dq, bs, dr, v, ds, bt float64
	var dt, c, du, g, w, bu, bv, bw, av, bx, dv, x, by, bz, bA, dw int32
	var r, bB, aw, dx, e, bC, bD, bE, bF, bG, dy, ax, n, ay, bH, bI int32
	var bJ, bK, dz, az, h, dA, aA, d, dB, J, dC, dD, dE, dF, bL, aB int32
	var bM, bN, bO, dG, i, bP, y, bQ, dH, bR, z, dI, dJ, dK, bS, bT int32
	var bU, bV, dL, K, aC, j, aD, bW, aE, aF, bX, dM, bY, L, bZ, aG int32
	var aH, b0, dN, b1, N, b2, aI, aJ, b3, dO, b4, O, b5, aK, aL, b6 int32
	var dP, b7, P, Q, b8, dQ, dR, R, S, dS, dT, aM, b9, T, dU, ca int32
	var cb, cc, A, dV, dW, dX, aN, dY, cd, U, dZ, d0, V, d1, ce, cf int32
	var d2, d3, aO, d4, d5, W, X, cg, ch, ci, d6, d7, B, k, o, Y int32
	var Z, d8, cj, ck, aa, d9, cl, ea, cm, eb, ec, ed, ee, ef, eg, cn int32
	var eh, ab, ei, co, ac, ej, ek, ad, cp, cq, cr, aP, cs, s, aQ, aR int32
	var C, aS, ct, aT, cu, ae, D, E, af, cv, cw, cx, cy, cz, aU, aV int32
	var aW, cA, ag, cB, cC, aX, el, aY, em, en, eo, aZ, ep, eq, er, es int32
	var et, eu, ah, ev, a0, ew, cD, ex, ey, cE, p, f, ai, ez, a1, cF int32
	var t, eA, cG, eB, eC, eD, eE, eF, cH, eG, cI, a2, a3, cJ, eH, cK int32
	var aj, eI, a4, ak, eJ, cL, a5, cM, eK, eL, cN, cO, eM, eN, F, eO int32
	var eP, cP, cQ, cR, eQ, eR, eS, eT, eU, al, eV, eW, eX, cS, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, cT, cU, cV, fa, fb, fc int32
	var fd, fe, ff, cW, fg, a6, a7, cX, cY, fh, cZ, q, am, c0, a8, c1 int32
	var fi, a9, c2, c3, an, ao, c4, ba, c5, bb, c6, c7, G, ap, fj, fk int32
	var fl, l, fm, aq, fn, fo, fp, H, c8, fq, fr, bc, fs, ft, fu, fv int32
	var fw, bd, be, fx, bf, bg, fy, fz, fA, fB, fC, fD, fE, bh, fF, c9 int32
	var da, db, dc, fG, fH, fI, bi, fJ, dd, de, fK, fL, ar, bj, df, dg int32
	var dh, fM, fN, as, bk, di, dj, dk, fO, bl, dl, fP, at, fQ, dm, dn int32
	var fR, fS, bm, fT, fU, fV, fW, bn, fX, do, dp int32
	var u int64
	_, _, _, _ = dV, d4, eO, fT
	au = float64(0)
	dt = m.G0
	c = dt - 160
	m.G0 = c
	du = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = du
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	bu = w - 9
	if uint32(bu) <= 31 {
		goto R
	}
S:
	if uint32((w-48)&255) < 10 {
		B = g
		goto d
	}
	bw = g + 1
	av = w - 34
	if 30 < uint32(av) {
		goto v
	}
	bx = int32(1) << (uint(av) % 32)
	if bx&1073750272 != 0 {
		ca = w
		goto T
	}
	if bx&33 != 0 {
		B = g
		goto d
	}
	if av != 12 {
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if uint32((dv-48)&255) < 10 {
		B = g
		goto d
	}
	T = g
h:
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ca = dU
T:
	cb = -1
	if ca&255 == 47 {
		goto U
	}
	cc = 9
V:
	A = 0
	m.StepsLeft = a - 1
	dV = Fn5658(m, l0, cb, cb, cc, A, A, A, A, A)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, uint32(l0)))
	aN = dX
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	switch dY - 9 {
	case 0, 1, 4, 23:
		goto X
	default:
	case 38:
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn5670(m, l0)
	b = m.M
	a = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
i:
	fW = *(*int32)(unsafe.Add(b, uint32(l0)))
	bn = fW
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	do = fX - 9
	if base.B2i32(23 < uint32(do))|base.B2i32(int32(1)<<(uint(do)%32)&8388627 == 0) == 0 {
		dp = bn + 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = dp
		bn = dp
		goto Y
	}
j:
	m.G0 = c + 160
	m.StepsLeft = a
	return
d:
	k = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	Y = o - 9
	if 31 < uint32(Y) {
		goto y
	}
	if int32(1)<<(uint(Y)%32)&8388627 == 0 {
		goto aa
	}
	ck = k + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = ck
	k = ck
	goto Z
ab:
	b9 = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9
	g = b9
	goto Q
R:
	bv = int32(1) << (uint(bu) % 32)
	if bv&8388627 != 0 {
		goto ab
	}
	if bv&-2013265920 != 0 {
		B = g
		goto d
	}
	goto S
v:
	x = bw
	by = w
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = by&255 - 9
	bA = 0
	if base.B2i32(23 < uint32(bz))|base.B2i32(int32(1)<<(uint(bz)%32)&8388627 == bA) == bA {
		goto ad
	}
	r = x - 1
	bB = 50000
	aw = 0
	dx = m.G0
	e = dx - 16
	m.G0 = e
	bC = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if bC < aw {
		goto ae
	}
	bE = bC & 255
	if aw == bE {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bF = bE
af:
	bG = 0
	m.StepsLeft = a - 1
	dy = Fn6121(m, bF, bG)
	b = m.M
	a = m.StepsLeft
	if dy == 0 {
		h = r
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(bB) < uint32(ax) {
		goto z
	}
	n = r + ax
	ay = bB - ax
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if 0 <= bH {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bJ = Fn5095(m, n, e+12)
	b = m.M
	a = m.StepsLeft
	if bJ < 0 {
		h = n
		goto c
	}
	bK = bJ
ai:
	m.StepsLeft = a - 1
	dz = Fn6120(m, bK, bG)
	b = m.M
	a = m.StepsLeft
	if dz == 0 {
		h = n
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(ay) < uint32(az) {
		goto z
	}
	n = n + az
	ay = ay - az
	goto ag
ad:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	x = x + 1
	by = dw
	goto ac
aj:
	bL = 8926920
	if base.B2i32(d == 0)|0 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aB = Fn24556(m, bL)
	b = m.M
	a = m.StepsLeft
	if aB <= 0 {
		goto ak
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bM == 0 {
		goto k
	}
	bN = 0
	if bN < aB {
		goto al
	}
	bO = bN
am:
	dG = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	i = d
	bP = bM
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bP&255 != dG {
		goto A
	}
	if i == bL {
		goto ao
	}
	y = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(i+y))))
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[5]))))
	if bQ != dH {
		goto A
	}
	if y == bO-1 {
		goto aq
	}
	if bQ != 0 {
		y = y + 1
		goto ap
	}
	z = i
e:
	if z != 0 {
		goto ar
	}
	if d == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	bS = Fn24556(m, d)
	b = m.M
	a = m.StepsLeft
	bT = 0
	if bT < bS {
		goto at
	}
	bU = bT
au:
	bV = bU
av:
	dL = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = bV
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(K+dL))))
	switch j - 32 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	case 15:
		R = j
		S = aC
		goto l
	default:
	}
	if j != 0 {
		goto C
	}
	R = j
	S = aC
l:
	dS = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dS].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	if R&255 == 0 {
		T = aM
		goto h
	}
	if S != 0 {
		B = aM
		goto d
	}
	T = aM
	goto h
f:
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, c+128)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
ax:
	if h == 0 {
		goto ay
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == aA {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5077(m, aA, h-aA)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if d != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if J == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(b, uint32(J)+132))
	dD = *(*int32)(unsafe.Add(b, uint32(J)+128))
	m.StepsLeft = a - 1
	Fn5536(m, dC, 0, dD, 12, J+136)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto f
c:
	m.G0 = e + 16
	goto ax
ae:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bD = Fn5095(m, r, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= bD {
		bF = bD
		goto af
	}
	h = r
	goto c
z:
	h = 0
	goto c
ah:
	bI = bH & 255
	if aw == bI {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bK = bI
	goto ai
ay:
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, c+144)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
k:
	z = 0
	goto e
ak:
	z = d
	goto e
al:
	bO = aB
	goto am
A:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bR != 0 {
		i = i + 1
		bP = bR
		goto an
	}
	goto k
ao:
	z = i
	goto e
aq:
	z = i
	goto e
ar:
	dI = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dI].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dK
	goto h
as:
	bV = 0
	goto av
at:
	bU = bS
	goto au
B:
	K = K + 1
	goto aw
C:
	if base.B2i32(j == 13)|base.B2i32(uint32((j-9)&255) < 2) != 0 {
		goto B
	}
	if j != 40 {
		R = j
		S = aC
		goto l
	}
	if d != 0 {
		goto az
	}
	b8 = 0
aA:
	dQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(dQ+K))))
	R = dR
	S = base.B2i32(b8 == 0)
	goto l
az:
	aD = 1
	bW = 8719916
	if d == bW {
		goto aB
	}
	if d == 0 {
		goto aC
	}
	aE = d
	aF = bW
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bX != dM {
		goto aE
	}
	bY = 1
	if bX != 0 {
		aE = aE + bY
		aF = aF + bY
		goto aD
	}
	L = 1
m:
	if L != 0 {
		Q = aD
		goto n
	}
	bZ = 8422936
	if d == bZ {
		goto aF
	}
	if d == 0 {
		goto aG
	}
	aG = d
	aH = bZ
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if b0 != dN {
		goto aI
	}
	b1 = 1
	if b0 != 0 {
		aG = aG + b1
		aH = aH + b1
		goto aH
	}
	N = 1
o:
	if N != 0 {
		Q = aD
		goto n
	}
	b2 = 8444703
	if d == b2 {
		goto aJ
	}
	if d == 0 {
		goto aK
	}
	aI = d
	aJ = b2
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if b3 != dO {
		goto aM
	}
	b4 = 1
	if b3 != 0 {
		aI = aI + b4
		aJ = aJ + b4
		goto aL
	}
	O = 1
p:
	if O != 0 {
		Q = aD
		goto n
	}
	b5 = 8580158
	if d == b5 {
		goto aN
	}
	if d == 0 {
		goto aO
	}
	aK = d
	aL = b5
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if b6 != dP {
		goto aQ
	}
	b7 = 1
	if b6 != 0 {
		aK = aK + b7
		aL = aL + b7
		goto aP
	}
	P = 1
q:
	Q = base.B2i32(P != 0)
n:
	b8 = Q
	goto aA
aB:
	L = 1
	goto m
aC:
	L = 0
	goto m
aE:
	L = 0
	goto m
aF:
	N = 1
	goto o
aG:
	N = 0
	goto o
aI:
	N = 0
	goto o
aJ:
	O = 1
	goto p
aK:
	O = 0
	goto p
aM:
	O = 0
	goto p
aN:
	P = 1
	goto q
aO:
	P = 0
	goto q
aQ:
	P = 0
	goto q
U:
	cc = 8
	goto V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if dZ != 47 {
		goto i
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	if d0 != 47 {
		goto aR
	}
	V = U + 2
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	ce = d1 - 9
	cf = 0
	if base.B2i32(23 < uint32(ce))|base.B2i32(int32(1)<<(uint(ce)%32)&8388627 == cf) == cf {
		goto aT
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	d3 = *(*int32)(unsafe.Add(b, uint32(d2)+12))
	aO = 0
	m.StepsLeft = a - 1
	d4 = Fn5658(m, l0, d3, -1, 10, 6, 1, aO, aO, aO)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5670(m, l0)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
D:
	d7 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d7 == 0 {
		goto w
	}
	goto i
X:
	cd = aN + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cd
	aN = cd
	goto W
aR:
	W = U + 1
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = W
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	switch X {
	case 0:
		goto D
	default:
	case 9, 10, 13, 32:
		goto aV
	}
	cg = base.I32_extend8_s(X)
	if base.B2i32(cg < 0)|base.B2i32(uint32((cg|32-97)&255) < 26) != 0 {
		goto r
	}
	ch = X - 42
	if int32(1)<<(uint(ch)%32)&4194321 != 0 {
		goto aW
	}
	ci = 0
aX:
	if ci != 0 {
		goto r
	}
	if X != 95 {
		goto D
	}
	goto r
aT:
	V = V + 1
	goto aS
aV:
	W = W + 1
	goto aU
aW:
	ci = base.B2i32(uint32(ch) <= 22)
	goto aX
s:
	fK = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fK != 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(b, uint32(l0)))
	ar = fL
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	df = bj - 9
	dg = 0
	if base.B2i32(23 < uint32(df))|base.B2i32(int32(1)<<(uint(df)%32)&8388627 == dg) == dg {
		goto aZ
	}
	if bj == 91 {
		goto E
	}
	bl = ar
	dl = bj
a0:
	if dl != 47 {
		goto i
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+1)))
	if fP != 47 {
		goto x
	}
	at = bl + 2
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = at
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	dm = fQ - 9
	dn = 0
	if base.B2i32(23 < uint32(dm))|base.B2i32(int32(1)<<(uint(dm)%32)&8388627 == dn) == dn {
		goto a2
	}
	fR = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fS = *(*int32)(unsafe.Add(b, uint32(fR)+12))
	bm = 0
	m.StepsLeft = a - 1
	fT = Fn5658(m, l0, fS, -1, 10, 6, 1, bm, bm, bm)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto x
b:
	fI = *(*int32)(unsafe.Add(b, uint32(l0)))
	bi = fI
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	dd = fJ - 9
	if base.B2i32(23 < uint32(dd))|base.B2i32(int32(1)<<(uint(dd)%32)&8388627 == 0) != 0 {
		goto s
	}
	de = bi + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = de
	bi = de
	goto a3
F:
	fx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bf = -1
	*(*int32)(unsafe.Add(b, uint32(fx)+12)) = bf
	bg = 0
	m.StepsLeft = a - 1
	fy = Fn5658(m, l0, bf, bf, 12, bg, bg, bg, be, bd)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == -1 {
		goto a4
	}
a5:
	fE = *(*int32)(unsafe.Add(b, uint32(l0)))
	bh = fE
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	c9 = fF - 9
	da = 0
	if base.B2i32(23 < uint32(c9))|base.B2i32(int32(1)<<(uint(c9)%32)&8388627 == da) == da {
		goto a7
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if dc == 0 {
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(dc)+196)))
	if fG&2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 8712697
	m.StepsLeft = a - 1
	Fn5573(m, l0, 24, 9048617, c+96)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8655641
	m.StepsLeft = a - 1
	Fn5573(m, l0, 1, 9048617, c+16)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
g:
	if (am|32)&255 == 101 {
		goto a8
	}
	bt = v
a9:
	c7 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c7 == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(b, uint32(c7)+200))
	if G == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(b, uint32(G)+4))
	if ap == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = fj
	*(*int32)(unsafe.Add(b, uint32(ap)+24)) = 0
	fk = *(*int32)(unsafe.Add(b, uint32(G)+16))
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = fk - 1
	H = ap
ba:
	*(*float64)(unsafe.Add(b, uint32(H)+16)) = bt
	c8 = 3
	*(*int32)(unsafe.Add(b, uint32(H))) = c8
	fq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fr = *(*int32)(unsafe.Add(b, uint32(fq)+12))
	bc = 0
	m.StepsLeft = a - 1
	fs = Fn5658(m, l0, fr, -1, 11, c8, bc, bc, H, bc)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs != -1 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5578(m, fu, H)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b
H:
	cV = 0
	m.StepsLeft = a - 1
	fa = Fn5658(m, l0, cU, -1, 13, cT, cV, cV, f, p)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == -1 {
		goto bb
	}
bc:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)))
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	a6 = base.B2i32(fg == 0)
	a7 = cW
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a6 == 0 {
		goto bd
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	cZ = fh - 9
	if base.B2i32(23 < uint32(cZ))|base.B2i32(int32(1)<<(uint(cZ)%32)&8388627 == 0) != 0 {
		goto b
	}
	a6 = 0
	goto I
be:
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, c+112)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto s
y:
	ac = o - 48
	if 10 <= uint32(ac&255) {
		goto bf
	}
bg:
	ek = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ek != 0 {
		goto b
	}
	if base.B2i32(o != 46)&base.B2i32(uint32(o) < 48) != 0 {
		goto bh
	}
	if uint32(ac&255) <= 9 {
		goto bi
	}
	s = k
	aQ = o
	I = au
bj:
	if aQ&255 != 46 {
		goto bk
	}
	aR = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if 48 <= uint32(C) {
		goto bl
	}
	if 10 <= uint32(ac&255) {
		goto G
	}
	ae = aR
	D = C
	E = 0
J:
	if 9 < uint32((D-48)&255) {
		goto bm
	}
	af = ae + 1
	cv = D
	cw = E
	bq = au
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = af
	cx = 255
	cy = 48
	br = base.F64_add(base.F64_mul(bq, float64(10)), base.F64_convert_i32_u(cv&cx-cy))
	cz = 1
	aU = af + cz
	aV = cw + cz
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cA = aW - cy
	if 9 < uint32(cA&cx) {
		goto bo
	}
	if uint32(aV) < uint32(E+20) {
		af = aU
		cv = aW
		cw = aV
		bq = br
		goto bn
	}
bo:
	m.StepsLeft = a - 1
	dq = Fn24475(m, float64(10), base.F64_convert_i32_u(aV))
	b = m.M
	a = m.StepsLeft
	bs = base.F64_add(I, base.F64_div(br, dq))
	if 9 < uint32(cA&255) {
		goto bp
	}
	ag = aU
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ag
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cC = ag + 1
	if uint32((cB-48)&255) < 10 {
		ag = cC
		goto bq
	}
	q = cC - 1
	am = cB
	v = bs
	goto g
br:
	m.StepsLeft = a - 1
	Fn5655(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eg != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(l0)))
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(cn))))
	if eh != 41 {
		goto be
	}
	ab = cn + 1
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ab
	ei = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	co = ei - 9
	if base.B2i32(23 < uint32(co))|base.B2i32(int32(1)<<(uint(co)%32)&8388627 == 0) != 0 {
		goto b
	}
	ab = ab + 1
	goto bs
bt:
	*(*int32)(unsafe.Add(b, uint32(l0))) = k + 1
	m.StepsLeft = a - 1
	aa = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if aa != 0 {
		goto bu
	}
bv:
	ec = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[ec].(func(*base.Module, int32))(m, aa)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8736970
	m.StepsLeft = a - 1
	Fn5573(m, l0, 4, 9048617, c+80)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
aa:
	if Y == 27 {
		goto bt
	}
	if Y != 31 {
		goto y
	}
	Z = k + 1
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = Z
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cj = d8 - 9
	if base.B2i32(23 < uint32(cj))|base.B2i32(int32(1)<<(uint(cj)%32)&8388627 == 0) != 0 {
		goto br
	}
	Z = Z + 1
	goto bw
bu:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if ea != 58 {
		goto bx
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = cl + 1
	m.StepsLeft = a - 1
	cm = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if cm != 0 {
		bd = aa
		be = cm
		goto F
	}
	goto bv
bx:
	bd = 0
	be = aa
	goto F
bh:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8655641
	m.StepsLeft = a - 1
	Fn5573(m, l0, 1, 9048617, c)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
bm:
	m.StepsLeft = a - 1
	dr = Fn24475(m, float64(10), base.F64_convert_i32_u(E))
	b = m.M
	a = m.StepsLeft
	q = ae
	am = D
	v = base.F64_add(I, base.F64_div(float64(0), dr))
	goto g
K:
	m.StepsLeft = a - 1
	ah = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if ah == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)))
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ew != 58 {
		goto by
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a0 + 1
	m.StepsLeft = a - 1
	cD = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if cD == 0 {
		goto L
	}
	ey = *(*int32)(unsafe.Add(b, uint32(l0)))
	cE = ey
	p = ah
	f = cD
bz:
	ai = cE
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	a1 = ez - 9
	if 31 < uint32(a1) {
		goto M
	}
	if int32(1)<<(uint(a1)%32)&8388627 != 0 {
		goto bB
	}
	if a1 != 31 {
		goto M
	}
	t = ai + 1
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	cG = eA - 9
	if base.B2i32(23 < uint32(cG))|base.B2i32(int32(1)<<(uint(cG)%32)&8388627 == 0) != 0 {
		goto bD
	}
	t = t + 1
	goto bC
bE:
	m.StepsLeft = a - 1
	aX = Fn5671(m, l0)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aY = Fn5604(m, l0, aX)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if aY == 0 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eo = *(*int32)(unsafe.Add(b, uint32(en)+12))
	aZ = 0
	m.StepsLeft = a - 1
	ep = Fn5658(m, l0, eo, -1, 11, 4, aZ, aZ, aY, aZ)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != -1 {
		goto N
	}
	er = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5578(m, er, aY)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
N:
	et = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[et].(func(*base.Module, int32))(m, aX)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
bf:
	switch o - 34 {
	case 0, 5:
		goto bE
	default:
		goto K
	case 12:
	}
	ej = int32(*(*uint8)(unsafe.Add(b, uint32(k+1))))
	if 9 < uint32((ej-48)&255) {
		goto K
	}
	goto bg
bi:
	ad = k + 1
	cp = o
	bo = au
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ad
	cq = 255
	cr = 48
	bp = base.F64_add(base.F64_mul(bo, float64(10)), base.F64_convert_i32_u(cp&cq-cr))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	cs = ad + 1
	if uint32((aP-cr)&cq) < 10 {
		ad = cs
		cp = aP
		bo = bp
		goto bG
	}
	s = cs - 1
	aQ = aP
	I = bp
	goto bj
bk:
	q = s
	am = aQ
	v = I
	goto g
bH:
	if C != 48 {
		goto bI
	}
	aS = 2
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = s + aS
	*(*int32)(unsafe.Add(b, uint32(l0))) = ct
	aT = aS + 1
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	if cu == 48 {
		aS = aT
		goto bJ
	}
	ae = s + aT - 1
	D = cu
	E = aT - 2
	goto J
bl:
	if base.B2i32(uint32(ac&255) < 10)|base.B2i32(uint32(C) < 58) != 0 {
		goto bH
	}
	goto G
bI:
	ae = aR
	D = C
	E = 0
	goto J
bp:
	q = aU - 1
	am = aW
	v = bs
	goto g
bF:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto N
L:
	e5 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e5].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, c+32)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto b
by:
	cE = a0
	p = 0
	f = ah
	goto bz
bD:
	cH = 1
	if p != 0 {
		a4 = t
		ak = cH
		goto O
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eG != 99 {
		a4 = t
		ak = cH
		goto O
	}
	cI = 8437027
	if f == cI {
		goto bK
	}
	if f == 0 {
		goto bL
	}
	a2 = f
	a3 = cI
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if cJ != eH {
		goto bN
	}
	cK = 1
	if cJ != 0 {
		a2 = a2 + cK
		a3 = a3 + cK
		goto bM
	}
	aj = 1
u:
	eI = *(*int32)(unsafe.Add(b, uint32(l0)))
	a4 = eI
	ak = base.B2i32(aj == 0)
O:
	eJ = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cL = -1
	*(*int32)(unsafe.Add(b, uint32(eJ)+12)) = cL
	a5 = 0
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if base.B2i32(cM == a5)|base.B2i32(cM == 41) != 0 {
		cT = a5
		cU = cL
		goto H
	}
	m.StepsLeft = a - 1
	Fn5655(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eL == 0 {
		goto bO
	}
bP:
	e1 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e1].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e3].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
bQ:
	eB = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eB].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eD].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, c+48)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
M:
	goto bQ
bB:
	cF = ai + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cF
	ai = cF
	goto bA
bK:
	aj = 1
	goto u
bL:
	aj = 0
	goto u
bN:
	aj = 0
	goto u
bO:
	cN = -1
	cO = a5
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eN = *(*int32)(unsafe.Add(b, uint32(eM)+12))
	F = 0
	m.StepsLeft = a - 1
	eO = Fn5658(m, l0, cN, eN, 14, F, F, F, F, F)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cP = cO + 1
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if cR != 44 {
		goto bS
	}
	al = cQ + 1
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = al
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	switch eV {
	case 0:
		goto P
	default:
	case 9, 10, 13, 32:
		goto bU
	}
	cS = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eY = *(*int32)(unsafe.Add(b, uint32(cS)+12))
	*(*int32)(unsafe.Add(b, uint32(cS)+12)) = -1
	m.StepsLeft = a - 1
	Fn5655(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e0 == 0 {
		cN = eY
		cO = cP
		goto bR
	}
	goto bP
P:
	eW = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eX = *(*int32)(unsafe.Add(b, uint32(eW)+12))
	cT = cP
	cU = eX
	goto H
bS:
	if cR == 41 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eQ].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eS].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, c - -64)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
bU:
	al = al + 1
	goto bT
bb:
	fc = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fc].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fe].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto bc
bd:
	cX = 1
	cY = a7 + cX
	*(*int32)(unsafe.Add(b, uint32(l0))) = cY
	a6 = cX
	a7 = cY
	goto I
a8:
	c0 = q + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c0
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(q)+1)))
	switch a8 - 43 {
	case 0, 2:
		goto bV
	default:
		a9 = a8
		c2 = c0
	}
bW:
	c3 = 0
	if uint32((a9-48)&255) <= 9 {
		goto bX
	}
	bb = c3
bY:
	if a8 == 45 {
		goto bZ
	}
	c6 = bb
b0:
	m.StepsLeft = a - 1
	ds = Fn24475(m, float64(10), base.F64_convert_i32_s(c6))
	b = m.M
	a = m.StepsLeft
	bt = base.F64_mul(v, ds)
	goto a9
bV:
	c1 = q + 2
	*(*int32)(unsafe.Add(b, uint32(l0))) = c1
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(q)+2)))
	a9 = fi
	c2 = c1
	goto bW
bX:
	an = c3
	ao = c2 + 1
	c4 = a9
b1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ao
	if an < 1000000 {
		goto b2
	}
	ba = an
b3:
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if uint32((c5-48)&255) < 10 {
		an = ba
		ao = ao + 1
		c4 = c5
		goto b1
	}
	bb = ba
	goto bY
b2:
	ba = an*10 + c4&255 - 48
	goto b3
bZ:
	c6 = 0 - bb
	goto b0
t:
	fl = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	l = m.T0[fl].(func(*base.Module, int32) int32)(m, 48)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if l != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aq != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto b
b4:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l))) = u
	H = l
	goto ba
b5:
	fn = *(*int32)(unsafe.Add(b, uint32(aq)+132))
	fo = *(*int32)(unsafe.Add(b, uint32(aq)+128))
	m.StepsLeft = a - 1
	Fn5536(m, fn, 0, fo, 12, aq+136)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b6
a4:
	fA = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fA].(func(*base.Module, int32))(m, bd)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fC].(func(*base.Module, int32))(m, be)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto a5
a7:
	db = bh + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = db
	bh = db
	goto a6
aZ:
	dh = ar + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dh
	ar = dh
	goto aY
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5672(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(b, uint32(l0)))
	as = fN
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	di = bk - 9
	dj = 0
	if base.B2i32(23 < uint32(di))|base.B2i32(int32(1)<<(uint(di)%32)&8388627 == dj) == dj {
		goto b8
	}
	if bk == 91 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fO != 0 {
		goto j
	}
	bl = as
	dl = bk
	goto a0
b8:
	dk = as + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dk
	as = dk
	goto b7
a2:
	at = at + 1
	goto a1
}
func Fn5670(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, d, y, n, e, z, o, p, A, B, k, C, D int32
	var E, F, G, f, H, g, I, h, J, q, i, K, r, s, L, N int32
	var l, O, P, Q, R, j, S, t, u int32
	_, _ = C, O
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = v + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	switch w - 9 {
	case 0, 1, 4, 23:
		goto e
	default:
	case 38:
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn5673(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = G
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch H - 9 {
	case 0, 1, 4, 23:
		goto h
	default:
	case 38:
		goto i
	}
c:
	m.StepsLeft = a
	return
f:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if x != 47 {
		goto j
	}
	e = c + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	k = 0
	m.StepsLeft = a - 1
	C = Fn5658(m, l0, B, -1, 10, 6, 1, k, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto d
j:
	d = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = y - 9
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == 0) != 0 {
		goto b
	}
	d = d + 1
	goto m
l:
	e = e + 1
	goto k
a:
	m.StepsLeft = a
	return
h:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	f = u
	goto g
i:
	g = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if I != 47 {
		goto o
	}
	i = g + 2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = K - 9
	s = 0
	if base.B2i32(23 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&8388627 == s) == s {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	l = 0
	m.StepsLeft = a - 1
	O = Fn5658(m, l0, N, -1, 10, 6, 1, l, l, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5673(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = R
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch S - 9 {
	case 0, 1, 4, 23:
		goto t
	default:
		goto c
	case 38:
		g = j
		goto n
	}
o:
	h = g + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = J - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		goto r
	}
	h = h + 1
	goto u
q:
	i = i + 1
	goto p
t:
	t = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	j = t
	goto s
}
func Fn5672(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, x, i, y, e, j, k, l, n, f, z, o, p, A, B int32
	var C, D, E, F, q, c, G, H, r, I, J, s, g, h, t, u int32
	var K, v int32
	_ = G
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	e = x
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = j - 9
	l = 0
	if base.B2i32(23 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&8388627 == l) == l {
		goto f
	}
	if j != 91 {
		goto c
	}
	f = e + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = -1
	m.StepsLeft = a - 1
	Fn5655(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if D != 93 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if l1 != 0 {
		goto i
	}
	q = 15
j:
	c = 0
	m.StepsLeft = a - 1
	G = Fn5658(m, l0, y, F, q, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if I == 0 {
		goto k
	}
	s = 0
l:
	g = r
	h = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = K - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		goto b
	}
	h = 0
	goto d
f:
	n = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	e = n
	goto e
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
k:
	s = 1
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8679462
	m.StepsLeft = a - 1
	Fn5573(m, l0, 6, 9048617, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	f = f + 1
	goto g
a:
	m.StepsLeft = a
	return
i:
	q = 16
	goto j
m:
	t = 1
	u = g + t
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	h = t
	goto d
}
func Fn5673(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, cr, g, cs, r, ct, cu, z, cv, aQ, A, cw, aR, aS, cx, cy int32
	var aT, X, cz, cA, c, cB, i, cC, aU, Y, Z, aV, cD, aW, B, aX int32
	var aa, ab, aY, cE, aZ, C, a0, ac, ad, a1, cF, a2, D, a3, ae, af int32
	var a4, cG, a5, E, a6, ag, ah, a7, cH, a8, v, a9, ai, aj, ba, cI int32
	var bb, F, bc, bd, ak, al, be, cJ, bf, w, bg, am, an, bh, cK, bi int32
	var G, bj, bk, ao, ap, bl, cL, bm, H, bn, aq, ar, bo, cM, bp, I int32
	var bq, as, at, br, cN, bs, J, bt, au, av, bu, cO, bv, K, bw, aw int32
	var bx, ax, ay, by, cP, bz, L, az, h, cQ, s, cR, cS, cT, cU, bA int32
	var bB, cV, bC, e, f, cW, cX, cY, cZ, x, aA, bD, bE, bF, bG, bH int32
	var c0, bI, c1, bJ, d, y, o, aB, aC, bK, aD, aE, bL, c2, bM, N int32
	var bN, aF, aG, bO, c3, bP, O, bQ, aH, aI, bR, c4, bS, P, bT, aJ int32
	var aK, bU, c5, bV, Q, bW, aL, R, c6, S, bX, bY, bZ, b0, b1, c7 int32
	var c8, b2, c9, da, db, dc, T, b3, b4, b5, b6, b7, U, b8, aM, b9 int32
	var ca, cb, dd, de, df, cc, dg, cd, ce, dh, di, t, u, j, dj, V int32
	var dk, dl, cf, W, cg, ch, dm, ci, dn, do, dp, aN, cj, dq, dr, aO int32
	var ds, dt, du, ck, dv, dw, dx, dy, dz, dA, k, l, p, q, cl, dB int32
	var dC, aP, cm, cn, co, cp, dD, dE, dF, dG, dH, cq, dI, dJ, dK, dL int32
	var dM, dN int32
	_ = cz
	n = 0
	cr = m.G0
	g = cr - 80
	m.G0 = g
	cs = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = cs + 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(r-1))))
	switch ct - 9 {
	case 0, 1, 4, 23:
		goto E
	default:
	case 33:
		bC = n
		goto w
	case 37:
		goto F
	}
	m.StepsLeft = a - 1
	c = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(b, uint32(l0)))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if cV != 64 {
		e = bA
		f = 4
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = bB + 1
	e = bA
	f = 3
b:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if cW != 0 {
		goto H
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = cZ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bD = aA - 9
	bE = 0
	if base.B2i32(23 < uint32(bD))|base.B2i32(int32(1)<<(uint(bD)%32)&8388627 == bE) == bE {
		goto J
	}
	if e|base.B2i32(aA != 42) == 0 {
		goto K
	}
	if e == 0 {
		goto L
	}
	bJ = x
	d = e
	y = aA
M:
	o = bJ + 1
	aB = y
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = aB - 9
	if 31 < uint32(aC) {
		goto x
	}
	if int32(1)<<(uint(aC)%32)&8388627 != 0 {
		goto O
	}
	if aC != 31 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	bK = 8444703
	if d == bK {
		goto P
	}
	if d == 0 {
		goto Q
	}
	aD = d
	aE = bK
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bL != c2 {
		goto S
	}
	bM = 1
	if bL != 0 {
		aD = aD + bM
		aE = aE + bM
		goto R
	}
	N = 1
f:
	if N != 0 {
		goto T
	}
	bN = 8719916
	if d == bN {
		goto U
	}
	if d == 0 {
		goto V
	}
	aF = d
	aG = bN
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bO != c3 {
		goto X
	}
	bP = 1
	if bO != 0 {
		aF = aF + bP
		aG = aG + bP
		goto W
	}
	O = 1
g:
	if O != 0 {
		aL = 0
		R = n
		goto y
	}
	bQ = 8580158
	if d == bQ {
		goto Y
	}
	if d == 0 {
		goto Z
	}
	aH = d
	aI = bQ
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bR != c4 {
		goto ab
	}
	bS = 1
	if bR != 0 {
		aH = aH + bS
		aI = aI + bS
		goto aa
	}
	P = 1
h:
	if P != 0 {
		goto ac
	}
	bT = 8422936
	if d == bT {
		goto ad
	}
	if d == 0 {
		goto ae
	}
	aJ = d
	aK = bT
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bU != c5 {
		goto ag
	}
	bV = 1
	if bU != 0 {
		aJ = aJ + bV
		aK = aK + bV
		goto af
	}
	Q = 1
i:
	if Q == 0 {
		goto ah
	}
	bW = 3
ai:
	aL = 0
	R = bW
y:
	c6 = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = c6
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bY = bX - 9
	bZ = 0
	if base.B2i32(23 < uint32(bY))|base.B2i32(int32(1)<<(uint(bY)%32)&8388627 == bZ) == bZ {
		goto ak
	}
	b1 = 1
	if aL != 0 {
		goto al
	}
	b7 = S
	U = d
	b8 = bX
	aM = b1
am:
	if b8 != 41 {
		goto an
	}
	b9 = b7
	ca = U
	cb = aM
ao:
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9 + 1
	k = ca
	l = 0
	p = cb
	q = R
d:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dB = *(*int32)(unsafe.Add(b, uint32(cl)+12))
	*(*int32)(unsafe.Add(b, uint32(cl)+12)) = -1
	dC = *(*int32)(unsafe.Add(b, uint32(l0)))
	aP = dC
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	cn = cm - 9
	co = 0
	if base.B2i32(23 < uint32(cn))|base.B2i32(int32(1)<<(uint(cn)%32)&8388627 == co) == co {
		goto aq
	}
	if cm == 91 {
		goto z
	}
	cq = -1
ar:
	m.StepsLeft = a - 1
	dI = Fn5658(m, l0, dB, cq, 10, f, p, q, l, k)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dM].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
e:
	m.G0 = g + 80
	m.StepsLeft = a
	return
w:
	e = bC
	f = 4
	goto b
F:
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cu != 46 {
		goto as
	}
	A = r + 1
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aR = cw - 9
	aS = 0
	if base.B2i32(23 < uint32(aR))|base.B2i32(int32(1)<<(uint(aR)%32)&8388627 == aS) == aS {
		goto au
	}
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cy = *(*int32)(unsafe.Add(b, uint32(cx)+12))
	aT = 10
	X = 0
	m.StepsLeft = a - 1
	cz = Fn5658(m, l0, cy, -1, aT, aT, 1, X, X, X)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto e
E:
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	r = r + 1
	goto D
as:
	z = r
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aQ = cv - 9
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == 0) != 0 {
		goto e
	}
	z = z + 1
	goto av
au:
	A = A + 1
	goto at
a:
	m.StepsLeft = a
	return
G:
	i = 4
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch cC - 97 {
	case 0:
		goto aw
	default:
		e = c
		f = i
		goto b
	case 2:
		goto ax
	case 3:
		goto ay
	case 5:
		goto az
	case 13:
		goto aA
	case 15:
		goto aB
	case 18:
		goto aC
	}
c:
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = cQ + 1
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(s-1))))
	switch cR - 9 {
	case 0, 1, 4, 23:
		goto aE
	default:
		e = c
		f = i
		goto b
	case 49:
		goto aF
	}
aG:
	h = 6
	goto c
aH:
	if C != 0 {
		goto aI
	}
	az = base.B2i32(B != 0)
aJ:
	if az != 0 {
		h = az
		goto c
	}
	e = c
	f = i
	goto b
aC:
	bx = 8660730
	if c == bx {
		goto aK
	}
	if c == 0 {
		goto aL
	}
	ax = c
	ay = bx
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if by != cP {
		goto aN
	}
	bz = 1
	if by != 0 {
		ax = ax + bz
		ay = ay + bz
		goto aM
	}
	L = 1
j:
	if L == 0 {
		e = c
		f = i
		goto b
	}
	h = 13
	goto c
aB:
	bn = 8442265
	if c == bn {
		goto aO
	}
	if c == 0 {
		goto aP
	}
	aq = c
	ar = bn
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bo != cM {
		goto aR
	}
	bp = 1
	if bo != 0 {
		aq = aq + bp
		ar = ar + bp
		goto aQ
	}
	I = 1
k:
	bq = 8656694
	if c == bq {
		goto aS
	}
	if c == 0 {
		goto aT
	}
	as = c
	at = bq
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if br != cN {
		goto aV
	}
	bs = 1
	if br != 0 {
		as = as + bs
		at = at + bs
		goto aU
	}
	J = 1
l:
	bt = 8653933
	if c == bt {
		goto aW
	}
	if c == 0 {
		goto aX
	}
	au = c
	av = bt
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bu != cO {
		goto aZ
	}
	bv = 1
	if bu != 0 {
		au = au + bv
		av = av + bv
		goto aY
	}
	K = 1
m:
	if K == 0 {
		goto a0
	}
	h = 12
	goto c
aA:
	bk = 8739518
	if c == bk {
		goto a1
	}
	if c == 0 {
		goto a2
	}
	ao = c
	ap = bk
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bl != cL {
		goto a4
	}
	bm = 1
	if bl != 0 {
		ao = ao + bm
		ap = ap + bm
		goto a3
	}
	H = 1
n:
	if H == 0 {
		e = c
		f = i
		goto b
	}
	h = 9
	goto c
az:
	bd = 8646630
	if c == bd {
		goto a5
	}
	if c == 0 {
		goto a6
	}
	ak = c
	al = bd
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if be != cJ {
		goto a8
	}
	bf = 1
	if be != 0 {
		ak = ak + bf
		al = al + bf
		goto a7
	}
	w = 1
o:
	bg = 8653915
	if c == bg {
		goto a9
	}
	if c == 0 {
		goto ba
	}
	am = c
	an = bg
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bh != cK {
		goto bc
	}
	bi = 1
	if bh != 0 {
		am = am + bi
		an = an + bi
		goto bb
	}
	G = 1
p:
	if G == 0 {
		goto bd
	}
	h = 8
	goto c
ay:
	a6 = 8448676
	if c == a6 {
		goto be
	}
	if c == 0 {
		goto bf
	}
	ag = c
	ah = a6
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if a7 != cH {
		goto bh
	}
	a8 = 1
	if a7 != 0 {
		ag = ag + a8
		ah = ah + a8
		goto bg
	}
	v = 1
q:
	a9 = 8660699
	if c == a9 {
		goto bi
	}
	if c == 0 {
		goto bj
	}
	ai = c
	aj = a9
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ba != cI {
		goto bl
	}
	bb = 1
	if ba != 0 {
		ai = ai + bb
		aj = aj + bb
		goto bk
	}
	F = 1
r:
	if F != 0 {
		goto aG
	}
	if v != 0 {
		goto bm
	}
	bc = 0
bn:
	if v != 0 {
		h = bc
		goto c
	}
	e = c
	f = i
	goto b
ax:
	a3 = 8748888
	if c == a3 {
		goto bo
	}
	if c == 0 {
		goto bp
	}
	ae = c
	af = a3
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if a4 != cG {
		goto br
	}
	a5 = 1
	if a4 != 0 {
		ae = ae + a5
		af = af + a5
		goto bq
	}
	E = 1
s:
	if E != 0 {
		h = 4
		goto c
	}
	bC = c
	goto w
aw:
	aU = 8529770
	if c == aU {
		goto bs
	}
	if c == 0 {
		goto bt
	}
	Y = c
	Z = aU
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aV != cD {
		goto bv
	}
	aW = 1
	if aV != 0 {
		Y = Y + aW
		Z = Z + aW
		goto bu
	}
	B = 1
t:
	aX = 8660718
	if c == aX {
		goto bw
	}
	if c == 0 {
		goto bx
	}
	aa = c
	ab = aX
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if aY != cE {
		goto bz
	}
	aZ = 1
	if aY != 0 {
		aa = aa + aZ
		ab = ab + aZ
		goto by
	}
	C = 1
u:
	a0 = 8672804
	if c == a0 {
		goto bA
	}
	if c == 0 {
		goto bB
	}
	ac = c
	ad = a0
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a1 != cF {
		goto bD
	}
	a2 = 1
	if a1 != 0 {
		ac = ac + a2
		ad = ad + a2
		goto bC
	}
	D = 1
v:
	if D == 0 {
		goto aH
	}
	h = 3
	goto c
bs:
	B = 1
	goto t
bt:
	B = 0
	goto t
bv:
	B = 0
	goto t
bw:
	C = 1
	goto u
bx:
	C = 0
	goto u
bz:
	C = 0
	goto u
bA:
	D = 1
	goto v
bB:
	D = 0
	goto v
bD:
	D = 0
	goto v
bo:
	E = 1
	goto s
bp:
	E = 0
	goto s
br:
	E = 0
	goto s
be:
	v = 1
	goto q
bf:
	v = 0
	goto q
bh:
	v = 0
	goto q
bi:
	F = 1
	goto r
bj:
	F = 0
	goto r
bl:
	F = 0
	goto r
bm:
	bc = 5
	goto bn
a5:
	w = 1
	goto o
a6:
	w = 0
	goto o
a8:
	w = 0
	goto o
a9:
	G = 1
	goto p
ba:
	G = 0
	goto p
bc:
	G = 0
	goto p
bd:
	if w != 0 {
		goto bE
	}
	bj = 0
bF:
	if w != 0 {
		h = bj
		goto c
	}
	e = c
	f = i
	goto b
bE:
	bj = 7
	goto bF
a1:
	H = 1
	goto n
a2:
	H = 0
	goto n
a4:
	H = 0
	goto n
aO:
	I = 1
	goto k
aP:
	I = 0
	goto k
aR:
	I = 0
	goto k
aS:
	J = 1
	goto l
aT:
	J = 0
	goto l
aV:
	J = 0
	goto l
aW:
	K = 1
	goto m
aX:
	K = 0
	goto m
aZ:
	K = 0
	goto m
a0:
	if I != 0 {
		goto bG
	}
	bw = 0
bH:
	if J != 0 {
		goto bI
	}
	aw = bw
bJ:
	if aw != 0 {
		h = aw
		goto c
	}
	e = c
	f = i
	goto b
bG:
	bw = 10
	goto bH
bI:
	aw = 11
	goto bJ
aK:
	L = 1
	goto j
aL:
	L = 0
	goto j
aN:
	L = 0
	goto j
aI:
	az = 2
	goto aJ
aF:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if cS != 58 {
		e = c
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s + 1
	cT = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[cT].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = 0
	f = h
	goto b
aE:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	s = s + 1
	goto aD
H:
	cX = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[cX].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
J:
	bF = x + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = bF
	x = bF
	goto I
K:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + 1
	bG = 0
	k = bG
	l = bG
	p = 3
	q = n
	goto d
bK:
	*(*int32)(unsafe.Add(b, uint32(g))) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, g)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto e
L:
	m.StepsLeft = a - 1
	bH = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bH == 0 {
		goto bK
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l0)))
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	bJ = bI
	d = bH
	y = c1
	goto M
ah:
	dx = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dx].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, g+48)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto e
O:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	o = o + 1
	aB = dw
	goto N
x:
	if base.B2i32(base.B2i32(y != 13)&base.B2i32(uint32((y-11)&255) < 254)&base.B2i32(y != 32) == 0)|base.B2i32(aB != 58) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if dg == 42 {
		goto bM
	}
	cd = 5
	m.StepsLeft = a - 1
	ce = Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if ce != 0 {
		t = ce
		u = cd
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = 8592008
	m.StepsLeft = a - 1
	Fn5573(m, l0, 7, 9048617, g+32)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	t = 0
	u = cd
A:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(j)+196)))
	if dj&1 == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	V = 0
	if base.B2i32(j == V)|base.B2i32(d == V) != 0 {
		aO = V
		goto B
	}
	m.StepsLeft = a - 1
	dk = Fn5081(m, d, 8619858)
	b = m.M
	a = m.StepsLeft
	if dk != 0 {
		aO = 8739221
		goto B
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)+56))
	if dl == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(b, uint32(j)+60))
	if cf <= 0 {
		goto C
	}
	W = 0
	cg = cf
	ch = V
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = *(*int32)(unsafe.Add(b, uint32(j)+56))
	ci = *(*int32)(unsafe.Add(b, uint32(dm+W)))
	if ci != 0 {
		goto bO
	}
	aN = cg
bP:
	cj = ch + 1
	if cj < aN {
		W = W + 4
		cg = aN
		ch = cj
		goto bN
	}
C:
	dq = *(*int32)(unsafe.Add(b, uint32(j)+88))
	m.StepsLeft = a - 1
	dr = Fn5164(m, dq, d)
	b = m.M
	a = m.StepsLeft
	aO = dr
B:
	ck = aO
bQ:
	if ck != 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn5573(m, l0, 19, 9047438, g+16)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	k = t
	l = d
	p = u
	q = n
	goto d
P:
	N = 1
	goto f
Q:
	N = 0
	goto f
S:
	N = 0
	goto f
T:
	bW = 8
	goto ai
U:
	O = 1
	goto g
V:
	O = 0
	goto g
X:
	O = 0
	goto g
Y:
	P = 1
	goto h
Z:
	P = 0
	goto h
ab:
	P = 0
	goto h
ac:
	aL = 1
	R = 7
	goto y
ad:
	Q = 1
	goto i
ae:
	Q = 0
	goto i
ag:
	Q = 0
	goto i
ak:
	b0 = S + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b0
	S = b0
	goto aj
an:
	if U != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(b, uint32(g)+64)) = 8738994
	m.StepsLeft = a - 1
	Fn5573(m, l0, 8, 9048617, g - -64)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cc = 0
	k = cc
	l = cc
	p = aM
	q = R
	goto d
al:
	c7 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[c7].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(l0)))
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if c9 == 41 {
		b9 = b2
		ca = 0
		cb = b1
		goto ao
	}
	m.StepsLeft = a - 1
	da = Fn5671(m, l0)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dc
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	b4 = b3 - 9
	b5 = 0
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388627 == b5) != b5 {
		b7 = T
		U = da
		b8 = b3
		aM = 2
		goto am
	}
	b6 = T + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b6
	T = b6
	goto bT
bR:
	dd = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dd].(func(*base.Module, int32))(m, U)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bS
bL:
	k = d
	l = 0
	p = 5
	q = n
	goto d
bM:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o + 1
	t = 0
	u = 3
	goto A
bU:
	ds = *(*int32)(unsafe.Add(b, uint32(j)+56))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+W)))
	du = *(*int32)(unsafe.Add(b, uint32(dt)+8))
	ck = du
	goto bQ
bO:
	dn = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	do = Fn5081(m, dn, d)
	b = m.M
	a = m.StepsLeft
	if do != 0 {
		goto bU
	}
	dp = *(*int32)(unsafe.Add(b, uint32(j)+60))
	aN = dp
	goto bP
aq:
	cp = aP + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cp
	aP = cp
	goto ap
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5672(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(b, uint32(l0)))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(dE))))
	if dF == 91 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dH = *(*int32)(unsafe.Add(b, uint32(dG)+12))
	cq = dH
	goto ar
}
func Fn5742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, at, e, au, D, av, E, aw, ax, ay, az, F, aA, aB, r, G int32
	var s, t, H, aC, I, o, aD, u, J, v, w, K, aE, L, p, aF int32
	var N, aG, aH, aI, f, aJ, O, aK, P, aL, aM, aN, aO, i, Q, x int32
	var R, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX, aY, T, U, V, j int32
	var aZ, a0, c, k, y, a1, W, X, a2, Y, Z, a3, z, a4, a5, a6 int32
	var aa, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var ab, bm, bn, bo, ac, bp, ad, bq, ae, br, bs, bt, bu, bv, bw, af int32
	var bx, by, bz, ag, bA, bB, ah, bC, bD, bE, bF, bG, bH, ai, bI, bJ int32
	var bK, bL, bM, bN, bO, aj, bP, bQ, bR, bS, bT, bU, ak, bV, al, bW int32
	var bX, bY, am, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, b8, b9, ca int32
	var ao, cb, A, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, d, l, ap, aq, ar, as, g, h, B int32
	var n, q int64
	_, _, _, _, _, _ = aP, aR, aU, bu, b2, b8
	C = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	e = m.T0[at].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA == F {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 8556414
	if r == G {
		goto m
	}
	if r == 0 {
		goto n
	}
	s = r
	t = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != aC {
		goto p
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto o
	}
	o = 1
f:
	if o == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	J = 8972091
	if u == J {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K != aE {
		goto t
	}
	L = 1
	if K != 0 {
		v = v + L
		w = w + L
		goto s
	}
	p = 1
g:
	if p == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	N = Fn5746(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	if N != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5720(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 0 {
		goto u
	}
	E = C
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5536(m, D, E, ax, 18, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = av
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if S == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aU = Fn5748(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aW&128 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = 0
	m.StepsLeft = b - 1
	Fn5749(m, l0, aY, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V == T {
		goto e
	}
	j = V
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == -1 {
		goto x
	}
y:
	c = j
	k = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 11, 13:
		goto I
	case 15, 16:
		goto J
	case 17:
		goto K
	case 18:
		goto L
	case 19:
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ck = Fn5750(m, l0, cj, 16, y)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ck
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == -1 {
		goto N
	}
	if d == -1 {
		goto O
	}
	if k == 0 {
		goto P
	}
	if d == 0 {
		g = l
		h = k
		goto c
	}
	ap = -1
	aq = 2
	if d == aq {
		goto Q
	}
	ar = ap
R:
	if k != 2 {
		goto S
	}
	as = ar
T:
	g = l
	h = as
c:
	if g != 0 {
		c = g
		k = h
		goto z
	}
e:
	m.StepsLeft = b
	return e
d:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	f = m.T0[aI].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aR = Fn5747(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto h
m:
	o = 1
	goto f
n:
	o = 0
	goto f
p:
	o = 0
	goto f
q:
	p = 1
	goto g
r:
	p = 0
	goto g
t:
	p = 0
	goto g
U:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto W
	}
	P = C
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5536(m, O, P, aM, 18, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn5720(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aK
	goto X
V:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q == 0 {
		goto Y
	}
	x = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if R != 0 {
		x = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aP = Fn5747(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	goto aa
ab:
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
	if B != 0 {
		j = B
		goto w
	}
	goto e
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if a0 != 0 {
		goto ab
	}
	goto y
ac:
	d = base.I32_extend16_s(z + 15)
	goto b
j:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = cp
	h = -1
	goto c
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, cm, 1016, 9048885, cn, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto j
K:
	m.StepsLeft = b - 1
	Fn5753(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ch = Fn5750(m, l0, cf, 16, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = ch
	goto b
A:
	A = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5739(m, l0, cc, 1090, 9037047, A, A)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = A
	goto b
C:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, ca, 1095, 9039149, ao, ao)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = 2
	goto b
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, b4, 1096, 9052224, an, an)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b8 = Fn5750(m, l0, b6, 16, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = 1
	goto b
E:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, bY, 1089, 9058256, am, am)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b2 = Fn5750(m, l0, b0, 16, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 1
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto ae
	}
af:
	al = 16
ag:
	m.StepsLeft = b - 1
	bW = Fn5750(m, l0, bU, al, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bW
	goto b
M:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, bO, 1073, 9051991, aj, aj)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bS = Fn5750(m, l0, bQ, 16, bR)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = bS
	goto b
L:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, bH, 1091, 9049337, ai, ai)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn5750(m, l0, bJ, 16, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = bL
	goto b
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, bB, 1093, 9039441, ah, ah)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bF = Fn5750(m, l0, bD, 20, bE)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = bF
	goto b
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, bw, 1094, 9053427, af, af)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5750(m, l0, by, 18, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	switch ag {
	case 0, 2:
		d = ag
		goto b
	default:
		goto j
	}
H:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, bl, 1088, 9052594, ab, ab)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bo != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp == 0 {
		goto ah
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, ac, 1056, 9048673, ae, ae)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bu = Fn5750(m, l0, bs, 17, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bc = Fn5752(m, l0, ba, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto ai
	}
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bj = Fn5752(m, l0, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == -1 {
		goto ad
	}
	d = 2
	goto b
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 13 {
		goto ak
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto al
	}
	Z = 8620815
am:
	m.StepsLeft = b - 1
	Fn5739(m, l0, W, 1101, 9046192, Z, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= z {
		goto an
	}
	if z != -4 {
		goto ac
	}
	d = 2
	goto b
ak:
	X = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, W, 1101, 9042758, X, X)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
al:
	Z = Y
	goto am
an:
	a4 = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aa = Fn5750(m, l0, a5, 16, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = aa - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a8)
	d = aa
	goto b
ai:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, be, 1015, 9048922, bf, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto aj
ah:
	ad = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, ac, 1000, 9048621, ad, ad)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bV == 5 {
		al = 24
		goto ag
	}
	goto af
N:
	g = l
	h = -1
	goto c
O:
	g = l
	h = -1
	goto c
P:
	g = l
	h = d
	goto c
Q:
	ar = aq
	goto R
S:
	as = ap
	goto T
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, g, al, c, am, F, an, G, ao, ap, aq, h, H, r, I int32
	var ar, as, J, K, at, L, l, au, e, i, s, N, t, O, u, P int32
	var v, w, Q, av, R, n, S, x, T, aw, ax, d, ay, U, y, z int32
	var V, az, W, o, A, aA, aB, X, B, C, Y, aC, Z, p, aD, aa int32
	var aE, aF, aG, j, aH, aI, aJ, ab, aK, k, ac, ad, aL, f, aM, aN int32
	var aO, ae, aP, af, aQ, aR, ag, aS, ah, D, aT, aU, aV, aW, aX, aY int32
	var aZ, ai, a0, aj, a1 int32
	var q int64
	_, _, _ = ar, aO, aT
	E = 0
	ak = m.G0
	g = ak - 48
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	c = m.T0[al].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H == 0 {
		goto l
	}
	r = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I != 0 {
		r = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b - 1
	ar = Fn5781(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto n
	}
	l = J
o:
	au = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if au == 0 {
		goto b
	}
	e = l
	i = -1
	s = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == N {
		x = N
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == 0 {
		x = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = 8433670
	if u == P {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q != av {
		goto t
	}
	R = 1
	if Q != 0 {
		v = v + R
		w = w + R
		goto s
	}
	n = 1
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto u
	}
	x = S
h:
	T = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, x, 1107, 9055244, T, T)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
v:
	if s != 0 {
		goto w
	}
x:
	k = i
	ac = 1
y:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ad != 0 {
		e = ad
		i = k
		s = ac
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	f = Fn5744(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aN
	aO = base.B2i32(k == 1)
	if k == 1 {
		goto z
	}
	ae = 19
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if k == 1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aP != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn5152(m, 10)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = af
	if af != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, aR, 1046, 9054655, ag, ag)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai != 0 {
		goto B
	}
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aj != 0 {
		goto D
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
E:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto F
	}
	G = E
G:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5536(m, F, G, ap, 18, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto E
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = an
	goto G
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto g
n:
	K = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1039, 9060103, K, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto b
	}
	l = L
	goto o
u:
	ax = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	d = Fn5522(m, ax, 8697845)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	U = 8738820
	if d == U {
		goto H
	}
	if d == 0 {
		goto I
	}
	y = d
	z = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != az {
		goto K
	}
	W = 1
	if V != 0 {
		y = y + W
		z = z + W
		goto J
	}
	o = 1
e:
	if o != 0 {
		goto L
	}
	X = 8667587
	if d == X {
		goto M
	}
	if d == 0 {
		goto N
	}
	B = d
	C = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != aC {
		goto P
	}
	Z = 1
	if Y != 0 {
		B = B + Z
		C = C + Z
		goto O
	}
	p = 1
f:
	if p != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5739(m, l0, aF, 1114, 9073767, d, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = i
c:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = j
	ac = s
	goto y
q:
	n = 1
	goto d
r:
	n = 0
	goto d
t:
	n = 0
	goto d
H:
	o = 1
	goto e
I:
	o = 0
	goto e
K:
	o = 0
	goto e
L:
	if i != 0 {
		goto R
	}
	A = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5739(m, l0, aA, 1104, 9073118, A, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = A
	goto c
R:
	j = 1
	goto c
M:
	p = 1
	goto f
N:
	p = 0
	goto f
P:
	p = 0
	goto f
Q:
	if i != 1 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, aD, 1104, 9073118, aa, aa)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 1
	goto c
S:
	j = 0
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, aJ, 1054, 9053107, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto x
z:
	ae = 17
	goto A
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	D = g + 16
	m.StepsLeft = b - 1
	aT = Fn24523(m, D, 32, 8797155, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	aW = Fn5161(m, aV, D, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn5739(m, l0, aY, 1046, 9054696, D, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn5167(m, ai, 2973, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5167(m, aj, 2974, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, j, x, k, l, y, W, z, d, A, n, B, o, p, C int32
	var X, D, e, Y, E, Z, q, F, r, s, G, aa, H, f, ab, t int32
	var I, u, v, J, ac, K, g, h, ad, ae, L, af, i, ag, N, ah int32
	var O, ai, aj, ak, c, P, Q, w, R, S, T, al int32
	U = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if V != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	x = 8391467
	if j == x {
		goto i
	}
	if j == 0 {
		goto j
	}
	k = j
	l = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if y != W {
		goto l
	}
	z = 1
	if y != 0 {
		k = k + z
		l = l + z
		goto k
	}
	d = 1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != 0 {
		goto m
	}
	E = A
n:
	if E == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if Z != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	F = 8757434
	if q == F {
		goto o
	}
	if q == 0 {
		goto p
	}
	r = q
	s = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if G != aa {
		goto r
	}
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		goto q
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	I = 8972091
	if t == I {
		goto s
	}
	if t == 0 {
		goto t
	}
	u = t
	v = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if J != ac {
		goto v
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto u
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5744(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ae == 0 {
		c = h
		goto c
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, l1, 1055, 9037249, L, L)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = h
c:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if Q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = c
x:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if S == 0 {
		goto y
	}
	T = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, S, 1105, 9050548, T, T)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
h:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a - 1
	aj = Fn5784(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = aj
	goto c
i:
	d = 1
	goto d
j:
	d = 0
	goto d
l:
	d = 0
	goto d
z:
	m.StepsLeft = a - 1
	i = Fn5744(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	N = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ah == N {
		c = i
		goto c
	}
	O = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, l1, 1024, 9037129, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	c = i
	goto c
m:
	n = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = 8972091
	if n == B {
		goto A
	}
	if n == 0 {
		goto B
	}
	o = n
	p = B
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if C != X {
		goto D
	}
	D = 1
	if C != 0 {
		o = o + D
		p = p + D
		goto C
	}
	e = 1
g:
	if e != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	E = Y
	goto n
A:
	e = 1
	goto g
B:
	e = 0
	goto g
D:
	e = 0
	goto g
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	g = 1
	goto f
t:
	g = 0
	goto f
v:
	g = 0
	goto f
b:
	m.StepsLeft = a
	return 0
w:
	w = Q
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if R != 0 {
		w = R
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(w)+32)) = c
	goto x
y:
	m.StepsLeft = a
	return 0
}
func Fn5781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, bH, bI, z, ao, A, B, ap, bJ, aq, o, ar, C, as, D int32
	var E, at, bK, au, p, bL, av, bM, F, aw, G, H, ax, bN, ay, q int32
	var az, I, aA, J, K, aB, bO, aC, r, bP, aD, bQ, L, aE, N, O int32
	var aF, bR, aG, s, bS, P, aH, Q, R, aI, bT, aJ, t, bU, bV, aK int32
	var aL, bW, bX, bY, aM, d, bZ, aN, b0, aO, u, aP, b1, aQ, aR, j int32
	var aS, aT, S, aU, b2, l, v, T, U, V, aV, b3, aW, aX, aY, W int32
	var b4, b5, b6, k, b7, b8, b9, aZ, a0, ca, cb, cc, cd, ce, a1, X int32
	var cf, cg, a2, ch, a3, ci, cj, ck, n, h, a4, a5, a6, a7, a8, a9 int32
	var ba, Y, bb, Z, bc, bd, aa, be, bf, bg, bh, ab, ac, ad, ae, bi int32
	var bj, af, bk, bl, bm, g, ag, bn, cl, bo, cm, cn, co, cp, cq, bp int32
	var ah, ai, bq, cr, i, cs, aj, br, bs, bt, ct, bu, bv, w, cu, bw int32
	var x, bx, cv, ak, by, al, am, bz, cw, bA, y, bB, cx, bC, cy, cz int32
	var bD, bE, bF, cA, cB, e, bG, an, cC int32
	if l1 != 0 {
		goto u
	}
	an = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, an, 1037, 9050342, an, an)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
u:
	c = l1
	f = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bH == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = 8433670
	if z == ao {
		goto w
	}
	if z == 0 {
		goto x
	}
	A = z
	B = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ap != bJ {
		goto z
	}
	aq = 1
	if ap != 0 {
		A = A + aq
		B = B + aq
		goto y
	}
	o = 1
e:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if o != 0 {
		goto A
	}
	av = ar
B:
	if av == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bM != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aw = 8697832
	if F == aw {
		goto C
	}
	if F == 0 {
		goto D
	}
	G = F
	H = aw
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ax != bN {
		goto F
	}
	ay = 1
	if ax != 0 {
		G = G + ay
		H = H + ay
		goto E
	}
	q = 1
f:
	az = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q != 0 {
		goto G
	}
	aD = az
H:
	if aD == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bQ != 1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aE = 8719601
	if L == aE {
		goto I
	}
	if L == 0 {
		goto J
	}
	N = L
	O = aE
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aF != bR {
		goto L
	}
	aG = 1
	if aF != 0 {
		N = N + aG
		O = O + aG
		goto K
	}
	s = 1
g:
	if s == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(b, uint32(c)+36))
	P = *(*int32)(unsafe.Add(b, uint32(bS)+8))
	aH = 8972091
	if P == aH {
		goto M
	}
	if P == 0 {
		goto N
	}
	Q = P
	R = aH
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aI != bT {
		goto P
	}
	aJ = 1
	if aI != 0 {
		Q = Q + aJ
		R = R + aJ
		goto O
	}
	t = 1
h:
	if t != 0 {
		goto Q
	}
c:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1036, 9047018, bU, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = -1
b:
	bG = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bG != 0 {
		c = bG
		f = e
		goto v
	}
	m.StepsLeft = a
	return e
Q:
	bs = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if bs == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	if bu == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(b, uint32(bu)+12))
	if bv == 0 {
		goto o
	}
	w = bv
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if cu == 1 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(b, uint32(w)+24))
	if bw != 0 {
		w = bw
		goto S
	}
o:
	x = 0
U:
	if x == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(b, uint32(x)+8))
	by = 8556414
	if ak == by {
		goto W
	}
	if ak == 0 {
		goto X
	}
	al = ak
	am = by
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bz != cw {
		goto Z
	}
	bA = 1
	if bz != 0 {
		al = al + bA
		am = am + bA
		goto Y
	}
	y = 1
i:
	if y == 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if bC != 0 {
		goto ab
	}
	bE = f
ac:
	bF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bF != 0 {
		goto ad
	}
p:
	e = bE
	goto b
ae:
	m.StepsLeft = a - 1
	d = Fn5522(m, c, 8704121)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if d == 0 {
		goto af
	}
	aO = 0
	if d == aO {
		goto j
	}
	u = aO
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = d + u
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	aQ = b1 - 9
	aR = 0
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == aR) == aR {
		goto ah
	}
	if u == 0 {
		goto ai
	}
	l = d
	v = aP
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch T {
	case 0:
		W = l
		goto k
	default:
		aW = T
		aX = v
	case 9, 10, 13, 32:
		goto ak
	}
al:
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(aW)
	aY = 1
	l = l + aY
	v = aX + aY
	goto aj
am:
	aK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aK == 0 {
		goto an
	}
	m.StepsLeft = a - 1
	bX = Fn5747(m, l0, aK)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto ao
	}
	aM = f
ap:
	e = aM
	goto b
w:
	o = 1
	goto e
x:
	o = 0
	goto e
z:
	o = 0
	goto e
A:
	C = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	as = 8972091
	if C == as {
		goto aq
	}
	if C == 0 {
		goto ar
	}
	D = C
	E = as
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if at != bK {
		goto at
	}
	au = 1
	if at != 0 {
		D = D + au
		E = E + au
		goto as
	}
	p = 1
l:
	if p != 0 {
		goto am
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+36))
	av = bL
	goto B
aq:
	p = 1
	goto l
ar:
	p = 0
	goto l
at:
	p = 0
	goto l
C:
	q = 1
	goto f
D:
	q = 0
	goto f
F:
	q = 0
	goto f
G:
	I = *(*int32)(unsafe.Add(b, uint32(az)+8))
	aA = 8972091
	if I == aA {
		goto au
	}
	if I == 0 {
		goto av
	}
	J = I
	K = aA
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aB != bO {
		goto ax
	}
	aC = 1
	if aB != 0 {
		J = J + aC
		K = K + aC
		goto aw
	}
	r = 1
m:
	if r != 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aD = bP
	goto H
au:
	r = 1
	goto m
av:
	r = 0
	goto m
ax:
	r = 0
	goto m
I:
	s = 1
	goto g
J:
	s = 0
	goto g
L:
	s = 0
	goto g
M:
	t = 1
	goto h
N:
	t = 0
	goto h
P:
	t = 0
	goto h
a:
	m.StepsLeft = a
	return 0
an:
	aL = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1106, 9050270, aL, aL)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = f
	goto b
ao:
	aM = -1
	goto ap
af:
	aN = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1014, 9054159, aN, aN)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = f
	goto b
ay:
	m.StepsLeft = a - 1
	b5 = Fn24865(m, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	if b5 != 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	k = Fn5744(m, l0, c)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if k == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = 10
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aZ == 0 {
		goto aC
	}
	cb = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = d
	m.StepsLeft = a - 1
	cc = Fn5784(m, l0, aZ, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = cb
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = cc
aD:
	ce = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(ce)+24))
	if a1 != 0 {
		a3 = a1
		goto q
	}
	m.StepsLeft = a - 1
	X = Fn5152(m, 10)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(cg)+24)) = X
	if X != 0 {
		a3 = X
		goto q
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1011, 9051206, a2, a2)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = -1
	goto b
j:
	goto ay
ah:
	u = u + 1
	goto ag
k:
	b4 = 0
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(b4)
	goto j
ai:
	j = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch aS {
	case 0:
		goto j
	default:
	case 9, 10, 13, 32:
		goto aE
	}
	j = j + 1
	goto r
aE:
	aT = aS
	S = j
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aT & 255 {
	case 0:
		W = j
		goto k
	default:
	case 9, 10, 13, 32:
		goto aG
	}
	j = S
	goto r
aG:
	aU = S + 1
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	aT = b2
	S = aU
	goto aF
ak:
	U = T
	V = v
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch U & 255 {
	case 0:
		W = l
		goto k
	default:
		aW = U
		aX = V
		goto al
	case 9, 10, 13, 32:
	}
	aV = V + 1
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	U = b3
	V = aV
	goto aH
az:
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1049, 9054599, d, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aA
aB:
	b8 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[b8].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = -1
	goto b
aC:
	a0 = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1012, 9050420, a0, a0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aD
q:
	m.StepsLeft = a - 1
	ci = Fn5161(m, a3, d, k)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 <= ci {
		e = f
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(b, uint32(ck)+24))
	h = 0
	if base.B2i32(n == h)|base.B2i32(d == h) != 0 {
		i = h
		goto d
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if a4 == 0 {
		i = h
		goto d
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(n)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a8 != 0 {
		goto aI
	}
	aa = a7
	be = a6
aJ:
	bf = *(*int32)(unsafe.Add(b, uint32(n)))
	bg = aa * 81
	bh = 7
	ab = 5
	ac = base.I32_rotl(bg+base.I32_rotl(be+aa*9, bh)*ab, bh) * ab
	ad = ac ^ bg + base.I32_rotl(ac, int32(14))
	ae = ad ^ ac + base.I32_rotl(ad, int32(26))
	bi = ae ^ ad + base.I32_rotl(ae, ab)
	bj = bi ^ ae + base.I32_rotl(bi, int32(24))
	af = a4 - 1
	bk = bj & af
	bl = bf + bk*20
	bm = *(*int32)(unsafe.Add(b, uint32(bl)))
	if bm == 0 {
		i = h
		goto d
	}
	g = bl
	ag = 0
	bn = bm
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bn != bj|-2147483648 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(b, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if base.B2i32(cl == 0)|base.B2i32(bo != d) != 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cm != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cn == 0 {
		goto t
	}
s:
	m.StepsLeft = a - 1
	co = Fn24549(m, bo, d)
	b = m.M
	a = m.StepsLeft
	if co != 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cp != 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cq == 0 {
		goto t
	}
n:
	bp = ag + (bk + 1)
	if bp&af != 0 {
		goto aL
	}
	ah = bf
aM:
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai == 0 {
		i = h
		goto d
	}
	bq = ag + 1
	if uint32(bq) <= uint32((bp-ai)&af) {
		g = ah
		ag = bq
		bn = ai
		goto aK
	}
	i = h
d:
	if i == 0 {
		goto aN
	}
	aj = i
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = *(*int32)(unsafe.Add(b, uint32(aj)+44))
	if br != 0 {
		aj = br
		goto aO
	}
	*(*int32)(unsafe.Add(b, uint32(aj)+44)) = k
	e = f
	goto b
aI:
	a9 = a8
	ba = a7
	Y = d + 1
	bb = a6
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = (ba + a9&255) * 9
	bc = base.I32_rotl(Z+bb, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bd != 0 {
		a9 = bd
		ba = Z
		Y = Y + 1
		bb = bc
		goto aP
	}
	aa = Z
	be = bc
	goto aJ
aQ:
	cr = *(*int32)(unsafe.Add(b, uint32(g)+16))
	i = cr
	goto d
t:
	goto aQ
aL:
	ah = g + 20
	goto aM
aN:
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1011, 9046045, d, 0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = -1
	goto b
R:
	bt = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1042, 9058412, bt, bt)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e = -1
	goto b
T:
	x = w
	goto U
V:
	bx = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1022, 9037282, bx, bx)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = -1
	goto b
W:
	y = 1
	goto i
X:
	y = 0
	goto i
Z:
	y = 0
	goto i
aa:
	bB = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, c, 1038, 9049215, bB, bB)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = -1
	goto b
ab:
	m.StepsLeft = a - 1
	cy = Fn5781(m, l0, bC)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto aR
	}
	bD = f
aS:
	bE = bD
	goto ac
aR:
	bD = -1
	goto aS
ad:
	m.StepsLeft = a - 1
	cA = Fn5781(m, l0, bF)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		e = -1
		goto b
	}
	goto p
	goto p
}
func Fn5784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, I, d, c, f, J, K, q, x, r, s, y, L, z, h, N int32
	var t, A, u, v, B, O, C, i, D, e, P, Q, j, R, k, S int32
	var l, g, n, o, E, F, G, H, w int32
	p = 0
	if l1 == p {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = l1
	c = p
	f = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if K != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = 8446657
	if q == x {
		goto j
	}
	if q == 0 {
		goto k
	}
	r = q
	s = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if y != L {
		goto m
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto l
	}
	h = 1
b:
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+36))
	t = *(*int32)(unsafe.Add(b, uint32(N)+8))
	A = 8972091
	if t == A {
		goto n
	}
	if t == 0 {
		goto o
	}
	u = t
	v = A
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if B != O {
		goto q
	}
	C = 1
	if B != 0 {
		u = u + C
		v = v + C
		goto p
	}
	i = 1
c:
	if i == 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	e = Fn5785(m, l0, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if e == 0 {
		w = D
		goto f
	}
	if c == 0 {
		n = e
		o = e
		goto g
	}
	if l2 == 0 {
		l = c
		g = e
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(Q != 4)|base.B2i32(c != f) != 0 {
		l = c
		g = e
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn5744(m, l0, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if j == 0 {
		w = D
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(j)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(j))) = 18
	l = j
	g = e
e:
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = g
	n = g
	o = l
g:
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = I
	E = o
	F = o
	G = n
r:
	H = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if H != 0 {
		d = H
		c = E
		f = G
		goto i
	}
	w = F
f:
	m.StepsLeft = a
	return w
h:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	k = Fn5786(m, l0, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	if k == 0 {
		goto s
	}
	if c == 0 {
		n = k
		o = k
		goto g
	}
	l = c
	g = k
	goto e
j:
	h = 1
	goto b
k:
	h = 0
	goto b
m:
	h = 0
	goto b
n:
	i = 1
	goto c
o:
	i = 0
	goto c
q:
	i = 0
	goto c
d:
	m.StepsLeft = a
	return 0
s:
	E = c
	F = c
	G = f
	goto r
}
func Fn5785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, g, j, v, w, x, k, l, y, n, z, d, i, e int32
	var A, B, C, D, h, E, F, o, G, p, H, q, I, r, J, f int32
	var s int32
	m.StepsLeft = b - 1
	c = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5787(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = g
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if k != 0 {
		n = k
		goto d
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1020, 9039769, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
g:
	j = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1017, 9050293, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	d = 0
	i = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e = Fn5786(m, l0, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	switch B + 1 {
	case 0:
		goto i
	case 1, 2, 4, 5, 6, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto j
	case 3:
		goto k
	case 7:
		goto l
	case 10:
		goto m
	case 21:
		goto n
	default:
		f = d
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if s != 0 {
		d = f
		i = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	goto f
i:
	r = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1018, 9040307, r, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = d
	goto b
k:
	q = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1018, 9040262, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = d
	goto b
l:
	p = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1018, 9040350, p, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	goto b
n:
	o = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1018, 9040218, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	f = d
	goto b
j:
	if d == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 4 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != d {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	f = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	f = e
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto c
}
func Fn5786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, kT, N, kU, kV, bm, eR, bn, bo, eS, kW, eT, ag, eU, bp, eV int32
	var bq, br, eW, kX, eX, ah, kY, eY, kZ, bs, eZ, bt, bu, e0, k0, e1 int32
	var ai, e2, bv, e3, bw, bx, e4, k1, e5, aj, k2, e6, k3, by, e7, bz int32
	var bA, e8, k4, e9, ak, fa, bB, fb, bC, bD, fc, k5, fd, al, k6, fe int32
	var k7, bE, ff, bF, bG, fg, k8, fh, am, fi, bH, fj, bI, bJ, fk, k9 int32
	var fl, an, la, fm, lb, bK, fn, bL, bM, fo, lc, fp, ao, fq, bN, fr int32
	var bO, bP, fs, ld, ft, ap, le, fu, lf, bQ, fv, bR, bS, fw, lg, fx int32
	var aq, fy, bT, fz, bU, bV, fA, lh, fB, ar, li, fC, lj, bW, fD, bX int32
	var bY, fE, lk, fF, as, fG, bZ, fH, b0, b1, fI, ll, fJ, at, lm, fK int32
	var ln, b2, fL, b3, b4, fM, lo, fN, au, fO, b5, fP, b6, b7, fQ, lp int32
	var fR, av, lq, fS, lr, b8, fT, b9, ca, fU, ls, fV, aw, fW, cb, fX int32
	var cc, cd, fY, lt, fZ, ax, lu, f0, lv, ce, f1, cf, cg, f2, lw, f3 int32
	var ay, f4, ch, f5, ci, cj, f6, lx, f7, az, ly, f8, lz, ck, f9, cl int32
	var cm, ga, lA, gb, aA, gc, cn, gd, co, cp, ge, lB, gf, aB, lC, gg int32
	var lD, cq, gh, cr, cs, gi, lE, gj, aC, gk, ct, gl, cu, cv, gm, lF int32
	var gn, aD, lG, gp, lH, cw, gq, cx, cy, gr, lI, gs, aE, gt, cz, gu int32
	var cA, cB, gv, lJ, gw, aF, lK, gx, lL, cC, gy, cD, cE, gz, lM, gA int32
	var aG, gB, cF, gC, cG, cH, gD, lN, gE, aH, lO, gF, lP, cI, gG, cJ int32
	var cK, gH, lQ, gI, aI, gJ, cL, gK, cM, cN, gL, lR, gM, aJ, lS, gN int32
	var lT, cO, gO, cP, cQ, gP, lU, gQ, aK, gR, cR, gS, cS, cT, gT, lV int32
	var gU, aL, lW, gV, lX, cU, gW, cV, cW, gX, lY, gY, aM, gZ, cX, g0 int32
	var cY, cZ, g1, lZ, g2, aN, l2, g3, l3, c0, g4, c1, c2, g5, l4, g6 int32
	var aO, g7, c3, g8, c4, c5, g9, l5, ha, aP, l6, hb, l7, c6, hc, c7 int32
	var c8, hd, l8, he, aQ, l9, c9, hf, da, db, hg, ma, hh, aR, mb, mc int32
	var p, md, me, aS, hi, mf, hj, mg, mh, hk, dc, aT, mi, mj, hl, hm int32
	var hn, mk, ho, ml, aU, mm, hp, mn, hq, mo, aV, mp, mq, hr, mr, O int32
	var ms, hs, mt, mu, mv, mw, P, mx, ht, my, mz, mA, mB, Q, mC, hu int32
	var mD, mE, mF, mG, D, mH, hv, mI, mJ, mK, mL, R, mM, hw, mN, mO int32
	var mP, mQ, h, mR, E, mS, hx, mT, hy, aW, hz, mU, hA, hB, F, hC int32
	var hD, dd, hE, mV, S, aX, de, df, dg, hF, mW, hG, hH, hI, dh, mX int32
	var mY, mZ, m0, m1, m2, hJ, m3, m4, hK, di, m5, m6, dj, m7, hL, m8 int32
	var m9, na, nb, T, U, z, hM, hN, hO, hP, hQ, hR, hS, dk, hT, dl int32
	var hU, hV, dm, hW, hX, hY, hZ, dn, do, dp, dq, h0, h1, dr, h2, h3 int32
	var h4, q, ds, h5, nc, h6, nd, ne, nf, ng, nh, h7, dt, du, h8, ni int32
	var r, h9, ia, nj, dv, nk, nl, n, nm, ib, nn, ic, aY, id, no, ie int32
	var ig, G, ih, ii, dw, ij, np, V, aZ, dx, dy, dz, ik, nq, il, im int32
	var in, dA, nr, ns, nt, io, nu, nv, nw, e, f, nx, ny, nz, nA, nB int32
	var W, A, ip, iq, ir, is, it, iu, iv, dB, iw, dC, ix, iy, dD, iz int32
	var iA, iB, iC, dE, dF, dG, dH, iD, iE, dI, iF, iG, iH, s, dJ, iI int32
	var nC, iJ, nD, nE, nF, nG, nH, iK, dK, dL, iL, nI, o, nJ, iM, nK int32
	var nL, nM, nN, nO, nP, nQ, iN, dM, dN, iO, nR, iP, a0, dO, iQ, dP int32
	var dQ, iR, nS, iS, a1, dR, iT, dS, dT, iU, nT, iV, a2, iW, i, X int32
	var dU, iX, dV, dW, iY, nU, iZ, a3, i0, dX, dY, i1, nV, i2, a4, nW int32
	var i3, a5, dZ, i4, d0, d1, i5, nX, i6, a6, B, nY, i7, nZ, i8, n0 int32
	var n1, n2, i9, n3, d2, ja, d3, jb, d4, d5, jc, n4, jd, a7, a8, n5 int32
	var je, jf, n6, d6, a9, ba, n7, jg, jh, ji, d7, n8, n9, d, oa, t int32
	var ob, jj, bb, jk, oc, jl, jm, H, jn, jo, d8, jp, od, Y, bc, d9 int32
	var ea, eb, jq, oe, jr, js, jt, ec, of, og, oh, ju, oi, oj, ok, j int32
	var u, Z, jv, jw, jx, jy, jz, jA, jB, ed, jC, ee, jD, jE, ef, jF int32
	var jG, jH, jI, eg, eh, ei, ej, jJ, jK, ek, jL, jM, jN, v, el, jO int32
	var ol, jP, om, on, oo, op, oq, jQ, em, en, jR, or, k, os, jS, ot int32
	var ou, ov, ow, ox, oy, oz, eo, aa, ep, eq, oA, oB, oC, oD, jT, oE int32
	var er, oF, jU, oG, jV, oH, oI, oJ, oK, oL, oM, oN, jW, ab, oO, jX int32
	var oP, oQ, oR, oS, bd, oT, oU, jY, oV, oW, es, oX, jZ, oY, oZ, o0 int32
	var j0, o1, g, o2, I, o3, j1, o4, j2, be, j3, o5, j4, j5, J, j6 int32
	var j7, et, j8, o6, ac, bf, eu, ev, ew, j9, o7, ka, kb, kc, ex, o8 int32
	var o9, pa, pb, pc, pd, kd, pe, pf, ke, ey, pg, ph, ez, pi, kf, kg int32
	var pj, pk, pl, ad, ae, C, kh, ki, kj, kk, kl, km, kn, eA, ko, eB int32
	var kp, kq, eC, kr, ks, kt, ku, eD, eE, eF, eG, kv, kw, eH, kx, ky int32
	var kz, w, eI, kA, pm, kB, pn, po, pp, pq, pr, kC, eJ, eK, kD, ps int32
	var x, pt, kE, pu, pv, pw, kF, px, y, py, kG, pz, bg, pA, pB, bh int32
	var pC, pD, pE, pF, pG, pH, af, K, bi, pI, pJ, kH, kI, bj, pK, kJ int32
	var L, pL, pM, eL, pN, bk, pO, eM, pP, kK, pQ, pR, kL, pS, pT, eN int32
	var kM, eO, pU, bl, pV, kN, kO, pW, kP, pX, pY, pZ, kQ, p0, eP, p1 int32
	var p2, p3, eQ, kR, p4, kS, p5, c int32
	_ = pQ
	l = 0
	kT = m.G0
	N = kT - 16
	m.G0 = N
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if kU == l {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kV != 1 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = 8446657
	if bm == eR {
		goto aN
	}
	if bm == 0 {
		goto aO
	}
	bn = bm
	bo = eR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eS != kW {
		goto aQ
	}
	eT = 1
	if eS != 0 {
		bn = bn + eT
		bo = bo + eT
		goto aP
	}
	ag = 1
k:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag != 0 {
		goto aR
	}
	eY = eU
aS:
	if eY == 0 {
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kZ != 1 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eZ = 8672804
	if bs == eZ {
		goto aT
	}
	if bs == 0 {
		goto aU
	}
	bt = bs
	bu = eZ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e0 != k0 {
		goto aW
	}
	e1 = 1
	if e0 != 0 {
		bt = bt + e1
		bu = bu + e1
		goto aV
	}
	ai = 1
l:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ai != 0 {
		goto aX
	}
	e6 = e2
aY:
	if e6 == 0 {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k3 != 1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e7 = 8391467
	if by == e7 {
		goto aZ
	}
	if by == 0 {
		goto a0
	}
	bz = by
	bA = e7
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if e8 != k4 {
		goto a2
	}
	e9 = 1
	if e8 != 0 {
		bz = bz + e9
		bA = bA + e9
		goto a1
	}
	ak = 1
m:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak != 0 {
		goto a3
	}
	fe = fa
a4:
	if fe == 0 {
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k7 != 1 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ff = 8422936
	if bE == ff {
		goto a5
	}
	if bE == 0 {
		goto a6
	}
	bF = bE
	bG = ff
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fg != k8 {
		goto a8
	}
	fh = 1
	if fg != 0 {
		bF = bF + fh
		bG = bG + fh
		goto a7
	}
	am = 1
n:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if am != 0 {
		goto a9
	}
	fm = fi
ba:
	if fm == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lb != 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = 8687057
	if bK == fn {
		goto bb
	}
	if bK == 0 {
		goto bc
	}
	bL = bK
	bM = fn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fo != lc {
		goto be
	}
	fp = 1
	if fo != 0 {
		bL = bL + fp
		bM = bM + fp
		goto bd
	}
	ao = 1
o:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ao != 0 {
		goto bf
	}
	fu = fq
bg:
	if fu == 0 {
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lf != 1 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = 8687068
	if bQ == fv {
		goto bh
	}
	if bQ == 0 {
		goto bi
	}
	bR = bQ
	bS = fv
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw != lg {
		goto bk
	}
	fx = 1
	if fw != 0 {
		bR = bR + fx
		bS = bS + fx
		goto bj
	}
	aq = 1
p:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aq != 0 {
		goto bl
	}
	fC = fy
bm:
	if fC == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lj != 1 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = 8625960
	if bW == fD {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	bX = bW
	bY = fD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fE != lk {
		goto bq
	}
	fF = 1
	if fE != 0 {
		bX = bX + fF
		bY = bY + fF
		goto bp
	}
	as = 1
q:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if as != 0 {
		goto br
	}
	fK = fG
bs:
	if fK == 0 {
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ln != 1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fL = 8738820
	if b2 == fL {
		goto bt
	}
	if b2 == 0 {
		goto bu
	}
	b3 = b2
	b4 = fL
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fM != lo {
		goto bw
	}
	fN = 1
	if fM != 0 {
		b3 = b3 + fN
		b4 = b4 + fN
		goto bv
	}
	au = 1
r:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if au != 0 {
		goto bx
	}
	fS = fO
by:
	if fS == 0 {
		goto c
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lr != 1 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fT = 8559888
	if b8 == fT {
		goto bz
	}
	if b8 == 0 {
		goto bA
	}
	b9 = b8
	ca = fT
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fU != ls {
		goto bC
	}
	fV = 1
	if fU != 0 {
		b9 = b9 + fV
		ca = ca + fV
		goto bB
	}
	aw = 1
s:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aw != 0 {
		goto bD
	}
	f0 = fW
bE:
	if f0 == 0 {
		goto c
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lv != 1 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f1 = 8661302
	if ce == f1 {
		goto bF
	}
	if ce == 0 {
		goto bG
	}
	cf = ce
	cg = f1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if f2 != lw {
		goto bI
	}
	f3 = 1
	if f2 != 0 {
		cf = cf + f3
		cg = cg + f3
		goto bH
	}
	ay = 1
t:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ay != 0 {
		goto bJ
	}
	f8 = f4
bK:
	if f8 == 0 {
		goto c
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lz != 1 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f9 = 8814324
	if ck == f9 {
		goto bL
	}
	if ck == 0 {
		goto bM
	}
	cl = ck
	cm = f9
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ga != lA {
		goto bO
	}
	gb = 1
	if ga != 0 {
		cl = cl + gb
		cm = cm + gb
		goto bN
	}
	aA = 1
u:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA != 0 {
		goto bP
	}
	gg = gc
bQ:
	if gg == 0 {
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lD != 1 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = 8670913
	if cq == gh {
		goto bR
	}
	if cq == 0 {
		goto bS
	}
	cr = cq
	cs = gh
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if gi != lE {
		goto bU
	}
	gj = 1
	if gi != 0 {
		cr = cr + gj
		cs = cs + gj
		goto bT
	}
	aC = 1
v:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aC != 0 {
		goto bV
	}
	gp = gk
bW:
	if gp == 0 {
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lH != 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gq = 8428341
	if cw == gq {
		goto bX
	}
	if cw == 0 {
		goto bY
	}
	cx = cw
	cy = gq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gr != lI {
		goto b0
	}
	gs = 1
	if gr != 0 {
		cx = cx + gs
		cy = cy + gs
		goto bZ
	}
	aE = 1
w:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto b1
	}
	gx = gt
b2:
	if gx == 0 {
		goto c
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lL != 1 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gy = 8667587
	if cC == gy {
		goto b3
	}
	if cC == 0 {
		goto b4
	}
	cD = cC
	cE = gy
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gz != lM {
		goto b6
	}
	gA = 1
	if gz != 0 {
		cD = cD + gA
		cE = cE + gA
		goto b5
	}
	aG = 1
x:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG != 0 {
		goto b7
	}
	gF = gB
b8:
	if gF == 0 {
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lP != 1 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gG = 8661364
	if cI == gG {
		goto b9
	}
	if cI == 0 {
		goto ca
	}
	cJ = cI
	cK = gG
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gH != lQ {
		goto cc
	}
	gI = 1
	if gH != 0 {
		cJ = cJ + gI
		cK = cK + gI
		goto cb
	}
	aI = 1
y:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aI != 0 {
		goto cd
	}
	gN = gJ
ce:
	if gN == 0 {
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lT != 1 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gO = 8757434
	if cO == gO {
		goto cf
	}
	if cO == 0 {
		goto cg
	}
	cP = cO
	cQ = gO
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if gP != lU {
		goto ci
	}
	gQ = 1
	if gP != 0 {
		cP = cP + gQ
		cQ = cQ + gQ
		goto ch
	}
	aK = 1
z:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aK != 0 {
		goto cj
	}
	gV = gR
ck:
	if gV == 0 {
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lX != 1 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gW = 8556414
	if cU == gW {
		goto cl
	}
	if cU == 0 {
		goto cm
	}
	cV = cU
	cW = gW
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if gX != lY {
		goto co
	}
	gY = 1
	if gX != 0 {
		cV = cV + gY
		cW = cW + gY
		goto cn
	}
	aM = 1
A:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aM != 0 {
		goto cp
	}
	g3 = gZ
cq:
	if g3 == 0 {
		goto c
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != 1 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g4 = 8661354
	if c0 == g4 {
		goto cr
	}
	if c0 == 0 {
		goto cs
	}
	c1 = c0
	c2 = g4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if g5 != l4 {
		goto cu
	}
	g6 = 1
	if g5 != 0 {
		c1 = c1 + g6
		c2 = c2 + g6
		goto ct
	}
	aO = 1
B:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aO != 0 {
		goto cv
	}
	hb = g7
cw:
	if hb == 0 {
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l7 != 1 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hc = 8755615
	if c6 == hc {
		goto cx
	}
	if c6 == 0 {
		goto cy
	}
	c7 = c6
	c8 = hc
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if hd != l8 {
		goto cA
	}
	he = 1
	if hd != 0 {
		c7 = c7 + he
		c8 = c8 + he
		goto cz
	}
	aQ = 1
C:
	if aQ == 0 {
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	hf = 8972091
	if c9 == hf {
		goto cB
	}
	if c9 == 0 {
		goto cC
	}
	da = c9
	db = hf
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if hg != ma {
		goto cE
	}
	hh = 1
	if hg != 0 {
		da = da + hh
		db = db + hh
		goto cD
	}
	aR = 1
D:
	if aR != 0 {
		goto cF
	}
c:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1115, 9049491, mb, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	c = l
b:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj
	c = p
	goto b
d:
	p4 = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if p4 == 0 {
		goto E
	}
	kS = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1002, 9050578, kS, kS)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto E
cG:
	af = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K == af {
		eQ = af
		goto au
	}
	m.StepsLeft = b - 1
	bi = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if bi == 0 {
		eQ = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = 12
	pJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if pJ != 0 {
		goto av
	}
	kH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if kH == 0 {
		goto aw
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	if kI == 0 {
		goto aw
	}
	bj = kI
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if pK == 1 {
		goto cI
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if kJ != 0 {
		bj = kJ
		goto cH
	}
aw:
	L = 0
cJ:
	if L == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	eL = Fn5522(m, L, 8491895)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if eL == 0 {
		goto cL
	}
	kL = eL
cM:
	pS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pS].(func(*base.Module, int32))(m, kL)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	eN = base.B2i32(eL == 0)
ax:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM | 128
	m.StepsLeft = b - 1
	eO = Fn5742(m, l0, L)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = eO
	if eO == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if bl == 0 {
		goto e
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pV
	kN = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if kN == 0 {
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kO == 0 {
		goto e
	}
	pW = *(*int32)(unsafe.Add(a, uint32(kO)+28))
	if pW != 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	kP = Fn5152(m, 10)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(pY)+28)) = kP
	if kP == 0 {
		goto cO
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	kQ = pZ
cP:
	m.StepsLeft = b - 1
	Fn5167(m, kQ, 2976, l0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
e:
	if eN == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5525(m, L, 8491895)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
av:
	p3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = p3
	eQ = bi
au:
	kR = eQ
cQ:
	c = kR
	goto b
cR:
	m.StepsLeft = b - 1
	pG = Fn5789(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	c = pG
	goto b
cS:
	*(*int32)(unsafe.Add(a, uint32(aT)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aT
	goto d
cT:
	m.StepsLeft = b - 1
	pE = Fn5785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	c = pE
	goto b
cF:
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pw == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	y = Fn5789(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if y == 0 {
		goto cV
	}
	kG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if kG == 0 {
		goto F
	}
	pz = *(*int32)(unsafe.Add(a, uint32(kG)+32))
	if pz == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bg = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if bg == 0 {
		goto F
	}
	pB = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = pB
	*(*int32)(unsafe.Add(a, uint32(bg))) = 18
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bg
F:
	m.StepsLeft = b - 1
	bh = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if bh == 0 {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 3
	pD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = pD
	c = y
	goto b
cW:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o0 == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	g = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if g == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
	m.StepsLeft = b - 1
	I = Fn5522(m, l1, 8704121)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	if I == 0 {
		goto cZ
	}
	j2 = 0
	if I == j2 {
		goto G
	}
	be = j2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = I + be
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	j4 = o5 - 9
	j5 = 0
	if base.B2i32(23 < uint32(j4))|base.B2i32(int32(1)<<(uint(j4)%32)&8388627 == j5) == j5 {
		goto c1
	}
	if be == 0 {
		goto c2
	}
	ac = I
	bf = j3
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	switch eu {
	case 0:
		ex = ac
		goto H
	default:
		ka = eu
		kb = bf
	case 9, 10, 13, 32:
		goto c4
	}
c5:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ka)
	kc = 1
	ac = ac + kc
	bf = kb + kc
	goto c3
c6:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = es
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	jZ = Fn5746(m, l0, oX)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if es != 0 {
		goto c7
	}
c8:
	if jZ == 0 {
		c = l
		goto b
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(jZ)+12))
	c = oZ
	goto b
c9:
	m.StepsLeft = b - 1
	bd = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if bd == 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	oU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if oU == 0 {
		c = bd
		goto b
	}
	jY = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1055, 9037157, jY, jY)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	c = bd
	goto b
db:
	m.StepsLeft = b - 1
	ab = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if ab == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 8
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if jX == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	oR = Fn5784(m, l0, jX, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = oR
	c = ab
	goto b
de:
	m.StepsLeft = b - 1
	d = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if d == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	m.StepsLeft = b - 1
	t = Fn5522(m, l1, 8694032)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if t == 0 {
		goto dg
	}
	jj = 0
	if t == jj {
		goto I
	}
	bb = jj
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = t + bb
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	jl = oc - 9
	jm = 0
	if base.B2i32(23 < uint32(jl))|base.B2i32(int32(1)<<(uint(jl)%32)&8388627 == jm) == jm {
		goto di
	}
	if bb == 0 {
		goto dj
	}
	Y = t
	bc = jk
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch d9 {
	case 0:
		ec = Y
		goto J
	default:
		jr = d9
		js = bc
	case 9, 10, 13, 32:
		goto dl
	}
dm:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(jr)
	jt = 1
	Y = Y + jt
	bc = js + jt
	goto dk
dn:
	m.StepsLeft = b - 1
	n = Fn5522(m, l1, 8694032)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if n == 0 {
		goto do
	}
	ic = 0
	if n == ic {
		goto K
	}
	aY = ic
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = n + aY
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	ie = no - 9
	ig = 0
	if base.B2i32(23 < uint32(ie))|base.B2i32(int32(1)<<(uint(ie)%32)&8388627 == ig) == ig {
		goto dq
	}
	if aY == 0 {
		goto dr
	}
	V = n
	aZ = id
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	switch dx {
	case 0:
		dA = V
		goto L
	default:
		il = dx
		im = aZ
	case 9, 10, 13, 32:
		goto dt
	}
du:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(il)
	in = 1
	V = V + in
	aZ = im + in
	goto ds
dv:
	m.StepsLeft = b - 1
	h = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if h == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 11
	m.StepsLeft = b - 1
	E = Fn5522(m, l1, 8704121)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	if E == 0 {
		goto dx
	}
	hy = 0
	if E == hy {
		goto M
	}
	aW = hy
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = E + aW
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = mU - 9
	hB = 0
	if base.B2i32(23 < uint32(hA))|base.B2i32(int32(1)<<(uint(hA)%32)&8388627 == hB) == hB {
		goto dz
	}
	if aW == 0 {
		goto dA
	}
	S = E
	aX = hz
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch de {
	case 0:
		dh = S
		goto N
	default:
		hG = de
		hH = aX
	case 9, 10, 13, 32:
		goto dC
	}
dD:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(hG)
	hI = 1
	S = S + hI
	aX = hH + hI
	goto dB
dE:
	m.StepsLeft = b - 1
	R = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if R == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 18
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hw == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	mP = Fn5784(m, l0, hw, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = mP
	c = R
	goto b
dH:
	m.StepsLeft = b - 1
	D = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if D == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 17
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hv == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	m.StepsLeft = b - 1
	mK = Fn5784(m, l0, hv, 0)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = mK
	c = D
	goto b
dK:
	m.StepsLeft = b - 1
	Q = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if Q == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 14
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hu == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	mF = Fn5784(m, l0, hu, 1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = mF
	c = Q
	goto b
dN:
	m.StepsLeft = b - 1
	P = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if P == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 16
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ht == 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	mA = Fn5784(m, l0, ht, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = mA
	c = P
	goto b
dQ:
	m.StepsLeft = b - 1
	O = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if O == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 15
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hs == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	mv = Fn5784(m, l0, hs, 1)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = mv
	c = O
	goto b
dT:
	m.StepsLeft = b - 1
	aV = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if aV == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 3
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mq == 0 {
		c = aV
		goto b
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1109, 9055066, hr, hr)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	c = aV
	goto b
dV:
	m.StepsLeft = b - 1
	aU = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if aU == 0 {
		goto dW
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mn == hp {
		c = aU
		goto b
	}
	hq = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1025, 9055041, hq, hq)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	c = aU
	goto b
dX:
	m.StepsLeft = b - 1
	p = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if p == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 9
	me = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = me
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS == 0 {
		goto dZ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj | 1
	m.StepsLeft = b - 1
	mg = Fn5787(m, l0, aS, p)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if mg != 0 {
		goto d0
	}
	dc = aS
d1:
	m.StepsLeft = b - 1
	aT = Fn5786(m, l0, dc)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	hl = mj + 1
	if 21 < uint32(hl) {
		goto d
	}
	hm = int32(1) << (uint(hl) % 32)
	if hm&2097014 != 0 {
		goto cS
	}
	if hm&2097288 != 0 {
		goto d2
	}
	ho = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1005, 9052962, ho, ho)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto d
aN:
	ag = 1
	goto k
aO:
	ag = 0
	goto k
aQ:
	ag = 0
	goto k
aR:
	bp = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	eV = 8972091
	if bp == eV {
		goto d3
	}
	if bp == 0 {
		goto d4
	}
	bq = bp
	br = eV
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eW != kX {
		goto d6
	}
	eX = 1
	if eW != 0 {
		bq = bq + eX
		br = br + eX
		goto d5
	}
	ah = 1
O:
	if ah != 0 {
		goto cT
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eY = kY
	goto aS
d3:
	ah = 1
	goto O
d4:
	ah = 0
	goto O
d6:
	ah = 0
	goto O
aT:
	ai = 1
	goto l
aU:
	ai = 0
	goto l
aW:
	ai = 0
	goto l
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = 8972091
	if bv == e3 {
		goto d7
	}
	if bv == 0 {
		goto d8
	}
	bw = bv
	bx = e3
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if e4 != k1 {
		goto ea
	}
	e5 = 1
	if e4 != 0 {
		bw = bw + e5
		bx = bx + e5
		goto d9
	}
	aj = 1
P:
	if aj != 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e6 = k2
	goto aY
d7:
	aj = 1
	goto P
d8:
	aj = 0
	goto P
ea:
	aj = 0
	goto P
aZ:
	ak = 1
	goto m
a0:
	ak = 0
	goto m
a2:
	ak = 0
	goto m
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	fb = 8972091
	if bB == fb {
		goto eb
	}
	if bB == 0 {
		goto ec
	}
	bC = bB
	bD = fb
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if fc != k5 {
		goto ee
	}
	fd = 1
	if fc != 0 {
		bC = bC + fd
		bD = bD + fd
		goto ed
	}
	al = 1
Q:
	if al != 0 {
		goto dV
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fe = k6
	goto a4
eb:
	al = 1
	goto Q
ec:
	al = 0
	goto Q
ee:
	al = 0
	goto Q
a5:
	am = 1
	goto n
a6:
	am = 0
	goto n
a8:
	am = 0
	goto n
a9:
	bH = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = 8972091
	if bH == fj {
		goto ef
	}
	if bH == 0 {
		goto eg
	}
	bI = bH
	bJ = fj
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fk != k9 {
		goto ei
	}
	fl = 1
	if fk != 0 {
		bI = bI + fl
		bJ = bJ + fl
		goto eh
	}
	an = 1
R:
	if an != 0 {
		goto dT
	}
	la = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fm = la
	goto ba
ef:
	an = 1
	goto R
eg:
	an = 0
	goto R
ei:
	an = 0
	goto R
bb:
	ao = 1
	goto o
bc:
	ao = 0
	goto o
be:
	ao = 0
	goto o
bf:
	bN = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	fr = 8972091
	if bN == fr {
		goto ej
	}
	if bN == 0 {
		goto ek
	}
	bO = bN
	bP = fr
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if fs != ld {
		goto em
	}
	ft = 1
	if fs != 0 {
		bO = bO + ft
		bP = bP + ft
		goto el
	}
	ap = 1
S:
	if ap != 0 {
		goto dQ
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fu = le
	goto bg
ej:
	ap = 1
	goto S
ek:
	ap = 0
	goto S
em:
	ap = 0
	goto S
bh:
	aq = 1
	goto p
bi:
	aq = 0
	goto p
bk:
	aq = 0
	goto p
bl:
	bT = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fz = 8972091
	if bT == fz {
		goto en
	}
	if bT == 0 {
		goto eo
	}
	bU = bT
	bV = fz
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if fA != lh {
		goto eq
	}
	fB = 1
	if fA != 0 {
		bU = bU + fB
		bV = bV + fB
		goto ep
	}
	ar = 1
T:
	if ar != 0 {
		goto dN
	}
	li = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fC = li
	goto bm
en:
	ar = 1
	goto T
eo:
	ar = 0
	goto T
eq:
	ar = 0
	goto T
bn:
	as = 1
	goto q
bo:
	as = 0
	goto q
bq:
	as = 0
	goto q
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	fH = 8972091
	if bZ == fH {
		goto er
	}
	if bZ == 0 {
		goto es
	}
	b0 = bZ
	b1 = fH
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fI != ll {
		goto eu
	}
	fJ = 1
	if fI != 0 {
		b0 = b0 + fJ
		b1 = b1 + fJ
		goto et
	}
	at = 1
U:
	if at != 0 {
		goto dK
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fK = lm
	goto bs
er:
	at = 1
	goto U
es:
	at = 0
	goto U
eu:
	at = 0
	goto U
bt:
	au = 1
	goto r
bu:
	au = 0
	goto r
bw:
	au = 0
	goto r
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fP = 8972091
	if b5 == fP {
		goto ev
	}
	if b5 == 0 {
		goto ew
	}
	b6 = b5
	b7 = fP
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fQ != lp {
		goto ey
	}
	fR = 1
	if fQ != 0 {
		b6 = b6 + fR
		b7 = b7 + fR
		goto ex
	}
	av = 1
V:
	if av != 0 {
		goto dH
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fS = lq
	goto by
ev:
	av = 1
	goto V
ew:
	av = 0
	goto V
ey:
	av = 0
	goto V
bz:
	aw = 1
	goto s
bA:
	aw = 0
	goto s
bC:
	aw = 0
	goto s
bD:
	cb = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = 8972091
	if cb == fX {
		goto ez
	}
	if cb == 0 {
		goto eA
	}
	cc = cb
	cd = fX
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fY != lt {
		goto eC
	}
	fZ = 1
	if fY != 0 {
		cc = cc + fZ
		cd = cd + fZ
		goto eB
	}
	ax = 1
W:
	if ax != 0 {
		goto dE
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f0 = lu
	goto bE
ez:
	ax = 1
	goto W
eA:
	ax = 0
	goto W
eC:
	ax = 0
	goto W
bF:
	ay = 1
	goto t
bG:
	ay = 0
	goto t
bI:
	ay = 0
	goto t
bJ:
	ch = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = 8972091
	if ch == f5 {
		goto eD
	}
	if ch == 0 {
		goto eE
	}
	ci = ch
	cj = f5
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if f6 != lx {
		goto eG
	}
	f7 = 1
	if f6 != 0 {
		ci = ci + f7
		cj = cj + f7
		goto eF
	}
	az = 1
X:
	if az != 0 {
		goto dv
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f8 = ly
	goto bK
eD:
	az = 1
	goto X
eE:
	az = 0
	goto X
eG:
	az = 0
	goto X
bL:
	aA = 1
	goto u
bM:
	aA = 0
	goto u
bO:
	aA = 0
	goto u
bP:
	cn = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	gd = 8972091
	if cn == gd {
		goto eH
	}
	if cn == 0 {
		goto eI
	}
	co = cn
	cp = gd
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if ge != lB {
		goto eK
	}
	gf = 1
	if ge != 0 {
		co = co + gf
		cp = cp + gf
		goto eJ
	}
	aB = 1
Y:
	if aB != 0 {
		goto dn
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gg = lC
	goto bQ
eH:
	aB = 1
	goto Y
eI:
	aB = 0
	goto Y
eK:
	aB = 0
	goto Y
bR:
	aC = 1
	goto v
bS:
	aC = 0
	goto v
bU:
	aC = 0
	goto v
bV:
	ct = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	gl = 8972091
	if ct == gl {
		goto eL
	}
	if ct == 0 {
		goto eM
	}
	cu = ct
	cv = gl
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gm != lF {
		goto eO
	}
	gn = 1
	if gm != 0 {
		cu = cu + gn
		cv = cv + gn
		goto eN
	}
	aD = 1
Z:
	if aD != 0 {
		goto de
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gp = lG
	goto bW
eL:
	aD = 1
	goto Z
eM:
	aD = 0
	goto Z
eO:
	aD = 0
	goto Z
bX:
	aE = 1
	goto w
bY:
	aE = 0
	goto w
b0:
	aE = 0
	goto w
b1:
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gu = 8972091
	if cz == gu {
		goto eP
	}
	if cz == 0 {
		goto eQ
	}
	cA = cz
	cB = gu
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gv != lJ {
		goto eS
	}
	gw = 1
	if gv != 0 {
		cA = cA + gw
		cB = cB + gw
		goto eR
	}
	aF = 1
aa:
	if aF != 0 {
		goto db
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gx = lK
	goto b2
eP:
	aF = 1
	goto aa
eQ:
	aF = 0
	goto aa
eS:
	aF = 0
	goto aa
b3:
	aG = 1
	goto x
b4:
	aG = 0
	goto x
b6:
	aG = 0
	goto x
b7:
	cF = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	gC = 8972091
	if cF == gC {
		goto eT
	}
	if cF == 0 {
		goto eU
	}
	cG = cF
	cH = gC
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gD != lN {
		goto eW
	}
	gE = 1
	if gD != 0 {
		cG = cG + gE
		cH = cH + gE
		goto eV
	}
	aH = 1
ab:
	if aH != 0 {
		goto cR
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gF = lO
	goto b8
eT:
	aH = 1
	goto ab
eU:
	aH = 0
	goto ab
eW:
	aH = 0
	goto ab
b9:
	aI = 1
	goto y
ca:
	aI = 0
	goto y
cc:
	aI = 0
	goto y
cd:
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gK = 8972091
	if cL == gK {
		goto eX
	}
	if cL == 0 {
		goto eY
	}
	cM = cL
	cN = gK
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gL != lR {
		goto e0
	}
	gM = 1
	if gL != 0 {
		cM = cM + gM
		cN = cN + gM
		goto eZ
	}
	aJ = 1
ac:
	if aJ != 0 {
		goto cG
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gN = lS
	goto ce
eX:
	aJ = 1
	goto ac
eY:
	aJ = 0
	goto ac
e0:
	aJ = 0
	goto ac
cf:
	aK = 1
	goto z
cg:
	aK = 0
	goto z
ci:
	aK = 0
	goto z
cj:
	cR = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	gS = 8972091
	if cR == gS {
		goto e1
	}
	if cR == 0 {
		goto e2
	}
	cS = cR
	cT = gS
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gT != lV {
		goto e4
	}
	gU = 1
	if gT != 0 {
		cS = cS + gU
		cT = cT + gU
		goto e3
	}
	aL = 1
ad:
	if aL != 0 {
		goto c9
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gV = lW
	goto ck
e1:
	aL = 1
	goto ad
e2:
	aL = 0
	goto ad
e4:
	aL = 0
	goto ad
cl:
	aM = 1
	goto A
cm:
	aM = 0
	goto A
co:
	aM = 0
	goto A
cp:
	cX = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	g0 = 8972091
	if cX == g0 {
		goto e5
	}
	if cX == 0 {
		goto e6
	}
	cY = cX
	cZ = g0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if g1 != lZ {
		goto e8
	}
	g2 = 1
	if g1 != 0 {
		cY = cY + g2
		cZ = cZ + g2
		goto e7
	}
	aN = 1
ae:
	if aN != 0 {
		goto c6
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g3 = l2
	goto cq
e5:
	aN = 1
	goto ae
e6:
	aN = 0
	goto ae
e8:
	aN = 0
	goto ae
cr:
	aO = 1
	goto B
cs:
	aO = 0
	goto B
cu:
	aO = 0
	goto B
cv:
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g8 = 8972091
	if c3 == g8 {
		goto e9
	}
	if c3 == 0 {
		goto fa
	}
	c4 = c3
	c5 = g8
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if g9 != l5 {
		goto fc
	}
	ha = 1
	if g9 != 0 {
		c4 = c4 + ha
		c5 = c5 + ha
		goto fb
	}
	aP = 1
af:
	if aP != 0 {
		goto cW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hb = l6
	goto cw
e9:
	aP = 1
	goto af
fa:
	aP = 0
	goto af
fc:
	aP = 0
	goto af
cx:
	aQ = 1
	goto C
cy:
	aQ = 0
	goto C
cA:
	aQ = 0
	goto C
cB:
	aR = 1
	goto D
cC:
	aR = 0
	goto D
cE:
	aR = 0
	goto D
a:
	m.StepsLeft = b
	return 0
dY:
	c = 0
	goto b
dZ:
	hi = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1004, 9050367, hi, hi)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	c = p
	goto b
d0:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if hk == 0 {
		goto E
	}
	dc = hk
	goto d1
d2:
	hn = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1003, 9039927, hn, hn)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto d
dW:
	c = 0
	goto b
dU:
	c = 0
	goto b
dR:
	c = 0
	goto b
dS:
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037309, mt, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	c = O
	goto b
dO:
	c = 0
	goto b
dP:
	my = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037309, my, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	c = P
	goto b
dL:
	c = 0
	goto b
dM:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037309, mD, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	c = Q
	goto b
dI:
	c = 0
	goto b
dJ:
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037309, mI, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c = D
	goto b
dF:
	c = 0
	goto b
dG:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037309, mN, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	c = R
	goto b
dw:
	c = 0
	goto b
ag:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if m2 != 0 {
		goto fd
	}
fe:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hK = *(*int32)(unsafe.Add(a, uint32(m4)+28))
	if hK != 0 {
		hL = hK
		goto ay
	}
	m.StepsLeft = b - 1
	di = Fn5152(m, 10)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(m6)+28)) = di
	if di != 0 {
		hL = di
		goto ay
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1098, 9051172, dj, dj)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	c = dj
	goto b
dx:
	hx = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1102, 9054119, hx, hx)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ag
ff:
	mY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	mZ = Fn24865(m, mY, 0, 1)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		goto ag
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1100, 9054529, m0, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto ag
M:
	goto ff
dz:
	aW = aW + 1
	goto dy
N:
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(mX)
	goto M
dA:
	F = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch hC {
	case 0:
		goto M
	default:
	case 9, 10, 13, 32:
		goto fg
	}
	F = F + 1
	goto az
fg:
	hD = hC
	dd = F
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hD & 255 {
	case 0:
		dh = F
		goto N
	default:
	case 9, 10, 13, 32:
		goto fi
	}
	F = dd
	goto az
fi:
	hE = dd + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hD = mV
	dd = hE
	goto fh
dC:
	df = de
	dg = aX
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch df & 255 {
	case 0:
		dh = S
		goto N
	default:
		hG = df
		hH = dg
		goto dD
	case 9, 10, 13, 32:
	}
	hF = dg + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	df = mW
	dg = hF
	goto fj
fd:
	hJ = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1103, 9037207, hJ, hJ)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto fe
ay:
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m9 = Fn5161(m, hL, m8, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if 0 <= m9 {
		c = h
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(nb)+28))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = 0
	if base.B2i32(T == z)|base.B2i32(U == z) != 0 {
		r = z
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hM == 0 {
		r = z
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hO = base.I32_rotl(hN, int32(15))
	hP = hN ^ 15104
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if hQ != 0 {
		goto fk
	}
	dm = hP
	hW = hO
fl:
	hX = *(*int32)(unsafe.Add(a, uint32(T)))
	hY = dm * 81
	hZ = 7
	dn = 5
	do = base.I32_rotl(hY+base.I32_rotl(hW+dm*9, hZ)*dn, hZ) * dn
	dp = do ^ hY + base.I32_rotl(do, int32(14))
	dq = dp ^ do + base.I32_rotl(dp, int32(26))
	h0 = dq ^ dp + base.I32_rotl(dq, dn)
	h1 = h0 ^ dq + base.I32_rotl(h0, int32(24))
	dr = hM - 1
	h2 = h1 & dr
	h3 = hX + h2*20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if h4 == 0 {
		r = z
		goto f
	}
	q = h3
	ds = 0
	h5 = h4
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h5 != h1|-2147483648 {
		goto ah
	}
	nc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(nc == 0)|base.B2i32(h6 != U) != 0 {
		goto aA
	}
	nd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nd != 0 {
		goto aA
	}
	ne = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ne == 0 {
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	nf = Fn24549(m, h6, U)
	a = m.M
	b = m.StepsLeft
	if nf != 0 {
		goto ah
	}
	ng = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ng != 0 {
		goto ah
	}
	nh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nh == 0 {
		goto aB
	}
ah:
	h7 = ds + (h2 + 1)
	if h7&dr != 0 {
		goto fn
	}
	dt = hX
fo:
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == 0 {
		r = z
		goto f
	}
	h8 = ds + 1
	if uint32(h8) <= uint32((h7-du)&dr) {
		q = dt
		ds = h8
		h5 = du
		goto fm
	}
	r = z
f:
	if r == 0 {
		goto fp
	}
	nl = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = nl
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = h
	c = h
	goto b
fk:
	hR = hQ
	hS = hP
	dk = U + 1
	hT = hO
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = (hS + hR&255) * 9
	hU = base.I32_rotl(dl+hT, int32(7)) * 5
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hV != 0 {
		hR = hV
		hS = dl
		dk = dk + 1
		hT = hU
		goto fq
	}
	dm = dl
	hW = hU
	goto fl
fr:
	ni = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = ni
	goto f
aB:
	goto fr
fn:
	dt = q + 20
	goto fo
fp:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h9 != 0 {
		goto fs
	}
	dv = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1098, 9042180, dv, dv)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	c = dv
	goto b
fs:
	ia = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1098, 9072324, h9, ia)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	c = ia
	goto b
do:
	ib = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1110, 9053653, ib, ib)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	c = l
	goto b
ft:
	m.StepsLeft = b - 1
	ns = Fn24865(m, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	if ns != 0 {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	io = Fn5788(m, l1)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if io == 0 {
		goto fw
	}
	e = io
fx:
	m.StepsLeft = b - 1
	f = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if f == 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	A = 0
	if base.B2i32(W == A)|base.B2i32(e == A) != 0 {
		o = A
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ip == 0 {
		o = A
		goto g
	}
	iq = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ir = base.I32_rotl(iq, int32(15))
	is = iq ^ 15104
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if it != 0 {
		goto fz
	}
	dD = is
	iz = ir
fA:
	iA = *(*int32)(unsafe.Add(a, uint32(W)))
	iB = dD * 81
	iC = 7
	dE = 5
	dF = base.I32_rotl(iB+base.I32_rotl(iz+dD*9, iC)*dE, iC) * dE
	dG = dF ^ iB + base.I32_rotl(dF, int32(14))
	dH = dG ^ dF + base.I32_rotl(dG, int32(26))
	iD = dH ^ dG + base.I32_rotl(dH, dE)
	iE = iD ^ dH + base.I32_rotl(iD, int32(24))
	dI = ip - 1
	iF = iE & dI
	iG = iA + iF*20
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if iH == 0 {
		o = A
		goto g
	}
	s = iG
	dJ = 0
	iI = iH
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iI != iE|-2147483648 {
		goto ai
	}
	nC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.B2i32(nC == 0)|base.B2i32(iJ != e) != 0 {
		goto aC
	}
	nD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nD != 0 {
		goto aC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nE == 0 {
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	nF = Fn24549(m, iJ, e)
	a = m.M
	b = m.StepsLeft
	if nF != 0 {
		goto ai
	}
	nG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nG != 0 {
		goto ai
	}
	nH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nH == 0 {
		goto aD
	}
ai:
	iK = dJ + (iF + 1)
	if iK&dI != 0 {
		goto fC
	}
	dK = iA
fD:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL == 0 {
		o = A
		goto g
	}
	iL = dJ + 1
	if uint32(iL) <= uint32((iK-dL)&dI) {
		s = dK
		dJ = iL
		iI = dL
		goto fB
	}
	o = A
g:
	if o == 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	iM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iM == 0 {
		goto fF
	}
	nL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nN = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, nL, nM)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if nN != 1 {
		goto fG
	}
	iN = 8504221
	if e == iN {
		goto fH
	}
	if e == 0 {
		goto fI
	}
	dM = e
	dN = iN
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if iO != nR {
		goto fK
	}
	iP = 1
	if iO != 0 {
		dM = dM + iP
		dN = dN + iP
		goto fJ
	}
	a0 = 1
aj:
	if a0 == 0 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iQ = 8883803
	if dO == iQ {
		goto fL
	}
	if dO == 0 {
		goto fM
	}
	dP = dO
	dQ = iQ
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if iR != nS {
		goto fO
	}
	iS = 1
	if iR != 0 {
		dP = dP + iS
		dQ = dQ + iS
		goto fN
	}
	a1 = 1
ak:
	if a1 == 0 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 1
h:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if iW == 0 {
		c = f
		goto b
	}
	i = iW
	X = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iX = 8616076
	if dU == iX {
		goto fS
	}
	if dU == 0 {
		goto fT
	}
	dV = dU
	dW = iX
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iY != nU {
		goto fV
	}
	iZ = 1
	if iY != 0 {
		dV = dV + iZ
		dW = dW + iZ
		goto fU
	}
	a3 = 1
al:
	if a3 != 0 {
		goto fW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jb = 8435714
	if d3 == jb {
		goto fX
	}
	if d3 == 0 {
		goto fY
	}
	d4 = d3
	d5 = jb
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if jc != n4 {
		goto f0
	}
	jd = 1
	if jc != 0 {
		d4 = d4 + jd
		d5 = d5 + jd
		goto fZ
	}
	a7 = 1
am:
	if a7 != 0 {
		goto f1
	}
	d7 = i
f2:
	n8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, d7, 1009, 9044792, n8, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	c = f
	goto b
K:
	goto ft
dq:
	aY = aY + 1
	goto dp
L:
	nr = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(nr)
	goto K
dr:
	G = n
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch ih {
	case 0:
		goto K
	default:
	case 9, 10, 13, 32:
		goto f3
	}
	G = G + 1
	goto aE
f3:
	ii = ih
	dw = G
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ii & 255 {
	case 0:
		dA = G
		goto L
	default:
	case 9, 10, 13, 32:
		goto f5
	}
	G = dw
	goto aE
f5:
	ij = dw + 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	ii = np
	dw = ij
	goto f4
dt:
	dy = dx
	dz = aZ
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch dy & 255 {
	case 0:
		dA = V
		goto L
	default:
		il = dy
		im = dz
		goto du
	case 9, 10, 13, 32:
	}
	ik = dz + 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	dy = nq
	dz = ik
	goto f6
fu:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1112, 9054457, n, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto fv
fw:
	m.StepsLeft = b - 1
	nv = Fn5078(m, 8972091)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	e = nv
	goto fx
fy:
	ny = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ny].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nA].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	c = 0
	goto b
fz:
	iu = it
	iv = is
	dB = e + 1
	iw = ir
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = (iv + iu&255) * 9
	ix = base.I32_rotl(dC+iw, int32(7)) * 5
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if iy != 0 {
		iu = iy
		iv = dC
		dB = dB + 1
		iw = ix
		goto f7
	}
	dD = dC
	iz = ix
	goto fA
f8:
	nI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	o = nI
	goto g
aD:
	goto f8
fC:
	dK = s + 20
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1116, 9072285, e, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto h
fF:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1026, 9073017, e, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto h
fG:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1111, 9072231, nP, e)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto h
fH:
	a0 = 1
	goto aj
fI:
	a0 = 0
	goto aj
fK:
	a0 = 0
	goto aj
fL:
	a1 = 1
	goto ak
fM:
	a1 = 0
	goto ak
fO:
	a1 = 0
	goto ak
fP:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iT = 8848875
	if dR == iT {
		goto f9
	}
	if dR == 0 {
		goto ga
	}
	dS = dR
	dT = iT
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if iU != nT {
		goto gc
	}
	iV = 1
	if iU != 0 {
		dS = dS + iV
		dT = dT + iV
		goto gb
	}
	a2 = 1
an:
	if a2 == 0 {
		goto h
	}
	goto fQ
f9:
	a2 = 1
	goto an
ga:
	a2 = 0
	goto an
gc:
	a2 = 0
	goto an
fS:
	a3 = 1
	goto al
fT:
	a3 = 0
	goto al
fV:
	a3 = 0
	goto al
fW:
	i0 = 8972091
	if e == i0 {
		goto gd
	}
	if e == 0 {
		goto ge
	}
	dX = e
	dY = i0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if i1 != nV {
		goto gg
	}
	i2 = 1
	if i1 != 0 {
		dX = dX + i2
		dY = dY + i2
		goto gf
	}
	a4 = 1
ao:
	if a4 != 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	B = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if B != 0 {
		goto gi
	}
	i9 = X
gj:
	n3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d2 = n3
	ja = i9
gk:
	if d2 != 0 {
		i = d2
		X = ja
		goto fR
	}
	c = f
	goto b
gd:
	a4 = 1
	goto ao
ge:
	a4 = 0
	goto ao
gg:
	a4 = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1058, 9042130, e, 0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	i3 = i
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i3)+24))
	if a5 == 0 {
		c = f
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	i4 = 8616076
	if dZ == i4 {
		goto gm
	}
	if dZ == 0 {
		goto gn
	}
	d0 = dZ
	d1 = i4
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if i5 != nX {
		goto gq
	}
	i6 = 1
	if i5 != 0 {
		d0 = d0 + i6
		d1 = d1 + i6
		goto gp
	}
	a6 = 1
ap:
	if a6 != 0 {
		i3 = a5
		goto gl
	}
	d2 = a5
	ja = X
	goto gk
gm:
	a6 = 1
	goto ap
gn:
	a6 = 0
	goto ap
gq:
	a6 = 0
	goto ap
gi:
	*(*int32)(unsafe.Add(a, uint32(B))) = 6
	m.StepsLeft = b - 1
	i7 = Fn5522(m, i, 8704121)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i7
	if i7 == 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	n1 = Fn5493(m, i)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n1
	if X == 0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = B
gu:
	i9 = B
	goto gj
gr:
	i8 = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1059, 9054100, i8, i8)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto gs
gt:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	goto gu
fX:
	a7 = 1
	goto am
fY:
	a7 = 0
	goto am
f0:
	a7 = 0
	goto am
f1:
	m.StepsLeft = b - 1
	a8 = Fn5744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if a8 == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	je = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if je == 0 {
		goto gv
	}
	d6 = je
	a9 = 0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ba = Fn5786(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if ba != 0 {
		goto gx
	}
	jg = a9
gy:
	jh = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	if jh != 0 {
		d6 = jh
		a9 = jg
		goto gw
	}
gz:
	ji = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ji == 0 {
		c = f
		goto b
	}
	d7 = ji
	goto f2
gv:
	jf = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, i, 1030, 9039746, jf, jf)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto gz
gx:
	if a9 == 0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = ba
gB:
	jg = ba
	goto gy
gA:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = ba
	goto gB
df:
	c = 0
	goto b
aq:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eq == 0 {
		goto gC
	}
	oC = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if uint32(oC-3) <= 1 {
		goto gD
	}
gE:
	jT = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1108, 9039567, jT, jT)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	c = d
	goto b
dg:
	aa = 0
	ep = l
	goto aq
gF:
	m.StepsLeft = b - 1
	og = Fn24865(m, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	if og != 0 {
		goto gG
	}
gH:
	m.StepsLeft = b - 1
	ju = Fn5788(m, l1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if ju == 0 {
		goto gI
	}
	j = ju
gJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		k = u
		goto i
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if jv == 0 {
		k = u
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jx = base.I32_rotl(jw, int32(15))
	jy = jw ^ 15104
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jz != 0 {
		goto gK
	}
	ef = jy
	jF = jx
gL:
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	jH = ef * 81
	jI = 7
	eg = 5
	eh = base.I32_rotl(jH+base.I32_rotl(jF+ef*9, jI)*eg, jI) * eg
	ei = eh ^ jH + base.I32_rotl(eh, int32(14))
	ej = ei ^ eh + base.I32_rotl(ei, int32(26))
	jJ = ej ^ ei + base.I32_rotl(ej, eg)
	jK = jJ ^ ej + base.I32_rotl(jJ, int32(24))
	ek = jv - 1
	jL = jK & ek
	jM = jG + jL*20
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if jN == 0 {
		k = u
		goto i
	}
	v = jM
	el = 0
	jO = jN
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jO != jK|-2147483648 {
		goto ar
	}
	ol = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if base.B2i32(ol == 0)|base.B2i32(jP != j) != 0 {
		goto aF
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if om != 0 {
		goto aF
	}
	on = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if on == 0 {
		goto aG
	}
aF:
	m.StepsLeft = b - 1
	oo = Fn24549(m, jP, j)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		goto ar
	}
	op = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if op != 0 {
		goto ar
	}
	oq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if oq == 0 {
		goto aG
	}
ar:
	jQ = el + (jL + 1)
	if jQ&ek != 0 {
		goto gN
	}
	em = jG
gO:
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		k = u
		goto i
	}
	jR = el + 1
	if uint32(jR) <= uint32((jQ-en)&ek) {
		v = em
		el = jR
		jO = en
		goto gM
	}
	k = u
i:
	if k == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	jS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jS == 0 {
		goto gQ
	}
	ou = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ow = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, ou, ov)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow == 1 {
		eo = 1
		goto aH
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1111, 9072231, oy, j)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	eo = 0
aH:
	aa = k
	ep = eo
	goto aq
I:
	goto gF
di:
	bb = bb + 1
	goto dh
J:
	of = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(of)
	goto I
dj:
	H = t
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch jn {
	case 0:
		goto I
	default:
	case 9, 10, 13, 32:
		goto gR
	}
	H = H + 1
	goto aI
gR:
	jo = jn
	d8 = H
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch jo & 255 {
	case 0:
		ec = H
		goto J
	default:
	case 9, 10, 13, 32:
		goto gT
	}
	H = d8
	goto aI
gT:
	jp = d8 + 1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	jo = od
	d8 = jp
	goto gS
dl:
	ea = d9
	eb = bc
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ea & 255 {
	case 0:
		ec = Y
		goto J
	default:
		jr = ea
		js = eb
		goto dm
	case 9, 10, 13, 32:
	}
	jq = eb + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	ea = oe
	eb = jq
	goto gU
gG:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1112, 9054423, t, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	oj = Fn5078(m, 8972091)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	j = oj
	goto gJ
gK:
	jA = jz
	jB = jy
	ed = j + 1
	jC = jx
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = (jB + jA&255) * 9
	jD = base.I32_rotl(ee+jC, int32(7)) * 5
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if jE != 0 {
		jA = jE
		jB = ee
		ed = ed + 1
		jC = jD
		goto gV
	}
	ef = ee
	jF = jD
	goto gL
gW:
	or = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = or
	goto i
aG:
	goto gW
gN:
	em = v + 20
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1116, 9072285, j, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aa = u
	ep = l
	goto aq
gQ:
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1026, 9073017, j, 0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	eo = l
	goto aH
gC:
	m.StepsLeft = b - 1
	oA = Fn5078(m, 9076941)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oA
	c = d
	goto b
gX:
	m.StepsLeft = b - 1
	er = Fn5493(m, l1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = er
	if er == 0 {
		goto gY
	}
	if aa == 0 {
		c = d
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if base.B2i32(jV == 0)|(ep^1) != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	oJ = m.T0[jV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, oH, oI, er, N+12, l1)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ != 1 {
		goto gZ
	}
	jW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jW == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = jW
	c = d
	goto b
gD:
	oD = *(*int32)(unsafe.Add(a, uint32(eq)+24))
	if oD == 0 {
		goto gX
	}
	goto gE
gY:
	jU = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1120, 9039817, jU, jU)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	c = d
	goto b
gZ:
	oL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1051, 9072612, oL, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	c = d
	goto b
dc:
	c = 0
	goto b
dd:
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037309, oP, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	c = ab
	goto b
da:
	c = 0
	goto b
c7:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = oW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = es
	goto c8
cX:
	j0 = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1063, 9049038, j0, j0)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	c = l
	goto b
cY:
	c = 0
	goto b
as:
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pd != 0 {
		goto g0
	}
g1:
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ke = *(*int32)(unsafe.Add(a, uint32(pf)+28))
	if ke != 0 {
		kf = ke
		goto aJ
	}
	m.StepsLeft = b - 1
	ey = Fn5152(m, 10)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ph)+28)) = ey
	if ey != 0 {
		kf = ey
		goto aJ
	}
	ez = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1060, 9051172, ez, ez)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	c = ez
	goto b
cZ:
	j1 = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1062, 9054136, j1, j1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto as
g2:
	o9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	pa = Fn24865(m, o9, 0, 1)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto as
	}
	pb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1061, 9054561, pb, 0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto as
G:
	goto g2
c1:
	be = be + 1
	goto c0
H:
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(o8)
	goto G
c2:
	J = I
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch j6 {
	case 0:
		goto G
	default:
	case 9, 10, 13, 32:
		goto g3
	}
	J = J + 1
	goto aK
g3:
	j7 = j6
	et = J
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch j7 & 255 {
	case 0:
		ex = J
		goto H
	default:
	case 9, 10, 13, 32:
		goto g5
	}
	J = et
	goto aK
g5:
	j8 = et + 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	j7 = o6
	et = j8
	goto g4
c4:
	ev = eu
	ew = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ev & 255 {
	case 0:
		ex = ac
		goto H
	default:
		ka = ev
		kb = ew
		goto c5
	case 9, 10, 13, 32:
	}
	j9 = ew + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	ev = o7
	ew = j9
	goto g6
g0:
	kd = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1064, 9037225, kd, kd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto g1
aJ:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kg == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	pj = Fn5161(m, kf, kg, g)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if 0 <= pj {
		c = g
		goto b
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(pl)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = 0
	if base.B2i32(ad == C)|base.B2i32(ae == C) != 0 {
		x = C
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if kh == 0 {
		x = C
		goto j
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kj = base.I32_rotl(ki, int32(15))
	kk = ki ^ 15104
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if kl != 0 {
		goto g7
	}
	eC = kk
	kr = kj
g8:
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	kt = eC * 81
	ku = 7
	eD = 5
	eE = base.I32_rotl(kt+base.I32_rotl(kr+eC*9, ku)*eD, ku) * eD
	eF = eE ^ kt + base.I32_rotl(eE, int32(14))
	eG = eF ^ eE + base.I32_rotl(eF, int32(26))
	kv = eG ^ eF + base.I32_rotl(eG, eD)
	kw = kv ^ eG + base.I32_rotl(kv, int32(24))
	eH = kh - 1
	kx = kw & eH
	ky = ks + kx*20
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if kz == 0 {
		x = C
		goto j
	}
	w = ky
	eI = 0
	kA = kz
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kA != kw|-2147483648 {
		goto at
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(pm == 0)|base.B2i32(kB != ae) != 0 {
		goto aL
	}
	pn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pn != 0 {
		goto aL
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if po == 0 {
		goto aM
	}
aL:
	m.StepsLeft = b - 1
	pp = Fn24549(m, kB, ae)
	a = m.M
	b = m.StepsLeft
	if pp != 0 {
		goto at
	}
	pq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pq != 0 {
		goto at
	}
	pr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if pr == 0 {
		goto aM
	}
at:
	kC = eI + (kx + 1)
	if kC&eH != 0 {
		goto ha
	}
	eJ = ks
hb:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK == 0 {
		x = C
		goto j
	}
	kD = eI + 1
	if uint32(kD) <= uint32((kC-eK)&eH) {
		w = eJ
		eI = kD
		kA = eK
		goto g9
	}
	x = C
j:
	if x == 0 {
		goto hc
	}
	pv = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = pv
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = g
	c = g
	goto b
g7:
	km = kl
	kn = kk
	eA = ae + 1
	ko = kj
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = (kn + km&255) * 9
	kp = base.I32_rotl(eB+ko, int32(7)) * 5
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if kq != 0 {
		km = kq
		kn = eB
		eA = eA + 1
		ko = kp
		goto hd
	}
	eC = eB
	kr = kp
	goto g8
he:
	ps = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = ps
	goto j
aM:
	goto he
ha:
	eJ = w + 20
	goto hb
hc:
	pt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kE = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1060, 9072353, pt, kE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	c = kE
	goto b
cU:
	kF = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1023, 9037414, kF, kF)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	c = l
	goto b
cV:
	c = 0
	goto b
cI:
	L = bj
	goto cJ
cK:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5739(m, l0, l1, 1031, 9037330, pL, 0)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	kR = 0
	goto cQ
cL:
	bk = l1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if pO != 1 {
		eN = af
		goto ax
	}
	m.StepsLeft = b - 1
	eM = Fn5522(m, bk, 8491895)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if eM == 0 {
		goto hg
	}
	m.StepsLeft = b - 1
	pQ = Fn5526(m, L, 8491895, eM)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	kL = eM
	goto cM
hg:
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kK != 0 {
		bk = kK
		goto hf
	}
	eN = af
	goto ax
cO:
	eP = 0
	m.StepsLeft = b - 1
	Fn5739(m, l0, eP, 1098, 9051172, eP, eP)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto e
cN:
	kQ = kN
	goto cP
}
func Fn5789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, G, H, r, I, s, J, t, K, L, N, u, j, O int32
	var P, Q, R, S, T, v, w, U, g, c, V, W, k, x, l, n int32
	var y, X, z, h, Y, o, A, p, q, B, Z, C, i, aa, ab, ac int32
	var ad, e, D, E int32
	_ = O
	F = m.G0
	f = F - 48
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn5744(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 19
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn5152(m, 10)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = r
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if s == 0 {
		goto h
	}
	t = 0
i:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = K + 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5536(m, s, t, L, 18, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if v == 0 {
		goto j
	}
	g = 0
	c = v
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if W != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = 8446657
	if k == x {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y != X {
		goto o
	}
	z = 1
	if y != 0 {
		l = l + z
		n = n + z
		goto n
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	o = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	A = 8972091
	if o == A {
		goto p
	}
	if o == 0 {
		goto q
	}
	p = o
	q = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != Z {
		goto s
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto r
	}
	i = 1
d:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn5785(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
t:
	if e != 0 {
		goto u
	}
	D = g
v:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if E != 0 {
		g = D
		c = E
		goto k
	}
e:
	m.G0 = f + 48
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = u + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = u
	j = f + 16
	m.StepsLeft = a - 1
	O = Fn24523(m, j, 32, 8797155, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	R = Fn5161(m, Q, j, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5739(m, l0, l1, 1045, 9054696, j, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = J
	goto i
j:
	w = 0
	m.StepsLeft = a - 1
	Fn5739(m, l0, l1, 1048, 9037360, w, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a - 1
	ac = Fn5786(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto t
l:
	h = 1
	goto c
m:
	h = 0
	goto c
o:
	h = 0
	goto c
p:
	i = 1
	goto d
q:
	i = 0
	goto d
s:
	i = 0
	goto d
u:
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = d
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = e
x:
	D = e
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = e
	goto x
}
func Fn7671(m *base.Module, l0 int32) int32 {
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
	nX = Fn8481(m, a4, gO, 1)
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
	gR = Fn8486(m, nZ)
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
	Fn7823(m, oc)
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
	dO = Fn7672(m, l0, oe, 0)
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
	oj = Fn7673(m, oi)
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
	g6 = Fn8489(m, g5, W, g5, oB)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8927849)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	gP = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 105, gP, gP)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8927849)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	gQ = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786689, gQ, gQ)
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
	n2 = *(*int32)(unsafe.Add(a, uint32(gT<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	n3 = Fn8236(m, gR)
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
	d0 = Fn6269(m, 0)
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
	o0 = Fn8483(m, a6, hq)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8597868)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524299, hr, hr)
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
	Fn6265(m, it)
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
	up = Fn7674(m, c)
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
	us = Fn7673(m, ur)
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
	j0 = Fn8489(m, an, jZ, uw, uy)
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
	uI = Fn7693(m, c)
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
	g1 = Fn8489(m, g0, W, g0, om)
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
	ov = Fn7674(m, l0)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8597868)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	iq = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 786691, iq, iq)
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
	o6 = Fn8483(m, p, o5)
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
	pj = Fn8486(m, at)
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
	po = Fn7938(m, at)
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
	pG = Fn6277(m, pE, pF)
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
	pM = Fn8486(m, cr)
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
	pR = Fn7938(m, cr)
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
	hQ = Fn7698(m, l0, d6)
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
	qb = Fn8486(m, a7)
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
	qg = Fn7938(m, a7)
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
	ea = Fn7678(m, l0, 1, p, a7)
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
	Fn6265(m, p)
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
	qT = Fn7698(m, l0, R)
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
	qV = Fn7680(m, l0, R-1, cF)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	hm = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, hm, 8597868)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	hn = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524303, hn, hn)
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
	hl = Fn6269(m, 0)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8597868)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	hs = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524299, hs, hs)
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
	Fn7823(m, re)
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
	Fn6265(m, p)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8776580)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	hC = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 108, hC, hC)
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
	pV = Fn8480(m, at, pU)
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
	Fn7823(m, at)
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
	p2 = Fn6283(m, p0, co, p1)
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
	Fn7823(m, d5)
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
	Fn7823(m, pz)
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
	Fn7823(m, pr)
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
	Fn7823(m, cr)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8597868)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	hM = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524303, hM, hM)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8776580)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	hN = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 108, hN, hN)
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
	Fn7823(m, pX)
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
	qp = Fn8482(m, qn, qo, 1)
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
	h4 = Fn7672(m, l0, cx, aD)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8776580)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	hV = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 108, hV, hV)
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
	qK = Fn7934(m, cB, qJ)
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
	Fn7823(m, qM)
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
	Fn7823(m, el)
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
	q2 = Fn7680(m, l0, R-1, 65)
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
	q7 = Fn7669(m, eq)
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
	rc = Fn7680(m, l0, bF, ip)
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
	qX = Fn7680(m, l0, R-1, 22)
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
	q9 = Fn7680(m, l0, bF, io)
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
	rB = Fn7938(m, e)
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
	eD = Fn8486(m, e)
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
	tB = Fn7589(m, e, tA, 4)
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
	tD = Fn7937(m, e, cH, base.B2i32(0 < er))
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
	i1 = Fn6281(m, sI)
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
	i7 = Fn6281(m, sP)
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
	jd = Fn6281(m, sT)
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
	jm = Fn6559(m, s3, s4)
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
	s5 = Fn6671(m, jo, jp)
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
	tj = Fn7956(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(aG))) = 8452106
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
	r6 = Fn8265(m, eD, aG)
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
	jM = Fn8486(m, ae)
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
	ud = Fn7937(m, ae, jS, jS)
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
	t3 = *(*int32)(unsafe.Add(a, uint32(jO<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	t4 = Fn8236(m, jM)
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
	ui = *(*int32)(unsafe.Add(a, uint32(jU<<2)+uint32(_consts[9])))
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
	j5 = Fn6281(m, uO)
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
	j8 = Fn6281(m, uP)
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
	kc = Fn6281(m, uQ)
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
	uS = Fn6281(m, uR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D < 0)|base.B2i32(uS <= D) != 0 {
		goto fy
	}
	uT = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uU = Fn6282(m, uT, D)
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
	uX = Fn6281(m, uW)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(fd < 0)|base.B2i32(uX <= fd) != 0 {
		goto fC
	}
	uY = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	uZ = Fn6282(m, uY, fd)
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
	aI = Fn6876(m, T)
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
	u6 = Fn6281(m, u5)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D < 0)|base.B2i32(u6 <= D) != 0 {
		cO = kl
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	cN = Fn6273(m, bI, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fe = Fn6281(m, bI)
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
	va = Fn6282(m, bI, D)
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
	ko = Fn6282(m, bI, ff)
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
	ve = Fn6585(m, kr)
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
	vg = Fn8475(m, aI, fc)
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
	Fn6871(m, cP)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6875(m, aI)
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
	ky = Fn6281(m, vs)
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
	kH = Fn6281(m, vx)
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
	kL = Fn7666(m, ay+8, aJ)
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
	bK = Fn6848(m, ao, 48, kM)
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
	vB = Fn6281(m, vA)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bK < 0)|base.B2i32(vB <= bK) != 0 {
		goto gh
	}
	vC = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	vD = Fn6282(m, vC, bK)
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
	kO = Fn7666(m, ay+8, aJ)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8471226)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	kk = 0
	m.StepsLeft = b - 1
	Fn11757(m, 11, 524301, kk, kk)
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
	u7 = Fn6282(m, bI, D-km)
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
	kR = Fn7666(m, fC, aJ)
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
	ah = Fn7475(m, ax, 85, 0)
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
	Fn8496(m, ah)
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
	k1 = Fn6848(m, bN, 13, -1)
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
	v0 = Fn6281(m, vZ)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bO < 0)|base.B2i32(v0 <= bO) != 0 {
		goto gC
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = b - 1
	v2 = Fn6282(m, v1, bO)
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
	fG = Fn6868(m, E+28, k3)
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
	Fn11763(m, v, 9076941, 0)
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
	Fn8496(m, ah)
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
	ls = Fn6848(m, bN, 13, bO)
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
	lr = Fn7666(m, E+4, aJ)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, v, 9076941, 0)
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
	Fn11763(m, v, 9076941, 0)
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
	wu = Fn7560(m, wt)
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
	wx = Fn7560(m, ww)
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
	wM = Fn7560(m, wL)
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
	wX = Fn6281(m, V)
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
	c8 = Fn6282(m, V, f5)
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
	wP = Fn7560(m, wO)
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
	xj = Fn6281(m, aj)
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
	dd = Fn6282(m, aj, ga)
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
	w1 = Fn6281(m, bX)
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
	da = Fn6282(m, bX, c9)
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
	w5 = Fn6636(m, lW, lS)
	a = m.M
	b = m.StepsLeft
	if 0 <= w5 {
		goto hF
	}
	l1 = c9 + 1
	m.StepsLeft = b - 1
	w8 = Fn6281(m, bX)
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
	w6 = Fn6636(m, lV, lR)
	a = m.M
	b = m.StepsLeft
	if lX < w6 {
		aO = lX
		goto o
	}
	lY = 1
	lZ = f5 + lY
	m.StepsLeft = b - 1
	w7 = Fn6281(m, V)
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
	xn = Fn6281(m, b0)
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
	df = Fn6282(m, b0, de)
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
	xr = Fn6636(m, mm, mi)
	a = m.M
	b = m.StepsLeft
	if 0 <= xr {
		goto hJ
	}
	mq = de + 1
	m.StepsLeft = b - 1
	xu = Fn6281(m, b0)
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
	xs = Fn6636(m, ml, mh)
	a = m.M
	b = m.StepsLeft
	if mn < xs {
		aP = mn
		goto p
	}
	mo = 1
	mp = ga + mo
	m.StepsLeft = b - 1
	xt = Fn6281(m, aj)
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
	Fn6265(m, dF)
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
	Fn6265(m, 0)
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
	xP = Fn7547(m, br)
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
	mF = 3498
	xT = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if mF != xT {
		goto hN
	}
hO:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = mF
	m.StepsLeft = b - 1
	dj = Fn6264(m, br)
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
	Fn6284(m, dj)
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
	Fn6265(m, L)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8625689)
	a = m.M
	b = m.StepsLeft
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	mG = 0
	m.StepsLeft = b - 1
	Fn11757(m, 34, 524303, mG, mG)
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
	x4 = Fn7547(m, x3)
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
	mM = 3498
	yk = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if mM != yk {
		goto h0
	}
h1:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = mM
	yl = *(*int32)(unsafe.Add(a, uint32(H)+172))
	m.StepsLeft = b - 1
	Fn6284(m, yl)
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
	gm = Fn6274(m, yr, bt)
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
	zw = Fn6283(m, n, bs, bu)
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
	zL = Fn6274(m, aX, ch)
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
func Fn10400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, B, C, D, i, l, n, E, o, p, j, F, G, H int32
	var I, J, q, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var r, Y, Z, aa, s, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, t, aq, ar, u, v, h, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, w, aF, x, y, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, z, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, g, bn, bo, A, bp, d int32
	var bq int64
	c = 0
	f = m.G0
	e = f + -64
	m.G0 = e
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(b, uint32(B)+20))
	m.StepsLeft = a - 1
	D = Fn6512(m, C)
	b = m.M
	a = m.StepsLeft
	i = base.I32_div_s(D+7, int32(8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto f
	}
	j = c
g:
	if l1 == 0 {
		goto h
	}
	if uint32(l3) < uint32(i) {
		goto i
	}
	if j != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	bl = Fn7872(m, l5, l4, l1, bj, bk)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = bl
c:
	if g <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
l:
	d = 1
b:
	m.G0 = e - -64
	m.StepsLeft = a
	return d
f:
	m.StepsLeft = a - 1
	n = Fn8598(m, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	if o < n {
		goto m
	}
	p = o
n:
	j = p
	goto g
a:
	m.StepsLeft = a
	return 0
m:
	p = n
	goto n
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	goto l
i:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(e))) = l3
	m.StepsLeft = a - 1
	Fn11757(m, 57, 179, 8418280, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = c
	goto b
j:
	if l5 != j {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	N = Fn8595(m, L, 8955471)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch aa - 1 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	case 5:
		goto s
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11757(m, 57, 168, 8756894, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = c
	goto b
o:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 166, q, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = c
	goto b
p:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if P != 1 {
		goto t
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	U = Fn8297(m, l4, l5, l1, f+-4, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(b, uint32(e)+60))
	g = Z
	goto c
t:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11757(m, 57, 168, 8955436, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = c
	goto b
u:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, r, r)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = c
	goto b
s:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if x == -1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if y == -1 {
		goto v
	}
	k = y
w:
	if k < 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if aR <= k {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(l0)+148))
	*(*int64)(unsafe.Add(b, uint32(e)+48)) = base.I64_rotl(bq, int64(32))
	m.StepsLeft = a - 1
	Fn11757(m, 57, 172, 8799040, f+-16)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = c
	goto b
q:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	az = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	aA = Fn8299(m, ay, l4, l5, l1, f+-4, az)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 < aA {
		goto x
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, w, w)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = c
	goto b
r:
	s = l5 + 1
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)+20))
	m.StepsLeft = a - 1
	ad = Fn6512(m, ac)
	b = m.M
	a = m.StepsLeft
	ae = base.I32_div_s(ad+7, int32(8))
	if uint32(ae) <= uint32(l5) {
		goto y
	}
	m.StepsLeft = a - 1
	am = Fn10496(m, l0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto z
	}
	if l5 != 0 {
		goto A
	}
B:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch u - 672 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	if u != 64 {
		goto F
	}
	v = 51
G:
	h = v
e:
	as = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	*(*uint8)(unsafe.Add(b, uint32(as+l5))) = uint8(h)
	at = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	au = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	av = Fn7872(m, s, at, l1, au, 5)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10497(m, l0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = av
	goto c
y:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(b, uint32(ah)+20))
	m.StepsLeft = a - 1
	aj = Fn6512(m, ai)
	b = m.M
	a = m.StepsLeft
	ak = base.I32_div_s(aj+7, int32(8))
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = ak
	m.StepsLeft = a - 1
	Fn11757(m, 57, 171, 8800885, f+-48)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = c
	goto b
z:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524345, t, t)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = c
	goto b
A:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	base.MemoryCopy(m, ar, l4, l5)
	goto B
E:
	h = 53
	goto e
D:
	h = 54
	goto e
C:
	h = 52
	goto e
F:
	v = -1
	goto G
x:
	aC = *(*int32)(unsafe.Add(b, uint32(e)+60))
	g = aC
	goto c
d:
	m.StepsLeft = a - 1
	aV = Fn10496(m, l0)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		d = c
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	*(*int32)(unsafe.Add(b, uint32(e)+60)) = aX
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	a2 = Fn7889(m, aY, aZ, l4, a0, a1, f+-4)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	a8 = *(*int32)(unsafe.Add(b, uint32(a7)+20))
	m.StepsLeft = a - 1
	a9 = Fn6512(m, a8)
	b = m.M
	a = m.StepsLeft
	ba = base.I32_div_s(a9+7, int32(8))
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	bd = Fn7872(m, ba, bb, l1, bc, 3)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10497(m, l0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = bd
	goto c
v:
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aH = Fn8598(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if !(aH < x) {
		aQ = *(*int32)(unsafe.Add(b, uint32(l0)+148))
		k = aQ
		goto w
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aN = Fn8598(m, aM)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+36)) = aN
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = aL
	m.StepsLeft = a - 1
	Fn11757(m, 57, 172, 8798599, f+-32)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = c
	goto b
H:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, z, z)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = c
	goto b
k:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8398929)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, A, A)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn13055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mr, aA, aZ, cc, E, cd, ms, mt, mu, gE, ce, gF, Z, mv, df, aa int32
	var mw, dg, dh, mx, my, gG, mz, a0, gH, gI, mA, gJ, mB, mC, mD, mE int32
	var gK, mF, di, mG, x, mH, c, e, gL, d, i, cf, mI, gM, mJ, mK int32
	var mL, cg, mM, mN, gN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, gO, mX int32
	var mY, mZ, m0, gP, m1, m2, m3, ch, m4, m5, m6, m7, m8, dj, m9, na int32
	var nb, dk, nc, nd, ne, nf, dl, gQ, gR, ng, nh, ni, gS, am, gT, dm int32
	var y, gU, ci, dn, gV, gW, nj, nk, nl, gX, nm, gY, nn, no, gZ, g0 int32
	var np, aB, z, nq, g1, a1, nr, ns, nt, nu, nv, cj, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, C, nH, g2, nI, nJ, nK, nL, do, g3 int32
	var nM, dp, an, dq, g4, aC, dr, ab, ac, g5, g6, nN, nO, nP, ds, dt int32
	var du, g7, nQ, nR, nS, g8, g9, dv, nT, nU, nV, ha, nW, nX, ao, ap int32
	var hb, hc, nY, dw, nZ, n0, a2, hd, n1, he, n2, n3, hf, n4, n5, n6 int32
	var ck, n7, n8, n9, oa, ob, oc, od, hg, oe, of, og, dx, hh, dy, cl int32
	var hi, hj, oh, oi, dz, hk, hl, oj, hm, hn, ok, n, ol, ho, om, on int32
	var hp, dA, oo, op, oq, or, hq, os, hr, ot, ou, ov, hs, ht, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, hu, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, hv, oP, oQ, oR, oS, oT, oU, oV, dB, oW, oX, hw, oY, oZ int32
	var D, dC, dD, o0, dE, o1, o2, o3, o4, a3, o5, o6, cm, dF, hx, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, hy, pf, hz, cn, pg, dG, dH, dI, hA int32
	var ph, pi, hB, hC, pj, pk, pl, hD, pm, co, cp, cq, hE, dJ, dK, dL int32
	var dM, dN, pn, aD, po, hF, hG, pp, R, k, F, cr, j, pq, cs, aE int32
	var pr, dO, a4, ps, pt, pu, pv, pw, px, ad, hH, py, pz, hI, hJ, ct int32
	var a5, a6, pA, hK, pB, ae, dP, hL, cu, cv, hM, dQ, hN, hO, pC, hP int32
	var hQ, cw, pD, hR, hS, hT, hU, pE, pF, dR, dS, dT, hV, pG, pH, hW int32
	var hX, hY, hZ, cx, h0, pI, pJ, dU, dV, dW, h1, pK, pL, h2, h3, cy int32
	var pM, pN, h4, cz, pO, dX, pP, dY, h5, pQ, pR, pS, pT, cA, dZ, pU int32
	var pV, cB, a7, h6, pW, pX, h7, h8, pY, d0, a8, aF, pZ, p0, d1, aG int32
	var d2, l, cC, h9, d3, ia, ib, p1, ic, id, cD, p2, ie, ig, ih, ii int32
	var p3, p4, d4, d5, d6, ij, p5, p6, ik, il, im, in, cE, io, p7, p8 int32
	var d7, d8, d9, ip, p9, qa, iq, ir, S, qb, N, cF, is, cG, cH, it int32
	var ea, iu, iv, qc, iw, ix, cI, qd, iy, iz, iA, iB, qe, qf, eb, ec int32
	var ed, iC, qg, qh, iD, iE, iF, iG, cJ, iH, qi, qj, ee, ef, eg, iI int32
	var qk, ql, iJ, iK, G, qm, qn, iL, qo, qp, qq, qr, iM, qs, qt, h int32
	var qu, a9, qv, qw, qx, qy, qz, iN, qA, qB, qC, qD, iO, iP, qE, qF int32
	var qG, qH, iQ, qI, qJ, qK, qL, qM, eh, aH, O, qN, ei, H, iR, cK int32
	var cL, iS, ej, iT, iU, qO, iV, iW, cM, qP, iX, iY, iZ, i0, qQ, qR int32
	var ek, el, em, i1, qS, qT, i2, i3, i4, i5, cN, i6, qU, qV, en, eo int32
	var ep, i7, qW, qX, i8, i9, I, qY, qZ, ja, jb, q0, q1, q2, jc, q3 int32
	var q4, q5, jd, je, jf, jg, eq, q6, er, es, et, jh, q7, q8, q9, ra int32
	var rb, ji, jj, rc, eu, rd, re, rf, rg, ev, cO, o, rh, ba, ri, rj int32
	var rk, rl, rm, rn, ro, rp, jk, jl, jm, rq, rr, rs, rt, jn, ru, rv int32
	var jo, rw, rx, ry, bb, T, ew, rz, rA, rB, rC, ex, jp, jq, ey, rD int32
	var rE, aq, p, rF, bc, rG, rH, rI, rJ, rK, rL, rM, rN, jr, js, rO int32
	var rP, rQ, rR, jt, rS, rT, bd, rU, rV, rW, rX, rY, rZ, r0, ju, r1 int32
	var ez, af, jv, eA, r2, jw, eB, jx, r3, jy, jz, r4, r5, jA, r6, r7 int32
	var r8, r9, sa, sb, sc, jB, sd, se, be, sf, sg, jC, sh, cP, eC, jD int32
	var jE, si, aI, bf, cQ, cR, jF, jG, cS, jH, jI, sj, jJ, eD, jK, eE int32
	var eF, jL, sk, sl, sm, jM, jN, sn, so, jO, bg, ar, P, bh, aJ, bi int32
	var bj, bk, aK, aL, bl, aM, aN, U, cT, jP, jQ, sp, sq, sr, jR, eG int32
	var jS, ss, jT, bm, bn, as, jU, Q, at, au, cU, ag, bo, V, bp, bq int32
	var ah, br, bs, bt, bu, bv, bw, bx, jV, st, eH, su, sv, sw, sx, sy int32
	var eI, eJ, eK, jW, sz, sA, jX, eL, jY, sB, eM, sC, jZ, sD, eN, eO int32
	var j0, eP, sE, j1, by, sF, eQ, j2, ai, cV, sG, bz, q, sH, sI, sJ int32
	var eR, sK, sL, sM, sN, eS, sO, sP, sQ, sR, eT, eU, cW, sS, j3, j4 int32
	var sT, sU, j5, sV, sW, eV, j6, sX, bA, bB, sY, sZ, eW, j7, eX, eY int32
	var J, aj, r, W, eZ, cX, X, bC, av, A, j8, K, ak, s0, s1, j9 int32
	var bD, ka, s2, s3, cY, kb, e0, e1, kc, kd, ke, kf, s4, e2, kg, kh int32
	var e3, ki, kj, s5, kk, kl, e4, s6, km, kn, ko, kp, s7, s8, e5, e6 int32
	var e7, kq, s9, ta, kr, ks, kt, ku, cZ, kv, tb, tc, e8, e9, fa, kw int32
	var td, te, kx, ky, fb, fc, kz, kA, fd, kB, kC, tf, kD, kE, fe, tg int32
	var kF, kG, kH, kI, th, ti, ff, fg, fh, kJ, tj, tk, kK, kL, kM, kN int32
	var c0, kO, tl, tm, fi, fj, fk, kP, tn, to, kQ, kR, fl, fm, kS, kT int32
	var fn, kU, kV, tp, kW, kX, fo, tq, kY, kZ, k0, k1, tr, ts, fp, fq int32
	var fr, k2, tt, tu, k3, k4, k5, k6, c1, k7, tv, tw, fs, ft, fu, k8 int32
	var tx, ty, k9, la, fv, tz, lb, lc, ld, tA, le, lf, tB, bE, lg, lh int32
	var bF, fw, li, lj, lk, ll, c2, lm, ln, lo, tC, lp, fx, lq, tD, tE int32
	var lr, ls, tF, tG, lt, lu, lv, s, tH, lw, lx, fy, tI, fz, fA, fB int32
	var ly, tJ, tK, lz, lA, tL, bG, t, tM, tN, tO, fC, tP, lB, tQ, lC int32
	var fD, c3, tR, fE, lD, fF, tS, fG, fH, fI, lE, tT, tU, lF, lG, lH int32
	var tV, tW, bH, u, tX, tY, tZ, fJ, t0, lI, t1, t2, lJ, lK, c4, t3 int32
	var lL, t4, c5, B, t5, t6, t7, fK, t8, t9, ua, al, ub, uc, ud, ue int32
	var fL, uf, ug, uh, ui, fM, fN, Y, uj, L, uk, fO, fP, ul, fQ, um int32
	var un, uo, up, bI, uq, ur, bJ, us, ut, lM, lN, uu, lO, lP, fR, uv int32
	var fS, fT, fU, lQ, uw, ux, lR, lS, lT, fV, uy, fW, fX, fY, lU, uz int32
	var uA, lV, lW, lX, uB, uC, uD, uE, uF, uG, uH, uI, fZ, uJ, f0, uK int32
	var uL, uM, uN, c6, f1, lY, uO, lZ, uP, uQ, v, w, l2, bK, bL, c7 int32
	var bM, bN, c8, bO, bP, bQ, bR, bS, bT, aO, c9, bU, bV, bW, bX, bY int32
	var l3, f2, f3, f4, f5, l4, f6, f7, l5, f8, f9, ga, gb, gc, gd, ge int32
	var gf, bZ, gg, b0, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, uR, uS int32
	var uT, uU, uV, gs, uW, uX, uY, uZ, gt, l6, gu, da, u0, l7, l8, u1 int32
	var l9, u2, u3, u4, ma, aw, aP, ax, aQ, b1, ay, b2, b3, b4, b5, az int32
	var b6, b7, mb, mc, u5, u6, db, gv, dc, aR, gw, gx, dd, u7, u8, u9 int32
	var va, vb, f, g int32
	var de, md, me, mf, mg, vc, mh, mi, aS, gy, mj, mk, vd, aT, gz, ml int64
	var mm, ve, aU, gA, mn, mo, vf, vg, b8, b9, aV, gB, aW, aX, aY, mp int64
	var mq, ca, gC, gD, cb int64
	_, _, _, _, _, _ = na, nD, n9, oD, oS, oY
	mr = m.G0
	aA = mr - 288
	m.G0 = aA
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ | 64
	cc = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+83)))
	if ms != 0 {
		f = aA
		g = cc
		goto b
	}
	if aZ&64 != 0 {
		goto aU
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if mt != 0 {
		goto aV
	}
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(E)+296))
	df = 0
	if base.B2i32(mv == df)|base.B2i32(aZ&2097152 == df) == df {
		goto aX
	}
	if ce == 0 {
		goto T
	}
	dh = ce
aY:
	mx = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if mx != 0 {
		goto T
	}
	my = *(*int32)(unsafe.Add(a, uint32(E)+296))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = my
	*(*int32)(unsafe.Add(a, uint32(E)+296)) = dh
T:
	gG = 0
	if Z == gG {
		goto U
	}
	mz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if mz <= 0 {
		goto U
	}
	a0 = Z + 52
	gH = gG
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = a0 - 28
	mA = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 0 <= mA {
		goto V
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(E)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(a0-31))))
	if mB&4 == 0 {
		goto V
	}
	mC = *(*int32)(unsafe.Add(a, uint32(a0)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+24))
	m.StepsLeft = b - 1
	Fn12891(m, E, mE)
	a = m.M
	b = m.StepsLeft
V:
	gK = gH + 1
	mF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gK < mF {
		a0 = a0 + 48
		gH = gK
		goto aZ
	}
U:
	di = Z + 8
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 0 < mG {
		goto a0
	}
	co = l1
	cp = E
	cq = aA
	hE = cc
	dJ = cd
	dK = aZ
	dL = Z
	dM = gF
	dN = di
a1:
	pn = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	if pn != 0 {
		f = cq
		g = hE
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(co)+24))
	po = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 2 <= po {
		goto a2
	}
	aI = co
	bf = cp
	cQ = cq
	cR = dJ
	jF = dK
	jG = dL
	cS = dM
	jH = dN
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if jI <= 0 {
		goto a4
	}
	jJ = cS + 8
	eD = jJ
	jK = jI
	eE = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eD)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jL != 142 {
		goto a6
	}
	sk = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk))))
	if sl == 180 {
		goto W
	}
a7:
	sm = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	jM = sm | eE
	jN = jK - 1
	if jN != 0 {
		eD = eD + 16
		jK = jN
		eE = jM
		goto a5
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	db = aI
	gv = bf
	dc = sn
	aR = cQ
	gw = cR
	gx = jM
X:
	dd = 0
	if dc == dd {
		f = aR
		g = dd
		goto b
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(dc)))
	u8 = *(*int32)(unsafe.Add(a, uint32(gw)+136))
	if u8 < u7 {
		goto a8
	}
	if gx&4194312 == 0 {
		f = aR
		g = dd
		goto b
	}
	va = *(*int32)(unsafe.Add(a, uint32(db)+4))
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = va | 262144
	f = aR
	g = dd
b:
	m.G0 = f + 288
	m.StepsLeft = b
	return g
aU:
	f = aA
	g = 1
	goto b
aV:
	mu = *(*int32)(unsafe.Add(a, uint32(E)+100))
	gE = mu + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gE
	*(*int32)(unsafe.Add(a, uint32(E)+100)) = gE
	goto aW
aX:
	if ce == 0 {
		goto a9
	}
	dg = ce
ba:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 1
	dh = dg
	goto aY
a9:
	m.StepsLeft = b - 1
	aa = Fn12251(m, cd, 36)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if aa == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 0
	de = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = de
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(aa))) = de
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = aa
	dg = aa
	goto ba
a:
	m.StepsLeft = b
	return 0
bb:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	f = aA
	g = cc
	goto b
a0:
	x = l0
	mH = l1
	c = E
	e = di
	gL = 0
	d = aA
	i = cc
	cf = cd
	mI = aZ
	gM = Z
	mJ = gF
	mK = di
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mL != 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if cg == 0 {
		goto bd
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if gR == gQ {
		goto f
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ng != 0 {
		goto f
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if nh&1 == 0 {
		goto be
	}
bf:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if gS&1024 != 0 {
		goto f
	}
	am = gR
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 0 < gT {
		goto bh
	}
bi:
	nm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if nm != 0 {
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if gY != 0 {
		am = gY
		goto bg
	}
f:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if nn&1 == 0 {
		goto bj
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)))
	gZ = *(*int32)(unsafe.Add(a, uint32(no)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if g0 != 0 {
		goto bk
	}
	hm = -32768
bl:
	hn = gZ + hm<<4
bm:
	ok = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.StepsLeft = b - 1
	n = Fn12412(m, c, gQ, cg, ok)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	if n == 0 {
		f = d
		g = i
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if 65535 <= uint32(ho) {
		goto bn
	}
	hp = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ho + hp
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	if dA == hp {
		goto bo
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if op&8 != 0 {
		goto bp
	}
	if dA == 0 {
		goto t
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	os = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if 0 < os {
		hs = dA
		ht = hq
		goto bq
	}
	hr = hq
br:
	m.StepsLeft = b - 1
	ot = Fn12869(m, c, n)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot != 0 {
		f = d
		g = i
		goto b
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	hs = ov
	ht = hr
bq:
	switch hs&255 - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
g:
	oL = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(oL)
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	oN = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(oN)
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if oO&4 != 0 {
		goto bu
	}
bv:
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(oM)
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(ht)
t:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if pe&2 == 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	pf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(pf)+8))
	if hz != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = hy
	m.StepsLeft = b - 1
	Fn12290(m, c, 8522394, d+112)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	pl = pk | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(pl)
	f = d
	g = i
	goto b
by:
	co = mH
	cp = c
	cq = d
	hE = i
	dJ = cf
	dK = mI
	dL = gM
	dM = mJ
	dN = mK
	goto a1
s:
	hD = gL + 1
	pm = *(*int32)(unsafe.Add(a, uint32(gM)))
	if hD < pm {
		e = e + 48
		gL = hD
		goto bc
	}
	goto by
u:
	base.MemoryFill(m, D, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dD != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = e
	m.StepsLeft = b - 1
	o5 = Fn12414(m, dC, 8851129, d+128)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cm = o5
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	dF = mW
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dF)+44))
	if hx != 0 {
		dF = hx
		goto bA
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	m.StepsLeft = b - 1
	Fn13039(m, c, o7, D+34, D+4)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+43)) = uint8(o9)
	pa = 65535
	*(*uint16)(unsafe.Add(a, uint32(D)+32)) = uint16(pa)
	pb = 200
	*(*uint16)(unsafe.Add(a, uint32(D)+38)) = uint16(pb)
	pc = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = pc | 16896
	pd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pd != 0 {
		f = d
		g = i
		goto b
	}
	goto t
bd:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gN = mN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gN
	mO = *(*int32)(unsafe.Add(a, uint32(c)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+140))
	if mP <= gN {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.StepsLeft = b - 1
	mS = Fn12707(m, x, mR)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS != 0 {
		f = d
		g = i
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mU - 1
	mV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if gO != 0 {
		goto bC
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if mZ != 0 {
		goto bD
	}
	nd = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	dl = ne
bE:
	if dl != 0 {
		D = dl
		goto u
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = d
	g = i
	goto b
bB:
	m.StepsLeft = b - 1
	Fn12290(m, c, 8563415, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bC:
	m.StepsLeft = b - 1
	mX = Fn12251(m, gO, 80)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	dl = mX
	goto bE
bD:
	m0 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	gP = m.T0[m0].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(m2) <= 79 {
		goto bF
	}
bG:
	md = *(*int64)(unsafe.Add(a, _consts[14]))
	if md <= 0 {
		goto Z
	}
	me = int64(*(*uint32)(unsafe.Add(a, _consts[15])))
	mf = base.I64_extend_i32_s(gP)
	if md-mf <= me {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
Z:
	m3 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	ch = m.T0[m3].(func(*base.Module, int32) int32)(m, gP)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if ch == 0 {
		goto Y
	}
	m5 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	m6 = m.T0[m5].(func(*base.Module, int32) int32)(m, ch)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[15]))
	dj = m6 + m8
	*(*int32)(unsafe.Add(a, _consts[15])) = dj
	m9 = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(m9) < uint32(dj) {
		goto bI
	}
bJ:
	na = 57636696
	nb = *(*int32)(unsafe.Add(a, _consts[19]))
	dk = nb + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = dk
	nc = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(dk) <= uint32(nc) {
		D = ch
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = dk
	D = ch
	goto u
bF:
	*(*int32)(unsafe.Add(a, _consts[13])) = 80
	goto bG
bH:
	*(*int32)(unsafe.Add(a, _consts[16])) = 1
	mg = *(*int64)(unsafe.Add(a, _consts[21]))
	if base.B2i32(mg == 0)|base.B2i32(me < mg-mf) != 0 {
		goto Z
	}
	goto Y
bI:
	*(*int32)(unsafe.Add(a, _consts[18])) = dj
	goto bJ
w:
	m.StepsLeft = b - 1
	Fn13039(m, c, dB, z+34, z+4)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if nM == 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	goto t
bk:
	dz = gZ + 12
	hk = -1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = hk + 1
	oj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if oj != g0 {
		dz = dz + 16
		hk = hl
		goto bM
	}
	hm = hl
	goto bl
bj:
	hn = e + 44
	goto bm
bN:
	if gS&8 != 0 {
		goto bO
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	z = Fn12388(m, aB, 80)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if z == 0 {
		f = d
		g = i
		goto b
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if g1 == 0 {
		goto bP
	}
	cj = g1
bQ:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	nw = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	nx = Fn12378(m, aB, nw)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = 200
	*(*uint16)(unsafe.Add(a, uint32(z)+38)) = uint16(nz)
	nA = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+32)) = uint16(nA)
	*(*int32)(unsafe.Add(a, uint32(z))) = nx
	nB = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = nB | 16896
	nC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	nD = Fn12890(m, c, e, nC, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+83)))
	if nF != 0 {
		f = d
		g = i
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	C = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = nH | 67108864
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if g2&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cj
	nK = g2 | 512
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(cj)))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nL + do
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	nM = base.B2i32(uint32(do) < uint32((g3+121)&255))
	if uint32(do) < uint32((g3+121)&255) {
		a2 = C
		goto aa
	}
	dp = -1
	an = C
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 0 < g4 {
		goto bT
	}
	hc = dp
bU:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(an)+5)))
	if nY&32 == 0 {
		a2 = an
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)+44))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if nZ == n0 {
		dp = hc
		an = dw
		goto bS
	}
	a2 = dw
aa:
	hd = *(*int32)(unsafe.Add(a, uint32(aB)+188))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	he = 0
	if base.B2i32(n1 < hd)|base.B2i32(hd <= he) == he {
		goto bV
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hf = n3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hf
	n4 = *(*int32)(unsafe.Add(a, uint32(c)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+140))
	if n5 <= hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 8524684
	ck = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = am
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if n7&32 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	oe = Fn13058(m, x, C)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if oe == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
be:
	ni = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ni != 0 {
		goto f
	}
	goto bf
bh:
	dm = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = am + 12 + dm*24
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	ci = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cg))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ci+gU))))
	if dn == gV {
		goto b0
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[22]))))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[22]))))
	if nk != nl {
		goto b1
	}
b2:
	ci = ci + 1
	goto bZ
b1:
	gX = dm + 1
	if gX != gT {
		dm = gX
		goto bY
	}
	goto bi
b0:
	if dn != 0 {
		goto b2
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if gW == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = gU
	m.StepsLeft = b - 1
	Fn12290(m, c, gW, d+272)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = cg
	m.StepsLeft = b - 1
	Fn12290(m, c, 8581133, d+256)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bP:
	m.StepsLeft = b - 1
	a1 = Fn12388(m, aB, 20)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a1
	if a1 != 0 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	Fn12253(m, aB, z)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	f = d
	g = i
	goto b
b5:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+18)) = uint8(nv)
	cj = a1
	goto bQ
b3:
	m.StepsLeft = b - 1
	ns = Fn12878(m, c, 7865, a1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	if ns != 0 {
		goto b5
	}
	goto b4
bR:
	nI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = nI
	m.StepsLeft = b - 1
	Fn12290(m, c, 9021685, d+240)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bT:
	aC = g4
	dr = 0
	ab = dp
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = dq + 8 + dr*48
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if g5 == 0 {
		ao = aC
		ap = ab
		goto e
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+15)))
	if g6&2 != 0 {
		ao = aC
		ap = ab
		goto e
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+13)))
	if nN&4 != 0 {
		ao = aC
		ap = ab
		goto e
	}
	if g6&1 == 0 {
		goto b7
	}
b8:
	nP = *(*int32)(unsafe.Add(a, uint32(y)))
	ds = g5
	dt = nP
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if du == g7 {
		goto ca
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[22]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[22]))))
	if nU != nV {
		ao = aC
		ap = ab
		goto e
	}
cb:
	ha = 1
	ds = ds + ha
	dt = dt + ha
	goto b9
cc:
	hc = ap
	goto bU
e:
	hb = dr + 1
	if hb < ao {
		aC = ao
		dr = hb
		ab = ap
		goto b6
	}
	goto cc
b7:
	nO = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if nO != 0 {
		ao = aC
		ap = ab
		goto e
	}
	goto b8
cd:
	nW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = nW
	m.StepsLeft = b - 1
	Fn12290(m, c, 8524532, d+224)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	f = d
	g = i
	goto b
ca:
	if du != 0 {
		goto cb
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = nQ + 1
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+13)))
	nS = nR | 128
	*(*uint16)(unsafe.Add(a, uint32(ac)+13)) = uint16(nS)
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = z
	g8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if g8&8192 != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g8 | 8192
	if ab < 0 {
		goto ce
	}
	dv = ab
cf:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = dv
	nT = *(*int32)(unsafe.Add(a, uint32(dq)))
	ao = nT
	ap = dv
	goto e
ce:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g9 + 1
	dv = g9
	goto cf
bV:
	m.StepsLeft = b - 1
	Fn12290(m, c, 8513873, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bW:
	m.StepsLeft = b - 1
	Fn12290(m, c, 8563415, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	f = d
	g = i
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = am
	og = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = og - 1
	dx = C
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	if hh != 0 {
		dx = hh
		goto cg
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cl == 0 {
		goto ch
	}
	if dy == 0 {
		dB = cl
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dy)))
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hi == hj {
		dB = cl
		goto w
	}
	oh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = hj
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = hi
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = oh
	m.StepsLeft = b - 1
	Fn12290(m, c, 8491415, d+208)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
bX:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if n8&4 != 0 {
		goto ci
	}
cj:
	ob = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = ob
	m.StepsLeft = b - 1
	oc = Fn12707(m, x, a2)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = hg
	if oc == hg {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
ci:
	vc = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 7881
	m.StepsLeft = b - 1
	n9 = Fn12707(m, x, C)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = vc
	goto cj
ch:
	dB = dy
	goto w
bn:
	om = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = om
	m.StepsLeft = b - 1
	Fn12290(m, c, 8942817, d+144)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = d
	g = i
	goto b
bo:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	hr = oo
	goto br
bp:
	oq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = oq
	m.StepsLeft = b - 1
	Fn12290(m, c, 8581133, d+192)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bs:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if oF&1 == 0 {
		goto ck
	}
cl:
	hu = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if hu == 0 {
		goto g
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+18)))
	oI = *(*int32)(unsafe.Add(a, uint32(cf)+32))
	if uint32(oH) <= uint32(int32(uint32(oI)>>7)&1) {
		goto g
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = oJ
	m.StepsLeft = b - 1
	Fn12290(m, c, 9021393, d+176)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto g
bt:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+35)))
	if ow&128 != 0 {
		goto ac
	}
	ox = *(*int32)(unsafe.Add(a, uint32(n)+60))
	oy = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+28))
	if ox == oz {
		goto ac
	}
	oA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = oA
	m.StepsLeft = b - 1
	Fn12290(m, c, 8763182, d+160)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
ac:
	oC = *(*int32)(unsafe.Add(a, uint32(n)+44))
	m.StepsLeft = b - 1
	oD = Fn12890(m, c, e, oC, 1)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto g
ck:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if oG&32 == 0 {
		goto g
	}
	goto cl
bu:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oP = hv | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oP)
	oQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	m.StepsLeft = b - 1
	oS = Fn13058(m, x, oR)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oV = oU&65531 | hv&4
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oV)
	goto bv
bK:
	oX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if oX&8192 != 0 {
		goto cm
	}
	hw = 8522314
cn:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hw
	m.StepsLeft = b - 1
	oY = Fn12707(m, x, C)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto bL
cm:
	hw = 8522904
	goto cn
bz:
	m.StepsLeft = b - 1
	o0 = Fn24556(m, dD)
	a = m.M
	b = m.StepsLeft
	dE = o0 + 1
	mh = base.I64_extend_i32_u(dE)
	if dC != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	o3 = Fn12237(m, mh)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	a3 = o3
cp:
	if a3 == 0 {
		goto cq
	}
	if dE == 0 {
		cm = a3
		goto v
	}
	base.MemoryCopy(m, a3, dD, dE)
	cm = a3
	goto v
co:
	m.StepsLeft = b - 1
	o1 = Fn12251(m, dC, mh)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	a3 = o1
	goto cp
cq:
	cm = 0
	goto v
bw:
	cn = hz
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pg = *(*int32)(unsafe.Add(a, uint32(cn)))
	dG = pg
	dH = hy
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if dI == hA {
		goto ct
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[22]))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[22]))))
	if ph != pi {
		goto cu
	}
cv:
	hB = 1
	dG = dG + hB
	dH = dH + hB
	goto cs
cu:
	hC = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if hC != 0 {
		cn = hC
		goto cr
	}
	goto bx
ct:
	if dI != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cn
	goto s
ad:
	*(*int32)(unsafe.Add(a, uint32(F)+96)) = 0
	m.StepsLeft = b - 1
	Fn12290(m, k, 8679868, F+96)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	f = F
	g = 2
	goto b
a2:
	hF = 0
	hG = aD + 8
	pp = aD + 16
	R = co
	k = cp
	F = cq
	cr = hF
	j = aD + 56
	pq = aD + 32
	cs = 1
	aE = hF
	pr = dJ
	dO = aD
	a4 = hG
	ps = hG
	pt = dK
	pu = dL
	pv = dM
	pw = dN
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if px == 0 {
		cP = cr
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad == 0 {
		cP = cr
		goto h
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if hH&4 == 0 {
		goto ae
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if py&8 != 0 {
		goto ad
	}
	pz = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if pz != 0 {
		goto ad
	}
	hI = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if hI <= 0 {
		goto i
	}
	hJ = 0
	ct = hI
	a5 = hJ
	a6 = hJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hK = pA + a6*12
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+10)))
	if pB&2 != 0 {
		cB = ct
		a7 = a5
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(hK)))
	dP = pp
	hL = cs
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(dP)))
	cv = 0
	if ae == cv {
		cw = cv
		goto ag
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if hM == 0 {
		cw = cv
		goto ag
	}
	dQ = ae + 1
	hN = hM
	hO = cv
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(hN&255)+uint32(_consts[22]))))
	hP = pC + hO
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if hQ != 0 {
		dQ = dQ + 1
		hN = hQ
		hO = hP
		goto cy
	}
	cw = hP
ag:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+34)))
	hR = cw & 255
	hS = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(cu+cw&15)+64)))
	hU = hS + hT*12
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+7)))
	if hR != pE {
		goto ah
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hU)))
	dR = ae
	dS = pF
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dT == hV {
		goto cA
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[22]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+uint32(_consts[22]))))
	if pG != pH {
		goto ah
	}
cB:
	hW = 1
	dR = dR + hW
	dS = dS + hW
	goto cz
cC:
	aI = R
	bf = k
	cQ = F
	cR = pr
	jF = pt
	jG = pu
	cS = pv
	jH = pw
	goto a3
h:
	eC = 1
	jD = 48
	jE = aE + eC
	si = *(*int32)(unsafe.Add(a, uint32(dO)))
	if jE < si-eC {
		cr = cP
		j = j + jD
		cs = cs + eC
		aE = jE
		a4 = a4 + jD
		goto cw
	}
	goto cC
ae:
	d0 = hH & 32
	if int32(uint32(d0)>>5) != 0 {
		goto cD
	}
	a8 = 2
cE:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+40))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if pZ&8 != 0 {
		goto cF
	}
	if aF == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aF != 0 {
		goto cG
	}
cH:
	r6 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	r7 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m.StepsLeft = b - 1
	r8 = Fn12813(m, k, r6, r7)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = r8
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	sb = sa | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(sb)
	sc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = sc | 1073741824
y:
	if cr != 0 {
		be = 1
		goto ai
	}
	jB = 0
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+13)))
	if sd&8 == jB {
		be = jB
		goto ai
	}
	se = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	be = base.B2i32(se != 0)
ai:
	if d0 == 0 {
		goto aj
	}
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	if sf&8 == 0 {
		goto aj
	}
	sg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if sg != 0 {
		goto z
	}
	if be != 0 {
		goto z
	}
	cP = 0
	goto h
i:
	pY = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if pY == 0 {
		goto ae
	}
	f = F
	g = 2
	goto b
cI:
	h7 = a6 + 1
	h8 = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if h7 < h8 {
		ct = h8
		a5 = 0
		a6 = h7
		goto af
	}
	goto i
x:
	h6 = a6 + 1
	if h6 < base.I32_extend16_s(cB) {
		ct = cB
		a5 = a7
		a6 = h6
		goto af
	}
	if a7 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a7
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	pX = pW | 10240
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(pX)
	goto i
cJ:
	m.StepsLeft = b - 1
	cz = Fn12806(m, k, a5, 0)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if cz == 0 {
		goto cI
	}
	dX = 0
	if ae == dX {
		dZ = dX
		goto ak
	}
	m.StepsLeft = b - 1
	pP = Fn24556(m, ae)
	a = m.M
	b = m.StepsLeft
	dY = pP + 1
	mi = base.I64_extend_i32_u(dY)
	h5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if h5 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	pS = Fn12237(m, mi)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	cA = pS
cL:
	if cA == 0 {
		dZ = dX
		goto ak
	}
	if dY != 0 {
		goto cM
	}
cN:
	dZ = cA
ak:
	pU = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz+pU<<2))) = dZ
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+34)))
	cB = pV
	a7 = cz
	goto x
cO:
	if 0 <= cy {
		goto cP
	}
cQ:
	h4 = hL - 1
	if h4 != 0 {
		dP = dP + 48
		hL = h4
		goto cx
	}
	cB = ct
	a7 = a5
	goto x
A:
	goto cO
ah:
	hX = 1
	hY = base.I32_extend16_s(pD)
	if hY <= hX {
		goto cR
	}
	hZ = hY
cS:
	cx = 0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = hS + cx*12
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+7)))
	if pI != hR {
		goto al
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	dU = ae
	dV = pJ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if dW == h1 {
		goto cV
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[22]))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+uint32(_consts[22]))))
	if pK != pL {
		goto al
	}
cW:
	h2 = 1
	dU = dU + h2
	dV = dV + h2
	goto cU
cA:
	if dT != 0 {
		goto cB
	}
	cy = hT
	goto A
cR:
	hZ = hX
	goto cS
cX:
	cy = -1
	goto A
al:
	h3 = cx + 1
	if h3 != hZ {
		cx = h3
		goto cT
	}
	goto cX
cV:
	if dW != 0 {
		goto cW
	}
	cy = cx
	goto A
cP:
	pM = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM+cy*12)+10)))
	if pN&2 == 0 {
		goto cJ
	}
	goto cQ
cK:
	m.StepsLeft = b - 1
	pQ = Fn12251(m, h5, mi)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	cA = pQ
	goto cL
cM:
	base.MemoryCopy(m, cA, ae, dY)
	goto cN
cD:
	a8 = 1
	goto cE
cF:
	p0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p0 <= 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = ps + aE*48
	d2 = 0
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aF+4+d2<<2)))
	cC = 0
	if l == cC {
		cD = cC
		goto am
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if h9 == 0 {
		cD = cC
		goto am
	}
	d3 = l + 1
	ia = h9
	ib = cC
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(ia&255)+uint32(_consts[22]))))
	ic = p1 + ib
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if id != 0 {
		d3 = d3 + 1
		ia = id
		ib = ic
		goto cZ
	}
	cD = ic
am:
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+34)))
	ie = cD & 255
	ig = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ad+cD&15)+64)))
	ii = ig + ih*12
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+7)))
	if ie != p3 {
		goto an
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ii)))
	d4 = l
	d5 = p4
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d6 == ij {
		goto c1
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[22]))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[22]))))
	if p5 != p6 {
		goto an
	}
c2:
	ik = 1
	d4 = d4 + ik
	d5 = d5 + ik
	goto c0
c3:
	f = F
	g = 2
	goto b
j:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if qE&64 != 0 {
		goto c4
	}
c5:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+20)))
	if qK&64 == 0 {
		goto ao
	}
	qL = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if qL != 0 {
		goto ao
	}
	qM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = qM | 2097152
	if uint32(aE) <= uint32(cF) {
		aq = h
		goto d
	}
	eh = cF
	aH = h
	O = 0
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	ei = eh
	H = dO + eh*48
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = H - -64
	cK = *(*int32)(unsafe.Add(a, uint32(iR)))
	cL = 0
	if l == cL {
		cM = cL
		goto ap
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iS == 0 {
		cM = cL
		goto ap
	}
	ej = l + 1
	iT = iS
	iU = cL
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(iT&255)+uint32(_consts[22]))))
	iV = qO + iU
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if iW != 0 {
		ej = ej + 1
		iT = iW
		iU = iV
		goto c8
	}
	cM = iV
ap:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+34)))
	iX = cM & 255
	iY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK+cM&15)+64)))
	i0 = iY + iZ*12
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+7)))
	if iX != qQ {
		goto aq
	}
	qR = *(*int32)(unsafe.Add(a, uint32(i0)))
	ek = l
	el = qR
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if em == i1 {
		goto da
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[22]))))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+uint32(_consts[22]))))
	if qS != qT {
		goto aq
	}
db:
	i2 = 1
	ek = ek + i2
	el = el + i2
	goto c9
dc:
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(G)
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+28)))
	if qB&96 == 0 {
		goto ar
	}
	qC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC+G*12)+10)))
	if qD&96 == 0 {
		goto ar
	}
	gy = -1
	mj = int64(*(*int16)(unsafe.Add(a, uint32(a9)+34)))
	if 63 < mj {
		goto dd
	}
	mk = gy<<(uint(mj)%64) ^ gy
de:
	*(*int64)(unsafe.Add(a, uint32(N))) = mk
	goto j
df:
	if 0 <= S {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = l
	m.StepsLeft = b - 1
	Fn12290(m, k, 8507378, F - -64)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	f = F
	g = 2
	goto b
B:
	goto df
an:
	il = 1
	im = base.I32_extend16_s(p2)
	if im <= il {
		goto di
	}
	in = im
dj:
	cE = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = ig + cE*12
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(io)+7)))
	if p7 != ie {
		goto as
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(io)))
	d7 = l
	d8 = p8
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if d9 == ip {
		goto dm
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[22]))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+uint32(_consts[22]))))
	if p9 != qa {
		goto as
	}
dn:
	iq = 1
	d7 = d7 + iq
	d8 = d8 + iq
	goto dl
c1:
	if d6 != 0 {
		goto c2
	}
	S = ih
	goto B
di:
	in = il
	goto dj
do:
	S = -1
	goto B
as:
	ir = cE + 1
	if ir != in {
		cE = ir
		goto dk
	}
	goto do
dm:
	if d9 != 0 {
		goto dn
	}
	S = cE
	goto B
dg:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	N = pq
	cF = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = N - 16
	cG = *(*int32)(unsafe.Add(a, uint32(is)))
	cH = 0
	if l == cH {
		cI = cH
		goto at
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if it == 0 {
		cI = cH
		goto at
	}
	ea = l + 1
	iu = it
	iv = cH
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(iu&255)+uint32(_consts[22]))))
	iw = qc + iv
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if ix != 0 {
		ea = ea + 1
		iu = ix
		iv = iw
		goto dq
	}
	cI = iw
at:
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+34)))
	iy = cI & 255
	iz = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cI&15)+64)))
	iB = iz + iA*12
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+7)))
	if iy != qe {
		goto au
	}
	qf = *(*int32)(unsafe.Add(a, uint32(iB)))
	eb = l
	ec = qf
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if ed == iC {
		goto ds
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[22]))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+uint32(_consts[22]))))
	if qg != qh {
		goto au
	}
dt:
	iD = 1
	eb = eb + iD
	ec = ec + iD
	goto dr
av:
	iN = cF + 1
	if cs != iN {
		N = N + 48
		cF = iN
		goto dp
	}
	goto dh
du:
	if G < 0 {
		goto av
	}
	if qb&8192 != 0 {
		goto dv
	}
dw:
	iL = N - 11
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if qo&64 != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	h = Fn12251(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(h))) = aS
	a9 = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a9
	qv = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(qv)
	qw = 168
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qw)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	qx = *(*int32)(unsafe.Add(a, uint32(N-8)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = qx
	qy = int32(*(*int16)(unsafe.Add(a, uint32(a9)+32)))
	if G != qy {
		goto dc
	}
	qz = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(qz)
	goto j
C:
	goto du
au:
	iE = 1
	iF = base.I32_extend16_s(qd)
	if iF <= iE {
		goto dz
	}
	iG = iF
dA:
	cJ = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = iz + cJ*12
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+7)))
	if qi != iy {
		goto aw
	}
	qj = *(*int32)(unsafe.Add(a, uint32(iH)))
	ee = l
	ef = qj
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if eg == iI {
		goto dD
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[22]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[22]))))
	if qk != ql {
		goto aw
	}
dE:
	iJ = 1
	ee = ee + iJ
	ef = ef + iJ
	goto dC
ds:
	if ed != 0 {
		goto dt
	}
	G = iA
	goto C
dz:
	iG = iE
	goto dA
dF:
	G = -1
	goto C
aw:
	iK = cJ + 1
	if iK != iG {
		cJ = iK
		goto dB
	}
	goto dF
dD:
	if eg != 0 {
		goto dE
	}
	G = cJ
	goto C
dv:
	qm = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm+G*12)+10)))
	if qn&2 != 0 {
		goto av
	}
	goto dw
dx:
	qp = *(*int32)(unsafe.Add(a, uint32(N+20)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+20))
	iM = qr + G<<4 + 17
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	qt = qs | 64
	*(*uint16)(unsafe.Add(a, uint32(iM))) = uint16(qt)
	goto dy
ar:
	vd = *(*int64)(unsafe.Add(a, uint32(N)))
	iO = 63
	if uint32(iO) <= uint32(G) {
		goto dG
	}
	iP = G
dH:
	*(*int64)(unsafe.Add(a, uint32(N))) = vd | int64(1)<<(uint(base.I64_extend_i32_u(iP))%64)
	goto j
dd:
	mk = gy
	goto de
dG:
	iP = iO
	goto dH
c4:
	qF = *(*int32)(unsafe.Add(a, uint32(N+20)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+20))
	iQ = qH + G<<4 + 17
	qI = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	qJ = qI | 64
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(qJ)
	goto c5
d:
	m.StepsLeft = b - 1
	p = Fn12251(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if p == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	bc = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bc
	rG = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+34)) = uint16(rG)
	rH = 168
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(rH)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	rI = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = rI
	rJ = int32(*(*int16)(unsafe.Add(a, uint32(bc)+32)))
	if rJ == S {
		goto dI
	}
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(S)
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+28)))
	if rL&96 == 0 {
		goto ax
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM+S*12)+10)))
	if rN&96 == 0 {
		goto ax
	}
	gA = -1
	mn = int64(*(*int16)(unsafe.Add(a, uint32(bc)+34)))
	if 63 < mn {
		goto dJ
	}
	mo = gA<<(uint(mn)%64) ^ gA
dK:
	*(*int64)(unsafe.Add(a, uint32(aG)+72)) = mo
D:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if rO&64 != 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	bd = Fn12776(m, k, 54, aq, p)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if bd != 0 {
		goto dN
	}
dO:
	rX = *(*int32)(unsafe.Add(a, uint32(R)+28))
	m.StepsLeft = b - 1
	rY = Fn12813(m, k, rX, bd)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = rY
	r0 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if r0 == 0 {
		goto dP
	}
	goto c3
E:
	if T == 0 {
		aq = bb
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	rz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if rz <= ew {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ew + 1
	ex = T + ew<<4
	*(*int32)(unsafe.Add(a, uint32(ex+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ex+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ex+8))) = bb
	jp = T
dR:
	jq = 0
	m.StepsLeft = b - 1
	ey = Fn12810(m, k, jp, 11134584, jq)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if ey == 0 {
		aq = jq
		goto d
	}
	rE = 88
	*(*uint8)(unsafe.Add(a, uint32(ey)+1)) = uint8(rE)
	aq = ey
	goto d
ao:
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+60)))
	if rw&8 == 0 {
		aq = h
		goto d
	}
	rx = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if rx != 0 {
		aq = h
		goto d
	}
	ry = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ry | 2097152
	aq = h
	goto d
dS:
	bb = aH
	T = O
	goto E
ay:
	jo = ei + 1
	if aE != jo {
		ei = jo
		H = H + 48
		goto c7
	}
	goto dS
dT:
	if I < 0 {
		goto ay
	}
	if qN&8192 != 0 {
		goto dU
	}
dV:
	ja = H + 69
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	if jb&16384 != 0 {
		goto dW
	}
	jd = jb
dX:
	if jd&2048 == 0 {
		goto F
	}
	je = *(*int32)(unsafe.Add(a, uint32(H+96)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	if jf <= 0 {
		goto F
	}
	jg = ei + 1
	eq = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(je+4+eq<<2)))
	er = q6
	es = l
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if et == jh {
		goto d0
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[22]))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[22]))))
	if ra != rb {
		goto d1
	}
d2:
	ji = 1
	er = er + ji
	es = es + ji
	goto dZ
G:
	goto dT
aq:
	i3 = 1
	i4 = base.I32_extend16_s(qP)
	if i4 <= i3 {
		goto d3
	}
	i5 = i4
d4:
	cN = 0
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = iY + cN*12
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+7)))
	if qU != iX {
		goto az
	}
	qV = *(*int32)(unsafe.Add(a, uint32(i6)))
	en = l
	eo = qV
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if ep == i7 {
		goto d7
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[22]))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[22]))))
	if qW != qX {
		goto az
	}
d8:
	i8 = 1
	en = en + i8
	eo = eo + i8
	goto d6
da:
	if em != 0 {
		goto db
	}
	I = iZ
	goto G
d3:
	i5 = i3
	goto d4
d9:
	I = -1
	goto G
az:
	i9 = cN + 1
	if i9 != i5 {
		cN = i9
		goto d5
	}
	goto d9
d7:
	if ep != 0 {
		goto d8
	}
	I = cN
	goto G
dU:
	qY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY+I*12)+10)))
	if qZ&2 != 0 {
		goto ay
	}
	goto dV
H:
	m.StepsLeft = b - 1
	o = Fn12251(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if o == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	ba = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ba
	ri = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+34)) = uint16(ri)
	rj = 168
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(rj)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1
	rk = *(*int32)(unsafe.Add(a, uint32(H+72)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = rk
	rl = int32(*(*int16)(unsafe.Add(a, uint32(ba)+32)))
	if rl == I {
		goto ea
	}
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(I)
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+28)))
	if rn&96 == 0 {
		goto aA
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro+I*12)+10)))
	if rp&96 == 0 {
		goto aA
	}
	gz = -1
	ml = int64(*(*int16)(unsafe.Add(a, uint32(ba)+34)))
	if 63 < ml {
		goto eb
	}
	mm = gz<<(uint(ml)%64) ^ gz
ec:
	*(*int64)(unsafe.Add(a, uint32(H+80))) = mm
I:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(H+70))))
	if rq&64 != 0 {
		goto ed
	}
ee:
	if jg < aE {
		eh = jg
		aH = o
		O = cO
		goto c6
	}
	bb = o
	T = cO
	goto E
ef:
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	rd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if rd <= eu {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eu + 1
	ev = O + eu<<4
	*(*int32)(unsafe.Add(a, uint32(ev+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ev+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ev+8))) = aH
	cO = O
	goto H
F:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = l
	m.StepsLeft = b - 1
	Fn12290(m, k, 9003184, F+80)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	bb = aH
	T = O
	goto E
dW:
	q0 = *(*int32)(unsafe.Add(a, uint32(H+100)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+20))
	jc = q2 + I<<4 + 17
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	q4 = q3 | 64
	*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(q4)
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	jd = q5
	goto dX
d1:
	jj = eq + 1
	if jj != jf {
		eq = jj
		goto dY
	}
	goto F
d0:
	if et != 0 {
		goto d2
	}
	if O != 0 {
		goto ef
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	q8 = Fn12798(m, q7, aH)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	cO = q8
	goto H
eg:
	re = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	rf = Fn12867(m, re, O, aH)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	cO = rf
	goto H
ea:
	rm = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(rm)
	goto I
aA:
	jk = H + 80
	ve = *(*int64)(unsafe.Add(a, uint32(jk)))
	jl = 63
	if jl <= I {
		goto eh
	}
	jm = I
ei:
	*(*int64)(unsafe.Add(a, uint32(jk))) = ve | int64(1)<<(uint(base.I64_extend_i32_u(jm))%64)
	goto I
eb:
	mm = gz
	goto ec
eh:
	jm = jl
	goto ei
ed:
	rr = *(*int32)(unsafe.Add(a, uint32(H+100)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+20))
	jn = rt + I<<4 + 17
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(jn))))
	rv = ru | 64
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(rv)
	goto ee
dQ:
	rA = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	rB = Fn12867(m, rA, T, bb)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	jp = rB
	goto dR
dI:
	rK = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(rK)
	goto D
ax:
	vf = *(*int64)(unsafe.Add(a, uint32(aG)+72))
	jr = 63
	if jr <= S {
		goto ej
	}
	js = S
ek:
	*(*int64)(unsafe.Add(a, uint32(aG)+72)) = vf | int64(1)<<(uint(base.I64_extend_i32_u(js))%64)
	goto D
dJ:
	mo = gA
	goto dK
ej:
	js = jr
	goto ek
dL:
	rP = *(*int32)(unsafe.Add(a, uint32(j)+44))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+20))
	jt = rR + S<<4 + 17
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(jt))))
	rT = rS | 64
	*(*uint16)(unsafe.Add(a, uint32(jt))) = uint16(rT)
	goto dM
dN:
	rV = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(bd)+36)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = rW | a8
	goto dO
dP:
	ju = d2 + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if r1 <= ju {
		goto y
	}
	d2 = ju
	goto cY
cG:
	af = aF
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = ez
	jv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = jv | a8
	if jv&4096 != 0 {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if eA == 0 {
		goto J
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if r2 <= 0 {
		goto J
	}
	jw = eA
	eB = 8
	jx = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(jw+eB)))
	m.StepsLeft = b - 1
	Fn12928(m, r3, ez, a8)
	a = m.M
	b = m.StepsLeft
	jy = jx + 1
	jz = *(*int32)(unsafe.Add(a, uint32(af)+20))
	r4 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if jy < r4 {
		jw = jz
		eB = eB + 16
		jx = jy
		goto em
	}
J:
	r5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	Fn12928(m, r5, ez, a8)
	a = m.M
	b = m.StepsLeft
	jA = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if jA != 0 {
		af = jA
		goto el
	}
	goto cH
aB:
	cP = be
	goto h
z:
	sh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = sh | 1073741824
	goto aB
aj:
	jC = 0
	if base.B2i32(d0 == jC)|base.B2i32(be == jC) != 0 {
		goto aB
	}
	goto z
a4:
	sj = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	db = aI
	gv = bf
	dc = sj
	aR = cQ
	gw = cR
	gx = 0
	goto X
W:
	so = *(*int32)(unsafe.Add(a, uint32(bf)))
	vg = *(*int64)(unsafe.Add(a, uint32(so)+32))
	jO = 0
	bg = aI
	ar = bf
	P = jO
	bh = cQ
	aJ = jO
	bi = cR
	bj = eE
	bk = jF & 2048
	aK = jG
	aL = jJ
	bl = cS
	aM = jH
	b8 = vg & 68
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aL + aJ<<4
	U = *(*int32)(unsafe.Add(a, uint32(aN)))
	cT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if jP != 180 {
		goto eo
	}
	jR = U
	eG = 0
ep:
	jS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 0 < jS {
		goto eq
	}
	gf = bg
	bZ = ar
	gg = P
	b0 = bh
	gh = eG
	gi = aJ
	gj = bi
	gk = bj
	gl = bk
	gm = aK
	gn = aL
	gp = bl
	gq = cT
	gr = aM
	gD = b8
er:
	if gh != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn12290(m, bZ, 8784113, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	aw = gf
	aP = bZ
	ax = gg
	aQ = b0
	b1 = gi
	ay = gj
	b2 = gk
	b3 = gl
	b4 = gm
	b5 = gn
	az = gp
	b6 = gq
	b7 = gr
	cb = gD
k:
	mb = b2 | b6
	mc = b1 + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if mc < u5 {
		bg = aw
		ar = aP
		P = ax
		bh = aQ
		aJ = mc
		bi = ay
		bj = mb
		bk = b3
		aK = b4
		aL = b5
		bl = az
		aM = b7
		b8 = cb
		goto en
	}
	m.StepsLeft = b - 1
	Fn12436(m, ay, az)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = ax
	db = aw
	gv = aP
	dc = ax
	aR = aQ
	gw = ay
	gx = mb
	goto X
a6:
	if jL != 180 {
		goto a7
	}
	goto W
aC:
	if P == 0 {
		goto et
	}
	gs = *(*int32)(unsafe.Add(a, uint32(P)))
	uW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gs < uW {
		goto eu
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	uY = Fn12867(m, uX, P, U)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	gt = uY
ev:
	if gt != 0 {
		da = gt
		goto aD
	}
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = l6
	aw = bg
	aP = ar
	ax = l6
	aQ = bh
	b1 = aJ
	ay = bi
	b2 = bj
	b3 = bk
	b4 = aK
	b5 = aL
	az = bl
	b6 = cT
	b7 = aM
	cb = b8
	goto k
eo:
	if jP != 142 {
		goto aC
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	if sp != 180 {
		goto aC
	}
	sq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+8))
	jR = jQ
	eG = sr
	goto ep
eq:
	ss = *(*int32)(unsafe.Add(a, uint32(jR)+36))
	jT = 0
	bm = jT
	bn = bg
	as = ar
	jU = jS
	Q = aM
	at = P
	au = bh
	cU = U
	ag = eG
	bo = aJ
	V = bi
	bp = jT
	bq = bj
	ah = bk
	br = aK
	bs = ss
	bt = aL
	bu = bl
	bv = cT
	bw = aM
	b9 = b8
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if jV == 0 {
		goto ex
	}
	eH = jV
ey:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(V)+83)))
	if su == 0 {
		goto ez
	}
	f2 = bn
	f3 = as
	f4 = at
	f5 = au
	l4 = ag
	f6 = bo
	f7 = V
	l5 = bp
	f8 = bq
	f9 = ah
	ga = br
	gb = bt
	gc = bu
	gd = bv
	ge = bw
	gC = b9
eA:
	if l5 != 0 {
		aw = f2
		aP = f3
		ax = f4
		aQ = f5
		b1 = f6
		ay = f7
		b2 = f8
		b3 = f9
		b4 = ga
		b5 = gb
		az = gc
		b6 = gd
		b7 = ge
		cb = gC
		goto k
	}
	gf = f2
	bZ = f3
	gg = f4
	b0 = f5
	gh = l4
	gi = f6
	gj = f7
	gk = f8
	gl = f9
	gm = ga
	gn = gb
	gp = gc
	gq = gd
	gr = ge
	gD = gC
	goto er
ex:
	st = *(*int32)(unsafe.Add(a, uint32(bx)))
	eH = st
	goto ey
ez:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+14)))
	if sv&64 != 0 {
		goto eB
	}
	if ag == 0 {
		goto aE
	}
	eI = eH
	eJ = ag
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if eK == jW {
		goto eD
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[22]))))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+uint32(_consts[22]))))
	if sz != sA {
		goto eE
	}
eF:
	jX = 1
	eI = eI + jX
	eJ = eJ + jX
	goto eC
l:
	l3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bY < l3 {
		bm = bY
		bn = bK
		as = bL
		jU = l3
		Q = c7 + 48
		at = bM
		au = bN
		cU = c8
		ag = bO
		bo = bP
		V = bQ
		bp = bR
		bq = bS
		ah = bT
		br = aO
		bs = c9
		bt = bU
		bu = bV
		bv = bW
		bw = bX
		b9 = ca
		goto ew
	}
	f2 = bK
	f3 = bL
	f4 = bM
	f5 = bN
	l4 = bO
	f6 = bP
	f7 = bQ
	l5 = bR
	f8 = bS
	f9 = bT
	ga = aO
	gb = bU
	gc = bV
	gd = bW
	ge = bX
	gC = ca
	goto eA
K:
	j0 = 0
	eP = bm + 1
	if jU <= eP {
		bA = at
		bB = j0
		goto L
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+62)))
	j1 = 0
	if base.B2i32(sE&8 == j1)|base.B2i32(ah == j1) != 0 {
		bA = at
		bB = j0
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	sF = *(*int32)(unsafe.Add(a, uint32(by)))
	if sF <= 0 {
		bA = at
		bB = by
		goto L
	}
	eQ = by + 4
	j2 = 0
	ai = at
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if cV != 0 {
		goto eH
	}
	bz = 0
eI:
	m.StepsLeft = b - 1
	q = Fn12251(m, V, base.I64_extend_i32_u(bz+53))
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if q != 0 {
		goto eJ
	}
eK:
	if ai == 0 {
		goto eL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	sO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if eS < sO {
		goto eM
	}
	sP = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	sQ = Fn12867(m, sP, ai, q)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	eT = sQ
eN:
	if eT != 0 {
		cW = eT
		goto aF
	}
	eV = 0
eO:
	j6 = j2 + 1
	sX = *(*int32)(unsafe.Add(a, uint32(by)))
	if j6 < sX {
		eQ = eQ + 4
		j2 = j6
		ai = eV
		goto eG
	}
	bA = eV
	bB = by
L:
	sY = int32(*(*int16)(unsafe.Add(a, uint32(bx)+34)))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+29)))
	eW = 0
	j7 = sY + base.B2i32(sZ&2 == eW)&base.B2i32(ah != eW)
	if j7 <= eW {
		bK = bn
		bL = as
		c7 = Q
		bM = bA
		bN = au
		c8 = cU
		bO = ag
		bP = bo
		bQ = V
		bR = bp
		bS = bq
		bT = ah
		aO = br
		c9 = bs
		bU = bt
		bV = bu
		bW = bv
		bX = bw
		ca = b9
		bY = eP
		goto l
	}
	eX = 0
	eY = bn
	J = as
	aj = Q
	r = bA
	W = au
	eZ = cU
	cX = eN
	X = eX
	bC = eH
	av = ag
	A = bx
	j8 = bo
	K = V
	ak = bp
	s0 = j7
	s1 = base.B2i32(ag|ah == eX) & base.B2i32(bm != eX)
	j9 = bq
	bD = ah
	ka = bB
	s2 = bB + 4
	s3 = bm ^ -1
	cY = eO
	kb = eP
	e0 = br
	e1 = bs
	kc = bt
	kd = bu
	ke = bv
	kf = bw
	gB = b9
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if s4 == X {
		goto eQ
	}
	tz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lb = tz + X*12
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	if cX == 0 {
		goto aG
	}
	ld = cX + X<<4
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(ld)+17)))
	le = 3
	lf = tA & le
	if lf == le {
		v = r
		w = ak
		goto c
	}
	if av == 0 {
		goto aG
	}
	if lf != 2 {
		v = r
		w = ak
		goto c
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	bE = tB + 1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bE-1))))
	lh = 0
	if base.B2i32(lg == lh)|base.B2i32(lg == 46) == lh {
		goto eS
	}
	bF = 0
	fw = 1
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bE+bF))))
	lj = 0
	if base.B2i32(li == lj)|base.B2i32(li == 46) == lj {
		goto eU
	}
	if bF == 0 {
		goto aH
	}
	ll = fw
	c2 = 0
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = av + c2
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(bE+c2))))
	if ln == 0 {
		goto eW
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[22]))))
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(tC)+uint32(_consts[22]))))
	if lo != lp {
		lr = lp
		ls = lo
		goto aI
	}
	fx = 1
	lq = ll - fx
	if uint32(fx) < uint32(lq) {
		ll = lq
		c2 = c2 + fx
		goto eV
	}
aH:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(bF+av))))
	if tF != 0 {
		v = r
		w = ak
		goto c
	}
aG:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+6)))
	lt = 2
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(lb)+10)))
	if lu&lt != 0 {
		goto eX
	}
	lv = 1
eY:
	if lv == 0 {
		v = r
		w = ak
		goto c
	}
	if base.B2i32(lu&1024 == 0)|av != 0 {
		s = lc
		goto m
	}
	if bD == 0 {
		v = r
		w = ak
		goto c
	}
	s = lc
m:
	if s1 == 0 {
		goto n
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if tH&8 == 0 {
		goto n
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	if lx <= 0 {
		goto n
	}
	fy = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(lw+4+fy<<2)))
	fz = tI
	fA = s
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if fB == ly {
		goto e1
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[22]))))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+uint32(_consts[22]))))
	if tJ != tK {
		goto e2
	}
e3:
	lz = 1
	fz = fz + lz
	fA = fA + lz
	goto e0
eB:
	sw = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+20))
	eN = sy
	eO = 0
	goto K
aE:
	eL = 0
	jY = *(*int32)(unsafe.Add(a, uint32(bx)+60))
	if jY == eL {
		eN = eL
		eO = 8981289
		goto K
	}
	sB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eM = sB + 12
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eM)))
	jZ = eM + 16
	if sC != jY {
		eM = jZ
		goto e4
	}
	sD = *(*int32)(unsafe.Add(a, uint32(jZ-28)))
	eN = eL
	eO = sD
	goto K
eE:
	bK = bn
	bL = as
	c7 = Q
	bM = at
	bN = au
	c8 = cU
	bO = ag
	bP = bo
	bQ = V
	bR = bp
	bS = bq
	bT = ah
	aO = br
	c9 = bs
	bU = bt
	bV = bu
	bW = bv
	bX = bw
	ca = b9
	bY = bm + 1
	goto l
eD:
	if eK != 0 {
		goto eF
	}
	goto aE
eH:
	m.StepsLeft = b - 1
	sG = Fn24556(m, cV)
	a = m.M
	b = m.StepsLeft
	bz = sG & 1073741823
	goto eI
eJ:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(q))) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aV
	sI = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(sI)
	sJ = 60
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(sJ)
	eR = q + 52
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eR
	if bz != 0 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1
	sK = 0
	*(*uint8)(unsafe.Add(a, uint32(eR+bz))) = uint8(sK)
	goto eK
e5:
	base.MemoryCopy(m, eR, cV, bz)
	goto e6
aF:
	sS = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(au)+48)) = cV
	j3 = 4
	j4 = cW + sS<<(uint(j3)%32)
	m.StepsLeft = b - 1
	sT = Fn12414(m, V, 8517452, au+48)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j4-j3))) = sT
	j5 = j4 + 1
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(j5))))
	sW = sV&65404 | 130
	*(*uint16)(unsafe.Add(a, uint32(j5))) = uint16(sW)
	eV = cW
	goto eO
eM:
	*(*int32)(unsafe.Add(a, uint32(ai))) = eS + 1
	eU = ai + eS<<4
	*(*int32)(unsafe.Add(a, uint32(eU+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(eU+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(eU+8))) = q
	cW = ai
	goto aF
eL:
	sL = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	sM = Fn12798(m, sL, q)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	eT = sM
	goto eN
e7:
	bK = eY
	bL = J
	c7 = aj
	bM = v
	bN = W
	c8 = eZ
	bO = av
	bP = j8
	bQ = K
	bR = w
	bS = j9
	bT = bD
	aO = e0
	c9 = e1
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	ca = gB
	bY = kb
	goto l
c:
	l2 = X + 1
	if l2 != s0 {
		r = v
		X = l2
		ak = w
		goto eP
	}
	goto e7
eQ:
	e2 = 8820168
	kg = 0
	kh = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if kh == 0 {
		e4 = kg
		goto e8
	}
	e3 = 8820169
	ki = kh
	kj = kg
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ki&255)+uint32(_consts[22]))))
	kk = s5 + kj
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if kl != 0 {
		e3 = e3 + 1
		ki = kl
		kj = kk
		goto e9
	}
	e4 = kk
e8:
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	km = e4 & 255
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(A+e4&15)+64)))
	kp = kn + ko*12
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(kp)+7)))
	if km != s7 {
		goto aJ
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(kp)))
	e5 = e2
	e6 = s8
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if e7 == kq {
		goto fb
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[22]))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[22]))))
	if s9 != ta {
		goto aJ
	}
fc:
	kr = 1
	e5 = e5 + kr
	e6 = e6 + kr
	goto fa
fd:
	if fb < 0 {
		s = e2
		goto m
	}
	fc = 8896035
	kz = 0
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if kA == 0 {
		fe = kz
		goto fe
	}
	fd = 8896036
	kB = kA
	kC = kz
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(kB&255)+uint32(_consts[22]))))
	kD = tf + kC
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if kE != 0 {
		fd = fd + 1
		kB = kE
		kC = kD
		goto ff
	}
	fe = kD
fe:
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	kF = fe & 255
	kG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(A+fe&15)+64)))
	kI = kG + kH*12
	th = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+7)))
	if kF != th {
		goto aK
	}
	ti = *(*int32)(unsafe.Add(a, uint32(kI)))
	ff = fc
	fg = ti
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if fh == kJ {
		goto fh
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[22]))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+uint32(_consts[22]))))
	if tj != tk {
		goto aK
	}
fi:
	kK = 1
	ff = ff + kK
	fg = fg + kK
	goto fg
M:
	goto fd
aJ:
	ks = 1
	kt = base.I32_extend16_s(s6)
	if kt <= ks {
		goto fj
	}
	ku = kt
fk:
	cZ = 0
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = kn + cZ*12
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+7)))
	if tb != km {
		goto aL
	}
	tc = *(*int32)(unsafe.Add(a, uint32(kv)))
	e8 = e2
	e9 = tc
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if fa == kw {
		goto fn
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[22]))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[22]))))
	if td != te {
		goto aL
	}
fo:
	kx = 1
	e8 = e8 + kx
	e9 = e9 + kx
	goto fm
fb:
	if e7 != 0 {
		goto fc
	}
	fb = ko
	goto M
fj:
	ku = ks
	goto fk
fp:
	fb = -1
	goto M
aL:
	ky = cZ + 1
	if ky != ku {
		cZ = ky
		goto fl
	}
	goto fp
fn:
	if fa != 0 {
		goto fo
	}
	fb = cZ
	goto M
fq:
	if fl < 0 {
		s = fc
		goto m
	}
	fm = 8896128
	kS = 0
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if kT == 0 {
		fo = kS
		goto fr
	}
	fn = 8896129
	kU = kT
	kV = kS
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(kU&255)+uint32(_consts[22]))))
	kW = tp + kV
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if kX != 0 {
		fn = fn + 1
		kU = kX
		kV = kW
		goto fs
	}
	fo = kW
fr:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	kY = fo & 255
	kZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+fo&15)+64)))
	k1 = kZ + k0*12
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+7)))
	if kY != tr {
		goto aM
	}
	ts = *(*int32)(unsafe.Add(a, uint32(k1)))
	fp = fm
	fq = ts
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if fr == k2 {
		goto fu
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[22]))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[22]))))
	if tt != tu {
		goto aM
	}
fv:
	k3 = 1
	fp = fp + k3
	fq = fq + k3
	goto ft
N:
	goto fq
aK:
	kL = 1
	kM = base.I32_extend16_s(tg)
	if kM <= kL {
		goto fw
	}
	kN = kM
fx:
	c0 = 0
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = kG + c0*12
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+7)))
	if tl != kF {
		goto aN
	}
	tm = *(*int32)(unsafe.Add(a, uint32(kO)))
	fi = fc
	fj = tm
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if fk == kP {
		goto fA
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[22]))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[22]))))
	if tn != to {
		goto aN
	}
fB:
	kQ = 1
	fi = fi + kQ
	fj = fj + kQ
	goto fz
fh:
	if fh != 0 {
		goto fi
	}
	fl = kH
	goto N
fw:
	kN = kL
	goto fx
fC:
	fl = -1
	goto N
aN:
	kR = c0 + 1
	if kR != kN {
		c0 = kR
		goto fy
	}
	goto fC
fA:
	if fk != 0 {
		goto fB
	}
	fl = c0
	goto N
fD:
	if fv < 0 {
		s = fm
		goto m
	}
	v = r
	w = ak
	goto c
O:
	goto fD
aM:
	k4 = 1
	k5 = base.I32_extend16_s(tq)
	if k5 <= k4 {
		goto fE
	}
	k6 = k5
fF:
	c1 = 0
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = kZ + c1*12
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+7)))
	if tv != kY {
		goto aO
	}
	tw = *(*int32)(unsafe.Add(a, uint32(k7)))
	fs = fm
	ft = tw
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if fu == k8 {
		goto fI
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[22]))))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[22]))))
	if tx != ty {
		goto aO
	}
fJ:
	k9 = 1
	fs = fs + k9
	ft = ft + k9
	goto fH
fu:
	if fr != 0 {
		goto fv
	}
	fv = k0
	goto O
fE:
	k6 = k4
	goto fF
fK:
	fv = -1
	goto O
aO:
	la = c1 + 1
	if la != k6 {
		c1 = la
		goto fG
	}
	goto fK
fI:
	if fu != 0 {
		goto fJ
	}
	fv = c1
	goto O
eS:
	bE = bE + 1
	goto eR
eU:
	lk = 1
	bF = bF + lk
	fw = fw + lk
	goto eT
aI:
	if ls != lr&255 {
		v = r
		w = ak
		goto c
	}
	goto aH
eW:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(tD)+uint32(_consts[22]))))
	lr = tE
	ls = 0
	goto aI
eX:
	lv = tG & lt
	goto eY
n:
	if s != 0 {
		goto fL
	}
	bG = 0
fM:
	m.StepsLeft = b - 1
	t = Fn12251(m, K, base.I64_extend_i32_u(bG+53))
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if t != 0 {
		goto fN
	}
fO:
	lB = *(*int32)(unsafe.Add(a, uint32(e0)))
	if lB < 2 {
		goto aP
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+12)))
	if bD|(base.B2i32(tQ&64 == 0)|av) != 0 {
		goto o
	}
	lC = lB + s3
	if lC <= 0 {
		goto o
	}
	fD = lC
	c3 = aj
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+62)))
	if tR&8 == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	if fE == 0 {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(fE)))
	if lD <= 0 {
		goto p
	}
	fF = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = *(*int32)(unsafe.Add(a, uint32(fE+4+fF<<2)))
	fG = tS
	fH = s
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if fI == lE {
		goto fS
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+uint32(_consts[22]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+uint32(_consts[22]))))
	if tT != tU {
		goto fT
	}
fU:
	lF = 1
	fG = fG + lF
	fH = fH + lF
	goto fR
e2:
	lA = fy + 1
	if lA != lx {
		fy = lA
		goto eZ
	}
	goto n
e1:
	if fB != 0 {
		goto e3
	}
	v = r
	w = 1
	goto c
fL:
	m.StepsLeft = b - 1
	tL = Fn24556(m, s)
	a = m.M
	b = m.StepsLeft
	bG = tL & 1073741823
	goto fM
fN:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(t))) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aW
	tN = 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+34)) = uint16(tN)
	tO = 60
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(tO)
	fC = t + 52
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fC
	if bG != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1
	tP = 0
	*(*uint8)(unsafe.Add(a, uint32(fC+bG))) = uint8(tP)
	goto fO
fV:
	base.MemoryCopy(m, fC, s, bG)
	goto fW
P:
	if al == 0 {
		goto aQ
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ub&3 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = e1
aQ:
	if r == 0 {
		goto fX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	uf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fL < uf {
		goto fY
	}
	ug = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	uh = Fn12867(m, ug, r, al)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	fM = uh
fZ:
	if fM != 0 {
		Y = fM
		goto aR
	}
	bK = eY
	bL = J
	c7 = aj
	bM = 0
	bN = W
	c8 = eZ
	bO = av
	bP = j8
	bQ = K
	bR = 1
	bS = j9
	bT = bD
	aO = e0
	c9 = e1
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	ca = gB
	bY = kb
	goto l
o:
	if bC != 0 {
		goto f0
	}
	bH = 0
f1:
	m.StepsLeft = b - 1
	u = Fn12251(m, K, base.I64_extend_i32_u(bH+53))
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if u != 0 {
		goto f2
	}
f3:
	m.StepsLeft = b - 1
	lI = Fn12776(m, J, 142, u, t)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(t2) < 2 {
		goto q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	if lJ == 0 {
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(J)+300))
	if lK == 0 {
		goto q
	}
	c4 = lK
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if lJ == t3 {
		goto f5
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if lL != 0 {
		c4 = lL
		goto f4
	}
q:
	if cY == 0 {
		al = lI
		goto P
	}
	m.StepsLeft = b - 1
	t4 = Fn24556(m, cY)
	a = m.M
	b = m.StepsLeft
	c5 = t4 & 1073741823
	m.StepsLeft = b - 1
	B = Fn12251(m, K, base.I64_extend_i32_u(c5+53))
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	if B != 0 {
		goto f6
	}
f7:
	m.StepsLeft = b - 1
	t9 = Fn12776(m, J, 142, B, lI)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	al = t9
	goto P
aP:
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(tV) < 2 {
		al = t
		goto P
	}
	goto o
p:
	lH = 1
	if lH < fD {
		fD = fD - lH
		c3 = c3 + 48
		goto fP
	}
	goto o
fT:
	lG = fF + 1
	if lG != lD {
		fF = lG
		goto fQ
	}
	goto p
fS:
	if fI != 0 {
		goto fU
	}
	goto aP
f0:
	m.StepsLeft = b - 1
	tW = Fn24556(m, bC)
	a = m.M
	b = m.StepsLeft
	bH = tW & 1073741823
	goto f1
f2:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(u))) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aX
	tY = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(tY)
	tZ = 60
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(tZ)
	fJ = u + 52
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fJ
	if bH != 0 {
		goto f8
	}
f9:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fJ+bH))) = uint8(t0)
	goto f3
f8:
	base.MemoryCopy(m, fJ, bC, bH)
	goto f9
f5:
	*(*int32)(unsafe.Add(a, uint32(c4))) = u
	goto q
f6:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(B))) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aY
	t6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(B)+34)) = uint16(t6)
	t7 = 60
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(t7)
	fK = B + 52
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fK
	if c5 != 0 {
		goto ga
	}
gb:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	t8 = 0
	*(*uint8)(unsafe.Add(a, uint32(fK+c5))) = uint8(t8)
	goto f7
ga:
	base.MemoryCopy(m, fK, cY, c5)
	goto gb
aR:
	uj = *(*int32)(unsafe.Add(a, uint32(Y)))
	L = Y + uj<<4 - 8
	if bD == 0 {
		goto aS
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if 1 < uint32(uk) {
		goto aS
	}
	if cX != 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = cY
	m.StepsLeft = b - 1
	uq = Fn12414(m, K, 8517257, W+32)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	bJ = uq
r:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bJ
	us = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	ut = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if X == ut {
		goto gd
	}
	lM = 2
ge:
	lN = us&-4 | lM
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(lN)
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if uu&8 == 0 {
		goto Q
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	if lP <= 0 {
		goto Q
	}
	fR = 0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int32)(unsafe.Add(a, uint32(lO+4+fR<<2)))
	fS = uv
	fT = s
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if fU == lQ {
		goto gh
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[22]))))
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[22]))))
	if uw != ux {
		goto gi
	}
gj:
	lR = 1
	fS = fS + lR
	fT = fT + lR
	goto gg
fY:
	*(*int32)(unsafe.Add(a, uint32(r))) = fL + 1
	fN = r + fL<<4
	*(*int32)(unsafe.Add(a, uint32(fN+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(fN+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(fN+8))) = al
	Y = r
	goto aR
fX:
	uc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	ud = Fn12798(m, uc, al)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	fM = ud
	goto fZ
aS:
	if gB == 4 {
		goto gk
	}
	fZ = 0
	if s == fZ {
		f1 = fZ
		goto aT
	}
	m.StepsLeft = b - 1
	uJ = Fn24556(m, s)
	a = m.M
	b = m.StepsLeft
	f0 = uJ + 1
	mq = base.I64_extend_i32_u(f0)
	if K != 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	uM = Fn12237(m, mq)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	c6 = uM
gm:
	if c6 == 0 {
		f1 = fZ
		goto aT
	}
	if f0 != 0 {
		goto gn
	}
gp:
	f1 = c6
aT:
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	uO = lY & 65532
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uO)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f1
	lZ = 1
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(uP) < 2 {
		v = Y
		w = lZ
		goto c
	}
	uQ = lY&65276 | 256
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uQ)
	v = Y
	w = lZ
	goto c
gc:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, uint32(cX+X<<4)+12))
	if fP == fO {
		bJ = fO
		goto r
	}
	m.StepsLeft = b - 1
	ul = Fn24556(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = ul + 1
	mp = base.I64_extend_i32_u(fQ)
	if K != 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	uo = Fn12237(m, mp)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	bI = uo
gr:
	if bI == 0 {
		bJ = fO
		goto r
	}
	if fQ == 0 {
		goto gs
	}
	base.MemoryCopy(m, bI, fP, fQ)
	bJ = bI
	goto r
gq:
	m.StepsLeft = b - 1
	um = Fn12251(m, K, mp)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	bI = um
	goto gr
gs:
	bJ = bI
	goto r
gd:
	lM = 3
	goto ge
R:
	uE = lN | 512
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uE)
	v = Y
	w = 1
	goto c
Q:
	if ka == 0 {
		goto S
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ka)))
	if lT <= 0 {
		goto S
	}
	fV = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = *(*int32)(unsafe.Add(a, uint32(s2+fV<<2)))
	fW = uy
	fX = s
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if fY == lU {
		goto gv
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[22]))))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+uint32(_consts[22]))))
	if uz != uA {
		goto gw
	}
gx:
	lV = 1
	fW = fW + lV
	fX = fX + lV
	goto gu
gi:
	lS = fR + 1
	if lS != lP {
		fR = lS
		goto gf
	}
	goto Q
gh:
	if fU != 0 {
		goto gj
	}
	goto R
S:
	lX = 1
	uB = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if uB <= X {
		v = Y
		w = lX
		goto c
	}
	uC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(uC+X*12)+11)))
	if uD&4 == 0 {
		v = Y
		w = lX
		goto c
	}
	goto R
gw:
	lW = fV + 1
	if lW != lT {
		fV = lW
		goto gt
	}
	goto S
gv:
	if fY != 0 {
		goto gx
	}
	goto R
gk:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bC
	m.StepsLeft = b - 1
	uF = Fn12414(m, K, 8517423, W+16)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = uF
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	uI = uH & 65532
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uI)
	v = Y
	w = 1
	goto c
gl:
	m.StepsLeft = b - 1
	uK = Fn12251(m, K, mq)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	c6 = uK
	goto gm
gn:
	base.MemoryCopy(m, c6, s, f0)
	goto gp
es:
	*(*int32)(unsafe.Add(a, uint32(b0))) = gh
	m.StepsLeft = b - 1
	Fn12290(m, bZ, 8524514, b0)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	aw = gf
	aP = bZ
	ax = gg
	aQ = b0
	b1 = gi
	ay = gj
	b2 = gk
	b3 = gl
	b4 = gm
	b5 = gn
	az = gp
	b6 = gq
	b7 = gr
	cb = gD
	goto k
aD:
	u0 = *(*int32)(unsafe.Add(a, uint32(da)))
	l7 = 4
	l8 = da + u0<<(uint(l7)%32)
	u1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(l8-l7))) = u1
	l9 = l8 + 1
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+9)))
	u4 = u2&65532 | u3&3
	*(*uint16)(unsafe.Add(a, uint32(l9))) = uint16(u4)
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ma
	*(*int32)(unsafe.Add(a, uint32(aN))) = ma
	aw = bg
	aP = ar
	ax = da
	aQ = bh
	b1 = aJ
	ay = bi
	b2 = bj
	b3 = bk
	b4 = aK
	b5 = aL
	az = bl
	b6 = cT
	b7 = aM
	cb = b8
	goto k
eu:
	*(*int32)(unsafe.Add(a, uint32(P))) = gs + 1
	gu = P + gs<<4
	*(*int32)(unsafe.Add(a, uint32(gu+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gu+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gu+8))) = U
	da = P
	goto aD
et:
	uT = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	uU = Fn12798(m, uT, U)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	gt = uU
	goto ev
a8:
	m.StepsLeft = b - 1
	Fn12290(m, gv, 8456580, 0)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	f = aR
	g = 2
	goto b
}
func Fn14490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mR, p, mS, mT, mU, aM, mV, do, mW, mX, f7, aN, mY, dp, mZ, m0 int32
	var m1, m2, m3, dq, f8, m4, f9, ga, aO, m5, dr, m6, m7, m8, m9, na int32
	var gb, d, gc, nb, bC, gd, nc, ge, nd, gf, gg, ne, nf, ng, gh, nh int32
	var ds, gi, dt, du, dv, ni, gj, gk, dw, gl, gm, nj, nk, gn, gp, nl int32
	var nm, nn, dx, gq, no, aj, I, bD, gr, bE, np, gs, nq, nr, gt, dy int32
	var gu, dz, gv, dA, gw, dB, gx, dC, gy, dD, gz, ns, gA, nt, gB, nu int32
	var gC, dE, nv, bF, gD, nw, gE, nx, gF, gG, ny, nz, nA, nB, nC, gH int32
	var nD, gI, nE, gJ, dF, nF, bG, gK, nG, gL, nH, gM, gN, nI, nJ, nK int32
	var nL, nM, nN, aP, nO, nP, nQ, nR, nS, nT, aQ, gO, nU, dG, nV, nW int32
	var nX, nY, nZ, n0, J, c, K, Q, w, n1, n2, n3, dH, n4, L, ak int32
	var gP, gQ, dI, gR, n5, n6, n7, dJ, gS, dK, dL, gT, n8, gU, bH, n9 int32
	var oa, gV, ob, gW, oc, od, gX, gY, gZ, oe, g0, dM, of, bI, g1, og int32
	var g2, oh, g3, g4, oi, oj, ok, ol, om, on, e, oo, aR, g5, dN, g6 int32
	var ae, ad, aq, g7, g8, g9, op, oq, ha, or, os, ot, ou, ov, ow, hb int32
	var ox, oy, oz, aS, hc, dO, hd, dP, bJ, dQ, oA, dR, bK, dS, he, hf int32
	var hg, hh, hi, hj, oB, hk, hl, hm, hn, dT, ho, oC, oD, hp, hq, oE int32
	var oF, oG, hr, dU, dV, hs, oH, ht, bL, hu, dW, dX, hv, oI, hw, bM int32
	var hx, dY, dZ, hy, oJ, hz, bN, oK, hA, d0, hB, hC, oL, d1, d2, d3 int32
	var hD, oM, hE, aT, oN, aU, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, hF, pa, R, hG int32
	var bO, hH, hI, pb, d4, d5, d6, hJ, pc, hK, aV, d7, d8, d9, hL, pd int32
	var hM, aW, hN, hO, pe, pf, hP, hQ, pg, hR, ph, bP, bQ, pi, pj, pk int32
	var pl, pm, bR, hS, pn, hT, hU, hV, po, pp, pq, bS, hW, hX, hY, pr int32
	var hZ, ea, eb, ec, h0, ps, h1, aX, pt, S, pu, pv, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, h2 int32
	var pP, T, bT, ed, ee, h3, pQ, h4, aY, h5, h6, pR, bU, ef, eg, h7 int32
	var pS, h8, aZ, h9, pT, bV, bW, pU, pV, pW, pX, pY, bX, ia, pZ, ib int32
	var ic, id, p0, p1, bY, ie, ig, ih, p2, ii, bZ, p3, ij, p4, ik, p5 int32
	var il, eh, p6, b0, im, p7, in, p8, io, ip, p9, qa, qb, qc, qd, a0 int32
	var qe, g, U, qf, qg, qh, iq, qi, qj, ir, is, it, iu, iv, qk, ql int32
	var qm, qn, qo, qp, qq, qr, o, qs, qt, qu, qv, iw, ei, ej, ix, qw int32
	var iy, b1, b2, qx, qy, iz, ek, qz, iA, iB, el, em, iC, qA, iD, b3 int32
	var b4, qB, iE, qC, a1, iF, en, eo, iG, qD, iH, b5, qE, ep, iI, iJ int32
	var qF, eq, iK, er, es, iL, qG, iM, b6, b7, qH, qI, iN, et, iO, qJ int32
	var b8, qK, b9, iP, iQ, N, ca, s, iR, iS, a2, V, qL, iT, qM, qN int32
	var qO, qP, qQ, iU, qR, qS, iV, iW, iX, iY, cb, qT, cc, qU, qV, qW int32
	var eu, qX, ev, qY, ew, iZ, qZ, q0, i0, ex, i1, i2, cd, i3, q1, q2 int32
	var q3, q4, i4, q5, a3, a4, ce, q6, cf, i5, i6, W, i7, q7, q8, q9 int32
	var i8, ra, ey, rb, ez, i9, eA, a5, eB, eC, ja, rc, eD, rd, jb, eE int32
	var jc, cg, jd, eF, ch, re, je, jf, rf, rg, rh, ri, rj, jg, jh, rk int32
	var eG, ji, af, rl, rm, eH, jj, eI, eJ, eK, ci, jk, eL, eM, jl, jm int32
	var cj, a6, aa, ck, ar, jn, eN, eO, rn, ro, jo, rp, jp, jq, jr, js int32
	var jt, eP, eQ, rq, rr, ju, rs, jv, jw, jx, jy, jz, eR, eS, rt, ru int32
	var jA, rv, jB, jC, jD, jE, jF, rw, rx, jG, eT, eU, ry, rz, jH, rA int32
	var jI, jJ, jK, jL, jM, cl, cm, jN, cn, jO, jP, rB, jQ, rC, jR, rD int32
	var rE, al, rF, rG, rH, jS, rI, rJ, jT, jU, rK, rL, rM, rN, rO, rP int32
	var co, rQ, rR, rS, rT, rU, cp, jV, jW, jX, rV, jY, rW, jZ, eV, j0 int32
	var rX, rY, rZ, am, an, eW, j1, j2, r0, r1, j3, cq, r2, j4, a7, r3 int32
	var j5, eX, r4, r5, eY, r6, r7, r8, j6, j7, j8, cr, j9, r9, sa, ab int32
	var cs, sb, ka, sc, kb, kc, sd, kd, se, ct, sf, sg, sh, si, cu, ke int32
	var sj, kf, sk, kg, kh, sl, sm, cv, ki, kj, kk, sn, kl, km, so, eZ int32
	var sp, sq, kn, sr, cw, cx, ss, st, su, sv, sw, cy, ko, sx, kp, sy int32
	var kq, kr, sz, sA, cz, ks, kt, ku, sB, kv, sC, sD, sE, e0, kw, e1 int32
	var e2, kx, sF, ky, cA, sG, sH, kz, sI, kA, sJ, sK, cB, sL, kB, sM int32
	var sN, cC, kC, sO, cD, sP, sQ, sR, a8, x, e3, e4, t, y, a9, e5 int32
	var e6, e7, ba, kD, bb, sS, e8, sT, e9, bc, bd, cE, be, f, k, l int32
	var bf, q, cF, j, sU, sV, fa, kE, sW, kF, fb, fc, fd, fe, as, bg int32
	var O, P, h, i, cG, bh, sX, ff, kG, kH, kI, r, kJ, fg, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, sY, sZ, kS, fh, ao, s0, cH, kT, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, fi, k2, s1, s2, fj, s3, s4, s5, s6, s7 int32
	var s8, s9, ta, k3, tb, k4, k5, fk, k6, fl, cI, bi, k7, k8, k9, la int32
	var lb, cJ, fm, bj, bk, bl, lc, cK, cL, fn, ld, at, le, tc, td, lf int32
	var lg, lh, li, te, cM, lj, cN, lk, fo, fp, ll, lm, ln, lo, lp, lq int32
	var lr, fq, cO, ls, tf, lt, tg, cP, cQ, fr, cR, cS, au, cT, th, cU int32
	var fs, ti, lu, ft, bm, cV, lv, tj, tk, lw, tl, fu, tm, fv, fw, bn int32
	var lx, ly, lz, ac, lA, lB, z, A, v, B, C, D, E, F, G, H int32
	var cW, fx, fy, cX, cY, cZ, c0, c1, c2, c3, tn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var c4, c5, ag, c6, fz, fA, by, aG, ah, X, ai, aH, c7, c8, fB, fC int32
	var c9, da, to, aI, bz, tp, lC, lD, fD, lE, bA, tq, fE, fF, lF, tr int32
	var lG, ts, lH, fG, fH, tt, lI, lJ, lK, fI, lL, lM, lN, lO, tu, tv int32
	var tw, lP, lQ, lR, tx, db, ty, lS, tz, tA, aJ, fJ, tB, tC, dc, tD int32
	var fK, lT, lU, lV, lW, tE, fL, dd, fM, fN, fO, fP, fQ, fR, lX, fS int32
	var lY, tF, lZ, l3, l4, l5, l6, fT, l7, l8, l9, ma, mb, mc, md, me int32
	var mf, de, mg, fU, mh, fV, mi, fW, mj, fX, mk, fY, ml, fZ, mm, tG int32
	var tH, mn, tI, tJ, mo, tK, mp, tL, mq, f0, tM, df, mr, tN, ms, tO int32
	var mt, mu, tP, tQ, tR, tS, tT, Y, u, Z, ap, dg, mv, tU, tV, aK int32
	var f1, tW, tX, dh, tY, f2, mw, mx, my, mz, tZ, mA, t0, bB, di, t1 int32
	var t2, t3, t4, t5, f3, n, f4, mB, t6, t7, t8, mC, mD, mE, t9, dj int32
	var dk, ua, ub, uc, ud, ue, dl, mF, uf, mG, mH, mI, ug, uh, ui, dm int32
	var mJ, mK, mL, uj, mM, mN, mO, uk, mP, mQ, ul, um, f5, dn, f6, un int32
	var uo, up, aL int32
	var uq, ur, us int64
	_, _, _, _, _, _, _, _, _ = nR, nY, ou, qp, qO, re, sU, tp, t3
	mR = m.G0
	p = mR - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 28
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 24
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 20
	m.StepsLeft = b - 1
	mT = Fn730(m, mS, 8617482, p)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT == -1 {
		aL = p
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aM == 0 {
		goto a6
	}
	if l2 != 0 {
		goto a7
	}
	if aM < 0 {
		goto a8
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ga = 0
	if base.B2i32(f9 == ga)|base.B2i32(aM <= ga) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aO = Fn5282(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if aO == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	dr = Fn6089(m, aO, f9, aM, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if dr != 0 {
		goto a9
	}
ba:
	m.StepsLeft = b - 1
	Fn6096(m, aO)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
af:
	gb = 0
bb:
	d = gb
bc:
	if d == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 8785
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8786
	gc = *(*int32)(unsafe.Add(a, uint32(d)))
	if gc != 0 {
		goto be
	}
bf:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bC != 0 {
		goto bg
	}
bh:
	if d == 0 {
		f5 = l1
		dn = d
		f6 = p
		goto ag
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nd == 0 {
		f5 = l1
		dn = d
		f6 = p
		goto ag
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if gf == 0 {
		goto ah
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
	if gg == 0 {
		goto ah
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32, int32))(m, ne, 10782616)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
ah:
	m.StepsLeft = b - 1
	Fn6082(m, d)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+52)))
	if nh&1 != 0 {
		goto ai
	}
	ds = *(*int32)(unsafe.Add(a, uint32(gh)+16))
	gi = 8608450
	if base.B2i32(ds == gi)|0 != 0 {
		goto aj
	}
	if ds == 0 {
		goto bi
	}
	dt = ds
	du = gi
	dv = 3
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	gk = ni - gj
	if gk != 0 {
		gl = gk
		goto bk
	}
	if dv == 0 {
		goto aj
	}
	dw = 1
	if gj != 0 {
		dt = dt + dw
		du = du + dw
		dv = dv - dw
		goto bj
	}
aj:
	gl = 0
bk:
	gm = gl
bl:
	if gm != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn6078(m, d, 1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
ai:
	m.StepsLeft = b - 1
	Fn5275(m, d)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if gn == 0 {
		goto A
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	if gp == 0 {
		goto A
	}
	nl = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if nl != 0 {
		goto A
	}
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gp].(func(*base.Module, int32))(m, nm)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gq = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if no != 60 {
		goto ak
	}
	aj = dx
	I = gq
	bD = dx + 16
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if gr != 63 {
		goto bn
	}
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gH
	nD = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nD + gH
	gI = 0
	nE = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if nE&524288 != 0 {
		goto bo
	}
	gJ = 10000000
bp:
	m.StepsLeft = b - 1
	dF = Fn5278(m, d, 10768244, gI, gI, gJ)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if nG == 62 {
		goto bq
	}
br:
	if dF == 0 {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if gM == 0 {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+80))
	if gN == 0 {
		goto B
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if nI != 0 {
		goto B
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gN].(func(*base.Module, int32, int32))(m, nJ, dF)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
B:
	nL = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32))(m, dF)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn5275(m, d)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+52)))
	if nO&64 != 0 {
		aQ = aP
		goto al
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if 249 < nP-nQ {
		aQ = aP
		goto al
	}
	m.StepsLeft = b - 1
	nR = Fn6072(m, d)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = nT
al:
	gO = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if nU == 60 {
		aj = aQ
		I = gO
		bD = aQ + 16
		goto bm
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 7
	dG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+52)))
	if nV&64 != 0 {
		goto am
	}
	nW = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if 249 < nW-nX {
		goto am
	}
	m.StepsLeft = b - 1
	nY = Fn6072(m, d)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
am:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if 1 < n0 {
		f3 = l1
		n = d
		f4 = p
		goto an
	}
	J = l1
	c = d
	K = p
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if uint32(n1) <= uint32(w) {
		f3 = J
		n = c
		f4 = K
		goto an
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if n2 != 0 {
		goto ao
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if n3 != 60 {
		goto ao
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch dH - 47 {
	case 0:
		goto bt
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bu
	case 16:
		goto bv
	default:
	}
	if dH == 33 {
		goto bw
	}
bu:
	if uint32((dH|32-97)&255) <= 25 {
		goto bx
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if sD&67117056 != 0 {
		goto ap
	}
	sE = *(*int32)(unsafe.Add(a, _consts[26]))
	if sE == 0 {
		goto ap
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	kw = 8796323
	if e0 == kw {
		goto by
	}
	if e0 == 0 {
		goto bz
	}
	e1 = e0
	e2 = kw
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if kx != sF {
		goto bB
	}
	ky = 1
	if kx != 0 {
		e1 = e1 + ky
		e2 = e2 + ky
		goto bA
	}
	cA = 1
C:
	if cA != 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	Fn5274(m, c, 8564689)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	if kz == 0 {
		goto D
	}
	sI = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if sI != 0 {
		goto D
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	if kA == 0 {
		goto D
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kA].(func(*base.Module, int32, int32, int32))(m, sJ, 8925605, 1)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
D:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sL = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = sL + kB
	sM = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	*(*int32)(unsafe.Add(a, uint32(cB)+32)) = sM + kB
	Y = J
	u = c
	Z = K
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if dg&64 != 0 {
		bB = ap
		di = dg
		goto E
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if mv-tU < 501 {
		bB = ap
		di = dg
		goto E
	}
	tV = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if 499 < tV-mv {
		bB = ap
		di = dg
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if f1 == 0 {
		goto aq
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dh = tW - tX
	if uint32(dh) < 81 {
		goto aq
	}
	tY = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	f2 = Fn5179(m, tY, dh-80)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto bE
	}
	mz = dh
bF:
	tZ = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	Fn5191(m, tZ, aK, mz)
	a = m.M
	b = m.StepsLeft
aq:
	mA = *(*int32)(unsafe.Add(a, uint32(u)+36))
	t0 = *(*int32)(unsafe.Add(a, uint32(mA)+52))
	bB = mA
	di = t0
E:
	if di&64 != 0 {
		goto ar
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if 249 < t1-t2 {
		goto ar
	}
	m.StepsLeft = b - 1
	t3 = Fn6072(m, u)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
ar:
	t5 = *(*int32)(unsafe.Add(a, uint32(u)+212))
	if t5 < 2 {
		J = Y
		c = u
		K = Z
		goto bs
	}
	f3 = Y
	n = u
	f4 = Z
an:
	mB = *(*int32)(unsafe.Add(a, uint32(n)+36))
	t6 = *(*int32)(unsafe.Add(a, uint32(mB)+16))
	t7 = *(*int32)(unsafe.Add(a, uint32(mB)+20))
	if uint32(t7) <= uint32(t6) {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn6073(m, n, 1)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(n)))
	if mP == 0 {
		goto as
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+52))
	if mQ == 0 {
		goto as
	}
	ul = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[mQ].(func(*base.Module, int32))(m, ul)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
as:
	f5 = f3
	dn = n
	f6 = f4
ag:
	un = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	m.StepsLeft = b - 1
	Fn6096(m, dn)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14470(m, l0+16, f5, un)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	aL = f6
l:
	m.G0 = aL + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
a6:
	m.StepsLeft = b - 1
	Fn705(m, 1)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	aL = p
	goto l
a7:
	do = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	mW = Fn24556(m, do)
	a = m.M
	b = m.StepsLeft
	if mW != aM {
		goto bI
	}
	f7 = 0
	if do == f7 {
		dq = f7
		goto at
	}
	m.StepsLeft = b - 1
	aN = Fn5282(m)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if aN != 0 {
		goto bJ
	}
bK:
	dq = 0
at:
	d = dq
	goto bc
bI:
	m.StepsLeft = b - 1
	Fn700(m, 1, 8501036, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	aL = p
	goto l
bJ:
	m.StepsLeft = b - 1
	dp = Fn6085(m, aN, do)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if dp != 0 {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	Fn6096(m, aN)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	m0 = Fn6107(m, aN, dp)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if 0 <= m0 {
		dq = aN
		goto at
	}
	m.StepsLeft = b - 1
	Fn6084(m, dp)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto bM
a8:
	f8 = 0
	m.StepsLeft = b - 1
	Fn24281(m, f8, 2, 8645579, f8)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aL = p
	goto l
a9:
	m.StepsLeft = b - 1
	m7 = Fn6107(m, aO, dr)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if 0 <= m7 {
		gb = aO
		goto bb
	}
	m.StepsLeft = b - 1
	Fn6084(m, dr)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto ba
bd:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aL = p
	goto l
be:
	*(*int32)(unsafe.Add(a, uint32(gc)+88)) = 8786
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nb)+84)) = 8785
	goto bf
bg:
	if d == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = bC & 74000869
	gd = bC & 256
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = base.B2i32(int32(uint32(gd)>>8) == 0)
	if gd != 0 {
		goto bO
	}
bP:
	if bC&524288 == 0 {
		goto au
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if ge == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn5555(m, ge, 0)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
bN:
	goto bh
bO:
	nc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nc)+72)) = 2862
	goto bP
bi:
	gm = -1
	goto bl
bn:
	if gr != 33 {
		goto ak
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if bE != 45 {
		goto av
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if np != 45 {
		goto av
	}
	gs = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gs
	nq = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nq + gs
	m.StepsLeft = b - 1
	Fn5280(m, d)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto m
av:
	if uint32(bE-97) < 26 {
		goto bQ
	}
	gt = bE
bR:
	if gt != 68 {
		goto j
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if uint32(dy-97) < 26 {
		goto bS
	}
	gu = dy
bT:
	if gu != 79 {
		goto j
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32(dz-97) < 26 {
		goto bU
	}
	gv = dz
bV:
	if gv != 67 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if uint32(dA-97) < 26 {
		goto bW
	}
	gw = dA
bX:
	if gw != 84 {
		goto j
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	if uint32(dB-97) < 26 {
		goto bY
	}
	gx = dB
bZ:
	if gx != 89 {
		goto j
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if uint32(dC-97) < 26 {
		goto b0
	}
	gy = dC
b1:
	if gy != 80 {
		goto j
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if uint32(dD-97) < 26 {
		goto b2
	}
	gz = dD
b3:
	if gz != 69 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5279(m, d)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 4
	goto m
j:
	gA = 2
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gA
	nt = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nt + gA
	gB = 0
	nu = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if nu&524288 != 0 {
		goto b4
	}
	gC = 10000000
b5:
	m.StepsLeft = b - 1
	dE = Fn5278(m, d, 10768244, gB, gB, gC)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if nw == 62 {
		goto b6
	}
b7:
	if dE == 0 {
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if gF == 0 {
		goto F
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+80))
	if gG == 0 {
		goto F
	}
	ny = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if ny != 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gG].(func(*base.Module, int32, int32))(m, nz, dE)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
F:
	nB = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, dE)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto m
bQ:
	gt = bE & 95
	goto bR
bS:
	gu = dy & 95
	goto bT
bU:
	gv = dz & 95
	goto bV
bW:
	gw = dA & 95
	goto bX
bY:
	gx = dB & 95
	goto bZ
b0:
	gy = dC & 95
	goto b1
b2:
	gz = dD & 95
	goto b3
b4:
	gC = 1000000000
	goto b5
b6:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = gD + gE
	nx = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = nx + gE
	goto b7
bo:
	gJ = 1000000000
	goto bp
bq:
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = gK + gL
	nH = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	*(*int32)(unsafe.Add(a, uint32(bG)+32)) = nH + gL
	goto br
bw:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32(de-97) < 26 {
		goto b8
	}
	mg = de
b9:
	if mg != 68 {
		goto k
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if uint32(fU-97) < 26 {
		goto ca
	}
	mh = fU
cb:
	if mh != 79 {
		goto k
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if uint32(fV-97) < 26 {
		goto cc
	}
	mi = fV
cd:
	if mi != 67 {
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if uint32(fW-97) < 26 {
		goto ce
	}
	mj = fW
cf:
	if mj != 84 {
		goto k
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if uint32(fX-97) < 26 {
		goto cg
	}
	mk = fX
ch:
	if mk != 89 {
		goto k
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if uint32(fY-97) < 26 {
		goto ci
	}
	ml = fY
cj:
	if ml != 80 {
		goto k
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if uint32(fZ-97) < 26 {
		goto ck
	}
	mm = fZ
cl:
	if mm != 69 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5279(m, c)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
ao:
	sN = m.G0
	cC = sN - 16
	m.G0 = cC
	kC = *(*int32)(unsafe.Add(a, uint32(c)+472))
	sO = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if sO <= 1 {
		goto cm
	}
	mb = J
	mc = c
	md = cC
	me = K
	mf = kC
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = mf
	m.G0 = md + 16
	Y = mb
	u = mc
	Z = me
	goto f
bv:
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + ij
	p4 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = p4 + ij
	ik = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if p5&524288 != 0 {
		goto co
	}
	il = 10000000
cp:
	m.StepsLeft = b - 1
	eh = Fn5278(m, c, 10768244, ik, ik, il)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	im = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if p7 == 62 {
		goto cq
	}
cr:
	if eh == 0 {
		Y = J
		u = c
		Z = K
		goto f
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	if io == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(io)+80))
	if ip == 0 {
		goto G
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if p9 != 0 {
		goto G
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ip].(func(*base.Module, int32, int32))(m, qa, eh)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
G:
	qc = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qc].(func(*base.Module, int32))(m, eh)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
bt:
	n4 = m.G0
	L = n4 - 48
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gP = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gQ = 2
	dI = gP + gQ
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = dI
	gR = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = gR + gQ
	n5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if uint32(n5) <= uint32(dI) {
		goto cs
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if gX == 62 {
		goto ct
	}
	if 26 <= uint32((gX|32-97)&255) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn5272(m, L+40, c, 0)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5275(m, c)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g5 = aR + 16
	dN = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if uint32(g6) <= uint32(dN) {
		dP = aR
		bJ = dN
		dQ = g5
		goto aw
	}
	ae = aR
	ad = dN
	aq = g5
	g7 = g6
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	g9 = g8 - 47
	if g9 != 0 {
		goto cw
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if op == 62 {
		hk = ae
		hl = ad
		hm = aq
		goto ax
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if oq == -1 {
		dP = ae
		bJ = ad
		dQ = aq
		goto aw
	}
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ad + ha
	or = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = or + ha
ay:
	m.StepsLeft = b - 1
	Fn5275(m, c)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hc = aS + 16
	dO = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if uint32(dO) < uint32(hd) {
		ae = aS
		ad = dO
		aq = hc
		g7 = hd
		goto cv
	}
	dP = aS
	bJ = dO
	dQ = hc
aw:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dR = dP
	bK = bJ
	dS = dQ
	he = oA
cx:
	hf = he - 47
	if hf == 0 {
		goto cy
	}
	if hf != 15 {
		goto b
	}
	hg = dR
	hh = bK
	hi = dS
cz:
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hh + hj
	dT = hg
	ho = hj
cA:
	oC = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	*(*int32)(unsafe.Add(a, uint32(dT)+32)) = oC + ho
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if oD&4 != 0 {
		goto cB
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if oG <= 0 {
		goto az
	}
	hr = 8619981
	if e == hr {
		goto cC
	}
	if e == 0 {
		goto cD
	}
	dU = e
	dV = hr
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hs != oH {
		goto cF
	}
	ht = 1
	if hs != 0 {
		dU = dU + ht
		dV = dV + ht
		goto cE
	}
	bL = 1
H:
	if bL != 0 {
		goto aA
	}
	hu = 8407072
	if e == hu {
		goto cG
	}
	if e == 0 {
		goto cH
	}
	dW = e
	dX = hu
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if hv != oI {
		goto cJ
	}
	hw = 1
	if hv != 0 {
		dW = dW + hw
		dX = dX + hw
		goto cI
	}
	bM = 1
I:
	if bM != 0 {
		goto aA
	}
	hx = 8796323
	if e == hx {
		goto cK
	}
	if e == 0 {
		goto cL
	}
	dY = e
	dZ = hx
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if hy != oJ {
		goto cN
	}
	hz = 1
	if hy != 0 {
		dY = dY + hz
		dZ = dZ + hz
		goto cM
	}
	bN = 1
J:
	if bN == 0 {
		goto az
	}
aA:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = oK - 1
b:
	m.G0 = L + 48
	Y = J
	u = c
	Z = K
	goto f
cs:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if n6&67117056 != 0 {
		goto aB
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if n7 == 0 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	gS = 8796323
	if dJ == gS {
		goto cO
	}
	if dJ == 0 {
		goto cP
	}
	dK = dJ
	dL = gS
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if gT != n8 {
		goto cR
	}
	gU = 1
	if gT != 0 {
		dK = dK + gU
		dL = dL + gU
		goto cQ
	}
	bH = 1
K:
	if bH != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	Fn5274(m, c, 8564689)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
aB:
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if gV == 0 {
		goto b
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if ob != 0 {
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+68))
	if gW == 0 {
		goto b
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[gW].(func(*base.Module, int32, int32, int32))(m, oc, 8974062, 2)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto b
cO:
	bH = 1
	goto K
cP:
	bH = 0
	goto K
cR:
	bH = 0
	goto K
cS:
	m.StepsLeft = b - 1
	Fn5273(m, c, 8564689)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto cT
ct:
	gY = 3
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = gR + gY
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = gP + gY
	goto b
cu:
	gZ = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if oe&524288 != 0 {
		goto cU
	}
	g0 = 10000000
cV:
	m.StepsLeft = b - 1
	dM = Fn5278(m, c, 10768244, gZ, gZ, g0)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	if og == 62 {
		goto cW
	}
cX:
	if dM == 0 {
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g3 == 0 {
		goto L
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+80))
	if g4 == 0 {
		goto L
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if oi != 0 {
		goto L
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[g4].(func(*base.Module, int32, int32))(m, oj, dM)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
L:
	ol = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ol].(func(*base.Module, int32))(m, dM)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto b
cU:
	g0 = 1000000000
	goto cV
cW:
	g2 = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = g1 + g2
	oh = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	*(*int32)(unsafe.Add(a, uint32(bI)+32)) = oh + g2
	goto cX
ax:
	hn = 2
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl + hn
	dT = hk
	ho = hn
	goto cA
cy:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if oB != 62 {
		goto b
	}
	hk = dR
	hl = bK
	hm = dS
	goto ax
cY:
	os = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if os == -1 {
		dR = ae
		bK = ad
		dS = aq
		he = g8
		goto cx
	}
	if 249 < g7-ad {
		goto aC
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if ot&64 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	ou = Fn6072(m, c)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
aC:
	m.StepsLeft = b - 1
	Fn5276(m, L+40, c, L+36)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if hb == 0 {
		goto ay
	}
	ox = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ox].(func(*base.Module, int32))(m, hb)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	goto ay
cw:
	if g9 != 15 {
		goto cY
	}
	hg = ae
	hh = ad
	hi = aq
	goto cz
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if hp == 0 {
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+60))
	if hq == 0 {
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[hq].(func(*base.Module, int32, int32))(m, oE, e)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto b
az:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d0 = hA<<2 - 4
	hB = hA + 1
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = hB - 1
	if hC <= 0 {
		goto c0
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d1 = *(*int32)(unsafe.Add(a, uint32(oL+d0)))
	if e == d1 {
		goto c1
	}
	if e == 0 {
		goto c2
	}
	if d1 == 0 {
		goto c3
	}
	d2 = e
	d3 = d1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if hD != oM {
		goto c5
	}
	hE = 1
	if hD != 0 {
		d2 = d2 + hE
		d3 = d3 + hE
		goto c4
	}
	aT = 1
r:
	if aT == 0 {
		d0 = d0 - 4
		hB = hC
		goto cZ
	}
	oN = m.G0
	aU = oN - 16
	m.G0 = aU
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if oO&4 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	oP = Fn5081(m, 8417824, e)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	oR = Fn5081(m, 8741477, e)
	a = m.M
	b = m.StepsLeft
	if oR != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	oT = Fn5081(m, 8639382, e)
	a = m.M
	b = m.StepsLeft
	if oT != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	oV = Fn5081(m, 8528820, e)
	a = m.M
	b = m.StepsLeft
	if oV != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	oX = Fn5081(m, 8796322, e)
	a = m.M
	b = m.StepsLeft
	if oX != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	oZ = Fn5081(m, 8406720, e)
	a = m.M
	b = m.StepsLeft
	if oZ != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	o1 = Fn5081(m, 8435973, e)
	a = m.M
	b = m.StepsLeft
	if o1 != 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	o3 = Fn5081(m, 8710598, e)
	a = m.M
	b = m.StepsLeft
	if o3 != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	o5 = Fn5081(m, 8796323, e)
	a = m.M
	b = m.StepsLeft
	if o5 != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	o7 = Fn5081(m, 8407072, e)
	a = m.M
	b = m.StepsLeft
	if o7 != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	o9 = Fn5081(m, 8619981, e)
	a = m.M
	b = m.StepsLeft
	if o9 != 0 {
		goto dg
	}
	hF = 10767992
dh:
	pa = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	R = pa
d:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bO = hG<<2 - 4
	hH = hG + 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = hH - 1
	if hI <= 0 {
		goto s
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d4 = *(*int32)(unsafe.Add(a, uint32(pb+bO)))
	if e == d4 {
		goto dj
	}
	if e == 0 {
		goto dk
	}
	if d4 == 0 {
		goto dl
	}
	d5 = e
	d6 = d4
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if hJ != pc {
		goto dn
	}
	hK = 1
	if hJ != 0 {
		d5 = d5 + hK
		d6 = d6 + hK
		goto dm
	}
	aV = 1
t:
	if aV != 0 {
		goto do
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+196))
	S = *(*int32)(unsafe.Add(a, uint32(pt+bO)))
	m.StepsLeft = b - 1
	pu = Fn5081(m, 8417824, S)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	pw = Fn5081(m, 8741477, S)
	a = m.M
	b = m.StepsLeft
	if pw != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	py = Fn5081(m, 8639382, S)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	pA = Fn5081(m, 8528820, S)
	a = m.M
	b = m.StepsLeft
	if pA != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	pC = Fn5081(m, 8796322, S)
	a = m.M
	b = m.StepsLeft
	if pC != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	pE = Fn5081(m, 8406720, S)
	a = m.M
	b = m.StepsLeft
	if pE != 0 {
		goto du
	}
	m.StepsLeft = b - 1
	pG = Fn5081(m, 8435973, S)
	a = m.M
	b = m.StepsLeft
	if pG != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	pI = Fn5081(m, 8710598, S)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	pK = Fn5081(m, 8796323, S)
	a = m.M
	b = m.StepsLeft
	if pK != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	pM = Fn5081(m, 8407072, S)
	a = m.M
	b = m.StepsLeft
	if pM != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	pO = Fn5081(m, 8619981, S)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		goto dz
	}
	h2 = 10767992
dA:
	pP = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	T = pP
e:
	if T <= R {
		bO = bO - 4
		hH = hI
		goto di
	}
s:
	m.G0 = aU + 16
	bT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bT == 0 {
		goto b
	}
	if bT == e {
		goto dB
	}
	if bT == 0 {
		goto dC
	}
	if e == 0 {
		goto dD
	}
	ed = bT
	ee = e
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if h3 != pQ {
		goto dF
	}
	h4 = 1
	if h3 != 0 {
		ed = ed + h4
		ee = ee + h4
		goto dE
	}
	aY = 1
u:
	if aY == 0 {
		goto dG
	}
dH:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bU == 0 {
		goto b
	}
	if bU == e {
		goto dI
	}
	if bU == 0 {
		goto dJ
	}
	if e == 0 {
		goto dK
	}
	ef = bU
	eg = e
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if h7 != pS {
		goto dM
	}
	h8 = 1
	if h7 != 0 {
		ef = ef + h8
		eg = eg + h8
		goto dL
	}
	aZ = 1
v:
	if aZ == 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h9 == 0 {
		goto M
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if pT == 0 {
		goto M
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(bV))) = h9
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pU = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(bW)+36))
	pW = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	pX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = pV + pW - pX
	m.StepsLeft = b - 1
	Fn6100(m, c, bV)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if bX <= 0 {
		goto M
	}
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bX - ia
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if bX != ia {
		goto dN
	}
	ib = 0
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = ib
M:
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic == 0 {
		goto aD
	}
	id = *(*int32)(unsafe.Add(a, uint32(ic)+60))
	if id == 0 {
		goto aD
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[id].(func(*base.Module, int32, int32))(m, p0, e)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bY <= 0 {
		goto b
	}
	ie = 1
	ig = bY - ie
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bY != ie {
		goto dP
	}
	ii = 0
dQ:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ii
	*(*int32)(unsafe.Add(a, uint32(ih+ig<<2))) = 0
	goto b
cC:
	bL = 1
	goto H
cD:
	bL = 0
	goto H
cF:
	bL = 0
	goto H
cG:
	bM = 1
	goto I
cH:
	bM = 0
	goto I
cJ:
	bM = 0
	goto I
cK:
	bN = 1
	goto J
cL:
	bN = 0
	goto J
cN:
	bN = 0
	goto J
c0:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = e
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 76, 2, e, bZ, bZ, bZ, 9048448, L+16)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto b
c1:
	aT = 1
	goto r
c2:
	aT = 0
	goto r
c3:
	aT = 0
	goto r
c5:
	aT = 0
	goto r
c6:
	oQ = *(*int32)(unsafe.Add(a, _consts[27]))
	R = oQ
	goto d
c7:
	oS = *(*int32)(unsafe.Add(a, _consts[28]))
	R = oS
	goto d
c8:
	oU = *(*int32)(unsafe.Add(a, _consts[29]))
	R = oU
	goto d
c9:
	oW = *(*int32)(unsafe.Add(a, _consts[30]))
	R = oW
	goto d
da:
	oY = *(*int32)(unsafe.Add(a, _consts[31]))
	R = oY
	goto d
db:
	o0 = *(*int32)(unsafe.Add(a, _consts[32]))
	R = o0
	goto d
dc:
	o2 = *(*int32)(unsafe.Add(a, _consts[33]))
	R = o2
	goto d
dd:
	o4 = *(*int32)(unsafe.Add(a, _consts[34]))
	R = o4
	goto d
de:
	o6 = *(*int32)(unsafe.Add(a, _consts[35]))
	R = o6
	goto d
df:
	o8 = *(*int32)(unsafe.Add(a, _consts[36]))
	R = o8
	goto d
dg:
	hF = 10767984
	goto dh
dj:
	aV = 1
	goto t
dk:
	aV = 0
	goto t
dl:
	aV = 0
	goto t
dn:
	aV = 0
	goto t
do:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e == d7 {
		goto dR
	}
	if e == 0 {
		goto dS
	}
	if d7 == 0 {
		goto dT
	}
	d8 = e
	d9 = d7
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hL != pd {
		goto dV
	}
	hM = 1
	if hL != 0 {
		d8 = d8 + hM
		d9 = d9 + hM
		goto dU
	}
	aW = 1
w:
	if aW != 0 {
		goto s
	}
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if hN == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	hO = Fn24532(m, hN, 10736784, 100, 40, 2863)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if hO == 0 {
		goto N
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+5)))
	if pf != 3 {
		goto N
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(aU))) = e
	hQ = 0
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 76, 2, e, hP, hQ, hQ, 9046922, aU)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
N:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hR == 0 {
		goto O
	}
	ph = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ph == 0 {
		goto O
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(bP))) = hR
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pi = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(bQ)+36))
	pk = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = pj + pk - pl
	m.StepsLeft = b - 1
	Fn6100(m, c, bP)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if bR <= 0 {
		goto O
	}
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bR - hS
	pn = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if bR != hS {
		goto dX
	}
	hT = 0
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = hT
O:
	hU = *(*int32)(unsafe.Add(a, uint32(c)))
	if hU == 0 {
		goto aE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+60))
	if hV == 0 {
		goto aE
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	m.T0[hV].(func(*base.Module, int32, int32))(m, po, pp)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < bS {
		goto dZ
	}
d0:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e == ea {
		goto d1
	}
	if e == 0 {
		goto d2
	}
	if ea == 0 {
		goto d3
	}
	eb = e
	ec = ea
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if h0 != ps {
		goto d5
	}
	h1 = 1
	if h0 != 0 {
		eb = eb + h1
		ec = ec + h1
		goto d4
	}
	aX = 1
x:
	if aX == 0 {
		goto dW
	}
	goto s
dR:
	aW = 1
	goto w
dS:
	aW = 0
	goto w
dT:
	aW = 0
	goto w
dV:
	aW = 0
	goto w
dX:
	hT = pn + bR*20 - 40
	goto dY
dZ:
	hW = 1
	hX = bS - hW
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bS != hW {
		goto d6
	}
	hZ = 0
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = hZ
	*(*int32)(unsafe.Add(a, uint32(hY+hX<<2))) = 0
	goto d0
d6:
	pr = *(*int32)(unsafe.Add(a, uint32(hY+bS<<2-8)))
	hZ = pr
	goto d7
d1:
	aX = 1
	goto x
d2:
	aX = 0
	goto x
d3:
	aX = 0
	goto x
d5:
	aX = 0
	goto x
dp:
	pv = *(*int32)(unsafe.Add(a, _consts[27]))
	T = pv
	goto e
dq:
	px = *(*int32)(unsafe.Add(a, _consts[28]))
	T = px
	goto e
dr:
	pz = *(*int32)(unsafe.Add(a, _consts[29]))
	T = pz
	goto e
ds:
	pB = *(*int32)(unsafe.Add(a, _consts[30]))
	T = pB
	goto e
dt:
	pD = *(*int32)(unsafe.Add(a, _consts[31]))
	T = pD
	goto e
du:
	pF = *(*int32)(unsafe.Add(a, _consts[32]))
	T = pF
	goto e
dv:
	pH = *(*int32)(unsafe.Add(a, _consts[33]))
	T = pH
	goto e
dw:
	pJ = *(*int32)(unsafe.Add(a, _consts[34]))
	T = pJ
	goto e
dx:
	pL = *(*int32)(unsafe.Add(a, _consts[35]))
	T = pL
	goto e
dy:
	pN = *(*int32)(unsafe.Add(a, _consts[36]))
	T = pN
	goto e
dz:
	h2 = 10767984
	goto dA
dB:
	aY = 1
	goto u
dC:
	aY = 0
	goto u
dD:
	aY = 0
	goto u
dF:
	aY = 0
	goto u
dG:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	h6 = 0
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 76, 2, e, h5, h6, h6, 9046922, L)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	goto dH
dI:
	aZ = 1
	goto v
dJ:
	aZ = 0
	goto v
dK:
	aZ = 0
	goto v
dM:
	aZ = 0
	goto v
dN:
	ib = pZ + bX*20 - 40
	goto dO
dP:
	p2 = *(*int32)(unsafe.Add(a, uint32(ih+bY<<2-8)))
	ii = p2
	goto dQ
co:
	il = 1000000000
	goto cp
cq:
	in = 1
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = im + in
	p8 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	*(*int32)(unsafe.Add(a, uint32(b0)+32)) = p8 + in
	goto cr
bx:
	a0 = 0
	qe = m.G0
	g = qe - 112
	m.G0 = g
	if c == a0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U == 0 {
		goto g
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if qf == 0 {
		goto d8
	}
	qh = *(*int32)(unsafe.Add(a, uint32(U)+28))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+16))
	qi = *(*int32)(unsafe.Add(a, uint32(U)+36))
	qj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ir = iq
	is = qh
	it = iq + qi - qj
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 0
	iu = 1
	iv = ir + iu
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = iv
	qk = *(*int32)(unsafe.Add(a, uint32(U)+32))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = qk + iu
	ql = *(*int32)(unsafe.Add(a, uint32(c)+304))
	qm = *(*int32)(unsafe.Add(a, uint32(c)+300))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+52)))
	if qn&64 != 0 {
		goto aF
	}
	qo = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if 249 < qo-iv {
		goto aF
	}
	m.StepsLeft = b - 1
	qp = Fn6072(m, c)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
aF:
	m.StepsLeft = b - 1
	Fn5272(m, g+72, c, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if o == 0 {
		goto y
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if qs&4 != 0 {
		b8 = a0
		goto P
	}
	m.StepsLeft = b - 1
	Fn5273(m, c, o)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5274(m, c, o)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < qv {
		goto ea
	}
	iA = a0
eb:
	iB = 8796323
	if o == iB {
		goto ec
	}
	if o == 0 {
		goto ed
	}
	el = o
	em = iB
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if iC != qA {
		goto ef
	}
	iD = 1
	if iC != 0 {
		el = el + iD
		em = em + iD
		goto ee
	}
	b3 = 1
Q:
	if b3 == 0 {
		a1 = iA
		goto aG
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 800, 2, o, b4, b4, b4, 9051725, g+32)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	iE = 1
	qC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qC + iE
	a1 = iE
aG:
	iF = 8407072
	if o == iF {
		goto eg
	}
	if o == 0 {
		goto eh
	}
	en = o
	eo = iF
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if iG != qD {
		goto ej
	}
	iH = 1
	if iG != 0 {
		en = en + iH
		eo = eo + iH
		goto ei
	}
	b5 = 1
R:
	if b5 == 0 {
		b8 = a1
		goto P
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if qE <= 0 {
		b8 = a1
		goto P
	}
	ep = a0
	iI = 0
	iJ = a1
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(qF+ep)))
	iK = 8407072
	if eq == iK {
		goto el
	}
	if eq == 0 {
		goto em
	}
	er = eq
	es = iK
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if iL != qG {
		goto eo
	}
	iM = 1
	if iL != 0 {
		er = er + iM
		es = es + iM
		goto en
	}
	b6 = 1
S:
	if b6 != 0 {
		goto ep
	}
	et = iJ
eq:
	iO = iI + 1
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if iO < qJ {
		ep = ep + 4
		iI = iO
		iJ = et
		goto ek
	}
	b8 = et
P:
	m.StepsLeft = b - 1
	Fn5275(m, c)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iP = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if uint32(iQ) <= uint32(iP) {
		goto y
	}
	N = 0
	ca = b9
	s = qm
	iR = b9 + 16
	iS = iQ
	a2 = iP
	V = ql
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	iT = qL - 47
	if iT != 0 {
		goto es
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	if q3 == 62 {
		goto z
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if 1 < q4 {
		goto z
	}
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = a2 + i4
	q5 = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	*(*int32)(unsafe.Add(a, uint32(ca)+32)) = q5 + i4
	a3 = N
	a4 = s
	ce = V
T:
	m.StepsLeft = b - 1
	Fn5275(m, c)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if uint32(i5) < uint32(i6) {
		N = a3
		ca = cf
		s = a4
		iR = cf + 16
		iS = i6
		a2 = i5
		V = ce
		goto er
	}
	am = a3
	an = a4
n:
	if base.B2i32(an == 0)|base.B2i32(am < 2) != 0 {
		goto y
	}
	eW = an + 4
	j1 = 1
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if j2 != 0 {
		goto eu
	}
ev:
	j3 = j1 + 2
	if j3 < am {
		eW = eW + 8
		j1 = j3
		goto et
	}
y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if cq == 0 {
		goto g
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if r2 == 0 {
		goto U
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if j4 < a7 {
		goto ew
	}
	if a7 <= 0 {
		goto ex
	}
	if 107374182 < uint32(a7) {
		goto ey
	}
	j5 = 1
	eX = int32(uint32(a7+j5)>>(uint(j5)%32)) + a7
ez:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	r5 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	eY = m.T0[r5].(func(*base.Module, int32, int32) int32)(m, r4, eX*20)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if eY == 0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = eY
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	j6 = eY
	j7 = r8
eB:
	j8 = 20
	cr = j6 + j7*j8
	*(*int64)(unsafe.Add(a, uint32(cr)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = j9 + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = r9 + j9*j8
U:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ka = sb - 47
	if ka != 0 {
		goto eC
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1)))
	if sc != 62 {
		goto g
	}
	kb = 2
	kc = cs + kb
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = kc
	sd = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = sd + kb
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if kd == 0 {
		goto V
	}
	se = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if se == 0 {
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+448))
	sf = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = sf
	*(*int32)(unsafe.Add(a, uint32(ct))) = kd
	sg = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	sh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = sg + kc - sh
	m.StepsLeft = b - 1
	Fn6100(m, c, ct)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if cu <= 0 {
		goto V
	}
	ke = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = cu - ke
	sj = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if cu != ke {
		goto eD
	}
	kf = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = kf
V:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if sk&4 != 0 {
		goto W
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if kg == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+60))
	if kh == 0 {
		goto W
	}
	sl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kh].(func(*base.Module, int32, int32))(m, sl, cq)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cv <= 0 {
		goto g
	}
	ki = 1
	kj = cv - ki
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cv != ki {
		goto eF
	}
	kl = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = kl
	*(*int32)(unsafe.Add(a, uint32(kk+kj<<2))) = 0
g:
	m.G0 = g + 112
	Y = J
	u = c
	Z = K
	goto f
d8:
	qg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ir = qg
	is = a0
	it = 0
	goto d9
ea:
	iw = 8619981
	if o == iw {
		goto eH
	}
	if o == 0 {
		goto eI
	}
	ei = o
	ej = iw
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if ix != qw {
		goto eK
	}
	iy = 1
	if ix != 0 {
		ei = ei + iy
		ej = ej + iy
		goto eJ
	}
	b1 = 1
X:
	if b1 != 0 {
		goto eL
	}
	ek = 0
eM:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if qz == 1 {
		a1 = ek
		goto aG
	}
	iA = ek
	goto eb
eH:
	b1 = 1
	goto X
eI:
	b1 = 0
	goto X
eK:
	b1 = 0
	goto X
eL:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = o
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 800, 2, o, b2, b2, b2, 9051684, g+48)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qy + iz
	ek = iz
	goto eM
ec:
	b3 = 1
	goto Q
ed:
	b3 = 0
	goto Q
ef:
	b3 = 0
	goto Q
eg:
	b5 = 1
	goto R
eh:
	b5 = 0
	goto R
ej:
	b5 = 0
	goto R
el:
	b6 = 1
	goto S
em:
	b6 = 0
	goto S
eo:
	b6 = 0
	goto S
ep:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 800, 2, o, b7, b7, b7, 9051643, g+16)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qI + iN
	et = iN
	goto eq
eN:
	if N < 3 {
		goto eO
	}
	W = 4
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = 1
	if uint32(int32(uint32(W)>>(uint(i7)%32))) < uint32(int32(uint32(N)>>1)) {
		W = W << (uint(i7) % 32)
		goto eP
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if uint32(W) <= uint32(q7) {
		goto eQ
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	i8 = W << 2
	ra = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	ey = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, q9, i8)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ey == 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = ey
	ez = i8
	i9 = ey
eS:
	if ez != 0 {
		goto eT
	}
eU:
	eA = 0
	a5 = eA
	eB = eA
	eC = eA
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+492))
	rc = *(*int32)(unsafe.Add(a, uint32(c)+340))
	eD = 2
	rd = *(*int32)(unsafe.Add(a, uint32(rc+eB<<(uint(eD)%32))))
	jb = (rd | -2147483648) & (W - 1)
	eE = s + eC<<(uint(eD)%32)
	jc = *(*int32)(unsafe.Add(a, uint32(eE)))
	cg = ja + jb<<(uint(eD)%32)
	jd = jb
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eF < 0 {
		goto eX
	}
	ch = jd + 1
	re = base.B2i32(uint32(ch) < uint32(W))
	if uint32(ch) < uint32(W) {
		goto eY
	}
	je = 0
eZ:
	if uint32(ch) < uint32(W) {
		goto e0
	}
	jf = ja
e1:
	rf = *(*int32)(unsafe.Add(a, uint32(c)+300))
	rg = *(*int32)(unsafe.Add(a, uint32(rf+eF<<2)))
	if jc != rg {
		cg = jf
		jd = je
		goto eW
	}
	if eF == 2147483647 {
		goto aH
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	ri = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ri].(func(*base.Module, int32))(m, rh)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	eG = a5
e2:
	ji = eC + 2
	if ji < N {
		a5 = eG
		eB = eB + 1
		eC = ji
		goto eV
	}
	af = eG
e3:
	if af <= 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(s+af<<2))) = 0
	rl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(rl)+52)))
	if rm&1 != 0 {
		goto i
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if base.B2i32(eH == 0)|base.B2i32(eH != jj) != 0 {
		eL = eH
		eM = jj
		goto aI
	}
	eI = o + 1
	eJ = 8811264
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if ci == 0 {
		eL = ci
		eM = eK
		goto aI
	}
	jk = 1
	if ci == eK {
		eI = eI + jk
		eJ = eJ + jk
		goto e4
	}
	eL = ci
	eM = eK
aI:
	if eL-eM != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(s)))
	if jl == 0 {
		goto i
	}
	jm = 0
	cj = s + 8
	a6 = jm
	aa = jl
	ck = jm
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cj-4)))
	if ar == 0 {
		cl = a6
		cm = ck
		goto aJ
	}
	jn = 8417629
	if aa != jn {
		goto e6
	}
e7:
	jr = 0
e8:
	js = jr
e9:
	if js != 0 {
		goto aK
	}
	jt = 8695086
	if ar != jt {
		goto fa
	}
fb:
	jx = 0
fc:
	jy = jx
fd:
	if jy != 0 {
		goto aK
	}
	cl = a6
	cm = 1
aJ:
	jN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jN != 0 {
		cj = cj + 8
		a6 = cl
		aa = jN
		ck = cm
		goto e5
	}
	cn = cl
	jO = cm
fe:
	jP = 0
	if base.B2i32(jO == jP)|base.B2i32(cn == jP) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	rB = Fn5195(m, cn, g+72)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	rC = *(*int32)(unsafe.Add(a, uint32(g)+76))
	m.StepsLeft = b - 1
	jR = Fn5077(m, cn+jQ, rC-jQ)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if jR != 0 {
		al = jR
		goto aL
	}
	m.StepsLeft = b - 1
	Fn6065(m, c)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
i:
	if b8 != 0 {
		goto ff
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if rU&4 == 0 {
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cp <= 0 {
		goto aM
	}
	jV = 1
	jW = cp - jV
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cp != jV {
		goto fg
	}
	jY = 0
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = jY
	*(*int32)(unsafe.Add(a, uint32(jX+jW<<2))) = 0
aM:
	m.StepsLeft = b - 1
	Fn5277(m, c, o)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if jZ == 0 {
		goto fi
	}
	eV = *(*int32)(unsafe.Add(a, uint32(jZ)+56))
	if eV == 0 {
		goto fj
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 0 {
		goto fk
	}
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32, int32))(m, j0, o, 0)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	goto y
z:
	goto eN
es:
	if iT == 15 {
		goto z
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if 2 <= qM {
		goto z
	}
	if 249 < iS-a2 {
		goto aN
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	if qN&64 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	qO = Fn6072(m, c)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
aN:
	m.StepsLeft = b - 1
	Fn5276(m, g+72, c, g+68)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if iU != 0 {
		goto fl
	}
	ew = s
fm:
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if iZ == 0 {
		a3 = N
		a4 = ew
		ce = V
		goto T
	}
	qZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qZ].(func(*base.Module, int32))(m, iZ)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	a3 = N
	a4 = ew
	ce = V
	goto T
aO:
	cd = 2
	i3 = ex + N<<(uint(cd)%32)
	*(*int32)(unsafe.Add(a, uint32(i3))) = iU
	q1 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(i3+4))) = q1
	q2 = base.I32_div_s(N, cd)
	*(*int32)(unsafe.Add(a, uint32(i1+q2<<(uint(cd)%32)))) = qR
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 0
	a3 = N + cd
	a4 = ex
	ce = i2
	goto T
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = eu
	i0 = cb << 1
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = i0
	ex = cc
	i1 = eu
	i2 = i0
	goto aO
fl:
	qR = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if N+4 <= V {
		goto fo
	}
	if V <= 0 {
		goto fp
	}
	if 99999999 < uint32(V) {
		ev = s
		goto aP
	}
	iV = 100000000
	iW = 1
	iX = int32(uint32(V+iW) >> (uint(iW) % 32))
	if uint32(iV-iX) < uint32(V) {
		goto fq
	}
	iY = iX + V
fr:
	cb = iY
fs:
	qT = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	cc = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, s, cb<<3)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if cc == 0 {
		ev = s
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = cc
	qV = *(*int32)(unsafe.Add(a, uint32(c)+340))
	qW = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	eu = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, qV, cb<<2)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	if eu != 0 {
		goto fn
	}
	ev = cc
aP:
	m.StepsLeft = b - 1
	Fn6065(m, c)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	ew = ev
	goto fm
fo:
	qS = *(*int32)(unsafe.Add(a, uint32(c)+340))
	ex = s
	i1 = qS
	i2 = V
	goto aO
fp:
	cb = 11
	goto fs
fq:
	iY = iV
	goto fr
eR:
	m.StepsLeft = b - 1
	Fn6065(m, c)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	am = N
	an = s
	goto n
eO:
	af = N
	goto e3
eQ:
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	ez = W << 2
	i9 = q8
	goto eS
eT:
	base.MemoryFill(m, i9, int32(255), ez)
	goto eU
aH:
	jg = 2
	jh = s + a5<<(uint(jg)%32)
	*(*int32)(unsafe.Add(a, uint32(jh))) = jc
	rk = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	*(*int32)(unsafe.Add(a, uint32(jh+4))) = rk
	eG = a5 + jg
	goto e2
eX:
	*(*int32)(unsafe.Add(a, uint32(cg))) = a5
	goto aH
eY:
	je = ch
	goto eZ
e0:
	jf = cg + 4
	goto e1
aL:
	rF = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(rF)
	uq = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = uq
	rG = *(*int32)(unsafe.Add(a, uint32(c)+512))
	rH = *(*int32)(unsafe.Add(a, uint32(c)+516))
	m.StepsLeft = b - 1
	jS = Fn5291(m, al, 5, rG, rH, g+108)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	if jS != 0 {
		goto ft
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if jT == 0 {
		goto aQ
	}
	jU = 8
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = jU
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = jU
	m.StepsLeft = b - 1
	rK = Fn5294(m, jT, g+99, g+88, g+72, g+92, 1)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	Fn5297(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if rK != 0 {
		goto Y
	}
	rO = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if rO != 8 {
		goto Y
	}
	rP = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if rP != 8 {
		goto Y
	}
	ur = *(*int64)(unsafe.Add(a, uint32(g)+72))
	us = *(*int64)(unsafe.Add(a, uint32(g)+99))
	if ur == us {
		goto aQ
	}
Y:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	m.StepsLeft = b - 1
	Fn6067(m, c, 5, 32, 2, al, co, co, co, 8709549, g)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
fu:
	rR = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[rR].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto i
aK:
	jz = 8455024
	if aa != jz {
		goto fv
	}
fw:
	jD = 0
fx:
	jE = jD
fy:
	if jE == 0 {
		goto fz
	}
	jG = 8440183
	if aa != jG {
		goto fA
	}
fB:
	jK = 0
fC:
	jL = jK
fD:
	if jL != 0 {
		goto fE
	}
	jM = ar
fF:
	cl = jM
	cm = ck
	goto aJ
e6:
	if aa == 0 {
		goto fG
	}
	eN = aa
	eO = jn
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn)+uint32(_consts[41]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+uint32(_consts[41]))))
	jp = ro - rp
	if jp != 0 {
		jr = jp
		goto e8
	}
	jq = 1
	if jo != 0 {
		eN = eN + jq
		eO = eO + jq
		goto fH
	}
	goto e7
fG:
	js = -1
	goto e9
fa:
	if ar == 0 {
		goto fI
	}
	eP = ar
	eQ = jt
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[41]))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[41]))))
	jv = rr - rs
	if jv != 0 {
		jx = jv
		goto fc
	}
	jw = 1
	if ju != 0 {
		eP = eP + jw
		eQ = eQ + jw
		goto fJ
	}
	goto fb
fI:
	jy = -1
	goto fd
fv:
	if aa == 0 {
		goto fK
	}
	eR = aa
	eS = jz
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[41]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[41]))))
	jB = ru - rv
	if jB != 0 {
		jD = jB
		goto fx
	}
	jC = 1
	if jA != 0 {
		eR = eR + jC
		eS = eS + jC
		goto fL
	}
	goto fw
fK:
	jE = -1
	goto fy
fz:
	m.StepsLeft = b - 1
	jF = Fn5078(m, ar)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if jF != 0 {
		al = jF
		goto aL
	}
	m.StepsLeft = b - 1
	Fn6065(m, c)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	cn = a6
	jO = ck
	goto fe
fA:
	if aa == 0 {
		goto fM
	}
	eT = aa
	eU = jG
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+uint32(_consts[41]))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[41]))))
	jI = rz - rA
	if jI != 0 {
		jK = jI
		goto fC
	}
	jJ = 1
	if jH != 0 {
		eT = eT + jJ
		eU = eU + jJ
		goto fN
	}
	goto fB
fM:
	jL = -1
	goto fD
fE:
	jM = a6
	goto fF
aQ:
	m.StepsLeft = b - 1
	Fn6083(m, c, al)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto i
ft:
	m.StepsLeft = b - 1
	Fn6070(m, c, jS, al)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto fu
ff:
	am = af
	an = s
	goto n
fg:
	rV = *(*int32)(unsafe.Add(a, uint32(jX+cp<<2-8)))
	jY = rV
	goto fh
fi:
	am = af
	an = s
	goto n
fj:
	am = af
	an = s
	goto n
fk:
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32, int32))(m, j0, o, s)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	am = af
	an = s
	goto n
eu:
	r0 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[r0].(func(*base.Module, int32))(m, j2)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto ev
ey:
	m.StepsLeft = b - 1
	Fn6065(m, c)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto U
ew:
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	j6 = r3
	j7 = j4
	goto eB
ex:
	eX = 5
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn6065(m, c)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto U
fO:
	km = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cs + km
	so = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = so + km
	m.StepsLeft = b - 1
	eZ = Fn24532(m, cq, 10736784, 100, 40, 2863)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	if eZ != 0 {
		goto fP
	}
fQ:
	goto g
eC:
	if ka == 15 {
		goto fO
	}
	goto g
eD:
	kf = sj + cu*20 - 40
	goto eE
eF:
	sn = *(*int32)(unsafe.Add(a, uint32(kk+cv<<2-8)))
	kl = sn
	goto eG
fP:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+7)))
	if sq == 0 {
		sC = *(*int32)(unsafe.Add(a, uint32(eZ)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+472)) = sC
		goto fQ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if kn == 0 {
		goto Z
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if sr == 0 {
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(cw))) = kn
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ss = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	su = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	sv = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = st + su - sv
	m.StepsLeft = b - 1
	Fn6100(m, c, cw)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if cy <= 0 {
		goto Z
	}
	ko = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = cy - ko
	sx = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if cy != ko {
		goto fR
	}
	kp = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = kp
Z:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if sy&4 != 0 {
		goto aa
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	if kq == 0 {
		goto aa
	}
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+60))
	if kr == 0 {
		goto aa
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kr].(func(*base.Module, int32, int32))(m, sz, cq)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cz <= 0 {
		goto g
	}
	ks = 1
	kt = cz - ks
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cz != ks {
		goto fT
	}
	kv = 0
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = kv
	*(*int32)(unsafe.Add(a, uint32(ku+kt<<2))) = 0
	goto g
fR:
	kp = sx + cy*20 - 40
	goto fS
fT:
	sB = *(*int32)(unsafe.Add(a, uint32(ku+cz<<2-8)))
	kv = sB
	goto fU
by:
	cA = 1
	goto C
bz:
	cA = 0
	goto C
bB:
	cA = 0
	goto C
bC:
	m.StepsLeft = b - 1
	Fn5273(m, c, 8564689)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto bD
cm:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sP = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	sQ = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	sR = *(*int32)(unsafe.Add(a, uint32(cD)+32))
	a8 = J
	x = c
	e3 = 0
	e4 = kC
	t = cC
	y = cD
	a9 = K
	e5 = sR
	e6 = sP & 64
	e7 = sQ
	ba = cC + 13
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = kD
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kD
	bb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	sS = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if 1 < sS {
		goto fW
	}
	sT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	e9 = 0
	bc = bb
	bd = sT - bb
	cE = bb
	be = e9
	f = e4
	k = e9
	l = e9
	bf = e5
	q = 9076941
	cF = e6
	j = e7
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 < uint32(bd) {
		goto fY
	}
	if cF != 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bc
	m.StepsLeft = b - 1
	sU = Fn6072(m, x)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kE = cE - bc + fa
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = kE
	sW = *(*int32)(unsafe.Add(a, uint32(y)+20))
	kF = sW - fa
	fb = fa
	fc = kF
	fd = kE
	fe = base.B2i32(bd == kF)
f0:
	if fc != 0 {
		goto f1
	}
	av = fb
	aw = 0
	ax = 1
	ay = fd
	az = f
	aA = k
	aB = l
	aC = bf
	aD = q
	aE = fe
	aF = j
o:
	c4 = a8
	c5 = av
	ag = x
	c6 = e3
	fz = aw
	fA = ax
	by = ay
	aG = az
	ah = aA
	X = t
	ai = y
	aH = aB
	c7 = a9
	c8 = aC
	fB = aD
	fC = aE
	c9 = aF
	da = ba
aR:
	if aH <= 0 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aH
	if ah&-32 == 128 {
		goto f3
	}
	if base.B2i32(ah <= 0)|base.B2i32(1114111 < uint32(ah))|base.B2i32(ah&2147481600 == 55296) != 0 {
		bz = 65533
		goto f4
	}
	aI = ah
f5:
	if aI < 128 {
		goto f6
	}
	if uint32(aI) < 2048 {
		goto f7
	}
	bz = aI
f4:
	tp = base.B2i32(uint32(bz) < 65536)
	if uint32(bz) < 65536 {
		goto f8
	}
	lC = 240
f9:
	if uint32(bz) < 65536 {
		goto ga
	}
	lD = 18
gb:
	fD = bz
	lE = lC
	bA = lD
gc:
	tq = int32(uint32(fD)>>(uint(bA)%32)) | lE
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(tq)
	fE = 6
	fF = 1
	lF = 255
	tr = base.I32_div_u_s((bA-fF)&lF, fE)
	lG = 2
	ts = base.I32_div_u_s((bA-lG)&lF+fF, fE)
	lH = ts + fF
	fG = bA - fE
	fH = da
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = int32(uint32(fD)>>(uint(fG)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(tt)
	lI = 1
	lJ = lH - lI
	if lJ != 0 {
		lH = lJ
		fG = fG - 6
		fH = fH + lI
		goto gd
	}
	lK = tr + lG
ge:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = lK
	fI = c5 - aH
	lL = aH
	lM = X + 12
gf:
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if uint32(by) < uint32(fI) {
		goto gg
	}
	lP = lL
	lQ = lN
gh:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lQ + lP
	lR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 0 < lR {
		goto gi
	}
gj:
	db = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(db)+52)))
	if ty&64 != 0 {
		goto p
	}
	lS = *(*int32)(unsafe.Add(a, uint32(db)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if lS-tz < 501 {
		goto p
	}
	tA = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if 499 < tA-lS {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fJ == 0 {
		goto p
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	dc = tB - tC
	if uint32(dc) < 81 {
		goto p
	}
	tD = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	fK = Fn5179(m, tD, dc-80)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto gk
	}
	lW = dc
gl:
	tE = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	Fn5191(m, tE, aJ, lW)
	a = m.M
	b = m.StepsLeft
p:
	if fA != 0 {
		goto gm
	}
	fL = c4
	dd = ag
	fM = c6
	fN = aG
	fO = X
	fP = ai
	fQ = c7
	fR = c8
	lX = fC
	fS = c9
	lY = da
gn:
	tF = *(*int32)(unsafe.Add(a, uint32(dd)+212))
	if tF < 2 {
		a8 = fL
		x = dd
		e3 = fM
		e4 = fN
		t = fO
		y = fP
		a9 = fQ
		e5 = fR
		e6 = lX
		e7 = fS
		ba = lY
		goto fV
	}
	lZ = fL
	l3 = dd
	l4 = fM
	l5 = fN
	l6 = fO
	fT = fP
	l7 = fQ
	l8 = fR
	l9 = fS
gp:
	*(*int32)(unsafe.Add(a, uint32(fT)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(fT)+28)) = l9
	if l4 != 0 {
		goto gq
	}
	ma = l5
gr:
	mb = lZ
	mc = l3
	md = l6
	me = l7
	mf = ma
	goto cn
gm:
	lZ = c4
	l3 = ag
	l4 = c6
	l5 = aG
	l6 = X
	fT = ai
	l7 = c7
	l8 = c8
	l9 = c9
	goto gp
q:
	av = bo
	aw = bp
	ax = 0
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	aE = bw
	aF = bx
	goto o
fW:
	e8 = 0
	bo = bb
	bp = e8
	bq = bb
	br = e4
	bs = e8
	bt = e8
	bu = e5
	bv = 9076941
	bw = e6
	bx = e7
	goto q
gs:
	bo = cW
	bp = 0
	bq = O
	br = cX
	bs = cY
	bt = cZ
	bu = c0
	bv = c1
	bw = c2
	bx = c3
	goto q
aS:
	if be == 0 {
		goto gt
	}
	kJ = bf + 1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	kK = fg - 48
	if 10 <= uint32(kK&255) {
		goto gu
	}
	kM = kK
gv:
	kN = kM + be*k
	if 1114112 <= kN {
		goto gw
	}
	kO = kN
gx:
	kP = 1
	z = as
	A = bg
	v = kP
	B = be
	C = f
	D = kO
	E = l + kP
	F = kJ
	G = q
	H = j
c:
	cW = z + v
	fx = A - v
	fy = B
	cX = C
	cY = D
	cZ = E
	c0 = F
	c1 = G
	c2 = P
	c3 = H
aT:
	tn = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if tn < 2 {
		bc = cW
		bd = fx
		cE = O
		be = fy
		f = cX
		k = cY
		l = cZ
		bf = c0
		q = c1
		cF = c2
		j = c3
		goto fX
	}
	goto gs
fY:
	as = bc
	bg = bd
	O = cE
	P = cF
	goto aS
fZ:
	fb = bc
	fc = bd
	fd = cE
	fe = cF
	goto f0
f1:
	as = fb
	bg = fc
	O = fd
	P = fe
	goto aS
aU:
	z = h
	A = i
	v = lA
	B = 0
	C = lB
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
gy:
	bm = 1
	switch f {
	case 0:
		c4 = a8
		c5 = h
		ag = x
		c6 = bm
		fz = f
		fA = bm
		by = O
		aG = f
		ah = k
		X = t
		ai = y
		aH = l
		c7 = a9
		c8 = r
		fB = q
		fC = P
		c9 = j
		da = ba
		goto aR
	default:
	case 3:
		z = h
		A = i
		v = bm
		B = 0
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	if i == 1 {
		ac = f
		goto h
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(f != 4)|base.B2i32(cV != 33) == 0 {
		goto gz
	}
	tl = base.B2i32(cV == 47)
	if cV == 47 {
		goto gA
	}
	fu = 1
gB:
	if base.B2i32(tl|base.B2i32(f == 5) == 0)|base.B2i32(uint32(i) <= uint32(fu)) != 0 {
		ac = f
		goto h
	}
	tm = *(*int32)(unsafe.Add(a, uint32(x)+184))
	fv = fu
	fw = tm
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(fv+h))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if lx == 0 {
		goto gD
	}
	if lx != bn|32 {
		ac = f
		goto h
	}
	ly = 1
	lz = fv + ly
	if uint32(lz) < uint32(i) {
		fv = lz
		fw = fw + ly
		goto gC
	}
	ac = f
h:
	lA = bm
	lB = ac
	goto aU
aV:
	z = h
	A = i
	v = 1
	B = 0
	C = f
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
aW:
	k6 = 1
	fl = h + k6
	cI = i - k6
	bi = 0
	if uint32(cI) < 2 {
		cU = bi
		goto ab
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if 25 < uint32(k7|32-97) {
		cU = bi
		goto ab
	}
	k8 = k7 & 63 * 3
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[42]))))
	if k9 == 0 {
		cU = bi
		goto ab
	}
	la = 1
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(k8)+uint32(_consts[43]))))
	cJ = lb
	fm = lb + k9
	bj = la
	bk = bi
	bl = bi
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = 1
	cK = int32(uint32(fm-cJ)>>(uint(lc)%32)) + cJ
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<(uint(lc)%32))+uint32(_consts[44]))))
	fn = cL + 10742992
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[45]))))
	at = ld & 63
	le = fl + bj
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[46]))))
	lf = tc - td
	if lf != 0 {
		cM = lf
		goto aX
	}
	lg = cL + 10742994
	lh = le + 1
	if uint32(cI) < uint32(at) {
		goto gF
	}
	m.StepsLeft = b - 1
	te = Fn24558(m, lh, lg, at-1)
	a = m.M
	b = m.StepsLeft
	cM = te
aX:
	if cM < 0 {
		goto gG
	}
	if cM != 0 {
		goto gH
	}
	lj = 0
	cN = at + bj
	lk = base.B2i32(uint32(cI) <= uint32(cN))
	if lk == lj {
		goto gI
	}
	fp = lj
gJ:
	ll = fp
	lm = base.B2i32(uint32(fp-58) < 4294967286)
gK:
	ln = base.I32_extend8_s(ld)
	lo = base.B2i32(ll == 59)
	if lo == 0 {
		goto gL
	}
gM:
	lp = at + fn + 1
	lq = lp
	lr = 2
	fq = lp
	cO = lo + cN
gN:
	if ln&64 == 0 {
		au = fq
		cT = cO
		goto ac
	}
	ls = lr + fq
	if lm|lk != 0 {
		au = ls
		cT = cO
		goto ac
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	lt = cK + tf
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(at+fn)+2)))
	cP = lt
	cQ = lt + tg
	fr = cN
	cR = ls
	cS = cO
aY:
	if uint32(cP) < uint32(cQ) {
		cJ = cP
		fm = cQ
		bj = fr
		bk = cR
		bl = cS
		goto gE
	}
	au = cR
	cT = cS
ac:
	if au == 0 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = cT
	th = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = th
	cU = au + 1
ab:
	fs = cU
gP:
	if fs != 0 {
		goto gQ
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ft
	z = h
	A = i
	v = ao
	B = ft
	C = f
	D = k
	E = l
	F = r
	G = ft
	H = j
	goto c
gR:
	fk = 1
	z = h
	A = i
	v = fk
	B = 0
	C = f
	D = k
	E = l
	F = fk
	G = q
	H = j + fk
	goto c
aZ:
	if 0 <= base.I32_extend8_s(bh) {
		goto aV
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+52)))
	if s2&1 == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	k3 = Fn5285(m, x, h, i)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	k4 = 0
	if k4 < k3 {
		z = h
		A = i
		v = k3
		B = k4
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 3
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k5
	av = h
	aw = k5
	ax = 0
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = 8388638
	aE = P
	aF = j
	goto o
gT:
	if bh == 60 {
		goto gy
	}
	goto aZ
gU:
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fi
	k2 = 0
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if s1 == 10 {
		av = h
		aw = fi
		ax = k2
		ay = O
		az = f
		aA = k
		aB = l
		aC = r
		aD = q
		aE = P
		aF = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	av = h
	aw = fi
	ax = k2
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = 9076890
	aE = P
	aF = j
	goto o
gV:
	kY = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kY
	kZ = 0
	if f != 0 {
		goto gW
	}
	k0 = kZ
gX:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k0
	if f != 0 {
		goto gY
	}
	k1 = 9076941
gZ:
	av = h
	aw = kY
	ax = kZ
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = k1
	aE = P
	aF = j
	goto o
g0:
	ao = 1
	if uint32(ao) < uint32(f) {
		goto g1
	}
	if i != 1 {
		goto g2
	}
	goto aW
g3:
	if uint32(f-7) < 4294967294 {
		goto aV
	}
	kR = 1
	if i == kR {
		fh = f
		goto a0
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(i == 2)|base.B2i32(sY != 45) != 0 {
		fh = f
		goto a0
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if sZ == 62 {
		goto g4
	}
	kS = f
g5:
	fh = kS
a0:
	lA = kR
	lB = fh
	goto aU
gt:
	h = as
	i = bg
	cG = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	sX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>3)&28)+uint32(_consts[47])))
	if int32(uint32(sX)>>(uint(bh)%32))&1 != 0 {
		goto g7
	}
	ff = 1
	kG = i - ff
	if kG != 0 {
		h = h + ff
		i = kG
		cG = cG + ff
		goto g6
	}
	kH = 0
	cW = as + bg
	fx = kH
	fy = kH
	cX = f
	cY = k
	cZ = l
	c0 = bg + bf
	c1 = q
	c2 = P
	c3 = j
	goto aT
g7:
	if P|base.B2i32(65 <= uint32(i)) == 0 {
		goto g8
	}
	r = cG + 1
	switch bh {
	case 0:
		goto gV
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44:
		goto aZ
	case 10:
		goto gR
	case 13:
		goto gU
	case 38:
		goto g0
	case 45:
		goto g3
	default:
		goto gT
	}
g8:
	kI = 0
	cW = h
	fx = i
	fy = kI
	cX = f
	cY = k
	cZ = l
	c0 = cG
	c1 = q
	c2 = kI
	c3 = j
	goto aT
a1:
	kQ = base.B2i32(fg == 59)
	bo = kQ + as
	bp = 0
	bq = O
	br = f
	bs = k
	bt = l + kQ
	bu = kJ
	bv = q
	bw = P
	bx = j
	goto q
gu:
	if be != 16 {
		goto a1
	}
	kL = fg | 32
	if 5 < uint32(kL-97) {
		goto a1
	}
	kM = kL - 87
	goto gv
gw:
	kO = 1114112
	goto gx
g4:
	kS = 4
	goto g5
g1:
	z = h
	A = i
	v = ao
	B = 0
	C = f
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
g2:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if s0 != 35 {
		goto aW
	}
	cH = 0
	if i == 2 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if kT&223 == 88 {
		goto g9
	}
	if 9 < uint32((kT-48)&255) {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kX = 2
	z = h
	A = i
	v = kX
	B = 10
	C = f
	D = 0
	E = kX
	F = r
	G = q
	H = j
	goto c
g9:
	if uint32(i) < 4 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	kV = 255
	if base.B2i32(10 <= uint32((kU-48)&kV))&base.B2i32(5 < uint32((kU|32-97)&kV)) != 0 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kW = 3
	z = h
	A = i
	v = kW
	B = 16
	C = f
	D = 0
	E = kW
	F = r
	G = q
	H = j
	goto c
gW:
	k0 = 3
	goto gX
gY:
	k1 = 8388638
	goto gZ
gS:
	if uint32(O) < uint32(h) {
		goto ha
	}
	m.StepsLeft = b - 1
	fj = Fn5287(m, x)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	if fj == 0 {
		goto hb
	}
	m.StepsLeft = b - 1
	Fn6081(m, x, fj)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[s6].(func(*base.Module, int32))(m, fj)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
hc:
	s8 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = s8 | 1
	s9 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+52))
	fL = a8
	dd = x
	fM = e3
	fN = f
	fO = t
	fP = y
	fQ = a9
	fR = r
	lX = ta & 64
	fS = j
	lY = ba
	goto gn
ha:
	bo = h
	bp = 0
	bq = O
	br = f
	bs = k
	bt = l
	bu = r
	bv = q
	bw = P
	bx = j
	goto q
hb:
	m.StepsLeft = b - 1
	Fn6078(m, x, 31)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto hc
gF:
	m.StepsLeft = b - 1
	li = Fn24558(m, lh, lg, cI-la)
	a = m.M
	b = m.StepsLeft
	if li != 0 {
		cM = li
		goto aX
	}
	au = bk
	cT = bl
	goto ac
gG:
	cP = cJ
	cQ = cK
	fr = bj
	cR = bk
	cS = bl
	goto aY
gH:
	cP = cK + 1
	cQ = fm
	fr = bj
	cR = bk
	cS = bl
	goto aY
gI:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fl+cN))))
	if uint32(fo|32-97) < 26 {
		ll = fo
		lm = 0
		goto gK
	}
	fp = fo
	goto gJ
hd:
	lq = at + fn + 1
	lr = 0
	fq = bk
	cO = bl
	goto gN
gL:
	if 0 <= ln {
		goto hd
	}
	goto gM
gO:
	fs = 0
	goto gP
gQ:
	ti = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lu = ti + 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = lu
	bo = h
	bp = lu
	bq = O
	br = f
	bs = k
	bt = l
	bu = r
	bv = fs
	bw = P
	bx = j
	goto q
gz:
	lv = 4
	if i == 2 {
		ac = lv
		goto h
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if base.B2i32(tj != 45)|base.B2i32(uint32(i) < 4) != 0 {
		ac = lv
		goto h
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if tk == 45 {
		goto he
	}
	lw = 4
hf:
	ac = lw
	goto h
he:
	lw = 5
	goto hf
gA:
	fu = 2
	goto gB
gD:
	switch bn - 47 {
	case 0, 15:
		goto a2
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto hg
	default:
	}
	if bn == 32 {
		goto a2
	}
hg:
	if base.B2i32(bn == 11)|base.B2i32(4 < uint32((bn-9)&255)) != 0 {
		ac = f
		goto h
	}
a2:
	if base.B2i32(cV == 47)|base.B2i32(f != 5) == 0 {
		goto hh
	}
	if f != 6 {
		goto hi
	}
	ac = 5
	goto h
hh:
	ac = 6
	goto h
hi:
	c4 = a8
	c5 = h
	ag = x
	c6 = 1
	fz = 0
	fA = bm
	by = O
	aG = f
	ah = k
	X = t
	ai = y
	aH = l
	c7 = a9
	c8 = r
	fB = q
	fC = P
	c9 = j
	da = ba
	goto aR
f2:
	fI = c5
	lL = fz
	lM = fB
	goto gf
f7:
	fD = aI
	lE = 192
	bA = 6
	goto gc
f6:
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(aI)
	lK = 1
	goto ge
f3:
	to = int32(*(*int16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[48]))))
	aI = to
	goto f5
f8:
	lC = 224
	goto f9
ga:
	lD = 12
	goto gb
gg:
	lO = fI - by
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lN + lO
	m.StepsLeft = b - 1
	Fn5288(m, ag, by, lO, aG)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	tv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	lP = tv
	lQ = tw
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn5288(m, ag, lM, lR, aG)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	goto gj
gk:
	lT = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	lU = lT + fK
	if uint32(lU) < uint32(lT) {
		goto hj
	}
	lV = lU
hk:
	*(*int32)(unsafe.Add(a, uint32(aJ)+36)) = lV
	lW = dc - fK
	goto gl
hj:
	lV = -1
	goto hk
gq:
	ma = 0
	goto gr
k:
	if de != 45 {
		goto a3
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if tH != 45 {
		goto a3
	}
	mn = 4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + mn
	tI = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = tI + mn
	m.StepsLeft = b - 1
	Fn5280(m, c)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
b8:
	mg = de & 95
	goto b9
ca:
	mh = fU & 95
	goto cb
cc:
	mi = fV & 95
	goto cd
ce:
	mj = fW & 95
	goto cf
cg:
	mk = fX & 95
	goto ch
ci:
	ml = fY & 95
	goto cj
ck:
	mm = fZ & 95
	goto cl
a3:
	mo = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + mo
	tK = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = tK + mo
	mp = 0
	tL = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if tL&524288 != 0 {
		goto hl
	}
	mq = 10000000
hm:
	m.StepsLeft = b - 1
	f0 = Fn5278(m, c, 10768244, mp, mp, mq)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mr = *(*int32)(unsafe.Add(a, uint32(df)+16))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if tN == 62 {
		goto hn
	}
ho:
	if f0 == 0 {
		Y = J
		u = c
		Z = K
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	if mt == 0 {
		goto ad
	}
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+80))
	if mu == 0 {
		goto ad
	}
	tP = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if tP != 0 {
		goto ad
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[mu].(func(*base.Module, int32, int32))(m, tQ, f0)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
ad:
	tS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[tS].(func(*base.Module, int32))(m, f0)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
hl:
	mq = 1000000000
	goto hm
hn:
	ms = 1
	*(*int32)(unsafe.Add(a, uint32(df)+16)) = mr + ms
	tO = *(*int32)(unsafe.Add(a, uint32(df)+32))
	*(*int32)(unsafe.Add(a, uint32(df)+32)) = tO + ms
	goto ho
bE:
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	mx = mw + f2
	if uint32(mx) < uint32(mw) {
		goto hp
	}
	my = mx
hq:
	*(*int32)(unsafe.Add(a, uint32(aK)+36)) = my
	mz = dh - f2
	goto bF
hp:
	my = -1
	goto hq
bG:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+363)))
	if t8&4 != 0 {
		goto a4
	}
	mC = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if mC <= 0 {
		goto a4
	}
	mD = mC + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if mE == 0 {
		goto ae
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if t9 == 0 {
		goto ae
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)+448))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mE
	dk = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ua = *(*int32)(unsafe.Add(a, uint32(dk)+28))
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(dk)+36))
	uc = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = ub + uc - ud
	m.StepsLeft = b - 1
	Fn6100(m, n, dj)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)+452))
	if dl <= 0 {
		goto ae
	}
	mF = 1
	*(*int32)(unsafe.Add(a, uint32(n)+452)) = dl - mF
	uf = *(*int32)(unsafe.Add(a, uint32(n)+460))
	if dl != mF {
		goto hs
	}
	mG = 0
ht:
	*(*int32)(unsafe.Add(a, uint32(n)+448)) = mG
ae:
	mH = *(*int32)(unsafe.Add(a, uint32(n)))
	if mH == 0 {
		goto a5
	}
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+60))
	if mI == 0 {
		goto a5
	}
	ug = *(*int32)(unsafe.Add(a, uint32(n)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(n)+184))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32, int32))(m, ug, uh)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
a5:
	dm = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if 0 < dm {
		goto hu
	}
hv:
	mN = 1
	mO = mD - mN
	if uint32(mN) < uint32(mO) {
		mD = mO
		goto hr
	}
a4:
	goto bH
hs:
	mG = uf + dl*20 - 40
	goto ht
hu:
	mJ = 1
	mK = dm - mJ
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(n)+196))
	if dm != mJ {
		goto hw
	}
	mM = 0
hx:
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = mM
	*(*int32)(unsafe.Add(a, uint32(mL+mK<<2))) = 0
	goto hv
hw:
	uj = *(*int32)(unsafe.Add(a, uint32(mL+dm<<2-8)))
	mM = uj
	goto hx
}
func Fn16090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nw, aJ, nx, a8, dB, ny, nz, a9, dC, nA, hp, nB, aK, hq, nC int32
	var bQ, nD, nE, nF, w, nG, aq, nH, dD, hr, dE, h, nI, nJ, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var dF, n2, p, bR, bS, hs, dG, n3, dH, ht, dI, dJ, n4, hu, n5, hv int32
	var ba, dK, B, dL, dM, C, hw, bT, bb, dN, hx, dO, dP, hy, n6, hz int32
	var hA, hB, bc, Q, n7, n8, bd, R, bU, dQ, bV, hC, dR, hD, dS, hE int32
	var dT, hF, dU, hG, hH, hI, hJ, be, bf, ae, n9, oa, S, bg, bW, dV int32
	var bX, hK, dW, hL, dX, hM, dY, hN, dZ, hO, hP, hQ, hR, bh, ar, bi int32
	var ob, hS, hT, hU, d0, d1, hV, hW, bY, oc, od, hX, d2, hY, d3, d4 int32
	var d5, bZ, hZ, d6, d7, d8, bj, h0, oe, h1, h2, of, h3, og, oh, oi int32
	var oj, d9, h4, h5, ok, h6, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var b0, ek, b1, el, em, en, eo, ep, eq, er, es, ol, l, x, D, h7 int32
	var h8, h9, d, i, ia, c, et, y, ib, ic, id, ie, ig, ih, ii, b2 int32
	var om, ij, on, b3, oo, op, oq, or, f, T, ik, il, b4, os, ot, eu int32
	var ev, ou, ew, ov, b5, b6, ow, ox, oy, oz, b7, b8, bk, im, in, io int32
	var E, F, ip, b9, ca, iq, cb, ir, cc, is, cd, it, ex, ce, cf, cg int32
	var ch, ci, iu, iv, iw, ix, iy, oA, oB, ey, oC, oD, iz, oE, oF, oG int32
	var ez, eA, oH, iA, iB, oI, oJ, oK, oL, eB, eC, oM, oN, oO, eD, iC int32
	var iD, cj, eE, iE, ck, G, oP, s, cl, iF, iG, oQ, oR, bl, iH, iI int32
	var iJ, oS, cm, aL, eF, iK, cn, oT, iL, iM, oU, iN, iO, oV, oW, oX int32
	var oY, oZ, o0, iP, o1, n, o2, o3, o, o4, o5, eG, iQ, iR, co, t int32
	var bm, j, iS, as, z, bn, bo, eH, iT, eI, iU, iV, iW, iX, iY, bp int32
	var iZ, cp, at, i0, bq, U, i1, V, eJ, cq, eK, i2, eL, cr, o6, cs int32
	var aM, eM, eN, eO, eP, ct, cu, i3, eQ, o7, eR, i4, eS, eT, o8, i5 int32
	var o9, i6, br, eU, cv, cw, i7, eV, pa, eW, i8, eX, eY, pb, i9, pc int32
	var ja, bs, eZ, cx, cy, jb, e0, pd, e1, jc, e2, e3, pe, jd, pf, je int32
	var bt, e4, af, jf, e5, jg, e6, e7, e8, cz, jh, e9, fa, fb, ji, fc int32
	var fd, fe, cA, jj, ff, fg, fh, jk, fi, fj, fk, cB, jl, fl, fm, jm int32
	var bu, jn, jo, jp, pg, ph, pi, pj, jq, cC, fn, jr, js, jt, ju, fo int32
	var jv, jw, jx, jy, fp, jz, jA, jB, jC, jD, fq, jE, ag, au, ah, bv int32
	var pk, fr, cD, cE, fs, jF, ft, jG, jH, fu, cF, fv, cG, jI, jJ, jK int32
	var fw, fx, cH, jL, fy, jM, jN, fz, ai, av, jO, jP, jQ, cI, jR, jS int32
	var jT, fA, jU, jV, fB, cJ, jW, jX, fC, fD, fE, jY, jZ, j0, j1, cK int32
	var bw, pl, cL, pm, pn, po, fF, pp, j2, pq, fG, j3, pr, fH, j4, j5 int32
	var ps, fI, j6, aw, aN, cM, j7, j8, j9, fJ, ka, kb, fK, cN, kc, fL int32
	var cO, cP, fM, kd, ke, kf, kg, pt, pu, pv, kh, cQ, pw, aj, H, px int32
	var ki, kj, kk, fN, kl, km, kn, fO, ko, fP, kp, fQ, kq, kr, ax, aO int32
	var cR, ks, kt, ku, fR, kv, kw, fS, cS, kx, fT, cT, cU, fU, ky, kz int32
	var kA, kB, kC, ak, W, fV, kD, fW, bx, fX, py, kE, fY, pz, kF, kG int32
	var cV, kH, kI, kJ, fZ, kK, kL, f0, cW, kM, kN, f1, f2, f3, kO, kP int32
	var kQ, kR, pA, cX, cY, cZ, kS, I, kT, kU, kV, by, f4, kW, pB, kX int32
	var pC, kY, pD, kZ, k0, pE, pF, pG, k1, k2, k3, f5, k4, k5, k6, f6 int32
	var k7, f7, k8, f8, k9, la, ay, aP, c0, lb, lc, ld, f9, le, lf, ga int32
	var c1, lg, gb, c2, c3, gc, lh, li, lj, lk, c4, pH, c5, ll, lm, ln int32
	var gd, lo, lp, ge, c6, lq, gf, c7, c8, gg, lr, ls, lt, lu, lv, lw int32
	var aQ, aR, aS, lx, aT, aU, az, gh, J, pI, al, pJ, k, aA, u, pK int32
	var gi, ly, c9, bz, da, aV, lz, lA, gj, lB, pL, lC, pM, pN, pO, lD int32
	var lE, lF, lG, lH, pP, lI, lJ, lK, gk, lL, gl, gm, pQ, db, pR, gn int32
	var dc, dd, gp, gq, pS, bA, pT, pU, lM, gr, gs, X, pV, pW, lN, pX int32
	var pY, de, bB, bC, df, pZ, lO, lP, lQ, dg, p0, lR, lS, lT, lU, lV int32
	var p1, p2, p3, aW, lW, lX, p4, p5, p6, lY, p7, lZ, p8, p9, qa, aB int32
	var ma, mb, qb, aX, mc, aC, aY, bD, am, aD, aZ, Y, Z, aE, aF, gt int32
	var gu, qc, md, a0, qd, qe, me, mf, qf, mg, gv, qg, mh, mi, gw, qh int32
	var gx, dh, gy, qi, qj, gz, gA, qk, ql, mj, gB, qm, gC, qn, di, qo int32
	var gD, mk, ml, mm, mn, gE, gF, gG, gH, qp, gI, gJ, qq, qr, qs, qt int32
	var dj, mo, a1, bE, dk, mp, gK, mq, qu, mr, gL, aa, qv, qw, A, qx int32
	var qy, qz, ms, mt, mu, qA, qB, qC, qD, gM, qE, qF, mv, qG, qH, mw int32
	var qI, qJ, g, bF, aG, bG, a2, qK, mx, qL, qM, q, qN, my, mz, qO int32
	var mA, qP, qQ, qR, qS, gN, qT, qU, qV, qW, qX, qY, qZ, mB, q0, q1 int32
	var ab, mC, q2, q3, q4, q5, q6, ac, gO, gP, dl, gQ, mD, mE, q7, q8 int32
	var q9, ra, mF, dm, rb, mG, gR, bH, gS, rc, rd, gT, aH, re, rf, mH int32
	var dn, rg, rh, do, mI, ri, rj, rk, rl, mJ, mK, rm, aI, a3, mL, bI int32
	var mM, gU, dp, dq, gV, a4, dr, gW, gX, rn, ro, gY, rp, rq, gZ, mN int32
	var ds, g0, bJ, g1, rr, rs, g2, mO, an, rt, mP, ru, g3, mQ, mR, rv int32
	var rw, rx, ry, g4, rz, mS, rA, rB, rC, rD, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, rE, rF, rG, mT, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var rQ, rR, rS, rT, rU, rV, rW, mU, bK, K, mV, mW, mX, mY, dt, bL int32
	var bM, he, mZ, m0, m1, hf, hg, hh, r, v, rX, m2, a5, a6, ad, rY int32
	var L, N int32
	var rZ, du, dv, r0, r1, r2, r3, O, r4, dw, dx, r5, r6, r7, r8, P float64
	var m3, r9, a7, hi, hj, hk, hl, hm, m4, ao, ap, m5, m6, bN, bO, dy float64
	var m7, m8, m9, na, dz, nb, nc, nd, ne, dA, nf, ng, nh, ni, nj, nk float64
	var nl, nm float64
	var sa, sb, sc, sd, nn, no, np, nq, hn, se, sf, nr, ho, ns, nt, sg int64
	var nu, nv, sh, bP, si, sj, sk, sl, sm int64
	_, _, _, _, _, _ = oh, oF, oK, pZ, p0, rH
	e = 0
	nw = m.G0
	aJ = nw - 96
	m.G0 = aJ
	nx = m.G0
	a8 = nx - 16
	m.G0 = a8
	dB = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dB) <= 1072243195 {
		goto a8
	}
	if 2146435072 <= uint32(dB) {
		O = base.F64_sub(l5, l5)
		goto h
	}
	m.StepsLeft = b - 1
	ny = Fn24456(m, l5, a8)
	a = m.M
	b = m.StepsLeft
	du = *(*float64)(unsafe.Add(a, uint32(a8)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(a8)))
	switch ny&3 - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	m.StepsLeft = b - 1
	r0 = Fn24455(m, dv, du)
	a = m.M
	b = m.StepsLeft
	O = r0
h:
	m.G0 = a8 + 16
	nz = m.G0
	a9 = nz - 16
	m.G0 = a9
	dC = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dC) <= 1072243195 {
		goto bc
	}
	if 2146435072 <= uint32(dC) {
		goto bd
	}
	m.StepsLeft = b - 1
	nA = Fn24456(m, l5, a9)
	a = m.M
	b = m.StepsLeft
	dw = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(a9)))
	switch nA&3 - 1 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	}
	m.StepsLeft = b - 1
	r5 = Fn24457(m, dx, dw, 1)
	a = m.M
	b = m.StepsLeft
	P = r5
i:
	m.G0 = a9 + 16
	hp = 0
	if l0 == hp {
		aK = hp
		goto ae
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	if nB != 0 {
		aK = 1
		goto ae
	}
	aK = base.B2i32(uint32(l2+255) < 511)
ae:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+40)) = hq
	m3 = float64(1.05)
	if l9 == hq {
		a7 = m3
		goto af
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	if nC&1 == 0 {
		a7 = m3
		goto af
	}
	r9 = *(*float64)(unsafe.Add(a, uint32(l9)+8))
	a7 = r9
af:
	m.StepsLeft = b - 1
	bQ = Fn14902(m, 32, 10112, 10113, 10114)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, _consts[50]))
	if nE != 0 {
		l = l0
		x = l1
		D = l2
		h7 = l3
		hm = l4
		m4 = a7
		h8 = l6
		h9 = l7
		d = l8
		i = l9
		ia = e
		c = aJ
		et = e
		y = bQ
		ib = e
		ic = e
		id = e
		ie = e
		ig = e
		ih = e
		ii = e
		b2 = aK
		ao = O
		ap = P
		goto ag
	}
	nF = *(*int32)(unsafe.Add(a, _consts[50]))
	if nF != 0 {
		ea = l0
		eb = l1
		ec = l2
		ed = l3
		hi = l4
		hj = a7
		ee = l6
		ef = l7
		eg = l8
		eh = l9
		ei = e
		ej = e
		b0 = aJ
		ek = e
		b1 = bQ
		el = e
		em = e
		en = e
		eo = e
		ep = e
		eq = e
		er = e
		es = aK
		hk = O
		hl = P
		goto L
	}
	m.StepsLeft = b - 1
	w = Fn24568(m, 16)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto bh
	}
bi:
	if w == 0 {
		h4 = 7
		goto ah
	}
	if w != 0 {
		goto bj
	}
	dE = 6
bk:
	if dE != 0 {
		goto bl
	}
	h = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn14972(m, h, 22158272)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22170104)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22172312)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22174576)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22179264)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22181576)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22181712)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22182024)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22183008)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22183608)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22184204)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22186260)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22248960)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22249132)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22249360)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22251268)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22251376)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22251460)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22251544)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14972(m, h, 22251668)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
bm:
	dF = *(*int32)(unsafe.Add(a, _consts[51]))
	n2 = m.G0
	p = n2 - 432
	m.G0 = p
	bR = 8849574
	bS = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hs = Fn24548(m, bR, 61)
	a = m.M
	b = m.StepsLeft
	if bR == hs {
		goto bn
	}
	dG = hs - bR
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[52]))))
	if n3 != 0 {
		ba = bS
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	if dH == 0 {
		ba = bS
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ht == 0 {
		ba = bS
		goto v
	}
	dI = ht
	dJ = dH + 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n4 = Fn24558(m, bR, dI, dG)
	a = m.M
	b = m.StepsLeft
	if n4 == 0 {
		goto bp
	}
bq:
	hv = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hv != 0 {
		dI = hv
		dJ = dJ + 4
		goto bo
	}
	ba = bS
v:
	dK = ba
br:
	if dK == 0 {
		goto e
	}
	B = dK
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch dL {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bt
	case 9:
		d9 = B
		goto ai
	default:
	}
	if dL == 32 {
		d9 = B
		goto ai
	}
bt:
	dM = dL
	C = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = dM & 255
	if base.B2i32(hw == 0)|base.B2i32(hw == 58) != 0 {
		goto bv
	}
	bT = p + 288 + C
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dM)
	bb = B + C
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bb+1))))
	hx = 0
	if base.B2i32(dN == hx)|base.B2i32(dN == 58) == hx {
		goto bw
	}
	hz = C + 1
	bc = hz
	Q = hz + B
w:
	n7 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+288+bc))) = uint8(n7)
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(B == Q)|base.B2i32(n8 != 58) != 0 {
		goto e
	}
	bd = 1
	R = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = R + Q
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	if base.B2i32(dQ == 0)|base.B2i32(dQ == 61) != 0 {
		goto by
	}
	bV = p + 144 + R
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dQ)
	hC = bU + 2
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if base.B2i32(dR == 0)|base.B2i32(dR == 61) != 0 {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(bV+1))) = uint8(dR)
	hD = bU + 3
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if base.B2i32(dS == 0)|base.B2i32(dS == 61) != 0 {
		goto bA
	}
	*(*uint8)(unsafe.Add(a, uint32(bV+2))) = uint8(dS)
	hE = bU + 4
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if base.B2i32(dT == 0)|base.B2i32(dT == 61) != 0 {
		goto bB
	}
	*(*uint8)(unsafe.Add(a, uint32(bV+3))) = uint8(dT)
	hF = 4
	dU = R + hF
	if dU != 128 {
		bd = bd + hF
		R = dU
		goto bx
	}
	be = 129
	bf = 128
	ae = dU + Q + 1
x:
	n9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+144+bf))) = uint8(n9)
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(be == 1)|base.B2i32(oa != 61) != 0 {
		goto e
	}
	S = 0
	bg = 1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = S + ae
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bW+1))))
	switch dV {
	case 0, 9:
		goto aj
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bD
	default:
	}
	if dV == 32 {
		goto aj
	}
bD:
	bX = S + p
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(dV)
	hK = bW + 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	switch dW {
	case 0, 9:
		goto ak
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bE
	default:
	}
	if dW == 32 {
		goto ak
	}
bE:
	*(*uint8)(unsafe.Add(a, uint32(bX+1))) = uint8(dW)
	hL = bW + 3
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	switch dX {
	case 0, 9:
		goto al
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bF
	default:
	}
	if dX == 32 {
		goto al
	}
bF:
	*(*uint8)(unsafe.Add(a, uint32(bX+2))) = uint8(dX)
	hM = bW + 4
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	switch dY {
	case 0, 9:
		goto am
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bG
	default:
	}
	if dY == 32 {
		goto am
	}
bG:
	*(*uint8)(unsafe.Add(a, uint32(bX+3))) = uint8(dY)
	hN = 4
	dZ = S + hN
	if dZ != 128 {
		S = dZ
		bg = bg + hN
		goto bC
	}
	bh = 128
	ar = dZ + ae + 1
	bi = 129
y:
	ob = 0
	*(*uint8)(unsafe.Add(a, uint32(bh+p))) = uint8(ob)
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch hS {
	case 0, 9:
		goto bH
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto e
	default:
	}
	if hS != 32 {
		goto e
	}
bH:
	if bi == 1 {
		goto e
	}
	hT = p + 288
	hU = p + 144
	if dF == 0 {
		goto j
	}
	d0 = 0
	if base.B2i32(p == d0)|(base.B2i32(hT == d0)|base.B2i32(hU == d0)) != 0 {
		goto j
	}
	d1 = dF + 20
	hV = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	hW = d1 + hV<<2
	if hV == 0 {
		bj = d1
		goto an
	}
	bY = d1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bY)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	hX = *(*int32)(unsafe.Add(a, uint32(od)+8))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if base.B2i32(d2 == 0)|base.B2i32(d2 != hY) != 0 {
		d6 = d2
		d7 = hY
		goto ao
	}
	d3 = hX + 1
	d4 = p + 289
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if bZ == 0 {
		d6 = bZ
		d7 = d5
		goto ao
	}
	hZ = 1
	if bZ == d5 {
		d3 = d3 + hZ
		d4 = d4 + hZ
		goto bJ
	}
	d6 = bZ
	d7 = d5
ao:
	if d6-d7 == 0 {
		bj = bY
		goto an
	}
	d8 = bY + 4
	if uint32(d8) < uint32(hW) {
		bY = d8
		goto bI
	}
	bj = d8
an:
	if bj == hW {
		goto j
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	oe = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(oe)+32))
	if h1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	h2 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, h0, 8508471)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if h2 == 0 {
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if h3 == 0 {
		goto j
	}
	og = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.StepsLeft = b - 1
	oh = m.T0[h3].(func(*base.Module, int32, int32, int32, int32) int32)(m, og, hU, p, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
j:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if oj == 0 {
		goto e
	}
	d9 = ar
ai:
	B = d9 + 1
	goto bs
a8:
	if uint32(dB) < 1044816030 {
		O = float64(1)
		goto h
	}
	m.StepsLeft = b - 1
	rZ = Fn24455(m, l5, float64(0))
	a = m.M
	b = m.StepsLeft
	O = rZ
	goto h
bb:
	m.StepsLeft = b - 1
	r3 = Fn24457(m, dv, du, 1)
	a = m.M
	b = m.StepsLeft
	O = r3
	goto h
ba:
	m.StepsLeft = b - 1
	r2 = Fn24455(m, dv, du)
	a = m.M
	b = m.StepsLeft
	O = base.F64_neg(r2)
	goto h
a9:
	m.StepsLeft = b - 1
	r1 = Fn24457(m, dv, du, 1)
	a = m.M
	b = m.StepsLeft
	O = base.F64_neg(r1)
	goto h
bc:
	if uint32(dC) < 1045430272 {
		P = l5
		goto i
	}
	m.StepsLeft = b - 1
	r4 = Fn24457(m, l5, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	P = r4
	goto i
bd:
	P = base.F64_sub(l5, l5)
	goto i
bg:
	m.StepsLeft = b - 1
	r8 = Fn24455(m, dx, dw)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(r8)
	goto i
bf:
	m.StepsLeft = b - 1
	r7 = Fn24457(m, dx, dw, 1)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(r7)
	goto i
be:
	m.StepsLeft = b - 1
	r6 = Fn24455(m, dx, dw)
	a = m.M
	b = m.StepsLeft
	P = r6
	goto i
a:
	m.StepsLeft = b
	return 0
d:
	m.G0 = L + 96
	m.StepsLeft = b
	return N
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h7
	if i != 0 {
		goto bK
	}
	ij = ia
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 57643588
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ij
	on = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	b3 = Fn14904(m, on, c+44)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if b3 == 0 {
		goto bM
	}
	f = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if i == 0 {
		goto bN
	}
	il = 96
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4&4 != 0 {
		goto bO
	}
	eu = il
	ev = il
bP:
	if b4&16 != 0 {
		goto bQ
	}
bR:
	if b4&2 != 0 {
		goto bS
	}
	ew = et
bT:
	if b4&128 == 0 {
		b7 = eu
		b8 = ev
		bk = ew
		goto ap
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m.StepsLeft = b - 1
	b5 = Fn24556(m, ov)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b6 = Fn5046(m, b5+1)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b6
	if b6 == 0 {
		goto bU
	}
	if b5 != 0 {
		goto bV
	}
bW:
	oz = 0
	*(*uint8)(unsafe.Add(a, uint32(b6+b5))) = uint8(oz)
	b7 = eu
	b8 = ev
	bk = ew
ap:
	m5 = float64(65536)
	im = base.I32_trunc_sat_f64_s(base.F64_mul(ao, m5))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = im
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = im
	in = base.I32_trunc_sat_f64_s(base.F64_mul(ap, m5))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = in
	io = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = io - in
	E = c + 56
	if f == io {
		goto aq
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = ip
	if E == ip {
		goto ar
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ca = 31
	iq = b9 >> (uint(ca) % 32)
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ir = cb >> (uint(ca) % 32)
	cc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	is = cc >> (uint(ca) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	it = cd >> (uint(ca) % 32)
	ex = b9 ^ iq - iq | (cb ^ ir - ir | (cc ^ is - is | (cd ^ it - it)))
	if ex <= 0 {
		goto ar
	}
	if 32768 <= uint32(ex) {
		goto bX
	}
	cf = cc
	cg = cb
	ch = b9
	ci = cd
bY:
	iu = 0
	iv = cf * cg
	iw = ch * ci
	ix = iw - iv
	if ix < iu {
		goto bZ
	}
	iy = ix
b0:
	if uint32(int32(uint32(cg*cg+ch*ch+cf*cf+ci*ci)>>5)) < uint32(iy) {
		goto b1
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(F))) = 65536
	ey = F
b2:
	oC = *(*int32)(unsafe.Add(a, uint32(ey)))
	if oC != 65536 {
		goto as
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if oD == 65536 {
		iz = 2
		goto b3
	}
as:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	iz = 3
b3:
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(F+16)+4))
	if oE == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = iz
aq:
	m.StepsLeft = b - 1
	oF = Fn14953(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ez == 0 {
		goto M
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA == 0 {
		goto M
	}
	oH = *(*int32)(unsafe.Add(a, uint32(eA)+96))
	if oH == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(eA)+88)) = ez
M:
	iA = base.I32_trunc_sat_f64_s(base.F64_mul(hm, float64(64)))
	iB = 300
	m.StepsLeft = b - 1
	oI = Fn14966(m, f, iA, iB, iB)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	if oI != 0 {
		goto at
	}
	if b2 != 0 {
		goto b4
	}
b5:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	iC = 0
	if iC < eD {
		goto b6
	}
	iD = iC
b7:
	cj = 0
	eE = cj
	iE = cj
	ck = cj
	G = cj
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == iD {
		bl = iE
		goto q
	}
	oP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = *(*int32)(unsafe.Add(a, uint32(oP+eE)))
	switch bk {
	case 0:
		goto b9
	case 1:
		goto ca
	case 2:
		goto cb
	case 3:
		goto cc
	default:
		ad = G
	}
f:
	eE = eE + 4
	iE = s
	ck = ck + 1
	G = ad
	goto b8
L:
	if ej == 0 {
		l = ea
		x = eb
		D = ec
		h7 = ed
		hm = hi
		m4 = hj
		h8 = ee
		h9 = ef
		d = eg
		i = eh
		ia = ei
		c = b0
		et = ek
		y = b1
		ib = el
		ic = em
		id = en
		ie = eo
		ig = ep
		ih = eq
		ii = er
		b2 = es
		ao = hk
		ap = hl
		goto ag
	}
	m.StepsLeft = b - 1
	Fn14903(m, b1)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	L = b0
	N = 8397837
	goto d
ah:
	if h4 != 0 {
		ea = l0
		eb = l1
		ec = l2
		ed = l3
		hi = l4
		hj = a7
		ee = l6
		ef = l7
		eg = l8
		eh = l9
		ei = e
		ej = -1
		b0 = aJ
		ek = e
		b1 = bQ
		el = e
		em = e
		en = e
		eo = e
		ep = e
		eq = e
		er = e
		es = aK
		hk = O
		hl = P
		goto L
	}
	m.StepsLeft = b - 1
	h5 = Fn14902(m, 6, 10116, 10117, 10118)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = h5
	if h5 != 0 {
		goto cd
	}
	h6 = -2
ce:
	ea = l0
	eb = l1
	ec = l2
	ed = l3
	hi = l4
	hj = a7
	ee = l6
	ef = l7
	eg = l8
	eh = l9
	ei = e
	ej = h6
	b0 = aJ
	ek = e
	b1 = bQ
	el = e
	em = e
	en = e
	eo = e
	ep = e
	eq = e
	er = e
	es = aK
	hk = O
	hl = P
	goto L
bh:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 9205
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 9206
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 9207
	goto bi
bj:
	nG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	aq = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, w, 208)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if aq != 0 {
		goto cf
	}
	hr = 64
cg:
	dE = hr
	goto bk
cf:
	dD = 0
	base.MemoryFill(m, aq+16, dD, int32(188))
	*(*int32)(unsafe.Add(a, uint32(aq)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dD
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = 64424509442
	*(*int32)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, _consts[51])) = aq
	hr = dD
	goto cg
bl:
	m.StepsLeft = b - 1
	Fn24569(m, w)
	a = m.M
	b = m.StepsLeft
	goto bm
e:
	m.G0 = p + 432
	h4 = dE
	goto ah
bn:
	dK = 0
	goto br
ch:
	ba = hu + 1
	goto v
bp:
	hu = dI + dG
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if n5 == 61 {
		goto ch
	}
	goto bq
bv:
	bc = C
	Q = B + C
	goto w
ci:
	bc = 128
	Q = bb + 4
	goto w
cj:
	hB = C + 2
	bc = hB
	Q = hB + B
	goto w
ck:
	hA = C + 3
	bc = hA
	Q = hA + B
	goto w
bw:
	*(*uint8)(unsafe.Add(a, uint32(bT+1))) = uint8(dN)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bb+2))))
	if base.B2i32(dO == 0)|base.B2i32(dO == 58) != 0 {
		goto cj
	}
	*(*uint8)(unsafe.Add(a, uint32(bT+2))) = uint8(dO)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bb+3))))
	if base.B2i32(dP == 0)|base.B2i32(dP == 58) != 0 {
		goto ck
	}
	*(*uint8)(unsafe.Add(a, uint32(bT+3))) = uint8(dP)
	if C == 124 {
		goto ci
	}
	hy = 4
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+hy))))
	dM = n6
	C = C + hy
	goto bu
by:
	hJ = R + 1
	be = hJ
	bf = R
	ae = hJ + Q
	goto x
bB:
	hI = 3
	be = bd + hI
	bf = R | hI
	ae = hE
	goto x
bA:
	hH = 2
	be = bd + hH
	bf = R | hH
	ae = hD
	goto x
bz:
	hG = 1
	be = bd + hG
	bf = R | hG
	ae = hC
	goto x
aj:
	hR = S + 1
	bh = S
	ar = ae + hR
	bi = hR
	goto y
am:
	hQ = 3
	bh = S | hQ
	ar = hM
	bi = bg + hQ
	goto y
al:
	hP = 2
	bh = S | hP
	ar = hL
	bi = bg + hP
	goto y
ak:
	hO = 1
	bh = S | hO
	ar = hK
	bi = bg + hO
	goto y
cd:
	h6 = 0
	goto ce
bK:
	om = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = om & 96
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, _consts[50]))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+8))
	L = c
	N = or
	goto d
bN:
	ik = 96
	b7 = ik
	b8 = ik
	bk = et
	goto ap
bO:
	os = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ot = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eu = ot
	ev = os
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto bR
bS:
	ou = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ew = ou
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	L = c
	N = 8470990
	goto d
bV:
	oy = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	base.MemoryCopy(m, b6, oy, b5)
	goto bW
b1:
	sa = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(F))) = sb
	oA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if oA|oB != 0 {
		goto as
	}
	ey = E
	goto b2
bX:
	ce = 17 - base.I32_clz(ex)
	cf = cc >> (uint(ce) % 32)
	cg = cb >> (uint(ce) % 32)
	ch = b9 >> (uint(ce) % 32)
	ci = cd >> (uint(ce) % 32)
	goto bY
bZ:
	iy = iu - (iv + iw)
	goto b0
at:
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	L = c
	N = 8662807
	goto d
b4:
	m.StepsLeft = b - 1
	oK = Fn14953(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eB == 0 {
		goto N
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if eC == 0 {
		goto N
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eC)+96))
	if oM == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(eC)+88)) = eB
N:
	m.StepsLeft = b - 1
	oN = Fn14966(m, f, iA, b7, b8)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if oN != 0 {
		goto at
	}
	goto b5
b6:
	iD = eD
	goto b7
q:
	iH = base.B2i32(eD <= ck)
	iI = 0
	iJ = iH & base.B2i32(G != iI)
	if iH^iJ == iI {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	L = c
	N = 8744663
	goto d
cb:
	oR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if oR != 1651074869 {
		ad = G
		goto f
	}
	bl = s
	goto q
ca:
	oQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if oQ == 1936353651 {
		bl = s
		goto q
	}
	ad = G
	goto f
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if iF == 1094992451 {
		bl = s
		goto q
	}
	if G != 0 {
		ad = G
		goto f
	}
	if iF == 1634889070 {
		goto cm
	}
	iG = 0
cn:
	ad = iG
	goto f
b9:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cl == 1970170211 {
		bl = s
		goto q
	}
	if G != 0 {
		ad = G
		goto f
	}
	if base.B2i32(cl == 1094992451)|base.B2i32(cl == 1937337698) != 0 {
		ad = s
		goto f
	}
	if cl != 1094995778 {
		ad = 0
		goto f
	}
	ad = s
	goto f
cm:
	iG = s
	goto cn
au:
	m.StepsLeft = b - 1
	pI = Fn24556(m, gh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn5047(m, 4, pI)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	k = gh
	aA = ic
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 0 {
		goto cp
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gl == 0 {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm == 0 {
		goto O
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(gm)+96))
	if pQ == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(gm)+88)) = gl
O:
	if aA == 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	db = Fn5046(m, aA*24)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if db == 0 {
		goto av
	}
	gn = 0
	dc = gn
	dd = al
	gp = gn
	gq = gn
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == aA {
		aB = db
		ma = aA
		goto aw
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.StepsLeft = b - 1
	bA = Fn14947(m, f, pS)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	if i != 0 {
		goto cs
	}
ct:
	lM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gr = 0
	if lM&4|base.B2i32(lM&64 == gr)|(base.B2i32(gp == gr)|base.B2i32(bA == gr)) != 0 {
		goto ax
	}
	gs = 0
	X = c + 80
	if base.B2i32(f == gs)|base.B2i32(X == gs) == gs {
		goto cu
	}
ay:
	m.StepsLeft = b - 1
	p1 = Fn14909(m, f, bA, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if p1 != 0 {
		goto cv
	}
	aW = gq + db
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA
	*(*int64)(unsafe.Add(a, uint32(aW+12))) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if lW != 0 {
		goto cw
	}
cx:
	p5 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+40))
	*(*int32)(unsafe.Add(a, uint32(aW+20))) = dc
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = lY
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	switch p7 - 10 {
	case 0, 3:
		lZ = lY
		goto cy
	default:
	}
	lZ = bA
cy:
	dc = dc + 1
	dd = dd + 4
	gp = lZ
	gq = gq + 24
	goto cr
az:
	gh = d
	J = 0
	goto au
cz:
	m.StepsLeft = b - 1
	n = Fn5046(m, 1024)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if n == 0 {
		goto az
	}
	o3 = m.G0
	o = o3 - 48
	m.G0 = o
	m.StepsLeft = b - 1
	o4 = Fn24556(m, d)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(o4) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 57642560
	eG = *(*int32)(unsafe.Add(a, _consts[54]))
	if 4294967293 < uint32(eG-9) {
		goto cB
	}
	iQ = 8
	*(*int32)(unsafe.Add(a, _consts[54])) = iQ
	iR = iQ
	co = eG
cC:
	t = 1
	bm = iR
	j = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = 0
	if base.B2i32(t == iS)|base.B2i32(1 < uint32(bm-7)) == iS {
		goto cD
	}
	if base.B2i32(co == 8)|base.B2i32(bm != 7) == 0 {
		goto cE
	}
	eP = bm
cF:
	if eP == 7 {
		goto cG
	}
	jn = eP
cH:
	jo = 8932870
	switch jn - 2 {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	case 3:
		goto cL
	case 4:
		goto cM
	case 5:
		goto cN
	case 6:
		goto cO
	default:
		cK = 8980148
		bw = jo
	}
P:
	m.StepsLeft = b - 1
	Fn15760(m, 7, cK, 0)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn15811(m, 8859797, bw)
	a = m.M
	b = m.StepsLeft
	if cL == -1 {
		goto cP
	}
	m.StepsLeft = b - 1
	pt = Fn24556(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 1024
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = pt + 1
	m.StepsLeft = b - 1
	pu = Fn15824(m, cL, o+36, o+44, o+32, o+40)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if pu == -1 {
		goto cQ
	}
	m.StepsLeft = b - 1
	Fn24569(m, cL)
	a = m.M
	b = m.StepsLeft
Q:
	kC = 0
	ak = kC
	W = kC
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[55]))))
	kD = 0
	if base.B2i32(fV == kD)|base.B2i32(1023 < W) == kD {
		goto cS
	}
	if 1024 <= W {
		goto cT
	}
	pA = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[56]))) = uint8(pA)
aA:
	m.StepsLeft = b - 1
	pE = Fn24556(m, 57641536)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(pE) {
		goto cU
	}
	c4 = 57641536
	if (c4^n)&3 != 0 {
		goto cV
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[56]))
	ll = -2139062144
	if (16843008-c5|c5)&ll != ll {
		gf = c4
		c7 = c5
		c8 = n
		goto aB
	}
	lm = c4
	ln = c5
	gd = n
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = ln
	lo = 4
	lp = gd + lo
	ge = lm + lo
	c6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	lq = -2139062144
	if (16843008-c6|c6)&lq == lq {
		lm = ge
		ln = c6
		gd = lp
		goto cW
	}
	gf = ge
	c7 = c6
	c8 = lp
aB:
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c7)
	if c7&255 == 0 {
		goto R
	}
	gg = gf + 1
	lr = c8
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = 1
	lt = lr + ls
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(lu)
	if lu != 0 {
		gg = gg + ls
		lr = lt
		goto cX
	}
R:
	m.G0 = o + 48
	gh = n
	J = n
	goto au
cl:
	oS = m.G0
	cm = oS - 16
	m.G0 = cm
	if iJ != 0 {
		goto cY
	}
	aL = bl
cZ:
	if base.B2i32(f == 0)|base.B2i32(aL == 0) != 0 {
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if eF == 0 {
		goto z
	}
	iK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if iK <= 0 {
		goto z
	}
	cn = eF
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if oT != aL {
		goto aC
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if iL == 0 {
		goto A
	}
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+96))
	oU = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(oU)+32))
	if iN == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, iM, 8487854)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if iO == 0 {
		goto A
	}
	oW = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = b - 1
	oX = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, aL, cm+8)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if oX != 0 {
		goto A
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if oZ&-2 == 14 {
		goto aC
	}
A:
	o0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = o0
z:
	m.G0 = cm + 16
	if bk == 1 {
		goto cz
	}
	goto az
cY:
	aL = G
	goto cZ
aC:
	iP = cn + 4
	if uint32(iP) < uint32(eF+iK<<2) {
		cn = iP
		goto c0
	}
	goto z
cA:
	m.StepsLeft = b - 1
	Fn15759(m, 8715318, 0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto R
cB:
	iR = eG
	co = 8
	goto cC
k:
	*(*int32)(unsafe.Add(a, _consts[54])) = az
	t = aT
	bm = az
	j = aU
	goto c
aD:
	aT = z
	aU = as
	az = lx
	goto k
l:
	aT = aQ
	aU = aR
	az = aS
	goto k
aE:
	aQ = lv
	aR = lw
	aS = 5
	goto l
cD:
	as = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
	if z == 0 {
		t = z
		j = as
		goto c
	}
	if z == 27 {
		goto c1
	}
	bp = 6
	iZ = 255
	if base.B2i32(uint32((z+127)&iZ) < 13)|base.B2i32(uint32((z+113)&iZ) < 17) != 0 {
		lx = bp
		goto aD
	}
	if z == 142 {
		goto c2
	}
	if uint32((z+95)&255) <= 62 {
		goto c3
	}
	if uint32((z+16)&255) < 15 {
		goto c4
	}
	if z&240 != 224 {
		t = z
		j = as
		goto c
	}
	cs = j + 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	eM = base.I32_extend8_s(aM)
	if base.B2i32(eM < -95)|base.B2i32(uint32((aM+-64)&255) < 63) != 0 {
		aQ = aM
		aR = cs
		aS = bp
		goto l
	}
	if uint32((eM+3)&255) < 2 {
		lv = aM
		lw = cs
		goto aE
	}
	if -4 < eM {
		t = aM
		j = cs
		goto c
	}
	eN = aM
	eO = cs
aF:
	aQ = eN
	aR = eO
	aS = 7
	goto l
c1:
	bn = j + 2
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	switch bo - 36 {
	case 0:
		goto c5
	case 1, 2, 3:
		t = bo
		j = bn
		goto c
	case 4:
		goto c6
	default:
	}
	if bo != 75 {
		t = bo
		j = bn
		goto c
	}
	aQ = bo
	aR = bn
	aS = 4
	goto l
c6:
	iV = 3
	iW = 73
	iX = j + iV
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bn+d))))
	if iY != iW {
		t = iY
		j = iX
		goto c
	}
	aT = iW
	aU = iX
	az = iV
	goto k
c5:
	eH = j + 3
	iT = 66
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bn+d))))
	if eI == iT {
		goto c7
	}
	iU = 64
	if eI != iU {
		t = eI
		j = eH
		goto c
	}
	aT = iU
	aU = eH
	az = 2
	goto k
c7:
	aT = iT
	aU = eH
	az = 1
	goto k
c2:
	cp = j + 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	if uint32((at+32)&255) < 29 {
		aQ = at
		aR = cp
		aS = bp
		goto l
	}
	i0 = base.I32_extend8_s(at)
	if base.B2i32(i0 < -95)|base.B2i32(uint32((at+-64)&255) < 63) != 0 {
		aQ = at
		aR = cp
		aS = bp
		goto l
	}
	if -32 <= i0 {
		t = at
		j = cp
		goto c
	}
	eN = at
	eO = cp
	goto aF
c3:
	bq = j + 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	if uint32((U+16)&255) < 15 {
		lv = U
		lw = bq
		goto aE
	}
	if uint32((U+95)&255) < 63 {
		eN = U
		eO = bq
		goto aF
	}
	if U&240 == 224 {
		goto c8
	}
	if 160 <= uint32(U) {
		t = U
		j = bq
		goto c
	}
	aT = U
	aU = bq
	az = bp
	goto k
c8:
	i1 = 7
	*(*int32)(unsafe.Add(a, _consts[54])) = i1
	V = U
	eJ = i1
	cq = bq
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(eJ != 7)|base.B2i32(uint32(V) < 64) != 0 {
		t = V
		bm = eJ
		j = cq
		goto c
	}
	eK = 7
	if uint32(V) < 129 {
		cr = eK
		goto S
	}
	i2 = 142
	if base.B2i32(V != i2)&base.B2i32(uint32(V) < 160)|base.B2i32(uint32(V) < uint32(i2)) == 0 {
		goto da
	}
	eL = 6
db:
	*(*int32)(unsafe.Add(a, _consts[54])) = eL
	cr = eL
S:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(cq+d))))
	V = o6
	eJ = cr
	cq = cq + 1
	goto c9
da:
	if uint32(V) < 253 {
		cr = eK
		goto S
	}
	if V == 255 {
		cr = eK
		goto S
	}
	eL = 5
	goto db
c4:
	lx = 5
	goto aD
cE:
	*(*int32)(unsafe.Add(a, _consts[54])) = co
	eP = co
	goto cF
cG:
	ct = 8871566
	cu = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i3 = Fn24548(m, ct, 61)
	a = m.M
	b = m.StepsLeft
	if ct == i3 {
		goto dc
	}
	eQ = i3 - ct
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[57]))))
	if o7 != 0 {
		br = cu
		goto B
	}
	eR = *(*int32)(unsafe.Add(a, _consts[53]))
	if eR == 0 {
		br = cu
		goto B
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if i4 == 0 {
		br = cu
		goto B
	}
	eS = i4
	eT = eR + 4
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	o8 = Fn24558(m, ct, eS, eQ)
	a = m.M
	b = m.StepsLeft
	if o8 == 0 {
		goto de
	}
df:
	i6 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if i6 != 0 {
		eS = i6
		eT = eT + 4
		goto dd
	}
	br = cu
B:
	eU = br
dg:
	if eU != 0 {
		af = eU
		goto T
	}
	cv = 8888414
	cw = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i7 = Fn24548(m, cv, 61)
	a = m.M
	b = m.StepsLeft
	if cv == i7 {
		goto dh
	}
	eV = i7 - cv
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[58]))))
	if pa != 0 {
		bs = cw
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, _consts[53]))
	if eW == 0 {
		bs = cw
		goto C
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if i8 == 0 {
		bs = cw
		goto C
	}
	eX = i8
	eY = eW + 4
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pb = Fn24558(m, cv, eX, eV)
	a = m.M
	b = m.StepsLeft
	if pb == 0 {
		goto dj
	}
dk:
	ja = *(*int32)(unsafe.Add(a, uint32(eY)))
	if ja != 0 {
		eX = ja
		eY = eY + 4
		goto di
	}
	bs = cw
C:
	eZ = bs
dl:
	if eZ != 0 {
		af = eZ
		goto T
	}
	cx = 8882333
	cy = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jb = Fn24548(m, cx, 61)
	a = m.M
	b = m.StepsLeft
	if cx == jb {
		goto dm
	}
	e0 = jb - cx
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[59]))))
	if pd != 0 {
		bt = cy
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[53]))
	if e1 == 0 {
		bt = cy
		goto D
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e1)))
	if jc == 0 {
		bt = cy
		goto D
	}
	e2 = jc
	e3 = e1 + 4
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pe = Fn24558(m, cx, e2, e0)
	a = m.M
	b = m.StepsLeft
	if pe == 0 {
		goto do
	}
dp:
	je = *(*int32)(unsafe.Add(a, uint32(e3)))
	if je != 0 {
		e2 = je
		e3 = e3 + 4
		goto dn
	}
	bt = cy
D:
	e4 = bt
dq:
	if e4 != 0 {
		af = e4
		goto T
	}
	bu = 5
U:
	*(*int32)(unsafe.Add(a, _consts[54])) = bu
	jn = bu
	goto cH
T:
	jf = 6
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if base.B2i32(e5 == 0)|base.B2i32(e5 != jg) != 0 {
		e9 = e5
		fa = jg
		goto aG
	}
	e6 = af + 1
	e7 = 8848223
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if cz == 0 {
		e9 = cz
		fa = e8
		goto aG
	}
	jh = 1
	if cz == e8 {
		e6 = e6 + jh
		e7 = e7 + jh
		goto dr
	}
	e9 = cz
	fa = e8
aG:
	if e9-fa == 0 {
		bu = jf
		goto U
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if base.B2i32(fb == 0)|base.B2i32(fb != ji) != 0 {
		ff = fb
		fg = ji
		goto aH
	}
	fc = af + 1
	fd = 8721875
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if cA == 0 {
		ff = cA
		fg = fe
		goto aH
	}
	jj = 1
	if cA == fe {
		fc = fc + jj
		fd = fd + jj
		goto ds
	}
	ff = cA
	fg = fe
aH:
	if ff-fg == 0 {
		bu = jf
		goto U
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jk = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if base.B2i32(fh == 0)|base.B2i32(fh != jk) != 0 {
		fl = fh
		fm = jk
		goto aI
	}
	fi = af + 1
	fj = 8874354
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if cB == 0 {
		fl = cB
		fm = fk
		goto aI
	}
	jl = 1
	if cB == fk {
		fi = fi + jl
		fj = fj + jl
		goto dt
	}
	fl = cB
	fm = fk
aI:
	if fl-fm != 0 {
		goto du
	}
	jm = 6
dv:
	bu = jm
	goto U
dc:
	eU = 0
	goto dg
dw:
	br = i5 + 1
	goto B
de:
	i5 = eS + eQ
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if o9 == 61 {
		goto dw
	}
	goto df
dh:
	eZ = 0
	goto dl
dx:
	bs = i9 + 1
	goto C
dj:
	i9 = eX + eV
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if pc == 61 {
		goto dx
	}
	goto dk
dm:
	e4 = 0
	goto dq
dy:
	bt = jd + 1
	goto D
do:
	jd = e2 + e0
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if pf == 61 {
		goto dy
	}
	goto dp
du:
	jm = 5
	goto dv
cI:
	cK = 8980171
	bw = 8497020
	goto P
aJ:
	cC = 57642560
	fn = 1024
	if (cC^d)&3 != 0 {
		goto dz
	}
	if d&3 == 0 {
		goto dA
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(jr)
	if jr == 0 {
		goto dB
	}
	js = 57642561
	jt = 1023
	ju = 0
	fo = d + 1
	if base.B2i32(fo&3 == ju)|0 == ju {
		goto dC
	}
	ag = jt
	au = fo
	ah = js
	bv = 1
E:
	if bv == 0 {
		fz = ah
		goto aK
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if pk == 0 {
		goto dD
	}
	if uint32(ag) < 4 {
		cF = ag
		fv = au
		cG = ah
		goto aL
	}
	fr = ag
	cD = au
	cE = ah
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cD)))
	jF = -2139062144
	if (16843008-fs|fs)&jF != jF {
		jI = fr
		jJ = cD
		jK = cE
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fs
	ft = 4
	jG = cE + ft
	jH = cD + ft
	fu = fr - ft
	if 3 < uint32(fu) {
		fr = fu
		cD = jH
		cE = jG
		goto dE
	}
	cF = fu
	fv = jH
	cG = jG
aL:
	if cF == 0 {
		fz = cG
		goto aK
	}
	jI = cF
	jJ = fv
	jK = cG
dF:
	fw = jI
	fx = jJ
	cH = jK
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(jL)
	if jL == 0 {
		goto dH
	}
	fy = 1
	jM = cH + fy
	jN = fw - fy
	if jN != 0 {
		fw = jN
		fx = fx + fy
		cH = jM
		goto dG
	}
	fz = jM
aK:
	ai = 0
	av = fz
m:
	if ai != 0 {
		goto dI
	}
dJ:
	jO = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(jO)
	if jq == jO {
		goto Q
	}
	jP = 57641536
	jQ = 57642560
	cI = *(*int32)(unsafe.Add(a, _consts[55]))
	jR = -2139062144
	if (16843008-cI|cI)&jR != jR {
		jX = jQ
		fC = cI
		fD = jP
		goto dK
	}
	jS = jQ
	jT = cI
	fA = jP
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jT
	jU = 4
	jV = fA + jU
	fB = jS + jU
	cJ = *(*int32)(unsafe.Add(a, uint32(fB)))
	jW = -2139062144
	if (16843008-cJ|cJ)&jW == jW {
		jS = fB
		jT = cJ
		fA = jV
		goto dL
	}
	jX = fB
	fC = cJ
	fD = jV
dK:
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(fC)
	if fC&255 == 0 {
		goto dM
	}
	fE = jX + 1
	jY = fD
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = 1
	j0 = jY + jZ
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(j1)
	if j1 != 0 {
		fE = fE + jZ
		jY = j0
		goto dN
	}
dM:
	goto aA
aM:
	jq = 1
	goto aJ
cK:
	m.StepsLeft = b - 1
	Fn15760(m, 7, 8978229, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15759(m, 8978203, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	goto aM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	m.StepsLeft = b - 1
	Fn15760(m, 7, 8978488, 0)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto aM
cM:
	cK = 8980128
	bw = 8848228
	goto P
cL:
	jp = 0
	m.StepsLeft = b - 1
	Fn15760(m, 7, 8980277, jp)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	jq = jp
	goto aJ
cJ:
	cK = 8980201
	bw = jo
	goto P
dz:
	cF = fn
	fv = d
	cG = cC
	goto aL
dA:
	ag = fn
	au = d
	ah = cC
	bv = 1
	goto E
dB:
	ai = fn
	av = cC
	goto m
dC:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(jv)
	if jv == 0 {
		ai = jt
		av = js
		goto m
	}
	jw = 57642562
	jx = 1022
	jy = 0
	fp = d + 2
	if base.B2i32(fp&3 == jy)|0 != jy {
		ag = jx
		au = fp
		ah = jw
		bv = 1
		goto E
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(jz)
	if jz == 0 {
		ai = jx
		av = jw
		goto m
	}
	jA = 3
	jB = 57642563
	jC = 1021
	jD = 0
	fq = d + jA
	if base.B2i32(fq&jA == jD)|0 != jD {
		ag = jC
		au = fq
		ah = jB
		bv = 1
		goto E
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(jE)
	if jE == 0 {
		ai = jC
		av = jB
		goto m
	}
	ag = 1020
	au = d + 4
	ah = 57642564
	bv = 1
	goto E
dD:
	ai = ag
	av = ah
	goto m
dH:
	ai = fw
	av = cH
	goto m
dI:
	base.MemoryFill(m, av, int32(0), ai)
	goto dJ
cP:
	m.StepsLeft = b - 1
	Fn15759(m, 8538566, 0)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, _consts[0]))
	if pn == 28 {
		goto dO
	}
dP:
	fF = 57642560
	if (d^fF)&3 != 0 {
		goto dQ
	}
	if d&3 == 0 {
		aw = d
		aN = fF
		goto F
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(j2)
	if j2 == 0 {
		goto r
	}
	pq = 57642561
	fG = d + 1
	if fG&3 == 0 {
		goto dR
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(j3)
	if j3 == 0 {
		goto r
	}
	pr = 57642562
	fH = d + 2
	if fH&3 == 0 {
		goto dS
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(j4)
	if j4 == 0 {
		goto r
	}
	j5 = 3
	ps = 57642563
	fI = d + j5
	if fI&j5 == 0 {
		goto dT
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(j6)
	if j6 == 0 {
		goto r
	}
	aw = d + 4
	aN = 57642564
F:
	cM = *(*int32)(unsafe.Add(a, uint32(aw)))
	j7 = -2139062144
	if (16843008-cM|cM)&j7 != j7 {
		fL = aw
		cO = cM
		cP = aN
		goto aN
	}
	j8 = aw
	j9 = cM
	fJ = aN
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j9
	ka = 4
	kb = fJ + ka
	fK = j8 + ka
	cN = *(*int32)(unsafe.Add(a, uint32(fK)))
	kc = -2139062144
	if (16843008-cN|cN)&kc == kc {
		j8 = fK
		j9 = cN
		fJ = kb
		goto dU
	}
	fL = fK
	cO = cN
	cP = kb
aN:
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(cO)
	if cO&255 == 0 {
		goto r
	}
	fM = fL + 1
	kd = cP
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = 1
	kf = kd + ke
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(kg)
	if kg != 0 {
		fM = fM + ke
		kd = kf
		goto dV
	}
r:
	goto Q
dO:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8859797
	m.StepsLeft = b - 1
	Fn15759(m, 9015660, o+16)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto dP
dQ:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fL = d
	cO = pp
	cP = fF
	goto aN
dR:
	aw = fG
	aN = pq
	goto F
dS:
	aw = fH
	aN = pr
	goto F
dT:
	aw = fI
	aN = ps
	goto F
G:
	m.StepsLeft = b - 1
	Fn15759(m, cQ, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	H = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if (H^aj)&3 != 0 {
		goto dW
	}
	if H&3 == 0 {
		ax = H
		aO = aj
		goto H
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ki)
	if ki == 0 {
		goto s
	}
	kj = 1
	kk = aj + kj
	fN = H + kj
	if fN&3 == 0 {
		goto dX
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	*(*uint8)(unsafe.Add(a, uint32(kk))) = uint8(kl)
	if kl == 0 {
		goto s
	}
	km = 2
	kn = aj + km
	fO = H + km
	if fO&3 == 0 {
		goto dY
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(ko)
	if ko == 0 {
		goto s
	}
	fP = 3
	kp = aj + fP
	fQ = H + fP
	if fQ&fP == 0 {
		goto dZ
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	*(*uint8)(unsafe.Add(a, uint32(kp))) = uint8(kq)
	if kq == 0 {
		goto s
	}
	kr = 4
	ax = H + kr
	aO = aj + kr
H:
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	ks = -2139062144
	if (16843008-cR|cR)&ks != ks {
		fT = ax
		cT = cR
		cU = aO
		goto aO
	}
	kt = ax
	ku = cR
	fR = aO
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = ku
	kv = 4
	kw = fR + kv
	fS = kt + kv
	cS = *(*int32)(unsafe.Add(a, uint32(fS)))
	kx = -2139062144
	if (16843008-cS|cS)&kx == kx {
		kt = fS
		ku = cS
		fR = kw
		goto d0
	}
	fT = fS
	cT = cS
	cU = kw
aO:
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cT)
	if cT&255 == 0 {
		goto s
	}
	fU = fT + 1
	ky = cU
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = 1
	kA = ky + kz
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(kB)
	if kB != 0 {
		fU = fU + kz
		ky = kA
		goto d1
	}
s:
	m.StepsLeft = b - 1
	Fn24569(m, cL)
	a = m.M
	b = m.StepsLeft
	goto Q
d2:
	cQ = 8998480
	goto G
cQ:
	kh = *(*int32)(unsafe.Add(a, _consts[0]))
	switch kh - 25 {
	case 0:
		goto d3
	case 1, 2:
		goto d4
	case 3:
		cQ = 8649888
		goto G
	default:
	}
	if kh == 1 {
		goto d2
	}
d4:
	cQ = 8605114
	goto G
d3:
	cQ = 8649859
	goto G
dW:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	fT = H
	cT = px
	cU = aj
	goto aO
dX:
	ax = fN
	aO = kk
	goto H
dY:
	ax = fO
	aO = kn
	goto H
dZ:
	ax = fQ
	aO = kp
	goto H
aP:
	ak = kZ + 1
	W = k0
	goto cR
I:
	kS = bx << 3
	I = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[67])))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+uint32(_consts[68]))))
	if cY == 0 {
		goto d5
	}
	if uint32(I-110) < 13 {
		goto d6
	}
	kU = I
d7:
	if cZ != 0 {
		goto d8
	}
	kV = I
d9:
	by = kV
V:
	f4 = by & 255
	if 127 < uint32(f4) {
		goto ea
	}
	kW = 225
eb:
	pB = base.B2i32(uint32(f4) < 159)
	if uint32(f4) < 159 {
		goto ec
	}
	kX = 130
ed:
	pC = by + kX ^ 128
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[69]))) = uint8(pC)
	if uint32(kT) < 160 {
		goto ee
	}
	kY = -176
ef:
	pD = (kY+kT)<<1 - pB ^ 128
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[56]))) = uint8(pD)
	kZ = cX
	k0 = W + 2
	goto aP
aQ:
	cX = ak + fW
	cY = fW
	cZ = fX
	goto I
cS:
	if fV != 142 {
		*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[56]))) = uint8(fV)
		kZ = ak
		k0 = W + 1
		goto aP
	}
	fW = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[64]))))
	fX = 0
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[65]))))
	if py != 142 {
		goto aQ
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[66]))))
	if kE&254 != 222 {
		goto aQ
	}
	fY = ak + 3
	if kE != 222 {
		cX = fY
		cY = fW
		cZ = base.B2i32(uint32((bx+54)&255) < 5)
		goto I
	}
	if !(uint32((bx+74)&255) < 15) {
		cX = fY
		cY = base.B2i32(bx != 179) & base.B2i32(uint32((bx+49)&255) < 251)
		cZ = fX
		goto I
	}
	cX = fY
	cY = 0
	cZ = fX
	goto I
cT:
	m.StepsLeft = b - 1
	Fn15759(m, 8419210, 0)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	kF = 57641536
	kG = 57642560
	cV = *(*int32)(unsafe.Add(a, _consts[55]))
	kH = -2139062144
	if (16843008-cV|cV)&kH != kH {
		kN = kG
		f1 = cV
		f2 = kF
		goto eg
	}
	kI = kG
	kJ = cV
	fZ = kF
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kJ
	kK = 4
	kL = fZ + kK
	f0 = kI + kK
	cW = *(*int32)(unsafe.Add(a, uint32(f0)))
	kM = -2139062144
	if (16843008-cW|cW)&kM == kM {
		kI = f0
		kJ = cW
		fZ = kL
		goto eh
	}
	kN = f0
	f1 = cW
	f2 = kL
eg:
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(f1)
	if f1&255 == 0 {
		goto ei
	}
	f3 = kN + 1
	kO = f2
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = 1
	kQ = kO + kP
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	*(*uint8)(unsafe.Add(a, uint32(kQ))) = uint8(kR)
	if kR != 0 {
		f3 = f3 + kP
		kO = kQ
		goto ej
	}
ei:
	goto aA
d5:
	if base.B2i32(12 < uint32(I-110))&base.B2i32(30 <= uint32(I-74)) == 0 {
		goto ek
	}
	if base.B2i32(I != 69)&base.B2i32(I != 131) != 0 {
		by = I
		goto V
	}
	by = 148
	goto V
ek:
	by = I + 1
	goto V
d6:
	kU = I + 2
	goto d7
d8:
	kV = kU
	goto d9
ea:
	kW = 224
	goto eb
ec:
	kX = kW
	goto ed
ee:
	kY = -112
	goto ef
cU:
	m.StepsLeft = b - 1
	Fn15759(m, 8415801, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	if (d^n)&3 != 0 {
		goto el
	}
	if d&3 == 0 {
		ay = d
		aP = n
		goto J
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(k1)
	if k1 == 0 {
		goto t
	}
	k2 = 1
	k3 = n + k2
	f5 = d + k2
	if f5&3 == 0 {
		goto em
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(k4)
	if k4 == 0 {
		goto t
	}
	k5 = 2
	k6 = n + k5
	f6 = d + k5
	if f6&3 == 0 {
		goto en
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(k7)
	if k7 == 0 {
		goto t
	}
	f7 = 3
	k8 = n + f7
	f8 = d + f7
	if f8&f7 == 0 {
		goto eo
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	*(*uint8)(unsafe.Add(a, uint32(k8))) = uint8(k9)
	if k9 == 0 {
		goto t
	}
	la = 4
	ay = d + la
	aP = n + la
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	lb = -2139062144
	if (16843008-c0|c0)&lb != lb {
		gb = ay
		c2 = c0
		c3 = aP
		goto aR
	}
	lc = ay
	ld = c0
	f9 = aP
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = ld
	le = 4
	lf = f9 + le
	ga = lc + le
	c1 = *(*int32)(unsafe.Add(a, uint32(ga)))
	lg = -2139062144
	if (16843008-c1|c1)&lg == lg {
		lc = ga
		ld = c1
		f9 = lf
		goto ep
	}
	gb = ga
	c2 = c1
	c3 = lf
aR:
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(c2)
	if c2&255 == 0 {
		goto t
	}
	gc = gb + 1
	lh = c3
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = 1
	lj = lh + li
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(lk)
	if lk != 0 {
		gc = gc + li
		lh = lj
		goto eq
	}
t:
	goto R
el:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gb = d
	c2 = pG
	c3 = n
	goto aR
em:
	ay = f5
	aP = k3
	goto J
en:
	ay = f6
	aP = k6
	goto J
eo:
	ay = f8
	aP = k8
	goto J
cV:
	pH = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	gf = c4
	c7 = pH
	c8 = n
	goto aB
n:
	*(*int32)(unsafe.Add(a, uint32(al+aA<<2))) = a6
	k = a5
	aA = aA + 1
	goto co
b:
	rX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if rX == 1937337698 {
		goto er
	}
	m2 = r
es:
	a5 = k + v
	a6 = m2
	goto n
W:
	if hf != 59 {
		goto et
	}
	r = hg
	v = hh + 1
	goto b
aS:
	hf = m0
	hg = m1
	hh = 8
	goto W
eu:
	mY = gi
	dt = 0
	bL = 3
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 8 {
		m0 = mY
		m1 = dt
		goto aS
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(k+bL))))
	if uint32((bM-65)&255) < 6 {
		goto ew
	}
	if uint32((bM-97)&255) < 6 {
		goto ex
	}
	if 9 < uint32((bM-48)&255) {
		hf = bM
		hg = dt
		hh = bL
		goto W
	}
	he = -48
aT:
	mZ = bM + he
	mY = mZ
	dt = mZ + dt<<4
	bL = bL + 1
	goto ev
aU:
	bK = 1
	K = mU & 255
	if uint32(K) < 192 {
		r = K
		v = bK
		goto b
	}
	if uint32(K) <= 223 {
		goto ey
	}
	if 239 < uint32(K) {
		r = K
		v = bK
		goto b
	}
	mW = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if mW&192 != 128 {
		r = K
		v = bK
		goto b
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if mX&192 != 128 {
		r = K
		v = bK
		goto b
	}
	r = mX&63 | (mW<<6&4032 | K<<12&61440)
	v = 3
	goto b
cp:
	switch bk {
	case 0:
		goto ez
	case 1:
		goto eA
	case 2:
		goto eB
	default:
	}
	a5 = k + 1
	a6 = u
	goto n
eB:
	gk = k + 1
	if uint32(u) < 161 {
		a5 = gk
		a6 = u
		goto n
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if lL == 0 {
		a5 = gk
		a6 = u
		goto n
	}
	a5 = k + 2
	a6 = u<<8 | lL
	goto n
eA:
	if 93 < uint32((u+95)&255) {
		goto eC
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if u&1 != 0 {
		goto eD
	}
	lE = 125
eE:
	lF = lD&127 + lE
	lG = u & 127
	if 94 < uint32(lG) {
		goto eF
	}
	lH = 129
eG:
	pP = base.I32_div_s(base.I32_extend8_s(lG-33), int32(2))
	lI = k + 1
	lJ = lF | (lH+base.I32_extend8_s(pP))<<8 + base.B2i32(126 < uint32(lF))
	lK = base.B2i32(lD != 0)
eH:
	a5 = lI + lK
	a6 = lJ
	goto n
ez:
	if u != 38 {
		mU = u
		goto aU
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if pK == 35 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 80
	aV = 0
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = 38
	if aV == 9 {
		goto eK
	}
	lA = 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV+lA))))
	if gj == 0 {
		r = lz
		v = lA
		goto b
	}
	lB = c + 80 + aV
	if gj == 59 {
		goto eL
	}
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(gj)
	aV = aV + 1
	goto eJ
eI:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if gi&223 == 88 {
		goto eu
	}
	ly = gi
	c9 = 0
	bz = 2
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 8 {
		m0 = ly
		m1 = c9
		goto aS
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k+bz))))
	if 9 < uint32((da-48)&255) {
		hf = da
		hg = c9
		hh = bz
		goto W
	}
	ly = da
	c9 = c9*10 + da - 48
	bz = bz + 1
	goto eM
eK:
	r = lz
	v = 1
	goto b
eL:
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(pL)
	m.StepsLeft = b - 1
	lC = Fn24532(m, c+72, 57400144, 252, 8, 10115)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if lC != 0 {
		pO = *(*int32)(unsafe.Add(a, uint32(lC)+4))
		r = pO
		v = aV + 2
		goto b
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	mU = pN
	goto aU
eC:
	lI = k
	lJ = u
	lK = 1
	goto eH
eD:
	lE = 31
	goto eE
eF:
	lH = 193
	goto eG
aw:
	mb = D >> 31
	qb = D ^ mb - mb
	aX = 0
	mc = D & 16777215
	m6 = base.F64_convert_i32_s(b8)
	bN = base.F64_convert_i32_s(h9)
	bO = base.F64_convert_i32_s(h8)
	dy = base.F64_convert_i32_s(b7)
	aC = aX
	aY = aX
	bD = aX
	am = aX
	aD = aX
	aZ = id
	Y = ie
	Z = ig
	aE = ih
	aF = ii
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != ma {
		goto eO
	}
	m.StepsLeft = b - 1
	Fn4986(m, al)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if aB != 0 {
		goto eP
	}
eQ:
	if i == 0 {
		goto X
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if rG&16 == 0 {
		goto X
	}
	mT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if mT == 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_mul(dy, base.F64_convert_i32_s(am-bD)), float64(19200))
	m.StepsLeft = b - 1
	rH = Fn24524(m, mT+Y, 8658990, c)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
X:
	if x != 0 {
		goto eR
	}
eS:
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn14958(m, rJ)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	if b2 != 0 {
		goto eT
	}
eU:
	if J != 0 {
		goto eV
	}
eW:
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	L = c
	N = 0
	goto d
cq:
	aB = ib
	ma = 0
	goto aw
av:
	m.StepsLeft = b - 1
	Fn4986(m, al)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, J)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	L = c
	N = 8423625
	goto d
ax:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	goto ay
cs:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if pU&8 != 0 {
		goto ax
	}
	goto ct
cu:
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(f)+96))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(pW)+76))
	if lN != 0 {
		goto eX
	}
eY:
	goto ay
eX:
	m.StepsLeft = b - 1
	pX = m.T0[lN].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, gp, bA, X)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	if pX == 0 {
		goto eZ
	}
e0:
	goto eY
eZ:
	de = *(*int32)(unsafe.Add(a, uint32(f)+88))
	sc = int64(*(*int32)(unsafe.Add(a, uint32(de)+16)))
	sd = int64(*(*int32)(unsafe.Add(a, uint32(X))))
	nn = sc * sd
	no = 63
	np = 32768
	nq = 16
	hn = int64(uint64(nn+nn>>(uint(no)%64)+np) >> (uint(nq) % 64))
	bB = base.I32_wrap_i64(hn)
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	se = int64(*(*int32)(unsafe.Add(a, uint32(de)+20)))
	sf = int64(*(*int32)(unsafe.Add(a, uint32(X)+4)))
	nr = se * sf
	ho = int64(uint64(nr+nr>>(uint(no)%64)+np) >> (uint(nq) % 64))
	bC = base.I32_wrap_i64(ho)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bC
	ns = int64(*(*uint16)(unsafe.Add(a, uint32(de)+12)))
	if uint64(ns) <= 24 {
		goto e1
	}
	lQ = bB
e2:
	nu = int64(*(*uint16)(unsafe.Add(a, uint32(de)+14)))
	if uint64(nu) <= 24 {
		goto e3
	}
	lT = bC
e4:
	lU = 32
	lV = -64
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = (lT + lU) & lV
	*(*int32)(unsafe.Add(a, uint32(X))) = (lQ + lU) & lV
	goto e0
e1:
	df = 0
	pZ = base.B2i32(bB < df)
	if bB < df {
		goto e5
	}
	nt = hn & 4294967295
e6:
	sg = base.I64_div_u_s(nt*ns+12, int64(25))
	lO = base.I32_wrap_i64(sg)
	if bB < df {
		goto e7
	}
	lP = lO
e8:
	lQ = lP
	goto e2
e5:
	nt = 0 - base.I64_extend32_s(hn)
	goto e6
e7:
	lP = df - lO
	goto e8
e3:
	dg = 0
	p0 = base.B2i32(bC < dg)
	if bC < dg {
		goto e9
	}
	nv = ho & 4294967295
fa:
	sh = base.I64_div_u_s(nv*nu+12, int64(25))
	lR = base.I32_wrap_i64(sh)
	if bC < dg {
		goto fb
	}
	lS = lR
fc:
	lT = lS
	goto e4
e9:
	nv = 0 - base.I64_extend32_s(ho)
	goto fa
fb:
	lS = dg - lR
	goto fc
cv:
	m.StepsLeft = b - 1
	Fn4986(m, db)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto av
cw:
	lX = aW - 20
	p4 = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = p4 + lW
	goto cx
aV:
	if J != 0 {
		goto fd
	}
fe:
	m.StepsLeft = b - 1
	Fn4986(m, al)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, aB)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	L = c
	N = 8395623
	goto d
aW:
	if J != 0 {
		goto ff
	}
fg:
	m.StepsLeft = b - 1
	Fn4986(m, al)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, aB)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	L = c
	N = 8640323
	goto d
eO:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gt == 0 {
		goto Y
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu == 0 {
		goto Y
	}
	qc = *(*int32)(unsafe.Add(a, uint32(gu)+96))
	if qc == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+88)) = gt
Y:
	md = 0
	a0 = aB + aY*24
	qd = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	qe = *(*int32)(unsafe.Add(a, uint32(al+qd<<2)))
	switch qe - 10 {
	case 0:
		goto fh
	default:
	case 3:
		g5 = aC
		g6 = bD
		g7 = md
		g8 = aD
		g9 = aZ
		ha = Y
		hb = Z
		hc = aE
		hd = aF
		goto aX
	}
	me = *(*int32)(unsafe.Add(a, uint32(a0)))
	mf = 0
	if base.B2i32(i == mf)|base.B2i32(aY == mf) != 0 {
		gz = Y
		gA = Z
		goto aY
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if qf&16 == 0 {
		gz = Y
		gA = Z
		goto aY
	}
	if Z == 0 {
		goto fi
	}
	mh = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if Y+20 <= Z {
		gx = mh
		dh = Y
		gy = Z
		goto aZ
	}
	mi = Z + 100
	m.StepsLeft = b - 1
	gw = Fn15758(m, mh, mi)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gw
	if gw == 0 {
		goto aV
	}
	gx = gw
	dh = Y
	gy = mi
aZ:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_div(base.F64_mul(dy, base.F64_convert_i32_s(am-bD)), float64(19200))
	m.StepsLeft = b - 1
	qi = Fn24524(m, gx+dh, 9029927, c+16)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	gz = qi + dh
	gA = gy
aY:
	m.StepsLeft = b - 1
	qk = Fn14909(m, f, me, 0)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if qk != 0 {
		goto aW
	}
	mj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if x == 0 {
		gE = aC
		gF = aD
		gG = aE
		gH = aF
		goto a0
	}
	gB = am + mj
	qm = *(*int32)(unsafe.Add(a, uint32(T)+32))
	gC = qm + am
	qn = *(*int32)(unsafe.Add(a, uint32(T)+36))
	di = aZ - qn
	qo = *(*int32)(unsafe.Add(a, uint32(T)+28))
	gD = di + qo
	if aY == 0 {
		goto fj
	}
	if aC < gD {
		goto fk
	}
	mk = aC
fl:
	if aD < gB {
		goto fm
	}
	ml = aD
fn:
	if di < aE {
		goto fo
	}
	mm = aE
fp:
	if gC < aF {
		goto fq
	}
	mn = aF
fr:
	gE = mk
	gF = ml
	gG = mm
	gH = mn
a0:
	qp = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if b2 != 0 {
		goto fs
	}
ft:
	g5 = gE
	g6 = am
	g7 = am + mj
	g8 = gF
	g9 = aZ + qp
	ha = gz
	hb = gA
	hc = gG
	hd = gH
aX:
	aC = g5
	aY = aY + 1
	bD = g6
	am = g7
	aD = g8
	aZ = g9
	Y = ha
	Z = hb
	aE = hc
	aF = hd
	goto eN
fh:
	g5 = aC
	g6 = bD
	g7 = md
	g8 = aD
	g9 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(base.F64_mul(base.F64_mul(hm, m4), float64(64)), float64(300)), float64(72)), base.F64_convert_i32_s(aZ))) & -64
	ha = Y
	hb = Z
	hc = aE
	hd = aF
	goto aX
fi:
	mg = 100
	m.StepsLeft = b - 1
	gv = Fn5046(m, mg)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gv
	if gv != 0 {
		gx = gv
		dh = 0
		gy = mg
		goto aZ
	}
	goto aV
fj:
	gE = gD
	gF = gB
	gG = di
	gH = gC
	goto a0
fk:
	mk = gD
	goto fl
fm:
	ml = gB
	goto fn
fo:
	mm = di
	goto fp
fq:
	mn = gC
	goto fr
fs:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if gI == 0 {
		goto Z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ == 0 {
		goto Z
	}
	qq = *(*int32)(unsafe.Add(a, uint32(gJ)+96))
	if qq == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+88)) = gI
Z:
	m.StepsLeft = b - 1
	qr = Fn14909(m, f, me, int32(uint32(D)>>19)&4096)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr != 0 {
		goto aW
	}
	qt = m.G0
	dj = qt - 16
	m.G0 = dj
	mo = 0
	a1 = c + 72
	if base.B2i32(T == mo)|base.B2i32(a1 == mo) != 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if bE == 0 {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if dk != 1398163232 {
		goto fu
	}
	aa = 23084968
aa:
	qv = *(*int32)(unsafe.Add(a, uint32(bE)))
	qw = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	A = Fn14910(m, qv, qw, dj+12)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if qy != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	qz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = qz
	ms = *(*int32)(unsafe.Add(a, uint32(T)+64))
	if uint32(ms-2097152) < 4290772993 {
		gM = aa
		goto a1
	}
	mt = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if uint32(mt-2097152) < 4290772993 {
		gM = aa
		goto a1
	}
	mu = 10
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = mt << (uint(mu) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ms << (uint(mu) % 32)
	qA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	qB = m.T0[qA].(func(*base.Module, int32, int32) int32)(m, A, T)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if qB == 0 {
		goto fv
	}
	qD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gM = qD
a1:
	qE = *(*int32)(unsafe.Add(a, uint32(A)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	mv = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	if mv != 0 {
		goto fw
	}
fx:
	m.StepsLeft = b - 1
	Fn14912(m, qF, A)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
u:
	m.G0 = dj + 16
	mw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	qI = *(*int32)(unsafe.Add(a, uint32(mw)+8))
	if qI == 1651078259 {
		ac = mw
		goto a2
	}
	qJ = m.G0
	g = qJ - 224
	m.G0 = g
	bF = 6
	if a1 == 0 {
		ab = bF
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if aG == 0 {
		ab = bF
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bG == 0 {
		ab = bF
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if a2 == 0 {
		ab = bF
		goto g
	}
	if a2 == 23084904 {
		goto fy
	}
	qK = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	if qK == 0 {
		ab = bF
		goto g
	}
	mx = 0
	base.MemoryFill(m, g+68, mx, int32(152))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = mx
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bP
	qL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = qL
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bG
	qM = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	q = Fn14910(m, qM, 52, g+8)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if my != 0 {
		ab = my
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1651078259
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 23084904
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	mz = g - -64
	qO = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	m.StepsLeft = b - 1
	mA = m.T0[qO].(func(*base.Module, int32, int32) int32)(m, aG, mz)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if mA == 0 {
		goto fz
	}
	gN = mA
fA:
	if a2 == 23084968 {
		goto fB
	}
fC:
	if gN == 0 {
		goto fD
	}
	qX = *(*int32)(unsafe.Add(a, uint32(q)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(qZ)+12))
	if mB != 0 {
		goto fE
	}
fF:
	m.StepsLeft = b - 1
	Fn14912(m, qY, q)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	ab = gN
g:
	m.G0 = g + 224
	mC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ab == 0 {
		ac = mC
		goto a2
	}
	m.StepsLeft = b - 1
	Fn16089(m, mC)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	if J != 0 {
		goto fG
	}
fH:
	m.StepsLeft = b - 1
	Fn4986(m, al)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14903(m, y)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, aB)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	L = c
	N = 8640299
	goto d
fu:
	if dk == 1651078259 {
		aa = 23084904
		goto aa
	}
	if dk == 1869968492 {
		aa = 23084936
		goto aa
	}
	if bE == 0 {
		goto a3
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bE)+148))
	if mp == 0 {
		goto a3
	}
	gK = mp
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(mq)+16))
	if dk == qu {
		gL = mq
		goto fJ
	}
	mr = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if mr != 0 {
		gK = mr
		goto fI
	}
a3:
	gL = 0
fJ:
	if gL != 0 {
		aa = gL + 20
		goto aa
	}
	goto u
fv:
	*(*int32)(unsafe.Add(a, uint32(a1))) = A
	goto u
fw:
	m.StepsLeft = b - 1
	m.T0[mv].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto fx
a2:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+46)))
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+44)))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	mD = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	mE = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	q7 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	q8 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	q9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ra = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	m7 = base.F64_convert_i32_s(am + q9)
	m8 = base.F64_convert_i32_s(aZ - ra)
	m9 = float64(19200)
	mF = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_sub(bN, base.F64_div(base.F64_mul(base.F64_sub(base.F64_mul(ap, m7), base.F64_mul(ao, m8)), m6), m9)), base.F64_convert_i32_s(q8)))
	dm = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(ao, m7), base.F64_mul(ap, m8)), dy), m9), bO), base.F64_convert_i32_s(q7)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	rb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	if rb != 0 {
		goto fK
	}
	g0 = 1
	bJ = 0
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == mE {
		goto K
	}
	g1 = bJ + mF
	rr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	if rr < g1 {
		goto ab
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	if g1 < rs {
		goto ab
	}
	g2 = bJ * gQ
	if gO == 1 {
		goto fM
	}
	mO = g2
fN:
	an = 0
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == mD {
		goto ab
	}
	switch gO - g0 {
	case 0:
		goto fP
	case 1:
		goto fQ
	default:
	}
K:
	rC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn16089(m, rC)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	goto ft
fy:
	ab = 0
	goto g
fz:
	qQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	qR = Fn14943(m, qQ, mz, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	gN = qR
	goto fA
fB:
	qT = *(*int32)(unsafe.Add(a, uint32(bG)))
	qU = *(*int32)(unsafe.Add(a, uint32(g)+216))
	m.StepsLeft = b - 1
	Fn14912(m, qT, qU)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+216)) = 0
	goto fC
fD:
	si = *(*int64)(unsafe.Add(a, uint32(g)+164))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(g)+156))
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(g)+148))
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(g)+140))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = sm
	m.StepsLeft = b - 1
	Fn16089(m, aG)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = q
	ab = 0
	goto g
fE:
	m.StepsLeft = b - 1
	m.T0[mB].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto fF
fG:
	m.StepsLeft = b - 1
	Fn4986(m, J)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	goto fH
fK:
	mG = 1
	gR = dl
	bH = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == mE {
		goto K
	}
	gS = mF + bH
	rc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	if rc < gS {
		goto ac
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	if gS < rd {
		goto ac
	}
	gT = dm << 2
	aH = 0
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == mD {
		goto ac
	}
	switch gO - mG {
	case 0:
		goto fT
	case 1:
		goto fU
	default:
		goto K
	}
ac:
	gR = gR + gQ
	bH = bH + 1
	goto fR
o:
	gT = gT + 4
	aH = aH + 1
	goto fS
a4:
	if D < 0 {
		do = dn
		goto a5
	}
	rg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	if rg == 0 {
		do = dn
		goto a5
	}
	rh = base.I32_div_s(dn*(127-int32(uint32(D)>>24)), int32(127))
	do = rh
a5:
	mI = aH + dm
	ri = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	if ri < mI {
		goto o
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	if mI < rj {
		goto o
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	rl = *(*int32)(unsafe.Add(a, uint32(rk+gS<<2)))
	mJ = rl + gT
	if D < 0 {
		goto fV
	}
	mK = 127 - do
	rm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	if rm != 0 {
		goto fW
	}
	ds = mK<<24 | mc
ad:
	*(*int32)(unsafe.Add(a, uint32(mJ))) = ds
	goto o
fU:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(aH+gR))))
	mH = base.I32_div_s(rf*127, gP-mG)
	if mH == 0 {
		goto o
	}
	dn = mH
	goto a4
fT:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(dl+bH*gQ+int32(uint32(aH)>>3)))))
	if int32(uint32(re)>>(uint((aH^-1)&7)%32))&1 != 0 {
		dn = 127
		goto a4
	}
	goto o
fV:
	if 64 < do {
		ds = aX - D
		goto ad
	}
	goto o
fW:
	aI = mK<<24 | mc
	a3 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = 2130706432
	if a3&mL == mL {
		ds = aI
		goto ad
	}
	bI = int32(uint32(aI)>>24) & 127
	if bI == 0 {
		gZ = aI
		goto a6
	}
	if bI == 127 {
		goto fX
	}
	mM = 127
	gU = int32(uint32(a3)>>24) & mM
	if gU == mM {
		gZ = aI
		goto a6
	}
	dp = 127
	dq = base.I32_div_u_s((gU^dp)*bI, dp)
	gV = 16
	a4 = 255
	dr = bI ^ dp
	gW = 65535
	gX = dq + dr
	rn = base.I32_div_u_s((dq*(int32(uint32(a3)>>(uint(gV)%32))&a4)+dr*(int32(uint32(aI)>>(uint(gV)%32))&a4))&gW, gX)
	ro = base.I32_div_u_s(bI*gU, dp)
	gY = 8
	rp = base.I32_div_u_s((int32(uint32(a3)>>(uint(gY)%32))&a4*dq+dr*(int32(uint32(aI)>>(uint(gY)%32))&a4))&gW, gX)
	rq = base.I32_div_u_s((a3&a4*dq+dr*(aI&a4))&gW, gX)
	gZ = rn<<(uint(gV)%32) + ro<<24 + rp<<(uint(gY)%32) + rq
a6:
	mN = gZ
fY:
	ds = mN
	goto ad
fX:
	mN = a3
	goto fY
ab:
	bJ = bJ + 1
	goto fL
fM:
	mO = g2 << 3
	goto fN
p:
	an = an + 1
	goto fO
a7:
	mR = an + dm
	rv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	if rv < mR {
		goto p
	}
	rw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	if mR < rw {
		goto p
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx+g1<<2)))
	g4 = ry + dm + an
	if mQ == 8 {
		goto fZ
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rz
	m.StepsLeft = b - 1
	mS = Fn14904(m, y, c+80)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if mS == 0 {
		goto K
	}
	rB = *(*int32)(unsafe.Add(a, uint32(mS)+16))
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(rB)
	goto p
fQ:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(an+(dl+mO)))))
	g3 = base.I32_div_s(ru<<3+int32(uint32(gP)>>(uint(g0)%32)), gP-g0)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g3
	if g3 == 0 {
		goto p
	}
	mQ = g3
	goto a7
fP:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(g2+dl+int32(uint32(an)>>3)))))
	if int32(uint32(rt)>>(uint((an^-1)&7)%32))&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
		goto p
	}
	mP = 8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mP
	mQ = mP
	goto a7
fZ:
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(qb)
	goto p
eP:
	m.StepsLeft = b - 1
	Fn4986(m, aB)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	goto eQ
eR:
	na = float64(19200)
	dz = base.F64_div(m6, na)
	nb = base.F64_convert_i32_s(aF)
	nc = base.F64_mul(ap, nb)
	nd = base.F64_convert_i32_s(aE)
	ne = base.F64_mul(ao, nd)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(nc, ne))))
	dA = base.F64_div(dy, na)
	nf = base.F64_mul(ap, nd)
	ng = base.F64_mul(ao, nb)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nf, ng)), bO))
	nh = base.F64_convert_i32_s(aD)
	ni = base.F64_mul(ap, nh)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(ni, ne))))
	nj = base.F64_mul(ao, nh)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nj, nf)), bO))
	nk = base.F64_convert_i32_s(aC)
	nl = base.F64_mul(ao, nk)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(ni, nl))))
	nm = base.F64_mul(ap, nk)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nm, nj)), bO))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(nc, nl))))
	*(*int32)(unsafe.Add(a, uint32(x))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nm, ng)), bO))
	goto eS
eT:
	rL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn14958(m, rL)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn4986(m, J)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	goto eW
ff:
	m.StepsLeft = b - 1
	Fn4986(m, J)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto fg
fd:
	m.StepsLeft = b - 1
	Fn4986(m, J)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto fe
ey:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if mV&192 != 128 {
		r = K
		v = bK
		goto b
	}
	r = mV&63 | K<<6&1984
	v = 2
	goto b
ew:
	he = -55
	goto aT
ex:
	he = -87
	goto aT
et:
	r = 38
	v = 1
	goto b
er:
	m2 = r | 61440
	goto es
}
