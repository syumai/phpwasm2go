package p6

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p0"
	"unsafe"
)

func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, a int32
	b = 1
	switch base.I32_rotl(l1, int32(28)) {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
		a = b
	}
a:
	return a
c:
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		goto e
	}
	e = 0
f:
	if base.B2i32(uint32(l0-32) < 55264)|e != 0 {
		a = b
		goto a
	}
	a = base.B2i32(uint32(l0-65536) < 4294967294) & base.B2i32(uint32(l0-57344) < 1056768)
	goto a
d:
	if base.B2i32(l0 != 11)&base.B2i32(uint32(l0-9) < 5)|(base.B2i32(uint32(l0-32) < 95)|base.B2i32(uint32(l0-160) < 55136)) != 0 {
		a = b
		goto a
	}
	d = 65534
	if base.B2i32(l0&d == d)|base.B2i32(uint32(l0-1114112) < 4293910528) != 0 {
		a = 0
		goto a
	}
	return base.B2i32(uint32(l0-65008) < 4294967264)
b:
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		goto g
	}
	c = 0
h:
	if base.B2i32(uint32(l0-32) < 95)|c|base.B2i32(uint32(l0-160) < 55136) != 0 {
		a = b
		goto a
	}
	return base.B2i32(uint32(l0-57344) < 1056768)
g:
	c = base.B2i32(uint32(l0) <= 13)
	goto h
e:
	e = base.B2i32(uint32(l0) <= 13)
	goto f
}
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var dr, b, ds, dt, cc, bP, du, bQ, bR, dv, cd, R, bC, N, dw, ce int32
	var cf, dx, cg, bS, bT, dy, dz, ch, bU, dA, dB, ci, cj, dC, bD, ck int32
	var cl, cm, cn, bV, dD, O, co, bE, bF, bW, bX, bG, P, bY, bZ, b0 int32
	var cp, cq, dE, cr, cs, ct, cu, dF, cv, cw, b1, cx, dG, dH, cy, d int32
	var e, f, cz, b2, bH, b3, bI, cA, cB, bJ, dI, cC, l, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, S, n, c, dY int32
	var o, dZ, p, d0, q, d1, d2, d3, T, d4, d5, d6, d7, U, d8, d9 int32
	var ea, eb, V, ec, ed, ee, ef, W, eg, eh, ei, ej, X, ek, el, em int32
	var en, Y, eo, ep, eq, er, Z, es, et, eu, ev, aa, ew, ex, ey, ez int32
	var ab, eA, eB, eC, eD, ac, eE, eF, eG, eH, ad, eI, eJ, eK, eL, ae int32
	var eM, eN, eO, eP, af, eQ, eR, eS, eT, ag, eU, eV, eW, eX, ah, eY int32
	var eZ, e0, e1, e2, bK, e3, cD, cE, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, ai, fk, fl, fm, fn, fo, fp, aj int32
	var fq, fr, fs, ft, ak, fu, fv, fw, fx, al, fy, fz, fA, fB, am, fC int32
	var fD, fE, fF, an, fG, fH, fI, fJ, ao, fK, fL, fM, fN, ap, fO, fP int32
	var fQ, fR, aq, fS, fT, fU, fV, ar, fW, fX, fY, fZ, as, f0, f1, f2 int32
	var f3, at, f4, f5, f6, f7, au, f8, f9, ga, gb, av, gc, gd, ge, gf int32
	var aw, gg, gh, gi, gj, ax, gk, gl, gm, gn, gp, gq, cF, cG, cH, Q int32
	var b4, cI, cJ, cK, cL, b5, gr, b6, s, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, ay, u, h, gG, v, gH, w, gI, x int32
	var gJ, gK, az, gL, gM, gN, gO, aA, gP, gQ, gR, gS, aB, gT, gU, gV int32
	var gW, aC, gX, gY, gZ, g0, aD, g1, g2, g3, g4, aE, g5, g6, g7, g8 int32
	var aF, g9, ha, hb, hc, aG, hd, he, hf, hg, aH, hh, hi, hj, hk, aI int32
	var hl, hm, hn, ho, aJ, hp, hq, hr, hs, aK, ht, hu, hv, hw, aL, hx int32
	var hy, hz, hA, aM, hB, hC, hD, hE, aN, hF, hG, hH, hI, hJ, cM, hK int32
	var b7, b8, cN, cO, cP, bL, hL, cQ, t, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, aO, y, i, h0, z, h1, A, h2, B int32
	var h3, h4, aP, h5, h6, h7, h8, aQ, h9, ia, ib, ic, aR, id, ie, ig int32
	var ih, aS, ii, ij, ik, il, aT, im, in, io, ip, aU, iq, ir, is, it int32
	var aV, iu, iv, iw, ix, aW, iy, iz, iA, iB, aX, iC, iD, iE, iF, aY int32
	var iG, iH, iI, iJ, aZ, iK, iL, iM, iN, a0, iO, iP, iQ, iR, a1, iS int32
	var iT, iU, iV, a2, iW, iX, iY, iZ, a3, i0, i1, i2, i3, i4, cR, i5 int32
	var cS, cT, i6, i7, cU, cV, L, b9, i8, cW, i9, cX, ja, cY, cZ, jb int32
	var jc, jd, c0, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, a4, c1, c2, jw, c3, jx, c4, c5, c6, C, a5 int32
	var D, j, jy, E, jz, F, jA, G, jB, a6, jC, jD, jE, jF, a7, jG int32
	var jH, jI, jJ, a8, jK, jL, jM, jN, a9, jO, jP, jQ, jR, ba, jS, jT int32
	var jU, jV, bb, jW, jX, jY, jZ, bc, j0, j1, j2, j3, bd, j4, j5, j6 int32
	var j7, be, j8, j9, ka, kb, bf, kc, kd, ke, kf, bg, kg, kh, ki, kj int32
	var bh, kk, kl, km, kn, bi, ko, kp, kq, kr, bj, ks, kt, ku, kv, bk int32
	var kw, kx, ky, kz, c7, c8, c9, kA, kB, kC, kD, bM, da, db, dc, dd int32
	var de, ca, bN, bl, cb, df, dg, kE, dh, di, kF, dj, dk, kG, kH, kI int32
	var kJ, dl, kK, kL, dm, kM, kN, kO, dn, H, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, r, do, k2, k3, k4, k5, bm, I, k int32
	var k6, J, k7, K, k8, k9, bn, la, lb, lc, ld, bo, le, lf, lg, lh int32
	var bp, li, lj, lk, ll, bq, lm, ln, lo, lp, br, lq, lr, ls, lt, bs int32
	var lu, lv, lw, lx, bt, ly, lz, lA, lB, bu, lC, lD, lE, lF, bv, lG int32
	var lH, lI, lJ, bw, lK, lL, lM, lN, bx, lO, lP, lQ, lR, by, lS, lT int32
	var lU, lV, bz, lW, lX, lY, lZ, bA, l5, l6, l7, l8, bB, l9, ma, mb int32
	var mc, md, me, dp, dq, bO int32
	var mf, mg, mh int64
	dr = m.G0
	b = dr - 4272
	m.G0 = b
	if l3 <= 60 {
		goto d
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ds != 36 {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if dt != 50 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((cc-123)&255) < 230 {
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[0]))))
	if bP == 0 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if du != 36 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((bQ-52)&255) < 252 {
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if base.B2i32(uint32((bR-58)&255) < 246)|base.B2i32(bQ == 51)&base.B2i32(49 < uint32(bR)) != 0 {
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dv == 36 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	bO = 0
c:
	m.G0 = b + 4272
	m.StepsLeft = g
	return bO
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 68
	bO = 0
	goto c
e:
	cd = int32(1) << (uint(bQ*10+bR-528) % 32)
	if uint32(cd) < uint32(l4) {
		goto a
	}
	R = b + 4248
	bC = 0
	N = l1 + 7
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ce = dw - 32
	if 95 < uint32(ce) {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[2]))))
	if 63 < uint32(cf) {
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	cg = dx - 32
	if 95 < uint32(cg) {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[2]))))
	if 63 < uint32(bS) {
		goto a
	}
	bT = b + 8 + bC
	dy = cf<<2 | int32(uint32(bS)>>4)
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[3]))) = uint8(dy)
	if 14 < uint32(bC) {
		goto g
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ch = dz - 32
	if 95 < uint32(ch) {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[2]))))
	if 63 < uint32(bU) {
		goto a
	}
	dA = bS<<4 | int32(uint32(bU)>>2)
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[4]))) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	ci = dB - 32
	if 95 < uint32(ci) {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[2]))))
	if 63 < uint32(cj) {
		goto a
	}
	dC = cj | bU<<6
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[5]))) = uint8(dC)
	bC = bC + 3
	N = N + 4
	goto f
g:
	bD = R
	ck = 4
h:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bD)))
	cm = 16711935
	*(*int32)(unsafe.Add(a, uint32(bD))) = base.I32_rotr(cl&cm, int32(8)) | base.I32_rotr(cl, int32(24))&cm
	cn = ck - 1
	if cn != 0 {
		bD = bD + 4
		ck = cn
		goto h
	}
	bV = 0
	dD = m.G0
	O = dD - 16
	co = l0
	bE = bV
	bF = bV
	bW = bV
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if bE != 18 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	cy = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dH ^ (cy-(bF&65535|int32(uint32(bF)>>16)))&(bP<<15&(bW<<9))&cy
	base.MemoryCopy(m, b+8, int32(9225148), int32(4096))
	d = b + 1032
	e = b + 2056
	f = b + 3080
	cz = 0
	b2 = cz
	bH = b + 4108
	b3 = 0
	bI = cz
k:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if 18 <= uint32(bI) {
		goto l
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	dn = 8
	H = b + dn
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	r = 2
	do = R + bI&r<<(uint(r)%32)
	k2 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	k4 = *(*int32)(unsafe.Add(a, uint32(do)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	bm = k4 ^ k5 ^ b3
	I = 22
	k = 1020
	k6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(I)%32))&k+H)))
	J = 14
	k7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bm)>>(uint(J)%32))&k)))
	K = 6
	k8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bm)>>(uint(K)%32))&k)))
	k9 = *(*int32)(unsafe.Add(a, uint32(f+bm<<(uint(r)%32)&k)))
	bn = b2 ^ (k2 ^ k3 ^ (k6 + k7 ^ k8 + k9))
	la = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(I)%32))&k+H)))
	lb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bn)>>(uint(J)%32))&k)))
	lc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bn)>>(uint(K)%32))&k)))
	ld = *(*int32)(unsafe.Add(a, uint32(f+bn<<(uint(r)%32)&k)))
	bo = k1 ^ (la + lb ^ lc + ld) ^ bm
	le = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(I)%32))&k+H)))
	lf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bo)>>(uint(J)%32))&k)))
	lg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bo)>>(uint(K)%32))&k)))
	lh = *(*int32)(unsafe.Add(a, uint32(f+bo<<(uint(r)%32)&k)))
	bp = k0 ^ (le + lf ^ lg + lh) ^ bn
	li = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(I)%32))&k+H)))
	lj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bp)>>(uint(J)%32))&k)))
	lk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bp)>>(uint(K)%32))&k)))
	ll = *(*int32)(unsafe.Add(a, uint32(f+bp<<(uint(r)%32)&k)))
	bq = kZ ^ (li + lj ^ lk + ll) ^ bo
	lm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(I)%32))&k+H)))
	ln = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bq)>>(uint(J)%32))&k)))
	lo = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bq)>>(uint(K)%32))&k)))
	lp = *(*int32)(unsafe.Add(a, uint32(f+bq<<(uint(r)%32)&k)))
	br = kY ^ (lm + ln ^ lo + lp) ^ bp
	lq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(I)%32))&k+H)))
	lr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(br)>>(uint(J)%32))&k)))
	ls = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(br)>>(uint(K)%32))&k)))
	lt = *(*int32)(unsafe.Add(a, uint32(f+br<<(uint(r)%32)&k)))
	bs = kX ^ (lq + lr ^ ls + lt) ^ bq
	lu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(I)%32))&k+H)))
	lv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bs)>>(uint(J)%32))&k)))
	lw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>(uint(K)%32))&k)))
	lx = *(*int32)(unsafe.Add(a, uint32(f+bs<<(uint(r)%32)&k)))
	bt = kW ^ (lu + lv ^ lw + lx) ^ br
	ly = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(I)%32))&k+H)))
	lz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bt)>>(uint(J)%32))&k)))
	lA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bt)>>(uint(K)%32))&k)))
	lB = *(*int32)(unsafe.Add(a, uint32(f+bt<<(uint(r)%32)&k)))
	bu = kV ^ (ly + lz ^ lA + lB) ^ bs
	lC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(I)%32))&k+H)))
	lD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bu)>>(uint(J)%32))&k)))
	lE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>(uint(K)%32))&k)))
	lF = *(*int32)(unsafe.Add(a, uint32(f+bu<<(uint(r)%32)&k)))
	bv = kU ^ (lC + lD ^ lE + lF) ^ bt
	lG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(I)%32))&k+H)))
	lH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bv)>>(uint(J)%32))&k)))
	lI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bv)>>(uint(K)%32))&k)))
	lJ = *(*int32)(unsafe.Add(a, uint32(f+bv<<(uint(r)%32)&k)))
	bw = kT ^ (lG + lH ^ lI + lJ) ^ bu
	lK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(I)%32))&k+H)))
	lL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bw)>>(uint(J)%32))&k)))
	lM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>(uint(K)%32))&k)))
	lN = *(*int32)(unsafe.Add(a, uint32(f+bw<<(uint(r)%32)&k)))
	bx = kS ^ (lK + lL ^ lM + lN) ^ bv
	lO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(I)%32))&k+H)))
	lP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bx)>>(uint(J)%32))&k)))
	lQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bx)>>(uint(K)%32))&k)))
	lR = *(*int32)(unsafe.Add(a, uint32(f+bx<<(uint(r)%32)&k)))
	by = kR ^ (lO + lP ^ lQ + lR) ^ bw
	lS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(I)%32))&k+H)))
	lT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(by)>>(uint(J)%32))&k)))
	lU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(by)>>(uint(K)%32))&k)))
	lV = *(*int32)(unsafe.Add(a, uint32(f+by<<(uint(r)%32)&k)))
	bz = kQ ^ (lS + lT ^ lU + lV) ^ bx
	lW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(I)%32))&k+H)))
	lX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bz)>>(uint(J)%32))&k)))
	lY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bz)>>(uint(K)%32))&k)))
	lZ = *(*int32)(unsafe.Add(a, uint32(f+bz<<(uint(r)%32)&k)))
	bA = kP ^ (lW + lX ^ lY + lZ) ^ by
	l5 = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bA)>>(uint(I)%32))&k)))
	l6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bA)>>(uint(J)%32))&k)))
	l7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bA)>>(uint(K)%32))&k)))
	l8 = *(*int32)(unsafe.Add(a, uint32(f+bA<<(uint(r)%32)&k)))
	bB = kO ^ (l5 + l6 ^ l7 + l8) ^ bz
	l9 = *(*int32)(unsafe.Add(a, uint32(f+bB<<(uint(r)%32)&k)))
	ma = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bB)>>(uint(K)%32))&k)))
	mb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(I)%32))&k+H)))
	mc = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bB)>>(uint(J)%32))&k)))
	md = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	me = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	dp = me ^ bB
	*(*int32)(unsafe.Add(a, uint32(bH-4))) = dp
	dq = md ^ (l9 + (ma ^ (mb + mc))) ^ bA
	*(*int32)(unsafe.Add(a, uint32(bH))) = dq
	b2 = dq
	bH = bH + dn
	b3 = dp
	bI = bI + r
	goto k
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	bO = 0
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	bX = 0
	bG = bX
	P = co
	bY = bX
	bZ = bX
	b0 = bW
m:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if bG == 4 {
		b1 = bE << 2
		cx = *(*int32)(unsafe.Add(a, uint32(O+8+bP&1<<2)))
		*(*int32)(unsafe.Add(a, uint32(b+4176+b1))) = cx
		dG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[24])))
		*(*int32)(unsafe.Add(a, uint32(b+4104+b1))) = cx ^ dG
		co = P
		bE = bE + 1
		bF = bY ^ bZ | bF
		bW = b0
		goto i
	}
	cp = 8
	cq = bZ << (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cq
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cr = cq | dE
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cr
	cs = bY << (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cs
	ct = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	cu = cs | ct
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cu
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dF != 0 {
		goto n
	}
	cv = l0
o:
	if bG != 0 {
		goto p
	}
	cw = 0
q:
	bG = bG + 1
	P = cv
	bY = cu
	bZ = cr
	b0 = cw | b0
	goto m
n:
	cv = P + 1
	goto o
p:
	cw = ct & 128
	goto q
r:
	bO = l2
	goto c
l:
	cA = b2
	cB = b3
	bJ = 0
s:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	cC = 8
	l = b + cC
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	S = dW ^ (dX ^ cB)
	n = 22
	c = 1020
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(n)%32))&c+l)))
	o = 14
	dZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(S)>>(uint(o)%32))&c)))
	p = 6
	d0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(S)>>(uint(p)%32))&c)))
	q = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(f+S<<(uint(q)%32)&c)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	T = dY + dZ ^ d0 + d1 ^ (d2 ^ (d3 ^ cA))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(n)%32))&c+l)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(T)>>(uint(o)%32))&c)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(T)>>(uint(p)%32))&c)))
	d7 = *(*int32)(unsafe.Add(a, uint32(f+T<<(uint(q)%32)&c)))
	U = dV ^ (d4 + d5 ^ d6 + d7) ^ S
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(n)%32))&c+l)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(U)>>(uint(o)%32))&c)))
	ea = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(U)>>(uint(p)%32))&c)))
	eb = *(*int32)(unsafe.Add(a, uint32(f+U<<(uint(q)%32)&c)))
	V = dU ^ (d8 + d9 ^ ea + eb) ^ T
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(n)%32))&c+l)))
	ed = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(V)>>(uint(o)%32))&c)))
	ee = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(V)>>(uint(p)%32))&c)))
	ef = *(*int32)(unsafe.Add(a, uint32(f+V<<(uint(q)%32)&c)))
	W = dT ^ (ec + ed ^ ee + ef) ^ U
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(n)%32))&c+l)))
	eh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(W)>>(uint(o)%32))&c)))
	ei = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(W)>>(uint(p)%32))&c)))
	ej = *(*int32)(unsafe.Add(a, uint32(f+W<<(uint(q)%32)&c)))
	X = dS ^ (eg + eh ^ ei + ej) ^ V
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(n)%32))&c+l)))
	el = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(X)>>(uint(o)%32))&c)))
	em = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(X)>>(uint(p)%32))&c)))
	en = *(*int32)(unsafe.Add(a, uint32(f+X<<(uint(q)%32)&c)))
	Y = dR ^ (ek + el ^ em + en) ^ W
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(n)%32))&c+l)))
	ep = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Y)>>(uint(o)%32))&c)))
	eq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Y)>>(uint(p)%32))&c)))
	er = *(*int32)(unsafe.Add(a, uint32(f+Y<<(uint(q)%32)&c)))
	Z = dQ ^ (eo + ep ^ eq + er) ^ X
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(n)%32))&c+l)))
	et = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Z)>>(uint(o)%32))&c)))
	eu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Z)>>(uint(p)%32))&c)))
	ev = *(*int32)(unsafe.Add(a, uint32(f+Z<<(uint(q)%32)&c)))
	aa = dP ^ (es + et ^ eu + ev) ^ Y
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(n)%32))&c+l)))
	ex = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aa)>>(uint(o)%32))&c)))
	ey = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aa)>>(uint(p)%32))&c)))
	ez = *(*int32)(unsafe.Add(a, uint32(f+aa<<(uint(q)%32)&c)))
	ab = dO ^ (ew + ex ^ ey + ez) ^ Z
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(n)%32))&c+l)))
	eB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ab)>>(uint(o)%32))&c)))
	eC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ab)>>(uint(p)%32))&c)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+ab<<(uint(q)%32)&c)))
	ac = dN ^ (eA + eB ^ eC + eD) ^ aa
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(n)%32))&c+l)))
	eF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ac)>>(uint(o)%32))&c)))
	eG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ac)>>(uint(p)%32))&c)))
	eH = *(*int32)(unsafe.Add(a, uint32(f+ac<<(uint(q)%32)&c)))
	ad = dM ^ (eE + eF ^ eG + eH) ^ ab
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(n)%32))&c+l)))
	eJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ad)>>(uint(o)%32))&c)))
	eK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ad)>>(uint(p)%32))&c)))
	eL = *(*int32)(unsafe.Add(a, uint32(f+ad<<(uint(q)%32)&c)))
	ae = dL ^ (eI + eJ ^ eK + eL) ^ ac
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(n)%32))&c+l)))
	eN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ae)>>(uint(o)%32))&c)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ae)>>(uint(p)%32))&c)))
	eP = *(*int32)(unsafe.Add(a, uint32(f+ae<<(uint(q)%32)&c)))
	af = dK ^ (eM + eN ^ eO + eP) ^ ad
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(n)%32))&c+l)))
	eR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(af)>>(uint(o)%32))&c)))
	eS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(af)>>(uint(p)%32))&c)))
	eT = *(*int32)(unsafe.Add(a, uint32(f+af<<(uint(q)%32)&c)))
	ag = dJ ^ (eQ + eR ^ eS + eT) ^ ae
	eU = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ag)>>(uint(n)%32))&c)))
	eV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ag)>>(uint(o)%32))&c)))
	eW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ag)>>(uint(p)%32))&c)))
	eX = *(*int32)(unsafe.Add(a, uint32(f+ag<<(uint(q)%32)&c)))
	ah = dI ^ (eU + eV ^ eW + eX) ^ af
	eY = *(*int32)(unsafe.Add(a, uint32(f+ah<<(uint(q)%32)&c)))
	eZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ah)>>(uint(p)%32))&c)))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(n)%32))&c+l)))
	e1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ah)>>(uint(o)%32))&c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	bK = l + bJ
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	cD = e3 ^ ah
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD
	cE = e2 ^ (eY + (eZ ^ (e1 + e0))) ^ ag
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = cE
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ai = fi ^ fj ^ cD
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(n)%32))&c+l)))
	fl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ai)>>(uint(o)%32))&c)))
	fm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ai)>>(uint(p)%32))&c)))
	fn = *(*int32)(unsafe.Add(a, uint32(f+ai<<(uint(q)%32)&c)))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	aj = fk + fl ^ fm + fn ^ (fo ^ fp) ^ cE
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(n)%32))&c+l)))
	fr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aj)>>(uint(o)%32))&c)))
	fs = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aj)>>(uint(p)%32))&c)))
	ft = *(*int32)(unsafe.Add(a, uint32(f+aj<<(uint(q)%32)&c)))
	ak = fh ^ (fq + fr ^ fs + ft) ^ ai
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(n)%32))&c+l)))
	fv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ak)>>(uint(o)%32))&c)))
	fw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ak)>>(uint(p)%32))&c)))
	fx = *(*int32)(unsafe.Add(a, uint32(f+ak<<(uint(q)%32)&c)))
	al = fg ^ (fu + fv ^ fw + fx) ^ aj
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(n)%32))&c+l)))
	fz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(al)>>(uint(o)%32))&c)))
	fA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(al)>>(uint(p)%32))&c)))
	fB = *(*int32)(unsafe.Add(a, uint32(f+al<<(uint(q)%32)&c)))
	am = ff ^ (fy + fz ^ fA + fB) ^ ak
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(n)%32))&c+l)))
	fD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(am)>>(uint(o)%32))&c)))
	fE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(am)>>(uint(p)%32))&c)))
	fF = *(*int32)(unsafe.Add(a, uint32(f+am<<(uint(q)%32)&c)))
	an = fe ^ (fC + fD ^ fE + fF) ^ al
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(n)%32))&c+l)))
	fH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(an)>>(uint(o)%32))&c)))
	fI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(an)>>(uint(p)%32))&c)))
	fJ = *(*int32)(unsafe.Add(a, uint32(f+an<<(uint(q)%32)&c)))
	ao = fd ^ (fG + fH ^ fI + fJ) ^ am
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(n)%32))&c+l)))
	fL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ao)>>(uint(o)%32))&c)))
	fM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ao)>>(uint(p)%32))&c)))
	fN = *(*int32)(unsafe.Add(a, uint32(f+ao<<(uint(q)%32)&c)))
	ap = fc ^ (fK + fL ^ fM + fN) ^ an
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(n)%32))&c+l)))
	fP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ap)>>(uint(o)%32))&c)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap)>>(uint(p)%32))&c)))
	fR = *(*int32)(unsafe.Add(a, uint32(f+ap<<(uint(q)%32)&c)))
	aq = fb ^ (fO + fP ^ fQ + fR) ^ ao
	fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(n)%32))&c+l)))
	fT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aq)>>(uint(o)%32))&c)))
	fU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aq)>>(uint(p)%32))&c)))
	fV = *(*int32)(unsafe.Add(a, uint32(f+aq<<(uint(q)%32)&c)))
	ar = fa ^ (fS + fT ^ fU + fV) ^ ap
	fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(n)%32))&c+l)))
	fX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ar)>>(uint(o)%32))&c)))
	fY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ar)>>(uint(p)%32))&c)))
	fZ = *(*int32)(unsafe.Add(a, uint32(f+ar<<(uint(q)%32)&c)))
	as = e9 ^ (fW + fX ^ fY + fZ) ^ aq
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(n)%32))&c+l)))
	f1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(as)>>(uint(o)%32))&c)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(as)>>(uint(p)%32))&c)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f+as<<(uint(q)%32)&c)))
	at = e8 ^ (f0 + f1 ^ f2 + f3) ^ ar
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(n)%32))&c+l)))
	f5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(at)>>(uint(o)%32))&c)))
	f6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(at)>>(uint(p)%32))&c)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f+at<<(uint(q)%32)&c)))
	au = e7 ^ (f4 + f5 ^ f6 + f7) ^ as
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(n)%32))&c+l)))
	f9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(au)>>(uint(o)%32))&c)))
	ga = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(au)>>(uint(p)%32))&c)))
	gb = *(*int32)(unsafe.Add(a, uint32(f+au<<(uint(q)%32)&c)))
	av = e6 ^ (f8 + f9 ^ ga + gb) ^ at
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(n)%32))&c+l)))
	gd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(av)>>(uint(o)%32))&c)))
	ge = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(av)>>(uint(p)%32))&c)))
	gf = *(*int32)(unsafe.Add(a, uint32(f+av<<(uint(q)%32)&c)))
	aw = e5 ^ (gc + gd ^ ge + gf) ^ au
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(n)%32))&c+l)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aw)>>(uint(o)%32))&c)))
	gi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aw)>>(uint(p)%32))&c)))
	gj = *(*int32)(unsafe.Add(a, uint32(f+aw<<(uint(q)%32)&c)))
	ax = e4 ^ (gg + gh ^ gi + gj) ^ av
	gk = *(*int32)(unsafe.Add(a, uint32(f+ax<<(uint(q)%32)&c)))
	gl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ax)>>(uint(p)%32))&c)))
	gm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(n)%32))&c+l)))
	gn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ax)>>(uint(o)%32))&c)))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	cF = gq ^ ax
	*(*int32)(unsafe.Add(a, uint32(bK+cC))) = cF
	cG = gp ^ (gk + (gl ^ (gm + gn))) ^ aw
	*(*int32)(unsafe.Add(a, uint32(bK+12))) = cG
	if uint32(bJ) < 4076 {
		cA = cG
		cB = cF
		bJ = bJ + 16
		goto s
	}
	cH = cd
t:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	Q = b + 4180
	b4 = 0
u:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !(18 <= uint32(b4)) {
		dl = Q - 76
		kK = *(*int32)(unsafe.Add(a, uint32(dl)))
		kL = *(*int32)(unsafe.Add(a, uint32(Q-4)))
		*(*int32)(unsafe.Add(a, uint32(dl))) = kK ^ kL
		dm = Q - 72
		kM = *(*int32)(unsafe.Add(a, uint32(dm)))
		kN = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(dm))) = kM ^ kN
		Q = Q + 8
		b4 = b4 + 2
		goto u
	}
	cI = 1
v:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	cJ = 0
	cK = cJ
	cL = cJ
	b5 = 4088
w:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	b6 = 8
	s = b + b6
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ay = gF ^ cL
	u = 22
	h = 1020
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(u)%32))&h+s)))
	v = 14
	gH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ay)>>(uint(v)%32))&h)))
	w = 6
	gI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ay)>>(uint(w)%32))&h)))
	x = 2
	gJ = *(*int32)(unsafe.Add(a, uint32(f+ay<<(uint(x)%32)&h)))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	az = gG + gH ^ gI + gJ ^ (gK ^ cK)
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(u)%32))&h+s)))
	gM = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(az)>>(uint(v)%32))&h)))
	gN = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(az)>>(uint(w)%32))&h)))
	gO = *(*int32)(unsafe.Add(a, uint32(f+az<<(uint(x)%32)&h)))
	aA = gE ^ (gL + gM ^ gN + gO) ^ ay
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(u)%32))&h+s)))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aA)>>(uint(v)%32))&h)))
	gR = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aA)>>(uint(w)%32))&h)))
	gS = *(*int32)(unsafe.Add(a, uint32(f+aA<<(uint(x)%32)&h)))
	aB = gD ^ (gP + gQ ^ gR + gS) ^ az
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(u)%32))&h+s)))
	gU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(v)%32))&h)))
	gV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aB)>>(uint(w)%32))&h)))
	gW = *(*int32)(unsafe.Add(a, uint32(f+aB<<(uint(x)%32)&h)))
	aC = gC ^ (gT + gU ^ gV + gW) ^ aA
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(u)%32))&h+s)))
	gY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(v)%32))&h)))
	gZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aC)>>(uint(w)%32))&h)))
	g0 = *(*int32)(unsafe.Add(a, uint32(f+aC<<(uint(x)%32)&h)))
	aD = gB ^ (gX + gY ^ gZ + g0) ^ aB
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(u)%32))&h+s)))
	g2 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)))
	g3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aD)>>(uint(w)%32))&h)))
	g4 = *(*int32)(unsafe.Add(a, uint32(f+aD<<(uint(x)%32)&h)))
	aE = gA ^ (g1 + g2 ^ g3 + g4) ^ aC
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(u)%32))&h+s)))
	g6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)))
	g7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aE)>>(uint(w)%32))&h)))
	g8 = *(*int32)(unsafe.Add(a, uint32(f+aE<<(uint(x)%32)&h)))
	aF = gz ^ (g5 + g6 ^ g7 + g8) ^ aD
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(u)%32))&h+s)))
	ha = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)))
	hb = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aF)>>(uint(w)%32))&h)))
	hc = *(*int32)(unsafe.Add(a, uint32(f+aF<<(uint(x)%32)&h)))
	aG = gy ^ (g9 + ha ^ hb + hc) ^ aE
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(u)%32))&h+s)))
	he = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)))
	hf = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aG)>>(uint(w)%32))&h)))
	hg = *(*int32)(unsafe.Add(a, uint32(f+aG<<(uint(x)%32)&h)))
	aH = gx ^ (hd + he ^ hf + hg) ^ aF
	hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(u)%32))&h+s)))
	hi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)))
	hj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aH)>>(uint(w)%32))&h)))
	hk = *(*int32)(unsafe.Add(a, uint32(f+aH<<(uint(x)%32)&h)))
	aI = gw ^ (hh + hi ^ hj + hk) ^ aG
	hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(u)%32))&h+s)))
	hm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)))
	hn = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aI)>>(uint(w)%32))&h)))
	ho = *(*int32)(unsafe.Add(a, uint32(f+aI<<(uint(x)%32)&h)))
	aJ = gv ^ (hl + hm ^ hn + ho) ^ aH
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(u)%32))&h+s)))
	hq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)))
	hr = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aJ)>>(uint(w)%32))&h)))
	hs = *(*int32)(unsafe.Add(a, uint32(f+aJ<<(uint(x)%32)&h)))
	aK = gu ^ (hp + hq ^ hr + hs) ^ aI
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(u)%32))&h+s)))
	hu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)))
	hv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aK)>>(uint(w)%32))&h)))
	hw = *(*int32)(unsafe.Add(a, uint32(f+aK<<(uint(x)%32)&h)))
	aL = gt ^ (ht + hu ^ hv + hw) ^ aJ
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(u)%32))&h+s)))
	hy = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)))
	hz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aL)>>(uint(w)%32))&h)))
	hA = *(*int32)(unsafe.Add(a, uint32(f+aL<<(uint(x)%32)&h)))
	aM = gs ^ (hx + hy ^ hz + hA) ^ aK
	hB = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aM)>>(uint(u)%32))&h)))
	hC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)))
	hD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aM)>>(uint(w)%32))&h)))
	hE = *(*int32)(unsafe.Add(a, uint32(f+aM<<(uint(x)%32)&h)))
	aN = gr ^ (hB + hC ^ hD + hE) ^ aL
	hF = *(*int32)(unsafe.Add(a, uint32(f+aN<<(uint(x)%32)&h)))
	hG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aN)>>(uint(w)%32))&h)))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(u)%32))&h+s)))
	hI = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	cM = b5 + s
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	b7 = hK ^ aN
	*(*int32)(unsafe.Add(a, uint32(cM+b6))) = b7
	b8 = hJ ^ (hF + (hG ^ (hH + hI))) ^ aM
	*(*int32)(unsafe.Add(a, uint32(cM+12))) = b8
	cN = b5 + b6
	if uint32(cN) < 4160 {
		cK = b8
		cL = b7
		b5 = cN
		goto w
	}
	cO = b8
	cP = b7
	bL = 0
x:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	cQ = 8
	t = b + cQ
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	aO = hZ ^ cP
	y = 22
	i = 1020
	h0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(y)%32))&i+t)))
	z = 14
	h1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(z)%32))&i)))
	A = 6
	h2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aO)>>(uint(A)%32))&i)))
	B = 2
	h3 = *(*int32)(unsafe.Add(a, uint32(f+aO<<(uint(B)%32)&i)))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	aP = h0 + h1 ^ h2 + h3 ^ (h4 ^ cO)
	h5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(y)%32))&i+t)))
	h6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(z)%32))&i)))
	h7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aP)>>(uint(A)%32))&i)))
	h8 = *(*int32)(unsafe.Add(a, uint32(f+aP<<(uint(B)%32)&i)))
	aQ = hY ^ (h5 + h6 ^ h7 + h8) ^ aO
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(y)%32))&i+t)))
	ia = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(z)%32))&i)))
	ib = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aQ)>>(uint(A)%32))&i)))
	ic = *(*int32)(unsafe.Add(a, uint32(f+aQ<<(uint(B)%32)&i)))
	aR = hX ^ (h9 + ia ^ ib + ic) ^ aP
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(y)%32))&i+t)))
	ie = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(z)%32))&i)))
	ig = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aR)>>(uint(A)%32))&i)))
	ih = *(*int32)(unsafe.Add(a, uint32(f+aR<<(uint(B)%32)&i)))
	aS = hW ^ (id + ie ^ ig + ih) ^ aQ
	ii = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(y)%32))&i+t)))
	ij = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(z)%32))&i)))
	ik = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(A)%32))&i)))
	il = *(*int32)(unsafe.Add(a, uint32(f+aS<<(uint(B)%32)&i)))
	aT = hV ^ (ii + ij ^ ik + il) ^ aR
	im = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(y)%32))&i+t)))
	in = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(z)%32))&i)))
	io = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(A)%32))&i)))
	ip = *(*int32)(unsafe.Add(a, uint32(f+aT<<(uint(B)%32)&i)))
	aU = hU ^ (im + in ^ io + ip) ^ aS
	iq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(y)%32))&i+t)))
	ir = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(z)%32))&i)))
	is = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(A)%32))&i)))
	it = *(*int32)(unsafe.Add(a, uint32(f+aU<<(uint(B)%32)&i)))
	aV = hT ^ (iq + ir ^ is + it) ^ aT
	iu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(y)%32))&i+t)))
	iv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(z)%32))&i)))
	iw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)))
	ix = *(*int32)(unsafe.Add(a, uint32(f+aV<<(uint(B)%32)&i)))
	aW = hS ^ (iu + iv ^ iw + ix) ^ aU
	iy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(y)%32))&i+t)))
	iz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(z)%32))&i)))
	iA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)))
	iB = *(*int32)(unsafe.Add(a, uint32(f+aW<<(uint(B)%32)&i)))
	aX = hR ^ (iy + iz ^ iA + iB) ^ aV
	iC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(y)%32))&i+t)))
	iD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(z)%32))&i)))
	iE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)))
	iF = *(*int32)(unsafe.Add(a, uint32(f+aX<<(uint(B)%32)&i)))
	aY = hQ ^ (iC + iD ^ iE + iF) ^ aW
	iG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(y)%32))&i+t)))
	iH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(z)%32))&i)))
	iI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)))
	iJ = *(*int32)(unsafe.Add(a, uint32(f+aY<<(uint(B)%32)&i)))
	aZ = hP ^ (iG + iH ^ iI + iJ) ^ aX
	iK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(y)%32))&i+t)))
	iL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(z)%32))&i)))
	iM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)))
	iN = *(*int32)(unsafe.Add(a, uint32(f+aZ<<(uint(B)%32)&i)))
	a0 = hO ^ (iK + iL ^ iM + iN) ^ aY
	iO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(y)%32))&i+t)))
	iP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(z)%32))&i)))
	iQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)))
	iR = *(*int32)(unsafe.Add(a, uint32(f+a0<<(uint(B)%32)&i)))
	a1 = hN ^ (iO + iP ^ iQ + iR) ^ aZ
	iS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(y)%32))&i+t)))
	iT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(z)%32))&i)))
	iU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)))
	iV = *(*int32)(unsafe.Add(a, uint32(f+a1<<(uint(B)%32)&i)))
	a2 = hM ^ (iS + iT ^ iU + iV) ^ a0
	iW = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(a2)>>(uint(y)%32))&i)))
	iX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(z)%32))&i)))
	iY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f+a2<<(uint(B)%32)&i)))
	a3 = hL ^ (iW + iX ^ iY + iZ) ^ a1
	i0 = *(*int32)(unsafe.Add(a, uint32(f+a3<<(uint(B)%32)&i)))
	i1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)))
	i2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(y)%32))&i+t)))
	i3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a3)>>(uint(z)%32))&i)))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	cR = bL + t
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	cS = i5 ^ a3
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = i4 ^ (i0 + (i1 ^ (i2 + i3))) ^ a2
	*(*int32)(unsafe.Add(a, uint32(cR+4))) = cT
	if uint32(bL) < 4084 {
		cO = cT
		cP = cS
		bL = bL + cQ
		goto x
	}
	if cI != 0 {
		goto y
	}
	c0 = cH - 1
	if c0 != 0 {
		cH = c0
		goto t
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	a4 = 0
z:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(a4) <= 5 {
		goto A
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = kA
	mf = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mh
	kB = int32(*(*int8)(unsafe.Add(a, uint32(l1)+28)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+uint32(_consts[29]))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC&48)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+28)) = uint8(kD)
	bM = R
	da = 6
B:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	dc = 16711935
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_rotr(db&dc, int32(8)) | base.I32_rotr(db, int32(24))&dc
	dd = da - 1
	if dd != 0 {
		bM = bM + 4
		da = dd
		goto B
	}
	de = 0
	ca = de
	bN = de
C:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	bl = ca + l2
	cb = b + 8 + bN
	df = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[3]))))
	dg = 2
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(df)>>(uint(dg)%32)))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+29))) = uint8(kE)
	dh = 4
	di = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[4]))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(df<<(uint(dh)%32)&48|int32(uint32(di)>>(uint(dh)%32)))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+30))) = uint8(kF)
	dj = di << (uint(dg) % 32) & 60
	if bN != 21 {
		goto D
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kI)
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+60)) = uint8(kJ)
	goto r
y:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	L = b + 4116
	b9 = 0
E:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !(uint32(b9) <= 15) {
		jc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jc ^ cV
		jd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = jd ^ cU
		cI = 0
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i8 ^ i6
	cW = L - 12
	i9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = i9 ^ cV
	cX = L - 8
	ja = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ja ^ cU
	cY = 4
	cZ = L - cY
	jb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jb ^ i7
	L = L + 16
	b9 = b9 + cY
	goto E
A:
	c1 = 2
	c2 = a4 << (uint(c1) % 32)
	jw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[31])))
	c3 = (a4 | 1) << (uint(c1) % 32)
	jx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[31])))
	c4 = -64
	c5 = jw
	c6 = jx
F:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	C = b + 8
	a5 = c5 ^ jv
	D = 22
	j = 1020
	jy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(D)%32))&j+C)))
	E = 14
	jz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a5)>>(uint(E)%32))&j)))
	F = 6
	jA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(F)%32))&j)))
	G = 2
	jB = *(*int32)(unsafe.Add(a, uint32(f+a5<<(uint(G)%32)&j)))
	a6 = jy + jz ^ jA + jB ^ (c6 ^ ju)
	jC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(D)%32))&j+C)))
	jD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a6)>>(uint(E)%32))&j)))
	jE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(F)%32))&j)))
	jF = *(*int32)(unsafe.Add(a, uint32(f+a6<<(uint(G)%32)&j)))
	a7 = jt ^ (jC + jD ^ jE + jF) ^ a5
	jG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(D)%32))&j+C)))
	jH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a7)>>(uint(E)%32))&j)))
	jI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(F)%32))&j)))
	jJ = *(*int32)(unsafe.Add(a, uint32(f+a7<<(uint(G)%32)&j)))
	a8 = js ^ (jG + jH ^ jI + jJ) ^ a6
	jK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(D)%32))&j+C)))
	jL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a8)>>(uint(E)%32))&j)))
	jM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(F)%32))&j)))
	jN = *(*int32)(unsafe.Add(a, uint32(f+a8<<(uint(G)%32)&j)))
	a9 = jr ^ (jK + jL ^ jM + jN) ^ a7
	jO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(D)%32))&j+C)))
	jP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a9)>>(uint(E)%32))&j)))
	jQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(F)%32))&j)))
	jR = *(*int32)(unsafe.Add(a, uint32(f+a9<<(uint(G)%32)&j)))
	ba = jq ^ (jO + jP ^ jQ + jR) ^ a8
	jS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(D)%32))&j+C)))
	jT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ba)>>(uint(E)%32))&j)))
	jU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(F)%32))&j)))
	jV = *(*int32)(unsafe.Add(a, uint32(f+ba<<(uint(G)%32)&j)))
	bb = jp ^ (jS + jT ^ jU + jV) ^ a9
	jW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(D)%32))&j+C)))
	jX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bb)>>(uint(E)%32))&j)))
	jY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(F)%32))&j)))
	jZ = *(*int32)(unsafe.Add(a, uint32(f+bb<<(uint(G)%32)&j)))
	bc = jo ^ (jW + jX ^ jY + jZ) ^ ba
	j0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(D)%32))&j+C)))
	j1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bc)>>(uint(E)%32))&j)))
	j2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(F)%32))&j)))
	j3 = *(*int32)(unsafe.Add(a, uint32(f+bc<<(uint(G)%32)&j)))
	bd = jn ^ (j0 + j1 ^ j2 + j3) ^ bb
	j4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(D)%32))&j+C)))
	j5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bd)>>(uint(E)%32))&j)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(F)%32))&j)))
	j7 = *(*int32)(unsafe.Add(a, uint32(f+bd<<(uint(G)%32)&j)))
	be = jm ^ (j4 + j5 ^ j6 + j7) ^ bc
	j8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(D)%32))&j+C)))
	j9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(be)>>(uint(E)%32))&j)))
	ka = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(F)%32))&j)))
	kb = *(*int32)(unsafe.Add(a, uint32(f+be<<(uint(G)%32)&j)))
	bf = jl ^ (j8 + j9 ^ ka + kb) ^ bd
	kc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(D)%32))&j+C)))
	kd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bf)>>(uint(E)%32))&j)))
	ke = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(F)%32))&j)))
	kf = *(*int32)(unsafe.Add(a, uint32(f+bf<<(uint(G)%32)&j)))
	bg = jk ^ (kc + kd ^ ke + kf) ^ be
	kg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(D)%32))&j+C)))
	kh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bg)>>(uint(E)%32))&j)))
	ki = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(F)%32))&j)))
	kj = *(*int32)(unsafe.Add(a, uint32(f+bg<<(uint(G)%32)&j)))
	bh = jj ^ (kg + kh ^ ki + kj) ^ bf
	kk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(D)%32))&j+C)))
	kl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bh)>>(uint(E)%32))&j)))
	km = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(F)%32))&j)))
	kn = *(*int32)(unsafe.Add(a, uint32(f+bh<<(uint(G)%32)&j)))
	bi = ji ^ (kk + kl ^ km + kn) ^ bg
	ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(D)%32))&j+C)))
	kp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bi)>>(uint(E)%32))&j)))
	kq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(F)%32))&j)))
	kr = *(*int32)(unsafe.Add(a, uint32(f+bi<<(uint(G)%32)&j)))
	bj = jh ^ (ko + kp ^ kq + kr) ^ bh
	ks = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(D)%32))&j+C)))
	kt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bj)>>(uint(E)%32))&j)))
	ku = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bj)>>(uint(F)%32))&j)))
	kv = *(*int32)(unsafe.Add(a, uint32(f+bj<<(uint(G)%32)&j)))
	bk = jg ^ (ks + kt ^ ku + kv) ^ bi
	kw = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bk)>>(uint(D)%32))&j)))
	kx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bk)>>(uint(E)%32))&j)))
	ky = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bk)>>(uint(F)%32))&j)))
	kz = *(*int32)(unsafe.Add(a, uint32(f+bk<<(uint(G)%32)&j)))
	c7 = jf ^ (kw + kx ^ ky + kz) ^ bj
	c8 = bk ^ je
	c9 = c4 + 1
	if c9 != 0 {
		c4 = c9
		c5 = c8
		c6 = c7
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R+c3))) = c7
	*(*int32)(unsafe.Add(a, uint32(R+c2))) = c8
	a4 = a4 + 2
	goto z
D:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[5]))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(dk&63)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+32))) = uint8(kG)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(dk)>>6))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kH)
	ca = ca + 4
	bN = bN + 3
	goto C
}
func Fn2019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Ov, q, dF, Ow, Ox, Oy, c, Oz, e6, OA, e7, OB, u4, e8, OC int32
	var ld, cc, u5, u6, u7, u8, le, u9, va, vb, lf, vc, vd, OD, dG, j int32
	var OE, OF, OG, ve, lg, v, n, vf, vg, w, lh, vh, OH, li, vi, vj int32
	var dH, OI, lj, dI, OJ, vk, lk, e9, dJ, ll, vl, OK, lm, vm, vn, dK int32
	var OL, ln, dL, OM, vo, lo, lp, vp, ON, lq, vq, vr, dM, OO, lr, dN int32
	var OP, vs, ls, lt, vt, OQ, lu, vu, vv, dO, OR, lv, dP, OS, vw, lw int32
	var lx, vx, OT, ly, vy, vz, dQ, OU, lz, dR, OV, vA, lA, lB, vB, OW int32
	var lC, vC, vD, dS, OX, lD, dT, OY, vE, lE, C, dU, vF, vG, lF, OZ int32
	var vH, fa, vI, O0, O1, vJ, vK, vL, vM, vN, O2, O3, O4, O5, fb, O6 int32
	var O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm int32
	var Pn, dV, cd, fc, vO, aB, lG, vP, Po, lH, vQ, vR, dW, Pp, lI, dX int32
	var Pq, vS, lJ, fd, ce, dY, dZ, lK, vT, Pr, lL, vU, vV, d0, Ps, lM int32
	var d1, Pt, vW, lN, Pu, Pv, fe, cf, d2, ff, vX, fg, lO, vY, fh, vZ int32
	var v0, fi, lP, v1, fj, v2, fk, lQ, v3, v4, fl, v5, v6, aC, bA, d3 int32
	var bB, Pw, fm, lR, fn, lS, v7, lT, v8, v9, lU, fo, fp, fq, cg, ch int32
	var ci, fr, wa, fs, wb, lV, wc, wd, we, ft, fu, Px, wf, Py, wg, wh int32
	var wi, wj, lW, wk, wl, wm, lX, wn, wo, Pz, PA, D, u, d4, wp, wq int32
	var lY, PB, wr, fv, ws, PC, PD, wt, wu, wv, ww, wx, PE, PF, PG, PH int32
	var fw, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, PV, PW int32
	var PX, PY, PZ, d5, wy, lZ, wz, P0, l2, wA, wB, d6, P1, l3, d7, P2 int32
	var wC, l4, fx, d8, l5, wD, P3, l6, wE, wF, d9, P4, l7, ea, P5, wG int32
	var l8, wH, P6, l9, wI, P7, ma, wJ, wK, eb, P8, mb, ec, P9, wL, mc int32
	var Qa, md, wM, Qb, me, wN, wO, ed, Qc, mf, ee, Qd, wP, mg, fy, ef int32
	var mh, wQ, Qe, mi, wR, wS, eg, Qf, mj, eh, Qg, wT, mk, ml, wU, Qh int32
	var mm, wV, wW, ei, Qi, mn, ej, Qj, wX, mo, wY, E, ek, wZ, w0, mp int32
	var Qk, w1, fz, w2, Ql, Qm, w3, w4, w5, w6, w7, Qn, Qo, Qp, Qq, fA int32
	var Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC, QD, QE, QF, QG int32
	var QH, QI, QJ, QK, QL, mq, mr, ms, QM, w8, QN, QO, QP, mt, mu, mv int32
	var QQ, w9, QR, QS, QT, mw, mx, my, QU, xa, QV, QW, QX, mz, mA, mB int32
	var QY, xb, QZ, Q0, Q1, mC, mD, mE, Q2, xc, Q3, mF, mG, mH, Q4, xd int32
	var Q5, xe, xf, xg, xh, mI, xi, xj, xk, mJ, xl, xm, Q6, el, em, Q7 int32
	var xn, Q8, Q9, H, Ra, Rb, d, xo, xp, xq, Rc, mK, xr, en, xs, xt int32
	var mL, fB, mM, mN, xu, xv, mO, xw, xx, xy, xz, xA, xB, Rd, xC, Re int32
	var xD, xE, xF, xG, mP, aw, xH, Rf, Rg, aD, mQ, Rh, Ri, mR, mS, xI int32
	var Rj, xJ, xK, xL, mT, mU, Rk, mV, xM, fC, xN, Rl, fD, Rm, fE, Rn int32
	var xO, fF, Ro, mW, cj, xP, xQ, xR, xS, mX, xT, xU, xV, mY, xW, xX int32
	var Rp, eo, h, xY, xZ, Rq, Rr, mZ, x0, m0, m1, F, m2, m3, m4, x1 int32
	var r, x2, fG, fH, Rs, O, m5, m6, m7, x, fI, m8, x3, bC, x4, ck int32
	var aE, x5, fJ, m9, fK, x6, x7, na, x8, fL, nb, x9, nc, ya, fM, nd int32
	var fN, ne, yb, bD, yc, cl, aF, yd, fO, nf, fP, ye, yf, ng, yg, fQ int32
	var nh, yh, ni, yi, fR, nj, k, fS, nk, yj, bE, yk, cm, aG, yl, fT int32
	var nl, fU, ym, yn, nm, yo, fV, nn, yp, no, yq, fW, np, fX, nq, yr int32
	var bF, ys, cn, aH, yt, fY, nr, fZ, yu, yv, ns, yw, f0, nt, yx, nu int32
	var yy, f1, nv, f2, nw, yz, bG, yA, co, aI, yB, f3, nx, f4, yC, yD int32
	var ny, yE, f5, nz, yF, nA, yG, f6, nB, cp, cq, f, nC, f7, yH, yI int32
	var yJ, ep, bH, f8, Y, f9, nD, yK, bI, yL, cr, aJ, yM, ga, nE, gb int32
	var yN, yO, nF, yP, gc, nG, yQ, nH, yR, gd, nI, Z, ge, nJ, yS, bJ int32
	var yT, cs, aK, yU, gf, nK, gg, yV, yW, nL, yX, gh, nM, yY, nN, yZ int32
	var gi, nO, gj, gk, aa, gl, nP, y0, bK, y1, ct, aL, y2, gm, nQ, gn int32
	var y3, y4, nR, y5, gp, nS, y6, nT, y7, gq, nU, ab, gr, nV, y8, bL int32
	var y9, cu, aM, za, gs, nW, gt, zb, zc, nX, zd, gu, nY, ze, nZ, zf int32
	var gv, n0, bM, n1, gw, zg, zh, zi, eq, n2, ac, gx, n3, zj, bN, zk int32
	var cv, aN, zl, gy, n4, gz, zm, zn, n5, zo, gA, n6, zp, n7, zq, gB int32
	var n8, bO, cw, n9, gC, zr, zs, zt, er, Rt, Ru, oa, zu, J, es, gD int32
	var zv, ob, Rv, ad, gE, oc, zw, bP, zx, cx, aO, zy, gF, od, gG, zz int32
	var zA, oe, zB, gH, of, zC, og, zD, gI, oh, bQ, oi, gJ, zE, zF, zG int32
	var et, cy, aP, Rw, zH, Rx, zI, ae, gK, oj, zJ, bR, zK, cz, aQ, zL int32
	var gL, ok, gM, zM, zN, ol, zO, gN, om, zP, on, zQ, gO, oo, gP, af int32
	var gQ, op, zR, bS, zS, cA, aR, zT, gR, oq, gS, zU, zV, or, zW, gT int32
	var os, zX, ot, zY, gU, ou, ag, gV, ov, zZ, bT, z0, cB, aS, z1, gW int32
	var ow, gX, z2, z3, ox, z4, gY, oy, z5, oz, z6, gZ, oA, ah, g0, oB int32
	var z7, bU, z8, cC, aT, z9, g1, oC, g2, Aa, Ab, oD, Ac, g3, oE, Ad int32
	var oF, Ae, g4, oG, g5, ai, g6, oH, Af, bV, Ag, cD, aU, Ah, g7, oI int32
	var g8, Ai, Aj, oJ, Ak, g9, oK, Al, oL, Am, ha, oM, aj, hb, oN, An int32
	var bW, Ao, cE, aV, Ap, hc, oO, hd, Aq, Ar, oP, As, he, oQ, At, oR int32
	var Au, hf, oS, bX, oT, hg, Av, Aw, Ax, eu, Ay, oU, Az, Ry, AA, oV int32
	var AB, AC, Rz, hh, AD, AE, oW, ev, AF, RA, AG, oX, oY, RB, AH, AI int32
	var AJ, RC, RD, RE, hi, oZ, hj, o0, o1, o2, RF, RG, RH, RI, hk, hl int32
	var o3, AK, AL, RJ, AM, RK, RL, RM, hm, hn, o4, AN, AO, RN, AP, RO int32
	var RP, RQ, ho, o5, hp, o6, o7, o8, RR, RS, RT, RU, hq, hr, o9, AQ int32
	var AR, RV, AS, RW, RX, RY, hs, ht, pa, AT, AU, RZ, AV, R0, R1, R2 int32
	var hu, pb, hv, pc, pd, pe, R3, R4, R5, R6, hw, hx, pf, AW, AX, R7 int32
	var AY, R8, R9, Sa, hy, hz, pg, AZ, A0, Sb, A1, Sc, Sd, Se, hA, ph int32
	var hB, pi, pj, pk, Sf, Sg, Sh, Si, hC, hD, pl, A2, A3, Sj, A4, Sk int32
	var Sl, Sm, hE, hF, pm, A5, A6, Sn, A7, So, Sp, Sq, hG, pn, hH, po int32
	var pp, pq, Sr, Ss, St, Su, hI, hJ, pr, A8, A9, Sv, Ba, Sw, Sx, Sy int32
	var hK, hL, ps, Bb, Bc, Sz, Bd, SA, SB, SC, hM, pt, hN, pu, pv, pw int32
	var SD, SE, SF, SG, hO, hP, px, Be, Bf, SH, Bg, SI, SJ, SK, hQ, hR int32
	var py, Bh, Bi, SL, Bj, SM, SN, SO, hS, pz, hT, pA, pB, pC, SP, SQ int32
	var SR, SS, hU, hV, pD, Bk, Bl, ST, Bm, SU, SV, SW, hW, hX, pE, Bn int32
	var Bo, SX, Bp, SY, hY, hZ, pF, Bq, Br, SZ, Bs, Bt, S0, pG, aW, pH int32
	var h0, Bu, Bv, Bw, ew, Bx, S1, By, S2, S3, pI, S4, S5, h1, S6, h2 int32
	var S7, Bz, h3, S8, pJ, cF, BA, BB, BC, BD, pK, BE, BF, BG, pL, BH int32
	var BI, S9, ex, cG, ey, Ta, BJ, Tb, Tc, Td, I, Te, Tf, e, BK, BL int32
	var BM, Tg, pM, BN, ez, BO, BP, pN, h4, pO, pP, BQ, BR, pQ, BS, BT int32
	var BU, BV, BW, BX, Th, BY, Ti, BZ, B0, B1, B2, ax, pR, B3, Tj, Tk int32
	var aX, pS, Tl, Tm, pT, pU, B4, Tn, B5, B6, B7, pV, pW, To, pX, B8 int32
	var h5, B9, Tp, h6, Tq, h7, Tr, Ca, h8, Ts, pY, cH, Cb, Cc, Cd, Ce int32
	var pZ, Cf, Cg, Ch, p0, Ci, Cj, Tt, eA, i, Ck, Cl, Tu, Tv, p1, Cm int32
	var p2, p3, G, p4, p5, p6, Cn, s, Co, h9, ia, Tw, P, p7, p8, p9 int32
	var y, ib, ic, Cp, cI, qa, Cq, Tx, qb, cJ, aY, Cr, id, qc, Cs, Ct int32
	var Cu, Cv, qd, Cw, ie, qe, Cx, qf, ig, qg, ih, ii, Cy, cK, qh, Cz int32
	var Ty, qi, cL, aZ, CA, ij, qj, CB, CC, CD, CE, qk, CF, ik, ql, CG int32
	var qm, il, qn, l, im, in, CH, cM, qo, CI, Tz, qp, cN, a0, CJ, io int32
	var qq, CK, CL, CM, CN, qr, CO, ip, qs, CP, qt, iq, qu, ir, is, CQ int32
	var cO, qv, CR, TA, qw, cP, a1, CS, it, qx, CT, CU, CV, CW, qy, CX int32
	var iu, qz, CY, qA, iv, qB, iw, ix, CZ, cQ, qC, C0, TB, qD, cR, a2 int32
	var C1, iy, qE, C2, C3, C4, C5, qF, C6, iz, qG, C7, qH, iA, qI, g int32
	var C8, iB, bY, C9, Da, iC, qJ, Db, iD, Dc, Dd, De, Df, Dg, Dh, Di int32
	var Dj, eB, Dk, Dl, bZ, iE, ak, iF, iG, Dm, cS, qK, Dn, TC, qL, cT int32
	var a3, Do, iH, qM, Dp, Dq, Dr, Ds, qN, Dt, iI, qO, Du, qP, iJ, qQ int32
	var al, iK, iL, Dv, cU, qR, Dw, TD, qS, cV, a4, Dx, iM, qT, Dy, Dz int32
	var DA, DB, qU, DC, iN, qV, DD, qW, iO, qX, iP, iQ, am, iR, iS, DE int32
	var cW, qY, DF, TE, qZ, cX, a5, DG, iT, q0, DH, DI, DJ, DK, q1, DL int32
	var iU, q2, DM, q3, iV, q4, an, iW, iX, DN, cY, q5, DO, TF, q6, cZ int32
	var a6, DP, iY, q7, DQ, DR, DS, DT, q8, DU, iZ, q9, DV, ra, i0, rb int32
	var b0, DW, i1, b1, DX, DY, i2, rc, DZ, i3, D0, D1, D2, D3, D4, D5 int32
	var D6, D7, eC, D8, D9, rd, ao, i4, i5, Ea, c0, re, Eb, TG, rf, c1 int32
	var a7, Ec, i6, rg, Ed, Ee, Ef, Eg, rh, Eh, i7, ri, Ei, rj, i8, rk int32
	var b2, ay, Ej, i9, b3, Ek, El, ja, rl, Em, jb, En, Eo, Ep, Eq, Er int32
	var Es, Et, Eu, eD, Ev, Ew, TH, TI, rm, Ex, K, b4, eE, Ey, Ez, rn int32
	var TJ, ap, jc, jd, EA, c2, ro, EB, TK, rp, c3, a8, EC, je, rq, ED int32
	var EE, EF, EG, rr, EH, jf, rs, EI, rt, jg, ru, b5, EJ, jh, b6, EK int32
	var EL, ji, rv, EM, jj, EN, EO, EP, EQ, ER, ES, ET, EU, eF, EV, EW int32
	var c4, a9, TL, EX, TM, EY, aq, jk, jl, EZ, c5, rw, E0, TN, rx, c6 int32
	var ba, E1, jm, ry, E2, E3, E4, E5, rz, E6, jn, rA, E7, rB, jo, rC int32
	var jp, ar, jq, jr, E8, c7, rD, E9, TO, rE, c8, bb, Fa, js, rF, Fb int32
	var Fc, Fd, Fe, rG, Ff, jt, rH, Fg, rI, ju, rJ, as, jv, jw, Fh, c9 int32
	var rK, Fi, TP, rL, da, bc, Fj, jx, rM, Fk, Fl, Fm, Fn, rN, Fo, jy int32
	var rO, Fp, rP, jz, rQ, at, jA, jB, Fq, db, rR, Fr, TQ, rS, dc, bd int32
	var Fs, jC, rT, Ft, Fu, Fv, Fw, rU, Fx, jD, rV, Fy, rW, jE, rX, jF int32
	var au, jG, jH, Fz, dd, rY, FA, TR, rZ, de, be, FB, jI, r0, FC, FD int32
	var FE, FF, r1, FG, jJ, r2, FH, r3, jK, r4, av, jL, jM, FI, df, r5 int32
	var FJ, TS, r6, dg, bf, FK, jN, r7, FL, FM, FN, FO, r8, FP, jO, r9 int32
	var FQ, sa, jP, sb, b7, FR, jQ, b8, FS, FT, jR, sc, FU, jS, FV, FW int32
	var FX, FY, FZ, F0, F1, F2, eG, F3, F4, F5, sd, F6, TT, F7, se, F8 int32
	var F9, TU, jT, Ga, Gb, sf, eH, Gc, TV, Gd, sg, sh, TW, Ge, Gf, Gg int32
	var TX, TY, TZ, jU, si, jV, Gh, Gi, T0, Gj, T1, T2, T3, jW, jX, sj int32
	var Gk, Gl, T4, Gm, T5, T6, T7, jY, sk, jZ, sl, sm, sn, T8, T9, Ua int32
	var Ub, j0, j1, so, Gn, Go, Uc, Gp, Ud, Ue, Uf, j2, j3, sp, Gq, Gr int32
	var Ug, Gs, Uh, Ui, Uj, j4, sq, j5, sr, ss, st, Uk, Ul, Um, Un, j6 int32
	var j7, su, Gt, Gu, Uo, Gv, Up, Uq, Ur, j8, j9, sv, Gw, Gx, Us, Gy int32
	var Ut, Uu, Uv, ka, sw, kb, sx, sy, sz, Uw, Ux, Uy, Uz, kc, kd, sA int32
	var Gz, GA, UA, GB, UB, ke, sB, kf, GC, GD, UC, GE, GF, UD, sC, bg int32
	var GG, kg, b9, GH, GI, kh, sD, GJ, ki, GK, GL, GM, GN, GO, GP, GQ int32
	var GR, eI, GS, GT, GU, UE, GV, UF, UG, sE, UH, UI, kj, UJ, kk, UK int32
	var GW, kl, UL, sF, dh, GX, GY, GZ, G1, sG, G2, G3, G4, sH, G5, G6 int32
	var UM, eJ, di, eK, UN, G7, UO, UP, UQ, UR, G8, US, z, UT, UU, UV int32
	var UW, G9, Ha, UX, UY, Hb, Hc, sI, UZ, Hd, sJ, sK, sL, He, Hf, Hg int32
	var sM, Hh, Hi, sN, sO, Hj, Hk, Hl, sP, Hm, Hn, sQ, Ho, Hp, km, sR int32
	var U0, dj, Hq, kn, ko, sS, sT, kp, dk, sU, sV, sW, Hr, Hs, U1, Ht int32
	var Hu, Hv, Hw, U2, Hx, Hy, sX, Hz, U3, U4, sY, HA, HB, sZ, U5, dl int32
	var HC, kq, kr, s0, s1, ks, dm, s2, s3, s4, HD, HE, U6, HF, HG, HH int32
	var HI, U7, HJ, HK, s5, HL, U8, U9, HM, HN, Va, s6, s7, HO, HP, HQ int32
	var s8, HR, HS, s9, ta, HT, HU, HV, tb, HW, HX, Vb, Vc, Vd, Ve, Vf int32
	var HY, Vg, kt, Vh, ku, Vi, HZ, kv, Vj, tc, dn, H0, H1, H2, H3, td int32
	var H4, H5, H6, te, H7, H8, Vk, eL, do, eM, Vl, H9, Vm, Ia, Ib, Ic int32
	var t, Id, Vn, Vo, Vp, B, tf, kw, Ie, tg, dp, If, Ig, Vq, th, ti int32
	var kx, tj, ky, Vr, eN, Vs, Vt, ca, Ih, Vu, Ii, Ij, dq, eO, eP, tk int32
	var tl, tm, tn, kz, eQ, kA, az, kB, Ik, Il, Im, In, kC, kD, dr, kE int32
	var kF, Vv, Io, Ip, Vw, Iq, Vx, Ir, to, tp, Is, It, Vy, Iu, Vz, Iv int32
	var tq, tr, ts, tt, ds, eR, kG, Iw, Ix, tu, tv, eS, eT, VA, tw, Iy int32
	var VB, Iz, VC, IA, IB, IC, eU, ID, IE, tx, eV, ty, eW, VD, tz, IF int32
	var VE, IG, VF, IH, II, IJ, tA, VG, VH, VI, eX, VJ, IK, tB, kH, eY int32
	var tC, IL, tD, eZ, VK, VL, VM, IM, IN, VN, o, VO, kI, kJ, IO, IP int32
	var VP, IQ, IR, IS, IT, IU, IV, IW, tE, IX, IY, IZ, I0, tF, VQ, VR int32
	var bh, bi, I1, VS, I2, VT, I3, VU, I4, VV, I5, VW, I6, VX, I7, VY int32
	var I8, VZ, I9, V0, V1, V2, V3, V4, V5, V6, V7, Ja, kK, kL, kM, Jb int32
	var Jc, V8, kN, Jd, kO, Je, dt, Jf, V9, Jg, Jh, Wa, Ji, Jj, Wb, Jk int32
	var Jl, Jm, Wc, kP, Jn, Wd, Jo, We, Jp, Wf, Jq, Wg, Jr, Wh, Wi, Wj int32
	var Wk, Wl, Wm, Wn, Wo, Js, Jt, tG, bj, tH, tI, kQ, tJ, kR, tK, tL int32
	var Ju, Jv, Jw, Jx, Wp, Jy, tM, tN, kS, tO, tP, tQ, tR, Jz, JA, JB int32
	var JC, Wq, tS, Wr, cb, Ws, tT, tU, tV, tW, JD, JE, JF, kT, tX, JG int32
	var kU, JH, kV, JI, JJ, JK, Wt, JL, du, JM, Wu, JN, JO, Wv, JP, JQ int32
	var Ww, JR, Wx, JS, Wy, JT, Wz, JU, WA, WB, WC, WD, WE, WF, WG, WH int32
	var WI, WJ, dv, JV, dw, tY, tZ, t0, e0, t1, t2, t3, Q, t4, JW, JX int32
	var JY, JZ, WK, J0, J1, J2, J3, WL, kW, WM, J4, WN, WO, WP, J5, WQ int32
	var WR, WS, WT, J6, J7, bk, J8, WU, J9, Ka, WV, Kb, Kc, WW, Kd, Ke int32
	var WX, Kf, WY, Kg, WZ, Kh, W0, Ki, W1, W2, W3, W4, W5, W6, W7, W8 int32
	var W9, Kj, kX, Kk, Kl, Km, e1, Kn, Ko, Kp, Xa, Kq, Xb, Xc, Xd, Kr int32
	var Ks, Kt, Ku, Kv, Kw, Kx, t5, Ky, Kz, KA, KB, t6, Xe, Xf, bl, bm int32
	var KC, Xg, KD, Xh, KE, Xi, KF, Xj, KG, Xk, KH, Xl, KI, Xm, KJ, Xn int32
	var KK, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, KL, kY, kZ, k0, KM, KN, Xw int32
	var k1, KO, k2, KP, dx, KQ, Xx, KR, KS, Xy, KT, KU, Xz, KV, KW, KX int32
	var XA, k3, KY, XB, KZ, XC, K0, XD, K1, XE, K2, XF, XG, XH, XI, XJ int32
	var XK, XL, XM, K3, K4, dy, XN, K5, K6, K7, K8, k4, dz, L, XO, t7 int32
	var t8, t9, ua, K9, La, ub, Lb, XP, XQ, XR, XS, XT, XU, XV, XW, XX int32
	var XY, XZ, X0, X1, X2, X3, X4, X5, Lc, Ld, X6, dA, Le, dB, uc, ud int32
	var ue, e2, uf, ug, uh, R, ui, Lf, Lg, Lh, Li, X7, Lj, Lk, Ll, Lm int32
	var X8, k5, X9, Ln, Ya, Yb, Yc, Lo, Yd, Ye, Yf, Yg, Lp, Lq, bn, Lr int32
	var Yh, Ls, Lt, Yi, Lu, Lv, Yj, Lw, Lx, Yk, Ly, Yl, Lz, Ym, LA, Yn int32
	var LB, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, dC, Yy, aA, Yz, YA int32
	var YB, e3, LC, YC, YD, YE, LD, LE, YF, YG, YH, YI, N, YJ, YK, YL int32
	var k6, YM, k7, YN, LF, k8, YO, uj, dD, LG, LH, LI, LJ, uk, LK, LL int32
	var LM, ul, LN, LO, YP, e4, dE, e5, YQ, LP, YR, A int32
	var k9, la, um, un, YS, LQ, uo, up, YT, LR, lb, uq, ur, YU, LS, us int64
	var ut, YV, LT, uu, uv, YW, LU, LV, uw, S, LW, LX, bo, LY, LZ, L0 int64
	var L3, L4, L6, L8, L9, Ma, Mb, Mc, Md, Me, Mf, bp, Mg, Mh, Mi, Mj int64
	var Mk, Ml, Mm, ux, uy, YX, Mn, uz, uA, YY, Mo, uB, uC, YZ, Mp, uD int64
	var uE, Y0, Mq, Mr, uF, T, Ms, Mt, bq, Mu, Mv, Mw, Mx, My, Mz, MA int64
	var MB, MC, MD, ME, MF, MG, MH, br, MI, MJ, MK, ML, MM, MN, MO, uG int64
	var uH, uI, Y1, MP, MQ, uJ, U, MR, MS, bs, MT, MU, MV, MW, MX, MY int64
	var MZ, M0, M1, M2, M3, M4, M5, M6, bt, M7, M8, M9, Na, Nb, Nc, Nd int64
	var uK, uL, uM, Y2, Ne, Nf, uN, V, Ng, Nh, bu, Ni, Nj, Nk, Nl, Nm int64
	var Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv, bv, Nw, Nx, Ny, Nz, NA, NB int64
	var NC, uO, uP, uQ, Y3, ND, uR, uS, Y4, NE, uT, uU, Y5, NF, uV, uW int64
	var Y6, NG, uX, uY, Y7, NH, uZ, u0, Y8, NI, NJ, u1, W, NK, NL, bw int64
	var NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, bx, N0 int64
	var N1, N2, N3, N4, N5, N6, u2, N7, u3, X, N8, N9, by, Oa, Ob, Oc int64
	var Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, bz, Oo, Op, Oq, Or int64
	var Os, Ot, Ou, lc, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OI, OL, OO, OR, OU, OX, O0, O3, Pp, Ps, Py, PC, PF, P1, P4, P8
	_, _, _, _, _, _, _, _ = Qc, Qf, Qi, Ql, Qo, Rf, Tj, X5
	p = 0
	Ov = m.G0
	q = Ov - 432
	m.G0 = q
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dF == 42 {
		goto bZ
	}
	if dF == 95 {
		goto L
	}
	if dF == 36 {
		goto b0
	}
	Ib = 255
	if base.B2i32(25 < uint32((dF&223-65)&Ib))&base.B2i32(12 <= uint32((dF-46)&Ib)) != 0 {
		A = p
		goto b
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((Ic-46)&255) < 12 {
		goto L
	}
	if 25 < uint32((Ic&-33-65)&255) {
		A = p
		goto b
	}
L:
	t = q + 132
	Id = 0
	base.MemoryFill(m, t, Id, int32(300))
	Vn = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if Vn == Id {
		goto b1
	}
b2:
	VN = m.G0
	o = VN - 16
	m.G0 = o
	VO = *(*int32)(unsafe.Add(a, uint32(t)))
	if VO == 0 {
		goto b3
	}
b4:
	kI = l0
	kJ = p
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kJ) <= 7 {
		goto b6
	}
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	IS = 8
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	IU = 16
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	IW = 24
	tE = IQ | (IR<<(uint(IS)%32) | IT<<(uint(IU)%32) | IV<<(uint(IW)%32))
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	IZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	tF = IX | (IY<<(uint(IS)%32) | IZ<<(uint(IU)%32) | I0<<(uint(IW)%32))
	if tE|tF == 0 {
		goto M
	}
	VQ = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if tF != VQ {
		goto M
	}
	VR = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if tE == VR {
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(t)+272)) = tE
	*(*int32)(unsafe.Add(a, uint32(t)+268)) = tF
	bh = 1
	bi = 508
	I1 = IQ << (uint(bh) % 32) & bi
	VS = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[33])))
	I2 = IR << (uint(bh) % 32) & bi
	VT = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[34])))
	I3 = IT << (uint(bh) % 32) & bi
	VU = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[35])))
	I4 = IV << (uint(bh) % 32) & bi
	VV = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[36])))
	I5 = IX << (uint(bh) % 32) & bi
	VW = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[37])))
	I6 = IY << (uint(bh) % 32) & bi
	VX = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[38])))
	I7 = IZ << (uint(bh) % 32) & bi
	VY = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[39])))
	I8 = I0 << (uint(bh) % 32) & bi
	VZ = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[40])))
	I9 = VS | (VT | (VU | (VV | (VW | (VX | (VY | VZ))))))
	V0 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[41])))
	V1 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[42])))
	V2 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[43])))
	V3 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[44])))
	V4 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[45])))
	V5 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[46])))
	V6 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[47])))
	V7 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[48])))
	Ja = V0 | (V1 | (V2 | (V3 | (V4 | (V5 | (V6 | V7))))))
	kK = -16
	kL = q + 208
	kM = q + 396
	Jb = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kK == 0 {
		goto N
	}
	Jc = -64
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+uint32(_consts[49]))))
	kN = Jb + V8
	Jd = 28 - kN
	kO = int32(int64(int32(uint32(Ja)>>(uint(Jd)%32))) | int64(Ja<<(uint(kN)%32)))
	Je = 12
	dt = 508
	Jf = int32(uint32(kO)>>(uint(Je)%32)) & dt
	V9 = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[50])))
	Jg = 19
	Jh = int32(uint32(kO)>>(uint(Jg)%32)) & dt
	Wa = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[51])))
	Ji = 5
	Jj = int32(uint32(kO)>>(uint(Ji)%32)) & dt
	Wb = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[52])))
	Jk = 127
	Jl = 2
	Jm = kO & Jk << (uint(Jl) % 32)
	Wc = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[53])))
	kP = int32(int64(I9<<(uint(kN)%32)) | int64(int32(uint32(I9)>>(uint(Jd)%32))))
	Jn = int32(uint32(kP)>>(uint(Jg)%32)) & dt
	Wd = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[54])))
	Jo = int32(uint32(kP)>>(uint(Je)%32)) & dt
	We = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[55])))
	Jp = int32(uint32(kP)>>(uint(Ji)%32)) & dt
	Wf = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[56])))
	Jq = kP & Jk << (uint(Jl) % 32)
	Wg = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[57])))
	Jr = V9 | Wa | Wb | Wc | Wd | We | Wf | Wg
	*(*int32)(unsafe.Add(a, uint32(kL+Jc))) = Jr
	*(*int32)(unsafe.Add(a, uint32(kM+Jc))) = Jr
	Wh = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[58])))
	Wi = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[59])))
	Wj = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[60])))
	Wk = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[61])))
	Wl = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[62])))
	Wm = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[63])))
	Wn = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[64])))
	Wo = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[65])))
	Js = Wh | (Wi | (Wj | (Wk | (Wl | (Wm | (Wn | Wo))))))
	*(*int32)(unsafe.Add(a, uint32(kL))) = Js
	*(*int32)(unsafe.Add(a, uint32(kM))) = Js
	Jt = 4
	kK = kK + 1
	kL = kL + Jt
	kM = kM - Jt
	Jb = kN
	goto b7
b:
	m.G0 = q + 432
	m.StepsLeft = b
	return A
bZ:
	A = p
	goto b
b0:
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch Ow - 49 {
	case 0:
		goto b8
	case 1:
	default:
		A = p
		goto b
	case 4:
		goto b9
	case 5:
		goto ca
	}
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if UQ == 0 {
		A = p
		goto b
	}
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if UR != 36 {
		A = p
		goto b
	}
	G8 = 0
	base.MemoryFill(m, q, G8, int32(124))
	US = m.G0
	z = US - 416
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(G8)
	UT = 12330
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(UT)
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if UU != 42 {
		goto O
	}
	UV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if UV != 48 {
		goto O
	}
	UW = 49
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(UW)
O:
	m.StepsLeft = b - 1
	G9 = Fn2016(m, l0, l1, q, 124, 16)
	a = m.M
	b = m.StepsLeft
	Zd = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(z)+320)) = Zd
	Ze = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(z)+328)) = Ze
	Zf = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(z)+336)) = Zf
	Zg = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(z)+342)) = Zg
	if G9 != 0 {
		goto cb
	}
	Hb = 9225048
cc:
	Hc = *(*int32)(unsafe.Add(a, _consts[1]))
	sI = z + 350
	base.MemoryFill(m, sI, int32(85), int32(62))
	UZ = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+412)) = uint8(UZ)
	Hd = z + 320
	m.StepsLeft = b - 1
	sJ = Fn2016(m, 8388608, Hd, sI, 61, 1)
	a = m.M
	b = m.StepsLeft
	if sI != sJ {
		sQ = p
		goto P
	}
	sK = sJ
	sL = Hd
	He = 29
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(sK))))
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(sL))))
	if Hf == Hg {
		goto ce
	}
	Hi = Hf - Hg
cf:
	if Hi != 0 {
		sQ = p
		goto P
	}
	sN = sJ + 29
	sO = Hb
	Hj = 34
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(sN))))
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(sO))))
	if Hk == Hl {
		goto ch
	}
	Hn = Hk - Hl
ci:
	sQ = base.B2i32(Hn == 0)
P:
	Ho = 8560939
	Hp = z + 240
	km = z + 160
	sR = 0
	U0 = m.G0
	dj = U0 - 16
	Hq = Ho
	kn = sR
	ko = sR
	sS = sR
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kn != 18 {
		goto ck
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(km)))
	sY = 65536
	*(*int32)(unsafe.Add(a, uint32(km))) = U4 ^ (sY-(ko&65535|int32(uint32(ko)>>16)))&(sY&(sS<<9))&sY
	HA = 8560939
	HB = z + 80
	sZ = 0
	U5 = m.G0
	dl = U5 - 16
	HC = HA
	kq = sZ
	kr = sZ
	s0 = sZ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kq != 18 {
		goto cm
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(z)))
	HM = 65536
	*(*int32)(unsafe.Add(a, uint32(z))) = U9 ^ (HM-(kr&65535|int32(uint32(kr)>>16)))&(131072&(s0<<9))&HM
	HN = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = HN ^ 65536
	if base.B2i32(sQ == 0)|base.B2i32(HN != -610444868) != 0 {
		goto t
	}
	Va = *(*int32)(unsafe.Add(a, uint32(z)+148))
	if Va != 859059456 {
		goto t
	}
	s6 = Hp
	s7 = HB
	HO = 72
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(s7))))
	if HP == HQ {
		goto co
	}
	HS = HP - HQ
cp:
	if HS != 0 {
		goto t
	}
	s9 = km
	ta = z
	HT = 72
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(s9))))
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if HU == HV {
		goto cr
	}
	HX = HU - HV
cs:
	*(*int32)(unsafe.Add(a, _consts[1])) = Hc
	if HX != 0 {
		goto Q
	}
	HY = G9
ct:
	m.G0 = z + 416
	if HY != 0 {
		goto cu
	}
	Ia = p
cv:
	base.MemoryFill(m, q, int32(0), int32(124))
	A = Ia
	goto b
b9:
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Td != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4858(m)
	a = m.M
	b = m.StepsLeft
	Te = m.ExcPending
	if Te != 0 {
		goto a
	}
	Tf = m.G0
	e = Tf - 416
	m.G0 = e
	BK = 5000
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if BL != 36 {
		goto cw
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if BM != 53 {
		goto cx
	}
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	pM = 36 - Tg
R:
	if pM != 0 {
		goto cy
	}
	BN = 3
cz:
	ez = l1 + BN
	BO = 9223797
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if BP == 0 {
		goto cA
	}
	pN = ez + 1
	h4 = BO
	pO = 6
	pP = BP
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BQ = 0
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if base.B2i32(pO == BQ)|(base.B2i32(pP != BR)|base.B2i32(BR == BQ)) != 0 {
		BU = h4
		BV = pP
		goto cC
	}
	pQ = 1
	BS = h4 + pQ
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(pN))))
	if BT != 0 {
		pN = pN + pQ
		h4 = BS
		pO = pO - pQ
		pP = BT
		goto cB
	}
	BU = BS
	BV = 0
cC:
	BW = BU
	BX = BV
cD:
	Th = int32(*(*uint8)(unsafe.Add(a, uint32(BW))))
	if BX-Th != 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	BY = Fn6376(m, ez+7, e+180, 10)
	a = m.M
	b = m.StepsLeft
	Ti = m.ExcPending
	if Ti != 0 {
		goto a
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(e)+180))
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(BZ))))
	if B0 == 36 {
		goto cF
	}
	B1 = ez
	B2 = BK
cG:
	ax = B1
	pR = B2
	B3 = base.B2i32(B0 == 36)
cH:
	Tj = 8574386
	Tk = m.G0
	aX = Tk - 32
	m.G0 = aX
	pS = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if pS != 0 {
		goto cI
	}
cJ:
	m.StepsLeft = b - 1
	Tm = Fn6385(m, ax, base.I32_extend8_s(pS))
	a = m.M
	b = m.StepsLeft
	h5 = Tm
u:
	m.G0 = aX + 32
	B9 = h5 - ax
	if l0&3 == 0 {
		cH = l0
		goto d
	}
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Tp == 0 {
		goto cK
	}
	h6 = l0 + 1
	if h6&3 == 0 {
		cH = h6
		goto d
	}
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if Tq == 0 {
		eA = h6
		goto e
	}
	h7 = l0 + 2
	if h7&3 == 0 {
		cH = h7
		goto d
	}
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if Tr == 0 {
		eA = h7
		goto e
	}
	Ca = 3
	h8 = l0 + Ca
	if h8&Ca == 0 {
		cH = h8
		goto d
	}
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if Ts == 0 {
		eA = h8
		goto e
	}
	pY = l0 + 4
	if pY&3 != 0 {
		eA = pY
		goto e
	}
	cH = pY
d:
	Cb = cH - 5
	Cc = cH - 4
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cd = 4
	Ce = Cb + Cd
	pZ = Cc + Cd
	Cf = *(*int32)(unsafe.Add(a, uint32(pZ)))
	Cg = -2139062144
	if (16843008-Cf|Cf)&Cg == Cg {
		Cb = Ce
		Cc = pZ
		goto cL
	}
	Ch = Ce
	p0 = pZ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ci = 1
	Cj = Ch + Ci
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(p0))))
	if Tt != 0 {
		Ch = Cj
		p0 = p0 + Ci
		goto cM
	}
	eA = Cj
e:
	i = eA - l0
cN:
	if l0&3 != 0 {
		goto cO
	}
	G = l0
	p4 = e
	p5 = p
	p6 = p
	Cn = p
cP:
	if uint32(B9) < 16 {
		goto cQ
	}
	s = 16
cR:
	Co = ax & 3
	if Co != 0 {
		goto cS
	}
	P = ax
	p7 = p4
	p8 = p
	p9 = p
cT:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	y = e + 180
	ib = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ib != 0 {
		goto cU
	}
	cJ = G
	aY = i
cV:
	if 64 <= uint32(aY) {
		goto cW
	}
	Cv = cJ
	qd = aY
cX:
	if qd != 0 {
		Cw = Cv
		ie = qd
		goto S
	}
cY:
	ih = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ih != 0 {
		goto cZ
	}
	cL = P
	aZ = s
c0:
	if 64 <= uint32(aZ) {
		goto c1
	}
	CE = cL
	qk = aZ
c2:
	if qk != 0 {
		CF = CE
		ik = qk
		goto T
	}
c3:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	l = e + 8
	im = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if im != 0 {
		goto c4
	}
	cN = G
	a0 = i
c5:
	if 64 <= uint32(a0) {
		goto c6
	}
	CN = cN
	qr = a0
c7:
	if qr != 0 {
		CO = CN
		ip = qr
		goto U
	}
c8:
	ir = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if ir != 0 {
		goto c9
	}
	cP = P
	a1 = s
da:
	if 64 <= uint32(a1) {
		goto db
	}
	CW = cP
	qy = a1
dc:
	if qy != 0 {
		CX = CW
		iu = qy
		goto V
	}
dd:
	iw = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if iw != 0 {
		goto de
	}
	cR = G
	a2 = i
df:
	if 64 <= uint32(a2) {
		goto dg
	}
	C5 = cR
	qF = a2
dh:
	if qF != 0 {
		C6 = C5
		iz = qF
		goto W
	}
di:
	g = e + 384
	C8 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bY = C8 + iB
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bY
	C9 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(bY) < uint32(C8) {
		goto dj
	}
	iC = C9
dk:
	qJ = e + 52
	Db = 56
	if uint32(iB) < uint32(Db) {
		goto dl
	}
	iD = 120
dm:
	Dc = iD - iB
	if Dc != 0 {
		goto dn
	}
do:
	Dd = qJ + iD
	De = 5
	Df = 65280
	Dg = 11
	Dh = 16711680
	*(*int32)(unsafe.Add(a, uint32(Dd)+4)) = int32(uint32(bY)>>21)&255 | (int32(uint32(bY)>>(uint(De)%32))&Df | (bY<<(uint(Dg)%32)&Dh | bY<<27))
	Di = iC << 3
	Dj = 24
	*(*int32)(unsafe.Add(a, uint32(Dd))) = int32(uint32(iC)>>(uint(De)%32))&Df | (iC<<(uint(Dg)%32)&Dh | (Di|int32(uint32(bY)>>29))<<(uint(Dj)%32)) | int32(uint32(Di)>>(uint(Dj)%32))
	m.StepsLeft = b - 1
	Fn2011(m, qJ, iD+8, l)
	a = m.M
	b = m.StepsLeft
	eB = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB != 32 {
		goto dq
	}
	bZ = i
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 33 <= uint32(bZ) {
		goto ds
	}
	al = e + 180
	iK = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iK != 0 {
		goto dt
	}
	cV = g
	a4 = bZ
du:
	if 64 <= uint32(a4) {
		goto dv
	}
	DB = cV
	qU = a4
dw:
	if qU != 0 {
		DC = DB
		iN = qU
		goto X
	}
dx:
	iP = i
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iP != 0 {
		goto dz
	}
	b0 = e + 180
	DW = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	i1 = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	b1 = DW + i1
	*(*int32)(unsafe.Add(a, uint32(b0)+32)) = b1
	DX = *(*int32)(unsafe.Add(a, uint32(b0)+36))
	if uint32(b1) < uint32(DW) {
		goto dA
	}
	i2 = DX
dB:
	rc = e + 224
	DZ = 56
	if uint32(i1) < uint32(DZ) {
		goto dC
	}
	i3 = 120
dD:
	D0 = i3 - i1
	if D0 != 0 {
		goto dE
	}
dF:
	D1 = rc + i3
	D2 = 5
	D3 = 65280
	D4 = 11
	D5 = 16711680
	*(*int32)(unsafe.Add(a, uint32(D1)+4)) = int32(uint32(b1)>>21)&255 | (int32(uint32(b1)>>(uint(D2)%32))&D3 | (b1<<(uint(D4)%32)&D5 | b1<<27))
	D6 = i2 << 3
	D7 = 24
	*(*int32)(unsafe.Add(a, uint32(D1))) = int32(uint32(i2)>>(uint(D2)%32))&D3 | (i2<<(uint(D4)%32)&D5 | (D6|int32(uint32(b1)>>29))<<(uint(D7)%32)) | int32(uint32(D6)>>(uint(D7)%32))
	m.StepsLeft = b - 1
	Fn2011(m, rc, i3+8, b0)
	a = m.M
	b = m.StepsLeft
	eC = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC != 32 {
		goto dH
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	rd = i
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rd != 0 {
		goto dJ
	}
	b2 = e + 8
	ay = e + 352
	Ej = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	b3 = Ej + i9
	*(*int32)(unsafe.Add(a, uint32(b2)+32)) = b3
	Ek = *(*int32)(unsafe.Add(a, uint32(b2)+36))
	if uint32(b3) < uint32(Ej) {
		goto dK
	}
	ja = Ek
dL:
	rl = e + 52
	Em = 56
	if uint32(i9) < uint32(Em) {
		goto dM
	}
	jb = 120
dN:
	En = jb - i9
	if En != 0 {
		goto dO
	}
dP:
	Eo = rl + jb
	Ep = 5
	Eq = 65280
	Er = 11
	Es = 16711680
	*(*int32)(unsafe.Add(a, uint32(Eo)+4)) = int32(uint32(b3)>>21)&255 | (int32(uint32(b3)>>(uint(Ep)%32))&Eq | (b3<<(uint(Er)%32)&Es | b3<<27))
	Et = ja << 3
	Eu = 24
	*(*int32)(unsafe.Add(a, uint32(Eo))) = int32(uint32(ja)>>(uint(Ep)%32))&Eq | (ja<<(uint(Er)%32)&Es | (Et|int32(uint32(b3)>>29))<<(uint(Eu)%32)) | int32(uint32(Et)>>(uint(Eu)%32))
	m.StepsLeft = b - 1
	Fn2011(m, rl, jb+8, b2)
	a = m.M
	b = m.StepsLeft
	eD = 0
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eD != 32 {
		goto dR
	}
	if 32769 <= uint32(i) {
		goto dS
	}
	rm = p7 - (i+15)&-16
	m.G0 = rm
	Ex = rm
	K = rm
dT:
	b4 = K
	eE = i
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(eE) {
		goto dV
	}
	if eE != 0 {
		goto dW
	}
dX:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Ez
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	rn = Ez
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(rn) < uint32(TJ+16) {
		goto dZ
	}
	b5 = e + 8
	EJ = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(b5)+40))
	b6 = EJ + jh
	*(*int32)(unsafe.Add(a, uint32(b5)+32)) = b6
	EK = *(*int32)(unsafe.Add(a, uint32(b5)+36))
	if uint32(b6) < uint32(EJ) {
		goto d0
	}
	ji = EK
d1:
	rv = e + 52
	EM = 56
	if uint32(jh) < uint32(EM) {
		goto d2
	}
	jj = 120
d3:
	EN = jj - jh
	if EN != 0 {
		goto d4
	}
d5:
	EO = rv + jj
	EP = 5
	EQ = 65280
	ER = 11
	ES = 16711680
	*(*int32)(unsafe.Add(a, uint32(EO)+4)) = int32(uint32(b6)>>21)&255 | (int32(uint32(b6)>>(uint(EP)%32))&EQ | (b6<<(uint(ER)%32)&ES | b6<<27))
	ET = ji << 3
	EU = 24
	*(*int32)(unsafe.Add(a, uint32(EO))) = int32(uint32(ji)>>(uint(EP)%32))&EQ | (ji<<(uint(ER)%32)&ES | (ET|int32(uint32(b6)>>29))<<(uint(EU)%32)) | int32(uint32(ET)>>(uint(EU)%32))
	m.StepsLeft = b - 1
	Fn2011(m, rv, jj+8, b5)
	a = m.M
	b = m.StepsLeft
	eF = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eF != 32 {
		goto d7
	}
	c4 = Ex - (s+15)&-16
	m.G0 = c4
	if s != 0 {
		goto d8
	}
d9:
	a9 = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != pR {
		goto eb
	}
	F5 = 9223793
	sd = 123
	m.StepsLeft = b - 1
	F6 = Fn6393(m, F5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	TT = Fn6396(m, I, F5, sd)
	a = m.M
	b = m.StepsLeft
	if uint32(F6) < uint32(sd) {
		goto ec
	}
	F7 = sd
ed:
	se = TT + F7
	if B3 != 0 {
		goto ee
	}
	jT = 120
	Ga = se
ef:
	Gb = 0
	if Gb < jT {
		goto eg
	}
	sf = Gb
eh:
	if uint32(sf) < uint32(s) {
		goto ei
	}
	eH = s
ej:
	m.StepsLeft = b - 1
	Gc = Fn6393(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	TV = Fn6396(m, Ga, P, eH)
	a = m.M
	b = m.StepsLeft
	if uint32(Gc) < uint32(eH) {
		goto ek
	}
	Gd = eH
el:
	sg = TV + Gd
	sh = jT - eH
	if 0 < sh {
		goto em
	}
	Gf = sg
	Gg = sh
en:
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	jU = Gf
	si = TX | (TY<<8 | TZ<<16)
	jV = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = jV + Gg
	Gi = 0
	if base.B2i32(jV == -4)|base.B2i32(Gh <= Gi) == Gi {
		goto ep
	}
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jW = jU
	jX = 0
	sj = T1 | (T2<<8 | T3<<16)
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gk = jX + Gh
	Gl = 0
	if base.B2i32(jX == -4)|base.B2i32(Gk <= Gl) == Gl {
		goto er
	}
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	jY = jW
	sk = 4
	jZ = Gk
	sl = T5 | (T6<<8 | T7<<16)
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = 0
	if base.B2i32(sk == sm)|base.B2i32(jZ <= sm) == sm {
		goto et
	}
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	j0 = jY
	j1 = 0
	so = T9 | (Ua<<8 | Ub<<16)
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gn = j1 + jZ
	Go = 0
	if base.B2i32(j1 == -4)|base.B2i32(Gn <= Go) == Go {
		goto ev
	}
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	j2 = j0
	j3 = 0
	sp = Ud | (Ue<<8 | Uf<<16)
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gq = j3 + Gn
	Gr = 0
	if base.B2i32(j3 == -4)|base.B2i32(Gq <= Gr) == Gr {
		goto ex
	}
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	j4 = j2
	sq = 4
	j5 = Gq
	sr = Uh | (Ui<<8 | Uj<<16)
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ss = 0
	if base.B2i32(sq == ss)|base.B2i32(j5 <= ss) == ss {
		goto ez
	}
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	j6 = j4
	j7 = 0
	su = Ul | (Um<<8 | Un<<16)
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gt = j7 + j5
	Gu = 0
	if base.B2i32(j7 == -4)|base.B2i32(Gt <= Gu) == Gu {
		goto eB
	}
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	j8 = j6
	j9 = 0
	sv = Up | (Uq<<8 | Ur<<16)
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gw = j9 + Gt
	Gx = 0
	if base.B2i32(j9 == -4)|base.B2i32(Gw <= Gx) == Gx {
		goto eD
	}
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	ka = j8
	sw = 4
	kb = Gw
	sx = Ut | (Uu<<8 | Uv<<16)
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = 0
	if base.B2i32(sw == sy)|base.B2i32(kb <= sy) == sy {
		goto eF
	}
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	kc = ka
	kd = 0
	sA = Ux | (Uy<<8 | Uz<<16)
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gz = kd + kb
	GA = 0
	if base.B2i32(kd == -4)|base.B2i32(Gz <= GA) == GA {
		goto eH
	}
	UB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	ke = kc
	sB = UB
	kf = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GC = kf + Gz
	GD = 0
	if base.B2i32(kf == -3)|base.B2i32(GC <= GD) == GD {
		goto eJ
	}
	GF = 0
	if GC <= GF {
		goto eK
	}
	UD = 0
	*(*uint8)(unsafe.Add(a, uint32(ke))) = uint8(UD)
	sC = I
eL:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	bg = e + 180
	GG = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	kg = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	b9 = GG + kg
	*(*int32)(unsafe.Add(a, uint32(bg)+32)) = b9
	GH = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	if uint32(b9) < uint32(GG) {
		goto eM
	}
	kh = GH
eN:
	sD = e + 224
	GJ = 56
	if uint32(kg) < uint32(GJ) {
		goto eO
	}
	ki = 120
eP:
	GK = ki - kg
	if GK != 0 {
		goto eQ
	}
eR:
	GL = sD + ki
	GM = 5
	GN = 65280
	GO = 11
	GP = 16711680
	*(*int32)(unsafe.Add(a, uint32(GL)+4)) = int32(uint32(b9)>>21)&255 | (int32(uint32(b9)>>(uint(GM)%32))&GN | (b9<<(uint(GO)%32)&GP | b9<<27))
	GQ = kh << 3
	GR = 24
	*(*int32)(unsafe.Add(a, uint32(GL))) = int32(uint32(kh)>>(uint(GM)%32))&GN | (kh<<(uint(GO)%32)&GP | (GQ|int32(uint32(b9)>>29))<<(uint(GR)%32)) | int32(uint32(GQ)>>(uint(GR)%32))
	m.StepsLeft = b - 1
	Fn2011(m, sD, ki+8, bg)
	a = m.M
	b = m.StepsLeft
	eI = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eI != 32 {
		goto eT
	}
	base.MemoryFill(m, ay, int32(0), int32(32))
	if i != 0 {
		goto eU
	}
eV:
	if s != 0 {
		goto eW
	}
eX:
	base.MemoryFill(m, bg, int32(0), int32(172))
	base.MemoryFill(m, e+8, int32(0), int32(172))
	if p5 != 0 {
		goto eY
	}
eZ:
	if p8 != 0 {
		goto e0
	}
e1:
	GU = 0
	if base.B2i32(p6 == GU)|Cn == GU {
		goto e2
	}
e3:
	GV = 0
	if Co|base.B2i32(p9 == GV) == GV {
		goto e4
	}
e5:
	if uint32(i) < 32769 {
		sE = sC
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	UG = m.ExcPending
	if UG != 0 {
		goto a
	}
	sE = sC
Y:
	m.G0 = e + 416
	if sE == 0 {
		goto e6
	}
	if I&3 == 0 {
		dh = I
		goto f
	}
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if UI == 0 {
		goto e7
	}
	kj = I + 1
	if kj&3 == 0 {
		dh = kj
		goto f
	}
	UJ = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if UJ == 0 {
		eJ = kj
		goto g
	}
	kk = I + 2
	if kk&3 == 0 {
		dh = kk
		goto f
	}
	UK = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if UK == 0 {
		eJ = kk
		goto g
	}
	GW = 3
	kl = I + GW
	if kl&GW == 0 {
		dh = kl
		goto f
	}
	UL = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	if UL == 0 {
		eJ = kl
		goto g
	}
	sF = I + 4
	if sF&3 != 0 {
		eJ = sF
		goto g
	}
	dh = sF
f:
	GX = dh - 5
	GY = dh - 4
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GZ = 4
	G1 = GX + GZ
	sG = GY + GZ
	G2 = *(*int32)(unsafe.Add(a, uint32(sG)))
	G3 = -2139062144
	if (16843008-G2|G2)&G3 == G3 {
		GX = G1
		GY = sG
		goto e8
	}
	G4 = G1
	sH = sG
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = 1
	G6 = G4 + G5
	UM = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	if UM != 0 {
		G4 = G6
		sH = sH + G5
		goto e9
	}
	eJ = G6
g:
	di = eJ - I
fa:
	m.StepsLeft = b - 1
	eK = Fn4873(m, di&-8+24)
	a = m.M
	b = m.StepsLeft
	UN = m.ExcPending
	if UN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eK))) = 94489280513
	G7 = eK + 16
	if di != 0 {
		goto fb
	}
fc:
	UO = 0
	*(*uint8)(unsafe.Add(a, uint32(di+G7))) = uint8(UO)
	base.MemoryFill(m, I, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4827(m, I)
	a = m.M
	b = m.StepsLeft
	UP = m.ExcPending
	if UP != 0 {
		goto a
	}
	A = eK
	goto b
ca:
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Q9 != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn4858(m)
	a = m.M
	b = m.StepsLeft
	Ra = m.ExcPending
	if Ra != 0 {
		goto a
	}
	Rb = m.G0
	d = Rb - 832
	m.G0 = d
	xo = 5000
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if xp != 36 {
		goto fd
	}
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if xq != 54 {
		goto fe
	}
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	mK = 36 - Rc
Z:
	if mK != 0 {
		goto ff
	}
	xr = 3
fg:
	en = l1 + xr
	xs = 9224196
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if xt == 0 {
		goto fh
	}
	mL = en + 1
	fB = xs
	mM = 6
	mN = xt
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = 0
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	if base.B2i32(mM == xu)|(base.B2i32(mN != xv)|base.B2i32(xv == xu)) != 0 {
		xy = fB
		xz = mN
		goto fj
	}
	mO = 1
	xw = fB + mO
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(mL))))
	if xx != 0 {
		mL = mL + mO
		fB = xw
		mM = mM - mO
		mN = xx
		goto fi
	}
	xy = xw
	xz = 0
fj:
	xA = xy
	xB = xz
fk:
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(xA))))
	if xB-Rd != 0 {
		goto fl
	}
	m.StepsLeft = b - 1
	xC = Fn6376(m, en+7, d+360, 10)
	a = m.M
	b = m.StepsLeft
	Re = m.ExcPending
	if Re != 0 {
		goto a
	}
	xD = *(*int32)(unsafe.Add(a, uint32(d)+360))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(xD))))
	if xE == 36 {
		goto fm
	}
	xF = xo
	xG = en
fn:
	mP = xF
	aw = xG
	xH = base.B2i32(xE == 36)
fo:
	Rf = 8574386
	Rg = m.G0
	aD = Rg - 32
	m.G0 = aD
	mQ = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if mQ != 0 {
		goto fp
	}
fq:
	m.StepsLeft = b - 1
	Ri = Fn6385(m, aw, base.I32_extend8_s(mQ))
	a = m.M
	b = m.StepsLeft
	fC = Ri
v:
	m.G0 = aD + 32
	xN = fC - aw
	if l0&3 == 0 {
		cj = l0
		goto h
	}
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Rl == 0 {
		goto fr
	}
	fD = l0 + 1
	if fD&3 == 0 {
		cj = fD
		goto h
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if Rm == 0 {
		eo = fD
		goto i
	}
	fE = l0 + 2
	if fE&3 == 0 {
		cj = fE
		goto h
	}
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if Rn == 0 {
		eo = fE
		goto i
	}
	xO = 3
	fF = l0 + xO
	if fF&xO == 0 {
		cj = fF
		goto h
	}
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if Ro == 0 {
		eo = fF
		goto i
	}
	mW = l0 + 4
	if mW&3 != 0 {
		eo = mW
		goto i
	}
	cj = mW
h:
	xP = cj - 5
	xQ = cj - 4
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xR = 4
	xS = xP + xR
	mX = xQ + xR
	xT = *(*int32)(unsafe.Add(a, uint32(mX)))
	xU = -2139062144
	if (16843008-xT|xT)&xU == xU {
		xP = xS
		xQ = mX
		goto fs
	}
	xV = xS
	mY = mX
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xW = 1
	xX = xV + xW
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	if Rp != 0 {
		xV = xX
		mY = mY + xW
		goto ft
	}
	eo = xX
i:
	h = eo - l0
fu:
	if l0&7 != 0 {
		goto fv
	}
	F = l0
	m2 = d
	m3 = p
	m4 = p
	x1 = p
fw:
	if uint32(xN) < 16 {
		goto fx
	}
	r = 16
fy:
	x2 = aw & 7
	if x2 == 0 {
		goto fz
	}
	fG = m2 - (r+24)&-16
	fH = fG + 8
	m.G0 = fG
	if r != 0 {
		goto fA
	}
fB:
	Rs = 0
	*(*uint8)(unsafe.Add(a, uint32(fH+r))) = uint8(Rs)
	O = fH
	m5 = fG
	m6 = fH
	m7 = fG
fC:
	la = 0
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = la
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = la
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = la
	x = d + 360
	um = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(um == la) == 0 {
		goto fD
	}
	ck = F
	aE = h
fE:
	if 128 <= uint32(aE) {
		goto fF
	}
	x7 = ck
	na = aE
fG:
	if na != 0 {
		x8 = x7
		fL = na
		goto aa
	}
fH:
	uo = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(uo == 0) == 0 {
		goto fI
	}
	cl = O
	aF = r
fJ:
	if 128 <= uint32(aF) {
		goto fK
	}
	yf = cl
	ng = aF
fL:
	if ng != 0 {
		yg = yf
		fQ = ng
		goto ab
	}
fM:
	lb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = lb
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = lb
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = lb
	k = d + 16
	uq = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(uq == lb) == 0 {
		goto fN
	}
	cm = F
	aG = h
fO:
	if 128 <= uint32(aG) {
		goto fP
	}
	yn = cm
	nm = aG
fQ:
	if nm != 0 {
		yo = yn
		fV = nm
		goto ac
	}
fR:
	us = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(us == 0) == 0 {
		goto fS
	}
	cn = O
	aH = r
fT:
	if 128 <= uint32(aH) {
		goto fU
	}
	yv = cn
	ns = aH
fV:
	if ns != 0 {
		yw = yv
		f0 = ns
		goto ad
	}
fW:
	uu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(uu == 0) == 0 {
		goto fX
	}
	co = F
	aI = h
fY:
	if 128 <= uint32(aI) {
		goto fZ
	}
	yD = co
	ny = aI
f0:
	if ny != 0 {
		yE = yD
		f5 = ny
		goto ae
	}
f1:
	cp = d + 80
	cq = d + 424
	f = d + 768
	LV = *(*int64)(unsafe.Add(a, uint32(k)+64))
	uw = *(*int64)(unsafe.Add(a, uint32(k)+80))
	S = LV + uw
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = S
	LW = *(*int64)(unsafe.Add(a, uint32(k)+72))
	if uint64(S) < uint64(LV) {
		goto f2
	}
	bo = LW
f3:
	nC = d + 104
	if 111 < uint64(uw) {
		goto f4
	}
	f7 = 112
f5:
	yH = base.I32_wrap_i64(uw)
	yI = f7 - yH
	if yI != 0 {
		goto f6
	}
f7:
	yJ = nC + f7
	LY = 37
	LZ = 65280
	L0 = 21
	L3 = 16711680
	L4 = 5
	L6 = 4278190080
	L8 = 11
	L9 = 1095216660480
	Ma = 27
	Mb = 280375465082880
	Mc = 43
	Md = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(yJ+8))) = int64(uint64(S)>>53)&255 | (int64(uint64(S)>>(uint(LY)%64))&LZ | (int64(uint64(S)>>(uint(L0)%64))&L3 | (int64(uint64(S)>>(uint(L4)%64))&L6 | (S<<(uint(L8)%64)&L9 | (S<<(uint(Ma)%64)&Mb | (S<<(uint(Mc)%64)&Md | S<<59))))))
	Me = bo << 3
	Mf = 56
	*(*int64)(unsafe.Add(a, uint32(yJ))) = int64(uint64(bo)>>(uint(LY)%64))&LZ | (int64(uint64(bo)>>(uint(L0)%64))&L3 | (int64(uint64(bo)>>(uint(L4)%64))&L6 | (bo<<(uint(L8)%64)&L9 | (bo<<(uint(Ma)%64)&Mb | (bo<<(uint(Mc)%64)&Md | (Me|int64(uint64(S)>>61))<<(uint(Mf)%64)))))) | int64(uint64(Me)>>(uint(Mf)%64))
	m.StepsLeft = b - 1
	Fn2014(m, nC, f7+16, k)
	a = m.M
	b = m.StepsLeft
	ep = 0
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep != 64 {
		goto f9
	}
	bH = h
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 65 <= uint32(bH) {
		goto gb
	}
	Z = d + 360
	uz = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	if base.B2i32(uz == 0) == 0 {
		goto gc
	}
	cs = f
	aK = bH
gd:
	if 128 <= uint32(aK) {
		goto ge
	}
	yW = cs
	nL = aK
gf:
	if nL != 0 {
		yX = yW
		gh = nL
		goto af
	}
gg:
	gj = h
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj != 0 {
		goto gi
	}
	bM = d + 360
	Mr = *(*int64)(unsafe.Add(a, uint32(bM)+64))
	uF = *(*int64)(unsafe.Add(a, uint32(bM)+80))
	T = Mr + uF
	*(*int64)(unsafe.Add(a, uint32(bM)+64)) = T
	Ms = *(*int64)(unsafe.Add(a, uint32(bM)+72))
	if uint64(T) < uint64(Mr) {
		goto gj
	}
	bq = Ms
gk:
	n1 = d + 448
	if 111 < uint64(uF) {
		goto gl
	}
	gw = 112
gm:
	zg = base.I32_wrap_i64(uF)
	zh = gw - zg
	if zh != 0 {
		goto gn
	}
gp:
	zi = n1 + gw
	Mu = 37
	Mv = 65280
	Mw = 21
	Mx = 16711680
	My = 5
	Mz = 4278190080
	MA = 11
	MB = 1095216660480
	MC = 27
	MD = 280375465082880
	ME = 43
	MF = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zi+8))) = int64(uint64(T)>>53)&255 | (int64(uint64(T)>>(uint(Mu)%64))&Mv | (int64(uint64(T)>>(uint(Mw)%64))&Mx | (int64(uint64(T)>>(uint(My)%64))&Mz | (T<<(uint(MA)%64)&MB | (T<<(uint(MC)%64)&MD | (T<<(uint(ME)%64)&MF | T<<59))))))
	MG = bq << 3
	MH = 56
	*(*int64)(unsafe.Add(a, uint32(zi))) = int64(uint64(bq)>>(uint(Mu)%64))&Mv | (int64(uint64(bq)>>(uint(Mw)%64))&Mx | (int64(uint64(bq)>>(uint(My)%64))&Mz | (bq<<(uint(MA)%64)&MB | (bq<<(uint(MC)%64)&MD | (bq<<(uint(ME)%64)&MF | (MG|int64(uint64(T)>>61))<<(uint(MH)%64)))))) | int64(uint64(MG)>>(uint(MH)%64))
	m.StepsLeft = b - 1
	Fn2014(m, n1, gw+16, bM)
	a = m.M
	b = m.StepsLeft
	eq = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eq != 64 {
		goto gr
	}
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(cp))) = uG
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = uG
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	n2 = h
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n2 != 0 {
		goto gt
	}
	bO = d + 16
	cw = d + 704
	MQ = *(*int64)(unsafe.Add(a, uint32(bO)+64))
	uJ = *(*int64)(unsafe.Add(a, uint32(bO)+80))
	U = MQ + uJ
	*(*int64)(unsafe.Add(a, uint32(bO)+64)) = U
	MR = *(*int64)(unsafe.Add(a, uint32(bO)+72))
	if uint64(U) < uint64(MQ) {
		goto gu
	}
	bs = MR
gv:
	n9 = d + 104
	if 111 < uint64(uJ) {
		goto gw
	}
	gC = 112
gx:
	zr = base.I32_wrap_i64(uJ)
	zs = gC - zr
	if zs != 0 {
		goto gy
	}
gz:
	zt = n9 + gC
	MT = 37
	MU = 65280
	MV = 21
	MW = 16711680
	MX = 5
	MY = 4278190080
	MZ = 11
	M0 = 1095216660480
	M1 = 27
	M2 = 280375465082880
	M3 = 43
	M4 = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zt+8))) = int64(uint64(U)>>53)&255 | (int64(uint64(U)>>(uint(MT)%64))&MU | (int64(uint64(U)>>(uint(MV)%64))&MW | (int64(uint64(U)>>(uint(MX)%64))&MY | (U<<(uint(MZ)%64)&M0 | (U<<(uint(M1)%64)&M2 | (U<<(uint(M3)%64)&M4 | U<<59))))))
	M5 = bs << 3
	M6 = 56
	*(*int64)(unsafe.Add(a, uint32(zt))) = int64(uint64(bs)>>(uint(MT)%64))&MU | (int64(uint64(bs)>>(uint(MV)%64))&MW | (int64(uint64(bs)>>(uint(MX)%64))&MY | (bs<<(uint(MZ)%64)&M0 | (bs<<(uint(M1)%64)&M2 | (bs<<(uint(M3)%64)&M4 | (M5|int64(uint64(U)>>61))<<(uint(M6)%64)))))) | int64(uint64(M5)>>(uint(M6)%64))
	m.StepsLeft = b - 1
	Fn2014(m, n9, gC+16, bO)
	a = m.M
	b = m.StepsLeft
	er = 0
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er != 64 {
		goto gB
	}
	if 32769 <= uint32(h) {
		goto gC
	}
	oa = m5 - (h+15)&-16
	m.G0 = oa
	zu = oa
	J = oa
gD:
	es = h
	gD = J
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 <= uint32(es) {
		goto gF
	}
	if es != 0 {
		goto gG
	}
gH:
	uK = 0
	*(*int64)(unsafe.Add(a, uint32(cp))) = uK
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = uK
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = uK
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	ob = 0
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(ob) < uint32(Rv+16) {
		goto gJ
	}
	bQ = d + 16
	Nf = *(*int64)(unsafe.Add(a, uint32(bQ)+64))
	uN = *(*int64)(unsafe.Add(a, uint32(bQ)+80))
	V = Nf + uN
	*(*int64)(unsafe.Add(a, uint32(bQ)+64)) = V
	Ng = *(*int64)(unsafe.Add(a, uint32(bQ)+72))
	if uint64(V) < uint64(Nf) {
		goto gK
	}
	bu = Ng
gL:
	oi = d + 104
	if 111 < uint64(uN) {
		goto gM
	}
	gJ = 112
gN:
	zE = base.I32_wrap_i64(uN)
	zF = gJ - zE
	if zF != 0 {
		goto gO
	}
gP:
	zG = oi + gJ
	Ni = 37
	Nj = 65280
	Nk = 21
	Nl = 16711680
	Nm = 5
	Nn = 4278190080
	No = 11
	Np = 1095216660480
	Nq = 27
	Nr = 280375465082880
	Ns = 43
	Nt = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zG+8))) = int64(uint64(V)>>53)&255 | (int64(uint64(V)>>(uint(Ni)%64))&Nj | (int64(uint64(V)>>(uint(Nk)%64))&Nl | (int64(uint64(V)>>(uint(Nm)%64))&Nn | (V<<(uint(No)%64)&Np | (V<<(uint(Nq)%64)&Nr | (V<<(uint(Ns)%64)&Nt | V<<59))))))
	Nu = bu << 3
	Nv = 56
	*(*int64)(unsafe.Add(a, uint32(zG))) = int64(uint64(bu)>>(uint(Ni)%64))&Nj | (int64(uint64(bu)>>(uint(Nk)%64))&Nl | (int64(uint64(bu)>>(uint(Nm)%64))&Nn | (bu<<(uint(No)%64)&Np | (bu<<(uint(Nq)%64)&Nr | (bu<<(uint(Ns)%64)&Nt | (Nu|int64(uint64(V)>>61))<<(uint(Nv)%64)))))) | int64(uint64(Nu)>>(uint(Nv)%64))
	m.StepsLeft = b - 1
	Fn2014(m, oi, gJ+16, bQ)
	a = m.M
	b = m.StepsLeft
	et = 0
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et != 64 {
		goto gR
	}
	cy = zu - (r+15)&-16
	m.G0 = cy
	if r != 0 {
		goto gS
	}
gT:
	aP = 0
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP != mP {
		goto gV
	}
	Ay = 9224192
	oU = 123
	m.StepsLeft = b - 1
	Az = Fn6393(m, Ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ry = Fn6396(m, H, Ay, oU)
	a = m.M
	b = m.StepsLeft
	if uint32(Az) < uint32(oU) {
		goto gW
	}
	AA = oU
gX:
	oV = Ry + AA
	if xH != 0 {
		goto gY
	}
	hh = 120
	AD = oV
gZ:
	AE = 0
	if AE < hh {
		goto g0
	}
	oW = AE
g1:
	if uint32(oW) < uint32(r) {
		goto g2
	}
	ev = r
g3:
	m.StepsLeft = b - 1
	AF = Fn6393(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	RA = Fn6396(m, AD, O, ev)
	a = m.M
	b = m.StepsLeft
	if uint32(AF) < uint32(ev) {
		goto g4
	}
	AG = ev
g5:
	oX = RA + AG
	oY = hh - ev
	if 0 < oY {
		goto g6
	}
	AI = oX
	AJ = oY
g7:
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	hi = AI
	oZ = 4
	hj = AJ
	o0 = RC | (RD<<8 | RE<<16)
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = 0
	if base.B2i32(oZ == o1)|base.B2i32(hj <= o1) == o1 {
		goto g9
	}
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	hk = hi
	hl = 0
	o3 = RG | (RH<<8 | RI<<16)
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AK = hl + hj
	AL = 0
	if base.B2i32(hl == -4)|base.B2i32(AK <= AL) == AL {
		goto hb
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	hm = hk
	hn = 0
	o4 = RK | (RL<<8 | RM<<16)
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AN = hn + AK
	AO = 0
	if base.B2i32(hn == -4)|base.B2i32(AN <= AO) == AO {
		goto hd
	}
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ho = hm
	o5 = 4
	hp = AN
	o6 = RO | (RP<<8 | RQ<<16)
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o7 = 0
	if base.B2i32(o5 == o7)|base.B2i32(hp <= o7) == o7 {
		goto hf
	}
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	hq = ho
	hr = 0
	o9 = RS | (RT<<8 | RU<<16)
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = hr + hp
	AR = 0
	if base.B2i32(hr == -4)|base.B2i32(AQ <= AR) == AR {
		goto hh
	}
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	hs = hq
	ht = 0
	pa = RW | (RX<<8 | RY<<16)
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AT = ht + AQ
	AU = 0
	if base.B2i32(ht == -4)|base.B2i32(AT <= AU) == AU {
		goto hj
	}
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	hu = hs
	pb = 4
	hv = AT
	pc = R0 | (R1<<8 | R2<<16)
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = 0
	if base.B2i32(pb == pd)|base.B2i32(hv <= pd) == pd {
		goto hl
	}
	R4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	hw = hu
	hx = 0
	pf = R4 | (R5<<8 | R6<<16)
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AW = hx + hv
	AX = 0
	if base.B2i32(hx == -4)|base.B2i32(AW <= AX) == AX {
		goto hn
	}
	R8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	hy = hw
	hz = 0
	pg = R8 | (R9<<8 | Sa<<16)
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AZ = hz + AW
	A0 = 0
	if base.B2i32(hz == -4)|base.B2i32(AZ <= A0) == A0 {
		goto hp
	}
	Sc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	Se = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hA = hy
	ph = 4
	hB = AZ
	pi = Sc | (Sd<<8 | Se<<16)
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = 0
	if base.B2i32(ph == pj)|base.B2i32(hB <= pj) == pj {
		goto hr
	}
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	hC = hA
	hD = 0
	pl = Sg | (Sh<<8 | Si<<16)
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A2 = hD + hB
	A3 = 0
	if base.B2i32(hD == -4)|base.B2i32(A2 <= A3) == A3 {
		goto ht
	}
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	Sm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	hE = hC
	hF = 0
	pm = Sk | (Sl<<8 | Sm<<16)
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A5 = hF + A2
	A6 = 0
	if base.B2i32(hF == -4)|base.B2i32(A5 <= A6) == A6 {
		goto hv
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hG = hE
	pn = 4
	hH = A5
	po = So | (Sp<<8 | Sq<<16)
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = 0
	if base.B2i32(pn == pp)|base.B2i32(hH <= pp) == pp {
		goto hx
	}
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	St = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	hI = hG
	hJ = 0
	pr = Ss | (St<<8 | Su<<16)
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A8 = hJ + hH
	A9 = 0
	if base.B2i32(hJ == -4)|base.B2i32(A8 <= A9) == A9 {
		goto hz
	}
	Sw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	hK = hI
	hL = 0
	ps = Sw | (Sx<<8 | Sy<<16)
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bb = hL + A8
	Bc = 0
	if base.B2i32(hL == -4)|base.B2i32(Bb <= Bc) == Bc {
		goto hB
	}
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hM = hK
	pt = 4
	hN = Bb
	pu = SA | (SB<<8 | SC<<16)
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = 0
	if base.B2i32(pt == pv)|base.B2i32(hN <= pv) == pv {
		goto hD
	}
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	SG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	hO = hM
	hP = 0
	px = SE | (SF<<8 | SG<<16)
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Be = hP + hN
	Bf = 0
	if base.B2i32(hP == -4)|base.B2i32(Be <= Bf) == Bf {
		goto hF
	}
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	hQ = hO
	hR = 0
	py = SI | (SJ<<8 | SK<<16)
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bh = hR + Be
	Bi = 0
	if base.B2i32(hR == -4)|base.B2i32(Bh <= Bi) == Bi {
		goto hH
	}
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	hS = hQ
	pz = 4
	hT = Bh
	pA = SM | (SN<<8 | SO<<16)
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = 0
	if base.B2i32(pz == pB)|base.B2i32(hT <= pB) == pB {
		goto hJ
	}
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	hU = hS
	hV = 0
	pD = SQ | (SR<<8 | SS<<16)
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bk = hV + hT
	Bl = 0
	if base.B2i32(hV == -4)|base.B2i32(Bk <= Bl) == Bl {
		goto hL
	}
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	hW = hU
	hX = 0
	pE = SU | (SV<<8 | SW<<16)
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bn = hX + Bk
	Bo = 0
	if base.B2i32(hX == -4)|base.B2i32(Bn <= Bo) == Bo {
		goto hN
	}
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	hY = 0
	hZ = Bn
	pF = SY
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bq = hW + hY
	Br = 0
	if base.B2i32(hY == 2)|base.B2i32(hZ <= Br) == Br {
		goto hP
	}
	Bt = 0
	if hZ <= Bt {
		goto hQ
	}
	S0 = 0
	*(*uint8)(unsafe.Add(a, uint32(Bq))) = uint8(S0)
	pG = H
hR:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(cq))) = u2
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = u2
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	aW = d + 360
	N7 = *(*int64)(unsafe.Add(a, uint32(aW)+64))
	u3 = *(*int64)(unsafe.Add(a, uint32(aW)+80))
	X = N7 + u3
	*(*int64)(unsafe.Add(a, uint32(aW)+64)) = X
	N8 = *(*int64)(unsafe.Add(a, uint32(aW)+72))
	if uint64(X) < uint64(N7) {
		goto hS
	}
	by = N8
hT:
	pH = d + 448
	if 111 < uint64(u3) {
		goto hU
	}
	h0 = 112
hV:
	Bu = base.I32_wrap_i64(u3)
	Bv = h0 - Bu
	if Bv != 0 {
		goto hW
	}
hX:
	Bw = pH + h0
	Oa = 37
	Ob = 65280
	Oc = 21
	Od = 16711680
	Oe = 5
	Of = 4278190080
	Og = 11
	Oh = 1095216660480
	Oi = 27
	Oj = 280375465082880
	Ok = 43
	Ol = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(Bw+8))) = int64(uint64(X)>>53)&255 | (int64(uint64(X)>>(uint(Oa)%64))&Ob | (int64(uint64(X)>>(uint(Oc)%64))&Od | (int64(uint64(X)>>(uint(Oe)%64))&Of | (X<<(uint(Og)%64)&Oh | (X<<(uint(Oi)%64)&Oj | (X<<(uint(Ok)%64)&Ol | X<<59))))))
	Om = by << 3
	On = 56
	*(*int64)(unsafe.Add(a, uint32(Bw))) = int64(uint64(by)>>(uint(Oa)%64))&Ob | (int64(uint64(by)>>(uint(Oc)%64))&Od | (int64(uint64(by)>>(uint(Oe)%64))&Of | (by<<(uint(Og)%64)&Oh | (by<<(uint(Oi)%64)&Oj | (by<<(uint(Ok)%64)&Ol | (Om|int64(uint64(X)>>61))<<(uint(On)%64)))))) | int64(uint64(Om)>>(uint(On)%64))
	m.StepsLeft = b - 1
	Fn2014(m, pH, h0+16, aW)
	a = m.M
	b = m.StepsLeft
	ew = 0
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ew != 64 {
		goto hZ
	}
	base.MemoryFill(m, cw, int32(0), int32(64))
	if h != 0 {
		goto h0
	}
h1:
	if r != 0 {
		goto h2
	}
h3:
	base.MemoryFill(m, aW, int32(0), int32(344))
	base.MemoryFill(m, d+16, int32(0), int32(344))
	if m3 != 0 {
		goto h4
	}
h5:
	if m6 != 0 {
		goto h6
	}
h7:
	Bx = 0
	if base.B2i32(m4 == Bx)|x1 == Bx {
		goto h8
	}
h9:
	By = 0
	if x2|base.B2i32(m7 == By) == By {
		goto ia
	}
ib:
	if uint32(h) < 32769 {
		pI = pG
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4827(m, J)
	a = m.M
	b = m.StepsLeft
	S3 = m.ExcPending
	if S3 != 0 {
		goto a
	}
	pI = pG
ag:
	m.G0 = d + 832
	if pI == 0 {
		goto ic
	}
	if H&3 == 0 {
		cF = H
		goto j
	}
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if S5 == 0 {
		goto id
	}
	h1 = H + 1
	if h1&3 == 0 {
		cF = h1
		goto j
	}
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if S6 == 0 {
		ex = h1
		goto k
	}
	h2 = H + 2
	if h2&3 == 0 {
		cF = h2
		goto j
	}
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	if S7 == 0 {
		ex = h2
		goto k
	}
	Bz = 3
	h3 = H + Bz
	if h3&Bz == 0 {
		cF = h3
		goto j
	}
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	if S8 == 0 {
		ex = h3
		goto k
	}
	pJ = H + 4
	if pJ&3 != 0 {
		ex = pJ
		goto k
	}
	cF = pJ
j:
	BA = cF - 5
	BB = cF - 4
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BC = 4
	BD = BA + BC
	pK = BB + BC
	BE = *(*int32)(unsafe.Add(a, uint32(pK)))
	BF = -2139062144
	if (16843008-BE|BE)&BF == BF {
		BA = BD
		BB = pK
		goto ie
	}
	BG = BD
	pL = pK
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BH = 1
	BI = BG + BH
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(pL))))
	if S9 != 0 {
		BG = BI
		pL = pL + BH
		goto ig
	}
	ex = BI
k:
	cG = ex - H
ih:
	m.StepsLeft = b - 1
	ey = Fn4873(m, cG&-8+24)
	a = m.M
	b = m.StepsLeft
	Ta = m.ExcPending
	if Ta != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = 94489280513
	BJ = ey + 16
	if cG != 0 {
		goto ii
	}
ij:
	Tb = 0
	*(*uint8)(unsafe.Add(a, uint32(cG+BJ))) = uint8(Tb)
	base.MemoryFill(m, H, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4827(m, H)
	a = m.M
	b = m.StepsLeft
	Tc = m.ExcPending
	if Tc != 0 {
		goto a
	}
	A = ey
	goto b
b8:
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Ox != 36 {
		A = p
		goto b
	}
	Oy = m.G0
	c = Oy - 320
	m.G0 = c
	if l0&3 == 0 {
		cc = l0
		goto l
	}
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Oz == 0 {
		goto ik
	}
	e6 = l0 + 1
	if e6&3 == 0 {
		cc = e6
		goto l
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if OA == 0 {
		dG = e6
		goto m
	}
	e7 = l0 + 2
	if e7&3 == 0 {
		cc = e7
		goto l
	}
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if OB == 0 {
		dG = e7
		goto m
	}
	u4 = 3
	e8 = l0 + u4
	if e8&u4 == 0 {
		cc = e8
		goto l
	}
	OC = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if OC == 0 {
		dG = e8
		goto m
	}
	ld = l0 + 4
	if ld&3 != 0 {
		dG = ld
		goto m
	}
	cc = ld
l:
	u5 = cc - 5
	u6 = cc - 4
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = 4
	u8 = u5 + u7
	le = u6 + u7
	u9 = *(*int32)(unsafe.Add(a, uint32(le)))
	va = -2139062144
	if (16843008-u9|u9)&va == va {
		u5 = u8
		u6 = le
		goto il
	}
	vb = u8
	lf = le
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vc = 1
	vd = vb + vc
	OD = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if OD != 0 {
		vb = vd
		lf = lf + vc
		goto im
	}
	dG = vd
m:
	j = dG - l0
in:
	OE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if OE != 36 {
		lg = 0
		goto ah
	}
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if OF != 49 {
		lg = 0
		goto ah
	}
	OG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if OG == 36 {
		goto io
	}
	ve = 0
ip:
	lg = ve
ah:
	v = lg + l1
	n = p
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
	vg = 0
	if base.B2i32(vf == vg)|base.B2i32(vf == 36)|base.B2i32(n == 8) == vg {
		goto ir
	}
	w = c + 152
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(w)))
	vh = (lh + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = vh
	OH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = OH + base.B2i32(uint32(vh) < uint32(lh)) + int32(uint32(j)>>29)
	li = lh & 63
	if li != 0 {
		goto is
	}
	lj = l0
	dI = j
it:
	if uint32(dI) < 64 {
		goto iu
	}
	m.StepsLeft = b - 1
	OJ = Fn3077(m, w, lj, dI&-64)
	a = m.M
	b = m.StepsLeft
	vk = OJ
	lk = dI & 63
iv:
	if lk == 0 {
		goto w
	}
	base.MemoryCopy(m, c+176, vk, lk)
w:
	e9 = 8574348
	dJ = 3
	ll = *(*int32)(unsafe.Add(a, uint32(w)))
	vl = (ll + dJ) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = vl
	OK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = OK + base.B2i32(uint32(vl) < uint32(ll)) + 0
	lm = ll & 63
	if lm != 0 {
		goto iw
	}
	ln = e9
	dL = dJ
ix:
	if uint32(dL) < 64 {
		goto iy
	}
	m.StepsLeft = b - 1
	OM = Fn3077(m, w, ln, dL&-64)
	a = m.M
	b = m.StepsLeft
	vo = OM
	lo = dL & 63
iz:
	if lo == 0 {
		goto ai
	}
	base.MemoryCopy(m, c+176, vo, lo)
ai:
	lp = *(*int32)(unsafe.Add(a, uint32(w)))
	vp = (lp + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = vp
	ON = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ON + base.B2i32(uint32(vp) < uint32(lp)) + int32(uint32(n)>>29)
	lq = lp & 63
	if lq != 0 {
		goto iA
	}
	lr = v
	dN = n
iB:
	if uint32(dN) < 64 {
		goto iC
	}
	m.StepsLeft = b - 1
	OP = Fn3077(m, w, lr, dN&-64)
	a = m.M
	b = m.StepsLeft
	vs = OP
	ls = dN & 63
iD:
	if ls == 0 {
		goto x
	}
	base.MemoryCopy(m, c+176, vs, ls)
x:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	vt = (lt + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vt
	OQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = OQ + base.B2i32(uint32(vt) < uint32(lt)) + int32(uint32(j)>>29)
	lu = lt & 63
	if lu != 0 {
		goto iE
	}
	lv = l0
	dP = j
iF:
	if uint32(dP) < 64 {
		goto iG
	}
	m.StepsLeft = b - 1
	OS = Fn3077(m, c, lv, dP&-64)
	a = m.M
	b = m.StepsLeft
	vw = OS
	lw = dP & 63
iH:
	if lw == 0 {
		goto y
	}
	base.MemoryCopy(m, c+24, vw, lw)
y:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	vx = (lx + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vx
	OT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = OT + base.B2i32(uint32(vx) < uint32(lx)) + int32(uint32(n)>>29)
	ly = lx & 63
	if ly != 0 {
		goto iI
	}
	lz = v
	dR = n
iJ:
	if uint32(dR) < 64 {
		goto iK
	}
	m.StepsLeft = b - 1
	OV = Fn3077(m, c, lz, dR&-64)
	a = m.M
	b = m.StepsLeft
	vA = OV
	lA = dR & 63
iL:
	if lA == 0 {
		goto z
	}
	base.MemoryCopy(m, c+24, vA, lA)
z:
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	vB = (lB + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vB
	OW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = OW + base.B2i32(uint32(vB) < uint32(lB)) + int32(uint32(j)>>29)
	lC = lB & 63
	if lC != 0 {
		goto iM
	}
	lD = l0
	dT = j
iN:
	if uint32(dT) < 64 {
		goto iO
	}
	m.StepsLeft = b - 1
	OY = Fn3077(m, c, lD, dT&-64)
	a = m.M
	b = m.StepsLeft
	vE = OY
	lE = dT & 63
iP:
	if lE == 0 {
		goto A
	}
	base.MemoryCopy(m, c+24, vE, lE)
A:
	C = c + 304
	dU = c + 24
	vF = *(*int32)(unsafe.Add(a, uint32(c)))
	vG = 63
	lF = vF & vG
	OZ = 128
	*(*uint8)(unsafe.Add(a, uint32(dU+lF))) = uint8(OZ)
	vH = lF + 1
	fa = lF ^ vG
	if 7 < uint32(fa) {
		goto iQ
	}
	if fa != 0 {
		goto iR
	}
iS:
	vI = 64
	m.StepsLeft = b - 1
	O0 = Fn3077(m, c, dU, vI)
	a = m.M
	b = m.StepsLeft
	O1 = *(*int32)(unsafe.Add(a, uint32(c)))
	vJ = 0
	vK = vI
	vL = O1
iT:
	vM = vK - 8
	if vM != 0 {
		goto iU
	}
iV:
	vN = vL << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = vN
	*(*int32)(unsafe.Add(a, uint32(c))) = vN
	O2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = O2
	m.StepsLeft = b - 1
	O3 = Fn3077(m, c, dU, 64)
	a = m.M
	b = m.StepsLeft
	O4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(O4)
	O5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = 8
	O6 = int32(uint32(O5) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(O6)
	O7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(O7)
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(O8)
	O9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(O9)
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Pb = int32(uint32(Pa) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(Pb)
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(Pc)
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(Pd)
	Pe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(Pe)
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Pg = int32(uint32(Pf) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+9)) = uint8(Pg)
	Ph = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(C)+10)) = uint8(Ph)
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(C)+11)) = uint8(Pi)
	Pj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(Pj)
	Pk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Pl = int32(uint32(Pk) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+13)) = uint8(Pl)
	Pm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(C)+14)) = uint8(Pm)
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(Pn)
	m.StepsLeft = b - 1
	Fn6378(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dV = j
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dV {
		goto iX
	}
	base.MemoryFill(m, c+304, int32(0), int32(16))
	fd = j
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fd != 0 {
		goto iZ
	}
	Pu = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(Pu)
	Pv = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, _consts[74])) = uint16(Pv)
	fe = 11289635
	cf = n + 1
	if cf == 0 {
		goto i0
	}
	d2 = cf - 1
	if (fe^v)&3 != 0 {
		goto i1
	}
	ff = 0
	if base.B2i32(v&3 == ff)|base.B2i32(d2 == ff) == ff {
		goto i2
	}
	aC = v
	bA = d2
	d3 = base.B2i32(d2 != ff)
	bB = fe
n:
	if d3 == 0 {
		ft = aC
		fu = bB
		goto B
	}
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(Pw == 0)|base.B2i32(uint32(bA) < 4) != 0 {
		fo = aC
		fp = bA
		fq = bB
		goto aj
	}
	fm = aC
	lR = bA
	fn = bB
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int32)(unsafe.Add(a, uint32(fm)))
	v7 = -2139062144
	if (16843008-lS|lS)&v7 != v7 {
		cg = fm
		ch = lR
		ci = fn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = lS
	lT = 4
	v8 = fn + lT
	v9 = fm + lT
	lU = lR - lT
	if 3 < uint32(lU) {
		fm = v9
		lR = lU
		fn = v8
		goto i3
	}
	fo = v9
	fp = lU
	fq = v8
aj:
	if fp == 0 {
		ft = fo
		fu = fq
		goto B
	}
	cg = fo
	ch = fp
	ci = fq
c:
	fr = cg
	wa = ch
	fs = ci
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(wb)
	if wb == 0 {
		ft = fr
		fu = fs
		goto B
	}
	lV = 1
	wc = fs + lV
	wd = fr + lV
	we = wa - lV
	if we != 0 {
		fr = wd
		wa = we
		fs = wc
		goto i4
	}
	ft = wd
	fu = wc
B:
	Px = 0
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(Px)
	wf = ft
i5:
	m.StepsLeft = b - 1
	Py = Fn6393(m, wf)
	a = m.M
	b = m.StepsLeft
	wg = 11289627
	wh = 11289628
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = 4
	wj = wg + wi
	lW = wh + wi
	wk = *(*int32)(unsafe.Add(a, uint32(lW)))
	wl = -2139062144
	if (16843008-wk|wk)&wl == wl {
		wg = wj
		wh = lW
		goto i6
	}
	wm = wj
	lX = lW
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wn = 1
	wo = wm + wn
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if Pz != 0 {
		wm = wo
		lX = lX + wn
		goto i7
	}
	PA = 36
	*(*uint16)(unsafe.Add(a, uint32(wo-11289632)+uint32(_consts[74]))) = uint16(PA)
	D = c + 304
	u = c + 152
	d4 = c + 176
	wp = *(*int32)(unsafe.Add(a, uint32(u)))
	wq = 63
	lY = wp & wq
	PB = 128
	*(*uint8)(unsafe.Add(a, uint32(d4+lY))) = uint8(PB)
	wr = lY + 1
	fv = lY ^ wq
	if 7 < uint32(fv) {
		goto i8
	}
	if fv != 0 {
		goto i9
	}
ja:
	ws = 64
	m.StepsLeft = b - 1
	PC = Fn3077(m, u, d4, ws)
	a = m.M
	b = m.StepsLeft
	PD = *(*int32)(unsafe.Add(a, uint32(u)))
	wt = 0
	wu = ws
	wv = PD
jb:
	ww = wu - 8
	if ww != 0 {
		goto jc
	}
jd:
	wx = wv << 3
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = wx
	*(*int32)(unsafe.Add(a, uint32(u))) = wx
	PE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = PE
	m.StepsLeft = b - 1
	PF = Fn3077(m, u, d4, 64)
	a = m.M
	b = m.StepsLeft
	PG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(PG)
	PH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fw = 8
	PI = int32(uint32(PH) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(PI)
	PJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(PJ)
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(PK)
	PL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(PL)
	PM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	PN = int32(uint32(PM) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(PN)
	PO = int32(*(*uint16)(unsafe.Add(a, uint32(u)+14)))
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(PO)
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(PP)
	PQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(PQ)
	PR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	PS = int32(uint32(PR) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+9)) = uint8(PS)
	PT = int32(*(*uint16)(unsafe.Add(a, uint32(u)+18)))
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(PT)
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(PU)
	PV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(PV)
	PW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	PX = int32(uint32(PW) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+13)) = uint8(PX)
	PY = int32(*(*uint16)(unsafe.Add(a, uint32(u)+22)))
	*(*uint8)(unsafe.Add(a, uint32(D)+14)) = uint8(PY)
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+23)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(PZ)
	m.StepsLeft = b - 1
	Fn6378(m, u, 152)
	a = m.M
	b = m.StepsLeft
	d5 = 0
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 != 1000 {
		goto jf
	}
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+310)))
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	mq = n + 11289636
	mr = QJ | (QK<<8 | QL<<16)
	ms = 4
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ms {
		goto jh
	}
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+317)))
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+311)))
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+305)))
	mt = n + 11289640
	mu = QN | (QO<<8 | QP<<16)
	mv = 4
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mv {
		goto jj
	}
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+318)))
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	mw = n + 11289644
	mx = QR | (QS<<8 | QT<<16)
	my = 4
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < my {
		goto jl
	}
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+319)))
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+307)))
	mz = n + 11289648
	mA = QV | (QW<<8 | QX<<16)
	mB = 4
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mB {
		goto jn
	}
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+309)))
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+314)))
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	mC = n + 11289652
	mD = QZ | (Q0<<8 | Q1<<16)
	mE = 4
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mE {
		goto jp
	}
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+315)))
	mF = n + 11289656
	mG = Q3
	mH = 2
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mH {
		goto jr
	}
	Q5 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[75]))) = uint8(Q5)
	*(*int32)(unsafe.Add(a, _consts[76])) = n + 11289658
	base.MemoryFill(m, c+304, int32(0), int32(16))
	m.G0 = c + 320
	xe = 11289627
	xf = 11289628
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = 4
	xh = xe + xg
	mI = xf + xg
	xi = *(*int32)(unsafe.Add(a, uint32(mI)))
	xj = -2139062144
	if (16843008-xi|xi)&xj == xj {
		xe = xh
		xf = mI
		goto js
	}
	xk = xh
	mJ = mI
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xl = 1
	xm = xk + xl
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	if Q6 != 0 {
		xk = xm
		mJ = mJ + xl
		goto jt
	}
	el = xm - 11289632
	m.StepsLeft = b - 1
	em = Fn4873(m, el&-8+24)
	a = m.M
	b = m.StepsLeft
	Q7 = m.ExcPending
	if Q7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(em))) = 94489280513
	xn = em + 16
	if el != 0 {
		goto ju
	}
jv:
	Q8 = 0
	*(*uint8)(unsafe.Add(a, uint32(el+xn))) = uint8(Q8)
	A = em
	goto b
ik:
	j = 0
	goto in
io:
	ve = 3
	goto ip
ir:
	n = n + 1
	goto iq
is:
	vi = c + 176
	vj = vi + li
	dH = 64 - li
	if uint32(j) < uint32(dH) {
		goto jw
	}
	if dH != 0 {
		goto jx
	}
jy:
	m.StepsLeft = b - 1
	OI = Fn3077(m, w, vi, 64)
	a = m.M
	b = m.StepsLeft
	lj = l0 + dH
	dI = j - dH
	goto it
jw:
	if j == 0 {
		goto w
	}
	base.MemoryCopy(m, vj, l0, j)
	goto w
jx:
	base.MemoryCopy(m, vj, l0, dH)
	goto jy
iu:
	vk = lj
	lk = dI
	goto iv
iw:
	vm = c + 176
	vn = vm + lm
	dK = 64 - lm
	if uint32(dJ) < uint32(dK) {
		goto jz
	}
	if dK != 0 {
		goto jA
	}
jB:
	m.StepsLeft = b - 1
	OL = Fn3077(m, w, vm, 64)
	a = m.M
	b = m.StepsLeft
	ln = e9 + dK
	dL = dJ - dK
	goto ix
jz:
	base.MemoryCopy(m, vn, e9, dJ)
	goto ai
jA:
	base.MemoryCopy(m, vn, e9, dK)
	goto jB
iy:
	vo = ln
	lo = dL
	goto iz
iA:
	vq = c + 176
	vr = vq + lq
	dM = 64 - lq
	if uint32(n) < uint32(dM) {
		goto jC
	}
	if dM != 0 {
		goto jD
	}
jE:
	m.StepsLeft = b - 1
	OO = Fn3077(m, w, vq, 64)
	a = m.M
	b = m.StepsLeft
	lr = v + dM
	dN = n - dM
	goto iB
jC:
	if n == 0 {
		goto x
	}
	base.MemoryCopy(m, vr, v, n)
	goto x
jD:
	base.MemoryCopy(m, vr, v, dM)
	goto jE
iC:
	vs = lr
	ls = dN
	goto iD
iE:
	vu = c + 24
	vv = vu + lu
	dO = 64 - lu
	if uint32(j) < uint32(dO) {
		goto jF
	}
	if dO != 0 {
		goto jG
	}
jH:
	m.StepsLeft = b - 1
	OR = Fn3077(m, c, vu, 64)
	a = m.M
	b = m.StepsLeft
	lv = l0 + dO
	dP = j - dO
	goto iF
jF:
	if j == 0 {
		goto y
	}
	base.MemoryCopy(m, vv, l0, j)
	goto y
jG:
	base.MemoryCopy(m, vv, l0, dO)
	goto jH
iG:
	vw = lv
	lw = dP
	goto iH
iI:
	vy = c + 24
	vz = vy + ly
	dQ = 64 - ly
	if uint32(n) < uint32(dQ) {
		goto jI
	}
	if dQ != 0 {
		goto jJ
	}
jK:
	m.StepsLeft = b - 1
	OU = Fn3077(m, c, vy, 64)
	a = m.M
	b = m.StepsLeft
	lz = v + dQ
	dR = n - dQ
	goto iJ
jI:
	if n == 0 {
		goto z
	}
	base.MemoryCopy(m, vz, v, n)
	goto z
jJ:
	base.MemoryCopy(m, vz, v, dQ)
	goto jK
iK:
	vA = lz
	lA = dR
	goto iL
iM:
	vC = c + 24
	vD = vC + lC
	dS = 64 - lC
	if uint32(j) < uint32(dS) {
		goto jL
	}
	if dS != 0 {
		goto jM
	}
jN:
	m.StepsLeft = b - 1
	OX = Fn3077(m, c, vC, 64)
	a = m.M
	b = m.StepsLeft
	lD = l0 + dS
	dT = j - dS
	goto iN
jL:
	if j == 0 {
		goto A
	}
	base.MemoryCopy(m, vD, l0, j)
	goto A
jM:
	base.MemoryCopy(m, vD, l0, dS)
	goto jN
iO:
	vE = lD
	lE = dT
	goto iP
iQ:
	vJ = vH
	vK = fa
	vL = vF
	goto iT
iR:
	base.MemoryFill(m, vH+dU, int32(0), fa)
	goto iS
iU:
	base.MemoryFill(m, vJ+dU, int32(0), vM)
	goto iV
iX:
	cd = c + 152
	fc = c + 304
	vO = 16
	if uint32(vO) <= uint32(dV) {
		goto jO
	}
	aB = dV
jP:
	lG = *(*int32)(unsafe.Add(a, uint32(cd)))
	vP = (lG + aB) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cd))) = vP
	Po = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = Po + base.B2i32(uint32(vP) < uint32(lG)) + int32(uint32(aB)>>29)
	lH = lG & 63
	if lH != 0 {
		goto jQ
	}
	lI = fc
	dX = aB
jR:
	if uint32(dX) < 64 {
		goto jS
	}
	m.StepsLeft = b - 1
	Pq = Fn3077(m, cd, lI, dX&-64)
	a = m.M
	b = m.StepsLeft
	vS = Pq
	lJ = dX & 63
jT:
	if lJ == 0 {
		goto C
	}
	base.MemoryCopy(m, c+176, vS, lJ)
C:
	dV = dV - 16
	goto iW
jO:
	aB = vO
	goto jP
jQ:
	vQ = c + 176
	vR = vQ + lH
	dW = 64 - lH
	if uint32(aB) < uint32(dW) {
		goto jU
	}
	if dW != 0 {
		goto jV
	}
jW:
	m.StepsLeft = b - 1
	Pp = Fn3077(m, cd, vQ, 64)
	a = m.M
	b = m.StepsLeft
	lI = fc + dW
	dX = aB - dW
	goto jR
jU:
	if aB == 0 {
		goto C
	}
	base.MemoryCopy(m, vR, fc, aB)
	goto C
jV:
	base.MemoryCopy(m, vR, fc, dW)
	goto jW
jS:
	vS = lI
	lJ = dX
	goto jT
iZ:
	ce = c + 152
	if fd&1 != 0 {
		goto jX
	}
	dY = l0
jY:
	dZ = 1
	lK = *(*int32)(unsafe.Add(a, uint32(ce)))
	vT = (lK + dZ) & 536870911
	*(*int32)(unsafe.Add(a, uint32(ce))) = vT
	Pr = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = Pr + base.B2i32(uint32(vT) < uint32(lK)) + 0
	lL = lK & 63
	if lL != 0 {
		goto jZ
	}
	lM = dY
	d1 = dZ
j0:
	if uint32(d1) < 64 {
		goto j1
	}
	m.StepsLeft = b - 1
	Pt = Fn3077(m, ce, lM, d1&-64)
	a = m.M
	b = m.StepsLeft
	vW = Pt
	lN = d1 & 63
j2:
	if lN == 0 {
		goto ak
	}
	base.MemoryCopy(m, c+176, vW, lN)
ak:
	fd = int32(uint32(fd) >> 1)
	goto iY
jX:
	dY = c + 304
	goto jY
jZ:
	vU = c + 176
	vV = vU + lL
	d0 = 64 - lL
	if uint32(dZ) < uint32(d0) {
		goto j3
	}
	if d0 != 0 {
		goto j4
	}
j5:
	m.StepsLeft = b - 1
	Ps = Fn3077(m, ce, vU, 64)
	a = m.M
	b = m.StepsLeft
	lM = dY + d0
	d1 = dZ - d0
	goto j0
j3:
	base.MemoryCopy(m, vV, dY, dZ)
	goto ak
j4:
	base.MemoryCopy(m, vV, dY, d0)
	goto j5
j1:
	vW = lM
	lN = d1
	goto j2
i0:
	wf = v
	goto i5
i1:
	fo = v
	fp = d2
	fq = fe
	goto aj
i2:
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(vX)
	if vX == 0 {
		goto j6
	}
	fg = cf - 2
	lO = 0
	vY = 11289636
	fh = v + 1
	if base.B2i32(fh&3 == lO)|base.B2i32(fg == lO) != 0 {
		aC = fh
		bA = fg
		d3 = base.B2i32(fg != lO)
		bB = vY
		goto n
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(vZ)
	if vZ == 0 {
		cg = fh
		ch = fg
		ci = vY
		goto c
	}
	v0 = 3
	fi = cf - v0
	lP = 0
	v1 = 11289637
	fj = v + 2
	if base.B2i32(fj&v0 == lP)|base.B2i32(fi == lP) != 0 {
		aC = fj
		bA = fi
		d3 = base.B2i32(fi != lP)
		bB = v1
		goto n
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(v2)
	if v2 == 0 {
		cg = fj
		ch = fi
		ci = v1
		goto c
	}
	fk = cf - 4
	lQ = 0
	v3 = 3
	v4 = 11289638
	fl = v + v3
	if base.B2i32(fl&v3 == lQ)|base.B2i32(fk == lQ) != 0 {
		aC = fl
		bA = fk
		d3 = base.B2i32(fk != lQ)
		bB = v4
		goto n
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(v5)
	if v5 == 0 {
		cg = fl
		ch = fk
		ci = v4
		goto c
	}
	v6 = cf - 5
	aC = v + 4
	bA = v6
	d3 = base.B2i32(v6 != 0)
	bB = 11289639
	goto n
j6:
	cg = v
	ch = d2
	ci = fe
	goto c
i8:
	wt = wr
	wu = fv
	wv = wp
	goto jb
i9:
	base.MemoryFill(m, wr+d4, int32(0), fv)
	goto ja
jc:
	base.MemoryFill(m, wt+d4, int32(0), ww)
	goto jd
jf:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	wy = d5 & 1
	if wy != 0 {
		goto j7
	}
	fx = c + 304
	d8 = 16
	l5 = *(*int32)(unsafe.Add(a, uint32(c)))
	wD = (l5 + d8) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wD
	P3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P3 + base.B2i32(uint32(wD) < uint32(l5)) + 0
	l6 = l5 & 63
	if l6 != 0 {
		goto j8
	}
	l7 = fx
	ea = d8
j9:
	if uint32(ea) < 64 {
		goto ka
	}
	m.StepsLeft = b - 1
	P5 = Fn3077(m, c, l7, ea&-64)
	a = m.M
	b = m.StepsLeft
	wG = P5
	l8 = ea & 63
kb:
	if l8 == 0 {
		goto D
	}
	base.MemoryCopy(m, c+24, wG, l8)
D:
	wH = d5 & 65535
	P6 = base.I32_rem_u_s(wH, int32(3))
	if P6 != 0 {
		goto kc
	}
kd:
	Qa = base.I32_rem_u_s(wH, int32(7))
	if Qa != 0 {
		goto ke
	}
kf:
	if wy != 0 {
		goto kg
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c)))
	wU = (ml + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wU
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Qh + base.B2i32(uint32(wU) < uint32(ml)) + int32(uint32(j)>>29)
	mm = ml & 63
	if mm != 0 {
		goto kh
	}
	mn = l0
	ej = j
ki:
	if uint32(ej) < 64 {
		goto kj
	}
	m.StepsLeft = b - 1
	Qj = Fn3077(m, c, mn, ej&-64)
	a = m.M
	b = m.StepsLeft
	wX = Qj
	mo = ej & 63
kk:
	if mo == 0 {
		goto o
	}
	base.MemoryCopy(m, c+24, wX, mo)
o:
	wY = 1
	E = c + 304
	ek = c + 24
	wZ = *(*int32)(unsafe.Add(a, uint32(c)))
	w0 = 63
	mp = wZ & w0
	Qk = 128
	*(*uint8)(unsafe.Add(a, uint32(ek+mp))) = uint8(Qk)
	w1 = mp + wY
	fz = mp ^ w0
	if 7 < uint32(fz) {
		goto kl
	}
	if fz != 0 {
		goto km
	}
kn:
	w2 = 64
	m.StepsLeft = b - 1
	Ql = Fn3077(m, c, ek, w2)
	a = m.M
	b = m.StepsLeft
	Qm = *(*int32)(unsafe.Add(a, uint32(c)))
	w3 = 0
	w4 = w2
	w5 = Qm
ko:
	w6 = w4 - 8
	if w6 != 0 {
		goto kp
	}
kq:
	w7 = w5 << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w7
	*(*int32)(unsafe.Add(a, uint32(c))) = w7
	Qn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Qn
	m.StepsLeft = b - 1
	Qo = Fn3077(m, c, ek, 64)
	a = m.M
	b = m.StepsLeft
	Qp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Qp)
	Qq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fA = 8
	Qr = int32(uint32(Qq) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(Qr)
	Qs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(Qs)
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(Qt)
	Qu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(Qu)
	Qv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Qw = int32(uint32(Qv) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+5)) = uint8(Qw)
	Qx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(E)+6)) = uint8(Qx)
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(E)+7)) = uint8(Qy)
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(Qz)
	QA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QB = int32(uint32(QA) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+9)) = uint8(QB)
	QC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(QC)
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(E)+11)) = uint8(QD)
	QE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(QE)
	QF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	QG = int32(uint32(QF) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+13)) = uint8(QG)
	QH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(E)+14)) = uint8(QH)
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(QI)
	m.StepsLeft = b - 1
	Fn6378(m, c, 152)
	a = m.M
	b = m.StepsLeft
	d5 = d5 + wY
	goto je
j7:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)))
	wz = (lZ + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wz
	P0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P0 + base.B2i32(uint32(wz) < uint32(lZ)) + int32(uint32(j)>>29)
	l2 = lZ & 63
	if l2 != 0 {
		goto kr
	}
	l3 = l0
	d7 = j
ks:
	if uint32(d7) < 64 {
		goto kt
	}
	m.StepsLeft = b - 1
	P2 = Fn3077(m, c, l3, d7&-64)
	a = m.M
	b = m.StepsLeft
	wC = P2
	l4 = d7 & 63
ku:
	if l4 == 0 {
		goto E
	}
	base.MemoryCopy(m, c+24, wC, l4)
E:
	goto D
kr:
	wA = c + 24
	wB = wA + l2
	d6 = 64 - l2
	if uint32(j) < uint32(d6) {
		goto kv
	}
	if d6 != 0 {
		goto kw
	}
kx:
	m.StepsLeft = b - 1
	P1 = Fn3077(m, c, wA, 64)
	a = m.M
	b = m.StepsLeft
	l3 = l0 + d6
	d7 = j - d6
	goto ks
kv:
	if j == 0 {
		goto E
	}
	base.MemoryCopy(m, wB, l0, j)
	goto E
kw:
	base.MemoryCopy(m, wB, l0, d6)
	goto kx
kt:
	wC = l3
	l4 = d7
	goto ku
j8:
	wE = c + 24
	wF = wE + l6
	d9 = 64 - l6
	if uint32(d8) < uint32(d9) {
		goto ky
	}
	if d9 != 0 {
		goto kz
	}
kA:
	m.StepsLeft = b - 1
	P4 = Fn3077(m, c, wE, 64)
	a = m.M
	b = m.StepsLeft
	l7 = fx + d9
	ea = d8 - d9
	goto j9
ky:
	base.MemoryCopy(m, wF, fx, d8)
	goto D
kz:
	base.MemoryCopy(m, wF, fx, d9)
	goto kA
ka:
	wG = l7
	l8 = ea
	goto kb
kc:
	l9 = *(*int32)(unsafe.Add(a, uint32(c)))
	wI = (l9 + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wI
	P7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P7 + base.B2i32(uint32(wI) < uint32(l9)) + int32(uint32(n)>>29)
	ma = l9 & 63
	if ma != 0 {
		goto kB
	}
	mb = v
	ec = n
kC:
	if uint32(ec) < 64 {
		goto kD
	}
	m.StepsLeft = b - 1
	P9 = Fn3077(m, c, mb, ec&-64)
	a = m.M
	b = m.StepsLeft
	wL = P9
	mc = ec & 63
kE:
	if mc == 0 {
		goto F
	}
	base.MemoryCopy(m, c+24, wL, mc)
F:
	goto kd
kB:
	wJ = c + 24
	wK = wJ + ma
	eb = 64 - ma
	if uint32(n) < uint32(eb) {
		goto kF
	}
	if eb != 0 {
		goto kG
	}
kH:
	m.StepsLeft = b - 1
	P8 = Fn3077(m, c, wJ, 64)
	a = m.M
	b = m.StepsLeft
	mb = v + eb
	ec = n - eb
	goto kC
kF:
	if n == 0 {
		goto F
	}
	base.MemoryCopy(m, wK, v, n)
	goto F
kG:
	base.MemoryCopy(m, wK, v, eb)
	goto kH
kD:
	wL = mb
	mc = ec
	goto kE
ke:
	md = *(*int32)(unsafe.Add(a, uint32(c)))
	wM = (md + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wM
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Qb + base.B2i32(uint32(wM) < uint32(md)) + int32(uint32(j)>>29)
	me = md & 63
	if me != 0 {
		goto kI
	}
	mf = l0
	ee = j
kJ:
	if uint32(ee) < 64 {
		goto kK
	}
	m.StepsLeft = b - 1
	Qd = Fn3077(m, c, mf, ee&-64)
	a = m.M
	b = m.StepsLeft
	wP = Qd
	mg = ee & 63
kL:
	if mg == 0 {
		goto G
	}
	base.MemoryCopy(m, c+24, wP, mg)
G:
	goto kf
kI:
	wN = c + 24
	wO = wN + me
	ed = 64 - me
	if uint32(j) < uint32(ed) {
		goto kM
	}
	if ed != 0 {
		goto kN
	}
kO:
	m.StepsLeft = b - 1
	Qc = Fn3077(m, c, wN, 64)
	a = m.M
	b = m.StepsLeft
	mf = l0 + ed
	ee = j - ed
	goto kJ
kM:
	if j == 0 {
		goto G
	}
	base.MemoryCopy(m, wO, l0, j)
	goto G
kN:
	base.MemoryCopy(m, wO, l0, ed)
	goto kO
kK:
	wP = mf
	mg = ee
	goto kL
kg:
	fy = c + 304
	ef = 16
	mh = *(*int32)(unsafe.Add(a, uint32(c)))
	wQ = (mh + ef) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wQ
	Qe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Qe + base.B2i32(uint32(wQ) < uint32(mh)) + 0
	mi = mh & 63
	if mi != 0 {
		goto kP
	}
	mj = fy
	eh = ef
kQ:
	if uint32(eh) < 64 {
		goto kR
	}
	m.StepsLeft = b - 1
	Qg = Fn3077(m, c, mj, eh&-64)
	a = m.M
	b = m.StepsLeft
	wT = Qg
	mk = eh & 63
kS:
	if mk == 0 {
		goto al
	}
	base.MemoryCopy(m, c+24, wT, mk)
al:
	goto o
kP:
	wR = c + 24
	wS = wR + mi
	eg = 64 - mi
	if uint32(ef) < uint32(eg) {
		goto kT
	}
	if eg != 0 {
		goto kU
	}
kV:
	m.StepsLeft = b - 1
	Qf = Fn3077(m, c, wR, 64)
	a = m.M
	b = m.StepsLeft
	mj = fy + eg
	eh = ef - eg
	goto kQ
kT:
	base.MemoryCopy(m, wS, fy, ef)
	goto al
kU:
	base.MemoryCopy(m, wS, fy, eg)
	goto kV
kR:
	wT = mj
	mk = eh
	goto kS
kh:
	wV = c + 24
	wW = wV + mm
	ei = 64 - mm
	if uint32(j) < uint32(ei) {
		goto kW
	}
	if ei != 0 {
		goto kX
	}
kY:
	m.StepsLeft = b - 1
	Qi = Fn3077(m, c, wV, 64)
	a = m.M
	b = m.StepsLeft
	mn = l0 + ei
	ej = j - ei
	goto ki
kW:
	if j == 0 {
		goto o
	}
	base.MemoryCopy(m, wW, l0, j)
	goto o
kX:
	base.MemoryCopy(m, wW, l0, ei)
	goto kY
kj:
	wX = mn
	mo = ej
	goto kk
kl:
	w3 = w1
	w4 = fz
	w5 = wZ
	goto ko
km:
	base.MemoryFill(m, w1+ek, int32(0), fz)
	goto kn
kp:
	base.MemoryFill(m, w3+ek, int32(0), w6)
	goto kq
jh:
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(mr&63)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(mq))) = uint8(QM)
	w8 = 1
	mq = mq + w8
	mr = int32(uint32(mr) >> 6)
	ms = ms - w8
	goto jg
jj:
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(mu&63)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(mt))) = uint8(QQ)
	w9 = 1
	mt = mt + w9
	mu = int32(uint32(mu) >> 6)
	mv = mv - w9
	goto ji
jl:
	QU = int32(*(*uint8)(unsafe.Add(a, uint32(mx&63)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(QU)
	xa = 1
	mw = mw + xa
	mx = int32(uint32(mx) >> 6)
	my = my - xa
	goto jk
jn:
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(mA&63)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(QY)
	xb = 1
	mz = mz + xb
	mA = int32(uint32(mA) >> 6)
	mB = mB - xb
	goto jm
jp:
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(mD&63)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(mC))) = uint8(Q2)
	xc = 1
	mC = mC + xc
	mD = int32(uint32(mD) >> 6)
	mE = mE - xc
	goto jo
jr:
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(mG&63)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(mF))) = uint8(Q4)
	xd = 1
	mF = mF + xd
	mG = int32(uint32(mG) >> 6)
	mH = mH - xd
	goto jq
a:
	m.StepsLeft = b
	return 0
ju:
	base.MemoryCopy(m, xn, int32(11289632), el)
	goto jv
kZ:
	pI = 0
	goto ag
fd:
	mK = 36 - xp
	goto Z
fe:
	mK = 54 - xq
	goto Z
ff:
	xr = 0
	goto fg
fh:
	xA = xs
	xB = 0
	goto fk
fl:
	mP = xo
	aw = en
	xH = 0
	goto fo
fm:
	if uint32(xC-1000000000) < 3294968296 {
		goto kZ
	}
	xF = xC
	xG = xD + 1
	goto fn
k0:
	k9 = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = k9
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = k9
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = k9
	*(*int64)(unsafe.Add(a, uint32(aD))) = k9
	mR = 8574387
	mS = mQ
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xI = aD + int32(uint32(mS)>>3)&28
	Rj = *(*int32)(unsafe.Add(a, uint32(xI)))
	xJ = 1
	*(*int32)(unsafe.Add(a, uint32(xI))) = int32(int64(Rj) | int64(xJ<<(uint(mS)%32)))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	if xK != 0 {
		mR = mR + xJ
		mS = xK
		goto k1
	}
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if xL == 0 {
		fC = aw
		goto v
	}
	mT = aw
	mU = xL
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(aD+int32(uint32(mU)>>3)&28)))
	if int32(uint32(Rk)>>(uint(mU)%32))&1 != 0 {
		fC = mT
		goto v
	}
	mV = mT + 1
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(mV))))
	if xM != 0 {
		mT = mV
		mU = xM
		goto k2
	}
	fC = mV
	goto v
fp:
	Rh = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if Rh != 0 {
		goto k0
	}
	goto fq
fr:
	h = 0
	goto fu
fv:
	xY = h + 8
	xZ = base.B2i32(uint32(xY) < 32769)
	if xZ == 0 {
		goto k3
	}
	mZ = d - (h+23)&-16
	m.G0 = mZ
	x0 = mZ
	m0 = mZ
k4:
	m1 = m0&-8 + 8
	if h != 0 {
		goto k5
	}
k6:
	F = m1
	m2 = x0
	m3 = m1
	m4 = m0
	x1 = xZ
	goto fw
k3:
	m.StepsLeft = b - 1
	Rq = Fn4873(m, xY)
	a = m.M
	b = m.StepsLeft
	Rr = m.ExcPending
	if Rr != 0 {
		goto a
	}
	x0 = d
	m0 = Rq
	goto k4
k5:
	base.MemoryCopy(m, m1, l0, h)
	goto k6
fx:
	r = xN
	goto fy
fz:
	O = aw
	m5 = m2
	m6 = 0
	m7 = p
	goto fC
fA:
	base.MemoryCopy(m, fH, aw, r)
	goto fB
fD:
	fI = d + 448
	m8 = base.I32_wrap_i64(um)
	x3 = 256 - m8
	if uint32(x3) < uint32(h) {
		goto k7
	}
	bC = h
k8:
	if bC != 0 {
		goto k9
	}
la:
	un = um + base.I64_extend_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = un
	if uint64(un) < 129 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn2014(m, fI, base.I32_wrap_i64(un)&-128, x)
	a = m.M
	b = m.StepsLeft
	YS = *(*int64)(unsafe.Add(a, uint32(x)+80))
	LQ = YS & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = LQ
	x4 = base.I32_wrap_i64(LQ)
	if x4 == 0 {
		goto am
	}
	base.MemoryCopy(m, fI, fI+(bC+m8)&-128, x4)
am:
	ck = F + bC
	aE = h - bC
	goto fE
k7:
	bC = x3
	goto k8
k9:
	base.MemoryCopy(m, fI+m8, F, bC)
	goto la
aa:
	nb = d + 448
	x9 = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fL != 0 {
		goto lb
	}
lc:
	nc = fL + x9
	if uint32(nc) < 128 {
		nd = nc
		goto an
	}
	ya = 128
	m.StepsLeft = b - 1
	Fn2014(m, nb, ya, x)
	a = m.M
	b = m.StepsLeft
	fM = nc - ya
	if fM == 0 {
		nd = fM
		goto an
	}
	base.MemoryCopy(m, nb, d+576, fM)
	nd = fM
an:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(nd)
	goto fH
ld:
	x8 = fJ
	fL = aE - (aE-1)&-128
	goto aa
fF:
	if ck&7 == 0 {
		x6 = aE & -128
		m.StepsLeft = b - 1
		Fn2014(m, ck, x6, x)
		a = m.M
		b = m.StepsLeft
		x7 = ck + x6
		na = aE & 127
		goto fG
	}
	x5 = d + 448
	fJ = ck
	m9 = aE
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m9) < 129 {
		goto ld
	}
	fK = 128
	base.MemoryCopy(m, x5, fJ, fK)
	m.StepsLeft = b - 1
	Fn2014(m, x5, fK, x)
	a = m.M
	b = m.StepsLeft
	fJ = fJ + fK
	m9 = m9 - fK
	goto le
lb:
	base.MemoryCopy(m, nb+x9, x8, fL)
	goto lc
fI:
	fN = d + 448
	ne = base.I32_wrap_i64(uo)
	yb = 256 - ne
	if uint32(yb) < uint32(r) {
		goto lf
	}
	bD = r
lg:
	if bD != 0 {
		goto lh
	}
li:
	up = uo + base.I64_extend_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = up
	if uint64(up) < 129 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn2014(m, fN, base.I32_wrap_i64(up)&-128, x)
	a = m.M
	b = m.StepsLeft
	YT = *(*int64)(unsafe.Add(a, uint32(x)+80))
	LR = YT & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = LR
	yc = base.I32_wrap_i64(LR)
	if yc == 0 {
		goto ao
	}
	base.MemoryCopy(m, fN, fN+(bD+ne)&-128, yc)
ao:
	cl = O + bD
	aF = r - bD
	goto fJ
lf:
	bD = yb
	goto lg
lh:
	base.MemoryCopy(m, fN+ne, O, bD)
	goto li
ab:
	nh = d + 448
	yh = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fQ != 0 {
		goto lj
	}
lk:
	ni = fQ + yh
	if uint32(ni) < 128 {
		nj = ni
		goto ap
	}
	yi = 128
	m.StepsLeft = b - 1
	Fn2014(m, nh, yi, x)
	a = m.M
	b = m.StepsLeft
	fR = ni - yi
	if fR == 0 {
		nj = fR
		goto ap
	}
	base.MemoryCopy(m, nh, d+576, fR)
	nj = fR
ap:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(nj)
	goto fM
ll:
	yg = fO
	fQ = aF - (aF-1)&-128
	goto ab
fK:
	if cl&7 == 0 {
		ye = aF & -128
		m.StepsLeft = b - 1
		Fn2014(m, cl, ye, x)
		a = m.M
		b = m.StepsLeft
		yf = cl + ye
		ng = aF & 127
		goto fL
	}
	yd = d + 448
	fO = cl
	nf = aF
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nf) < 129 {
		goto ll
	}
	fP = 128
	base.MemoryCopy(m, yd, fO, fP)
	m.StepsLeft = b - 1
	Fn2014(m, yd, fP, x)
	a = m.M
	b = m.StepsLeft
	fO = fO + fP
	nf = nf - fP
	goto lm
lj:
	base.MemoryCopy(m, nh+yh, yg, fQ)
	goto lk
fN:
	fS = d + 104
	nk = base.I32_wrap_i64(uq)
	yj = 256 - nk
	if uint32(yj) < uint32(h) {
		goto ln
	}
	bE = h
lo:
	if bE != 0 {
		goto lp
	}
lq:
	ur = uq + base.I64_extend_i32_u(bE)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = ur
	if uint64(ur) < 129 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn2014(m, fS, base.I32_wrap_i64(ur)&-128, k)
	a = m.M
	b = m.StepsLeft
	YU = *(*int64)(unsafe.Add(a, uint32(k)+80))
	LS = YU & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = LS
	yk = base.I32_wrap_i64(LS)
	if yk == 0 {
		goto aq
	}
	base.MemoryCopy(m, fS, fS+(bE+nk)&-128, yk)
aq:
	cm = F + bE
	aG = h - bE
	goto fO
ln:
	bE = yj
	goto lo
lp:
	base.MemoryCopy(m, fS+nk, F, bE)
	goto lq
ac:
	nn = d + 104
	yp = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fV != 0 {
		goto lr
	}
ls:
	no = fV + yp
	if uint32(no) < 128 {
		np = no
		goto ar
	}
	yq = 128
	m.StepsLeft = b - 1
	Fn2014(m, nn, yq, k)
	a = m.M
	b = m.StepsLeft
	fW = no - yq
	if fW == 0 {
		np = fW
		goto ar
	}
	base.MemoryCopy(m, nn, d+232, fW)
	np = fW
ar:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(np)
	goto fR
lt:
	yo = fT
	fV = aG - (aG-1)&-128
	goto ac
fP:
	if cm&7 == 0 {
		ym = aG & -128
		m.StepsLeft = b - 1
		Fn2014(m, cm, ym, k)
		a = m.M
		b = m.StepsLeft
		yn = cm + ym
		nm = aG & 127
		goto fQ
	}
	yl = d + 104
	fT = cm
	nl = aG
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nl) < 129 {
		goto lt
	}
	fU = 128
	base.MemoryCopy(m, yl, fT, fU)
	m.StepsLeft = b - 1
	Fn2014(m, yl, fU, k)
	a = m.M
	b = m.StepsLeft
	fT = fT + fU
	nl = nl - fU
	goto lu
lr:
	base.MemoryCopy(m, nn+yp, yo, fV)
	goto ls
fS:
	fX = d + 104
	nq = base.I32_wrap_i64(us)
	yr = 256 - nq
	if uint32(yr) < uint32(r) {
		goto lv
	}
	bF = r
lw:
	if bF != 0 {
		goto lx
	}
ly:
	ut = us + base.I64_extend_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = ut
	if uint64(ut) < 129 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn2014(m, fX, base.I32_wrap_i64(ut)&-128, k)
	a = m.M
	b = m.StepsLeft
	YV = *(*int64)(unsafe.Add(a, uint32(k)+80))
	LT = YV & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = LT
	ys = base.I32_wrap_i64(LT)
	if ys == 0 {
		goto as
	}
	base.MemoryCopy(m, fX, fX+(bF+nq)&-128, ys)
as:
	cn = O + bF
	aH = r - bF
	goto fT
lv:
	bF = yr
	goto lw
lx:
	base.MemoryCopy(m, fX+nq, O, bF)
	goto ly
ad:
	nt = d + 104
	yx = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if f0 != 0 {
		goto lz
	}
lA:
	nu = f0 + yx
	if uint32(nu) < 128 {
		nv = nu
		goto at
	}
	yy = 128
	m.StepsLeft = b - 1
	Fn2014(m, nt, yy, k)
	a = m.M
	b = m.StepsLeft
	f1 = nu - yy
	if f1 == 0 {
		nv = f1
		goto at
	}
	base.MemoryCopy(m, nt, d+232, f1)
	nv = f1
at:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(nv)
	goto fW
lB:
	yw = fY
	f0 = aH - (aH-1)&-128
	goto ad
fU:
	if cn&7 == 0 {
		yu = aH & -128
		m.StepsLeft = b - 1
		Fn2014(m, cn, yu, k)
		a = m.M
		b = m.StepsLeft
		yv = cn + yu
		ns = aH & 127
		goto fV
	}
	yt = d + 104
	fY = cn
	nr = aH
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nr) < 129 {
		goto lB
	}
	fZ = 128
	base.MemoryCopy(m, yt, fY, fZ)
	m.StepsLeft = b - 1
	Fn2014(m, yt, fZ, k)
	a = m.M
	b = m.StepsLeft
	fY = fY + fZ
	nr = nr - fZ
	goto lC
lz:
	base.MemoryCopy(m, nt+yx, yw, f0)
	goto lA
fX:
	f2 = d + 104
	nw = base.I32_wrap_i64(uu)
	yz = 256 - nw
	if uint32(yz) < uint32(h) {
		goto lD
	}
	bG = h
lE:
	if bG != 0 {
		goto lF
	}
lG:
	uv = uu + base.I64_extend_i32_u(bG)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = uv
	if uint64(uv) < 129 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn2014(m, f2, base.I32_wrap_i64(uv)&-128, k)
	a = m.M
	b = m.StepsLeft
	YW = *(*int64)(unsafe.Add(a, uint32(k)+80))
	LU = YW & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = LU
	yA = base.I32_wrap_i64(LU)
	if yA == 0 {
		goto au
	}
	base.MemoryCopy(m, f2, f2+(bG+nw)&-128, yA)
au:
	co = F + bG
	aI = h - bG
	goto fY
lD:
	bG = yz
	goto lE
lF:
	base.MemoryCopy(m, f2+nw, F, bG)
	goto lG
ae:
	nz = d + 104
	yF = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if f5 != 0 {
		goto lH
	}
lI:
	nA = f5 + yF
	if uint32(nA) < 128 {
		nB = nA
		goto av
	}
	yG = 128
	m.StepsLeft = b - 1
	Fn2014(m, nz, yG, k)
	a = m.M
	b = m.StepsLeft
	f6 = nA - yG
	if f6 == 0 {
		nB = f6
		goto av
	}
	base.MemoryCopy(m, nz, d+232, f6)
	nB = f6
av:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(nB)
	goto f1
lJ:
	yE = f3
	f5 = aI - (aI-1)&-128
	goto ae
fZ:
	if co&7 == 0 {
		yC = aI & -128
		m.StepsLeft = b - 1
		Fn2014(m, co, yC, k)
		a = m.M
		b = m.StepsLeft
		yD = co + yC
		ny = aI & 127
		goto f0
	}
	yB = d + 104
	f3 = co
	nx = aI
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nx) < 129 {
		goto lJ
	}
	f4 = 128
	base.MemoryCopy(m, yB, f3, f4)
	m.StepsLeft = b - 1
	Fn2014(m, yB, f4, k)
	a = m.M
	b = m.StepsLeft
	f3 = f3 + f4
	nx = nx - f4
	goto lK
lH:
	base.MemoryCopy(m, nz+yF, yE, f5)
	goto lI
f2:
	LX = LW + 1
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = LX
	bo = LX
	goto f3
f4:
	f7 = 240
	goto f5
f6:
	base.MemoryCopy(m, nC+yH, int32(9224912), yI)
	goto f7
f9:
	bp = *(*int64)(unsafe.Add(a, uint32(k+ep)))
	Mg = 56
	Mh = 65280
	Mi = 40
	Mj = 16711680
	Mk = 24
	Ml = 4278190080
	Mm = 8
	*(*int64)(unsafe.Add(a, uint32(f+ep))) = bp<<(uint(Mg)%64) | bp&Mh<<(uint(Mi)%64) | (bp&Mj<<(uint(Mk)%64) | bp&Ml<<(uint(Mm)%64)) | (int64(uint64(bp)>>(uint(Mm)%64))&Ml | int64(uint64(bp)>>(uint(Mk)%64))&Mj | (int64(uint64(bp)>>(uint(Mi)%64))&Mh | int64(uint64(bp)>>(uint(Mg)%64))))
	ep = ep + 8
	goto f8
gb:
	f8 = 64
	Y = d + 360
	ux = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	if base.B2i32(ux == 0) == 0 {
		goto lL
	}
	cr = f
	aJ = f8
lM:
	if 128 <= uint32(aJ) {
		goto lN
	}
	yO = cr
	nF = aJ
lO:
	if nF != 0 {
		yP = yO
		gc = nF
		goto aw
	}
lP:
	bH = bH + -64
	goto ga
lL:
	f9 = d + 448
	nD = base.I32_wrap_i64(ux)
	yK = 256 - nD
	if uint32(yK) < uint32(f8) {
		goto lQ
	}
	bI = f8
lR:
	if bI != 0 {
		goto lS
	}
lT:
	uy = ux + base.I64_extend_i32_u(bI)
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = uy
	if uint64(uy) < 129 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn2014(m, f9, base.I32_wrap_i64(uy)&-128, Y)
	a = m.M
	b = m.StepsLeft
	YX = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	Mn = YX & 127
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = Mn
	yL = base.I32_wrap_i64(Mn)
	if yL == 0 {
		goto ax
	}
	base.MemoryCopy(m, f9, f9+(bI+nD)&-128, yL)
ax:
	cr = f + bI
	aJ = f8 - bI
	goto lM
lQ:
	bI = yK
	goto lR
lS:
	base.MemoryCopy(m, f9+nD, f, bI)
	goto lT
aw:
	nG = d + 448
	yQ = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	if gc != 0 {
		goto lU
	}
lV:
	nH = gc + yQ
	if uint32(nH) < 128 {
		nI = nH
		goto ay
	}
	yR = 128
	m.StepsLeft = b - 1
	Fn2014(m, nG, yR, Y)
	a = m.M
	b = m.StepsLeft
	gd = nH - yR
	if gd == 0 {
		nI = gd
		goto ay
	}
	base.MemoryCopy(m, nG, d+576, gd)
	nI = gd
ay:
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = base.I64_extend_i32_u(nI)
	goto lP
lW:
	yP = ga
	gc = aJ - (aJ-1)&-128
	goto aw
lN:
	if cr&7 == 0 {
		yN = aJ & -128
		m.StepsLeft = b - 1
		Fn2014(m, cr, yN, Y)
		a = m.M
		b = m.StepsLeft
		yO = cr + yN
		nF = aJ & 127
		goto lO
	}
	yM = d + 448
	ga = cr
	nE = aJ
lX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nE) < 129 {
		goto lW
	}
	gb = 128
	base.MemoryCopy(m, yM, ga, gb)
	m.StepsLeft = b - 1
	Fn2014(m, yM, gb, Y)
	a = m.M
	b = m.StepsLeft
	ga = ga + gb
	nE = nE - gb
	goto lX
lU:
	base.MemoryCopy(m, nG+yQ, yP, gc)
	goto lV
gc:
	ge = d + 448
	nJ = base.I32_wrap_i64(uz)
	yS = 256 - nJ
	if uint32(yS) < uint32(bH) {
		goto lY
	}
	bJ = bH
lZ:
	if bJ != 0 {
		goto l0
	}
l1:
	uA = uz + base.I64_extend_i32_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = uA
	if uint64(uA) < 129 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn2014(m, ge, base.I32_wrap_i64(uA)&-128, Z)
	a = m.M
	b = m.StepsLeft
	YY = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	Mo = YY & 127
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = Mo
	yT = base.I32_wrap_i64(Mo)
	if yT == 0 {
		goto az
	}
	base.MemoryCopy(m, ge, ge+(bJ+nJ)&-128, yT)
az:
	cs = f + bJ
	aK = bH - bJ
	goto gd
lY:
	bJ = yS
	goto lZ
l0:
	base.MemoryCopy(m, ge+nJ, f, bJ)
	goto l1
af:
	nM = d + 448
	yY = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	if gh != 0 {
		goto l2
	}
l3:
	nN = gh + yY
	if uint32(nN) < 128 {
		nO = nN
		goto aA
	}
	yZ = 128
	m.StepsLeft = b - 1
	Fn2014(m, nM, yZ, Z)
	a = m.M
	b = m.StepsLeft
	gi = nN - yZ
	if gi == 0 {
		nO = gi
		goto aA
	}
	base.MemoryCopy(m, nM, d+576, gi)
	nO = gi
aA:
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = base.I64_extend_i32_u(nO)
	goto gg
l4:
	yX = gf
	gh = aK - (aK-1)&-128
	goto af
ge:
	if cs&7 == 0 {
		yV = aK & -128
		m.StepsLeft = b - 1
		Fn2014(m, cs, yV, Z)
		a = m.M
		b = m.StepsLeft
		yW = cs + yV
		nL = aK & 127
		goto gf
	}
	yU = d + 448
	gf = cs
	nK = aK
l5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nK) < 129 {
		goto l4
	}
	gg = 128
	base.MemoryCopy(m, yU, gf, gg)
	m.StepsLeft = b - 1
	Fn2014(m, yU, gg, Z)
	a = m.M
	b = m.StepsLeft
	gf = gf + gg
	nK = nK - gg
	goto l5
l2:
	base.MemoryCopy(m, nM+yY, yX, gh)
	goto l3
gi:
	if gj&1 != 0 {
		goto l6
	}
	ab = d + 360
	uD = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	if base.B2i32(uD == 0) == 0 {
		goto l7
	}
	cu = F
	aM = h
l8:
	if 128 <= uint32(aM) {
		goto l9
	}
	zc = cu
	nX = aM
ma:
	if nX != 0 {
		zd = zc
		gu = nX
		goto aB
	}
aC:
	gj = int32(uint32(gj) >> 1)
	goto gh
l6:
	gk = 64
	aa = d + 360
	uB = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	if base.B2i32(uB == 0) == 0 {
		goto mb
	}
	ct = f
	aL = gk
mc:
	if 128 <= uint32(aL) {
		goto md
	}
	y4 = ct
	nR = aL
me:
	if nR != 0 {
		y5 = y4
		gp = nR
		goto aD
	}
mf:
	goto aC
mb:
	gl = d + 448
	nP = base.I32_wrap_i64(uB)
	y0 = 256 - nP
	if uint32(y0) < uint32(gk) {
		goto mg
	}
	bK = gk
mh:
	if bK != 0 {
		goto mi
	}
mj:
	uC = uB + base.I64_extend_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = uC
	if uint64(uC) < 129 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn2014(m, gl, base.I32_wrap_i64(uC)&-128, aa)
	a = m.M
	b = m.StepsLeft
	YZ = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	Mp = YZ & 127
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = Mp
	y1 = base.I32_wrap_i64(Mp)
	if y1 == 0 {
		goto aE
	}
	base.MemoryCopy(m, gl, gl+(bK+nP)&-128, y1)
aE:
	ct = f + bK
	aL = gk - bK
	goto mc
mg:
	bK = y0
	goto mh
mi:
	base.MemoryCopy(m, gl+nP, f, bK)
	goto mj
aD:
	nS = d + 448
	y6 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	if gp != 0 {
		goto mk
	}
ml:
	nT = gp + y6
	if uint32(nT) < 128 {
		nU = nT
		goto aF
	}
	y7 = 128
	m.StepsLeft = b - 1
	Fn2014(m, nS, y7, aa)
	a = m.M
	b = m.StepsLeft
	gq = nT - y7
	if gq == 0 {
		nU = gq
		goto aF
	}
	base.MemoryCopy(m, nS, d+576, gq)
	nU = gq
aF:
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = base.I64_extend_i32_u(nU)
	goto mf
mm:
	y5 = gm
	gp = aL - (aL-1)&-128
	goto aD
md:
	if ct&7 == 0 {
		y3 = aL & -128
		m.StepsLeft = b - 1
		Fn2014(m, ct, y3, aa)
		a = m.M
		b = m.StepsLeft
		y4 = ct + y3
		nR = aL & 127
		goto me
	}
	y2 = d + 448
	gm = ct
	nQ = aL
mn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nQ) < 129 {
		goto mm
	}
	gn = 128
	base.MemoryCopy(m, y2, gm, gn)
	m.StepsLeft = b - 1
	Fn2014(m, y2, gn, aa)
	a = m.M
	b = m.StepsLeft
	gm = gm + gn
	nQ = nQ - gn
	goto mn
mk:
	base.MemoryCopy(m, nS+y6, y5, gp)
	goto ml
l7:
	gr = d + 448
	nV = base.I32_wrap_i64(uD)
	y8 = 256 - nV
	if uint32(y8) < uint32(h) {
		goto mo
	}
	bL = h
mp:
	if bL != 0 {
		goto mq
	}
mr:
	uE = uD + base.I64_extend_i32_u(bL)
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = uE
	if uint64(uE) < 129 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn2014(m, gr, base.I32_wrap_i64(uE)&-128, ab)
	a = m.M
	b = m.StepsLeft
	Y0 = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	Mq = Y0 & 127
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = Mq
	y9 = base.I32_wrap_i64(Mq)
	if y9 == 0 {
		goto aG
	}
	base.MemoryCopy(m, gr, gr+(bL+nV)&-128, y9)
aG:
	cu = F + bL
	aM = h - bL
	goto l8
mo:
	bL = y8
	goto mp
mq:
	base.MemoryCopy(m, gr+nV, F, bL)
	goto mr
aB:
	nY = d + 448
	ze = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	if gu != 0 {
		goto ms
	}
mt:
	nZ = gu + ze
	if uint32(nZ) < 128 {
		n0 = nZ
		goto aH
	}
	zf = 128
	m.StepsLeft = b - 1
	Fn2014(m, nY, zf, ab)
	a = m.M
	b = m.StepsLeft
	gv = nZ - zf
	if gv == 0 {
		n0 = gv
		goto aH
	}
	base.MemoryCopy(m, nY, d+576, gv)
	n0 = gv
aH:
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = base.I64_extend_i32_u(n0)
	goto aC
mu:
	zd = gs
	gu = aM - (aM-1)&-128
	goto aB
l9:
	if cu&7 == 0 {
		zb = aM & -128
		m.StepsLeft = b - 1
		Fn2014(m, cu, zb, ab)
		a = m.M
		b = m.StepsLeft
		zc = cu + zb
		nX = aM & 127
		goto ma
	}
	za = d + 448
	gs = cu
	nW = aM
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nW) < 129 {
		goto mu
	}
	gt = 128
	base.MemoryCopy(m, za, gs, gt)
	m.StepsLeft = b - 1
	Fn2014(m, za, gt, ab)
	a = m.M
	b = m.StepsLeft
	gs = gs + gt
	nW = nW - gt
	goto mv
ms:
	base.MemoryCopy(m, nY+ze, zd, gu)
	goto mt
gj:
	Mt = Ms + 1
	*(*int64)(unsafe.Add(a, uint32(bM)+72)) = Mt
	bq = Mt
	goto gk
gl:
	gw = 240
	goto gm
gn:
	base.MemoryCopy(m, n1+zg, int32(9224912), zh)
	goto gp
gr:
	br = *(*int64)(unsafe.Add(a, uint32(bM+eq)))
	MI = 56
	MJ = 65280
	MK = 40
	ML = 16711680
	MM = 24
	MN = 4278190080
	MO = 8
	*(*int64)(unsafe.Add(a, uint32(f+eq))) = br<<(uint(MI)%64) | br&MJ<<(uint(MK)%64) | (br&ML<<(uint(MM)%64) | br&MN<<(uint(MO)%64)) | (int64(uint64(br)>>(uint(MO)%64))&MN | int64(uint64(br)>>(uint(MM)%64))&ML | (int64(uint64(br)>>(uint(MK)%64))&MJ | int64(uint64(br)>>(uint(MI)%64))))
	eq = eq + 8
	goto gq
gt:
	ac = d + 16
	uH = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	if base.B2i32(uH == 0) == 0 {
		goto mw
	}
	cv = F
	aN = h
mx:
	if 128 <= uint32(aN) {
		goto my
	}
	zn = cv
	n5 = aN
mz:
	if n5 != 0 {
		zo = zn
		gA = n5
		goto aI
	}
mA:
	n2 = n2 - 1
	goto gs
mw:
	gx = d + 104
	n3 = base.I32_wrap_i64(uH)
	zj = 256 - n3
	if uint32(zj) < uint32(h) {
		goto mB
	}
	bN = h
mC:
	if bN != 0 {
		goto mD
	}
mE:
	uI = uH + base.I64_extend_i32_u(bN)
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = uI
	if uint64(uI) < 129 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn2014(m, gx, base.I32_wrap_i64(uI)&-128, ac)
	a = m.M
	b = m.StepsLeft
	Y1 = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	MP = Y1 & 127
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = MP
	zk = base.I32_wrap_i64(MP)
	if zk == 0 {
		goto aJ
	}
	base.MemoryCopy(m, gx, gx+(bN+n3)&-128, zk)
aJ:
	cv = F + bN
	aN = h - bN
	goto mx
mB:
	bN = zj
	goto mC
mD:
	base.MemoryCopy(m, gx+n3, F, bN)
	goto mE
aI:
	n6 = d + 104
	zp = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if gA != 0 {
		goto mF
	}
mG:
	n7 = gA + zp
	if uint32(n7) < 128 {
		n8 = n7
		goto aK
	}
	zq = 128
	m.StepsLeft = b - 1
	Fn2014(m, n6, zq, ac)
	a = m.M
	b = m.StepsLeft
	gB = n7 - zq
	if gB == 0 {
		n8 = gB
		goto aK
	}
	base.MemoryCopy(m, n6, d+232, gB)
	n8 = gB
aK:
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = base.I64_extend_i32_u(n8)
	goto mA
mH:
	zo = gy
	gA = aN - (aN-1)&-128
	goto aI
my:
	if cv&7 == 0 {
		zm = aN & -128
		m.StepsLeft = b - 1
		Fn2014(m, cv, zm, ac)
		a = m.M
		b = m.StepsLeft
		zn = cv + zm
		n5 = aN & 127
		goto mz
	}
	zl = d + 104
	gy = cv
	n4 = aN
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n4) < 129 {
		goto mH
	}
	gz = 128
	base.MemoryCopy(m, zl, gy, gz)
	m.StepsLeft = b - 1
	Fn2014(m, zl, gz, ac)
	a = m.M
	b = m.StepsLeft
	gy = gy + gz
	n4 = n4 - gz
	goto mI
mF:
	base.MemoryCopy(m, n6+zp, zo, gA)
	goto mG
gu:
	MS = MR + 1
	*(*int64)(unsafe.Add(a, uint32(bO)+72)) = MS
	bs = MS
	goto gv
gw:
	gC = 240
	goto gx
gy:
	base.MemoryCopy(m, n9+zr, int32(9224912), zs)
	goto gz
gB:
	bt = *(*int64)(unsafe.Add(a, uint32(bO+er)))
	M7 = 56
	M8 = 65280
	M9 = 40
	Na = 16711680
	Nb = 24
	Nc = 4278190080
	Nd = 8
	*(*int64)(unsafe.Add(a, uint32(cw+er))) = bt<<(uint(M7)%64) | bt&M8<<(uint(M9)%64) | (bt&Na<<(uint(Nb)%64) | bt&Nc<<(uint(Nd)%64)) | (int64(uint64(bt)>>(uint(Nd)%64))&Nc | int64(uint64(bt)>>(uint(Nb)%64))&Na | (int64(uint64(bt)>>(uint(M9)%64))&M8 | int64(uint64(bt)>>(uint(M7)%64))))
	er = er + 8
	goto gA
gC:
	m.StepsLeft = b - 1
	Rt = Fn4873(m, h)
	a = m.M
	b = m.StepsLeft
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	zu = m5
	J = Rt
	goto gD
gF:
	base.MemoryCopy(m, gD, cw, int32(64))
	zv = -64
	es = es + zv
	gD = gD - zv
	goto gE
gG:
	base.MemoryCopy(m, gD, cw, es)
	goto gH
gJ:
	ad = d + 16
	uL = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	if base.B2i32(uL == 0) == 0 {
		goto mJ
	}
	cx = O
	aO = r
mK:
	if 128 <= uint32(aO) {
		goto mL
	}
	zA = cx
	oe = aO
mM:
	if oe != 0 {
		zB = zA
		gH = oe
		goto aL
	}
mN:
	ob = ob + 1
	goto gI
mJ:
	gE = d + 104
	oc = base.I32_wrap_i64(uL)
	zw = 256 - oc
	if uint32(zw) < uint32(r) {
		goto mO
	}
	bP = r
mP:
	if bP != 0 {
		goto mQ
	}
mR:
	uM = uL + base.I64_extend_i32_u(bP)
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = uM
	if uint64(uM) < 129 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn2014(m, gE, base.I32_wrap_i64(uM)&-128, ad)
	a = m.M
	b = m.StepsLeft
	Y2 = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	Ne = Y2 & 127
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = Ne
	zx = base.I32_wrap_i64(Ne)
	if zx == 0 {
		goto aM
	}
	base.MemoryCopy(m, gE, gE+(bP+oc)&-128, zx)
aM:
	cx = O + bP
	aO = r - bP
	goto mK
mO:
	bP = zw
	goto mP
mQ:
	base.MemoryCopy(m, gE+oc, O, bP)
	goto mR
aL:
	of = d + 104
	zC = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if gH != 0 {
		goto mS
	}
mT:
	og = gH + zC
	if uint32(og) < 128 {
		oh = og
		goto aN
	}
	zD = 128
	m.StepsLeft = b - 1
	Fn2014(m, of, zD, ad)
	a = m.M
	b = m.StepsLeft
	gI = og - zD
	if gI == 0 {
		oh = gI
		goto aN
	}
	base.MemoryCopy(m, of, d+232, gI)
	oh = gI
aN:
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = base.I64_extend_i32_u(oh)
	goto mN
mU:
	zB = gF
	gH = aO - (aO-1)&-128
	goto aL
mL:
	if cx&7 == 0 {
		zz = aO & -128
		m.StepsLeft = b - 1
		Fn2014(m, cx, zz, ad)
		a = m.M
		b = m.StepsLeft
		zA = cx + zz
		oe = aO & 127
		goto mM
	}
	zy = d + 104
	gF = cx
	od = aO
mV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(od) < 129 {
		goto mU
	}
	gG = 128
	base.MemoryCopy(m, zy, gF, gG)
	m.StepsLeft = b - 1
	Fn2014(m, zy, gG, ad)
	a = m.M
	b = m.StepsLeft
	gF = gF + gG
	od = od - gG
	goto mV
mS:
	base.MemoryCopy(m, of+zC, zB, gH)
	goto mT
gK:
	Nh = Ng + 1
	*(*int64)(unsafe.Add(a, uint32(bQ)+72)) = Nh
	bu = Nh
	goto gL
gM:
	gJ = 240
	goto gN
gO:
	base.MemoryCopy(m, oi+zE, int32(9224912), zF)
	goto gP
gR:
	bv = *(*int64)(unsafe.Add(a, uint32(bQ+et)))
	Nw = 56
	Nx = 65280
	Ny = 40
	Nz = 16711680
	NA = 24
	NB = 4278190080
	NC = 8
	*(*int64)(unsafe.Add(a, uint32(cw+et))) = bv<<(uint(Nw)%64) | bv&Nx<<(uint(Ny)%64) | (bv&Nz<<(uint(NA)%64) | bv&NB<<(uint(NC)%64)) | (int64(uint64(bv)>>(uint(NC)%64))&NB | int64(uint64(bv)>>(uint(NA)%64))&Nz | (int64(uint64(bv)>>(uint(Ny)%64))&Nx | int64(uint64(bv)>>(uint(Nw)%64))))
	et = et + 8
	goto gQ
gS:
	base.MemoryCopy(m, cy, cw, r)
	goto gT
gV:
	Rw = base.I32_div_u_s(aP, int32(7))
	zH = 3
	Rx = base.I32_div_u_s(aP, zH)
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(cq))) = uO
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = uO
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	zI = aP & 1
	if zI != 0 {
		goto mW
	}
	gP = 64
	af = d + 360
	uR = *(*int64)(unsafe.Add(a, uint32(af)+80))
	if base.B2i32(uR == 0) == 0 {
		goto mX
	}
	cA = f
	aR = gP
mY:
	if 128 <= uint32(aR) {
		goto mZ
	}
	zV = cA
	or = aR
m0:
	if or != 0 {
		zW = zV
		gT = or
		goto aO
	}
aP:
	if aP != Rx*zH {
		goto m1
	}
m2:
	if Rw*7 != aP {
		goto m3
	}
m4:
	if zI != 0 {
		goto m5
	}
	aj = d + 360
	uZ = *(*int64)(unsafe.Add(a, uint32(aj)+80))
	if base.B2i32(uZ == 0) == 0 {
		goto m6
	}
	cE = J
	aV = h
m7:
	if 128 <= uint32(aV) {
		goto m8
	}
	Ar = cE
	oP = aV
m9:
	if oP != 0 {
		As = Ar
		he = oP
		goto aQ
	}
aR:
	bX = d + 360
	NJ = *(*int64)(unsafe.Add(a, uint32(bX)+64))
	u1 = *(*int64)(unsafe.Add(a, uint32(bX)+80))
	W = NJ + u1
	*(*int64)(unsafe.Add(a, uint32(bX)+64)) = W
	NK = *(*int64)(unsafe.Add(a, uint32(bX)+72))
	if uint64(W) < uint64(NJ) {
		goto na
	}
	bw = NK
nb:
	oT = d + 448
	if 111 < uint64(u1) {
		goto nc
	}
	hg = 112
nd:
	Av = base.I32_wrap_i64(u1)
	Aw = hg - Av
	if Aw != 0 {
		goto ne
	}
nf:
	Ax = oT + hg
	NM = 37
	NN = 65280
	NO = 21
	NP = 16711680
	NQ = 5
	NR = 4278190080
	NS = 11
	NT = 1095216660480
	NU = 27
	NV = 280375465082880
	NW = 43
	NX = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(Ax+8))) = int64(uint64(W)>>53)&255 | (int64(uint64(W)>>(uint(NM)%64))&NN | (int64(uint64(W)>>(uint(NO)%64))&NP | (int64(uint64(W)>>(uint(NQ)%64))&NR | (W<<(uint(NS)%64)&NT | (W<<(uint(NU)%64)&NV | (W<<(uint(NW)%64)&NX | W<<59))))))
	NY = bw << 3
	NZ = 56
	*(*int64)(unsafe.Add(a, uint32(Ax))) = int64(uint64(bw)>>(uint(NM)%64))&NN | (int64(uint64(bw)>>(uint(NO)%64))&NP | (int64(uint64(bw)>>(uint(NQ)%64))&NR | (bw<<(uint(NS)%64)&NT | (bw<<(uint(NU)%64)&NV | (bw<<(uint(NW)%64)&NX | (NY|int64(uint64(W)>>61))<<(uint(NZ)%64)))))) | int64(uint64(NY)>>(uint(NZ)%64))
	m.StepsLeft = b - 1
	Fn2014(m, oT, hg+16, bX)
	a = m.M
	b = m.StepsLeft
	eu = 0
ng:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu != 64 {
		goto nh
	}
	aP = aP + 1
	goto gU
mW:
	ae = d + 360
	uP = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	if base.B2i32(uP == 0) == 0 {
		goto ni
	}
	cz = J
	aQ = h
nj:
	if 128 <= uint32(aQ) {
		goto nk
	}
	zN = cz
	ol = aQ
nl:
	if ol != 0 {
		zO = zN
		gN = ol
		goto aS
	}
nm:
	goto aP
ni:
	gK = d + 448
	oj = base.I32_wrap_i64(uP)
	zJ = 256 - oj
	if uint32(zJ) < uint32(h) {
		goto nn
	}
	bR = h
no:
	if bR != 0 {
		goto np
	}
nq:
	uQ = uP + base.I64_extend_i32_u(bR)
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = uQ
	if uint64(uQ) < 129 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn2014(m, gK, base.I32_wrap_i64(uQ)&-128, ae)
	a = m.M
	b = m.StepsLeft
	Y3 = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	ND = Y3 & 127
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = ND
	zK = base.I32_wrap_i64(ND)
	if zK == 0 {
		goto aT
	}
	base.MemoryCopy(m, gK, gK+(bR+oj)&-128, zK)
aT:
	cz = J + bR
	aQ = h - bR
	goto nj
nn:
	bR = zJ
	goto no
np:
	base.MemoryCopy(m, gK+oj, J, bR)
	goto nq
aS:
	om = d + 448
	zP = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	if gN != 0 {
		goto nr
	}
ns:
	on = gN + zP
	if uint32(on) < 128 {
		oo = on
		goto aU
	}
	zQ = 128
	m.StepsLeft = b - 1
	Fn2014(m, om, zQ, ae)
	a = m.M
	b = m.StepsLeft
	gO = on - zQ
	if gO == 0 {
		oo = gO
		goto aU
	}
	base.MemoryCopy(m, om, d+576, gO)
	oo = gO
aU:
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = base.I64_extend_i32_u(oo)
	goto nm
nt:
	zO = gL
	gN = aQ - (aQ-1)&-128
	goto aS
nk:
	if cz&7 == 0 {
		zM = aQ & -128
		m.StepsLeft = b - 1
		Fn2014(m, cz, zM, ae)
		a = m.M
		b = m.StepsLeft
		zN = cz + zM
		ol = aQ & 127
		goto nl
	}
	zL = d + 448
	gL = cz
	ok = aQ
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ok) < 129 {
		goto nt
	}
	gM = 128
	base.MemoryCopy(m, zL, gL, gM)
	m.StepsLeft = b - 1
	Fn2014(m, zL, gM, ae)
	a = m.M
	b = m.StepsLeft
	gL = gL + gM
	ok = ok - gM
	goto nu
nr:
	base.MemoryCopy(m, om+zP, zO, gN)
	goto ns
mX:
	gQ = d + 448
	op = base.I32_wrap_i64(uR)
	zR = 256 - op
	if uint32(zR) < uint32(gP) {
		goto nv
	}
	bS = gP
nw:
	if bS != 0 {
		goto nx
	}
ny:
	uS = uR + base.I64_extend_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = uS
	if uint64(uS) < 129 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn2014(m, gQ, base.I32_wrap_i64(uS)&-128, af)
	a = m.M
	b = m.StepsLeft
	Y4 = *(*int64)(unsafe.Add(a, uint32(af)+80))
	NE = Y4 & 127
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = NE
	zS = base.I32_wrap_i64(NE)
	if zS == 0 {
		goto aV
	}
	base.MemoryCopy(m, gQ, gQ+(bS+op)&-128, zS)
aV:
	cA = f + bS
	aR = gP - bS
	goto mY
nv:
	bS = zR
	goto nw
nx:
	base.MemoryCopy(m, gQ+op, f, bS)
	goto ny
aO:
	os = d + 448
	zX = *(*int32)(unsafe.Add(a, uint32(af)+80))
	if gT != 0 {
		goto nz
	}
nA:
	ot = gT + zX
	if uint32(ot) < 128 {
		ou = ot
		goto aW
	}
	zY = 128
	m.StepsLeft = b - 1
	Fn2014(m, os, zY, af)
	a = m.M
	b = m.StepsLeft
	gU = ot - zY
	if gU == 0 {
		ou = gU
		goto aW
	}
	base.MemoryCopy(m, os, d+576, gU)
	ou = gU
aW:
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = base.I64_extend_i32_u(ou)
	goto aP
nB:
	zW = gR
	gT = aR - (aR-1)&-128
	goto aO
mZ:
	if cA&7 == 0 {
		zU = aR & -128
		m.StepsLeft = b - 1
		Fn2014(m, cA, zU, af)
		a = m.M
		b = m.StepsLeft
		zV = cA + zU
		or = aR & 127
		goto m0
	}
	zT = d + 448
	gR = cA
	oq = aR
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oq) < 129 {
		goto nB
	}
	gS = 128
	base.MemoryCopy(m, zT, gR, gS)
	m.StepsLeft = b - 1
	Fn2014(m, zT, gS, af)
	a = m.M
	b = m.StepsLeft
	gR = gR + gS
	oq = oq - gS
	goto nC
nz:
	base.MemoryCopy(m, os+zX, zW, gT)
	goto nA
m1:
	ag = d + 360
	uT = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	if base.B2i32(uT == 0) == 0 {
		goto nD
	}
	cB = cy
	aS = r
nE:
	if 128 <= uint32(aS) {
		goto nF
	}
	z3 = cB
	ox = aS
nG:
	if ox != 0 {
		z4 = z3
		gY = ox
		goto aX
	}
nH:
	goto m2
nD:
	gV = d + 448
	ov = base.I32_wrap_i64(uT)
	zZ = 256 - ov
	if uint32(zZ) < uint32(r) {
		goto nI
	}
	bT = r
nJ:
	if bT != 0 {
		goto nK
	}
nL:
	uU = uT + base.I64_extend_i32_u(bT)
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = uU
	if uint64(uU) < 129 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn2014(m, gV, base.I32_wrap_i64(uU)&-128, ag)
	a = m.M
	b = m.StepsLeft
	Y5 = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	NF = Y5 & 127
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = NF
	z0 = base.I32_wrap_i64(NF)
	if z0 == 0 {
		goto aY
	}
	base.MemoryCopy(m, gV, gV+(bT+ov)&-128, z0)
aY:
	cB = cy + bT
	aS = r - bT
	goto nE
nI:
	bT = zZ
	goto nJ
nK:
	base.MemoryCopy(m, gV+ov, cy, bT)
	goto nL
aX:
	oy = d + 448
	z5 = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	if gY != 0 {
		goto nM
	}
nN:
	oz = gY + z5
	if uint32(oz) < 128 {
		oA = oz
		goto aZ
	}
	z6 = 128
	m.StepsLeft = b - 1
	Fn2014(m, oy, z6, ag)
	a = m.M
	b = m.StepsLeft
	gZ = oz - z6
	if gZ == 0 {
		oA = gZ
		goto aZ
	}
	base.MemoryCopy(m, oy, d+576, gZ)
	oA = gZ
aZ:
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = base.I64_extend_i32_u(oA)
	goto nH
nO:
	z4 = gW
	gY = aS - (aS-1)&-128
	goto aX
nF:
	if cB&7 == 0 {
		z2 = aS & -128
		m.StepsLeft = b - 1
		Fn2014(m, cB, z2, ag)
		a = m.M
		b = m.StepsLeft
		z3 = cB + z2
		ox = aS & 127
		goto nG
	}
	z1 = d + 448
	gW = cB
	ow = aS
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ow) < 129 {
		goto nO
	}
	gX = 128
	base.MemoryCopy(m, z1, gW, gX)
	m.StepsLeft = b - 1
	Fn2014(m, z1, gX, ag)
	a = m.M
	b = m.StepsLeft
	gW = gW + gX
	ow = ow - gX
	goto nP
nM:
	base.MemoryCopy(m, oy+z5, z4, gY)
	goto nN
m3:
	ah = d + 360
	uV = *(*int64)(unsafe.Add(a, uint32(ah)+80))
	if base.B2i32(uV == 0) == 0 {
		goto nQ
	}
	cC = J
	aT = h
nR:
	if 128 <= uint32(aT) {
		goto nS
	}
	Ab = cC
	oD = aT
nT:
	if oD != 0 {
		Ac = Ab
		g3 = oD
		goto a0
	}
nU:
	goto m4
nQ:
	g0 = d + 448
	oB = base.I32_wrap_i64(uV)
	z7 = 256 - oB
	if uint32(z7) < uint32(h) {
		goto nV
	}
	bU = h
nW:
	if bU != 0 {
		goto nX
	}
nY:
	uW = uV + base.I64_extend_i32_u(bU)
	*(*int64)(unsafe.Add(a, uint32(ah)+80)) = uW
	if uint64(uW) < 129 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn2014(m, g0, base.I32_wrap_i64(uW)&-128, ah)
	a = m.M
	b = m.StepsLeft
	Y6 = *(*int64)(unsafe.Add(a, uint32(ah)+80))
	NG = Y6 & 127
	*(*int64)(unsafe.Add(a, uint32(ah)+80)) = NG
	z8 = base.I32_wrap_i64(NG)
	if z8 == 0 {
		goto a1
	}
	base.MemoryCopy(m, g0, g0+(bU+oB)&-128, z8)
a1:
	cC = J + bU
	aT = h - bU
	goto nR
nV:
	bU = z7
	goto nW
nX:
	base.MemoryCopy(m, g0+oB, J, bU)
	goto nY
a0:
	oE = d + 448
	Ad = *(*int32)(unsafe.Add(a, uint32(ah)+80))
	if g3 != 0 {
		goto nZ
	}
n0:
	oF = g3 + Ad
	if uint32(oF) < 128 {
		oG = oF
		goto a2
	}
	Ae = 128
	m.StepsLeft = b - 1
	Fn2014(m, oE, Ae, ah)
	a = m.M
	b = m.StepsLeft
	g4 = oF - Ae
	if g4 == 0 {
		oG = g4
		goto a2
	}
	base.MemoryCopy(m, oE, d+576, g4)
	oG = g4
a2:
	*(*int64)(unsafe.Add(a, uint32(ah)+80)) = base.I64_extend_i32_u(oG)
	goto nU
n1:
	Ac = g1
	g3 = aT - (aT-1)&-128
	goto a0
nS:
	if cC&7 == 0 {
		Aa = aT & -128
		m.StepsLeft = b - 1
		Fn2014(m, cC, Aa, ah)
		a = m.M
		b = m.StepsLeft
		Ab = cC + Aa
		oD = aT & 127
		goto nT
	}
	z9 = d + 448
	g1 = cC
	oC = aT
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oC) < 129 {
		goto n1
	}
	g2 = 128
	base.MemoryCopy(m, z9, g1, g2)
	m.StepsLeft = b - 1
	Fn2014(m, z9, g2, ah)
	a = m.M
	b = m.StepsLeft
	g1 = g1 + g2
	oC = oC - g2
	goto n2
nZ:
	base.MemoryCopy(m, oE+Ad, Ac, g3)
	goto n0
m5:
	g5 = 64
	ai = d + 360
	uX = *(*int64)(unsafe.Add(a, uint32(ai)+80))
	if base.B2i32(uX == 0) == 0 {
		goto n3
	}
	cD = f
	aU = g5
n4:
	if 128 <= uint32(aU) {
		goto n5
	}
	Aj = cD
	oJ = aU
n6:
	if oJ != 0 {
		Ak = Aj
		g9 = oJ
		goto a3
	}
n7:
	goto aR
n3:
	g6 = d + 448
	oH = base.I32_wrap_i64(uX)
	Af = 256 - oH
	if uint32(Af) < uint32(g5) {
		goto n8
	}
	bV = g5
n9:
	if bV != 0 {
		goto oa
	}
ob:
	uY = uX + base.I64_extend_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = uY
	if uint64(uY) < 129 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn2014(m, g6, base.I32_wrap_i64(uY)&-128, ai)
	a = m.M
	b = m.StepsLeft
	Y7 = *(*int64)(unsafe.Add(a, uint32(ai)+80))
	NH = Y7 & 127
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = NH
	Ag = base.I32_wrap_i64(NH)
	if Ag == 0 {
		goto a4
	}
	base.MemoryCopy(m, g6, g6+(bV+oH)&-128, Ag)
a4:
	cD = f + bV
	aU = g5 - bV
	goto n4
n8:
	bV = Af
	goto n9
oa:
	base.MemoryCopy(m, g6+oH, f, bV)
	goto ob
a3:
	oK = d + 448
	Al = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	if g9 != 0 {
		goto oc
	}
od:
	oL = g9 + Al
	if uint32(oL) < 128 {
		oM = oL
		goto a5
	}
	Am = 128
	m.StepsLeft = b - 1
	Fn2014(m, oK, Am, ai)
	a = m.M
	b = m.StepsLeft
	ha = oL - Am
	if ha == 0 {
		oM = ha
		goto a5
	}
	base.MemoryCopy(m, oK, d+576, ha)
	oM = ha
a5:
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = base.I64_extend_i32_u(oM)
	goto n7
oe:
	Ak = g7
	g9 = aU - (aU-1)&-128
	goto a3
n5:
	if cD&7 == 0 {
		Ai = aU & -128
		m.StepsLeft = b - 1
		Fn2014(m, cD, Ai, ai)
		a = m.M
		b = m.StepsLeft
		Aj = cD + Ai
		oJ = aU & 127
		goto n6
	}
	Ah = d + 448
	g7 = cD
	oI = aU
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oI) < 129 {
		goto oe
	}
	g8 = 128
	base.MemoryCopy(m, Ah, g7, g8)
	m.StepsLeft = b - 1
	Fn2014(m, Ah, g8, ai)
	a = m.M
	b = m.StepsLeft
	g7 = g7 + g8
	oI = oI - g8
	goto of
oc:
	base.MemoryCopy(m, oK+Al, Ak, g9)
	goto od
m6:
	hb = d + 448
	oN = base.I32_wrap_i64(uZ)
	An = 256 - oN
	if uint32(An) < uint32(h) {
		goto og
	}
	bW = h
oh:
	if bW != 0 {
		goto oi
	}
oj:
	u0 = uZ + base.I64_extend_i32_u(bW)
	*(*int64)(unsafe.Add(a, uint32(aj)+80)) = u0
	if uint64(u0) < 129 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn2014(m, hb, base.I32_wrap_i64(u0)&-128, aj)
	a = m.M
	b = m.StepsLeft
	Y8 = *(*int64)(unsafe.Add(a, uint32(aj)+80))
	NI = Y8 & 127
	*(*int64)(unsafe.Add(a, uint32(aj)+80)) = NI
	Ao = base.I32_wrap_i64(NI)
	if Ao == 0 {
		goto a6
	}
	base.MemoryCopy(m, hb, hb+(bW+oN)&-128, Ao)
a6:
	cE = J + bW
	aV = h - bW
	goto m7
og:
	bW = An
	goto oh
oi:
	base.MemoryCopy(m, hb+oN, J, bW)
	goto oj
aQ:
	oQ = d + 448
	At = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	if he != 0 {
		goto ok
	}
ol:
	oR = he + At
	if uint32(oR) < 128 {
		oS = oR
		goto a7
	}
	Au = 128
	m.StepsLeft = b - 1
	Fn2014(m, oQ, Au, aj)
	a = m.M
	b = m.StepsLeft
	hf = oR - Au
	if hf == 0 {
		oS = hf
		goto a7
	}
	base.MemoryCopy(m, oQ, d+576, hf)
	oS = hf
a7:
	*(*int64)(unsafe.Add(a, uint32(aj)+80)) = base.I64_extend_i32_u(oS)
	goto aR
om:
	As = hc
	he = aV - (aV-1)&-128
	goto aQ
m8:
	if cE&7 == 0 {
		Aq = aV & -128
		m.StepsLeft = b - 1
		Fn2014(m, cE, Aq, aj)
		a = m.M
		b = m.StepsLeft
		Ar = cE + Aq
		oP = aV & 127
		goto m9
	}
	Ap = d + 448
	hc = cE
	oO = aV
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oO) < 129 {
		goto om
	}
	hd = 128
	base.MemoryCopy(m, Ap, hc, hd)
	m.StepsLeft = b - 1
	Fn2014(m, Ap, hd, aj)
	a = m.M
	b = m.StepsLeft
	hc = hc + hd
	oO = oO - hd
	goto on
ok:
	base.MemoryCopy(m, oQ+At, As, he)
	goto ol
na:
	NL = NK + 1
	*(*int64)(unsafe.Add(a, uint32(bX)+72)) = NL
	bw = NL
	goto nb
nc:
	hg = 240
	goto nd
ne:
	base.MemoryCopy(m, oT+Av, int32(9224912), Aw)
	goto nf
nh:
	bx = *(*int64)(unsafe.Add(a, uint32(bX+eu)))
	N0 = 56
	N1 = 65280
	N2 = 40
	N3 = 16711680
	N4 = 24
	N5 = 4278190080
	N6 = 8
	*(*int64)(unsafe.Add(a, uint32(f+eu))) = bx<<(uint(N0)%64) | bx&N1<<(uint(N2)%64) | (bx&N3<<(uint(N4)%64) | bx&N5<<(uint(N6)%64)) | (int64(uint64(bx)>>(uint(N6)%64))&N5 | int64(uint64(bx)>>(uint(N4)%64))&N3 | (int64(uint64(bx)>>(uint(N2)%64))&N1 | int64(uint64(bx)>>(uint(N0)%64))))
	eu = eu + 8
	goto ng
gW:
	AA = Az
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = mP
	*(*int32)(unsafe.Add(a, uint32(d))) = 9224196
	AB = 120
	m.StepsLeft = b - 1
	AC = Fn864(m, oV, AB, 8574327, d)
	a = m.M
	b = m.StepsLeft
	Rz = m.ExcPending
	if Rz != 0 {
		goto a
	}
	hh = AB - AC
	AD = oV + AC
	goto gZ
g0:
	oW = hh
	goto g1
g2:
	ev = oW
	goto g3
g4:
	AG = AF
	goto g5
g6:
	RB = 36
	*(*uint8)(unsafe.Add(a, uint32(oX))) = uint8(RB)
	AH = 1
	AI = oX + AH
	AJ = oY - AH
	goto g7
g9:
	o2 = 1
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(o0&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(RF)
	hi = hi + o2
	oZ = oZ - o2
	hj = hj - o2
	o0 = int32(uint32(o0) >> 6)
	goto g8
hb:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(o3&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(RJ)
	AM = 1
	hk = hk + AM
	hl = hl - AM
	o3 = int32(uint32(o3) >> 6)
	goto ha
hd:
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(o4&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(RN)
	AP = 1
	hm = hm + AP
	hn = hn - AP
	o4 = int32(uint32(o4) >> 6)
	goto hc
hf:
	o8 = 1
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(o6&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(RR)
	ho = ho + o8
	o5 = o5 - o8
	hp = hp - o8
	o6 = int32(uint32(o6) >> 6)
	goto he
hh:
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(o9&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(RV)
	AS = 1
	hq = hq + AS
	hr = hr - AS
	o9 = int32(uint32(o9) >> 6)
	goto hg
hj:
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(pa&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(RZ)
	AV = 1
	hs = hs + AV
	ht = ht - AV
	pa = int32(uint32(pa) >> 6)
	goto hi
hl:
	pe = 1
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(pc&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(R3)
	hu = hu + pe
	pb = pb - pe
	hv = hv - pe
	pc = int32(uint32(pc) >> 6)
	goto hk
hn:
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(pf&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(R7)
	AY = 1
	hw = hw + AY
	hx = hx - AY
	pf = int32(uint32(pf) >> 6)
	goto hm
hp:
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(pg&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(Sb)
	A1 = 1
	hy = hy + A1
	hz = hz - A1
	pg = int32(uint32(pg) >> 6)
	goto ho
hr:
	pk = 1
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(pi&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Sf)
	hA = hA + pk
	ph = ph - pk
	hB = hB - pk
	pi = int32(uint32(pi) >> 6)
	goto hq
ht:
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(pl&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(Sj)
	A4 = 1
	hC = hC + A4
	hD = hD - A4
	pl = int32(uint32(pl) >> 6)
	goto hs
hv:
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(pm&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hE))) = uint8(Sn)
	A7 = 1
	hE = hE + A7
	hF = hF - A7
	pm = int32(uint32(pm) >> 6)
	goto hu
hx:
	pq = 1
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(po&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(Sr)
	hG = hG + pq
	pn = pn - pq
	hH = hH - pq
	po = int32(uint32(po) >> 6)
	goto hw
hz:
	Sv = int32(*(*uint8)(unsafe.Add(a, uint32(pr&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hI))) = uint8(Sv)
	Ba = 1
	hI = hI + Ba
	hJ = hJ - Ba
	pr = int32(uint32(pr) >> 6)
	goto hy
hB:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(ps&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hK))) = uint8(Sz)
	Bd = 1
	hK = hK + Bd
	hL = hL - Bd
	ps = int32(uint32(ps) >> 6)
	goto hA
hD:
	pw = 1
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(pu&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hM))) = uint8(SD)
	hM = hM + pw
	pt = pt - pw
	hN = hN - pw
	pu = int32(uint32(pu) >> 6)
	goto hC
hF:
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(px&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(SH)
	Bg = 1
	hO = hO + Bg
	hP = hP - Bg
	px = int32(uint32(px) >> 6)
	goto hE
hH:
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(py&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(SL)
	Bj = 1
	hQ = hQ + Bj
	hR = hR - Bj
	py = int32(uint32(py) >> 6)
	goto hG
hJ:
	pC = 1
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(pA&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(SP)
	hS = hS + pC
	pz = pz - pC
	hT = hT - pC
	pA = int32(uint32(pA) >> 6)
	goto hI
hL:
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(pD&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(ST)
	Bm = 1
	hU = hU + Bm
	hV = hV - Bm
	pD = int32(uint32(pD) >> 6)
	goto hK
hN:
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(pE&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(hW))) = uint8(SX)
	Bp = 1
	hW = hW + Bp
	hX = hX - Bp
	pE = int32(uint32(pE) >> 6)
	goto hM
hP:
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(pF&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(Bq))) = uint8(SZ)
	Bs = 1
	hY = hY + Bs
	hZ = hZ - Bs
	pF = int32(uint32(pF) >> 6)
	goto hO
hQ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 68
	pG = Bt
	goto hR
hS:
	N9 = N8 + 1
	*(*int64)(unsafe.Add(a, uint32(aW)+72)) = N9
	by = N9
	goto hT
hU:
	h0 = 240
	goto hV
hW:
	base.MemoryCopy(m, pH+Bu, int32(9224912), Bv)
	goto hX
hZ:
	bz = *(*int64)(unsafe.Add(a, uint32(aW+ew)))
	Oo = 56
	Op = 65280
	Oq = 40
	Or = 16711680
	Os = 24
	Ot = 4278190080
	Ou = 8
	*(*int64)(unsafe.Add(a, uint32(f+ew))) = bz<<(uint(Oo)%64) | bz&Op<<(uint(Oq)%64) | (bz&Or<<(uint(Os)%64) | bz&Ot<<(uint(Ou)%64)) | (int64(uint64(bz)>>(uint(Ou)%64))&Ot | int64(uint64(bz)>>(uint(Os)%64))&Or | (int64(uint64(bz)>>(uint(Oq)%64))&Op | int64(uint64(bz)>>(uint(Oo)%64))))
	ew = ew + 8
	goto hY
h0:
	base.MemoryFill(m, J, int32(0), h)
	goto h1
h2:
	base.MemoryFill(m, cy, int32(0), r)
	goto h3
h4:
	if h != 0 {
		goto oo
	}
op:
	goto h5
oo:
	base.MemoryFill(m, m3, int32(0), h)
	goto op
h6:
	if r != 0 {
		goto oq
	}
or:
	goto h7
oq:
	base.MemoryFill(m, m6, int32(0), r)
	goto or
h8:
	m.StepsLeft = b - 1
	Fn4827(m, m4)
	a = m.M
	b = m.StepsLeft
	S1 = m.ExcPending
	if S1 != 0 {
		goto a
	}
	goto h9
ia:
	m.StepsLeft = b - 1
	Fn4827(m, m7)
	a = m.M
	b = m.StepsLeft
	S2 = m.ExcPending
	if S2 != 0 {
		goto a
	}
	goto ib
ic:
	base.MemoryFill(m, H, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4827(m, H)
	a = m.M
	b = m.StepsLeft
	S4 = m.ExcPending
	if S4 != 0 {
		goto a
	}
	A = p
	goto b
id:
	cG = 0
	goto ih
ii:
	base.MemoryCopy(m, BJ, H, cG)
	goto ij
os:
	sE = 0
	goto Y
cw:
	pM = 36 - BL
	goto R
cx:
	pM = 53 - BM
	goto R
cy:
	BN = 0
	goto cz
cA:
	BW = BO
	BX = 0
	goto cD
cE:
	ax = ez
	pR = BK
	B3 = 0
	goto cH
cF:
	if uint32(BY-1000000000) < 3294968296 {
		goto os
	}
	B1 = BZ + 1
	B2 = BY
	goto cG
ot:
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = lc
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = lc
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = lc
	*(*int64)(unsafe.Add(a, uint32(aX))) = lc
	pT = 8574387
	pU = pS
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = aX + int32(uint32(pU)>>3)&28
	Tn = *(*int32)(unsafe.Add(a, uint32(B4)))
	B5 = 1
	*(*int32)(unsafe.Add(a, uint32(B4))) = int32(int64(Tn) | int64(B5<<(uint(pU)%32)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(pT))))
	if B6 != 0 {
		pT = pT + B5
		pU = B6
		goto ou
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if B7 == 0 {
		h5 = ax
		goto u
	}
	pV = ax
	pW = B7
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	To = *(*int32)(unsafe.Add(a, uint32(aX+int32(uint32(pW)>>3)&28)))
	if int32(uint32(To)>>(uint(pW)%32))&1 != 0 {
		h5 = pV
		goto u
	}
	pX = pV + 1
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	if B8 != 0 {
		pV = pX
		pW = B8
		goto ov
	}
	h5 = pX
	goto u
cI:
	Tl = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if Tl != 0 {
		goto ot
	}
	goto cJ
cK:
	i = 0
	goto cN
cO:
	Ck = i + 4
	Cl = base.B2i32(uint32(Ck) < 32769)
	if Cl == 0 {
		goto ow
	}
	p1 = e - (i+19)&-16
	m.G0 = p1
	Cm = p1
	p2 = p1
ox:
	p3 = p2&-4 + 4
	if i != 0 {
		goto oy
	}
oz:
	G = p3
	p4 = Cm
	p5 = p3
	p6 = p2
	Cn = Cl
	goto cP
ow:
	m.StepsLeft = b - 1
	Tu = Fn4873(m, Ck)
	a = m.M
	b = m.StepsLeft
	Tv = m.ExcPending
	if Tv != 0 {
		goto a
	}
	Cm = e
	p2 = Tu
	goto ox
oy:
	base.MemoryCopy(m, p3, l0, i)
	goto oz
cQ:
	s = B9
	goto cR
cS:
	h9 = p4 - (s+20)&-16
	ia = h9 + 4
	m.G0 = h9
	if s != 0 {
		goto oA
	}
oB:
	Tw = 0
	*(*uint8)(unsafe.Add(a, uint32(ia+s))) = uint8(Tw)
	P = ia
	p7 = h9
	p8 = ia
	p9 = h9
	goto cT
oA:
	base.MemoryCopy(m, ia, ax, s)
	goto oB
cU:
	ic = e + 224
	Cp = 128 - ib
	if uint32(Cp) < uint32(i) {
		goto oC
	}
	cI = i
oD:
	if cI != 0 {
		goto oE
	}
oF:
	qa = cI + ib
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qa
	if uint32(qa) < 65 {
		goto a8
	}
	Cq = qa & -64
	m.StepsLeft = b - 1
	Fn2011(m, ic, Cq, y)
	a = m.M
	b = m.StepsLeft
	Tx = *(*int32)(unsafe.Add(a, uint32(y)+40))
	qb = Tx & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qb
	if qb == 0 {
		goto a8
	}
	base.MemoryCopy(m, ic, ic+Cq, qb)
a8:
	cJ = G + cI
	aY = i - cI
	goto cV
oC:
	cI = Cp
	goto oD
oE:
	base.MemoryCopy(m, ic+ib, G, cI)
	goto oF
S:
	qe = e + 224
	Cx = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ie != 0 {
		goto oG
	}
oH:
	qf = ie + Cx
	if uint32(qf) < 64 {
		qg = qf
		goto a9
	}
	m.StepsLeft = b - 1
	Fn2011(m, qe, 64, y)
	a = m.M
	b = m.StepsLeft
	ig = qf + -64
	if ig == 0 {
		qg = ig
		goto a9
	}
	base.MemoryCopy(m, qe, e+288, ig)
	qg = ig
a9:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qg
	goto cY
oI:
	Cw = id
	ie = aY - (aY-1)&-64
	goto S
cW:
	if cJ&3 == 0 {
		Cu = aY & -64
		m.StepsLeft = b - 1
		Fn2011(m, cJ, Cu, y)
		a = m.M
		b = m.StepsLeft
		Cv = cJ + Cu
		qd = aY & 63
		goto cX
	}
	Cr = e + 224
	id = cJ
	qc = aY
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qc) < 65 {
		goto oI
	}
	Cs = 64
	base.MemoryCopy(m, Cr, id, Cs)
	m.StepsLeft = b - 1
	Fn2011(m, Cr, Cs, y)
	a = m.M
	b = m.StepsLeft
	Ct = -64
	id = id - Ct
	qc = qc + Ct
	goto oJ
oG:
	base.MemoryCopy(m, qe+Cx, Cw, ie)
	goto oH
cZ:
	ii = e + 224
	Cy = 128 - ih
	if uint32(Cy) < uint32(s) {
		goto oK
	}
	cK = s
oL:
	if cK != 0 {
		goto oM
	}
oN:
	qh = cK + ih
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qh
	if uint32(qh) < 65 {
		goto ba
	}
	Cz = qh & -64
	m.StepsLeft = b - 1
	Fn2011(m, ii, Cz, y)
	a = m.M
	b = m.StepsLeft
	Ty = *(*int32)(unsafe.Add(a, uint32(y)+40))
	qi = Ty & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qi
	if qi == 0 {
		goto ba
	}
	base.MemoryCopy(m, ii, ii+Cz, qi)
ba:
	cL = P + cK
	aZ = s - cK
	goto c0
oK:
	cK = Cy
	goto oL
oM:
	base.MemoryCopy(m, ii+ih, P, cK)
	goto oN
T:
	ql = e + 224
	CG = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ik != 0 {
		goto oO
	}
oP:
	qm = ik + CG
	if uint32(qm) < 64 {
		qn = qm
		goto bb
	}
	m.StepsLeft = b - 1
	Fn2011(m, ql, 64, y)
	a = m.M
	b = m.StepsLeft
	il = qm + -64
	if il == 0 {
		qn = il
		goto bb
	}
	base.MemoryCopy(m, ql, e+288, il)
	qn = il
bb:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qn
	goto c3
oQ:
	CF = ij
	ik = aZ - (aZ-1)&-64
	goto T
c1:
	if cL&3 == 0 {
		CD = aZ & -64
		m.StepsLeft = b - 1
		Fn2011(m, cL, CD, y)
		a = m.M
		b = m.StepsLeft
		CE = cL + CD
		qk = aZ & 63
		goto c2
	}
	CA = e + 224
	ij = cL
	qj = aZ
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qj) < 65 {
		goto oQ
	}
	CB = 64
	base.MemoryCopy(m, CA, ij, CB)
	m.StepsLeft = b - 1
	Fn2011(m, CA, CB, y)
	a = m.M
	b = m.StepsLeft
	CC = -64
	ij = ij - CC
	qj = qj + CC
	goto oR
oO:
	base.MemoryCopy(m, ql+CG, CF, ik)
	goto oP
c4:
	in = e + 52
	CH = 128 - im
	if uint32(CH) < uint32(i) {
		goto oS
	}
	cM = i
oT:
	if cM != 0 {
		goto oU
	}
oV:
	qo = cM + im
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qo
	if uint32(qo) < 65 {
		goto bc
	}
	CI = qo & -64
	m.StepsLeft = b - 1
	Fn2011(m, in, CI, l)
	a = m.M
	b = m.StepsLeft
	Tz = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qp = Tz & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qp
	if qp == 0 {
		goto bc
	}
	base.MemoryCopy(m, in, in+CI, qp)
bc:
	cN = G + cM
	a0 = i - cM
	goto c5
oS:
	cM = CH
	goto oT
oU:
	base.MemoryCopy(m, in+im, G, cM)
	goto oV
U:
	qs = e + 52
	CP = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if ip != 0 {
		goto oW
	}
oX:
	qt = ip + CP
	if uint32(qt) < 64 {
		qu = qt
		goto bd
	}
	m.StepsLeft = b - 1
	Fn2011(m, qs, 64, l)
	a = m.M
	b = m.StepsLeft
	iq = qt + -64
	if iq == 0 {
		qu = iq
		goto bd
	}
	base.MemoryCopy(m, qs, e+116, iq)
	qu = iq
bd:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qu
	goto c8
oY:
	CO = io
	ip = a0 - (a0-1)&-64
	goto U
c6:
	if cN&3 == 0 {
		CM = a0 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cN, CM, l)
		a = m.M
		b = m.StepsLeft
		CN = cN + CM
		qr = a0 & 63
		goto c7
	}
	CJ = e + 52
	io = cN
	qq = a0
oZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qq) < 65 {
		goto oY
	}
	CK = 64
	base.MemoryCopy(m, CJ, io, CK)
	m.StepsLeft = b - 1
	Fn2011(m, CJ, CK, l)
	a = m.M
	b = m.StepsLeft
	CL = -64
	io = io - CL
	qq = qq + CL
	goto oZ
oW:
	base.MemoryCopy(m, qs+CP, CO, ip)
	goto oX
c9:
	is = e + 52
	CQ = 128 - ir
	if uint32(CQ) < uint32(s) {
		goto o0
	}
	cO = s
o1:
	if cO != 0 {
		goto o2
	}
o3:
	qv = cO + ir
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qv
	if uint32(qv) < 65 {
		goto be
	}
	CR = qv & -64
	m.StepsLeft = b - 1
	Fn2011(m, is, CR, l)
	a = m.M
	b = m.StepsLeft
	TA = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qw = TA & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qw
	if qw == 0 {
		goto be
	}
	base.MemoryCopy(m, is, is+CR, qw)
be:
	cP = P + cO
	a1 = s - cO
	goto da
o0:
	cO = CQ
	goto o1
o2:
	base.MemoryCopy(m, is+ir, P, cO)
	goto o3
V:
	qz = e + 52
	CY = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if iu != 0 {
		goto o4
	}
o5:
	qA = iu + CY
	if uint32(qA) < 64 {
		qB = qA
		goto bf
	}
	m.StepsLeft = b - 1
	Fn2011(m, qz, 64, l)
	a = m.M
	b = m.StepsLeft
	iv = qA + -64
	if iv == 0 {
		qB = iv
		goto bf
	}
	base.MemoryCopy(m, qz, e+116, iv)
	qB = iv
bf:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qB
	goto dd
o6:
	CX = it
	iu = a1 - (a1-1)&-64
	goto V
db:
	if cP&3 == 0 {
		CV = a1 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cP, CV, l)
		a = m.M
		b = m.StepsLeft
		CW = cP + CV
		qy = a1 & 63
		goto dc
	}
	CS = e + 52
	it = cP
	qx = a1
o7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qx) < 65 {
		goto o6
	}
	CT = 64
	base.MemoryCopy(m, CS, it, CT)
	m.StepsLeft = b - 1
	Fn2011(m, CS, CT, l)
	a = m.M
	b = m.StepsLeft
	CU = -64
	it = it - CU
	qx = qx + CU
	goto o7
o4:
	base.MemoryCopy(m, qz+CY, CX, iu)
	goto o5
de:
	ix = e + 52
	CZ = 128 - iw
	if uint32(CZ) < uint32(i) {
		goto o8
	}
	cQ = i
o9:
	if cQ != 0 {
		goto pa
	}
pb:
	qC = cQ + iw
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qC
	if uint32(qC) < 65 {
		goto bg
	}
	C0 = qC & -64
	m.StepsLeft = b - 1
	Fn2011(m, ix, C0, l)
	a = m.M
	b = m.StepsLeft
	TB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qD = TB & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qD
	if qD == 0 {
		goto bg
	}
	base.MemoryCopy(m, ix, ix+C0, qD)
bg:
	cR = G + cQ
	a2 = i - cQ
	goto df
o8:
	cQ = CZ
	goto o9
pa:
	base.MemoryCopy(m, ix+iw, G, cQ)
	goto pb
W:
	qG = e + 52
	C7 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if iz != 0 {
		goto pc
	}
pd:
	qH = iz + C7
	if uint32(qH) < 64 {
		qI = qH
		goto bh
	}
	m.StepsLeft = b - 1
	Fn2011(m, qG, 64, l)
	a = m.M
	b = m.StepsLeft
	iA = qH + -64
	if iA == 0 {
		qI = iA
		goto bh
	}
	base.MemoryCopy(m, qG, e+116, iA)
	qI = iA
bh:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qI
	goto di
pe:
	C6 = iy
	iz = a2 - (a2-1)&-64
	goto W
dg:
	if cR&3 == 0 {
		C4 = a2 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cR, C4, l)
		a = m.M
		b = m.StepsLeft
		C5 = cR + C4
		qF = a2 & 63
		goto dh
	}
	C1 = e + 52
	iy = cR
	qE = a2
pf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qE) < 65 {
		goto pe
	}
	C2 = 64
	base.MemoryCopy(m, C1, iy, C2)
	m.StepsLeft = b - 1
	Fn2011(m, C1, C2, l)
	a = m.M
	b = m.StepsLeft
	C3 = -64
	iy = iy - C3
	qE = qE + C3
	goto pf
pc:
	base.MemoryCopy(m, qG+C7, C6, iz)
	goto pd
dj:
	Da = C9 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Da
	iC = Da
	goto dk
dl:
	iD = Db
	goto dm
dn:
	base.MemoryCopy(m, qJ+iB, int32(9224128), Dc)
	goto do
dq:
	Dk = *(*int32)(unsafe.Add(a, uint32(l+eB)))
	Dl = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eB))) = base.I32_rotr(Dk&Dl, int32(8)) | base.I32_rotr(Dk, int32(24))&Dl
	eB = eB + 4
	goto dp
ds:
	iE = 32
	ak = e + 180
	iF = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iF != 0 {
		goto pg
	}
	cT = g
	a3 = iE
ph:
	if 64 <= uint32(a3) {
		goto pi
	}
	Ds = cT
	qN = a3
pj:
	if qN != 0 {
		Dt = Ds
		iI = qN
		goto bi
	}
pk:
	bZ = bZ - 32
	goto dr
pg:
	iG = e + 224
	Dm = 128 - iF
	if uint32(Dm) < uint32(iE) {
		goto pl
	}
	cS = iE
pm:
	if cS != 0 {
		goto pn
	}
po:
	qK = cS + iF
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qK
	if uint32(qK) < 65 {
		goto bj
	}
	Dn = qK & -64
	m.StepsLeft = b - 1
	Fn2011(m, iG, Dn, ak)
	a = m.M
	b = m.StepsLeft
	TC = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	qL = TC & 63
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qL
	if qL == 0 {
		goto bj
	}
	base.MemoryCopy(m, iG, iG+Dn, qL)
bj:
	cT = g + cS
	a3 = iE - cS
	goto ph
pl:
	cS = Dm
	goto pm
pn:
	base.MemoryCopy(m, iG+iF, g, cS)
	goto po
bi:
	qO = e + 224
	Du = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iI != 0 {
		goto pp
	}
pq:
	qP = iI + Du
	if uint32(qP) < 64 {
		qQ = qP
		goto bk
	}
	m.StepsLeft = b - 1
	Fn2011(m, qO, 64, ak)
	a = m.M
	b = m.StepsLeft
	iJ = qP + -64
	if iJ == 0 {
		qQ = iJ
		goto bk
	}
	base.MemoryCopy(m, qO, e+288, iJ)
	qQ = iJ
bk:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qQ
	goto pk
pr:
	Dt = iH
	iI = a3 - (a3-1)&-64
	goto bi
pi:
	if cT&3 == 0 {
		Dr = a3 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cT, Dr, ak)
		a = m.M
		b = m.StepsLeft
		Ds = cT + Dr
		qN = a3 & 63
		goto pj
	}
	Do = e + 224
	iH = cT
	qM = a3
ps:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qM) < 65 {
		goto pr
	}
	Dp = 64
	base.MemoryCopy(m, Do, iH, Dp)
	m.StepsLeft = b - 1
	Fn2011(m, Do, Dp, ak)
	a = m.M
	b = m.StepsLeft
	Dq = -64
	iH = iH - Dq
	qM = qM + Dq
	goto ps
pp:
	base.MemoryCopy(m, qO+Du, Dt, iI)
	goto pq
dt:
	iL = e + 224
	Dv = 128 - iK
	if uint32(Dv) < uint32(bZ) {
		goto pt
	}
	cU = bZ
pu:
	if cU != 0 {
		goto pv
	}
pw:
	qR = cU + iK
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qR
	if uint32(qR) < 65 {
		goto bl
	}
	Dw = qR & -64
	m.StepsLeft = b - 1
	Fn2011(m, iL, Dw, al)
	a = m.M
	b = m.StepsLeft
	TD = *(*int32)(unsafe.Add(a, uint32(al)+40))
	qS = TD & 63
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qS
	if qS == 0 {
		goto bl
	}
	base.MemoryCopy(m, iL, iL+Dw, qS)
bl:
	cV = g + cU
	a4 = bZ - cU
	goto du
pt:
	cU = Dv
	goto pu
pv:
	base.MemoryCopy(m, iL+iK, g, cU)
	goto pw
X:
	qV = e + 224
	DD = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iN != 0 {
		goto px
	}
py:
	qW = iN + DD
	if uint32(qW) < 64 {
		qX = qW
		goto bm
	}
	m.StepsLeft = b - 1
	Fn2011(m, qV, 64, al)
	a = m.M
	b = m.StepsLeft
	iO = qW + -64
	if iO == 0 {
		qX = iO
		goto bm
	}
	base.MemoryCopy(m, qV, e+288, iO)
	qX = iO
bm:
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qX
	goto dx
pz:
	DC = iM
	iN = a4 - (a4-1)&-64
	goto X
dv:
	if cV&3 == 0 {
		DA = a4 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cV, DA, al)
		a = m.M
		b = m.StepsLeft
		DB = cV + DA
		qU = a4 & 63
		goto dw
	}
	Dx = e + 224
	iM = cV
	qT = a4
pA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qT) < 65 {
		goto pz
	}
	Dy = 64
	base.MemoryCopy(m, Dx, iM, Dy)
	m.StepsLeft = b - 1
	Fn2011(m, Dx, Dy, al)
	a = m.M
	b = m.StepsLeft
	Dz = -64
	iM = iM - Dz
	qT = qT + Dz
	goto pA
px:
	base.MemoryCopy(m, qV+DD, DC, iN)
	goto py
dz:
	if iP&1 != 0 {
		goto pB
	}
	an = e + 180
	iW = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iW != 0 {
		goto pC
	}
	cZ = G
	a6 = i
pD:
	if 64 <= uint32(a6) {
		goto pE
	}
	DT = cZ
	q8 = a6
pF:
	if q8 != 0 {
		DU = DT
		iZ = q8
		goto bn
	}
bo:
	iP = int32(uint32(iP) >> 1)
	goto dy
pB:
	iQ = 32
	am = e + 180
	iR = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iR != 0 {
		goto pG
	}
	cX = g
	a5 = iQ
pH:
	if 64 <= uint32(a5) {
		goto pI
	}
	DK = cX
	q1 = a5
pJ:
	if q1 != 0 {
		DL = DK
		iU = q1
		goto bp
	}
pK:
	goto bo
pG:
	iS = e + 224
	DE = 128 - iR
	if uint32(DE) < uint32(iQ) {
		goto pL
	}
	cW = iQ
pM:
	if cW != 0 {
		goto pN
	}
pO:
	qY = cW + iR
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qY
	if uint32(qY) < 65 {
		goto bq
	}
	DF = qY & -64
	m.StepsLeft = b - 1
	Fn2011(m, iS, DF, am)
	a = m.M
	b = m.StepsLeft
	TE = *(*int32)(unsafe.Add(a, uint32(am)+40))
	qZ = TE & 63
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qZ
	if qZ == 0 {
		goto bq
	}
	base.MemoryCopy(m, iS, iS+DF, qZ)
bq:
	cX = g + cW
	a5 = iQ - cW
	goto pH
pL:
	cW = DE
	goto pM
pN:
	base.MemoryCopy(m, iS+iR, g, cW)
	goto pO
bp:
	q2 = e + 224
	DM = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iU != 0 {
		goto pP
	}
pQ:
	q3 = iU + DM
	if uint32(q3) < 64 {
		q4 = q3
		goto br
	}
	m.StepsLeft = b - 1
	Fn2011(m, q2, 64, am)
	a = m.M
	b = m.StepsLeft
	iV = q3 + -64
	if iV == 0 {
		q4 = iV
		goto br
	}
	base.MemoryCopy(m, q2, e+288, iV)
	q4 = iV
br:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = q4
	goto pK
pR:
	DL = iT
	iU = a5 - (a5-1)&-64
	goto bp
pI:
	if cX&3 == 0 {
		DJ = a5 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cX, DJ, am)
		a = m.M
		b = m.StepsLeft
		DK = cX + DJ
		q1 = a5 & 63
		goto pJ
	}
	DG = e + 224
	iT = cX
	q0 = a5
pS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q0) < 65 {
		goto pR
	}
	DH = 64
	base.MemoryCopy(m, DG, iT, DH)
	m.StepsLeft = b - 1
	Fn2011(m, DG, DH, am)
	a = m.M
	b = m.StepsLeft
	DI = -64
	iT = iT - DI
	q0 = q0 + DI
	goto pS
pP:
	base.MemoryCopy(m, q2+DM, DL, iU)
	goto pQ
pC:
	iX = e + 224
	DN = 128 - iW
	if uint32(DN) < uint32(i) {
		goto pT
	}
	cY = i
pU:
	if cY != 0 {
		goto pV
	}
pW:
	q5 = cY + iW
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = q5
	if uint32(q5) < 65 {
		goto bs
	}
	DO = q5 & -64
	m.StepsLeft = b - 1
	Fn2011(m, iX, DO, an)
	a = m.M
	b = m.StepsLeft
	TF = *(*int32)(unsafe.Add(a, uint32(an)+40))
	q6 = TF & 63
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = q6
	if q6 == 0 {
		goto bs
	}
	base.MemoryCopy(m, iX, iX+DO, q6)
bs:
	cZ = G + cY
	a6 = i - cY
	goto pD
pT:
	cY = DN
	goto pU
pV:
	base.MemoryCopy(m, iX+iW, G, cY)
	goto pW
bn:
	q9 = e + 224
	DV = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iZ != 0 {
		goto pX
	}
pY:
	ra = iZ + DV
	if uint32(ra) < 64 {
		rb = ra
		goto bt
	}
	m.StepsLeft = b - 1
	Fn2011(m, q9, 64, an)
	a = m.M
	b = m.StepsLeft
	i0 = ra + -64
	if i0 == 0 {
		rb = i0
		goto bt
	}
	base.MemoryCopy(m, q9, e+288, i0)
	rb = i0
bt:
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = rb
	goto bo
pZ:
	DU = iY
	iZ = a6 - (a6-1)&-64
	goto bn
pE:
	if cZ&3 == 0 {
		DS = a6 & -64
		m.StepsLeft = b - 1
		Fn2011(m, cZ, DS, an)
		a = m.M
		b = m.StepsLeft
		DT = cZ + DS
		q8 = a6 & 63
		goto pF
	}
	DP = e + 224
	iY = cZ
	q7 = a6
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q7) < 65 {
		goto pZ
	}
	DQ = 64
	base.MemoryCopy(m, DP, iY, DQ)
	m.StepsLeft = b - 1
	Fn2011(m, DP, DQ, an)
	a = m.M
	b = m.StepsLeft
	DR = -64
	iY = iY - DR
	q7 = q7 + DR
	goto p0
pX:
	base.MemoryCopy(m, q9+DV, DU, iZ)
	goto pY
dA:
	DY = DX + 1
	*(*int32)(unsafe.Add(a, uint32(b0)+36)) = DY
	i2 = DY
	goto dB
dC:
	i3 = DZ
	goto dD
dE:
	base.MemoryCopy(m, rc+i1, int32(9224128), D0)
	goto dF
dH:
	D8 = *(*int32)(unsafe.Add(a, uint32(b0+eC)))
	D9 = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eC))) = base.I32_rotr(D8&D9, int32(8)) | base.I32_rotr(D8, int32(24))&D9
	eC = eC + 4
	goto dG
dJ:
	ao = e + 8
	i4 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i4 != 0 {
		goto p1
	}
	c1 = G
	a7 = i
p2:
	if 64 <= uint32(a7) {
		goto p3
	}
	Eg = c1
	rh = a7
p4:
	if rh != 0 {
		Eh = Eg
		i7 = rh
		goto bu
	}
p5:
	rd = rd - 1
	goto dI
p1:
	i5 = e + 52
	Ea = 128 - i4
	if uint32(Ea) < uint32(i) {
		goto p6
	}
	c0 = i
p7:
	if c0 != 0 {
		goto p8
	}
p9:
	re = c0 + i4
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = re
	if uint32(re) < 65 {
		goto bv
	}
	Eb = re & -64
	m.StepsLeft = b - 1
	Fn2011(m, i5, Eb, ao)
	a = m.M
	b = m.StepsLeft
	TG = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	rf = TG & 63
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = rf
	if rf == 0 {
		goto bv
	}
	base.MemoryCopy(m, i5, i5+Eb, rf)
bv:
	c1 = G + c0
	a7 = i - c0
	goto p2
p6:
	c0 = Ea
	goto p7
p8:
	base.MemoryCopy(m, i5+i4, G, c0)
	goto p9
bu:
	ri = e + 52
	Ei = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i7 != 0 {
		goto qa
	}
qb:
	rj = i7 + Ei
	if uint32(rj) < 64 {
		rk = rj
		goto bw
	}
	m.StepsLeft = b - 1
	Fn2011(m, ri, 64, ao)
	a = m.M
	b = m.StepsLeft
	i8 = rj + -64
	if i8 == 0 {
		rk = i8
		goto bw
	}
	base.MemoryCopy(m, ri, e+116, i8)
	rk = i8
bw:
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = rk
	goto p5
qc:
	Eh = i6
	i7 = a7 - (a7-1)&-64
	goto bu
p3:
	if c1&3 == 0 {
		Ef = a7 & -64
		m.StepsLeft = b - 1
		Fn2011(m, c1, Ef, ao)
		a = m.M
		b = m.StepsLeft
		Eg = c1 + Ef
		rh = a7 & 63
		goto p4
	}
	Ec = e + 52
	i6 = c1
	rg = a7
qd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rg) < 65 {
		goto qc
	}
	Ed = 64
	base.MemoryCopy(m, Ec, i6, Ed)
	m.StepsLeft = b - 1
	Fn2011(m, Ec, Ed, ao)
	a = m.M
	b = m.StepsLeft
	Ee = -64
	i6 = i6 - Ee
	rg = rg + Ee
	goto qd
qa:
	base.MemoryCopy(m, ri+Ei, Eh, i7)
	goto qb
dK:
	El = Ek + 1
	*(*int32)(unsafe.Add(a, uint32(b2)+36)) = El
	ja = El
	goto dL
dM:
	jb = Em
	goto dN
dO:
	base.MemoryCopy(m, rl+i9, int32(9224128), En)
	goto dP
dR:
	Ev = *(*int32)(unsafe.Add(a, uint32(b2+eD)))
	Ew = 16711935
	*(*int32)(unsafe.Add(a, uint32(ay+eD))) = base.I32_rotr(Ev&Ew, int32(8)) | base.I32_rotr(Ev, int32(24))&Ew
	eD = eD + 4
	goto dQ
dS:
	m.StepsLeft = b - 1
	TH = Fn4873(m, i)
	a = m.M
	b = m.StepsLeft
	TI = m.ExcPending
	if TI != 0 {
		goto a
	}
	Ex = p7
	K = TH
	goto dT
dV:
	Y9 = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(b4)+24)) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(b4)+16)) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = Zc
	Ey = 32
	b4 = b4 + Ey
	eE = eE - Ey
	goto dU
dW:
	base.MemoryCopy(m, b4, ay, eE)
	goto dX
dZ:
	ap = e + 8
	jc = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if jc != 0 {
		goto qe
	}
	c3 = P
	a8 = s
qf:
	if 64 <= uint32(a8) {
		goto qg
	}
	EG = c3
	rr = a8
qh:
	if rr != 0 {
		EH = EG
		jf = rr
		goto bx
	}
qi:
	rn = rn + 1
	goto dY
qe:
	jd = e + 52
	EA = 128 - jc
	if uint32(EA) < uint32(s) {
		goto qj
	}
	c2 = s
qk:
	if c2 != 0 {
		goto ql
	}
qm:
	ro = c2 + jc
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = ro
	if uint32(ro) < 65 {
		goto by
	}
	EB = ro & -64
	m.StepsLeft = b - 1
	Fn2011(m, jd, EB, ap)
	a = m.M
	b = m.StepsLeft
	TK = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	rp = TK & 63
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = rp
	if rp == 0 {
		goto by
	}
	base.MemoryCopy(m, jd, jd+EB, rp)
by:
	c3 = P + c2
	a8 = s - c2
	goto qf
qj:
	c2 = EA
	goto qk
ql:
	base.MemoryCopy(m, jd+jc, P, c2)
	goto qm
bx:
	rs = e + 52
	EI = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if jf != 0 {
		goto qn
	}
qo:
	rt = jf + EI
	if uint32(rt) < 64 {
		ru = rt
		goto bz
	}
	m.StepsLeft = b - 1
	Fn2011(m, rs, 64, ap)
	a = m.M
	b = m.StepsLeft
	jg = rt + -64
	if jg == 0 {
		ru = jg
		goto bz
	}
	base.MemoryCopy(m, rs, e+116, jg)
	ru = jg
bz:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = ru
	goto qi
qp:
	EH = je
	jf = a8 - (a8-1)&-64
	goto bx
qg:
	if c3&3 == 0 {
		EF = a8 & -64
		m.StepsLeft = b - 1
		Fn2011(m, c3, EF, ap)
		a = m.M
		b = m.StepsLeft
		EG = c3 + EF
		rr = a8 & 63
		goto qh
	}
	EC = e + 52
	je = c3
	rq = a8
qq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rq) < 65 {
		goto qp
	}
	ED = 64
	base.MemoryCopy(m, EC, je, ED)
	m.StepsLeft = b - 1
	Fn2011(m, EC, ED, ap)
	a = m.M
	b = m.StepsLeft
	EE = -64
	je = je - EE
	rq = rq + EE
	goto qq
qn:
	base.MemoryCopy(m, rs+EI, EH, jf)
	goto qo
d0:
	EL = EK + 1
	*(*int32)(unsafe.Add(a, uint32(b5)+36)) = EL
	ji = EL
	goto d1
d2:
	jj = EM
	goto d3
d4:
	base.MemoryCopy(m, rv+jh, int32(9224128), EN)
	goto d5
d7:
	EV = *(*int32)(unsafe.Add(a, uint32(b5+eF)))
	EW = 16711935
	*(*int32)(unsafe.Add(a, uint32(ay+eF))) = base.I32_rotr(EV&EW, int32(8)) | base.I32_rotr(EV, int32(24))&EW
	eF = eF + 4
	goto d6
d8:
	base.MemoryCopy(m, c4, ay, s)
	goto d9
eb:
	TL = base.I32_div_u_s(a9, int32(7))
	EX = 3
	TM = base.I32_div_u_s(a9, EX)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	EY = a9 & 1
	if EY != 0 {
		goto qr
	}
	jp = 32
	ar = e + 180
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jq != 0 {
		goto qs
	}
	c8 = g
	bb = jp
qt:
	if 64 <= uint32(bb) {
		goto qu
	}
	Fe = c8
	rG = bb
qv:
	if rG != 0 {
		Ff = Fe
		jt = rG
		goto bA
	}
bB:
	if a9 != TM*EX {
		goto qw
	}
qx:
	if TL*7 != a9 {
		goto qy
	}
qz:
	if EY != 0 {
		goto qA
	}
	av = e + 180
	jL = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if jL != 0 {
		goto qB
	}
	dg = K
	bf = i
qC:
	if 64 <= uint32(bf) {
		goto qD
	}
	FO = dg
	r8 = bf
qE:
	if r8 != 0 {
		FP = FO
		jO = r8
		goto bC
	}
bD:
	b7 = e + 180
	FR = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(b7)+40))
	b8 = FR + jQ
	*(*int32)(unsafe.Add(a, uint32(b7)+32)) = b8
	FS = *(*int32)(unsafe.Add(a, uint32(b7)+36))
	if uint32(b8) < uint32(FR) {
		goto qF
	}
	jR = FS
qG:
	sc = e + 224
	FU = 56
	if uint32(jQ) < uint32(FU) {
		goto qH
	}
	jS = 120
qI:
	FV = jS - jQ
	if FV != 0 {
		goto qJ
	}
qK:
	FW = sc + jS
	FX = 5
	FY = 65280
	FZ = 11
	F0 = 16711680
	*(*int32)(unsafe.Add(a, uint32(FW)+4)) = int32(uint32(b8)>>21)&255 | (int32(uint32(b8)>>(uint(FX)%32))&FY | (b8<<(uint(FZ)%32)&F0 | b8<<27))
	F1 = jR << 3
	F2 = 24
	*(*int32)(unsafe.Add(a, uint32(FW))) = int32(uint32(jR)>>(uint(FX)%32))&FY | (jR<<(uint(FZ)%32)&F0 | (F1|int32(uint32(b8)>>29))<<(uint(F2)%32)) | int32(uint32(F1)>>(uint(F2)%32))
	m.StepsLeft = b - 1
	Fn2011(m, sc, jS+8, b7)
	a = m.M
	b = m.StepsLeft
	eG = 0
qL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eG != 32 {
		goto qM
	}
	a9 = a9 + 1
	goto ea
qr:
	aq = e + 180
	jk = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jk != 0 {
		goto qN
	}
	c6 = K
	ba = i
qO:
	if 64 <= uint32(ba) {
		goto qP
	}
	E5 = c6
	rz = ba
qQ:
	if rz != 0 {
		E6 = E5
		jn = rz
		goto bE
	}
qR:
	goto bB
qN:
	jl = e + 224
	EZ = 128 - jk
	if uint32(EZ) < uint32(i) {
		goto qS
	}
	c5 = i
qT:
	if c5 != 0 {
		goto qU
	}
qV:
	rw = c5 + jk
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = rw
	if uint32(rw) < 65 {
		goto bF
	}
	E0 = rw & -64
	m.StepsLeft = b - 1
	Fn2011(m, jl, E0, aq)
	a = m.M
	b = m.StepsLeft
	TN = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	rx = TN & 63
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = rx
	if rx == 0 {
		goto bF
	}
	base.MemoryCopy(m, jl, jl+E0, rx)
bF:
	c6 = K + c5
	ba = i - c5
	goto qO
qS:
	c5 = EZ
	goto qT
qU:
	base.MemoryCopy(m, jl+jk, K, c5)
	goto qV
bE:
	rA = e + 224
	E7 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jn != 0 {
		goto qW
	}
qX:
	rB = jn + E7
	if uint32(rB) < 64 {
		rC = rB
		goto bG
	}
	m.StepsLeft = b - 1
	Fn2011(m, rA, 64, aq)
	a = m.M
	b = m.StepsLeft
	jo = rB + -64
	if jo == 0 {
		rC = jo
		goto bG
	}
	base.MemoryCopy(m, rA, e+288, jo)
	rC = jo
bG:
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = rC
	goto qR
qY:
	E6 = jm
	jn = ba - (ba-1)&-64
	goto bE
qP:
	if c6&3 == 0 {
		E4 = ba & -64
		m.StepsLeft = b - 1
		Fn2011(m, c6, E4, aq)
		a = m.M
		b = m.StepsLeft
		E5 = c6 + E4
		rz = ba & 63
		goto qQ
	}
	E1 = e + 224
	jm = c6
	ry = ba
qZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ry) < 65 {
		goto qY
	}
	E2 = 64
	base.MemoryCopy(m, E1, jm, E2)
	m.StepsLeft = b - 1
	Fn2011(m, E1, E2, aq)
	a = m.M
	b = m.StepsLeft
	E3 = -64
	jm = jm - E3
	ry = ry + E3
	goto qZ
qW:
	base.MemoryCopy(m, rA+E7, E6, jn)
	goto qX
qs:
	jr = e + 224
	E8 = 128 - jq
	if uint32(E8) < uint32(jp) {
		goto q0
	}
	c7 = jp
q1:
	if c7 != 0 {
		goto q2
	}
q3:
	rD = c7 + jq
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rD
	if uint32(rD) < 65 {
		goto bH
	}
	E9 = rD & -64
	m.StepsLeft = b - 1
	Fn2011(m, jr, E9, ar)
	a = m.M
	b = m.StepsLeft
	TO = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	rE = TO & 63
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rE
	if rE == 0 {
		goto bH
	}
	base.MemoryCopy(m, jr, jr+E9, rE)
bH:
	c8 = g + c7
	bb = jp - c7
	goto qt
q0:
	c7 = E8
	goto q1
q2:
	base.MemoryCopy(m, jr+jq, g, c7)
	goto q3
bA:
	rH = e + 224
	Fg = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jt != 0 {
		goto q4
	}
q5:
	rI = jt + Fg
	if uint32(rI) < 64 {
		rJ = rI
		goto bI
	}
	m.StepsLeft = b - 1
	Fn2011(m, rH, 64, ar)
	a = m.M
	b = m.StepsLeft
	ju = rI + -64
	if ju == 0 {
		rJ = ju
		goto bI
	}
	base.MemoryCopy(m, rH, e+288, ju)
	rJ = ju
bI:
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rJ
	goto bB
q6:
	Ff = js
	jt = bb - (bb-1)&-64
	goto bA
qu:
	if c8&3 == 0 {
		Fd = bb & -64
		m.StepsLeft = b - 1
		Fn2011(m, c8, Fd, ar)
		a = m.M
		b = m.StepsLeft
		Fe = c8 + Fd
		rG = bb & 63
		goto qv
	}
	Fa = e + 224
	js = c8
	rF = bb
q7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rF) < 65 {
		goto q6
	}
	Fb = 64
	base.MemoryCopy(m, Fa, js, Fb)
	m.StepsLeft = b - 1
	Fn2011(m, Fa, Fb, ar)
	a = m.M
	b = m.StepsLeft
	Fc = -64
	js = js - Fc
	rF = rF + Fc
	goto q7
q4:
	base.MemoryCopy(m, rH+Fg, Ff, jt)
	goto q5
qw:
	as = e + 180
	jv = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jv != 0 {
		goto q8
	}
	da = c4
	bc = s
q9:
	if 64 <= uint32(bc) {
		goto ra
	}
	Fn = da
	rN = bc
rb:
	if rN != 0 {
		Fo = Fn
		jy = rN
		goto bJ
	}
rc:
	goto qx
q8:
	jw = e + 224
	Fh = 128 - jv
	if uint32(Fh) < uint32(s) {
		goto rd
	}
	c9 = s
re:
	if c9 != 0 {
		goto rf
	}
rg:
	rK = c9 + jv
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rK
	if uint32(rK) < 65 {
		goto bK
	}
	Fi = rK & -64
	m.StepsLeft = b - 1
	Fn2011(m, jw, Fi, as)
	a = m.M
	b = m.StepsLeft
	TP = *(*int32)(unsafe.Add(a, uint32(as)+40))
	rL = TP & 63
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rL
	if rL == 0 {
		goto bK
	}
	base.MemoryCopy(m, jw, jw+Fi, rL)
bK:
	da = c4 + c9
	bc = s - c9
	goto q9
rd:
	c9 = Fh
	goto re
rf:
	base.MemoryCopy(m, jw+jv, c4, c9)
	goto rg
bJ:
	rO = e + 224
	Fp = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jy != 0 {
		goto rh
	}
ri:
	rP = jy + Fp
	if uint32(rP) < 64 {
		rQ = rP
		goto bL
	}
	m.StepsLeft = b - 1
	Fn2011(m, rO, 64, as)
	a = m.M
	b = m.StepsLeft
	jz = rP + -64
	if jz == 0 {
		rQ = jz
		goto bL
	}
	base.MemoryCopy(m, rO, e+288, jz)
	rQ = jz
bL:
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rQ
	goto rc
rj:
	Fo = jx
	jy = bc - (bc-1)&-64
	goto bJ
ra:
	if da&3 == 0 {
		Fm = bc & -64
		m.StepsLeft = b - 1
		Fn2011(m, da, Fm, as)
		a = m.M
		b = m.StepsLeft
		Fn = da + Fm
		rN = bc & 63
		goto rb
	}
	Fj = e + 224
	jx = da
	rM = bc
rk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rM) < 65 {
		goto rj
	}
	Fk = 64
	base.MemoryCopy(m, Fj, jx, Fk)
	m.StepsLeft = b - 1
	Fn2011(m, Fj, Fk, as)
	a = m.M
	b = m.StepsLeft
	Fl = -64
	jx = jx - Fl
	rM = rM + Fl
	goto rk
rh:
	base.MemoryCopy(m, rO+Fp, Fo, jy)
	goto ri
qy:
	at = e + 180
	jA = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if jA != 0 {
		goto rl
	}
	dc = K
	bd = i
rm:
	if 64 <= uint32(bd) {
		goto rn
	}
	Fw = dc
	rU = bd
ro:
	if rU != 0 {
		Fx = Fw
		jD = rU
		goto bM
	}
rp:
	goto qz
rl:
	jB = e + 224
	Fq = 128 - jA
	if uint32(Fq) < uint32(i) {
		goto rq
	}
	db = i
rr:
	if db != 0 {
		goto rs
	}
rt:
	rR = db + jA
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = rR
	if uint32(rR) < 65 {
		goto bN
	}
	Fr = rR & -64
	m.StepsLeft = b - 1
	Fn2011(m, jB, Fr, at)
	a = m.M
	b = m.StepsLeft
	TQ = *(*int32)(unsafe.Add(a, uint32(at)+40))
	rS = TQ & 63
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = rS
	if rS == 0 {
		goto bN
	}
	base.MemoryCopy(m, jB, jB+Fr, rS)
bN:
	dc = K + db
	bd = i - db
	goto rm
rq:
	db = Fq
	goto rr
rs:
	base.MemoryCopy(m, jB+jA, K, db)
	goto rt
bM:
	rV = e + 224
	Fy = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if jD != 0 {
		goto ru
	}
rv:
	rW = jD + Fy
	if uint32(rW) < 64 {
		rX = rW
		goto bO
	}
	m.StepsLeft = b - 1
	Fn2011(m, rV, 64, at)
	a = m.M
	b = m.StepsLeft
	jE = rW + -64
	if jE == 0 {
		rX = jE
		goto bO
	}
	base.MemoryCopy(m, rV, e+288, jE)
	rX = jE
bO:
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = rX
	goto rp
rw:
	Fx = jC
	jD = bd - (bd-1)&-64
	goto bM
rn:
	if dc&3 == 0 {
		Fv = bd & -64
		m.StepsLeft = b - 1
		Fn2011(m, dc, Fv, at)
		a = m.M
		b = m.StepsLeft
		Fw = dc + Fv
		rU = bd & 63
		goto ro
	}
	Fs = e + 224
	jC = dc
	rT = bd
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rT) < 65 {
		goto rw
	}
	Ft = 64
	base.MemoryCopy(m, Fs, jC, Ft)
	m.StepsLeft = b - 1
	Fn2011(m, Fs, Ft, at)
	a = m.M
	b = m.StepsLeft
	Fu = -64
	jC = jC - Fu
	rT = rT + Fu
	goto rx
ru:
	base.MemoryCopy(m, rV+Fy, Fx, jD)
	goto rv
qA:
	jF = 32
	au = e + 180
	jG = *(*int32)(unsafe.Add(a, uint32(au)+40))
	if jG != 0 {
		goto ry
	}
	de = g
	be = jF
rz:
	if 64 <= uint32(be) {
		goto rA
	}
	FF = de
	r1 = be
rB:
	if r1 != 0 {
		FG = FF
		jJ = r1
		goto bP
	}
rC:
	goto bD
ry:
	jH = e + 224
	Fz = 128 - jG
	if uint32(Fz) < uint32(jF) {
		goto rD
	}
	dd = jF
rE:
	if dd != 0 {
		goto rF
	}
rG:
	rY = dd + jG
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = rY
	if uint32(rY) < 65 {
		goto bQ
	}
	FA = rY & -64
	m.StepsLeft = b - 1
	Fn2011(m, jH, FA, au)
	a = m.M
	b = m.StepsLeft
	TR = *(*int32)(unsafe.Add(a, uint32(au)+40))
	rZ = TR & 63
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = rZ
	if rZ == 0 {
		goto bQ
	}
	base.MemoryCopy(m, jH, jH+FA, rZ)
bQ:
	de = g + dd
	be = jF - dd
	goto rz
rD:
	dd = Fz
	goto rE
rF:
	base.MemoryCopy(m, jH+jG, g, dd)
	goto rG
bP:
	r2 = e + 224
	FH = *(*int32)(unsafe.Add(a, uint32(au)+40))
	if jJ != 0 {
		goto rH
	}
rI:
	r3 = jJ + FH
	if uint32(r3) < 64 {
		r4 = r3
		goto bR
	}
	m.StepsLeft = b - 1
	Fn2011(m, r2, 64, au)
	a = m.M
	b = m.StepsLeft
	jK = r3 + -64
	if jK == 0 {
		r4 = jK
		goto bR
	}
	base.MemoryCopy(m, r2, e+288, jK)
	r4 = jK
bR:
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = r4
	goto rC
rJ:
	FG = jI
	jJ = be - (be-1)&-64
	goto bP
rA:
	if de&3 == 0 {
		FE = be & -64
		m.StepsLeft = b - 1
		Fn2011(m, de, FE, au)
		a = m.M
		b = m.StepsLeft
		FF = de + FE
		r1 = be & 63
		goto rB
	}
	FB = e + 224
	jI = de
	r0 = be
rK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r0) < 65 {
		goto rJ
	}
	FC = 64
	base.MemoryCopy(m, FB, jI, FC)
	m.StepsLeft = b - 1
	Fn2011(m, FB, FC, au)
	a = m.M
	b = m.StepsLeft
	FD = -64
	jI = jI - FD
	r0 = r0 + FD
	goto rK
rH:
	base.MemoryCopy(m, r2+FH, FG, jJ)
	goto rI
qB:
	jM = e + 224
	FI = 128 - jL
	if uint32(FI) < uint32(i) {
		goto rL
	}
	df = i
rM:
	if df != 0 {
		goto rN
	}
rO:
	r5 = df + jL
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = r5
	if uint32(r5) < 65 {
		goto bS
	}
	FJ = r5 & -64
	m.StepsLeft = b - 1
	Fn2011(m, jM, FJ, av)
	a = m.M
	b = m.StepsLeft
	TS = *(*int32)(unsafe.Add(a, uint32(av)+40))
	r6 = TS & 63
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = r6
	if r6 == 0 {
		goto bS
	}
	base.MemoryCopy(m, jM, jM+FJ, r6)
bS:
	dg = K + df
	bf = i - df
	goto qC
rL:
	df = FI
	goto rM
rN:
	base.MemoryCopy(m, jM+jL, K, df)
	goto rO
bC:
	r9 = e + 224
	FQ = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if jO != 0 {
		goto rP
	}
rQ:
	sa = jO + FQ
	if uint32(sa) < 64 {
		sb = sa
		goto bT
	}
	m.StepsLeft = b - 1
	Fn2011(m, r9, 64, av)
	a = m.M
	b = m.StepsLeft
	jP = sa + -64
	if jP == 0 {
		sb = jP
		goto bT
	}
	base.MemoryCopy(m, r9, e+288, jP)
	sb = jP
bT:
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = sb
	goto bD
rR:
	FP = jN
	jO = bf - (bf-1)&-64
	goto bC
qD:
	if dg&3 == 0 {
		FN = bf & -64
		m.StepsLeft = b - 1
		Fn2011(m, dg, FN, av)
		a = m.M
		b = m.StepsLeft
		FO = dg + FN
		r8 = bf & 63
		goto qE
	}
	FK = e + 224
	jN = dg
	r7 = bf
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r7) < 65 {
		goto rR
	}
	FL = 64
	base.MemoryCopy(m, FK, jN, FL)
	m.StepsLeft = b - 1
	Fn2011(m, FK, FL, av)
	a = m.M
	b = m.StepsLeft
	FM = -64
	jN = jN - FM
	r7 = r7 + FM
	goto rS
rP:
	base.MemoryCopy(m, r9+FQ, FP, jO)
	goto rQ
qF:
	FT = FS + 1
	*(*int32)(unsafe.Add(a, uint32(b7)+36)) = FT
	jR = FT
	goto qG
qH:
	jS = FU
	goto qI
qJ:
	base.MemoryCopy(m, sc+jQ, int32(9224128), FV)
	goto qK
qM:
	F3 = *(*int32)(unsafe.Add(a, uint32(b7+eG)))
	F4 = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eG))) = base.I32_rotr(F3&F4, int32(8)) | base.I32_rotr(F3, int32(24))&F4
	eG = eG + 4
	goto qL
ec:
	F7 = F6
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(e))) = 9223797
	F8 = 120
	m.StepsLeft = b - 1
	F9 = Fn864(m, se, F8, 8574327, e)
	a = m.M
	b = m.StepsLeft
	TU = m.ExcPending
	if TU != 0 {
		goto a
	}
	jT = F8 - F9
	Ga = se + F9
	goto ef
eg:
	sf = jT
	goto eh
ei:
	eH = sf
	goto ej
ek:
	Gd = Gc
	goto el
em:
	TW = 36
	*(*uint8)(unsafe.Add(a, uint32(sg))) = uint8(TW)
	Ge = 1
	Gf = sg + Ge
	Gg = sh - Ge
	goto en
ep:
	T0 = int32(*(*uint8)(unsafe.Add(a, uint32(si&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(T0)
	Gj = 1
	jU = jU + Gj
	si = int32(uint32(si) >> 6)
	jV = jV - Gj
	goto eo
er:
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(sj&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(jW))) = uint8(T4)
	Gm = 1
	jW = jW + Gm
	jX = jX - Gm
	sj = int32(uint32(sj) >> 6)
	goto eq
et:
	sn = 1
	T8 = int32(*(*uint8)(unsafe.Add(a, uint32(sl&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(T8)
	jY = jY + sn
	sk = sk - sn
	jZ = jZ - sn
	sl = int32(uint32(sl) >> 6)
	goto es
ev:
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(so&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(Uc)
	Gp = 1
	j0 = j0 + Gp
	j1 = j1 - Gp
	so = int32(uint32(so) >> 6)
	goto eu
ex:
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(sp&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(Ug)
	Gs = 1
	j2 = j2 + Gs
	j3 = j3 - Gs
	sp = int32(uint32(sp) >> 6)
	goto ew
ez:
	st = 1
	Uk = int32(*(*uint8)(unsafe.Add(a, uint32(sr&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(Uk)
	j4 = j4 + st
	sq = sq - st
	j5 = j5 - st
	sr = int32(uint32(sr) >> 6)
	goto ey
eB:
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(su&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(Uo)
	Gv = 1
	j6 = j6 + Gv
	j7 = j7 - Gv
	su = int32(uint32(su) >> 6)
	goto eA
eD:
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(sv&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(j8))) = uint8(Us)
	Gy = 1
	j8 = j8 + Gy
	j9 = j9 - Gy
	sv = int32(uint32(sv) >> 6)
	goto eC
eF:
	sz = 1
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(sx&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ka))) = uint8(Uw)
	ka = ka + sz
	sw = sw - sz
	kb = kb - sz
	sx = int32(uint32(sx) >> 6)
	goto eE
eH:
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(sA&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(UA)
	GB = 1
	kc = kc + GB
	kd = kd - GB
	sA = int32(uint32(sA) >> 6)
	goto eG
eJ:
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(sB&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ke))) = uint8(UC)
	GE = 1
	ke = ke + GE
	sB = int32(uint32(sB) >> 6)
	kf = kf - GE
	goto eI
eK:
	*(*int32)(unsafe.Add(a, _consts[1])) = 68
	sC = GF
	goto eL
eM:
	GI = GH + 1
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = GI
	kh = GI
	goto eN
eO:
	ki = GJ
	goto eP
eQ:
	base.MemoryCopy(m, sD+kg, int32(9224128), GK)
	goto eR
eT:
	GS = *(*int32)(unsafe.Add(a, uint32(bg+eI)))
	GT = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eI))) = base.I32_rotr(GS&GT, int32(8)) | base.I32_rotr(GS, int32(24))&GT
	eI = eI + 4
	goto eS
eU:
	base.MemoryFill(m, K, int32(0), i)
	goto eV
eW:
	base.MemoryFill(m, c4, int32(0), s)
	goto eX
eY:
	if i != 0 {
		goto rT
	}
rU:
	goto eZ
rT:
	base.MemoryFill(m, p5, int32(0), i)
	goto rU
e0:
	if s != 0 {
		goto rV
	}
rW:
	goto e1
rV:
	base.MemoryFill(m, p8, int32(0), s)
	goto rW
e2:
	m.StepsLeft = b - 1
	Fn4827(m, p6)
	a = m.M
	b = m.StepsLeft
	UE = m.ExcPending
	if UE != 0 {
		goto a
	}
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn4827(m, p9)
	a = m.M
	b = m.StepsLeft
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	goto e5
e6:
	base.MemoryFill(m, I, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4827(m, I)
	a = m.M
	b = m.StepsLeft
	UH = m.ExcPending
	if UH != 0 {
		goto a
	}
	A = p
	goto b
e7:
	di = 0
	goto fa
fb:
	base.MemoryCopy(m, G7, I, di)
	goto fc
cb:
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(z)+322)) = uint8(Ha)
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(Ha)+uint32(_consts[0]))))
	UY = *(*int32)(unsafe.Add(a, uint32(UX&1<<2)+uint32(_consts[84])))
	Hb = UY
	goto cc
ce:
	sM = 1
	Hh = He - sM
	if Hh != 0 {
		sK = sK + sM
		sL = sL + sM
		He = Hh
		goto cd
	}
	Hi = 0
	goto cf
ch:
	sP = 1
	Hm = Hj - sP
	if Hm != 0 {
		sN = sN + sP
		sO = sO + sP
		Hj = Hm
		goto cg
	}
	Hn = 0
	goto ci
ck:
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = 0
	sT = 0
	kp = sT
	dk = Hq
	sU = sT
	sV = sT
	sW = sS
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kp == 4 {
		sX = kn << 2
		Hz = *(*int32)(unsafe.Add(a, uint32(dj+8)))
		*(*int32)(unsafe.Add(a, uint32(Hp+sX))) = Hz
		U3 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[24])))
		*(*int32)(unsafe.Add(a, uint32(km+sX))) = Hz ^ U3
		Hq = dk
		kn = kn + 1
		ko = sU ^ sV | ko
		sS = sW
		goto cj
	}
	Hr = 8
	Hs = sV << (uint(Hr) % 32)
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = Hs
	U1 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	Ht = Hs | U1
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = Ht
	Hu = sU << (uint(Hr) % 32)
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = Hu
	Hv = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	Hw = Hu | Hv
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = Hw
	U2 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if U2 != 0 {
		goto rY
	}
	Hx = Ho
rZ:
	if kp != 0 {
		goto r0
	}
	Hy = 0
r1:
	kp = kp + 1
	dk = Hx
	sU = Hw
	sV = Ht
	sW = Hy | sW
	goto rX
rY:
	Hx = dk + 1
	goto rZ
r0:
	Hy = Hv & 128
	goto r1
cm:
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = 0
	s1 = 0
	ks = s1
	dm = HC
	s2 = s1
	s3 = s1
	s4 = s0
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ks == 4 {
		s5 = kq << 2
		HL = *(*int32)(unsafe.Add(a, uint32(dl+8)))
		*(*int32)(unsafe.Add(a, uint32(HB+s5))) = HL
		U8 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[24])))
		*(*int32)(unsafe.Add(a, uint32(z+s5))) = HL ^ U8
		HC = dm
		kq = kq + 1
		kr = s2 ^ s3 | kr
		s0 = s4
		goto cl
	}
	HD = 8
	HE = s3 << (uint(HD) % 32)
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = HE
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	HF = HE | U6
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = HF
	HG = s2 << (uint(HD) % 32)
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = HG
	HH = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	HI = HG | HH
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = HI
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if U7 != 0 {
		goto r3
	}
	HJ = HA
r4:
	if ks != 0 {
		goto r5
	}
	HK = 0
r6:
	ks = ks + 1
	dm = HJ
	s2 = HI
	s3 = HF
	s4 = HK | s4
	goto r2
r3:
	HJ = dm + 1
	goto r4
r5:
	HK = HH & 128
	goto r6
Q:
	Vb = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(Vb)
	Vc = 12330
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(Vc)
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Vd != 42 {
		goto bU
	}
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Ve != 48 {
		goto bU
	}
	Vf = 49
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(Vf)
bU:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	HY = 0
	goto ct
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = Hc
	goto Q
co:
	s8 = 1
	HR = HO - s8
	if HR != 0 {
		s6 = s6 + s8
		s7 = s7 + s8
		HO = HR
		goto cn
	}
	HS = 0
	goto cp
cr:
	tb = 1
	HW = HT - tb
	if HW != 0 {
		s9 = s9 + tb
		ta = ta + tb
		HT = HW
		goto cq
	}
	HX = 0
	goto cs
cu:
	if q&3 == 0 {
		dn = q
		goto p
	}
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Vg == 0 {
		goto r7
	}
	kt = q + 1
	if kt&3 == 0 {
		dn = kt
		goto p
	}
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	if Vh == 0 {
		eL = kt
		goto q
	}
	ku = q + 2
	if ku&3 == 0 {
		dn = ku
		goto p
	}
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	if Vi == 0 {
		eL = ku
		goto q
	}
	HZ = 3
	kv = q + HZ
	if kv&HZ == 0 {
		dn = kv
		goto p
	}
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	if Vj == 0 {
		eL = kv
		goto q
	}
	tc = q + 4
	if tc&3 != 0 {
		eL = tc
		goto q
	}
	dn = tc
p:
	H0 = dn - 5
	H1 = dn - 4
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H2 = 4
	H3 = H0 + H2
	td = H1 + H2
	H4 = *(*int32)(unsafe.Add(a, uint32(td)))
	H5 = -2139062144
	if (16843008-H4|H4)&H5 == H5 {
		H0 = H3
		H1 = td
		goto r8
	}
	H6 = H3
	te = td
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = 1
	H8 = H6 + H7
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(te))))
	if Vk != 0 {
		H6 = H8
		te = te + H7
		goto r9
	}
	eL = H8
q:
	do = eL - q
sa:
	m.StepsLeft = b - 1
	eM = Fn4873(m, do&-8+24)
	a = m.M
	b = m.StepsLeft
	Vl = m.ExcPending
	if Vl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eM))) = 94489280513
	H9 = eM + 16
	if do != 0 {
		goto sb
	}
sc:
	Vm = 0
	*(*uint8)(unsafe.Add(a, uint32(do+H9))) = uint8(Vm)
	Ia = eM
	goto cv
r7:
	do = 0
	goto sa
sb:
	base.MemoryCopy(m, H9, q, do)
	goto sc
b1:
	Vo = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(Vo)
	Vp = m.G0
	B = Vp - 800
	m.G0 = B
	tf = B + 32
	kw = p
sd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kw == 8 {
		goto se
	}
	Ie = 0
	tg = Ie
	dp = Ie
sf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp != 64 {
		goto sg
	}
	tf = tf - -64
	kw = kw + 1
	goto sd
se:
	th = B + 96
	ti = 11219984
	kx = p
sh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kx == 4 {
		goto si
	}
	tj = ti
	ky = 0
sj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ky == 64 {
		goto sk
	}
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(ky+(B+32+kx<<7)))))
	eN = 0
sl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != 64 {
		goto sm
	}
	tj = tj - -64
	ky = ky + 1
	goto sj
sg:
	If = 16
	Ig = 1
	Vq = int32(*(*uint8)(unsafe.Add(a, uint32(kw<<6+9222896+dp&32+tg&If+int32(uint32(dp)>>(uint(Ig)%32))&15))))
	*(*uint8)(unsafe.Add(a, uint32(tf+dp))) = uint8(Vq)
	tg = tg + If
	dp = dp + Ig
	goto sf
sk:
	th = th + 128
	ti = ti + 4096
	kx = kx + 1
	goto sh
si:
	ca = 0
sn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca != 64 {
		goto so
	}
	dq = 0
sp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 56 {
		goto sq
	}
	VH = 255
	*(*uint8)(unsafe.Add(a, uint32(B+672+dq))) = uint8(VH)
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(B+VI+735))) = uint8(dq)
	dq = dq + 1
	goto sp
sm:
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(th+eN))))
	Vt = Vr<<4 | Vs
	*(*uint8)(unsafe.Add(a, uint32(tj+eN))) = uint8(Vt)
	eN = eN + 1
	goto sl
so:
	Ih = 255
	*(*uint8)(unsafe.Add(a, uint32(B+736+ca))) = uint8(Ih)
	Vu = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[86]))))
	Ii = 1
	Ij = Vu - Ii
	*(*uint8)(unsafe.Add(a, uint32(B+544+ca))) = uint8(Ij)
	*(*uint8)(unsafe.Add(a, uint32(B+608+Ij&Ih))) = uint8(ca)
	ca = ca + Ii
	goto sn
sr:
	eX = 0
ss:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != 32 {
		goto st
	}
	tB = B
	kH = 0
su:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kH != 4 {
		goto sv
	}
	m.G0 = B + 800
	goto b2
sq:
	eO = 0
sw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eO != 48 {
		VG = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[87]))))
		*(*uint8)(unsafe.Add(a, uint32(B+VG+671))) = uint8(eO)
		eO = eO + 1
		goto sw
	}
	eP = p
	tk = B + 544
	tl = B + 608
	tm = B + 736
	tn = B + 672
sx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eP == 8 {
		goto sr
	}
	kz = eP << 10
	eQ = 0
sy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eQ == 256 {
		goto sz
	}
	az = 0
	kB = eQ << 2
	Ik = kz + 11244560 + kB
	*(*int32)(unsafe.Add(a, uint32(Ik))) = az
	Il = kB + (kz + 11236368)
	*(*int32)(unsafe.Add(a, uint32(Il))) = az
	Im = kB + (kz + 11252752)
	*(*int32)(unsafe.Add(a, uint32(Im))) = az
	In = kB + (kz + 11260944)
	*(*int32)(unsafe.Add(a, uint32(In))) = az
	kC = az
	kD = az
	dr = az
	kE = az
	kF = az
sA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr != 8 {
		goto sB
	}
	eQ = eQ + 1
	goto sy
sC:
	ds = 0
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds != 128 {
		goto sE
	}
	tA = 8
	eP = eP + 1
	tk = tk + tA
	tl = tl + tA
	tm = tm + tA
	tn = tn + 7
	goto sx
sz:
	kA = eP << 9
	goto sC
sB:
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[88]))))
	if eQ&Vv == 0 {
		tq = kC
		tr = kD
		ts = kE
		tt = kF
		goto bV
	}
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(dr+tl))))
	Ip = Io << 2
	if uint32(Io) <= 31 {
		goto sF
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(Ip+9222768-128)))
	Ir = kC | Vx
	*(*int32)(unsafe.Add(a, uint32(Ik))) = Ir
	to = Ir
	tp = kE
sG:
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(dr+tk))))
	It = Is << 2
	if uint32(Is) <= 31 {
		goto sH
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(It+9222768-128)))
	Iv = kF | Vz
	*(*int32)(unsafe.Add(a, uint32(In))) = Iv
	tq = to
	tr = kD
	ts = tp
	tt = Iv
bV:
	kC = tq
	kD = tr
	dr = dr + 1
	kE = ts
	kF = tt
	goto sA
sF:
	Vw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[89])))
	Iq = kE | Vw
	*(*int32)(unsafe.Add(a, uint32(Il))) = Iq
	to = kC
	tp = Iq
	goto sG
sH:
	Vy = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[89])))
	Iu = kD | Vy
	*(*int32)(unsafe.Add(a, uint32(Im))) = Iu
	tq = to
	tr = Iu
	ts = tp
	tt = kF
	goto bV
sI:
	ds = ds + 1
	goto sD
sE:
	eR = 0
	kG = ds << 2
	Iw = kA + 11273232 + kG
	*(*int32)(unsafe.Add(a, uint32(Iw))) = eR
	Ix = kG + (kA + 11269136)
	*(*int32)(unsafe.Add(a, uint32(Ix))) = eR
	tu = eR
	tv = eR
	eS = eR
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = eS + 1
	if eT != 8 {
		goto sJ
	}
	eU = 0
	ID = kG + (kA + 11281424)
	*(*int32)(unsafe.Add(a, uint32(ID))) = eU
	IE = kG + (kA + 11277328)
	*(*int32)(unsafe.Add(a, uint32(IE))) = eU
	tx = eU
	eV = eU
	ty = eU
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = eV + 1
	if eW == 8 {
		goto sI
	}
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[90]))))
	if ds&VD == 0 {
		eV = eW
		goto I
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(eW+tn-1))))
	if tz == 255 {
		eV = eW
		goto I
	}
	IF = tz << 2
	if uint32(tz) <= 23 {
		goto sK
	}
	VF = *(*int32)(unsafe.Add(a, uint32(IF+9222800-96)))
	IH = tx | VF
	*(*int32)(unsafe.Add(a, uint32(ID))) = IH
	II = IH
	IJ = ty
sL:
	tx = II
	eV = eW
	ty = IJ
	goto I
sJ:
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[90]))))
	if ds&VA == 0 {
		eS = eT
		goto H
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(eT+tm-1))))
	if tw == 255 {
		eS = eT
		goto H
	}
	Iy = tw << 2
	if uint32(tw) <= 27 {
		goto sM
	}
	VC = *(*int32)(unsafe.Add(a, uint32(Iy+9222784-112)))
	IA = tv | VC
	*(*int32)(unsafe.Add(a, uint32(Iw))) = IA
	IB = tu
	IC = IA
sN:
	tu = IB
	tv = IC
	eS = eT
	goto H
sM:
	VB = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[91])))
	Iz = tu | VB
	*(*int32)(unsafe.Add(a, uint32(Ix))) = Iz
	IB = Iz
	IC = tv
	goto sN
sK:
	VE = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[92])))
	IG = ty | VE
	*(*int32)(unsafe.Add(a, uint32(IE))) = IG
	II = tx
	IJ = IG
	goto sL
st:
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[93]))))
	IK = 1
	*(*uint8)(unsafe.Add(a, uint32(B+VJ-IK))) = uint8(eX)
	eX = eX + IK
	goto ss
sv:
	eY = 0
sO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 256 {
		tB = tB + 8
		kH = kH + 1
		goto su
	}
	tC = 0
	IL = kH<<10 + 11285520 + eY<<2
	*(*int32)(unsafe.Add(a, uint32(IL))) = tC
	tD = tC
	eZ = tC
sP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eZ == 8 {
		eY = eY + 1
		goto sO
	}
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[88]))))
	if eY&VK != 0 {
		goto sQ
	}
	IN = tD
sR:
	tD = IN
	eZ = eZ + 1
	goto sP
sQ:
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(tB+eZ))))
	VM = *(*int32)(unsafe.Add(a, uint32(VL<<2)+uint32(_consts[89])))
	IM = tD | VM
	*(*int32)(unsafe.Add(a, uint32(IL))) = IM
	IN = IM
	goto sR
b3:
	*(*int64)(unsafe.Add(a, uint32(t)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	goto b4
b6:
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	IP = 1
	VP = IO << (uint(IP) % 32)
	*(*uint8)(unsafe.Add(a, uint32(kJ+o))) = uint8(VP)
	kI = kI + base.B2i32(IO != 0)
	kJ = kJ + IP
	goto b5
sS:
	tG = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(bj == tG)|base.B2i32(bj == 10)|base.B2i32(bj == 58) != 0 {
		N = tG
		goto J
	}
	if bj == 95 {
		goto sT
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(dy == 0)|base.B2i32(dy == 10)|base.B2i32(dy == 58) != 0 {
		N = tG
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+276)) = uint8(bj)
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+277)) = uint8(XN)
	if 96 < uint32(dy) {
		goto sU
	}
	K5 = 11
sV:
	if base.I32_extend8_s(dy) <= 64 {
		goto sW
	}
	K6 = K5
sX:
	if 96 < uint32(bj) {
		goto sY
	}
	K7 = 11
sZ:
	if base.I32_extend8_s(bj) <= 64 {
		goto s0
	}
	K8 = K7
s1:
	k4 = (K6+dy)<<6&4032 | (K8+bj)&63
	dz = 25
	L = q + 410
s2:
	XO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if XO != k4 {
		goto s3
	}
s4:
	ub = 0
	Lb = dz >> 31
	XP = *(*int32)(unsafe.Add(a, _consts[94]))
	XQ = *(*int32)(unsafe.Add(a, _consts[95]))
	XR = *(*int32)(unsafe.Add(a, _consts[96]))
	XS = *(*int32)(unsafe.Add(a, _consts[97]))
	XT = *(*int32)(unsafe.Add(a, _consts[98]))
	XU = *(*int32)(unsafe.Add(a, _consts[99]))
	XV = *(*int32)(unsafe.Add(a, _consts[100]))
	XW = *(*int32)(unsafe.Add(a, _consts[101]))
	XX = *(*int32)(unsafe.Add(a, _consts[102]))
	XY = *(*int32)(unsafe.Add(a, _consts[103]))
	XZ = *(*int32)(unsafe.Add(a, _consts[104]))
	X0 = *(*int32)(unsafe.Add(a, _consts[105]))
	X1 = *(*int32)(unsafe.Add(a, _consts[106]))
	X2 = *(*int32)(unsafe.Add(a, _consts[107]))
	X3 = *(*int32)(unsafe.Add(a, _consts[108]))
	X4 = *(*int32)(unsafe.Add(a, _consts[109]))
	X5 = base.B2i32(ub < dz)
	if ub < dz {
		goto s5
	}
	Lc = 204
s6:
	if ub < dz {
		goto s7
	}
	Ld = 140
s8:
	X6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dA = XX | (XY | (XZ | (X0 | (X1 | (X2 | (X3 | X4))))))
	Le = t
	dB = XP | (XQ | (XR | (XS | (XT | (XU | (XV | XW))))))
	uc = dz ^ Lb - Lb
s9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uc != 0 {
		goto ta
	}
	Lq = 2
	bn = 1020
	Lr = dB << (uint(Lq) % 32) & bn
	Yh = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[110])))
	Ls = 6
	Lt = int32(uint32(dB)>>(uint(Ls)%32)) & bn
	Yi = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[111])))
	Lu = 14
	Lv = int32(uint32(dB)>>(uint(Lu)%32)) & bn
	Yj = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[112])))
	Lw = 22
	Lx = int32(uint32(dB)>>(uint(Lw)%32)) & bn
	Yk = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[113])))
	Ly = dA << (uint(Lq) % 32) & bn
	Yl = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[114])))
	Lz = int32(uint32(dA)>>(uint(Ls)%32)) & bn
	Ym = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[115])))
	LA = int32(uint32(dA)>>(uint(Lu)%32)) & bn
	Yn = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[116])))
	LB = int32(uint32(dA)>>(uint(Lw)%32)) & bn
	Yo = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Yh | (Yi | (Yj | (Yk | (Yl | (Ym | (Yn | Yo))))))
	Yp = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[118])))
	Yq = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[119])))
	Yr = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[120])))
	Ys = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[121])))
	Yt = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[122])))
	Yu = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[123])))
	Yv = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[124])))
	Yw = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Yp | (Yq | (Yr | (Ys | (Yt | (Yu | (Yv | Yw))))))
	Yx = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+11)) = uint8(Yx)
	dC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Yy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>26))+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Yy)
	aA = 63
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>8)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+3)) = uint8(Yz)
	YA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>14)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(YA)
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>20)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+1)) = uint8(YB)
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	LC = 2
	YC = int32(*(*uint8)(unsafe.Add(a, uint32(e3<<(uint(LC)%32)&60)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+10)) = uint8(YC)
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e3)>>4)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+9)) = uint8(YD)
	YE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e3)>>10)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(YE)
	LD = 16
	LE = dC<<(uint(LD)%32) | int32(uint32(e3)>>(uint(LD)%32))
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(LE&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+7)) = uint8(YF)
	YG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e3)>>22)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+6)) = uint8(YG)
	YH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>(uint(LC)%32))&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(YH)
	YI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(LE)>>12)&aA)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+5)) = uint8(YI)
	N = q + 408
J:
	m.G0 = o + 16
	if N == 0 {
		A = p
		goto b
	}
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if YJ == 42 {
		goto tb
	}
tc:
	if N&3 == 0 {
		dD = N
		goto r
	}
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if YL == 0 {
		goto td
	}
	k6 = N + 1
	if k6&3 == 0 {
		dD = k6
		goto r
	}
	YM = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	if YM == 0 {
		e4 = k6
		goto s
	}
	k7 = N + 2
	if k7&3 == 0 {
		dD = k7
		goto r
	}
	YN = int32(*(*uint8)(unsafe.Add(a, uint32(k7))))
	if YN == 0 {
		e4 = k7
		goto s
	}
	LF = 3
	k8 = N + LF
	if k8&LF == 0 {
		dD = k8
		goto r
	}
	YO = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	if YO == 0 {
		e4 = k8
		goto s
	}
	uj = N + 4
	if uj&3 != 0 {
		e4 = uj
		goto s
	}
	dD = uj
r:
	LG = dD - 5
	LH = dD - 4
te:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LI = 4
	LJ = LG + LI
	uk = LH + LI
	LK = *(*int32)(unsafe.Add(a, uint32(uk)))
	LL = -2139062144
	if (16843008-LK|LK)&LL == LL {
		LG = LJ
		LH = uk
		goto te
	}
	LM = LJ
	ul = uk
tf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LN = 1
	LO = LM + LN
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	if YP != 0 {
		LM = LO
		ul = ul + LN
		goto tf
	}
	e4 = LO
s:
	dE = e4 - N
tg:
	m.StepsLeft = b - 1
	e5 = Fn4873(m, dE&-8+24)
	a = m.M
	b = m.StepsLeft
	YQ = m.ExcPending
	if YQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e5))) = 94489280513
	LP = e5 + 16
	if dE != 0 {
		goto th
	}
ti:
	YR = 0
	*(*uint8)(unsafe.Add(a, uint32(dE+LP))) = uint8(YR)
	A = e5
	goto b
N:
	goto sS
K:
	N = 0
	goto J
sT:
	tI = l1 + 1
	tJ = 0
	tK = p
	tH = tI
	kQ = tJ
	kR = tK
tj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kQ != 24 {
		goto tk
	}
	if kR == 0 {
		goto K
	}
	Jy = 0
	tN = l1 + 5
	tO = Jy
	tQ = Jy
	tM = tN
	kS = tO
	tP = tQ
tl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kS != 24 {
		goto tm
	}
	tS = kI
tn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wr = int32(*(*uint8)(unsafe.Add(a, uint32(tS))))
	if Wr != 0 {
		goto to
	}
	Xc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(t)+284)) = uint8(Xc)
	Zh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(t)+276)) = Zh
	Xd = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+285)) = uint8(Xd)
	k4 = tP
	dz = kR
	L = q + 417
	goto s2
tk:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(tH))))
	if 96 < uint32(tL) {
		goto tp
	}
	Ju = 11
tq:
	Jv = base.I32_extend8_s(tL)
	if Jv <= 64 {
		goto tr
	}
	Jw = Ju
ts:
	Jx = (Jw + tL) & 63
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(Jx)+uint32(_consts[126]))))
	if Wp != Jv {
		goto K
	}
	tI = tH + 1
	tJ = kQ + 6
	tK = int32(int64(Jx<<(uint(kQ)%32)) | int64(kR))
	tH = tI
	kQ = tJ
	kR = tK
	goto tj
tp:
	Ju = 5
	goto tq
tr:
	Jw = 18
	goto ts
tm:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(tM))))
	if 96 < uint32(tR) {
		goto tt
	}
	Jz = 11
tu:
	JA = base.I32_extend8_s(tR)
	if JA <= 64 {
		goto tv
	}
	JB = Jz
tw:
	JC = (JB + tR) & 63
	Wq = int32(*(*uint8)(unsafe.Add(a, uint32(JC)+uint32(_consts[126]))))
	if Wq != JA {
		goto K
	}
	tN = tM + 1
	tO = kS + 6
	tQ = int32(int64(JC<<(uint(kS)%32)) | int64(tP))
	tM = tN
	kS = tO
	tP = tQ
	goto tl
tt:
	Jz = 5
	goto tu
tv:
	JB = 18
	goto tw
bW:
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	Kt = 8
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	Kv = 16
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	Kx = 24
	t5 = Kr | (Ks<<(uint(Kt)%32) | Ku<<(uint(Kv)%32) | Kw<<(uint(Kx)%32))
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	t6 = Ky | (Kz<<(uint(Kt)%32) | KA<<(uint(Kv)%32) | KB<<(uint(Kx)%32))
	if t5|t6 == 0 {
		goto bX
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if t6 != Xe {
		goto bX
	}
	Xf = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if t5 == Xf {
		goto bY
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(t)+272)) = t5
	*(*int32)(unsafe.Add(a, uint32(t)+268)) = t6
	bl = 1
	bm = 508
	KC = Kr << (uint(bl) % 32) & bm
	Xg = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[33])))
	KD = Ks << (uint(bl) % 32) & bm
	Xh = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[34])))
	KE = Ku << (uint(bl) % 32) & bm
	Xi = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[35])))
	KF = Kw << (uint(bl) % 32) & bm
	Xj = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[36])))
	KG = Ky << (uint(bl) % 32) & bm
	Xk = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[37])))
	KH = Kz << (uint(bl) % 32) & bm
	Xl = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[38])))
	KI = KA << (uint(bl) % 32) & bm
	Xm = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[39])))
	KJ = KB << (uint(bl) % 32) & bm
	Xn = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[40])))
	KK = Xg | (Xh | (Xi | (Xj | (Xk | (Xl | (Xm | Xn))))))
	Xo = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[41])))
	Xp = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[42])))
	Xq = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[43])))
	Xr = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[44])))
	Xs = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[45])))
	Xt = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[46])))
	Xu = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[47])))
	Xv = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[48])))
	KL = Xo | (Xp | (Xq | (Xr | (Xs | (Xt | (Xu | Xv))))))
	kY = -16
	kZ = q + 208
	k0 = q + 396
	KM = 0
tx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kY == 0 {
		goto bY
	}
	KN = -64
	Xw = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+uint32(_consts[49]))))
	k1 = KM + Xw
	KO = 28 - k1
	k2 = int32(int64(int32(uint32(KL)>>(uint(KO)%32))) | int64(KL<<(uint(k1)%32)))
	KP = 12
	dx = 508
	KQ = int32(uint32(k2)>>(uint(KP)%32)) & dx
	Xx = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[50])))
	KR = 19
	KS = int32(uint32(k2)>>(uint(KR)%32)) & dx
	Xy = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[51])))
	KT = 5
	KU = int32(uint32(k2)>>(uint(KT)%32)) & dx
	Xz = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[52])))
	KV = 127
	KW = 2
	KX = k2 & KV << (uint(KW) % 32)
	XA = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[53])))
	k3 = int32(int64(KK<<(uint(k1)%32)) | int64(int32(uint32(KK)>>(uint(KO)%32))))
	KY = int32(uint32(k3)>>(uint(KR)%32)) & dx
	XB = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[54])))
	KZ = int32(uint32(k3)>>(uint(KP)%32)) & dx
	XC = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[55])))
	K0 = int32(uint32(k3)>>(uint(KT)%32)) & dx
	XD = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[56])))
	K1 = k3 & KV << (uint(KW) % 32)
	XE = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[57])))
	K2 = Xx | Xy | Xz | XA | XB | XC | XD | XE
	*(*int32)(unsafe.Add(a, uint32(kZ+KN))) = K2
	*(*int32)(unsafe.Add(a, uint32(k0+KN))) = K2
	XF = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[58])))
	XG = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[59])))
	XH = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[60])))
	XI = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[61])))
	XJ = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[62])))
	XK = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[63])))
	XL = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[64])))
	XM = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[65])))
	K3 = XF | (XG | (XH | (XI | (XJ | (XK | (XL | XM))))))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = K3
	*(*int32)(unsafe.Add(a, uint32(k0))) = K3
	K4 = 4
	kY = kY + 1
	kZ = kZ + K4
	k0 = k0 - K4
	KM = k1
	goto tx
to:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cb
	Ws = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Ws != cb {
		goto ty
	}
tz:
	JF = *(*int32)(unsafe.Add(a, uint32(o)))
	kT = 16711935
	tX = 8
	JG = 24
	kU = base.I32_rotr(JF&kT, tX) | base.I32_rotr(JF, JG)&kT
	JH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kV = base.I32_rotr(JH&kT, tX) | base.I32_rotr(JH, JG)&kT
	JI = 255
	JJ = 2
	JK = kV & JI << (uint(JJ) % 32)
	Wt = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[94])))
	JL = 6
	du = 1020
	JM = int32(uint32(kV)>>(uint(JL)%32)) & du
	Wu = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[95])))
	JN = 14
	JO = int32(uint32(kV)>>(uint(JN)%32)) & du
	Wv = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[96])))
	JP = 22
	JQ = int32(uint32(kV)>>(uint(JP)%32)) & du
	Ww = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[97])))
	JR = kU & JI << (uint(JJ) % 32)
	Wx = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[98])))
	JS = int32(uint32(kU)>>(uint(JL)%32)) & du
	Wy = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[99])))
	JT = int32(uint32(kU)>>(uint(JN)%32)) & du
	Wz = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[100])))
	JU = int32(uint32(kU)>>(uint(JP)%32)) & du
	WA = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[101])))
	WB = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[102])))
	WC = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[103])))
	WD = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[104])))
	WE = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[105])))
	WF = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[106])))
	WG = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[107])))
	WH = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[108])))
	WI = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[109])))
	WJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = WB | (WC | (WD | (WE | (WF | (WG | (WH | WI))))))
	JV = t
	dw = Wt | (Wu | (Wv | (Ww | (Wx | (Wy | (Wz | WA))))))
	tY = 1
tA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tY != 0 {
		goto tB
	}
	J7 = 2
	bk = 1020
	J8 = dw << (uint(J7) % 32) & bk
	WU = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[110])))
	J9 = 6
	Ka = int32(uint32(dw)>>(uint(J9)%32)) & bk
	WV = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[111])))
	Kb = 14
	Kc = int32(uint32(dw)>>(uint(Kb)%32)) & bk
	WW = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[112])))
	Kd = 22
	Ke = int32(uint32(dw)>>(uint(Kd)%32)) & bk
	WX = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[113])))
	Kf = dv << (uint(J7) % 32) & bk
	WY = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[114])))
	Kg = int32(uint32(dv)>>(uint(J9)%32)) & bk
	WZ = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[115])))
	Kh = int32(uint32(dv)>>(uint(Kb)%32)) & bk
	W0 = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[116])))
	Ki = int32(uint32(dv)>>(uint(Kd)%32)) & bk
	W1 = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = WU | (WV | (WW | (WX | (WY | (WZ | (W0 | W1))))))
	W2 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[118])))
	W3 = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[119])))
	W4 = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[120])))
	W5 = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[121])))
	W6 = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[122])))
	W7 = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[123])))
	W8 = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[124])))
	W9 = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(o+tX))) = W2 | (W3 | (W4 | (W5 | (W6 | (W7 | (W8 | W9))))))
	Kj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	kX = 16711935
	Kk = 8
	Kl = 24
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotr(Kj&kX, Kk) | base.I32_rotr(Kj, Kl)&kX
	Km = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = base.I32_rotr(Km&kX, Kk) | base.I32_rotr(Km, Kl)&kX
	e1 = cb
tC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kn = tS + e1
	if 7 < uint32(e1) {
		goto bW
	}
	Ko = int32(*(*uint8)(unsafe.Add(a, uint32(Kn))))
	if Ko == 0 {
		goto bW
	}
	Kp = e1 + o
	Xa = int32(*(*uint8)(unsafe.Add(a, uint32(Kp))))
	Kq = 1
	Xb = Xa ^ Ko<<(uint(Kq)%32)
	*(*uint8)(unsafe.Add(a, uint32(Kp))) = uint8(Xb)
	e1 = e1 + Kq
	goto tC
ty:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cb
	tT = 8388608
	tU = 24
	tV = 1
	tW = cb
tD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tU == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = tW
		goto tz
	}
	if cb&tV != 0 {
		goto tE
	}
	JD = 0
tF:
	JE = 1
	tT = int32(uint32(tT) >> (uint(JE) % 32))
	tU = tU - 1
	tV = tV << (uint(JE) % 32)
	tW = JD | tW
	goto tD
tE:
	JD = tT
	goto tF
tB:
	t0 = dv
	t1 = 0
	t3 = JV
	t4 = dw
	tZ = t0
	e0 = t1
	t2 = t3
	Q = t4
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e0 != 64 {
		JW = 4032
		JX = 16515072
		JY = 258048
		JZ = int32(uint32(Q)>>15)&63 | (int32(uint32(Q)>>13)&JW | (base.I32_rotl(Q, int32(23))&JX | int32(uint32(Q)>>11)&JY))
		WK = *(*int32)(unsafe.Add(a, uint32(e0+(q+144))))
		J0 = Q<<1&62 | (Q<<3&JW | (Q<<7&JX | (Q<<5&JY | int32(uint32(Q)>>31))))
		J1 = (JZ ^ J0) & WJ
		J2 = JZ ^ WK ^ J1
		J3 = 4095
		WL = int32(*(*uint8)(unsafe.Add(a, uint32(J2&J3)+uint32(_consts[127]))))
		kW = 2
		WM = *(*int32)(unsafe.Add(a, uint32(WL<<(uint(kW)%32))+uint32(_consts[128])))
		J4 = 12
		WN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J2)>>(uint(J4)%32)))+uint32(_consts[129]))))
		WO = *(*int32)(unsafe.Add(a, uint32(WN<<(uint(kW)%32))+uint32(_consts[130])))
		WP = *(*int32)(unsafe.Add(a, uint32(e0+(q+208))))
		J5 = J0 ^ WP ^ J1
		WQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J5)>>(uint(J4)%32)))+uint32(_consts[131]))))
		WR = *(*int32)(unsafe.Add(a, uint32(WQ<<(uint(kW)%32))+uint32(_consts[132])))
		WS = int32(*(*uint8)(unsafe.Add(a, uint32(J5&J3)+uint32(_consts[133]))))
		WT = *(*int32)(unsafe.Add(a, uint32(WS<<(uint(kW)%32))+uint32(_consts[134])))
		J6 = tZ ^ (WM | WO | WR | WT)
		t0 = Q
		t1 = e0 + 4
		t3 = J6
		t4 = J6
		tZ = t0
		e0 = t1
		t2 = t3
		Q = t4
		goto tG
	}
	dv = t2
	JV = t2
	dw = tZ
	tY = tY - 1
	goto tA
tH:
	tS = Kn
	goto tn
bY:
	goto tH
sU:
	K5 = 5
	goto sV
sW:
	K6 = 18
	goto sX
sY:
	K7 = 5
	goto sZ
s0:
	K8 = 18
	goto s1
s3:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k4
	t7 = 8388608
	t8 = 24
	t9 = 1
	ua = 0
tI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = ua
		goto s4
	}
	if k4&t9 != 0 {
		goto tJ
	}
	K9 = 0
tK:
	La = 1
	t7 = int32(uint32(t7) >> (uint(La) % 32))
	t8 = t8 - 1
	t9 = t9 << (uint(La) % 32)
	ua = K9 | ua
	goto tI
tJ:
	K9 = t7
	goto tK
s5:
	Lc = 76
	goto s6
s7:
	Ld = 12
	goto s8
ta:
	ue = dA
	uf = 0
	uh = Le
	ui = dB
	ud = ue
	e2 = uf
	ug = uh
	R = ui
tL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 != 64 {
		Lf = 4032
		Lg = 16515072
		Lh = 258048
		Li = int32(uint32(R)>>15)&63 | (int32(uint32(R)>>13)&Lf | (base.I32_rotl(R, int32(23))&Lg | int32(uint32(R)>>11)&Lh))
		X7 = *(*int32)(unsafe.Add(a, uint32(e2+(t+Ld))))
		Lj = R<<1&62 | (R<<3&Lf | (R<<7&Lg | (R<<5&Lh | int32(uint32(R)>>31))))
		Lk = (Li ^ Lj) & X6
		Ll = Li ^ X7 ^ Lk
		Lm = 4095
		X8 = int32(*(*uint8)(unsafe.Add(a, uint32(Ll&Lm)+uint32(_consts[127]))))
		k5 = 2
		X9 = *(*int32)(unsafe.Add(a, uint32(X8<<(uint(k5)%32))+uint32(_consts[128])))
		Ln = 12
		Ya = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ll)>>(uint(Ln)%32)))+uint32(_consts[129]))))
		Yb = *(*int32)(unsafe.Add(a, uint32(Ya<<(uint(k5)%32))+uint32(_consts[130])))
		Yc = *(*int32)(unsafe.Add(a, uint32(e2+(t+Lc))))
		Lo = Lj ^ Yc ^ Lk
		Yd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Lo)>>(uint(Ln)%32)))+uint32(_consts[131]))))
		Ye = *(*int32)(unsafe.Add(a, uint32(Yd<<(uint(k5)%32))+uint32(_consts[132])))
		Yf = int32(*(*uint8)(unsafe.Add(a, uint32(Lo&Lm)+uint32(_consts[133]))))
		Yg = *(*int32)(unsafe.Add(a, uint32(Yf<<(uint(k5)%32))+uint32(_consts[134])))
		Lp = ud ^ (X9 | Yb | Ye | Yg)
		ue = R
		uf = e2 + 4
		uh = Lp
		ui = Lp
		ud = ue
		e2 = uf
		ug = uh
		R = ui
		goto tL
	}
	dA = ug
	Le = ug
	dB = ud
	uc = uc - 1
	goto s9
tb:
	YK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if YK == 48 {
		A = p
		goto b
	}
	goto tc
td:
	dE = 0
	goto tg
th:
	base.MemoryCopy(m, LP, N, dE)
	goto ti
}
func Fn2671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, sO, c, sP, aO, dE, in, sQ, aP, io, ip, iq, sR, ir, bY, dF int32
	var dG, is, sS, dH, sT, it, iu, iv, sU, dI, iw, sV, sW, bZ, sX, b0 int32
	var sY, ix, b1, sZ, dJ, ak, iy, iz, iA, iB, dK, iC, iD, iE, dL, iF int32
	var iG, s0, aQ, iH, d, s1, dM, iI, iJ, iK, dN, dO, dP, dQ, s2, s3 int32
	var iL, iM, dR, iN, s4, iO, iP, iQ, iR, dS, dT, dU, dV, s5, s6, iS int32
	var iT, dW, s7, iU, iV, s8, s9, iW, ta, tb, tc, b2, td, al, te, tf int32
	var tg, th, iX, ti, tj, tk, iY, tl, iZ, tm, dX, i0, i1, tn, to, i2 int32
	var tp, tq, tr, dY, ts, tt, aR, i3, tu, i4, i5, dZ, d0, d1, d2, tv int32
	var tw, i6, i7, d3, i8, tx, b3, ty, F, tz, i9, ja, tA, tB, jb, tC int32
	var tD, tE, b4, tF, R, tG, tH, d4, tI, jc, jd, je, tJ, u, aS, aT int32
	var jf, jg, tK, jh, ji, jj, tL, jk, tM, tN, jl, tO, jm, tP, d5, d6 int32
	var d7, d8, G, b5, b6, b7, tQ, jn, jo, tR, tS, jp, tT, tU, tV, aU int32
	var jq, jr, js, jt, ju, tW, tX, tY, jv, tZ, jw, S, jx, b8, j, am int32
	var t0, jy, jz, H, t1, t2, t3, jA, t4, b9, t5, t6, jB, t7, jC, t8 int32
	var jD, t9, ua, ub, jE, jF, jG, uc, ud, jH, ue, uf, ug, jI, ca, uh int32
	var ui, jJ, jK, uj, jL, jM, uk, ul, d9, ea, jN, eb, um, ec, un, uo int32
	var jO, up, jP, jQ, cb, jR, jS, ed, cc, uq, ur, us, jT, ut, jU, jV int32
	var jW, jX, cd, uu, uv, uw, ux, jY, uy, ee, uz, jZ, ef, j0, ce, j1 int32
	var j2, uA, j3, j4, cf, j5, aV, uB, uC, uD, j6, uE, j7, j8, j9, eg int32
	var uF, uG, uH, ka, uI, kb, eh, kc, uJ, kd, ke, uK, uL, kf, uM, uN int32
	var uO, aW, uP, ei, uQ, uR, uS, ej, cg, uT, uU, uV, uW, kg, uX, uY int32
	var uZ, ek, kh, el, u0, em, u1, u2, ki, u3, kj, kk, en, u4, kl, u5 int32
	var u6, km, u7, kn, u8, ko, u9, eo, va, vb, vc, kp, aX, T, vd, ve int32
	var kq, vf, vg, vh, kr, ks, vi, kt, vj, vk, vl, vm, ku, vn, vo, vp int32
	var kv, vq, f, kw, kx, ky, kz, vr, vs, v, kA, vt, vu, aY, vv, kB int32
	var kC, vw, vx, kD, vy, vz, vA, aZ, vB, vC, vD, vE, w, kE, kF, vF int32
	var vG, kG, vH, vI, vJ, ch, vK, ci, an, ep, eq, kH, kI, kJ, er, kK int32
	var kL, vL, es, kM, et, vM, eu, vN, vO, kN, vP, ev, kO, kP, kQ, kR int32
	var cj, vQ, vR, vS, vT, kS, vU, Z, ew, kT, ex, vV, ey, vW, vX, kU int32
	var vY, kV, kW, kX, ez, aa, ck, vZ, cl, v0, cm, v1, kY, cn, v2, eA int32
	var ao, kZ, k0, k1, k2, eB, k3, k4, k5, eC, k6, k7, v3, a0, co, cp int32
	var v4, v5, v6, k8, v7, k9, la, eD, cq, cr, v8, v9, wa, lb, wb, lc int32
	var ld, le, cs, wc, wd, we, wf, lf, wg, ct, eE, wh, ap, wi, wj, wk int32
	var wl, lg, wm, lh, li, eF, cu, wn, wo, wp, lj, wq, lk, ll, lm, cv int32
	var ln, lo, lp, lq, wr, ws, lr, wt, wu, wv, a1, a2, ls, eG, ww, eH int32
	var wx, wy, lt, wz, lu, lv, lw, lx, wA, wB, wC, wD, wE, wF, eI, ly int32
	var eJ, wG, eK, wH, wI, lz, wJ, lA, lB, lC, wK, wL, eL, lD, eM, wM int32
	var eN, wN, wO, lE, wP, eO, lF, lG, eP, lH, wQ, lI, lJ, wR, wS, lK int32
	var wT, wU, wV, a3, lL, wW, eQ, wX, wY, wZ, cw, eR, U, w0, lM, cx int32
	var lN, eS, w1, eT, w2, w3, lO, w4, cy, lP, lQ, lR, lS, eU, w5, w6 int32
	var w7, lT, w8, lU, lV, w9, lW, lX, eV, xa, lY, cz, xb, a4, xc, xd int32
	var lZ, xe, l8, xf, xg, xh, i, l9, ma, eW, p, xi, xj, aq, a5, xk int32
	var mb, xl, mc, xm, ar, a6, xn, md, xo, eX, r, e, a7, xp, xq, me int32
	var mf, x, xr, xs, eY, eZ, mg, a8, e0, a9, mh, xt, as, xu, cA, e1 int32
	var xv, xw, mi, mj, y, xx, xy, e2, e3, mk, ba, e4, bb, ml, xz, at int32
	var xA, cB, e5, xB, xC, mm, mn, z, xD, xE, e6, e7, mo, bc, e8, bd int32
	var mp, xF, au, xG, cC, e9, xH, xI, mq, mr, A, xJ, xK, fa, fb, ms int32
	var be, fc, bf, mt, xL, av, xM, cD, fd, xN, xO, mu, mv, B, xP, xQ int32
	var fe, ff, mw, bg, fg, bh, mx, xR, aw, xS, cE, fh, xT, xU, xV, xW int32
	var I, my, ax, mz, xX, xY, fi, mA, ay, mB, xZ, x0, mC, fj, mD, az int32
	var mE, x1, x2, mF, fk, mG, aA, mH, x3, x4, mI, fl, mJ, aB, mK, x5 int32
	var x6, mL, fm, mM, aC, mN, x7, x8, mO, fn, mP, aD, mQ, x9, ya, mR int32
	var V, aE, yb, mS, bi, cF, mT, mU, cG, fo, fp, mV, C, fq, mW, mX int32
	var mY, mZ, yc, yd, cH, ye, cI, yf, m0, cJ, yg, fr, aF, m1, m2, m3 int32
	var m4, fs, m5, m6, m7, ft, m8, m9, yh, bj, na, nb, fu, fv, nc, yi int32
	var yj, yk, s, J, D, yl, ym, nd, yn, ne, ab, ac, yo, yp, fw, yq int32
	var cK, fx, nf, fy, yr, fz, ys, yt, ng, yu, nh, ni, nj, nk, yv, yw int32
	var fA, yx, fB, yy, fC, yz, yA, yB, nl, fD, yC, nm, nn, fE, yD, cL int32
	var fF, no, fG, yE, fH, yF, yG, np, yH, nq, nr, ns, nt, yI, yJ, nu int32
	var fI, yK, fJ, t, K, yL, yM, yN, bk, yO, yP, ad, yQ, nv, nw, nx int32
	var ny, yR, yS, yT, fK, fL, fM, yU, cM, yV, bl, yW, fN, nz, fO, nA int32
	var fP, yX, yY, nB, yZ, y0, cN, nC, nD, cO, fQ, fR, bm, y1, y2, nE int32
	var y3, nF, nG, nH, nI, fS, y4, y5, y6, nJ, y7, nK, nL, y8, y9, za int32
	var bn, zb, zc, nM, zd, n, q, ze, fT, nN, fU, zf, fV, zg, zh, nO int32
	var zi, nP, nQ, nR, nS, zj, zk, zl, zm, zn, fW, nT, fX, zo, fY, zp int32
	var zq, nU, zr, nV, nW, nX, zs, zt, fZ, nY, f0, zu, f1, zv, zw, nZ int32
	var zx, cP, n0, n1, n2, zy, zz, n3, n4, f2, cQ, zA, zB, zC, n5, zD int32
	var n6, n7, n8, bo, cR, cS, zE, zF, zG, zH, n9, zI, f3, zJ, oa, cT int32
	var f4, ob, oc, od, zK, oe, of, cU, og, f5, zL, zM, zN, oh, zO, oi int32
	var oj, ok, bp, ol, f6, zP, zQ, zR, om, zS, on, oo, zT, zU, f7, op int32
	var f8, zV, f9, zW, zX, oq, zY, ga, or, os, gb, zZ, ot, ou, z0, z1 int32
	var ov, z2, z3, z4, cV, z5, ow, gc, z6, gd, ox, ge, z7, gf, z8, z9 int32
	var oy, Aa, gg, oz, oA, oB, Ab, Ac, gh, oC, gi, Ad, gj, Ae, Af, oD int32
	var Ag, oE, oF, oG, Ah, Ai, oH, gk, oI, oJ, Aj, Ak, oK, Al, Am, An int32
	var bq, Ao, Ap, Aq, gl, oL, gm, Ar, gn, As, At, oM, Au, oN, oO, br int32
	var oP, oQ, Av, Aw, cW, gp, oR, oS, oT, Ax, oU, oV, cX, oW, bs, Ay int32
	var Az, AA, oX, AB, oY, oZ, o0, gq, AC, AD, AE, o1, AF, o2, o3, AG int32
	var o4, AH, cY, o5, AI, cZ, AJ, c0, AK, o6, c1, AL, gr, aG, o7, o8 int32
	var o9, pa, gs, pb, pc, pd, gt, pe, pf, AM, bt, bu, pg, gu, AN, gv int32
	var AO, AP, ph, AQ, c2, pi, pj, pk, gw, AR, AS, AT, pl, AU, pm, pn int32
	var AV, AW, AX, gx, po, pp, pq, AY, AZ, pr, A0, A1, A2, aH, A3, A4 int32
	var A5, ps, c3, pt, gy, A6, gz, A7, A8, pu, A9, pv, pw, bv, px, py int32
	var Ba, Bb, c4, gA, pz, pA, pB, Bc, pC, pD, c5, pE, bw, Bd, Be, Bf int32
	var pF, Bg, pG, pH, pI, gB, Bh, Bi, Bj, pJ, Bk, pK, pL, Bl, pM, bx int32
	var pN, gC, Bm, gD, Bn, Bo, pO, Bp, pP, pQ, gE, pR, Bq, Br, c6, pS int32
	var gF, Bs, gG, Bt, Bu, pT, Bv, pU, c7, pV, Bw, pW, pX, gH, c8, Bx int32
	var By, Bz, pY, BA, pZ, p0, p1, gI, p2, gJ, BB, gK, BC, BD, p3, BE int32
	var p4, p5, p6, BF, c9, p7, BG, BH, BI, BJ, BK, L, BL, BM, p8, BN int32
	var BO, gL, BP, gM, da, gN, p9, qa, qb, BQ, qc, qd, qe, qf, qg, gO int32
	var qh, qi, qj, qk, BR, ql, gP, qm, db, qn, qo, BS, BT, qp, BU, BV int32
	var BW, gQ, BX, BY, gR, gS, BZ, B0, qq, B1, B2, qr, qs, qt, gT, by int32
	var gU, bz, gV, qu, B3, B4, gW, qv, qw, qx, gX, gY, B5, B6, B7, B8 int32
	var gZ, g0, dc, g1, qy, qz, qA, B9, qB, qC, qD, qE, qF, g2, qG, qH int32
	var qI, qJ, Ca, qK, g3, qL, bA, qM, dd, Cb, qN, g4, Cc, Cd, qO, Ce int32
	var Cf, qP, Cg, g5, g6, bB, de, qQ, Ch, g7, Ci, qR, g8, Cj, Ck, Cl int32
	var Cm, W, bC, Cn, qS, Co, Cp, Cq, Cr, bD, Cs, Ct, Cu, qT, k, Cv int32
	var g9, Cw, Cx, Cy, qU, Cz, CA, CB, CC, CD, qV, CE, ae, df, bE, qW int32
	var dg, CF, dh, ha, qX, hb, CG, hc, CH, CI, qY, CJ, qZ, q0, q1, CK int32
	var N, CL, q2, CM, CN, CO, CP, CQ, q3, q4, CR, di, CS, CT, CU, q5 int32
	var CV, l, q6, q7, q8, hd, bF, he, bG, hf, q9, CW, CX, hg, ra, rb int32
	var rc, hh, hi, CY, CZ, C0, rd, re, hj, bH, hk, bI, hl, rf, C1, C2 int32
	var hm, rg, rh, ri, hn, ho, C3, C4, C5, rj, rk, hp, bJ, hq, bK, hr int32
	var rl, C6, C7, hs, rm, rn, ro, ht, hu, C8, C9, Da, rp, rq, hv, bL int32
	var hw, bM, hx, rr, Db, Dc, hy, rs, rt, ru, hz, hA, Dd, De, Df, Dg int32
	var rv, bN, Dh, hB, rw, Di, Dj, Dk, Dl, Dm, Dn, hC, Do, Dp, Dq, rx int32
	var Dr, Ds, Dt, Du, Dv, ry, Dw, dj, dk, dl, Dx, Dy, Dz, rz, DA, DB int32
	var DC, DD, DE, E, O, DF, dm, DG, dn, DH, rA, do, DI, hD, aI, rB int32
	var rC, rD, rE, hE, rF, rG, rH, hF, rI, rJ, DJ, bO, rK, P, DK, DL int32
	var DM, hG, hH, aJ, DN, rL, rM, rN, hI, hJ, hK, hL, DO, DP, rO, rP int32
	var hM, hN, hO, aK, DQ, rQ, rR, rS, hP, hQ, hR, hS, DR, DS, rT, rU int32
	var hT, rV, hU, rW, rX, rY, Q, DT, bP, rZ, r0, hV, bQ, hW, bR, hX int32
	var r1, DU, DV, hY, r2, r3, r4, hZ, h0, DW, DX, DY, r5, r6, h1, bS int32
	var h2, bT, h3, r7, DZ, D0, h4, r8, r9, sa, h5, h6, D1, D2, D3, D4 int32
	var D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, sb, h7, sc, Ee, Ef, Eg, Eh int32
	var h8, h9, Ei, Ej, sd, Ek, El, se, Em, X, g, af, ag, ah, bU, En int32
	var Eo, sf, Ep, bV, Eq, Er, sg, Es, Et, sh, Eu, Ev, ia, Ew, si, Ex int32
	var sj, sk, Ey, sl, sm, Ez, EA, dp, EB, EC, ED, EE, bW, ib, sn, so int32
	var sp, ic, dq, sq, sr, id, dr, ss, st, su, ie, ds, sv, Y, ai, bX int32
	var aj, EF, dt, ig, du, ih, sw, ii, sx, sy, ij, dv, dw, dx, aL, aM int32
	var aN, dy, sz, dz, sA, ik, sB, sC, sD, dA, dB, EG, EH, sE, EI, sF int32
	var sG, dC, EJ, EK, il, sH, EL, EM, EN, im, sI, EO, o int32
	var sJ, EP, EQ, sK, sL, ER, sM, ES, ET, EU, EV, EW, EX, EY, EZ, E0 int64
	var E1, E2 int64
	var E3, E4, dD, E5, E6, sN float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t2, un, ur, uv, uC, uG, uY, u1, vb, vo, vN, vR, vW, v5, v9, wd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wj, wo, wx, wH, wN, w2, w6, ys, yz, yF, yX, y1, y5, zg, zp, zv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zB, zF, zM, zQ, zW, z8, Ae, As, Az, AD, AO, AS, A7, Be, Bi, Bn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bt, By, BC, BG, Cq, CC, CH, CM, CT, Di, Dk, Dm, Dr, Du, DA, Ek
	_, _ = EC, EH
	h = 0
	sJ = 0
	sO = m.G0
	c = sO - 1440
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = sJ
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+1232)) = sJ
	if l5 <= h {
		goto bz
	}
	aO = 0
	if l4 == aO {
		aP = aO
		goto D
	}
	m.StepsLeft = b - 1
	dE = Fn3066(m, l4, 8444833, 8417327)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		aP = aO
		goto D
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+8)))
	if in == 1 {
		aP = aO
		goto D
	}
	if in != 6 {
		bY = aO
		goto bA
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(dE)))
	aP = sQ
D:
	if aP == 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	ip = Fn4404(m, 11290296, aP)
	a = m.M
	b = m.StepsLeft
	if ip == 0 {
		goto ac
	}
	iq = ip
bC:
	sR = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = sR
bD:
	bY = ir
bA:
	if bY == 0 {
		goto bE
	}
	if l1&3 == 0 {
		ak = l1
		goto l
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if sW == 0 {
		goto bF
	}
	bZ = l1 + 1
	if bZ&3 == 0 {
		ak = bZ
		goto l
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if sX == 0 {
		aQ = bZ
		goto m
	}
	b0 = l1 + 2
	if b0&3 == 0 {
		ak = b0
		goto l
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if sY == 0 {
		aQ = b0
		goto m
	}
	ix = 3
	b1 = l1 + ix
	if b1&ix == 0 {
		ak = b1
		goto l
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if sZ == 0 {
		aQ = b1
		goto m
	}
	dJ = l1 + 4
	if dJ&3 != 0 {
		aQ = dJ
		goto m
	}
	ak = dJ
l:
	iy = ak - 5
	iz = ak - 4
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = 4
	iB = iy + iA
	dK = iz + iA
	iC = *(*int32)(unsafe.Add(a, uint32(dK)))
	iD = -2139062144
	if (16843008-iC|iC)&iD == iD {
		iy = iB
		iz = dK
		goto bG
	}
	iE = iB
	dL = dK
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = 1
	iG = iE + iF
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if s0 != 0 {
		iE = iG
		dL = dL + iF
		goto bH
	}
	aQ = iG
m:
	iH = aQ - l1
bI:
	m.StepsLeft = b - 1
	d = Fn2580(m, bY, l1, iH)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	if d == 0 {
		o = h
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	iI = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	if iI == 4 {
		goto bJ
	}
	iO = dM
	iP = iI
bK:
	if iP == 5 {
		goto bL
	}
bM:
	if l4 == 0 {
		goto E
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iU = *(*int32)(unsafe.Add(a, uint32(s7)+20))
	iV = 8389127
	s8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	s9 = Fn6393(m, iU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iW = Fn4402(m, s8, iU, s9)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto bN
	}
	ta = *(*int32)(unsafe.Add(a, uint32(iW)))
	m.StepsLeft = b - 1
	tb = Fn6393(m, iV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tc = Fn4402(m, ta, iV, tb)
	a = m.M
	b = m.StepsLeft
	b2 = tc
bO:
	if b2 == 0 {
		goto E
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+8)))
	if td != 6 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(b2)))
	te = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if te != 0 {
		goto bP
	}
E:
	m.StepsLeft = b - 1
	Fn2581(m, d)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tg = Fn3062(m, l1, l2, 8, 0, l4)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	o = tg
b:
	m.G0 = c + 1440
	m.StepsLeft = b
	return o
bz:
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 65, 8470284, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP == 0 {
		o = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
ac:
	ir = 0
	goto bD
bB:
	m.StepsLeft = b - 1
	io = Fn4402(m, 11290296, 8462134, 9)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		iq = io
		goto bC
	}
	goto ac
bE:
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[135]))
	if dG == dF {
		dI = dF
		goto ad
	}
	is = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	if sS == 1 {
		iv = is
		goto ae
	}
	m.StepsLeft = b - 1
	dH = Fn3091(m, dG)
	a = m.M
	b = m.StepsLeft
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	switch sT - 1 {
	case 0:
		iv = dH
		goto ae
	case 1:
		goto bQ
	default:
		dI = dF
	}
ad:
	iw = dI
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = iw
	m.StepsLeft = b - 1
	Fn4375(m, 8449386, c)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	o = h
	goto b
ae:
	sU = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	dI = sU + 16
	goto ad
bQ:
	it = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if it != 0 {
		goto bS
	}
	iu = 8455274
bT:
	iw = iu
	goto bR
bS:
	iu = it + 16
	goto bT
bF:
	iH = 0
	goto bI
n:
	jE = 0
	if b8&base.B2i32(H != jE)&am == jE {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if j != 0 {
		goto bV
	}
bW:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+1424)) = ca
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+4)))
	if uh&64 != 0 {
		goto bX
	}
	ui = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ui + 1
	jJ = 262
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+1432)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if jK != 0 {
		goto bZ
	}
	jL = 0
b0:
	jM = c + 1424
	m.StepsLeft = b - 1
	Fn3067(m, jL, 8462094, 8486760, jM)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, jM)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	d9 = 1
b1:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if ea == 0 {
		goto b2
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = jN + 8
	um = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(eb) < uint32(um) {
		jP = ea
		jQ = jN
		cb = eb
		goto b3
	}
	ec = eb
b4:
	m.StepsLeft = b - 1
	un = Fn4905(m, c+1392, ec, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	up = *(*int32)(unsafe.Add(a, uint32(jO)+12))
	jP = jO
	jQ = up
	cb = ec
b3:
	*(*int64)(unsafe.Add(a, uint32(jP+jQ)+16)) = 2329560872202948419
	jR = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(jR)+12)) = cb
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	cc = ed + cb
	uq = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(uq) <= uint32(cc) {
		goto b5
	}
	jU = cb
	jV = jR
b6:
	if ed != 0 {
		goto b7
	}
b8:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(jX)+12)) = cc
	cd = cc + 1
	uu = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(uu) <= uint32(cd) {
		goto b9
	}
	jY = jX
ca:
	uy = 58
	*(*uint8)(unsafe.Add(a, uint32(jY+cd+15))) = uint8(uy)
	ee = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = cd
	uz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(jZ)
	ef = c + 208
	j0 = jZ
	ce = uz
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = 10
	j2 = base.I32_div_u_s(ce, j1)
	uA = ce - j2*j1 | 48
	*(*uint8)(unsafe.Add(a, uint32(ef+30))) = uint8(uA)
	j3 = 1
	j4 = ef - j3
	cf = j0 + j3
	if 9 < uint32(ce) {
		ef = j4
		j0 = cf
		ce = j2
		goto cb
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	aV = j5 + cf
	uB = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(uB) <= uint32(aV) {
		goto cc
	}
	j7 = j5
	j8 = ee
cd:
	if cf != 0 {
		goto ce
	}
cf:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(j9)+12)) = aV
	eg = aV + 11
	uF = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(uF) <= uint32(eg) {
		goto cg
	}
	kb = aV
	eh = j9
ch:
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = eg
	kc = kb + eh
	uJ = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(kc)+23)) = uJ
	ER = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(kc)+16)) = ER
	if j == 0 {
		goto f
	}
	kd = 8444833
	ke = 8441992
	uK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uL = Fn6393(m, kd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kf = Fn4402(m, uK, kd, uL)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		goto ci
	}
	uM = *(*int32)(unsafe.Add(a, uint32(kf)))
	m.StepsLeft = b - 1
	uN = Fn6393(m, ke)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uO = Fn4402(m, uM, ke, uN)
	a = m.M
	b = m.StepsLeft
	aW = uO
cj:
	if aW == 0 {
		goto f
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	switch uP - 6 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
f:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if ek == 0 {
		goto cm
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = kh + 2
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(el) < uint32(u0) {
		kj = ek
		kk = kh
		en = el
		goto cn
	}
	em = el
co:
	m.StepsLeft = b - 1
	u1 = Fn4905(m, c+1392, em, 0)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	u3 = *(*int32)(unsafe.Add(a, uint32(ki)+12))
	kj = ki
	kk = u3
	en = em
cn:
	u4 = 2573
	*(*uint16)(unsafe.Add(a, uint32(kj+kk)+16)) = uint16(u4)
	kl = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(kl)+12)) = en
	m.StepsLeft = b - 1
	u5 = Fn3033(m, H, kl+16, en)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	u7 = *(*int32)(unsafe.Add(a, uint32(km)+12))
	if u5 == u7 {
		goto cp
	}
	if d9 != 0 {
		goto cq
	}
cr:
	eo = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 60, 8389088, eo)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vb = Fn3023(m, H, 3)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if kp == 0 {
		f = eo
		goto F
	}
	aX = kp
	T = eo
cs:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if vd&64 != 0 {
		goto af
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aX)))
	kq = ve - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kq
	if kq != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4827(m, aX)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
af:
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if T == 0 {
		goto ct
	}
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	vg = Fn3038(m, T, c+208, 1023, 0)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if vg == 0 {
		goto ah
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	switch kr - 10 {
	case 0, 3:
		goto ah
	case 1, 2:
		goto ag
	default:
	}
	if kr != 0 {
		goto ag
	}
ah:
	ks = *(*int32)(unsafe.Add(a, uint32(T)+100))
	if ks != 0 {
		goto cu
	}
	kt = 0
cv:
	m.StepsLeft = b - 1
	vj = Fn799(m, T, 57, 0)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	if vj < 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	vl = Fn800(m, T, 1)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	if vl < 0 {
		goto ai
	}
	kv = T
cw:
	if d9 != 0 {
		goto cx
	}
cy:
	f = kv
F:
	kw = 1
	kx = l6 & kw
	sM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = sM
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = ky
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = sM
	*(*uint8)(unsafe.Add(a, uint32(c)+1401)) = uint8(kw)
	if f == ky {
		goto cz
	}
	if l3&32 != 0 {
		goto cA
	}
	v = h
cB:
	kA = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = kA & -13
	m.StepsLeft = b - 1
	Fn3063(m, f, l4)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	if j == 0 {
		Z = l5
		goto g
	}
	vu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if vu != 0 {
		goto cC
	}
cD:
	if kx == 0 {
		w = l5
		goto G
	}
	kB = 8444833
	kC = 8416563
	vw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	vx = Fn6393(m, kB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kD = Fn4402(m, vw, kB, vx)
	a = m.M
	b = m.StepsLeft
	if kD == 0 {
		goto cE
	}
	vy = *(*int32)(unsafe.Add(a, uint32(kD)))
	m.StepsLeft = b - 1
	vz = Fn6393(m, kC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vA = Fn4402(m, vy, kC, vz)
	a = m.M
	b = m.StepsLeft
	aZ = vA
cF:
	if aZ == 0 {
		w = l5
		goto G
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if vB == 4 {
		goto cG
	}
	m.StepsLeft = b - 1
	vD = Fn4559(m, aZ, 0)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	w = vD
G:
	kE = 8444833
	kF = 8497057
	vF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	vG = Fn6393(m, kE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kG = Fn4402(m, vF, kE, vG)
	a = m.M
	b = m.StepsLeft
	if kG == 0 {
		goto cH
	}
	vH = *(*int32)(unsafe.Add(a, uint32(kG)))
	m.StepsLeft = b - 1
	vI = Fn6393(m, kF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vJ = Fn4402(m, vH, kF, vI)
	a = m.M
	b = m.StepsLeft
	ch = vJ
cI:
	if ch == 0 {
		Z = w
		goto g
	}
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if vK != 6 {
		Z = w
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	an = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if an == 0 {
		Z = w
		goto g
	}
	if l6&6 != 2 {
		goto H
	}
	switch an - 3 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
		Z = w
	}
g:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if ew == 0 {
		goto cL
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	ex = kT + 4
	vV = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ex) < uint32(vV) {
		kV = ex
		kW = ew
		kX = kT
		goto cM
	}
	ey = ex
cN:
	m.StepsLeft = b - 1
	vW = Fn4905(m, c+1232, ey, 0)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	vY = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	kV = ey
	kW = kU
	kX = vY
cM:
	*(*int32)(unsafe.Add(a, uint32(kW+kX)+16)) = 542393671
	ez = Z
	aa = kV
cO:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aa
	if jx != 0 {
		goto cP
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eD == 0 {
		goto aj
	}
	cq = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if cq == 0 {
		goto aj
	}
	cr = cq + aa
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(v8) <= uint32(cr) {
		goto cQ
	}
	lc = aa
	ld = ck
cR:
	if cq == 0 {
		ct = cr
		goto ak
	}
	le = 16
	base.MemoryCopy(m, lc+ld+le, eD+le, cq)
	ct = cr
ak:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = ct
	wh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if wh == 0 {
		lo = eE
		goto cS
	}
	ap = ct + 1
	wi = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(wi) <= uint32(ap) {
		goto cT
	}
	lg = eE
cU:
	wm = 63
	*(*uint8)(unsafe.Add(a, uint32(lg+ap+15))) = uint8(wm)
	lh = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(lh)+12)) = ap
	li = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(li)+12))
	cu = eF + ap
	wn = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(wn) <= uint32(cu) {
		goto cV
	}
	lk = ap
	ll = lh
cW:
	if eF == 0 {
		cv = cu
		goto I
	}
	lm = 16
	base.MemoryCopy(m, lk+ll+lm, li+lm, eF)
	cv = cu
I:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ln)+12)) = cv
	lo = ln
cS:
	if j == 0 {
		eL = lo
		goto al
	}
	lp = 8444833
	lq = 8454046
	wr = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	ws = Fn6393(m, lp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lr = Fn4402(m, wr, lp, ws)
	a = m.M
	b = m.StepsLeft
	if lr == 0 {
		goto cX
	}
	wt = *(*int32)(unsafe.Add(a, uint32(lr)))
	m.StepsLeft = b - 1
	wu = Fn6393(m, lq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wv = Fn4402(m, wt, lq, wu)
	a = m.M
	b = m.StepsLeft
	a1 = wv
cY:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if a1 != 0 {
		goto cZ
	}
	if a2 != 0 {
		eL = a2
		goto al
	}
	eN = 11
c0:
	m.StepsLeft = b - 1
	wN = Fn4905(m, c+1232, eN, 0)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	wP = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	eO = lE
	lF = eN
	lG = wP
c1:
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = lF
	eP = 0
	lH = eO + lG
	wQ = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(lH)+23)) = wQ
	ES = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(lH)+16)) = ES
	if j == eP {
		ab = eP
		ac = eP
		goto J
	}
c2:
	lI = 8444833
	lJ = 8441992
	wR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	wS = Fn6393(m, lI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lK = Fn4402(m, wR, lI, wS)
	a = m.M
	b = m.StepsLeft
	if lK == 0 {
		goto c3
	}
	wT = *(*int32)(unsafe.Add(a, uint32(lK)))
	m.StepsLeft = b - 1
	wU = Fn6393(m, lJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wV = Fn4402(m, wT, lJ, wU)
	a = m.M
	b = m.StepsLeft
	a3 = wV
c4:
	if a3 == 0 {
		goto K
	}
	lL = 0
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	switch wW - 6 {
	case 0:
		goto c5
	case 1:
		goto c6
	default:
		ab = lL
		ac = lL
	}
J:
	yo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if yo == 0 {
		n = ab
		q = ac
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	fw = Fn2675(m, yp)
	a = m.M
	b = m.StepsLeft
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if fx != 0 {
		goto c7
	}
	fz = cK
c8:
	m.StepsLeft = b - 1
	ys = Fn4905(m, c+208, fz, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+208))
	yu = *(*int32)(unsafe.Add(a, uint32(ng)+12))
	nh = fz
	ni = ng
	nj = yu
c9:
	if cK != 0 {
		goto da
	}
db:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(yv)+12)) = nh
	m.StepsLeft = b - 1
	Fn4827(m, fw)
	a = m.M
	b = m.StepsLeft
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if fA == 0 {
		goto dc
	}
	yx = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fB = yx + 1
	yy = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(fB) < uint32(yy) {
		nl = fA
		fD = fB
		goto dd
	}
	fC = fB
de:
	m.StepsLeft = b - 1
	yz = Fn4905(m, c+208, fC, 0)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(c)+208))
	nl = yB
	fD = fC
dd:
	yC = 58
	*(*uint8)(unsafe.Add(a, uint32(nl+fD+15))) = uint8(yC)
	nm = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(nm)+12)) = fD
	nn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nn != 0 {
		goto df
	}
	fI = nm
dg:
	yK = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+yK)+16)) = uint8(fJ)
	t = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if t == fJ {
		fM = fJ
		goto am
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	yL = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(yL) <= uint32(K) {
		goto dh
	}
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if yM&64 != 0 {
		goto an
	}
	yN = *(*int32)(unsafe.Add(a, uint32(t)))
	if yN != 1 {
		goto an
	}
	m.StepsLeft = b - 1
	bk = Fn4877(m, t, 1, K, 24)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = K
	yP = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = yP & -513
	fK = bk
	fL = K
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = fL
	fM = fK
am:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	cM = fM
di:
	yV = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	m.StepsLeft = b - 1
	bl = Fn892(m, cM+16, yV)
	a = m.M
	b = m.StepsLeft
	yW = m.ExcPending
	if yW != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fN == 0 {
		goto dj
	}
	nz = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	fO = nz + 21
	nA = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fO) < uint32(nA) {
		cN = fN
		nC = nz
		nD = nA
		cO = fO
		goto dk
	}
	fP = fO
dl:
	m.StepsLeft = b - 1
	yX = Fn4905(m, c+1232, fP, 0)
	a = m.M
	b = m.StepsLeft
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yZ = *(*int32)(unsafe.Add(a, uint32(nB)+12))
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	cN = nB
	nC = yZ
	nD = y0
	cO = fP
dk:
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cO
	fQ = cN + nC
	ET = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+29)) = ET
	EU = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+24)) = EU
	EV = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+16)) = EV
	fR = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = fR + cO
	if uint32(nD) <= uint32(bm) {
		goto dm
	}
	nF = cN
	nG = cO
dn:
	if fR != 0 {
		goto do
	}
dp:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nI)+12)) = bm
	fS = bm + 2
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(y4) <= uint32(fS) {
		goto dq
	}
	nK = nI
	nL = bm
dr:
	y8 = 2573
	*(*uint16)(unsafe.Add(a, uint32(nK+nL)+16)) = uint16(y8)
	y9 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(y9)+12)) = fS
	if j == 0 {
		goto ap
	}
	za = *(*int32)(unsafe.Add(a, uint32(l4)))
	if za == 0 {
		goto ap
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn3028(m, l4, 3, bn, bn, bn, bn, bn)
	a = m.M
	b = m.StepsLeft
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
ap:
	m.StepsLeft = b - 1
	Fn4827(m, cM)
	a = m.M
	b = m.StepsLeft
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if nM&64 != 0 {
		n = ab
		q = ac
		goto o
	}
	if nM&128 != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	Fn4827(m, bl)
	a = m.M
	b = m.StepsLeft
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	n = ab
	q = ac
o:
	if q&8 != 0 {
		goto aq
	}
	ze = *(*int32)(unsafe.Add(a, _consts[143]))
	if ze == 0 {
		goto aq
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fT == 0 {
		goto dt
	}
	nN = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	fU = nN + 6
	zf = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fU) < uint32(zf) {
		nP = fT
		nQ = fU
		nR = nN
		goto du
	}
	fV = fU
dv:
	m.StepsLeft = b - 1
	zg = Fn4905(m, c+1232, fV, 0)
	a = m.M
	b = m.StepsLeft
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zi = *(*int32)(unsafe.Add(a, uint32(nO)+12))
	nP = nO
	nQ = fV
	nR = zi
du:
	nS = nP + nR
	zj = int32(*(*uint16)(unsafe.Add(a, _consts[144])))
	*(*uint16)(unsafe.Add(a, uint32(nS)+20)) = uint16(zj)
	zk = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(nS)+16)) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(zl)+12)) = nQ
	zm = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	Fn2676(m, c+1232, zm, 8460371)
	a = m.M
	b = m.StepsLeft
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fW == 0 {
		goto dw
	}
	nT = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	fX = nT + 2
	zo = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fX) < uint32(zo) {
		nV = fW
		nW = fX
		nX = nT
		goto dx
	}
	fY = fX
dy:
	m.StepsLeft = b - 1
	zp = Fn4905(m, c+1232, fY, 0)
	a = m.M
	b = m.StepsLeft
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zr = *(*int32)(unsafe.Add(a, uint32(nU)+12))
	nV = nU
	nW = fY
	nX = zr
dx:
	zs = 2573
	*(*uint16)(unsafe.Add(a, uint32(nV+nX)+16)) = uint16(zs)
	zt = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(zt)+12)) = nW
aq:
	if q&2 == 0 {
		goto dz
	}
dA:
	if q&64 == 0 {
		goto dB
	}
dC:
	if j == 0 {
		goto ar
	}
	ot = 8444833
	ou = 8406022
	z0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	z1 = Fn6393(m, ot)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ov = Fn4402(m, z0, ot, z1)
	a = m.M
	b = m.StepsLeft
	if ov == 0 {
		goto dD
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(ov)))
	m.StepsLeft = b - 1
	z3 = Fn6393(m, ou)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z4 = Fn4402(m, z2, ou, z3)
	a = m.M
	b = m.StepsLeft
	cV = z4
dE:
	if cV == 0 {
		goto ar
	}
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+8)))
	if z5 == 6 {
		ow = cV
		goto dF
	}
ar:
	ow = 11291740
dF:
	if q&1 != 0 {
		goto L
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ow)))
	if gc == 0 {
		goto L
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	if z6 == 0 {
		goto L
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if gd == 0 {
		goto dG
	}
	ox = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	ge = ox + 12
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ge) < uint32(z7) {
		gg = gd
		oz = ge
		oA = ox
		goto dH
	}
	gf = ge
dI:
	m.StepsLeft = b - 1
	z8 = Fn4905(m, c+1232, gf, 0)
	a = m.M
	b = m.StepsLeft
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Aa = *(*int32)(unsafe.Add(a, uint32(oy)+12))
	gg = oy
	oz = gf
	oA = Aa
dH:
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = oz
	oB = gg + oA
	Ab = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(oB)+24)) = Ab
	EY = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(oB)+16)) = EY
	m.StepsLeft = b - 1
	Fn2676(m, c+1232, gc, 8406033)
	a = m.M
	b = m.StepsLeft
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if gh == 0 {
		goto dJ
	}
	oC = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	gi = oC + 2
	Ad = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gi) < uint32(Ad) {
		oE = gh
		oF = gi
		oG = oC
		goto dK
	}
	gj = gi
dL:
	m.StepsLeft = b - 1
	Ae = Fn4905(m, c+1232, gj, 0)
	a = m.M
	b = m.StepsLeft
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Ag = *(*int32)(unsafe.Add(a, uint32(oD)+12))
	oE = oD
	oF = gj
	oG = Ag
dK:
	Ah = 2573
	*(*uint16)(unsafe.Add(a, uint32(oE+oG)+16)) = uint16(Ah)
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(Ai)+12)) = oF
L:
	oH = l6 & 5
	if n != 0 {
		goto dM
	}
	gx = q
dN:
	po = 0
	if base.B2i32(oH == po)|base.B2i32(j == po) != 0 {
		goto p
	}
	pp = 8444833
	pq = 8404258
	AY = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	AZ = Fn6393(m, pp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pr = Fn4402(m, AY, pp, AZ)
	a = m.M
	b = m.StepsLeft
	if pr == 0 {
		goto dO
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(pr)))
	m.StepsLeft = b - 1
	A1 = Fn6393(m, pq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A2 = Fn4402(m, A0, pq, A1)
	a = m.M
	b = m.StepsLeft
	aH = A2
dP:
	if aH == 0 {
		goto p
	}
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if A3 != 6 {
		goto p
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+12))
	if A5 == 0 {
		goto p
	}
	ps = 16
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if gx&ps == 0 {
		goto dQ
	}
	bx = c3
dR:
	if gx&32 == 0 {
		goto dS
	}
	c6 = bx
dT:
	if c6 == 0 {
		goto dU
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	gF = pS + 2
	Bs = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gF) < uint32(Bs) {
		pU = pS
		c7 = gF
		pV = c6
		goto dV
	}
	gG = gF
dW:
	m.StepsLeft = b - 1
	Bt = Fn4905(m, c+1232, gG, 0)
	a = m.M
	b = m.StepsLeft
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Bv = *(*int32)(unsafe.Add(a, uint32(pT)+12))
	pU = Bv
	c7 = gG
	pV = pT
dV:
	Bw = 2573
	*(*uint16)(unsafe.Add(a, uint32(pU+pV)+16)) = uint16(Bw)
	pW = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(pW)+12)) = c7
	pX = *(*int32)(unsafe.Add(a, uint32(aH)))
	gH = *(*int32)(unsafe.Add(a, uint32(pX)+12))
	c8 = gH + c7
	Bx = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(Bx) <= uint32(c8) {
		goto dX
	}
	pZ = c7
	p0 = pW
dY:
	if gH == 0 {
		c9 = c8
		goto as
	}
	p1 = 16
	base.MemoryCopy(m, pZ+p0+p1, pX+p1, gH)
	c9 = c8
as:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(p7)+12)) = c9
	m.StepsLeft = b - 1
	BG = Fn3033(m, f, p7+16, c9)
	a = m.M
	b = m.StepsLeft
	BH = m.ExcPending
	if BH != 0 {
		goto a
	}
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if BI == 0 {
		goto dZ
	}
d0:
	L = kA & 12
	m.StepsLeft = b - 1
	BL = Fn3031(m, f)
	a = m.M
	b = m.StepsLeft
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	if BL != 0 {
		goto at
	}
	p8 = c + 1264
	m.StepsLeft = b - 1
	BN = Fn3038(m, f, p8, 127, c+204)
	a = m.M
	b = m.StepsLeft
	BO = m.ExcPending
	if BO != 0 {
		goto a
	}
	if BN == 0 {
		goto at
	}
	gL = 0
	BP = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if 10 <= uint32(BP) {
		goto d1
	}
	db = gL
d2:
	if j == 0 {
		gR = gL
		goto au
	}
	qn = 8444833
	qo = 8418436
	BS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	BT = Fn6393(m, qn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qp = Fn4402(m, BS, qn, BT)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		goto d3
	}
	BU = *(*int32)(unsafe.Add(a, uint32(qp)))
	m.StepsLeft = b - 1
	BV = Fn6393(m, qo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BW = Fn4402(m, BU, qo, BV)
	a = m.M
	b = m.StepsLeft
	gQ = BW
d4:
	if gQ == 0 {
		gR = gL
		goto au
	}
	m.StepsLeft = b - 1
	BX = Fn4584(m, gQ)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	gR = BX
au:
	gS = int32(uint32(l3&512)>>9) | gR
	if base.B2i32(db == 101)|base.B2i32(99 < uint32(db-100)) == 0 {
		goto M
	}
	bA = db
d5:
	qM = 200
	if uint32(bA-qM) < uint32(qM) {
		goto d6
	}
	dd = 403
	if bA == dd {
		goto d7
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+204))
	qN = Cb
	g4 = bA
d8:
	if qN == 0 {
		goto d9
	}
ea:
	if j == 0 {
		goto av
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Cd == 0 {
		goto av
	}
	qO = 0
	m.StepsLeft = b - 1
	Fn3028(m, l4, 9, 2, c+1264, g4, qO, qO)
	a = m.M
	b = m.StepsLeft
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
av:
	g5 = g4
aw:
	g6 = gS
	bB = g5
ax:
	de = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if de == 0 {
		goto ay
	}
	qQ = c + 1264 + de
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(qQ-1))))
	if Ch != 10 {
		goto ay
	}
	g7 = de - 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = g7
	if g7 == 0 {
		goto eb
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(qQ-2))))
	if Ci != 13 {
		W = g7
		goto N
	}
	qR = de - 2
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = qR
	W = qR
N:
	m.StepsLeft = b - 1
	bC = Fn4873(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bC))) = 94489280513
	qS = bC + 16
	if W != 0 {
		goto ec
	}
ed:
	Co = 0
	*(*uint8)(unsafe.Add(a, uint32(W+qS))) = uint8(Co)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bC
	Cp = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Cq = Fn4451(m, Cp, c+208)
	a = m.M
	b = m.StepsLeft
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	bD = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Cs = Fn3031(m, f)
	a = m.M
	b = m.StepsLeft
	Ct = m.ExcPending
	if Ct != 0 {
		goto a
	}
	if Cs != 0 {
		N = bD
		goto q
	}
	if bD != 0 {
		goto ee
	}
ef:
	qT = 0
	m.StepsLeft = b - 1
	k = Fn3038(m, f, qT, qT, c+208)
	a = m.M
	b = m.StepsLeft
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	if k == 0 {
		N = k
		goto q
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch g9 - 10 {
	case 0:
		goto aA
	default:
	case 3:
		goto eg
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if Cy == 0 {
		goto eh
	}
	qU = 0
ei:
	m.StepsLeft = b - 1
	Cz = Fn2677(m, l0, f, l4, l3, c+1416, k, c+208, bB, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	if Cz != 0 {
		bD = k
		goto az
	}
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1400)))
	if CB&1 == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	CC = Fn3023(m, f, 3)
	a = m.M
	b = m.StepsLeft
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	dj = k
	dk = L
	dl = v
O:
	X = dj
	g = 0
	af = d
	ag = dk
	ah = dl
h:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if bU != 0 {
		goto ek
	}
el:
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if bV != 0 {
		goto em
	}
en:
	*(*int32)(unsafe.Add(a, uint32(c)+1420)) = 0
	if X != 0 {
		goto eo
	}
ep:
	sh = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if sh != 0 {
		goto eq
	}
er:
	m.StepsLeft = b - 1
	Fn2581(m, af)
	a = m.M
	b = m.StepsLeft
	Ev = m.ExcPending
	if Ev != 0 {
		goto a
	}
	if g != 0 {
		goto es
	}
	im = 0
	sI = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if sI == im {
		o = im
		goto b
	}
	m.StepsLeft = b - 1
	Fn1348(m, sI)
	a = m.M
	b = m.StepsLeft
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	o = im
	goto b
et:
	m.StepsLeft = b - 1
	Fn4827(m, S)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	goto n
i:
	m.StepsLeft = b - 1
	Fn2581(m, d)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	o = h
	goto b
eu:
	m.StepsLeft = b - 1
	Fn4827(m, G)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto i
aB:
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = sL
	t0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jy = 0
	jz = c + 1240
	m.StepsLeft = b - 1
	H = Fn798(m, S+16, t0, l3, 2, jy, jz, l4, c+1260, jy)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	if H != 0 {
		goto ev
	}
ew:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if jA != 0 {
		goto ex
	}
ey:
	jC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if jC&64 != 0 {
		goto n
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(S)))
	jD = t8 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = jD
	if jD != 0 {
		goto n
	}
	if jC&128 == 0 {
		goto et
	}
	m.StepsLeft = b - 1
	Fn6405(m, S)
	a = m.M
	b = m.StepsLeft
	goto n
ez:
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if tW == 5 {
		goto eA
	}
	m.StepsLeft = b - 1
	E4 = Fn4569(m, aU)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	dD = E4
eB:
	if base.F64_gt(dD, float64(1.844674407370955e+13)) != 0 {
		goto eC
	}
	sK = base.I64_trunc_sat_f64_s(dD)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = sK
	S = G
	jx = b5
	b8 = b6
	j = 1
	am = b7
	sL = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(dD, base.F64_convert_i64_s(sK)), float64(1e+06))))
	goto aB
aC:
	EQ = int64(*(*int32)(unsafe.Add(a, _consts[148])))
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = EQ
	S = jq
	jx = jr
	b8 = js
	j = ju
	am = jt
	sL = 0
	goto aB
P:
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	jn = *(*int32)(unsafe.Add(a, uint32(tQ)+20))
	jo = 8399108
	tR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	tS = Fn6393(m, jn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jp = Fn4402(m, tR, jn, tS)
	a = m.M
	b = m.StepsLeft
	if jp == 0 {
		goto eD
	}
	tT = *(*int32)(unsafe.Add(a, uint32(jp)))
	m.StepsLeft = b - 1
	tU = Fn6393(m, jo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tV = Fn4402(m, tT, jo, tU)
	a = m.M
	b = m.StepsLeft
	aU = tV
eE:
	if aU != 0 {
		goto ez
	}
	jq = G
	jr = b5
	js = b6
	jt = b7
	ju = 1
	goto aC
aD:
	if l4 != 0 {
		G = d5
		b5 = d6
		b6 = d7
		b7 = d8
		goto P
	}
	jq = d5
	jr = d6
	js = d7
	jt = d8
	ju = 0
	goto aC
j:
	jf = 10
	m.StepsLeft = b - 1
	jg = Fn6385(m, l1, jf)
	a = m.M
	b = m.StepsLeft
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	if tK == jf {
		goto eF
	}
	jh = 0
eG:
	if jh != 0 {
		goto aE
	}
	ji = 13
	m.StepsLeft = b - 1
	jj = Fn6385(m, l1, ji)
	a = m.M
	b = m.StepsLeft
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if tL == ji {
		goto eH
	}
	jk = 0
eI:
	if jk != 0 {
		goto aE
	}
	d5 = u
	d6 = 1
	d7 = aS
	d8 = aT
	goto aD
aF:
	m.StepsLeft = b - 1
	tk = Fn6388(m, l2, 8566909)
	a = m.M
	b = m.StepsLeft
	iY = tk + l2
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if tl != 0 {
		goto eJ
	}
	iZ = 0
eK:
	if iZ != 0 {
		goto eL
	}
	dX = 0
	if l4 == dX {
		aR = dX
		goto aG
	}
	i0 = 8444833
	i1 = 8466980
	tn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	to = Fn6393(m, i0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i2 = Fn4402(m, tn, i0, to)
	a = m.M
	b = m.StepsLeft
	if i2 == 0 {
		goto eM
	}
	tp = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.StepsLeft = b - 1
	tq = Fn6393(m, i1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tr = Fn4402(m, tp, i1, tq)
	a = m.M
	b = m.StepsLeft
	dY = tr
eN:
	if dY == 0 {
		aR = dX
		goto aG
	}
	m.StepsLeft = b - 1
	ts = Fn4584(m, dY)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	aR = ts
aG:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)))
	tu = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	if tu != 5 {
		b3 = h
		goto Q
	}
	i4 = i3 + 16
	i5 = 8420451
	if i4 == i5 {
		goto eO
	}
	dZ = i4
	d0 = i5
	d1 = 5
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d1 == 0 {
		goto eQ
	}
	d2 = 1
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+uint32(_consts[149]))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(tv)+uint32(_consts[149]))))
	if i6 == i7 {
		dZ = dZ + d2
		d0 = d0 + d2
		d1 = d1 - d2
		goto eP
	}
	d3 = i6 - i7
aH:
	if d3 != 0 {
		b3 = h
		goto Q
	}
	i8 = 1
	tx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if tx != 0 {
		b3 = i8
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 443
	F = i8
aI:
	if l4 == 0 {
		goto r
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l0)))
	i9 = *(*int32)(unsafe.Add(a, uint32(tz)+20))
	ja = 8389127
	tA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	tB = Fn6393(m, i9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jb = Fn4402(m, tA, i9, tB)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		goto eR
	}
	tC = *(*int32)(unsafe.Add(a, uint32(jb)))
	m.StepsLeft = b - 1
	tD = Fn6393(m, ja)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tE = Fn4402(m, tC, ja, tD)
	a = m.M
	b = m.StepsLeft
	b4 = tE
eS:
	if b4 == 0 {
		goto r
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+8)))
	if tF != 6 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(b4)))
	tG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if tG == 0 {
		goto r
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if tH&64 == 0 {
		goto eT
	}
	jc = 1
	if aR == 0 {
		G = R
		b5 = h
		b6 = jc
		b7 = F
		goto P
	}
	u = R
	aS = jc
	aT = F
	goto j
bJ:
	iJ = dM + 16
	iK = 8444833
	if iJ == iK {
		goto eU
	}
	dN = iJ
	dO = iK
	dP = 4
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == 0 {
		goto eW
	}
	dQ = 1
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(s3)+uint32(_consts[149]))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s2)+uint32(_consts[149]))))
	if iL == iM {
		dN = dN + dQ
		dO = dO + dQ
		dP = dP - dQ
		goto eV
	}
	dR = iL - iM
aJ:
	if dR == 0 {
		goto aF
	}
	iN = *(*int32)(unsafe.Add(a, uint32(d)))
	s4 = *(*int32)(unsafe.Add(a, uint32(iN)+12))
	iO = iN
	iP = s4
	goto bK
eU:
	dR = 0
	goto aJ
eW:
	dR = 0
	goto aJ
bL:
	iQ = iO + 16
	iR = 8420451
	if iQ == iR {
		goto eX
	}
	dS = iQ
	dT = iR
	dU = 5
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dU == 0 {
		goto eZ
	}
	dV = 1
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(s6)+uint32(_consts[149]))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(s5)+uint32(_consts[149]))))
	if iS == iT {
		dS = dS + dV
		dT = dT + dV
		dU = dU - dV
		goto eY
	}
	dW = iS - iT
aK:
	if dW == 0 {
		goto aF
	}
	goto bM
eX:
	dW = 0
	goto aK
eZ:
	dW = 0
	goto aK
bP:
	iX = 1
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ti&64 != 0 {
		u = al
		aS = iX
		aT = h
		goto j
	}
	tj = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = tj + 1
	u = al
	aS = iX
	aT = h
	goto j
bN:
	b2 = 0
	goto bO
eJ:
	iZ = iY
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 36, 8421182, 0)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto i
eM:
	dY = 0
	goto eN
Q:
	ty = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ty != 0 {
		F = b3
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 80
	F = b3
	goto aI
eO:
	d3 = 0
	goto aH
eQ:
	d3 = 0
	goto aH
r:
	EP = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = EP
	if F != 0 {
		goto e0
	}
	jd = 8445550
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = jd
	m.StepsLeft = b - 1
	je = Fn4348(m, 0, 8516231, c+192)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if aR == 0 {
		d5 = je
		d6 = h
		d7 = h
		d8 = F
		goto aD
	}
	u = je
	aS = h
	aT = F
	goto j
eR:
	b4 = 0
	goto eS
eT:
	d4 = 1
	tI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = tI + d4
	if aR != 0 {
		u = R
		aS = d4
		aT = F
		goto j
	}
	G = R
	b5 = h
	b6 = d4
	b7 = F
	goto P
e0:
	jd = 8462094
	goto e1
aE:
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 61, 8419162, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2581(m, d)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if jl&64 != 0 {
		o = h
		goto b
	}
	tO = *(*int32)(unsafe.Add(a, uint32(u)))
	jm = tO - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = jm
	if jm != 0 {
		o = h
		goto b
	}
	if jl&128 != 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	o = h
	goto b
eF:
	jh = jg
	goto eG
eH:
	jk = jj
	goto eI
e2:
	m.StepsLeft = b - 1
	Fn6405(m, u)
	a = m.M
	b = m.StepsLeft
	o = h
	goto b
eD:
	aU = 0
	goto eE
eA:
	E3 = *(*float64)(unsafe.Add(a, uint32(aU)))
	dD = E3
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 64, 8397821, c+176)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if jv&64 != 0 {
		goto i
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(G)))
	jw = tZ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = jw
	if jw != 0 {
		goto i
	}
	if jv&128 == 0 {
		goto eu
	}
	m.StepsLeft = b - 1
	Fn6405(m, G)
	a = m.M
	b = m.StepsLeft
	goto i
ev:
	m.StepsLeft = b - 1
	t2 = Fn3032(m, H, 4, 0, jz)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	goto ew
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jA + 16
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 60, 8432873, c+160)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+4)))
	if t5&64 != 0 {
		goto aL
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	jB = t6 - 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jB
	if jB != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn4827(m, b9)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = 0
	goto ey
bU:
	f = H
	goto F
bV:
	jF = 8462094
	jG = 8486760
	uc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	ud = Fn6393(m, jF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jH = Fn4402(m, uc, jF, ud)
	a = m.M
	b = m.StepsLeft
	if jH == 0 {
		goto e3
	}
	ue = *(*int32)(unsafe.Add(a, uint32(jH)))
	m.StepsLeft = b - 1
	uf = Fn6393(m, jG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ug = Fn4402(m, ue, jG, uf)
	a = m.M
	b = m.StepsLeft
	jI = ug
e4:
	if jI != 0 {
		d9 = h
		goto b1
	}
	goto bW
e3:
	jI = 0
	goto e4
bX:
	jJ = 6
	goto bY
bZ:
	uj = *(*int32)(unsafe.Add(a, uint32(jK)+16))
	jL = uj
	goto b0
b2:
	ec = 8
	goto b4
b5:
	m.StepsLeft = b - 1
	ur = Fn4905(m, c+1392, cc, 0)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	ut = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	jU = ut
	jV = jT
	goto b6
b7:
	jW = 16
	base.MemoryCopy(m, jU+jV+jW, jS+jW, ed)
	goto b8
b9:
	m.StepsLeft = b - 1
	uv = Fn4905(m, c+1392, cd, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	jY = ux
	goto ca
cc:
	m.StepsLeft = b - 1
	uC = Fn4905(m, c+1392, aV, 0)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	uE = *(*int32)(unsafe.Add(a, uint32(j6)+12))
	j7 = uE
	j8 = j6
	goto cd
ce:
	base.MemoryCopy(m, j7+j8+16, j4+31, cf)
	goto cf
cg:
	m.StepsLeft = b - 1
	uG = Fn4905(m, c+1392, eg, 0)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	uI = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	kb = uI
	eh = ka
	goto ch
ci:
	aW = 0
	goto cj
ck:
	kg = *(*int32)(unsafe.Add(a, uint32(aW)))
	uX = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	if uX == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	uY = Fn2672(m, kg+16, c+1392)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	goto f
cl:
	ei = *(*int32)(unsafe.Add(a, uint32(aW)))
	uQ = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	uR = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	uS = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	ej = uS
	cg = uR
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ej == 0 {
		goto f
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(cg+8))))
	if uT == 6 {
		goto e6
	}
e7:
	ej = ej - 1
	cg = cg + (uQ<<1&8 ^ 24)
	goto e5
e6:
	uU = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	uV = Fn2672(m, uU+16, c+1392)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if uV == 0 {
		goto f
	}
	goto e7
cm:
	em = 2
	goto co
cp:
	aX = km
	T = H
	goto cs
cq:
	kn = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if kn != 0 {
		goto e8
	}
	ko = 0
e9:
	m.StepsLeft = b - 1
	Fn3068(m, ko)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	goto cr
e8:
	u8 = *(*int32)(unsafe.Add(a, uint32(kn)+16))
	ko = u8
	goto e9
ct:
	f = 0
	goto F
cu:
	vi = *(*int32)(unsafe.Add(a, uint32(ks)+16))
	kt = vi
	goto cv
ai:
	ku = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 56, 8389088, ku)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vo = Fn3023(m, T, 3)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	kv = ku
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn3068(m, kt)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	goto cy
aM:
	m.StepsLeft = b - 1
	Ek = Fn3023(m, f, 3)
	a = m.M
	b = m.StepsLeft
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	se = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 62, sd, se)
	a = m.M
	b = m.StepsLeft
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	X = k
	g = se
	af = d
	ag = L
	ah = v
	goto h
aN:
	O = 0
	if E&3 == O {
		aI = E
		goto s
	}
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if DF == 0 {
		goto fa
	}
	dm = E + 1
	if dm&3 == 0 {
		aI = dm
		goto s
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if DG == 0 {
		bO = dm
		goto t
	}
	dn = E + 2
	if dn&3 == 0 {
		aI = dn
		goto s
	}
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if DH == 0 {
		bO = dn
		goto t
	}
	rA = 3
	do = E + rA
	if do&rA == 0 {
		aI = do
		goto s
	}
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if DI == 0 {
		bO = do
		goto t
	}
	hD = E + 4
	if hD&3 != 0 {
		bO = hD
		goto t
	}
	aI = hD
s:
	rB = aI - 5
	rC = aI - 4
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = 4
	rE = rB + rD
	hE = rC + rD
	rF = *(*int32)(unsafe.Add(a, uint32(hE)))
	rG = -2139062144
	if (16843008-rF|rF)&rG == rG {
		rB = rE
		rC = hE
		goto fb
	}
	rH = rE
	hF = hE
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rI = 1
	rJ = rH + rI
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if DJ != 0 {
		rH = rJ
		hF = hF + rI
		goto fc
	}
	bO = rJ
t:
	rK = bO - E
fd:
	m.StepsLeft = b - 1
	P = Fn2580(m, bY, E, rK)
	a = m.M
	b = m.StepsLeft
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	if P == 0 {
		goto fe
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 0 {
		Q = O
		goto c
	}
	hH = *(*int32)(unsafe.Add(a, uint32(P)))
	if hH == 0 {
		Q = O
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	DN = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	if aJ != DN {
		Q = O
		goto c
	}
	rL = 16
	rM = hG + rL
	rN = hH + rL
	if rM == rN {
		goto ff
	}
	hI = rM
	hJ = rN
	hK = aJ
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hK == 0 {
		goto fh
	}
	hL = 1
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(DP)+uint32(_consts[149]))))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(DO)+uint32(_consts[149]))))
	if rO == rP {
		hI = hI + hL
		hJ = hJ + hL
		hK = hK - hL
		goto fg
	}
	hM = rO - rP
aO:
	if hM != 0 {
		Q = O
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hN == 0 {
		Q = O
		goto c
	}
	hO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if hO == 0 {
		Q = O
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	DQ = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	if aK != DQ {
		Q = O
		goto c
	}
	rQ = 16
	rR = hN + rQ
	rS = hO + rQ
	if rR == rS {
		goto fi
	}
	hP = rR
	hQ = rS
	hR = aK
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hR == 0 {
		goto fk
	}
	hS = 1
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(DS)+uint32(_consts[149]))))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(DR)+uint32(_consts[149]))))
	if rT == rU {
		hP = hP + hS
		hQ = hQ + hS
		hR = hR - hS
		goto fj
	}
	hT = rT - rU
aP:
	if hT != 0 {
		Q = O
		goto c
	}
	rV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am != 0 {
		goto fl
	}
	hU = 80
fm:
	if rV != 0 {
		goto fn
	}
	rW = hU
fo:
	rX = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if rX != 0 {
		goto fp
	}
	rY = hU
fq:
	Q = base.B2i32(rW == rY)
c:
	m.StepsLeft = b - 1
	Fn2581(m, d)
	a = m.M
	b = m.StepsLeft
	DT = m.ExcPending
	if DT != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	rZ = 8565082
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if r0 != 0 {
		goto fr
	}
	r4 = rZ
fs:
	hZ = r4
	h0 = 0
aQ:
	m.StepsLeft = b - 1
	DW = Fn6299(m, h0)
	a = m.M
	b = m.StepsLeft
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	m.StepsLeft = b - 1
	DY = Fn6299(m, DX)
	a = m.M
	b = m.StepsLeft
	if DW-DY == 0 {
		goto ft
	}
fu:
	D4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b - 1
	D5 = Fn2679(m, D4)
	a = m.M
	b = m.StepsLeft
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
	if D5 != 0 {
		goto R
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	m.StepsLeft = b - 1
	D8 = Fn2679(m, D7)
	a = m.M
	b = m.StepsLeft
	D9 = m.ExcPending
	if D9 != 0 {
		goto a
	}
	if D8 != 0 {
		goto R
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	Eb = Fn2679(m, Ea)
	a = m.M
	b = m.StepsLeft
	Ec = m.ExcPending
	if Ec != 0 {
		goto a
	}
	if Eb != 0 {
		goto R
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(c)+208))
	sb = Ed
fv:
	if Q != 0 {
		goto fw
	}
	h7 = 10
fx:
	if uint32(bB-307) < 2 {
		goto fy
	}
	sc = h7
fz:
	m.StepsLeft = b - 1
	Ee = Fn2671(m, l0, sb, l2, l3, l4, ez-1, sc, l7)
	a = m.M
	b = m.StepsLeft
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
	h8 = P
	h9 = Ee
aR:
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn4827(m, Ei)
	a = m.M
	b = m.StepsLeft
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	X = N
	g = h9
	af = h8
	ag = L
	ah = v
	goto h
aS:
	DC = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	Fn4827(m, DC)
	a = m.M
	b = m.StepsLeft
	DD = m.ExcPending
	if DD != 0 {
		goto a
	}
	DE = *(*int32)(unsafe.Add(a, uint32(c)+208))
	E = DE
	goto aN
aT:
	Dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Dy = *(*int32)(unsafe.Add(a, uint32(d)))
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Dz
	rz = 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Dy + rz
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Dx + rz
	m.StepsLeft = b - 1
	DA = Fn4346(m, c+208, 8429004, c - -64)
	a = m.M
	b = m.StepsLeft
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	goto aS
cz:
	kz = 0
	dj = kz
	dk = kz
	dl = h
	goto O
cA:
	m.StepsLeft = b - 1
	vr = Fn3032(m, f, 5, 1, 0)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	v = vr
	goto cB
cC:
	aY = 0
	m.StepsLeft = b - 1
	Fn3028(m, l4, 2, aY, aY, aY, aY, aY)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	goto cD
cE:
	aZ = 0
	goto cF
cG:
	vC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = vC
	goto G
cH:
	ch = 0
	goto cI
H:
	es = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if es != 0 {
		goto fA
	}
	eu = an
fB:
	m.StepsLeft = b - 1
	vN = Fn4905(m, c+1232, eu, 0)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	vP = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	ev = eu
	kO = kN
	kP = vP
fC:
	if an != 0 {
		goto fD
	}
fE:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(kR)+12)) = ev
	cj = ev + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(vQ) <= uint32(cj) {
		goto fF
	}
	kS = kR
fG:
	vU = 32
	*(*uint8)(unsafe.Add(a, uint32(cj+kS+15))) = uint8(vU)
	ez = w
	aa = cj
	goto cO
cK:
	vL = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if vL != 1145128264 {
		Z = w
		goto g
	}
	goto H
cJ:
	ep = ci + 16
	eq = 8525155
	kH = 3
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if kI == kJ {
		goto fI
	}
	kL = kI - kJ
fJ:
	if kL == 0 {
		goto H
	}
	Z = w
	goto g
fI:
	er = 1
	kK = kH - er
	if kK != 0 {
		ep = ep + er
		eq = eq + er
		kH = kK
		goto fH
	}
	kL = 0
	goto fJ
fA:
	kM = *(*int32)(unsafe.Add(a, uint32(es)+12))
	et = kM + an
	vM = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(et) < uint32(vM) {
		ev = et
		kO = es
		kP = kM
		goto fC
	}
	eu = et
	goto fB
fD:
	kQ = 16
	base.MemoryCopy(m, kO+kP+kQ, ci+kQ, an)
	goto fE
fF:
	m.StepsLeft = b - 1
	vR = Fn4905(m, c+1232, cj, 0)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	vT = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kS = vT
	goto fG
cL:
	ey = 4
	goto cN
cP:
	if l1&3 == 0 {
		ao = l1
		goto u
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if vZ == 0 {
		goto fK
	}
	cl = l1 + 1
	if cl&3 == 0 {
		ao = cl
		goto u
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if v0 == 0 {
		a0 = cl
		goto v
	}
	cm = l1 + 2
	if cm&3 == 0 {
		ao = cm
		goto u
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if v1 == 0 {
		a0 = cm
		goto v
	}
	kY = 3
	cn = l1 + kY
	if cn&kY == 0 {
		ao = cn
		goto u
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if v2 == 0 {
		a0 = cn
		goto v
	}
	eA = l1 + 4
	if eA&3 != 0 {
		a0 = eA
		goto v
	}
	ao = eA
u:
	kZ = ao - 5
	k0 = ao - 4
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = 4
	k2 = kZ + k1
	eB = k0 + k1
	k3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	k4 = -2139062144
	if (16843008-k3|k3)&k4 == k4 {
		kZ = k2
		k0 = eB
		goto fL
	}
	k5 = k2
	eC = eB
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = 1
	k7 = k5 + k6
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if v3 != 0 {
		k5 = k7
		eC = eC + k6
		goto fM
	}
	a0 = k7
v:
	co = a0 - l1
fN:
	cp = aa + co
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(v4) <= uint32(cp) {
		goto fO
	}
	k9 = aa
	la = ck
fP:
	if co == 0 {
		cv = cp
		goto I
	}
	base.MemoryCopy(m, k9+la+16, l1, co)
	cv = cp
	goto I
fK:
	co = 0
	goto fN
fO:
	m.StepsLeft = b - 1
	v5 = Fn4905(m, c+1232, cp, 0)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	v7 = *(*int32)(unsafe.Add(a, uint32(k8)+12))
	k9 = v7
	la = k8
	goto fP
aj:
	cs = aa + 1
	wc = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(wc) <= uint32(cs) {
		goto fQ
	}
	lf = ck
fR:
	wg = 47
	*(*uint8)(unsafe.Add(a, uint32(lf+cs+15))) = uint8(wg)
	ct = cs
	goto ak
cQ:
	m.StepsLeft = b - 1
	v9 = Fn4905(m, c+1232, cr, 0)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	wb = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	lc = wb
	ld = lb
	goto cR
fQ:
	m.StepsLeft = b - 1
	wd = Fn4905(m, c+1232, cs, 0)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	lf = wf
	goto fR
cT:
	m.StepsLeft = b - 1
	wj = Fn4905(m, c+1232, ap, 0)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	wl = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	lg = wl
	goto cU
cV:
	m.StepsLeft = b - 1
	wo = Fn4905(m, c+1232, cu, 0)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	wq = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	lk = wq
	ll = lj
	goto cW
al:
	lD = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	eM = lD + 11
	wM = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(eM) < uint32(wM) {
		eO = eL
		lF = eM
		lG = lD
		goto c1
	}
	eN = eM
	goto c0
cX:
	a1 = 0
	goto cY
cZ:
	if a2 == 0 {
		goto fS
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	eG = ls + 6
	ww = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(eG) < uint32(ww) {
		lu = a2
		lv = eG
		lw = ls
		goto fT
	}
	eH = eG
fU:
	m.StepsLeft = b - 1
	wx = Fn4905(m, c+1232, eH, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	wz = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	lu = lt
	lv = eH
	lw = wz
fT:
	lx = lu + lw
	wA = int32(*(*uint16)(unsafe.Add(a, _consts[150])))
	*(*uint16)(unsafe.Add(a, uint32(lx)+20)) = uint16(wA)
	wB = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(lx)+16)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(wC)+12)) = lv
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	if wD == 5 {
		goto fV
	}
	m.StepsLeft = b - 1
	E6 = Fn4569(m, a1)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	sN = E6
fW:
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = sN
	m.StepsLeft = b - 1
	Fn4908(m, c+1232, 8539001, c+144)
	a = m.M
	b = m.StepsLeft
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if eI == 0 {
		goto fX
	}
	ly = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = ly + 2
	wG = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(eJ) < uint32(wG) {
		lA = eI
		lB = eJ
		lC = ly
		goto fY
	}
	eK = eJ
fZ:
	m.StepsLeft = b - 1
	wH = Fn4905(m, c+1232, eK, 0)
	a = m.M
	b = m.StepsLeft
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	wJ = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	lA = lz
	lB = eK
	lC = wJ
fY:
	wK = 2573
	*(*uint16)(unsafe.Add(a, uint32(lA+lC)+16)) = uint16(wK)
	wL = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(wL)+12)) = lB
	goto c2
fS:
	eH = 6
	goto fU
fV:
	E5 = *(*float64)(unsafe.Add(a, uint32(a1)))
	sN = E5
	goto fW
fX:
	eK = 2
	goto fZ
K:
	ne = 0
	ab = ne
	ac = ne
	goto J
c3:
	a3 = 0
	goto c4
e:
	if i == 0 {
		goto K
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l9 == 0 {
		goto f0
	}
	eW = i + 16
	m.StepsLeft = b - 1
	p = Fn4882(m, eW, l9)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if xj&64 != 0 {
		goto f1
	}
	mc = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(mc) <= 1 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = mc - 1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	a6 = Fn4873(m, ar&-8+24)
	a = m.M
	b = m.StepsLeft
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = 94489280513
	md = a6 + 16
	if ar != 0 {
		goto f3
	}
f4:
	xo = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+md))) = uint8(xo)
	eX = ar
	r = a6
aU:
	e = r + 16
	a7 = e
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a7) < uint32(e+eX) {
		goto f6
	}
	if l6&5 == 0 {
		goto f7
	}
f8:
	if uint32(l6) < 8 {
		goto aV
	}
	mm = 8451647
	m.StepsLeft = b - 1
	mn = Fn6393(m, mm)
	a = m.M
	b = m.StepsLeft
	z = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if xD != 0 {
		goto f9
	}
	mq = 8490699
	m.StepsLeft = b - 1
	mr = Fn6393(m, mq)
	a = m.M
	b = m.StepsLeft
	A = e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if xJ != 0 {
		goto ga
	}
	if b8 != 0 {
		goto aV
	}
	mu = 8451641
	m.StepsLeft = b - 1
	mv = Fn6393(m, mu)
	a = m.M
	b = m.StepsLeft
	B = e
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if xP != 0 {
		goto gb
	}
aV:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if xV == 0 {
		goto gc
	}
	I = p
gd:
	my = e
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ax = Fn6401(m, my, 8558379)
	a = m.M
	b = m.StepsLeft
	mz = 0
	if base.B2i32(ax == mz)|base.B2i32(e == ax) != 0 {
		goto gf
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if xX != 10 {
		goto aW
	}
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(ax-2))))
	if xY != 13 {
		goto aW
	}
	fi = 1
gg:
	mA = e
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn6401(m, mA, 8558373)
	a = m.M
	b = m.StepsLeft
	mB = 0
	if base.B2i32(ay == mB)|base.B2i32(e == ay) != 0 {
		goto gi
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	if xZ != 10 {
		goto aX
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay-2))))
	if x0 != 13 {
		goto aX
	}
	mC = 1
gj:
	if mC != 0 {
		goto gk
	}
	fj = fi
gl:
	mD = e
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	az = Fn6401(m, mD, 8558455)
	a = m.M
	b = m.StepsLeft
	mE = 0
	if base.B2i32(az == mE)|base.B2i32(e == az) != 0 {
		goto gn
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	if x1 != 10 {
		goto aY
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(az-2))))
	if x2 != 13 {
		goto aY
	}
	mF = 1
gp:
	if mF != 0 {
		goto gq
	}
	fk = fj
gr:
	mG = e
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aA = Fn6401(m, mG, 8558409)
	a = m.M
	b = m.StepsLeft
	mH = 0
	if base.B2i32(aA == mH)|base.B2i32(e == aA) != 0 {
		goto gt
	}
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-1))))
	if x3 != 10 {
		goto aZ
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-2))))
	if x4 != 13 {
		goto aZ
	}
	mI = 1
gu:
	if mI != 0 {
		goto gv
	}
	fl = fk
gw:
	mJ = e
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aB = Fn6401(m, mJ, 8558461)
	a = m.M
	b = m.StepsLeft
	mK = 0
	if base.B2i32(aB == mK)|base.B2i32(e == aB) != 0 {
		goto gy
	}
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(aB-1))))
	if x5 != 10 {
		goto a0
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB-2))))
	if x6 != 13 {
		goto a0
	}
	mL = 1
gz:
	if mL != 0 {
		goto gA
	}
	fm = fl
gB:
	mM = e
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn6401(m, mM, 8558512)
	a = m.M
	b = m.StepsLeft
	mN = 0
	if base.B2i32(aC == mN)|base.B2i32(e == aC) != 0 {
		goto gD
	}
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC-1))))
	if x7 != 10 {
		goto a1
	}
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(aC-2))))
	if x8 != 13 {
		goto a1
	}
	mO = 1
gE:
	if mO != 0 {
		goto gF
	}
	fn = fm
gG:
	mP = e
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aD = Fn6401(m, mP, 8558391)
	a = m.M
	b = m.StepsLeft
	mQ = 0
	if base.B2i32(aD == mQ)|base.B2i32(e == aD) != 0 {
		goto gI
	}
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD-1))))
	if x9 != 10 {
		goto a2
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(aD-2))))
	if ya != 13 {
		goto a2
	}
	mR = 1
gJ:
	if mR != 0 {
		goto gK
	}
	V = fn
gL:
	if b8&am == 0 {
		s = r
		J = I
		D = V
		goto d
	}
	m.StepsLeft = b - 1
	aE = Fn6401(m, e, 8558403)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		s = r
		J = I
		D = V
		goto d
	}
	if aE != e {
		goto gM
	}
gN:
	mS = aE - r + I
	bi = aE
	cF = mS - 16
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= uint32(e) {
		goto a3
	}
	mT = bi - 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	if base.B2i32(mU != 32)&base.B2i32(mU != 9) != 0 {
		goto a3
	}
	bi = mT
	cF = cF - 1
	goto gO
c5:
	l8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	xf = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	if xf == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	xg = Fn1529(m, l8, 3)
	a = m.M
	b = m.StepsLeft
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	i = xg
	goto e
c6:
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	wX = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	wZ = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	cw = wY
	eR = wZ
	U = 0
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eR != 0 {
		goto gQ
	}
	if U == 0 {
		goto gR
	}
	eV = 0
	xa = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*uint8)(unsafe.Add(a, uint32(U+xa)+16)) = uint8(eV)
	lY = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if lY == eV {
		i = eV
		goto e
	}
	m.StepsLeft = b - 1
	cz = Fn1529(m, lY, 3)
	a = m.M
	b = m.StepsLeft
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if a4 == 0 {
		i = cz
		goto e
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if xc&64 != 0 {
		i = cz
		goto e
	}
	xd = *(*int32)(unsafe.Add(a, uint32(a4)))
	lZ = xd - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lZ
	if lZ != 0 {
		i = cz
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, a4)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	i = cz
	goto e
gQ:
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw+8))))
	if w0 == 6 {
		goto gS
	}
	lX = U
gT:
	cw = cw + (wX<<1&8 ^ 24)
	eR = eR - 1
	U = lX
	goto gP
gS:
	lM = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(lM)+12))
	if U != 0 {
		goto gU
	}
	eT = cx
gV:
	m.StepsLeft = b - 1
	w2 = Fn4905(m, c+208, eT, 0)
	a = m.M
	b = m.StepsLeft
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+208))
	w4 = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	cy = eT
	lP = lO
	lQ = w4
gW:
	if cx != 0 {
		goto gX
	}
gY:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(lS)+12)) = cy
	eU = cy + 2
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(w5) <= uint32(eU) {
		goto gZ
	}
	lU = lS
	lV = cy
g0:
	w9 = 2573
	*(*uint16)(unsafe.Add(a, uint32(lV+lU)+16)) = uint16(w9)
	lW = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(lW)+12)) = eU
	lX = lW
	goto gT
gU:
	lN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eS = lN + cx
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(eS) < uint32(w1) {
		cy = eS
		lP = U
		lQ = lN
		goto gW
	}
	eT = eS
	goto gV
gX:
	lR = 16
	base.MemoryCopy(m, lP+lQ+lR, lM+lR, cx)
	goto gY
gZ:
	m.StepsLeft = b - 1
	w6 = Fn4905(m, c+208, eU, 0)
	a = m.M
	b = m.StepsLeft
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(c)+208))
	w8 = *(*int32)(unsafe.Add(a, uint32(lT)+12))
	lU = lT
	lV = w8
	goto g0
gR:
	i = 0
	goto e
d:
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if yl&64 != 0 {
		goto a4
	}
	ym = *(*int32)(unsafe.Add(a, uint32(s)))
	nd = ym - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = nd
	if nd != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
a4:
	if D&4 != 0 {
		n = J
		q = D
		goto o
	}
	ab = J
	ac = D
	goto J
f0:
	ma = 0
	s = i
	J = ma
	D = ma
	goto d
f1:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	a5 = Fn4873(m, aq&-8+24)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a5))) = 94489280513
	mb = a5 + 16
	if aq != 0 {
		goto g1
	}
g2:
	xl = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+mb))) = uint8(xl)
	eX = aq
	r = a5
	goto aU
g1:
	base.MemoryCopy(m, mb, eW, aq)
	goto g2
f2:
	xm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eX = xm
	r = i
	goto aU
f3:
	base.MemoryCopy(m, md, eW, ar)
	goto f4
f6:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(xp)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(xq)
	a7 = a7 + 1
	goto f5
f7:
	me = 8468262
	m.StepsLeft = b - 1
	mf = Fn6393(m, me)
	a = m.M
	b = m.StepsLeft
	x = e
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if xr != 0 {
		goto g3
	}
	mi = 8483081
	m.StepsLeft = b - 1
	mj = Fn6393(m, mi)
	a = m.M
	b = m.StepsLeft
	y = e
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if xx != 0 {
		goto g4
	}
	goto f8
a5:
	m.StepsLeft = b - 1
	xw = Fn2680(m, x)
	a = m.M
	b = m.StepsLeft
	x = xw
	goto V
g3:
	m.StepsLeft = b - 1
	xs = Fn6395(m, x, me, mf)
	a = m.M
	b = m.StepsLeft
	if xs != 0 {
		goto a5
	}
	eY = x + mf
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if base.B2i32(eZ == 9)|base.B2i32(eZ == 32) != 0 {
		goto g6
	}
	if eZ != 58 {
		goto a5
	}
	mg = x
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a8 = Fn2680(m, mg)
	a = m.M
	b = m.StepsLeft
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if base.B2i32(e0 == 9)|base.B2i32(e0 == 32) != 0 {
		mg = a8
		goto g7
	}
	if e0 != 0 {
		as = x
		goto a6
	}
	a9 = x
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a9) <= uint32(e) {
		as = a9
		goto a6
	}
	mh = a9 - 1
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	switch xt - 10 {
	case 0, 3:
		a9 = mh
		goto g8
	default:
		as = a9
	}
a6:
	m.StepsLeft = b - 1
	xu = Fn6393(m, a8)
	a = m.M
	b = m.StepsLeft
	cA = xu + 1
	e1 = 0
	xv = base.B2i32(cA == e1)
	if xv == e1 {
		goto g9
	}
ha:
	if cA == e1 {
		x = as
		goto V
	}
	base.MemoryCopy(m, as, a8, cA)
	x = as
	goto V
g6:
	eY = eY + 1
	goto g5
g9:
	base.MemoryCopy(m, p+(as-e), p+(a8-e), cA)
	goto ha
a7:
	m.StepsLeft = b - 1
	xC = Fn2680(m, y)
	a = m.M
	b = m.StepsLeft
	y = xC
	goto W
g4:
	m.StepsLeft = b - 1
	xy = Fn6395(m, y, mi, mj)
	a = m.M
	b = m.StepsLeft
	if xy != 0 {
		goto a7
	}
	e2 = y + mj
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if base.B2i32(e3 == 9)|base.B2i32(e3 == 32) != 0 {
		goto hc
	}
	if e3 != 58 {
		goto a7
	}
	mk = y
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ba = Fn2680(m, mk)
	a = m.M
	b = m.StepsLeft
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if base.B2i32(e4 == 9)|base.B2i32(e4 == 32) != 0 {
		mk = ba
		goto hd
	}
	if e4 != 0 {
		at = y
		goto a8
	}
	bb = y
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bb) <= uint32(e) {
		at = bb
		goto a8
	}
	ml = bb - 1
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	switch xz - 10 {
	case 0, 3:
		bb = ml
		goto he
	default:
		at = bb
	}
a8:
	m.StepsLeft = b - 1
	xA = Fn6393(m, ba)
	a = m.M
	b = m.StepsLeft
	cB = xA + 1
	e5 = 0
	xB = base.B2i32(cB == e5)
	if xB == e5 {
		goto hf
	}
hg:
	if cB == e5 {
		y = at
		goto W
	}
	base.MemoryCopy(m, at, ba, cB)
	y = at
	goto W
hc:
	e2 = e2 + 1
	goto hb
hf:
	base.MemoryCopy(m, p+(at-e), p+(ba-e), cB)
	goto hg
a9:
	m.StepsLeft = b - 1
	xI = Fn2680(m, z)
	a = m.M
	b = m.StepsLeft
	z = xI
	goto S
f9:
	m.StepsLeft = b - 1
	xE = Fn6395(m, z, mm, mn)
	a = m.M
	b = m.StepsLeft
	if xE != 0 {
		goto a9
	}
	e6 = z + mn
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if base.B2i32(e7 == 9)|base.B2i32(e7 == 32) != 0 {
		goto hi
	}
	if e7 != 58 {
		goto a9
	}
	mo = z
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bc = Fn2680(m, mo)
	a = m.M
	b = m.StepsLeft
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if base.B2i32(e8 == 9)|base.B2i32(e8 == 32) != 0 {
		mo = bc
		goto hj
	}
	if e8 != 0 {
		au = z
		goto ba
	}
	bd = z
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bd) <= uint32(e) {
		au = bd
		goto ba
	}
	mp = bd - 1
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(mp))))
	switch xF - 10 {
	case 0, 3:
		bd = mp
		goto hk
	default:
		au = bd
	}
ba:
	m.StepsLeft = b - 1
	xG = Fn6393(m, bc)
	a = m.M
	b = m.StepsLeft
	cC = xG + 1
	e9 = 0
	xH = base.B2i32(cC == e9)
	if xH == e9 {
		goto hl
	}
hm:
	if cC == e9 {
		z = au
		goto S
	}
	base.MemoryCopy(m, au, bc, cC)
	z = au
	goto S
hi:
	e6 = e6 + 1
	goto hh
hl:
	base.MemoryCopy(m, p+(au-e), p+(bc-e), cC)
	goto hm
bb:
	m.StepsLeft = b - 1
	xO = Fn2680(m, A)
	a = m.M
	b = m.StepsLeft
	A = xO
	goto T
ga:
	m.StepsLeft = b - 1
	xK = Fn6395(m, A, mq, mr)
	a = m.M
	b = m.StepsLeft
	if xK != 0 {
		goto bb
	}
	fa = A + mr
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if base.B2i32(fb == 9)|base.B2i32(fb == 32) != 0 {
		goto ho
	}
	if fb != 58 {
		goto bb
	}
	ms = A
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	be = Fn2680(m, ms)
	a = m.M
	b = m.StepsLeft
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if base.B2i32(fc == 9)|base.B2i32(fc == 32) != 0 {
		ms = be
		goto hp
	}
	if fc != 0 {
		av = A
		goto bc
	}
	bf = A
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bf) <= uint32(e) {
		av = bf
		goto bc
	}
	mt = bf - 1
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
	switch xL - 10 {
	case 0, 3:
		bf = mt
		goto hq
	default:
		av = bf
	}
bc:
	m.StepsLeft = b - 1
	xM = Fn6393(m, be)
	a = m.M
	b = m.StepsLeft
	cD = xM + 1
	fd = 0
	xN = base.B2i32(cD == fd)
	if xN == fd {
		goto hr
	}
hs:
	if cD == fd {
		A = av
		goto T
	}
	base.MemoryCopy(m, av, be, cD)
	A = av
	goto T
ho:
	fa = fa + 1
	goto hn
hr:
	base.MemoryCopy(m, p+(av-e), p+(be-e), cD)
	goto hs
bd:
	m.StepsLeft = b - 1
	xU = Fn2680(m, B)
	a = m.M
	b = m.StepsLeft
	B = xU
	goto U
gb:
	m.StepsLeft = b - 1
	xQ = Fn6395(m, B, mu, mv)
	a = m.M
	b = m.StepsLeft
	if xQ != 0 {
		goto bd
	}
	fe = B + mv
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if base.B2i32(ff == 9)|base.B2i32(ff == 32) != 0 {
		goto hu
	}
	if ff != 58 {
		goto bd
	}
	mw = B
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bg = Fn2680(m, mw)
	a = m.M
	b = m.StepsLeft
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if base.B2i32(fg == 9)|base.B2i32(fg == 32) != 0 {
		mw = bg
		goto hv
	}
	if fg != 0 {
		aw = B
		goto be
	}
	bh = B
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bh) <= uint32(e) {
		aw = bh
		goto be
	}
	mx = bh - 1
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	switch xR - 10 {
	case 0, 3:
		bh = mx
		goto hw
	default:
		aw = bh
	}
be:
	m.StepsLeft = b - 1
	xS = Fn6393(m, bg)
	a = m.M
	b = m.StepsLeft
	cE = xS + 1
	fh = 0
	xT = base.B2i32(cE == fh)
	if xT == fh {
		goto hx
	}
hy:
	if cE == fh {
		B = aw
		goto U
	}
	base.MemoryCopy(m, aw, bg, cE)
	B = aw
	goto U
hu:
	fe = fe + 1
	goto ht
hx:
	base.MemoryCopy(m, p+(aw-e), p+(bg-e), cE)
	goto hy
gc:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	I = 0
	goto gd
aW:
	my = ax + 1
	goto ge
gf:
	fi = base.B2i32(ax != mz)
	goto gg
aX:
	mA = ay + 1
	goto gh
gi:
	mC = base.B2i32(ay != mB)
	goto gj
gk:
	fj = fi | 2
	goto gl
aY:
	mD = az + 1
	goto gm
gn:
	mF = base.B2i32(az != mE)
	goto gp
gq:
	fk = fj | 8
	goto gr
aZ:
	mG = aA + 1
	goto gs
gt:
	mI = base.B2i32(aA != mH)
	goto gu
gv:
	fl = fk | 4
	goto gw
a0:
	mJ = aB + 1
	goto gx
gy:
	mL = base.B2i32(aB != mK)
	goto gz
gA:
	fm = fl | 16
	goto gB
a1:
	mM = aC + 1
	goto gC
gD:
	mO = base.B2i32(aC != mN)
	goto gE
gF:
	fn = fm | 32
	goto gG
a2:
	mP = aD + 1
	goto gH
gI:
	mR = base.B2i32(aD != mQ)
	goto gJ
gK:
	V = fn | 64
	goto gL
gM:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(aE-1))))
	if yb != 10 {
		s = r
		J = I
		D = V
		goto d
	}
	goto gN
hz:
	cG = aE + 20
	fo = mS + 4
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	switch fp - 10 {
	case 0, 3:
		goto bf
	case 1, 2:
		goto hB
	default:
	}
	if fp == 0 {
		goto bf
	}
hB:
	mV = 1
	cG = cG + mV
	fo = fo + mV
	goto hA
a3:
	goto hz
hC:
	C = cG
	fq = fo
	mW = fp
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = mW & 255
	switch mX - 10 {
	case 0, 3:
		goto hE
	case 1, 2:
		goto hF
	default:
	}
	if mX == 0 {
		goto hG
	}
hF:
	if C&3 == 0 {
		aF = C
		goto w
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if yd == 0 {
		goto hH
	}
	cH = C + 1
	if cH&3 == 0 {
		aF = cH
		goto w
	}
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if ye == 0 {
		bj = cH
		goto x
	}
	cI = C + 2
	if cI&3 == 0 {
		aF = cI
		goto w
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if yf == 0 {
		bj = cI
		goto x
	}
	m0 = 3
	cJ = C + m0
	if cJ&m0 == 0 {
		aF = cJ
		goto w
	}
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if yg == 0 {
		bj = cJ
		goto x
	}
	fr = C + 4
	if fr&3 != 0 {
		bj = fr
		goto x
	}
	aF = fr
w:
	m1 = aF - 5
	m2 = aF - 4
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = 4
	m4 = m1 + m3
	fs = m2 + m3
	m5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	m6 = -2139062144
	if (16843008-m5|m5)&m6 == m6 {
		m1 = m4
		m2 = fs
		goto hI
	}
	m7 = m4
	ft = fs
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = 1
	m9 = m7 + m8
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if yh != 0 {
		m7 = m9
		ft = ft + m8
		goto hJ
	}
	bj = m9
x:
	na = bj - C
hK:
	nb = na + 1
	if nb == 0 {
		s = r
		J = I
		D = V
		goto d
	}
	base.MemoryCopy(m, cF, fq, nb)
	s = r
	J = I
	D = V
	goto d
bf:
	goto hC
hG:
	if bi != e {
		goto hL
	}
	m.StepsLeft = b - 1
	Fn4827(m, I)
	a = m.M
	b = m.StepsLeft
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	s = r
	J = 0
	D = V
	goto d
hE:
	mY = 1
	mZ = C + mY
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	C = mZ
	fq = fq + mY
	mW = yc
	goto hD
hH:
	na = 0
	goto hK
hL:
	fu = bi
	fv = cF
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fu) <= uint32(e) {
		goto hN
	}
	nc = fu - 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	switch yi - 10 {
	case 0, 3:
		goto hO
	default:
	}
hN:
	yj = 0
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(yj)
	s = r
	J = I
	D = V
	goto d
hO:
	fu = nc
	fv = fv - 1
	goto hM
c7:
	nf = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = nf + cK
	yr = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(fy) < uint32(yr) {
		nh = fy
		ni = fx
		nj = nf
		goto c9
	}
	fz = fy
	goto c8
da:
	nk = 16
	base.MemoryCopy(m, ni+nj+nk, fw+nk, cK)
	goto db
dc:
	fC = 1
	goto de
hP:
	yU = *(*int32)(unsafe.Add(a, _consts[152]))
	cM = yU
	goto di
df:
	m.StepsLeft = b - 1
	fE = Fn2675(m, nn)
	a = m.M
	b = m.StepsLeft
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if fF != 0 {
		goto hQ
	}
	fH = cL
hR:
	m.StepsLeft = b - 1
	yF = Fn4905(m, c+208, fH, 0)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+208))
	yH = *(*int32)(unsafe.Add(a, uint32(np)+12))
	nq = fH
	nr = np
	ns = yH
hS:
	if cL != 0 {
		goto hT
	}
hU:
	yI = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(yI)+12)) = nq
	m.StepsLeft = b - 1
	Fn4827(m, fE)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if nu == 0 {
		goto hP
	}
	fI = nu
	goto dg
hQ:
	no = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fG = no + cL
	yE = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(fG) < uint32(yE) {
		nq = fG
		nr = fF
		ns = no
		goto hS
	}
	fH = fG
	goto hR
hT:
	nt = 16
	base.MemoryCopy(m, nr+ns+nt, fE+nt, cL)
	goto hU
dh:
	fM = t
	goto am
an:
	m.StepsLeft = b - 1
	ad = Fn4873(m, K&-8+24)
	a = m.M
	b = m.StepsLeft
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	nv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(K) < uint32(nv) {
		goto hV
	}
	nw = nv
hW:
	nx = nw + 1
	if nx != 0 {
		goto hX
	}
hY:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if yR&64 != 0 {
		fK = ad
		fL = K
		goto ao
	}
	yS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = yS - 1
	yT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fK = ad
	fL = yT
	goto ao
hV:
	nw = K
	goto hW
hX:
	ny = 16
	base.MemoryCopy(m, ad+ny, t+ny, nx)
	goto hY
dj:
	fP = 21
	goto dl
dm:
	m.StepsLeft = b - 1
	y1 = Fn4905(m, c+1232, bm, 0)
	a = m.M
	b = m.StepsLeft
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	y3 = *(*int32)(unsafe.Add(a, uint32(nE)+12))
	nF = nE
	nG = y3
	goto dn
do:
	nH = 16
	base.MemoryCopy(m, nF+nG+nH, bl+nH, fR)
	goto dp
dq:
	m.StepsLeft = b - 1
	y5 = Fn4905(m, c+1232, fS, 0)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	y7 = *(*int32)(unsafe.Add(a, uint32(nJ)+12))
	nK = nJ
	nL = y7
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn6405(m, bl)
	a = m.M
	b = m.StepsLeft
	n = ab
	q = ac
	goto o
dt:
	fV = 6
	goto dv
dw:
	fY = 2
	goto dy
dz:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fZ == 0 {
		goto hZ
	}
	nY = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	f0 = nY + 6
	zu = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f0) < uint32(zu) {
		cP = f0
		n0 = fZ
		n1 = nY
		goto h0
	}
	f1 = f0
h1:
	m.StepsLeft = b - 1
	zv = Fn4905(m, c+1232, f1, 0)
	a = m.M
	b = m.StepsLeft
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zx = *(*int32)(unsafe.Add(a, uint32(nZ)+12))
	cP = f1
	n0 = nZ
	n1 = zx
h0:
	n2 = n0 + n1
	zy = int32(*(*uint16)(unsafe.Add(a, _consts[153])))
	*(*uint16)(unsafe.Add(a, uint32(n2)+20)) = uint16(zy)
	zz = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(n2)+16)) = zz
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(n3)+12)) = cP
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(n4)+12))
	cQ = f2 + cP
	zA = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zA) <= uint32(cQ) {
		goto h2
	}
	n6 = cP
	n7 = n3
h3:
	if f2 != 0 {
		goto h4
	}
h5:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am != 0 {
		goto h6
	}
	if base.B2i32(cR == 0)|base.B2i32(cR == 80) != 0 {
		bp = bo
		goto X
	}
h7:
	cS = cQ + 1
	zE = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zE) <= uint32(cS) {
		goto h8
	}
	n9 = bo
h9:
	zI = 58
	*(*uint8)(unsafe.Add(a, uint32(n9+cS+15))) = uint8(zI)
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = cS
	zJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(oa)
	cT = zJ
	f4 = c + 208
	ob = oa
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 10
	od = base.I32_div_u_s(cT, oc)
	zK = cT - od*oc | 48
	*(*uint8)(unsafe.Add(a, uint32(f4+30))) = uint8(zK)
	oe = 1
	of = f4 - oe
	cU = ob + oe
	if 9 < uint32(cT) {
		cT = od
		f4 = of
		ob = cU
		goto ia
	}
	og = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	f5 = og + cU
	zL = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zL) <= uint32(f5) {
		goto ib
	}
	oi = og
	oj = f3
ic:
	if cU != 0 {
		goto id
	}
ie:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ok)+12)) = f5
	bp = ok
X:
	ol = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	f6 = ol + 2
	zP = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zP) <= uint32(f6) {
		goto ig
	}
	on = bp
	oo = ol
ih:
	zT = 2573
	*(*uint16)(unsafe.Add(a, uint32(on+oo)+16)) = uint16(zT)
	zU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(zU)+12)) = f6
	goto dA
hZ:
	f1 = 6
	goto h1
h2:
	m.StepsLeft = b - 1
	zB = Fn4905(m, c+1232, cQ, 0)
	a = m.M
	b = m.StepsLeft
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zD = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	n6 = zD
	n7 = n5
	goto h3
h4:
	n8 = 16
	base.MemoryCopy(m, n6+n7+n8, n4+n8, f2)
	goto h5
h6:
	if cR == 0 {
		bp = bo
		goto X
	}
	if cR != 443 {
		goto h7
	}
	bp = bo
	goto X
h8:
	m.StepsLeft = b - 1
	zF = Fn4905(m, c+1232, cS, 0)
	a = m.M
	b = m.StepsLeft
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	n9 = zH
	goto h9
ib:
	m.StepsLeft = b - 1
	zM = Fn4905(m, c+1232, f5, 0)
	a = m.M
	b = m.StepsLeft
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zO = *(*int32)(unsafe.Add(a, uint32(oh)+12))
	oi = zO
	oj = oh
	goto ic
id:
	base.MemoryCopy(m, oi+oj+16, of+31, cU)
	goto ie
ig:
	m.StepsLeft = b - 1
	zQ = Fn4905(m, c+1232, f6, 0)
	a = m.M
	b = m.StepsLeft
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zS = *(*int32)(unsafe.Add(a, uint32(om)+12))
	on = om
	oo = zS
	goto ih
dB:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if f7 == 0 {
		goto ii
	}
	op = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f8 = op + 19
	zV = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f8) < uint32(zV) {
		ga = f7
		or = f8
		os = op
		goto ij
	}
	f9 = f8
ik:
	m.StepsLeft = b - 1
	zW = Fn4905(m, c+1232, f9, 0)
	a = m.M
	b = m.StepsLeft
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zY = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	ga = oq
	or = f9
	os = zY
ij:
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = or
	gb = ga + os
	zZ = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(gb)+31)) = zZ
	EW = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(gb)+24)) = EW
	EX = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(gb)+16)) = EX
	goto dC
ii:
	f9 = 19
	goto ik
dD:
	cV = 0
	goto dE
dG:
	gf = 12
	goto dI
dJ:
	gj = 2
	goto dL
dM:
	gk = 0
	if j&(base.B2i32(q&16 == gk)&base.B2i32(oH != gk)) == gk {
		goto y
	}
	oI = 8444833
	oJ = 8404258
	Aj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	Ak = Fn6393(m, oI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oK = Fn4402(m, Aj, oI, Ak)
	a = m.M
	b = m.StepsLeft
	if oK == 0 {
		goto il
	}
	Al = *(*int32)(unsafe.Add(a, uint32(oK)))
	m.StepsLeft = b - 1
	Am = Fn6393(m, oJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	An = Fn4402(m, Al, oJ, Am)
	a = m.M
	b = m.StepsLeft
	bq = An
im:
	if bq == 0 {
		goto y
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if Ao != 6 {
		goto y
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(bq)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+12))
	if Aq == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if gl == 0 {
		goto in
	}
	oL = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	gm = oL + 16
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gm) < uint32(Ar) {
		oN = gm
		oO = oL
		br = gl
		goto io
	}
	gn = gm
ip:
	m.StepsLeft = b - 1
	As = Fn4905(m, c+1232, gn, 0)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Au = *(*int32)(unsafe.Add(a, uint32(oM)+12))
	oN = gn
	oO = Au
	br = oM
io:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = oN
	oP = 0
	oQ = oO + br
	EZ = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(oQ)+24)) = EZ
	E0 = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(oQ)+16)) = E0
	Av = *(*int32)(unsafe.Add(a, uint32(bq)))
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(oP)
	cW = Aw
	gp = c + 208
	oR = oP
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = 10
	oT = base.I32_div_u_s(cW, oS)
	Ax = cW - oT*oS | 48
	*(*uint8)(unsafe.Add(a, uint32(gp+30))) = uint8(Ax)
	oU = 1
	oV = gp - oU
	cX = oR + oU
	if 9 < uint32(cW) {
		cW = oT
		gp = oV
		oR = cX
		goto iq
	}
	oW = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = oW + cX
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(Ay) <= uint32(bs) {
		goto ir
	}
	oY = oW
	oZ = br
is:
	if cX != 0 {
		goto it
	}
iu:
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(o0)+12)) = bs
	gq = bs + 2
	AC = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(AC) <= uint32(gq) {
		goto iv
	}
	o2 = o0
	o3 = bs
iw:
	AG = 2573
	*(*uint16)(unsafe.Add(a, uint32(o2+o3)+16)) = uint16(AG)
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(o4)+12)) = gq
	cY = o4
	o5 = q | 16
ix:
	if n&3 == 0 {
		aG = n
		goto z
	}
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if AI == 0 {
		goto iy
	}
	cZ = n + 1
	if cZ&3 == 0 {
		aG = cZ
		goto z
	}
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if AJ == 0 {
		bt = cZ
		goto A
	}
	c0 = n + 2
	if c0&3 == 0 {
		aG = c0
		goto z
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if AK == 0 {
		bt = c0
		goto A
	}
	o6 = 3
	c1 = n + o6
	if c1&o6 == 0 {
		aG = c1
		goto z
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if AL == 0 {
		bt = c1
		goto A
	}
	gr = n + 4
	if gr&3 != 0 {
		bt = gr
		goto A
	}
	aG = gr
z:
	o7 = aG - 5
	o8 = aG - 4
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = 4
	pa = o7 + o9
	gs = o8 + o9
	pb = *(*int32)(unsafe.Add(a, uint32(gs)))
	pc = -2139062144
	if (16843008-pb|pb)&pc == pc {
		o7 = pa
		o8 = gs
		goto iz
	}
	pd = pa
	gt = gs
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = 1
	pf = pd + pe
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if AM != 0 {
		pd = pf
		gt = gt + pe
		goto iA
	}
	bt = pf
A:
	bu = bt - n
iB:
	if cY != 0 {
		goto iC
	}
	gv = bu
iD:
	m.StepsLeft = b - 1
	AO = Fn4905(m, c+1232, gv, 0)
	a = m.M
	b = m.StepsLeft
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	AQ = *(*int32)(unsafe.Add(a, uint32(ph)+12))
	c2 = gv
	pi = ph
	pj = AQ
iE:
	if bu != 0 {
		goto iF
	}
iG:
	pk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(pk)+12)) = c2
	gw = c2 + 2
	AR = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(AR) <= uint32(gw) {
		goto iH
	}
	pm = pk
	pn = c2
iI:
	AV = 2573
	*(*uint16)(unsafe.Add(a, uint32(pn+pm)+16)) = uint16(AV)
	AW = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(AW)+12)) = gw
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	gx = o5
	goto dN
y:
	AH = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cY = AH
	o5 = q
	goto ix
il:
	bq = 0
	goto im
in:
	gn = 16
	goto ip
ir:
	m.StepsLeft = b - 1
	Az = Fn4905(m, c+1232, bs, 0)
	a = m.M
	b = m.StepsLeft
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	AB = *(*int32)(unsafe.Add(a, uint32(oX)+12))
	oY = AB
	oZ = oX
	goto is
it:
	base.MemoryCopy(m, oY+oZ+16, oV+31, cX)
	goto iu
iv:
	m.StepsLeft = b - 1
	AD = Fn4905(m, c+1232, gq, 0)
	a = m.M
	b = m.StepsLeft
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	AF = *(*int32)(unsafe.Add(a, uint32(o1)+12))
	o2 = o1
	o3 = AF
	goto iw
iy:
	bu = 0
	goto iB
iC:
	pg = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	gu = pg + bu
	AN = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gu) < uint32(AN) {
		c2 = gu
		pi = cY
		pj = pg
		goto iE
	}
	gv = gu
	goto iD
iF:
	base.MemoryCopy(m, pi+pj+16, n, bu)
	goto iG
iH:
	m.StepsLeft = b - 1
	AS = Fn4905(m, c+1232, gw, 0)
	a = m.M
	b = m.StepsLeft
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	pl = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	AU = *(*int32)(unsafe.Add(a, uint32(pl)+12))
	pm = pl
	pn = AU
	goto iI
p:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if gI == 0 {
		goto iJ
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = p2 + 2
	BB = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gJ) < uint32(BB) {
		p4 = gJ
		p5 = gI
		p6 = p2
		goto iK
	}
	gK = gJ
iL:
	m.StepsLeft = b - 1
	BC = Fn4905(m, c+1232, gK, 0)
	a = m.M
	b = m.StepsLeft
	BD = m.ExcPending
	if BD != 0 {
		goto a
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	BE = *(*int32)(unsafe.Add(a, uint32(p3)+12))
	p4 = gK
	p5 = p3
	p6 = BE
iK:
	BF = 2573
	*(*uint16)(unsafe.Add(a, uint32(p5+p6)+16)) = uint16(BF)
	c9 = p4
	goto as
dO:
	aH = 0
	goto dP
dQ:
	if c3 != 0 {
		goto iM
	}
	gz = ps
iN:
	m.StepsLeft = b - 1
	A7 = Fn4905(m, c+1232, gz, 0)
	a = m.M
	b = m.StepsLeft
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	A9 = *(*int32)(unsafe.Add(a, uint32(pu)+12))
	pv = gz
	pw = A9
	bv = pu
iO:
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = pv
	px = 0
	py = pw + bv
	E1 = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(py)+24)) = E1
	E2 = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(py)+16)) = E2
	Ba = *(*int32)(unsafe.Add(a, uint32(aH)))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(px)
	c4 = Bb
	gA = c + 208
	pz = px
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = 10
	pB = base.I32_div_u_s(c4, pA)
	Bc = c4 - pB*pA | 48
	*(*uint8)(unsafe.Add(a, uint32(gA+30))) = uint8(Bc)
	pC = 1
	pD = gA - pC
	c5 = pz + pC
	if 9 < uint32(c4) {
		c4 = pB
		gA = pD
		pz = c5
		goto iP
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = pE + c5
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(Bd) <= uint32(bw) {
		goto iQ
	}
	pG = pE
	pH = bv
iR:
	if c5 != 0 {
		goto iS
	}
iT:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(pI)+12)) = bw
	gB = bw + 2
	Bh = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(Bh) <= uint32(gB) {
		goto iU
	}
	pK = pI
	pL = bw
iV:
	Bl = 2573
	*(*uint16)(unsafe.Add(a, uint32(pK+pL)+16)) = uint16(Bl)
	pM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(pM)+12)) = gB
	bx = pM
	goto dR
iM:
	pt = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	gy = pt + 16
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gy) < uint32(A6) {
		pv = gy
		pw = pt
		bv = c3
		goto iO
	}
	gz = gy
	goto iN
iQ:
	m.StepsLeft = b - 1
	Be = Fn4905(m, c+1232, bw, 0)
	a = m.M
	b = m.StepsLeft
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Bg = *(*int32)(unsafe.Add(a, uint32(pF)+12))
	pG = Bg
	pH = pF
	goto iR
iS:
	base.MemoryCopy(m, pG+pH+16, pD+31, c5)
	goto iT
iU:
	m.StepsLeft = b - 1
	Bi = Fn4905(m, c+1232, gB, 0)
	a = m.M
	b = m.StepsLeft
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Bk = *(*int32)(unsafe.Add(a, uint32(pJ)+12))
	pK = pJ
	pL = Bk
	goto iV
dS:
	if bx == 0 {
		goto iW
	}
	pN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	gC = pN + 49
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(gC) < uint32(Bm) {
		pP = gC
		pQ = pN
		gE = bx
		goto iX
	}
	gD = gC
iY:
	m.StepsLeft = b - 1
	Bn = Fn4905(m, c+1232, gD, 0)
	a = m.M
	b = m.StepsLeft
	Bo = m.ExcPending
	if Bo != 0 {
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	Bp = *(*int32)(unsafe.Add(a, uint32(pO)+12))
	pP = gD
	pQ = Bp
	gE = pO
iX:
	base.MemoryCopy(m, pQ+gE+16, int32(8593295), int32(49))
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = pP
	pR = 0
	m.StepsLeft = b - 1
	Fn2960(m, l0, l4, l3, 8, pR, 63, 8510862, pR)
	a = m.M
	b = m.StepsLeft
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	Br = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	c6 = Br
	goto dT
iW:
	gD = 49
	goto iY
dU:
	gG = 2
	goto dW
dX:
	m.StepsLeft = b - 1
	By = Fn4905(m, c+1232, c8, 0)
	a = m.M
	b = m.StepsLeft
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	BA = *(*int32)(unsafe.Add(a, uint32(pY)+12))
	pZ = BA
	p0 = pY
	goto dY
iJ:
	gK = 2
	goto iL
dZ:
	m.StepsLeft = b - 1
	BJ = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l7))) = BJ
	goto d0
at:
	m.StepsLeft = b - 1
	Du = Fn3023(m, f, 3)
	a = m.M
	b = m.StepsLeft
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	ry = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 60, 8578482, ry)
	a = m.M
	b = m.StepsLeft
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	dj = ry
	dk = L
	dl = v
	goto O
d1:
	gM = p8 | 9
iZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = gM + 1
	gN = int32(*(*int8)(unsafe.Add(a, uint32(gM))))
	p9 = gN & 255
	if base.B2i32(p9 == 32)|base.B2i32(4294967290 < uint32(gN-14)) != 0 {
		gM = da
		goto iZ
	}
	qa = 1
	switch p9 - 43 {
	case 0:
		qb = qa
		goto bg
	default:
	case 2:
		goto i0
	}
	qc = da - 1
	qd = gN
	qe = qa
i1:
	qf = 0
	qg = qd - 48
	if uint32(qg) <= 9 {
		goto i2
	}
	gP = qf
i3:
	if qe != 0 {
		goto i4
	}
	qm = gP
i5:
	db = qm
	goto d2
bg:
	BQ = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	qc = da
	qd = BQ
	qe = qb
	goto i1
i0:
	qb = 0
	goto bg
i2:
	gO = qc + 1
	qh = qg
	qi = qf
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = 10
	qk = qi*qj - qh
	BR = int32(*(*int8)(unsafe.Add(a, uint32(gO))))
	ql = BR - 48
	if uint32(ql) < uint32(qj) {
		gO = gO + 1
		qh = ql
		qi = qk
		goto i6
	}
	gP = qk
	goto i3
i4:
	qm = 0 - gP
	goto i5
d3:
	gQ = 0
	goto d4
d7:
	if j == 0 {
		g5 = dd
		goto aw
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Cf == 0 {
		g6 = gS
		bB = dd
		goto ax
	}
	qP = 0
	m.StepsLeft = b - 1
	Fn3028(m, l4, 10, 2, c+1264, 403, qP, qP)
	a = m.M
	b = m.StepsLeft
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	g5 = dd
	goto aw
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	BZ = Fn3031(m, f)
	a = m.M
	b = m.StepsLeft
	B0 = m.ExcPending
	if B0 != 0 {
		goto a
	}
	if BZ != 0 {
		goto bh
	}
	qq = c + 1264
	m.StepsLeft = b - 1
	B1 = Fn3038(m, f, qq, 127, c+204)
	a = m.M
	b = m.StepsLeft
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	if B1 == 0 {
		goto bh
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if uint32(qr) < 6 {
		goto M
	}
	qs = 8562927
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(qq))))
	if qt != 0 {
		goto i7
	}
	qx = qs
i8:
	gX = qx
	gY = 0
bi:
	m.StepsLeft = b - 1
	B5 = Fn6299(m, gY)
	a = m.M
	b = m.StepsLeft
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	m.StepsLeft = b - 1
	B7 = Fn6299(m, B6)
	a = m.M
	b = m.StepsLeft
	if B5-B7 != 0 {
		goto M
	}
	gZ = qr
i9:
	if uint32(gZ) < 10 {
		qN = gZ
		g4 = 0
		goto d8
	}
	g0 = c + 1264 | 9
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = g0 + 1
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(g0))))
	qy = g1 & 255
	if base.B2i32(qy == 32)|base.B2i32(4294967290 < uint32(g1-14)) != 0 {
		g0 = dc
		goto ja
	}
	qz = 1
	switch qy - 43 {
	case 0:
		qA = qz
		goto bj
	default:
	case 2:
		goto jb
	}
	qB = dc - 1
	qC = g1
	qD = qz
jc:
	qE = 0
	qF = qC - 48
	if uint32(qF) <= 9 {
		goto jd
	}
	g3 = qE
je:
	if qD != 0 {
		goto jf
	}
	qL = g3
jg:
	bA = qL
	goto d5
jh:
	B8 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	gZ = B8
	goto i9
bh:
	goto jh
i7:
	gT = c + 1265
	by = qs
	gU = 5
	bz = qt
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	qu = 0
	if base.B2i32(gV == qu)|base.B2i32(gU == qu) != 0 {
		gX = by
		gY = bz
		goto bi
	}
	if bz != gV {
		goto jj
	}
jk:
	gW = 1
	qv = by + gW
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if qw != 0 {
		gT = gT + gW
		by = qv
		gU = gU - gW
		bz = qw
		goto ji
	}
	qx = qv
	goto i8
jj:
	m.StepsLeft = b - 1
	B3 = Fn6299(m, bz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B4 = Fn6299(m, gV)
	a = m.M
	b = m.StepsLeft
	if B3 != B4 {
		gX = by
		gY = bz
		goto bi
	}
	goto jk
bj:
	B9 = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	qB = dc
	qC = B9
	qD = qA
	goto jc
jb:
	qA = 0
	goto bj
jd:
	g2 = qB + 1
	qG = qF
	qH = qE
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qI = 10
	qJ = qH*qI - qG
	Ca = int32(*(*int8)(unsafe.Add(a, uint32(g2))))
	qK = Ca - 48
	if uint32(qK) < uint32(qI) {
		g2 = g2 + 1
		qG = qK
		qH = qJ
		goto jl
	}
	g3 = qJ
	goto je
jf:
	qL = 0 - g3
	goto jg
d6:
	g6 = 1
	bB = bA
	goto ax
d9:
	Cc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(Cc)
	goto ea
ay:
	g8 = 0
	m.StepsLeft = b - 1
	Cj = Fn3038(m, f, g8, g8, g8)
	a = m.M
	b = m.StepsLeft
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, Cj)
	a = m.M
	b = m.StepsLeft
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(c)+204))
	W = Cm
	goto N
eb:
	W = 0
	goto N
ec:
	base.MemoryCopy(m, qS, c+1264, W)
	goto ed
jm:
	CL = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if CL != 0 {
		goto jn
	}
jo:
	if g6&1 != 0 {
		goto jp
	}
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if CQ != 1 {
		X = N
		g = f
		af = d
		ag = L
		ah = v
		goto h
	}
jq:
	if gS&base.B2i32(ez < 2) != 0 {
		X = N
		g = f
		af = d
		ag = L
		ah = v
		goto h
	}
	q3 = 0
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if base.B2i32(j == q3)|base.B2i32(q4 == q3) != 0 {
		goto bk
	}
	CR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if CR == 0 {
		goto bk
	}
	di = 0
	m.StepsLeft = b - 1
	Fn3028(m, l4, 6, di, q4, di, di, di)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
bk:
	m.StepsLeft = b - 1
	CT = Fn3023(m, f, 3)
	a = m.M
	b = m.StepsLeft
	CU = m.ExcPending
	if CU != 0 {
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q5 != 0 {
		goto jr
	}
js:
	l = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if l != 0 {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 1264
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 60, 8432651, c+16)
	a = m.M
	b = m.StepsLeft
	Dt = m.ExcPending
	if Dt != 0 {
		goto a
	}
	dj = N
	dk = L
	dl = v
	goto O
q:
	goto jm
ee:
	m.StepsLeft = b - 1
	Fn4827(m, bD)
	a = m.M
	b = m.StepsLeft
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
	goto ef
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+208))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if ha != 0 {
		goto ju
	}
	hc = dh
jv:
	m.StepsLeft = b - 1
	CH = Fn4905(m, c+1416, hc, 0)
	a = m.M
	b = m.StepsLeft
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	qY = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	CJ = *(*int32)(unsafe.Add(a, uint32(qY)+12))
	qZ = hc
	q0 = qY
	q1 = CJ
jw:
	if dh != 0 {
		goto jx
	}
jy:
	CK = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	*(*int32)(unsafe.Add(a, uint32(CK)+12)) = qZ
	bD = k
	goto az
ej:
	if qU != 0 {
		N = k
		goto q
	}
	goto bl
eh:
	if base.B2i32(g9 == 9)|base.B2i32(g9 == 32) != 0 {
		sd = 8578534
		goto aM
	}
	qV = c + 208
	CE = *(*int32)(unsafe.Add(a, uint32(qV)))
	ae = CE + k - 1
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32(ae) < uint32(k) {
		goto jA
	}
	switch df - 9 {
	case 0:
		goto Y
	case 1, 4:
		goto jB
	case 2, 3:
		goto jC
	default:
	}
	if df == 32 {
		goto Y
	}
jC:
	dg = ae + 1
bm:
	CF = 0
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(CF)
	*(*int32)(unsafe.Add(a, uint32(qV))) = dg - k
	goto bl
aA:
	Cx = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if Cx == 0 {
		N = k
		goto q
	}
	qU = 1
	goto ei
eg:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if Cw == 10 {
		goto aA
	}
	sd = 8578594
	goto aM
Y:
	bE = ae - 1
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) < uint32(k) {
		goto bn
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if base.B2i32(qW != 32)&base.B2i32(qW != 9) != 0 {
		goto bn
	}
	bE = bE - 1
	goto jD
jA:
	if base.B2i32(df == 9)|base.B2i32(df == 32) != 0 {
		goto Y
	}
	dg = ae + 1
	goto bm
jB:
	ae = ae - 1
	goto jz
jE:
	dg = bE + 1
	goto bm
bn:
	goto jE
ju:
	qX = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	hb = qX + dh
	CG = *(*int32)(unsafe.Add(a, uint32(c)+1420))
	if uint32(hb) < uint32(CG) {
		qZ = hb
		q0 = ha
		q1 = qX
		goto jw
	}
	hc = hb
	goto jv
jx:
	base.MemoryCopy(m, q0+q1+16, k, dh)
	goto jy
jn:
	q2 = 0
	m.StepsLeft = b - 1
	CM = Fn2677(m, l0, f, l4, l3, c+1416, q2, q2, bB, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	goto jo
jp:
	CO = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if CO == 0 {
		X = N
		g = f
		af = d
		ag = L
		ah = v
		goto h
	}
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if CP&1 != 0 {
		goto jq
	}
	X = N
	g = f
	af = d
	ag = L
	ah = v
	goto h
jr:
	m.StepsLeft = b - 1
	Fn1348(m, q5)
	a = m.M
	b = m.StepsLeft
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = 0
	goto js
jt:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	if 8 <= uint32(q6) {
		goto jF
	}
jG:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Dg != 47 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l
Z:
	hC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am != 0 {
		goto jI
	}
	if hC == 80 {
		goto aT
	}
jJ:
	Do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Dp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hC
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Dq
	rx = 16
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Dp + rx
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Do + rx
	m.StepsLeft = b - 1
	Dr = Fn4346(m, c+208, 8429070, c+80)
	a = m.M
	b = m.StepsLeft
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	goto aS
B:
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	E = l
	goto aN
jF:
	q7 = 8565082
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if q8 != 0 {
		goto jK
	}
	rc = q7
jL:
	hh = rc
	hi = 0
bo:
	m.StepsLeft = b - 1
	CY = Fn6299(m, hi)
	a = m.M
	b = m.StepsLeft
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	m.StepsLeft = b - 1
	C0 = Fn6299(m, CZ)
	a = m.M
	b = m.StepsLeft
	if CY-C0 == 0 {
		goto B
	}
	rd = 8564949
	re = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if re != 0 {
		goto jM
	}
	ri = rd
jN:
	hn = ri
	ho = 0
bp:
	m.StepsLeft = b - 1
	C3 = Fn6299(m, ho)
	a = m.M
	b = m.StepsLeft
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	m.StepsLeft = b - 1
	C5 = Fn6299(m, C4)
	a = m.M
	b = m.StepsLeft
	if C3-C5 == 0 {
		goto B
	}
	rj = 8565090
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if rk != 0 {
		goto jO
	}
	ro = rj
jP:
	ht = ro
	hu = 0
bq:
	m.StepsLeft = b - 1
	C8 = Fn6299(m, hu)
	a = m.M
	b = m.StepsLeft
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	m.StepsLeft = b - 1
	Da = Fn6299(m, C9)
	a = m.M
	b = m.StepsLeft
	if C8-Da == 0 {
		goto B
	}
	rp = 8564958
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if rq != 0 {
		goto jQ
	}
	ru = rp
jR:
	hz = ru
	hA = 0
br:
	m.StepsLeft = b - 1
	Dd = Fn6299(m, hA)
	a = m.M
	b = m.StepsLeft
	De = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	m.StepsLeft = b - 1
	Df = Fn6299(m, De)
	a = m.M
	b = m.StepsLeft
	if Dd-Df == 0 {
		goto B
	}
	goto jG
jK:
	hd = l + 1
	bF = q7
	he = 6
	bG = q8
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	q9 = 0
	if base.B2i32(hf == q9)|base.B2i32(he == q9) != 0 {
		hh = bF
		hi = bG
		goto bo
	}
	if bG != hf {
		goto jT
	}
jU:
	hg = 1
	ra = bF + hg
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if rb != 0 {
		hd = hd + hg
		bF = ra
		he = he - hg
		bG = rb
		goto jS
	}
	rc = ra
	goto jL
jT:
	m.StepsLeft = b - 1
	CW = Fn6299(m, bG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	CX = Fn6299(m, hf)
	a = m.M
	b = m.StepsLeft
	if CW != CX {
		hh = bF
		hi = bG
		goto bo
	}
	goto jU
jM:
	hj = l + 1
	bH = rd
	hk = 7
	bI = re
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	rf = 0
	if base.B2i32(hl == rf)|base.B2i32(hk == rf) != 0 {
		hn = bH
		ho = bI
		goto bp
	}
	if bI != hl {
		goto jW
	}
jX:
	hm = 1
	rg = bH + hm
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	if rh != 0 {
		hj = hj + hm
		bH = rg
		hk = hk - hm
		bI = rh
		goto jV
	}
	ri = rg
	goto jN
jW:
	m.StepsLeft = b - 1
	C1 = Fn6299(m, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C2 = Fn6299(m, hl)
	a = m.M
	b = m.StepsLeft
	if C1 != C2 {
		hn = bH
		ho = bI
		goto bp
	}
	goto jX
jO:
	hp = l + 1
	bJ = rj
	hq = 5
	bK = rk
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	rl = 0
	if base.B2i32(hr == rl)|base.B2i32(hq == rl) != 0 {
		ht = bJ
		hu = bK
		goto bq
	}
	if bK != hr {
		goto jZ
	}
j0:
	hs = 1
	rm = bJ + hs
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if rn != 0 {
		hp = hp + hs
		bJ = rm
		hq = hq - hs
		bK = rn
		goto jY
	}
	ro = rm
	goto jP
jZ:
	m.StepsLeft = b - 1
	C6 = Fn6299(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C7 = Fn6299(m, hr)
	a = m.M
	b = m.StepsLeft
	if C6 != C7 {
		ht = bJ
		hu = bK
		goto bq
	}
	goto j0
jQ:
	hv = l + 1
	bL = rp
	hw = 6
	bM = rq
j1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	rr = 0
	if base.B2i32(hx == rr)|base.B2i32(hw == rr) != 0 {
		hz = bL
		hA = bM
		goto br
	}
	if bM != hx {
		goto j2
	}
j3:
	hy = 1
	rs = bL + hy
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if rt != 0 {
		hv = hv + hy
		bL = rs
		hw = hw - hy
		bM = rt
		goto j1
	}
	ru = rs
	goto jR
j2:
	m.StepsLeft = b - 1
	Db = Fn6299(m, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Dc = Fn6299(m, hx)
	a = m.M
	b = m.StepsLeft
	if Db != Dc {
		hz = bL
		hA = bM
		goto br
	}
	goto j3
jH:
	if uint32(q6) < 2 {
		goto bs
	}
	rv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if rv == 0 {
		goto bs
	}
	bN = rv + 16
	m.StepsLeft = b - 1
	Dh = Fn6393(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hB = Fn6381(m, bN, 47, Dh+1)
	a = m.M
	b = m.StepsLeft
	if hB != bN {
		goto j4
	}
	rw = 0
j5:
	if rw == 0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hB - bN + 1
	m.StepsLeft = b - 1
	Dk = Fn4346(m, c+204, 8429253, c+128)
	a = m.M
	b = m.StepsLeft
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	goto Z
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	m.StepsLeft = b - 1
	Dm = Fn4346(m, c+204, 8429263, c+96)
	a = m.M
	b = m.StepsLeft
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	goto Z
j4:
	rw = hB
	goto j5
j6:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	m.StepsLeft = b - 1
	Di = Fn4346(m, c+204, 8429263, c+112)
	a = m.M
	b = m.StepsLeft
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	goto Z
jI:
	if hC != 443 {
		goto jJ
	}
	goto aT
fa:
	rK = 0
	goto fd
fe:
	DL = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = DL
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 61, 8432675, c+32)
	a = m.M
	b = m.StepsLeft
	DM = m.ExcPending
	if DM != 0 {
		goto a
	}
	h8 = d
	h9 = 0
	goto aR
ff:
	hM = 0
	goto aO
fh:
	hM = base.B2i32(uint32(aJ) < uint32(aJ)) - base.B2i32(uint32(aJ) < uint32(aJ))
	goto aO
fi:
	hT = 0
	goto aP
fk:
	hT = base.B2i32(uint32(aK) < uint32(aK)) - base.B2i32(uint32(aK) < uint32(aK))
	goto aP
fl:
	hU = 443
	goto fm
fn:
	rW = rV
	goto fo
fp:
	rY = rX
	goto fq
R:
	Eg = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Eg
	m.StepsLeft = b - 1
	Fn2962(m, l0, l4, l3, 61, 8432675, c+48)
	a = m.M
	b = m.StepsLeft
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	h8 = P
	h9 = 0
	goto aR
fr:
	hV = bP + 1
	bQ = rZ
	hW = 6
	bR = r0
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	r1 = 0
	if base.B2i32(hX == r1)|base.B2i32(hW == r1) != 0 {
		hZ = bQ
		h0 = bR
		goto aQ
	}
	if bR != hX {
		goto j8
	}
j9:
	hY = 1
	r2 = bQ + hY
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if r3 != 0 {
		hV = hV + hY
		bQ = r2
		hW = hW - hY
		bR = r3
		goto j7
	}
	r4 = r2
	goto fs
j8:
	m.StepsLeft = b - 1
	DU = Fn6299(m, bR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	DV = Fn6299(m, hX)
	a = m.M
	b = m.StepsLeft
	if DU != DV {
		hZ = bQ
		h0 = bR
		goto aQ
	}
	goto j9
ft:
	r5 = 8564949
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if r6 != 0 {
		goto ka
	}
	sa = r5
kb:
	h5 = sa
	h6 = 0
bt:
	m.StepsLeft = b - 1
	D1 = Fn6299(m, h6)
	a = m.M
	b = m.StepsLeft
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	m.StepsLeft = b - 1
	D3 = Fn6299(m, D2)
	a = m.M
	b = m.StepsLeft
	if D1-D3 == 0 {
		sb = bP
		goto fv
	}
	goto fu
ka:
	h1 = bP + 1
	bS = r5
	h2 = 7
	bT = r6
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	r7 = 0
	if base.B2i32(h3 == r7)|base.B2i32(h2 == r7) != 0 {
		h5 = bS
		h6 = bT
		goto bt
	}
	if bT != h3 {
		goto kd
	}
ke:
	h4 = 1
	r8 = bS + h4
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if r9 != 0 {
		h1 = h1 + h4
		bS = r8
		h2 = h2 - h4
		bT = r9
		goto kc
	}
	sa = r8
	goto kb
kd:
	m.StepsLeft = b - 1
	DZ = Fn6299(m, bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D0 = Fn6299(m, h3)
	a = m.M
	b = m.StepsLeft
	if DZ != D0 {
		h5 = bS
		h6 = bT
		goto bt
	}
	goto ke
fw:
	h7 = l6&8 | 2
	goto fx
fy:
	sc = h7 | 4
	goto fz
ek:
	En = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	if En&64 != 0 {
		goto bu
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(bU)))
	sf = Eo - 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sf
	if sf != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4827(m, bU)
	a = m.M
	b = m.StepsLeft
	Ep = m.ExcPending
	if Ep != 0 {
		goto a
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+1232)) = 0
	goto el
em:
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	if Eq&64 != 0 {
		goto bv
	}
	Er = *(*int32)(unsafe.Add(a, uint32(bV)))
	sg = Er - 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sg
	if sg != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn4827(m, bV)
	a = m.M
	b = m.StepsLeft
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+1416)) = 0
	goto en
eo:
	m.StepsLeft = b - 1
	Fn4827(m, X)
	a = m.M
	b = m.StepsLeft
	Et = m.ExcPending
	if Et != 0 {
		goto a
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn4827(m, sh)
	a = m.M
	b = m.StepsLeft
	Eu = m.ExcPending
	if Eu != 0 {
		goto a
	}
	goto er
es:
	if kx == 0 {
		goto bw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l7)))
	Ew = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	si = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = si
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Ew
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ia
	if si&65280 == 0 {
		goto bw
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ex + 1
bw:
	if j == 0 {
		goto aa
	}
	sj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if sj == 0 {
		goto aa
	}
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(sj)+16)) = sk
	Ey = *(*int32)(unsafe.Add(a, uint32(l4)))
	sl = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	*(*int32)(unsafe.Add(a, uint32(Ey)+20)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(l4)))
	Ez = *(*int32)(unsafe.Add(a, uint32(sm)+12))
	*(*int32)(unsafe.Add(a, uint32(sm)+12)) = Ez | 1
	EA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if EA == sk {
		goto aa
	}
	dp = 0
	m.StepsLeft = b - 1
	Fn3028(m, l4, 7, dp, dp, dp, dp, sl)
	a = m.M
	b = m.StepsLeft
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
aa:
	if l3&32 != 0 {
		goto kf
	}
kg:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	EE = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = EE | ag
	bW = g + 66
	ib = 15
	if (bW^l2)&3 != 0 {
		goto kh
	}
	sn = 0
	if base.B2i32(l2&3 == sn)|0 == sn {
		goto ki
	}
	Y = l2
	ai = ib
	bX = 1
	aj = bW
C:
	if bX == 0 {
		dA = Y
		dB = aj
		goto ab
	}
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(EF == 0)|base.B2i32(uint32(ai) < 4) != 0 {
		dv = Y
		dw = ai
		dx = aj
		goto bx
	}
	dt = Y
	ig = ai
	du = aj
kj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dt)))
	sw = -2139062144
	if (16843008-ih|ih)&sw != sw {
		aL = dt
		aM = ig
		aN = du
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = ih
	ii = 4
	sx = du + ii
	sy = dt + ii
	ij = ig - ii
	if 3 < uint32(ij) {
		dt = sy
		ig = ij
		du = sx
		goto kj
	}
	dv = sy
	dw = ij
	dx = sx
bx:
	if dw == 0 {
		dA = dv
		dB = dx
		goto ab
	}
	aL = dv
	aM = dw
	aN = dx
k:
	dy = aL
	sz = aM
	dz = aN
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(sA)
	if sA == 0 {
		dA = dy
		dB = dz
		goto ab
	}
	ik = 1
	sB = dz + ik
	sC = dy + ik
	sD = sz - ik
	if sD != 0 {
		dy = sC
		sz = sD
		dz = sB
		goto kk
	}
	dA = sC
	dB = sB
ab:
	EG = 0
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(EG)
	m.StepsLeft = b - 1
	EH = Fn6393(m, dA)
	a = m.M
	b = m.StepsLeft
	sE = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if sE != 0 {
		goto kl
	}
by:
	sF = *(*int32)(unsafe.Add(a, uint32(g)+120))
	sG = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if base.B2i32(j == 0)|base.B2i32(sF <= sG) != 0 {
		o = g
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dC == 0 {
		o = g
		goto b
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+12)))
	if EJ&1 == 0 {
		o = g
		goto b
	}
	EK = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = EK + (sF - sG)
	il = 0
	sH = *(*int32)(unsafe.Add(a, uint32(l4)))
	EL = *(*int32)(unsafe.Add(a, uint32(sH)+16))
	EM = *(*int32)(unsafe.Add(a, uint32(sH)+20))
	m.StepsLeft = b - 1
	Fn3028(m, l4, 7, il, il, il, EL, EM)
	a = m.M
	b = m.StepsLeft
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	o = g
	goto b
kf:
	m.StepsLeft = b - 1
	EC = Fn3032(m, g, 5, ah, 0)
	a = m.M
	b = m.StepsLeft
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	goto kg
kh:
	dv = l2
	dw = ib
	dx = bW
	goto bx
ki:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(so)
	if so == 0 {
		goto km
	}
	sp = 14
	ic = g + 67
	dq = l2 + 1
	if base.B2i32(dq&3 == 0)|0 != 0 {
		Y = dq
		ai = sp
		bX = 1
		aj = ic
		goto C
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(sq)
	if sq == 0 {
		aL = dq
		aM = sp
		aN = ic
		goto k
	}
	sr = 13
	id = g + 68
	dr = l2 + 2
	if base.B2i32(dr&3 == 0)|0 != 0 {
		Y = dr
		ai = sr
		bX = 1
		aj = id
		goto C
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	*(*uint8)(unsafe.Add(a, uint32(id))) = uint8(ss)
	if ss == 0 {
		aL = dr
		aM = sr
		aN = id
		goto k
	}
	st = 12
	su = 3
	ie = g + 69
	ds = l2 + su
	if base.B2i32(ds&su == 0)|0 != 0 {
		Y = ds
		ai = st
		bX = 1
		aj = ie
		goto C
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	*(*uint8)(unsafe.Add(a, uint32(ie))) = uint8(sv)
	if sv == 0 {
		aL = ds
		aM = st
		aN = ie
		goto k
	}
	Y = l2 + 4
	ai = 11
	bX = 1
	aj = g + 70
	goto C
km:
	aL = l2
	aM = ib
	aN = bW
	goto k
kl:
	m.StepsLeft = b - 1
	Fn1351(m, g+8, sE)
	a = m.M
	b = m.StepsLeft
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
	goto by
	goto by
}
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, oz, bR, cj, cU, hJ, hK, oA, oB, oC, oD, oE, hL, oF, oG, hM int32
	var oH, hN, oI, fh, fi, fj, cV, fk, hO, hP, hQ, ck, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, fl, h0, fm, h1, cu, fn, dE, bS, h2, h3, h4 int32
	var h5, dF, h6, h7, h8, h9, fo, fp, ia, ib, fq, ic, oJ, oK, oL, oM int32
	var id, fr, ie, dG, bC, ig, ih, fs, cW, ac, n, B, G, i, H, I int32
	var J, K, L, cX, C, e, k, cv, j, c, ft, h, ii, bh, o, l int32
	var ah, r, be, s, ai, D, dH, bf, w, q, N, O, x, u, dI, y int32
	var aj, p, U, z, V, E, v, F, ad, ae, P, Q, af, W, X, R int32
	var S, Y, bB, bv, oN, oO, ij, ik, dJ, il, im, g, d, Z, bi, in int32
	var io, ip, T, f, iq, ir, bj, oP, is, it, iu, oQ, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, bl, dK, iF, fu, iG, iH, oR, oS, fv, oT int32
	var oU, iI, iJ, dL, iK, fw, iL, fx, dM, fy, oV, dN, dO, dP, oW, oX int32
	var oY, iM, oZ, o0, o1, iN, o2, iO, o3, dQ, b8, cw, iP, o4, o5, o6 int32
	var o7, iQ, iR, o8, iS, iT, iU, iV, o9, pa, pb, pc, pd, iW, fz, iX int32
	var iY, dR, cx, fA, dS, pe, iZ, i0, fB, i1, fC, i2, fD, dT, fE, pf int32
	var dU, dV, dW, pg, ph, pi, cy, i3, i4, i5, dX, i6, i7, i8, pj, i9 int32
	var cl, dY, b9, pk, dZ, cz, pl, pm, pn, fF, fG, fH, ja, jb, jc, fI int32
	var jd, po, je, fJ, pp, pq, pr, jf, jg, ps, pt, fK, jh, d0, fL, cY int32
	var pu, ji, jj, pv, pw, fM, px, jk, fN, py, cZ, cA, pz, pA, pB, pC int32
	var pD, pE, d1, d2, pF, jl, pG, pH, d3, jm, pI, pJ, pK, jn, jo, pL int32
	var pM, jp, pN, pO, jq, d4, pP, jr, pQ, pR, pS, js, c0, pT, pU, pV int32
	var pW, fO, pX, pY, jt, pZ, ju, jv, p0, p1, jw, p2, p3, p4, p5, p6 int32
	var p7, jx, p8, p9, jy, qa, qb, jz, qc, qd, jA, qe, qf, fP, c1, qg int32
	var d5, cB, qh, fQ, fR, cC, d6, c2, qi, qj, qk, fS, fT, fU, jB, jC int32
	var jD, fV, jE, cm, jF, ql, jG, jH, qm, d7, d8, d9, qn, c3, cD, qo int32
	var qp, qq, qr, qs, qt, ea, eb, qu, jI, qv, qw, ec, jJ, qx, qy, qz int32
	var jK, jL, qA, qB, jM, jN, qC, jO, qD, qE, qF, qG, qH, jP, jQ, qI int32
	var qJ, qK, jR, qL, qM, qN, qO, qP, qQ, fW, qR, qS, qT, jS, qU, qV int32
	var qW, fX, qX, qY, qZ, q0, q1, q2, fY, q3, fZ, q4, jT, f0, jU, q5 int32
	var ed, ee, c4, f1, ef, jV, jW, q6, jX, jY, jZ, j0, j1, j2, q7, q8 int32
	var q9, t, A, f2, f3, aa, ag, j3, j4, cE, bD, f4, ra, bH, f5, j5 int32
	var f6, j6, j7, rb, j8, j9, rc, rd, re, rf, f7, rg, f8, ka, kb, cF int32
	var f9, ga, gb, eg, gc, rh, ri, kc, kd, gd, ge, gf, ke, kf, gg, gh int32
	var bI, gi, gj, rj, rk, gk, kg, rl, bT, b0, gl, bd, ca, c5, bU, gm int32
	var rm, rn, ro, rp, bV, kh, cb, gn, ki, rq, rr, kj, kk, rs, rt, gp int32
	var gq, gr, kl, eh, gs, ru, km, kn, ko, kp, kq, ei, ej, ek, el, c6 int32
	var em, gt, en, kr, gu, gv, c7, ks, rv, b1, c8, eo, rw, kt, gw, rx int32
	var ku, gx, kv, kw, kx, ry, cn, ky, kz, rz, kA, rA, kB, kC, kD, kE int32
	var kF, rB, kG, rC, gy, kH, rD, rE, kI, kJ, kK, kL, rF, kM, kN, gz int32
	var ep, kO, kP, kQ, rG, kR, kS, rH, kT, kU, rI, kV, kW, eq, rJ, c9 int32
	var rK, co, er, kX, kY, kZ, rL, rM, gA, rN, rO, k0, k1, k2, gB, gC int32
	var rP, k3, k4, k5, gD, es, et, k6, k7, k8, gE, k9, la, eu, ev, ew int32
	var ex, rQ, gF, da, rR, rS, gG, rT, gH, lb, lc, ld, le, lf, rU, lg int32
	var rV, lh, li, rW, rX, lj, rY, rZ, lk, ll, lm, ln, lo, lp, lq, lr int32
	var r0, ls, lt, lu, ey, lv, cp, db, gI, gJ, ez, r1, r2, gK, lw, lx int32
	var r3, ly, lz, gL, lA, lB, lC, lD, lE, lF, dc, bJ, dd, gM, de, df int32
	var lG, eA, r4, r5, lH, bE, gN, lI, r6, dg, r7, r8, r9, gO, cG, lJ int32
	var lK, lL, lM, lN, gP, lO, sa, sb, sc, gQ, sd, se, lP, gR, gS, lQ int32
	var lR, gT, lS, dh, sf, gU, lT, lU, sg, lV, lW, lX, lY, sh, si, bF int32
	var cH, cI, cc, b2, b3, cd, lZ, ma, sj, sk, sl, sm, sn, mb, so, sp int32
	var sq, sr, gV, bW, ss, gW, st, su, sv, bt, bK, bL, bM, bN, bO, bP int32
	var eB, ce, eC, eD, eE, eF, b4, cJ, mc, md, sw, me, sx, mf, sy, di int32
	var mg, sz, sA, sB, dj, b5, eG, mh, mi, sC, sD, eH, gX, sE, sF, sG int32
	var mj, mk, bm, bn, bo, bp, bq, br, gY, sH, ml, eI, eJ, mm, mn, mo int32
	var mp, eK, sI, mq, cK, cL, gZ, g0, g1, g2, g3, mr, ms, mt, mu, mv int32
	var mw, mx, g4, g5, g6, g7, g8, cf, g9, ha, sJ, sK, sL, sM, cq, sN int32
	var sO, sP, dk, sQ, sR, my, eL, eM, sS, sT, mz, sU, sV, mA, cM, sW int32
	var sX, mB, cN, mC, sY, sZ, mD, s0, mE, mF, s1, mG, mH, dl, mI, mJ int32
	var mK, mL, s2, mM, s3, mN, mO, mP, s4, mQ, mR, s5, mS, mT, s6, mU int32
	var s7, hb, s8, s9, hc, mV, mW, cO, dm, cP, cg, mX, hd, mY, he, eN int32
	var hf, ta, eO, eP, eQ, tb, tc, td, bG, eR, ch, mZ, eS, m0, m1, m2 int32
	var m3, m4, m5, cr, b6, bX, hg, bu, bs, bk, bQ, bY, hh, m6, hi, m7 int32
	var dn, m8, m9, na, nb, nc, nd, te, ne, nf, hj, tf, eT, hk, ng, nh int32
	var do, ni, tg, th, ti, dp, nj, tj, tk, tl, nk, tm, tn, to, tp, dq int32
	var nl, tq, tr, ts, dr, nm, tt, tu, tv, b7, nn, ds, no, tw, tx, ty int32
	var dt, np, tz, tA, tB, du, nq, tC, tD, tE, dv, nr, tF, tG, tH, dw int32
	var ns, tI, tJ, tK, dx, nt, tL, tM, tN, eU, hl, nu, nv, nw, eV, tO int32
	var nx, tP, tQ, ny, nz, tR, nA, tS, nB, hm, nC, nD, nE, nF, hn, eW int32
	var nG, tT, eX, ho, nH, nI, nJ, eY, tU, nK, tV, tW, nL, nM, tX, nN int32
	var tY, nO, hp, nP, nQ, nR, nS, hq, eZ, nT, tZ, nU, nV, nW, hr, t0 int32
	var nX, t1, ci, cs, t2, t3, nY, t4, e0, nZ, t5, t6, t7, n0, hs, n1 int32
	var n2, n3, t8, t9, ua, n4, e1, e2, n5, ub, uc, n6, n7, ht, n8, hu int32
	var e3, hv, ud, e4, e5, e6, ue, uf, ug, uh, hw, n9, hx, oa, hy, e7 int32
	var hz, ui, e8, e9, fa, uj, uk, ul, um, fb, un, ob, hA, uo, up, oc int32
	var od, fc, oe, uq, ur, us, hB, of, og, ut, oh, oi, oj, bw, bx, by int32
	var bz, bA, fd, uu, ok, cQ, ol, om, hC, uv, hD, on, hE, oo, uw, ux int32
	var uy, uz, dy, dz, dA, dB, dC, dD, op, oq, hF, hG, hH, cR, cS, cT int32
	var ct, or, os, hI, ot, ou, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, ab, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, uA, ov int32
	var bg, fe, ff int32
	var ow, ox, oy, fg, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM int64
	_, _, _, _, _, _, _ = s2, tQ, tS, tT, tW, tY, tZ
	bZ = 0
	oz = m.G0
	bR = oz - 144
	m.G0 = bR
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	hJ = *(*int32)(unsafe.Add(a, uint32(l12)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	if hK == bZ {
		goto K
	}
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+92)))
	oB = *(*int32)(unsafe.Add(a, uint32(hJ)+16))
	m.StepsLeft = b - 1
	oC = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, oA, oB)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto L
	}
	if oC == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 133
	bg = bR
b:
	fe = 0
	ff = bg
r:
	m.G0 = ff + 144
	m.StepsLeft = b
	return fe
K:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = cj
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	switch oE - 129 {
	case 0, 1, 3:
		goto aL
	default:
		fh = l11
		fi = bZ
		fj = cU
		cV = bZ
		fk = bZ
	case 8:
		goto aM
	}
M:
	hO = 0
	*(*uint16)(unsafe.Add(a, uint32(cj)+1)) = uint16(hO)
	if l13 != 0 {
		goto aN
	}
	hP = hO
aO:
	hQ = -1
	ck = l0
	hR = l1
	hS = l2
	hT = l3
	hU = l4
	hV = l5
	hW = l6
	hX = l7
	hY = l8
	hZ = l9
	fl = l5 + 6
	h0 = fh
	fm = l12
	h1 = l13
	cu = fi
	fn = fj
	dE = bR
	bS = l5 + cj + 3
	h2 = cj
	h3 = cj
	h4 = hQ
	h5 = hQ
	dF = cV
	h6 = bZ
	h7 = 1
	h8 = bZ
	h9 = base.B2i32(l13 == 0)
	fo = fk
	fp = int32(uint32(cV) >> 8)
	ia = hP
	ib = l12 + 44
	fq = base.B2i32(cV == 65535)
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cu != 0)&fo != 0 {
		goto aQ
	}
	ie = fl
	dG = bS
aR:
	*(*int32)(unsafe.Add(a, uint32(dE)+140)) = fn
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(dE)+136)) = bC
	ig = 1
	ih = int32(uint32(ck)>>18) & ig
	fs = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cW = -1
	ac = ck
	n = hR
	B = hS
	G = hT
	i = hU
	H = hV
	I = hW
	J = hX
	K = hY
	L = hZ
	cX = ie
	C = h0
	e = fm
	k = h1
	cv = dG
	j = fn
	c = dE
	ft = bC
	h = cW
	ii = bC
	bh = cW
	o = bC
	l = ck
	ah = bC
	r = cW
	be = cW
	s = bC
	ai = bC
	D = dG
	dH = cW
	bf = bC
	w = h2
	q = ck & 524288
	N = int32(uint32(ck)>>3) & ig
	O = h3
	x = h4
	u = h5
	dI = dG
	y = fs
	aj = bC
	p = bC
	U = dF
	z = h6
	V = h7
	E = ck & 655360
	v = h8
	F = h9
	ad = ih
	ae = base.B2i32(ih == bC)
	P = fs - -64
	Q = fs + 160
	af = bC
	W = fo
	X = fp
	R = ia
	S = ib
	Y = fq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = bB & -65536
	if k == 0 {
		g = cX
		d = cv
		Z = dI
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ij = oN + oO
	if uint32(ij-100) < uint32(cv) {
		goto aT
	}
	if uint32(cv) < uint32(dI) {
		goto aU
	}
	dJ = cv
aV:
	if base.B2i32(uint32(bB) < 2150891520)|base.B2i32(2151612417 <= uint32(bv)) == 0 {
		goto aW
	}
	il = dJ - D
	if uint32(2147483627-cX) < uint32(il) {
		goto aX
	}
	im = cX + il
	if uint32(im) < 65537 {
		g = im
		d = D
		Z = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
L:
	m.StepsLeft = b
	return 0
aM:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+3)))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+94)))
	*(*uint16)(unsafe.Add(a, uint32(bR)+26)) = uint16(oH)
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = l11
	hN = 8
	oI = hM<<(uint(hN)%32) | int32(uint32(hM)>>(uint(hN)%32))
	*(*uint16)(unsafe.Add(a, uint32(bR)+24)) = uint16(oI)
	fh = bR + 20
	fi = bZ
	fj = cU
	cV = bZ
	fk = bZ
	goto M
aL:
	hL = 4
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(cU-hL))))
	oG = *(*int32)(unsafe.Add(a, uint32(cU)))
	fh = l11
	fi = oF
	fj = cU + hL
	cV = oG
	fk = 1
	goto M
aN:
	hP = bR + 136
	goto aO
aQ:
	ic = 0
	if base.B2i32(fq == ic)&base.B2i32(cu != dF) == ic {
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(fp)
	oL = 126
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oL)
	oM = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+3)) = uint8(oM)
	id = 4
	fr = 5
aZ:
	*(*uint8)(unsafe.Add(a, uint32(id+bS))) = uint8(cu)
	ie = fl + fr
	dG = fr + bS
	goto aR
aY:
	oJ = 125
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oJ)
	oK = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(oK)
	id = 2
	fr = 3
	goto aZ
s:
	bi = bB & 65535
	if af != 0 {
		goto a0
	}
	in = 1
a1:
	if ft != 0 {
		goto a2
	}
	io = dH
a3:
	ip = base.B2i32(uint32(bB) < 2150891520) | base.B2i32(2151612416 < uint32(bv))
	if ip != 0 {
		goto a4
	}
	T = dH
a5:
	if ip != 0 {
		goto a6
	}
	f = ii
a7:
	iq = 65536
	ir = 139
	bj = 0
	switch int32(uint32(bB)>>16) - 32768 {
	case 0, 1, 25:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4, 33:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	case 8:
		goto bf
	case 9:
		goto bg
	case 10, 14:
		goto bh
	case 11, 12:
		goto bi
	default:
	case 15:
		g4 = F
		g5 = bj
		g6 = ir
		g7 = bj
		g8 = bj
		cf = ai
		g9 = bj
		ha = 1
		goto t
	case 16:
		goto bj
	case 17, 19, 20:
		goto bk
	case 18:
		goto bl
	case 21:
		goto bm
	case 22:
		goto bn
	case 23:
		goto bo
	case 24:
		goto bp
	case 26:
		goto bq
	case 27:
		goto br
	case 32:
		goto bs
	case 34:
		goto bt
	case 35:
		goto bu
	case 36:
		goto bv
	case 37:
		goto bw
	case 38:
		goto bx
	case 39:
		goto by
	case 40:
		goto bz
	case 41, 45:
		goto u
	case 42:
		goto bA
	case 43, 44:
		goto N
	case 46, 48:
		goto bB
	case 47, 49:
		goto bC
	case 50:
		goto bD
	case 51:
		goto bE
	case 52, 53, 54:
		t = iq
		A = bj
		goto j
	case 55, 56, 57:
		goto bF
	case 58, 59, 60:
		goto bG
	case 61, 62, 63:
		goto bH
	}
	if 0 <= bB {
		co = bB
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
aT:
	if uint32(cv) < uint32(ij) {
		goto bI
	}
	ik = 152
bJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	bg = c
	goto b
bI:
	ik = 186
	goto bJ
aU:
	dJ = dI
	goto aV
aW:
	g = cX
	d = dJ
	Z = dJ
	goto s
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
a0:
	in = dH
	goto a1
a2:
	io = in
	goto a3
a4:
	T = io
	goto a5
a6:
	f = d
	goto a7
a:
	uA = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	ov = uA + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+140)) = ov
	ac = ak
	n = al
	B = am
	G = an
	i = ao
	H = ap
	I = aq
	J = ar
	K = as
	L = at
	cX = au
	C = av
	e = aw
	k = ax
	cv = ay
	j = ov
	c = ab
	ft = az
	h = aA
	ii = aB
	bh = aC
	o = aD
	l = aE
	ah = aF
	r = aG
	be = aH
	s = aI
	ai = aJ
	D = aK
	dH = aL
	bf = aM
	w = aN
	q = aO
	N = aP
	O = aQ
	x = aR
	u = aS
	dI = aT
	y = aU
	aj = aV
	p = aW
	U = aX
	z = aY
	V = aZ
	E = a0
	v = a1
	F = a2
	ad = a3
	ae = a4
	P = a5
	Q = a6
	af = a7
	W = a8
	X = a9
	R = ba
	S = bb
	Y = bc
	goto aS
O:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = or
	ab = c
	az = os
	aA = hI
	aB = f
	aC = hI
	aD = o
	aE = l
	aF = o
	aG = r
	aH = be
	aI = s
	aJ = ot
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = ou
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
g:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = cR
	av = C
	aw = e
	ax = k
	ay = cS
	ab = c
	az = cT
	aA = ct
	aB = f
	aC = ct
	aD = o
	aE = l
	aF = o
	aG = r
	aH = r
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
w:
	cR = hF
	cS = hG
	cT = 1
	ct = hH
	goto g
P:
	if cP&8 != 0 {
		goto bK
	}
	ol = 29
bL:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ol)
	om = d + 1
	if cQ != 0 {
		goto bM
	}
bN:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	switch hC - 10 {
	case 0, 3:
		goto bO
	default:
	}
bP:
	hD = cQ + om
	on = base.B2i32(cg == 0) | base.B2i32(cQ == 1)
	if h == -1 {
		goto bQ
	}
	if on == 0 {
		goto bR
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	uz = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uy
	dz = h
	dA = h
	dB = o
	dC = o
	dD = uz | cg
k:
	if dm != 0 {
		goto bS
	}
	op = 0
bT:
	if dm != 0 {
		goto bU
	}
	oq = cP & -9
bV:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = hD
	ab = c
	az = 1
	aA = dz
	aB = f
	aC = dA
	aD = dB
	aE = oq
	aF = dC
	aG = dD
	aH = r
	aI = dy
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = op
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bW:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cO)
	cQ = 1
	goto P
i:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fg
	bG = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eR = 0
	ch = l & -9
	mZ = l & 131072
	eS = g
	m0 = eR
	m1 = j
	m2 = eR
	m3 = iE
	m4 = eR
	m5 = bj
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m0
	b6 = m1
	bX = bG
	hg = m2
	bu = m3
	bs = m4
	bk = m5
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = b6 + 4
	bY = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if bY != -2146631680 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bQ
	n0 = -2
	if uint32(n0) <= uint32(h) {
		goto b0
	}
	hs = h
b1:
	if bu != 0 {
		goto b2
	}
	n1 = 1
b3:
	n2 = 0
	if base.B2i32(hg == 0)|base.B2i32(n1 == n2) == n2 {
		goto b4
	}
	if bu == base.B2i32(bv == -2146566144) {
		goto b5
	}
	n4 = 111
b6:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n4)
	if k == 0 {
		goto b7
	}
b8:
	cR = eS
	cS = d + 33
	cT = 1
	ct = hs
	goto g
l:
	if q == 0 {
		goto bW
	}
	mX = c + 68
	hd = 0
	mY = *(*int32)(unsafe.Add(a, _consts[160]))
	if hd < mY {
		goto b9
	}
	he = hd
ca:
	eN = hd
	hf = 10219280
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != he {
		goto cc
	}
	eO = he
cd:
	eP = cO
	eQ = eO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eQ {
		goto cf
	}
	tc = *(*int32)(unsafe.Add(a, uint32(eO<<2)+uint32(_consts[161])))
	td = tc | eP
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(td)
	cQ = eO + 1
	goto P
Q:
	if base.B2i32(bl == hc)|base.B2i32(dK != hc) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 12
	mV = l & 8
	if mV != 0 {
		goto cg
	}
	mW = 1
ch:
	cO = bl
	dm = int32(uint32(mV) >> 3)
	cP = l | 8
	cg = mW
	goto l
R:
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8+bl))))
	hc = s9
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = hb
	bg = c
	goto b
t:
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sK = sJ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sK)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sL + 4
	sM = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	cq = Fn4950(m, l, n, c+132, c+140, i, g5, c+84, c+76, c+88, c+80, c+12, C, e, R)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto L
	}
	if cq == 0 {
		bg = c
		goto b
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sP = sO - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sP)
	dk = g8 & base.B2i32(0 < cq)
	if g7 != 0 {
		goto ci
	}
	if g4 == 0 {
		cM = dk
		goto y
	}
	my = 1
	eL = d
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = my - 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+2)))
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	mz = sS + (eL + sT<<8)
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if sU != 121 {
		my = eM
		eL = mz
		goto cj
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if sV == 168 {
		goto ck
	}
	if 2 <= uint32(0-eM) {
		goto cl
	}
	if eM == 0 {
		goto cm
	}
	cM = base.B2i32(0 < cq)
y:
	if k == 0 {
		goto cn
	}
	mT = cM
co:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	mU = s6 - 6
	if uint32(2147483627-g) < uint32(mU) {
		goto cp
	}
	s7 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = 7930624
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + mU
	av = C
	aw = e
	ax = k
	ay = d + 6
	ab = c
	az = mT
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
S:
	g4 = mr
	g5 = ms
	g6 = mt
	g7 = mu
	g8 = mv
	cf = mw
	g9 = bj
	ha = mx
	goto t
z:
	mr = g3
	ms = gZ
	mt = g0
	mu = bj
	mv = g1
	mw = g2
	mx = 1
	goto S
h:
	gZ = cK
	g0 = ir
	g1 = bj
	g2 = cL
	g3 = F
	goto z
T:
	cK = 1
	cL = mq
	goto h
m:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eK)
	sI = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sI + 12
	mq = ai
	goto T
U:
	eK = 149
	goto m
V:
	mp = 0
	g4 = mp
	g5 = bj
	g6 = mn
	g7 = mo
	g8 = bj
	cf = ai
	g9 = 1
	ha = mp
	goto t
n:
	mm = 0
	mr = mm
	ms = bj
	mt = eI
	mu = eJ
	mv = bj
	mw = ai
	mx = mm
	goto S
c:
	gY = 0
	sH = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t == A {
		goto cq
	}
	ml = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = sH | ml
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = bm
	av = C
	aw = e
	ax = k
	ay = bn
	ab = c
	az = base.B2i32(ft != gY) & base.B2i32(A != gY)
	aA = f2
	aB = bo
	aC = bh
	aD = f3
	aE = l
	aF = ah
	aG = bp
	aH = be
	aI = bq
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = br
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
W:
	bm = g
	bn = f
	bo = f
	bp = mj
	bq = mk
	br = p
	goto c
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	mc = cJ - 29
	if int32(1)<<(uint(mc)%32)&33558543 != 0 {
		goto cs
	}
	md = 0
ct:
	if md != 0 {
		goto Y
	}
	switch cJ - 110 {
	case 0, 1:
		goto cu
	case 2:
		goto cv
	default:
	}
	if base.B2i32(cJ == 67)|base.B2i32(cJ == 80) != 0 {
		goto Y
	}
	if cJ != 93 {
		b5 = b4
		goto A
	}
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	me = 2
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
	if uint32((sx-15)&255) < uint32(me) {
		goto cw
	}
	mf = 0
cx:
	dj = sw + (b4 + mf)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dj
	b5 = dj
A:
	eG = ce - b5
	if eG <= 0 {
		bm = eB
		bn = ce
		bo = eC
		bp = eD
		bq = eE
		br = eF
		goto c
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if 117 < uint32(mh) {
		goto Z
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[163]))))
	if mi == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mi)
	bm = eB
	bn = ce
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
e:
	if f4 != 0 {
		bm = bK
		bn = bL
		bo = bM
		bp = bN
		bq = bO
		br = bP
		goto c
	}
	eB = bK
	ce = bL
	eC = bM
	eD = bN
	eE = bO
	eF = bP
	goto X
aa:
	if 4 <= uint32(bH-29) {
		goto cy
	}
	lP = 1
	if base.B2i32(t == lP)&base.B2i32(A == lP) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	gR = -1
	gS = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[164])))
	lQ = 0
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	gT = base.I32_extend8_s(lR)
	if base.B2i32(q == lQ)|base.B2i32(-65 < gT) == lQ {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(gT)
	lT = 255
	lU = 1
	if base.B2i32(uint32(A) < 2)|base.B2i32(30 < uint32(bH)) != 0 {
		bF = lU
		cH = lT
		cI = gS
		cc = gR
		b2 = aa
		b3 = ag
		goto o
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e)+160))
	bF = lU
	cH = lT
	cI = gS
	cc = gR
	b2 = sg | base.B2i32(bH == 30)
	b3 = lR
o:
	if t == 0 {
		mj = b2
		mk = b3
		goto W
	}
	cd = cI + bD
	if A == 0 {
		goto cA
	}
	if A == 1 {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(A)
	sq = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sq)
	sr = cI + 41
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sr)
	gV = f + 3
	if t == A {
		bt = gV
		goto f
	}
	if bF != 0 {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bH)
	if cc < 0 {
		bW = f + 4
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cc)
	bW = f + 6
ab:
	if t == 65536 {
		goto cD
	}
	gW = t - A
	if gW == 1 {
		goto cE
	}
	*(*uint8)(unsafe.Add(a, uint32(bW)+2)) = uint8(gW)
	su = int32(uint32(gW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bW)+1)) = uint8(su)
	sv = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(sv)
	bt = bW + 3
f:
	if bF != 0 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bH)
	if cc < 0 {
		goto cG
	}
	*(*uint8)(unsafe.Add(a, uint32(bt)+2)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(cc)
	bK = g
	bL = bt + 3
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
ac:
	lG = 1
	eA = bJ - 3
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-lG))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-2))))
	lH = r4 | r5<<8
	bE = eA - lH
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cE^lG|base.B2i32(gN != 133) == 0 {
		goto cH
	}
	if 1 < uint32((gN+123)&255) {
		dg = gN
		goto ad
	}
	r6 = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(r6)
	bK = dc
	bL = bJ
	bM = dd
	bN = de
	bO = df
	bP = bU
	goto e
ae:
	dc = lA
	bJ = lB
	dd = lC
	gM = lD
	de = lE
	df = lF
	goto ac
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
ag:
	cp = ey
	db = lv
	gI = ey + 1
	gJ = ey ^ -1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db != 0 {
		goto cJ
	}
	bK = lu
	bL = cp
	bM = en
	bN = gu
	bO = gv
	bP = bU
	goto e
cK:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	oy = base.I64_extend_i32_s(r0+7) * base.I64_extend_i32_s(c7)
	if oy <= 4294967295 {
		goto cL
	}
	ls = 1
cM:
	if ls != 0 {
		goto af
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483633-c6) < uint32(lt) {
		goto af
	}
	lu = c6 + lt - 6
	ey = em
	lv = gt
	goto ag
ah:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = 0
	aA = kE
	aB = f
	aC = kF
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ky
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
a8:
	gB = 0
	if T == gB {
		fe = gB
		ff = c
		goto r
	}
	if T < 0 {
		goto cN
	}
	gC = V
cO:
	if k == 0 {
		goto cP
	}
	lb = *(*int32)(unsafe.Add(a, uint32(j)))
	if lb&-65536 == -2147418112 {
		goto cQ
	}
	lc = u
	ld = x
	le = z
	lf = v
cR:
	rU = 121
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rU)
	lg = d - O
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lg)
	rV = int32(uint32(lg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(I))) = lf
	*(*int32)(unsafe.Add(a, uint32(J))) = lc
	*(*int32)(unsafe.Add(a, uint32(K))) = le
	*(*int32)(unsafe.Add(a, uint32(L))) = ld
	if k == 0 {
		goto cS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(2147483627-lh) < uint32(g) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = lh + g
cS:
	fe = gC
	ff = c
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
v:
	er = 1
	kX = 0
	if base.B2i32(E == kX)|base.B2i32(l&8 == kX) != 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	kY = base.I32_div_s(co, int32(128))
	kZ = 1
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<(uint(kZ)%32))+uint32(_consts[165]))))
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(rL<<8+10263568+(co-kY<<7)<<(uint(kZ)%32)))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(rM*12)+uint32(_consts[166]))))
	if gA == 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	if n&128 != 0 {
		goto cU
	}
cV:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gA)
	rO = 2576
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(rO)
	if h == -1 {
		goto cW
	}
	k0 = bh
cX:
	k1 = -2
	if uint32(k1) <= uint32(h) {
		goto cY
	}
	k2 = h
cZ:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = er
	aA = k2
	aB = f
	aC = k0
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	rK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = rK
	goto v
bp:
	kM = -2
	if uint32(kM) <= uint32(h) {
		goto c0
	}
	kN = h
c1:
	gz = base.B2i32(uint32(bi-6) < 17)
	if uint32(bi-6) < 17 {
		goto c2
	}
	ep = h
c3:
	if uint32(bi-15) <= 1 {
		goto c4
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	kT = 0
	if n&64|(base.B2i32(rH == kT)|base.B2i32(bi != 3)) == kT {
		goto c5
	}
	kU = bB & 65535
	switch kU - 1 {
	case 0:
		eq = bi
		goto C
	case 1, 2:
		c9 = bi
		goto p
	case 3, 4:
		goto c6
	default:
	}
	if kU != 14 {
		c9 = bi
		goto p
	}
	rI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = rI | 4194304
	if q != 0 {
		goto c7
	}
	kV = 13
c8:
	c9 = kV
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c9)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
bf:
	kL = 8
	rF = bB<<(uint(kL)%32) | int32(uint32(bB&65280)>>(uint(kL)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(rF)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bi
	gZ = 2
	g0 = 137
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gy)
	rD = 117
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rD)
	rE = int32(uint32(gy) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rE)
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = 1
	kI = -2
	if uint32(kI) <= uint32(h) {
		goto c9
	}
	kJ = h
da:
	kK = 0
	or = d + 3
	os = kK
	hI = kJ
	ot = kH
	ou = kK
	goto O
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(rC) {
		gy = bi
		kH = kG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kG
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
ak:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cn)
	kz = 8
	rz = int32(uint32(cn) >> (uint(kz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rz)
	if l&kz != 0 {
		goto db
	}
	kA = 113
dc:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kA)
	rA = *(*int32)(unsafe.Add(a, uint32(e)+136))
	kB = 1
	if 32 <= uint32(cn) {
		goto dd
	}
	kC = kB << (uint(cn) % 32)
de:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = rA | kC
	kD = -2
	if uint32(kD) <= uint32(h) {
		goto df
	}
	kE = h
dg:
	if h == -1 {
		goto dh
	}
	kF = bh
di:
	rB = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cn) <= uint32(rB) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cn
	goto ah
ba:
	if uint32(bi) <= 9 {
		goto dj
	}
	kv = j + 4
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kv
	kw = kv
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ry = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(ry) {
		cn = bi
		ky = kx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kx
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
j:
	if A == 0 {
		goto dl
	}
	f2 = h
	f3 = o
	aa = r
	ag = s
dm:
	j3 = int32(uint32(bB+2144010240) >> 16)
	if 10 < uint32(j3) {
		goto al
	}
	j4 = int32(1) << (uint(j3) % 32)
	if j4&585 != 0 {
		goto dn
	}
	if j4&1170 == 0 {
		goto al
	}
	cE = 0
	bD = ae
	f4 = 1
am:
	ra = base.B2i32(t == A)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	f5 = bH - 110
	if 29 < uint32(f5) {
		goto aa
	}
	j5 = int32(1) << (uint(f5) % 32)
	if j5&738066432 != 0 {
		goto do
	}
	if j5&127 == 0 {
		goto dp
	}
	if t == 0 {
		mj = aa
		mk = ag
		goto W
	}
	j7 = 1
	if base.B2i32(t == j7)&base.B2i32(A == j7) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A|base.B2i32(t != 65536) == 0 {
		goto dq
	}
	j8 = 1
	j9 = d + j8
	if base.B2i32(A != j8)|base.B2i32(t != 65536) == 0 {
		goto dr
	}
	if base.B2i32(t != 1)|A == 0 {
		goto ds
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(A)
	re = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(re)
	rf = bD + 104
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rf)
	if t != 65536 {
		goto dt
	}
	f7 = 0
du:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(f7)
	rg = int32(uint32(f7) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(rg)
	bK = g
	bL = d + 5
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
bG:
	t = 1
	A = bj
	goto j
bF:
	t = iq
	A = 1
	goto j
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	q8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = q8
	A = q9
	goto j
be:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto dv
	}
	qU = 119
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qU)
	qV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+4))
	fX = 8
	qX = int32(uint32(qW) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qX)
	qY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+8))
	q2 = int32(uint32(q1) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q2)
	fY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q3 = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(q3)
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jT = fZ + q4
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	jU = fZ + 1
	q5 = int32(uint32(jU) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(q5)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fY + 16
	if f0 == 123 {
		goto dw
	}
	ed = f0
dx:
	ee = 0
	c4 = jT + 1
	f1 = jS
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = ee + d
	jV = f1 - 1
	if 2 <= uint32(jV) {
		goto dz
	}
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(j0)
	j1 = 11
	j2 = ee + j1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(j2)
	q7 = int32(uint32(j2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(q7)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = ef + j1
	ab = c
	az = j0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = fZ
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bd:
	qI = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qI)
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	jR = 8
	qL = int32(uint32(qK) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qL)
	qM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+8))
	qQ = int32(uint32(qP) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qQ)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qR = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qR)
	qS = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(qS)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fW + 12
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + qT
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d5 = c1 + qg
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fQ = 0
	fR = fQ
	cC = qh
	d6 = fQ
	c2 = fQ
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(fR) < uint32(qi) {
		goto dB
	}
	if c2 == 0 {
		goto dC
	}
	if d6 == 0 {
		cn = c2
		ky = c1
		goto ak
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d9
	if k == d9 {
		goto dD
	}
dE:
	if l&8 != 0 {
		goto dF
	}
	jN = 115
dG:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jN)
	qC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jO = 8
	qD = int32(uint32(qC) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qD)
	qE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qG = int32(uint32(qF) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qH)
	jP = -2
	if uint32(jP) <= uint32(h) {
		goto dH
	}
	jQ = h
dI:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 5
	ab = c
	az = d9
	aA = jQ
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = c1
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
D:
	gZ = bj
	g0 = fP
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
bq:
	fP = 135
	goto D
bt:
	fP = 134
	goto D
a9:
	fP = 133
	goto D
bz:
	jA = 1
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qf = qe + jA
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qf)
	eI = 132
	eJ = jA
	goto n
bx:
	jz = 1
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qd = qc + jz
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qd)
	eI = 130
	eJ = jz
	goto n
bw:
	jy = 1
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qb = qa + jy
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qb)
	eI = 129
	eJ = jy
	goto n
bv:
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p4 != -2145845248 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 4294246398 < uint32(p5+2143354879) {
		goto an
	}
	p6 = 163
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p6)
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p7 + 4
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
by:
	jw = 1
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p3 = p2 + jw
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p3)
	mn = 131
	mo = jw
	goto V
bu:
	jv = 1
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p1 = p0 + jv
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p1)
	mn = 127
	mo = jv
	goto V
bm:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if pX != 0 {
		goto dJ
	}
	if fO != 10 {
		goto U
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if pZ == 44 {
		goto dK
	}
	ju = -107
dL:
	eK = ju
	goto m
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	js = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(pT) < uint32(c0) {
		goto dM
	}
	pU = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pU) < uint32(c0) {
		goto dN
	}
dO:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(c0)
	pV = 145
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pV)
	pW = int32(uint32(c0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pW)
	cK = 3
	cL = js - 2
	goto h
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	pR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pS = 168
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pS)
	mq = pR
	goto T
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dY = i9 + cl
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	dZ = 0
	cz = pk
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pl) <= uint32(dZ) {
		goto ao
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cz+8))))
	if b9 != pm {
		goto ap
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cz)))
	fF = dY
	fG = pn
	fH = b9
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fH == 0 {
		goto dR
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if ja != jb {
		goto dS
	}
	fI = 1
	fF = fF + fI
	fG = fG + fI
	fH = fH - fI
	goto dQ
br:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i6 = 1
	i7 = int32(uint32(dX)>>18) & i6
	i8 = 0
	pj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = dX
	al = pj
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = i8
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = dX
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = int32(uint32(dX)>>3) & i6
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = i7
	a4 = base.B2i32(i7 == i8)
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
u:
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[168])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pd)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iW + 4
	fz = 0
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	if fz < iX {
		goto dT
	}
	iY = fz
dU:
	dR = g
	cx = d + 2
	fA = iY
	dS = fz
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA == 0 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i0 + 4
	fB = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	if q != 0 {
		goto dX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(fB)
	cy = 1
dY:
	if k != 0 {
		goto dZ
	}
	if cy != 0 {
		goto d0
	}
d1:
	i3 = dR
	i4 = cx + cy
	i5 = cy + dS
d2:
	dR = i3
	cx = i4
	fA = fA - 1
	dS = i5
	goto dV
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto u
bE:
	pc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pc | 4096
	goto u
bD:
	pa = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pa | 4096
	pb = 159
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pb)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
N:
	o9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[168])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o9)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 1
	dQ = g
	b8 = d
	cw = C
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	if cw == 0 {
		goto aq
	}
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+6)))
	if uint32(o4) < uint32(iP) {
		goto aq
	}
	if k != 0 {
		goto d4
	}
	o5 = 166
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(o5)
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(o6)
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+2)) = uint8(o7)
	iQ = dQ
	iR = b8 + 3
d5:
	o8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	dQ = iQ
	b8 = iR
	cw = o8
	goto d3
bh:
	iE = 0
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bl < iE {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dK == -2146631680 {
		goto d6
	}
	if base.B2i32(bv != -2146828288)|base.B2i32(dK < 0) != 0 {
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oZ != -2146631680 {
		goto i
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[165]))))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(o0<<8+10263568+bl&127<<1))))
	iN = o1 * 12
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[166]))))
	if o2 != 0 {
		goto d7
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(bl) < 128) != 0 {
		goto R
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[169])))
	hc = o3 + bl
	goto Q
bi:
	if bv == -2146697216 {
		goto d8
	}
	iA = -93
d9:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iA)
	iB = -2
	if uint32(iB) <= uint32(h) {
		goto ea
	}
	iC = h
eb:
	iD = 1
	or = d + iD
	os = iD
	hI = iC
	ot = ai
	ou = aj
	goto O
bo:
	if l&32 != 0 {
		goto ec
	}
	iw = 12
ed:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iw)
	ix = -2
	if uint32(ix) <= uint32(h) {
		goto ee
	}
	iy = h
ef:
	iz = 1
	cR = g
	cS = d + iz
	cT = iz
	ct = iy
	goto g
bn:
	if l&1024 != 0 {
		goto eg
	}
	iv = 25
eh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iv)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bg:
	if l&1024 == 0 {
		oQ = 27
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oQ)
		ak = ac
		al = n
		am = B
		an = G
		ao = i
		ap = H
		aq = I
		ar = J
		as = K
		at = L
		au = g
		av = C
		aw = e
		ax = k
		ay = d + 1
		ab = c
		az = 0
		aA = h
		aB = f
		aC = bh
		aD = o
		aE = l
		aF = ah
		aG = r
		aH = be
		aI = s
		aJ = ai
		aK = D
		aL = T
		aM = bf
		aN = w
		aO = q
		aP = N
		aQ = O
		aR = x
		aS = u
		aT = Z
		aU = y
		aV = aj
		aW = p
		aX = U
		aY = z
		aZ = V
		a0 = E
		a1 = v
		a2 = F
		a3 = ad
		a4 = ae
		a5 = P
		a6 = Q
		a7 = af
		a8 = W
		a9 = X
		ba = R
		bb = S
		bc = Y
		goto a
	}
	oP = 28
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oP)
	if h == -1 {
		goto ei
	}
	is = bh
ej:
	it = -2
	if uint32(it) <= uint32(h) {
		goto ek
	}
	iu = h
el:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = iu
	aB = f
	aC = is
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ei:
	is = -2
	goto ej
ek:
	iu = it
	goto el
eg:
	iv = 26
	goto eh
ec:
	iw = 13
	goto ed
ee:
	iy = ix
	goto ef
d8:
	iA = 13
	goto d9
ea:
	iC = iB
	goto eb
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	if bv == -2146828288 {
		co = bl
		goto v
	}
	iF = -2
	if uint32(iF) <= uint32(h) {
		goto em
	}
	fu = h
en:
	iG = 0
	iH = l & 8
	if base.B2i32(E == iG)|base.B2i32(iH == iG) != 0 {
		goto E
	}
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[165]))))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR<<8+10263568+bl&127<<1))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(oS*12)+uint32(_consts[166]))))
	if fv == 0 {
		goto E
	}
	if n&128 != 0 {
		goto eo
	}
ep:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fv)
	oU = 2575
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oU)
	hF = g
	hG = d + 3
	hH = fu
	goto w
em:
	fu = iF
	goto en
E:
	if iH != 0 {
		goto eq
	}
	iI = 31
er:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iI)
	iJ = 1
	dL = d + iJ
	iK = 0
	if base.B2i32(q == iK)|base.B2i32(uint32(bl) < 128) == iK {
		goto es
	}
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(bl)
	iM = iJ
et:
	hF = g
	hG = iM + dL
	hH = fu
	goto w
eo:
	oT = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[170])))
	if uint32(oT) < 128 {
		goto E
	}
	goto ep
eq:
	iI = 32
	goto er
es:
	fw = 0
	iL = *(*int32)(unsafe.Add(a, _consts[160]))
	if fw < iL {
		goto eu
	}
	fx = fw
ev:
	dM = fw
	fy = 10219280
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != fx {
		goto ex
	}
	dN = fx
ey:
	dO = bl
	dP = dN
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dP {
		goto eA
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[161])))
	oY = oX | dO
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(oY)
	iM = dN + 1
	goto et
eu:
	fx = iL
	goto ev
eB:
	dM = dM + 1
	fy = fy + 4
	goto ew
ex:
	oV = *(*int32)(unsafe.Add(a, uint32(fy)))
	if oV < bl {
		goto eB
	}
	dN = dM
	goto ey
eA:
	oW = dO&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(dL+dP))) = uint8(oW)
	dO = int32(uint32(dO) >> 6)
	dP = dP - 1
	goto ez
d7:
	iO = 128
	if base.B2i32(n&iO == 0)|base.B2i32(uint32(iO) <= uint32(bl|dK)) != 0 {
		goto i
	}
	goto R
eC:
	if iP != 0 {
		goto eD
	}
	iS = -92
eE:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(iS)
	iT = -2
	if uint32(iT) <= uint32(h) {
		goto eF
	}
	iU = h
eG:
	iV = 1
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dQ
	av = C
	aw = e
	ax = k
	ay = b8 + iV
	ab = c
	az = 0
	aA = iU
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = iV
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
aq:
	goto eC
d4:
	iQ = dQ + 3
	iR = b8
	goto d5
eD:
	iS = -91
	goto eE
eF:
	iU = iT
	goto eG
dT:
	iY = iX
	goto dU
dW:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*uint8)(unsafe.Add(a, uint32(pe))) = uint8(dS)
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(iZ)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dR
	av = C
	aw = e
	ax = k
	ay = cx + 1
	ab = c
	az = iZ
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dX:
	i1 = c + 68
	fC = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[160]))
	if fC < i2 {
		goto eH
	}
	fD = fC
eI:
	dT = fC
	fE = 10219280
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != fD {
		goto eK
	}
	dU = fD
eL:
	dV = fB
	dW = dU
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dW {
		goto eN
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[161])))
	pi = ph | dV
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(pi)
	cy = dU + 1
	goto dY
eH:
	fD = i2
	goto eI
eO:
	dT = dT + 1
	fE = fE + 4
	goto eJ
eK:
	pf = *(*int32)(unsafe.Add(a, uint32(fE)))
	if pf < fB {
		goto eO
	}
	dU = dT
	goto eL
eN:
	pg = dV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i1+dW))) = uint8(pg)
	dV = int32(uint32(dV) >> 6)
	dW = dW - 1
	goto eM
dZ:
	i3 = dR + cy
	i4 = cx
	i5 = dS
	goto d2
d0:
	base.MemoryCopy(m, cx, c+68, cy)
	goto d1
eP:
	if bv == -2146238464 {
		goto eQ
	}
	jk = -111
eR:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(jk)
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fN
	if k == fN {
		goto eS
	}
eT:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	pO = pN + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pO)
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	d4 = 8
	pP = jq<<(uint(d4)%32) | int32(uint32(jq)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(pP)
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	pQ = jr<<(uint(d4)%32) | int32(uint32(jr)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(pQ)
	cK = 5
	cL = cl
	goto h
ao:
	if bv == -2146172928 {
		goto eU
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = cl
	goto x
eW:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(dZ) < uint32(pt) {
		goto eP
	}
	goto ao
ap:
	dZ = dZ + 1
	cz = cz + 12
	goto dP
ar:
	if jd != 0 {
		goto ap
	}
	po = int32(*(*uint16)(unsafe.Add(a, uint32(cz+10))))
	if po != 0 {
		goto eW
	}
	if bv == -2146238464 {
		goto eX
	}
	je = -111
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(je)
	fJ = cz + 4
	pp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	pq = int32(uint32(pp) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(pr)
	jf = 3
	jg = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ps = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(jg) <= uint32(ps) {
		cK = jf
		cL = cl
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = jg
	cK = jf
	cL = cl
	goto h
eZ:
	jd = jc
	goto ar
dR:
	jd = 0
	goto ar
dS:
	if uint32(jb) < uint32(ja) {
		goto e0
	}
	jc = -1
e1:
	goto eZ
e0:
	jc = 1
	goto e1
eX:
	je = -109
	goto eY
e2:
	pw = 147
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pw)
	if cY != 0 {
		goto e3
	}
	fM = 65535
e4:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(fM)
	px = int32(uint32(fM) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(px)
	cK = 3
	cL = cl
	goto h
eU:
	fK = 1
	if uint32(b9) <= uint32(fK) {
		goto e5
	}
	jh = b9
e6:
	d0 = cl + fK
	fL = jh - 1
	cY = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL != 0 {
		goto e8
	}
	pv = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(cY) <= uint32(pv) {
		goto e2
	}
	goto eV
e5:
	jh = fK
	goto e6
e8:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+i9))))
	ji = pu + cY*10 - 48
	if !(65536 <= uint32(ji)) {
		jj = 1
		d0 = d0 + jj
		fL = fL - jj
		cY = ji
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 161
	hb = d0
	goto x
e3:
	fM = cY
	goto e4
eQ:
	jk = -109
	goto eR
eS:
	py = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cZ = py
	cA = 0
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pz) <= uint32(cA) {
		goto as
	}
	m.StepsLeft = b - 1
	pA = Fn4922(m, dY, cZ+2, b9)
	a = m.M
	b = m.StepsLeft
	if pA == 0 {
		goto fa
	}
fb:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	cZ = cZ + pC
	cA = cA + 1
	goto e9
at:
	if jp == 0 {
		bg = c
		goto b
	}
	goto eT
fc:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cA
	d1 = 1
	d2 = cZ
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jl = 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = pG | pH<<8
	if 32 <= uint32(d3) {
		goto fe
	}
	jm = jl << (uint(d3) % 32)
ff:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = pF | jm
	pI = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pI) < uint32(d3) {
		goto fg
	}
fh:
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pJ) <= uint32(d1+cA) {
		goto au
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jn = d2 + pK
	jo = jn + 2
	m.StepsLeft = b - 1
	pL = Fn4922(m, dY, jo, b9)
	a = m.M
	b = m.StepsLeft
	if pL != 0 {
		goto au
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b9+jo))))
	if pM == 0 {
		d1 = d1 + 1
		d2 = jn
		goto fd
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d1
	jp = 1
	goto at
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	pE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dY - pE
	jp = 0
	goto at
fi:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cA) < uint32(pD) {
		goto fc
	}
	goto as
fa:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(b9+cZ+2))))
	if pB == 0 {
		goto fi
	}
	goto fb
fe:
	jm = jl
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = d3
	goto fh
dM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = js
	bg = c
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = c0
	goto dO
dJ:
	if uint32(fO) < 10 {
		eK = 150
		goto m
	}
	if fO != 10 {
		goto U
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(pY) < 45 {
		goto fj
	}
	jt = -107
fk:
	eK = jt
	goto m
fj:
	jt = -106
	goto fk
dK:
	ju = -106
	goto dL
an:
	jx = 1
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p9 = p8 + jx
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p9)
	eI = 128
	eJ = jx
	goto n
dB:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(cC+8))))
	if cB != qj {
		d7 = d6
		d8 = c2
		goto q
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cC)))
	fS = d5
	fT = qk
	fU = cB
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU == 0 {
		goto fm
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if jB != jC {
		goto fn
	}
	fV = 1
	fS = fS + fV
	fT = fT + fV
	fU = fU - fV
	goto fl
q:
	fR = fR + 1
	cC = cC + 12
	d6 = d7
	c2 = d8
	goto dA
av:
	if jE != 0 {
		d7 = d6
		d8 = c2
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	if bv == -2145320960 {
		gy = cm
		kH = c1
		goto aj
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cC+10))))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jG = 1
	if 32 <= uint32(cm) {
		goto fo
	}
	jH = jG << (uint(cm) % 32)
fp:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ql | jH
	qm = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cm) <= uint32(qm) {
		d7 = jF
		d8 = cm
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cm
	d7 = jF
	d8 = cm
	goto q
fq:
	jE = jD
	goto av
fm:
	jE = 0
	goto av
fn:
	if uint32(jC) < uint32(jB) {
		goto fr
	}
	jD = -1
fs:
	goto fq
fr:
	jD = 1
	goto fs
fo:
	jH = jG
	goto fp
dC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = c1
	goto x
dD:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c3 = qn
	cD = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qo) <= uint32(cD) {
		goto aw
	}
	m.StepsLeft = b - 1
	qp = Fn4922(m, d5, c3+2, cB)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		goto fu
	}
fv:
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	c3 = c3 + qr
	cD = cD + 1
	goto ft
ax:
	if jM == 0 {
		bg = c
		goto b
	}
	goto dE
fw:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
	ea = 1
	eb = c3
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jI = 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = qv | qw<<8
	if 32 <= uint32(ec) {
		goto fy
	}
	jJ = jI << (uint(ec) % 32)
fz:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = qu | jJ
	qx = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(qx) < uint32(ec) {
		goto fA
	}
fB:
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qy) <= uint32(ea+cD) {
		goto ay
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jK = eb + qz
	jL = jK + 2
	m.StepsLeft = b - 1
	qA = Fn4922(m, d5, jL, cB)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		goto ay
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(cB+jL))))
	if qB == 0 {
		ea = ea + 1
		eb = jK
		goto fx
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ea
	jM = 1
	goto ax
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	qt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d5 - qt
	jM = 0
	goto ax
fC:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cD) < uint32(qs) {
		goto fw
	}
	goto aw
fu:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(cB+c3+2))))
	if qq == 0 {
		goto fC
	}
	goto fv
fy:
	jJ = jI
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ec
	goto fB
dF:
	jN = 116
	goto dG
dH:
	jQ = jP
	goto dI
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 16
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + jS + 9
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dw:
	ed = 125
	goto dx
dz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if jW != ed {
		goto az
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+1)))
	if q6 != ed {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(ed)
	jX = 2
	jY = f1 - jX
	jZ = c4 + jX
fD:
	ee = ee + 1
	c4 = jZ
	f1 = jY
	goto dy
az:
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(jW)
	jY = jV
	jZ = c4 + 1
	goto fD
dl:
	f2 = bh
	f3 = ah
	aa = be
	ag = bf
	goto dm
al:
	cE = 0
	bD = ad
	f4 = 1
	goto am
dn:
	cE = 1
	bD = bj
	f4 = 0
	goto am
aA:
	gm = 1
	if cE|(base.B2i32(c5 != gm)|base.B2i32(ca != gm)) != gm {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
	if gl != 139 {
		goto aB
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	if rm != 149 {
		goto aB
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(rn+(bd+ro<<8)))))
	if rp != 120 {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
aB:
	bV = b0 - bd
	if c5 == 65536 {
		goto fE
	}
	kh = c5
fF:
	if uint32(gl) < 133 {
		goto fG
	}
	cb = c5
fH:
	switch ca {
	case 0:
		goto fI
	case 1:
		ei = bT
		ej = b0
		ek = aa
		el = ag
		goto aC
	default:
	}
	if k == 0 {
		goto fJ
	}
	ru = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ox = base.I64_extend_i32_s(ru) * base.I64_extend_i32_s(ca-1)
	if ox <= 4294967295 {
		goto fK
	}
	km = 1
fL:
	if km != 0 {
		goto aD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-bT) < uint32(kn) {
		goto aD
	}
	ei = bT + kn
	ej = b0
	ek = aa
	el = ag
aC:
	if cb == 65536 {
		goto fM
	}
	c6 = ei
	em = ej
	gt = 0
	en = bd
	kr = 0
	gu = ek
	gv = el
	c7 = cb - ca
fN:
	if c7 == 65536 {
		lA = c6
		lB = em
		lC = en
		lD = kr
		lE = gu
		lF = gv
		goto ae
	}
	if c7 != 0 {
		goto fO
	}
	ks = 0
fP:
	if ks != 0 {
		goto cK
	}
	rv = bD - 105
	b1 = em
	c8 = gt
	eo = c7
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		lu = c6
		ey = b1
		lv = c8
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(rv)
	if eo == 1 {
		goto fR
	}
	rw = 135
	*(*uint8)(unsafe.Add(a, uint32(b1)+1)) = uint8(rw)
	kt = b1 + 2
	if c8 != 0 {
		goto fS
	}
	gw = 0
fT:
	*(*uint8)(unsafe.Add(a, uint32(b1)+3)) = uint8(gw)
	rx = int32(uint32(gw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b1)+2)) = uint8(rx)
	ku = kt
	gx = b1 + 4
fU:
	if bV != 0 {
		goto fV
	}
fW:
	b1 = gx + bV
	c8 = ku
	eo = eo - 1
	goto fQ
do:
	bT = g
	b0 = d
	gl = bH
	bd = f
	ca = A
	c5 = t
	bU = p
	goto aA
F:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bI)+5)) = uint8(rj)
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	*(*uint16)(unsafe.Add(a, uint32(bI)+3)) = uint16(rk)
	gk = 6
	*(*uint8)(unsafe.Add(a, uint32(bI)+2)) = uint8(gk)
	kg = 135
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(kg)
	*(*uint8)(unsafe.Add(a, uint32(bI)+8)) = uint8(gk)
	rl = 121
	*(*uint16)(unsafe.Add(a, uint32(bI)+6)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 9
	bT = gg
	b0 = gh + gk
	gl = kg
	bd = bI
	ca = gi
	c5 = gj
	bU = -1
	goto aA
fX:
	f8 = A - ra
	if k == 0 {
		goto fY
	}
	ow = base.I64_extend_i32_s(int32(3)) * base.I64_extend_i32_s(f8)
	if ow <= 4294967295 {
		goto fZ
	}
	kc = 1
f0:
	if kc != 0 {
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-g) < uint32(kd) {
		goto ai
	}
	gd = g + kd
	ge = d
	gf = f
f1:
	if t == A {
		bK = gd
		bL = ge
		bM = gf
		bN = aa
		bO = ag
		bP = p
		goto e
	}
	ke = 65536
	if t == ke {
		goto f2
	}
	kf = t - A
f3:
	gg = gd
	gh = ge
	bI = gf
	gi = bj
	gj = kf
	goto F
dp:
	if f5 != 7 {
		goto aa
	}
	f6 = 1
	j6 = base.B2i32(A != f6)
	if j6|base.B2i32(t != f6)|cE != f6 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A == 0 {
		gg = g
		gh = d
		bI = f
		gi = bj
		gj = t
		goto F
	}
	if base.B2i32(t != 65536)|j6 != 0 {
		goto fX
	}
	gg = g
	gh = d
	bI = f
	gi = 1
	gj = 65536
	goto F
dq:
	rb = bD + 98
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rb)
	bK = g
	bL = d + 1
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dr:
	rc = bD + 100
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rc)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
ds:
	rd = bD + 102
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rd)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dt:
	f7 = t
	goto du
fY:
	ka = 0
	if ka < f8 {
		goto f4
	}
	kb = ka
f5:
	f9 = d
	gb = kb
	gc = f
	cF = f9
	ga = gb
	eg = gc
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == 0 {
		gd = g
		ge = cF
		gf = eg
		goto f1
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2)) = uint8(rh)
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(ri)
	f9 = cF + 3
	gb = ga - 1
	gc = cF
	cF = f9
	ga = gb
	eg = gc
	goto f6
f4:
	kb = f8
	goto f5
fZ:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ow)
	kc = 0
	goto f0
f2:
	kf = ke
	goto f3
fE:
	kh = ca + 1
	goto fF
fG:
	cb = kh
	goto fH
fI:
	if base.B2i32(cb != 65536)&base.B2i32(2 <= uint32(cb)) == 0 {
		goto f7
	}
	kj = bd + 4
	if bV != 0 {
		goto f8
	}
f9:
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+3)) = uint8(kk)
	rs = 135
	*(*uint16)(unsafe.Add(a, uint32(bd)+1)) = uint16(rs)
	rt = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rt)
	gp = b0 + 4
	gq = kj
	gr = kk
	kl = bd + 2
ga:
	if cb == 65536 {
		lA = bT
		lB = gp
		lC = gq
		lD = gr
		lE = aa
		lF = ag
		goto ae
	}
	c6 = bT
	em = gp
	gt = kl
	en = gq
	kr = gr
	gu = aa
	gv = ag
	c7 = cb - 1
	goto fN
f7:
	gn = bd + 1
	if bV != 0 {
		goto gb
	}
gc:
	ki = b0 + 1
	if cb == 0 {
		goto gd
	}
	rr = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rr)
	gp = ki
	gq = gn
	gr = bd
	kl = 0
	goto ga
gb:
	base.MemoryCopy(m, gn, bd, bV)
	goto gc
gd:
	rq = 167
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rq)
	bm = bT
	bn = ki
	bo = gn
	bp = aa
	bq = ag
	br = bU
	goto c
f8:
	base.MemoryCopy(m, kj, bd, bV)
	goto f9
ge:
	ko = aj & base.B2i32(4294967293 < uint32(aa))
	if ko != 0 {
		goto gf
	}
	kp = ag
gg:
	if ko != 0 {
		goto gh
	}
	kq = aa
gi:
	ei = bT
	ej = eh
	ek = kq
	el = kp
	goto aC
fJ:
	eh = b0
	gs = ca - 1
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gs == 0 {
		goto ge
	}
	if bV != 0 {
		goto gk
	}
gl:
	eh = eh + bV
	gs = gs - 1
	goto gj
gk:
	base.MemoryCopy(m, eh, bd, bV)
	goto gl
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
fK:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ox)
	km = 0
	goto fL
gf:
	kp = f3
	goto gg
gh:
	kq = f2
	goto gi
fM:
	dc = ei
	bJ = ej
	dd = bd
	gM = 0
	de = ek
	df = el
	goto ac
fO:
	ks = k
	goto fP
fR:
	ku = c8
	gx = b1 + 1
	goto fU
fS:
	gw = kt - c8
	goto fT
fV:
	base.MemoryCopy(m, gx, en, bV)
	goto fW
dj:
	kw = S + bi<<2
	goto dk
db:
	kA = 114
	goto dc
dd:
	kC = kB
	goto de
df:
	kE = kD
	goto dg
dh:
	kF = -2
	goto di
c9:
	kJ = kI
	goto da
c0:
	kN = kM
	goto c1
c2:
	ep = kN
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kP = 16
	kQ = int32(uint32(kO) >> (uint(kP) % 32))
	if kQ|base.B2i32(bi != kP) == 0 {
		goto gm
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(kO)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(kQ)
	kR = 16
	if bi == kR {
		goto gn
	}
	kS = 15
gp:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kS)
	cR = g
	cS = d + 3
	cT = gz
	ct = ep
	goto g
gm:
	rG = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rG)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
gn:
	kS = kR
	goto gp
c5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 199
	bg = c
	goto b
C:
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if rJ != 0 {
		c9 = eq
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 1
	c9 = eq
	goto p
c6:
	if base.B2i32(l&131072 == 0)|n&1024 != 0 {
		eq = bi
		goto C
	}
	if bi == 4 {
		goto gq
	}
	kW = 170
gr:
	eq = kW
	goto C
c7:
	kV = bi
	goto c8
gq:
	kW = 169
	goto gr
cU:
	rN = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[170])))
	if uint32(rN) < 128 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	goto cV
cW:
	k0 = -2
	goto cX
cY:
	k2 = k1
	goto cZ
cN:
	gC = -1
	goto cO
aE:
	ck = ac
	hR = n
	hS = B
	hT = G
	hU = i
	hV = H
	hW = I
	hX = J
	hY = K
	hZ = L
	fl = lk
	h0 = C
	fm = e
	h1 = k
	cu = ll & 65535
	fn = j + 4
	dE = c
	bS = lr
	h2 = lm
	h3 = O
	h4 = ln
	h5 = lo
	dF = U
	h6 = lp
	h7 = gC
	h8 = lq
	h9 = F
	fo = W
	fp = X
	ia = R
	ib = S
	fq = Y
	goto aP
gs:
	rX = 120
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rX)
	lj = d - w
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lj)
	rY = int32(uint32(lj) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	lk = g
	ll = rZ
	lm = d
	ln = ex
	lo = eu
	lp = ev
	lq = ew
	lr = d + 3
	goto aE
cQ:
	li = 3
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	lk = g + li
	ll = lb
	lm = w
	ln = x
	lo = u
	lp = z
	lq = v
	lr = rW + H + li
	goto aE
cP:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rP != 120 {
		goto gt
	}
	if base.B2i32(h != u)|base.B2i32(o != v) != 0 {
		goto gu
	}
	gD = x
	es = z
	et = u
gv:
	k6 = -2
	k7 = -3
	k8 = base.B2i32(uint32(k7) < uint32(et)) & base.B2i32(uint32(k7) < uint32(r)) & base.B2i32(uint32(h) < uint32(k6))
	if k8 != 0 {
		goto gw
	}
	gE = r
gx:
	if (gE^gD)&-3 != 0 {
		eu = et
		ev = es
		ew = v
		ex = k6
		goto aF
	}
	if k8 != 0 {
		goto gy
	}
	k9 = s
gz:
	if es != k9 {
		goto gA
	}
	la = gE | gD
gB:
	eu = et
	ev = es
	ew = v
	ex = la
aF:
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if rQ<<16 == -2147418112 {
		goto gs
	}
	gF = d - w
	da = w
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	gG = 8
	rT = gF<<(uint(gG)%32) | int32(uint32(gF&65280)>>(uint(gG)%32))
	*(*uint16)(unsafe.Add(a, uint32(da)+1)) = uint16(rT)
	gH = rR | rS<<(uint(gG)%32)
	if gH != 0 {
		gF = gH
		da = da - gH
		goto gC
	}
	lc = eu
	ld = ex
	le = ev
	lf = ew
	goto cR
gt:
	eu = h
	ev = s
	ew = o
	ex = r
	goto aF
gu:
	k3 = base.B2i32(uint32(u) < 4294967294) & base.B2i32(4294967293 < uint32(x))
	if k3 != 0 {
		goto gD
	}
	k4 = x
gE:
	if k3 != 0 {
		goto gF
	}
	k5 = z
gG:
	gD = k4
	es = k5
	et = -2
	goto gv
gD:
	k4 = u
	goto gE
gF:
	k5 = v
	goto gG
gw:
	gE = h
	goto gx
gy:
	k9 = o
	goto gz
gA:
	la = -2
	goto gB
cT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	fe = gB
	ff = c
	goto r
cL:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(oy)
	ls = 0
	goto cM
cJ:
	ez = cp + (db + gJ)
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	gK = gI - db
	*(*uint8)(unsafe.Add(a, uint32(cp+2))) = uint8(gK)
	lw = 8
	lx = int32(uint32(gK) >> (uint(lw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cp+1))) = uint8(lx)
	r3 = 121
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(ez)+2)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(ez)+1)) = uint8(lx)
	ly = r1 | r2<<(uint(lw)%32)
	if ly != 0 {
		goto gH
	}
	lz = 0
gI:
	gL = 3
	cp = cp + gL
	db = lz
	gI = gI + gL
	gJ = gJ - gL
	goto cI
gH:
	lz = db - ly
	goto gI
ad:
	if k != 0 {
		cG = dg
		goto G
	}
	if bU < 0 {
		goto gJ
	}
	if dg != 139 {
		cG = dg
		goto G
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r7+(bE+r8<<8)))))
	if r9 == 120 {
		cG = 139
		goto G
	}
	gO = 144
gK:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(gO)
	cG = gO
G:
	if cE != 0 {
		goto gL
	}
	se = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(se)
	bm = dc
	bn = bJ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
cH:
	lI = 135
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lI)
	dg = lI
	goto ad
gJ:
	gO = dg + 5
	goto gK
gL:
	lJ = cG & 255
	if base.B2i32(lJ != 144)&base.B2i32(lJ != 139) == 0 {
		goto gM
	}
	sb = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(sb)
	sc = 124
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(sc)
	gQ = bJ
gN:
	if gM != 0 {
		goto gO
	}
gP:
	if 2 <= uint32(ca) {
		eB = dc
		ce = gQ
		eC = dd
		eD = de
		eE = df
		eF = bU
		goto X
	}
	bm = dc
	bn = gQ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
gM:
	lK = 0 - lH
	lL = 3 - lK
	if lL != 0 {
		goto gQ
	}
gR:
	if cG&255 == 139 {
		goto gS
	}
	lM = -115
gT:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lM)
	lN = 6
	gP = lN - lK
	*(*uint8)(unsafe.Add(a, uint32(bJ)+5)) = uint8(gP)
	lO = int32(uint32(gP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(lO)
	sa = 124
	*(*uint8)(unsafe.Add(a, uint32(bJ)+3)) = uint8(sa)
	*(*uint8)(unsafe.Add(a, uint32(bE)+2)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(lO)
	gQ = bJ + lN
	goto gN
gQ:
	base.MemoryCopy(m, bE+3, bE, lL)
	goto gR
gS:
	lM = -120
	goto gT
gO:
	sd = 153
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(sd)
	goto gP
gU:
	lV = 1
	if base.B2i32(t == lV)&base.B2i32(A == lV) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	lW = 255
	lX = 52
	lY = 0
	if 1 < uint32((bH-15)&lW) {
		bF = lY
		cH = lW
		cI = lX
		cc = -1
		b2 = aa
		b3 = ag
		goto o
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bF = lY
	cH = sh
	cI = lX
	cc = si
	b2 = aa
	b3 = ag
	goto o
cy:
	if bH == 163 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if uint32(bH) < 23 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	bg = c
	goto b
cz:
	lS = gT
	dh = 0
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(lS) <= -65 {
		goto gW
	}
	gU = 1 - dh
	if gU != 0 {
		goto gX
	}
gY:
	bF = gU
	cH = 255
	cI = gS
	cc = gR
	b2 = aa
	b3 = ag
	goto o
gW:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh-2))))
	lS = sf
	dh = dh - 1
	goto gV
gX:
	base.MemoryCopy(m, c+68, d+dh-1, gU)
	goto gY
cA:
	lZ = 1
	ma = f + lZ
	if t != lZ {
		goto gZ
	}
	sk = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sk)
	bt = ma
	goto f
g0:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(t)
	sl = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sl)
	sm = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sm)
	bt = f + 3
	goto f
gZ:
	if t != 65536 {
		goto g0
	}
	sj = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sj)
	bt = ma
	goto f
cB:
	if t == 1 {
		bm = g
		bn = d
		bo = f
		bp = b2
		bq = b3
		br = p
		goto c
	}
	if t != 65536 {
		mb = t - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(mb)
		so = cd + 39
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(so)
		sp = int32(uint32(mb) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(sp)
		bt = d + 3
		goto f
	}
	sn = cd + 35
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sn)
	bt = f + 1
	goto f
cC:
	if bF != 0 {
		goto g1
	}
g2:
	bW = bF + gV
	goto ab
g1:
	base.MemoryCopy(m, gV, c+68, bF)
	goto g2
cD:
	ss = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ss)
	bt = bW + 1
	goto f
cE:
	st = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(st)
	bt = bW + 1
	goto f
cF:
	if bF != 0 {
		goto g3
	}
g4:
	bK = g
	bL = bF + bt
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
g3:
	base.MemoryCopy(m, bt, c+68, bF)
	goto g4
cG:
	bK = g
	bL = bt + 1
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
cv:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	dj = sA + (b4 + sB<<8)
	goto B
cu:
	dj = b4 + 33
	goto B
Y:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[171]))))
	di = b4 + sy
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = di
	if q == 0 {
		b5 = di
		goto A
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(di-1))))
	if uint32(mg) < 192 {
		b5 = di
		goto A
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(mg&63)+uint32(_consts[172]))))
	dj = di + sz
	goto B
cs:
	md = base.B2i32(uint32(mc) <= 25)
	goto ct
cw:
	mf = me
	goto cx
Z:
	if eG != 0 {
		goto g5
	}
g6:
	sC = 133
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(sC)
	sD = 121
	*(*uint8)(unsafe.Add(a, uint32(ce)+3)) = uint8(sD)
	eH = eG + 3
	*(*uint8)(unsafe.Add(a, uint32(ce)+5)) = uint8(eH)
	gX = 8
	sE = int32(uint32(eH) >> (uint(gX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(sE)
	sF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	sG = eH<<(uint(gX)%32) | int32(uint32(eH&65280)>>(uint(gX)%32))
	*(*uint16)(unsafe.Add(a, uint32(sF)+1)) = uint16(sG)
	bm = eB
	bn = ce + 6
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
g5:
	base.MemoryCopy(m, b5+3, b5, eG)
	goto g6
cq:
	ml = gY
	goto cr
cn:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ha != 0 {
		goto g7
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mP = -2
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mQ = g9 & base.B2i32(uint32(mO) < uint32(mP)) & base.B2i32(uint32(s4) < uint32(mP))
	if mQ != 0 {
		goto g8
	}
	mR = r
g9:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if mQ != 0 {
		goto ha
	}
	mS = s
hb:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = h
	aB = f
	aC = h
	aD = o
	aE = l
	aF = o
	aG = mR
	aH = r
	aI = mS
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = 0
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hc:
	sW = 149
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(sW)
	if k != 0 {
		mT = dk
		goto co
	}
	sX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = sX
	ab = c
	az = dk
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ci:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	sR = sQ - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(sR)
	cM = dk
	goto y
ck:
	if eM == 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	bg = c
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 127
	bg = c
	goto b
cm:
	mA = -2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = mA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mA
	cM = dk
	goto y
g7:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mC = -1
	if base.B2i32(cN == mC)|base.B2i32(h != mC) == 0 {
		goto hd
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if base.B2i32(uint32(mF) < 4294967294)|base.B2i32(4294967293 < uint32(cN)) == mE {
		goto he
	}
	mH = mF
hf:
	dl = mH
	mI = o
	mJ = h
	mK = mE
	mL = h
hg:
	s2 = base.B2i32(uint32(dl) < 4294967294)
	if uint32(dl) < 4294967294 {
		goto hh
	}
	mM = r
hi:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(dl) < 4294967294 {
		goto hj
	}
	mN = s
hk:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = mJ
	aB = f
	aC = mL
	aD = mI
	aE = l
	aF = o
	aG = mM
	aH = r
	aI = mN
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = mK
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hd:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sZ = base.B2i32(uint32(cN) < 4294967294)
	if uint32(cN) < 4294967294 {
		goto hl
	}
	mD = o
hm:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dl = s0
	mI = mD
	mJ = cN
	mK = sZ
	mL = -2
	goto hg
hl:
	mD = sY
	goto hm
he:
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s1
	mG = cN | sM
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mG
	mH = mG
	goto hf
hh:
	mM = dl
	goto hi
hj:
	mN = s3
	goto hk
g8:
	mR = mO
	goto g9
ha:
	mS = s5
	goto hb
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
cg:
	mW = N
	goto ch
b9:
	he = mY
	goto ca
hn:
	eN = eN + 1
	hf = hf + 4
	goto cb
cc:
	ta = *(*int32)(unsafe.Add(a, uint32(hf)))
	if ta < cO {
		goto hn
	}
	eO = eN
	goto cd
cf:
	tb = eP&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(mX+eQ))) = uint8(tb)
	eP = int32(uint32(eP) >> 6)
	eQ = eQ - 1
	goto ce
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eS = fd - bG + eS
	m0 = bw
	m1 = bx
	m2 = 1
	m3 = by
	m4 = bz
	m5 = bA
	goto bX
d:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	uu = base.B2i32(uint32(fd) <= uint32(bG))
	if uint32(fd) <= uint32(bG) {
		goto hp
	}
	ok = 1
hq:
	if base.B2i32(k == 0)|uu != 0 {
		cr = bw
		b6 = bx
		bX = fd
		hg = ok
		bu = by
		bs = bz
		bk = bA
		goto bY
	}
	goto ho
aG:
	bw = oj
	bx = b6 + 8
	by = hh
	bz = oh
	bA = oi
	goto d
aH:
	oh = bs
	oi = nf
	oj = 1
	goto aG
H:
	bw = b7
	bx = bQ
	by = 1
	bz = bs
	bA = bk
	goto d
bZ:
	if bY != -2147155968 {
		goto hr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ci = t1
	cs = b6 + 8
hs:
	switch ci - 10 {
	case 0, 3:
		goto ht
	default:
	}
hu:
	t3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if t3|65536 == -2145452032 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t7 = Fn4963(m, c+96, c+92, l, n, e, ci, ci)
	a = m.M
	b = m.StepsLeft
	bw = t7 + cr
	bx = cs
	by = bu
	bz = bs
	bA = bk
	goto d
hr:
	hh = base.B2i32(bY == -2145583104)
	m6 = 0
	if base.B2i32(hh == m6)&base.B2i32(bY != -2145648640) == m6 {
		goto hw
	}
	if 0 <= bY {
		ci = bY
		cs = bQ
		goto hs
	}
	if bY&-65536 != -2145910784 {
		goto hx
	}
	b7 = cr + 1
	nn = bY & 65535
	switch nn - 6 {
	case 0:
		goto hy
	case 1:
		goto hz
	case 2:
		goto hA
	case 3:
		goto hB
	case 4:
		goto hC
	case 5:
		goto hD
	default:
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	case 9, 10:
		goto hE
	case 12:
		goto hF
	case 13:
		goto hG
	case 14:
		goto hH
	case 15:
		goto hI
	}
hw:
	hi = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 3 <= hi {
		goto hJ
	}
	m7 = 0
hK:
	if l&8 != 0 {
		goto hL
	}
	dn = hi
hM:
	if base.B2i32(n&2048 == eR)&int32(uint32(l)>>17) != 0 {
		goto hN
	}
	nf = bk
hO:
	hj = dn * 12
	tf = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[173])))
	eT = y + tf
	uB = *(*int64)(unsafe.Add(a, uint32(eT)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(eT)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uE
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[174])))
	ng = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[175])))
	if ng < 0 {
		goto I
	}
	nh = ng + y
	if hk < 0 {
		goto hP
	}
	dp = 0
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 32 {
		goto I
	}
	nj = c + 32 + dp
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(dp+nh))))
	tl = tj | tk
	*(*uint8)(unsafe.Add(a, uint32(nj))) = uint8(tl)
	dp = dp + 1
	goto hQ
hJ:
	m7 = hi
	goto hK
hL:
	dn = m7
	goto hM
hN:
	if uint32(dn-8) <= 2 {
		goto hR
	}
	if q != 0 {
		goto hS
	}
	ne = 0
hT:
	nf = ne | bk
	goto hO
hR:
	m8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + m8
	if bY == -2145583104 {
		goto hU
	}
	m9 = 3
hV:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = na + 1
	if dn == 9 {
		goto hW
	}
	nb = 16
hX:
	if dn == 8 {
		goto hY
	}
	nc = nb
hZ:
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nd + 1
	te = 0
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(te)
	oh = m8
	oi = bk
	oj = cr
	goto aG
hU:
	m9 = 4
	goto hV
hW:
	nb = 15
	goto hX
hY:
	nc = 14
	goto hZ
hS:
	ne = hh
	goto hT
I:
	nk = hk >> 31
	switch nk ^ -1 + (hk ^ nk) {
	case 0:
		goto h0
	case 1:
		goto h1
	default:
	}
aI:
	if bY != -2145583104 {
		goto h2
	}
	dr = 0
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 32 {
		goto aH
	}
	nm = c + 96 + dr
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dr))))
	tv = tt | (tu ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(tv)
	dr = dr + 1
	goto h3
hP:
	do = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do == 32 {
		goto I
	}
	ni = c + 32 + do
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(do+nh))))
	ti = tg & (th ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ti)
	do = do + 1
	goto h4
h1:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	tp = to & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(tp)
	goto aI
h0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	tn = tm & 195
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(tn)
	goto aI
h2:
	dq = 0
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 32 {
		goto aH
	}
	nl = c + 96 + dq
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dq))))
	ts = tq | tr
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(ts)
	dq = dq + 1
	goto h5
hx:
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
hE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	nU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if nn == 16 {
		goto h6
	}
	nV = 4
h7:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(nV)
	nW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hr = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nW + hr
	t0 = int32(uint32(nU) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(nW))) = uint8(t0)
	nX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nX + hr
	*(*uint8)(unsafe.Add(a, uint32(nX))) = uint8(nU)
	bw = cr
	bx = b6 + 8
	by = bu
	bz = hr
	bA = bk
	goto d
hH:
	nL = c + 96
	nM = c + 92
	tX = 10219152
	nN = *(*int32)(unsafe.Add(a, _consts[176]))
	if nN != 0 {
		goto h8
	}
h9:
	if ch&524288 != 0 {
		goto ia
	}
	nO = -1
ib:
	hp = tX
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int32)(unsafe.Add(a, uint32(hp)))
	if nP != -1 {
		goto id
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hI:
	eX = 10219152
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ho != -1 {
		goto ig
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hF:
	ny = c + 96
	nz = c + 92
	tR = 10219072
	nA = *(*int32)(unsafe.Add(a, _consts[177]))
	if nA != 0 {
		goto ih
	}
ii:
	if ch&524288 != 0 {
		goto ij
	}
	nB = -1
ik:
	hm = tR
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(hm)))
	if nC != -1 {
		goto im
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hG:
	eU = 10219072
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if hl != -1 {
		goto io
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hA:
	dx = 0
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 32 {
		goto H
	}
	nt = c + 96 + dx
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(dx+y))))
	tN = tL | (tM ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nt))) = uint8(tN)
	dx = dx + 1
	goto ip
hB:
	dw = 0
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	ns = c + 96 + dw
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw+y))))
	tK = tI | tJ
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(tK)
	dw = dw + 1
	goto iq
hC:
	dv = 0
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv == 32 {
		goto H
	}
	nr = c + 96 + dv
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(dv+Q))))
	tH = tF | (tG ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tH)
	dv = dv + 1
	goto ir
hD:
	du = 0
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	nq = c + 96 + du
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(du+Q))))
	tE = tC | tD
	*(*uint8)(unsafe.Add(a, uint32(nq))) = uint8(tE)
	du = du + 1
	goto is
hy:
	dt = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 32 {
		goto H
	}
	np = c + 96 + dt
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(dt+P))))
	tB = tz | (tA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tB)
	dt = dt + 1
	goto it
hz:
	ds = 0
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	no = c + 96 + ds
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ds+P))))
	ty = tw | tx
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(ty)
	ds = ds + 1
	goto iu
io:
	nu = hl
	nv = eU
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = nu + 1
	eV = nv + 4
	tO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if nw == tO {
		nu = nw
		nv = eV
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = hl
	nx = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nx
	tP = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	tQ = Fn4963(m, c+96, c+92, ch, n, e, tP, nx)
	a = m.M
	b = m.StepsLeft
	eU = eV
	goto in
ih:
	m.StepsLeft = b - 1
	tS = Fn4958(m, ny, nz, ch, n, e, 0, nA-1)
	a = m.M
	b = m.StepsLeft
	goto ii
ij:
	nB = 1114111
	goto ik
im:
	nD = hm
	nE = nC
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = nE + 1
	hn = nD + 4
	eW = *(*int32)(unsafe.Add(a, uint32(hn)))
	if nF == eW {
		nD = hn
		nE = eW
		goto iw
	}
	if eW == -1 {
		goto ix
	}
	nG = eW - 1
iy:
	m.StepsLeft = b - 1
	tT = Fn4958(m, ny, nz, ch, n, e, nF, nG)
	a = m.M
	b = m.StepsLeft
	hm = hn
	goto il
ix:
	nG = nB
	goto iy
ig:
	nH = ho
	nI = eX
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = nH + 1
	eY = nI + 4
	tU = *(*int32)(unsafe.Add(a, uint32(eY)))
	if nJ == tU {
		nH = nJ
		nI = eY
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ho
	nK = *(*int32)(unsafe.Add(a, uint32(eY-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nK
	tV = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.StepsLeft = b - 1
	tW = Fn4963(m, c+96, c+92, ch, n, e, tV, nK)
	a = m.M
	b = m.StepsLeft
	eX = eY
	goto ie
h8:
	m.StepsLeft = b - 1
	tY = Fn4958(m, nL, nM, ch, n, e, 0, nN-1)
	a = m.M
	b = m.StepsLeft
	goto h9
ia:
	nO = 1114111
	goto ib
id:
	nQ = hp
	nR = nP
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = nR + 1
	hq = nQ + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if nS == eZ {
		nQ = hq
		nR = eZ
		goto iA
	}
	if eZ == -1 {
		goto iB
	}
	nT = eZ - 1
iC:
	m.StepsLeft = b - 1
	tZ = Fn4958(m, nL, nM, ch, n, e, nS, nT)
	a = m.M
	b = m.StepsLeft
	hp = hq
	goto ic
iB:
	nT = nO
	goto iC
h6:
	nV = 3
	goto h7
ht:
	t2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t2 | 2048
	goto hu
hv:
	nY = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if nY != -2147155968 {
		goto iD
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	e0 = t4
	nZ = cs + 12
iE:
	switch e0 - 10 {
	case 0, 3:
		goto iF
	default:
	}
iG:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = e0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t6 = Fn4963(m, c+96, c+92, l, n, e, ci, e0)
	a = m.M
	b = m.StepsLeft
	bw = t6 + cr
	bx = nZ
	by = bu
	bz = bs
	bA = bk
	goto d
iD:
	e0 = nY
	nZ = cs + 8
	goto iE
iF:
	t5 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t5 | 2048
	goto iG
b0:
	hs = n0
	goto b1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fb + 1
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(un)
	ob = base.B2i32(bv == -2146566144)
	if bs != 0 {
		goto iH
	}
	hA = ob
iI:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(hA)
	uo = 112
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(uo)
	if 0 < cr {
		goto iJ
	}
	us = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hB = us
iK:
	of = hB - f
	og = 8
	ut = of<<(uint(og)%32) | int32(uint32(of&65280)>>(uint(og)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(ut)
	hF = eS
	hG = hB
	hH = hs
	goto w
aJ:
	n6 = 256
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ht = 0
	n8 = *(*int32)(unsafe.Add(a, _consts[160]))
	if ht < n8 {
		goto iL
	}
	hu = ht
iM:
	e3 = ht
	hv = 10219280
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e3 != hu {
		goto iO
	}
	e4 = hu
iP:
	e5 = n6
	e6 = e4
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < e6 {
		goto iR
	}
	uf = *(*int32)(unsafe.Add(a, uint32(e4<<2)+uint32(_consts[161])))
	ug = uf | e5
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hw = e4 + 1 + uh
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hw
	n9 = 1114111
	hx = 0
	oa = *(*int32)(unsafe.Add(a, _consts[160]))
	if hx < oa {
		goto iS
	}
	hy = hx
iT:
	e7 = hx
	hz = 10219280
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7 != hy {
		goto iV
	}
	e8 = hy
iW:
	e9 = n9
	fa = e8
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < fa {
		goto iY
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[161])))
	ul = uk | e9
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = e8 + 1 + um
	goto J
b2:
	n1 = mZ | bs
	goto b3
b4:
	if bk == 0 {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t9)
	if q != 0 {
		goto aJ
	}
	ua = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = ua
	goto J
iZ:
	n3 = 0
	if mZ|base.B2i32(q == n3)|(base.B2i32(bu == n3)|base.B2i32(bv == -2146566144)) != 0 {
		fb = bX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t8 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t8)
	goto aJ
b5:
	n4 = 110
	goto b6
b7:
	e1 = d + 1
	if bv != -2146566144 {
		goto i0
	}
	e2 = 0
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 != 32 {
		n5 = c + 96 + e2
		ub = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
		uc = ub ^ -1
		*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(uc)
		e2 = e2 + 1
		goto i1
	}
i0:
	uF = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(e1)+24)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(e1)+16)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e1))) = uI
	goto b8
iL:
	hu = n8
	goto iM
i2:
	e3 = e3 + 1
	hv = hv + 4
	goto iN
iO:
	ud = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ud < n6 {
		goto i2
	}
	e4 = e3
	goto iP
iR:
	ue = e5&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n7+e6))) = uint8(ue)
	e5 = int32(uint32(e5) >> 6)
	e6 = e6 - 1
	goto iQ
iS:
	hy = oa
	goto iT
i3:
	e7 = e7 + 1
	hz = hz + 4
	goto iU
iV:
	ui = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ui < n9 {
		goto i3
	}
	e8 = e7
	goto iW
iY:
	uj = e9&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(hw+fa))) = uint8(uj)
	e9 = int32(uint32(e9) >> 6)
	fa = fa - 1
	goto iX
iH:
	hA = ob | 4
	goto iI
iJ:
	up = hA | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(up)
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	od = oc - bG
	if od != 0 {
		goto i4
	}
i5:
	if base.B2i32(bv != -2146566144)|bs != 0 {
		goto aK
	}
	fc = 0
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fc == 32 {
		goto aK
	}
	oe = c + 96 + fc
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	ur = uq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(ur)
	fc = fc + 1
	goto i6
i4:
	base.MemoryCopy(m, d+36, bG, od)
	goto i5
aK:
	uJ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(bG))) = uM
	hB = oc + 32
	goto iK
hp:
	ok = hg
	goto hq
bK:
	ol = 30
	goto bL
bM:
	base.MemoryCopy(m, om, c+68, cQ)
	goto bN
bO:
	uv = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = uv | 2048
	goto bP
bQ:
	hE = -2
	if on == 0 {
		goto i7
	}
	if cQ == 1 {
		goto i8
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uw
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = ux
	goto k
i7:
	oo = -2
	dy = s
	dz = oo
	dA = hE
	dB = o
	dC = ah
	dD = oo
	goto k
i8:
	dy = s
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = r
	goto k
bR:
	dy = s
	dz = h
	dA = h
	dB = o
	dC = o
	dD = r
	goto k
bS:
	op = cg
	goto bT
bU:
	oq = cP
	goto bV
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32) {
	C := m.StepsLeft
	a := m.M
	var bf, dA, eZ, dB, cv, bg, l, f, d, b, bh, n, o, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, e0, dC, bE, D, p, j, h, bF, E, F, bG, bH, bI int32
	var bJ, bK, bL, dD, ac, cw, bM, dE, bN, q, g, e, c, bO, r, s int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, e1, dF, cb, G, t, k, i, cc, H, I int32
	var cd, ce, cf, cg, ch, ci, dG, cx int32
	var cy, dH, dI, dJ, dK, dL, dM, ad, e2, e3, u, e4, v, e5, ae, e6 int64
	var e7, w, e8, x, e9, J, dN, dO, fa, fb, fc, fd, fe, ff, fg, fh int64
	var af, fi, fj, fk, fl, ag, fm, fn, fo, fp, dP, fq, fr, fs, ft, fu int64
	var fv, fw, fx, ah, fy, fz, fA, fB, ai, fC, fD, fE, fF, dQ, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, aj, fO, fP, fQ, fR, ak, fS, fT, fU, fV int64
	var dR, dS, cz, dT, K, cj, dU, cA, dV, ck, dW, cB, cC, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, al, f4, f5, f6, f7, cD, am, f8, f9, ga, gb int64
	var L, cl, gc, gd, ge, gf, gg, gh, gi, gj, an, gk, gl, gm, gn, cE int64
	var ao, gp, gq, gr, gs, cF, gt, gu, gv, gw, gx, gy, gz, gA, ap, gB int64
	var gC, gD, gE, cG, aq, gF, gG, gH, gI, cH, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, ar, gR, gS, gT, gU, dX, cI, as, gV, gW, gX, gY, dY, cJ int64
	var dZ, d0, cK, d1, d2, cL, cM, gZ, g0, g1, g2, g3, g4, g5, g6, at int64
	var g7, g8, g9, ha, cN, au, hb, hc, hd, he, Y, cm, hf, hg, hh, hi int64
	var hj, hk, hl, hm, av, hn, ho, hp, hq, cO, aw, hr, hs, ht, hu, cP int64
	var hv, hw, hx, hy, hz, hA, hB, hC, ax, hD, hE, hF, hG, cQ, ay, hH int64
	var hI, hJ, hK, cR, hL, hM, hN, hO, hP, hQ, hR, hS, az, hT, hU, hV int64
	var hW, d3, aA, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cS int64
	var d4, d5, d6, cT, cU, d7, d8, d9, ea, eb, ec, ed, cV, ee, cn, ef int64
	var eg, cW, eh, ei, ej, cX, cY, aB, h9, ia, N, ib, O, ic, cZ, aC int64
	var id, ie, P, ig, Q, ih, Z, co, ii, ij, ik, il, im, in, io, ip int64
	var aD, iq, ir, is, it, c0, aE, iu, iv, iw, ix, c1, iy, iz, iA, iB int64
	var iC, iD, iE, iF, aF, iG, iH, iI, iJ, c2, aG, iK, iL, iM, iN, c3 int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, aH, iW, iX, iY, iZ, ek, aI, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, c4, el, em, en int64
	var eo, ep, eq, aJ, jd, je, y, jf, z, jg, aK, jh, ji, A, jj, B int64
	var jk, R, er, es, jl, jm, jn, jo, jp, jq, jr, js, aL, jt, ju, jv int64
	var jw, aM, jx, jy, jz, jA, et, jB, jC, jD, jE, jF, jG, jH, jI, aN int64
	var jJ, jK, jL, jM, aO, jN, jO, jP, jQ, eu, jR, jS, jT, jU, jV, jW int64
	var jX, jY, aP, jZ, j0, j1, j2, aQ, j3, j4, j5, j6, ev, ew, c5, ex int64
	var S, cp, ey, c6, ez, cq, eA, c7, c8, j7, j8, j9, ka, kb, kc, kd int64
	var ke, aR, kf, kg, kh, ki, c9, aS, kj, kk, kl, km, T, cr, kn, ko int64
	var kp, kq, kr, ks, kt, ku, aT, kv, kw, kx, ky, da, aU, kz, kA, kB int64
	var kC, db, kD, kE, kF, kG, kH, kI, kJ, kK, aV, kL, kM, kN, kO, dc int64
	var aW, kP, kQ, kR, kS, dd, kT, kU, kV, kW, kX, kY, kZ, k0, aX, k1 int64
	var k2, k3, k4, eB, de, aY, k5, k6, k7, k8, eC, df, eD, eE, dg, eF int64
	var eG, dh, di, k9, la, lb, lc, ld, le, lf, lg, aZ, lh, li, lj, lk int64
	var dj, a0, ll, lm, ln, lo, aa, cs, lp, lq, lr, ls, lt, lu, lv, lw int64
	var a1, lx, ly, lz, lA, dk, a2, lB, lC, lD, lE, dl, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, a3, lN, lO, lP, lQ, dm, a4, lR, lS, lT, lU, dn int64
	var lV, lW, lX, lY, lZ, l3, l4, l5, a5, l6, l7, l8, l9, eH, a6, ma int64
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, do, eI, eJ, eK, dp int64
	var dq, eL, eM, eN, eO, eP, eQ, eR, dr, eS, ct, eT, eU, ds, eV, eW int64
	var eX, dt, du, a7, mm, mn, U, mo, V, mp, dv, a8, mq, mr, W, ms int64
	var X, mt, ab, cu, mu, mv, mw, mx, my, mz, mA, mB, a9, mC, mD, mE int64
	var mF, dw, ba, mG, mH, mI, mJ, dx, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var bb, mS, mT, mU, mV, dy, bc, mW, mX, mY, mZ, dz, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, bd, m8, m9, na, nb, eY, be, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no int64
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dA = bf + l2
	if uint32(dA) <= 63 {
		if l2 != 0 {
			base.MemoryCopy(m, l0+bf+32, l1, l2)
		} else {
		}
		eZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		cx = eZ + l2
	} else {
		if bf != 0 {
			dB = l0 + 32
			cv = 64 - bf
			if cv != 0 {
				base.MemoryCopy(m, bf+dB, l1, cv)
			} else {
			}
			cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			dH = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			dI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			dJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			dK = *(*int64)(unsafe.Add(a, uint32(l0)))
			dL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			dM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			ad = dL ^ dM
			bg = base.I32_wrap_i64(ad)
			l = 13
			f = 2040
			e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(l)%32))&f)+uint32(_consts[178])))
			d = 255
			b = 3
			e3 = *(*int64)(unsafe.Add(a, uint32(bg&d<<(uint(b)%32))+uint32(_consts[179])))
			u = 32
			e4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			v = 48
			e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			ae = dJ ^ (dK - (e2 ^ e3 ^ e4 ^ e5))
			bh = base.I32_wrap_i64(ae)
			n = 21
			e6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[180])))
			o = 5
			e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[181])))
			w = 40
			e8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			x = 56
			e9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			J = 5
			dN = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			dO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(n)%32))&f)+uint32(_consts[180])))
			fd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(o)%32))&f)+uint32(_consts[181])))
			fe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			fg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[178])))
			fh = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[179])))
			af = dN ^ ((dO+(fa^(fb^(fc^fd))))*J - (fe ^ (ff ^ (fg ^ fh))))
			bi = base.I32_wrap_i64(af)
			fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[178])))
			fj = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[179])))
			fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			ag = dI ^ ((e6^e7^e8^e9+ad)*J - (fi ^ fj ^ fk ^ fl))
			bj = base.I32_wrap_i64(ag)
			fm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[180])))
			fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[181])))
			fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			dP = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[180])))
			ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[181])))
			fu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			fw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[178])))
			fx = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[179])))
			ah = dP ^ ((fq^(fr^(fs^ft))+ae)*J - (fu ^ (fv ^ (fw ^ fx))))
			bk = base.I32_wrap_i64(ah)
			fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[178])))
			fz = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[179])))
			fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			ai = dH ^ ((fm^fn^fo^fp+af)*J - (fy ^ fz ^ fA ^ fB))
			bl = base.I32_wrap_i64(ai)
			fC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[180])))
			fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[181])))
			fE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			dQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[180])))
			fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[181])))
			fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			fM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[178])))
			fN = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[179])))
			aj = dQ ^ ((fG^(fH^(fI^fJ))+ag)*J - (fK ^ (fL ^ (fM ^ fN))))
			bm = base.I32_wrap_i64(aj)
			fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[178])))
			fP = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[179])))
			fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			ak = cy ^ ((fC^fD^fE^fF+ah)*J - (fO ^ fP ^ fQ ^ fR))
			bn = base.I32_wrap_i64(ak)
			fS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[180])))
			fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[181])))
			fU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			dR = -6510615555426900571
			dS = dL - (cy ^ dR)
			cz = dJ ^ dS
			dT = cz + dN
			K = -1
			cj = 19
			dU = dI - (dT ^ (cz^K)<<(uint(cj)%64))
			cA = dP ^ dU
			dV = dH + cA
			ck = 23
			dW = dQ - (dV ^ int64(uint64(cA^K)>>(uint(ck)%64)))
			cB = cy ^ dW
			cC = cB + dS
			fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			fY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[180])))
			fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[181])))
			f0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			f2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[178])))
			f3 = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[179])))
			al = cC ^ ((fW^(fX^(fY^fZ))+ai)*J - (f0 ^ (f1 ^ (f2 ^ f3))))
			bo = base.I32_wrap_i64(al)
			f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[178])))
			f5 = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[179])))
			f6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			cD = cz - (cC ^ (cB^K)<<(uint(cj)%64))
			am = (fS^fT^fU^fV+aj)*J - (f4 ^ f5 ^ f6 ^ f7) ^ cD
			bp = base.I32_wrap_i64(am)
			f8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[180])))
			f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[181])))
			ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			L = 7
			cl = dT ^ cD
			gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			ge = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[180])))
			gf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[181])))
			gg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[178])))
			gj = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[179])))
			an = cl ^ ((gc^(gd^(ge^gf))+ak)*L - (gg ^ (gh ^ (gi ^ gj))))
			bq = base.I32_wrap_i64(an)
			gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[178])))
			gl = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[179])))
			gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			cE = cl + dU
			ao = (f8^f9^ga^gb+al)*L - (gk ^ gl ^ gm ^ gn) ^ cE
			br = base.I32_wrap_i64(ao)
			gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[180])))
			gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[181])))
			gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			cF = cA - (cE ^ int64(uint64(cl^K)>>(uint(ck)%64)))
			gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			gv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[180])))
			gw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[181])))
			gx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			gz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[178])))
			gA = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[179])))
			ap = cF ^ ((gt^(gu^(gv^gw))+am)*L - (gx ^ (gy ^ (gz ^ gA))))
			bs = base.I32_wrap_i64(ap)
			gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[178])))
			gC = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[179])))
			gD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			cG = cF ^ dV
			aq = (gp^gq^gr^gs+an)*L - (gB ^ gC ^ gD ^ gE) ^ cG
			bt = base.I32_wrap_i64(aq)
			gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[180])))
			gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[181])))
			gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			cH = cG + dW
			gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			gL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[180])))
			gM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[181])))
			gN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			gP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[178])))
			gQ = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[179])))
			ar = cH ^ ((gJ^(gK^(gL^gM))+ao)*L - (gN ^ (gO ^ (gP ^ gQ))))
			bu = base.I32_wrap_i64(ar)
			gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[178])))
			gS = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[179])))
			gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			dX = 81985529216486895
			cI = cB - (cH ^ dX)
			as = (gF^gG^gH^gI+ap)*L - (gR ^ gS ^ gT ^ gU) ^ cI
			bv = base.I32_wrap_i64(as)
			gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[180])))
			gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[181])))
			gX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			dY = cC - (cI ^ dR)
			cJ = dY ^ cD
			dZ = cl + cJ
			d0 = cE - (dZ ^ (cJ^K)<<(uint(cj)%64))
			cK = cF ^ d0
			d1 = cK + cG
			d2 = cH - (d1 ^ int64(uint64(cK^K)>>(uint(ck)%64)))
			cL = cI ^ d2
			cM = cL + dY
			gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			g1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[180])))
			g2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[181])))
			g3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			g5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[178])))
			g6 = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[179])))
			at = cM ^ ((gZ^(g0^(g1^g2))+aq)*L - (g3 ^ (g4 ^ (g5 ^ g6))))
			bw = base.I32_wrap_i64(at)
			g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[178])))
			g8 = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[179])))
			g9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			cN = cJ - (cM ^ (cL^K)<<(uint(cj)%64))
			au = (gV^gW^gX^gY+ar)*L - (g7 ^ g8 ^ g9 ^ ha) ^ cN
			bx = base.I32_wrap_i64(au)
			hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[181])))
			hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			Y = 9
			cm = dZ ^ cN
			hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			hh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[181])))
			hj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			hl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[178])))
			hm = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[179])))
			av = cm ^ ((hf^(hg^(hh^hi))+as)*Y - (hj ^ (hk ^ (hl ^ hm))))
			by = base.I32_wrap_i64(av)
			hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[178])))
			ho = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[179])))
			hp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			cO = cm + d0
			aw = (hb^hc^hd^he+at)*Y - (hn ^ ho ^ hp ^ hq) ^ cO
			bz = base.I32_wrap_i64(aw)
			hr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[181])))
			ht = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			hu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			cP = cK - (cO ^ int64(uint64(cm^K)>>(uint(ck)%64)))
			hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			hx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[181])))
			hz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			hB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[178])))
			hC = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[179])))
			ax = cP ^ ((hv^(hw^(hx^hy))+au)*Y - (hz ^ (hA ^ (hB ^ hC))))
			bA = base.I32_wrap_i64(ax)
			hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[178])))
			hE = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[179])))
			hF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			cQ = d1 ^ cP
			ay = (hr^hs^ht^hu+av)*Y - (hD ^ hE ^ hF ^ hG) ^ cQ
			bB = base.I32_wrap_i64(ay)
			hH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[181])))
			hJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			hK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			cR = cQ + d2
			hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			hN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[181])))
			hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			hR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[178])))
			hS = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[179])))
			az = cR ^ ((hL^(hM^(hN^hO))+aw)*Y - (hP ^ (hQ ^ (hR ^ hS))))
			bC = base.I32_wrap_i64(az)
			hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[178])))
			hU = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[179])))
			hV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			hW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			d3 = cL - (cR ^ dX)
			aA = (hH^hI^hJ^hK+ax)*Y - (hT ^ hU ^ hV ^ hW) ^ d3
			bD = base.I32_wrap_i64(aA)
			hX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[180])))
			hY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[181])))
			hZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			h0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
			h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
			h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[180])))
			h4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[181])))
			h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
			h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
			h7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[178])))
			h8 = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[179])))
			e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			cS = aA
			d4 = cm
			d5 = cM
			d6 = cQ
			cT = d3
			cU = (h1^(h2^(h3^h4))+ay)*Y - (h5 ^ (h6 ^ (h7 ^ h8)))
			d7 = cO
			d8 = cP
			d9 = cR
			ea = cN
			eb = hX ^ hY ^ hZ ^ h0 + az
			dC = e0 & 1
			for {
				C--
				if C < 0 {
					C = base.StepsOut(m, C)
				}
				ec = eb * 9
				if dC != 0 {
					ed = d5 - (cT ^ -6510615555426900571)
					cV = ed ^ ea
					ee = d4 + cV
					cn = -1
					ef = 19
					eg = d7 - (ee ^ (cV^cn)<<(uint(ef)%64))
					cW = eg ^ d8
					eh = cW + d6
					ei = 23
					ej = d9 - (eh ^ int64(uint64(cW^cn)>>(uint(ei)%64)))
					cX = cT ^ ej
					cY = cX + ed
					aB = cU ^ cY
					bE = base.I32_wrap_i64(aB)
					D = 13
					p = 2040
					h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&p)+uint32(_consts[178])))
					j = 255
					h = 3
					ia = *(*int64)(unsafe.Add(a, uint32(bE&j<<(uint(h)%32))+uint32(_consts[179])))
					N = 32
					ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					O = 48
					ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					cZ = cV - (cY ^ (cX^cn)<<(uint(ef)%64))
					aC = ec - (h9 ^ ia ^ ib ^ ic) ^ cZ
					bF = base.I32_wrap_i64(aC)
					E = 21
					id = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[180])))
					F = 5
					ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(F)%32))&p)+uint32(_consts[181])))
					P = 40
					ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					Q = 56
					ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					Z = 9
					co = ee ^ cZ
					ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&p)+uint32(_consts[180])))
					il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(F)%32))&p)+uint32(_consts[181])))
					im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					io = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&p)+uint32(_consts[178])))
					ip = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[179])))
					aD = co ^ ((ii^(ij^(ik^il))+cS)*Z - (im ^ (in ^ (io ^ ip))))
					bG = base.I32_wrap_i64(aD)
					iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[178])))
					ir = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[179])))
					is = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					c0 = co + eg
					aE = (id^ie^ig^ih+aB)*Z - (iq ^ ir ^ is ^ it) ^ c0
					bH = base.I32_wrap_i64(aE)
					iu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[180])))
					iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[181])))
					iw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					c1 = cW - (c0 ^ int64(uint64(co^cn)>>(uint(ei)%64)))
					iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					iA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[180])))
					iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[181])))
					iC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					iE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[178])))
					iF = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[179])))
					aF = c1 ^ ((iy^(iz^(iA^iB))+aC)*Z - (iC ^ (iD ^ (iE ^ iF))))
					bI = base.I32_wrap_i64(aF)
					iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[178])))
					iH = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[179])))
					iI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					c2 = eh ^ c1
					aG = (iu^iv^iw^ix+aD)*Z - (iG ^ iH ^ iI ^ iJ) ^ c2
					bJ = base.I32_wrap_i64(aG)
					iK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[180])))
					iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[181])))
					iM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					iN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					c3 = c2 + ej
					iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					iQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[180])))
					iR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[181])))
					iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[178])))
					iV = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[179])))
					aH = c3 ^ ((iO^(iP^(iQ^iR))+aE)*Z - (iS ^ (iT ^ (iU ^ iV))))
					bK = base.I32_wrap_i64(aH)
					iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[178])))
					iX = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[179])))
					iY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					iZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					ek = cX - (c3 ^ 81985529216486895)
					aI = (iK^iL^iM^iN+aF)*Z - (iW ^ iX ^ iY ^ iZ) ^ ek
					bL = base.I32_wrap_i64(aI)
					i0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[180])))
					i1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[181])))
					i2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					i3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
					i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
					i6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[180])))
					i7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[181])))
					i8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
					i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
					ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[178])))
					jb = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[179])))
					cS = aI
					d4 = co
					d5 = cY
					d6 = c2
					cT = ek
					cU = (i4^(i5^(i6^i7))+aG)*Z - (i8 ^ (i9 ^ (ja ^ jb)))
					d7 = c0
					d8 = c1
					d9 = c3
					ea = cZ
					eb = i0 ^ i1 ^ i2 ^ i3 + aH
					dC = 0
					continue
				}
				break
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU + dM
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS - dO
			*(*int64)(unsafe.Add(a, uint32(l0))) = ec ^ dK
			base.MemoryFill(m, dB, int32(0), int32(64))
			jc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jc + 512
			dD = cv
		} else {
			dD = 0
		}
		ac = dA & 63
		cw = l0 + 32
		bM = dD
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			dE = bM - -64
			if uint32(dE) <= uint32(l2) {
				base.MemoryCopy(m, cw, l1+bM, int32(64))
				c4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
				el = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				em = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				en = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				eo = *(*int64)(unsafe.Add(a, uint32(l0)))
				ep = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				eq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				aJ = ep ^ eq
				bN = base.I32_wrap_i64(aJ)
				q = 13
				g = 2040
				jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(q)%32))&g)+uint32(_consts[178])))
				e = 255
				c = 3
				je = *(*int64)(unsafe.Add(a, uint32(bN&e<<(uint(c)%32))+uint32(_consts[179])))
				y = 32
				jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				z = 48
				jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				aK = en ^ (eo - (jd ^ je ^ jf ^ jg))
				bO = base.I32_wrap_i64(aK)
				r = 21
				jh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[180])))
				s = 5
				ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[181])))
				A = 40
				jj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				B = 56
				jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				R = 5
				er = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				jl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				jn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(r)%32))&g)+uint32(_consts[180])))
				jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(s)%32))&g)+uint32(_consts[181])))
				jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[178])))
				js = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[179])))
				aL = er ^ ((es+(jl^(jm^(jn^jo))))*R - (jp ^ (jq ^ (jr ^ js))))
				bP = base.I32_wrap_i64(aL)
				jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[178])))
				ju = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[179])))
				jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				aM = em ^ ((jh^ji^jj^jk+aJ)*R - (jt ^ ju ^ jv ^ jw))
				bQ = base.I32_wrap_i64(aM)
				jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[180])))
				jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[181])))
				jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				et = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				jC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[180])))
				jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[181])))
				jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				jH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[178])))
				jI = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[179])))
				aN = et ^ ((jB^(jC^(jD^jE))+aK)*R - (jF ^ (jG ^ (jH ^ jI))))
				bR = base.I32_wrap_i64(aN)
				jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[178])))
				jK = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[179])))
				jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				aO = el ^ ((jx^jy^jz^jA+aL)*R - (jJ ^ jK ^ jL ^ jM))
				bS = base.I32_wrap_i64(aO)
				jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[180])))
				jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[181])))
				jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				eu = *(*int64)(unsafe.Add(a, uint32(l0)+80))
				jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				jS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				jT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[180])))
				jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[181])))
				jV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				jX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[178])))
				jY = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[179])))
				aP = eu ^ ((jR^(jS^(jT^jU))+aM)*R - (jV ^ (jW ^ (jX ^ jY))))
				bT = base.I32_wrap_i64(aP)
				jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[178])))
				j0 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[179])))
				j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				aQ = c4 ^ ((jN^jO^jP^jQ+aN)*R - (jZ ^ j0 ^ j1 ^ j2))
				bU = base.I32_wrap_i64(aQ)
				j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[180])))
				j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[181])))
				j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				ev = -6510615555426900571
				ew = ep - (c4 ^ ev)
				c5 = en ^ ew
				ex = c5 + er
				S = -1
				cp = 19
				ey = em - (ex ^ (c5^S)<<(uint(cp)%64))
				c6 = et ^ ey
				ez = el + c6
				cq = 23
				eA = eu - (ez ^ int64(uint64(c6^S)>>(uint(cq)%64)))
				c7 = c4 ^ eA
				c8 = c7 + ew
				j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				j8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				j9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[180])))
				ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				kd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[178])))
				ke = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[179])))
				aR = c8 ^ ((j7^(j8^(j9^ka))+aO)*R - (kb ^ (kc ^ (kd ^ ke))))
				bV = base.I32_wrap_i64(aR)
				kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[178])))
				kg = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[179])))
				kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				c9 = c5 - (c8 ^ (c7^S)<<(uint(cp)%64))
				aS = (j3^j4^j5^j6+aP)*R - (kf ^ kg ^ kh ^ ki) ^ c9
				bW = base.I32_wrap_i64(aS)
				kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[180])))
				kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				T = 7
				cr = ex ^ c9
				kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				ko = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				kp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[180])))
				kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				kt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[178])))
				ku = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[179])))
				aT = cr ^ ((kn^(ko^(kp^kq))+aQ)*T - (kr ^ (ks ^ (kt ^ ku))))
				bX = base.I32_wrap_i64(aT)
				kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[178])))
				kw = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[179])))
				kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				da = cr + ey
				aU = (kj^kk^kl^km+aR)*T - (kv ^ kw ^ kx ^ ky) ^ da
				bY = base.I32_wrap_i64(aU)
				kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[180])))
				kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				db = c6 - (da ^ int64(uint64(cr^S)>>(uint(cq)%64)))
				kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				kE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				kF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[180])))
				kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				kJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[178])))
				kK = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[179])))
				aV = db ^ ((kD^(kE^(kF^kG))+aS)*T - (kH ^ (kI ^ (kJ ^ kK))))
				bZ = base.I32_wrap_i64(aV)
				kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[178])))
				kM = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[179])))
				kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				dc = db ^ ez
				aW = (kz^kA^kB^kC+aT)*T - (kL ^ kM ^ kN ^ kO) ^ dc
				b0 = base.I32_wrap_i64(aW)
				kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[180])))
				kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				dd = dc + eA
				kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				kU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				kV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[180])))
				kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[181])))
				kX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				kZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[178])))
				k0 = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[179])))
				aX = dd ^ ((kT^(kU^(kV^kW))+aU)*T - (kX ^ (kY ^ (kZ ^ k0))))
				b1 = base.I32_wrap_i64(aX)
				k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[178])))
				k2 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[179])))
				k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				eB = 81985529216486895
				de = c7 - (dd ^ eB)
				aY = (kP^kQ^kR^kS+aV)*T - (k1 ^ k2 ^ k3 ^ k4) ^ de
				b2 = base.I32_wrap_i64(aY)
				k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[180])))
				k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[181])))
				k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				eC = c8 - (de ^ ev)
				df = eC ^ c9
				eD = cr + df
				eE = da - (eD ^ (df^S)<<(uint(cp)%64))
				dg = db ^ eE
				eF = dg + dc
				eG = dd - (eF ^ int64(uint64(dg^S)>>(uint(cq)%64)))
				dh = de ^ eG
				di = dh + eC
				k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				la = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[180])))
				lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[181])))
				ld = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				lf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[178])))
				lg = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[179])))
				aZ = di ^ ((k9^(la^(lb^lc))+aW)*T - (ld ^ (le ^ (lf ^ lg))))
				b3 = base.I32_wrap_i64(aZ)
				lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[178])))
				li = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[179])))
				lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				dj = df - (di ^ (dh^S)<<(uint(cp)%64))
				a0 = (k5^k6^k7^k8+aX)*T - (lh ^ li ^ lj ^ lk) ^ dj
				b4 = base.I32_wrap_i64(a0)
				ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[180])))
				lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[181])))
				ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				aa = 9
				cs = eD ^ dj
				lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				lq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[180])))
				ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[181])))
				lt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				lv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[178])))
				lw = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[179])))
				a1 = cs ^ ((lp^(lq^(lr^ls))+aY)*aa - (lt ^ (lu ^ (lv ^ lw))))
				b5 = base.I32_wrap_i64(a1)
				lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[178])))
				ly = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[179])))
				lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				dk = cs + eE
				a2 = (ll^lm^ln^lo+aZ)*aa - (lx ^ ly ^ lz ^ lA) ^ dk
				b6 = base.I32_wrap_i64(a2)
				lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[180])))
				lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[181])))
				lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				dl = dg - (dk ^ int64(uint64(cs^S)>>(uint(cq)%64)))
				lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				lG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[180])))
				lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[181])))
				lJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				lL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[178])))
				lM = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[179])))
				a3 = dl ^ ((lF^(lG^(lH^lI))+a0)*aa - (lJ ^ (lK ^ (lL ^ lM))))
				b7 = base.I32_wrap_i64(a3)
				lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[178])))
				lO = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[179])))
				lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				dm = eF ^ dl
				a4 = (lB^lC^lD^lE+a1)*aa - (lN ^ lO ^ lP ^ lQ) ^ dm
				b8 = base.I32_wrap_i64(a4)
				lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[180])))
				lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[181])))
				lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				dn = dm + eG
				lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				lW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				lX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[180])))
				lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[181])))
				lZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				l3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[178])))
				l5 = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[179])))
				a5 = dn ^ ((lV^(lW^(lX^lY))+a2)*aa - (lZ ^ (l3 ^ (l4 ^ l5))))
				b9 = base.I32_wrap_i64(a5)
				l6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[178])))
				l7 = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[179])))
				l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				eH = dh - (dn ^ eB)
				a6 = (lR^lS^lT^lU+a3)*aa - (l6 ^ l7 ^ l8 ^ l9) ^ eH
				ca = base.I32_wrap_i64(a6)
				ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[180])))
				mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[181])))
				mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
				mf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
				mg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[180])))
				mh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[181])))
				mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
				mj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
				mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[178])))
				ml = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[179])))
				e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
				do = a6
				eI = cs
				eJ = di
				eK = dm
				dp = eH
				dq = (me^(mf^(mg^mh))+a4)*aa - (mi ^ (mj ^ (mk ^ ml)))
				eL = dk
				eM = dl
				eN = dn
				eO = dj
				eP = ma ^ mb ^ mc ^ md + a5
				dF = e1 & 1
				for {
					C--
					if C < 0 {
						C = base.StepsOut(m, C)
					}
					eQ = eP * 9
					if dF&1 != 0 {
						eR = eJ - (dp ^ -6510615555426900571)
						dr = eR ^ eO
						eS = eI + dr
						ct = -1
						eT = 19
						eU = eL - (eS ^ (dr^ct)<<(uint(eT)%64))
						ds = eU ^ eM
						eV = ds + eK
						eW = 23
						eX = eN - (eV ^ int64(uint64(ds^ct)>>(uint(eW)%64)))
						dt = dp ^ eX
						du = dt + eR
						a7 = dq ^ du
						cb = base.I32_wrap_i64(a7)
						G = 13
						t = 2040
						mm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(G)%32))&t)+uint32(_consts[178])))
						k = 255
						i = 3
						mn = *(*int64)(unsafe.Add(a, uint32(cb&k<<(uint(i)%32))+uint32(_consts[179])))
						U = 32
						mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						V = 48
						mp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						dv = dr - (du ^ (dt^ct)<<(uint(eT)%64))
						a8 = eQ - (mm ^ mn ^ mo ^ mp) ^ dv
						cc = base.I32_wrap_i64(a8)
						H = 21
						mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[180])))
						I = 5
						mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[181])))
						W = 40
						ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						X = 56
						mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						ab = 9
						cu = eS ^ dv
						mu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						mv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						mw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(H)%32))&t)+uint32(_consts[180])))
						mx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(I)%32))&t)+uint32(_consts[181])))
						my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						mz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[178])))
						mB = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[179])))
						a9 = cu ^ ((mu^(mv^(mw^mx))+do)*ab - (my ^ (mz ^ (mA ^ mB))))
						cd = base.I32_wrap_i64(a9)
						mC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[178])))
						mD = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[179])))
						mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						mF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						dw = cu + eU
						ba = (mq^mr^ms^mt+a7)*ab - (mC ^ mD ^ mE ^ mF) ^ dw
						ce = base.I32_wrap_i64(ba)
						mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[180])))
						mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[181])))
						mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						dx = ds - (dw ^ int64(uint64(cu^ct)>>(uint(eW)%64)))
						mK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						mL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						mM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[180])))
						mN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[181])))
						mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						mP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[178])))
						mR = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[179])))
						bb = dx ^ ((mK^(mL^(mM^mN))+a8)*ab - (mO ^ (mP ^ (mQ ^ mR))))
						cf = base.I32_wrap_i64(bb)
						mS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[178])))
						mT = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[179])))
						mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						mV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						dy = eV ^ dx
						bc = (mG^mH^mI^mJ+a9)*ab - (mS ^ mT ^ mU ^ mV) ^ dy
						cg = base.I32_wrap_i64(bc)
						mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[180])))
						mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[181])))
						mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						dz = dy + eX
						m0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						m1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						m2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[180])))
						m3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[181])))
						m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						m5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[178])))
						m7 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[179])))
						bd = dz ^ ((m0^(m1^(m2^m3))+ba)*ab - (m4 ^ (m5 ^ (m6 ^ m7))))
						ch = base.I32_wrap_i64(bd)
						m8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[178])))
						m9 = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[179])))
						na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						eY = dt - (dz ^ 81985529216486895)
						be = (mW^mX^mY^mZ+bb)*ab - (m8 ^ m9 ^ na ^ nb) ^ eY
						ci = base.I32_wrap_i64(be)
						nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[180])))
						nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[181])))
						ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						ng = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
						nh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
						ni = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[180])))
						nj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[181])))
						nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
						nl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
						nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[178])))
						nn = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[179])))
						do = be
						eI = cu
						eJ = du
						eK = dy
						dp = eY
						dq = (ng^(nh^(ni^nj))+bc)*ab - (nk ^ (nl ^ (nm ^ nn)))
						eL = dw
						eM = dx
						eN = dz
						eO = dv
						eP = nc ^ nd ^ ne ^ nf + bd
						dF = 0
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq + eq
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do - es
				*(*int64)(unsafe.Add(a, uint32(l0))) = eQ ^ eo
				no = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = no + 512
				bM = dE
				continue
			}
			break
			break
		}
		dG = 64 - ac
		if dG != 0 {
			base.MemoryFill(m, ac+cw, int32(0), dG)
		} else {
		}
		if ac == 0 {
			cx = ac
		} else {
			base.MemoryCopy(m, cw, l1+bM, ac)
			cx = ac
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cx
	m.StepsLeft = C
	return
}
func Fn5091(m *base.Module, l0 int32) {
	C := m.StepsLeft
	a := m.M
	var cw, dJ, bh, cx, dK, dL, e0, dM, bf, dN, dO, bi, l, f, d, b int32
	var bj, n, o, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, e1, dP, bG, D, p, j, h int32
	var bH, E, F, bI, bJ, bK, bL, bM, bN, dQ, bO, q, g, e, c, bP int32
	var r, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, e2, dR, cc, G, t, k, i, cd int32
	var H, I, ce, cf, cg, ch, ci, cj int32
	var e3, bg, cy, dS, dT, dU, dV, dW, dX, ad, e4, e5, u, e6, v, e7 int64
	var ae, e8, e9, w, fa, x, fb, J, dY, dZ, fc, fd, fe, ff, fg, fh int64
	var fi, fj, af, fk, fl, fm, fn, ag, fo, fp, fq, fr, d0, fs, ft, fu int64
	var fv, fw, fx, fy, fz, ah, fA, fB, fC, fD, ai, fE, fF, fG, fH, d1 int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, aj, fQ, fR, fS, fT, ak, fU, fV int64
	var fW, fX, d2, d3, cz, d4, K, ck, d5, cA, d6, cl, d7, cB, cC, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, al, f6, f7, f8, f9, cD, am, ga, gb int64
	var gc, gd, L, cm, ge, gf, gg, gh, gi, gj, gk, gl, an, gm, gn, gp int64
	var gq, cE, ao, gr, gs, gt, gu, cF, gv, gw, gx, gy, gz, gA, gB, gC int64
	var ap, gD, gE, gF, gG, cG, aq, gH, gI, gJ, gK, cH, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, ar, gT, gU, gV, gW, d8, cI, as, gX, gY, gZ, g0 int64
	var d9, cJ, ea, eb, cK, ec, ed, cL, cM, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, at, g9, ha, hb, hc, cN, au, hd, he, hf, hg, Y, cn, hh, hi int64
	var hj, hk, hl, hm, hn, ho, av, hp, hq, hr, hs, cO, aw, ht, hu, hv int64
	var hw, cP, hx, hy, hz, hA, hB, hC, hD, hE, ax, hF, hG, hH, hI, cQ int64
	var ay, hJ, hK, hL, hM, cR, hN, hO, hP, hQ, hR, hS, hT, hU, az, hV int64
	var hW, hX, hY, ee, aA, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, cS, cT, ef, eg, cU, eh, ei, ej, ek, el, em, en, eo, cV, ep int64
	var co, eq, er, cW, es, et, eu, cX, cY, aB, ib, ic, N, id, O, ie int64
	var cZ, aC, ig, ih, P, ii, Q, ij, Z, cp, ik, il, im, in, io, ip int64
	var iq, ir, aD, is, it, iu, iv, c0, aE, iw, ix, iy, iz, c1, iA, iB int64
	var iC, iD, iE, iF, iG, iH, aF, iI, iJ, iK, iL, c2, aG, iM, iN, iO int64
	var iP, c3, iQ, iR, iS, iT, iU, iV, iW, iX, aH, iY, iZ, i0, i1, ev int64
	var aI, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aa, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, aJ, jo, jp, y, jq, z, jr, aK, js, jt, A, ju, B, jv int64
	var R, jw, jx, jy, jz, jA, jB, jC, jD, aL, jE, jF, jG, jH, aM, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, aN, jU, jV, jW, jX int64
	var aO, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, aP, ka, kb int64
	var kc, kd, aQ, ke, kf, kg, kh, ew, ex, de, ey, S, cq, ez, df, eA int64
	var cr, eB, dg, dh, ki, kj, kk, kl, km, kn, ko, kp, aR, kq, kr, ks int64
	var kt, di, aS, ku, kv, kw, kx, T, cs, ky, kz, kA, kB, kC, kD, kE int64
	var kF, aT, kG, kH, kI, kJ, dj, aU, kK, kL, kM, kN, dk, kO, kP, kQ int64
	var kR, kS, kT, kU, kV, aV, kW, kX, kY, kZ, dl, aW, k0, k1, k2, k3 int64
	var dm, k4, k5, k6, k7, k8, k9, la, lb, aX, lc, ld, le, lf, eC, dn int64
	var aY, lg, lh, li, lj, eD, do, eE, eF, dp, eG, eH, dq, dr, lk, ll int64
	var lm, ln, lo, lp, lq, lr, aZ, ls, lt, lu, lv, ds, a0, lw, lx, ly int64
	var lz, ab, ct, lA, lB, lC, lD, lE, lF, lG, lH, a1, lI, lJ, lK, lL int64
	var dt, a2, lM, lN, lO, lP, du, lQ, lR, lS, lT, lU, lV, lW, lX, a3 int64
	var lY, lZ, l1, l2, dv, a4, l3, l4, l5, l6, dw, l7, l8, l9, ma, mb int64
	var mc, md, me, a5, mf, mg, mh, mi, eI, a6, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, dx, dy, eJ, eK, dz, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, dA, eT, cu, eU, eV, dB, eW, eX, eY, dC, dD, a7, mv int64
	var mw, U, mx, V, my, dE, a8, mz, mA, W, mB, X, mC, ac, cv, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, a9, mL, mM, mN, mO, dF, ba, mP, mQ int64
	var mR, mS, dG, mT, mU, mV, mW, mX, mY, mZ, m0, bb, m1, m2, m3, m4 int64
	var dH, bc, m5, m6, m7, m8, dI, m9, na, nb, nc, nd, ne, nf, ng, bd int64
	var nh, ni, nj, nk, eZ, be, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw int64
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cw + dJ
	bh = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(cw+bh))) = uint8(dJ)
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = e3 + base.I64_extend_i32_u(cw)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dK = cx & 7
	if dK != 0 {
		dL = 8 - dK
		if dL != 0 {
			base.MemoryFill(m, cx+bh, int32(0), dL)
		} else {
		}
		e0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dM = e0&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dM
		bf = dM
	} else {
		bf = cx
	}
	dN = bf + bh
	if 57 <= uint32(bf) {
		dO = 64 - bf
		if dO != 0 {
			base.MemoryFill(m, dN, int32(0), dO)
		} else {
		}
		cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		dS = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		dT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		dU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dV = *(*int64)(unsafe.Add(a, uint32(l0)))
		dW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		ad = dW ^ dX
		bi = base.I32_wrap_i64(ad)
		l = 13
		f = 2040
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[178])))
		d = 255
		b = 3
		e5 = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[179])))
		u = 32
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		v = 48
		e7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		ae = dU ^ (dV - (e4 ^ e5 ^ e6 ^ e7))
		bj = base.I32_wrap_i64(ae)
		n = 21
		e8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[180])))
		o = 5
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[181])))
		w = 40
		fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		x = 56
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		J = 5
		dY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		fd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[180])))
		ff = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[181])))
		fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[178])))
		fj = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[179])))
		af = dY ^ ((dZ+(fc^(fd^(fe^ff))))*J - (fg ^ (fh ^ (fi ^ fj))))
		bk = base.I32_wrap_i64(af)
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[178])))
		fl = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[179])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		ag = dT ^ ((e8^e9^fa^fb+ad)*J - (fk ^ fl ^ fm ^ fn))
		bl = base.I32_wrap_i64(ag)
		fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[180])))
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[181])))
		fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		d0 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		ft = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[180])))
		fv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[181])))
		fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[178])))
		fz = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[179])))
		ah = d0 ^ ((fs^(ft^(fu^fv))+ae)*J - (fw ^ (fx ^ (fy ^ fz))))
		bm = base.I32_wrap_i64(ah)
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[178])))
		fB = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[179])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		fD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		ai = dS ^ ((fo^fp^fq^fr+af)*J - (fA ^ fB ^ fC ^ fD))
		bn = base.I32_wrap_i64(ai)
		fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[180])))
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[181])))
		fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		d1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		fJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[180])))
		fL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[181])))
		fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[178])))
		fP = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[179])))
		aj = d1 ^ ((fI^(fJ^(fK^fL))+ag)*J - (fM ^ (fN ^ (fO ^ fP))))
		bo = base.I32_wrap_i64(aj)
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[178])))
		fR = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[179])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		ak = cy ^ ((fE^fF^fG^fH+ah)*J - (fQ ^ fR ^ fS ^ fT))
		bp = base.I32_wrap_i64(ak)
		fU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[180])))
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[181])))
		fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		d2 = -6510615555426900571
		d3 = dW - (cy ^ d2)
		cz = dU ^ d3
		d4 = dY + cz
		K = -1
		ck = 19
		d5 = dT - (d4 ^ (cz^K)<<(uint(ck)%64))
		cA = d0 ^ d5
		d6 = dS + cA
		cl = 23
		d7 = d1 - (d6 ^ int64(uint64(cA^K)>>(uint(cl)%64)))
		cB = cy ^ d7
		cC = cB + d3
		fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		fZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[180])))
		f1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[181])))
		f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[178])))
		f5 = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[179])))
		al = cC ^ ((fY^(fZ^(f0^f1))+ai)*J - (f2 ^ (f3 ^ (f4 ^ f5))))
		bq = base.I32_wrap_i64(al)
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[178])))
		f7 = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[179])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		cD = cz - (cC ^ (cB^K)<<(uint(ck)%64))
		am = (fU^fV^fW^fX+aj)*J - (f6 ^ f7 ^ f8 ^ f9) ^ cD
		br = base.I32_wrap_i64(am)
		ga = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		L = 7
		cm = cD ^ d4
		ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		gf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[178])))
		gl = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[179])))
		an = cm ^ ((ge^(gf^(gg^gh))+ak)*L - (gi ^ (gj ^ (gk ^ gl))))
		bs = base.I32_wrap_i64(an)
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[178])))
		gn = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[179])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		cE = cm + d5
		ao = (ga^gb^gc^gd+al)*L - (gm ^ gn ^ gp ^ gq) ^ cE
		bt = base.I32_wrap_i64(ao)
		gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		cF = cA - (cE ^ int64(uint64(cm^K)>>(uint(cl)%64)))
		gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		gw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[178])))
		gC = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[179])))
		ap = cF ^ ((gv^(gw^(gx^gy))+am)*L - (gz ^ (gA ^ (gB ^ gC))))
		bu = base.I32_wrap_i64(ap)
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[178])))
		gE = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[179])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		gG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		cG = cF ^ d6
		aq = (gr^gs^gt^gu+an)*L - (gD ^ gE ^ gF ^ gG) ^ cG
		bv = base.I32_wrap_i64(aq)
		gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		cH = cG + d7
		gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		gM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[178])))
		gS = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[179])))
		ar = cH ^ ((gL^(gM^(gN^gO))+ao)*L - (gP ^ (gQ ^ (gR ^ gS))))
		bw = base.I32_wrap_i64(ar)
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[178])))
		gU = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[179])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		d8 = 81985529216486895
		cI = cB - (cH ^ d8)
		as = (gH^gI^gJ^gK+ap)*L - (gT ^ gU ^ gV ^ gW) ^ cI
		bx = base.I32_wrap_i64(as)
		gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[180])))
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[181])))
		gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		d9 = cC - (cI ^ d2)
		cJ = d9 ^ cD
		ea = cm + cJ
		eb = cE - (ea ^ (cJ^K)<<(uint(ck)%64))
		cK = cF ^ eb
		ec = cG + cK
		ed = cH - (ec ^ int64(uint64(cK^K)>>(uint(cl)%64)))
		cL = cI ^ ed
		cM = cL + d9
		g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		g2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[180])))
		g4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[181])))
		g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[178])))
		g8 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[179])))
		at = cM ^ ((g1^(g2^(g3^g4))+aq)*L - (g5 ^ (g6 ^ (g7 ^ g8))))
		by = base.I32_wrap_i64(at)
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[178])))
		ha = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[179])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		cN = cJ - (cM ^ (cL^K)<<(uint(ck)%64))
		au = (gX^gY^gZ^g0+ar)*L - (g9 ^ ha ^ hb ^ hc) ^ cN
		bz = base.I32_wrap_i64(au)
		hd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[180])))
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[181])))
		hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		Y = 9
		cn = cN ^ ea
		hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		hi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[180])))
		hk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[181])))
		hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[178])))
		ho = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[179])))
		av = cn ^ ((hh^(hi^(hj^hk))+as)*Y - (hl ^ (hm ^ (hn ^ ho))))
		bA = base.I32_wrap_i64(av)
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[178])))
		hq = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[179])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		cO = eb + cn
		aw = (hd^he^hf^hg+at)*Y - (hp ^ hq ^ hr ^ hs) ^ cO
		bB = base.I32_wrap_i64(aw)
		ht = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[180])))
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[181])))
		hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		cP = cK - (cO ^ int64(uint64(cn^K)>>(uint(cl)%64)))
		hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		hy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[180])))
		hA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[181])))
		hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[178])))
		hE = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[179])))
		ax = cP ^ ((hx^(hy^(hz^hA))+au)*Y - (hB ^ (hC ^ (hD ^ hE))))
		bC = base.I32_wrap_i64(ax)
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[178])))
		hG = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[179])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		cQ = cP ^ ec
		ay = (ht^hu^hv^hw+av)*Y - (hF ^ hG ^ hH ^ hI) ^ cQ
		bD = base.I32_wrap_i64(ay)
		hJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[180])))
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[181])))
		hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		cR = cQ + ed
		hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		hP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[180])))
		hQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[181])))
		hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[178])))
		hU = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[179])))
		az = cR ^ ((hN^(hO^(hP^hQ))+aw)*Y - (hR ^ (hS ^ (hT ^ hU))))
		bE = base.I32_wrap_i64(az)
		hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[178])))
		hW = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[179])))
		hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		ee = cL - (cR ^ d8)
		aA = (hJ^hK^hL^hM+ax)*Y - (hV ^ hW ^ hX ^ hY) ^ ee
		bF = base.I32_wrap_i64(aA)
		hZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(n)%32))&f)+uint32(_consts[180])))
		h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(o)%32))&f)+uint32(_consts[181])))
		h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[179])))
		h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[178])))
		h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[180])))
		h6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[181])))
		h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[181])))
		h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[180])))
		h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(l)%32))&f)+uint32(_consts[178])))
		ia = *(*int64)(unsafe.Add(a, uint32(bF&d<<(uint(b)%32))+uint32(_consts[179])))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		cS = aA
		cT = ee
		ef = cQ
		eg = cN
		cU = (h3^(h4^(h5^h6))+ay)*Y - (h7 ^ (h8 ^ (h9 ^ ia)))
		eh = cM
		ei = cO
		ej = cn
		ek = cP
		el = cR
		em = hZ ^ h0 ^ h1 ^ h2 + az
		dP = e1 & 1
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			en = em * 9
			if dP&1 != 0 {
				eo = eh - (cT ^ -6510615555426900571)
				cV = eo ^ eg
				ep = ej + cV
				co = -1
				eq = 19
				er = ei - (ep ^ (cV^co)<<(uint(eq)%64))
				cW = er ^ ek
				es = cW + ef
				et = 23
				eu = el - (es ^ int64(uint64(cW^co)>>(uint(et)%64)))
				cX = cT ^ eu
				cY = cX + eo
				aB = cU ^ cY
				bG = base.I32_wrap_i64(aB)
				D = 13
				p = 2040
				ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[178])))
				j = 255
				h = 3
				ic = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[179])))
				N = 32
				id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				O = 48
				ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				cZ = cV - (cY ^ (cX^co)<<(uint(eq)%64))
				aC = en - (ib ^ ic ^ id ^ ie) ^ cZ
				bH = base.I32_wrap_i64(aC)
				E = 21
				ig = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[180])))
				F = 5
				ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[181])))
				P = 40
				ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				Q = 56
				ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				Z = 9
				cp = cZ ^ ep
				ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				il = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[180])))
				in = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[181])))
				io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[178])))
				ir = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[179])))
				aD = cp ^ ((ik^(il^(im^in))+cS)*Z - (io ^ (ip ^ (iq ^ ir))))
				bI = base.I32_wrap_i64(aD)
				is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[178])))
				it = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[179])))
				iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				iv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				c0 = cp + er
				aE = (ig^ih^ii^ij+aB)*Z - (is ^ it ^ iu ^ iv) ^ c0
				bJ = base.I32_wrap_i64(aE)
				iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[180])))
				ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[181])))
				iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				c1 = cW - (c0 ^ int64(uint64(cp^co)>>(uint(et)%64)))
				iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				iB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[180])))
				iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[181])))
				iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[178])))
				iH = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[179])))
				aF = c1 ^ ((iA^(iB^(iC^iD))+aC)*Z - (iE ^ (iF ^ (iG ^ iH))))
				bK = base.I32_wrap_i64(aF)
				iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[178])))
				iJ = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[179])))
				iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				iL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				c2 = es ^ c1
				aG = (iw^ix^iy^iz+aD)*Z - (iI ^ iJ ^ iK ^ iL) ^ c2
				bL = base.I32_wrap_i64(aG)
				iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[180])))
				iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[181])))
				iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				c3 = c2 + eu
				iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[180])))
				iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[181])))
				iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[178])))
				iX = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[179])))
				aH = c3 ^ ((iQ^(iR^(iS^iT))+aE)*Z - (iU ^ (iV ^ (iW ^ iX))))
				bM = base.I32_wrap_i64(aH)
				iY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[178])))
				iZ = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[179])))
				i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				i1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				ev = cX - (c3 ^ 81985529216486895)
				aI = (iM^iN^iO^iP+aF)*Z - (iY ^ iZ ^ i0 ^ i1) ^ ev
				bN = base.I32_wrap_i64(aI)
				i2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(E)%32))&p)+uint32(_consts[180])))
				i3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(F)%32))&p)+uint32(_consts[181])))
				i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[179])))
				i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[178])))
				i8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[180])))
				i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[181])))
				ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[181])))
				jb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[180])))
				jc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(D)%32))&p)+uint32(_consts[178])))
				jd = *(*int64)(unsafe.Add(a, uint32(bN&j<<(uint(h)%32))+uint32(_consts[179])))
				cS = aI
				cT = ev
				ef = c2
				eg = cZ
				cU = (i6^(i7^(i8^i9))+aG)*Z - (ja ^ (jb ^ (jc ^ jd)))
				eh = cY
				ei = c0
				ej = cp
				ek = c1
				el = c3
				em = i2 ^ i3 ^ i4 ^ i5 + aH
				dP = 0
				continue
			}
			break
			break
		}
		base.MemoryFill(m, bh, int32(0), int32(56))
		aa = 0
		c4 = aa
		c5 = aa
		c6 = aa
		c7 = aa
		c8 = aa
		c9 = aa
		da = en ^ dV
		db = cU + dX
		dc = cS - dZ
		dd = aa
	} else {
		dQ = 56 - bf
		if dQ != 0 {
			base.MemoryFill(m, dN, int32(0), dQ)
		} else {
		}
		je = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		jf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		jg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		jh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		ji = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		jj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		jk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		jl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		jm = *(*int64)(unsafe.Add(a, uint32(l0)))
		jn = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		c4 = ji
		c5 = jf
		c6 = je
		c7 = jg
		c8 = jh
		c9 = jj
		da = jm
		db = jk
		dc = jl
		dd = jn
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aJ = c9 ^ db
	bO = base.I32_wrap_i64(aJ)
	q = 13
	g = 2040
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[178])))
	e = 255
	c = 3
	jp = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[179])))
	y = 32
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	z = 48
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	aK = da - (jo ^ jp ^ jq ^ jr) ^ c4
	bP = base.I32_wrap_i64(aK)
	r = 21
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[180])))
	s = 5
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[181])))
	A = 40
	ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	B = 56
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	R = 5
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	jx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[180])))
	jz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[181])))
	jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[178])))
	jD = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[179])))
	aL = (jw^(jx^(jy^jz))+dc)*R - (jA ^ (jB ^ (jC ^ jD))) ^ c8
	bQ = base.I32_wrap_i64(aL)
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[178])))
	jF = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[179])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	aM = (js^jt^ju^jv+aJ)*R - (jE ^ jF ^ jG ^ jH) ^ c7
	bR = base.I32_wrap_i64(aM)
	jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[180])))
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[181])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	jN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[180])))
	jP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[181])))
	jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[178])))
	jT = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[179])))
	aN = (jM^(jN^(jO^jP))+aK)*R - (jQ ^ (jR ^ (jS ^ jT))) ^ c5
	bS = base.I32_wrap_i64(aN)
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[178])))
	jV = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[179])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	aO = (jI^jJ^jK^jL+aL)*R - (jU ^ jV ^ jW ^ jX) ^ c6
	bT = base.I32_wrap_i64(aO)
	jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[180])))
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[181])))
	j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	j3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[180])))
	j5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[181])))
	j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[178])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[179])))
	aP = (j2^(j3^(j4^j5))+aM)*R - (j6 ^ (j7 ^ (j8 ^ j9))) ^ dd
	bU = base.I32_wrap_i64(aP)
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kb = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[179])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	aQ = (jY^jZ^j0^j1+aN)*R - (ka ^ kb ^ kc ^ kd) ^ bg
	bV = base.I32_wrap_i64(aQ)
	ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[180])))
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[181])))
	kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	ew = -6510615555426900571
	ex = c9 - (bg ^ ew)
	de = c4 ^ ex
	ey = c8 + de
	S = -1
	cq = 19
	ez = c7 - (ey ^ (de^S)<<(uint(cq)%64))
	df = c5 ^ ez
	eA = c6 + df
	cr = 23
	eB = dd - (eA ^ int64(uint64(df^S)>>(uint(cr)%64)))
	dg = bg ^ eB
	dh = dg + ex
	ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	kj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[180])))
	kl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[181])))
	km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kp = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[179])))
	aR = dh ^ ((ki^(kj^(kk^kl))+aO)*R - (km ^ (kn ^ (ko ^ kp))))
	bW = base.I32_wrap_i64(aR)
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kr = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[179])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	di = de - (dh ^ (dg^S)<<(uint(cq)%64))
	aS = (ke^kf^kg^kh+aP)*R - (kq ^ kr ^ ks ^ kt) ^ di
	bX = base.I32_wrap_i64(aS)
	ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[180])))
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[181])))
	kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	T = 7
	cs = di ^ ey
	ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	kz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[180])))
	kB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[181])))
	kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kF = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[179])))
	aT = cs ^ ((ky^(kz^(kA^kB))+aQ)*T - (kC ^ (kD ^ (kE ^ kF))))
	bY = base.I32_wrap_i64(aT)
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kH = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[179])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	dj = cs + ez
	aU = (ku^kv^kw^kx+aR)*T - (kG ^ kH ^ kI ^ kJ) ^ dj
	bZ = base.I32_wrap_i64(aU)
	kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[180])))
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[181])))
	kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	dk = df - (dj ^ int64(uint64(cs^S)>>(uint(cr)%64)))
	kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	kP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[180])))
	kR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[181])))
	kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kV = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[179])))
	aV = dk ^ ((kO^(kP^(kQ^kR))+aS)*T - (kS ^ (kT ^ (kU ^ kV))))
	b0 = base.I32_wrap_i64(aV)
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[178])))
	kX = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[179])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	dl = dk ^ eA
	aW = (kK^kL^kM^kN+aT)*T - (kW ^ kX ^ kY ^ kZ) ^ dl
	b1 = base.I32_wrap_i64(aW)
	k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[180])))
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[181])))
	k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	dm = dl + eB
	k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	k5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[180])))
	k7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[181])))
	k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lb = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[179])))
	aX = dm ^ ((k4^(k5^(k6^k7))+aU)*T - (k8 ^ (k9 ^ (la ^ lb))))
	b2 = base.I32_wrap_i64(aX)
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[178])))
	ld = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[179])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	eC = 81985529216486895
	dn = dg - (dm ^ eC)
	aY = (k0^k1^k2^k3+aV)*T - (lc ^ ld ^ le ^ lf) ^ dn
	b3 = base.I32_wrap_i64(aY)
	lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[180])))
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[181])))
	li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	eD = dh - (dn ^ ew)
	do = eD ^ di
	eE = cs + do
	eF = dj - (eE ^ (do^S)<<(uint(cq)%64))
	dp = dk ^ eF
	eG = dl + dp
	eH = dm - (eG ^ int64(uint64(dp^S)>>(uint(cr)%64)))
	dq = dn ^ eH
	dr = dq + eD
	lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	ll = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[180])))
	ln = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[181])))
	lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lr = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[179])))
	aZ = dr ^ ((lk^(ll^(lm^ln))+aW)*T - (lo ^ (lp ^ (lq ^ lr))))
	b4 = base.I32_wrap_i64(aZ)
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lt = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[179])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	ds = do - (dr ^ (dq^S)<<(uint(cq)%64))
	a0 = (lg^lh^li^lj+aX)*T - (ls ^ lt ^ lu ^ lv) ^ ds
	b5 = base.I32_wrap_i64(a0)
	lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[180])))
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[181])))
	ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	ab = 9
	ct = ds ^ eE
	lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	lB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[180])))
	lD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[181])))
	lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lH = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[179])))
	a1 = ct ^ ((lA^(lB^(lC^lD))+aY)*ab - (lE ^ (lF ^ (lG ^ lH))))
	b6 = base.I32_wrap_i64(a1)
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lJ = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[179])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	dt = eF + ct
	a2 = (lw^lx^ly^lz+aZ)*ab - (lI ^ lJ ^ lK ^ lL) ^ dt
	b7 = base.I32_wrap_i64(a2)
	lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[180])))
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[181])))
	lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	du = dp - (dt ^ int64(uint64(ct^S)>>(uint(cr)%64)))
	lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	lR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[180])))
	lT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[181])))
	lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lX = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[179])))
	a3 = du ^ ((lQ^(lR^(lS^lT))+a0)*ab - (lU ^ (lV ^ (lW ^ lX))))
	b8 = base.I32_wrap_i64(a3)
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[178])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[179])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	l2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	dv = du ^ eG
	a4 = (lM^lN^lO^lP+a1)*ab - (lY ^ lZ ^ l1 ^ l2) ^ dv
	b9 = base.I32_wrap_i64(a4)
	l3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[180])))
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[181])))
	l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	dw = dv + eH
	l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	l9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[180])))
	ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[181])))
	mb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	md = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[178])))
	me = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[179])))
	a5 = dw ^ ((l7^(l8^(l9^ma))+a2)*ab - (mb ^ (mc ^ (md ^ me))))
	ca = base.I32_wrap_i64(a5)
	mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[178])))
	mg = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[179])))
	mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	eI = dq - (dw ^ eC)
	a6 = (l3^l4^l5^l6+a3)*ab - (mf ^ mg ^ mh ^ mi) ^ eI
	cb = base.I32_wrap_i64(a6)
	mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[180])))
	mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[181])))
	ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[179])))
	mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[178])))
	mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[180])))
	mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[181])))
	mr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[181])))
	ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[180])))
	mt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[178])))
	mu = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[179])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dx = a6
	dy = eI
	eJ = dv
	eK = ds
	dz = (mn^(mo^(mp^mq))+a4)*ab - (mr ^ (ms ^ (mt ^ mu)))
	eL = dr
	eM = dt
	eN = ct
	eO = du
	eP = dw
	eQ = mj ^ mk ^ ml ^ mm + a5
	dR = e2 & 1
	for {
		C--
		if C < 0 {
			C = base.StepsOut(m, C)
		}
		eR = eQ * 9
		if dR&1 != 0 {
			eS = eL - (dy ^ -6510615555426900571)
			dA = eS ^ eK
			eT = eN + dA
			cu = -1
			eU = 19
			eV = eM - (eT ^ (dA^cu)<<(uint(eU)%64))
			dB = eV ^ eO
			eW = dB + eJ
			eX = 23
			eY = eP - (eW ^ int64(uint64(dB^cu)>>(uint(eX)%64)))
			dC = dy ^ eY
			dD = dC + eS
			a7 = dz ^ dD
			cc = base.I32_wrap_i64(a7)
			G = 13
			t = 2040
			mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[178])))
			k = 255
			i = 3
			mw = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[179])))
			U = 32
			mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			V = 48
			my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			dE = dA - (dD ^ (dC^cu)<<(uint(eU)%64))
			a8 = eR - (mv ^ mw ^ mx ^ my) ^ dE
			cd = base.I32_wrap_i64(a8)
			H = 21
			mz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[180])))
			I = 5
			mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[181])))
			W = 40
			mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			X = 56
			mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			ac = 9
			cv = dE ^ eT
			mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[180])))
			mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[181])))
			mH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			mJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[178])))
			mK = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[179])))
			a9 = cv ^ ((mD^(mE^(mF^mG))+dx)*ac - (mH ^ (mI ^ (mJ ^ mK))))
			ce = base.I32_wrap_i64(a9)
			mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[178])))
			mM = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[179])))
			mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			dF = cv + eV
			ba = (mz^mA^mB^mC+a7)*ac - (mL ^ mM ^ mN ^ mO) ^ dF
			cf = base.I32_wrap_i64(ba)
			mP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[180])))
			mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[181])))
			mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			dG = dB - (dF ^ int64(uint64(cv^cu)>>(uint(eX)%64)))
			mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[180])))
			mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[181])))
			mX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			mZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[178])))
			m0 = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[179])))
			bb = dG ^ ((mT^(mU^(mV^mW))+a8)*ac - (mX ^ (mY ^ (mZ ^ m0))))
			cg = base.I32_wrap_i64(bb)
			m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[178])))
			m2 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[179])))
			m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			dH = eW ^ dG
			bc = (mP^mQ^mR^mS+a9)*ac - (m1 ^ m2 ^ m3 ^ m4) ^ dH
			ch = base.I32_wrap_i64(bc)
			m5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[180])))
			m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[181])))
			m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			dI = dH + eY
			m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			nb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[180])))
			nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[181])))
			nd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			nf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[178])))
			ng = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[179])))
			bd = dI ^ ((m9^(na^(nb^nc))+ba)*ac - (nd ^ (ne ^ (nf ^ ng))))
			ci = base.I32_wrap_i64(bd)
			nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[178])))
			ni = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[179])))
			nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			eZ = dC - (dI ^ 81985529216486895)
			be = (m5^m6^m7^m8+bb)*ac - (nh ^ ni ^ nj ^ nk) ^ eZ
			cj = base.I32_wrap_i64(be)
			nl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[180])))
			nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[181])))
			nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			no = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			np = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[179])))
			nq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[178])))
			nr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[180])))
			ns = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[181])))
			nt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[181])))
			nu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[180])))
			nv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(G)%32))&t)+uint32(_consts[178])))
			nw = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[179])))
			dx = be
			dy = eZ
			eJ = dH
			eK = dE
			dz = (np^(nq^(nr^ns))+bc)*ac - (nt ^ (nu ^ (nv ^ nw)))
			eL = dD
			eM = dF
			eN = cv
			eO = dG
			eP = dI
			eQ = nl ^ nm ^ nn ^ no + bd
			dR = 0
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz + db
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx - dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR ^ da
	m.StepsLeft = C
	return
}
