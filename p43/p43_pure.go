package p43

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p37"
	"math"
	"unsafe"
)

func Fn325(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cq, fU, e, N, cr, cs, fV, ct, cu, bc, cv, cw, fW, fX, fY, fZ int32
	var cx, f0, f1, g, f2, bd, be, f3, f4, O, cy, cz, cA, cB, cC, cD int32
	var bf, E, cE, cF, bg, c, bh, P, cG, Q, f5, bi, bj, bk, z, bl int32
	var at, cH, bm, R, S, cI, cJ, T, cK, bn, cL, bo, cM, bp, H, u int32
	var A, au, h, f6, cN, cO, cP, cQ, av, aw, bq, cR, cS, br, ax, ay int32
	var bs, cT, az, U, bt, cU, cV, I, aA, cW, bu, aB, cX, cY, V, bv int32
	var cZ, f7, c0, W, c1, bw, c2, f8, bx, by, f9, c3, bz, bA, c4, bB int32
	var aC, c5, X, bC, bD, ga, c6, aD, c7, bE, aE, c8, J, c9, gb, da int32
	var db, dc, dd, de, bF, gc, gd, bG, K, aF, bH, aG, bI, bJ, df, dg int32
	var ge, gf, gg, dh, di, gh, gi, gj, aH, Y, dj, dk, gk, gl, gm, Z int32
	var bK, dl, dm, aI, dn, gn, gp, gq, do, dp, bL, dq, dr, gr, gs, aa int32
	var gt, gu, f, gv, ds, dt, ab, du, dv, dw, dx, dy, dz, dA, dB, gw int32
	var gx, gy, dC, v, p, F, q, aJ, gz, gA, dD, dE, ac, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, ad, i, bM, dN, gB, dO, aK, dP, bN, dQ, dR int32
	var dS, bO, bP, gC, dT, bQ, dU, aL, bR, dV, dW, gD, aM, aN, gE, aO int32
	var gF, aP, bS, dX, dY, dZ, d0, gG, aQ, bT, gH, aR, d1, gI, gJ, d2 int32
	var gK, gL, d3, d4, gM, d5, ae, gN, d6, gO, gP, d7, d8, gQ, gR, d9 int32
	var ea, eb, d, r, bU, l, s, ec, gS, ed, aS, ee, bV, ef, eg, eh int32
	var bW, bX, gT, ei, bY, ej, aT, bZ, ek, el, gU, aU, aV, gV, aW, gW int32
	var aX, b0, em, en, eo, ep, gX, aY, b1, gY, B, gZ, eq, er, af, es int32
	var et, eu, ev, ew, aZ, C, g0, g1, g2, ex, ey, ag, ez, eA, eB, eC int32
	var eD, eE, ah, t, eF, eG, g3, eH, eI, eJ, eK, g4, g5, ai, g6, g7 int32
	var eL, eM, aj, eN, eO, eP, eQ, eR, b2, b3, eS, ak, al, b4, g8, g9 int32
	var ha, hb, eT, hc, hd, he, hf, hg, eU, eV, eW, eX, b5, b6, eY, b7 int32
	var a0, hh, hi, eZ, e0, am, e1, e2, e3, e4, e5, b8, e6, b9, e7, hj int32
	var ca, cb, e8, cc, a1, cd, e9, hk, fa, hl, ce, cf, cg, ch, hm, fb int32
	var fc, fd, fe, ff, fg, fh, a2, a3, a4, w, x, n, j, y, k, fi int32
	var fj, hn, fk, fl, fm, ho, fn, fo, hp, D, o, G, fp, fq, hq, fr int32
	var an int32
	var ci, cj, fs, ft, fu, fv, fw, fx, hr, hs, fy, fz, fA, fB, ht, hu int64
	var fC, fD, fE, fF, hv, hw, fG, fH, fI, fJ, hx, hy, fK int64
	var hz, a5, fL, hA, L, fM, hB, a6, hC, fN, hD, a7, hE, fO, ao, ap float64
	var a8, fP, fQ, ck, hF, aq, hG, fR, cl, cm, a9, ba, fS, cn, ar, fT float64
	var as, hH, hI, co, bb, cp float64
	_ = f5
	cq = 0
	fU = m.G0
	e = fU - 16
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto N
	}
O:
	*(*float64)(unsafe.Add(a, uint32(e))) = l0
	ci = base.I64_reinterpret_f64(l0)
	ct = base.I32_wrap_i64(int64(uint64(ci) >> 32))
	if ci < 0 {
		goto P
	}
	bc = ct
	cv = 0
Q:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cv)
	cw = 2146435072
	if bc&cw == cw {
		goto R
	}
	hz = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(hz, float64(0)) != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	g = Fn310(m, e, e+8, e+12)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = int32(uint32(bd)>>20) & 2047
	if be != 0 {
		goto T
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = f3 + f4
	if -1041 <= O {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = cz
	cB = cz << (uint(-1042-O) % 32)
V:
	cC = bd
	cD = cA
	fs = base.I64_reinterpret_f64(base.F64_convert_i32_u(cB)) - 139611588448485376
	bf = O - 1
W:
	a5 = base.F64_add(base.F64_mul(base.F64_convert_i32_s(bf), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(fs), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	E = base.I32_trunc_sat_f64_s(a5) - base.F64_ne(a5, base.F64_trunc(a5))&base.F64_lt(a5, float64(0))
	if 22 < uint32(E) {
		bg = cC
		c = E
		bh = cD
		goto o
	}
	fL = *(*float64)(unsafe.Add(a, uint32(e)))
	ft = base.I64_reinterpret_f64(fL)
	cE = base.I32_wrap_i64(int64(uint64(ft) >> 32))
	cF = base.I32_wrap_i64(ft)
	hA = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[1])))
	if base.F64_lt(fL, hA) == 0 {
		bg = cE
		c = E
		bh = cF
		goto o
	}
	bg = cE
	c = E - 1
	bh = cF
o:
	P = 0
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = cG + (bf ^ -1)
	f5 = base.B2i32(P <= Q)
	if P <= Q {
		goto X
	}
	bi = P - Q
Y:
	if P <= Q {
		goto Z
	}
	bj = 0
aa:
	if 0 <= c {
		goto ab
	}
	bk = bj
	z = bi - c
	bl = cq
	at = 0 - c
ac:
	cH = -1
	bm = 1
	if uint32(l1) <= 9 {
		goto ad
	}
	R = 0
ae:
	if uint32(R) < 6 {
		goto af
	}
	S = R - 4
ag:
	switch S - 2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		cI = bm
		goto p
	case 3:
		cK = bm
		goto q
	default:
		bp = 18
		H = cH
		u = cH
		A = bm
		au = cq
	}
r:
	m.StepsLeft = b - 1
	h = Fn327(m, bp)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if base.B2i32(5 < uint32(R))|base.B2i32(14 < uint32(u)) == 0 {
		goto aj
	}
	bz = bg
	bA = bh
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(c4 < 0)|base.B2i32(14 < c) != 0 {
		goto al
	}
	as = *(*float64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[1])))
	bB = 0
	if base.B2i32(au < bB)&base.B2i32(u <= bB) == bB {
		goto am
	}
	aC = 0
	if u < aC {
		fh = aC
		goto s
	}
	c5 = 0
	hI = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_le(hI, base.F64_mul(as, float64(5))) != 0 {
		a2 = g
		a3 = c5
		a4 = aC
		goto d
	}
	ce = g
	cf = c5
	cg = aC
	ch = c
t:
	hm = 49
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hm)
	fb = 1
	fc = ce
	fd = cf
	fe = cg
	ff = ch + fb
	fg = h + fb
an:
	w = fg
	x = fc
	n = fd
	j = fe
	y = ff
	k = 0
b:
	if n != 0 {
		goto ao
	}
u:
	if j == 0 {
		D = w
		o = x
		G = y
		goto c
	}
	fk = 0
	if base.B2i32(k == fk)|base.B2i32(j == k) == fk {
		goto ap
	}
aq:
	if j != 0 {
		goto ar
	}
v:
	D = w
	o = x
	G = y
c:
	if o != 0 {
		goto as
	}
w:
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + 1
	if l5 == fr {
		an = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	an = h
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return an
N:
	cr = N - 4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cs
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = int32(1) << (uint(cs) % 32)
	m.StepsLeft = b - 1
	Fn314(m, cr)
	a = m.M
	b = m.StepsLeft
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	if fV == N {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	goto O
at:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	goto au
P:
	cu = ct & 2147483647
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cu
	bc = cu
	cv = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	if base.I32_wrap_i64(ci)|bc&1048575 == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	fY = Fn326(m, 8862335, l5, 3)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	an = fY
	goto e
av:
	m.StepsLeft = b - 1
	fW = Fn326(m, 8392442, l5, 8)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX == 0 {
		an = fW
		goto e
	}
a:
	m.StepsLeft = b
	return 0
S:
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = cx
	m.StepsLeft = b - 1
	f0 = Fn326(m, 8973683, l5, cx)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	an = f0
	goto e
T:
	cj = *(*int64)(unsafe.Add(a, uint32(e)))
	cC = base.I32_wrap_i64(int64(uint64(cj) >> 32))
	cD = base.I32_wrap_i64(cj)
	fs = cj&4503599627370495 | 4607182418800017408
	bf = be - 1023
	goto W
U:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = cy
	cB = int32(int64(bd<<(uint(-1010-O)%32)) | int64(int32(uint32(cy)>>(uint(O+1042)%32))))
	goto V
X:
	bi = P
	goto Y
Z:
	bj = Q
	goto aa
ab:
	bk = c + bj
	z = bi
	bl = c
	at = 0
	goto ac
q:
	bn = 1
	cL = l2 + c
	bo = cL + bn
	if bo <= bn {
		goto aw
	}
	cM = bo
ax:
	bp = cM
	H = cL
	u = bo
	A = cK
	au = l2
	goto r
ai:
	cK = 0
	goto q
p:
	cJ = 1
	if l2 <= cJ {
		goto ay
	}
	T = l2
az:
	bp = T
	H = T
	u = T
	A = cI
	au = T
	goto r
ah:
	cI = 0
	goto p
ad:
	R = l1
	goto ae
af:
	S = R
	goto ag
ay:
	T = cJ
	goto az
aw:
	cM = bn
	goto ax
d:
	w = h
	x = a2
	n = a3
	j = a4
	y = au ^ -1
	k = 0
	goto b
s:
	a2 = g
	a3 = 0
	a4 = fh
	goto d
j:
	if 0 < F {
		goto aA
	}
	switch S - 3 {
	case 0, 2:
		goto aB
	default:
	}
aA:
	if A == 0 {
		goto aC
	}
	d3 = bL + df
	if d3 <= 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	d4 = Fn315(m, p, d3)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	d5 = d4
	ae = d4
aE:
	if dn == 0 {
		goto aF
	}
	d9 = d5
aG:
	ea = 1
	eb = bA & ea
	d = v
	r = d9
	bU = F - ea
	l = h
	s = ae
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = 0
	ec = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gS < ec {
		B = 0
		goto f
	}
	ed = 1
	aS = ec - ed
	ee = aS << 2
	bV = 20
	ef = ee + bV
	eg = d + ef
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bW = f + bV
	bX = bW + ee
	gT = *(*int32)(unsafe.Add(a, uint32(bX)))
	ei = gT + ed
	bY = base.I32_div_u_s(eh, ei)
	ej = d + bV
	if uint32(eh) < uint32(ei) {
		aW = aS
		goto k
	}
	aT = ej
	bZ = bW
	fE = fD
	fF = fD
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(aT))))
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	fG = hw*base.I64_extend_i32_u(bY) + fF
	fH = hv - (fE + fG&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(aT))) = uint32(fH)
	ek = 4
	fI = 32
	el = bZ + ek
	if uint32(el) <= uint32(bX) {
		aT = aT + ek
		bZ = el
		fE = int64(uint64(fH)>>(uint(fI)%64)) & 1
		fF = int64(uint64(fG) >> (uint(fI) % 64))
		goto aI
	}
	gU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if gU != 0 {
		aW = aS
		goto k
	}
	aU = aS
	aV = ef
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV < 25 {
		goto x
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d+aV-4)))
	if gV != 0 {
		goto x
	}
	aU = aU - 1
	aV = aV - 4
	goto aJ
y:
	v = aa
	p = Y
	F = u
	q = c
	goto j
z:
	D = dC
	o = g
	G = aA
	goto c
aK:
	dC = V + 1
	goto z
aL:
	D = X + 1
	o = g
	G = c
	goto c
al:
	if A == 0 {
		goto aM
	}
	if be != 0 {
		goto aN
	}
	bF = c4 + 1075
aO:
	m.StepsLeft = b - 1
	gc = Fn311(m, 1)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	bG = bF + z
	K = bF + bk
	aF = gc
aP:
	bH = 0
	if base.B2i32(z <= bH)|base.B2i32(K <= bH) == bH {
		goto aQ
	}
	bI = bG
	bJ = K
	df = z
aR:
	if at == 0 {
		goto aS
	}
	if A != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	gi = Fn312(m, g, at)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	aH = gi
	Y = aF
A:
	dj = 1
	m.StepsLeft = b - 1
	dk = Fn311(m, dj)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if 0 < bl {
		goto aU
	}
	Z = dk
aV:
	bK = 0
	if base.B2i32(A == bK)&base.B2i32(1 < S)|bA|(base.B2i32(bz&2145386496 == bK)|bz&1048575) == bK {
		goto aW
	}
	dm = bI
	aI = bJ
	dn = dj
aX:
	gn = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(Z+16+gn<<2)))
	m.StepsLeft = b - 1
	gq = Fn323(m, gp)
	a = m.M
	b = m.StepsLeft
	do = 0
	if do < aI {
		goto aY
	}
	dp = do
aZ:
	bL = (gq - dp + 28) & 31
	dq = bL + aI
	dr = bL + dm
	if 0 < dr {
		goto a0
	}
	aa = aH
a1:
	if 0 < dq {
		goto a2
	}
	f = Z
a3:
	if uint32(E) < 23 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dt = gv - ds
	if dt != 0 {
		goto a4
	}
	ab = ds<<2 + 16
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	dv = *(*int32)(unsafe.Add(a, uint32(f+ab)))
	if du != dv {
		goto a6
	}
	dx = 4
	if 24 < ab+dx {
		ab = ab - dx
		goto a5
	}
	dy = 0
a7:
	dz = dy
a8:
	if 0 <= dz {
		goto y
	}
	dA = c - 1
	m.StepsLeft = b - 1
	dB = Fn309(m, aa, 10, 0)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if A == 0 {
		v = dB
		p = Y
		F = H
		q = dA
		goto j
	}
	m.StepsLeft = b - 1
	gx = Fn309(m, Y, 10, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	v = dB
	p = gx
	F = H
	q = dA
	goto j
l:
	c8 = 1
	J = bE - c8
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c9 != 57 {
		goto ba
	}
	if h != J {
		J = J - 1
		goto a9
	}
	gb = 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gb)
	db = h + c8
	dc = h
	dd = aE + 1
	de = 49
bb:
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(de)
	D = db
	o = g
	G = dd
	goto c
B:
	bE = c7
	aE = aA
	goto l
bc:
	*(*float64)(unsafe.Add(a, uint32(e))) = ba
	c7 = V + 1
	goto B
aj:
	L = *(*float64)(unsafe.Add(a, uint32(e)))
	if 0 < c {
		goto bd
	}
	cS = 0
	if c == cS {
		goto be
	}
	br = 0 - c
	hD = *(*float64)(unsafe.Add(a, uint32(br&15<<3)+uint32(_consts[1])))
	a7 = base.F64_mul(L, hD)
	ax = 2
	ay = int32(uint32(br) >> 4)
	bs = 9081872
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		ao = a7
		az = ax
		U = br
		goto m
	}
	if ay&1 != 0 {
		goto bg
	}
	fO = a7
	cT = ax
bh:
	a7 = fO
	ax = cT
	ay = int32(uint32(ay) >> 1)
	bs = bs + 8
	goto bf
m:
	bt = 0
	if base.B2i32(base.F64_lt(ao, float64(1)) == bt)|base.B2i32(uint32(E) < 23)|base.B2i32(u <= bt) == bt {
		goto bi
	}
	ap = ao
	cV = az
	I = u
	aA = c
bj:
	a8 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(ap, base.F64_convert_i32_s(cV)), float64(7))) - 234187180623265792)
	if I == 0 {
		goto bk
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[2])))
	if A == 0 {
		goto bl
	}
	ck = base.F64_sub(base.F64_div(float64(0.5), fQ), a8)
	if base.B2i32(U < 307)|base.B2i32(0 <= c) != 0 {
		cl = ck
		goto C
	}
	hF = *(*float64)(unsafe.Add(a, uint32(U&15<<3)+uint32(_consts[1])))
	bu = 9081872
	aB = int32(uint32(U-256) >> 4)
	aq = base.F64_mul(hF, float64(2.495031511498295e-68))
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto bn
	}
	if base.F64_gt(aq, ck) == 0 {
		cl = ck
		goto C
	}
	cl = aq
C:
	cX = 1
	if I <= cX {
		goto bo
	}
	cY = I
bp:
	cm = ap
	V = h
	bv = cY - 1
	a9 = cl
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.I32_trunc_sat_f64_s(cm)
	f7 = cZ + 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(f7)
	ba = base.F64_sub(cm, base.F64_convert_i32_s(cZ))
	if base.F64_lt(base.F64_sub(float64(1), ba), a9) != 0 {
		goto bc
	}
	if base.F64_lt(ba, a9) != 0 {
		goto aK
	}
	if bv == 0 {
		goto g
	}
	c0 = 1
	fS = float64(10)
	cm = base.F64_mul(ba, fS)
	V = V + c0
	bv = bv - c0
	a9 = base.F64_mul(a9, fS)
	goto bq
br:
	ao = base.F64_div(fM, a6)
	az = av
	U = 0
	goto m
bd:
	cN = int32(uint32(c) >> 4)
	cO = 3
	if c&256 == 0 {
		goto bs
	}
	cP = cO
	cQ = cN & 15
	fM = base.F64_div(L, float64(1e+256))
bt:
	hB = *(*float64)(unsafe.Add(a, uint32(c&15<<(uint(cO)%32))+uint32(_consts[1])))
	a6 = hB
	av = cP
	aw = cQ
	bq = 9081872
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		goto br
	}
	if aw&1 != 0 {
		goto bv
	}
	fN = a6
	cR = av
bw:
	a6 = fN
	av = cR
	aw = int32(uint32(aw) >> 1)
	bq = bq + 8
	goto bu
bs:
	cP = 2
	cQ = cN
	fM = L
	goto bt
bv:
	hC = *(*float64)(unsafe.Add(a, uint32(bq)))
	fN = base.F64_mul(a6, hC)
	cR = av + 1
	goto bw
be:
	ao = L
	az = 2
	U = cS
	goto m
bg:
	hE = *(*float64)(unsafe.Add(a, uint32(bs)))
	fO = base.F64_mul(hE, a7)
	cT = ax + 1
	goto bh
g:
	*(*float64)(unsafe.Add(a, uint32(e))) = L
	fu = base.I64_reinterpret_f64(L)
	bz = base.I32_wrap_i64(int64(uint64(fu) >> 32))
	bA = base.I32_wrap_i64(fu)
	goto ak
bi:
	if H <= 0 {
		goto g
	}
	cU = 1
	ap = base.F64_mul(ao, float64(10))
	cV = az + cU
	I = H
	aA = c - cU
	goto bj
bk:
	cW = 0
	fP = base.F64_add(ap, float64(-5))
	if base.F64_lt(a8, fP) != 0 {
		goto bx
	}
	if base.F64_lt(fP, base.F64_neg(a8)) == 0 {
		goto g
	}
	fh = cW
	goto s
bx:
	ce = g
	cf = 0
	cg = cW
	ch = aA
	goto t
bl:
	cn = ap
	W = 1
	c1 = I
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = h + W
	c2 = base.I32_trunc_sat_f64_s(cn)
	f8 = c2 + 48
	*(*uint8)(unsafe.Add(a, uint32(bw-1))) = uint8(f8)
	ar = base.F64_sub(cn, base.F64_convert_i32_s(c2))
	if base.F64_ne(ar, float64(0)) != 0 {
		goto bz
	}
	bx = W
bA:
	if bx != W {
		goto bB
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = ar
	fT = base.F64_mul(fQ, a8)
	if base.F64_gt(ar, base.F64_add(fT, float64(0.5))) != 0 {
		c7 = bw
		goto B
	}
	if base.F64_lt(ar, base.F64_sub(float64(0.5), fT)) == 0 {
		goto g
	}
	by = bw - 1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	c3 = by - 1
	if f9 == 48 {
		by = c3
		goto bC
	}
	dC = c3 + 2
	goto z
bn:
	if aB&1 != 0 {
		goto bD
	}
	fR = aq
bE:
	bu = bu + 8
	aB = int32(uint32(aB) >> 1)
	aq = fR
	goto bm
bD:
	hG = *(*float64)(unsafe.Add(a, uint32(bu)))
	fR = base.F64_mul(aq, hG)
	goto bE
bo:
	cY = cX
	goto bp
bz:
	bx = c1
	goto bA
bB:
	cn = base.F64_mul(ar, float64(10))
	W = W + 1
	c1 = bx
	goto by
bF:
	co = hH
	X = h
	bC = u - 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = base.I32_trunc_sat_f64_s(base.F64_div(co, as))
	ga = bD + 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ga)
	bb = base.F64_sub(co, base.F64_mul(as, base.F64_convert_i32_s(bD)))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto aL
	}
	if bC != 0 {
		goto bH
	}
	cp = base.F64_add(bb, bb)
	*(*float64)(unsafe.Add(a, uint32(e))) = cp
	aD = X + 1
	if base.F64_gt(cp, as) != 0 {
		bE = aD
		aE = c
		goto l
	}
	if bD&1 == 0 {
		D = aD
		o = g
		G = c
		goto c
	}
	if base.F64_eq(cp, as) != 0 {
		bE = aD
		aE = c
		goto l
	}
	D = aD
	o = g
	G = c
	goto c
am:
	hH = *(*float64)(unsafe.Add(a, uint32(e)))
	goto bF
bH:
	c6 = 1
	co = base.F64_mul(bb, float64(10))
	X = X + c6
	bC = bC - c6
	goto bG
ba:
	da = 1
	db = J + da
	dc = J
	dd = aE
	de = c9 + da
	goto bb
aM:
	bG = z
	K = bk
	aF = 0
	goto aP
aN:
	bF = 54 - cG
	goto aO
aQ:
	if uint32(z) < uint32(K) {
		goto bI
	}
	aG = K
bJ:
	bI = bG - aG
	bJ = K - aG
	df = z - aG
	goto aR
bI:
	aG = z
	goto bJ
aS:
	aH = g
	Y = aF
	goto A
aT:
	m.StepsLeft = b - 1
	dg = Fn312(m, aF, at)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gf = Fn313(m, dg, g)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if g != 0 {
		goto bK
	}
D:
	aH = gf
	Y = dg
	goto A
bK:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(8 <= dh) {
		di = dh << 2
		gh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(g))) = gh
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[3]))) = g
		goto D
	}
	m.StepsLeft = b - 1
	Fn24569(m, g)
	a = m.M
	b = m.StepsLeft
	goto D
aU:
	m.StepsLeft = b - 1
	gl = Fn312(m, dk, bl)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	Z = gl
	goto aV
aW:
	dl = 1
	dm = bI + dl
	aI = bJ + dl
	dn = 0
	goto aX
aY:
	dp = aI
	goto aZ
a0:
	m.StepsLeft = b - 1
	gr = Fn315(m, aH, dr)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	aa = gr
	goto a1
a2:
	m.StepsLeft = b - 1
	gt = Fn315(m, Z, dq)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	f = gt
	goto a3
a4:
	dy = dt
	goto a7
a6:
	if uint32(du) < uint32(dv) {
		goto bL
	}
	dw = 1
bM:
	dz = dw
	goto a8
bL:
	dw = -1
	goto bM
aB:
	if F < 0 {
		a2 = v
		a3 = f
		a4 = p
		goto d
	}
	m.StepsLeft = b - 1
	aJ = Fn309(m, f, 5, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	dE = gA - dD
	if dE != 0 {
		goto bN
	}
	ac = dD<<2 + 16
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v+ac)))
	dG = *(*int32)(unsafe.Add(a, uint32(aJ+ac)))
	if dF != dG {
		goto bP
	}
	dI = 4
	if 24 < ac+dI {
		ac = ac - dI
		goto bO
	}
	dJ = 0
bQ:
	dK = dJ
bR:
	if 0 < dK {
		ce = v
		cf = aJ
		cg = p
		ch = q
		goto t
	}
	a2 = v
	a3 = aJ
	a4 = p
	goto d
bN:
	dJ = dE
	goto bQ
bP:
	if uint32(dF) < uint32(dG) {
		goto bS
	}
	dH = 1
bT:
	dK = dH
	goto bR
bS:
	dH = -1
	goto bT
E:
	a1 = e8
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = a1 - 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if e9 != 57 {
		goto bV
	}
	if cd != h {
		a1 = cd
		goto bU
	}
	hk = 49
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hk)
	w = h + 1
	x = ca
	n = f
	j = cb
	y = q + 1
	k = cc
	goto b
F:
	m.StepsLeft = b - 1
	a0 = Fn315(m, eX, 1)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e0 = hi - eZ
	if e0 != 0 {
		goto bW
	}
	am = eZ<<2 + 16
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a0+am)))
	e2 = *(*int32)(unsafe.Add(a, uint32(f+am)))
	if e1 != e2 {
		goto bY
	}
	e4 = 4
	if 24 < am+e4 {
		am = am - e4
		goto bX
	}
	e5 = 0
bZ:
	b8 = e5
b0:
	e6 = 0
	if base.B2i32(e6 < b8)|base.B2i32(b8 == e6)&(eY&1) != 0 {
		ca = a0
		cb = b5
		e8 = b7
		cc = b6
		goto E
	}
	b9 = b7 + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = b9 - 1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b9-2))))
	if hj == 48 {
		b9 = e7
		goto b1
	}
	w = e7
	x = a0
	n = f
	j = b5
	y = q
	k = b6
	goto b
aC:
	dL = 1
	if F <= dL {
		goto b2
	}
	dM = F
b3:
	ad = h
	i = v
	bM = dM - 1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 0
	dN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if gB < dN {
		aR = 0
		goto h
	}
	dO = 1
	aK = dN - dO
	dP = aK << 2
	bN = 20
	dQ = dP + bN
	dR = i + dQ
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bO = f + bN
	bP = bO + dP
	gC = *(*int32)(unsafe.Add(a, uint32(bP)))
	dT = gC + dO
	bQ = base.I32_div_u_s(dS, dT)
	dU = i + bN
	if uint32(dS) < uint32(dT) {
		aO = aK
		goto n
	}
	aL = dU
	bR = bO
	fw = fv
	fx = fv
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int64(*(*uint32)(unsafe.Add(a, uint32(aL))))
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(bR))))
	fy = hs*base.I64_extend_i32_u(bQ) + fx
	fz = hr - (fw + fy&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(aL))) = uint32(fz)
	dV = 4
	fA = 32
	dW = bR + dV
	if uint32(dW) <= uint32(bP) {
		aL = aL + dV
		bR = dW
		fw = int64(uint64(fz)>>(uint(fA)%64)) & 1
		fx = int64(uint64(fy) >> (uint(fA) % 64))
		goto b5
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gD != 0 {
		aO = aK
		goto n
	}
	aM = aK
	aN = dQ
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN < 25 {
		goto G
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i+aN-4)))
	if gE != 0 {
		goto G
	}
	aM = aM - 1
	aN = aN - 4
	goto b6
b2:
	dM = dL
	goto b3
b7:
	eX = i
	b5 = p
	b6 = 0
	eY = d1
	b7 = ad + 1
	goto F
b8:
	d1 = aR + 48
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(d1)
	gI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if gI != 0 {
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 2 <= gJ {
		goto H
	}
	fc = i
	fd = f
	fe = p
	ff = q
	fg = ad + 1
	goto an
h:
	goto b8
n:
	m.StepsLeft = b - 1
	gF = Fn317(m, i, f)
	a = m.M
	b = m.StepsLeft
	if gF < 0 {
		aR = bQ
		goto h
	}
	aP = dU
	bS = bO
	fB = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	fC = ht - (fB + hu)
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(fC)
	dX = 4
	dY = bS + dX
	if uint32(dY) <= uint32(bP) {
		aP = aP + dX
		bS = dY
		fB = int64(uint64(fC)>>32) & 1
		goto b9
	}
	dZ = bQ + 1
	d0 = aO<<2 + 20
	gG = *(*int32)(unsafe.Add(a, uint32(i+d0)))
	if gG != 0 {
		aR = dZ
		goto h
	}
	aQ = d0
	bT = aO
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ < 25 {
		goto I
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i+aQ-4)))
	if gH != 0 {
		goto I
	}
	aQ = aQ - 4
	bT = bT - 1
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aM
	aO = aM
	goto n
G:
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bT
	aR = dZ
	goto h
I:
	goto cc
H:
	if bM == 0 {
		goto b7
	}
	d2 = 1
	m.StepsLeft = b - 1
	gK = Fn309(m, i, 10, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	ad = ad + d2
	i = gK
	bM = bM - d2
	goto b4
aD:
	d5 = p
	ae = p
	goto aE
aF:
	gN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	d6 = Fn308(m, gN)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	d7 = gP<<2 + 8
	if d7 != 0 {
		goto cd
	}
ce:
	m.StepsLeft = b - 1
	gQ = Fn315(m, d6, 1)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	d9 = gQ
	goto aG
cd:
	d8 = 12
	base.MemoryCopy(m, d6+d8, ae+d8, d7)
	goto ce
cf:
	eX = d
	b5 = r
	b6 = s
	eY = t
	b7 = l + 1
	goto F
cg:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	er = gZ - eq
	if er != 0 {
		goto ch
	}
	af = eq<<2 + 16
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+af)))
	et = *(*int32)(unsafe.Add(a, uint32(s+af)))
	if es != et {
		goto cj
	}
	ev = 4
	if 24 < af+ev {
		af = af - ev
		goto ci
	}
	ew = 0
ck:
	aZ = ew
cl:
	m.StepsLeft = b - 1
	C = Fn316(m, f, r)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if g1 == 0 {
		goto cm
	}
	ah = 1
cn:
	t = B + 48
	if C != 0 {
		goto co
	}
J:
	eH = base.B2i32(S == 1)
	if eb|(eH|ah) == 0 {
		goto cp
	}
	eJ = 0
	if eb|(eH|aZ) != 0 {
		goto cq
	}
	eK = eJ
cr:
	if eK == 0 {
		goto cs
	}
	if ah <= 0 {
		goto ct
	}
	if t != 57 {
		goto cu
	}
	b4 = d
K:
	g8 = 57
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(g8)
	ca = b4
	cb = r
	e8 = l + 1
	cc = s
	goto E
f:
	goto cg
k:
	m.StepsLeft = b - 1
	gW = Fn317(m, d, f)
	a = m.M
	b = m.StepsLeft
	if gW < 0 {
		B = bY
		goto f
	}
	aX = ej
	b0 = bW
	fJ = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	hy = int64(*(*uint32)(unsafe.Add(a, uint32(b0))))
	fK = hx - (fJ + hy)
	*(*uint32)(unsafe.Add(a, uint32(aX))) = uint32(fK)
	em = 4
	en = b0 + em
	if uint32(en) <= uint32(bX) {
		aX = aX + em
		b0 = en
		fJ = int64(uint64(fK)>>32) & 1
		goto cv
	}
	eo = bY + 1
	ep = aW<<2 + 20
	gX = *(*int32)(unsafe.Add(a, uint32(d+ep)))
	if gX != 0 {
		B = eo
		goto f
	}
	aY = ep
	b1 = aW
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY < 25 {
		goto L
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d+aY-4)))
	if gY != 0 {
		goto L
	}
	aY = aY - 4
	b1 = b1 - 1
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	aW = aU
	goto k
x:
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b1
	B = eo
	goto f
L:
	goto cy
ch:
	ew = er
	goto ck
cj:
	if uint32(es) < uint32(et) {
		goto cz
	}
	eu = 1
cA:
	aZ = eu
	goto cl
cz:
	eu = -1
	goto cA
cm:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ey = g2 - ex
	if ey != 0 {
		goto cB
	}
	ag = ex<<2 + 16
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d+ag)))
	eA = *(*int32)(unsafe.Add(a, uint32(C+ag)))
	if ez != eA {
		goto cD
	}
	eC = 4
	if 24 < ag+eC {
		ag = ag - eC
		goto cC
	}
	eD = 0
cE:
	eE = eD
cF:
	ah = eE
	goto cn
cB:
	eD = ey
	goto cE
cD:
	if uint32(ez) < uint32(eA) {
		goto cG
	}
	eB = 1
cH:
	eE = eB
	goto cF
cG:
	eB = -1
	goto cH
co:
	eF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if !(8 <= eF) {
		eG = eF << 2
		g3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(C))) = g3
		*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[3]))) = C
		goto J
	}
	m.StepsLeft = b - 1
	Fn24569(m, C)
	a = m.M
	b = m.StepsLeft
	goto J
ct:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(t)
	if bU != 0 {
		goto cI
	}
	goto cf
cu:
	g9 = B + 49
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(g9)
	w = l + 1
	x = d
	n = f
	j = r
	y = q
	k = s
	goto b
cp:
	if t == 57 {
		b4 = d
		goto K
	}
	if 0 < aZ {
		goto cJ
	}
	eI = t
cK:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(eI)
	w = l + 1
	x = d
	n = f
	j = r
	y = q
	k = s
	goto b
cJ:
	eI = B + 49
	goto cK
cq:
	eK = base.B2i32(eJ <= aZ)
	goto cr
cs:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g4 == 0 {
		goto cL
	}
	if ah <= 0 {
		ak = d
		al = t
		goto i
	}
cM:
	m.StepsLeft = b - 1
	ai = Fn315(m, d, 1)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eM = g7 - eL
	if eM != 0 {
		goto cN
	}
	aj = eL<<2 + 16
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ai+aj)))
	eO = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	if eN != eO {
		goto cP
	}
	eQ = 4
	if 24 < aj+eQ {
		aj = aj - eQ
		goto cO
	}
	eR = 0
cQ:
	b2 = eR
cR:
	b3 = 0
	if b2|base.B2i32(B&1 == b3) != 0 {
		goto cS
	}
	eS = b3
cT:
	if eS != 0 {
		ak = ai
		al = t
		goto i
	}
	if t == 57 {
		b4 = ai
		goto K
	}
	ak = ai
	al = B + 49
i:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	w = l + 1
	x = ak
	n = f
	j = r
	y = q
	k = s
	goto b
cL:
	if ah <= 0 {
		ak = d
		al = t
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 1 < g5 {
		goto cM
	}
	ak = d
	al = t
	goto i
cN:
	eR = eM
	goto cQ
cP:
	if uint32(eN) < uint32(eO) {
		goto cU
	}
	eP = 1
cV:
	b2 = eP
	goto cR
cU:
	eP = -1
	goto cV
cS:
	eS = base.B2i32(b2 <= b3)
	goto cT
cI:
	m.StepsLeft = b - 1
	ha = Fn309(m, d, 10, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if r == s {
		goto cW
	}
	m.StepsLeft = b - 1
	hd = Fn309(m, s, 10, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hf = Fn309(m, r, 10, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	eU = hd
	eV = hf
cX:
	eW = 1
	d = ha
	r = eV
	bU = bU - eW
	l = l + eW
	s = eU
	goto aH
cW:
	m.StepsLeft = b - 1
	eT = Fn309(m, r, 10, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	eU = eT
	eV = eT
	goto cX
bW:
	e5 = e0
	goto bZ
bY:
	if uint32(e1) < uint32(e2) {
		goto cY
	}
	e3 = 1
cZ:
	b8 = e3
	goto b0
cY:
	e3 = -1
	goto cZ
bV:
	fa = 1
	hl = e9 + fa
	*(*uint8)(unsafe.Add(a, uint32(a1-fa))) = uint8(hl)
	w = a1
	x = ca
	n = f
	j = cb
	y = q
	k = cc
	goto b
ao:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(8 <= fi) {
		fj = fi << 2
		hn = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(n))) = hn
		*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[3]))) = n
		goto u
	}
	m.StepsLeft = b - 1
	Fn24569(m, n)
	a = m.M
	b = m.StepsLeft
	goto u
ap:
	if k != 0 {
		goto c0
	}
M:
	goto aq
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(8 <= fl) {
		fm = fl << 2
		ho = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(k))) = ho
		*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[3]))) = k
		goto M
	}
	m.StepsLeft = b - 1
	Fn24569(m, k)
	a = m.M
	b = m.StepsLeft
	goto M
ar:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(8 <= fn) {
		fo = fn << 2
		hp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(j))) = hp
		*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[3]))) = j
		goto v
	}
	m.StepsLeft = b - 1
	Fn24569(m, j)
	a = m.M
	b = m.StepsLeft
	goto v
as:
	fp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(8 <= fp) {
		fq = fp << 2
		hq = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(o))) = hq
		*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[3]))) = o
		goto w
	}
	m.StepsLeft = b - 1
	Fn24569(m, o)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, I, r, s, g, h, t, u, J, K, v, d, w, e, x int32
	var i, y, L, z, N, O, A, B, P, j, C, k, D, E, Q, R int32
	var S, T, l, f, n, F, U, G, V, W, o, X, H, Y, Z, aa int32
	var c int32
	p = 1
	if l0 == l1 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q&8 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	if q&131072 == 0 {
		goto g
	}
	z = i
h:
	m.StepsLeft = a - 1
	N = Fn370(m, z, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		c = p
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if A == 0 {
		goto i
	}
	B = 4
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if P&B != 0 {
		goto j
	}
	l = A
	f = 0
	n = B
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = base.B2i32(uint32(f) < uint32(l))
	if uint32(l) <= uint32(f) {
		c = F
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	G = U + n
	V = *(*int32)(unsafe.Add(b, uint32(G-4)))
	W = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	o = Fn3264(m, V, W, 1152)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	H = 0
	if base.B2i32(o == H)|base.B2i32(l0 == o) == H {
		goto l
	}
e:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	l = aa
	f = f + 1
	n = n + 8
	goto k
a:
	m.StepsLeft = a
	return c
f:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if I&1 != 0 {
		goto m
	}
	v = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(v)+8))
	w = base.B2i32(d == l1)
	if d == l1 {
		e = w
		goto c
	}
	if d != 0 {
		v = d
		goto n
	}
	e = w
c:
	x = e
o:
	c = x
	goto a
m:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if r == 0 {
		goto p
	}
	s = r + 1
	g = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s - 1
	t = 0
	u = base.B2i32(h != t)
	if h == t {
		e = u
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+g)))
	if K != l1 {
		s = h
		g = g + 4
		goto q
	}
	e = u
	goto c
p:
	x = 0
	goto o
g:
	m.StepsLeft = a - 1
	y = Fn3264(m, i, 0, 1152)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	z = y
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
j:
	j = 0
	C = -1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = C + 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	E = base.B2i32(uint32(k) < uint32(D))
	if uint32(D) <= uint32(k) {
		c = E
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	m.StepsLeft = a - 1
	S = Fn370(m, R, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		j = j + 4
		C = k
		goto r
	}
	c = E
	goto a
l:
	m.StepsLeft = a - 1
	Y = Fn370(m, o, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		c = F
		goto a
	}
	goto e
	goto e
}
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var di, aW, b, dj, dk, dl, dm, dn, aX, g, K, aY, aZ, do, w, a0 int32
	var L, dp, x, a1, N, dq, a2, a3, O, dr, P, y, Q, ds, dt, a4 int32
	var du, R, S, p, z, a5, A, dv, dw, dx, a6, dy, a7, a8, dz, a9 int32
	var ba, dA, bb, T, B, U, V, dB, W, bc, bd, dC, dD, be, dE, bf int32
	var X, bg, Y, bh, bi, C, dF, dG, dH, dI, bj, dJ, bk, bl, dK, dL int32
	var bm, dM, h, q, dN, bn, Z, dO, aa, dP, ab, dQ, dR, dS, ac, bo int32
	var dT, dU, dV, bp, j, bq, ad, dW, ae, dX, dY, br, dZ, bs, af, bt int32
	var bu, d0, d1, bv, d2, bw, bx, ag, d3, ah, d4, d5, d6, by, r, d7 int32
	var bz, bA, ai, f, d8, d9, ea, bB, eb, bC, bD, bE, bF, ec, e, ed int32
	var ee, ef, bG, eg, bH, bI, bJ, eh, ei, d, ej, aj, ak, al, ek, el int32
	var em, bK, en, bL, bM, bN, eo, am, ep, eq, er, bO, es, an, bP, bQ int32
	var et, bR, eu, k, i, ev, ew, bS, bT, ex, ey, l, ez, ao, eA, ap int32
	var eB, eC, bU, eD, bV, bW, bX, bY, eE, eF, eG, aq, eH, ar, eI, eJ int32
	var bZ, eK, b0, b1, b2, eL, as, eM, at, eN, eO, b3, eP, b4, b5, b6 int32
	var eQ, au, eR, av, eS, eT, eU, s, b7, eV, b8, b9, ca, cb, D, n int32
	var eW, eX, eY, cc, eZ, cd, ce, cf, aw, e0, e1, E, e2, e3, e4, cg int32
	var e5, ch, ci, cj, e6, e7, ck, cl, cm, F, e8, e9, fa, fb, cn, fc int32
	var fd, fe, ff, ax, fg, ay, fh, fi, co, fj, cp, cq, cr, fk, fl, az int32
	var fm, aA, fn, fo, cs, fp, ct, cu, cv, cw, fq, fr, fs, t, cx, cy int32
	var G, aB, ft, aC, fu, fv, cz, fw, cA, cB, cC, cD, fx, cE, fy, fz int32
	var fA, cF, H, aD, fB, aE, fC, fD, cG, fE, I, cH, cI, cJ, cK, u int32
	var fF, fG, fH, cL, fI, cM, cN, fJ, cO, fK, cP, aF, aG, fL, fM, fN int32
	var cQ, fO, cR, cS, cT, fP, aH, fQ, aI, fR, fS, cU, fT, cV, aJ, cW int32
	var cX, fU, o, fV, J, aK, cY, aL, fW, aM, fX, fY, cZ, fZ, c0, c1 int32
	var c2, c3, f0, f1, f2, c4, f3, c5, aN, c6, aO, f4, aP, f5, f6, c7 int32
	var f7, c8, c9, da, f8, f9, db, aQ, ga, aR, gb, aS, gc, gd, ge, dc int32
	var v, gf, aT, gg, aU, gh, gi, gj, dd, gk, de, df, gl, gm, gn, gp int32
	var dg, aV, gq, gr, gs, dh int32
	var gt, gu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dk, ds, dw, dC, dG, dQ, dX, d4, d9, ee, el, eq, eB, eI, eN, eS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = eX, e3, e9, fh, fn, fu, fC, fG, fM, fR, fX, f5, gc, gi
	di = m.G0
	aW = 16
	b = di - aW
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dj&aW != 0 {
		goto i
	}
	g = 0
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K != 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = a2 + 16
	O = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if g == 0 {
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = g
	T = a3
	B = O
	U = dr
m:
	V = B + U
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(V) < uint32(dB) {
		bf = bb
		X = V
		bg = T
		Y = B
		bh = U
		goto n
	}
	W = V
	bc = T
	bd = B
o:
	m.StepsLeft = c - 1
	dC = Fn5067(m, b+8, W, 0)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = be
	X = W
	bg = bc
	Y = bd
	bh = dE
n:
	if Y != 0 {
		goto p
	}
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = X
	C = X + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dF) <= uint32(C) {
		goto r
	}
	bj = bi
s:
	dJ = 40
	*(*uint8)(unsafe.Add(a, uint32(bj+C+15))) = uint8(dJ)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bl == 0 {
		aQ = bk
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = dK + int32(uint32(dL)>>14)&1
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = bl
	q = 0
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q != bm {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if db != 0 {
		aQ = db
		goto f
	}
	aS = 1
v:
	m.StepsLeft = c - 1
	gc = Fn5067(m, b+8, aS, 0)
	a = m.M
	c = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = ge
	v = aS
w:
	gf = 41
	*(*uint8)(unsafe.Add(a, uint32(dc+v+15))) = uint8(gf)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = v
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if gg&32 == 0 {
		aV = aT
		goto g
	}
	aU = v + 2
	gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(gh) <= uint32(aU) {
		goto x
	}
	de = aT
	df = v
y:
	gl = 8250
	*(*uint16)(unsafe.Add(a, uint32(de+df)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = aU
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn414(m, b+8, l1, gn-20, 1)
	a = m.M
	c = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dg != 0 {
		aV = dg
		goto g
	}
	dh = 0
z:
	m.G0 = b + 16
	m.StepsLeft = c
	return dh
i:
	m.StepsLeft = c - 1
	dk = Fn5067(m, b+8, 1, 0)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl == 0 {
		dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		dn = 38
		*(*uint8)(unsafe.Add(a, uint32(dm+16))) = uint8(dn)
		aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(aX)+12)) = 1
		g = aX
		goto j
	}
a:
	m.StepsLeft = c
	return 0
c:
	if z != 0 {
		goto A
	}
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = p
	A = p + 2
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dv) <= uint32(A) {
		goto C
	}
	a7 = a5
	a8 = p
D:
	dz = 14906
	*(*uint16)(unsafe.Add(a, uint32(a7+a8)+16)) = uint16(dz)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = A
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = a9
	T = ba + 16
	B = dA
	U = A
	goto m
d:
	m.StepsLeft = c - 1
	ds = Fn5067(m, b+8, y, 0)
	a = m.M
	c = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	du = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	R = a4
	S = du
	p = y
	z = Q
	goto c
h:
	y = P
	Q = P
	goto d
k:
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aZ = aY + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if do&4 != 0 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if g == 0 {
		P = x
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = a1 + x
	dq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(dq) {
		R = g
		S = a1
		p = N
		z = x
		goto c
	}
	y = N
	Q = x
	goto d
E:
	m.StepsLeft = c - 1
	w = Fn24556(m, aZ)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		P = w
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = a0 + w
	dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dp) <= uint32(L) {
		y = L
		Q = w
		goto d
	}
	R = g
	S = a0
	p = L
	z = w
	goto c
l:
	W = O
	bc = a3
	bd = O
	goto o
A:
	base.MemoryCopy(m, R+S+16, aZ, z)
	goto B
C:
	m.StepsLeft = c - 1
	dw = Fn5067(m, b+8, A, 0)
	a = m.M
	c = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = a6
	a8 = dy
	goto D
p:
	base.MemoryCopy(m, bf+bh+16, bg, Y)
	goto q
r:
	m.StepsLeft = c - 1
	dG = Fn5067(m, b+8, C, 0)
	a = m.M
	c = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = dI
	goto s
f:
	ga = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = ga + 1
	gb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aR) < uint32(gb) {
		dc = aQ
		v = aR
		goto w
	}
	aS = aR
	goto v
u:
	m.StepsLeft = c - 1
	Fn414(m, b+8, l1, h, 0)
	a = m.M
	c = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bn&100663296 != 0 {
		goto F
	}
	bp = bn
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp&134217728 != 0 {
		goto H
	}
	if j == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = j
	bx = d2
J:
	ag = bx + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ag) < uint32(d3) {
		by = bw
		r = ag
		goto K
	}
	ah = ag
L:
	m.StepsLeft = c - 1
	d4 = Fn5067(m, b+8, ah, 0)
	a = m.M
	c = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = d6
	r = ah
K:
	d7 = 36
	*(*uint8)(unsafe.Add(a, uint32(by+r+15))) = uint8(d7)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = r
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	f = ai + r
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d8) <= uint32(f) {
		goto M
	}
	bC = r
	bD = bz
N:
	if ai != 0 {
		goto O
	}
P:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = f
	if uint32(q) < uint32(dM) {
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if ec&8 != 0 {
		goto b
	}
	e = f + 3
	ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ed) <= uint32(e) {
		goto Q
	}
	bH = bF
	bI = f
R:
	bJ = bI + bH
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+18)) = uint8(eh)
	ei = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(bJ)+16)) = uint16(ei)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ej == 1 {
		goto S
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = bR
	i = 0
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(bR+eu*28) {
		goto U
	}
	if i == 0 {
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ex != 64 {
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	if ey == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch ez - 1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	case 5:
		goto Y
	case 6:
		goto Z
	case 10:
		goto aa
	}
	m.StepsLeft = c - 1
	o = Fn4727(m, l)
	a = m.M
	c = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != 0 {
		goto ab
	}
	aM = J
ac:
	m.StepsLeft = c - 1
	fX = Fn5067(m, b+8, aM, 0)
	a = m.M
	c = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = aM
	c2 = fZ
ad:
	if J != 0 {
		goto ae
	}
af:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = c1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if f1&64 != 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	c4 = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4986(m, o)
	a = m.M
	c = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
b:
	c5 = q + 1
	if uint32(c5) < uint32(bm) {
		goto ag
	}
ah:
	h = h + 20
	q = c5
	goto t
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto ai
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = dO + 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aa) < uint32(dP) {
		ac = aa
		bo = Z
		goto aj
	}
	ab = aa
ak:
	m.StepsLeft = c - 1
	dQ = Fn5067(m, b+8, ab, 0)
	a = m.M
	c = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = ab
	bo = dS
aj:
	dT = 38
	*(*uint8)(unsafe.Add(a, uint32(ac+bo+15))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = ac
	dV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = dV
	goto G
ai:
	ab = 1
	goto ak
H:
	if j == 0 {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = bq + 3
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ad) < uint32(dW) {
		bs = j
		af = ad
		bt = bq
		goto am
	}
	ae = ad
an:
	m.StepsLeft = c - 1
	dX = Fn5067(m, b+8, ae, 0)
	a = m.M
	c = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = br
	af = ae
	bt = dZ
am:
	bu = bs + bt
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(bu)+18)) = uint8(d0)
	d1 = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+16)) = uint16(d1)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = af
	bw = bv
	bx = af
	goto J
al:
	ae = 3
	goto an
I:
	ah = 1
	goto L
M:
	m.StepsLeft = c - 1
	d9 = Fn5067(m, b+8, f, 0)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = eb
	bD = bB
	goto N
O:
	bE = 16
	base.MemoryCopy(m, bC+bD+bE, bA+bE, ai)
	goto P
Q:
	m.StepsLeft = c - 1
	ee = Fn5067(m, b+8, e, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	bI = eg
	goto R
S:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj != 0 {
		goto ao
	}
	am = f + 12
	ep = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ep) <= uint32(am) {
		goto ap
	}
	an = d
	bP = e
aq:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	bQ = an + bP
	et = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+24)) = uint8(et)
	gt = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = gt
	goto b
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = ak + e
	ek = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ek) <= uint32(al) {
		goto ar
	}
	bL = d
	bM = e
as:
	if ak != 0 {
		goto at
	}
au:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = al
	goto b
ar:
	m.StepsLeft = c - 1
	el = Fn5067(m, b+8, al, 0)
	a = m.M
	c = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = bK
	bM = en
	goto as
at:
	bN = 16
	base.MemoryCopy(m, bL+bM+bN, aj+bN, ak)
	goto au
ap:
	m.StepsLeft = c - 1
	eq = Fn5067(m, b+8, am, 0)
	a = m.M
	c = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	an = bO
	bP = es
	goto aq
U:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(k+24))))
	if uint32((ev-63)&255) <= 1 {
		goto av
	}
	bT = i
aw:
	k = k + 28
	i = bT
	goto T
av:
	ew = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ew == q+1 {
		goto ax
	}
	bS = i
ay:
	bT = bS
	goto aw
ax:
	bS = k
	goto ay
aa:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(t)+8)))
	if cx != 517 {
		goto az
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if fy != 64 {
		goto e
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if fz != 6 {
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	H = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if d != 0 {
		goto aA
	}
	aE = H
aB:
	m.StepsLeft = c - 1
	fC = Fn5067(m, b+8, aE, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	I = aE
	cH = cG
	cI = fE
aC:
	if H != 0 {
		goto aD
	}
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = I
	u = I + 2
	fF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fF) <= uint32(u) {
		goto aF
	}
	cM = cK
	cN = I
aG:
	fJ = 14906
	*(*uint16)(unsafe.Add(a, uint32(cN+cM)+16)) = uint16(fJ)
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = u
	fK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aG = aF + u
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fL) <= uint32(aG) {
		goto aH
	}
	cR = cO
	cS = u
aI:
	if aF != 0 {
		goto aJ
	}
aK:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = aG
	goto b
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+24))
	if ff == 0 {
		goto aL
	}
	if d == 0 {
		goto aM
	}
	az = f + 8
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(az) < uint32(fm) {
		ct = az
		cu = d
		cv = e
		goto aN
	}
	aA = az
aO:
	m.StepsLeft = c - 1
	fn = Fn5067(m, b+8, aA, 0)
	a = m.M
	c = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = aA
	cu = cs
	cv = fp
aN:
	cw = cu + cv
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(cw)+20)) = uint8(fq)
	fr = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = ct
	goto b
Y:
	if d == 0 {
		goto aP
	}
	au = f + 4
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(au) < uint32(eR) {
		s = au
		b7 = d
		goto aQ
	}
	av = au
aR:
	m.StepsLeft = c - 1
	eS = Fn5067(m, b+8, av, 0)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = av
	b7 = eU
aQ:
	eV = 39
	*(*uint8)(unsafe.Add(a, uint32(s+b7+15))) = uint8(eV)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = s
	b9 = 10
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if uint32(b9) <= uint32(cb) {
		goto aS
	}
	D = cb
aT:
	n = D + s
	eW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eW) <= uint32(n) {
		goto aU
	}
	cd = s
	ce = b8
aV:
	if D != 0 {
		goto aW
	}
aX:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = n
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	if uint32(e1) < 11 {
		goto aY
	}
	E = n + 3
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e2) <= uint32(E) {
		goto aZ
	}
	ch = aw
	ci = n
a0:
	cj = ci + ch
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(cj)+18)) = uint8(e6)
	e7 = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(cj)+16)) = uint16(e7)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = E
	cl = E
	cm = ck
a1:
	F = cl + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e8) <= uint32(F) {
		goto a2
	}
	cn = cm
a3:
	fc = 39
	*(*uint8)(unsafe.Add(a, uint32(cn+F+15))) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = F
	goto b
V:
	if d == 0 {
		goto a4
	}
	as = f + 7
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(as) < uint32(eM) {
		b4 = as
		b5 = d
		b6 = e
		goto a5
	}
	at = as
a6:
	m.StepsLeft = c - 1
	eN = Fn5067(m, b+8, at, 0)
	a = m.M
	c = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = at
	b5 = b3
	b6 = eP
a5:
	*(*int32)(unsafe.Add(a, uint32(b5+b6)+16)) = 1819047278
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = b4
	goto b
X:
	if d == 0 {
		goto a7
	}
	aq = f + 7
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aq) < uint32(eH) {
		b0 = aq
		b1 = d
		b2 = e
		goto a8
	}
	ar = aq
a9:
	m.StepsLeft = c - 1
	eI = Fn5067(m, b+8, ar, 0)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = ar
	b1 = bZ
	b2 = eK
a8:
	*(*int32)(unsafe.Add(a, uint32(b1+b2)+16)) = 1702195828
	eL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = b0
	goto b
W:
	if d == 0 {
		goto ba
	}
	ao = f + 8
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ao) < uint32(eA) {
		bV = ao
		bW = d
		bX = e
		goto bb
	}
	ap = ao
bc:
	m.StepsLeft = c - 1
	eB = Fn5067(m, b+8, ap, 0)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = ap
	bW = bU
	bX = eD
bb:
	bY = bW + bX
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(bY)+20)) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = bV
	goto b
ba:
	ap = 5
	goto bc
a7:
	ar = 4
	goto a9
a4:
	at = 4
	goto a6
aP:
	av = 1
	goto aR
aS:
	D = b9
	goto aT
aU:
	m.StepsLeft = c - 1
	eX = Fn5067(m, b+8, n, 0)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = eZ
	ce = cc
	goto aV
aW:
	cf = 16
	base.MemoryCopy(m, cd+ce+cf, ca+cf, D)
	goto aX
aY:
	cl = n
	cm = aw
	goto a1
aZ:
	m.StepsLeft = c - 1
	e3 = Fn5067(m, b+8, E, 0)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = cg
	ci = e5
	goto a0
a2:
	m.StepsLeft = c - 1
	e9 = Fn5067(m, b+8, F, 0)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = fb
	goto a3
aL:
	if d == 0 {
		goto bd
	}
	ax = f + 5
	fg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ax) < uint32(fg) {
		cp = ax
		cq = d
		cr = e
		goto be
	}
	ay = ax
bf:
	m.StepsLeft = c - 1
	fh = Fn5067(m, b+8, ay, 0)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = ay
	cq = co
	cr = fj
be:
	fk = 23899
	*(*uint16)(unsafe.Add(a, uint32(cq+cr)+16)) = uint16(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = cp
	goto b
bd:
	ay = 2
	goto bf
aM:
	aA = 5
	goto aO
e:
	if d == 0 {
		goto bg
	}
	aH = f + 15
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aH) < uint32(fQ) {
		cV = aH
		aJ = d
		cW = e
		goto bh
	}
	aI = aH
bi:
	m.StepsLeft = c - 1
	fR = Fn5067(m, b+8, aI, 0)
	a = m.M
	c = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = aI
	aJ = cU
	cW = fT
bh:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cV
	cX = aJ + cW
	fU = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(cX)+24)) = fU
	gu = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = gu
	goto b
az:
	if cx != 65 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+16))
	G = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if d != 0 {
		goto bj
	}
	aC = G
bk:
	m.StepsLeft = c - 1
	fu = Fn5067(m, b+8, aC, 0)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = aC
	cB = cz
	cC = fw
bl:
	if G != 0 {
		goto bm
	}
bn:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = cA
	goto b
bj:
	aB = G + e
	ft = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aB) < uint32(ft) {
		cA = aB
		cB = d
		cC = e
		goto bl
	}
	aC = aB
	goto bk
bm:
	cD = 16
	base.MemoryCopy(m, cB+cC+cD, cy+cD, G)
	goto bn
aA:
	aD = H + e
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aD) < uint32(fB) {
		I = aD
		cH = d
		cI = e
		goto aC
	}
	aE = aD
	goto aB
aD:
	cJ = 16
	base.MemoryCopy(m, cH+cI+cJ, cF+cJ, H)
	goto aE
aF:
	m.StepsLeft = c - 1
	fG = Fn5067(m, b+8, u, 0)
	a = m.M
	c = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = cL
	cN = fI
	goto aG
aH:
	m.StepsLeft = c - 1
	fM = Fn5067(m, b+8, aG, 0)
	a = m.M
	c = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = cQ
	cS = fO
	goto aI
aJ:
	cT = 16
	base.MemoryCopy(m, cR+cS+cT, cP+cT, aF)
	goto aK
bg:
	aI = 12
	goto bi
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cY + J
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) < uint32(fW) {
		c0 = aK
		c1 = aL
		c2 = cY
		goto ad
	}
	aM = aL
	goto ac
ae:
	c3 = 16
	base.MemoryCopy(m, c0+c2+c3, o+c3, J)
	goto af
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN == 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = c6 + 2
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aO) < uint32(f4) {
		c8 = aN
		c9 = aO
		da = c6
		goto bp
	}
	aP = aO
bq:
	m.StepsLeft = c - 1
	f5 = Fn5067(m, b+8, aP, 0)
	a = m.M
	c = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = aP
	da = f7
bp:
	f8 = 8236
	*(*uint16)(unsafe.Add(a, uint32(c8+da)+16)) = uint16(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = c9
	goto ah
bo:
	aP = 2
	goto bq
g:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+gq)+16)) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dh = gs
	goto z
x:
	m.StepsLeft = c - 1
	gi = Fn5067(m, b+8, aU, 0)
	a = m.M
	c = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = gk
	goto y
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, eP, aR, cA, cB, J, bh, cC, c, i, cD, cE, K, k, f, l int32
	var r, eQ, ax, R, bi, aS, aT, cF, cG, bj, bk, cH, aU, bl, S, aV int32
	var s, t, u, ay, v, bm, aW, aX, aY, aZ, cI, cJ, cK, cL, cM, eR int32
	var cN, bn, a0, bo, bp, cO, cP, cQ, eS, cR, cS, cT, cU, cV, az, T int32
	var Z, bq, aA, aB, br, cW, a1, bs, bt, cX, cY, cZ, eT, c0, eU, aC int32
	var h, d, U, V, L, o, e, n, j, aa, W, ab, a2, bu, eV, c1 int32
	var c2, c3, bv, eW, eX, c4, X, ac, eY, g, Y, p, aD, bw, eZ, e0 int32
	var c5, e1, c6, bx, by, c7, c8, c9, da, db, dc, bz, N, aE, dd, de int32
	var bA, bB, e2, bC, bD, bE, bF, df, dg, e3, aF, e4, e5, dh, di, dj int32
	var aG, dk, bG, bH, e6, bI, bJ, bK, bL, dl, dm, e7, a3, bM, e8, dn int32
	var do, e9, fa, dp, dq, aH, dr, ds, bN, bO, fb, bP, bQ, bR, bS, dt int32
	var du, fc, a4, fd, dv, dw, fe, ff, bT, bU, dx, dy, bV, dz, ad, dA int32
	var fg, bW, aI, dB, dC, dD, fh, fi, dE, bX, fj, fk, dF, bY, dG, ae int32
	var dH, dI, dJ, fl, bZ, aJ, dK, dL, aK, dM, fm, fn, dN, dO, dP, fo int32
	var dQ, b0, fp, af, b1, dR, dS, a5, dT, dU, fq, dV, fr, fs, ft, dW int32
	var dX, fu, a6, dY, dZ, d0, b2, b3, fv, d1, d2, d3, fw, fx, fy, fz int32
	var fA, a7, a8, a9, ba, bb, b4, b5, b6, d4, d5, d6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, d7, ch, ci, cj, ck, cl, cm, d8, fB, w int32
	var x, y, z, A, B, C, D, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ag, E, F, G, q, H, O, I, ei, bc, fC, fD, ej, ek, bd, el int32
	var em, en, eo, ep, eq, er, aL, es, et, eu, fE, be, cn, co, ev, cp int32
	var ew, aM, ex, cq, cr, P, fF, ey, ez, cs, eA, eB, eC, aN, eD, eE int32
	var eF, fG, ct, cu, cv, ah, ai, aj, fH, fI, eG, fJ, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av int32
	var fK, fL, fM, fN, fO, fP, fQ, cw, Q, eH, eI, eJ, bf, eK, fR, fS int64
	var fT, fU, bg, cx, eL, fV, fW, fX, fY, aO, cy, eM, fZ, f0, f1, f2 int64
	var eN, cz, eO int64
	var f3, f4, aP, f5, f6, aw float64
	_ = eV
	aQ = 0
	eP = m.G0
	aR = eP - 2080
	m.G0 = aR
	if l1 != 0 {
		goto B
	}
	cA = -1
C:
	if l1 != 0 {
		goto D
	}
	cB = -1
E:
	J = l1
	bh = l2
	cC = l3
	c = aR
	i = cA
	cD = aQ
	cE = aQ
	K = aQ
	k = cB
	f = aQ
	l = aR + 2064
	r = aR + 16 | 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ax = bh
	R = cC
	bi = eQ
	aS = cD
	aT = cE
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = bi & 255
	if cF != 37 {
		goto H
	}
	bj = 1
	bk = 0
	cH = 32
	aU = int32(*(*int8)(unsafe.Add(a, uint32(ax)+1)))
	if base.B2i32(aU < bk)|base.B2i32(uint32((aU-97)&255) < 26) != 0 {
		goto I
	}
	bl = 0
	S = ax + 2
	aV = aU
	s = bl
	t = bl
	u = cH
	ay = bj
	v = bl
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = aV & 255
	switch bm - 43 {
	case 0:
		goto K
	case 1, 3, 4:
		goto L
	case 2:
		cI = 0
		cJ = s
		cK = t
		cL = u
		cM = v
		goto r
	case 5:
		goto M
	default:
	}
	switch bm - 32 {
	case 0:
		goto N
	default:
	case 3:
		goto O
	}
L:
	cN = (aV - 48) & 255
	if uint32(cN) <= 9 {
		goto P
	}
	if bm != 42 {
		goto Q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	cO = bp >> 31
	cP = 0
	if cP <= bp {
		goto R
	}
	cQ = cP
S:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cR = bp ^ cO - cO
	cS = S
	cT = R + 4
	cU = eS
	cV = cQ
T:
	az = cR
	T = cS
	Z = cT
	bq = cU
	aA = cV
	aB = 1
U:
	if bq&255 != 46 {
		goto V
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	cW = br - 48
	if uint32(cW&255) <= 9 {
		goto W
	}
	cX = 1
	if br != 42 {
		goto X
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cY < 0 {
		goto Y
	}
	cZ = cY
Z:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	h = T + 2
	d = Z + 4
	U = eT
	V = s
	L = t
	o = az
	e = cZ
	n = cX
	j = u
	aa = aA
	W = v
	ab = aB
h:
	a2 = U & 255
	switch a2 - 104 {
	case 0:
		goto aa
	case 1, 3, 5, 6, 7:
		g = h
		Y = U
		p = bk
		goto s
	case 2:
		goto ab
	case 4:
		goto ac
	case 8:
		goto ad
	default:
	}
	if a2 == 122 {
		goto ae
	}
	if a2 == 116 {
		goto af
	}
	if a2 != 76 {
		g = h
		Y = U
		p = bk
		goto s
	}
	X = h + 1
	ac = 6
d:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	g = X
	Y = eY
	p = ac
s:
	aD = Y & 255
	if aD == 0 {
		ax = g
		R = d
		bi = Y
		aS = o
		aT = e
		goto G
	}
	switch aD - 88 {
	case 0, 32:
		goto ag
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 16, 18, 20, 21, 25, 26, 28, 30, 31:
		goto k
	case 2:
		goto ah
	case 11:
		goto ai
	case 12, 17:
		goto aj
	case 13, 14:
		goto t
	case 15, 19:
		goto u
	case 22:
		goto ak
	case 23:
		goto al
	case 24:
		a6 = g
		goto l
	case 27:
		goto am
	case 29:
		goto an
	default:
	}
	switch aD - 69 {
	case 0, 1:
		goto t
	case 2, 3:
		goto u
	default:
	}
	if aD != 37 {
		goto k
	}
	ft = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ft)
	dW = d
	dX = c + 14
ao:
	w = 0
	x = g
	y = dW
	z = dX
	A = 1
	B = e
	C = 32
	D = f
a:
	d9 = w
	ea = x
	eb = y
	ec = z
	ed = A
	ee = 0
	ef = B
	eg = C
	eh = D
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = ed
	ag = d9
	E = ea
	F = eb
	G = ec
	q = ee
	H = ef
	O = eg
	I = eh
e:
	ei = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if base.B2i32(ab&base.B2i32(aa == 1) == ei)|base.B2i32(uint32(o) <= uint32(bc)) == ei {
		goto aq
	}
	ev = G
	cp = bc
	ew = i
	aM = o
	ex = K
ar:
	cq = cp
	cr = ev
	P = ew
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq != 0 {
		goto at
	}
	cs = cp + ex
	eA = 0
	if ab&base.B2i32(aa == eA) == eA {
		ah = P
		ai = aM
		aj = cs
		goto v
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(aM) <= uint32(eB) {
		ah = P
		ai = aM
		aj = cs
		goto v
	}
	eC = eB
	aN = P
	eD = aM
	eE = cs
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE + 1
	if uint32(aN) < uint32(k) {
		goto av
	}
	ct = eC
	cu = aN
aw:
	cv = eD - 1
	if uint32(ct) < uint32(cv) {
		eC = ct
		aN = cu
		eD = cv
		eE = eF
		goto au
	}
	ah = cu
	ai = cv
	aj = eF
v:
	if q == 0 {
		ak = J
		al = E
		am = F
		an = c
		ao = ah
		ap = ai
		aq = H
		ar = aj
		as = k
		at = I
		au = l
		av = r
		goto f
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if fH&64 != 0 {
		ak = J
		al = E
		am = F
		an = c
		ao = ah
		ap = ai
		aq = H
		ar = aj
		as = k
		at = I
		au = l
		av = r
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	eG = fI - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eG
	if eG != 0 {
		ak = J
		al = E
		am = F
		an = c
		ao = ah
		ap = ai
		aq = H
		ar = aj
		as = k
		at = I
		au = l
		av = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn4986(m, q)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	ak = J
	al = E
	am = F
	an = c
	ao = ah
	ap = ai
	aq = H
	ar = aj
	as = k
	at = I
	au = l
	av = r
f:
	J = ak
	bh = al + 1
	cC = am
	c = an
	i = ao
	cD = ap
	cE = aq
	K = ar
	k = as
	f = at
	l = au
	r = av
	goto F
B:
	cA = l0
	goto C
D:
	cB = l0 + l1 - 1
	goto E
m:
	cm = 1
	d8 = cj - cm
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(ch)
	fB = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	w = cm
	x = g
	y = ci
	z = d8
	A = fB + cm
	B = ck
	C = j
	D = cl
	goto a
ax:
	d7 = 0
	ag = d7
	E = g
	F = b9
	G = b8
	q = d7
	H = ca
	O = j
	I = cb
	goto e
n:
	ch = cc
	ci = ce
	cj = cd
	ck = cf
	cl = cg
	goto m
w:
	if b7 == 0 {
		goto ax
	}
	cc = b7
	cd = b8
	ce = b9
	cf = ca
	cg = cb
	goto n
x:
	ag = bM
	E = g
	F = aG
	G = a3
	q = 0
	H = e
	O = j
	I = f
	goto e
y:
	w = d4
	x = g
	y = d + 4
	z = d5
	A = d6
	B = e
	C = 32
	D = f
	goto a
o:
	w = 0
	x = g
	y = b4
	z = b5
	A = b6
	B = e
	C = j
	D = f
	goto a
i:
	b7 = a7
	b8 = a9
	b9 = a8
	ca = ba
	cb = bb
	goto w
ay:
	ch = 43
	ci = ad
	cj = bX
	ck = e
	cl = aI
	goto m
k:
	fz = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(fz)
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(fA)
	w = 0
	x = g
	y = d
	z = c + 14
	A = 2
	B = e
	C = 32
	D = f
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8622224, c)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto b
	}
	goto k
l:
	dY = 4
	dZ = d + dY
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	cz = eN
	d0 = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = d0 - 1
	b3 = b2 + l
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&15)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(fv)
	eO = int64(uint64(cz) >> (uint(base.I64_extend_i32_u(dY)) % 64))
	if eO != 0 {
		cz = eO
		d0 = b2
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - b2
	if eN == 0 {
		goto aA
	}
	d2 = 2
	d3 = b3 - d2
	fw = 30768
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(fw)
	fx = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	w = 0
	x = a6
	y = dZ
	z = d3
	A = fx + d2
	B = e
	C = 32
	D = f
	goto a
I:
	aC = 0
	h = ax + bj
	d = R
	U = aU
	V = aC
	L = aC
	o = aS
	e = aT
	n = aC
	j = cH
	aa = bj
	W = aC
	ab = aC
	goto h
aB:
	c0 = 0
	if base.B2i32(J == c0)|base.B2i32(uint32(k) < uint32(i)) == c0 {
		goto aC
	}
aD:
	m.G0 = c + 2080
	m.StepsLeft = b
	return K
H:
	if cF == 0 {
		goto aB
	}
	if uint32(i) < uint32(k) {
		goto aE
	}
	cG = i
aF:
	ak = J
	al = ax
	am = R
	an = c
	ao = cG
	ap = aS
	aq = aT
	ar = K + 1
	as = k
	at = f
	au = l
	av = r
	goto f
aE:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bi)
	cG = i + 1
	goto aF
r:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	S = S + 1
	aV = eR
	s = cJ
	t = cK
	u = cL
	ay = cI
	v = cM
	goto J
j:
	cI = ay
	cJ = aW
	cK = aX
	cL = aY
	cM = aZ
	goto r
M:
	aW = s
	aX = t
	aY = 48
	aZ = v
	goto j
N:
	aW = s
	aX = t
	aY = u
	aZ = 1
	goto j
O:
	aW = s
	aX = 1
	aY = u
	aZ = v
	goto j
K:
	aW = 1
	aX = t
	aY = u
	aZ = v
	goto j
P:
	bn = cN
	a0 = S
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if 9 < uint32((bo-48)&255) {
		cR = bn
		cS = a0
		cT = R
		cU = bo
		cV = ay
		goto T
	}
	bn = bn*10 + bo - 48
	a0 = a0 + 1
	goto aG
Q:
	az = aS
	T = S - 1
	Z = R
	bq = aV
	aA = ay
	aB = 0
	goto U
R:
	cQ = ay
	goto S
V:
	h = T
	d = Z
	U = bq
	V = s
	L = t
	o = az
	e = aT
	n = 0
	j = u
	aa = aA
	W = v
	ab = aB
	goto h
W:
	a1 = T + 2
	bs = cW
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if !(9 < uint32((bt-48)&255)) {
		a1 = a1 + 1
		bs = bs*10 + bt - 48
		goto aH
	}
	h = a1
	d = Z
	U = bt
	V = s
	L = t
	o = az
	e = bs
	n = 1
	j = u
	aa = aA
	W = v
	ab = aB
	goto h
X:
	h = T + 1
	d = Z
	U = br
	V = s
	L = t
	o = az
	e = 0
	n = cX
	j = u
	aa = aA
	W = v
	ab = aB
	goto h
Y:
	cZ = -1
	goto Z
aC:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(eU)
	goto aD
aa:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if eX == 104 {
		goto aI
	}
	c4 = h + 1
aJ:
	X = c4
	ac = 0
	goto d
ad:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch bv - 117 {
	case 0, 3:
		goto z
	case 1, 2:
		a6 = h
		goto l
	default:
	}
	if bv == 111 {
		goto z
	}
	if bv != 100 {
		a6 = h
		goto l
	}
z:
	m.StepsLeft = b - 1
	Fn4521(m, 16, 8832952, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	X = h + 1
	ac = 2
	goto d
ab:
	c3 = 1
	X = h + c3
	ac = c3
	goto d
ae:
	X = h + 1
	ac = 4
	goto d
ac:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	eV = base.B2i32(bu == 108)
	if bu == 108 {
		goto aK
	}
	c1 = h + 1
aL:
	if bu == 108 {
		goto aM
	}
	c2 = 5
aN:
	X = c1
	ac = c2
	goto d
aK:
	c1 = h + 2
	goto aL
aM:
	c2 = 3
	goto aN
b:
	m.StepsLeft = b
	return 0
aI:
	c4 = h + 2
	goto aJ
ak:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = K
	ak = J
	al = g
	am = d + 4
	an = c
	ao = i
	ap = o
	aq = e
	ar = K
	as = k
	at = f
	au = l
	av = r
	goto f
ai:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(fs)
	dW = d + 4
	dX = c + 14
	goto ao
u:
	if p != 0 {
		goto aO
	}
	dG = (d + 7) & -8
	f6 = *(*float64)(unsafe.Add(a, uint32(dG)))
	ae = dG + 8
	aw = f6
aP:
	if base.F64_ne(aw, aw) != 0 {
		goto aQ
	}
	if base.F64_eq(base.F64_abs(aw), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aR
	}
	if f == 0 {
		goto aS
	}
	bZ = Y
	aJ = f
aT:
	dK = 1
	if uint32(e) <= uint32(dK) {
		goto aU
	}
	dL = e
aV:
	if n != 0 {
		goto aW
	}
	aK = 6
aX:
	dM = bZ & 255
	if base.B2i32(dM == 72)|base.B2i32(dM == 107) != 0 {
		goto aY
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	dN = fn
aZ:
	if uint32((bZ-71)&255) < 2 {
		goto a0
	}
	dO = 101
a1:
	m.StepsLeft = b - 1
	dP = Fn329(m, aw, aK, base.I32_extend8_s(dN), dO, r)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto b
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	b0 = 45
	fp = base.B2i32(dQ == b0)
	af = dP + fp
	m.StepsLeft = b - 1
	b1 = Fn24556(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = b1
	if W != 0 {
		goto a2
	}
	dR = 0
a3:
	if V&1 != 0 {
		goto a4
	}
	dS = dR
a5:
	if dQ == b0 {
		goto a6
	}
	a5 = dS
a7:
	if L&1 == 0 {
		a7 = a5
		a8 = ae
		a9 = af
		ba = aK
		bb = aJ
		goto i
	}
	dT = 46
	m.StepsLeft = b - 1
	dU = Fn24548(m, af, dT)
	a = m.M
	b = m.StepsLeft
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if fq == dT {
		goto a8
	}
	dV = 0
a9:
	if dV != 0 {
		a7 = a5
		a8 = ae
		a9 = af
		ba = aK
		bb = aJ
		goto i
	}
	fr = 46
	*(*uint8)(unsafe.Add(a, uint32(af+b1))) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = b1 + 1
	a7 = a5
	a8 = ae
	a9 = af
	ba = aK
	bb = aJ
	goto i
t:
	if p != 0 {
		goto ba
	}
	dz = (d + 7) & -8
	f4 = *(*float64)(unsafe.Add(a, uint32(dz)))
	ad = dz + 8
	aP = f4
bb:
	dA = 3
	if base.F64_ne(aP, aP) != 0 {
		goto bc
	}
	if base.F64_eq(base.F64_abs(aP), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bd
	}
	if f == 0 {
		goto be
	}
	bW = Y
	aI = f
bf:
	dB = bW & 255
	if dB == 102 {
		goto bg
	}
	dC = bW
bh:
	if n != 0 {
		goto bi
	}
	dD = 6
bj:
	if dB == 102 {
		goto bk
	}
	dE = 46
bl:
	m.StepsLeft = b - 1
	bX = Fn900(m, base.I32_extend8_s(dC), aP, L&1, dD, base.I32_extend8_s(dE), c+13, r, c+2076)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if fk != 0 {
		goto bm
	}
	if V&1 != 0 {
		goto ay
	}
	if W != 0 {
		goto bn
	}
	dF = 0
bo:
	a7 = dF
	a8 = ad
	a9 = bX
	ba = e
	bb = aI
	goto i
am:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	bU = Fn24556(m, bT)
	a = m.M
	b = m.StepsLeft
	if uint32(e) < uint32(bU) {
		goto bq
	}
	dx = bU
br:
	if n != 0 {
		goto bs
	}
	dy = bU
bt:
	d4 = 0
	d5 = bT
	d6 = dy
	goto y
ag:
	switch p - 1 {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2:
		goto bw
	default:
	case 5:
		goto c
	}
	fV = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aH = d + 4
	aO = fV
p:
	if base.I32_extend8_s(Y) == 88 {
		goto bx
	}
	dr = 9145344
by:
	cy = aO
	ds = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = ds - 1
	bO = bN + l
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(dr+base.I32_wrap_i64(cy)&15))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(fb)
	eM = int64(uint64(cy) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if eM != 0 {
		cy = eM
		ds = bN
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - bN
	if n != 0 {
		goto bA
	}
	a4 = bO
bB:
	if (base.B2i32(aO == 0)|(L^-1))&1 != 0 {
		goto bC
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dv = 2
	dw = a4 - dv
	fe = 48
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(a4-1))) = uint8(fd)
	ff = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	w = 0
	x = g
	y = aH
	z = dw
	A = ff + dv
	B = e
	C = j
	D = f
	goto a
al:
	switch p - 1 {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2:
		goto bF
	default:
	case 5:
		goto c
	}
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aG = d + 4
	bg = fR
q:
	cx = bg
	dk = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = dk - 1
	bH = bG + l
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cx)&7)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(e6)
	eL = int64(uint64(cx) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if eL != 0 {
		cx = eL
		dk = bG
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - bG
	if n != 0 {
		goto bH
	}
	a3 = bH
bI:
	bM = 0
	if L&1 == bM {
		goto x
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if e8 == 48 {
		goto x
	}
	dn = 1
	do = a3 - dn
	e9 = 48
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	w = bM
	x = g
	y = aG
	z = do
	A = fa + dn
	B = e
	C = j
	D = f
	goto a
g:
	if aE != 0 {
		goto bJ
	}
	eH = 63
	eI = Q >> (uint(eH) % 64)
	eJ = Q ^ eI - eI
	dd = base.I32_wrap_i64(int64(uint64(Q) >> (uint(eH) % 64)))
bK:
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(dd)
	bf = eJ
	de = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = de - 1
	bB = bA + l
	eK = base.I64_div_u_s(bf, int64(10))
	e2 = base.I32_wrap_i64(eK*246+bf) + 48
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(e2)
	if 9 < uint64(bf) {
		bf = eK
		de = bA
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - bA
	if n != 0 {
		goto bM
	}
	aF = bB
bN:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e4 == 117 {
		goto bO
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if e5 != 0 {
		goto bP
	}
	if V&1 == 0 {
		goto bQ
	}
	cc = 43
	cd = aF
	ce = N
	cf = e
	cg = f
	goto n
aj:
	switch p - 1 {
	case 0:
		goto bR
	default:
	case 2:
		goto bS
	case 5:
		goto c
	}
	fQ = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	bz = d + 4
	cw = fQ
A:
	N = bz
	Q = cw
	aE = 0
	goto g
an:
	switch p - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
	case 5:
		goto c
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	N = d + 4
	Q = fK
	aE = 1
	goto g
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if eZ == 6 {
		goto bW
	}
	m.StepsLeft = b - 1
	c5 = Fn4727(m, bw)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	c6 = c5
	bx = c5
bX:
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if uint32(e) < uint32(by) {
		goto bY
	}
	c7 = by
bZ:
	if n != 0 {
		goto b0
	}
	c8 = by
b1:
	d9 = 0
	ea = g
	eb = d + 4
	ec = bx + 16
	ed = c8
	ee = c6
	ef = e
	eg = j
	eh = f
	goto ap
bW:
	e0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	c6 = 0
	bx = e0
	goto bX
bY:
	c7 = e
	goto bZ
b0:
	c8 = c7
	goto b1
bU:
	fN = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	N = d + 4
	Q = fN
	aE = 1
	goto g
bT:
	da = (d + 7) & -8
	fM = *(*int64)(unsafe.Add(a, uint32(da)))
	N = da + 8
	Q = fM
	aE = 1
	goto g
bV:
	c9 = (d + 7) & -8
	fL = *(*int64)(unsafe.Add(a, uint32(c9)))
	N = c9 + 8
	Q = fL
	aE = 1
	goto g
bR:
	dc = (d + 7) & -8
	fP = *(*int64)(unsafe.Add(a, uint32(dc)))
	bz = dc + 8
	cw = fP
	goto A
bS:
	db = (d + 7) & -8
	fO = *(*int64)(unsafe.Add(a, uint32(db)))
	bz = db + 8
	cw = fO
	goto A
bJ:
	eJ = Q
	dd = 0
	goto bK
bM:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(bC) < uint32(e) {
		goto b2
	}
	bD = bC
b3:
	bE = bD - bC
	bF = bB
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bD
	aF = bF
	goto bN
b2:
	bD = e
	goto b3
b5:
	df = 1
	dg = bF - df
	e3 = 48
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(e3)
	bE = bE - df
	bF = dg
	goto b4
bO:
	ag = 0
	E = g
	F = N
	G = aF
	q = 0
	H = e
	O = j
	I = f
	goto e
bP:
	cc = 45
	cd = aF
	ce = N
	cf = e
	cg = f
	goto n
bQ:
	if W != 0 {
		goto b6
	}
	dh = 0
b7:
	b7 = dh
	b8 = aF
	b9 = N
	ca = e
	cb = f
	goto w
b6:
	dh = 32
	goto b7
bE:
	fU = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aG = d + 4
	bg = fU
	goto q
bD:
	dj = (d + 7) & -8
	fT = *(*int64)(unsafe.Add(a, uint32(dj)))
	aG = dj + 8
	bg = fT
	goto q
bF:
	di = (d + 7) & -8
	fS = *(*int64)(unsafe.Add(a, uint32(di)))
	aG = di + 8
	bg = fS
	goto q
bH:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(bI) < uint32(e) {
		goto b8
	}
	bJ = bI
b9:
	bK = bJ - bI
	bL = bH
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bJ
	a3 = bL
	goto bI
b8:
	bJ = e
	goto b9
cb:
	dl = 1
	dm = bL - dl
	e7 = 48
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(e7)
	bK = bK - dl
	bL = dm
	goto ca
bv:
	fY = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aH = d + 4
	aO = fY
	goto p
bu:
	dq = (d + 7) & -8
	fX = *(*int64)(unsafe.Add(a, uint32(dq)))
	aH = dq + 8
	aO = fX
	goto p
bw:
	dp = (d + 7) & -8
	fW = *(*int64)(unsafe.Add(a, uint32(dp)))
	aH = dp + 8
	aO = fW
	goto p
bx:
	dr = 9145376
	goto by
bA:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(bP) < uint32(e) {
		goto cc
	}
	bQ = bP
cd:
	bR = bQ - bP
	bS = bO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bQ
	a4 = bS
	goto bB
cc:
	bQ = e
	goto cd
cf:
	dt = 1
	du = bS - dt
	fc = 48
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(fc)
	bR = bR - dt
	bS = du
	goto ce
bC:
	ag = 0
	E = g
	F = aH
	G = a4
	q = 0
	H = e
	O = j
	I = f
	goto e
bp:
	d4 = 0
	d5 = 8987592
	d6 = 6
	goto y
bq:
	dx = e
	goto br
bs:
	dy = dx
	goto bt
ba:
	if p != 6 {
		goto c
	}
	bV = (d + 15) & -16
	fZ = *(*int64)(unsafe.Add(a, uint32(bV)))
	f0 = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	m.StepsLeft = b - 1
	f3 = Fn24584(m, fZ, f0)
	a = m.M
	b = m.StepsLeft
	ad = bV + 16
	aP = f3
	goto bb
bc:
	b4 = ad
	b5 = 8866706
	b6 = dA
	goto o
bd:
	b4 = ad
	b5 = 8883189
	b6 = dA
	goto o
be:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bW = fg
	aI = 56378020
	goto bf
bg:
	dC = 70
	goto bh
bi:
	dD = e
	goto bj
bk:
	fh = *(*int32)(unsafe.Add(a, uint32(aI)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	dE = fi
	goto bl
bm:
	ch = 45
	ci = ad
	cj = bX
	ck = e
	cl = aI
	goto m
bn:
	dF = 32
	goto bo
aO:
	if p != 6 {
		goto c
	}
	bY = (d + 15) & -16
	f1 = *(*int64)(unsafe.Add(a, uint32(bY)))
	f2 = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	m.StepsLeft = b - 1
	f5 = Fn24584(m, f1, f2)
	a = m.M
	b = m.StepsLeft
	ae = bY + 16
	aw = f5
	goto aP
aQ:
	w = 0
	x = g
	y = ae
	z = 8866706
	A = 3
	B = e
	C = j
	D = f
	goto a
aR:
	dH = base.F64_gt(aw, float64(0))
	if dH != 0 {
		goto cg
	}
	dI = 8883188
ch:
	if dH != 0 {
		goto ci
	}
	dJ = 4
cj:
	b4 = ae
	b5 = dI
	b6 = dJ
	goto o
cg:
	dI = 8883189
	goto ch
ci:
	dJ = 3
	goto cj
aS:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bZ = fl
	aJ = 56378020
	goto aT
aU:
	dL = dK
	goto aV
aW:
	aK = dL
	goto aX
aY:
	dN = 46
	goto aZ
a0:
	dO = 69
	goto a1
a2:
	dR = 32
	goto a3
a4:
	dS = 43
	goto a5
a6:
	a5 = b0
	goto a7
a8:
	dV = dU
	goto a9
aA:
	d1 = 0
	ag = d1
	E = a6
	F = dZ
	G = b3
	q = d1
	H = e
	O = 32
	I = f
	goto e
aq:
	if ag^1|base.B2i32(O != 48) == 0 {
		goto ck
	}
	em = G
	en = bc
	eo = i
	ep = o
	eq = K
cl:
	er = en
	aL = eo
	es = ep
	et = eq
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = et + 1
	if uint32(aL) < uint32(k) {
		goto cn
	}
	be = er
	cn = aL
co:
	co = es - 1
	if uint32(be) < uint32(co) {
		er = be
		aL = cn
		es = co
		et = eu
		goto cm
	}
	ev = em
	cp = be
	ew = cn
	aM = co
	ex = eu
	goto ar
ck:
	if uint32(i) < uint32(k) {
		goto cp
	}
	ej = i
	ek = bc
cq:
	bd = 1
	el = ek - bd
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = el
	em = G + bd
	en = el
	eo = ej
	ep = o - bd
	eq = K + bd
	goto cl
cp:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fC)
	fD = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	ej = i + 1
	ek = fD
	goto cq
cn:
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(O)
	fE = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	be = fE
	cn = aL + 1
	goto co
at:
	if uint32(P) < uint32(k) {
		goto cr
	}
	ey = P
cs:
	ez = 1
	cq = cq - ez
	cr = cr + ez
	P = ey
	goto as
cr:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(fF)
	ey = P + 1
	goto cs
av:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(O)
	fG = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	ct = fG
	cu = aN + 1
	goto aw
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bo, b, bp, ap, bq, br, bs, bt, z, F, P, G, aq, ar, bu int32
	var bv, as, bw, bx, by, at, H, Q, I, au, bz, R, S, av, J, T int32
	var bA, aw, U, V, W, ax, ay, az, X, aA, Y, K, Z, bB, aB, aa int32
	var ab, ac, aC, aD, aE, ad, aF, ae, af, bC, bD, bE, bF, L, bG, aG int32
	var bH, bI, bJ, aH, aI, bK, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, n, aV, bL, aW, bM, bN, bO, aX, bP, o, aY, bQ, aZ, bR int32
	var bS, bT, a0, d, f, g, h, i, j, k, l, p, q, r, s, t int32
	var ag, bU, bV, ah, ai, aj, a1, N, bW, ak, al, a2, bX, bY, u, a3 int32
	var am, a4, bZ, an, a5, a6, a7, a8, a9, b0, b1, b2, b3, ao, A, b4 int32
	var b5, B, b6, b7, C, b8, b9, v, ca, cb, cc, cd, w, ce, cf, cg int32
	var ch, ci, ba, cj, bb, x, ck, cl, cm, cn, co, y, cp, cq, cr, cs int32
	var ct, bc, cu, bd, cv, be, cw, bf, cx, bg, cy, bh, bi, cz, cA, e int32
	var cB, cC, cD, cE, O, D, cF, bj, cG, cH, cI, cJ, cK, cL, cM, bk int32
	var cN int32
	var bl, bm, bn, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2 int64
	_ = cL
	E = 0
	bo = m.G0
	b = bo - 4496
	m.G0 = b
	base.MemoryFill(m, b+4352, E, int32(144))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = E
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bp == E {
		goto q
	}
	if base.B2i32(int32(1)<<(uint(l1)%32)&36352 == 0)|base.B2i32(15 < uint32(l1)) != 0 {
		I = E
		goto g
	}
	m.StepsLeft = c - 1
	ap = Fn3209(m, l0+16, b+4348, 0)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if ap != 57120464 {
		I = ap
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	bs = Fn1448(m, br)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	F = 0
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = F + z
	G = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aq = 255
	if base.B2i32(uint32((G-48)&aq) < 10)|base.B2i32(uint32((G&223-65)&aq) < 26) == 0 {
		goto t
	}
u:
	F = F + 1
	goto s
a:
	m.G0 = b + 4496
	m.StepsLeft = c
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
j:
	switch l1 {
	case 0, 18:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	case 16, 17:
		goto L
	default:
	}
	bk = 0
	m.StepsLeft = c - 1
	Fn24281(m, bk, 2, 8622059, bk)
	a = m.M
	c = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
M:
	a1 = 2
	N = *(*int32)(unsafe.Add(a, uint32(Q<<(uint(a1)%32))+uint32(_consts[18])))
	bW = m.G0
	ak = bW - 16
	m.G0 = ak
	m.StepsLeft = c - 1
	al = Fn24380(m, H, ak+12, 74432880, 74432884, 1)
	a = m.M
	c = m.StepsLeft
	a2 = -1
	if al == a2 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, _consts[19]))
	bY = m.G0
	u = bY - 96
	m.G0 = u
	if 7 < uint32(N) {
		goto O
	}
	m.StepsLeft = c - 1
	a3 = Fn24369(m, al, 1, bX, u+32)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto P
	}
	am = 0
	if N == am {
		an = am
		goto k
	}
	m.StepsLeft = c - 1
	a4 = Fn24365(m, al, u+8)
	a = m.M
	c = m.StepsLeft
	if a4 != 0 {
		goto Q
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+48)))
	if bZ == 3 {
		goto R
	}
	bl = 2
S:
	if 4 <= uint32(N) {
		goto T
	}
	bm = 0
U:
	bn = base.I64_extend_i32_u(N<<5&64) | bm
	cO = *(*int64)(unsafe.Add(a, uint32(u)+24))
	if bn&cO == bn {
		an = am
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 2
h:
	an = -1
k:
	m.G0 = u + 96
	a5 = an
V:
	m.G0 = ak + 16
	if a5 != 0 {
		goto W
	}
	a6 = 3
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a6
	goto a
g:
	au = base.I32_rotl(l1-8, int32(31))
	if uint32(au) <= 5 {
		goto Y
	}
	R = 0
Z:
	if base.B2i32(int32(1)<<(uint(l1)%32)&327168 == 0)|base.B2i32(18 < uint32(l1)) != 0 {
		goto aa
	}
	S = R | 2
ab:
	av = S & 1
	if av != 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	if K == l0 {
		goto ad
	}
	if K == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if Z != bB {
		goto c
	}
	aB = 16
	aa = 0
	if Z == aa {
		ae = aa
		goto l
	}
	ab = l0 + aB
	ac = K + aB
	aC = Z
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aD == aE {
		goto af
	}
	ae = aD - aE
l:
	if ae != 0 {
		goto c
	}
	d = 57619304
	f = 57619308
	g = 57619312
	h = 57619384
	i = 57619368
	j = 57619352
	k = 57619328
	l = 57619288
	p = 57619344
	q = 57619336
	r = 57619320
	s = 57619296
	t = 57619280
d:
	ag = 2
	if uint32(ag) < uint32(l1-9) {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU == 65534 {
		goto ah
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if bV == 65534 {
		goto ai
	}
	ah = 4
	ai = ag
	aj = 1
m:
	a7 = ah
	a8 = aj
	a9 = ai
	goto j
b:
	m.StepsLeft = c
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
aj:
	if base.B2i32(F == 0)|base.B2i32(G != 58) != 0 {
		H = z
		goto i
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	if bu != 47 {
		H = z
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	if bv != 47 {
		H = z
		goto i
	}
	as = b + 240
	m.StepsLeft = c - 1
	bw = Fn1445(m, z, as)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if bw != 0 {
		goto ak
	}
	at = by
al:
	H = at
i:
	Q = l1 - 9
	if base.B2i32(uint32(Q) <= 6)&(int32(base.Ui32(int32(71))>>(uint(Q)%32))&1) != 0 {
		goto M
	}
	I = 57120464
	goto g
t:
	ar = G - 43
	if base.B2i32(3 < uint32(ar))|base.B2i32(ar == 1) != 0 {
		goto aj
	}
	goto u
ak:
	at = as
	goto al
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[22])))
	R = bz
	goto Z
c:
	if I != 0 {
		L = I
		goto n
	}
	m.StepsLeft = c - 1
	af = Fn3209(m, l0+16, b+4348, 0)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if af == 57120464 {
		goto am
	}
	if af == 0 {
		goto o
	}
	L = af
n:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if aG == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	bI = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, bH, S|4, b+4352, 0)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if bI == 0 {
		goto an
	}
o:
	if uint32(l1) <= 18 {
		goto ao
	}
ap:
	aI = 9076941
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	m.StepsLeft = c - 1
	Fn24281(m, 0, 2, 8839897, b+16)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
aa:
	S = R
	goto ab
ac:
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	if J == l0 {
		goto as
	}
	if J == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if T != bA {
		goto c
	}
	aw = 16
	U = 0
	if T == U {
		Y = U
		goto p
	}
	V = l0 + aw
	W = J + aw
	ax = T
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ay == az {
		goto au
	}
	Y = ay - az
p:
	if Y != 0 {
		goto c
	}
	d = 57619448
	f = 57619452
	g = 57619456
	h = 57619528
	i = 57619512
	j = 57619496
	k = 57619472
	l = 57619432
	p = 57619488
	q = 57619480
	r = 57619464
	s = 57619440
	t = 57619424
	goto d
as:
	d = 57619448
	f = 57619452
	g = 57619456
	h = 57619528
	i = 57619512
	j = 57619496
	k = 57619472
	l = 57619432
	p = 57619488
	q = 57619480
	r = 57619464
	s = 57619440
	t = 57619424
	goto d
au:
	X = 1
	aA = ax - X
	if aA != 0 {
		V = V + X
		W = W + X
		ax = aA
		goto at
	}
	Y = U
	goto p
ad:
	d = 57619304
	f = 57619308
	g = 57619312
	h = 57619384
	i = 57619368
	j = 57619352
	k = 57619328
	l = 57619288
	p = 57619344
	q = 57619336
	r = 57619320
	s = 57619296
	t = 57619280
	goto d
af:
	ad = 1
	aF = aC - ad
	if aF != 0 {
		ab = ab + ad
		ac = ac + ad
		aC = aF
		goto ae
	}
	ae = aa
	goto l
an:
	aJ = b + 4416
	aK = b + 4408
	aL = b + 4456
	aM = b + 4440
	aN = b + 4424
	aO = b + 4400
	aP = b + 4392
	aQ = b + 4368
	aR = b + 4376
	aS = b + 4360
	aT = b + 4384
	aU = b + 4380
	if av != 0 {
		goto av
	}
aw:
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	if o == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aY&64 != 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto e
	}
	if aY&128 != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	Fn4986(m, o)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
e:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bS&64 == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[21])) = l0
	a0 = b + 4352
	base.MemoryCopy(m, int32(57619280), a0, int32(144))
	d = aR
	f = aU
	g = aT
	h = aL
	i = aM
	j = aN
	k = aO
	l = aS
	p = aJ
	q = aK
	r = aP
	s = aQ
	t = a0
	goto d
am:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	m.StepsLeft = c - 1
	bE = Fn1448(m, bD)
	a = m.M
	c = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == 0 {
		L = 57120464
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
ao:
	aH = int32(1) << (uint(l1) % 32)
	if aH&327168 != 0 {
		goto ar
	}
	if aH&65792 != 0 {
		aI = 8873479
		goto aq
	}
	goto ap
av:
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if n == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aV&64 != 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = bL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto f
	}
	if aV&128 != 0 {
		goto aA
	}
	m.StepsLeft = c - 1
	Fn4986(m, n)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
f:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bN&64 == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, _consts[23])) = l0
	aX = b + 4352
	base.MemoryCopy(m, int32(57619424), aX, int32(144))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if bP&61440 == 40960 {
		d = aR
		f = aU
		g = aT
		h = aL
		i = aM
		j = aN
		k = aO
		l = aS
		p = aJ
		q = aK
		r = aP
		s = aQ
		t = aX
		goto d
	}
	goto aw
aA:
	m.StepsLeft = c - 1
	Fn24569(m, n)
	a = m.M
	c = m.StepsLeft
	goto f
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
	goto aC
ax:
	m.StepsLeft = c - 1
	Fn24569(m, o)
	a = m.M
	c = m.StepsLeft
	goto e
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT + 1
	goto az
ag:
	a7 = 4
	a8 = 1
	a9 = ag
	goto j
ah:
	ah = 256
	ai = 128
	aj = 64
	goto m
ai:
	ah = 32
	ai = 16
	aj = 8
	goto m
N:
	*(*int32)(unsafe.Add(a, _consts[20])) = 44
	a5 = a2
	goto V
O:
	*(*int32)(unsafe.Add(a, _consts[20])) = 28
	goto h
P:
	*(*int32)(unsafe.Add(a, _consts[20])) = a3
	goto h
Q:
	*(*int32)(unsafe.Add(a, _consts[20])) = a4
	goto h
R:
	bl = 16384
	goto S
T:
	bm = bl
	goto U
W:
	a6 = a1
	goto X
L:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 224
	m.StepsLeft = c - 1
	bi = Fn4563(m, 26)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi
	m.StepsLeft = c - 1
	Fn4571(m, bi)
	a = m.M
	c = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	cU = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*uint32)(unsafe.Add(a, uint32(b)+224)) = uint32(cU)
	cV = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(cV)
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cB
	cW = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(cW)
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cD
	cX = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(cX)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	cY = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(cY)
	cZ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(cZ)
	c0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(c0)
	c1 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(c1)
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	c2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(c2)
	O = 0
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if O == 52 {
		goto aE
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cK = *(*int32)(unsafe.Add(a, uint32(b+240+O)))
	m.StepsLeft = c - 1
	cL = Fn4607(m, cJ, cK)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	O = O + 4
	goto aD
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto a
J:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy&61440 == 40960 {
		goto aF
	}
	bh = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bh
	goto a
I:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx&61440 == 16384 {
		goto aH
	}
	bg = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bg
	goto a
H:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if cw&61440 == 32768 {
		goto aJ
	}
	bf = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bf
	goto a
G:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv&a8 != 0 {
		goto aL
	}
	be = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = be
	goto a
F:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu&a7 != 0 {
		goto aN
	}
	bd = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bd
	goto a
E:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if ct&a9 != 0 {
		goto aP
	}
	bc = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bc
	goto a
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = b3 & 61440
	if ao == 40960 {
		goto aR
	}
	switch int32(uint32(ao-4096) >> 12) {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	case 3:
		goto aU
	case 5:
		goto aV
	case 7:
		goto aW
	case 11:
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	m.StepsLeft = c - 1
	Fn24281(m, 0, 8, 8991433, b)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	y = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+23)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	cr = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cr
	cs = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(y)+19)) = cs
	goto a
C:
	cT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(cT)
	goto a
B:
	cS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(cS)
	goto a
A:
	cR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(cR)
	goto a
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = b2
	goto a
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = b1
	goto a
x:
	cQ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(cQ)
	goto a
w:
	cP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(cP)
	goto a
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = b0
	goto a
aR:
	m.StepsLeft = c - 1
	A = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1802398060
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	goto a
aX:
	m.StepsLeft = c - 1
	x = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+22)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	cm = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cm
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(cn)
	goto a
aW:
	ci = *(*int32)(unsafe.Add(a, _consts[29]))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	cj = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if cj&64 != 0 {
		goto aY
	}
	bb = 262
aZ:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bb
	goto a
aV:
	m.StepsLeft = c - 1
	w = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+21)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	cg = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cg
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(w)+20)) = uint8(ch)
	goto a
aU:
	m.StepsLeft = c - 1
	v = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	cc = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(v)+18)) = uint8(cd)
	goto a
aT:
	m.StepsLeft = c - 1
	C = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1918986339
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	goto a
aS:
	m.StepsLeft = c - 1
	B = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1868982630
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	goto a
aY:
	bb = 6
	goto aZ
aP:
	bc = 3
	goto aQ
aN:
	bd = 3
	goto aO
aL:
	be = 3
	goto aM
aJ:
	bf = 3
	goto aK
aH:
	bg = 3
	goto aI
aF:
	bh = 3
	goto aG
aE:
	D = 0
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 52 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	m.StepsLeft = c - 1
	cG = Fn24556(m, bj)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(b+240+D)))
	m.StepsLeft = c - 1
	Fn4601(m, cF, bj, cG, cH)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	D = D + 4
	goto a0
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cr, fo, g, fp, cs, a7, a8, ct, fq, cu, al, cv, J, fr, n, fs int32
	var ft, cw, fu, am, cx, fv, fw, fx, fy, fz, cy, f, fA, h, K, fB int32
	var i, an, cz, fC, fD, fE, fF, fG, ao, cA, fH, fI, fJ, fK, fL, ap int32
	var cB, fM, fN, fO, fP, fQ, aq, fR, y, fS, fT, D, L, a9, ba, cC int32
	var cD, ar, fU, bb, as, fV, cE, fW, N, O, fX, cF, cG, cH, bc, bd int32
	var cI, at, cJ, cK, be, cL, fY, au, fZ, cM, f0, k, P, cN, f1, f2 int32
	var E, bf, f3, cO, Q, R, f4, av, f5, f6, cP, f7, f8, f9, ga, aw int32
	var ax, cQ, gb, gc, gd, ge, gf, cR, cS, bg, gg, cT, gh, c, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, bh, gt, cU, gu, gv, gw, gx, bi int32
	var cV, gy, cW, cX, cY, cZ, gz, c0, bj, gA, F, c1, z, gB, ay, az int32
	var gC, aA, gD, c2, c3, c4, c5, c6, c7, c8, bk, bl, c9, da, db, dc int32
	var aB, bm, dd, de, df, dg, bn, bo, dh, di, bp, bq, br, dj, dk, bs int32
	var bt, bu, dl, gE, gF, gG, S, gH, j, gI, gJ, dm, gK, dn, do, gL int32
	var gM, aC, dp, gN, gO, bv, gP, gQ, gR, dq, gS, gT, bw, gU, gV, bx int32
	var dr, by, bz, ds, gW, dt, aD, aE, du, bA, bB, dv, gX, dw, aF, gY int32
	var G, bC, dx, bD, bE, dy, gZ, dz, aG, aH, dA, bF, bG, dB, g0, dC int32
	var aI, dD, g1, g2, bH, o, g3, g4, g5, dE, g6, g7, g8, aJ, g9, dF int32
	var ha, hb, hc, hd, he, hf, hg, dG, hh, hi, dH, hj, hk, dI, hl, hm int32
	var hn, t, u, ho, hp, hq, dJ, hr, hs, ht, aK, hu, aL, dK, hv, hw int32
	var hx, hy, hz, T, hA, d, hB, hC, hD, v, hE, H, hF, e, hG, hH int32
	var dL, p, hI, hJ, I, U, bI, bJ, dM, dN, aM, hK, bK, aN, hL, dO int32
	var hM, V, W, hN, dP, dQ, dR, bL, bM, dS, aO, dT, dU, bN, dV, hO int32
	var aP, hP, dW, hQ, l, X, dX, dY, aQ, hR, hS, aR, hT, hU, dZ, d0 int32
	var Y, hV, hW, hX, bO, hY, w, hZ, h0, h1, h2, d1, h3, h4, h5, aS int32
	var h6, d2, aT, aU, aV, h7, aW, h8, d3, d4, d5, d6, d7, d8, d9, bP int32
	var bQ, ea, eb, ec, ed, aX, bR, ee, ef, eg, eh, bS, bT, ei, ej, bU int32
	var bV, bW, ek, el, bX, bY, bZ, em, h9, ia, ib, Z, en, eo, b0, ep int32
	var ic, b1, eq, er, es, aa, b2, et, id, ab, eu, ac, ev, ie, ew, ex int32
	var aY, ig, ey, q, ez, ih, eA, aZ, ad, b3, eB, eC, b4, b5, b6, a0 int32
	var eD, b7, b8, eE, eF, ii, ij, a1, ik, il, im, eG, in, eH, eI, io int32
	var ip, ae, eJ, eK, eL, iq, ir, eM, A, a2, a3, is, a4, it, eN, eO int32
	var eP, eQ, eR, eS, eT, b9, ca, eU, eV, eW, eX, a5, cb, eY, eZ, e0 int32
	var e1, cc, cd, e2, e3, ce, cf, cg, e4, e5, ch, ci, cj, e6, iu, iv int32
	var iw, af, e7, e8, ck, ix, ag, e9, fa, fb, fc, iy, iz, cl, iA, fd int32
	var fe, a6, iB, iC, ah, iD, iE, iF, ai, iG, ff, cm, cn, co, cp, cq int32
	var fg, iH, fh, aj, fi, fj, fk, fl, fm, iI, iJ, r, s, iK, B, fn int32
	var iL, iM, ak int32
	var x, C int64
	_, _, _, _, _, _, _, _ = f1, gU, hR, hV, iq, iy, iB, iI
	cr = 0
	fo = m.G0
	g = fo - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cr
	if l0 == cr {
		ak = g
		goto k
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fp == 0 {
		ak = g
		goto k
	}
	cs = 8754111
	if l2 == cs {
		goto T
	}
	if l2 == 0 {
		goto U
	}
	a7 = l2
	a8 = cs
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ct != fq {
		goto W
	}
	cu = 1
	if ct != 0 {
		a7 = a7 + cu
		a8 = a8 + cu
		goto V
	}
	al = 1
s:
	cv = 0
	if base.B2i32(al == cv)|base.B2i32(l3 == 2) == cv {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	n = Fn5437(m, l2, g+28)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if n == 0 {
		goto Z
	}
aa:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cw
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch fu - cw {
	case 0:
		cy = 44
		goto E
	case 1:
		goto ab
	default:
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	cx = 1
	m.StepsLeft = b - 1
	Fn6067(m, l0, cx, cx, 3, n, am, am, am, 9040658, g)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fx = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32))(m, fw)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5390(m, l6)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ak = g
k:
	m.G0 = ak + 32
	m.StepsLeft = b
	return
T:
	al = 1
	goto s
U:
	al = 0
	goto s
W:
	al = 0
	goto s
X:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	m.StepsLeft = b - 1
	Fn6067(m, l0, 1, 540, 2, J, J, J, J, 9059981, g+16)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr == 0 {
		goto Y
	}
a:
	m.StepsLeft = b
	return
Z:
	m.StepsLeft = b - 1
	Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto aa
E:
	f = l0 + 108
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(fA+cy)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fB = m.G0
	i = fB - 32
	m.G0 = i
	if h == 0 {
		goto ac
	}
	if n == 0 {
		goto ad
	}
	if l1 == 0 {
		goto ae
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aq != 0 {
		goto af
	}
	y = 0
ag:
	if f == 0 {
		goto ah
	}
	if l5 == 0 {
		goto ai
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if fS&4 == 0 {
		goto aj
	}
	if aq != 0 {
		goto ak
	}
	D = 0
al:
	switch l3 - 2 {
	case 0, 1, 3, 8:
		goto am
	case 2, 4:
		goto an
	case 5:
		goto ao
	case 6, 7:
		goto ap
	default:
		k = 1
	}
b:
	P = k
l:
	if P != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l1
	cN = 0
	m.StepsLeft = b - 1
	f1 = Fn5382(m, f, h, 500, 2, l1, n, l5, cN, 9052347, i+16)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	E = cN
m:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bf == 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if f3 != h {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	if cO == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	if Q == 0 {
		goto h
	}
	R = 0
	f4 = m.G0
	av = f4 - 16
	m.G0 = av
	if base.B2i32(Q == R)|base.B2i32(n == R) != 0 {
		aw = R
		goto t
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if f5 == 0 {
		aw = R
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	cP = 0
	m.StepsLeft = b - 1
	f7 = Fn5158(m, f6, n, K, l1, cP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f8 = Fn5159(m, Q, n, K, l1, f7, av+12)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if f9 == cP {
		aw = R
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f8)+16))
	aw = ga
t:
	m.G0 = av + 16
	if aw == 0 {
		goto h
	}
	if l6 == 0 {
		goto i
	}
	ax = l6
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	gb = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gc = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, gb)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[ge].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if cQ != 0 {
		ax = cQ
		goto ar
	}
	d = 0
f:
	m.G0 = i + 32
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if hB == 0 {
		goto as
	}
at:
	if d == 0 {
		B = g
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if hC == 0 {
		B = g
		goto n
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hD == 0 {
		B = g
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if hE == 0 {
		B = g
		goto n
	}
	H = 0
	hF = m.G0
	e = hF - 112
	m.G0 = e
	if v == H {
		r = H
		s = g
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if hG == 0 {
		goto au
	}
av:
	if d == 0 {
		goto aw
	}
	dL = 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if p == 0 {
		aR = dL
		goto F
	}
	hI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if v != 0 {
		goto ax
	}
	I = 0
ay:
	switch hI - 2 {
	case 0, 1, 3, 8:
		goto az
	case 2, 4:
		goto aA
	case 5:
		goto aB
	case 6, 7:
		goto aC
	default:
		l = 1
	}
c:
	X = l
o:
	if X != 0 {
		aR = dL
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dY
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = dX
	m.StepsLeft = b - 1
	hR = Fn5382(m, f, d, 500, 2, dX, dY, aQ, aQ, 9055768, e+80)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	aR = aQ
F:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if hT != 2 {
		ai = aR
		goto G
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hU&-2 != 2 {
		goto aD
	}
	bO = aR
aE:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	w = Fn5437(m, hY, e+108)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if w == 0 {
		goto aF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if d2 == 0 {
		goto aG
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d2)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aV = 0
	h7 = m.G0
	aW = h7 - 16
	m.G0 = aW
	if base.B2i32(aT == aV)|base.B2i32(w == aV) != 0 {
		Z = aV
		goto u
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if h8 == 0 {
		Z = aV
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	d4 = base.I32_rotl(d3, int32(15))
	d5 = d3 ^ 15104
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if d6 != 0 {
		goto aH
	}
	ec = d4
	ed = d5
aI:
	aX = ed * 9
	bR = base.I32_rotl(ec+aX, int32(7)) * 5
	if aU == 0 {
		bU = bR
		bV = aX
		goto H
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ee == 0 {
		bU = bR
		bV = aX
		goto H
	}
	ef = ee
	eg = bR
	eh = aX
	bS = aU + 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = (eh + ef&255) * 9
	ei = base.I32_rotl(bT+eg, int32(7)) * 5
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if ej != 0 {
		ef = ej
		eg = ei
		eh = bT
		bS = bS + 1
		goto aJ
	}
	bU = ei
	bV = bT
H:
	bW = 0
	ek = bV * 9
	el = 5
	bX = base.I32_rotl(bU+ek, int32(7)) * el
	bY = bX ^ ek + base.I32_rotl(bX, int32(14))
	bZ = bY ^ bX + base.I32_rotl(bY, int32(26))
	em = bZ ^ bY + base.I32_rotl(bZ, el)
	m.StepsLeft = b - 1
	h9 = Fn5159(m, aT, w, aU, bW, em^bZ+base.I32_rotl(em, int32(24)), aW+12)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if ia == bW {
		Z = bW
		goto u
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+16))
	Z = ib
u:
	m.G0 = aW + 16
	if Z != 0 {
		goto aK
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = er
	es = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if es == er {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(es)+44))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	et = 0
	id = m.G0
	ab = id - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 2903
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e + 104
	if aa == et {
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if eu == 0 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	ev = ac + eu*20
	ie = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ie == 0 {
		goto aL
	}
	ew = ac
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = ew + 20
	if uint32(ex) < uint32(ev) {
		goto aN
	}
	aY = ac
aO:
	ig = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ig != 0 {
		ew = aY
		goto aM
	}
	ey = aY
aP:
	q = ey
	ez = et
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(q)))
	if ih == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if eA == 0 {
		goto g
	}
	aZ = eA
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if b2 != 0 {
		goto aR
	}
aS:
	eE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	Fn5169(m, aZ, ab+8, eE, eF, ad)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(q)))
	if ij == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a1 == 0 {
		goto g
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ik != eE {
		aZ = a1
		goto w
	}
	il = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if il != eF {
		aZ = a1
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if im != ad {
		aZ = a1
		goto w
	}
g:
	eG = q + 20
	if uint32(ev) <= uint32(eG) {
		goto aT
	}
	eH = eG
aU:
	eI = ez + 1
	io = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(eI) < uint32(io) {
		q = eH
		ez = eI
		goto aQ
	}
I:
	m.G0 = ab + 16
	ip = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ae = ip
J:
	if ae < 2 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eK
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eJ
	eL = 0
	m.StepsLeft = b - 1
	iq = Fn5382(m, f, d, 514, 2, eJ, eK, eL, ae, 9048345, e+48)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ah = eL
p:
	iD = *(*int32)(unsafe.Add(a, uint32(e)+108))
	iE = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[iE].(func(*base.Module, int32))(m, iD)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ai = ah
G:
	iG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if iG == 0 {
		goto aV
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ff == 0 {
		goto aW
	}
	cm = ff
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cn == co {
		goto aY
	}
	if cn == 0 {
		goto aZ
	}
	if co == 0 {
		goto a0
	}
	cp = cn
	cq = co
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if fg != iH {
		goto a2
	}
	fh = 1
	if fg != 0 {
		cp = cp + fh
		cq = cq + fh
		goto a1
	}
	aj = 1
q:
	if aj != 0 {
		goto a3
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cm)))
	if fi != 0 {
		cm = fi
		goto aX
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	fm = 0
	m.StepsLeft = b - 1
	iI = Fn5382(m, f, d, 502, 2, fj, fk, fl, fm, 9041144, e)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	r = fm
	s = g
d:
	m.G0 = e + 112
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = iK & r
	B = s
n:
	fn = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if fn == 0 {
		ak = B
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[iL].(func(*base.Module, int32))(m, fn)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	ak = B
	goto k
ab:
	cy = 48
	goto E
i:
	d = 0
	goto f
ac:
	if l6 == 0 {
		goto i
	}
	an = l6
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	fC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fD = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fD].(func(*base.Module, int32))(m, fC)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fF].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if cz != 0 {
		an = cz
		goto a4
	}
	d = 0
	goto f
ad:
	if l6 == 0 {
		goto i
	}
	ao = l6
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	fH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fI = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fI].(func(*base.Module, int32))(m, fH)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fK].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if cA != 0 {
		ao = cA
		goto a5
	}
	d = 0
	goto f
ae:
	if l6 == 0 {
		goto i
	}
	ap = l6
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	fM = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fN = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fN].(func(*base.Module, int32))(m, fM)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[fP].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if cB != 0 {
		ap = cB
		goto a6
	}
	d = 0
	goto f
af:
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+80))
	y = fR
	goto ag
ah:
	E = l5
	goto m
ai:
	E = l5
	goto m
aj:
	E = l5
	goto m
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	D = fT & 4
	goto al
a7:
	P = base.B2i32(cI == 0)
	goto l
ao:
	au = 0
	if l5 == au {
		k = au
		goto b
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if fZ == 0 {
		k = au
		goto b
	}
	m.StepsLeft = b - 1
	cM = Fn6119(m, l5, -1, D|2)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		k = au
		goto b
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	P = base.B2i32(f0 == 0)
	goto l
ap:
	N = 0
	if l5 == N {
		k = N
		goto b
	}
	O = l5
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cF = fX - 9
	cG = 0
	if base.B2i32(23 < uint32(cF))|base.B2i32(int32(1)<<(uint(cF)%32)&8388627 == cG) == cG {
		goto a9
	}
	cH = D | 2
	m.StepsLeft = b - 1
	bc = Fn6119(m, O, -1, cH)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bc == 0)|base.B2i32(bc == O) != 0 {
		k = N
		goto b
	}
	bd = bc
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cI != 32 {
		goto a7
	}
	at = bd
	cJ = 32
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = cJ & 255
	if cK != 32 {
		goto bc
	}
	cL = at + 1
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	at = cL
	cJ = fY
	goto bb
am:
	as = 0
	if l5 == as {
		k = as
		goto b
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if fV == 0 {
		k = as
		goto b
	}
	m.StepsLeft = b - 1
	cE = Fn6119(m, l5, -1, D)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		k = as
		goto b
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	P = base.B2i32(fW == 0)
	goto l
an:
	L = 0
	if l5 == L {
		k = L
		goto b
	}
	m.StepsLeft = b - 1
	a9 = Fn6119(m, l5, -1, D)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(a9 == 0)|base.B2i32(a9 == l5) != 0 {
		k = L
		goto b
	}
	ba = a9
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cC != 32 {
		P = base.B2i32(cC == 0)
		goto l
	}
	cD = ba
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = cD + 1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fU == 32 {
		cD = ar
		goto be
	}
	m.StepsLeft = b - 1
	bb = Fn6119(m, ar, -1, D)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		k = L
		goto b
	}
	if bb != ar {
		ba = bb
		goto bd
	}
	k = L
	goto b
a9:
	O = O + 1
	goto a8
bc:
	if cK == 0 {
		k = 1
		goto b
	}
	m.StepsLeft = b - 1
	be = Fn6119(m, at, -1, cH)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		k = N
		goto b
	}
	if at != be {
		bd = be
		goto ba
	}
	k = N
	goto b
aq:
	E = l5
	goto m
h:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if cR == 0 {
		goto bf
	}
	cT = cR
bg:
	gh = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	c = m.T0[gh].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if c == 0 {
		goto bh
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16
	gj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gj
	if y != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	gp = Fn5078(m, n)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gp
	m.StepsLeft = b - 1
	gr = Fn5078(m, l1)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	bh = gr
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bh
	gt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = 0
	if base.B2i32(gt == cU)|base.B2i32(bh == cU) != 0 {
		t = c
		u = l6
		goto e
	}
	if K != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l4
	if E == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cV = Fn5078(m, E)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cV
	if cV != 0 {
		goto K
	}
	t = c
	u = 0
e:
	if f != 0 {
		goto bm
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn5536(m, aK, aK, aK, 23, aK)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
L:
	if u == 0 {
		T = t
		goto r
	}
	aL = u
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aL)))
	hv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hw = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32))(m, hv)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[hy].(func(*base.Module, int32))(m, aL)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if dK != 0 {
		aL = dK
		goto bn
	}
	T = t
r:
	m.StepsLeft = b - 1
	Fn5392(m, T)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto i
bf:
	cS = 0
	m.StepsLeft = b - 1
	bg = Fn5153(m, cS, y)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bg
	if bg == 0 {
		t = cS
		u = l6
		goto e
	}
	cT = bg
	goto bg
bh:
	t = 0
	u = l6
	goto e
bi:
	m.StepsLeft = b - 1
	gk = Fn5558(m, y, n, -1)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gk
	m.StepsLeft = b - 1
	gm = Fn5558(m, y, l1, -1)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	bh = gm
	goto bj
bk:
	if y != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	gw = Fn5078(m, K)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bi = gw
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bi
	if bi == 0 {
		t = c
		u = l6
		goto e
	}
	goto bl
bo:
	m.StepsLeft = b - 1
	gu = Fn5558(m, y, K, -1)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	bi = gu
	goto bp
K:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if cX == cW {
		goto bq
	}
	F = cX
br:
	c1 = 0
	m.StepsLeft = b - 1
	z = Fn5437(m, l1, i+28)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if z == 0 {
		o = c1
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+28))
	az = 0
	gC = m.G0
	aA = gC - 16
	m.G0 = aA
	if base.B2i32(F == az)|base.B2i32(z == az) != 0 {
		S = az
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gD == 0 {
		S = az
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c3 = base.I32_rotl(c2, int32(15))
	c4 = c2 ^ 15104
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c5 != 0 {
		goto bs
	}
	db = c3
	dc = c4
bt:
	aB = dc * 9
	bm = base.I32_rotl(db+aB, int32(7)) * 5
	if ay == 0 {
		bp = bm
		bq = aB
		goto M
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dd == 0 {
		bp = bm
		bq = aB
		goto M
	}
	de = dd
	df = bm
	dg = aB
	bn = ay + 1
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = (dg + de&255) * 9
	dh = base.I32_rotl(bo+df, int32(7)) * 5
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if di != 0 {
		de = di
		df = dh
		dg = bo
		bn = bn + 1
		goto bu
	}
	bp = dh
	bq = bo
M:
	br = 0
	dj = bq * 9
	dk = 5
	bs = base.I32_rotl(bp+dj, int32(7)) * dk
	bt = bs ^ dj + base.I32_rotl(bs, int32(14))
	bu = bt ^ bs + base.I32_rotl(bt, int32(26))
	dl = bu ^ bt + base.I32_rotl(bu, dk)
	m.StepsLeft = b - 1
	gE = Fn5159(m, F, z, ay, br, dl^bu+base.I32_rotl(dl, int32(24)), aA+12)
	a = m.M
	b = m.StepsLeft
	gF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if gF == br {
		S = br
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gE)+16))
	S = gG
x:
	m.G0 = aA + 16
	if S == 0 {
		goto bv
	}
	aC = S
bw:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if dp != 0 {
		goto bx
	}
by:
	bv = 0
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	dq = Fn5157(m, cT, gP, gQ, gR, c, bv, bv)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if dq <= 0 {
		goto bz
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = 8491487
	if bx == dr {
		goto bA
	}
	if bx == 0 {
		goto bB
	}
	by = bx
	bz = dr
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if ds != gW {
		goto bD
	}
	dt = 1
	if ds != 0 {
		by = by + dt
		bz = bz + dt
		goto bC
	}
	aD = 1
y:
	if aD == 0 {
		goto bE
	}
N:
	g2 = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g2
	*(*int32)(unsafe.Add(a, uint32(aC)+44)) = c
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bH == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	d = c
	goto f
j:
	if f != 0 {
		goto bH
	}
	aJ = 0
	m.StepsLeft = b - 1
	Fn5536(m, aJ, aJ, aJ, 23, aJ)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
O:
	dF = 0
	ha = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hb = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[hb].(func(*base.Module, int32))(m, ha)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if o == 0 {
		t = c
		u = dF
		goto e
	}
	m.StepsLeft = b - 1
	Fn5486(m, o)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(o)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(o)+40))
	m.StepsLeft = b - 1
	Fn5384(m, he, hf)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dG != 0 {
		goto bI
	}
bJ:
	dH = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if dH != 0 {
		goto bK
	}
bL:
	dI = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if dI != 0 {
		goto bM
	}
bN:
	hm = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[hm].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	t = c
	u = dF
	goto e
bq:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if cZ != 0 {
		goto bO
	}
	c0 = 0
bP:
	m.StepsLeft = b - 1
	bj = Fn5153(m, cY, c0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = bj
	if bj == 0 {
		o = cY
		goto j
	}
	F = bj
	goto br
bO:
	gz = *(*int32)(unsafe.Add(a, uint32(cZ)+80))
	c0 = gz
	goto bP
bs:
	c6 = c5
	c7 = c3
	c8 = c4
	bk = z + 1
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = (c8 + c6&255) * 9
	c9 = base.I32_rotl(bl+c7, int32(7)) * 5
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if da != 0 {
		c6 = da
		c7 = c9
		c8 = bl
		bk = bk + 1
		goto bQ
	}
	db = c9
	dc = bl
	goto bt
bv:
	gH = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	j = m.T0[gH].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if j == 0 {
		o = c1
		goto j
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 15
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = gJ
	m.StepsLeft = b - 1
	dm = Fn5078(m, z)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dm
	if dm == 0 {
		goto bR
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = dn
	do = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = do
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = do
	m.StepsLeft = b - 1
	gL = Fn5160(m, F, z, dn, j)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	if gL <= 0 {
		o = j
		goto j
	}
	aC = j
	goto bw
bR:
	o = j
	goto j
bx:
	gN = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[gN].(func(*base.Module, int32))(m, dp)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto by
bz:
	if dq < 0 {
		t = c
		u = bv
		goto e
	}
	if f == 0 {
		T = c
		goto r
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if gT&4 == 0 {
		T = c
		goto r
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	m.StepsLeft = b - 1
	gU = Fn5382(m, f, h, 501, 1, n, l1, bw, bw, 9056954, i)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	T = c
	goto r
P:
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	G = gY
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dx = 8491487
	if bC == dx {
		goto bT
	}
	if bC == 0 {
		goto bU
	}
	bD = bC
	bE = dx
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dy != gZ {
		goto bW
	}
	dz = 1
	if dy != 0 {
		bD = bD + dz
		bE = bE + dz
		goto bV
	}
	aG = 1
z:
	if aG == 0 {
		goto bX
	}
bY:
	dD = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if dD != 0 {
		G = dD
		goto bS
	}
Q:
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g1
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = c
	goto bF
bA:
	aD = 1
	goto y
bB:
	aD = 0
	goto y
bD:
	aD = 0
	goto y
bE:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aE == 0 {
		goto P
	}
	du = 8491487
	if aE == du {
		goto bZ
	}
	if aE == 0 {
		goto b0
	}
	bA = aE
	bB = du
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dv != gX {
		goto b2
	}
	dw = 1
	if dv != 0 {
		bA = bA + dw
		bB = bB + dw
		goto b1
	}
	aF = 1
A:
	if aF == 0 {
		goto P
	}
	goto N
bZ:
	aF = 1
	goto A
b0:
	aF = 0
	goto A
b2:
	aF = 0
	goto A
bT:
	aG = 1
	goto z
bU:
	aG = 0
	goto z
bW:
	aG = 0
	goto z
bX:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aH == 0 {
		goto Q
	}
	dA = 8491487
	if aH == dA {
		goto b3
	}
	if aH == 0 {
		goto b4
	}
	bF = aH
	bG = dA
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dB != g0 {
		goto b6
	}
	dC = 1
	if dB != 0 {
		bF = bF + dC
		bG = bG + dC
		goto b5
	}
	aI = 1
B:
	if aI == 0 {
		goto Q
	}
	goto bY
b3:
	aI = 1
	goto B
b4:
	aI = 0
	goto B
b6:
	aI = 0
	goto B
bG:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	d = c
	goto f
bH:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if g3&2 != 0 {
		goto b7
	}
	dE = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5536(m, dE, g6, g7, 23, dE)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto O
b7:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6065(m, g4)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto O
bI:
	hh = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[hh].(func(*base.Module, int32))(m, dG)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto bJ
bK:
	hj = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[hj].(func(*base.Module, int32))(m, dH)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5127(m, dI)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto bN
bm:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if ho&2 != 0 {
		goto b8
	}
	dJ = 0
	hr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5536(m, dJ, hr, hs, 23, dJ)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto L
b8:
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6065(m, hp)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto L
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto at
au:
	hH = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if hH == 0 {
		r = H
		s = g
		goto d
	}
	goto av
aw:
	r = 1
	s = g
	goto d
ax:
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+92))
	I = hJ & 4
	goto ay
b9:
	X = base.B2i32(dS == 0)
	goto o
aB:
	aP = 0
	if p == aP {
		l = aP
		goto c
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if hP == 0 {
		l = aP
		goto c
	}
	m.StepsLeft = b - 1
	dW = Fn6119(m, p, -1, I|2)
	a = m.M
	b = m.StepsLeft
	if dW == 0 {
		l = aP
		goto c
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	X = base.B2i32(hQ == 0)
	goto o
aC:
	V = 0
	if p == V {
		l = V
		goto c
	}
	W = p
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	dP = hN - 9
	dQ = 0
	if base.B2i32(23 < uint32(dP))|base.B2i32(int32(1)<<(uint(dP)%32)&8388627 == dQ) == dQ {
		goto cb
	}
	dR = I | 2
	m.StepsLeft = b - 1
	bL = Fn6119(m, W, -1, dR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bL == 0)|base.B2i32(bL == W) != 0 {
		l = V
		goto c
	}
	bM = bL
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if dS != 32 {
		goto b9
	}
	aO = bM
	dT = 32
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = dT & 255
	if dU != 32 {
		goto ce
	}
	dV = aO + 1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	aO = dV
	dT = hO
	goto cd
az:
	aN = 0
	if p == aN {
		l = aN
		goto c
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if hL == 0 {
		l = aN
		goto c
	}
	m.StepsLeft = b - 1
	dO = Fn6119(m, p, -1, I)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		l = aN
		goto c
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	X = base.B2i32(hM == 0)
	goto o
aA:
	U = 0
	if p == U {
		l = U
		goto c
	}
	m.StepsLeft = b - 1
	bI = Fn6119(m, p, -1, I)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bI == 0)|base.B2i32(bI == p) != 0 {
		l = U
		goto c
	}
	bJ = bI
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dM != 32 {
		X = base.B2i32(dM == 0)
		goto o
	}
	dN = bJ
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = dN + 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hK == 32 {
		dN = aM
		goto cg
	}
	m.StepsLeft = b - 1
	bK = Fn6119(m, aM, -1, I)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		l = U
		goto c
	}
	if bK != aM {
		bJ = bK
		goto cf
	}
	l = U
	goto c
cb:
	W = W + 1
	goto ca
ce:
	if dU == 0 {
		l = 1
		goto c
	}
	m.StepsLeft = b - 1
	bN = Fn6119(m, aO, -1, dR)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		l = V
		goto c
	}
	if aO != bN {
		bM = bN
		goto cc
	}
	l = V
	goto c
aD:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dZ
	m.StepsLeft = b - 1
	hV = Fn5382(m, f, d, 512, 2, dZ, d0, Y, Y, 9060019, e - -64)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if hX != 2 {
		ai = Y
		goto G
	}
	bO = Y
	goto aE
aF:
	if f != 0 {
		goto ch
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn5536(m, aS, aS, aS, 23, aS)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	r = H
	s = g
	goto d
ch:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if h0&2 != 0 {
		goto ci
	}
	d1 = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5536(m, d1, h3, h4, 23, d1)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	r = H
	s = g
	goto d
ci:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6065(m, h1)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	r = H
	s = g
	goto d
v:
	eM = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if eM == 0 {
		ah = bO
		goto p
	}
	A = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(eM)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	is = m.G0
	a4 = is - 16
	m.G0 = a4
	if base.B2i32(a2 == A)|base.B2i32(w == A) != 0 {
		af = A
		goto C
	}
	it = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if it == 0 {
		af = A
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	eO = base.I32_rotl(eN, int32(15))
	eP = eN ^ 15104
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if eQ != 0 {
		goto cj
	}
	eW = eO
	eX = eP
ck:
	a5 = eX * 9
	cb = base.I32_rotl(eW+a5, int32(7)) * 5
	if a3 == 0 {
		ce = cb
		cf = a5
		goto R
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eY == 0 {
		ce = cb
		cf = a5
		goto R
	}
	eZ = eY
	e0 = cb
	e1 = a5
	cc = a3 + 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = (e1 + eZ&255) * 9
	e2 = base.I32_rotl(cd+e0, int32(7)) * 5
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if e3 != 0 {
		eZ = e3
		e0 = e2
		e1 = cd
		cc = cc + 1
		goto cl
	}
	ce = e2
	cf = cd
R:
	cg = 0
	e4 = cf * 9
	e5 = 5
	ch = base.I32_rotl(ce+e4, int32(7)) * e5
	ci = ch ^ e4 + base.I32_rotl(ch, int32(14))
	cj = ci ^ ch + base.I32_rotl(ci, int32(26))
	e6 = cj ^ ci + base.I32_rotl(cj, e5)
	m.StepsLeft = b - 1
	iu = Fn5159(m, a2, w, a3, cg, e6^cj+base.I32_rotl(e6, int32(24)), a4+12)
	a = m.M
	b = m.StepsLeft
	iv = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if iv == cg {
		af = cg
		goto C
	}
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+16))
	af = iw
C:
	m.G0 = a4 + 16
	if af == 0 {
		cl = A
		goto D
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(af)+44))
	if e7 == 0 {
		cl = A
		goto D
	}
	e8 = A
	ck = e7
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	ag = e8 + base.B2i32(ix == 2)
	e9 = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	if e9 != 0 {
		e8 = ag
		ck = e9
		goto cm
	}
	if uint32(ag) < 2 {
		cl = ag
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = fb
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = fa
	fc = 0
	m.StepsLeft = b - 1
	iy = Fn5382(m, f, d, 514, 2, fa, fb, fc, ag, 9048198, e+32)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ah = fc
	goto p
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto v
aH:
	d7 = d6
	d8 = d4
	d9 = d5
	bP = w + 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = (d9 + d7&255) * 9
	ea = base.I32_rotl(bQ+d8, int32(7)) * 5
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if eb != 0 {
		d7 = eb
		d8 = ea
		d9 = bQ
		bP = bP + 1
		goto cn
	}
	ec = ea
	ed = bQ
	goto aI
aK:
	en = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if en == 0 {
		goto co
	}
	b0 = en
	ep = 0
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	b1 = ep + base.B2i32(ic == 2)
	eq = *(*int32)(unsafe.Add(a, uint32(b0)+36))
	if eq != 0 {
		b0 = eq
		ep = b1
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = b1
	ae = b1
	goto J
co:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = eo
	ae = eo
	goto J
aL:
	ey = ac
	goto aP
aN:
	aY = ex
	goto aO
aR:
	if ad == 0 {
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(b3 == 0)|base.B2i32(b3 != eB) != 0 {
		b7 = b3
		b8 = eB
		goto S
	}
	eC = 1
	b4 = b2 + eC
	b5 = ad + eC
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if a0 == 0 {
		b7 = a0
		b8 = b6
		goto S
	}
	eD = 1
	if a0 == b6 {
		b4 = b4 + eD
		b5 = b5 + eD
		goto cq
	}
	b7 = a0
	b8 = b6
S:
	if b7-b8 != 0 {
		goto g
	}
	goto aS
aT:
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	eH = in
	goto aU
D:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if iA+cl < 2 {
		ah = bO
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fe
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fd
	m.StepsLeft = b - 1
	iB = Fn5382(m, f, d, 514, 2, fd, fe, a6, a6, 9048266, e+16)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ah = a6
	goto p
cj:
	eR = eQ
	eS = eO
	eT = eP
	b9 = w + 1
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = (eT + eR&255) * 9
	eU = base.I32_rotl(ca+eS, int32(7)) * 5
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eV != 0 {
		eR = eV
		eS = eU
		eT = ca
		b9 = b9 + 1
		goto cr
	}
	eW = eU
	eX = ca
	goto ck
aV:
	r = ai
	s = g
	goto d
aW:
	r = ai
	s = g
	goto d
aY:
	aj = 1
	goto q
aZ:
	aj = 0
	goto q
a0:
	aj = 0
	goto q
a2:
	aj = 0
	goto q
a3:
	r = ai
	s = g
	goto d
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cq, c, C, a8, at, a9, cr, au, ba, D, cs, bb, ct, cu, cv int32
	var bc, cw, bd, cx, E, cy, be, cz, cA, e, cB, f, cC, U, cD, cE int32
	var bf, bg, av, bh, cF, aw, ax, ay, bi, cG, bj, F, V, cH, cI, v int32
	var az, aA, aB, bk, cJ, bl, G, W, cK, cL, bm, bn, cM, aC, bo, H int32
	var cN, cO, cP, cQ, bp, i, X, aD, aE, bq, cR, br, I, cS, cT, aF int32
	var cU, cV, cW, bs, bt, cX, aG, bu, Y, cY, cZ, c0, bv, aH, c1, c2 int32
	var J, K, r, j, Z, bw, g, c3, bx, c4, by, c5, c6, bz, c7, aa int32
	var c8, aI, c9, bA, da, ab, bB, bC, db, dc, dd, bD, de, bE, df, ac int32
	var dg, bF, dh, di, dj, dk, ad, dl, ae, dm, bG, dn, do, bH, bI, dp int32
	var dq, dr, ds, dt, bJ, af, w, bK, ag, du, bL, p, L, k, dv, dw int32
	var bM, dx, bN, aJ, dy, dz, dA, bO, N, aK, bP, x, aL, bQ, aM, bR int32
	var dB, dC, dD, aN, bS, aO, aP, bT, dE, bU, ah, dF, aQ, bV, aR, aS int32
	var bW, dG, bX, ai, dH, dI, bY, dJ, bZ, dK, aj, dL, b0, dM, dN, aT int32
	var dO, dP, dQ, dR, dS, dT, s, dU, t, dV, dW, dX, dY, aU, dZ, d0 int32
	var b1, O, d1, d2, d3, d4, d, d5, ak, d6, d7, al, d8, am, d9, ea int32
	var an, eb, ao, ec, aV, b2, ed, ee, ef, eg, eh, aW, ei, ej, b3, P int32
	var ek, el, em, aX, en, y, eo, ep, eq, er, es, b4, b5, b6, et, b7 int32
	var ap, eu, b8, b9, ev, ew, aY, ex, ca, cb, ey, ez, eA, eB, eC, eD int32
	var aZ, eE, eF, cc, Q, eG, eH, eI, a0, eJ, eK, cd, ce, a1, eL, l int32
	var R, cf, eM, cg, a2, eN, eO, a3, eP, eQ, ch, a4, eR, q, S, ci int32
	var eS, cj, a5, eT, eU, a6, eV, eW, ck, a7, n, eX, aq, eY, ar, eZ int32
	var e0, cl, e1, z, e2, A, T, h, e3, e4, cm, e5, cn, e6, as, e7 int32
	var co, e8, e9, fa, fb, o int32
	var cp, B int64
	u = 0
	cq = m.G0
	c = cq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l9))) = u
	switch l1 - 1 {
	case 0:
		goto N
	case 1:
		C = 3050
		goto l
	case 2:
		goto O
	default:
		r = l2
		j = u
		Z = u
	}
r:
	if l3 != 0 {
		goto P
	}
	if r|l4 != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ae = 0
	m.StepsLeft = b - 1
	Fn5891(m, l0, ae, 1758, 2, ae, ae, ae, 9068688, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	o = -1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
h:
	if l3 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5454(m, w)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
s:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = fb
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	cm = Fn5092(m, e4, 8446497)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cm
	m.StepsLeft = b - 1
	cn = Fn5092(m, cm, 9071009)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
	as = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, 1759, l6, as, cn, af, as, as, as)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co == 0 {
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, co)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l9))) = h
	o = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	h = A
	goto b
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if at == 0 {
		J = l2
		K = u
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if a9 <= 0 {
		J = l2
		K = u
		goto f
	}
	if l2 == 0 {
		e = u
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	au = cr
	ba = a9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cs == l2 {
		goto T
	}
	bb = ba - 1
	if bb != 0 {
		au = au + 4
		ba = bb
		goto S
	}
	e = 0
t:
	cB = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	f = m.T0[cB].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(f))) = cp
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if bg == 0 {
		goto V
	}
	av = bg
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if bh != 0 {
		av = bh
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = f
X:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	if l1 == 1 {
		goto Y
	}
	if e == 0 {
		J = l2
		K = f
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cI == 0 {
		aF = l2
		goto u
	}
	if l2 != 0 {
		goto Z
	}
	v = 8551121
aa:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == az {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	if az == 0 {
		goto ad
	}
	aA = v
	aB = az
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bk != cJ {
		goto af
	}
	bl = 1
	if bk != 0 {
		aA = aA + bl
		aB = aB + bl
		goto ae
	}
	G = 1
i:
	if G != 0 {
		aF = v
		goto u
	}
	W = 0
	m.StepsLeft = b - 1
	Fn5874(m, l0, C, l6, W, 8761671, v, W, W, W)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	h = e
	goto b
N:
	C = 3082
	goto l
O:
	C = 3081
	goto l
f:
	r = J
	j = 0
	Z = K
	goto r
T:
	ct = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if ct != D {
		e = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bc = Fn5092(m, cv, 8660648)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	m.StepsLeft = b - 1
	bd = Fn5092(m, bc, 9071009)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	E = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, C, l6, E, bd, E, E, E, E)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if be == 0 {
		h = D
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cz].(func(*base.Module, int32))(m, be)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		h = D
		goto b
	}
a:
	m.StepsLeft = b
	return 0
U:
	U = 0
	m.StepsLeft = b - 1
	Fn5536(m, U, U, U, 16, U)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	o = -1
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = f
	goto X
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if c1 == 0 {
		r = l2
		j = i
		Z = f
		goto r
	}
	m.StepsLeft = b - 1
	Fn5872(m, l0, 8802610, 8457298)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	o = -1
	goto d
u:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cU != 0 {
		A = e
		T = f
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cV == l7 {
		A = e
		T = f
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if 0 < bt {
		goto ah
	}
ai:
	aH = 0
aj:
	if aH == 0 {
		J = aF
		K = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	h = e
	goto b
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if 0 < bn {
		goto al
	}
am:
	i = 0
an:
	if i == 0 {
		J = l2
		K = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X == 0 {
		goto ag
	}
	if l2 == X {
		goto ao
	}
	if l2 == 0 {
		goto ap
	}
	if X == 0 {
		goto aq
	}
	aD = l2
	aE = X
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bq != cR {
		goto as
	}
	br = 1
	if bq != 0 {
		aD = aD + br
		aE = aE + br
		goto ar
	}
	I = 1
j:
	if I != 0 {
		h = i
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	Fn5890(m, l0, 3083, l6, 9006562, l2, l8, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	h = i
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l8
	if l2 == 0 {
		h = e
		goto b
	}
	if e == 0 {
		goto ak
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cF != 0 {
		A = e
		T = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l2 == aw {
		goto at
	}
	if l2 == 0 {
		goto au
	}
	if aw == 0 {
		goto av
	}
	ax = l2
	ay = aw
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bi != cG {
		goto ax
	}
	bj = 1
	if bi != 0 {
		ax = ax + bj
		ay = ay + bj
		goto aw
	}
	F = 1
k:
	if F != 0 {
		A = e
		T = f
		goto e
	}
	V = 0
	m.StepsLeft = b - 1
	Fn5874(m, l0, C, l6, V, 8775844, l2, V, V, V)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	h = e
	goto b
at:
	F = 1
	goto k
au:
	F = 0
	goto k
av:
	F = 0
	goto k
ax:
	F = 0
	goto k
Z:
	v = l2
	goto aa
ab:
	G = 1
	goto i
ac:
	G = 0
	goto i
ad:
	G = 0
	goto i
af:
	G = 0
	goto i
al:
	cM = *(*int32)(unsafe.Add(a, uint32(bm)))
	aC = cM
	bo = bn
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(aC)))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if cN == 0 {
		goto az
	}
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cP != l8 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if cQ != 0 {
		i = H
		goto an
	}
v:
	bp = bo - 1
	if bp != 0 {
		aC = aC + 4
		bo = bp
		goto ay
	}
	goto am
az:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cO != 0 {
		goto v
	}
	goto aA
ao:
	I = 1
	goto j
ap:
	I = 0
	goto j
aq:
	I = 0
	goto j
as:
	I = 0
	goto j
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	aG = cX
	bu = bt
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aG)))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cY != 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if cZ != aF {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if c0 == l7 {
		aH = Y
		goto aj
	}
w:
	bv = bu - 1
	if bv != 0 {
		aG = aG + 4
		bu = bv
		goto aB
	}
	goto ai
m:
	if uint32(l1) <= 1 {
		goto aC
	}
aD:
	if Z == 0 {
		h = z
		goto b
	}
	A = z
	T = Z
	goto e
g:
	cl = -1
	if l3 != 0 {
		o = cl
		goto d
	}
	m.StepsLeft = b - 1
	Fn5454(m, w)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	o = cl
	goto d
c:
	m.StepsLeft = b - 1
	Fn5863(m, d)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	z = j
	goto m
x:
	if w == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bK == 0 {
		goto y
	}
	ag = bK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if du == 1 {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if bL != 0 {
		ag = bL
		goto aF
	}
y:
	p = 0
aH:
	if p == 0 {
		goto R
	}
	L = 0
	k = p
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto aI
	}
aJ:
	bM = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch dx - 1 {
	case 0, 3:
		N = bM
		goto n
	default:
		x = k
	case 2:
		goto aK
	}
A:
	aL = k
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if bQ != 0 {
		L = x
		k = bQ
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if p != aM {
		goto aM
	}
	bR = 0
aN:
	if bR != 0 {
		aL = aM
		goto aL
	}
	if x != 0 {
		goto aO
	}
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dD == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = 8817675
	if aN == bS {
		goto aQ
	}
	if aN == 0 {
		goto aR
	}
	aO = aN
	aP = bS
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bT != dE {
		goto aT
	}
	bU = 1
	if bT != 0 {
		aO = aO + bU
		aP = aP + bU
		goto aS
	}
	ah = 1
o:
	if ah == 0 {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	bV = 8817704
	if aQ == bV {
		goto aU
	}
	if aQ == 0 {
		goto aV
	}
	aR = aQ
	aS = bV
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bW != dG {
		goto aX
	}
	bX = 1
	if bW != 0 {
		aR = aR + bX
		aS = aS + bX
		goto aW
	}
	ai = 1
p:
	if ai != 0 {
		goto aY
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bY = Fn5092(m, dI, 8443516)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	m.StepsLeft = b - 1
	bZ = Fn5092(m, bY, 9071009)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	aj = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, 1772, l6, aj, bZ, af, aj, aj, aj)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 == 0 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto h
C:
	af = bJ
	w = l3
	goto x
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ds = Fn5558(m, dr, bw, -1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bJ = ds
	goto C
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if bw != 0 {
		goto aZ
	}
	bJ = 8551121
	goto C
a0:
	m.StepsLeft = b - 1
	Fn6096(m, g)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if j != 0 {
		goto aE
	}
	h = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn6096(m, g)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	af = bH
	w = bI
	goto x
a1:
	bG = 8551121
	m.StepsLeft = b - 1
	dn = Fn5078(m, bG)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+72)) = dn
	bH = bG
	bI = aI
	goto D
Q:
	m.StepsLeft = b - 1
	g = Fn6097(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if g != 0 {
		goto a2
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn5536(m, ad, ad, ad, 16, ad)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	o = -1
	goto d
a2:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bx != 0 {
		goto a3
	}
a4:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if by != 0 {
		goto a5
	}
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c6 == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+296))
	if bz == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5553(m, bz)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = aa
	if aa == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8 + 1
q:
	if r == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	bA = Fn6181(m, g, r, 2)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if bA != 0 {
		bH = r
		bI = bA
		goto D
	}
	ab = r
E:
	bB = *(*int32)(unsafe.Add(a, _consts[37]))
	if bB != 0 {
		goto a8
	}
	bC = 0
a9:
	if bB != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, c+12, l0, l6)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bD = Fn5092(m, dd, 9007837)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	m.StepsLeft = b - 1
	bE = Fn5092(m, bD, 9071009)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	ac = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, 3067, l6, ac, bE, ab, ac, ac, ac)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bF != 0 {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	Fn6096(m, g)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = dk
	goto d
a3:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto be
	}
bf:
	goto a4
be:
	*(*int32)(unsafe.Add(a, uint32(g)+500)) = c4
	*(*int32)(unsafe.Add(a, uint32(g)+496)) = bx
	goto bf
a5:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if g != 0 {
		goto bg
	}
bh:
	goto a6
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+508)) = c5
	*(*int32)(unsafe.Add(a, uint32(g)+504)) = by
	goto bh
a7:
	if l4 == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	aI = Fn6182(m, g, l4, l5, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if aI != 0 {
		goto a1
	}
	ab = 8551121
	goto E
bi:
	ab = 0
	goto E
a8:
	bC = 57625440
	goto a9
ba:
	db = *(*int32)(unsafe.Add(a, uint32(bC)))
	if db == 8 {
		goto a0
	}
	goto bb
bc:
	dh = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, bF)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto bd
aG:
	p = ag
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5486(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5447(m, L)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aJ
n:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aK == 0 {
		goto bj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if base.B2i32(17 < uint32(bP))|base.B2i32(int32(1)<<(uint(bP)%32)&131168 == 0) != 0 {
		L = N
		k = aK
		goto z
	}
	x = N
	goto A
aK:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if bN == 0 {
		goto bk
	}
	aJ = bN
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	switch dy {
	case 0:
	default:
		N = bM
		goto n
	case 9, 10, 13, 32:
		goto bm
	}
bk:
	m.StepsLeft = b - 1
	dz = Fn5507(m, k)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 1 {
		goto bn
	}
	bO = 0
bo:
	N = bO
	goto n
bm:
	aJ = aJ + 1
	goto bl
bn:
	bO = k
	goto bo
bj:
	x = N
	goto A
aM:
	bR = aM
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5486(m, x)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5447(m, x)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aP
aY:
	m.StepsLeft = b - 1
	aT = Fn5523(m, p, 8739549)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if aT == 0 {
		goto bp
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dQ = Fn5558(m, dP, aT, -1)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[dS].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	s = dQ
bq:
	if j == 0 {
		goto br
	}
	n = j
bs:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	if l3 == 0 {
		z = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 1
	z = n
	goto m
aQ:
	ah = 1
	goto o
aR:
	ah = 0
	goto o
aT:
	ah = 0
	goto o
aU:
	ai = 1
	goto p
aV:
	ai = 0
	goto p
aX:
	ai = 0
	goto p
bp:
	s = 0
	goto bq
F:
	ar = 0
	m.StepsLeft = b - 1
	Fn5536(m, ar, ar, ar, 16, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto g
G:
	aq = 0
	m.StepsLeft = b - 1
	Fn5536(m, aq, aq, aq, 16, aq)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto c
bt:
	m.StepsLeft = b - 1
	Fn5872(m, l0, 8676501, 8697085)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto c
br:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(dU)))
	if t == 0 {
		goto bu
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	d = m.T0[d4].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d == 0 {
		goto bv
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	d7 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	al = m.T0[d7].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if al == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	ea = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	an = m.T0[ea].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if an == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = an
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if b2 != 0 {
		goto by
	}
bz:
	if uint32(l1) < 2 {
		goto bA
	}
	m.StepsLeft = b - 1
	ee = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eg = Fn5092(m, ee, 8697762)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn5092(m, eg, 9071009)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ej - 1 {
	case 0:
		goto bB
	case 1:
		b3 = 1818
		goto H
	default:
	}
bC:
	if aW == 0 {
		goto c
	}
	el = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[el].(func(*base.Module, int32))(m, aW)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto c
bu:
	m.StepsLeft = b - 1
	dV = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dX = Fn5092(m, dV, 8530634)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn5092(m, dX, 9071009)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d0 - 1 {
	case 0:
		goto bD
	case 1:
		b1 = 1818
		goto I
	default:
	}
bE:
	if aU == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto g
I:
	O = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, b1, O, O, aU, 8676501, O, O, O)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto bE
bD:
	b1 = 3069
	goto I
bv:
	ak = 0
	m.StepsLeft = b - 1
	Fn5536(m, ak, ak, ak, 16, ak)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto g
bw:
	am = 0
	m.StepsLeft = b - 1
	Fn5536(m, am, am, am, 16, am)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto c
bx:
	ao = 0
	m.StepsLeft = b - 1
	Fn5536(m, ao, ao, ao, 16, ao)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	goto c
J:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ci < S {
		goto bF
	}
	if S <= 0 {
		goto bG
	}
	if 536870911 < uint32(S) {
		goto F
	}
	cj = 1
	a5 = int32(uint32(S+cj)>>(uint(cj)%32)) + S
bH:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	eU = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	a6 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, eT, a5<<2)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if a6 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	eW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ck = a6
	a7 = eW
bI:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(ck+a7<<2))) = d
	n = d
	goto bs
bJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 2 <= uint32(eJ) {
		goto bK
	}
	cd = a0
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if ce == 0 {
		goto bM
	}
	l = ce
bN:
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cf < R {
		goto bO
	}
	if R <= 0 {
		goto bP
	}
	if 536870911 < uint32(R) {
		goto G
	}
	cg = 1
	a2 = int32(uint32(R+cg)>>(uint(cg)%32)) + R
bQ:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	eO = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	a3 = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, eN, a2<<2)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if a3 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = a3
	a4 = eQ
bR:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(ch+a4<<2))) = d
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = s
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if b9 == 0 {
		goto bS
	}
	ca = b9
bT:
	if s != 0 {
		goto bU
	}
	cb = 9014450
bV:
	m.StepsLeft = b - 1
	ey = Fn5161(m, ca, cb, d)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	eA = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eC = Fn5092(m, eA, 8640087)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn5092(m, eC, 9071009)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eF - 1 {
	case 0:
		goto bW
	case 1:
		cc = 1818
		goto L
	default:
	}
bX:
	if aZ == 0 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32))(m, aZ)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t
	b8 = t
	goto K
bY:
	switch l1 {
	case 0:
		goto bt
	case 1:
		goto bZ
	default:
		goto bJ
	}
by:
	ed = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if 0 < ed {
		goto bY
	}
	goto bz
H:
	P = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, b3, P, P, aW, 8676501, P, P, P)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto bC
bB:
	b3 = 3069
	goto H
bZ:
	aX = 0
	en = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	y = m.T0[en].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if y == 0 {
		goto b0
	}
	b7 = 0
	base.MemoryFill(m, y, b7, int32(84))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = ap
	if ap == b7 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eu + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	if y != 0 {
		b8 = y
		goto K
	}
	goto c
b0:
	if l0 != 0 {
		goto b1
	}
	b4 = aX
	b5 = aX
	b6 = aX
b2:
	m.StepsLeft = b - 1
	Fn5536(m, b5, b4, b6, 16, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto M
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ep + 1
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = es
	b5 = er
	b6 = eq
	goto b2
bS:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	m.StepsLeft = b - 1
	aY = Fn5153(m, 5, ew)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = aY
	if aY == 0 {
		goto c
	}
	ca = aY
	goto bT
bU:
	cb = s
	goto bV
L:
	Q = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, cc, Q, Q, aZ, 8676501, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto bX
bW:
	cc = 3069
	goto L
bK:
	eK = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	cd = eK
	goto bL
bM:
	m.StepsLeft = b - 1
	a1 = Fn5892(m)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = a1
	if a1 == 0 {
		goto c
	}
	l = a1
	goto bN
bO:
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	ch = eM
	a4 = cf
	goto bR
bP:
	a2 = 20
	goto bQ
bF:
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	ck = eS
	a7 = ci
	goto bI
bG:
	a5 = 20
	goto bH
aC:
	e2 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = e2 + 1
	goto aD
}
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, dM, h7, h8, h9, dN, ia, ib, dO, dP, ic, id, dQ, ie, ig int32
	var ih, ii, be, ij, d, p, ik, r, il, x, im, O, in, t, io, ip int32
	var iq, ir, dR, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, dS, dT, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, dU, i3, dV, i4, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, ab, g, je, jf, jg, dW, bf, jh, ji int32
	var jj, dX, dY, jk, jl, jm, dZ, d0, jn, ac, d1, jo, jp, jq, d2, jr int32
	var js, jt, ju, jv, d3, jw, jx, d4, jy, jz, jA, jB, bg, d5, jC, ad int32
	var d6, jD, jE, jF, jG, bh, jH, jI, jJ, jK, B, jL, D, jM, A, jN int32
	var k, jO, s, jP, l, jQ, d7, jR, f, jS, jT, d8, P, bi, d9, jU int32
	var jV, jW, bj, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, ae, kn, ko int32
	var bk, bl, bm, kp, ea, kq, bn, ar, eb, ec, ed, bo, ee, ef, bp, bq int32
	var eg, eh, br, bs, ei, bt, bu, ej, bv, bw, ek, el, em, en, eo, ep int32
	var eq, er, kr, bx, es, et, by, eu, bz, bA, ev, bB, bC, ew, bD, bE int32
	var ex, ey, bF, ez, ks, kt, bG, eA, eB, ku, u, as, at, kv, kw, U int32
	var V, H, bH, bI, eC, eD, af, ag, eE, eF, bJ, eG, eH, bK, eI, eJ int32
	var eK, eL, eM, bL, kx, eN, eO, bM, eP, bN, eQ, eR, eS, eT, eU, au int32
	var eV, ky, av, eW, eX, bO, bP, aw, eY, eZ, kz, ax, e0, e1, kA, ay int32
	var e2, e3, e4, e5, ah, e6, kB, az, e7, bQ, bR, aA, e8, e9, kC, aB int32
	var fa, fb, kD, aC, fc, fd, fe, ai, bS, kE, kF, kG, kH, kI, ff, kJ int32
	var kK, kL, bT, kM, fg, fh, kN, kO, kP, kQ, fi, kR, kS, kT, kU, bU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, W, fj, lc, ld, le, lf, bV, bW, lg, lh, fk, fl, li, lj, lk int32
	var ll, bX, bY, lm, ln, fm, lo, lp, lq, lr, bZ, fn, ls, lt, aD, lu int32
	var lv, fo, lw, lx, fp, ly, lz, lA, lB, lC, lD, fq, lE, lF, fr, fs int32
	var b0, aE, lG, aF, ft, aG, fu, fv, lH, fw, lI, fx, fy, aH, b1, Q int32
	var lJ, lK, fz, lL, h, i, lM, fA, aI, fB, lN, fC, b2, lO, aJ, b3 int32
	var aK, b4, fD, b5, fE, lP, lQ, b6, b7, fF, b8, lR, lS, b9, lT, lU int32
	var fG, fH, aL, y, C, E, X, lV, lW, lX, lY, lZ, l5, fI, l6, l7 int32
	var l8, l9, ma, fJ, mb, mc, md, me, mf, mg, fK, fL, mh, fM, mi, mj int32
	var mk, ml, fN, mm, mn, mo, fO, mp, mq, mr, ms, mt, mu, fP, mv, mw int32
	var fQ, mx, my, mz, j, n, o, fR, mA, fS, ca, mB, aM, cb, aN, cc int32
	var fT, cd, fU, mC, mD, ce, cf, fV, cg, mE, mF, ch, mG, mH, fW, fX int32
	var mI, fY, ci, mJ, c, fZ, mK, N, mL, R, mM, K, mN, L, mO, q int32
	var mP, mQ, mR, cj, aj, mS, f0, mT, F, mU, mV, mW, mX, mY, mZ, m0 int32
	var ck, m1, m2, m3, f1, m4, m5, m6, S, m7, m8, m9, cl, cm, cn, na int32
	var f2, nb, co, aO, f3, f4, f5, cp, f6, f7, cq, cr, f8, f9, cs, ct int32
	var ga, cu, cv, gb, cw, cx, gc, gd, ge, gf, gg, gh, gi, gj, nc, cy int32
	var gk, gl, cz, gm, cA, cB, gn, cC, cD, gp, cE, cF, gq, gr, aP, gs int32
	var gt, nd, ne, ak, cG, gu, nf, ng, nh, cH, ni, nj, nk, nl, al, gv int32
	var nm, gw, cI, nn, aQ, cJ, aR, cK, gx, cL, gy, no, np, cM, cN, gz int32
	var cO, nq, nr, cP, ns, nt, gA, gB, cQ, cR, gC, nu, gD, cS, nv, aS int32
	var cT, aT, cU, gE, cV, gF, nw, nx, cW, cX, gG, cY, ny, nz, cZ, nA int32
	var nB, gH, gI, gJ, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, gK, nT, I, nU, v, nV, z, nW, nX, nY, nZ int32
	var gL, gM, n0, gN, c0, n1, aU, c1, aV, c2, gO, c3, gP, n2, n3, c4 int32
	var c5, gQ, c6, n4, n5, c7, n6, n7, gR, gS, n8, n9, oa, ob, gT, oc int32
	var od, oe, of, og, oh, gU, gV, oi, oj, am, ok, c8, ol, c9, om, da int32
	var on, gW, oo, op, oq, or, gX, os, ot, ou, gY, ov, ow, ox, oy, oz int32
	var oA, oB, oC, oD, oE, gZ, oF, oG, oH, oI, oJ, g0, oK, oL, oM, oN int32
	var oO, db, g1, g2, oP, w, aW, aX, oQ, oR, Y, Z, J, dc, dd, g3 int32
	var g4, an, ao, g5, g6, de, g7, g8, df, g9, ha, hb, hc, hd, dg, oS int32
	var he, hf, dh, hg, di, hh, hi, hj, hk, hl, aY, hm, oT, aZ, hn, ho int32
	var dj, dk, a0, hp, hq, oU, a1, hr, hs, oV, a2, ht, hu, hv, hw, ap int32
	var hx, oW, a3, hy, dl, dm, a4, hz, hA, oX, a5, hB, hC, oY, a6, hD int32
	var hE, hF, aq, dn, oZ, o0, hG, o1, o2, o3, T, hH, o4, hI, do, o5 int32
	var a7, dp, a8, dq, hJ, dr, hK, o6, o7, ds, dt, hL, du, o8, o9, dv int32
	var pa, pb, hM, hN, hO, pc, hP, dw, pd, a9, dx, ba, dy, hQ, dz, hR int32
	var pe, pf, dA, dB, hS, dC, pg, ph, dD, pi, pj, hT, hU, bb, pk, pl int32
	var pm, pn, po, pp, hV, pq, pr, ps, pt, pu, hW, pv, pw, px, py, pz int32
	var pA, hX, pB, pC, pD, pE, hY, pF, pG, pH, pI, G, hZ, pJ, h0, dE int32
	var pK, bc, dF, bd, dG, h1, dH, h2, pL, pM, dI, dJ, h3, dK, pN, pO int32
	var dL, pP, pQ, h4, h5, pR, h6, pS, pT int32
	_, _, _, _, _, _, _, _ = jc, lX, l7, mc, nQ, pm, pr, pw
	e = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if dM != 0 {
		goto r
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if h7&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8503069)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	dN = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 786689, dN, dN)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
r:
	ib = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ib == aa {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8503069)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dQ = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 101, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
s:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ig&1 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	pS = m.T0[dM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	m.StepsLeft = b
	return pS
as:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dO == 0 {
		goto s
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(dP == 0)|base.B2i32(dP == dO) != 0 {
		goto s
	}
	goto at
au:
	ih = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ih == 406 {
		goto av
	}
	if l4 != 0 {
		c = l4
		fZ = e
		goto t
	}
	m.StepsLeft = b - 1
	ci = Fn6445(m)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if ci != 0 {
		c = ci
		fZ = ci
		goto t
	}
	h6 = 0
aw:
	m.StepsLeft = b
	return h6
av:
	if l4 != 0 {
		d = l4
		p = e
		goto u
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	be = Fn6444(m, ii)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if be != 0 {
		d = be
		p = be
		goto u
	}
	fY = 0
ax:
	m.StepsLeft = b
	return fY
u:
	m.StepsLeft = b - 1
	Fn6449(m, d)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if t == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iq = Fn6482(m, O, l2, ip, d)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	is = *(*int32)(unsafe.Add(a, uint32(dR)+148))
	if is == 0 {
		goto ay
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iB = Fn6489(m, x, l2, iA, d)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iE = Fn6488(m, r, x, l2, iD, d)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE == 0 {
		j = d
		n = p
		o = e
		goto c
	}
az:
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if iG != 0 {
		goto aA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+148))
	if dT != 0 {
		goto aB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	iX = *(*int32)(unsafe.Add(a, uint32(dS)+128))
	m.StepsLeft = b - 1
	iY = m.T0[iX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, x, iW, O, d)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if iY == 0 {
		j = d
		n = p
		o = e
		goto c
	}
aC:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	i1 = Fn6485(m, r, r, x, i0)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 == 0 {
		j = d
		n = p
		o = e
		goto c
	}
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dV = *(*int32)(unsafe.Add(a, uint32(i3)+148))
	if dV != 0 {
		goto aE
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	ja = Fn6485(m, r, r, dU, i9)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja == 0 {
		j = d
		n = p
		o = e
		goto c
	}
aF:
	m.StepsLeft = b - 1
	jc = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	ab = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	je = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if je <= ab {
		goto aG
	}
	jf = *(*int32)(unsafe.Add(a, uint32(g)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	dW = jg & 1
aH:
	if dW != 0 {
		goto aI
	}
aJ:
	dY = 1
	jk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jk == dY {
		goto aK
	}
aL:
	dZ = 0
aM:
	if dZ != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8430425)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	d3 = 0
	m.StepsLeft = b - 1
	Fn11757(m, 3, 112, d3, d3)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	y = d
	C = p
	E = e
	X = 0
h:
	if X == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	mc = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if me <= 0 {
		goto aP
	}
	mf = *(*int32)(unsafe.Add(a, uint32(t)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	fK = mg & 1
aQ:
	fL = base.B2i32(l3 != 0)
	if fK != fL {
		goto aR
	}
aS:
	ms = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ms <= 0 {
		goto aT
	}
	mt = *(*int32)(unsafe.Add(a, uint32(t)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	fP = mu & 1
aU:
	if fP != fL {
		goto aV
	}
	m.StepsLeft = b - 1
	my = Fn8086(m, l0, l1, O, t, y)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	j = y
	n = C
	o = base.B2i32(my != 0)
c:
	if j != 0 {
		goto aW
	}
v:
	m.StepsLeft = b - 1
	Fn6448(m, n)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	fY = o
	goto ax
ay:
	it = *(*int32)(unsafe.Add(a, uint32(dR)+132))
	m.StepsLeft = b - 1
	iu = m.T0[it].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, l2, d)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if iu == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+128))
	m.StepsLeft = b - 1
	iy = m.T0[ix].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, x, l2, d)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if iy != 0 {
		goto az
	}
	j = d
	n = p
	o = e
	goto c
aA:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iI = Fn6490(m, x, O, iH)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iL = Fn6485(m, x, x, O, iK)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iO = Fn6487(m, r, r, x, iN)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO != 0 {
		goto aD
	}
	j = d
	n = p
	o = e
	goto c
aB:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	iR = m.T0[dT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, iQ, d)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	iU = Fn6488(m, x, x, O, iT, d)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU != 0 {
		goto aC
	}
	j = d
	n = p
	o = e
	goto c
aE:
	m.StepsLeft = b - 1
	i4 = m.T0[dV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, dU, d)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 == 0 {
		j = d
		n = p
		o = e
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	i7 = Fn6485(m, r, r, x, i6)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		goto aF
	}
	j = d
	n = p
	o = e
	goto c
i:
	y = d
	C = p
	E = e
	X = aL
	goto h
j:
	if d != 0 {
		goto aX
	}
w:
	aL = aI
	goto i
b:
	if t != h {
		goto aY
	}
aZ:
	fA = 0
	if i != 0 {
		aL = fA
		goto i
	}
	aI = fA
	goto j
x:
	h = ab
	i = 1
	goto b
a0:
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(jx == 0) == 0 {
		goto a1
	}
a2:
	if t == 0 {
		goto a3
	}
	ad = t
a4:
	d6 = 0
	jD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if jD != 1 {
		bh = d6
		goto y
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	if jF != 1 {
		bh = d6
		goto y
	}
	jG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = base.B2i32(jG == 0)
y:
	m.StepsLeft = b - 1
	jH = Fn6522(m, ad, bh)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if jH != 0 {
		y = d
		C = p
		E = e
		X = ad
		goto h
	}
	if t == ad {
		aL = ab
		goto i
	}
	m.StepsLeft = b - 1
	Fn6515(m, ad)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	y = d
	C = p
	E = e
	X = 0
	goto h
aG:
	dW = 0
	goto aH
aI:
	bf = 1
	jh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jh == bf {
		goto a5
	}
a6:
	dX = 0
a7:
	if dX == 0 {
		goto a0
	}
	goto aJ
a5:
	ji = *(*int32)(unsafe.Add(a, uint32(g)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	if jj == bf {
		dX = bf
		goto a7
	}
	goto a6
aK:
	jl = *(*int32)(unsafe.Add(a, uint32(g)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	if jm == 2 {
		dZ = dY
		goto aM
	}
	goto aL
aN:
	if t == 0 {
		goto a8
	}
	ac = t
a9:
	d1 = 0
	jo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if jo <= 0 {
		d2 = d1
		goto ba
	}
	jp = *(*int32)(unsafe.Add(a, uint32(r)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp+0)))
	d2 = int32(uint32(jq)>>(uint(d1)%32)) & 1
ba:
	m.StepsLeft = b - 1
	jr = Fn6522(m, ac, d2)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr != 0 {
		y = d
		C = p
		E = e
		X = ac
		goto h
	}
	if t == ac {
		aL = ab
		goto i
	}
	m.StepsLeft = b - 1
	Fn6515(m, ac)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	y = d
	C = p
	E = e
	X = 0
	goto h
a8:
	m.StepsLeft = b - 1
	d0 = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if d0 == 0 {
		goto x
	}
	ac = d0
	goto a9
bb:
	m.StepsLeft = b - 1
	Fn6449(m, d)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if l == 0 {
		aI = ab
		goto j
	}
	if t != 0 {
		f = t
		goto z
	}
	m.StepsLeft = b - 1
	d7 = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if d7 != 0 {
		f = d7
		goto z
	}
	h = 0
	i = e
	goto b
a1:
	d4 = 0
	jy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if jy != 1 {
		bg = d4
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(r)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	if jA != 1 {
		bg = d4
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = base.B2i32(jB == 0)
A:
	if bg == 0 {
		goto bb
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if d5 == 0 {
		goto x
	}
	ad = d5
	goto a4
z:
	m.StepsLeft = b - 1
	jS = Fn6482(m, B, r, g, d)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS == 0 {
		h = f
		i = e
		goto b
	}
	d8 = 0
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = d8 + 1
	bi = 0
	if P < bi {
		bj = bi
		goto B
	}
	d9 = int32(uint32(P) >> 5)
	jU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jU <= d9 {
		bj = bi
		goto B
	}
	jV = *(*int32)(unsafe.Add(a, uint32(g)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+d9<<2)))
	bj = int32(uint32(jW)>>(uint(P)%32)) & 1
B:
	if bj == 0 {
		d8 = P
		goto bc
	}
	switch P - 1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	m.StepsLeft = b - 1
	kl = Fn6518(m, A, g)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if kl == 0 {
		h = f
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	ae = 2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= 21 {
		goto bg
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = bl - 1
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if kp&4 != 0 {
		goto bh
	}
	if bl == 0 {
		goto bi
	}
	kr = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(kr+bm<<2)))
	es = 0
	et = 16
	by = int32(uint32(bx) >> (uint(et) % 32))
	if by != 0 {
		goto bj
	}
	eu = es
bk:
	if by != 0 {
		goto bl
	}
	bz = bx
bm:
	bA = int32(uint32(bz) >> 8)
	if bA != 0 {
		goto bn
	}
	ev = 0
bo:
	if bA != 0 {
		goto bp
	}
	bB = bz
bq:
	bC = int32(uint32(bB) >> 4)
	if bC != 0 {
		goto br
	}
	ew = 0
bs:
	if bC != 0 {
		goto bt
	}
	bD = bB
bu:
	bE = int32(uint32(bD) >> 2)
	if bE != 0 {
		goto bv
	}
	ex = 0
bw:
	if bE != 0 {
		goto bx
	}
	ey = bD
by:
	bF = bm<<5 | base.B2i32(bx != es) | eu | ev | ew | ex + base.B2i32(1 < uint32(ey))
C:
	ez = 0
	m.StepsLeft = b - 1
	ks = Fn6924(m, l, bF, ez, ez, d)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks == 0 {
		h = f
		i = e
		goto b
	}
	bG = 0
	if g != 0 {
		goto bz
	}
	eA = bG
bA:
	if eA == 0 {
		goto bB
	}
	ku = m.G0
	u = ku - 16
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if kv&4 == 0 {
		goto bC
	}
bD:
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U < V {
		goto bE
	}
	H = V
bF:
	if H <= 0 {
		au = bG
		goto bG
	}
	bH = at
	bI = as
	eC = H
	eD = bG
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bH)))
	ag = *(*int32)(unsafe.Add(a, uint32(bI)))
	eE = af ^ ag
	eF = 31
	bJ = (af - ag ^ ag | eE ^ af) >> (uint(eF) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bJ
	eG = -1
	eH = bJ ^ eG
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eH
	bK = (ag ^ (af ^ (ag - af) | eE)) >> (uint(eF) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	eI = bK ^ eG
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eI
	eJ = 1
	eK = eI&(bJ|eD&eH) | bK&eJ
	eL = 4
	eM = eC - eJ
	if eM != 0 {
		bH = bH + eL
		bI = bI + eL
		eC = eM
		eD = eK
		goto bH
	}
	au = eK
bG:
	if U <= V {
		ah = au
		goto D
	}
	eV = U - H
	if eV&1 != 0 {
		goto bI
	}
	bO = au
	bP = H
bJ:
	if eV == 1 {
		ah = bO
		goto D
	}
	aw = at + bP<<2
	eY = U - bP
	eZ = bO
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if kz != 0 {
		goto bL
	}
	ax = -1
bM:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	e0 = -1
	e1 = ax ^ e0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e1
	kA = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if kA != 0 {
		goto bN
	}
	ay = e0
bO:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	e2 = ay ^ -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e2
	e3 = 1
	e4 = e2&e3 | ay&(e1&e3|eZ&ax)
	e5 = eY - 2
	if e5 != 0 {
		aw = aw + 8
		eY = e5
		eZ = e4
		goto bK
	}
	ah = e4
D:
	if V <= U {
		ai = ah
		goto k
	}
	e6 = V - H
	if e6&1 != 0 {
		goto bP
	}
	bQ = H
	bR = ah
bQ:
	if e6 == 1 {
		ai = bR
		goto k
	}
	aA = as + bQ<<2
	e8 = V - bQ
	e9 = bR
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if kC != 0 {
		goto bS
	}
	aB = -1
bT:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aB
	fa = -1
	fb = aB ^ fa
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fb
	kD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if kD != 0 {
		goto bU
	}
	aC = fa
bV:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aC
	fc = aC ^ -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fc
	fd = fc | aC&(fb|e9&aB)
	fe = e8 - 2
	if fe != 0 {
		aA = aA + 8
		e8 = fe
		e9 = fd
		goto bR
	}
	ai = fd
k:
	bS = ai
E:
	if 0 <= bS {
		goto bW
	}
bX:
	kJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if base.B2i32(kJ == 0) == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	kK = Fn6522(m, l, ae)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if kK == 0 {
		h = f
		i = e
		goto b
	}
F:
	m.StepsLeft = b - 1
	bT = Fn6935(m, l, A, d)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if bT < -1 {
		h = f
		i = e
		goto b
	}
	fg = 113
	if bT != 1 {
		goto bY
	}
	fh = ae + 1
	if fh != 82 {
		ae = fh
		goto bf
	}
	Q = fg
g:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8430425)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	fz = 0
	m.StepsLeft = b - 1
	Fn11757(m, 3, Q, fz, fz)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	h = f
	i = e
	goto b
n:
	m.StepsLeft = b - 1
	lE = Fn6489(m, s, f, g, d)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE == 0 {
		h = f
		i = e
		goto b
	}
	if B != 0 {
		goto bZ
	}
	fr = 0
b0:
	if fr == 0 {
		goto b1
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b0 != 0 {
		goto b2
	}
	aE = 1
b3:
	lG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b0 != lG {
		aH = aE
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ft < aF {
		aH = aE
		goto o
	}
	if ft <= aF {
		goto b4
	}
b5:
	if b0 != 0 {
		goto b6
	}
	fy = -1
b7:
	aH = fy
o:
	b1 = aH
G:
	if b1 == 0 {
		aI = f
		goto j
	}
	Q = 111
	goto g
be:
	m.StepsLeft = b - 1
	j3 = Fn6490(m, k, B, g)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if j3 == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	j5 = Fn6475(m, A, g, 3)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 == 0 {
		h = f
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	m.StepsLeft = b - 1
	j7 = Fn6930(m, D, k, A, g, d)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if j7 == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	j9 = Fn6489(m, l, D, g, d)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if j9 == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	kb = Fn6488(m, k, k, l, g, d)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	kd = Fn6495(m, k, 1)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	kf = Fn6488(m, s, B, D, g, d)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	kh = Fn6488(m, s, s, k, g, d)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if kh == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	kj = Fn6518(m, f, s)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj == 0 {
		h = f
		i = e
		goto b
	}
	goto n
bd:
	m.StepsLeft = b - 1
	jX = Fn6475(m, A, g, 2)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX == 0 {
		h = f
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	m.StepsLeft = b - 1
	jZ = Fn6494(m, A, 1)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	j1 = Fn6930(m, f, B, A, g, d)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 0 {
		goto n
	}
	h = f
	i = e
	goto b
H:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fq
	aI = f
	goto j
I:
	Q = 112
	goto g
b8:
	m.StepsLeft = b - 1
	kN = Fn6475(m, A, A, P)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	kP = Fn6930(m, l, l, A, g, d)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == 0 {
		h = f
		i = e
		goto b
	}
	fi = 0
	kR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if kR != 1 {
		bU = fi
		goto J
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	if kT != 1 {
		bU = fi
		goto J
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = base.B2i32(kU == 0)
J:
	if bU != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	kV = Fn6472(m, k, A)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		h = f
		i = e
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if kX == 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	k3 = Fn6930(m, s, B, k, g, d)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 == 0 {
		h = f
		i = e
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if k5 == 0 {
		goto H
	}
ca:
	m.StepsLeft = b - 1
	k6 = Fn6489(m, D, s, g, d)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	k8 = Fn6488(m, D, D, B, g, d)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if k8 == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	la = Fn6488(m, s, s, B, g, d)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if la == 0 {
		h = f
		i = e
		goto b
	}
	W = P
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = 0
	lc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if lc != 1 {
		bV = fj
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(D)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	if le != 1 {
		bV = fj
		goto K
	}
	lf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bV = base.B2i32(lf == 0)
K:
	if bV == 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	ls = Fn6518(m, f, s)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls != 0 {
		goto n
	}
	h = f
	i = e
	goto b
bg:
	m.StepsLeft = b - 1
	kn = Fn6522(m, l, ae)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if kn != 0 {
		goto F
	}
	h = f
	i = e
	goto b
bh:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < ea {
		goto cd
	}
	eq = bk
ce:
	if bl != 0 {
		goto cf
	}
	er = 0
cg:
	bF = er
	goto C
cd:
	kq = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = kq
	ar = bm
	eb = bk
	ec = ea
	ed = bk
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		goto ci
	}
	bo = -1
cj:
	ee = 0
	ef = 16
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	bq = int32(uint32(bp) >> (uint(ef) % 32))
	if bq != 0 {
		goto ck
	}
	eg = ee
cl:
	eh = 0
	if bq != 0 {
		goto cm
	}
	br = bp
cn:
	bs = int32(uint32(br) >> 8)
	if bs != 0 {
		goto co
	}
	ei = eh
cp:
	if bs != 0 {
		goto cq
	}
	bt = br
cr:
	bu = int32(uint32(bt) >> 4)
	if bu != 0 {
		goto cs
	}
	ej = 0
ct:
	if bu != 0 {
		goto cu
	}
	bv = bt
cv:
	bw = int32(uint32(bv) >> 2)
	if bw != 0 {
		goto cw
	}
	ek = 0
cx:
	if bw != 0 {
		goto cy
	}
	el = bv
cz:
	if ar != 0 {
		goto cA
	}
	em = eg | base.B2i32(bp != eh) | ei | ej | ek + base.B2i32(1 < uint32(el))
cB:
	en = (bo^-1)&32 + eb + em
	eo = 1
	ep = ec - eo
	if ep != 0 {
		bn = bn + 4
		ar = ar - eo
		eb = en
		ec = ep
		ed = bo
		goto ch
	}
	eq = en
	goto ce
ci:
	bo = ed
	goto cj
ck:
	eg = ef
	goto cl
cm:
	br = bq
	goto cn
co:
	ei = 8
	goto cp
cq:
	bt = bs
	goto cr
cs:
	ej = 4
	goto ct
cu:
	bv = bu
	goto cv
cw:
	ek = 2
	goto cx
cy:
	el = bw
	goto cz
cA:
	em = ee
	goto cB
cf:
	er = eq
	goto cg
bi:
	bF = 0
	goto C
bj:
	eu = et
	goto bk
bl:
	bz = by
	goto bm
bn:
	ev = 8
	goto bo
bp:
	bB = bA
	goto bq
br:
	ew = 4
	goto bs
bt:
	bD = bC
	goto bu
bv:
	ex = 2
	goto bw
bx:
	ey = bE
	goto by
bz:
	eA = l
	goto bA
bB:
	eB = 0
	bS = base.B2i32(g == eB) - base.B2i32(l == eB)
	goto E
cC:
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eN = bL - kx
	if eN != 0 {
		ai = eN
		goto k
	}
	eO = bL<<2 - 4
	bM = eO + as
	eP = bL + 1
	bN = at + eO
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = eP - 1
	if eQ <= 0 {
		goto cE
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bM)))
	eS = *(*int32)(unsafe.Add(a, uint32(bN)))
	eT = 4
	if eS == eR {
		bM = bM - eT
		eP = eQ
		bN = bN - eT
		goto cD
	}
	if uint32(eR) < uint32(eS) {
		goto cF
	}
	eU = -1
cG:
	ai = eU
	goto k
bC:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if kw&4 == 0 {
		goto cC
	}
	goto bD
bE:
	H = U
	goto bF
cE:
	bS = 0
	goto E
cF:
	eU = 1
	goto cG
bI:
	ky = *(*int32)(unsafe.Add(a, uint32(at+H<<2)))
	if ky != 0 {
		goto cH
	}
	av = -1
cI:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = av
	eW = av ^ -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eW
	eX = 1
	bO = eW&eX | av&au
	bP = H + eX
	goto bJ
cH:
	av = 0
	goto cI
bL:
	ax = 0
	goto bM
bN:
	ay = 0
	goto bO
bP:
	kB = *(*int32)(unsafe.Add(a, uint32(as+H<<2)))
	if kB != 0 {
		goto cJ
	}
	az = -1
cK:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	e7 = az ^ -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e7
	bQ = H + 1
	bR = e7 | az&ah
	goto bQ
cJ:
	az = 0
	goto cK
bS:
	aB = 0
	goto bT
bU:
	aC = 0
	goto bV
bW:
	kE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if kE != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	kH = Fn6481(m, l, l, g)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ff = kH
cM:
	if ff == 0 {
		h = f
		i = e
		goto b
	}
	goto bX
cL:
	m.StepsLeft = b - 1
	kF = Fn6478(m, l, l, g)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	ff = kF
	goto cM
bY:
	switch bT + 1 {
	case 0:
		goto b8
	case 1:
		goto I
	default:
		Q = fg
		goto g
	}
b9:
	m.StepsLeft = b - 1
	kY = Fn6482(m, k, B, g, d)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if kY == 0 {
		h = f
		i = e
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if k0 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	k1 = Fn6522(m, s, 1)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 != 0 {
		goto ca
	}
	h = f
	i = e
	goto b
cN:
	h = f
	i = e
	goto b
L:
	m.StepsLeft = b - 1
	lu = Fn6518(m, k, l)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu == 0 {
		h = f
		i = e
		goto b
	}
	if 0 < W+(aD^-1) {
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	ly = Fn6488(m, l, k, k, g, d)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	lA = Fn6488(m, s, s, k, g, d)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA == 0 {
		h = f
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	lC = Fn6488(m, D, D, l, g, d)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC != 0 {
		W = aD
		goto cb
	}
	goto cN
cc:
	bW = 111
	if uint32(W) < 2 {
		Q = bW
		goto g
	}
	m.StepsLeft = b - 1
	lg = Fn6489(m, k, D, g, d)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg == 0 {
		h = f
		i = e
		goto b
	}
	fk = 1
	fl = 0
	li = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if li != fk {
		bX = fl
		goto M
	}
	lj = *(*int32)(unsafe.Add(a, uint32(k)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if lk != 1 {
		bX = fl
		goto M
	}
	ll = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bX = base.B2i32(ll == 0)
M:
	if bX != 0 {
		aD = fk
		goto L
	}
	if W == 2 {
		Q = bW
		goto g
	}
	bY = 2
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lm = Fn6488(m, k, k, k, g, d)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		h = f
		i = e
		goto b
	}
	fm = 0
	lo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if lo != 1 {
		bZ = fm
		goto N
	}
	lp = *(*int32)(unsafe.Add(a, uint32(k)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	if lq != 1 {
		bZ = fm
		goto N
	}
	lr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bZ = base.B2i32(lr == 0)
N:
	if bZ != 0 {
		aD = bY
		goto L
	}
	fn = bY + 1
	if W != fn {
		bY = fn
		goto cQ
	}
	Q = bW
	goto g
cO:
	fo = W - aD
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lw = Fn6489(m, k, k, g, d)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == 0 {
		h = f
		i = e
		goto b
	}
	fp = fo - 1
	if 2 <= fp {
		fo = fp
		goto cR
	}
	goto cP
bZ:
	fr = s
	goto b0
b1:
	if s != 0 {
		goto cS
	}
	fs = base.B2i32(B != 0)
cT:
	b1 = fs
	goto G
cS:
	fs = -1
	goto cT
b2:
	aE = -1
	goto b3
b4:
	aG = aF<<2 - 4
	fu = aF + 1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = fu - 1
	if fv <= 0 {
		goto cV
	}
	lH = *(*int32)(unsafe.Add(a, uint32(s)))
	fw = *(*int32)(unsafe.Add(a, uint32(lH+aG)))
	lI = *(*int32)(unsafe.Add(a, uint32(B)))
	fx = *(*int32)(unsafe.Add(a, uint32(lI+aG)))
	if uint32(fx) < uint32(fw) {
		aH = aE
		goto o
	}
	if uint32(fx) <= uint32(fw) {
		aG = aG - 4
		fu = fv
		goto cU
	}
	goto b5
cV:
	b1 = 0
	goto G
b6:
	fy = 1
	goto b7
aY:
	m.StepsLeft = b - 1
	Fn6513(m, h)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto aZ
aX:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if fB != 0 {
		goto cW
	}
	lN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fC = lN - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fC
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	lO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(lO+fC<<2)))
	if uint32(b2) <= uint32(aJ) {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = b2 - aJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b3 - aK
	b4 = 1
	fD = (b3 - b4) & 15
	if aK&b4 == 0 {
		b6 = aK
		b7 = fD
		goto P
	}
	b5 = 1
	fE = aK - b5
	if b3&15 != b5 {
		b6 = fE
		b7 = fD - b5
		goto P
	}
	lP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lQ
	b6 = fE
	b7 = 15
P:
	if b2 == aJ+b4 {
		goto O
	}
	fF = b6
	b8 = b7
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == 0 {
		goto cY
	}
	b9 = b8 - 1
cZ:
	if b9 != 0 {
		goto c0
	}
	lT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lU
	fG = 15
c1:
	fH = fF - 2
	if fH != 0 {
		fF = fH
		b8 = fG
		goto cX
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aJ
	goto w
cW:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fB - 1
	goto w
cY:
	lR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lS
	b9 = 15
	goto cZ
c0:
	fG = b9 - 1
	goto c1
aO:
	m.StepsLeft = b - 1
	lV = Fn11749(m)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 25165935 {
		goto c2
	}
	m.StepsLeft = b - 1
	l7 = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8502976)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	fJ = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 524291, fJ, fJ)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	j = y
	n = C
	o = E
	goto c
c2:
	m.StepsLeft = b - 1
	lX = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8502976)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	fI = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 110, fI, fI)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	j = y
	n = C
	o = E
	goto c
aP:
	fK = 0
	goto aQ
aR:
	mh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if mh == 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	mq = Fn6479(m, t, fM, t)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq == 0 {
		j = y
		n = C
		o = E
		goto c
	}
	goto aS
c3:
	m.StepsLeft = b - 1
	mi = Fn6935(m, O, fM, y)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	switch mi + 2 {
	case 0:
		j = y
		n = C
		o = E
		goto c
	default:
	case 3:
		goto c4
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8502976)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	fO = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 110, fO, fO)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	j = y
	n = C
	o = E
	goto c
c4:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8502976)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	fN = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 109, fN, fN)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	j = y
	n = C
	o = E
	goto c
aT:
	fP = 0
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8502976)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	fQ = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 786691, fQ, fQ)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	j = y
	n = C
	o = E
	goto c
aW:
	fR = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if fR != 0 {
		goto c5
	}
	mA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fS = mA - 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = fS
	ca = *(*int32)(unsafe.Add(a, uint32(j)+32))
	mB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(mB+fS<<2)))
	if uint32(ca) <= uint32(aM) {
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = ca - aM
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cb - aN
	cc = 1
	fT = (cb - cc) & 15
	if aN&cc == 0 {
		ce = aN
		cf = fT
		goto R
	}
	cd = 1
	fU = aN - cd
	if cb&15 != cd {
		ce = fU
		cf = fT - cd
		goto R
	}
	mC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+320))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = mD
	ce = fU
	cf = 15
R:
	if ca == aM+cc {
		goto Q
	}
	fV = ce
	cg = cf
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		goto c7
	}
	ch = cg - 1
c8:
	if ch != 0 {
		goto c9
	}
	mG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+320))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = mH
	fW = 15
da:
	fX = fV - 2
	if fX != 0 {
		fV = fX
		cg = fW
		goto c6
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aM
	goto v
c5:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = fR - 1
	goto v
c7:
	mE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+320))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = mF
	ch = 15
	goto c8
c9:
	fW = ch - 1
	goto da
t:
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if L == 0 {
		G = e
		goto e
	}
	q = l0 + 44
	m.StepsLeft = b - 1
	mP = Fn6937(m, R, l2, q)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP == 0 {
		G = e
		goto e
	}
	mR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if mR == 0 {
		goto db
	}
	nC = *(*int32)(unsafe.Add(a, uint32(l0)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+132))
	m.StepsLeft = b - 1
	nE = m.T0[nD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, N, R, c)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if nE == 0 {
		G = e
		goto e
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	nH = *(*int32)(unsafe.Add(a, uint32(l0)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+136))
	m.StepsLeft = b - 1
	nJ = m.T0[nI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, N, nG, N, c)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ == 0 {
		G = e
		goto e
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	nM = Fn6936(m, N, nL, N)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	if nM == 0 {
		G = e
		goto e
	}
	m.StepsLeft = b - 1
	nO = Fn6936(m, N, R, N)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if nO == 0 {
		G = e
		goto e
	}
	m.StepsLeft = b - 1
	nQ = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(q)))
	if nS == 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if z == 0 {
		T = e
		goto f
	}
	m.StepsLeft = b - 1
	nX = Fn6937(m, I, N, q)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == 0 {
		T = e
		goto f
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if nZ == 0 {
		goto dd
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if n8&1 != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	am = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c8 = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c9 = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	if c9 == 0 {
		T = e
		goto f
	}
	da = e
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = *(*int32)(unsafe.Add(a, uint32(q)))
	gW = 0
	m.StepsLeft = b - 1
	oo = Fn6924(m, am, on, gW, gW, c)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	if oo == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	oq = Fn6937(m, am, am, q)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if oq == 0 {
		goto d
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = gX
	m.StepsLeft = b - 1
	os = Fn6518(m, z, am)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os == 0 {
		goto d
	}
	ou = *(*int32)(unsafe.Add(a, uint32(q)))
	if ou < 2 {
		goto S
	}
	gY = 1
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ov = Fn6939(m, v, v, q, c)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	if ov == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ox = Fn6939(m, c8, z, q, c)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	if ox == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	oz = Fn6938(m, c9, c8, I, q, c)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	if oz == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	oB = Fn6936(m, v, v, c9)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if oB == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	oD = Fn6936(m, z, c8, am)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if oD != 0 {
		goto dh
	}
d:
	if c != 0 {
		goto di
	}
T:
	bb = 0
p:
	if bb == 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	pw = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if py <= 0 {
		goto dk
	}
	pz = *(*int32)(unsafe.Add(a, uint32(L)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	hX = pA & 1
dl:
	pB = *(*int32)(unsafe.Add(a, uint32(l0)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+128))
	m.StepsLeft = b - 1
	pD = m.T0[pC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, K, R, L, c)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	if pD == 0 {
		G = e
		goto e
	}
	hY = 0
	if base.B2i32(l3 == hY)^base.B2i32(hX != hY) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	pF = Fn6936(m, K, K, R)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if pF == 0 {
		G = e
		goto e
	}
U:
	m.StepsLeft = b - 1
	pH = Fn8086(m, l0, l1, R, K, c)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	G = base.B2i32(pH != 0)
e:
	if c != 0 {
		goto dm
	}
V:
	m.StepsLeft = b - 1
	Fn6448(m, fZ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	h6 = G
	goto aw
db:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aj = 0
	mS = *(*int32)(unsafe.Add(a, uint32(q)))
	if mS == aj {
		goto dn
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if F == 0 {
		cR = aj
		goto W
	}
	mV = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	mW = Fn6533(m, F, mV-1)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if mW == 0 {
		cR = aj
		goto W
	}
	mY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if mY == 0 {
		goto do
	}
	ck = 1
	m1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if m1 == ck {
		goto dp
	}
dq:
	f1 = 0
dr:
	if f1 != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if S == 0 {
		al = aj
		goto l
	}
	m.StepsLeft = b - 1
	m8 = Fn6937(m, S, cj, q)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	if m8 == 0 {
		al = aj
		goto l
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cn = cm - 1
	na = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if na&4 != 0 {
		goto dt
	}
	if cm == 0 {
		goto du
	}
	nc = *(*int32)(unsafe.Add(a, uint32(F)))
	cy = *(*int32)(unsafe.Add(a, uint32(nc+cn<<2)))
	gk = 0
	gl = 16
	cz = int32(uint32(cy) >> (uint(gl) % 32))
	if cz != 0 {
		goto dv
	}
	gm = gk
dw:
	if cz != 0 {
		goto dx
	}
	cA = cy
dy:
	cB = int32(uint32(cA) >> 8)
	if cB != 0 {
		goto dz
	}
	gn = 0
dA:
	if cB != 0 {
		goto dB
	}
	cC = cA
dC:
	cD = int32(uint32(cC) >> 4)
	if cD != 0 {
		goto dD
	}
	gp = 0
dE:
	if cD != 0 {
		goto dF
	}
	cE = cC
dG:
	cF = int32(uint32(cE) >> 2)
	if cF != 0 {
		goto dH
	}
	gq = 0
dI:
	if cF != 0 {
		goto dJ
	}
	gr = cE
dK:
	aP = cn<<5 | base.B2i32(cy != gk) | gm | gn | gp | gq + base.B2i32(1 < uint32(gr))
X:
	if 2 <= aP {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	nk = Fn6518(m, K, S)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	al = base.B2i32(nk != 0)
l:
	if c != 0 {
		goto dN
	}
Y:
	cQ = al
Z:
	cR = cQ
W:
	if c != 0 {
		goto dO
	}
aa:
	gJ = cR
dP:
	if gJ != 0 {
		goto U
	}
	G = e
	goto e
dn:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f0
	gJ = 1
	goto dP
do:
	m.StepsLeft = b - 1
	mZ = Fn6522(m, K, 1)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	cQ = mZ
	goto Z
dp:
	m2 = *(*int32)(unsafe.Add(a, uint32(F)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	if m3 == ck {
		f1 = ck
		goto dr
	}
	goto dq
ds:
	m.StepsLeft = b - 1
	m4 = Fn6518(m, K, cj)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	cQ = base.B2i32(m4 != 0)
	goto Z
dt:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < f2 {
		goto dQ
	}
	gi = cl
dR:
	if cm != 0 {
		goto dS
	}
	gj = 0
dT:
	aP = gj
	goto X
dQ:
	nb = *(*int32)(unsafe.Add(a, uint32(F)))
	co = nb
	aO = cn
	f3 = cl
	f4 = f2
	f5 = cl
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO != 0 {
		goto dV
	}
	cp = -1
dW:
	f6 = 0
	f7 = 16
	cq = *(*int32)(unsafe.Add(a, uint32(co)))
	cr = int32(uint32(cq) >> (uint(f7) % 32))
	if cr != 0 {
		goto dX
	}
	f8 = f6
dY:
	f9 = 0
	if cr != 0 {
		goto dZ
	}
	cs = cq
d0:
	ct = int32(uint32(cs) >> 8)
	if ct != 0 {
		goto d1
	}
	ga = f9
d2:
	if ct != 0 {
		goto d3
	}
	cu = cs
d4:
	cv = int32(uint32(cu) >> 4)
	if cv != 0 {
		goto d5
	}
	gb = 0
d6:
	if cv != 0 {
		goto d7
	}
	cw = cu
d8:
	cx = int32(uint32(cw) >> 2)
	if cx != 0 {
		goto d9
	}
	gc = 0
ea:
	if cx != 0 {
		goto eb
	}
	gd = cw
ec:
	if aO != 0 {
		goto ed
	}
	ge = f8 | base.B2i32(cq != f9) | ga | gb | gc + base.B2i32(1 < uint32(gd))
ee:
	gf = (cp^-1)&32 + f3 + ge
	gg = 1
	gh = f4 - gg
	if gh != 0 {
		co = co + 4
		aO = aO - gg
		f3 = gf
		f4 = gh
		f5 = cp
		goto dU
	}
	gi = gf
	goto dR
dV:
	cp = f5
	goto dW
dX:
	f8 = f7
	goto dY
dZ:
	cs = cr
	goto d0
d1:
	ga = 8
	goto d2
d3:
	cu = ct
	goto d4
d5:
	gb = 4
	goto d6
d7:
	cw = cv
	goto d8
d9:
	gc = 2
	goto ea
eb:
	gd = cx
	goto ec
ed:
	ge = f6
	goto ee
dS:
	gj = gi
	goto dT
du:
	aP = 0
	goto X
dv:
	gm = gl
	goto dw
dx:
	cA = cz
	goto dy
dz:
	gn = 8
	goto dA
dB:
	cC = cB
	goto dC
dD:
	gp = 4
	goto dE
dF:
	cE = cD
	goto dG
dH:
	gq = 2
	goto dI
dJ:
	gr = cF
	goto dK
dL:
	gs = 0
	gt = aP - 1
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	nd = Fn6939(m, S, S, q, c)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd == 0 {
		al = gs
		goto l
	}
	ak = gt - 1
	cG = 0
	if ak < cG {
		cH = cG
		goto ab
	}
	gu = int32(uint32(ak) >> 5)
	nf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if nf <= gu {
		cH = cG
		goto ab
	}
	ng = *(*int32)(unsafe.Add(a, uint32(F)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+gu<<2)))
	cH = int32(uint32(nh)>>(uint(ak)%32)) & 1
ab:
	if cH != 0 {
		goto eg
	}
eh:
	if 0 < ak {
		gt = ak
		goto ef
	}
	goto dM
eg:
	m.StepsLeft = b - 1
	ni = Fn6938(m, S, S, cj, q, c)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if ni == 0 {
		al = gs
		goto l
	}
	goto eh
dN:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gv != 0 {
		goto ei
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gw = nm - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gw
	cI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(nn+gw<<2)))
	if uint32(cI) <= uint32(aQ) {
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cI - aQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ - aR
	cK = 1
	gx = (cJ - cK) & 15
	if aR&cK == 0 {
		cM = aR
		cN = gx
		goto ad
	}
	cL = 1
	gy = aR - cL
	if cJ&15 != cL {
		cM = gy
		cN = gx - cL
		goto ad
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	np = *(*int32)(unsafe.Add(a, uint32(no)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = np
	cM = gy
	cN = 15
ad:
	if cI == aQ+cK {
		goto ac
	}
	gz = cM
	cO = cN
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 0 {
		goto ek
	}
	cP = cO - 1
el:
	if cP != 0 {
		goto em
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nt
	gA = 15
en:
	gB = gz - 2
	if gB != 0 {
		gz = gB
		cO = gA
		goto ej
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	goto Y
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gv - 1
	goto Y
ek:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nr
	cP = 15
	goto el
em:
	gA = cP - 1
	goto en
dO:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gC != 0 {
		goto eo
	}
	nu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = nu - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gD
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(nv+gD<<2)))
	if uint32(cS) <= uint32(aS) {
		goto ae
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = cS - aS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cT - aT
	cU = 1
	gE = (cT - cU) & 15
	if aT&cU == 0 {
		cW = aT
		cX = gE
		goto af
	}
	cV = 1
	gF = aT - cV
	if cT&15 != cV {
		cW = gF
		cX = gE - cV
		goto af
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nx
	cW = gF
	cX = 15
af:
	if cS == aS+cU {
		goto ae
	}
	gG = cW
	cY = cX
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY == 0 {
		goto eq
	}
	cZ = cY - 1
er:
	if cZ != 0 {
		goto es
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nB
	gH = 15
et:
	gI = gG - 2
	if gI != 0 {
		gG = gI
		cY = gH
		goto ep
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	goto aa
eo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gC - 1
	goto aa
eq:
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nz
	cZ = 15
	goto er
es:
	gH = cZ - 1
	goto et
dc:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = gK
	bb = 1
	goto p
f:
	if c != 0 {
		goto eu
	}
ag:
	bb = T
	goto p
dd:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = gL
	if c != 0 {
		goto ev
	}
ah:
	bb = 1
	goto p
ev:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gM != 0 {
		goto ew
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gN = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gN
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(n1+gN<<2)))
	if uint32(c0) <= uint32(aU) {
		goto ai
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = c0 - aU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1 - aV
	c2 = 1
	gO = (c1 - c2) & 15
	if aV&c2 == 0 {
		c4 = aV
		c5 = gO
		goto aj
	}
	c3 = 1
	gP = aV - c3
	if c1&15 != c3 {
		c4 = gP
		c5 = gO - c3
		goto aj
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n3
	c4 = gP
	c5 = 15
aj:
	if c0 == aU+c2 {
		goto ai
	}
	gQ = c4
	c6 = c5
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6 == 0 {
		goto ey
	}
	c7 = c6 - 1
ez:
	if c7 != 0 {
		goto eA
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n7
	gR = 15
eB:
	gS = gQ - 2
	if gS != 0 {
		gQ = gS
		c6 = gR
		goto ex
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	goto ah
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gM - 1
	goto ah
ey:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n5
	c7 = 15
	goto ez
eA:
	gR = c7 - 1
	goto eB
q:
	m.StepsLeft = b - 1
	oL = Fn6939(m, z, v, q, c)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		T = e
		goto f
	}
	m.StepsLeft = b - 1
	oN = Fn6936(m, z, v, z)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if oN == 0 {
		T = e
		goto f
	}
	db = 0
	if I != 0 {
		goto eC
	}
	g1 = db
eD:
	if g1 == 0 {
		goto eE
	}
	oP = m.G0
	w = oP - 16
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if oQ&4 == 0 {
		goto eF
	}
eG:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if Y < Z {
		goto eH
	}
	J = Z
eI:
	if J <= 0 {
		aY = db
		goto eJ
	}
	dc = aX
	dd = aW
	g3 = J
	g4 = db
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(dc)))
	ao = *(*int32)(unsafe.Add(a, uint32(dd)))
	g5 = an ^ ao
	g6 = 31
	de = (an - ao ^ ao | g5 ^ an) >> (uint(g6) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = de
	g7 = -1
	g8 = de ^ g7
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g8
	df = (ao ^ (an ^ (ao - an) | g5)) >> (uint(g6) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = df
	g9 = df ^ g7
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g9
	ha = 1
	hb = g9&(de|g4&g8) | df&ha
	hc = 4
	hd = g3 - ha
	if hd != 0 {
		dc = dc + hc
		dd = dd + hc
		g3 = hd
		g4 = hb
		goto eK
	}
	aY = hb
eJ:
	if Y <= Z {
		ap = aY
		goto ak
	}
	hm = Y - J
	if hm&1 != 0 {
		goto eL
	}
	dj = aY
	dk = J
eM:
	if hm == 1 {
		ap = dj
		goto ak
	}
	a0 = aX + dk<<2
	hp = Y - dk
	hq = dj
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if oU != 0 {
		goto eO
	}
	a1 = -1
eP:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a1
	hr = -1
	hs = a1 ^ hr
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = hs
	oV = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if oV != 0 {
		goto eQ
	}
	a2 = hr
eR:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a2
	ht = a2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ht
	hu = 1
	hv = ht&hu | a2&(hs&hu|hq&a1)
	hw = hp - 2
	if hw != 0 {
		a0 = a0 + 8
		hp = hw
		hq = hv
		goto eN
	}
	ap = hv
ak:
	if Z <= Y {
		aq = ap
		goto m
	}
	hx = Z - J
	if hx&1 != 0 {
		goto eS
	}
	dl = J
	dm = ap
eT:
	if hx == 1 {
		aq = dm
		goto m
	}
	a4 = aW + dl<<2
	hz = Z - dl
	hA = dm
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if oX != 0 {
		goto eV
	}
	a5 = -1
eW:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a5
	hB = -1
	hC = a5 ^ hB
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = hC
	oY = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	if oY != 0 {
		goto eX
	}
	a6 = hB
eY:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a6
	hD = a6 ^ -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = hD
	hE = hD | a6&(hC|hA&a5)
	hF = hz - 2
	if hF != 0 {
		a4 = a4 + 8
		hz = hF
		hA = hE
		goto eU
	}
	aq = hE
m:
	dn = aq
al:
	if dn != 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	o2 = Fn6518(m, L, v)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	T = base.B2i32(o2 != 0)
	goto f
de:
	m.StepsLeft = b - 1
	n9 = Fn6518(m, v, I)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if n9 == 0 {
		T = e
		goto f
	}
	ob = *(*int32)(unsafe.Add(a, uint32(q)))
	if ob < 3 {
		goto q
	}
	gT = 0
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oc = Fn6939(m, v, v, q, c)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if oc == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	oe = Fn6939(m, v, v, q, c)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if oe == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	og = Fn6936(m, v, v, I)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	if og == 0 {
		goto d
	}
	gU = 1
	gV = gT + gU
	oi = *(*int32)(unsafe.Add(a, uint32(q)))
	oj = base.I32_div_s(oi-gU, int32(2))
	if oj <= gV {
		goto q
	}
	gT = gV
	goto e0
e1:
	oH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(oH == 0) == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8529335)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	g0 = 0
	m.StepsLeft = b - 1
	Fn11757(m, 3, 113, g0, g0)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto d
S:
	oG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if oG == 0 {
		goto e2
	}
e3:
	goto e1
dh:
	gZ = gY + 1
	oF = *(*int32)(unsafe.Add(a, uint32(q)))
	if oF <= gZ {
		goto S
	}
	gY = gZ
	goto dg
e2:
	if uint32(da) < 49 {
		da = da + 1
		goto df
	}
	goto e3
eC:
	g1 = z
	goto eD
eE:
	g2 = 0
	dn = base.B2i32(I == g2) - base.B2i32(z == g2)
	goto al
e4:
	dg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	he = dg - oS
	if he != 0 {
		aq = he
		goto m
	}
	hf = dg<<2 - 4
	dh = hf + aW
	hg = dg + 1
	di = aX + hf
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = hg - 1
	if hh <= 0 {
		goto e6
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dh)))
	hj = *(*int32)(unsafe.Add(a, uint32(di)))
	hk = 4
	if hj == hi {
		dh = dh - hk
		hg = hh
		di = di - hk
		goto e5
	}
	if uint32(hi) < uint32(hj) {
		goto e7
	}
	hl = -1
e8:
	aq = hl
	goto m
eF:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if oR&4 == 0 {
		goto e4
	}
	goto eG
eH:
	J = Y
	goto eI
e6:
	dn = 0
	goto al
e7:
	hl = 1
	goto e8
eL:
	oT = *(*int32)(unsafe.Add(a, uint32(aX+J<<2)))
	if oT != 0 {
		goto e9
	}
	aZ = -1
fa:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aZ
	hn = aZ ^ -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = hn
	ho = 1
	dj = hn&ho | aZ&aY
	dk = J + ho
	goto eM
e9:
	aZ = 0
	goto fa
eO:
	a1 = 0
	goto eP
eQ:
	a2 = 0
	goto eR
eS:
	oW = *(*int32)(unsafe.Add(a, uint32(aW+J<<2)))
	if oW != 0 {
		goto fb
	}
	a3 = -1
fc:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a3
	hy = a3 ^ -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = hy
	dl = J + 1
	dm = hy | a3&ap
	goto eT
fb:
	a3 = 0
	goto fc
eV:
	a5 = 0
	goto eW
eX:
	a6 = 0
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8529335)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	hG = 0
	m.StepsLeft = b - 1
	Fn11757(m, 3, 116, hG, hG)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto d
eu:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if hH != 0 {
		goto fd
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hI = o4 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hI
	do = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(o5+hI<<2)))
	if uint32(do) <= uint32(a7) {
		goto am
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = do - a7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dp - a8
	dq = 1
	hJ = (dp - dq) & 15
	if a8&dq == 0 {
		ds = a8
		dt = hJ
		goto an
	}
	dr = 1
	hK = a8 - dr
	if dp&15 != dr {
		ds = hK
		dt = hJ - dr
		goto an
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o7
	ds = hK
	dt = 15
an:
	if do == a7+dq {
		goto am
	}
	hL = ds
	du = dt
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto ff
	}
	dv = du - 1
fg:
	if dv != 0 {
		goto fh
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pb
	hM = 15
fi:
	hN = hL - 2
	if hN != 0 {
		hL = hN
		du = hM
		goto fe
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	goto ag
fd:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hH - 1
	goto ag
ff:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o9
	dv = 15
	goto fg
fh:
	hM = dv - 1
	goto fi
di:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if hO != 0 {
		goto fj
	}
	pc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hP = pc - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hP
	dw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	pd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(pd+hP<<2)))
	if uint32(dw) <= uint32(a9) {
		goto ao
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = dw - a9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dx - ba
	dy = 1
	hQ = (dx - dy) & 15
	if ba&dy == 0 {
		dA = ba
		dB = hQ
		goto ap
	}
	dz = 1
	hR = ba - dz
	if dx&15 != dz {
		dA = hR
		dB = hQ - dz
		goto ap
	}
	pe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pf
	dA = hR
	dB = 15
ap:
	if dw == a9+dy {
		goto ao
	}
	hS = dA
	dC = dB
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC == 0 {
		goto fl
	}
	dD = dC - 1
fm:
	if dD != 0 {
		goto fn
	}
	pi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pj
	hT = 15
fo:
	hU = hS - 2
	if hU != 0 {
		hS = hU
		dC = hT
		goto fk
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	goto T
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hO - 1
	goto T
fl:
	pg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ph
	dD = 15
	goto fm
fn:
	hT = dD - 1
	goto fo
dj:
	m.StepsLeft = b - 1
	pk = Fn11749(m)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if pk == 25165940 {
		goto fp
	}
	m.StepsLeft = b - 1
	pr = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8503022)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	hW = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 524291, hW, hW)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	G = e
	goto e
fp:
	m.StepsLeft = b - 1
	pm = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8503022)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	hV = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 110, hV, hV)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	G = e
	goto e
dk:
	hX = 0
	goto dl
dm:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if hZ != 0 {
		goto fq
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h0 = pJ - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h0
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	pK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(pK+h0<<2)))
	if uint32(dE) <= uint32(bc) {
		goto aq
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = dE - bc
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dF - bd
	dG = 1
	h1 = (dF - dG) & 15
	if bd&dG == 0 {
		dI = bd
		dJ = h1
		goto ar
	}
	dH = 1
	h2 = bd - dH
	if dF&15 != dH {
		dI = h2
		dJ = h1 - dH
		goto ar
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pM
	dI = h2
	dJ = 15
ar:
	if dE == bc+dG {
		goto aq
	}
	h3 = dI
	dK = dJ
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dK == 0 {
		goto fs
	}
	dL = dK - 1
ft:
	if dL != 0 {
		goto fu
	}
	pP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pQ
	h4 = 15
fv:
	h5 = h3 - 2
	if h5 != 0 {
		h3 = h5
		dK = h4
		goto fr
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bc
	goto V
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hZ - 1
	goto V
fs:
	pN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pO
	dL = 15
	goto ft
fu:
	h4 = dL - 1
	goto fv
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, be, c, ac, ad, bf, bg, ae, bh, af, bi, ag, ah, bj, bk, bl int32
	var bm, B, bn, d, bo, bp, bq, ai, br, aj, ak, al, bs, g, l, bt int32
	var C, bu, bv, bw, bx, by, am, bz, bA, bB, an, ao, bC, bD, bE, bF int32
	var ap, bG, t, bH, p, bI, D, aq, E, F, G, u, ar, H, I, J int32
	var bJ, bK, bL, bM, v, bN, bO, K, bP, bQ, bR, bS, bT, L, bU, bV int32
	var bW, bX, as, bY, bZ, at, b0, au, N, O, b1, b2, b3, av, b4, aw int32
	var b5, ax, b6, b7, b8, b9, P, ca, cb, cc, cd, ay, ce, cf, az, cg int32
	var Q, n, aA, aB, ch, ci, cj, ck, cl, aC, cm, cn, co, aD, cp, aE int32
	var cq, aF, aG, cr, cs, ct, aH, cu, cv, cw, cx, cy, R, cz, cA, cB int32
	var S, cC, aI, cD, aJ, cE, aK, cF, cG, cH, cI, cJ, cK, cL, aL, cM int32
	var cN, aM, cO, aN, cP, T, k, w, aO, cQ, cR, cS, cT, cU, aP, cV int32
	var cW, cX, cY, cZ, c0, c1, aQ, c2, c3, c4, aR, c5, c6, c7, c8, aS int32
	var c9, da, U, db, dc, dd, de, df, dg, dh, di, aT, dj, h, f, o int32
	var q, dk, V, aU, W, X, Y, x, aV, Z, aa, r, dl, aW, dm, dn int32
	var do, dp, y, aX, aY, aZ, dq, dr, ds, a0, s, dt, a1, a2, du, a3 int32
	var dv, dw, dx, z, dy, ab, dz, dA, dB, dC, dD, a4, dE, dF, dG, i int32
	var a5, A, a6, dH, dI, dJ, dK, a7, dL, dM, dN, dO, a8, dP, a9, dQ int32
	var dR, dS, ba, dT, dU, dV, dW, bb, dX, dY, bc, dZ, d0, d1, d2, bd int32
	var d3, d4, e int32
	_, _, _, _, _, _, _, _, _, _ = bo, bv, bC, ci, cn, cv, df, dv, dA, dF
	j = 0
	be = m.G0
	c = be - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j
	base.MemoryFill(m, c+48, j, int32(80))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 0 {
		goto r
	}
s:
	ag = 1
t:
	if ag == 0 {
		e = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ah == 0 {
		goto u
	}
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bn & -2049
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	bo = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bq == 0 {
		goto j
	}
	if l7 != 0 {
		g = j
		l = 0
		goto f
	}
	ai = 0
	if ah == ai {
		g = j
		l = ai
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if l8 != 0 {
		goto w
	}
	aj = 128
x:
	if br != aj {
		g = j
		l = 0
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak == 0 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = ak
	l = base.B2i32(bs != 0)
f:
	if l5 == 0 {
		goto z
	}
	C = l5
A:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bu == 0 {
		goto B
	}
	if l == 0 {
		goto C
	}
	t = 0
	if l2|l3 != 0 {
		h = l3
		f = g
		o = t
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn8596(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if p == 0 {
		h = p
		f = g
		o = t
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(D == 0)|base.B2i32(D != aq) != 0 {
		H = D
		I = aq
		goto k
	}
	E = p + 1
	F = 8883858
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if u == 0 {
		H = u
		I = G
		goto k
	}
	ar = 1
	if u == G {
		E = E + ar
		F = F + ar
		goto D
	}
	H = u
	I = G
k:
	if H-I != 0 {
		h = p
		f = g
		o = t
		goto g
	}
	h = 0
	f = g
	o = t
g:
	if l1 != 0 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
	r = 0
	if l|base.B2i32(h != r) == r {
		goto H
	}
	if h == 0 {
		i = r
		goto c
	}
	y = h
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn8446(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == a0 {
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dt != 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+68))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = a1 - a2
	if a2 < a1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8600(m, s)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
h:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	m.StepsLeft = b - 1
	dv = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	z = Fn8469(m, dx, y, C)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	if z != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	ab = Fn8039(m, y)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	if ab != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	dA = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, a4, a4)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn8429(m, d)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn8276(m, dZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	e = bc
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return e
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	if af != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
M:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8409971)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, ae, ae)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh == 0 {
		ag = 0
		goto t
	}
a:
	m.StepsLeft = b
	return 0
N:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto O
u:
	if l6 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bl = Fn8431(m, l7, l6)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	B = bl
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	if B == 0 {
		e = j
		goto b
	}
	goto v
P:
	m.StepsLeft = b - 1
	bj = Fn8428(m, l4, l7, l5)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = bj
	goto Q
m:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn8276(m, d3)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	e = bd
	goto b
i:
	m.StepsLeft = b - 1
	d1 = Fn8444(m, d)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bd = base.B2i32(0 < d1)
	goto m
R:
	if 0 < a9 {
		goto i
	}
	bd = 0
	goto m
S:
	m.StepsLeft = b - 1
	df = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, aT, aT)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	cv = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn8276(m, cx)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = R
	if l2|base.B2i32(l3 == R) == R {
		goto T
	}
	S = l2
U:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(cC)+64))
	if aI == 0 {
		goto V
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if cG&4|S != 0 {
		T = S
		goto n
	}
	m.StepsLeft = b - 1
	cH = Fn8262(m, l7, c+44)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, aM, 8450608)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 158, aN, aN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e = aM
	goto b
w:
	aj = 256
	goto x
y:
	al = 0
	g = al
	l = al
	goto f
z:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = bt
	goto A
B:
	m.StepsLeft = b - 1
	bv = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 154, am, am)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
Y:
	m.StepsLeft = b - 1
	J = Fn6897(m, ao, 12)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if J == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7600(m, g)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn8276(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = v
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	K = Fn8865(m, bN, 12, J, bO, 3542, 3543, 3544)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if K != 0 {
		goto Z
	}
	N = v
	O = v
aa:
	if O != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn7600(m, N)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn8276(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = av
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ax = Fn8867(m, aw, 12, J, b5, 3542, 3543, 3544)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if ax == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	P = Fn8273(m, aw, b8, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = P
	if P != 0 {
		goto ac
	}
	az = av
ad:
	m.StepsLeft = b - 1
	Fn8276(m, P)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Q = az
ae:
	n = ax
	aA = Q
	aB = base.B2i32(Q == 0)
af:
	if aB != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cn = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	if l8 != 0 {
		goto ah
	}
	aD = 128
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	cp = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aE == 0 {
		goto aj
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	aF = cq
ak:
	m.StepsLeft = b - 1
	aG = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, aF, C)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aG
	if aG != 0 {
		h = l3
		f = n
		o = aA
		goto g
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, aH, aH)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto d
C:
	m.StepsLeft = b - 1
	Fn8429(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(an == 0)|base.B2i32(an == ao) != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bC = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 786691, ap, ap)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	L = Fn8273(m, bQ, bS, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = L
	if L != 0 {
		goto al
	}
	at = v
am:
	m.StepsLeft = b - 1
	Fn8276(m, L)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	au = at
an:
	N = K
	O = au
	goto aa
al:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	as = Fn8242(m, bV, bW, c+140, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if bZ != 0 {
		au = as
		goto an
	}
	at = as
	goto am
ab:
	n = N
	aA = O
	aB = 0
	goto af
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ay = Fn8242(m, cb, cc, c+140, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if cf != 0 {
		Q = ay
		goto ae
	}
	az = ay
	goto ad
ag:
	m.StepsLeft = b - 1
	Fn7600(m, n)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ci = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, aC, aC)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto d
ah:
	aD = 256
	goto ai
aj:
	aF = 0
	goto ak
T:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cA = Fn8040(m, cz, l3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	S = cA
	goto U
V:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, aJ, 8450608)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 150, aK, aK)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	e = aJ
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if l8 != 0 {
		goto ao
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if aP != 0 {
		goto ap
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if cY != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cZ = Fn7602(m, k)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if 0 < cZ {
		goto e
	}
	e = 0
	goto b
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	cK = Fn6577(m, cJ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn8039(m, cK)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if aL != 0 {
		T = aL
		goto n
	}
	goto X
e:
	aQ = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	c3 = Fn8443(m, c2, T)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 <= 0 {
		e = aQ
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != 0 {
		goto ar
	}
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+4)))
	if c6&4 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	c7 = Fn8458(m, l0, T, l6)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		e = aQ
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+84)))
	da = c9 & 254
	*(*uint8)(unsafe.Add(a, uint32(aS)+84)) = uint8(da)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	db = *(*int32)(unsafe.Add(a, uint32(U)+64))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+128))
	if dc == 0 {
		goto i
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(U)+84)))
	de = dd | 1
	*(*uint8)(unsafe.Add(a, uint32(U)+84)) = uint8(de)
	goto i
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 256
	goto e
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if aO != 0 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if cS != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	cT = Fn7605(m, k)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if 0 < cT {
		goto e
	}
	e = 0
	goto b
av:
	m.StepsLeft = b - 1
	cQ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, k, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if 0 < cQ {
		goto au
	}
	e = 0
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(k))) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 3545
	goto e
ap:
	m.StepsLeft = b - 1
	cV = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, k, l0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if !(cV <= 0) {
		cX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(cX))) = 128
		goto e
	}
	e = 0
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(k))) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 3545
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	goto as
at:
	e = 1
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto F
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a5 != 0 {
		goto ax
	}
	A = 9076941
ay:
	if l8 != 0 {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if a7 != 0 {
		a8 = a7
		goto o
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	m.StepsLeft = b - 1
	Fn11757(m, 6, 237, 8516100, c)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if h != 0 {
		i = h
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn8596(m, l2)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if q == 0 {
		i = q
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(V == 0)|base.B2i32(V != aU) != 0 {
		Z = V
		aa = aU
		goto p
	}
	W = q + 1
	X = 8883858
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if x == 0 {
		Z = x
		aa = Y
		goto p
	}
	aV = 1
	if x == Y {
		W = W + aV
		X = X + aV
		goto aA
	}
	Z = x
	aa = Y
p:
	if Z-aa != 0 {
		i = q
		goto c
	}
	i = 0
	goto c
H:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aW = c + 48
	m.StepsLeft = b - 1
	dm = Fn6896(m, dl, o, aW)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm <= 0 {
		i = r
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if do^1162104405|(dp^70) != 0 {
		y = aW
		goto I
	}
	i = r
	goto c
J:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+96))
	if aZ == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, aX)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dr | 2
	goto K
l:
	m.StepsLeft = b - 1
	dF = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	i = y
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto l
ax:
	A = a5
	goto ay
o:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, dP, i, o, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if i|base.B2i32(0 < a9) != 0 {
		goto R
	}
	if l2 == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dW
	if l8 != 0 {
		goto aD
	}
	bb = 8516100
aE:
	m.StepsLeft = b - 1
	Fn11757(m, 6, 234, bb, c+16)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto d
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if a6 != 0 {
		a8 = a6
		goto o
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dJ
	m.StepsLeft = b - 1
	Fn11757(m, 6, 237, 8515985, c+32)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto d
aB:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450608)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ba = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 158, ba, ba)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aC
aD:
	bb = 8515985
	goto aE
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn7610(m, l0, l1, l2, b, b, b, l3, l4, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn7613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn7610(m, l0, l1, l2, b, b, b, l3, l4, 1)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, ac, u, ad, ae, v, af, ag, ah, ai, w, aj, ak, x, al int32
	var am, y, an, c, ao, ap, z, A, B, aq, C, e, D, k, ar, E int32
	var F, as, at, f, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, G, aI, H, I, aJ, l, aK, aL, J, K, aM, L, aN, aO int32
	var aP, aQ, aR, q, aS, aT, N, aU, aV, aW, aX, i, aY, aZ, a0, a1 int32
	var a2, a3, a4, g, a5, O, P, a6, a7, Q, a8, a9, R, h, ba, bb int32
	var bc, S, bd, d, r, T, be, bf, bg, j, s, U, bh, V, bi, W int32
	var t, bj, bk, X, Y, Z, bl, bm, n, bn, bo, aa, bp, bq, br, bs int32
	var bt, ab, bu int32
	_, _ = ay, aV
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p&49648 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ac == 0 {
		goto c
	}
	if p != 256 {
		goto r
	}
	v = 0
	m.StepsLeft = b - 1
	af = Fn7613(m, l0, v, l1, l3, v)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak & -2051
	if l1 != 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		c = x
		goto j
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8625480)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 139, y, y)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8625480)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 189, w, w)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
r:
	if p != 128 {
		goto t
	}
	u = 0
	m.StepsLeft = b - 1
	ad = Fn7612(m, l0, u, l1, l3, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		m.StepsLeft = b
		return ad
	}
a:
	m.StepsLeft = b
	return 0
j:
	if l3 != 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if ao&1 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != 2 {
		goto u
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto v
	}
w:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C == e {
		goto x
	}
	k = C
y:
	if e == 0 {
		f = k
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar != 0 {
		f = k
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+68))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = E - F
	if F < E {
		f = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn8600(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = at
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	if c == f {
		goto e
	}
	if f == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if au == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av&2 != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	if aC <= 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	m.StepsLeft = b - 1
	Fn11765(m, aD, aF, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if aH&1 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if G == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI
	H = 0
	m.StepsLeft = b - 1
	I = Fn11760(m, G, 9076941, H)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	if I == 0 {
		n = H
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto g
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aK&49648 != 0 {
		goto z
	}
A:
	J = 0
	m.StepsLeft = b - 1
	K = Fn8441(m, l, -1, 49648, 7, J, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 < K {
		goto g
	}
	if K != -2 {
		n = J
		goto b
	}
g:
	L = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if aN&L != 0 {
		n = L
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b
	return aQ
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l1
	goto j
m:
	ab = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, ab, ab)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8409971)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto m
h:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8625480)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto m
B:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8625480)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 134, aa, aa)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return n
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if aS == 0 {
		i = q
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aT&2 != 0 {
		i = N
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)+36))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = aX
o:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		g = i
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if aZ <= 0 {
		g = i
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	m.StepsLeft = b - 1
	Fn11765(m, a0, a2, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = a4
i:
	if c == g {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O == 0 {
		goto p
	}
	if g == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if P != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a7 != 0 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 0 {
		goto H
	}
	R = 8871120
I:
	m.StepsLeft = b - 1
	h = Fn8865(m, 0, 1, R, 9076941, 3988, 3989, 3990)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn8447(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	S = h - -64
	bd = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if bd == 0 {
		j = h
		s = S
		goto q
	}
	d = h
	r = S
J:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if T == d {
		j = d
		s = r
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if be == 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn8447(m, T)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	j = d
	s = r
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+72))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if V == 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V)+108))
	W = bi
O:
	m.StepsLeft = b - 1
	t = m.T0[bh].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	if t == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = t
	Y = bk
P:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	if Z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bl = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, X, l2)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	n = bl
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if B != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto w
Q:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto R
x:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	k = D
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aL != 0 {
		goto g
	}
	goto A
C:
	g = 0
	goto i
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a5 != 0 {
		goto p
	}
	goto h
E:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto F
G:
	d = c
	r = c - -64
	goto J
H:
	m.StepsLeft = b - 1
	a8 = Fn6577(m, Q)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	R = a8
	goto I
K:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bf + 1
	goto L
M:
	X = U
	Y = j
	goto P
N:
	W = 0
	goto O
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn8454(m, l0, l1, 0, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	a := m.M
	var c9, k, bE, s, B, bF, t, bG, u, bH, bI, bJ, bK, bL, bM, bN int32
	var v, w, bO, bP, x, bQ, bR, bS, bT, bU, bV, bW, C, bX, i, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, D int32
	var j, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, y, z, E, cv, A, cw, cx, cy, cz, cA, cB, cC int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var F, cD, b, d, e, G, dq, l, H, cE, I, n, J, K, o, L int64
	var N, cF, O, dr, P, cG, Q, R, S, T, U, V, W, cH, X, ds int64
	var Y, cI, Z, aa, ab, ac, ad, ae, cJ, af, dt, ag, cK, ah, ai, aj int64
	var ak, al, am, an, cL, ao, cM, ap, aq, ar, as, at, au, av, cN, aw int64
	var cO, ax, ay, az, aA, aB, aC, cP, aD, cQ, aE, aF, aG, aH, aI, cR int64
	var aJ, cS, aK, cT, c, f, g, aL, du, p, aM, cU, aN, q, aO, aP int64
	var r, aQ, aR, cV, aS, dv, aT, cW, aU, aV, aW, aX, aY, aZ, a0, cX int64
	var a1, dw, a2, cY, a3, a4, a5, a6, a7, a8, cZ, a9, dx, ba, c0, bb int64
	var bc, bd, be, bf, bg, bh, c1, bi, c2, bj, bk, bl, bm, bn, bo, bp int64
	var c3, bq, c4, br, bs, bt, bu, bv, bw, c5, bx, c6, by, bz, bA, bB int64
	var bC, c7, bD, c8, dy, dz, dA, dB, dC, dD, dE, dF int64
	c9 = m.G0
	k = c9 - 2048
	m.G0 = k
	bE = 1024
	base.MemoryCopy(m, k+bE, l1, bE)
	s = -1024
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		B = 1024
		bF = k + B
		t = bF + s
		bG = t + B
		da = *(*int64)(unsafe.Add(a, uint32(bG)))
		u = l0 + s
		db = *(*int64)(unsafe.Add(a, uint32(u+B)))
		*(*int64)(unsafe.Add(a, uint32(bG))) = da ^ db
		bH = 1032
		bI = t + bH
		dc = *(*int64)(unsafe.Add(a, uint32(bI)))
		dd = *(*int64)(unsafe.Add(a, uint32(u+bH)))
		*(*int64)(unsafe.Add(a, uint32(bI))) = dc ^ dd
		bJ = 1040
		bK = t + bJ
		de = *(*int64)(unsafe.Add(a, uint32(bK)))
		df = *(*int64)(unsafe.Add(a, uint32(u+bJ)))
		*(*int64)(unsafe.Add(a, uint32(bK))) = de ^ df
		bL = 1048
		bM = t + bL
		dg = *(*int64)(unsafe.Add(a, uint32(bM)))
		dh = *(*int64)(unsafe.Add(a, uint32(u+bL)))
		*(*int64)(unsafe.Add(a, uint32(bM))) = dg ^ dh
		bN = s + 32
		if bN != 0 {
			s = bN
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, k, bF, int32(1024))
	if l3 != 0 {
		v = -1024
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			w = v + k
			bO = 1024
			bP = w + bO
			di = *(*int64)(unsafe.Add(a, uint32(bP)))
			x = v + l2
			dj = *(*int64)(unsafe.Add(a, uint32(x+bO)))
			*(*int64)(unsafe.Add(a, uint32(bP))) = di ^ dj
			bQ = 1032
			bR = w + bQ
			dk = *(*int64)(unsafe.Add(a, uint32(bR)))
			dl = *(*int64)(unsafe.Add(a, uint32(x+bQ)))
			*(*int64)(unsafe.Add(a, uint32(bR))) = dk ^ dl
			bS = 1040
			bT = w + bS
			dm = *(*int64)(unsafe.Add(a, uint32(bT)))
			dn = *(*int64)(unsafe.Add(a, uint32(x+bS)))
			*(*int64)(unsafe.Add(a, uint32(bT))) = dm ^ dn
			bU = 1048
			bV = w + bU
			do = *(*int64)(unsafe.Add(a, uint32(bV)))
			dp = *(*int64)(unsafe.Add(a, uint32(x+bU)))
			*(*int64)(unsafe.Add(a, uint32(bV))) = do ^ dp
			bW = v + 32
			if bW != 0 {
				v = bW
				continue
			}
			break
			break
		}
	} else {
	}
	C = 0
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		bX = 1024
		i = k + bX + C
		bY = i + 56
		F = *(*int64)(unsafe.Add(a, uint32(bY)))
		bZ = i + 24
		cD = *(*int64)(unsafe.Add(a, uint32(bZ)))
		b = 1
		d = 8589934590
		e = 4294967295
		G = F + cD + cD<<(uint(b)%64)&d*(F&e)
		b0 = i + 120
		dq = *(*int64)(unsafe.Add(a, uint32(b0)))
		l = 32
		H = base.I64_rotl(G^dq, l)
		b1 = i + 88
		cE = *(*int64)(unsafe.Add(a, uint32(b1)))
		I = H + cE + cE<<(uint(b)%64)&d*(H&e)
		n = 40
		J = base.I64_rotl(I^F, n)
		K = J + G + G<<(uint(b)%64)&d*(J&e)
		o = 48
		L = base.I64_rotl(K^H, o)
		b2 = i + 40
		N = *(*int64)(unsafe.Add(a, uint32(b2)))
		b3 = i + 8
		cF = *(*int64)(unsafe.Add(a, uint32(b3)))
		O = N + cF + cF<<(uint(b)%64)&d*(N&e)
		b4 = i + 104
		dr = *(*int64)(unsafe.Add(a, uint32(b4)))
		P = base.I64_rotl(O^dr, l)
		b5 = i + 72
		cG = *(*int64)(unsafe.Add(a, uint32(b5)))
		Q = P + cG + cG<<(uint(b)%64)&d*(P&e)
		R = base.I64_rotl(Q^N, n)
		S = R + O + O<<(uint(b)%64)&d*(R&e)
		T = base.I64_rotl(S^P, o)
		U = T + Q + Q<<(uint(b)%64)&d*(T&e)
		V = base.I64_rotl(U^R, b)
		b6 = i + 32
		W = *(*int64)(unsafe.Add(a, uint32(b6)))
		cH = *(*int64)(unsafe.Add(a, uint32(i)))
		X = W + cH + cH<<(uint(b)%64)&d*(W&e)
		b7 = i + 96
		ds = *(*int64)(unsafe.Add(a, uint32(b7)))
		Y = base.I64_rotl(X^ds, l)
		b8 = i - -64
		cI = *(*int64)(unsafe.Add(a, uint32(b8)))
		Z = Y + cI + cI<<(uint(b)%64)&d*(Y&e)
		aa = base.I64_rotl(Z^W, n)
		ab = aa + X + X<<(uint(b)%64)&d*(aa&e)
		ac = V + ab + ab<<(uint(b)%64)&d*(V&e)
		ad = base.I64_rotl(L^ac, l)
		b9 = i + 48
		ae = *(*int64)(unsafe.Add(a, uint32(b9)))
		ca = i + 16
		cJ = *(*int64)(unsafe.Add(a, uint32(ca)))
		af = ae + cJ + cJ<<(uint(b)%64)&d*(ae&e)
		cb = i + 112
		dt = *(*int64)(unsafe.Add(a, uint32(cb)))
		ag = base.I64_rotl(af^dt, l)
		cc = i + 80
		cK = *(*int64)(unsafe.Add(a, uint32(cc)))
		ah = ag + cK + cK<<(uint(b)%64)&d*(ag&e)
		ai = base.I64_rotl(ah^ae, n)
		aj = ai + af + af<<(uint(b)%64)&d*(ai&e)
		ak = base.I64_rotl(aj^ag, o)
		al = ak + ah + ah<<(uint(b)%64)&d*(ak&e)
		am = ad + al + al<<(uint(b)%64)&d*(ad&e)
		an = base.I64_rotl(am^V, n)
		cL = an + ac + ac<<(uint(b)%64)&d*(an&e)
		*(*int64)(unsafe.Add(a, uint32(i))) = cL
		ao = base.I64_rotl(cL^ad, o)
		*(*int64)(unsafe.Add(a, uint32(b0))) = ao
		cM = ao + am + am<<(uint(b)%64)&d*(ao&e)
		*(*int64)(unsafe.Add(a, uint32(cc))) = cM
		*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_rotl(an^cM, b)
		ap = L + I + I<<(uint(b)%64)&d*(L&e)
		aq = base.I64_rotl(al^ai, b)
		ar = aq + S + S<<(uint(b)%64)&d*(aq&e)
		as = base.I64_rotl(ab^Y, o)
		at = base.I64_rotl(ar^as, l)
		au = ap + at + at<<(uint(b)%64)&d*(ap&e)
		av = base.I64_rotl(au^aq, n)
		cN = av + ar + ar<<(uint(b)%64)&d*(av&e)
		aw = base.I64_rotl(cN^at, o)
		*(*int64)(unsafe.Add(a, uint32(b7))) = aw
		*(*int64)(unsafe.Add(a, uint32(b3))) = cN
		cO = aw + au + au<<(uint(b)%64)&d*(aw&e)
		*(*int64)(unsafe.Add(a, uint32(b1))) = cO
		*(*int64)(unsafe.Add(a, uint32(b9))) = base.I64_rotl(cO^av, b)
		ax = base.I64_rotl(ap^J, b)
		ay = ax + aj + aj<<(uint(b)%64)&d*(ax&e)
		az = base.I64_rotl(ay^T, l)
		aA = as + Z + Z<<(uint(b)%64)&d*(as&e)
		aB = az + aA + aA<<(uint(b)%64)&d*(az&e)
		aC = base.I64_rotl(aB^ax, n)
		cP = aC + ay + ay<<(uint(b)%64)&d*(aC&e)
		aD = base.I64_rotl(cP^az, o)
		*(*int64)(unsafe.Add(a, uint32(b4))) = aD
		*(*int64)(unsafe.Add(a, uint32(ca))) = cP
		cQ = aD + aB + aB<<(uint(b)%64)&d*(aD&e)
		*(*int64)(unsafe.Add(a, uint32(b8))) = cQ
		*(*int64)(unsafe.Add(a, uint32(bY))) = base.I64_rotl(cQ^aC, b)
		aE = base.I64_rotl(aA^aa, b)
		aF = K + aE + aE<<(uint(b)%64)&d*(K&e)
		aG = base.I64_rotl(aF^ak, l)
		aH = aG + U + U<<(uint(b)%64)&d*(aG&e)
		aI = base.I64_rotl(aH^aE, n)
		cR = aI + aF + aF<<(uint(b)%64)&d*(aI&e)
		aJ = base.I64_rotl(cR^aG, o)
		*(*int64)(unsafe.Add(a, uint32(cb))) = aJ
		*(*int64)(unsafe.Add(a, uint32(bZ))) = cR
		cS = aH + aJ + aH<<(uint(b)%64)&d*(aJ&e)
		*(*int64)(unsafe.Add(a, uint32(b5))) = cS
		*(*int64)(unsafe.Add(a, uint32(b6))) = base.I64_rotl(aI^cS, b)
		cd = C + 128
		if cd != bX {
			C = cd
			continue
		}
		break
		break
	}
	D = 0
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		j = k + 1024 + D
		ce = j + 392
		aK = *(*int64)(unsafe.Add(a, uint32(ce)))
		cf = j + 136
		cT = *(*int64)(unsafe.Add(a, uint32(cf)))
		c = 1
		f = 8589934590
		g = 4294967295
		aL = aK + cT + cT<<(uint(c)%64)&f*(aK&g)
		cg = j + 904
		du = *(*int64)(unsafe.Add(a, uint32(cg)))
		p = 32
		aM = base.I64_rotl(aL^du, p)
		ch = j + 648
		cU = *(*int64)(unsafe.Add(a, uint32(ch)))
		aN = aM + cU + cU<<(uint(c)%64)&f*(aM&g)
		q = 40
		aO = base.I64_rotl(aN^aK, q)
		aP = aO + aL + aL<<(uint(c)%64)&f*(aO&g)
		r = 48
		aQ = base.I64_rotl(aP^aM, r)
		ci = j + 264
		aR = *(*int64)(unsafe.Add(a, uint32(ci)))
		cj = j + 8
		cV = *(*int64)(unsafe.Add(a, uint32(cj)))
		aS = aR + cV + cV<<(uint(c)%64)&f*(aR&g)
		ck = j + 776
		dv = *(*int64)(unsafe.Add(a, uint32(ck)))
		aT = base.I64_rotl(aS^dv, p)
		cl = j + 520
		cW = *(*int64)(unsafe.Add(a, uint32(cl)))
		aU = aT + cW + cW<<(uint(c)%64)&f*(aT&g)
		aV = base.I64_rotl(aU^aR, q)
		aW = aV + aS + aS<<(uint(c)%64)&f*(aV&g)
		aX = base.I64_rotl(aW^aT, r)
		aY = aX + aU + aU<<(uint(c)%64)&f*(aX&g)
		aZ = base.I64_rotl(aY^aV, c)
		cm = j + 256
		a0 = *(*int64)(unsafe.Add(a, uint32(cm)))
		cX = *(*int64)(unsafe.Add(a, uint32(j)))
		a1 = a0 + cX + cX<<(uint(c)%64)&f*(a0&g)
		cn = j + 768
		dw = *(*int64)(unsafe.Add(a, uint32(cn)))
		a2 = base.I64_rotl(a1^dw, p)
		co = j + 512
		cY = *(*int64)(unsafe.Add(a, uint32(co)))
		a3 = a2 + cY + cY<<(uint(c)%64)&f*(a2&g)
		a4 = base.I64_rotl(a3^a0, q)
		a5 = a4 + a1 + a1<<(uint(c)%64)&f*(a4&g)
		a6 = aZ + a5 + a5<<(uint(c)%64)&f*(aZ&g)
		a7 = base.I64_rotl(aQ^a6, p)
		cp = j + 384
		a8 = *(*int64)(unsafe.Add(a, uint32(cp)))
		cq = 128
		cr = j + cq
		cZ = *(*int64)(unsafe.Add(a, uint32(cr)))
		a9 = a8 + cZ + cZ<<(uint(c)%64)&f*(a8&g)
		cs = j + 896
		dx = *(*int64)(unsafe.Add(a, uint32(cs)))
		ba = base.I64_rotl(a9^dx, p)
		ct = j + 640
		c0 = *(*int64)(unsafe.Add(a, uint32(ct)))
		bb = ba + c0 + c0<<(uint(c)%64)&f*(ba&g)
		bc = base.I64_rotl(bb^a8, q)
		bd = bc + a9 + a9<<(uint(c)%64)&f*(bc&g)
		be = base.I64_rotl(bd^ba, r)
		bf = be + bb + bb<<(uint(c)%64)&f*(be&g)
		bg = a7 + bf + bf<<(uint(c)%64)&f*(a7&g)
		bh = base.I64_rotl(bg^aZ, q)
		c1 = bh + a6 + a6<<(uint(c)%64)&f*(bh&g)
		*(*int64)(unsafe.Add(a, uint32(j))) = c1
		bi = base.I64_rotl(c1^a7, r)
		*(*int64)(unsafe.Add(a, uint32(cg))) = bi
		c2 = bi + bg + bg<<(uint(c)%64)&f*(bi&g)
		*(*int64)(unsafe.Add(a, uint32(ct))) = c2
		*(*int64)(unsafe.Add(a, uint32(ci))) = base.I64_rotl(bh^c2, c)
		bj = aQ + aN + aN<<(uint(c)%64)&f*(aQ&g)
		bk = base.I64_rotl(bf^bc, c)
		bl = bk + aW + aW<<(uint(c)%64)&f*(bk&g)
		bm = base.I64_rotl(a5^a2, r)
		bn = base.I64_rotl(bl^bm, p)
		bo = bj + bn + bn<<(uint(c)%64)&f*(bj&g)
		bp = base.I64_rotl(bo^bk, q)
		c3 = bp + bl + bl<<(uint(c)%64)&f*(bp&g)
		bq = base.I64_rotl(c3^bn, r)
		*(*int64)(unsafe.Add(a, uint32(cn))) = bq
		*(*int64)(unsafe.Add(a, uint32(cj))) = c3
		c4 = bq + bo + bo<<(uint(c)%64)&f*(bq&g)
		*(*int64)(unsafe.Add(a, uint32(ch))) = c4
		*(*int64)(unsafe.Add(a, uint32(cp))) = base.I64_rotl(c4^bp, c)
		br = base.I64_rotl(bj^aO, c)
		bs = br + bd + bd<<(uint(c)%64)&f*(br&g)
		bt = base.I64_rotl(bs^aX, p)
		bu = bm + a3 + a3<<(uint(c)%64)&f*(bm&g)
		bv = bt + bu + bu<<(uint(c)%64)&f*(bt&g)
		bw = base.I64_rotl(bv^br, q)
		c5 = bw + bs + bs<<(uint(c)%64)&f*(bw&g)
		bx = base.I64_rotl(c5^bt, r)
		*(*int64)(unsafe.Add(a, uint32(ck))) = bx
		*(*int64)(unsafe.Add(a, uint32(cr))) = c5
		c6 = bx + bv + bv<<(uint(c)%64)&f*(bx&g)
		*(*int64)(unsafe.Add(a, uint32(co))) = c6
		*(*int64)(unsafe.Add(a, uint32(ce))) = base.I64_rotl(c6^bw, c)
		by = base.I64_rotl(bu^a4, c)
		bz = aP + by + by<<(uint(c)%64)&f*(aP&g)
		bA = base.I64_rotl(bz^be, p)
		bB = bA + aY + aY<<(uint(c)%64)&f*(bA&g)
		bC = base.I64_rotl(bB^by, q)
		c7 = bC + bz + bz<<(uint(c)%64)&f*(bC&g)
		bD = base.I64_rotl(c7^bA, r)
		*(*int64)(unsafe.Add(a, uint32(cs))) = bD
		*(*int64)(unsafe.Add(a, uint32(cf))) = c7
		c8 = bB + bD + bB<<(uint(c)%64)&f*(bD&g)
		*(*int64)(unsafe.Add(a, uint32(cl))) = c8
		*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_rotl(bC^c8, c)
		cu = D + 16
		if cu != cq {
			D = cu
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, l2, k, int32(1024))
	y = -1024
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		z = y + l2
		E = 1024
		cv = z + E
		dy = *(*int64)(unsafe.Add(a, uint32(cv)))
		A = k + E + y
		dz = *(*int64)(unsafe.Add(a, uint32(A+E)))
		*(*int64)(unsafe.Add(a, uint32(cv))) = dy ^ dz
		cw = 1032
		cx = z + cw
		dA = *(*int64)(unsafe.Add(a, uint32(cx)))
		dB = *(*int64)(unsafe.Add(a, uint32(A+cw)))
		*(*int64)(unsafe.Add(a, uint32(cx))) = dA ^ dB
		cy = 1040
		cz = z + cy
		dC = *(*int64)(unsafe.Add(a, uint32(cz)))
		dD = *(*int64)(unsafe.Add(a, uint32(A+cy)))
		*(*int64)(unsafe.Add(a, uint32(cz))) = dC ^ dD
		cA = 1048
		cB = z + cA
		dE = *(*int64)(unsafe.Add(a, uint32(cB)))
		dF = *(*int64)(unsafe.Add(a, uint32(A+cA)))
		*(*int64)(unsafe.Add(a, uint32(cB))) = dE ^ dF
		cC = y + 32
		if cC != 0 {
			y = cC
			continue
		}
		break
		break
	}
	m.G0 = k + 2048
	m.StepsLeft = h
	return
}
func Fn9838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cv, d, b, aU, cw, ac, cx, f, ad, cy, ae, cz, af, cA, ag, cB int32
	var ah, cC, ai, cD, aj, cE, ak, cF, al, cG, am, cH, an, cI, ao, cJ int32
	var ap, cK, aq, cL, aV, u, cM, g, aW, h, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, cN, ar, bb, cO, cP, cQ, cR, as int32
	var e, bc, cS, at, cT, cU, v, j, w, x, bd, cV, y, cW, cX, be int32
	var cY, cZ, c0, bf, c1, c2, c3, bg, c4, c5, c6, bh, c7, c8, c9, da int32
	var au, db, dc, av, aw, ax, z, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, ay, p, bi, do, A, B, C, bj, dp, D, dq, dr, bk, ds int32
	var dt, du, bl, dv, dw, dx, bm, dy, dz, dA, bn, dB, dC, dD, dE, dF int32
	var bo, dG, dH, dI, az, dJ, dK, dL, dM, dN, bp, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, q, l, r, bq, br, aA, k, bs, dW, dX, dY, bt, dZ int32
	var d0, d1, bu, d2, d3, d4, bv, d5, d6, d7, aB, bw, bx, E, by, d8 int32
	var d9, ea, bz, bA, bB, bC, F, bD, bE, bF, G, H, bG, eb, I, ec int32
	var ed, bH, ee, ef, eg, bI, eh, ei, ej, bJ, ek, el, em, aC, bK, bL int32
	var s, en, eo, ep, bM, bN, bO, n, bP, bQ, J, K, bR, eq, L, er int32
	var es, bS, et, eu, ev, bT, ew, ex, ey, bU, ez, eA, eB, aD, aE, aF int32
	var bV, N, eC, eD, eE, aG, bW, bX, bY, O, bZ, b0, b1, P, Q, b2 int32
	var eF, R, eG, eH, b3, eI, eJ, eK, b4, eL, eM, eN, b5, eO, eP, eQ int32
	var aH, aI, aJ, b6, S, eR, eS, eT, aK, b7, b8, o, b9, ca, T, U int32
	var cb, eU, V, eV, eW, cc, eX, eY, eZ, cd, e0, e1, e2, ce, e3, e4 int32
	var e5, aL, aM, aN, cf, W, e6, e7, e8, aO, cg, ch, ci, X, cj, ck int32
	var cl, Y, Z, cm, e9, aa, fa, fb, cn, fc, fd, fe, co, ff, fg, fh int32
	var cp, fi, fj, fk, aP, aQ, aR, cq, ab, fl, fm, fn, aS, cr, aT, fo int32
	var fp, fq, fr, cs, fs, ft, t int32
	var fu, fv, fw, fx, fy, fz, fA, fB, i, ct, cu, fC, fD int64
	cv = m.G0
	d = cv - 176
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aU = 16
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aU
	fu = *(*int64)(unsafe.Add(a, uint32(b)+68))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	ac = cw + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ac)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	f = 8
	ad = cx + int32(uint32(ac)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(ad)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	ae = cy + int32(uint32(ad)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ae)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	af = cz + int32(uint32(ae)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(af)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	ag = cA + int32(uint32(af)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(ag)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	ah = cB + int32(uint32(ag)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ah)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	ai = cC + int32(uint32(ah)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ai)
	fv = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fv
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fu
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aj = cD + int32(uint32(ai)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aj)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	ak = cE + int32(uint32(aj)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(ak)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	al = cF + int32(uint32(ak)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(al)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	am = cG + int32(uint32(al)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(am)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	an = cH + int32(uint32(am)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(an)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	ao = cI + int32(uint32(an)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ao)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ap = cJ + int32(uint32(ao)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ap)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	aq = cK + int32(uint32(ap)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(aq)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aV = cL + int32(uint32(aq)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aV)
	fw = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fx
	u = b + 60
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cM != aU {
		goto j
	}
	ar = 32
k:
	bb = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	cP = Fn8560(m, cO, d, d+104, d+48, ar)
	a = m.M
	c = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if cP == 0 {
		t = bb
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if cR != ar {
		t = bb
		goto d
	}
	as = b + 28
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e != 0 {
		goto l
	}
m:
	bc = d + e
	fA = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(u))) = fB
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cS != 0 {
		goto n
	}
	bO = 0
	if base.B2i32(l1 == bO)|base.B2i32(l2 == bO) != 0 {
		goto e
	}
	if uint32(l2) < uint32(e) {
		goto o
	}
	n = e
p:
	if 32 < uint32(n) {
		goto e
	}
	if n == 0 {
		goto g
	}
	bP = n & 3
	bQ = 0
	if 4 <= uint32(n) {
		goto q
	}
	aE = bQ
r:
	aF = l1 + aE
	bV = bP
	N = b + aE + 28
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	eE = eC ^ eD
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(eE)
	aG = 1
	bW = bV - aG
	if bW != 0 {
		aF = aF + aG
		bV = bW
		N = N + aG
		goto s
	}
g:
	if uint32(l2) <= uint32(e) {
		goto e
	}
	bX = 16
	bY = l2 - e
	if uint32(bX) <= uint32(bY) {
		goto t
	}
	O = bY
u:
	bZ = 3
	b0 = O & bZ
	b1 = 0
	if uint32(bZ) <= uint32(O-1) {
		goto v
	}
	aI = b1
w:
	aJ = l1 + (aI + e)
	b6 = b0
	S = b + aI + 60
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	eT = eR ^ eS
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(eT)
	aK = 1
	b7 = b6 - aK
	if b7 != 0 {
		aJ = aJ + aK
		b6 = b7
		S = S + aK
		goto x
	}
e:
	b8 = 0
	if base.B2i32(l3 == b8)|base.B2i32(l4 == b8) != 0 {
		goto c
	}
	if uint32(l4) < uint32(e) {
		goto y
	}
	o = e
z:
	if 32 < uint32(o) {
		goto c
	}
	if o == 0 {
		goto h
	}
	b9 = o & 3
	ca = 0
	if 4 <= uint32(o) {
		goto A
	}
	aM = ca
B:
	aN = l3 + aM
	cf = b9
	W = b + aM + 28
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	e8 = e6 ^ e7
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(e8)
	aO = 1
	cg = cf - aO
	if cg != 0 {
		aN = aN + aO
		cf = cg
		W = W + aO
		goto C
	}
h:
	if uint32(l4) <= uint32(e) {
		goto c
	}
	ch = 16
	ci = l4 - e
	if uint32(ch) <= uint32(ci) {
		goto D
	}
	X = ci
E:
	cj = 3
	ck = X & cj
	cl = 0
	if uint32(cj) <= uint32(X-1) {
		goto F
	}
	aQ = cl
G:
	aR = l3 + (aQ + e)
	cq = ck
	ab = b + aQ + 60
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fn = fl ^ fm
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(fn)
	aS = 1
	cr = cq - aS
	if cr != 0 {
		aR = aR + aS
		cq = cr
		ab = ab + aS
		goto H
	}
c:
	aT = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	fp = Fn8559(m, fo, aT, as, aT, -1)
	a = m.M
	c = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	if fp == 0 {
		t = aT
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = 0
	m.StepsLeft = c - 1
	fs = Fn8559(m, fr, cs, as, cs, -1)
	a = m.M
	c = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	t = base.B2i32(fs != 0)
d:
	m.G0 = d + 176
	m.StepsLeft = c
	return t
j:
	g = 255
	aW = ac&g + 1
	h = 8
	aX = ad&g + int32(uint32(aW)>>(uint(h)%32))
	aY = ae&g + int32(uint32(aX)>>(uint(h)%32))
	aZ = af&g + int32(uint32(aY)>>(uint(h)%32))
	a0 = ag&g + int32(uint32(aZ)>>(uint(h)%32))
	a1 = ah&g + int32(uint32(a0)>>(uint(h)%32))
	a2 = ai&g + int32(uint32(a1)>>(uint(h)%32))
	a3 = aj&g + int32(uint32(a2)>>(uint(h)%32))
	a4 = ak&g + int32(uint32(a3)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(a4)
	a5 = al&g + int32(uint32(a4)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(a5)
	a6 = am&g + int32(uint32(a5)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(a6)
	a7 = an&g + int32(uint32(a6)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(a7)
	a8 = ao&g + int32(uint32(a7)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(a8)
	a9 = ap&g + int32(uint32(a8)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(a9)
	ba = aq&g + int32(uint32(a9)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ba)
	cN = aV + int32(uint32(ba)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(a3)
	fy = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = fz
	ar = 48
	goto k
b:
	m.StepsLeft = c
	return 0
l:
	base.MemoryCopy(m, as, d, e)
	goto m
n:
	if l1|l3|l5 == 0 {
		goto f
	}
	at = 16
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = at
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = i
	cT = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+147)) = uint8(cT)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+131)) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = at
	if e == at {
		goto I
	}
	v = 48
J:
	j = b + 96
	w = 0
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = b + w
	bd = x + 96
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	y = d + 112 + w
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cX = cV ^ cW
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cX)
	be = x + 97
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	c0 = cY ^ cZ
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(c0)
	bf = x + 98
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	c3 = c1 ^ c2
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(c3)
	bg = x + 99
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	c6 = c4 ^ c5
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(c6)
	bh = w + 4
	if v != bh {
		w = bh
		goto K
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	c8 = Fn8560(m, c7, j, d+172, j, v)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 == 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if da != v {
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(au)
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 8
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dc = db + 16
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(dc)
	if l5 != 0 {
		goto L
	}
	av = au
M:
	if l3 != 0 {
		goto N
	}
	aw = 0
O:
	if l1 != 0 {
		goto P
	}
	ax = 0
Q:
	z = av + (aw + ax)
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(z)
	dd = int32(uint32(z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dd)
	de = int32(uint32(z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(de)
	df = int32(uint32(z) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(df)
	m.StepsLeft = c - 1
	dg = Fn9839(m, b, l1, ax)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	if dg == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	di = Fn9839(m, b, l5, av)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	if di == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dk = Fn9839(m, b, l3, aw)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	if dk == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dm = Fn9839(m, b, 57242872, 1)
	a = m.M
	c = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	if dm == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay != 0 {
		goto R
	}
S:
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = 0
	m.StepsLeft = c - 1
	dG = Fn8559(m, dF, bo, j, bo, -1)
	a = m.M
	c = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	if dG == 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	az = d + 108
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	dK = Fn8560(m, dI, j, az, j+dJ, 16)
	a = m.M
	c = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	if dK == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if dM != 16 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = b + 112
	m.StepsLeft = c - 1
	dO = Fn8560(m, dN, bp, az, j, 16)
	a = m.M
	c = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	if dO == 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if dQ != 16 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dR == 16 {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	dT = Fn8560(m, dS, b+128, az, bp, 16)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	if dT == 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if dV == 16 {
		goto f
	}
a:
	t = 0
	goto d
f:
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if q == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(q) < uint32(l) {
		goto T
	}
	r = l
U:
	if 32 < uint32(r) {
		goto c
	}
	if l == 0 {
		goto i
	}
	bq = r & 3
	br = 0
	if 4 <= uint32(r) {
		goto V
	}
	bw = br
W:
	bx = bq
	E = b + bw + 96
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = E - 68
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ea = d8 ^ d9
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ea)
	bz = 1
	bA = bx - bz
	if bA != 0 {
		bx = bA
		E = E + bz
		goto X
	}
i:
	if uint32(q) <= uint32(l) {
		goto c
	}
	bB = 16
	bC = q - l
	if uint32(bB) <= uint32(bC) {
		goto Y
	}
	F = bC
Z:
	bD = 3
	bE = F & bD
	bF = 0
	if uint32(bD) <= uint32(F-1) {
		goto aa
	}
	bK = bF
ab:
	bL = bE
	s = b + bK + 60
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l+s+36))))
	ep = en ^ eo
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ep)
	bM = 1
	bN = bL - bM
	if bN != 0 {
		bL = bN
		s = s + bM
		goto ac
	}
	goto c
I:
	v = 32
	goto J
L:
	av = l6
	goto M
N:
	aw = l4
	goto O
P:
	ax = l2
	goto Q
R:
	p = b + 76
	bi = 16 - ay
	if bi != 0 {
		goto ad
	}
ae:
	ct = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = ct
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if do != 16 {
		goto af
	}
	A = 32
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 16
	B = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = b + B
	bj = C + 96
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	D = d + 112 + B
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	dr = dp ^ dq
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(dr)
	bk = C + 97
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	du = ds ^ dt
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(du)
	bl = C + 98
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	dx = dv ^ dw
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(dx)
	bm = C + 99
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	dA = dy ^ dz
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dA)
	bn = B + 4
	if A != bn {
		B = bn
		goto ah
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	dC = Fn8560(m, dB, j, d+172, j, A)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	if dC == 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if dE != A {
		goto a
	}
	goto S
ad:
	base.MemoryFill(m, p+ay, int32(0), bi)
	goto ae
af:
	fC = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = fD
	A = 48
	goto ag
T:
	r = q
	goto U
V:
	aA = br
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = b + aA
	bs = k + 28
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(k+96))))
	dY = dW ^ dX
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(dY)
	bt = k + 29
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+97))))
	d1 = dZ ^ d0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(d1)
	bu = k + 30
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+98))))
	d4 = d2 ^ d3
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(d4)
	bv = k + 31
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+99))))
	d7 = d5 ^ d6
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(d7)
	aB = aA + 4
	if r&60 != aB {
		aA = aB
		goto ai
	}
	if bq == 0 {
		goto i
	}
	bw = aB
	goto W
Y:
	F = bB
	goto Z
aa:
	G = bF
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = b + G
	bG = H + 60
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	I = l + b + G
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(I+96))))
	ed = eb ^ ec
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(ed)
	bH = H + 61
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(I+97))))
	eg = ee ^ ef
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(eg)
	bI = H + 62
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(I+98))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(ej)
	bJ = H + 63
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(I+99))))
	em = ek ^ el
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(em)
	aC = G + 4
	if F&28 != aC {
		G = aC
		goto aj
	}
	if bE == 0 {
		goto c
	}
	bK = aC
	goto ab
o:
	n = l2
	goto p
q:
	J = bQ
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = b + J
	bR = K + 28
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	L = l1 + J
	er = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	es = eq ^ er
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(es)
	bS = K + 29
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	ev = et ^ eu
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(ev)
	bT = K + 30
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ey = ew ^ ex
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(ey)
	bU = K + 31
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	eB = ez ^ eA
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(eB)
	aD = J + 4
	if n&60 != aD {
		J = aD
		goto ak
	}
	if bP == 0 {
		goto g
	}
	aE = aD
	goto r
t:
	O = bX
	goto u
v:
	P = b1
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = b + P
	b2 = Q + 60
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	R = l1 + e + P
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	eH = eF ^ eG
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(eH)
	b3 = Q + 61
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	eK = eI ^ eJ
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(eK)
	b4 = Q + 62
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	eN = eL ^ eM
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(eN)
	b5 = Q + 63
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	eQ = eO ^ eP
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(eQ)
	aH = P + 4
	if O&28 != aH {
		P = aH
		goto al
	}
	if b0 == 0 {
		goto e
	}
	aI = aH
	goto w
y:
	o = l4
	goto z
A:
	T = ca
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = b + T
	cb = U + 28
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	V = l3 + T
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	eW = eU ^ eV
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(eW)
	cc = U + 29
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	eZ = eX ^ eY
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(eZ)
	cd = U + 30
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	e2 = e0 ^ e1
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(e2)
	ce = U + 31
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	e5 = e3 ^ e4
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(e5)
	aL = T + 4
	if o&60 != aL {
		T = aL
		goto am
	}
	if b9 == 0 {
		goto h
	}
	aM = aL
	goto B
D:
	X = ch
	goto E
F:
	Y = cl
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = b + Y
	cm = Z + 60
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	aa = l3 + e + Y
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	fb = e9 ^ fa
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(fb)
	cn = Z + 61
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	fe = fc ^ fd
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(fe)
	co = Z + 62
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	fh = ff ^ fg
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(fh)
	cp = Z + 63
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	fk = fi ^ fj
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(fk)
	aP = Y + 4
	if X&28 != aP {
		Y = aP
		goto an
	}
	if ck == 0 {
		goto c
	}
	aQ = aP
	goto G
}
func Fn12090(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, cu, g, aS, ap, cv, P, cw, aT, aU, cx, aV, cy, Q, aW, aX int32
	var cz, aY, aZ, R, a0, cA, a1, a2, cB, a3, cC, S, a4, cD, a5, a6 int32
	var cE, T, aq, cF, cG, a7, cH, cI, U, V, W, ar, as, at, au, cJ int32
	var x, a8, a9, d, cK, av, cL, ba, bb, bc, e, cM, C, cN, bd, cO int32
	var k, cP, be, n, cQ, aw, ax, cR, cS, cT, cU, cV, cW, cX, cY, c int32
	var cZ, c0, bf, c1, c2, c3, bg, c4, bh, c5, c6, c7, c8, bi, c9, bj int32
	var da, ay, X, db, bk, dc, bl, bm, dd, de, bn, df, dg, dh, di, dj int32
	var l, D, dk, dl, dm, dn, do, E, az, dp, dq, bo, bp, F, aA, dr int32
	var ds, dt, f, aB, du, Y, bq, br, dv, dw, dx, bs, dy, aC, bt, dz int32
	var dA, dB, bu, dC, dD, dE, q, dF, bv, G, aD, dG, dH, dI, Z, aE int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, bw, bx, by, bz, dR, bA, dS, dT int32
	var r, bB, dU, dV, dW, dX, bC, bD, dY, dZ, d0, d1, aa, d2, d3, d4 int32
	var d5, d6, d7, aF, ab, d8, d9, ea, eb, ec, bE, ed, ee, aG, ef, eg int32
	var eh, ei, ej, ek, el, bF, bG, bH, bI, bJ, em, i, ac, h, en, o int32
	var eo, bK, H, ep, aH, eq, aI, er, bL, es, bM, bN, et, eu, bO, ev int32
	var bP, ew, bQ, ex, p, ey, ez, eA, bR, eB, eC, bS, eD, eE, bT, eF int32
	var eG, eH, eI, eJ, aJ, eK, eL, eM, eN, eO, eP, bU, eQ, eR, eS, eT int32
	var bV, eU, bW, eV, bX, eW, eX, eY, eZ, aK, aL, e0, e1, e2, e3, e4 int32
	var e5, bY, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, aM int32
	var fj, fk, bZ, I, fl, b0, fm, b1, b2, fn, fo, b3, fp, b4, J, u int32
	var fq, fr, fs, b5, ft, fu, fv, fw, fx, b6, b7, aN, fy, fz, fA, b8 int32
	var fB, fC, fD, fE, fF, b9, fG, aO, fH, ca, fI, cb, y, fJ, fK, fL int32
	var cc, fM, cd, fN, fO, ad, z, fP, A, fQ, fR, ce, fS, cf, fT, fU int32
	var fV, fW, cg, fX, fY, fZ, f0, f1, f2, f3, f4, f5, ch, f6, f7, f8 int32
	var f9, ga, ci, gb, gc, gd, ge, gf, gg, gh, gi, gj, cj, ae, af, ag int32
	var ah, gk, ck, gl, gm, j, gn, gp, gq, cl, gr, cm, s, cn, gs, co int32
	var K, cp, gt, gu, cq, gv, aP, gw, gx, cr, gy, gz, v, cs, aQ, gA int32
	var gB, gC, gD, aR, ai, aj, ak, al, am, an, ao, gE, gF, L, N, O int32
	var B, w, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, ct int32
	_, _, _, _, _, _, _ = eG, eI, eR, eW, gH, gJ, gL
	t = 0
	cu = m.G0
	g = cu - 16
	m.G0 = g
	aS = 1
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = aS
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = t
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ap-6) <= 4294967292 {
		goto H
	}
	P = l0 + 48
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cw != 6 {
		goto I
	}
	aV = *(*int32)(unsafe.Add(b, uint32(P)))
	if aV != 0 {
		Q = aV
		goto p
	}
	cy = *(*int32)(unsafe.Add(b, 12))
	aY = cy
	aZ = 0
J:
	R = l0 - -64
	a0 = 16
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if cA != 6 {
		goto K
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(R)))
	if a3 != 0 {
		S = a3
		goto q
	}
	cC = *(*int32)(unsafe.Add(b, 12))
	a5 = cC
	a6 = 0
L:
	if ap == 3 {
		x = 0
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if cE != 1 {
		goto M
	}
	T = 0
N:
	if ap != 5 {
		x = T
		goto e
	}
	aq = l0 + 112
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if cF == 4 {
		goto O
	}
	a7 = 5
	m.StepsLeft = a - 1
	cH = Fn717(m, aq, g+8, a7)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		x = T
		goto e
	}
	U = a7
	V = aq
	W = 0
j:
	ar = U
	as = V
	at = W
	au = 9
r:
	m.StepsLeft = a - 1
	Fn693(m, au, ar, 0, at, as)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ct = g
P:
	m.G0 = ct + 16
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	a8 = l0 + 80
	a9 = 0
	m.StepsLeft = a - 1
	d = Fn11831(m, a8, g+15, 3, a9, a9)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if d == 0 {
		goto Q
	}
	if x != 0 {
		goto R
	}
	ba = a8
S:
	bb = 0
	if x != 0 {
		goto T
	}
	bc = 3
U:
	m.StepsLeft = a - 1
	e = Fn11840(m, ba, bb, 9076941, bb, bc)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if e == 0 {
		goto V
	}
	m.StepsLeft = a - 1
	k = Fn11844(m, aZ+16, aY, 1, 8558653)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if k != 0 {
		goto W
	}
	be = e
X:
	aw = be
	ax = 0
s:
	L = aw
	N = ax
	O = 0
	B = d
	w = g
f:
	gG = *(*int32)(unsafe.Add(b, uint32(w)+4))
	m.StepsLeft = a - 1
	gH = Fn6331(m, gG)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gJ = Fn6331(m, N)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gL = Fn6331(m, O)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	if B == 0 {
		goto t
	}
	gN = int32(*(*uint8)(unsafe.Add(b, uint32(w)+15)))
	if gN&1 == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn7823(m, B)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
t:
	m.StepsLeft = a - 1
	Fn8248(m, L)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	ct = w
	goto P
H:
	m.StepsLeft = a - 1
	Fn692(m, 3, 5)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		ar = t
		as = t
		at = t
		au = aS
		goto r
	}
a:
	m.StepsLeft = a
	return
p:
	aW = 16
	aX = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	m.StepsLeft = a - 1
	cz = Fn24556(m, Q+aW)
	b = m.M
	a = m.StepsLeft
	if aX == cz {
		aY = aX
		aZ = Q
		goto J
	}
	U = 1
	V = P
	W = aW
	goto j
I:
	aT = 1
	m.StepsLeft = a - 1
	aU = Fn710(m, P, aT)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aU != 0 {
		Q = aU
		goto p
	}
	U = aT
	V = P
	W = 16
	goto j
q:
	a4 = *(*int32)(unsafe.Add(b, uint32(S)+12))
	m.StepsLeft = a - 1
	cD = Fn24556(m, S+16)
	b = m.M
	a = m.StepsLeft
	if a4 == cD {
		a5 = a4
		a6 = S
		goto L
	}
	ar = 2
	as = R
	at = a0
	au = 9
	goto r
K:
	a1 = 2
	m.StepsLeft = a - 1
	a2 = Fn710(m, R, a1)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if a2 == 0 {
		U = a1
		V = R
		W = a0
		goto j
	}
	S = a2
	goto q
M:
	T = l0 + 96
	goto N
O:
	cG = *(*int32)(unsafe.Add(b, uint32(aq)))
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = cG
	x = T
	goto e
Y:
	cR = *(*int32)(unsafe.Add(b, uint32(g)+8))
	switch cR {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
	}
	m.StepsLeft = a - 1
	Fn700(m, 5, 8448122, 0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	L = e
	N = k
	O = n
	B = d
	w = g
	goto f
W:
	m.StepsLeft = a - 1
	n = Fn11844(m, a6+16, a5, 2, 8416932)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if n != 0 {
		goto Y
	}
	aw = e
	ax = k
	goto s
Q:
	av = 0
	m.StepsLeft = a - 1
	Fn24281(m, av, 2, 8757783, av)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	be = av
	goto X
R:
	ba = x
	goto S
T:
	bc = 4
	goto U
V:
	C = 0
	cN = *(*int32)(unsafe.Add(b, _consts[40]))
	if cN != 0 {
		L = C
		N = C
		O = C
		B = d
		w = g
		goto f
	}
	bd = 0
	m.StepsLeft = a - 1
	Fn24281(m, bd, 2, 8404252, bd)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aw = C
	ax = C
	goto s
k:
	if c == 0 {
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	bf = Fn6585(m, c0)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if base.B2i32(bf == 23)|base.B2i32(bf == 1059) == 0 {
		goto ad
	}
	m.StepsLeft = a - 1
	bh = Fn11970(m, c)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bh != 0 {
		goto ae
	}
af:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8440023)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 127, bi, bi)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ai = c
	aj = e
	ak = k
	al = n
	am = d
	an = g
	ao = 0
l:
	if ao != 0 {
		goto ag
	}
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
ah:
	m.StepsLeft = a - 1
	Fn11965(m, ai)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	L = aj
	N = ak
	O = al
	B = am
	w = an
	goto f
Z:
	m.StepsLeft = a - 1
	cX = Fn12004(m, k)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	c = cX
	goto k
aa:
	m.StepsLeft = a - 1
	cU = Fn12005(m, k, g+4)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	c = cU
	goto k
ab:
	m.StepsLeft = a - 1
	cS = Fn12003(m, k)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	c = cS
	goto k
ac:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	L = e
	N = k
	O = n
	B = d
	w = g
	goto f
ad:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434847)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bg = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 146, bg, bg)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ai = c
	aj = e
	ak = k
	al = n
	am = d
	an = g
	ao = 0
	goto l
ai:
	m.StepsLeft = a - 1
	bj = Fn11951(m, c)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(b, uint32(bj)+36)) = base.B2i32(d == ay)
	*(*int32)(unsafe.Add(b, uint32(bj)+32)) = ay
	if e|d|n == ay {
		aR = 1
		goto u
	}
	if e != 0 {
		goto aj
	}
ak:
	cs = 0
	m.StepsLeft = a - 1
	aQ = Fn11972(m, c, cs)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if aQ == 0 {
		ai = c
		aj = e
		ak = k
		al = n
		am = d
		an = g
		ao = cs
		goto l
	}
	m.StepsLeft = a - 1
	gB = Fn11948(m, n, aQ, 0)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6356(m, aQ)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	aR = gB
u:
	ai = c
	aj = e
	ak = k
	al = n
	am = d
	an = g
	ao = aR
	goto l
ae:
	c6 = *(*int32)(unsafe.Add(b, uint32(bh)))
	if c6 != 0 {
		goto ai
	}
	goto af
aj:
	X = 0
	db = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	bk = Fn6585(m, db)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bk == 1059 {
		goto al
	}
	bl = X
am:
	if bk == 23 {
		goto an
	}
	bm = bl
ao:
	switch bm - 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8688633)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bn = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 107, bn, bn)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	l = 0
v:
	m.StepsLeft = a - 1
	D = Fn11951(m, c)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if D == 0 {
		E = t
		goto w
	}
	dl = *(*int32)(unsafe.Add(b, uint32(D)+16))
	dm = *(*int32)(unsafe.Add(b, uint32(D)+20))
	m.StepsLeft = a - 1
	Fn11765(m, dl, dm, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(D)+16)) = 0
	if l == 0 {
		E = t
		goto w
	}
	do = *(*int32)(unsafe.Add(b, uint32(D)+32))
	E = base.B2i32(do != 0)
w:
	m.StepsLeft = a - 1
	az = Fn11953(m, e)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if az != -1 {
		goto ar
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8551749)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 125, cr, cr)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	v = 0
c:
	if v == 0 {
		aR = X
		goto u
	}
	goto ak
aq:
	di = *(*int32)(unsafe.Add(b, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(b, uint32(di)+8))
	l = dj
	goto v
ap:
	dg = *(*int32)(unsafe.Add(b, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(b, uint32(dg)+8))
	l = dh
	goto v
al:
	bl = 2
	goto am
an:
	bm = 1
	goto ao
x:
	m.StepsLeft = a - 1
	Fn11742(m)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	v = 1
	goto c
ar:
	if l == 0 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(b, uint32(l)))
	bo = dq
at:
	if 0 < bo {
		goto au
	}
	cp = X
av:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8551749)
	b = m.M
	a = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 132, cq, cq)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aP = cp
y:
	v = aP
	goto c
as:
	bo = -1
	goto at
au:
	bp = X
	F = t
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 0
	if base.B2i32(l == aA)|base.B2i32(F < aA) != 0 {
		f = aA
		goto z
	}
	dr = *(*int32)(unsafe.Add(b, uint32(l)))
	if dr <= F {
		f = 0
		goto z
	}
	ds = *(*int32)(unsafe.Add(b, uint32(l)+4))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+F<<2)))
	f = dt
z:
	aB = *(*int32)(unsafe.Add(b, uint32(f)))
	du = m.G0
	Y = du - 16
	m.G0 = Y
	bq = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if bq == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(b, uint32(bq)+92))
	if br == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	dv = m.T0[br].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 11, aB, Y+12)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv <= 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	aC = dx
A:
	m.G0 = Y + 16
	if aC == 0 {
		s = bp
		goto d
	}
	if aB == 1 {
		goto ax
	}
	if d != 0 {
		goto ay
	}
az:
	bI = 0
	bJ = *(*int32)(unsafe.Add(b, uint32(e)+28))
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = bJ + 1
	if base.B2i32(bI < bJ) == 0 {
		v = bI
		goto c
	}
	m.StepsLeft = a - 1
	Fn11955(m, f, e)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i = 0
	ac = m.G0
	h = ac + -64
	m.G0 = h
	en = *(*int32)(unsafe.Add(b, uint32(f)))
	switch en {
	case 0:
		goto aA
	default:
	case 2:
		goto aB
	case 3:
		goto aC
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434617)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	ci = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 155, ci, ci)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	j = i
b:
	m.G0 = h - -64
	m.StepsLeft = a - 1
	Fn11955(m, f, 0)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if d != 0 {
		goto aD
	}
	cm = 1
	if base.B2i32(0 < j)&(E|base.B2i32(az != 0)) != 0 {
		aP = cm
		goto y
	}
	s = cm
d:
	cn = F + 1
	if l == 0 {
		goto aE
	}
	gs = *(*int32)(unsafe.Add(b, uint32(l)))
	co = gs
aF:
	if cn < co {
		bp = s
		F = cn
		goto aw
	}
	K = 0
	if E|(base.B2i32(s == K)|base.B2i32(d|az != K)) == K {
		goto x
	}
	if s != 0 {
		aP = K
		goto y
	}
	cp = K
	goto av
m:
	m.StepsLeft = a - 1
	bs = Fn11953(m, e)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if bs < 0 {
		aC = 0
		goto A
	}
	aC = base.B2i32(aB == bs)
	goto A
ax:
	bt = 1
	dz = *(*int32)(unsafe.Add(b, uint32(f)))
	if dz != bt {
		goto aG
	}
	dD = *(*int32)(unsafe.Add(b, uint32(f)+4))
	dE = *(*int32)(unsafe.Add(b, uint32(dD)+16))
	q = dE
aH:
	if q == 0 {
		goto aI
	}
	dF = *(*int32)(unsafe.Add(b, uint32(q)))
	bv = dF
aJ:
	if bv <= 0 {
		s = bt
		goto d
	}
	G = 0
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 0
	if base.B2i32(q == aD)|base.B2i32(G < aD) != 0 {
		Z = aD
		goto B
	}
	dG = *(*int32)(unsafe.Add(b, uint32(q)))
	if dG <= G {
		Z = 0
		goto B
	}
	dH = *(*int32)(unsafe.Add(b, uint32(q)+4))
	dI = *(*int32)(unsafe.Add(b, uint32(dH+G<<2)))
	Z = dI
B:
	if d == 0 {
		goto C
	}
	aE = *(*int32)(unsafe.Add(b, uint32(Z)))
	dJ = *(*int32)(unsafe.Add(b, uint32(aE)))
	switch dJ {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
		bw = -1
	}
aN:
	bx = bw
aO:
	if bx == 0 {
		goto C
	}
	by = 1
	bz = G + by
	if q == 0 {
		goto aP
	}
	dR = *(*int32)(unsafe.Add(b, uint32(q)))
	bA = dR
aQ:
	if bz < bA {
		G = bz
		goto aK
	}
	s = by
	goto d
aG:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8496235)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bu = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 181, bu, bu)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	q = 0
	goto aH
aI:
	bv = -1
	goto aJ
aR:
	m.StepsLeft = a - 1
	Fn11942(m, f, e)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = m.G0
	r = dT - 16
	m.G0 = r
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = 0
	bB = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	dU = *(*int32)(unsafe.Add(b, uint32(bB)+8))
	dV = *(*int32)(unsafe.Add(b, uint32(bB)))
	m.StepsLeft = a - 1
	dW = Fn11950(m, f, 1)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto aS
	}
	bD = 0
	dY = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	dZ = Fn11944(m, r+12, r+8, dU, dV, dY, bD)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto aT
	}
	m.StepsLeft = a - 1
	aa = Fn11951(m, c)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(aa)+16))
	d4 = *(*int32)(unsafe.Add(b, uint32(aa)+20))
	m.StepsLeft = a - 1
	Fn11765(m, d3, d4, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(r)+12))
	*(*int32)(unsafe.Add(b, uint32(aa)+16)) = d6
	d7 = *(*int32)(unsafe.Add(b, uint32(r)+8))
	*(*int32)(unsafe.Add(b, uint32(aa)+20)) = d7
	aF = bD
	ab = 1
D:
	m.StepsLeft = a - 1
	Fn11763(m, aF, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	m.G0 = r + 16
	m.StepsLeft = a - 1
	Fn11942(m, f, 0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if ab <= 0 {
		goto aU
	}
aV:
	v = base.B2i32(0 < ab)
	goto c
C:
	goto aR
aM:
	dN = *(*int32)(unsafe.Add(b, uint32(aE)+4))
	dO = *(*int32)(unsafe.Add(b, uint32(dN)))
	m.StepsLeft = a - 1
	dP = Fn11982(m, dO, d)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bw = dP
	goto aN
aL:
	dK = *(*int32)(unsafe.Add(b, uint32(aE)+4))
	m.StepsLeft = a - 1
	dL = Fn11981(m, dK, d)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bx = dL
	goto aO
aP:
	bA = -1
	goto aQ
aS:
	bC = 0
	aF = bC
	ab = bC
	goto D
aT:
	d1 = *(*int32)(unsafe.Add(b, uint32(r)+12))
	aF = d1
	ab = 0
	goto D
aU:
	if d == 0 {
		s = 1
		goto d
	}
	goto aV
ay:
	ea = *(*int32)(unsafe.Add(b, uint32(f)))
	if ea != 0 {
		goto aW
	}
	ee = *(*int32)(unsafe.Add(b, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(b, uint32(ee)+4))
	ef = *(*int32)(unsafe.Add(b, uint32(aG)))
	switch ef {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		bF = -1
	}
aZ:
	bG = bF
a0:
	bH = bG
a1:
	if bH != 0 {
		s = 1
		goto d
	}
	goto az
aW:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8561464)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 124, bE, bE)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bH = -2
	goto a1
aY:
	ej = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	m.StepsLeft = a - 1
	ek = Fn11982(m, ej, d)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bF = ek
	goto aZ
aX:
	eg = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	m.StepsLeft = a - 1
	eh = Fn11981(m, eg, d)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bG = eh
	goto a0
g:
	m.StepsLeft = a - 1
	Fn8551(m, ag)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ck = 0
	m.StepsLeft = a - 1
	Fn11765(m, ae, ah, 9076941, ck)
	b = m.M
	a = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8553(m, af)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	j = ck
	goto b
E:
	cj = 0
	ae = i
	af = cj
	ag = cj
	ah = i
	goto g
a2:
	gc = *(*int32)(unsafe.Add(b, uint32(h)))
	gd = *(*int32)(unsafe.Add(b, uint32(h)+60))
	*(*int32)(unsafe.Add(b, uint32(h))) = gc + gd
	ge = *(*int32)(unsafe.Add(b, uint32(J)+16))
	gf = *(*int32)(unsafe.Add(b, uint32(J)+20))
	m.StepsLeft = a - 1
	Fn11765(m, ge, gf, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(J)+16)) = z
	gh = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(J)+20)) = gh
	m.StepsLeft = a - 1
	Fn8551(m, y)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8553(m, A)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	j = 1
	goto b
aC:
	m.StepsLeft = a - 1
	f7 = Fn11947(m, c, f, 0)
	b = m.M
	a = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	j = f7
	goto b
aB:
	bZ = 0
	*(*int32)(unsafe.Add(b, uint32(h)+60)) = bZ
	if c != 0 {
		goto a3
	}
	I = bZ
a4:
	fl = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	b0 = Fn6585(m, fl)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if b0 == 1059 {
		goto a5
	}
	b1 = 0
a6:
	if b0 == 23 {
		goto a7
	}
	b2 = b1
a8:
	switch b2 - 1 {
	case 0, 1:
		goto a9
	default:
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8688633)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	b3 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 107, b3, b3)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	j = i
	goto b
aA:
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	eo = *(*int32)(unsafe.Add(b, uint32(o)+20))
	bK = 0
	*(*int32)(unsafe.Add(b, uint32(h)+60)) = bK
	if c != 0 {
		goto ba
	}
	H = bK
bb:
	if H == 0 {
		goto bc
	}
	ep = *(*int32)(unsafe.Add(b, uint32(H)))
	aH = ep
bd:
	if H == 0 {
		goto be
	}
	eq = *(*int32)(unsafe.Add(b, uint32(H)+4))
	aI = eq
bf:
	er = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	bL = Fn6585(m, er)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if bL == 1059 {
		goto bg
	}
	bM = 0
bh:
	if bL == 23 {
		goto bi
	}
	bN = bM
bj:
	switch bN - 1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8688633)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 107, bO, bO)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	p = i
h:
	ey = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if ey == 0 {
		goto bm
	}
	eC = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(b, uint32(eC)+12))
	eD = *(*int32)(unsafe.Add(b, uint32(bS)+36))
	if eD == 0 {
		aK = i
		goto n
	}
	eE = *(*int32)(unsafe.Add(b, uint32(bS)+32))
	if eE != 0 {
		aK = i
		goto n
	}
	bT = *(*int32)(unsafe.Add(b, uint32(p)+4))
	eF = *(*int32)(unsafe.Add(b, uint32(bT)))
	m.StepsLeft = a - 1
	eG = Fn6584(m, h, 50, eF, 0)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eI = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn8576(m, aH, h, aI)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if aJ != 0 {
		bX = aJ
		goto F
	}
	eL = *(*int32)(unsafe.Add(b, uint32(bT)))
	m.StepsLeft = a - 1
	eM = Fn6585(m, eL)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eO = Fn6577(m, eM)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bU = Fn8036(m, eO)
	b = m.M
	a = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if bU != 0 {
		bX = bU
		goto F
	}
	m.StepsLeft = a - 1
	eR = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bV = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, bV, 8434659)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bW = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 148, bW, bW)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	j = bV
	goto b
ba:
	H = c + 8
	goto bb
bc:
	aH = 0
	goto bd
be:
	aI = 0
	goto bf
bl:
	bQ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bQ == 0 {
		p = i
		goto h
	}
	ex = *(*int32)(unsafe.Add(b, uint32(bQ)+12))
	p = ex
	goto h
bk:
	bP = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bP == 0 {
		p = i
		goto h
	}
	ew = *(*int32)(unsafe.Add(b, uint32(bP)+12))
	p = ew
	goto h
bg:
	bM = 2
	goto bh
bi:
	bN = 1
	goto bj
bm:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434659)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bR = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 133, bR, bR)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	j = i
	goto b
n:
	m.StepsLeft = a - 1
	aL = Fn8428(m, aH, eo, aI)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = aL
	if aL == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	e1 = Fn7970(m, aL)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 <= 0 {
		goto i
	}
	m.StepsLeft = a - 1
	e3 = Fn11950(m, f, 1)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto i
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(o)+24))
	bY = *(*int32)(unsafe.Add(b, uint32(o)+12))
	e6 = *(*int32)(unsafe.Add(b, uint32(bY)+8))
	e7 = *(*int32)(unsafe.Add(b, uint32(bY)))
	m.StepsLeft = a - 1
	e8 = Fn7972(m, e5, ac+-4, ac+-8, aK, e6, e7)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 <= 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(b, uint32(p)+16))
	fb = *(*int32)(unsafe.Add(b, uint32(p)+20))
	m.StepsLeft = a - 1
	Fn11765(m, fa, fb, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(b, uint32(h)+60))
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = fd
	fe = *(*int32)(unsafe.Add(b, uint32(h)+56))
	*(*int32)(unsafe.Add(b, uint32(p)+20)) = fe
	ff = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a - 1
	Fn8427(m, ff)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = 0
	j = 1
	goto b
F:
	m.StepsLeft = a - 1
	eW = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(b, uint32(bX)+8))
	m.StepsLeft = a - 1
	Fn8551(m, aJ)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aK = eY
	goto n
i:
	fh = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a - 1
	Fn8427(m, fh)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = aM
	fj = *(*int32)(unsafe.Add(b, uint32(h)+60))
	m.StepsLeft = a - 1
	Fn11763(m, fj, 9076941, aM)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	j = aM
	goto b
a3:
	I = c + 8
	goto a4
a9:
	b4 = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if b4 == 0 {
		j = i
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(b4)+12))
	if J == 0 {
		j = i
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	fq = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if fq == 0 {
		goto bn
	}
	fu = *(*int32)(unsafe.Add(b, uint32(u)+8))
	fv = *(*int32)(unsafe.Add(b, uint32(fu)))
	m.StepsLeft = a - 1
	fw = Fn6585(m, fv)
	b = m.M
	a = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	b6 = fw - 788
	b7 = 3
	if uint32(b6) < uint32(b7) {
		goto bo
	}
	aN = 0
bp:
	fy = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if aN != fy {
		goto bq
	}
	fC = *(*int32)(unsafe.Add(b, uint32(u)+12))
	fD = *(*int32)(unsafe.Add(b, uint32(fC)))
	if fD <= 15 {
		goto br
	}
	switch aN - 16 {
	case 0:
		aO = 8861021
		goto o
	default:
	case 8:
		goto bs
	case 16:
		goto bt
	}
bu:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434690)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cc = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 118, cc, cc)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto E
a5:
	b1 = 2
	goto a6
a7:
	b2 = 1
	goto a8
bn:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434690)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	b5 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 130, b5, b5)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	j = i
	goto b
bo:
	aN = b6<<(uint(b7)%32) + 16
	goto bp
bq:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434690)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	b8 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 118, b8, b8)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	j = i
	goto b
br:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434690)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	b9 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 117, b9, b9)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto E
bv:
	cd = 0
	fN = *(*int32)(unsafe.Add(b, uint32(u)+12))
	fO = *(*int32)(unsafe.Add(b, uint32(fN)))
	ad = fO - 8
	m.StepsLeft = a - 1
	z = Fn11759(m, ad, 9076941, cd)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if z == 0 {
		goto bw
	}
	m.StepsLeft = a - 1
	A = Fn8552(m)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if A == 0 {
		goto bx
	}
	fU = *(*int32)(unsafe.Add(b, uint32(u)+16))
	m.StepsLeft = a - 1
	fV = Fn8569(m, A, y, fU, 0)
	b = m.M
	a = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		goto G
	}
	cg = *(*int32)(unsafe.Add(b, uint32(u)+12))
	fX = *(*int32)(unsafe.Add(b, uint32(cg)+8))
	fY = *(*int32)(unsafe.Add(b, uint32(cg)))
	m.StepsLeft = a - 1
	fZ = Fn8562(m, A, z, h, fX, fY)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == 0 {
		goto G
	}
	f1 = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	f2 = Fn8566(m, A, z+f1, ac+-4)
	b = m.M
	a = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 != 0 {
		goto a2
	}
G:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434690)
	b = m.M
	a = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	ch = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 157, ch, ch)
	b = m.M
	a = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ae = z
	af = A
	ag = y
	ah = ad
	goto g
o:
	if I == 0 {
		goto by
	}
	fH = *(*int32)(unsafe.Add(b, uint32(I)))
	ca = fH
bz:
	if I == 0 {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(b, uint32(I)+4))
	cb = fI
bB:
	m.StepsLeft = a - 1
	y = Fn8576(m, ca, aO, cb)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if y != 0 {
		goto bv
	}
	goto bu
bt:
	aO = 8861034
	goto o
bs:
	aO = 8861057
	goto o
by:
	ca = 0
	goto bz
bA:
	cb = 0
	goto bB
bw:
	ae = 0
	af = cd
	ag = y
	ah = ad
	goto g
bx:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ce = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, ce, 8434690)
	b = m.M
	a = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cf = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524294, cf, cf)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	ae = z
	af = ce
	ag = y
	ah = ad
	goto g
aD:
	if E == 0 {
		goto x
	}
	if 0 < j {
		v = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8551749)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cl = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 112, cl, cl)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	v = 0
	goto c
aE:
	co = -1
	goto aF
ag:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto ah
}
func Fn12138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cu, e, i, ax, n, j, be, cv, cw, ai, bf, cx, bg, cy, bh, cz int32
	var cA, ay, bi, cB, bj, cC, bk, bl, bm, bn, cD, h, f, g, Y, aj int32
	var bo, cE, ak, cF, v, az, bp, bq, cG, cH, br, cI, cJ, bs, bt, bu int32
	var bv, bw, al, D, bx, w, am, cK, by, aA, bz, cL, aB, an, aC, cM int32
	var bA, cN, bB, bC, Z, bD, ao, aD, cO, bE, G, cP, bF, H, x, bG int32
	var bH, bI, aE, bJ, aF, ap, aq, E, k, bK, aa, cQ, cR, bL, cS, aG int32
	var bM, aH, cT, bN, y, bO, cU, bP, bQ, I, z, aI, bR, aJ, ar, as int32
	var F, l, bS, ab, cV, bT, cW, aK, bU, bV, bW, aL, bX, o, J, cX int32
	var aM, bY, bZ, b0, aN, ac, aO, aP, cY, p, A, b1, b2, aQ, aR, b3 int32
	var K, L, N, aS, at, cZ, c0, au, av, aT, b4, q, aU, ad, b5, b6 int32
	var O, aV, r, P, c1, aW, b7, b8, b9, aX, ae, aY, aZ, c2, s, B int32
	var ca, cb, a0, a1, cc, cd, Q, R, S, a2, c3, af, a3, c4, ce, cf int32
	var T, a4, t, U, c5, a5, cg, ch, ci, a6, ag, a7, a8, c6, u, C int32
	var cj, ck, a9, ba, cl, cm, V, W, X, bb, c7, cn, co, cp, c8, cq int32
	var c9, cr, da, cs, bc, ah, ct, bd, c, d, db, aw int32
	cu = m.G0
	e = cu - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(i) {
		goto Q
	}
	ax = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	n = l4 & 524288
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(n == 0)|base.B2i32(uint32(j) < 192) != 0 {
		h = j
		f = ax
		goto b
	}
	if j&32 == 0 {
		goto R
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ai = cw & 63
	if j&16 == 0 {
		goto S
	}
	if j&8 == 0 {
		goto T
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ay = 63
	bi = cA & ay
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	bj = cB & ay
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bk = cC & ay
	if j&4 == 0 {
		goto U
	}
	bm = 6
	bn = i + bm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bn
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	h = cD&63 | (j<<30&1073741824 | ai<<24 | bk<<18 | bj<<12 | bi<<(uint(bm)%32))
	f = bn
b:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if uint32(h-123) < 4294967221 {
		c = h
		d = g
		goto a
	}
	Y = h - 48
	aj = int32(*(*int16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[41]))))
	if aj != 0 {
		goto V
	}
	bt = l5 & 32
	if l7 != 0 {
		goto W
	}
	bu = h - 99
	if uint32(bu) <= 21 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	aw = g
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return aw
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 101
	aw = 0
	goto h
R:
	be = i + 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = be
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	h = j<<6&1984 | cv&63
	f = be
	goto b
S:
	bf = i + 3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	h = cx&63 | (j<<12&61440 | ai<<6)
	f = bf
	goto b
T:
	bg = i + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bg
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	bh = 63
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	h = cy&bh | (j<<18&1835008 | ai<<12 | cz&bh<<6)
	f = bg
	goto b
U:
	bl = i + 5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	h = j<<24&50331648 | ai<<18 | bk<<12 | bj<<6 | bi
	f = bl
	goto b
a:
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = db
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	aw = d
	goto h
m:
	c = 78
	d = ak
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd + 1
	c = D
	d = 29
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ct
	if n != 0 {
		goto Z
	}
	if uint32(ah) < 256 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
f:
	c = ah
	d = g
	goto a
aa:
	if l1-f < 4 {
		c = D
		d = g
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[42]))))
	if cp == 255 {
		c = D
		d = g
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[42]))))
	if cq == 255 {
		c = D
		d = g
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[42]))))
	if cr == 255 {
		c = D
		d = g
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[42]))))
	if cs == 255 {
		c = D
		d = g
		goto a
	}
	bc = 4
	ah = (cq<<(uint(bc)%32)|cp<<8|cr)<<(uint(bc)%32) | cs
	ct = f + bc
	goto n
ab:
	if al != 0 {
		goto ac
	}
ad:
	c = 85
	d = g
	goto a
ae:
	q = 103
	if l6 != 0 {
		c = q
		d = g
		goto a
	}
	if uint32(l1) <= uint32(f) {
		goto af
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(aU == 39)|base.B2i32(aU == 60) == 0 {
		goto ag
	}
	c = q
	d = 27
	goto a
o:
	au = 0
	av = Y
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = au + f
	if base.B2i32(1 < uint32(au))|base.B2i32(uint32(l1) <= uint32(aT)) != 0 {
		goto p
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b4&248 != 48 {
		goto p
	}
	au = au + 1
	av = av<<3 + b4 - 48
	goto ah
ai:
	if l6 == 0 {
		goto aj
	}
ak:
	if 55 < uint32(h) {
		c = h
		d = g
		goto a
	}
	goto o
al:
	if uint32(f) < uint32(l1) {
		goto am
	}
	bN = f
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN - 1
ao:
	c = 111
	d = 0
	goto a
q:
	c = 0
	d = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	if uint32(l1) <= uint32(G) {
		goto r
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cP == 125 {
		goto r
	}
	bF = 1
	H = 0
	x = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(x) {
		ap = x
		aq = bF
		E = H
		goto t
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[42]))))
	if bH == 255 {
		ap = x
		aq = bF
		E = H
		goto t
	}
	bI = x + 1
	if H == 0 {
		goto ap
	}
aq:
	aE = H << 4
	bJ = aE | bH
	aF = 0
	if base.B2i32(n != aF)&base.B2i32(1114111 < uint32(aE))|base.B2i32(n == aF)&base.B2i32(255 < uint32(aE)) == aF {
		H = bJ
		x = bI
		goto s
	}
	ap = x + 1
	aq = 0
	E = bJ
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	k = ap
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(l1) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if aq == 0 {
		goto u
	}
	bM = k
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 167
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bM - 1
	c = E
	d = 0
	goto a
v:
	switch h - 48 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ai
	case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27:
		goto g
	case 22, 28:
		goto w
	default:
	}
	switch h - 99 {
	case 0:
		goto au
	case 1, 2, 3:
		goto g
	case 4:
		goto ae
	default:
	}
	switch h - 108 {
	case 0:
		goto w
	case 1, 2:
		goto g
	case 3:
		goto al
	default:
	}
	switch h - 117 {
	case 0:
		goto av
	case 1, 2:
		goto g
	case 3:
		goto aw
	default:
	}
	if h == 85 {
		goto ab
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	*(*int32)(unsafe.Add(a, uint32(l0))) = f - 1
	aw = g
	goto h
ax:
	if l5&16 != 0 {
		goto ay
	}
	bw = 13
az:
	c = bw
	d = g
	goto a
V:
	if 0 < aj {
		goto aA
	}
	bo = 0
	if base.B2i32(l7 == bo)|base.B2i32(h&95 != 80)&base.B2i32(Y != 40) == bo {
		goto aB
	}
aC:
	if Y != 30 {
		goto aD
	}
	ak = 12
	if uint32(l1) <= uint32(f) {
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cF != 123 {
		goto m
	}
	v = f + 1
	az = f ^ -1 + l1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(v) {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(bp != 32)&base.B2i32(bp != 9) != 0 {
		goto x
	}
	bq = 1
	v = v + bq
	az = az - bq
	goto aE
aA:
	if Y == 66 {
		goto ax
	}
	c = aj
	d = g
	goto a
aB:
	cE = *(*int32)(unsafe.Add(a, uint32(l7)+108))
	*(*int32)(unsafe.Add(a, uint32(l7)+108)) = cE | 1048576
	goto aC
aD:
	c = h
	d = 0 - aj
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	if az < 2 {
		goto k
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cG != 85 {
		goto k
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if cH != 43 {
		goto k
	}
	if n != 0 {
		goto aG
	}
	bs = 193
aH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bs
	c = h
	d = ak
	goto a
x:
	goto aF
aG:
	G = v + 2
	goto j
k:
	br = 0
	m.StepsLeft = b - 1
	cI = Fn12139(m, e+8, l1, br, br, l3)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		c = h
		d = ak
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cJ != 0 {
		c = h
		d = ak
		goto a
	}
	bs = 137
	goto aH
W:
	al = base.B2i32(bt|l4&2 == 0)
	goto v
X:
	bv = 1
	if bv<<(uint(bu)%32)&2101249 != 0 {
		al = bv
		goto v
	}
	goto Y
ay:
	bw = 10
	goto az
aw:
	if al == 0 {
		goto aI
	}
	if uint32(l1) <= uint32(f) {
		goto q
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bC == 123 {
		goto aJ
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[42]))))
	if ao == 255 {
		goto q
	}
	aD = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	if uint32(l1) <= uint32(aD) {
		c = ao
		d = g
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[42]))))
	if bE == 255 {
		c = ao
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 2
	c = ao<<4 | bE
	d = g
	goto a
au:
	if uint32(l1) <= uint32(f) {
		goto aK
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((aB-97)&255) < 26 {
		goto aL
	}
	an = aB
aM:
	if uint32(an-127) <= 4294967200 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 1
	c = an ^ 64
	d = g
	goto a
av:
	if al != 0 {
		goto aO
	}
	D = 117
	if uint32(l1) <= uint32(f) {
		c = D
		d = g
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bt == 0)|base.B2i32(bx != 123) != 0 {
		goto aa
	}
	w = f + 1
	am = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(w) {
		goto aQ
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[42]))))
	if by != 255 {
		goto aR
	}
	aA = f
aS:
	bz = w - 1
	if bz == aA {
		bd = bz
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cL != 125 {
		bd = aA
		goto i
	}
	ah = am
	ct = w + 1
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	c = h
	d = g
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	c = 117
	d = g
	goto a
aQ:
	bd = f
	goto i
aT:
	w = w + 1
	am = am<<4 | by
	goto aP
aR:
	if uint32(am) < 268435456 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	aA = w
	goto aS
aK:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 102
	c = 99
	d = g
	goto a
aL:
	an = aB - 32
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 168
	c = an
	d = g
	goto a
aI:
	aC = 120
	if l1-f < 2 {
		c = aC
		d = g
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[42]))))
	if bA == 255 {
		c = aC
		d = g
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[42]))))
	if bB == 255 {
		c = aC
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 2
	c = bA<<4 | bB
	d = g
	goto a
aJ:
	Z = f + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(Z) {
		goto aV
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(bD != 32)&base.B2i32(bD != 9) != 0 {
		G = Z
		goto j
	}
	Z = Z + 1
	goto aU
aV:
	G = l1
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	c = h
	d = 0
	goto a
ap:
	if bG == 48 {
		H = 0
		x = bI
		goto s
	}
	goto aq
aW:
	bL = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bL
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cS != 125 {
		bM = bL
		goto at
	}
	aG = 0
	if base.B2i32(n == aG)|l5&1|base.B2i32(E&-2048 != 55296) != 0 {
		c = E
		d = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	c = E
	d = aG
	goto a
u:
	aa = k
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(aa) {
		goto y
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[42]))))
	if cR == 255 {
		goto y
	}
	aa = aa + 1
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if aq != 0 {
		goto aW
	}
	goto u
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(bK != 32)&base.B2i32(bK != 9) != 0 {
		goto aY
	}
	k = k + 1
	goto ar
aZ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	c = E
	d = 0
	goto a
y:
	goto aZ
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	l = ar
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(l1) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if as == 0 {
		goto z
	}
	bU = l
a2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 164
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bU - 1
	c = F
	d = 0
	goto a
a3:
	y = aH
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(y) {
		goto a5
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(bO != 32)&base.B2i32(bO != 9) == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cU == 125 {
		goto A
	}
	if n != 0 {
		goto a7
	}
	bP = 255
a8:
	bQ = 1
	I = 0
	z = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(z) {
		ar = z
		as = bQ
		F = I
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aI&248 != 48 {
		ar = z
		as = bQ
		F = I
		goto l
	}
	bR = z + 1
	if I == 0 {
		goto a9
	}
ba:
	aJ = aI + I<<3 - 48
	if uint32(aJ) <= uint32(bP) {
		I = aJ
		z = bR
		goto B
	}
	ar = z + 1
	as = 0
	F = aJ
	goto l
am:
	aH = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cT == 123 {
		goto a3
	}
	bN = aH
	goto an
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	goto ao
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	goto A
a6:
	y = y + 1
	goto a4
a7:
	bP = 1114111
	goto a8
a9:
	if aI == 48 {
		I = 0
		z = bR
		goto B
	}
	goto ba
bb:
	bT = l + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cW != 125 {
		bU = bT
		goto a2
	}
	aK = 0
	if base.B2i32(n == aK)|l5&1|base.B2i32(F&-2048 != 55296) != 0 {
		c = F
		d = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	c = F
	d = aK
	goto a
z:
	ab = l
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(ab) {
		goto C
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cV&248 != 48 {
		goto C
	}
	ab = ab + 1
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if as != 0 {
		goto bb
	}
	goto z
a1:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(bS != 32)&base.B2i32(bS != 9) != 0 {
		goto bd
	}
	l = l + 1
	goto a0
be:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	c = F
	d = 0
	goto a
C:
	goto be
aj:
	bV = f - 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bV
	bW = e + 12
	aL = -1
	bX = 214748363
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	if 1|base.B2i32(uint32(l1) <= uint32(J)) == o {
		goto bf
	}
	bZ = J
	b0 = 0
bg:
	aN = bX
	ac = bZ
	aO = b0
	aP = o
D:
	if uint32(l1) <= uint32(ac) {
		aS = o
		goto E
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 9 < uint32((cY-48)&255) {
		aS = o
		goto E
	}
	p = ac
	A = o
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(p) {
		goto F
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32((b1-48)&255) {
		goto F
	}
	b2 = p + 1
	aQ = A*10 + b1 - 48
	if uint32(aQ) <= uint32(aN) {
		p = b2
		A = aQ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	K = b2
	L = aQ
	N = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = L
	*(*int32)(unsafe.Add(a, uint32(bW))) = K
	aS = N
E:
	if aS == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at < 10 {
		goto H
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if uint32(cZ) <= 55 {
		goto bi
	}
bj:
	if uint32(at) < 65536 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	c = h
	d = g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	goto ak
bf:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch cX - 43 {
	case 0:
		goto bk
	default:
		aN = bX
		ac = J
		aO = o
		aP = o
		goto D
	case 2:
	}
	bY = 1
	bZ = J + bY
	b0 = bY
	goto bg
bk:
	aM = 1
	aN = 214748364
	ac = J + aM
	aO = aM
	aP = aM
	goto D
F:
	aR = 1
	if base.B2i32(aO == 0)|1 != 0 {
		K = p
		L = A
		N = aR
		goto c
	}
	if A == 0 {
		goto bl
	}
	if aP != 0 {
		goto bm
	}
	if aL < A {
		goto bn
	}
	K = p
	L = aL - A + 1
	N = aR
	goto c
bl:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	b3 = 0
	K = p
	L = b3
	N = b3
	goto c
bm:
	K = p
	L = aL + A
	N = aR
	goto c
bn:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	K = p
	L = A
	N = 0
	goto c
H:
	c = h
	d = 0 - at
	goto a
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	if c0 < at {
		goto G
	}
	goto bj
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	if n|base.B2i32(uint32(av) < 256) == 0 {
		goto bp
	}
bq:
	c = av
	d = g
	goto a
p:
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 151
	goto bq
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = q
	d = g
	goto a
ag:
	if aU == 123 {
		goto br
	}
	cf = e + 12
	T = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	a4 = 65535
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if base.B2i32(T < t)|base.B2i32(uint32(l1) <= uint32(U)) == t {
		goto bs
	}
	ch = U
	ci = 0
bt:
	a6 = a4
	ag = ch
	a7 = ci
	a8 = t
I:
	if uint32(l1) <= uint32(ag) {
		bb = t
		goto J
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 9 < uint32((c6-48)&255) {
		bb = t
		goto J
	}
	u = ag
	C = t
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(u) {
		goto K
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 9 < uint32((cj-48)&255) {
		goto K
	}
	ck = u + 1
	a9 = C*10 + cj - 48
	if uint32(a9) <= uint32(a6) {
		u = ck
		C = a9
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	V = ck
	W = a9
	X = 0
d:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = W
	*(*int32)(unsafe.Add(a, uint32(cf))) = V
	bb = X
J:
	if bb != 0 {
		goto L
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c7 != 0 {
		c = q
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = q
	d = g
	goto a
L:
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if co <= cn {
		goto bv
	}
	c = q
	d = 0 - co
	goto a
br:
	ad = f + 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(ad) {
		goto M
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(b5 != 32)&base.B2i32(b5 != 9) != 0 {
		goto M
	}
	ad = ad + 1
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	b6 = e + 8
	O = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	aV = 65535
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	if base.B2i32(O < r)|base.B2i32(uint32(l1) <= uint32(P)) == r {
		goto by
	}
	b8 = P
	b9 = 0
bz:
	aX = aV
	ae = b8
	aY = b9
	aZ = r
N:
	if uint32(l1) <= uint32(ae) {
		a2 = r
		goto O
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 9 < uint32((c2-48)&255) {
		a2 = r
		goto O
	}
	s = ae
	B = r
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(s) {
		goto P
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((ca-48)&255) {
		goto P
	}
	cb = s + 1
	a0 = B*10 + ca - 48
	if uint32(a0) <= uint32(aX) {
		s = cb
		B = a0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	Q = cb
	R = a0
	S = 0
e:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = R
	*(*int32)(unsafe.Add(a, uint32(b6))) = Q
	a2 = S
O:
	if a2 != 0 {
		goto bB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c4 != 0 {
		goto bC
	}
	ce = 28
bD:
	c = q
	d = ce
	goto a
M:
	goto bx
by:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch c1 - 43 {
	case 0:
		goto bE
	default:
		aX = aV
		ae = P
		aY = r
		aZ = r
		goto N
	case 2:
	}
	b7 = 1
	b8 = P + b7
	b9 = b7
	goto bz
bE:
	aW = 1
	aX = aV - O
	ae = P + aW
	aY = aW
	aZ = aW
	goto N
P:
	a1 = 1
	cc = 0
	if base.B2i32(aY == cc)|base.B2i32(O < cc) != 0 {
		Q = s
		R = B
		S = a1
		goto e
	}
	if B == 0 {
		goto bF
	}
	if aZ != 0 {
		goto bG
	}
	if O < B {
		goto bH
	}
	Q = s
	R = O - B + 1
	S = a1
	goto e
bF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	cd = 0
	Q = s
	R = cd
	S = cd
	goto e
bG:
	Q = s
	R = O + B
	S = a1
	goto e
bH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	Q = s
	R = B
	S = 0
	goto e
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = c3
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) < uint32(l1) {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = q
	d = 0
	goto a
bL:
	af = af + 1
	goto bI
bM:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af + 1
	goto L
bJ:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if base.B2i32(a3 == 9)|base.B2i32(a3 == 32) != 0 {
		goto bL
	}
	if a3 == 125 {
		goto bM
	}
	goto bK
bC:
	ce = 0
	goto bD
bs:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch c5 - 43 {
	case 0:
		goto bN
	default:
		a6 = a4
		ag = U
		a7 = t
		a8 = t
		goto I
	case 2:
	}
	cg = 1
	ch = U + cg
	ci = cg
	goto bt
bN:
	a5 = 1
	a6 = a4 - T
	ag = U + a5
	a7 = a5
	a8 = a5
	goto I
K:
	ba = 1
	cl = 0
	if base.B2i32(a7 == cl)|base.B2i32(T < cl) != 0 {
		V = u
		W = C
		X = ba
		goto d
	}
	if C == 0 {
		goto bO
	}
	if a8 != 0 {
		goto bP
	}
	if T < C {
		goto bQ
	}
	V = u
	W = T - C + 1
	X = ba
	goto d
bO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	cm = 0
	V = u
	W = cm
	X = cm
	goto d
bP:
	V = u
	W = T + C
	X = ba
	goto d
bQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	V = u
	W = C
	X = 0
	goto d
bv:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	c = q
	d = cn
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	goto ad
Z:
	if 1114112 <= uint32(ah) {
		goto bR
	}
	if l5&1|base.B2i32(ah&2095104 != 55296) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	goto f
bR:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	goto f
}
func Fn12558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, co, c, l, cp, aV, aW, ab, r, aX, cq, aY, cr, cs, ac, s int32
	var F, ct, cu, cv, cw, cx, cy, aZ, cz, cA, cB, cC, cD, cE, ad, cF int32
	var a0, a1, e, aw, ax, ae, cG, cH, cI, af, cJ, cK, cL, a2, a3, cM int32
	var t, a4, cN, a5, cO, d, j, cP, a6, cQ, a7, cR, a8, a9, k, ay int32
	var u, G, cS, cT, cU, cV, cW, cX, ba, cY, cZ, c0, c1, c2, c3, ag int32
	var c4, bb, c5, c6, bc, c7, bd, be, c8, az, v, H, c9, da, db, dc int32
	var dd, de, bf, df, dg, dh, di, dj, dk, ah, dl, dm, dn, bg, w, I int32
	var do, dp, dq, dr, ds, dt, bh, du, dv, dw, dx, dy, dz, ai, dA, dB int32
	var dC, bi, aj, aA, aB, aC, aD, bj, bk, dD, bl, dE, x, y, J, dF int32
	var dG, dH, dI, dJ, dK, bm, dL, dM, dN, dO, dP, dQ, ak, bn, dR, dS int32
	var dT, dU, dV, aE, bo, bp, dW, dX, dY, al, dZ, bq, d0, am, br, K int32
	var aF, aG, bs, bt, bu, bv, bw, an, bx, by, L, bz, aH, bA, bB, bC int32
	var ao, bD, N, d1, bE, aI, aJ, z, bF, bG, bH, bI, O, bJ, d2, aK int32
	var A, P, d3, d4, d5, d6, d7, d8, bK, d9, ea, eb, ec, ed, ee, ap int32
	var aL, ef, bL, aM, Q, aN, bM, bN, B, n, aO, bO, bP, eg, eh, bQ int32
	var bR, bS, bT, bU, bV, aP, bW, o, bX, ei, ej, ek, bY, el, bZ, em int32
	var en, R, S, T, b0, U, C, V, W, eo, aq, ep, eq, er, b1, D int32
	var X, es, et, eu, ev, ew, ex, ey, b2, ez, eA, eB, eC, eD, eE, ar int32
	var eF, as, b3, eG, eH, b4, b5, p, b6, b7, eI, b8, b9, eJ, eK, ca int32
	var eL, cb, cc, cd, ce, eM, cf, eN, cg, eO, eP, aQ, ch, eQ, eR, eS int32
	var ci, Y, eT, eU, cj, ck, cl, eV, eW, eX, cm, eY, eZ, e0, e1, aR int32
	var cn, e2, e3, aS, aT, aU, g, i, h, Z, e4, at, e5, e6, e7, q int32
	var E, aa, e8, au, e9, fa, fb, f int32
	_ = d1
	av = 0
	co = m.G0
	c = co - 96
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(cp)+36))
	aW = 16711935
	ab = base.I32_rotr(aV&aW, int32(8)) | base.I32_rotr(aV, int32(24))&aW
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(r) <= uint32(ab) {
		goto C
	}
	if ab != 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+72))
	X = *(*int32)(unsafe.Add(a, uint32(D)+20))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(D)+28)))
	if et&4 == 0 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(X)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(eu) < uint32(ev) {
		goto k
	}
	ew = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if ew == 0 {
		as = r
		goto E
	}
	m.StepsLeft = b - 1
	ex = Fn12318(m, D)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ar = ex
l:
	if ar != 0 {
		f = ar
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	as = eF
E:
	b3 = as + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b3
	eG = *(*int32)(unsafe.Add(a, _consts[43]))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b4 = base.I32_div_u_s(eG, eH)
	if b4 == as {
		goto F
	}
	p = b3
G:
	b6 = 0
	b7 = base.B2i32(es == b6)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if eI == b6 {
		Y = p
		goto i
	}
	if 2 <= uint32(p) {
		goto H
	}
	cd = 0
I:
	if cd != p {
		Y = p
		goto i
	}
	m.StepsLeft = b - 1
	ce = Fn12564(m, l0, p, c+92, b7)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if ce != 0 {
		f = ce
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	eN = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	m.StepsLeft = b - 1
	cg = Fn12328(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12559(m, cf)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if cg != 0 {
		f = cg
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ch = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ch
	eQ = *(*int32)(unsafe.Add(a, _consts[43]))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eS = base.I32_div_u_s(eQ, eR)
	if aQ != eS {
		Y = ch
		goto i
	}
	ci = aQ + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ci
	Y = ci
i:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+56))
	cj = 16711935
	*(*int32)(unsafe.Add(a, uint32(eU)+28)) = base.I32_rotr(Y, int32(24))&cj | base.I32_rotr(Y&cj, int32(8))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ck
	m.StepsLeft = b - 1
	cl = Fn12564(m, l0, ck, l1, b7)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if cl != 0 {
		f = cl
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	m.StepsLeft = b - 1
	cm = Fn12328(m, eX)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if cm != 0 {
		goto J
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e1&12 == 0 {
		goto K
	}
	aR = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cn == aR {
		f = aR
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+56))
	base.MemoryFill(m, e3, int32(0), cn)
	f = aR
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return f
C:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 80709
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8575412
	aX = 11
	m.StepsLeft = b - 1
	Fn12226(m, aX, 8820247, c - -64)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq == 0 {
		f = aX
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	if E == 0 {
		f = q
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+72))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+28)))
	if e8&32 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn12283(m, aa)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	f = q
	goto b
c:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+72))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+28)))
	if e4&32 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn12283(m, Z)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	q = g
	E = h
	goto e
m:
	if aT == 0 {
		q = aS
		E = aU
		goto e
	}
	g = aS
	i = aT
	h = aU
	goto c
D:
	switch l4 - 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		ac = av
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l)+72))
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if ct&4 == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(cu) < uint32(cv) {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)+104))
	if cw == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	cx = Fn12318(m, s)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ad = cx
o:
	if ad != 0 {
		f = ad
		goto b
	}
P:
	cF = *(*int32)(unsafe.Add(a, uint32(l)+56))
	a0 = ab - 1
	a1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(cF)+36)) = base.I32_rotr(a0&a1, int32(8)) | base.I32_rotr(a0, int32(24))&a1
	e = 0
	aw = ac
	ax = av
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+56))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+33)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(af)+32)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+34)))
	a2 = cJ<<16 | cK<<24 | cL<<8
	a3 = af + 35
S:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	t = cM | a2
	if base.B2i32(uint32(t) <= uint32(r))&base.B2i32(uint32(ax) <= uint32(ab)) == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	a5 = Fn12564(m, l0, t, c+92, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if a5 != 0 {
		q = a5
		E = e
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	j = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	a6 = cP << 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	a7 = cQ << 24
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	a8 = cR << 8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	k = a6 | a7 | a8 | a9
	ay = aw & 255
	if k|ay == 0 {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = 2
	if uint32(int32(uint32(c7)>>(uint(bd)%32))-bd) < uint32(k) {
		goto V
	}
	az = 0
	if base.B2i32(ay == az)|base.B2i32(base.B2i32(l4 == 2)&base.B2i32(uint32(t) < uint32(l3)) == az)&base.B2i32(l3 != t) == az {
		goto W
	}
	if k == 0 {
		goto X
	}
	K = 0
	if l3 == K {
		z = K
		goto f
	}
	if l4 == 2 {
		goto Y
	}
	if k == 1 {
		z = K
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = 16711935
	an = base.I32_rotr(bv&bw, int32(8)) | base.I32_rotr(bv, int32(24))&bw - l3
	if an == -2147483648 {
		goto Z
	}
	bx = 0 - an
aa:
	if an < 0 {
		goto ab
	}
	by = an
ac:
	L = by
	bz = K
	aH = j + 15
	bA = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aH-3)))
	bC = 16711935
	ao = base.I32_rotr(bB&bC, int32(8)) | base.I32_rotr(bB, int32(24))&bC - l3
	if ao == -2147483648 {
		goto ae
	}
	bD = 0 - ao
af:
	if ao < 0 {
		goto ag
	}
	N = ao
ah:
	d1 = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto ai
	}
	bE = L
aj:
	aI = bA + 1
	if uint32(N) < uint32(L) {
		goto ak
	}
	aJ = bz
al:
	if aI != a6+a7+a8+a9-1 {
		L = bE
		bz = aJ
		aH = aH + 4
		bA = aI
		goto ad
	}
	z = aJ
f:
	bF = 8
	bG = j + z<<2 + bF
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = 16711935
	O = base.I32_rotr(bH&bI, bF) | base.I32_rotr(bH, int32(24))&bI
	if base.B2i32(uint32(O) <= uint32(r))&base.B2i32(1 < uint32(O)) == 0 {
		goto am
	}
	aK = 0
	if base.B2i32(ay == aK)|(base.B2i32(base.B2i32(l4 != 2)|base.B2i32(uint32(l3) <= uint32(O)) == aK)|base.B2i32(l3 == O)) == aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	A = *(*int32)(unsafe.Add(a, uint32(d)+72))
	P = *(*int32)(unsafe.Add(a, uint32(A)+20))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+28)))
	if d3&4 == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if uint32(d4) < uint32(d5) {
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if d6 == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	d7 = Fn12318(m, A)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ap = d7
q:
	if ap != 0 {
		g = ap
		i = d
		h = e
		goto c
	}
ao:
	aL = k - 1
	if uint32(z) < uint32(aL) {
		goto ap
	}
aq:
	bL = 16711935
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = base.I32_rotr(aL, int32(24))&bL | base.I32_rotr(aL&bL, int32(8))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aN == 0 {
		o = Q
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(bM) < uint32(aM) {
		goto r
	}
	bN = aM - 1
	if uint32(bM) <= uint32(bN) {
		o = Q
		goto d
	}
	B = aN
	n = bN
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aO != 0 {
		goto as
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(eg) <= 4000 {
		goto at
	}
	bQ = B + 12
	bR = base.I32_rem_u_s(n, int32(125))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+bR<<2)))
	if bS == 0 {
		o = Q
		goto d
	}
	bT = bS
	bU = bR
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == n+1 {
		goto r
	}
	bV = bU + 1
	if bV != 125 {
		goto av
	}
	aP = 0
aw:
	bW = *(*int32)(unsafe.Add(a, uint32(bQ+aP<<2)))
	if bW != 0 {
		bT = bW
		bU = aP
		goto au
	}
	o = Q
d:
	m.StepsLeft = b - 1
	bX = Fn12564(m, l0, aM, l1, o)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if bX != 0 {
		goto ax
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	m.StepsLeft = b - 1
	bY = Fn12328(m, ek)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if bY == 0 {
		goto ay
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn12559(m, em)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	R = bY
	S = d
	T = l1
g:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	U = R
	C = S
	V = b0
h:
	if e == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+72))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(W)+28)))
	if eo&32 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn12283(m, W)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
s:
	b1 = 1
	if V&255 != 0 {
		e = C
		aw = b1
		ax = ax + b1
		goto Q
	}
	aS = U
	aT = C
	aU = 0
	goto m
O:
	ac = 1
	goto j
N:
	if uint32(r) < uint32(l3) {
		ac = av
		goto j
	}
	m.StepsLeft = b - 1
	aY = Fn12557(m, l0, l3, c+92, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aY != 0 {
		f = aY
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	ac = base.B2i32(cs == 2)
	goto j
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if aZ != 0 {
		f = aZ
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(F)+156))
	cA = *(*int32)(unsafe.Add(a, uint32(F)+168))
	if uint32(cA) < uint32(cz) {
		goto aA
	}
	m.StepsLeft = b - 1
	cD = Fn12320(m, s)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ad = cD
	goto o
aA:
	m.StepsLeft = b - 1
	cB = Fn12319(m, s)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ad = cB
	goto o
R:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	a2 = cG<<16 | cH<<24 | cI<<8
	a3 = ae + 3
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 80765
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575412
	a4 = 11
	m.StepsLeft = b - 1
	Fn12226(m, a4, 8820247, c)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	q = a4
	E = e
	goto e
U:
	u = *(*int32)(unsafe.Add(a, uint32(d)+72))
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if cS&4 == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(cT) < uint32(cU) {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if cV == 0 {
		bb = j
		goto aB
	}
	m.StepsLeft = b - 1
	cW = Fn12318(m, u)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ag = cW
u:
	if ag != 0 {
		g = ag
		i = d
		h = e
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bb = c4
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+56))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(c5)+32)) = c6
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	bc = 0
	R = bc
	S = bc
	T = c + 92
	goto g
t:
	ba = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if ba != 0 {
		g = ba
		i = d
		h = e
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)+156))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+168))
	if uint32(cZ) < uint32(cY) {
		goto aC
	}
	m.StepsLeft = b - 1
	c2 = Fn12320(m, u)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ag = c2
	goto u
aC:
	m.StepsLeft = b - 1
	c0 = Fn12319(m, u)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ag = c0
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 80794
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8575412
	be = 11
	m.StepsLeft = b - 1
	Fn12226(m, be, 8820247, c+16)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	g = be
	i = d
	h = e
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	v = *(*int32)(unsafe.Add(a, uint32(d)+72))
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if c9&4 == 0 {
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)+28))
	db = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(da) < uint32(db) {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if dc == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	dd = Fn12318(m, v)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ah = dd
w:
	if ah != 0 {
		g = ah
		i = d
		h = e
		goto c
	}
aD:
	if k == 0 {
		goto aE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+9)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+10)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+11)))
	bj = aA<<16 | aB<<24 | aC<<8 | aD
	if uint32(r) < uint32(bj) {
		goto aF
	}
	m.StepsLeft = b - 1
	bl = Fn12564(m, l0, bj, c+88, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if bl != 0 {
		g = bl
		i = d
		h = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	J = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if dF&4 == 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if uint32(dG) < uint32(dH) {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)+104))
	if dI == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	dJ = Fn12318(m, y)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ak = dJ
z:
	if ak == 0 {
		goto y
	}
	bn = ak
aG:
	m.StepsLeft = b - 1
	Fn12559(m, x)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	g = bn
	i = d
	h = e
	goto c
v:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if bf != 0 {
		g = bf
		i = d
		h = e
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)+156))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if uint32(dg) < uint32(df) {
		goto aH
	}
	m.StepsLeft = b - 1
	dj = Fn12320(m, v)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ah = dj
	goto w
aH:
	m.StepsLeft = b - 1
	dh = Fn12319(m, v)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ah = dh
	goto w
aE:
	if e == 0 {
		goto aI
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+72))
	I = *(*int32)(unsafe.Add(a, uint32(w)+20))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	if do&4 == 0 {
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(dp) < uint32(dq) {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if dr == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	ds = Fn12318(m, w)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ai = ds
B:
	if ai != 0 {
		g = ai
		i = d
		h = e
		goto c
	}
aJ:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC
	bi = 0
	R = bi
	S = bi
	T = c + 92
	goto g
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+56))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl)+32)) = dn
	bg = 0
	R = bg
	S = bg
	T = c + 92
	goto g
A:
	bh = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if bh != 0 {
		g = bh
		i = d
		h = e
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)+156))
	dv = *(*int32)(unsafe.Add(a, uint32(I)+168))
	if uint32(dv) < uint32(du) {
		goto aK
	}
	m.StepsLeft = b - 1
	dy = Fn12320(m, w)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ai = dy
	goto B
aK:
	m.StepsLeft = b - 1
	dw = Fn12319(m, w)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ai = dw
	goto B
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 80828
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8575412
	bk = 11
	m.StepsLeft = b - 1
	Fn12226(m, bk, 8820247, c+48)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g = bk
	i = d
	h = e
	goto c
y:
	dS = *(*int32)(unsafe.Add(a, uint32(x)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(x)+56))
	aE = k - 1
	bo = 16711935
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = base.I32_rotr(aE&bo, int32(8)) | base.I32_rotr(aE, int32(24))&bo
	bp = aE << 2
	if bp != 0 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	Fn12559(m, x)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if e == 0 {
		goto aN
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	m.StepsLeft = b - 1
	bq = Fn12328(m, dZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if bq != 0 {
		g = bq
		i = d
		h = e
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*uint8)(unsafe.Add(a, uint32(am)+3)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(am)+2)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aB)
aO:
	br = 0
	R = br
	S = br
	T = c + 92
	goto g
x:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if bm != 0 {
		bn = bm
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(J)+156))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+168))
	if uint32(dM) < uint32(dL) {
		goto aP
	}
	m.StepsLeft = b - 1
	dP = Fn12320(m, y)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ak = dP
	goto z
aP:
	m.StepsLeft = b - 1
	dN = Fn12319(m, y)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	ak = dN
	goto z
aL:
	dW = *(*int32)(unsafe.Add(a, uint32(x)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	base.MemoryCopy(m, dW+8, dX+12, bp)
	goto aM
aN:
	al = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*uint8)(unsafe.Add(a, uint32(al)+35)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(al)+34)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(al)+33)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(aB)
	goto aO
X:
	U = 0
	C = d
	V = aw
	goto h
Y:
	aF = j + 11
	aG = K
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aF-3)))
	bt = 16711935
	if uint32(base.I32_rotr(bs&bt, int32(8))|base.I32_rotr(bs, int32(24))&bt) <= uint32(l3) {
		z = aG
		goto f
	}
	bu = aG + 1
	if k != bu {
		aF = aF + 4
		aG = bu
		goto aQ
	}
	z = 0
	goto f
Z:
	bx = 2147483647
	goto aa
ab:
	by = bx
	goto ac
ae:
	bD = 2147483647
	goto af
ag:
	N = bD
	goto ah
ai:
	bE = N
	goto aj
ak:
	aJ = aI
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 80893
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8575412
	bJ = 11
	m.StepsLeft = b - 1
	Fn12226(m, bJ, 8820247, c+32)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aS = bJ
	aT = d
	aU = e
	goto m
an:
	U = 0
	C = d
	V = 1
	goto h
p:
	bK = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if bK != 0 {
		g = bK
		i = d
		h = e
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+156))
	ea = *(*int32)(unsafe.Add(a, uint32(P)+168))
	if uint32(ea) < uint32(d9) {
		goto aR
	}
	m.StepsLeft = b - 1
	ed = Fn12320(m, A)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ap = ed
	goto q
aR:
	m.StepsLeft = b - 1
	eb = Fn12319(m, A)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ap = eb
	goto q
ap:
	ef = *(*int32)(unsafe.Add(a, uint32(j+k<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ef
	goto aq
r:
	o = 0
	goto d
as:
	bO = base.I32_div_u_s(n, aO)
	bP = *(*int32)(unsafe.Add(a, uint32(B+bO<<2)+12))
	if bP != 0 {
		B = bP
		n = n - aO*bO
		goto ar
	}
	o = Q
	goto d
at:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(n)>>3))+12)))
	o = (int32(uint32(eh)>>(uint(n&7)%32)) ^ -1) & 1
	goto d
av:
	aP = bV
	goto aw
ax:
	U = bX
	C = d
	V = 0
	goto h
ay:
	bZ = 0
	U = bZ
	C = d
	V = bZ
	goto h
az:
	aq = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(aq)+144)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	*(*int32)(unsafe.Add(a, uint32(aq)+128)) = eq - 1
	goto s
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if b2 != 0 {
		f = b2
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)+156))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+168))
	if uint32(eA) < uint32(ez) {
		goto aS
	}
	m.StepsLeft = b - 1
	eD = Fn12320(m, D)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ar = eD
	goto l
aS:
	m.StepsLeft = b - 1
	eB = Fn12319(m, D)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ar = eB
	goto l
F:
	b5 = as + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b5
	p = b5
	goto G
H:
	b8 = 2
	b9 = p - b8
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eK = base.I32_div_u_s(eJ, int32(5))
	ca = 1
	eL = base.I32_rem_u_s(b9, eK+ca)
	cb = b9 - eL
	if b4 == cb+ca {
		goto aT
	}
	cc = b8
aU:
	cd = cc + cb
	goto I
aT:
	cc = 3
	goto aU
J:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn12559(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = cm
	goto b
K:
	f = 0
	goto b
M:
	at = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(at)+144))
	*(*int32)(unsafe.Add(a, uint32(at)+144)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(at)+128))
	*(*int32)(unsafe.Add(a, uint32(at)+128)) = e6 - 1
	q = g
	E = h
	goto e
L:
	au = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(au)+144))
	*(*int32)(unsafe.Add(a, uint32(au)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(au)+128))
	*(*int32)(unsafe.Add(a, uint32(au)+128)) = fa - 1
	f = q
	goto b
}
func Fn15118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cY, c, J, i, C, cZ, aU, c0, ab, c1, c2, ac, c3, c4, c5 int32
	var c6, ad, c7, aV, aW, c8, c9, aX, e, q, aY, ae, K, r, aZ, af int32
	var k, a0, a1, l, da, a2, db, a3, a4, a5, a6, a7, ag, ah, ai, a8 int32
	var L, a9, ba, bb, bc, aj, bd, be, ak, al, bf, bg, bh, bi, am, an int32
	var bj, v, w, bk, bl, ao, bm, bn, ap, aq, bo, bp, dc, ar, dd, de int32
	var o, bq, as, at, df, au, br, av, dg, bs, bt, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, N, du, dv, bu, O, dw, dx, bv int32
	var bw, dy, dz, dA, dB, aw, dC, dD, bx, by, dE, dF, dG, y, ax, bz int32
	var ay, dH, dI, P, bA, bB, bC, bD, dJ, az, bE, dK, aA, bF, dL, Q int32
	var bG, bH, bI, bJ, bK, dM, R, bL, bM, bN, bO, bP, dN, dO, dP, bQ int32
	var bR, aB, bS, bT, aC, dQ, dR, dS, bU, dT, dU, dV, bV, dW, dX, dY int32
	var dZ, d0, aD, bW, bX, bY, bZ, s, t, b0, aE, d1, b1, d2, d3, d4 int32
	var d5, d6, d7, d8, b2, b3, b4, b5, b6, aF, aG, b7, d9, b8, ea, n int32
	var x, j, b9, eb, ca, ec, ed, D, ee, ef, eg, cb, eh, ei, ej, ek int32
	var cc, el, em, en, eo, ep, eq, er, es, et, eu, cd, ev, ce, ew, ex int32
	var ey, ez, eA, eB, cf, eC, eD, eE, cg, eF, S, aH, ch, E, eG, T int32
	var ci, cj, ck, cl, cm, eH, U, cn, co, cp, cq, eI, eJ, V, cr, cs int32
	var ct, cu, aI, aJ, cv, eK, eL, eM, cw, eN, eO, cx, aK, cy, W, f int32
	var h, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e7, e8, g, d, e9, cz, fa, fb, cA, fc, fd, u, fe int32
	var cB, aL, cC, cD, X, cE, cF, aM, aN, aO, cG, Y, cH, cI, cJ, cK int32
	var aP, cL, cM, aQ, aR, cN, cO, aS, aT, cP, Z, cQ, cR, z, F, cS int32
	var A, G, cT, cU, cV, aa, cW, B, H, p int32
	var cX, ff int64
	I = 0
	cY = m.G0
	c = cY - 48
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cX
	C = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if C != 0 {
		goto t
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	ab = m.T0[c0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1719034226, i, c+44)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	if ab != 0 {
		p = ab
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	ac = Fn15005(m, i, 22170800, c+24)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	if ac != 0 {
		p = ac
		goto d
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if uint32(aU) < uint32(c4) {
		goto u
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	m.StepsLeft = b - 1
	ad = Fn14910(m, J, 96, c+40)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = ad
	aV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aV != 0 {
		p = aV
		goto d
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW
	aX = ad
	e = aW
	q = aU
	aY = c2
	ae = base.B2i32(c5<<2+6 != c6)
v:
	K = q * 12
	r = e * 24
	aZ = e * q
	af = aZ << 2
	k = (e<<1 + 3) & -4
	if C == 0 {
		goto w
	}
x:
	if l1 == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	fc = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	m.StepsLeft = b - 1
	u = Fn15013(m, J, fc, fd, c+40)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cB != 0 {
		p = cB
		goto d
	}
	aL = u + k + 20
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	cC = aL + r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cC
	cD = cC + K
	X = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if X == 0 {
		goto l
	}
	cE = X & 3
	cF = 0
	if 4 <= uint32(X) {
		goto z
	}
	cL = cD
	cM = cF
A:
	aQ = cL
	aR = r + cM*12 + k + u + 20
	cN = cE
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	cO = cN - 1
	if cO != 0 {
		aQ = aQ + e<<2
		aR = aR + 12
		cN = cO
		goto B
	}
l:
	if e == 0 {
		goto i
	}
	if e == 1 {
		goto C
	}
	aS = q*(e<<2+12) + r + u + 20
	aT = u
	cP = e & -2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aT + k
	cQ = Z + 20
	cR = aS + k
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	z = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	if z <= 1936486003 {
		goto E
	}
	if z != 1936486004 {
		goto F
	}
	F = 8448506
j:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = F
m:
	cS = Z + 44
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 5
	A = *(*int32)(unsafe.Add(a, uint32(Z+60)))
	if A <= 1936486003 {
		goto G
	}
	if A == 1936486004 {
		goto H
	}
	if A == 2003072104 {
		goto I
	}
	if A == 2003265652 {
		G = 8454152
		goto f
	}
n:
	cT = aT + 48
	cU = aS + 10
	cV = cP - 2
	if cV != 0 {
		aS = cU
		aT = cT
		cP = cV
		goto D
	}
	if e&1 == 0 {
		goto i
	}
	aa = cT + k + 20
	cW = cU + k
J:
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	B = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if B <= 1936486003 {
		goto K
	}
	if B == 1936486004 {
		goto L
	}
	if B == 2003072104 {
		goto M
	}
	if B == 2003265652 {
		H = 8454152
		goto g
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	p = 0
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aX = C
	e = c8
	q = c9
	aY = I
	ae = 1
	goto v
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if cZ != 0 {
		goto N
	}
	p = 142
	goto d
b:
	m.StepsLeft = b
	return 0
u:
	p = 8
	goto d
w:
	a0 = r + K
	a1 = a0 + e*5 + af + k + 20
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = a1
	m.StepsLeft = b - 1
	l = Fn14910(m, J, a1, c+40)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a2 != 0 {
		p = a2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	db = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = l
	a3 = l + 20
	a4 = a3 + k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a4
	a5 = a4 + r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a5
	a6 = a5 + K
	if q == 0 {
		goto o
	}
	a7 = q & 3
	if 4 <= uint32(q) {
		goto O
	}
	bd = a6
	be = I
P:
	ak = bd
	al = r + be*12 + k + l + 20
	bf = a7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	bg = bf - 1
	if bg != 0 {
		ak = ak + e<<2
		al = al + 12
		bf = bg
		goto Q
	}
o:
	if e == 0 {
		goto p
	}
	bh = 7
	bi = e & bh
	if uint32(e-1) < uint32(bh) {
		goto R
	}
	am = q*(e<<2+12) + r + l + 20
	an = l
	bj = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = an + k
	w = am + k
	*(*int32)(unsafe.Add(a, uint32(v+188))) = w + 35
	*(*int32)(unsafe.Add(a, uint32(v+164))) = w + 30
	*(*int32)(unsafe.Add(a, uint32(v+140))) = w + 25
	bk = 20
	*(*int32)(unsafe.Add(a, uint32(v+116))) = w + bk
	*(*int32)(unsafe.Add(a, uint32(v+92))) = w + 15
	*(*int32)(unsafe.Add(a, uint32(v+68))) = w + 10
	*(*int32)(unsafe.Add(a, uint32(v+44))) = w + 5
	*(*int32)(unsafe.Add(a, uint32(v+bk))) = w
	bl = am + 40
	ao = bj + 8
	if e&-8 != ao {
		am = bl
		an = an + 192
		bj = ao
		goto S
	}
	if bi == 0 {
		goto p
	}
	bm = ao
	bn = bl + k
T:
	ap = bn
	aq = bm*24 + k + l + 20
	bo = bi
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	bp = bo - 1
	if bp != 0 {
		ap = ap + 5
		aq = aq + 24
		bo = bp
		goto U
	}
p:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	m.StepsLeft = b - 1
	ar = Fn14985(m, i, aY+dc)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	if ar != 0 {
		p = ar
		goto d
	}
	if e != 0 {
		goto V
	}
W:
	O = 0
	m.StepsLeft = b - 1
	dw = Fn14915(m, J, 4, O, aZ, O, c+40)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = dw
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bw != 0 {
		p = bw
		goto d
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if dy == 0 {
		aB = O
		goto q
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+24)))
	if dz == 0 {
		goto X
	}
Y:
	bx = e << 2
	if ae != 0 {
		goto Z
	}
	by = 6
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	y = dE
	ax = dG
	bz = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn14993(m, i, bx+by)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	if ay != 0 {
		p = ay
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+36))
	P = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(P+1) < uint32(dI) {
		goto ac
	}
	bC = 0
	bD = P
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bC & 65535
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	az = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(az+1) < uint32(dJ) {
		goto ae
	}
	bE = az
af:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bE
	if e != 0 {
		goto ag
	}
ah:
	if ae != 0 {
		goto ai
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+36))
	R = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(R+1) < uint32(dM) {
		goto aj
	}
	bN = 0
	bO = R
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bO
	bP = bN & 65535
al:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bP
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn15120(m, l0, e, dN, ax)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14995(m, i)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	bQ = bz + 1
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if uint32(bQ) < uint32(bR) {
		y = y + 12
		ax = ax + bx
		bz = bQ
		goto ab
	}
	aB = bR
q:
	if aB == q {
		goto h
	}
	bS = 17
	bT = c + 4
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+176))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bS, bT, c)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	if dR == 0 {
		goto am
	}
	bV = bS
an:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+176))
	m.StepsLeft = b - 1
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 6, c+4, c)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	if dX == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = q
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	aD = dZ + d0*12
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bV
	if e == 0 {
		goto h
	}
	bW = 7
	bX = e & bW
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(bW) <= uint32(e-1) {
		goto ao
	}
	b5 = bZ
	b6 = bY
ap:
	aF = b5
	aG = b6 + 8
	b7 = bX
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9
	b8 = b7 - 1
	if b8 != 0 {
		aF = aF + 4
		aG = aG + 24
		b7 = b8
		goto aq
	}
h:
	ea = m.G0
	n = ea - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	ca = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1297498450, j, n+8)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ca
	if ca != 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = n + 12
	m.StepsLeft = b - 1
	ee = Fn14984(m, j, D)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eg != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cb = Fn14986(m, j, 2)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cb
	if cb|base.B2i32(ee != 1) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ei = Fn14910(m, b9, 36, D)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = ei
	ek = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ek != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cc = Fn14986(m, j, 4)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cc
	if cc != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	em = Fn14984(m, j, D)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*uint16)(unsafe.Add(a, uint32(eo))) = uint16(em)
	ep = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ep != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	eq = Fn14984(m, j, D)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if es != 0 {
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+56))
	m.StepsLeft = b - 1
	cd = Fn15127(m, l0, eq+ed, eu+4)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cd
	if cd != 0 {
		goto e
	}
	ce = 0
	ew = *(*int32)(unsafe.Add(a, uint32(x)+56))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	m.StepsLeft = b - 1
	ey = Fn14915(m, b9, 12, ce, ex, ce, D)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(eA)+32)) = ey
	eB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eB != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cf = Fn14985(m, j, et)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cf
	if cf != 0 {
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(x)+56))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	m.StepsLeft = b - 1
	cg = Fn14993(m, j, eE<<3)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cg
	if cg != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if aH == 0 {
		goto k
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if ch == 0 {
		goto k
	}
	E = aH
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)+36))
	T = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(T+3) < uint32(eG) {
		goto as
	}
	ck = 0
	cl = T
at:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cl
	*(*int32)(unsafe.Add(a, uint32(E))) = ck
	cm = E + 4
	eH = *(*int32)(unsafe.Add(a, uint32(j)+36))
	U = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(U+1) < uint32(eH) {
		goto au
	}
	cp = 0
	cq = U
av:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cq
	eI = cp & 65535
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+36))
	V = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(V+1) < uint32(eJ) {
		goto aw
	}
	ct = 0
	cu = V
ax:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cu
	aI = ct & 65535
	*(*uint16)(unsafe.Add(a, uint32(E+6))) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	cv = 65535
	if base.B2i32(aJ == cv)&base.B2i32(aI == cv) != 0 {
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(aJ) < uint32(eK) {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8
k:
	m.StepsLeft = b - 1
	Fn14995(m, j)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eO != 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(cx)+32))
	if aK == 0 {
		goto s
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if cy == 0 {
		goto s
	}
	W = aK
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	h = 0
	if f <= 1935833198 {
		goto aB
	}
	if f <= 1970168942 {
		goto aC
	}
	if f <= 1986228845 {
		goto aD
	}
	if f <= 1986815855 {
		goto aE
	}
	if f == 1986815856 {
		goto aF
	}
	if f != 2020108148 {
		g = h
		goto c
	}
	d = l0 + 476
a:
	if d != 0 {
		goto aG
	}
aH:
	cz = W + 12
	if uint32(cz) < uint32(aK+cy*12) {
		W = cz
		goto aA
	}
s:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = fa | 256
e:
	m.G0 = n + 16
	goto x
O:
	ag = e << 2
	ah = a0 + l + 20
	ai = l + r
	a8 = I
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = ai + k
	a9 = ah + k
	ba = a9 + ag
	*(*int32)(unsafe.Add(a, uint32(L+32))) = ba
	*(*int32)(unsafe.Add(a, uint32(L+20))) = a9
	bb = ag + ba
	*(*int32)(unsafe.Add(a, uint32(L+44))) = bb
	*(*int32)(unsafe.Add(a, uint32(L+56))) = ag + bb
	bc = ah + e<<4
	aj = a8 + 4
	if q&65532 != aj {
		ah = bc
		ai = ai + 48
		a8 = aj
		goto aI
	}
	if a7 == 0 {
		goto o
	}
	bd = bc + k
	be = aj
	goto P
R:
	bm = 0
	bn = a6 + af
	goto T
V:
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = de
	bq = e
	as = a3
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	at = Fn15005(m, i, 22170848, c+4)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	if at != 0 {
		p = at
		goto d
	}
	au = o + 16
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	av = o + 4
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	bs = 8
	bt = o + bs
	ff = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ff
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	dj = int32(uint32(br) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(o+18))))
	*(*uint8)(unsafe.Add(a, uint32(dk)+1)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	do = int32(uint32(dn) >> (uint(bs) % 32))
	*(*uint8)(unsafe.Add(a, uint32(dm)+2)) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*uint8)(unsafe.Add(a, uint32(dp)+3)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(dr)+4)) = uint8(ds)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(dt)
	N = *(*int32)(unsafe.Add(a, uint32(bt)))
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if du <= N {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = N
	*(*int32)(unsafe.Add(a, uint32(av))) = N
aM:
	bu = bq - 1
	if bu != 0 {
		o = o + 24
		bq = bu
		as = as + 2
		goto aJ
	}
	goto W
aK:
	dv = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if N <= dv {
		goto aM
	}
	goto aL
X:
	dA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	Fn15119(m, l0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn14985(m, i, dA)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aw
	if aw != 0 {
		p = aw
		goto d
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if dD == 0 {
		aB = O
		goto q
	}
	goto Y
Z:
	by = 4
	goto aa
ac:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bB = 8
	bC = bA<<(uint(bB)%32) | int32(uint32(bA)>>(uint(bB)%32))
	bD = P + 2
	goto ad
ae:
	bE = az + 2
	goto af
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = dK
	bF = e
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(Q+3) < uint32(dL) {
		goto aO
	}
	bI = 0
	bJ = Q
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aA))) = bI
	bK = bF - 1
	if bK != 0 {
		aA = aA + 4
		bF = bK
		goto aN
	}
	goto ah
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	bH = 16711935
	bI = base.I32_rotr(bG&bH, int32(8)) | base.I32_rotr(bG, int32(24))&bH
	bJ = Q + 4
	goto aP
ai:
	bP = 65535
	goto al
aj:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bM = 8
	bN = bL<<(uint(bM)%32) | int32(uint32(bL)>>(uint(bM)%32))
	bO = R + 2
	goto ak
am:
	bU = 2
	dT = *(*int32)(unsafe.Add(a, uint32(aC)+176))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bU, bT, c)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	if dU == 0 {
		goto h
	}
	bV = bU
	goto an
ao:
	s = bZ
	t = bY
	b0 = e & -8
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 8
	d1 = *(*int32)(unsafe.Add(a, uint32(t+aE)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	b1 = 32
	d2 = *(*int32)(unsafe.Add(a, uint32(t+b1)))
	*(*int32)(unsafe.Add(a, uint32(s+4))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(t+56)))
	*(*int32)(unsafe.Add(a, uint32(s+aE))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(t+80)))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(t+104)))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(t+128)))
	*(*int32)(unsafe.Add(a, uint32(s+20))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(t+152)))
	*(*int32)(unsafe.Add(a, uint32(s+24))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(t+176)))
	*(*int32)(unsafe.Add(a, uint32(s+28))) = d8
	b2 = s + b1
	b3 = t + 192
	b4 = b0 - aE
	if b4 != 0 {
		s = b2
		t = b3
		b0 = b4
		goto aQ
	}
	if bX == 0 {
		goto h
	}
	b5 = b2
	b6 = b3
	goto ap
as:
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	cj = 16711935
	ck = base.I32_rotr(ci&cj, int32(8)) | base.I32_rotr(ci, int32(24))&cj
	cl = T + 4
	goto at
au:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	co = 8
	cp = cn<<(uint(co)%32) | int32(uint32(cn)>>(uint(co)%32))
	cq = U + 2
	goto av
aw:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	cs = 8
	ct = cr<<(uint(cs)%32) | int32(uint32(cr)>>(uint(cs)%32))
	cu = V + 2
	goto ax
r:
	cw = E + 12
	if uint32(cw) < uint32(aH+ch*12) {
		E = cw
		goto ar
	}
	goto k
ay:
	eL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+aJ*20)))
	if uint32(aI) < uint32(eM) {
		goto r
	}
	goto az
c:
	d = g
	goto a
aF:
	g = l0 + 316
	goto c
aR:
	if f != 1986294627 {
		g = h
		goto c
	}
	d = l0 + 314
	goto a
aS:
	d = l0 + 326
	goto a
aT:
	d = l0 + 328
	goto a
aU:
	d = l0 + 312
	goto a
aV:
	d = l0 + 502
	goto a
aW:
	d = l0 + 500
	goto a
aX:
	d = l0 + 414
	goto a
aY:
	d = l0 + 416
	goto a
aZ:
	d = l0 + 408
	goto a
a0:
	d = l0 + 412
	goto a
a1:
	d = l0 + 406
	goto a
a2:
	d = l0 + 410
	goto a
a3:
	d = l0 + 400
	goto a
a4:
	d = l0 + 404
	goto a
a5:
	d = l0 + 398
	goto a
a6:
	d = l0 + 402
	goto a
a7:
	d = l0 + 460
	goto a
a8:
	d = l0 + 234
	goto a
a9:
	d = l0 + 236
	goto a
ba:
	if f != 1751347046 {
		g = h
		goto c
	}
	d = l0 + 238
	goto a
bb:
	d = l0 + 466
	goto a
bc:
	d = l0 + 464
	goto a
bd:
	d = l0 + 478
	goto a
be:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(e7) < 11 {
		g = h
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = e8 + 36
	goto a
bf:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(e5) < 10 {
		g = h
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = e6 + 32
	goto a
bg:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(e3) < 9 {
		g = h
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = e4 + 28
	goto a
bh:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(e1) < 8 {
		g = h
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = e2 + 24
	goto a
bi:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(eZ) < 7 {
		g = h
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = e0 + 20
	goto a
bj:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(eX) < 6 {
		g = h
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = eY + 16
	goto a
bk:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(eV) < 5 {
		g = h
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = eW + 12
	goto a
bl:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(eT) < 4 {
		g = h
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = eU + 8
	goto a
bm:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(eR) < 3 {
		g = h
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = eS + 4
	goto a
bn:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(eP) < 2 {
		g = h
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	d = eQ
	goto a
aB:
	if f <= 1751346272 {
		goto bo
	}
	if f <= 1751347821 {
		goto bp
	}
	switch f - 1751347822 {
	case 0:
		goto a9
	case 1, 2, 3, 4:
		g = h
		goto c
	case 5:
		goto a8
	default:
	}
	if f == 1751413603 {
		goto a7
	}
	if f != 1751934832 {
		g = h
		goto c
	}
	d = l0 + 462
	goto a
bo:
	switch f - 1735618608 {
	case 0:
		goto bn
	case 1:
		goto bm
	case 2:
		goto bl
	case 3:
		goto bk
	case 4:
		goto bj
	case 5:
		goto bi
	case 6:
		goto bh
	case 7:
		goto bg
	case 8:
		goto bf
	case 9:
		goto be
	default:
	}
	if f == 1668311156 {
		goto bd
	}
	if f != 1751216995 {
		g = h
		goto c
	}
	d = l0 + 458
	goto a
bp:
	switch f - 1751346273 {
	case 0:
		goto bc
	case 1, 2:
		g = h
		goto c
	case 3:
		goto bb
	default:
		goto ba
	}
aC:
	if f <= 1936750702 {
		goto bq
	}
	switch f - 1936750703 {
	case 0:
		goto a2
	case 1, 2, 3:
		g = h
		goto c
	case 4:
		goto a1
	default:
	}
	switch f - 1936750959 {
	case 0:
		goto a0
	case 1, 2, 3:
		g = h
		goto c
	case 4:
		goto aZ
	default:
	}
	switch f - 1937011311 {
	case 0:
		goto aY
	default:
		g = h
		goto c
	case 4:
		goto aX
	}
bq:
	switch f - 1935833199 {
	case 0:
		goto a6
	case 1, 2, 3:
		g = h
		goto c
	case 4:
		goto a5
	default:
	}
	switch f - 1935833455 {
	case 0:
		goto a4
	default:
		g = h
		goto c
	case 4:
		goto a3
	}
aD:
	switch f - 1970168943 {
	case 0:
		goto aW
	case 1, 2, 3:
		g = h
		goto c
	case 4:
		goto aV
	default:
	}
	if f == 1986098019 {
		goto aU
	}
	if f != 1986228070 {
		g = h
		goto c
	}
	d = l0 + 330
	goto a
aE:
	switch f - 1986228846 {
	case 0:
		goto aT
	case 1, 2, 3, 4:
		g = h
		goto c
	case 5:
		goto aS
	default:
		goto aR
	}
aG:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(W+8))) = uint16(e9)
	goto aH
y:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = fb
	goto d
z:
	aM = e << 2
	aN = r + K + u + 20
	aO = u + r
	cG = cF
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = aO + k
	cH = aN + k
	cI = cH + aM
	*(*int32)(unsafe.Add(a, uint32(Y+32))) = cI
	*(*int32)(unsafe.Add(a, uint32(Y+20))) = cH
	cJ = aM + cI
	*(*int32)(unsafe.Add(a, uint32(Y+44))) = cJ
	*(*int32)(unsafe.Add(a, uint32(Y+56))) = aM + cJ
	cK = aN + e<<4
	aP = cG + 4
	if X&-4 != aP {
		aN = cK
		aO = aO + 48
		cG = aP
		goto br
	}
	if cE == 0 {
		goto l
	}
	cL = cK + k
	cM = aP
	goto A
C:
	aa = aL
	cW = cD + af
	goto J
bs:
	F = 8803890
	goto j
E:
	if z == 1769234796 {
		goto bs
	}
	if z != 1869640570 {
		goto m
	}
	F = 8663366
	goto j
F:
	if z == 2003265652 {
		F = 8454152
		goto j
	}
	if z != 2003072104 {
		goto m
	}
	F = 8638494
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(cS))) = G
	goto n
I:
	G = 8638494
	goto f
H:
	G = 8448506
	goto f
bt:
	G = 8803890
	goto f
G:
	if A == 1769234796 {
		goto bt
	}
	if A != 1869640570 {
		goto n
	}
	G = 8663366
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(aa))) = H
	goto i
M:
	H = 8638494
	goto g
L:
	H = 8448506
	goto g
bu:
	H = 8803890
	goto g
K:
	if B == 1769234796 {
		goto bu
	}
	if B != 1869640570 {
		goto i
	}
	H = 8663366
	goto g
}
func Fn15149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, dv, c, dw, p, bc, P, Q, bd, dx, be, dy, bf, aq, ar, dz int32
	var bg, e, bh, dA, dB, h, dC, dD, bi, dE, dF, bj, bk, bl, bm, bn int32
	var x, as, dG, dH, dI, y, at, bo, bp, bq, au, r, br, R, s, bs int32
	var o, bt, bu, av, aw, dJ, S, bv, dK, bw, dL, bx, dM, z, by, bz int32
	var T, bA, bB, bC, bD, bE, bF, ax, bG, bH, dN, bI, bJ, bK, U, bL int32
	var bM, q, bN, dO, dP, dQ, f, bO, bP, bQ, bR, bS, bT, bU, A, B int32
	var bV, bW, ay, az, bX, aA, aB, bY, V, bZ, b0, b1, aC, b2, aD, dR int32
	var b3, dS, t, b4, dT, dU, dV, dW, i, C, dX, I, W, g, aE, X int32
	var b5, b6, d, j, b7, b8, b9, Y, Z, ca, cb, aa, ab, cc, cd, ce int32
	var aF, cf, aG, aH, cg, ch, ci, cj, ck, ac, ad, cl, cm, J, cn, co int32
	var cp, aI, cq, aJ, aK, cr, cs, ct, aL, cu, cv, D, E, cw, dY, aM int32
	var dZ, d0, d1, aN, cx, aO, cy, aP, aQ, cz, d2, cA, cB, cC, k, l int32
	var F, ae, cD, K, cE, aR, af, ag, cF, d3, d4, cG, cH, cI, cJ, L int32
	var cK, aS, d5, d6, aT, cL, cM, cN, cO, u, aU, cP, cQ, cR, aV, G int32
	var d7, d8, cS, cT, cU, cV, cW, v, H, d9, cX, ea, ah, cY, cZ, c0 int32
	var ai, c1, aW, aX, aY, eb, aZ, c2, a0, a1, a2, ec, a3, c3, c4, c5 int32
	var w, c6, N, a4, c7, c8, c9, O, aj, da, db, a5, a6, dc, dd, de int32
	var ed, df, dg, ak, al, dh, di, dj, a7, a8, dk, ee, ef, eg, eh, n int32
	var ei, am, ej, ek, el, em, dl, an, dm, dn, en, do, ao, dp, dq, eo int64
	var dr, a9, ep, eq, er, es, et, eu, ba, bb, ds, dt, du int64
	ap = 0
	dv = m.G0
	c = dv - 9248
	m.G0 = c
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dw != 0 {
		goto v
	}
w:
	if l3 == 0 {
		goto m
	}
	bc = 0
	if l3 != 1 {
		goto x
	}
	ar = bc
y:
	if l8 != 0 {
		goto z
	}
	bg = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l4+ar<<2))) = bg
m:
	n = ap
a:
	m.G0 = c + 9248
	m.StepsLeft = b
	return n
B:
	e = 8
	bh = p + e
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	h = dA + dB
	if uint32(h) < uint32(bh) {
		n = e
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dC|dD<<8 != 1 {
		n = e
		goto a
	}
	bi = int32(uint32(l2) >> 16)
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if uint32(dE|dF<<8) <= uint32(bi) {
		n = e
		goto a
	}
	bj = bh + bi<<2
	if uint32(h) < uint32(bj+4) {
		n = e
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = 16711935
	bm = base.I32_rotr(bk&bl, int32(8)) | base.I32_rotr(bk, int32(24))&bl
	bn = h - p
	if uint32(bn) < uint32(bm) {
		n = e
		goto a
	}
	x = bm + p
	as = h - x
	if as < 7 {
		n = e
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dG != 1 {
		n = e
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	y = dH | dI<<8
	at = x + 3
	if uint32(int32(uint32(h-at)>>1)) < uint32(y) {
		n = e
		goto a
	}
	bo = at + y<<1
	if h-bo < 4 {
		n = e
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = 16711935
	au = base.I32_rotr(bp&bq, int32(8)) | base.I32_rotr(bp, int32(24))&bq
	if base.B2i32(uint32(as) <= uint32(au-1))|base.B2i32(uint32(as-au) < 4) != 0 {
		n = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	br = *(*int32)(unsafe.Add(a, uint32(p)+2))
	R = l2 & 65535
	s = x + au
	if s == 0 {
		q = e
		goto d
	}
	bs = s + 4
	if base.B2i32(uint32(h) < uint32(bs))|base.B2i32(uint32(h) <= uint32(bs)) != 0 {
		q = e
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if 3 < uint32((o-1)&255) {
		q = e
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = 16711935
	av = base.I32_rotr(bt&bu, int32(8)) | base.I32_rotr(bt, int32(24))&bu
	if uint32(av) <= uint32(R) {
		q = e
		goto d
	}
	aw = s + 5
	dJ = base.I32_div_u_s(h-aw, o)
	if uint32(dJ) <= uint32(av) {
		q = e
		goto d
	}
	S = aw + o*R
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if o == 1 {
		z = bv
		goto i
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	bw = dK | bv<<8
	if o == 2 {
		z = bw
		goto i
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	bx = dL | bw<<8
	if o == 3 {
		z = bx
		goto i
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	z = dM | bx<<8
i:
	by = o & 3
	if 4 <= uint32(o) {
		goto C
	}
	bE = 0
	bF = ap
D:
	ax = bF + (R+1)*o + s + 5
	bG = bE
	bH = by
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bI = dN | bG<<8
	bJ = 1
	bK = bH - bJ
	if bK != 0 {
		ax = ax + bJ
		bG = bI
		bH = bK
		goto E
	}
	U = bI
F:
	if uint32(U) <= uint32(z-1) {
		q = e
		goto d
	}
	bL = 1
	bM = aw + (av+bL)*o
	if uint32(h-bM) < uint32(U-bL) {
		q = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = U - z
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = bM + z - 1
	q = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = q
	if q != 0 {
		n = q
		goto a
	}
	if uint32(l3) < 129 {
		f = c + 8208
		goto n
	}
	bN = 0
	m.StepsLeft = b - 1
	dO = Fn14915(m, r, 8, bN, l3, bN, c+9244)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if dQ == 0 {
		f = dO
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 64
e:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	n = eh
	goto a
v:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if p != 0 {
		goto B
	}
	goto w
x:
	P = l4
	Q = l8
	bd = bc
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l8 != 0 {
		goto H
	}
	be = 0
I:
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if l8 != 0 {
		goto J
	}
	bf = 0
K:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bf
	aq = bd + 2
	if l3&-2 != aq {
		P = P + 8
		Q = Q + 4
		bd = aq
		goto G
	}
	if l3&1 == 0 {
		goto m
	}
	ar = aq
	goto y
H:
	dx = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
	be = base.B2i32(0 < dx)
	goto I
J:
	dy = int32(*(*int16)(unsafe.Add(a, uint32(Q+2))))
	bf = base.B2i32(0 < dy)
	goto K
z:
	dz = int32(*(*int16)(unsafe.Add(a, uint32(l8+ar<<1))))
	bg = base.B2i32(0 < dz)
	goto A
C:
	bz = ap
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = bz + 4
	if o&4 != T {
		bz = T
		goto L
	}
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(s+(R+bA)*o+T+bA)))
	bC = 16711935
	bD = base.I32_rotr(bB&bC, int32(8)) | base.I32_rotr(bB, int32(24))&bC
	if by == 0 {
		U = bD
		goto F
	}
	bE = bD
	bF = T
	goto D
n:
	bO = l3 << 3
	if bO != 0 {
		goto M
	}
N:
	bP = 16711935
	bQ = base.I32_rotr(br, int32(24))&bP | base.I32_rotr(br&bP, int32(8))
	bR = 0
	if base.B2i32(l8 == bR)|base.B2i32(l3 == bR) != 0 {
		goto o
	}
	bS = l3 & 3
	bT = 0
	if 4 <= uint32(l3) {
		goto O
	}
	az = bT
P:
	bX = bS
	aA = f + az<<3
	aB = l8 + az<<1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int64(*(*int16)(unsafe.Add(a, uint32(aB))))
	*(*int64)(unsafe.Add(a, uint32(aA))) = em << 16
	bY = bX - 1
	if bY != 0 {
		bX = bY
		aA = aA + 8
		aB = aB + 2
		goto Q
	}
o:
	if uint32(bn) <= uint32(bQ-1) {
		goto p
	}
	V = bQ + p
	bZ = h - V
	if bZ < 4 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	b1 = 16711935
	aC = base.I32_rotr(b0&b1, int32(8)) | base.I32_rotr(b0, int32(24))&b1
	b2 = V + 4
	aD = int32(uint32(h-b2) >> 2)
	if uint32(aC) <= uint32(aD) {
		goto R
	}
p:
	if c+8208 != f {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 8
	goto e
c:
	m.StepsLeft = b
	return 0
M:
	base.MemoryFill(m, f, int32(0), bO)
	goto N
O:
	bU = bT
	A = l8
	B = f
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int64(*(*int16)(unsafe.Add(a, uint32(A))))
	am = 16
	*(*int64)(unsafe.Add(a, uint32(B))) = ei << (uint(am) % 64)
	bV = 8
	ej = int64(*(*int16)(unsafe.Add(a, uint32(A+2))))
	*(*int64)(unsafe.Add(a, uint32(B+bV))) = ej << (uint(am) % 64)
	bW = 4
	ek = int64(*(*int16)(unsafe.Add(a, uint32(A+bW))))
	*(*int64)(unsafe.Add(a, uint32(B+16))) = ek << (uint(am) % 64)
	el = int64(*(*int16)(unsafe.Add(a, uint32(A+6))))
	*(*int64)(unsafe.Add(a, uint32(B+24))) = el << (uint(am) % 64)
	ay = bU + bW
	if l3&-4 != ay {
		bU = ay
		A = A + bV
		B = B + 32
		goto U
	}
	if bS == 0 {
		goto o
	}
	az = ay
	goto P
R:
	b3 = 0
	if base.B2i32(l3 == b3)|base.B2i32(int64(uint64(base.I64_extend_i32_u(l3)*base.I64_extend_i32_u(y))>>32) == 0) == b3 {
		goto V
	}
	t = l3 * y
	if uint32(t) < 2049 {
		i = c + 16
		goto q
	}
	b4 = 0
	m.StepsLeft = b - 1
	dT = Fn14915(m, r, 4, b4, t, b4, c+9244)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if dV == 0 {
		i = dT
		goto q
	}
	if c+8208 != f {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 64
	goto e
S:
	m.StepsLeft = b - 1
	Fn14912(m, r, f)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto c
	}
	goto T
V:
	if c+8208 != f {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 8
	goto e
Y:
	m.StepsLeft = b - 1
	Fn14912(m, r, f)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto c
	}
	goto Z
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	I = C + dX
	W = 0
	if t == W {
		goto aa
	}
	if uint32(I) <= uint32(C) {
		F = W
		ae = C
		goto j
	}
	g = W
	aE = C
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	b5 = X & 63
	b6 = t - g
	if uint32(b5) < uint32(b6) {
		goto ac
	}
	d = b6
ad:
	j = aE + 1
	b7 = 192
	if X&b7 == b7 {
		goto ae
	}
	if base.I32_extend8_s(X) < 0 {
		goto af
	}
	if 64 <= uint32(X) {
		goto ag
	}
	if uint32(I) < uint32(d+j) {
		K = 8
		goto k
	}
	if d == 0 {
		goto ah
	}
	aL = d & 3
	if uint32(d) < 4 {
		goto ai
	}
	cu = d & -4
	cv = g + cu
	D = j
	E = i + g<<2
	cw = cu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	aM = 4
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	*(*int32)(unsafe.Add(a, uint32(E+aM))) = dZ
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = d0
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = d1
	aN = D + aM
	cx = cw - aM
	if cx != 0 {
		D = aN
		E = E + 16
		cw = cx
		goto aj
	}
	if aL == 0 {
		k = cv
		l = aN
		goto b
	}
	aO = cv
	cy = aN
ak:
	aP = cy
	aQ = i + aO<<2
	cz = aL
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d2
	cA = 1
	cB = aP + cA
	cC = cz - cA
	if cC != 0 {
		aP = cB
		aQ = aQ + 4
		cz = cC
		goto al
	}
	k = aO + aL
	l = cB
b:
	if uint32(t) <= uint32(k) {
		F = k
		ae = l
		goto j
	}
	if uint32(l) < uint32(I) {
		g = k
		aE = l
		goto ab
	}
	F = k
	ae = l
j:
	if uint32(t) <= uint32(F) {
		goto r
	}
	cD = (t - F) << 2
	if cD == 0 {
		goto r
	}
	base.MemoryFill(m, i+F<<2, int32(0), cD)
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ae - C
	K = 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = K
	if K == 0 {
		goto am
	}
	if c+16 != i {
		goto an
	}
s:
	if f == c+8208 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn14912(m, r, f)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto c
	}
	goto e
W:
	m.StepsLeft = b - 1
	Fn14912(m, r, f)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	goto X
aa:
	F = W
	ae = C
	goto j
ac:
	d = b5 + 1
	goto ad
ae:
	if uint32(I) < uint32(j+d<<2) {
		K = 8
		goto k
	}
	if d == 0 {
		goto ao
	}
	if d == 1 {
		goto ap
	}
	b8 = d & -2
	b9 = g + b8
	Y = j
	Z = i + g<<2
	ca = b8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = 16711935
	ab = 8
	cc = 24
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.I32_rotr(cb&aa, ab) | base.I32_rotr(cb, cc)&aa
	cd = 4
	ce = *(*int32)(unsafe.Add(a, uint32(Y+cd)))
	*(*int32)(unsafe.Add(a, uint32(Z+cd))) = base.I32_rotr(ce&aa, ab) | base.I32_rotr(ce, cc)&aa
	aF = Y + ab
	cf = ca - 2
	if cf != 0 {
		Y = aF
		Z = Z + ab
		ca = cf
		goto aq
	}
	if d&1 == 0 {
		k = b9
		l = aF
		goto b
	}
	aG = b9
	aH = aF
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(aH)))
	ch = 16711935
	*(*int32)(unsafe.Add(a, uint32(i+aG<<2))) = base.I32_rotr(cg&ch, int32(8)) | base.I32_rotr(cg, int32(24))&ch
	k = aG + 1
	l = aH + 4
	goto b
ao:
	k = g
	l = j
	goto b
ap:
	aG = g
	aH = j
	goto ar
af:
	if d == 0 {
		goto as
	}
	ci = d << 2
	if ci != 0 {
		goto at
	}
au:
	k = d + g
	l = j
	goto b
as:
	k = g
	l = j
	goto b
at:
	base.MemoryFill(m, i+g<<2, int32(0), ci)
	goto au
ag:
	if uint32(I) < uint32(j+d<<1) {
		K = 8
		goto k
	}
	if d == 0 {
		goto av
	}
	if d == 1 {
		goto aw
	}
	cj = d & -2
	ck = g + cj
	ac = j
	ad = i + g<<2
	cl = cj
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	J = 8
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.I32_extend16_s(cm<<(uint(J)%32) | int32(uint32(cm)>>(uint(J)%32)))
	cn = 4
	co = 2
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(ac+co))))
	*(*int32)(unsafe.Add(a, uint32(ad+cn))) = base.I32_extend16_s(cp<<(uint(J)%32) | int32(uint32(cp)>>(uint(J)%32)))
	aI = ac + cn
	cq = cl - co
	if cq != 0 {
		ac = aI
		ad = ad + J
		cl = cq
		goto ax
	}
	if d&1 == 0 {
		k = ck
		l = aI
		goto b
	}
	aJ = ck
	aK = aI
ay:
	cr = 2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	ct = 8
	*(*int32)(unsafe.Add(a, uint32(i+aJ<<(uint(cr)%32)))) = base.I32_extend16_s(cs<<(uint(ct)%32) | int32(uint32(cs)>>(uint(ct)%32)))
	k = aJ + 1
	l = aK + cr
	goto b
av:
	k = g
	l = j
	goto b
aw:
	aJ = g
	aK = j
	goto ay
ah:
	k = g
	l = j
	goto b
ai:
	aO = g
	cy = j
	goto ak
am:
	if y == 0 {
		goto t
	}
	if uint32(aC) < uint32(aD) {
		goto az
	}
	cE = aD
aA:
	aR = i
	af = 0
	ag = at
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = ag + 2
	if uint32(h) < uint32(cF) {
		goto t
	}
	if l6 != 0 {
		goto aC
	}
	if af != 0 {
		goto f
	}
	c7 = 65536
aD:
	if l3 == 0 {
		goto f
	}
	a9 = base.I64_extend_i32_s(c7)
	c8 = 0
	if l3 != 1 {
		goto aE
	}
	a6 = c8
aF:
	dc = f + a6<<3
	et = *(*int64)(unsafe.Add(a, uint32(dc)))
	dd = 2
	eu = int64(*(*int32)(unsafe.Add(a, uint32(i+l3*af<<(uint(dd)%32)+a6<<(uint(dd)%32)))))
	*(*int64)(unsafe.Add(a, uint32(dc))) = et + eu*a9
f:
	de = af + 1
	if de != y {
		aR = aR + l3<<2
		af = de
		ag = cF
		goto aB
	}
t:
	if c+16 != i {
		goto aG
	}
aH:
	if l3 == 0 {
		goto u
	}
	ba = base.I64_extend_i32_u(16 - l5)
	df = 1
	bb = base.I64_extend_i32_u(df << (uint(l5^15) % 32))
	dg = 0
	if l3 != df {
		goto aI
	}
	a8 = dg
aJ:
	du = *(*int64)(unsafe.Add(a, uint32(f+a8<<3)))
	if l8 != 0 {
		goto aK
	}
	dk = base.I32_wrap_i64((du + bb) >> (uint(ba) % 64))
aL:
	*(*int32)(unsafe.Add(a, uint32(l4+a8<<2))) = dk
u:
	if c+8208 != f {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 0
	goto e
az:
	cE = aC
	goto aA
aC:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cG = d3 | d4<<8
	if uint32(cE) <= uint32(cG) {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b2+cG<<2)))
	cI = 16711935
	cJ = base.I32_rotr(cH&cI, int32(8)) | base.I32_rotr(cH, int32(24))&cI
	if uint32(bZ) <= uint32(cJ) {
		goto f
	}
	L = cJ + V
	if l7 == 0 {
		N = 65536
		goto h
	}
	cK = 0
	aS = h - L
	if aS < 2 {
		N = cK
		goto h
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aT = d5 | d6<<8
	cL = 2
	cM = L + cL
	if uint32(int32(uint32(h-cM)>>(uint(cL)%32))) < uint32(aT) {
		N = cK
		goto h
	}
	cN = 65536
	if aT == 0 {
		N = cN
		goto h
	}
	cO = aT
	u = cN
	aU = cM
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	cQ = 16711935
	cR = 8
	aV = base.I32_rotr(cP&cQ, cR) | base.I32_rotr(cP, int32(24))&cQ
	if base.B2i32(uint32(aS) < uint32(aV))|base.B2i32(uint32(aS-aV) < uint32(cR)) != 0 {
		goto l
	}
	G = aV + L
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cS = d7<<8 | d8
	if uint32(l7) <= uint32(cS) {
		w = u
		goto g
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	cU = 8
	cV = cT<<(uint(cU)%32) | int32(uint32(cT)>>(uint(cU)%32))
	if cV&65535 == 0 {
		w = u
		goto g
	}
	cW = 2
	v = *(*int32)(unsafe.Add(a, uint32(l6+cS<<(uint(cW)%32))))
	H = base.I32_extend16_s(cV) << (uint(cW) % 32)
	if v == H {
		w = u
		goto g
	}
	if v == 0 {
		goto l
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	cX = d9 << 8
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	ah = base.I32_extend16_s(cX|ea) << 2
	if H < ah {
		w = u
		goto g
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	cZ = 8
	c0 = base.I32_extend16_s(cY<<(uint(cZ)%32) | int32(uint32(cY)>>(uint(cZ)%32)))
	ai = c0 << 2
	c1 = 0
	if base.B2i32(ai < H)|base.B2i32(base.I32_extend16_s(cX) < c1)&base.B2i32(c1 < c0) != 0 {
		w = u
		goto g
	}
	if base.B2i32(v < ah)|base.B2i32(ai < v) != 0 {
		goto l
	}
	if v < H {
		goto aP
	}
	a0 = ai - v
	a1 = ai - H
	a2 = 0
	do = base.I64_extend_i32_s(a1)
	ec = base.B2i32(a1 < a2)
	if a1 < a2 {
		goto aQ
	}
	ao = do
aR:
	if ao == 0 {
		goto aS
	}
	dp = base.I64_extend_i32_s(a0)
	if a0 < 0 {
		goto aT
	}
	dq = dp
aU:
	eo = base.I64_div_u_s(dq<<16+int64(uint64(ao)>>1), ao)
	a3 = base.I32_wrap_i64(eo)
aV:
	if base.B2i32(a0 < 0)^ec != 0 {
		goto aW
	}
	c3 = a3
aX:
	c4 = c3
aY:
	dr = base.I64_extend_i32_s(c4) * base.I64_extend_i32_s(u)
	c5 = base.I32_wrap_i64(int64(uint64(dr+dr>>63+32768) >> 16))
	if c5 != 0 {
		w = c5
		goto g
	}
l:
	a4 = 0
aZ:
	if a4 != 0 {
		c7 = a4
		goto aD
	}
	goto f
h:
	a4 = N
	goto aZ
a0:
	N = w
	goto h
g:
	c6 = cO - 1
	if c6 != 0 {
		cO = c6
		u = w
		aU = aU + 4
		goto aO
	}
	goto a0
aP:
	aW = v - ah
	aX = H - ah
	aY = 0
	dl = base.I64_extend_i32_s(aX)
	eb = base.B2i32(aX < aY)
	if aX < aY {
		goto a1
	}
	an = dl
a2:
	if an == 0 {
		goto a3
	}
	dm = base.I64_extend_i32_s(aW)
	if aW < 0 {
		goto a4
	}
	dn = dm
a5:
	en = base.I64_div_u_s(dn<<16+int64(uint64(an)>>1), an)
	aZ = base.I32_wrap_i64(en)
a6:
	if base.B2i32(aW < 0)^eb != 0 {
		goto a7
	}
	c2 = aZ
a8:
	c4 = c2
	goto aY
a1:
	an = 0 - dl
	goto a2
a3:
	aZ = 2147483647
	goto a6
a4:
	dn = 0 - dm
	goto a5
a7:
	c2 = aY - aZ
	goto a8
aQ:
	ao = 0 - do
	goto aR
aS:
	a3 = 2147483647
	goto aV
aT:
	dq = 0 - dp
	goto aU
aW:
	c3 = a2 - a3
	goto aX
aE:
	c9 = c8
	O = f
	aj = aR
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int64)(unsafe.Add(a, uint32(O)))
	eq = int64(*(*int32)(unsafe.Add(a, uint32(aj))))
	*(*int64)(unsafe.Add(a, uint32(O))) = ep + eq*a9
	da = 8
	db = O + da
	er = *(*int64)(unsafe.Add(a, uint32(db)))
	es = int64(*(*int32)(unsafe.Add(a, uint32(aj+4))))
	*(*int64)(unsafe.Add(a, uint32(db))) = er + es*a9
	a5 = c9 + 2
	if l3&-2 != a5 {
		c9 = a5
		O = O + 16
		aj = aj + da
		goto a9
	}
	if l3&1 == 0 {
		goto f
	}
	a6 = a5
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn14912(m, r, i)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto c
	}
	goto aH
aI:
	ak = l4
	al = f
	dh = dg
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int64)(unsafe.Add(a, uint32(al)))
	if l8 != 0 {
		goto bb
	}
	di = base.I32_wrap_i64((ds + bb) >> (uint(ba) % 64))
bc:
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	dt = *(*int64)(unsafe.Add(a, uint32(al+8)))
	if l8 != 0 {
		goto bd
	}
	dj = base.I32_wrap_i64((dt + bb) >> (uint(ba) % 64))
be:
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = dj
	a7 = dh + 2
	if l3&-2 != a7 {
		ak = ak + 8
		al = al + 16
		dh = a7
		goto ba
	}
	if l3&1 == 0 {
		goto u
	}
	a8 = a7
	goto aJ
bb:
	di = base.B2i32(0 < ds)
	goto bc
bd:
	dj = base.B2i32(0 < dt)
	goto be
aK:
	dk = base.B2i32(0 < du)
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn14912(m, r, f)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto c
	}
	goto aN
an:
	m.StepsLeft = b - 1
	Fn14912(m, r, i)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto c
	}
	goto s
	goto s
}
func Fn15335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eN, c, aZ, d, a0, eO, co, eP, a1, h, eQ, eR, n, cp, eS, eT int32
	var eU, cq, a2, a3, eV, eW, eX, eY, cr, eZ, cs, ct, cu, cv, e0, e1 int32
	var o, U, cw, a4, V, a5, a6, a7, cx, cy, e2, cz, W, cA, e3, a8 int32
	var cB, X, cC, Y, cD, cE, cF, B, Z, cG, e4, aa, C, D, s, cH int32
	var a9, cI, cJ, cK, e5, t, ab, cL, cM, e6, cN, e7, E, F, u, ac int32
	var ad, e8, ba, bb, cO, bc, cP, cQ, e9, fa, ae, cR, G, fb, bd, af int32
	var fc, be, bf, cS, bg, cT, bh, fd, fe, ff, fg, fh, fi, i, l, cU int32
	var e, cV, bi, cW, cX, cY, cZ, fj, fk, c0, c1, ag, c2, c3, fl, c4 int32
	var fm, c5, fn, ah, fo, fp, fq, f, ai, aj, bj, c6, c7, c8, fr, fs int32
	var c9, ft, fu, da, fv, fw, j, ak, al, db, dc, fx, dd, de, df, dg int32
	var fy, fz, fA, dh, am, an, k, di, dj, dk, dl, dm, dn, do, dp, q int32
	var H, bk, dq, bl, dr, ao, ds, fB, fC, fD, fE, ap, v, fF, dt, du int32
	var aq, bm, p, bn, ar, w, fG, dv, x, dw, as, dx, bo, I, dy, at int32
	var dz, au, dA, bp, fH, bq, dB, br, bs, dC, dD, av, aw, bt, bu, ax int32
	var dE, dF, ay, J, dG, K, dH, az, bv, r, dI, dJ, bw, L, dK, bx int32
	var by, bz, bA, aA, y, dL, dM, bB, bC, bD, bE, bF, bG, bH, aB, dN int32
	var bI, aC, bJ, bK, bL, bM, bN, dO, dP, bO, aD, bP, aE, aF, bQ, dQ int32
	var bR, dR, dS, N, dT, aG, bS, O, dU, dV, bT, dW, aH, dX, bU, dY int32
	var dZ, d0, aI, aJ, bV, d1, bW, bX, d2, d3, bY, aK, bZ, aL, aM, b0 int32
	var d4, b1, b2, fI, fJ, fK, b3, fL, fM, fN, fO, g, b4, fP, d5, fQ int32
	var z, b5, fR, fS, d6, fT, d7, aN, P, aO, aP, fU, b6, b7, d8, b8 int32
	var d9, ea, Q, fV, fW, fX, b9, ca, eb, ec, ed, fY, R, ee, ef, eg int32
	var S, A, cb, aQ, aR, aS, aT, cc, cd, ce, cf, aU, cg, ch, aV, ci int32
	var cj, eh, ck, cl, cm, cn, ei, ej, fZ, f0, T int32
	var ek, aW, el, em, en, eo, f1, ep, aX, eq, er, es, et, f2, f3, f4 int64
	var f5, f6, f7, f8, eu, aY, ev, ew, ex, ey, f9, ez, eA, ga, eB, eC int64
	var eD, eE, gb, gc, eF, gd, eG, eH, eI, eJ, eK, eL, ge, eM, gf int64
	_, _, _ = e8, fc, fU
	eN = m.G0
	c = eN - 48
	m.G0 = c
	aZ = 6
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		T = aZ
		goto f
	}
	a0 = l2 - base.B2i32(l2 != 0)
	eO = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if uint32(eO) <= uint32(a0) {
		T = aZ
		goto f
	}
	if l3&9 != 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if co == 0 {
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+416))
	a1 = eP + a0<<4
	h = *(*int32)(unsafe.Add(a, uint32(d)+104))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+388))
	n = eR
	cp = co
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if eQ == eS {
		goto u
	}
v:
	cq = cp - 1
	if cq != 0 {
		n = n + 36
		cp = cq
		goto t
	}
e:
	if l3&16384 != 0 {
		T = aZ
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+416))
	b3 = fK + a0<<4
	fL = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+188))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = b4
	f3 = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = f3
	fP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = fP
	f4 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = f6
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	m.StepsLeft = b - 1
	d5 = Fn15336(m, l0+160, fN, fO, fM, fL)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto b
	}
	if d5 != 0 {
		T = d5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1869968492
	z = l0 + 108
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	fR = *(*int32)(unsafe.Add(a, uint32(b5)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fR
	f7 = *(*int64)(unsafe.Add(a, uint32(b5)+28))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b5)+20))
	*(*int64)(unsafe.Add(a, uint32(z))) = f8
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d6 = fS & -6
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = d6 | 4
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if uint32(fT) <= 23 {
		goto w
	}
x:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d7
	aN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+304))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if P != aO {
		goto y
	}
	Q = aN
z:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+324)))
	if fV&1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Q
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b9 = fX
	ca = Q
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	if l3&1 == 0 {
		goto C
	}
D:
	S = c + 8
	A = 0
	if base.B2i32(z == A)|base.B2i32(S == A) == A {
		goto E
	}
F:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ej
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fZ - ej
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f0 - ei
G:
	T = 0
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return T
H:
	a2 = n + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	eV = *(*int32)(unsafe.Add(a, uint32(n+24)))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+432))
	m.StepsLeft = b - 1
	eX = Fn14985(m, h, eV+eW)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto b
	}
	if eX != 0 {
		goto e
	}
	cr = n + 28
	eZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = 2
	ct = 1
	cu = a3 & ct
	if a3&cs != 0 {
		goto I
	}
	cv = cu | 4
J:
	m.StepsLeft = b - 1
	e0 = Fn14993(m, h, eZ*(int32(uint32(a3)>>(uint(cs)%32))&ct+cv))
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	if e0 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	U = o & 1
	if o&2 != 0 {
		goto K
	}
	cw = U | 4
L:
	a4 = cw + int32(uint32(o)>>2)&1
	V = *(*int32)(unsafe.Add(a, uint32(cr)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if o&64 == 0 {
		goto M
	}
	Y = o
N:
	cD = 0
	if base.B2i32(V == cD)|base.B2i32(Y&128 == cD) != 0 {
		goto c
	}
	cE = 0
	cF = V
	B = int32(uint32(V) >> 1)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = a6 + B*a4
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if U != 0 {
		goto P
	}
	aa = cG
	C = Z + 1
Q:
	if uint32(aa) <= uint32(a5) {
		goto R
	}
	D = B
	s = cE
S:
	cH = int32(uint32(D-s)>>1) + s
	a9 = a5 - aa + B
	if uint32(a9) < uint32(s) {
		goto T
	}
	cI = a9
U:
	if uint32(D) <= uint32(a9) {
		goto V
	}
	cJ = cI
W:
	if uint32(s) < uint32(D) {
		cE = s
		cF = D
		B = cJ
		goto O
	}
c:
	m.StepsLeft = b - 1
	Fn14995(m, h)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	goto e
u:
	eT = *(*int32)(unsafe.Add(a, uint32(n+4)))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if eT == eU {
		goto H
	}
	goto v
b:
	m.StepsLeft = b
	return 0
I:
	cv = cu + 5
	goto J
K:
	cw = U + 5
	goto L
M:
	a7 = o | 128
	*(*int32)(unsafe.Add(a, uint32(a2))) = a7
	cx = V * a4
	cy = a6 + cx
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if uint32(cy) <= uint32(e2) {
		goto X
	}
	X = o & -193
g:
	cC = X | 64
	*(*int32)(unsafe.Add(a, uint32(n+8))) = cC
	Y = cC
	goto N
X:
	if cx == 0 {
		X = a7
		goto g
	}
	cz = -1
	W = a6
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if U != 0 {
		goto Z
	}
	a8 = cA
aa:
	if a8 <= cz {
		goto ab
	}
	cB = W + a4
	if uint32(cB) < uint32(cy) {
		cz = a8
		W = cB
		goto Y
	}
	X = a7
	goto g
Z:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	a8 = e3 | cA<<8
	goto aa
ab:
	X = o & -193
	goto g
ac:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y&2 != 0 {
		goto ad
	}
	t = cK
	ab = C + 1
ae:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if Y&4 != 0 {
		goto af
	}
	cN = cM<<8 | cL
ag:
	m.StepsLeft = b - 1
	Fn14995(m, h)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	if t == 0 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+304))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if u == ac {
		goto ah
	}
	ad = 0
	ek = base.I64_extend_i32_s(u)
	e8 = base.B2i32(u < ad)
	if u < ad {
		goto ai
	}
	aW = ek
aj:
	if aW == 0 {
		goto ak
	}
	el = base.I64_extend_i32_s(ac)
	if ac < 0 {
		goto al
	}
	em = el
am:
	en = base.I64_extend_i32_s(F)
	if F < 0 {
		goto an
	}
	eo = en
ao:
	f1 = base.I64_div_u_s(em*eo+int64(uint64(aW)>>1), aW)
	ba = base.I32_wrap_i64(f1)
ap:
	bb = 0
	cO = F>>31 | 1
	if ac < bb {
		goto aq
	}
	bc = cO
ar:
	if u < ad {
		goto as
	}
	cP = bc
at:
	if cP < 0 {
		goto au
	}
	cQ = ba
av:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+304))
	fa = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ae = fa
	cR = cQ
	G = e9
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cR
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	bd = fb << 8
	af = 0
	ep = base.I64_extend_i32_s(G)
	fc = base.B2i32(G < af)
	if G < af {
		goto ax
	}
	aX = ep
ay:
	if aX == 0 {
		goto az
	}
	eq = base.I64_extend_i32_s(ae)
	if ae < 0 {
		goto aA
	}
	er = eq
aB:
	es = base.I64_extend_i32_s(bd)
	if bd < 0 {
		goto aC
	}
	et = es
aD:
	f2 = base.I64_div_u_s(er*et+int64(uint64(aX)>>1), aX)
	be = base.I32_wrap_i64(f2)
aE:
	bf = 0
	cS = bd>>31 | 1
	if ae < bf {
		goto aF
	}
	bg = cS
aG:
	if G < af {
		goto aH
	}
	cT = bg
aI:
	if cT < 0 {
		goto aJ
	}
	bh = be
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bh
	fd = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.StepsLeft = b - 1
	fe = Fn14985(m, h, fd+cN)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	if fe != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	fg = Fn14993(m, h, t)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	if fg != 0 {
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fi
	i = 8
	l = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cU = c + 24
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = e + 1
	if uint32(l) < uint32(cV) {
		k = i
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch bi&3 - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	cW = e + 2
	if uint32(l) < uint32(cW) {
		k = i
		goto a
	}
	cX = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	cY = 28
	f = cW
	ai = cX << (uint(cY) % 32) >> (uint(cY) % 32)
	aj = cX >> 4
h:
	bj = int32(uint32(bi)>>2) & 3
	switch bj - 1 {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
		j = f
		ak = bj
		al = bj
	}
i:
	db = int32(uint32(bi) >> 4)
	switch db&3 - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
		am = j
		an = bh
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+i))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+32))) = al
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ai
	*(*int32)(unsafe.Add(a, uint32(cU))) = am
	*(*int32)(unsafe.Add(a, uint32(c+28))) = int32(uint32(db) >> 2)
	*(*int32)(unsafe.Add(a, uint32(c+40))) = an
	k = 0
a:
	if k != 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch di {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	default:
		goto c
	}
P:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	aa = e4 | cG<<8
	C = Z + 2
	goto Q
R:
	if uint32(a5) <= uint32(aa) {
		goto ac
	}
	D = cF
	s = B + 1
	goto S
T:
	cI = cH
	goto U
V:
	cJ = cH
	goto W
ad:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	t = e5 | cK<<8
	ab = C + 2
	goto ae
af:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	cN = e6 | (cL<<8 | cM<<16)
	goto ag
ah:
	ae = F
	cR = F
	G = u
	goto aw
ai:
	aW = 0 - ek
	goto aj
ak:
	ba = 2147483647
	goto ap
al:
	em = 0 - el
	goto am
an:
	eo = 0 - en
	goto ao
aq:
	bc = bb - cO
	goto ar
as:
	cP = bb - bc
	goto at
au:
	cQ = ad - ba
	goto av
ax:
	aX = 0 - ep
	goto ay
az:
	be = 2147483647
	goto aE
aA:
	er = 0 - eq
	goto aB
aC:
	et = 0 - es
	goto aD
aF:
	bg = bf - cS
	goto aG
aH:
	cT = bf - bg
	goto aI
aJ:
	bh = af - be
	goto aK
aN:
	c3 = e + 7
	if uint32(l) < uint32(c3) {
		k = i
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	c4 = 16
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	c5 = 24
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	ah = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	f = c3
	ai = (fl<<(uint(c4)%32) | fm<<(uint(c5)%32) | fn<<(uint(ah)%32)) >> (uint(ah) % 32)
	aj = (fo<<(uint(c4)%32) | fp<<(uint(c5)%32) | fq<<(uint(ah)%32)) >> (uint(ah) % 32)
	goto h
aM:
	c0 = e + 5
	if uint32(l) < uint32(c0) {
		k = i
		goto a
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+3)))
	ag = 8
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	f = c0
	ai = base.I32_extend16_s(c1<<(uint(ag)%32) | int32(uint32(c1)>>(uint(ag)%32)))
	aj = base.I32_extend16_s(c2<<(uint(ag)%32) | int32(uint32(c2)>>(uint(ag)%32)))
	goto h
aL:
	cZ = e + 3
	if uint32(l) < uint32(cZ) {
		k = i
		goto a
	}
	fj = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	fk = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	f = cZ
	ai = fj
	aj = fk
	goto h
aQ:
	c9 = f + 4
	if uint32(l) < uint32(c9) {
		k = i
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	da = 8
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = c9
	ak = fv | fw<<(uint(da)%32)
	al = ft | fu<<(uint(da)%32)
	goto i
aP:
	c8 = f + 2
	if uint32(l) < uint32(c8) {
		k = i
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = c8
	ak = fs
	al = fr
	goto i
aO:
	c6 = f + 1
	if uint32(l) < uint32(c6) {
		k = i
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = c6
	ak = int32(uint32(c7) >> 4)
	al = c7 & 15
	goto i
aT:
	dg = j + 3
	if uint32(l) < uint32(dg) {
		k = i
		goto a
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	dh = 8
	am = dg
	an = (fy<<16 | fz<<24 | fA<<(uint(dh)%32)) >> (uint(dh) % 32)
	goto j
aS:
	dd = j + 2
	if uint32(l) < uint32(dd) {
		k = i
		goto a
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	df = 8
	am = dd
	an = base.I32_extend16_s(de<<(uint(df)%32) | int32(uint32(de)>>(uint(df)%32)))
	goto j
aR:
	dc = j + 1
	if uint32(l) < uint32(dc) {
		k = i
		goto a
	}
	fx = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	am = dc
	an = fx << 8
	goto j
k:
	if q < 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q^2147483647 < bk {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1651078259
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bl
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dr
	ao = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q << (uint(ao) % 32)
	ds = H << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bk << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dr << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = q + bk
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (H + 7) >> 3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (bl - ds) >> (uint(dq) % 32)
	fC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (fC>>2 + 32) & -64
	if l3&4194304 == bl {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn14995(m, h)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	goto G
aU:
	do = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(t) < uint32(int32(uint32(do*dp+7)>>3)) {
		goto c
	}
	q = do
	H = dp
	goto k
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dn = 1
	if uint32(int32(uint32(t+dn)>>(uint(dn)%32))*255) < uint32(dl*dm) {
		goto c
	}
	q = dl
	H = dm
	goto k
aV:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(dj*dk) <= uint32(t*15) {
		q = dj
		H = dk
		goto k
	}
	goto c
aX:
	m.StepsLeft = b - 1
	fD = Fn14937(m, l0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto b
	}
	if fD != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	dt = 1
	du = int32(uint32(fF)>>(uint(dt)%32)) & dt
	aq = l0 + 76
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bm == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if p == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if du != 0 {
		goto aZ
	}
	ar = 0 - bn
a0:
	w = p * bm
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if du != 0 {
		goto a1
	}
	dv = bn * (bm - 1)
a2:
	x = fG + dv
	switch di {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
d:
	goto aY
aZ:
	ar = bn
	goto a0
a1:
	dv = 0
	goto a2
l:
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(b2)
	goto d
a5:
	if w == 0 {
		goto d
	}
	bR = 0
	dR = bR
	dS = p
	N = x
	dT = w
	aG = x
	bS = 1
	O = ap
	dU = bR
	dV = bR
	bT = 128
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dV&1|base.B2i32(uint32(v) <= uint32(O)) != 0 {
		aI = dR
		aJ = bS
		bV = O
		goto m
	}
	dW = bS
	aH = O
	dX = v - O
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = dW ^ 1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dY != 0 {
		goto a8
	}
	dZ = 1
	d0 = dX - dZ
	if d0 != 0 {
		dW = bU
		aH = aH + dZ
		dX = d0
		goto a7
	}
	aI = 0
	aJ = bU
	bV = v
m:
	if aJ != 0 {
		goto a9
	}
	d1 = 0
ba:
	bW = d1 | dU
	bX = dS - 1
	if bX == 0 {
		goto bb
	}
	d3 = int32(uint32(bT) >> 1)
	if d3 != 0 {
		bY = bX
		aK = N
		bZ = aG
		aL = bW
		aM = d3
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bW)
	bY = bX
	aK = N + 1
	bZ = aG
	aL = 0
	aM = 128
n:
	b0 = 1
	d4 = dT - b0
	if d4 != 0 {
		dR = aI - b0
		dS = bY
		N = aK
		dT = d4
		aG = bZ
		bS = aJ
		O = bV
		dU = aL
		dV = base.B2i32(b0 < aI)
		bT = aM
		goto a6
	}
	if aM == 128 {
		goto d
	}
	b1 = aK
	b2 = aL
	goto l
a4:
	if w == 0 {
		goto d
	}
	ay = 0
	J = ay
	dG = p
	K = x
	dH = w
	az = x
	bv = ay
	r = ap
	dI = ay
	dJ = ay
	bw = 1
	L = 128
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dI&1 != 0 {
		bF = J
		bG = bv
		bH = r
		aB = bw
		goto o
	}
	if bw == 0 {
		goto bd
	}
	if uint32(v) <= uint32(r) {
		goto be
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bx = int32(uint32(dK) >> 4)
	by = r + 1
	bz = dK & 15
	bA = 0
bf:
	if bx != 0 {
		goto bg
	}
	aA = bz
	y = by
	dL = bA
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dL == 0 {
		goto bi
	}
	if uint32(v) <= uint32(y) {
		goto bj
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bB = dM & 15
	bC = int32(uint32(dM) >> 4)
	bD = y + 1
	bE = 0
bk:
	if bC == 0 {
		aA = bB
		y = bD
		dL = bE
		goto bh
	}
	bF = bB
	bG = bC
	bH = bD
	aB = bE
o:
	if aB != 0 {
		goto bl
	}
	dN = 0
bm:
	bI = bF
	aC = bG
	bJ = bH
	bK = aB
	bL = dN
p:
	bM = bL | dJ
	bN = dG - 1
	if bN == 0 {
		goto bn
	}
	dP = int32(uint32(L) >> 1)
	if dP != 0 {
		bO = bN
		aD = K
		bP = az
		aE = bM
		aF = dP
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bM)
	bO = bN
	aD = K + 1
	bP = az
	aE = 0
	aF = 128
q:
	bQ = 1
	dQ = dH - bQ
	if dQ != 0 {
		J = bI
		dG = bO
		K = aD
		dH = dQ
		az = bP
		bv = aC - bQ
		r = bJ
		dI = base.B2i32(bQ < aC)
		dJ = aE
		bw = bK
		L = aF
		goto bc
	}
	if aF != 128 {
		b1 = aD
		b2 = aE
		goto l
	}
	goto d
a3:
	dw = (v - ap) << 3
	if uint32(dw) < uint32(w) {
		goto bo
	}
	as = w
bp:
	if as == 0 {
		goto d
	}
	dx = 0
	bo = 128
	I = x
	dy = p
	at = x
	dz = dx
	au = ap
	dA = dx
	bp = as
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if (as^bp)&7 == 0 {
		goto br
	}
	bq = dz
	dB = au
bs:
	br = bq<<24>>31&bo | dA
	bs = dy - 1
	if bs == 0 {
		goto bt
	}
	dD = int32(uint32(bo) >> 1)
	if dD != 0 {
		av = dD
		aw = I
		bt = bs
		bu = at
		ax = br
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(br)
	av = 128
	aw = I + 1
	bt = bs
	bu = at
	ax = 0
r:
	dE = 1
	dF = bp - dE
	if dF != 0 {
		bo = av
		I = aw
		dy = bt
		at = bu
		dz = bq << (uint(dE) % 32)
		au = dB
		dA = ax
		bp = dF
		goto bq
	}
	if av != 128 {
		b1 = aw
		b2 = ax
		goto l
	}
	goto d
bo:
	as = dw
	goto bp
br:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bq = fH
	dB = au + 1
	goto bs
bt:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(br)
	dC = at + ar
	av = 128
	aw = dC
	bt = p
	bu = dC
	ax = 0
	goto r
bd:
	bx = J
	by = r
	bz = J
	bA = 1
	goto bf
be:
	bI = J
	aC = bv
	bJ = r
	bK = 1
	bL = L
	goto p
bg:
	bF = bz
	bG = bx
	bH = by
	aB = bA
	goto o
bi:
	bB = aA
	bC = aA
	bD = y
	bE = 1
	goto bk
bj:
	bI = aA
	aC = 0
	bJ = y
	bK = 1
	bL = L
	goto p
bl:
	dN = L
	goto bm
bn:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bM)
	dO = az + ar
	bO = p
	aD = dO
	bP = dO
	aE = 0
	aF = 128
	goto q
a8:
	aI = dY
	aJ = bU
	bV = aH + 1
	goto m
a9:
	d1 = bT
	goto ba
bb:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bW)
	d2 = aG + ar
	bY = p
	aK = d2
	bZ = d2
	aL = 0
	aM = 128
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = d6 | 260
	goto x
y:
	aP = 0
	eu = base.I64_extend_i32_s(P)
	fU = base.B2i32(P < aP)
	if P < aP {
		goto bu
	}
	aY = eu
bv:
	if aY == 0 {
		goto bw
	}
	ev = base.I64_extend_i32_s(aO)
	if aO < 0 {
		goto bx
	}
	ew = ev
by:
	ex = base.I64_extend_i32_s(aN)
	if aN < 0 {
		goto bz
	}
	ey = ex
bA:
	f9 = base.I64_div_u_s(ew*ey+int64(uint64(aY)>>1), aY)
	b6 = base.I32_wrap_i64(f9)
bB:
	b7 = 0
	d8 = aN>>31 | 1
	if aO < b7 {
		goto bC
	}
	b8 = d8
bD:
	if P < aP {
		goto bE
	}
	d9 = b8
bF:
	if d9 < 0 {
		goto bG
	}
	ea = b6
bH:
	Q = ea
	goto z
bu:
	aY = 0 - eu
	goto bv
bw:
	b6 = 2147483647
	goto bB
bx:
	ew = 0 - ev
	goto by
bz:
	ey = 0 - ex
	goto bA
bC:
	b8 = b7 - d8
	goto bD
bE:
	d9 = b7 - b8
	goto bF
bG:
	ea = aP - b6
	goto bH
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = Q
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b9 = Q
	ca = fW
	goto B
C:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	if ed == 0 {
		goto bI
	}
	ez = base.I64_extend_i32_s(eb)
	eA = base.I64_extend_i32_s(ec)
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = fY
	ee = ed
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int64(*(*int32)(unsafe.Add(a, uint32(R))))
	eB = ga * eA
	eC = 63
	eD = 32768
	eE = 16
	gb = int64(uint64(eB+eB>>(uint(eC)%64)+eD) >> (uint(eE) % 64))
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(gb)
	ef = R + 4
	gc = int64(*(*int32)(unsafe.Add(a, uint32(ef))))
	eF = gc * ez
	gd = int64(uint64(eF+eF>>(uint(eC)%64)+eD) >> (uint(eE) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ef))) = uint32(gd)
	eg = ee - 1
	if eg != 0 {
		R = R + 8
		ee = eg
		goto bJ
	}
	eG = ez
	eH = eA
bK:
	eI = eG * base.I64_extend_i32_s(b9)
	eJ = 63
	eK = 32768
	eL = 16
	ge = int64(uint64(eI+eI>>(uint(eJ)%64)+eK) >> (uint(eL) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(ge)
	eM = eH * base.I64_extend_i32_s(ca)
	gf = int64(uint64(eM+eM>>(uint(eJ)%64)+eK) >> (uint(eL) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gf)
	goto D
bI:
	eG = base.I64_extend_i32_s(eb)
	eH = base.I64_extend_i32_s(ec)
	goto bK
E:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if cb == 0 {
		goto bL
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cb == 1 {
		goto bM
	}
	aT = aQ + 8
	cc = aR
	cd = aR
	ce = aS
	cf = aS
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if cc < aU {
		goto bO
	}
	cg = cc
bP:
	if aU < cd {
		goto bQ
	}
	ch = cd
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cf < aV {
		goto bS
	}
	ci = cf
bT:
	if aV < ce {
		goto bU
	}
	cj = ce
bV:
	eh = aT + 8
	if uint32(eh) < uint32(aQ+cb<<3) {
		aT = eh
		cc = cg
		cd = ch
		ce = cj
		cf = ci
		goto bN
	}
	ck = cg
	cl = ch
	cm = cj
	cn = ci
s:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(S))) = cm
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cl
	goto F
bL:
	ck = 0
	cl = A
	cm = A
	cn = A
	goto s
bM:
	ck = aR
	cl = aR
	cm = aS
	cn = aS
	goto s
bO:
	cg = aU
	goto bP
bQ:
	ch = aU
	goto bR
bS:
	ci = aV
	goto bT
bU:
	cj = aV
	goto bV
}
func Fn16600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, i1, e, cX, cY, cZ, c0, O, P, Q, c1, i, be, c2, bf int32
	var c3, c4, c5, c6, c7, R, S, T, c8, bg, c9, da, db, bh, dc, dd int32
	var de, df, dg, bi, dh, di, dj, dk, dl, dm, dn, do, i2, i3, C, dp int32
	var bj, bk, c, U, d, dq, bl, V, dr, ds, dt, du, dv, dw, D, bm int32
	var dx, W, dy, dz, dA, X, dB, Y, bn, dC, bo, dD, dE, Z, aa, dF int32
	var bp, bq, dG, dH, dI, dJ, dK, i4, br, dL, dM, dN, dO, bs, dP, dQ int32
	var dR, ab, ac, ad, dS, dT, dU, dV, dW, dX, bt, dY, dZ, d0, d1, ae int32
	var i5, d2, d3, d4, bu, t, E, d5, af, u, ag, F, d6, d7, ah, bv int32
	var d8, bw, d9, ea, ai, eb, ec, ed, ee, ef, bx, eg, eh, ei, ej, by int32
	var ek, el, em, en, eo, aj, ak, al, ep, eq, er, i6, bz, es, bA, et int32
	var i7, bB, eu, bC, bD, ev, ew, ex, ey, ez, eA, eB, eC, eD, i8, bE int32
	var eE, eF, am, bF, bG, bH, eG, eH, eI, an, ao, G, eJ, eK, eL, eM int32
	var eN, eO, eP, k, p, ap, n, o, v, eQ, eR, aq, eS, eT, ar, bI int32
	var eU, bJ, eV, eW, as, at, eX, bK, bL, eY, eZ, e0, bM, e1, e2, e3 int32
	var au, av, aw, e4, e5, e6, i9, bN, e7, bO, e8, ja, bP, e9, fa, bQ int32
	var fb, fc, fd, fe, ff, fg, fh, fi, jb, jc, fj, fk, fl, jd, bR, fm int32
	var fn, fo, fp, bS, fq, fr, bT, fs, ax, ay, az, ft, fu, fv, fw, fx int32
	var bU, fy, fz, fA, fB, aA, je, fC, fD, fE, bV, w, H, fF, aB, x int32
	var aC, fG, fH, aD, bW, fI, bX, fJ, fK, aE, fL, fM, fN, fO, fP, bY int32
	var fQ, fR, fS, fT, bZ, fU, fV, fW, fX, fY, b0, fZ, aF, aG, aH, f0 int32
	var f1, f2, jf, b1, f3, b2, f4, jg, b3, f5, b4, b5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, jh, b6, gf, gg, aI, aJ, b7, gh, b8, gi, gj int32
	var q, r, aK, y, gk, z, gl, gm, aL, b9, gn, ca, gp, gq, aM, aN int32
	var gr, cb, cc, gs, gt, gu, cd, gv, gw, ji, gx, jj, gy, jk, gz, gA int32
	var aO, gB, gC, gD, gE, gF, gG, gH, ce, gI, gJ, cf, cg, I, aP, aQ int32
	var gK, gL, gM, gN, gO, gP, gQ, ch, gR, gS, gT, gU, aR, jl, gV, gW int32
	var gX, ci, A, J, gY, aS, cj, ck, aT, aU, aV, gZ, B, K, h, g0 int32
	var jm, g1, aW, cl, cm, cn, co, g2, g3, g4, g5, aX, cp, g6, cq, g7 int32
	var g8, aY, g9, ha, hb, hc, hd, cr, he, hf, hg, hh, cs, hi, hj, hk int32
	var hl, hm, aZ, hn, ho, hp, jn, ct, hq, hr, hs, ht, hu, hv, L, a0 int32
	var hw, a1, a2, a3, hx, cu, hy, hz, hA, cv, hB, hC, hD, hE, cw, cx int32
	var hF, hG, hH, hI, hJ, hK, hL, cy, hM, hN, hO, cz, hP, hQ, hR, hS int32
	var a4, hT, hU, hV, cA, cB, hW, hX, hY, hZ, a5, cC, j, cD, h0, f int32
	var h1, h2, h3, a6, cE, h4, cF, h5, h6, a7, h7, h8, h9, ia, ib, cG int32
	var ic, id, ie, ig, cH, ih, ii, cI, ij, cJ, ik, cK, a8, il, im, in int32
	var io, N, a9, ip, iq, ir, is, cL, cM, it, jo, iu, cN, cO, iv, cP int32
	var cQ, iw, ba, bb, jp, cR, jq, ix, jr, iy, js, iz, iA, iB, iC, iD int32
	var iE, cS, cT, bc, iF, iG, jt, iH, ju, iI, jv, iJ, iK, jw, iL, iM int32
	var iN, cU, cV, iO, jx, iP, iQ, s, iR, iS, iT, iU, bd, iV, iW, iX int32
	var iY, iZ, cW, i0, jy int32
	_ = i1
	g = l2 - l4
	l = g + 1
	i1 = base.B2i32(l < l4)
	if l < l4 {
		goto l
	}
	e = l4
m:
	cX = e << 2
	if l < l4 {
		goto n
	}
	cY = l
o:
	cZ = 2
	c0 = l2 << (uint(cZ) % 32)
	O = l1 + c0
	P = O - cX
	Q = l4 - l
	if l < l4 {
		goto p
	}
	c1 = 0
q:
	i = l3 + c1<<2
	be = cX + (l4+cY)<<(uint(cZ)%32) - c0 + l3 - 8
	c2 = e + 1
	bf = O - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = c2 - 1
	if c3 <= 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c6 = 4
	if c4 == c5 {
		be = be - c6
		c2 = c3
		bf = bf - c6
		goto r
	}
	if uint32(c5) <= uint32(c4) {
		C = 0
		goto t
	}
s:
	c7 = 0
	if e != 1 {
		goto u
	}
	dl = P
	dm = P
	dn = i
	do = c7
v:
	i2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	i3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = i2 - i3 - do
w:
	C = 1
t:
	dp = *(*int32)(unsafe.Add(a, uint32(O-4)))
	bj = 2
	bk = e - bj
	c = *(*int32)(unsafe.Add(a, uint32(i+bk<<(uint(bj)%32))))
	U = e - 1
	d = *(*int32)(unsafe.Add(a, uint32(i+U<<(uint(bj)%32))))
	dq = g - e
	if dq < 0 {
		goto x
	}
	bl = 2
	V = l2 << (uint(bl) % 32)
	dr = 16
	ds = int32(uint32(c) >> (uint(dr) % 32))
	dt = 65535
	du = c & dt
	dv = int32(uint32(l5) >> (uint(dr) % 32))
	dw = l5 & dt
	D = dp
	bm = l1
	dx = l0 - l4<<(uint(bl)%32)
	W = l1 - e<<(uint(bl)%32) - 4
	dy = dq + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = bm + V
	dA = dz - 8
	X = *(*int32)(unsafe.Add(a, uint32(dA)))
	if base.B2i32(D != d)|base.B2i32(X != c) == 0 {
		goto z
	}
	br = 16
	dL = int32(uint32(D) >> (uint(br) % 32))
	dM = dL * dw
	dN = D & 65535
	dO = dN * dw
	bs = dM + dN*dv + int32(uint32(dO)>>(uint(br)%32))
	dP = dL * dv
	if uint32(bs) < uint32(dM) {
		goto A
	}
	dQ = dP
B:
	dR = 65535
	ab = 16
	ac = X + (dO&dR | bs<<(uint(ab)%32))
	ad = D + int32(uint32(bs)>>(uint(br)%32)) + dQ + base.B2i32(uint32(ac) < uint32(X))
	dS = dz - 12
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = ad & dR
	dV = dU * ds
	dW = int32(uint32(ad) >> (uint(ab) % 32))
	dX = dU * du
	bt = dV + dW*du + int32(uint32(dX)>>(uint(ab)%32))
	dY = dW * ds
	if uint32(bt) < uint32(dV) {
		goto C
	}
	dZ = dY
D:
	d0 = dT - c
	d1 = dX&65535 | bt<<16
	ae = X - base.B2i32(uint32(dT) < uint32(c)) + d*(ad^-1) - (int32(uint32(bt)>>(uint(ab)%32)) + dZ) - base.B2i32(uint32(d0) < uint32(d1))
	i5 = base.B2i32(uint32(ac) <= uint32(ae))
	d2 = ad - i5
	d3 = d2 + 1
	if uint32(ac) <= uint32(ae) {
		goto E
	}
	d4 = 0
F:
	if uint32(ac) <= uint32(ae) {
		goto G
	}
	bu = 0
H:
	t = bu + (d0 - d1)
	E = d4 + ae + base.B2i32(uint32(t) < uint32(bu))
	if uint32(E) < uint32(d) {
		goto I
	}
	if base.B2i32(uint32(d) < uint32(E))|base.B2i32(uint32(c) <= uint32(t)) == 0 {
		af = E
		u = d3
		ag = t
		goto d
	}
	if uint32(t) < uint32(c) {
		goto J
	}
	d5 = 0
K:
	af = d5 - d + E
	u = d2 + 2
	ag = t - c
d:
	F = V + W
	d6 = int32(uint32(u) >> 16)
	d7 = u & 65535
	ah = F
	bv = i
	d8 = bk
	bw = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ea = *(*int32)(unsafe.Add(a, uint32(bv)))
	ai = 16
	eb = int32(uint32(ea) >> (uint(ai) % 32))
	ec = eb * d7
	ed = 65535
	ee = ea & ed
	ef = ee * d7
	bx = ec + ee*d6 + int32(uint32(ef)>>(uint(ai)%32))
	eg = bx<<(uint(ai)%32) | ef&ed
	eh = d9 - eg
	*(*int32)(unsafe.Add(a, uint32(ah))) = eh - bw
	ei = eb * d6
	if uint32(bx) < uint32(ec) {
		goto M
	}
	ej = ei
N:
	by = int32(uint32(bx)>>(uint(ai)%32)) + ej + base.B2i32(uint32(d9) < uint32(eg)) + base.B2i32(uint32(eh) < uint32(bw))
	ek = 4
	el = d8 - 1
	if el != 0 {
		ah = ah + ek
		bv = bv + ek
		d8 = el
		bw = by
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = ag - by
	em = base.B2i32(uint32(ag) < uint32(by))
	en = af - em
	if uint32(em) <= uint32(af) {
		am = en
		bF = u
		goto e
	}
	eo = 0
	if U != 1 {
		goto O
	}
	ez = F
	eA = F
	eB = i
	eC = eo
P:
	eD = *(*int32)(unsafe.Add(a, uint32(eB)))
	i8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	bE = eD + i8
	eE = bE + eC
	*(*int32)(unsafe.Add(a, uint32(ez))) = eE
	eF = base.B2i32(uint32(bE) < uint32(eD)) | base.B2i32(uint32(eE) < uint32(bE))
Q:
	am = eF + (en + d)
	bF = u - 1
e:
	bG = 4
	bH = dx - bG
	*(*int32)(unsafe.Add(a, uint32(bH+V))) = bF
	eG = bm - bG
	eH = dy - 1
	if 0 < eH {
		D = am
		bm = eG
		dx = bH
		W = W - bG
		dy = eH
		goto y
	}
	eI = l2 << 2
	an = am
	ao = bH + eI
	G = eI + eG - 8
R:
	if e < 2 {
		goto S
	}
	eJ = -1
	if e == 2 {
		goto T
	}
	eK = 16
	eL = int32(uint32(c) >> (uint(eK) % 32))
	eM = 65535
	eN = c & eM
	eO = int32(uint32(l5) >> (uint(eK) % 32))
	eP = l5 & eM
	k = G - e<<2 + 4
	p = an
	ap = G
	n = i
	o = e
	v = eJ
	eQ = ao
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = o - 2
	aq = ap - 4
	if uint32(v&d) <= uint32(p) {
		goto V
	}
	bR = 16
	fm = int32(uint32(p) >> (uint(bR) % 32))
	fn = fm * eP
	fo = p & 65535
	fp = fo * eP
	bS = fn + fo*eO + int32(uint32(fp)>>(uint(bR)%32))
	fq = fm * eO
	if uint32(bS) < uint32(fn) {
		goto W
	}
	fr = fq
X:
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	fs = 65535
	ax = 16
	ay = bT + (fp&fs | bS<<(uint(ax)%32))
	az = p + int32(uint32(bS)>>(uint(bR)%32)) + fr + base.B2i32(uint32(ay) < uint32(bT))
	ft = *(*int32)(unsafe.Add(a, uint32(aq)))
	fu = az & fs
	fv = fu * eL
	fw = int32(uint32(az) >> (uint(ax) % 32))
	fx = fu * eN
	bU = fv + fw*eN + int32(uint32(fx)>>(uint(ax)%32))
	fy = fw * eL
	if uint32(bU) < uint32(fv) {
		goto Y
	}
	fz = fy
Z:
	fA = ft - c
	fB = fx&65535 | bU<<16
	aA = bT - base.B2i32(uint32(ft) < uint32(c)) + d*(az^-1) - (int32(uint32(bU)>>(uint(ax)%32)) + fz) - base.B2i32(uint32(fA) < uint32(fB))
	je = base.B2i32(uint32(ay) <= uint32(aA))
	fC = az - je
	fD = fC + 1
	if uint32(ay) <= uint32(aA) {
		goto aa
	}
	fE = 0
ab:
	if uint32(ay) <= uint32(aA) {
		goto ac
	}
	bV = 0
ad:
	w = bV + (fA - fB)
	H = fE + aA + base.B2i32(uint32(w) < uint32(bV))
	if uint32(H) < uint32(d) {
		goto ae
	}
	if base.B2i32(uint32(d) < uint32(H))|base.B2i32(uint32(c) <= uint32(w)) == 0 {
		aB = H
		x = fD
		aC = w
		goto f
	}
	if uint32(w) < uint32(c) {
		goto af
	}
	fF = 0
ag:
	aB = fF - d + H
	x = fC + 2
	aC = w - c
f:
	fG = int32(uint32(x) >> 16)
	fH = x & 65535
	aD = k
	bW = n
	fI = eR
	bX = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	fK = *(*int32)(unsafe.Add(a, uint32(bW)))
	aE = 16
	fL = int32(uint32(fK) >> (uint(aE) % 32))
	fM = fL * fH
	fN = 65535
	fO = fK & fN
	fP = fO * fH
	bY = fM + fO*fG + int32(uint32(fP)>>(uint(aE)%32))
	fQ = bY<<(uint(aE)%32) | fP&fN
	fR = fJ - fQ
	*(*int32)(unsafe.Add(a, uint32(aD))) = fR - bX
	fS = fL * fG
	if uint32(bY) < uint32(fM) {
		goto ai
	}
	fT = fS
aj:
	bZ = int32(uint32(bY)>>(uint(aE)%32)) + fT + base.B2i32(uint32(fJ) < uint32(fQ)) + base.B2i32(uint32(fR) < uint32(bX))
	fU = 4
	fV = fI - 1
	if fV != 0 {
		aD = aD + fU
		bW = bW + fU
		fI = fV
		bX = bZ
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aC - bZ
	fW = base.B2i32(uint32(aC) < uint32(bZ))
	fX = aB - fW
	if uint32(fW) <= uint32(aB) {
		aI = fX
		aJ = v
		b7 = x
		goto g
	}
	fY = 1
	b0 = o - fY
	fZ = 0
	if b0 != fY {
		goto ak
	}
	ga = k
	gb = k
	gc = n
	gd = fZ
al:
	ge = *(*int32)(unsafe.Add(a, uint32(gc)))
	jh = *(*int32)(unsafe.Add(a, uint32(gb)))
	b6 = ge + jh
	gf = b6 + gd
	*(*int32)(unsafe.Add(a, uint32(ga))) = gf
	gg = base.B2i32(uint32(b6) < uint32(ge)) | base.B2i32(uint32(gf) < uint32(b6))
am:
	aI = gg + (fX + d)
	aJ = v
	b7 = x - 1
g:
	gh = 4
	b8 = eQ - gh
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7
	gi = 1
	gj = n + gh
	if gi < eR {
		p = aI
		ap = aq
		n = gj
		o = o - gi
		v = aJ
		eQ = b8
		goto U
	}
	q = aI
	r = aq
	aK = gj
	y = aJ
	gk = b8
an:
	z = r - 4
	if uint32(y&d) <= uint32(q) {
		goto ao
	}
	aO = 16
	gB = int32(uint32(q) >> (uint(aO) % 32))
	gC = 65535
	gD = l5 & gC
	gE = gB * gD
	gF = q & gC
	gG = int32(uint32(l5) >> (uint(aO) % 32))
	gH = gD * gF
	ce = gE + gF*gG + int32(uint32(gH)>>(uint(aO)%32))
	gI = gG * gB
	if uint32(ce) < uint32(gE) {
		goto ap
	}
	gJ = gI
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	cg = 65535
	I = 16
	aP = cf + (gH&cg | ce<<(uint(I)%32))
	aQ = q + int32(uint32(ce)>>(uint(aO)%32)) + gJ + base.B2i32(uint32(aP) < uint32(cf))
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	gL = aQ & cg
	gM = int32(uint32(c) >> (uint(I) % 32))
	gN = gL * gM
	gO = int32(uint32(aQ) >> (uint(I) % 32))
	gP = c & cg
	gQ = gP * gL
	ch = gN + gO*gP + int32(uint32(gQ)>>(uint(I)%32))
	gR = gM * gO
	if uint32(ch) < uint32(gN) {
		goto ar
	}
	gS = gR
as:
	gT = gK - c
	gU = gQ&65535 | ch<<16
	aR = cf - base.B2i32(uint32(gK) < uint32(c)) + d*(aQ^-1) - (int32(uint32(ch)>>(uint(I)%32)) + gS) - base.B2i32(uint32(gT) < uint32(gU))
	jl = base.B2i32(uint32(aP) <= uint32(aR))
	gV = aQ - jl
	gW = gV + 1
	if uint32(aP) <= uint32(aR) {
		goto at
	}
	gX = 0
au:
	if uint32(aP) <= uint32(aR) {
		goto av
	}
	ci = 0
aw:
	A = ci + (gT - gU)
	J = gX + aR + base.B2i32(uint32(A) < uint32(ci))
	if uint32(J) < uint32(d) {
		goto ax
	}
	if base.B2i32(uint32(d) < uint32(J))|base.B2i32(uint32(c) <= uint32(A)) == 0 {
		aS = J
		cj = gW
		ck = A
		goto h
	}
	if uint32(A) < uint32(c) {
		goto ay
	}
	gY = 0
az:
	aS = gY - d + J
	cj = gV + 2
	ck = A - c
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	aT = aS
	aU = y
	aV = cj
c:
	gZ = gk - 4
	*(*int32)(unsafe.Add(a, uint32(gZ))) = aV
	B = aT
	K = z
	h = gZ
	g0 = l4 & aU
aA:
	jm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if B == jm {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn16554(m, 8806969, 197, 8963985)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = l
	goto m
n:
	cY = l4
	goto o
p:
	c1 = Q
	goto q
u:
	R = P
	S = P
	T = i
	c8 = e & -2
	bg = c7
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	da = *(*int32)(unsafe.Add(a, uint32(T)))
	db = c9 - da
	*(*int32)(unsafe.Add(a, uint32(R))) = db - bg
	bh = 4
	dc = *(*int32)(unsafe.Add(a, uint32(S+bh)))
	dd = *(*int32)(unsafe.Add(a, uint32(T+bh)))
	de = dc - dd
	df = base.B2i32(uint32(c9) < uint32(da)) | base.B2i32(uint32(db) < uint32(bg))
	*(*int32)(unsafe.Add(a, uint32(R+bh))) = de - df
	dg = base.B2i32(uint32(dc) < uint32(dd)) | base.B2i32(uint32(de) < uint32(df))
	bi = 8
	dh = R + bi
	di = T + bi
	dj = S + bi
	dk = c8 - 2
	if dk != 0 {
		R = dh
		S = dj
		T = di
		c8 = dk
		bg = dg
		goto aC
	}
	if e&1 == 0 {
		goto w
	}
	dl = dh
	dm = dj
	dn = di
	do = dg
	goto v
x:
	an = dp
	ao = l0 + g<<2
	G = O - 8
	goto R
z:
	dB = 65535
	Y = V + W
	bn = i
	dC = e
	bo = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	dE = *(*int32)(unsafe.Add(a, uint32(bn)))
	Z = 16
	aa = int32(uint32(dE)>>(uint(Z)%32)) * dB
	dF = 65535
	bp = dE & dF * dB
	bq = aa + bp + int32(uint32(bp)>>(uint(Z)%32))
	dG = bq<<(uint(Z)%32) | bp&dF
	dH = dD - dG
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH - bo
	if uint32(bq) < uint32(aa) {
		goto aE
	}
	dI = aa
aF:
	dJ = 4
	dK = dC - 1
	if dK != 0 {
		Y = Y + dJ
		bn = bn + dJ
		dC = dK
		bo = int32(uint32(bq)>>(uint(Z)%32)) + dI + base.B2i32(uint32(dD) < uint32(dG)) + base.B2i32(uint32(dH) < uint32(bo))
		goto aD
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	am = i4
	bF = -1
	goto e
aE:
	dI = aa + 65536
	goto aF
A:
	dQ = dP + 65536
	goto B
C:
	dZ = dY + 65536
	goto D
E:
	d4 = d
	goto F
G:
	bu = c
	goto H
I:
	af = E
	u = d3
	ag = t
	goto d
J:
	d5 = -1
	goto K
M:
	ej = ei + 65536
	goto N
O:
	aj = F
	ak = F
	al = i
	ep = U & -2
	eq = eo
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bz = er + i6
	es = eq + bz
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	bA = 4
	et = *(*int32)(unsafe.Add(a, uint32(al+bA)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ak+bA)))
	bB = et + i7
	eu = bB + (base.B2i32(uint32(bz) < uint32(er)) | base.B2i32(uint32(es) < uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(aj+bA))) = eu
	bC = base.B2i32(uint32(bB) < uint32(et)) | base.B2i32(uint32(eu) < uint32(bB))
	bD = 8
	ev = aj + bD
	ew = al + bD
	ex = ak + bD
	ey = ep - 2
	if ey != 0 {
		aj = ev
		ak = ex
		al = ew
		ep = ey
		eq = bC
		goto aG
	}
	if U&1 == 0 {
		eF = bC
		goto Q
	}
	ez = ev
	eA = ex
	eB = ew
	eC = bC
	goto P
S:
	B = an
	K = G
	h = ao
	g0 = l4
	goto aA
T:
	q = an
	r = G
	aK = i
	y = eJ
	gk = ao
	goto an
V:
	eS = -1
	eT = 65535
	ar = k
	bI = n
	eU = o
	bJ = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ar)))
	eW = *(*int32)(unsafe.Add(a, uint32(bI)))
	as = 16
	at = int32(uint32(eW)>>(uint(as)%32)) * eT
	eX = 65535
	bK = eW & eX * eT
	bL = at + bK + int32(uint32(bK)>>(uint(as)%32))
	eY = bL<<(uint(as)%32) | bK&eX
	eZ = eV - eY
	*(*int32)(unsafe.Add(a, uint32(ar))) = eZ - bJ
	if uint32(bL) < uint32(at) {
		goto aI
	}
	e0 = at
aJ:
	bM = int32(uint32(bL)>>(uint(as)%32)) + e0 + base.B2i32(uint32(eV) < uint32(eY)) + base.B2i32(uint32(eZ) < uint32(bJ))
	e1 = 4
	e2 = eU - 1
	if e2 != 0 {
		ar = ar + e1
		bI = bI + e1
		eU = e2
		bJ = bM
		goto aH
	}
	if bM != p {
		goto aK
	}
	fj = eS
aL:
	fk = fj
	fl = v
aM:
	jd = *(*int32)(unsafe.Add(a, uint32(ap)))
	aI = jd
	aJ = fl
	b7 = fk
	goto g
aI:
	e0 = at + 65536
	goto aJ
aK:
	if uint32(bM&v) <= uint32(p) {
		fk = eS
		fl = 0
		goto aM
	}
	e3 = 0
	if o != 1 {
		goto aN
	}
	ff = k
	fg = k
	fh = n
	fi = e3
aO:
	jb = *(*int32)(unsafe.Add(a, uint32(fh)))
	jc = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = jb + jc + fi
aP:
	fj = -2
	goto aL
aN:
	au = k
	av = k
	aw = n
	e4 = o & -2
	e5 = e3
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	i9 = *(*int32)(unsafe.Add(a, uint32(av)))
	bN = e6 + i9
	e7 = e5 + bN
	*(*int32)(unsafe.Add(a, uint32(au))) = e7
	bO = 4
	e8 = *(*int32)(unsafe.Add(a, uint32(aw+bO)))
	ja = *(*int32)(unsafe.Add(a, uint32(av+bO)))
	bP = e8 + ja
	e9 = bP + (base.B2i32(uint32(bN) < uint32(e6)) | base.B2i32(uint32(e7) < uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(au+bO))) = e9
	fa = base.B2i32(uint32(bP) < uint32(e8)) | base.B2i32(uint32(e9) < uint32(bP))
	bQ = 8
	fb = au + bQ
	fc = aw + bQ
	fd = av + bQ
	fe = e4 - 2
	if fe != 0 {
		au = fb
		av = fd
		aw = fc
		e4 = fe
		e5 = fa
		goto aQ
	}
	if o&1 == 0 {
		goto aP
	}
	ff = fb
	fg = fd
	fh = fc
	fi = fa
	goto aO
W:
	fr = fq + 65536
	goto X
Y:
	fz = fy + 65536
	goto Z
aa:
	fE = d
	goto ab
ac:
	bV = c
	goto ad
ae:
	aB = H
	x = fD
	aC = w
	goto f
af:
	fF = -1
	goto ag
ai:
	fT = fS + 65536
	goto aj
ak:
	aF = k
	aG = k
	aH = n
	f0 = b0 & -2
	f1 = fZ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	jf = *(*int32)(unsafe.Add(a, uint32(aG)))
	b1 = f2 + jf
	f3 = f1 + b1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	b2 = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(aH+b2)))
	jg = *(*int32)(unsafe.Add(a, uint32(aG+b2)))
	b3 = f4 + jg
	f5 = b3 + (base.B2i32(uint32(b1) < uint32(f2)) | base.B2i32(uint32(f3) < uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aF+b2))) = f5
	b4 = base.B2i32(uint32(b3) < uint32(f4)) | base.B2i32(uint32(f5) < uint32(b3))
	b5 = 8
	f6 = aF + b5
	f7 = aH + b5
	f8 = aG + b5
	f9 = f0 - 2
	if f9 != 0 {
		aF = f6
		aG = f8
		aH = f7
		f0 = f9
		f1 = b4
		goto aR
	}
	if b0&1 == 0 {
		gg = b4
		goto am
	}
	ga = f6
	gb = f8
	gc = f7
	gd = b4
	goto al
ao:
	gl = -1
	gm = 65535
	aL = z
	b9 = aK
	gn = 2
	ca = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aL)))
	gq = *(*int32)(unsafe.Add(a, uint32(b9)))
	aM = 16
	aN = int32(uint32(gq)>>(uint(aM)%32)) * gm
	gr = 65535
	cb = gq & gr * gm
	cc = aN + cb + int32(uint32(cb)>>(uint(aM)%32))
	gs = cc<<(uint(aM)%32) | cb&gr
	gt = gp - gs
	*(*int32)(unsafe.Add(a, uint32(aL))) = gt - ca
	if uint32(cc) < uint32(aN) {
		goto aT
	}
	gu = aN
aU:
	cd = int32(uint32(cc)>>(uint(aM)%32)) + gu + base.B2i32(uint32(gp) < uint32(gs)) + base.B2i32(uint32(gt) < uint32(ca))
	gv = 4
	gw = gn - 1
	if gw != 0 {
		aL = aL + gv
		b9 = b9 + gv
		gn = gw
		ca = cd
		goto aS
	}
	if cd == q {
		goto aV
	}
	gx = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cd&y) <= uint32(q) {
		goto aW
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(aK)))
	jk = *(*int32)(unsafe.Add(a, uint32(z)))
	gz = gy + jk
	*(*int32)(unsafe.Add(a, uint32(z))) = gz
	gA = jj + gx + base.B2i32(uint32(gz) < uint32(gy))
	*(*int32)(unsafe.Add(a, uint32(r))) = gA
	aT = gA
	aU = y
	aV = -2
	goto c
aT:
	gu = aN + 65536
	goto aU
aV:
	ji = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = ji
	aU = y
	aV = gl
	goto c
aW:
	aT = gx
	aU = 0
	aV = gl
	goto c
ap:
	gJ = gI + 65536
	goto aq
ar:
	gS = gR + 65536
	goto as
at:
	gX = d
	goto au
av:
	ci = c
	goto aw
ax:
	aS = J
	cj = gW
	ck = A
	goto h
ay:
	gY = -1
	goto az
aB:
	if uint32(g0) <= uint32(B) {
		goto a
	}
	if 3 <= l4 {
		goto aX
	}
	L = B
aY:
	if l4 <= l {
		goto a
	}
	if C == 0 {
		cB = L
		goto j
	}
	a0 = l1 + g<<2
	hw = 0
	if Q != 1 {
		goto aZ
	}
	hJ = a0
	hK = a0
	hL = l3
	cy = hw
a0:
	hM = *(*int32)(unsafe.Add(a, uint32(hK)))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)))
	hO = hM - hN
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hO - cy
	cz = base.B2i32(uint32(hM) < uint32(hN)) | base.B2i32(uint32(hO) < uint32(cy))
a1:
	if cz == 0 {
		cB = L
		goto j
	}
	if L == 0 {
		goto a2
	}
	cB = L - 1
j:
	if base.B2i32(l2 == l4)|base.B2i32(l4-g < 2) != 0 {
		goto a
	}
	hW = 1
	hX = 2
	hY = 8
	hZ = l4<<3 - l2<<(uint(hX)%32) - hY
	a5 = cB
	cC = hZ + l3
	j = hW
	cD = l1 + hZ
	h0 = l2 ^ -1 + l4<<(uint(hW)%32)
	f = l4<<(uint(hX)%32) + l1 - hY
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	h2 = int32(uint32(h1) >> 16)
	h3 = h1 & 65535
	a6 = cD
	cE = h
	h4 = g
	cF = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	a7 = 16
	h7 = int32(uint32(h6) >> (uint(a7) % 32))
	h8 = h7 * h3
	h9 = 65535
	ia = h6 & h9
	ib = ia * h3
	cG = h8 + ia*h2 + int32(uint32(ib)>>(uint(a7)%32))
	ic = cG<<(uint(a7)%32) | ib&h9
	id = h5 - ic
	*(*int32)(unsafe.Add(a, uint32(a6))) = id - cF
	ie = h7 * h2
	if uint32(cG) < uint32(h8) {
		goto a5
	}
	ig = ie
a6:
	cH = int32(uint32(cG)>>(uint(a7)%32)) + ig + base.B2i32(uint32(h5) < uint32(ic)) + base.B2i32(uint32(id) < uint32(cF))
	ih = 4
	ii = h4 - 1
	if ii != 0 {
		a6 = a6 + ih
		cE = cE + ih
		h4 = ii
		cF = cH
		goto a4
	}
	cI = 0
	ij = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ij - cH
	if uint32(ij) < uint32(cH) {
		goto a7
	}
	if base.B2i32(f == f)|base.B2i32(j < 2) != 0 {
		s = cI
		goto b
	}
	iB = j - 1
	iC = 3
	iD = iB & iC
	if uint32(iC) <= uint32(j-2) {
		goto a8
	}
	iM = 1
a9:
	iN = f + iM<<2
	cU = iN
	cV = iN
	iO = iD
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = jx
	iP = 4
	iQ = iO - 1
	if iQ != 0 {
		cU = cU + iP
		cV = cV + iP
		iO = iQ
		goto ba
	}
	s = cI
b:
	iR = s
bb:
	if iR != 0 {
		goto bc
	}
	iY = a5
bd:
	iZ = 1
	cW = 4
	i0 = h0 - iZ
	if 0 < i0 {
		a5 = iY
		cC = cC - cW
		j = j + iZ
		cD = cD - cW
		h0 = i0
		f = f - cW
		goto a3
	}
a:
	m.StepsLeft = b
	return C
aX:
	g1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 2 <= g {
		goto be
	}
	hu = B
	hv = g1
bf:
	*(*int32)(unsafe.Add(a, uint32(K))) = hv
	L = hu
	goto aY
be:
	aW = B
	cl = e<<2 + h - 12
	cm = 1
	cn = K - 4
	co = g1
	g2 = bk
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	g4 = int32(uint32(g3) >> 16)
	g5 = g3 & 65535
	aX = cn
	cp = i
	g6 = cm
	cq = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	aY = 16
	g9 = int32(uint32(g8) >> (uint(aY) % 32))
	ha = g9 * g5
	hb = 65535
	hc = g8 & hb
	hd = hc * g5
	cr = ha + hc*g4 + int32(uint32(hd)>>(uint(aY)%32))
	he = cr<<(uint(aY)%32) | hd&hb
	hf = g7 - he
	*(*int32)(unsafe.Add(a, uint32(aX))) = hf - cq
	hg = g9 * g4
	if uint32(cr) < uint32(ha) {
		goto bi
	}
	hh = hg
bj:
	cs = int32(uint32(cr)>>(uint(aY)%32)) + hh + base.B2i32(uint32(g7) < uint32(he)) + base.B2i32(uint32(hf) < uint32(cq))
	hi = 4
	hj = g6 - 1
	if hj != 0 {
		aX = aX + hi
		cp = cp + hi
		g6 = hj
		cq = cs
		goto bh
	}
	if uint32(co) < uint32(cs) {
		goto bk
	}
	ct = aW
bl:
	hq = 4
	hr = 1
	hs = co - cs
	ht = g2 - hr
	if 0 < ht {
		aW = ct
		cl = cl - hq
		cm = cm + hr
		cn = cn - hq
		co = hs
		g2 = ht
		goto bg
	}
	hu = ct
	hv = hs
	goto bf
bi:
	hh = hg + 65536
	goto bj
bk:
	if aW != 0 {
		ct = aW - 1
		goto bl
	}
	hk = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = hk - 1
	if hk != 0 {
		goto a
	}
	hl = 1
	if g <= hl {
		goto bm
	}
	hm = g
bn:
	aZ = h + 4
	hn = hm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = hn - 1
	if ho != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn16554(m, 8806969, 248, 8973520)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	hm = hl
	goto bn
bp:
	hp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hp - 1
	if hp == 0 {
		aZ = aZ + 4
		hn = ho
		goto bo
	}
	goto a
i:
	m.StepsLeft = b
	return 0
aZ:
	a1 = a0
	a2 = a0
	a3 = l3
	hx = Q & -2
	cu = hw
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(a2)))
	hz = *(*int32)(unsafe.Add(a, uint32(a3)))
	hA = hy - hz
	*(*int32)(unsafe.Add(a, uint32(a1))) = hA - cu
	cv = 4
	hB = *(*int32)(unsafe.Add(a, uint32(a2+cv)))
	hC = *(*int32)(unsafe.Add(a, uint32(a3+cv)))
	hD = hB - hC
	hE = base.B2i32(uint32(hy) < uint32(hz)) | base.B2i32(uint32(hA) < uint32(cu))
	*(*int32)(unsafe.Add(a, uint32(a1+cv))) = hD - hE
	cw = base.B2i32(uint32(hB) < uint32(hC)) | base.B2i32(uint32(hD) < uint32(hE))
	cx = 8
	hF = a1 + cx
	hG = a3 + cx
	hH = a2 + cx
	hI = hx - 2
	if hI != 0 {
		a1 = hF
		a2 = hH
		a3 = hG
		hx = hI
		cu = cw
		goto bq
	}
	if Q&1 == 0 {
		cz = cw
		goto a1
	}
	hJ = hF
	hK = hH
	hL = hG
	cy = cw
	goto a0
a2:
	if l2 == l4 {
		cA = cz
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = hP - 1
	hQ = 0
	if hP != 0 {
		cA = hQ
		goto k
	}
	hR = 1
	if g <= hR {
		goto br
	}
	hS = g
bs:
	a4 = h + 4
	hT = hS
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = hT - 1
	if hU == 0 {
		goto bu
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = hV - 1
	if hV == 0 {
		a4 = a4 + 4
		hT = hU
		goto bt
	}
	cA = hQ
k:
	m.StepsLeft = b
	return C - cA
br:
	hS = hR
	goto bs
bu:
	m.StepsLeft = b
	return C - 1
a5:
	ig = ie + 65536
	goto a6
bv:
	iR = 0
	goto bb
a7:
	cJ = 1
	if j <= cJ {
		goto bw
	}
	ik = j
bx:
	cK = 4
	a8 = cI
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ik-1 == a8 {
		s = cJ
		goto b
	}
	il = f + cK
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = 1
	*(*int32)(unsafe.Add(a, uint32(il))) = im - in
	io = cK + 4
	N = a8 + in
	if im == 0 {
		cK = io
		a8 = N
		goto by
	}
	a9 = 0
	if f == f {
		s = a9
		goto b
	}
	ip = a8 + 2
	if j <= ip {
		s = a9
		goto b
	}
	iq = j ^ 2
	if (iq-N+1)&3 != 0 {
		goto bz
	}
	cO = ip
bA:
	if uint32(j-N-2) < 3 {
		s = a9
		goto b
	}
	iv = cO << 2
	cP = f
	cQ = f
	iw = j - cO
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = cP + iv
	bb = cQ + iv
	jp = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = jp
	cR = 4
	jq = *(*int32)(unsafe.Add(a, uint32(bb+cR)))
	*(*int32)(unsafe.Add(a, uint32(ba+cR))) = jq
	ix = 8
	jr = *(*int32)(unsafe.Add(a, uint32(bb+ix)))
	*(*int32)(unsafe.Add(a, uint32(ba+ix))) = jr
	iy = 12
	js = *(*int32)(unsafe.Add(a, uint32(bb+iy)))
	*(*int32)(unsafe.Add(a, uint32(ba+iy))) = js
	iz = 16
	iA = iw - cR
	if iA != 0 {
		cP = cP + iz
		cQ = cQ + iz
		iw = iA
		goto bB
	}
	s = a9
	goto b
bw:
	ik = cJ
	goto bx
bz:
	ir = f + io
	is = 0
	cL = ir
	cM = ir
	it = is
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = jo
	iu = 4
	cN = it - 1
	if is-(iq-(N-1))&3 != cN {
		cL = cL + iu
		cM = cM + iu
		it = cN
		goto bC
	}
	cO = N - cN + 1
	goto bA
a8:
	iE = 0
	cS = iE
	cT = iE
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = f + cS
	iF = 4
	iG = bc + iF
	jt = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = jt
	iH = bc + 8
	ju = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = ju
	iI = bc + 12
	jv = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = jv
	iJ = 16
	iK = bc + iJ
	jw = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = jw
	iL = cT + iF
	if iB&-4 != iL {
		cS = cS + iJ
		cT = iL
		goto bD
	}
	if iD == 0 {
		goto bv
	}
	iM = cT + 5
	goto a9
bc:
	if a5 != 0 {
		iY = a5 - 1
		goto bd
	}
	iS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = iS - 1
	if iS != 0 {
		goto a
	}
	iT = 1
	if g <= iT {
		goto bE
	}
	iU = g
bF:
	bd = h + 4
	iV = iU
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = iV - 1
	if iW == 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = iX - 1
	if iX == 0 {
		bd = bd + 4
		iV = iW
		goto bG
	}
	goto a
bE:
	iU = iT
	goto bF
}
func Fn16651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dA, lf, n, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, bg, dL, s int32
	var t, S, u, h, bh, lg, T, ah, lh, bi, v, U, dM, dN, dO, ai int32
	var bj, dP, dQ, dR, bk, bl, bm, dS, dT, bn, dU, bo, bp, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bq, br, eb int32
	var bs, ec, bt, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, l, d int32
	var bu, aj, li, lj, eo, i, ak, al, bv, bw, lk, ll, V, bx, W, lm int32
	var by, am, ep, bz, eq, er, es, et, eu, bA, ev, ew, ex, ey, ez, eA int32
	var bB, eB, bC, eC, G, H, eD, eE, eF, eG, bD, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, bE, bF, bG, bH, ln, lo, X, eP, Y, lp, bI, an, eQ int32
	var bJ, eR, eS, eT, eU, eV, bK, eW, eX, eY, eZ, e0, e1, bL, e2, bM int32
	var e3, I, J, e4, e5, e6, e7, bN, e8, e9, fa, fb, fc, fd, fe, ff int32
	var bO, bP, k, j, fg, c, bQ, fh, lq, bR, fi, bS, fj, lr, ls, fk int32
	var D, bT, fl, fm, fn, fo, ao, fp, fq, lt, lu, fr, E, bU, fs, ft int32
	var fu, fv, Z, bV, bW, ap, bX, fw, fx, fy, fz, fA, bY, fB, lv, lw int32
	var e, bZ, aq, fC, b0, fD, fE, fF, fG, fH, fI, fJ, fK, b1, fL, fM int32
	var ar, fN, b2, fO, as, fP, fQ, w, fR, x, lx, b3, ly, fS, lz, fT int32
	var lA, fU, lB, fV, lC, fW, lD, fX, fY, fZ, f0, b4, b5, f1, b6, f2 int32
	var f3, at, b7, aa, f4, f5, lE, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, b8, ab, gi, lF, gj, lG, gk, lH, gl, b9, ca, cb, au int32
	var av, lI, gm, lJ, gn, gp, gq, gr, gs, lK, cc, aw, gt, cd, gu, gv int32
	var gw, gx, gy, gz, gA, gB, ce, gC, gD, ax, gE, cf, gF, ay, gG, gH int32
	var y, gI, z, lL, cg, lM, gJ, lN, gK, lO, gL, lP, gM, lQ, gN, lR int32
	var gO, gP, gQ, gR, ch, ci, gS, cj, gT, gU, lS, ck, gV, lT, F, f int32
	var g, lU, cl, az, gW, gX, gY, gZ, cm, g0, g1, g2, g3, g4, cn, g5 int32
	var g6, g7, co, aA, g8, g9, ha, aB, A, hb, B, lV, cp, lW, hc, lX int32
	var hd, lY, he, lZ, hf, l5, hg, l6, hh, hi, hj, hk, cq, cr, l7, hl int32
	var hm, cs, ct, cu, o, aC, cv, aD, hn, ho, hp, cw, hq, cx, cy, aE int32
	var aF, l8, l9, cz, hr, ma, mb, hs, K, ht, cA, mc, ac, hu, aG, aH int32
	var aI, hv, cB, hw, hx, hy, cC, hz, hA, hB, hC, cD, cE, hD, hE, hF int32
	var hG, hH, hI, hJ, cF, hK, hL, hM, cG, hN, hO, aJ, hP, hQ, aK, aL int32
	var aM, hR, cH, hS, hT, hU, cI, hV, hW, hX, hY, cJ, cK, hZ, h0, h1 int32
	var h2, h3, h4, h5, cL, h6, h7, h8, h9, ia, aN, ib, md, ic, aO, id int32
	var aP, aQ, aR, ie, cM, ig, ih, ii, cN, ij, ik, il, im, cO, cP, in int32
	var io, ip, iq, ir, is, it, cQ, iu, iv, iw, ix, iy, iz, aS, iA, iB int32
	var iC, cR, cS, me, iD, iE, cT, iF, iG, cU, aT, cV, mf, mg, ad, cW int32
	var iH, mh, mi, iI, L, iJ, cX, mj, ae, iK, aU, aV, aW, iL, cY, iM int32
	var iN, iO, cZ, iP, iQ, iR, iS, c0, c1, iT, iU, iV, iW, iX, iY, iZ int32
	var c2, i0, i1, i2, c3, i3, i4, aX, i5, c4, i6, i7, i8, i9, c5, ja int32
	var aY, aZ, a0, jb, c6, jc, jd, je, c7, jf, jg, jh, ji, c8, c9, jj int32
	var jk, jl, jm, jn, jo, jp, da, jq, jr, js, jt, ju, a1, jv, mk, jw int32
	var a2, jx, db, jy, a3, jz, af, jA, a4, a5, a6, jB, dc, jC, jD, jE int32
	var dd, jF, jG, jH, jI, jJ, de, jK, jL, jM, jN, jO, jP, jQ, jR, ml int32
	var mm, jS, jT, jU, a7, jV, jW, jX, mn, p, C, q, mo, mp, mq, mr int32
	var jY, jZ, ms, mt, j0, r, j1, mu, j2, j3, j4, j5, j6, j7, j8, df int32
	var dg, j9, ka, kb, kc, kd, ke, dh, a8, kf, di, kg, kh, ki, a9, ba int32
	var bb, kj, dj, kk, kl, km, dk, kn, ko, kp, kq, kr, dl, ks, kt, ku int32
	var kv, kw, kx, ky, kz, mv, mw, mx, kA, dm, dn, kB, do, kC, dp, kD int32
	var kE, kF, ag, bc, kG, dq, dr, kH, my, kI, kJ, kK, kL, kM, kN, kO int32
	var N, O, kP, mz, bd, ds, mA, kQ, mB, kR, mC, kS, kT, kU, mD, kV int32
	var dt, du, kW, kX, dv, kY, dw, kZ, P, k0, be, k1, dx, dy, k2, mE int32
	var k3, k4, k5, k6, k7, k8, k9, Q, R, la, mF, bf, dz, mG, lb, mH int32
	var lc, mI, ld, le int32
	_, _, _, _ = lJ, l8, mf, mq
	dA = 0
	lf = m.G0
	n = lf - 16
	m.G0 = n
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dB == dA {
		goto y
	}
	s = l1
	t = l2
	S = l3
	u = l4
	h = dB
z:
	if u == 1 {
		goto A
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = en
	l = t - u
	d = l + 1
	if h&255 == en {
		goto B
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(h&(0-h))+uint32(_consts[47]))))
	eo = lj - 2
	if eo != 0 {
		i = eo
		goto m
	}
	k = s
	j = S
	fg = n
C:
	if u < d {
		goto D
	}
	c = d
E:
	if 2000 <= c {
		goto F
	}
	fA = d
G:
	bY = fA << 2
	if uint32(bY) <= 32512 {
		goto H
	}
	m.StepsLeft = b - 1
	lv = Fn16532(m, n+12, bY)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	e = lv
I:
	if c <= 179 {
		goto J
	}
	if uint32(c) <= 1999 {
		goto K
	}
	if c < d {
		goto L
	}
	p = d >> 1
	C = d - p
	q = e + C<<2
	m.StepsLeft = b - 1
	Fn16650(m, e, j, C, q)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16645(m, l0, k, e, C)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if C <= 31 {
		goto M
	}
	if 16 <= d {
		goto N
	}
	j0 = d
O:
	r = j0
e:
	j1 = r << 2
	m.StepsLeft = b - 1
	Fn16590(m, q, r, j, d, l0, C, q+j1)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	j2 = C + d - r
	if j2 <= 0 {
		goto f
	}
	j3 = 3
	j4 = 4
	j5 = 2
	j6 = 1
	j7 = q + j2<<(uint(j5)%32)
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	df = d*12 - j1 - p<<(uint(j3)%32) + e - j4
	dg = d<<(uint(j3)%32) - (p+r)<<(uint(j5)%32) + k - j4
	j9 = d<<(uint(j6)%32) - r - p + j6
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = 0
	kb = j9 - 1
	if kb <= ka {
		dh = ka
		goto Q
	}
	kc = *(*int32)(unsafe.Add(a, uint32(dg)))
	kd = *(*int32)(unsafe.Add(a, uint32(df)))
	ke = 4
	if kc == kd {
		df = df - ke
		dg = dg - ke
		j9 = kb
		goto P
	}
	dh = base.B2i32(uint32(kd) <= uint32(kc))
Q:
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8 - dh
	if uint32(dh) <= uint32(j8) {
		goto f
	}
	a8 = d*12 - r<<2 - p<<3 + e + 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = kf - 1
	if kf == 0 {
		a8 = a8 + 4
		goto R
	}
f:
	di = C << 2
	kg = k + di
	kh = di + q
	ki = 0
	if p != 1 {
		goto S
	}
	kw = q
	kx = kg
	ky = kh
	kz = ki
T:
	mv = *(*int32)(unsafe.Add(a, uint32(kx)))
	mw = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = mv - mw - kz
U:
	m.StepsLeft = b - 1
	Fn16645(m, l0+di, q, e, p)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
V:
	kA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kA == 0 {
		goto W
	}
	dp = l0
	kD = kA
	kE = d
X:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(dp))) = kF - kD
	ag = kE - 1
	if ag == kF {
		goto b
	}
	bc = dp + 4
	kG = ag & 3
	if kG != 0 {
		goto Y
	}
	kM = bc
	kN = bc
	kO = ag
Z:
	if 3 <= uint32(ag-1) {
		goto aa
	}
b:
	kU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if kU != 0 {
		goto ab
	}
ac:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kV == 0 {
		goto ad
	}
	dw = l0
	kZ = kV
	P = l
ae:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(dw))) = k0 - kZ
	if P == k0 {
		goto c
	}
	be = dw + 4
	k1 = P & 3
	if k1 != 0 {
		goto af
	}
	k7 = be
	k8 = be
	k9 = P
ag:
	if 3 <= uint32(P-1) {
		goto ah
	}
c:
	m.G0 = n + 16
	m.StepsLeft = b
	return
y:
	dC = l1
	dD = l2
	dE = l3
	dF = l4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = 1
	dH = dD - dG
	dI = dF - dG
	dJ = 4
	dK = dC + dJ
	bg = dE + dJ
	dL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dL == 0 {
		dC = dK
		dD = dH
		dE = bg
		dF = dI
		goto ai
	}
	s = dK
	t = dH
	S = bg
	u = dI
	h = dL
	goto z
A:
	bh = 0
	if h&1 == bh {
		goto aj
	}
	v = h
	U = bh
ak:
	dM = 2
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>1)&127)+uint32(_consts[48]))))
	dO = (dM - v*dN) * dN
	ai = dO * (dM - v*dO)
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != 0 {
		goto al
	}
	d6 = bj * ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = d6
	if 2 <= t {
		goto am
	}
n:
	goto c
aj:
	if h&254 == 0 {
		goto an
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(h&(0-h))+uint32(_consts[47]))))
	bi = lg - 2
ao:
	v = int32(uint32(h) >> (uint(bi) % 32))
	U = bi
	goto ak
d:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(T&(0-T))+uint32(_consts[47]))))
	bi = ah + lh
	goto ao
ap:
	if h&16711680 != 0 {
		goto aq
	}
	if h != 0 {
		goto ar
	}
	T = bh
	ah = 30
	goto d
an:
	if h&65280 == 0 {
		goto ap
	}
	T = int32(uint32(h) >> 8)
	ah = 6
	goto d
aq:
	T = int32(uint32(h) >> 16)
	ah = 14
	goto d
ar:
	T = int32(uint32(h) >> 24)
	ah = 22
	goto d
al:
	dP = 0
	if 2 <= t {
		goto as
	}
	d4 = dP
	d5 = bj
at:
	*(*int32)(unsafe.Add(a, uint32(l0+t<<2-4))) = (int32(uint32(d5)>>(uint(U)%32)) - d4) * ai
	goto n
as:
	dQ = int32(uint32(v) >> 16)
	dR = v & 65535
	bk = s + 4
	bl = dP
	bm = l0
	dS = bj
	dT = t - 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bk)))
	dU = int32(int64(int32(uint32(dS)>>(uint(U)%32))) | int64(bn<<(uint(32-U)%32)))
	bo = (dU - bl) * ai
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	bp = 16
	dV = int32(uint32(bo) >> (uint(bp) % 32))
	dW = dV * dR
	dX = bo & 65535
	dY = dW + dX*dQ + int32(uint32(dR*dX)>>(uint(bp)%32))
	dZ = dQ * dV
	if uint32(dY) < uint32(dW) {
		goto av
	}
	d0 = dZ
aw:
	d1 = int32(uint32(dY)>>(uint(bp)%32)) + base.B2i32(uint32(dU) < uint32(bl)) + d0
	d2 = 4
	d3 = dT - 1
	if d3 != 0 {
		bk = bk + d2
		bl = d1
		bm = bm + d2
		dS = bn
		dT = d3
		goto au
	}
	d4 = d1
	d5 = bn
	goto at
av:
	d0 = dZ + 65536
	goto aw
am:
	d7 = 4
	d8 = int32(uint32(v) >> 16)
	d9 = v & 65535
	ea = t - 1
	bq = s + d7
	br = d6
	eb = 0
	bs = l0 + d7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = 16
	ed = int32(uint32(br) >> (uint(bt) % 32))
	ee = ed * d9
	ef = br & 65535
	eg = ee + ef*d8 + int32(uint32(d9*ef)>>(uint(bt)%32))
	eh = d8 * ed
	if uint32(eg) < uint32(ee) {
		goto ay
	}
	ei = eh
az:
	ej = eb + int32(uint32(eg)>>(uint(bt)%32)) + ei
	ek = (ec - ej) * ai
	*(*int32)(unsafe.Add(a, uint32(bs))) = ek
	el = 4
	em = ea - 1
	if em != 0 {
		ea = em
		bq = bq + el
		br = ek
		eb = base.B2i32(uint32(ec) < uint32(ej))
		bs = bs + el
		goto ax
	}
	goto n
ay:
	ei = eh + 65536
	goto az
m:
	ak = l + 2
	if d < u {
		goto aA
	}
	al = u
aB:
	bv = al << 2
	if uint32(bv) <= 32512 {
		goto aC
	}
	m.StepsLeft = b - 1
	lk = Fn16532(m, n+12, bv)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	V = lk
	bx = n
aD:
	W = 32 - i
	lm = *(*int32)(unsafe.Add(a, uint32(S)))
	by = int32(uint32(lm) >> (uint(i) % 32))
	am = al - 1
	if am == 0 {
		bE = V
		bF = by
		goto o
	}
	ep = am & 3
	if ep != 0 {
		goto aE
	}
	bB = V
	eB = S
	bC = by
	eC = am
aF:
	if uint32(al-2) < 3 {
		bE = bB
		bF = bC
		goto o
	}
	G = bB
	H = eB + 16
	eD = bC
	eE = eC
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 12
	eG = *(*int32)(unsafe.Add(a, uint32(H-eF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(eG<<(uint(W)%32)) + int64(eD))
	bD = 4
	eH = 8
	eI = *(*int32)(unsafe.Add(a, uint32(H-eH)))
	*(*int32)(unsafe.Add(a, uint32(G+bD))) = int32(int64(eI<<(uint(W)%32)) | int64(int32(uint32(eG)>>(uint(i)%32))))
	eJ = *(*int32)(unsafe.Add(a, uint32(H-bD)))
	*(*int32)(unsafe.Add(a, uint32(G+eH))) = int32(int64(eJ<<(uint(W)%32)) | int64(int32(uint32(eI)>>(uint(i)%32))))
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G+eF))) = int32(int64(eK<<(uint(W)%32)) | int64(int32(uint32(eJ)>>(uint(i)%32))))
	eL = 16
	eM = G + eL
	eN = int32(uint32(eK) >> (uint(i) % 32))
	eO = eE - bD
	if eO != 0 {
		G = eM
		H = H + eL
		eD = eN
		eE = eO
		goto aG
	}
	bE = eM
	bF = eN
o:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = ak << 2
	if uint32(bG) <= 32512 {
		goto aH
	}
	m.StepsLeft = b - 1
	ln = Fn16532(m, n+12, bG)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	X = ln
	eP = bx
aI:
	Y = 32 - i
	lp = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = int32(uint32(lp) >> (uint(i) % 32))
	an = ak - 1
	if an == 0 {
		bO = X
		bP = bI
		goto p
	}
	eQ = an & 3
	if eQ != 0 {
		goto aJ
	}
	bL = X
	e2 = s
	bM = bI
	e3 = an
aK:
	if uint32(ak-2) < 3 {
		bO = bL
		bP = bM
		goto p
	}
	I = bL
	J = e2 + 16
	e4 = bM
	e5 = e3
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = 12
	e7 = *(*int32)(unsafe.Add(a, uint32(J-e6)))
	*(*int32)(unsafe.Add(a, uint32(I))) = int32(int64(e7<<(uint(Y)%32)) + int64(e4))
	bN = 4
	e8 = 8
	e9 = *(*int32)(unsafe.Add(a, uint32(J-e8)))
	*(*int32)(unsafe.Add(a, uint32(I+bN))) = int32(int64(e9<<(uint(Y)%32)) | int64(int32(uint32(e7)>>(uint(i)%32))))
	fa = *(*int32)(unsafe.Add(a, uint32(J-bN)))
	*(*int32)(unsafe.Add(a, uint32(I+e8))) = int32(int64(fa<<(uint(Y)%32)) | int64(int32(uint32(e9)>>(uint(i)%32))))
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I+e6))) = int32(int64(fb<<(uint(Y)%32)) | int64(int32(uint32(fa)>>(uint(i)%32))))
	fc = 16
	fd = I + fc
	fe = int32(uint32(fb) >> (uint(i) % 32))
	ff = e5 - bN
	if ff != 0 {
		I = fd
		J = J + fc
		e4 = fe
		e5 = ff
		goto aL
	}
	bO = fd
	bP = fe
p:
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	k = X
	j = V
	fg = eP
	goto C
B:
	if h&65280 != 0 {
		goto aM
	}
	if h&16711680 != 0 {
		goto aN
	}
	bu = 22
	aj = int32(uint32(h) >> 24)
q:
	li = int32(*(*uint8)(unsafe.Add(a, uint32((0-aj)&aj)+uint32(_consts[47]))))
	i = li + bu
	goto m
aM:
	bu = 6
	aj = int32(uint32(h) >> 8)
	goto q
aN:
	bu = 14
	aj = int32(uint32(h) >> 16)
	goto q
aA:
	al = ak
	goto aB
aC:
	bw = n - (bv+15)&-16
	m.G0 = bw
	V = bw
	bx = bw
	goto aD
a:
	m.StepsLeft = b
	return
aE:
	bz = V
	eq = S
	er = ep
	es = by
	et = am
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = 4
	bA = eq + eu
	ev = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(es) + int64(ev<<(uint(W)%32)))
	ew = 1
	ex = et - ew
	ey = bz + eu
	ez = int32(uint32(ev) >> (uint(i) % 32))
	eA = er - ew
	if eA != 0 {
		bz = ey
		eq = bA
		er = eA
		es = ez
		et = ex
		goto aO
	}
	bB = ey
	eB = bA
	bC = ez
	eC = ex
	goto aF
aH:
	bH = bx - (bG+15)&-16
	m.G0 = bH
	X = bH
	eP = bH
	goto aI
aJ:
	bJ = X
	eR = s
	eS = eQ
	eT = bI
	eU = an
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = 4
	bK = eR + eV
	eW = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = int32(int64(eT) + int64(eW<<(uint(Y)%32)))
	eX = 1
	eY = eU - eX
	eZ = bJ + eV
	e0 = int32(uint32(eW) >> (uint(i) % 32))
	e1 = eS - eX
	if e1 != 0 {
		bJ = eZ
		eR = bK
		eS = e1
		eT = e0
		eU = eY
		goto aP
	}
	bL = eZ
	e2 = bK
	bM = e0
	e3 = eY
	goto aK
D:
	c = u
	goto E
F:
	if c < d {
		goto aQ
	}
	ao = d - d>>1
	if ao <= 31 {
		goto aR
	}
	if 16 <= d {
		goto aS
	}
	fr = d
aT:
	E = fr
g:
	bU = E >> 1
	if bU < ao {
		goto aU
	}
	fs = bU
aV:
	if bU < d {
		goto aW
	}
	ft = 0
aX:
	fu = E
	fv = E + ft + 4
aY:
	Z = ao
	bV = fv + fu
aZ:
	m.StepsLeft = b - 1
	bW = Fn16591(m, Z)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bX = bW >> (uint(ap) % 32)
	if bX < (Z+ap)>>(uint(ap)%32) {
		goto a0
	}
	fw = bX
a1:
	if bX < Z {
		goto a2
	}
	fx = 0
a3:
	fy = bW<<(uint(ap)%32) + fx + 4
	if fy < bV {
		goto a4
	}
	fz = fy
a5:
	fA = fz + Z
	goto G
aQ:
	bQ = 1
	fh = d - bQ
	lq = base.I32_div_s(fh, c)
	bR = base.I32_div_s(fh, lq+bQ)
	fi = bR + bQ
	if bR <= 30 {
		goto a6
	}
	if 16 <= c {
		goto a7
	}
	fk = c
a8:
	D = fk
h:
	bT = D >> 1
	if bR < bT {
		goto a9
	}
	fl = D
ba:
	if bT < c {
		goto bb
	}
	fm = 0
bc:
	fn = D
	fo = D + fm + 4
bd:
	Z = fi
	bV = fo + (fn + c)
	goto aZ
a6:
	fn = fi + c
	fo = 0
	goto bd
a7:
	if uint32(c) <= 60 {
		goto be
	}
	if uint32(c) <= 120 {
		goto bf
	}
	if uint32(c) <= 598 {
		goto bg
	}
	bS = 1
	fj = int32(uint32(c+bS) >> (uint(bS) % 32))
	m.StepsLeft = b - 1
	lr = Fn16579(m, fj, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ls = Fn16580(m, fj, lr)
	a = m.M
	b = m.StepsLeft
	fk = ls << (uint(bS) % 32)
	goto a8
be:
	D = (c + 1) & 126
	goto h
bf:
	D = (c + 3) & 252
	goto h
bg:
	D = (c + 7) & 2040
	goto h
a9:
	fl = bT
	goto ba
bb:
	fm = fl
	goto bc
aR:
	fu = d + ao
	fv = 0
	goto aY
aS:
	if uint32(d) <= 60 {
		goto bh
	}
	if uint32(d) <= 120 {
		goto bi
	}
	if uint32(d) <= 598 {
		goto bj
	}
	fp = 1
	fq = int32(uint32(l+2) >> (uint(fp) % 32))
	m.StepsLeft = b - 1
	lt = Fn16579(m, fq, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lu = Fn16580(m, fq, lt)
	a = m.M
	b = m.StepsLeft
	fr = lu << (uint(fp) % 32)
	goto aT
bh:
	E = (l + 2) & 126
	goto g
bi:
	E = (l + 4) & 252
	goto g
bj:
	E = (l + 8) & 2040
	goto g
aU:
	fs = E
	goto aV
aW:
	ft = fs
	goto aX
a0:
	fw = bW
	goto a1
a2:
	fx = fw
	goto a3
a4:
	fz = bV
	goto a5
H:
	fB = fg - (bY+15)&-16
	m.G0 = fB
	e = fB
	goto I
J:
	if d != 0 {
		goto bk
	}
bl:
	f1 = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b6)>>1)&127)+uint32(_consts[48]))))
	f3 = (f1 - b6*f2) * f2
	at = (f3*b6 - f1) * f3
	if c < d {
		goto bm
	}
	b9 = l0
	ca = e
bn:
	if 2 <= c {
		goto bo
	}
	gr = b9
	gs = ca
bp:
	lK = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = lK * at
	goto b
bk:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = d - 1
	if aq == 0 {
		goto bq
	}
	fC = aq & 7
	if fC == 0 {
		goto br
	}
	b0 = e
	fD = fC
	fE = aq
	fF = bZ
	fG = k
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fF
	fH = 1
	fI = fE - fH
	fJ = 4
	fK = b0 + fJ
	b1 = fG + fJ
	fL = *(*int32)(unsafe.Add(a, uint32(b1)))
	fM = fD - fH
	if fM != 0 {
		b0 = fK
		fD = fM
		fE = fI
		fF = fL
		fG = b1
		goto bs
	}
	ar = fK
	fN = fI
	b2 = fL
	fO = b1
bt:
	if uint32(d-2) < 7 {
		b4 = ar
		b5 = b2
		goto r
	}
	as = 0
	fP = fN
	fQ = b2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = ar + as
	*(*int32)(unsafe.Add(a, uint32(w))) = fQ
	fR = 4
	x = as + fO
	lx = *(*int32)(unsafe.Add(a, uint32(x+fR)))
	*(*int32)(unsafe.Add(a, uint32(w+fR))) = lx
	b3 = 8
	ly = *(*int32)(unsafe.Add(a, uint32(x+b3)))
	*(*int32)(unsafe.Add(a, uint32(w+b3))) = ly
	fS = 12
	lz = *(*int32)(unsafe.Add(a, uint32(x+fS)))
	*(*int32)(unsafe.Add(a, uint32(w+fS))) = lz
	fT = 16
	lA = *(*int32)(unsafe.Add(a, uint32(x+fT)))
	*(*int32)(unsafe.Add(a, uint32(w+fT))) = lA
	fU = 20
	lB = *(*int32)(unsafe.Add(a, uint32(x+fU)))
	*(*int32)(unsafe.Add(a, uint32(w+fU))) = lB
	fV = 24
	lC = *(*int32)(unsafe.Add(a, uint32(x+fV)))
	*(*int32)(unsafe.Add(a, uint32(w+fV))) = lC
	fW = 28
	lD = *(*int32)(unsafe.Add(a, uint32(x+fW)))
	*(*int32)(unsafe.Add(a, uint32(w+fW))) = lD
	fX = 32
	fY = as + fX
	fZ = *(*int32)(unsafe.Add(a, uint32(x+fX)))
	f0 = fP - b3
	if f0 != 0 {
		as = fY
		fP = f0
		fQ = fZ
		goto bu
	}
	b4 = ar + fY
	b5 = fZ
r:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	goto bl
bq:
	b4 = e
	b5 = bZ
	goto r
br:
	ar = e
	fN = aq
	b2 = bZ
	fO = k
	goto bt
bm:
	if d+(c^-1) <= 0 {
		goto bv
	}
	b7 = l0
	aa = e
	f4 = 0
	f5 = d - c
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aa)))
	f6 = lE * at
	m.StepsLeft = b - 1
	f7 = Fn16534(m, aa, j, c, f6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b7))) = f6
	f8 = aa + c<<2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = f4 + f7
	gb = f9 + ga
	*(*int32)(unsafe.Add(a, uint32(f8))) = gb
	gc = base.B2i32(uint32(ga) < uint32(f7)) + base.B2i32(uint32(gb) < uint32(f9))
	gd = 4
	ge = aa + gd
	gf = b7 + gd
	gg = 1
	gh = f5 - gg
	if uint32(gg) < uint32(gh) {
		b7 = gf
		aa = ge
		f4 = gc
		f5 = gh
		goto bw
	}
	b8 = gf
	ab = ge
	gi = gc
bx:
	lF = *(*int32)(unsafe.Add(a, uint32(ab)))
	gj = lF * at
	m.StepsLeft = b - 1
	lG = Fn16534(m, ab, j, c, gj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8))) = gj
	gk = ab + c<<2
	lH = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = lH + (gi + lG)
	gl = 4
	b9 = b8 + gl
	ca = ab + gl
	goto bn
bv:
	b8 = l0
	ab = e
	gi = 0
	goto bx
bo:
	cb = b9
	au = ca
	av = c
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(au)))
	gm = lI * at
	m.StepsLeft = b - 1
	lJ = Fn16534(m, au, j, av, gm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cb))) = gm
	gn = 4
	gp = au + gn
	gq = cb + gn
	if 2 < uint32(av) {
		cb = gq
		au = gp
		av = av - 1
		goto by
	}
	gr = gq
	gs = gp
	goto bp
K:
	if d != 0 {
		goto bz
	}
bA:
	gS = 2
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cj)>>1)&127)+uint32(_consts[48]))))
	gU = (gS - cj*gT) * gT
	m.StepsLeft = b - 1
	Fn16647(m, l0, e, d, j, c, (gU*cj-gS)*gU)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto b
bz:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = d - 1
	if aw == 0 {
		goto bB
	}
	gt = aw & 7
	if gt == 0 {
		goto bC
	}
	cd = e
	gu = gt
	gv = aw
	gw = cc
	gx = k
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gw
	gy = 1
	gz = gv - gy
	gA = 4
	gB = cd + gA
	ce = gx + gA
	gC = *(*int32)(unsafe.Add(a, uint32(ce)))
	gD = gu - gy
	if gD != 0 {
		cd = gB
		gu = gD
		gv = gz
		gw = gC
		gx = ce
		goto bD
	}
	ax = gB
	gE = gz
	cf = gC
	gF = ce
bE:
	if uint32(d-2) < 7 {
		ch = ax
		ci = cf
		goto s
	}
	ay = 0
	gG = gE
	gH = cf
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = ax + ay
	*(*int32)(unsafe.Add(a, uint32(y))) = gH
	gI = 4
	z = ay + gF
	lL = *(*int32)(unsafe.Add(a, uint32(z+gI)))
	*(*int32)(unsafe.Add(a, uint32(y+gI))) = lL
	cg = 8
	lM = *(*int32)(unsafe.Add(a, uint32(z+cg)))
	*(*int32)(unsafe.Add(a, uint32(y+cg))) = lM
	gJ = 12
	lN = *(*int32)(unsafe.Add(a, uint32(z+gJ)))
	*(*int32)(unsafe.Add(a, uint32(y+gJ))) = lN
	gK = 16
	lO = *(*int32)(unsafe.Add(a, uint32(z+gK)))
	*(*int32)(unsafe.Add(a, uint32(y+gK))) = lO
	gL = 20
	lP = *(*int32)(unsafe.Add(a, uint32(z+gL)))
	*(*int32)(unsafe.Add(a, uint32(y+gL))) = lP
	gM = 24
	lQ = *(*int32)(unsafe.Add(a, uint32(z+gM)))
	*(*int32)(unsafe.Add(a, uint32(y+gM))) = lQ
	gN = 28
	lR = *(*int32)(unsafe.Add(a, uint32(z+gN)))
	*(*int32)(unsafe.Add(a, uint32(y+gN))) = lR
	gO = 32
	gP = ay + gO
	gQ = *(*int32)(unsafe.Add(a, uint32(z+gO)))
	gR = gG - cg
	if gR != 0 {
		ay = gP
		gG = gR
		gH = gQ
		goto bF
	}
	ch = ax + gP
	ci = gQ
s:
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	goto bA
bB:
	ch = e
	ci = cc
	goto s
bC:
	ax = e
	gE = aw
	cf = cc
	gF = k
	goto bE
L:
	ck = 1
	gV = d - ck
	lT = base.I32_div_s(gV, c)
	F = base.I32_div_s(gV, lT+ck)
	f = F + ck
	g = e + f<<2
	m.StepsLeft = b - 1
	Fn16650(m, e, j, f, g)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	az = c - 1
	if az == 0 {
		goto bG
	}
	gW = az & 7
	if gW == 0 {
		goto bH
	}
	gX = k
	gY = gW
	gZ = cl
	cm = g
	g0 = az
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gZ
	g1 = 1
	g2 = g0 - g1
	g3 = 4
	g4 = cm + g3
	cn = gX + g3
	g5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	g6 = gY - g1
	if g6 != 0 {
		gX = cn
		gY = g6
		gZ = g5
		cm = g4
		g0 = g2
		goto bI
	}
	g7 = cn
	co = g5
	aA = g4
	g8 = g2
bJ:
	if uint32(c-2) < 7 {
		cq = co
		cr = aA
		goto t
	}
	g9 = co
	ha = g8
	aB = dA
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = aA + aB
	*(*int32)(unsafe.Add(a, uint32(A))) = g9
	hb = 4
	B = g7 + aB
	lV = *(*int32)(unsafe.Add(a, uint32(B+hb)))
	*(*int32)(unsafe.Add(a, uint32(A+hb))) = lV
	cp = 8
	lW = *(*int32)(unsafe.Add(a, uint32(B+cp)))
	*(*int32)(unsafe.Add(a, uint32(A+cp))) = lW
	hc = 12
	lX = *(*int32)(unsafe.Add(a, uint32(B+hc)))
	*(*int32)(unsafe.Add(a, uint32(A+hc))) = lX
	hd = 16
	lY = *(*int32)(unsafe.Add(a, uint32(B+hd)))
	*(*int32)(unsafe.Add(a, uint32(A+hd))) = lY
	he = 20
	lZ = *(*int32)(unsafe.Add(a, uint32(B+he)))
	*(*int32)(unsafe.Add(a, uint32(A+he))) = lZ
	hf = 24
	l5 = *(*int32)(unsafe.Add(a, uint32(B+hf)))
	*(*int32)(unsafe.Add(a, uint32(A+hf))) = l5
	hg = 28
	l6 = *(*int32)(unsafe.Add(a, uint32(B+hg)))
	*(*int32)(unsafe.Add(a, uint32(A+hg))) = l6
	hh = 32
	hi = aB + hh
	hj = *(*int32)(unsafe.Add(a, uint32(B+hh)))
	hk = ha - cp
	if hk != 0 {
		g9 = hj
		ha = hk
		aB = hi
		goto bK
	}
	cq = hj
	cr = aA + hi
t:
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq
	m.StepsLeft = b - 1
	Fn16645(m, l0, g, e, f)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	hl = k + c<<2
	hm = 0
	cs = d - f
	if cs <= f {
		goto bL
	}
	ct = 2
	cu = c << (uint(ct) % 32)
	o = g + cu
	aC = o + (F^-1)<<(uint(ct)%32)
	cv = cu + o
	aD = f << (uint(ct) % 32)
	hn = o + aD
	ho = 1
	if f <= ho {
		goto bM
	}
	hp = f
bN:
	cw = c - f
	hq = g + aD
	cx = cs
	cy = hm
	aE = l0
	aF = hl
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(30 < F) == 0 {
		goto bP
	}
	if 16 <= c {
		goto bQ
	}
	hs = c
bR:
	K = hs
i:
	ht = K << 2
	cA = o + ht
	m.StepsLeft = b - 1
	Fn16590(m, o, K, j, c, aE, f, cA)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	ac = c + f - K
	if ac <= 0 {
		goto j
	}
	hu = 0
	if ac != 1 {
		goto bS
	}
	hH = cA
	hI = o
	hJ = g
	cF = hu
bT:
	hK = *(*int32)(unsafe.Add(a, uint32(hI)))
	hL = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hM = hK - hL
	*(*int32)(unsafe.Add(a, uint32(hH))) = hM - cF
	cG = base.B2i32(uint32(hK) < uint32(hL)) | base.B2i32(uint32(hM) < uint32(cF))
bU:
	hN = o + ac<<2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO - cG
	if uint32(cG) <= uint32(hO) {
		goto j
	}
	aJ = (c+F)<<3 + e + 12 - ht
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hP - 1
	if hP == 0 {
		aJ = aJ + 4
		goto bV
	}
j:
	if c == f {
		aO = cy
		goto u
	}
	hQ = 0
	if cw != 1 {
		goto bW
	}
	h3 = g
	h4 = hq
	h5 = hn
	cL = hQ
bX:
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h8 = h6 - h7
	*(*int32)(unsafe.Add(a, uint32(h3))) = h8 - cL
	h9 = base.B2i32(uint32(h6) < uint32(h7)) | base.B2i32(uint32(h8) < uint32(cL))
bY:
	ia = h9 + cy
	if ia != 2 {
		aO = ia
		goto u
	}
	aN = cv
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = 1
	md = *(*int32)(unsafe.Add(a, uint32(aN)))
	ic = md + ib
	*(*int32)(unsafe.Add(a, uint32(aN))) = ic
	if ic == 0 {
		aN = aN + 4
		goto bZ
	}
	aO = ib
u:
	id = 0
	if f != 1 {
		goto b0
	}
	ir = aC
	is = aF
	it = cv
	cQ = id
b1:
	iu = *(*int32)(unsafe.Add(a, uint32(is)))
	iv = *(*int32)(unsafe.Add(a, uint32(it)))
	iw = iu - iv
	*(*int32)(unsafe.Add(a, uint32(ir))) = iw - cQ
	ix = base.B2i32(uint32(iu) < uint32(iv)) | base.B2i32(uint32(iw) < uint32(cQ))
b2:
	iy = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = iy - aO
	iz = 0
	if uint32(aO) <= uint32(iy) {
		cR = iz
		goto v
	}
	aS = cu + e + 4
	iA = hp
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = iA - 1
	if iB == 0 {
		goto b4
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = iC - 1
	if iC == 0 {
		aS = aS + 4
		iA = iB
		goto b3
	}
	cR = iz
v:
	cS = aE + aD
	m.StepsLeft = b - 1
	Fn16645(m, cS, g, e, f)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	iD = cR + ix
	iE = aF + aD
	cT = cx - f
	if f < cT {
		cx = cT
		cy = iD
		aE = cS
		aF = iE
		goto bO
	}
	iF = cx
	iG = cT
	cU = iD
	aT = cS
	cV = iE
b5:
	if F <= 30 {
		goto b6
	}
	ad = g + c<<2
	if 16 <= c {
		goto b7
	}
	iI = c
b8:
	L = iI
k:
	iJ = L << 2
	cX = ad + iJ
	m.StepsLeft = b - 1
	Fn16590(m, ad, L, j, c, aT, f, cX)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	ae = c + f - L
	if ae <= 0 {
		goto l
	}
	iK = 0
	if ae != 1 {
		goto b9
	}
	iX = cX
	iY = ad
	iZ = g
	c2 = iK
ca:
	i0 = *(*int32)(unsafe.Add(a, uint32(iY)))
	i1 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i2 = i0 - i1
	*(*int32)(unsafe.Add(a, uint32(iX))) = i2 - c2
	c3 = base.B2i32(uint32(i0) < uint32(i1)) | base.B2i32(uint32(i2) < uint32(c2))
cb:
	i3 = ad + ae<<2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4 - c3
	if uint32(c3) <= uint32(i4) {
		goto l
	}
	aX = (c+F)<<3 - iJ + e + 12
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5 - 1
	if i5 == 0 {
		aX = aX + 4
		goto cc
	}
l:
	c4 = f << 2
	if c == f {
		a2 = cU
		goto w
	}
	i6 = g + c4
	i7 = c << 2
	i8 = g + i7
	i9 = i8 + c4
	c5 = c - f
	ja = 0
	if c5 != 1 {
		goto cd
	}
	jn = g
	jo = i6
	jp = i9
	da = ja
ce:
	jq = *(*int32)(unsafe.Add(a, uint32(jo)))
	jr = *(*int32)(unsafe.Add(a, uint32(jp)))
	js = jq - jr
	*(*int32)(unsafe.Add(a, uint32(jn))) = js - da
	jt = base.B2i32(uint32(jq) < uint32(jr)) | base.B2i32(uint32(js) < uint32(da))
cf:
	ju = jt + cU
	if ju != 2 {
		a2 = ju
		goto w
	}
	a1 = i7 + i8
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = 1
	mk = *(*int32)(unsafe.Add(a, uint32(a1)))
	jw = mk + jv
	*(*int32)(unsafe.Add(a, uint32(a1))) = jw
	if jw == 0 {
		a1 = a1 + 4
		goto cg
	}
	a2 = jv
w:
	jx = 2
	db = c << (uint(jx) % 32)
	jy = g + db
	a3 = jy + (F^-1)<<(uint(jx)%32)
	jz = jy + db
	af = iF - c
	jA = 0
	if af != 1 {
		goto ch
	}
	jO = a3
	jP = cV
	jQ = jz
	jR = jA
ci:
	ml = *(*int32)(unsafe.Add(a, uint32(jP)))
	mm = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = ml - mm - jR
cj:
	jS = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = jS - a2
	if uint32(a2) <= uint32(jS) {
		goto x
	}
	jT = 1
	if af <= jT {
		goto ck
	}
	jU = af
cl:
	a7 = db + e + 4
	jV = jU
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = jV - 1
	if jW == 0 {
		goto x
	}
	jX = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = jX - 1
	if jX == 0 {
		a7 = a7 + 4
		jV = jW
		goto cm
	}
x:
	m.StepsLeft = b - 1
	Fn16645(m, aT+c4, g, e, iG)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto V
bG:
	cq = cl
	cr = g
	goto t
bH:
	g7 = k
	co = cl
	aA = g
	g8 = az
	goto bJ
bL:
	iF = d
	iG = cs
	cU = hm
	aT = l0
	cV = hl
	goto b5
bM:
	hp = ho
	goto bN
bP:
	m.StepsLeft = b - 1
	l8 = Fn16566(m, o, j, c, aE, f)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto j
bQ:
	if uint32(c) <= 60 {
		goto cn
	}
	if uint32(c) <= 120 {
		goto co
	}
	if uint32(c) <= 598 {
		goto cp
	}
	cz = 1
	hr = int32(uint32(c+cz) >> (uint(cz) % 32))
	m.StepsLeft = b - 1
	ma = Fn16579(m, hr, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mb = Fn16580(m, hr, ma)
	a = m.M
	b = m.StepsLeft
	hs = mb << (uint(cz) % 32)
	goto bR
cn:
	K = (c + 1) & 126
	goto i
co:
	K = (c + 3) & 252
	goto i
cp:
	K = (c + 7) & 2040
	goto i
bS:
	aG = cA
	aH = o
	aI = g
	hv = ac & -2
	cB = hu
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aH)))
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	hy = hw - hx
	*(*int32)(unsafe.Add(a, uint32(aG))) = hy - cB
	cC = 4
	hz = *(*int32)(unsafe.Add(a, uint32(aH+cC)))
	hA = *(*int32)(unsafe.Add(a, uint32(aI+cC)))
	hB = hz - hA
	hC = base.B2i32(uint32(hw) < uint32(hx)) | base.B2i32(uint32(hy) < uint32(cB))
	*(*int32)(unsafe.Add(a, uint32(aG+cC))) = hB - hC
	cD = base.B2i32(uint32(hz) < uint32(hA)) | base.B2i32(uint32(hB) < uint32(hC))
	cE = 8
	hD = aG + cE
	hE = aI + cE
	hF = aH + cE
	hG = hv - 2
	if hG != 0 {
		aG = hD
		aH = hF
		aI = hE
		hv = hG
		cB = cD
		goto cq
	}
	if ac&1 == 0 {
		cG = cD
		goto bU
	}
	hH = hD
	hI = hF
	hJ = hE
	cF = cD
	goto bT
bW:
	aK = g
	aL = hq
	aM = hn
	hR = cw & -2
	cH = hQ
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aL)))
	hT = *(*int32)(unsafe.Add(a, uint32(aM)))
	hU = hS - hT
	*(*int32)(unsafe.Add(a, uint32(aK))) = hU - cH
	cI = 4
	hV = *(*int32)(unsafe.Add(a, uint32(aL+cI)))
	hW = *(*int32)(unsafe.Add(a, uint32(aM+cI)))
	hX = hV - hW
	hY = base.B2i32(uint32(hS) < uint32(hT)) | base.B2i32(uint32(hU) < uint32(cH))
	*(*int32)(unsafe.Add(a, uint32(aK+cI))) = hX - hY
	cJ = base.B2i32(uint32(hV) < uint32(hW)) | base.B2i32(uint32(hX) < uint32(hY))
	cK = 8
	hZ = aK + cK
	h0 = aM + cK
	h1 = aL + cK
	h2 = hR - 2
	if h2 != 0 {
		aK = hZ
		aL = h1
		aM = h0
		hR = h2
		cH = cJ
		goto cr
	}
	if cw&1 == 0 {
		h9 = cJ
		goto bY
	}
	h3 = hZ
	h4 = h1
	h5 = h0
	cL = cJ
	goto bX
b0:
	aP = aC
	aQ = aF
	aR = cv
	ie = f & -2
	cM = id
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ih = *(*int32)(unsafe.Add(a, uint32(aR)))
	ii = ig - ih
	*(*int32)(unsafe.Add(a, uint32(aP))) = ii - cM
	cN = 4
	ij = *(*int32)(unsafe.Add(a, uint32(aQ+cN)))
	ik = *(*int32)(unsafe.Add(a, uint32(aR+cN)))
	il = ij - ik
	im = base.B2i32(uint32(ig) < uint32(ih)) | base.B2i32(uint32(ii) < uint32(cM))
	*(*int32)(unsafe.Add(a, uint32(aP+cN))) = il - im
	cO = base.B2i32(uint32(ij) < uint32(ik)) | base.B2i32(uint32(il) < uint32(im))
	cP = 8
	in = aP + cP
	io = aR + cP
	ip = aQ + cP
	iq = ie - 2
	if iq != 0 {
		aP = in
		aQ = ip
		aR = io
		ie = iq
		cM = cO
		goto cs
	}
	if f&1 == 0 {
		ix = cO
		goto b2
	}
	ir = in
	is = ip
	it = io
	cQ = cO
	goto b1
b4:
	cR = 1
	goto v
b6:
	m.StepsLeft = b - 1
	mf = Fn16566(m, g+c<<2, j, c, aT, f)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto l
b7:
	if uint32(c) <= 60 {
		goto ct
	}
	if uint32(c) <= 120 {
		goto cu
	}
	if uint32(c) <= 598 {
		goto cv
	}
	cW = 1
	iH = int32(uint32(c+cW) >> (uint(cW) % 32))
	m.StepsLeft = b - 1
	mh = Fn16579(m, iH, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mi = Fn16580(m, iH, mh)
	a = m.M
	b = m.StepsLeft
	iI = mi << (uint(cW) % 32)
	goto b8
ct:
	L = (c + 1) & 126
	goto k
cu:
	L = (c + 3) & 252
	goto k
cv:
	L = (c + 7) & 2040
	goto k
b9:
	aU = cX
	aV = ad
	aW = g
	iL = ae & -2
	cY = iK
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aV)))
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	iO = iM - iN
	*(*int32)(unsafe.Add(a, uint32(aU))) = iO - cY
	cZ = 4
	iP = *(*int32)(unsafe.Add(a, uint32(aV+cZ)))
	iQ = *(*int32)(unsafe.Add(a, uint32(aW+cZ)))
	iR = iP - iQ
	iS = base.B2i32(uint32(iM) < uint32(iN)) | base.B2i32(uint32(iO) < uint32(cY))
	*(*int32)(unsafe.Add(a, uint32(aU+cZ))) = iR - iS
	c0 = base.B2i32(uint32(iP) < uint32(iQ)) | base.B2i32(uint32(iR) < uint32(iS))
	c1 = 8
	iT = aU + c1
	iU = aW + c1
	iV = aV + c1
	iW = iL - 2
	if iW != 0 {
		aU = iT
		aV = iV
		aW = iU
		iL = iW
		cY = c0
		goto cw
	}
	if ae&1 == 0 {
		c3 = c0
		goto cb
	}
	iX = iT
	iY = iV
	iZ = iU
	c2 = c0
	goto ca
cd:
	aY = g
	aZ = i6
	a0 = i9
	jb = c5 & -2
	c6 = ja
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jd = *(*int32)(unsafe.Add(a, uint32(a0)))
	je = jc - jd
	*(*int32)(unsafe.Add(a, uint32(aY))) = je - c6
	c7 = 4
	jf = *(*int32)(unsafe.Add(a, uint32(aZ+c7)))
	jg = *(*int32)(unsafe.Add(a, uint32(a0+c7)))
	jh = jf - jg
	ji = base.B2i32(uint32(jc) < uint32(jd)) | base.B2i32(uint32(je) < uint32(c6))
	*(*int32)(unsafe.Add(a, uint32(aY+c7))) = jh - ji
	c8 = base.B2i32(uint32(jf) < uint32(jg)) | base.B2i32(uint32(jh) < uint32(ji))
	c9 = 8
	jj = aY + c9
	jk = a0 + c9
	jl = aZ + c9
	jm = jb - 2
	if jm != 0 {
		aY = jj
		aZ = jl
		a0 = jk
		jb = jm
		c6 = c8
		goto cx
	}
	if c5&1 == 0 {
		jt = c8
		goto cf
	}
	jn = jj
	jo = jl
	jp = jk
	da = c8
	goto ce
ch:
	a4 = a3
	a5 = cV
	a6 = jz
	jB = af & -2
	dc = jA
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a5)))
	jD = *(*int32)(unsafe.Add(a, uint32(a6)))
	jE = jC - jD
	*(*int32)(unsafe.Add(a, uint32(a4))) = jE - dc
	dd = 4
	jF = *(*int32)(unsafe.Add(a, uint32(a5+dd)))
	jG = *(*int32)(unsafe.Add(a, uint32(a6+dd)))
	jH = jF - jG
	jI = base.B2i32(uint32(jC) < uint32(jD)) | base.B2i32(uint32(jE) < uint32(dc))
	*(*int32)(unsafe.Add(a, uint32(a4+dd))) = jH - jI
	jJ = base.B2i32(uint32(jF) < uint32(jG)) | base.B2i32(uint32(jH) < uint32(jI))
	de = 8
	jK = a4 + de
	jL = a6 + de
	jM = a5 + de
	jN = jB - 2
	if jN != 0 {
		a4 = jK
		a5 = jM
		a6 = jL
		jB = jN
		dc = jJ
		goto cy
	}
	if af&1 == 0 {
		goto cj
	}
	jO = jK
	jP = jM
	jQ = jL
	jR = jJ
	goto ci
ck:
	jU = jT
	goto cl
M:
	m.StepsLeft = b - 1
	mq = Fn16566(m, q, j, d, l0, C)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto f
N:
	if uint32(d) <= 60 {
		goto cz
	}
	if uint32(d) <= 120 {
		goto cA
	}
	if uint32(d) <= 598 {
		goto cB
	}
	jY = 1
	jZ = int32(uint32(l+2) >> (uint(jY) % 32))
	m.StepsLeft = b - 1
	ms = Fn16579(m, jZ, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mt = Fn16580(m, jZ, ms)
	a = m.M
	b = m.StepsLeft
	j0 = mt << (uint(jY) % 32)
	goto O
cz:
	r = (l + 2) & 126
	goto e
cA:
	r = (l + 4) & 252
	goto e
cB:
	r = (l + 8) & 2040
	goto e
S:
	a9 = q
	ba = kg
	bb = kh
	kj = p & -2
	dj = ki
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ba)))
	kl = *(*int32)(unsafe.Add(a, uint32(bb)))
	km = kk - kl
	*(*int32)(unsafe.Add(a, uint32(a9))) = km - dj
	dk = 4
	kn = *(*int32)(unsafe.Add(a, uint32(ba+dk)))
	ko = *(*int32)(unsafe.Add(a, uint32(bb+dk)))
	kp = kn - ko
	kq = base.B2i32(uint32(kk) < uint32(kl)) | base.B2i32(uint32(km) < uint32(dj))
	*(*int32)(unsafe.Add(a, uint32(a9+dk))) = kp - kq
	kr = base.B2i32(uint32(kn) < uint32(ko)) | base.B2i32(uint32(kp) < uint32(kq))
	dl = 8
	ks = a9 + dl
	kt = bb + dl
	ku = ba + dl
	kv = kj - 2
	if kv != 0 {
		a9 = ks
		ba = ku
		bb = kt
		kj = kv
		dj = kr
		goto cC
	}
	if p&1 == 0 {
		goto U
	}
	kw = ks
	kx = ku
	ky = kt
	kz = kr
	goto T
W:
	dm = l0
	dn = d
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	if dn == 1 {
		goto b
	}
	kB = dn - 1
	do = dm + 4
	kC = *(*int32)(unsafe.Add(a, uint32(do)))
	if kC == 0 {
		dm = do
		dn = kB
		goto cD
	}
	dp = do
	kD = kC
	kE = kB
	goto X
Y:
	dq = bc
	dr = bc
	kH = kG
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = my ^ -1
	kI = 4
	kJ = dq + kI
	kK = dr + kI
	kL = kH - 1
	if kL != 0 {
		dq = kJ
		dr = kK
		kH = kL
		goto cE
	}
	kM = kJ
	kN = kK
	kO = ag & -4
	goto Z
aa:
	N = kM
	O = kN
	kP = kO
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = *(*int32)(unsafe.Add(a, uint32(O)))
	bd = -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mz ^ bd
	ds = 4
	mA = *(*int32)(unsafe.Add(a, uint32(O+ds)))
	*(*int32)(unsafe.Add(a, uint32(N+ds))) = mA ^ bd
	kQ = 8
	mB = *(*int32)(unsafe.Add(a, uint32(O+kQ)))
	*(*int32)(unsafe.Add(a, uint32(N+kQ))) = mB ^ bd
	kR = 12
	mC = *(*int32)(unsafe.Add(a, uint32(O+kR)))
	*(*int32)(unsafe.Add(a, uint32(N+kR))) = mC ^ bd
	kS = 16
	kT = kP - ds
	if kT != 0 {
		N = N + kS
		O = O + kS
		kP = kT
		goto cF
	}
	goto b
ab:
	m.StepsLeft = b - 1
	Fn16533(m, kU)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto ac
ad:
	dt = l0
	du = t - u
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(dt))) = kW
	if du == kW {
		goto c
	}
	kX = du - 1
	dv = dt + 4
	kY = *(*int32)(unsafe.Add(a, uint32(dv)))
	if kY == 0 {
		dt = dv
		du = kX
		goto cG
	}
	dw = dv
	kZ = kY
	P = kX
	goto ae
af:
	dx = be
	dy = be
	k2 = k1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = mE ^ -1
	k3 = 4
	k4 = dx + k3
	k5 = dy + k3
	k6 = k2 - 1
	if k6 != 0 {
		dx = k4
		dy = k5
		k2 = k6
		goto cH
	}
	k7 = k4
	k8 = k5
	k9 = P & -4
	goto ag
ah:
	Q = k7
	R = k8
	la = k9
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(R)))
	bf = -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mF ^ bf
	dz = 4
	mG = *(*int32)(unsafe.Add(a, uint32(R+dz)))
	*(*int32)(unsafe.Add(a, uint32(Q+dz))) = mG ^ bf
	lb = 8
	mH = *(*int32)(unsafe.Add(a, uint32(R+lb)))
	*(*int32)(unsafe.Add(a, uint32(Q+lb))) = mH ^ bf
	lc = 12
	mI = *(*int32)(unsafe.Add(a, uint32(R+lc)))
	*(*int32)(unsafe.Add(a, uint32(Q+lc))) = mI ^ bf
	ld = 16
	le = la - dz
	if le != 0 {
		Q = Q + ld
		R = R + ld
		la = le
		goto cI
	}
	goto c
	goto c
}
func Fn20950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g0, v, E, g1, g2, g3, g4, dW, g5, dX, S, dY, bo, g6, g7, aw int32
	var g8, dZ, bp, g9, ha, T, ax, d0, bq, d1, hb, d2, hc, hd, d3, d4 int32
	var k, c, e, f, d5, ay, br, d6, bs, bt, bu, az, d7, bv, bw, F int32
	var he, hf, hg, hh, d8, hi, d9, U, ea, bx, hj, hk, aA, hl, eb, by int32
	var hm, hn, V, aB, ec, bz, ed, ho, ee, hp, hq, ef, eg, eh, W, hr int32
	var hs, ht, hu, l, G, hv, aC, hw, ei, ej, hx, hy, hz, hA, H, aD int32
	var ek, hB, hC, el, hD, hE, hF, hG, X, hH, hI, hJ, em, en, bA, bB int32
	var bC, eo, bD, hK, hL, hM, hN, hO, hP, hQ, Y, w, bE, hR, ep, Z int32
	var eq, bF, hS, hT, aE, hU, bG, hV, hW, aa, aF, er, bH, es, hX, et int32
	var hY, hZ, eu, bI, bJ, ev, bK, bL, bM, aG, ew, bN, bO, h0, ex, bP int32
	var ey, ab, h1, ez, eA, eB, eC, aH, eD, h2, eE, eF, eG, i, s, t int32
	var u, eH, h3, o, h4, h5, h6, h7, eI, h8, d, h9, eJ, ia, eK, ac int32
	var eL, bQ, ib, ic, aI, id, eM, bR, ie, ig, ad, aJ, eN, bS, eO, ih int32
	var eP, ii, ij, eQ, eR, ae, eS, eT, eU, ik, af, il, im, in, eV, bT int32
	var bU, eW, bV, eX, bW, I, io, ip, iq, ir, eY, is, eZ, ag, e0, bX int32
	var it, iu, aK, iv, e1, bY, iw, ix, ah, aL, e2, bZ, e3, iy, e4, iz int32
	var iA, e5, e6, e7, e8, g, b0, e9, b1, b2, b3, aM, fa, b4, b5, b6 int32
	var fb, b7, b8, b9, aN, fc, ca, cb, cc, fd, cd, ce, cf, aO, fe, cg int32
	var ch, ci, ff, cj, ck, cl, aP, fg, cm, cn, co, fh, cp, cq, cr, aQ int32
	var fi, cs, ct, cu, fj, cv, cw, cx, aR, fk, cy, cz, cA, fl, cB, cC int32
	var cD, aS, fm, cE, cF, cG, fn, cH, cI, cJ, aT, fo, cK, cL, cM, fp int32
	var cN, cO, cP, aU, fq, cQ, cR, cS, fr, cT, cU, cV, aV, fs, cW, cX int32
	var aW, iB, ft, iC, iD, fu, iE, fv, aX, n, J, iF, iG, iH, iI, fw int32
	var iJ, fx, ai, fy, cY, iK, iL, aY, iM, fz, cZ, iN, iO, aj, aZ, fA int32
	var c0, fB, iP, fC, iQ, iR, fD, fE, fF, iS, iT, iU, iV, j, c1, fG int32
	var c2, c3, c4, a0, fH, c5, c6, fI, c7, fJ, c8, c9, da, a1, fK, db int32
	var dc, dd, fL, de, df, dg, a2, fM, dh, di, fN, iW, iX, iY, fO, x int32
	var iZ, i0, i1, i2, p, K, i3, a3, i4, fP, fQ, i5, i6, i7, i8, L int32
	var a4, fR, i9, ja, jb, dj, a5, fS, fT, a6, fU, jc, fV, jd, je, fW int32
	var fX, fY, fZ, f0, f1, f2, jf, jg, jh, ji, dk, f3, dl, dm, dn, a7 int32
	var f4, do, dp, dq, f5, dr, ds, dt, a8, f6, du, dv, f7, jj, jk, jl int32
	var f8, N, jm, jn, jo, jp, f9, O, dw, jq, ga, dx, gb, gc, jr, gd int32
	var js, jt, ge, gf, ju, jv, jw, jx, q, P, jy, a9, jz, gg, gh, jA int32
	var jB, jC, jD, Q, ba, gi, jE, jF, jG, dy, bb, gj, gk, bc, gl, jH int32
	var gm, jI, jJ, gn, gp, gq, gr, gs, gt, gu, jK, jL, jM, jN, gv, ak int32
	var y, dz, jO, gw, al, gx, dA, jP, jQ, bd, jR, dB, jS, jT, am, be int32
	var gy, dC, gz, jU, gA, jV, jW, gB, dD, jX, jY, jZ, dE, r, gC, gD int32
	var j0, j1, gE, dF, an, j2, j3, dG, dH, gF, gG, bf, ao, z, j4, gH int32
	var ap, gI, dI, j5, j6, bg, j7, dJ, j8, j9, aq, bh, gJ, dK, gK, ka int32
	var gL, kb, kc, gM, dL, kd, ke, kf, h, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, A, dM, kE, gN, ar, gO, dN, kF, kG, bi, kH, dO, kI, kJ, as int32
	var bj, gP, dP, gQ, kK, gR, kL, kM, gS, dQ, kN, bk, B, bl, C, at int32
	var D, dR, kO, gT, au, gU, dS, kP, kQ, bm, kR, dT, kS, kT, av, bn int32
	var gV, dU, gW, kU, gX, kV, kW, gY, dV, kX, R int32
	var gZ int64
	_, _, _, _ = hE, hP, jg, jL
	g0 = m.G0
	v = g0 - 192
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+128)) = l1
	E = v + 104
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+44))
	m.StepsLeft = b - 1
	m.T0[g2].(func(*base.Module, int32, int32, int32))(m, E, l2, l4)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < g4 {
		R = v
		goto g
	}
	dW = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if g5 <= dW {
		d4 = dW
		goto ao
	}
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if dX != 0 {
		goto ap
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dZ = 0
	bp = *(*int32)(unsafe.Add(a, uint32(g8+dZ)))
	if dZ <= bp {
		goto aq
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	T = aw
	ax = ha + bp&2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(v+128))) = ax
	d0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if d0 != 0 {
		goto ar
	}
	hc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+0)))
	d3 = hd
as:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d3
	d4 = 1
ao:
	if d4 == 0 {
		R = v
		goto g
	}
	k = l0
	c = l2
	e = l4
	f = v
	d5 = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+128))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(br == 0)|base.B2i32(br != d6) != 0 {
		bv = br
		bw = d6
		goto z
	}
	bs = ay + 1
	bt = 8507843
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if az == 0 {
		bv = az
		bw = bu
		goto z
	}
	d7 = 1
	if az == bu {
		bs = bs + d7
		bt = bt + d7
		goto au
	}
	bv = az
	bw = bu
z:
	if bv-bw == 0 {
		goto av
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if base.B2i32(bJ == 0)|base.B2i32(bJ != ev) != 0 {
		bN = bJ
		bO = ev
		goto A
	}
	bK = ay + 1
	bL = 8506561
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if aG == 0 {
		bN = aG
		bO = bM
		goto A
	}
	ew = 1
	if aG == bM {
		bK = bK + ew
		bL = bL + ew
		goto aw
	}
	bN = aG
	bO = bM
A:
	if bN-bO != 0 {
		bk = k
		B = c
		bl = e
		C = f
		goto m
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[51]))
	ex = *(*int32)(unsafe.Add(a, uint32(h0)+8))
	bP = ex + 1
	gZ = base.I64_extend_i32_u(bP) * 100
	if base.I32_wrap_i64(int64(uint64(gZ)>>32)) != 0 {
		goto ax
	}
	ey = base.I32_wrap_i64(gZ)
ay:
	m.StepsLeft = b - 1
	ab = Fn17080(m, ey)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto b
	}
	if ab == 0 {
		goto az
	}
	if bP == 0 {
		goto B
	}
	ez = 100
	eA = ex * ez
	eB = base.I32_div_u_s(eA, ez)
	eC = 7
	if eB&eC != eC {
		goto aA
	}
	eG = ab
aB:
	if uint32(eA) < 700 {
		goto B
	}
	i = eG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = 255
	u = 96
	base.MemoryFill(m, i+4, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+100))) = uint16(s)
	base.MemoryFill(m, i+104, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+200))) = uint16(s)
	base.MemoryFill(m, i+204, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+300))) = uint16(s)
	base.MemoryFill(m, i+304, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+400))) = uint16(s)
	base.MemoryFill(m, i+404, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+500))) = uint16(s)
	base.MemoryFill(m, i+504, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+600))) = uint16(s)
	base.MemoryFill(m, i+604, t, u)
	*(*uint16)(unsafe.Add(a, uint32(i+700))) = uint16(s)
	base.MemoryFill(m, i+704, t, u)
	eH = i + 800
	if eH != ab+bP*100 {
		i = eH
		goto aC
	}
B:
	h3 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = ab
	o = f + 16
	h4 = *(*int32)(unsafe.Add(a, uint32(c)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+44))
	m.StepsLeft = b - 1
	m.T0[h5].(func(*base.Module, int32, int32, int32))(m, o, c, e)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	eI = 0
	h8 = m.G0
	d = h8 - 160
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = h7
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if eI < h9 {
		goto d
	}
	eJ = 0
	ia = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ia <= eJ {
		eR = eJ
		goto aD
	}
	eK = *(*int32)(unsafe.Add(a, uint32(o)))
	if eK != 0 {
		goto aE
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eM = 0
	bR = *(*int32)(unsafe.Add(a, uint32(id+eM)))
	if eM <= bR {
		goto aF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ad = aI
	aJ = ig + bR&2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(d+148))) = aJ
	eN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eN != 0 {
		goto aG
	}
	ii = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+0)))
	eQ = ij
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eQ
	eR = 1
aD:
	if eR == 0 {
		goto d
	}
	ae = k + 4
	eS = d + 42
	eT = d + 44
	eU = eI
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ik {
		bW = -1
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+148))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if il != 115 {
		goto h
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if im != 101 {
		goto h
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if in != 116 {
		goto h
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if eV == 0 {
		goto h
	}
	bT = af + 4
	bU = eV
	eW = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((bU-48)&255) {
		goto h
	}
	bV = eW*10 + bU&255 - 48
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eX != 0 {
		bT = bT + 1
		bU = eX
		eW = bV
		goto aJ
	}
	if bV != 0 {
		bW = bV
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	bW = -1
C:
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = bW
	I = d + 124
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
	m.StepsLeft = b - 1
	m.T0[ip].(func(*base.Module, int32, int32, int32))(m, I, c, e)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ir {
		goto d
	}
	eY = 0
	is = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if is <= eY {
		e6 = eY
		goto aK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if eZ != 0 {
		goto aL
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e1 = 0
	bY = *(*int32)(unsafe.Add(a, uint32(iv+e1)))
	if e1 <= bY {
		goto aM
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ah = aK
	aL = ix + bY&2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(d+148))) = aL
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if e2 != 0 {
		goto aN
	}
	iz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+0)))
	e5 = iA
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e5
	e6 = 1
aK:
	if e6 != 0 {
		goto aP
	}
aQ:
	kd = *(*int32)(unsafe.Add(a, _consts[51]))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(k)+104))
	h = ke + kf*100
	kg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kg == -1 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kh == -1 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ki == -1 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if kj == -1 {
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if kk == -1 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if kl == -1 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if km == -1 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if kn == -1 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ko == -1 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if kp == -1 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if kq == -1 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if kr == -1 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if ks == -1 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if kt == -1 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if ku == -1 {
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if kv == -1 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if kw == -1 {
		goto a
	}
	kx = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if kx == -1 {
		goto a
	}
	ky = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if ky == -1 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if kz == -1 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if kA == -1 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if kB == -1 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if kC == -1 {
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if kD != -1 {
		goto aR
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
d:
	m.G0 = d + 160
	kN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < kN {
		R = f
		goto g
	}
	bk = k
	B = c
	bl = e
	C = f
m:
	at = C + 104
	D = d5 + 1
	dR = 0
	if D < dR {
		dV = dR
		goto D
	}
	kO = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if kO <= D {
		dV = dR
		goto D
	}
	gT = *(*int32)(unsafe.Add(a, uint32(at)))
	if gT != 0 {
		goto aS
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(kR+D<<2)))
	if 0 <= dT {
		goto aT
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	av = bm
	bn = kT + dT&2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(C+128))) = bn
	gV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if gV != 0 {
		goto aU
	}
	kV = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(kV+D<<2)))
	gY = kW
aV:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gY
	dV = 1
D:
	if dV != 0 {
		k = bk
		c = B
		e = bl
		f = C
		d5 = D
		goto at
	}
	R = C
g:
	m.G0 = R + 192
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
ap:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(dX+0))))
	if !(bo < dY) {
		g7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
		T = S
		ax = g7 + bo - dY
		goto l
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = S
	ax = g6 + bo
	goto l
aq:
	g9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	T = aw
	ax = g9 + bp
	goto l
ar:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d0+0))))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if d1 <= bq {
		goto aW
	}
	d2 = bq
aX:
	d3 = d2 | 1610612736
	goto as
aW:
	hb = *(*int32)(unsafe.Add(a, uint32(T)+28))
	d2 = hb + (bq - d1)
	goto aX
az:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	kX = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(kX)+4)) = 0
	R = f
	goto g
av:
	F = f + 80
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+44))
	m.StepsLeft = b - 1
	m.T0[hf].(func(*base.Module, int32, int32, int32))(m, F, c, e)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < hh {
		R = f
		goto g
	}
	d8 = 0
	hi = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if hi <= d8 {
		eg = d8
		goto aY
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d9 != 0 {
		goto aZ
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eb = 0
	by = *(*int32)(unsafe.Add(a, uint32(hl+eb)))
	if eb <= by {
		goto a0
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	V = aA
	aB = hn + by&2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(f+128))) = aB
	ec = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ec != 0 {
		goto a1
	}
	hp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+0)))
	ef = hq
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ef
	eg = 1
aY:
	if eg == 0 {
		bk = k
		B = c
		bl = e
		C = f
		goto m
	}
	eh = 0
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = 0
	W = f + 136
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	m.StepsLeft = b - 1
	ht = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = ht
	l = f + 16
	G = *(*int32)(unsafe.Add(a, uint32(f)+136))
	hv = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(l))) = 23198628
	aC = *(*int32)(unsafe.Add(a, uint32(f+132)))
	if aC == 0 {
		goto a4
	}
	ei = -1
	ej = base.B2i32(G == ei)
	if ej&0|base.B2i32(G < ei) != 0 {
		goto E
	}
	if ej|0 != 0 {
		goto a5
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(aC+G<<1))))
	if hx != 0 {
		goto E
	}
	H = G
	aD = 8
F:
	if H <= 1023 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	ek = aD | -32
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aC
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ek)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H + 1
G:
	hB = *(*int32)(unsafe.Add(a, uint32(f)+132))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hB
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(hC)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(W))) = f + 145
	el = 0
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = el
	hD = *(*int32)(unsafe.Add(a, uint32(f)+136))
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(el)
	m.StepsLeft = b - 1
	hE = Fn17151(m, W, l, e)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < hG {
		bD = -1
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+136))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if hH != 115 {
		goto i
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if hI != 101 {
		goto i
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if hJ != 116 {
		goto i
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if em == 0 {
		goto i
	}
	en = 0
	bA = em
	bB = X + 4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((bA-48)&255) {
		goto i
	}
	bC = bA + en*10 - 48
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eo != 0 {
		en = bC
		bA = eo
		bB = bB + 1
		goto a8
	}
	if bC != 0 {
		bD = bC
		goto H
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	bD = -1
H:
	m.StepsLeft = b - 1
	Fn17562(m, f+136)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, _consts[51]))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn17315(m, hM, hN, bD, e)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	hP = Fn17194(m, l)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto b
	}
	Y = f + 80
	w = eh + 1
	bE = 0
	if w < bE {
		bI = bE
		goto I
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if hR <= w {
		bI = bE
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ep != 0 {
		goto a9
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(hU+w<<2)))
	if 0 <= bG {
		goto ba
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aa = aE
	aF = hW + bG&2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(f+128))) = aF
	er = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if er != 0 {
		goto bb
	}
	hY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+w<<2)))
	eu = hZ
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eu
	bI = 1
I:
	if bI != 0 {
		eh = w
		goto a3
	}
	bk = k
	B = c
	bl = e
	C = f
	goto m
aZ:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d9+0))))
	if !(bx < ea) {
		hk = *(*int32)(unsafe.Add(a, uint32(U)+12))
		V = U
		aB = hk + bx - ea
		goto q
	}
	hj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = U
	aB = hj + bx
	goto q
a0:
	hm = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	V = aA
	aB = hm + by
	goto q
a1:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(ec+0))))
	ed = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if ed <= bz {
		goto bd
	}
	ee = bz
be:
	ef = ee | 1610612736
	goto a2
bd:
	ho = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ee = ho + (bz - ed)
	goto be
a4:
	hw = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hw)
	goto G
a5:
	if G != -1 {
		H = G
		aD = 8
		goto F
	}
	m.StepsLeft = b - 1
	hz = Fn17121(m, aC)
	a = m.M
	b = m.StepsLeft
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	H = hz
	aD = hA
	goto F
E:
	hy = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hy)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto G
a6:
	ek = aD&31 | H<<5
	goto a7
a9:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ep+w<<1))))
	if !(bF < eq) {
		hT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		aa = Z
		aF = hT + bF - eq
		goto r
	}
	hS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = Z
	aF = hS + bF
	goto r
ba:
	hV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aa = aE
	aF = hV + bG
	goto r
bb:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(er+w<<1))))
	es = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if es <= bH {
		goto bf
	}
	et = bH
bg:
	eu = et | 1610612736
	goto bc
bf:
	hX = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	et = hX + (bH - es)
	goto bg
ax:
	ey = -1
	goto ay
aA:
	aH = ab
	eD = (eB + 1) & 7
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = 0
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(h2)
	base.MemoryFill(m, aH+4, int32(255), int32(96))
	eE = aH + 100
	eF = eD - 1
	if eF != 0 {
		aH = eE
		eD = eF
		goto bh
	}
	eG = eE
	goto aB
aE:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(eK+0))))
	if !(bQ < eL) {
		ic = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ad = ac
		aJ = ic + bQ - eL
		goto n
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ac
	aJ = ib + bQ
	goto n
aF:
	ie = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ad = aI
	aJ = ie + bR
	goto n
aG:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(eN+0))))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if eO <= bS {
		goto bi
	}
	eP = bS
bj:
	eQ = eP | 1610612736
	goto aH
bi:
	ih = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	eP = ih + (bS - eO)
	goto bj
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(eZ+0))))
	if !(bX < e0) {
		iu = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		ah = ag
		aL = iu + bX - e0
		goto o
	}
	it = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = ag
	aL = it + bX
	goto o
aM:
	iw = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ah = aK
	aL = iw + bY
	goto o
aN:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(e2+0))))
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if e3 <= bZ {
		goto bk
	}
	e4 = bZ
bl:
	e5 = e4 | 1610612736
	goto aO
bk:
	iy = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	e4 = iy + (bZ - e3)
	goto bl
aP:
	e7 = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+148))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(b0 == e8)|base.B2i32(b0 != e9) != 0 {
		b4 = b0
		b5 = e9
		goto J
	}
	b1 = g + 1
	b2 = 8453995
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if aM == 0 {
		b4 = aM
		b5 = b3
		goto J
	}
	fa = 1
	if aM == b3 {
		b1 = b1 + fa
		b2 = b2 + fa
		goto bn
	}
	b4 = aM
	b5 = b3
J:
	if b4-b5 == 0 {
		n = e8
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(b6 == 0)|base.B2i32(b6 != fb) != 0 {
		ca = b6
		cb = fb
		goto K
	}
	b7 = g + 1
	b8 = 8574383
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if aN == 0 {
		ca = aN
		cb = b9
		goto K
	}
	fc = 1
	if aN == b9 {
		b7 = b7 + fc
		b8 = b8 + fc
		goto bo
	}
	ca = aN
	cb = b9
K:
	if ca-cb == 0 {
		n = 1
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(cc == 0)|base.B2i32(cc != fd) != 0 {
		cg = cc
		ch = fd
		goto L
	}
	cd = g + 1
	ce = 8964131
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if aO == 0 {
		cg = aO
		ch = cf
		goto L
	}
	fe = 1
	if aO == cf {
		cd = cd + fe
		ce = ce + fe
		goto bp
	}
	cg = aO
	ch = cf
L:
	if cg-ch == 0 {
		n = 2
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(ci == 0)|base.B2i32(ci != ff) != 0 {
		cm = ci
		cn = ff
		goto M
	}
	cj = g + 1
	ck = 8963944
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aP == 0 {
		cm = aP
		cn = cl
		goto M
	}
	fg = 1
	if aP == cl {
		cj = cj + fg
		ck = ck + fg
		goto bq
	}
	cm = aP
	cn = cl
M:
	if cm-cn == 0 {
		n = 3
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if base.B2i32(co == 0)|base.B2i32(co != fh) != 0 {
		cs = co
		ct = fh
		goto N
	}
	cp = g + 1
	cq = 8964140
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if aQ == 0 {
		cs = aQ
		ct = cr
		goto N
	}
	fi = 1
	if aQ == cr {
		cp = cp + fi
		cq = cq + fi
		goto br
	}
	cs = aQ
	ct = cr
N:
	if cs-ct == 0 {
		n = 4
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(cu == 0)|base.B2i32(cu != fj) != 0 {
		cy = cu
		cz = fj
		goto O
	}
	cv = g + 1
	cw = 8959818
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if aR == 0 {
		cy = aR
		cz = cx
		goto O
	}
	fk = 1
	if aR == cx {
		cv = cv + fk
		cw = cw + fk
		goto bs
	}
	cy = aR
	cz = cx
O:
	if cy-cz == 0 {
		n = 5
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if base.B2i32(cA == 0)|base.B2i32(cA != fl) != 0 {
		cE = cA
		cF = fl
		goto P
	}
	cB = g + 1
	cC = 8954727
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if aS == 0 {
		cE = aS
		cF = cD
		goto P
	}
	fm = 1
	if aS == cD {
		cB = cB + fm
		cC = cC + fm
		goto bt
	}
	cE = aS
	cF = cD
P:
	if cE-cF == 0 {
		n = 6
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if base.B2i32(cG == 0)|base.B2i32(cG != fn) != 0 {
		cK = cG
		cL = fn
		goto Q
	}
	cH = g + 1
	cI = 8954591
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if aT == 0 {
		cK = aT
		cL = cJ
		goto Q
	}
	fo = 1
	if aT == cJ {
		cH = cH + fo
		cI = cI + fo
		goto bu
	}
	cK = aT
	cL = cJ
Q:
	if cK-cL == 0 {
		n = 7
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if base.B2i32(cM == 0)|base.B2i32(cM != fp) != 0 {
		cQ = cM
		cR = fp
		goto R
	}
	cN = g + 1
	cO = 8954736
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if aU == 0 {
		cQ = aU
		cR = cP
		goto R
	}
	fq = 1
	if aU == cP {
		cN = cN + fq
		cO = cO + fq
		goto bv
	}
	cQ = aU
	cR = cP
R:
	if cQ-cR == 0 {
		n = 8
		goto c
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if base.B2i32(cS == 0)|base.B2i32(cS != fr) != 0 {
		cW = cS
		cX = fr
		goto S
	}
	cT = g + 1
	cU = 8954194
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if aV == 0 {
		cW = aV
		cX = cV
		goto S
	}
	fs = 1
	if aV == cV {
		cT = cT + fs
		cU = cU + fs
		goto bw
	}
	cW = aV
	cX = cV
S:
	if cW-cX == 0 {
		n = 9
		goto c
	}
	aW = -1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ft = iB - 97
	if ft != 0 {
		goto bx
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if iC != 109 {
		aX = aW
		goto s
	}
	fu = 10
by:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if iE != 0 {
		goto bz
	}
	fv = fu
bA:
	aX = fv
s:
	n = aX
c:
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = n
	if n == -1 {
		goto bB
	}
	J = d + 100
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
	m.StepsLeft = b - 1
	m.T0[iG].(func(*base.Module, int32, int32, int32))(m, J, c, e)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < iI {
		goto d
	}
	fw = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if iJ <= fw {
		fE = fw
		goto bC
	}
	fx = *(*int32)(unsafe.Add(a, uint32(J)))
	if fx != 0 {
		goto bD
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fz = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(iM+fz)))
	if fz <= cZ {
		goto bE
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aj = aY
	aZ = iO + cZ&2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(d+148))) = aZ
	fA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if fA != 0 {
		goto bF
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+0)))
	fD = iR
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fD
	fE = 1
bC:
	if fE != 0 {
		goto bH
	}
bI:
	jX = *(*int32)(unsafe.Add(a, _consts[51]))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+104))
	dE = jY + jZ*100
	r = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ae+r<<2)))
	if gC&8 == 0 {
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if r|gD == 0 {
		goto bK
	}
	if base.B2i32(r != 12)|base.B2i32(gD != 1) != 0 {
		goto U
	}
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(dE)+1)) = uint8(j1)
T:
	if gC&6 == 0 {
		goto V
	}
	gE = r
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = gE + 1
	if dF == r {
		goto U
	}
	if dF != 25 {
		goto bM
	}
	an = 0
bN:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+an<<2))))
	if j2&1 == 0 {
		gE = an
		goto bL
	}
	if r == an {
		goto V
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	dG = r
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG != 24 {
		goto bP
	}
	dH = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(dE+4+dH<<2))) = j3
	gF = dH + 1
	if gF != an {
		dG = gF
		goto bO
	}
V:
	gG = r + 1
	if gG != 25 {
		r = gG
		goto bJ
	}
bR:
	bf = 0
	base.MemoryFill(m, ae, bf, int32(100))
	ao = d + 124
	z = e7 + 1
	if z < bf {
		dL = bf
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if j4 <= z {
		dL = bf
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if gH != 0 {
		goto bS
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(j7+z<<2)))
	if 0 <= dJ {
		goto bT
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	aq = bg
	bh = j9 + dJ&2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(d+148))) = bh
	gJ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if gJ != 0 {
		goto bU
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+z<<2)))
	gM = kc
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gM
	dL = 1
W:
	if dL != 0 {
		e7 = z
		goto bm
	}
	goto aQ
bW:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if iD != 109 {
		aX = aW
		goto s
	}
	fu = 11
	goto by
bx:
	if ft == 15 {
		goto bW
	}
	aX = aW
	goto s
bz:
	fv = aW
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto d
bD:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(fx+0))))
	if !(cY < fy) {
		iL = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		aj = ai
		aZ = iL + cY - fy
		goto t
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = ai
	aZ = iK + cY
	goto t
bE:
	iN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aj = aY
	aZ = iN + cZ
	goto t
bF:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(fA+0))))
	fB = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if fB <= c0 {
		goto bX
	}
	fC = c0
bY:
	fD = fC | 1610612736
	goto bG
bX:
	iP = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	fC = iP + (c0 - fB)
	goto bY
bH:
	fF = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	m.StepsLeft = b - 1
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+148))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fG = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if base.B2i32(c1 == 0)|base.B2i32(c1 != fG) != 0 {
		c5 = c1
		c6 = fG
		goto X
	}
	c2 = j + 1
	c3 = 8611644
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if a0 == 0 {
		c5 = a0
		c6 = c4
		goto X
	}
	fH = 1
	if a0 == c4 {
		c2 = c2 + fH
		c3 = c3 + fH
		goto b0
	}
	c5 = a0
	c6 = c4
X:
	fI = c5 - c6
	if iU == 0 {
		goto b1
	}
	if fI == 0 {
		goto b2
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if base.B2i32(dk == 0)|base.B2i32(dk != f3) != 0 {
		do = dk
		dp = f3
		goto Y
	}
	dl = j + 1
	dm = 8687023
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if a7 == 0 {
		do = a7
		dp = dn
		goto Y
	}
	f4 = 1
	if a7 == dn {
		dl = dl + f4
		dm = dm + f4
		goto b3
	}
	do = a7
	dp = dn
Y:
	if do-dp == 0 {
		goto b4
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if base.B2i32(dq == 0)|base.B2i32(dq != f5) != 0 {
		du = dq
		dv = f5
		goto Z
	}
	dr = j + 1
	ds = 8543754
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if a8 == 0 {
		du = a8
		dv = dt
		goto Z
	}
	f6 = 1
	if a8 == dt {
		dr = dr + f6
		ds = ds + f6
		goto b5
	}
	du = a8
	dv = dt
Z:
	if du-dv == 0 {
		goto b6
	}
	f7 = -1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jj != 97 {
		N = f7
		goto j
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if jk != 116 {
		N = f7
		goto j
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if jl != 0 {
		goto b7
	}
	f8 = 3
b8:
	N = f8
j:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = N
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+40))
	m.StepsLeft = b - 1
	m.T0[jn].(func(*base.Module, int32, int32, int32))(m, d+20, c, e)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < jp {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if f9 <= 0 {
		goto aa
	}
	O = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = d + 20
	if O < 0 {
		goto ab
	}
	jq = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if jq <= O {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ga != 0 {
		goto ca
	}
	js = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js+O<<2)))
	ge = jt
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ge
ab:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	m.StepsLeft = b - 1
	jw = m.T0[jv].(func(*base.Module, int32, int32, int32) int32)(m, c, d+156, e)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = jw
	q = d + 36
	P = *(*int32)(unsafe.Add(a, uint32(d)+156))
	jy = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(jy)
	*(*int32)(unsafe.Add(a, uint32(q))) = 23198628
	a9 = *(*int32)(unsafe.Add(a, uint32(d+152)))
	if a9 == 0 {
		goto cc
	}
	gg = -1
	gh = base.B2i32(P == gg)
	if gh&0|base.B2i32(P < gg) != 0 {
		goto ac
	}
	if gh|0 != 0 {
		goto cd
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(a9+P<<1))))
	if jA != 0 {
		goto ac
	}
	Q = P
	ba = 8
ad:
	if Q <= 1023 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	gi = ba | -32
cf:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a9
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(gi)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q + 1
ae:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < jF {
		goto v
	}
	if gf == -1 {
		goto cg
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dy = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	if dy < 0 {
		goto ch
	}
	bb = dy >> 5
ci:
	if bb&-2 != 4 {
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gk = dy & 2
	if gk != 0 {
		goto cj
	}
	bc = gj
ck:
	gl = bb - 3
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(bc+gl<<1))))
	if jH != 58 {
		goto e
	}
	gm = bc + bb<<1
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(gm-4))))
	if jI != 48 {
		goto e
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(gm-2))))
	if jJ != 48 {
		goto e
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if uint32((gn-58)&65535) < 65526 {
		goto e
	}
	gp = gn - 48
	if gl != 2 {
		gt = gp
		goto af
	}
	if gk != 0 {
		goto cl
	}
	gq = gj + 2
cm:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(gq))))
	if uint32((gr-58)&65535) < 65526 {
		goto e
	}
	gs = gp*10 + gr - 48
	if uint32(gs) < 25 {
		gt = gs
		goto af
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
v:
	m.StepsLeft = b - 1
	jL = Fn17194(m, q)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < jN {
		goto d
	}
	gv = O + 1
	if f9 != gv {
		O = gv
		goto b9
	}
aa:
	ak = d + 100
	y = fF + 1
	dz = 0
	if y < dz {
		dD = dz
		goto ag
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if jO <= y {
		dD = dz
		goto ag
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gw != 0 {
		goto cn
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jR+y<<2)))
	if 0 <= dB {
		goto co
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = bd
	be = jT + dB&2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d+148))) = be
	gy = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if gy != 0 {
		goto cp
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+y<<2)))
	gB = jW
cq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gB
	dD = 1
ag:
	if dD != 0 {
		fF = y
		goto bZ
	}
	goto bI
b1:
	if fI == 0 {
		goto cr
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if base.B2i32(c7 == 0)|base.B2i32(c7 != fJ) != 0 {
		db = c7
		dc = fJ
		goto ah
	}
	c8 = j + 1
	c9 = 8687023
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if a1 == 0 {
		db = a1
		dc = da
		goto ah
	}
	fK = 1
	if a1 == da {
		c8 = c8 + fK
		c9 = c9 + fK
		goto cs
	}
	db = a1
	dc = da
ah:
	if db-dc == 0 {
		goto ct
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if base.B2i32(dd == 0)|base.B2i32(dd != fL) != 0 {
		dh = dd
		di = fL
		goto ai
	}
	de = j + 1
	df = 8543754
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if a2 == 0 {
		dh = a2
		di = dg
		goto ai
	}
	fM = 1
	if a2 == dg {
		de = de + fM
		df = df + fM
		goto cu
	}
	dh = a2
	di = dg
ai:
	if dh-di == 0 {
		goto cv
	}
	fN = -1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if iW != 97 {
		x = fN
		goto k
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iX != 116 {
		x = fN
		goto k
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iY != 0 {
		goto cw
	}
	fO = 3
cx:
	x = fO
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+16))
	m.StepsLeft = b - 1
	i1 = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, c, d+20, e)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = i1
	p = d + 36
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i3 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(i3)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23198628
	a3 = *(*int32)(unsafe.Add(a, uint32(d+156)))
	if a3 == 0 {
		goto cy
	}
	fP = -1
	fQ = base.B2i32(K == fP)
	if fQ&0|base.B2i32(K < fP) != 0 {
		goto aj
	}
	if fQ|0 != 0 {
		goto cz
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+K<<1))))
	if i5 != 0 {
		goto aj
	}
	L = K
	a4 = 8
ak:
	if L <= 1023 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	fR = a4 | -32
cB:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a3
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L + 1
al:
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ja {
		goto x
	}
	if x == -1 {
		goto cC
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	if dj < 0 {
		goto cD
	}
	a5 = dj >> 5
cE:
	if a5&-2 != 4 {
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fT = dj & 2
	if fT != 0 {
		goto cF
	}
	a6 = fS
cG:
	fU = a5 - 3
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(a6+fU<<1))))
	if jc != 58 {
		goto f
	}
	fV = a6 + a5<<1
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(fV-4))))
	if jd != 48 {
		goto f
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(fV-2))))
	if je != 48 {
		goto f
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if uint32((fW-58)&65535) < 65526 {
		goto f
	}
	fX = fW - 48
	if fU != 2 {
		f1 = fX
		goto am
	}
	if fT != 0 {
		goto cH
	}
	fY = fS + 2
cI:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if uint32((fZ-58)&65535) < 65526 {
		goto f
	}
	f0 = fX*10 + fZ - 48
	if uint32(f0) < 25 {
		f1 = f0
		goto am
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
x:
	m.StepsLeft = b - 1
	jg = Fn17194(m, p)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto b
	}
	ji = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ji {
		goto d
	}
	goto aa
cr:
	x = 2
	goto k
ct:
	x = 0
	goto k
cv:
	x = 1
	goto k
cw:
	fO = -1
	goto cx
cy:
	i4 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(i4)
	goto al
cz:
	if K != -1 {
		L = K
		a4 = 8
		goto ak
	}
	m.StepsLeft = b - 1
	i7 = Fn17121(m, a3)
	a = m.M
	b = m.StepsLeft
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	L = i7
	a4 = i8
	goto ak
aj:
	i6 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(i6)
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	goto al
cA:
	fR = a4&31 | L<<5
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto x
am:
	f2 = ae + f1<<2
	jf = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = int32(int64(jf) | int64(int32(1)<<(uint(x)%32)))
	goto x
cD:
	a5 = jb
	goto cE
cF:
	a6 = eS
	goto cG
cH:
	fY = eT
	goto cI
b2:
	N = 2
	goto j
b4:
	N = 0
	goto j
b6:
	N = 1
	goto j
b7:
	f8 = -1
	goto b8
ca:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(ga+O<<1))))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+32))
	if gc <= dx {
		goto cJ
	}
	gd = dx
cK:
	ge = gd | 1610612736
	goto cb
cJ:
	jr = *(*int32)(unsafe.Add(a, uint32(gb)+28))
	gd = jr + (dx - gc)
	goto cK
cc:
	jz = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(jz)
	goto ae
cd:
	if P != -1 {
		Q = P
		ba = 8
		goto ad
	}
	m.StepsLeft = b - 1
	jC = Fn17121(m, a9)
	a = m.M
	b = m.StepsLeft
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	Q = jC
	ba = jD
	goto ad
ac:
	jB = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(jB)
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	goto ae
ce:
	gi = ba&31 | Q<<5
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto v
af:
	gu = ae + gt<<2
	jK = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = int32(int64(jK) | int64(int32(1)<<(uint(gf)%32)))
	goto v
ch:
	bb = jG
	goto ci
cj:
	bc = eS
	goto ck
cl:
	gq = eT
	goto cm
cn:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(al)+20))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(gw+y<<1))))
	if !(dA < gx) {
		jQ = *(*int32)(unsafe.Add(a, uint32(al)+12))
		am = al
		be = jQ + dA - gx
		goto w
	}
	jP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = al
	be = jP + dA
	goto w
co:
	jS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	am = bd
	be = jS + dB
	goto w
cp:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(gy+y<<1))))
	gz = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if gz <= dC {
		goto cL
	}
	gA = dC
cM:
	gB = gA | 1610612736
	goto cq
cL:
	jU = *(*int32)(unsafe.Add(a, uint32(am)+28))
	gA = jU + (dC - gz)
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto bR
U:
	goto cN
bK:
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(j0)
	goto T
bM:
	an = dF
	goto bN
bP:
	dH = dG
	goto bQ
bS:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+z<<1))))
	if !(dI < gI) {
		j6 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
		aq = ap
		bh = j6 + dI - gI
		goto u
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = ap
	bh = j5 + dI
	goto u
bT:
	j8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	aq = bg
	bh = j8 + dJ
	goto u
bU:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ+z<<1))))
	gK = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if gK <= dK {
		goto cO
	}
	gL = dK
cP:
	gM = gL | 1610612736
	goto bV
cO:
	ka = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	gL = ka + (dK - gK)
	goto cP
aR:
	A = eU + 1
	dM = 0
	if A < dM {
		dQ = dM
		goto an
	}
	kE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if kE <= A {
		dQ = dM
		goto an
	}
	gN = *(*int32)(unsafe.Add(a, uint32(o)))
	if gN != 0 {
		goto cQ
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(kH+A<<2)))
	if 0 <= dO {
		goto cR
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	as = bi
	bj = kJ + dO&2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(d+148))) = bj
	gP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gP != 0 {
		goto cS
	}
	kL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(kL+A<<2)))
	gS = kM
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gS
	dQ = 1
an:
	if dQ != 0 {
		eU = A
		goto aI
	}
	goto d
cQ:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(gN+A<<1))))
	if !(dN < gO) {
		kG = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		as = ar
		bj = kG + dN - gO
		goto y
	}
	kF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = ar
	bj = kF + dN
	goto y
cR:
	kI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	as = bi
	bj = kI + dO
	goto y
cS:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(gP+A<<1))))
	gQ = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if gQ <= dP {
		goto cU
	}
	gR = dP
cV:
	gS = gR | 1610612736
	goto cT
cU:
	kK = *(*int32)(unsafe.Add(a, uint32(as)+28))
	gR = kK + (dP - gQ)
	goto cV
aS:
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(au)+20))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(gT+D<<1))))
	if !(dS < gU) {
		kQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
		av = au
		bn = kQ + dS - gU
		goto p
	}
	kP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = au
	bn = kP + dS
	goto p
aT:
	kS = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	av = bm
	bn = kS + dT
	goto p
aU:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(gV+D<<1))))
	gW = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if gW <= dU {
		goto cW
	}
	gX = dU
cX:
	gY = gX | 1610612736
	goto aV
cW:
	kU = *(*int32)(unsafe.Add(a, uint32(av)+28))
	gX = kU + (dU - gW)
	goto cX
}
func Fn23077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cU, c, aT, cV, cW, aU, cX, cY, d, cZ, c0, aV, c1, aW, ab int32
	var ac, c2, aX, c3, aY, c4, c5, c6, c7, c8, c9, aZ, a0, da, db, dc int32
	var ad, H, dd, a1, I, de, df, a2, dg, dh, a3, di, dj, dk, a4, a5 int32
	var a6, a7, dl, dm, dn, do, a8, a9, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, J, dD, dE, dF, ba, dG, bb, bc, dH, bd int32
	var dI, dJ, ae, af, be, bf, ag, bg, w, x, bh, ah, h, K, p, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, s, bi, dS, ai, bj, dT, bk, aj, dU int32
	var ak, bl, dV, bm, al, dW, am, bn, dX, bo, bp, dY, bq, dZ, L, br int32
	var d0, bs, bt, d1, bu, d2, d3, d4, d5, d6, d7, an, bv, d8, d9, bw int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ao, N, bx, O, ap, by, bz, bA int32
	var bB, ei, q, bC, ej, ek, el, e, g, em, bD, bE, bF, en, bG, bH int32
	var eo, ep, bI, eq, bJ, er, P, Q, R, es, bK, bL, y, aq, et, eu int32
	var ev, ew, ex, bM, bN, S, bO, bP, bQ, ey, bR, bS, ez, u, l, n int32
	var bT, bU, bV, eA, eB, eC, eD, eE, bW, z, j, eF, eG, eH, ar, bX int32
	var bY, as, bZ, b0, eI, at, b1, eJ, A, b2, B, eK, T, b3, C, b4 int32
	var b5, au, av, aw, b6, b7, b8, ax, b9, ay, eL, ca, cb, eM, az, eN int32
	var cc, cd, ce, eO, eP, eQ, eR, cf, eS, eT, i, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, cg, e3, e4, aA, aB, e5, ch, aC, ci, U, V, e6 int32
	var cj, e7, e8, ck, aD, cl, aE, cm, e9, fa, fb, fc, fd, cn, fe, ff int32
	var aF, aG, fg, co, aH, cp, W, X, fh, cq, fi, fj, cr, aI, cs, aJ int32
	var Y, o, aK, Z, aL, fk, ct, aM, aN, aO, cu, cv, cw, aP, cx, aQ int32
	var fl, fm, fn, cy, fo, cz, fp, fq, fr, fs, cA, ft, fu, r, D, E int32
	var f, F, cB, fv, fw, fx, fy, fz, cC, cD, fA, aR, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, cE, cF, fK, fL, fM, fN, cG, fO, fP, fQ, fR int32
	var fS, cH, fT, fU, fV, fW, fX, fY, fZ, f0, f1, cI, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, cJ, gf, cK, gg, cL, gh, cM int32
	var gi, cN, gj, gk, gl, cO, gm, gn, gp, t, cP, gq, cQ, gr, k, aS int32
	var gs, gt, gu, gv, cR, gw, gx, v, gy, cS, gz, cT, gA, gB, G int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cX, dl, dp, dB, ea, ef, es, eB, eD, eO, e2, e3, fb, fd, fe, fy
	_, _, _, _, _, _, _, _, _ = fG, fR, fY, f2, f4, f7, gb, gn, gw
	aa = 0
	cU = m.G0
	c = cU - 4496
	m.G0 = c
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = aa
	m.StepsLeft = b - 1
	aT = Fn3076(m, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if aT == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	d = Fn5042(m, 1, 240)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = l3
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	aV = c0 & -129
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	aW = aV | c1&128
	switch l1 - 2 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		ab = aV
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(ab)
	ac = d + 36
	m.StepsLeft = b - 1
	Fn4559(m, ac, 112, 14874, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aX = 0
	m.StepsLeft = b - 1
	Fn4559(m, d+124, 4, aX, aX)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aY = 0
	m.StepsLeft = b - 1
	Fn4559(m, d+80, 4, aY, aY)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = aT
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c6
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	c9 = c7&65534 | c8&1
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(c9)
	aZ = 208
	a0 = d + aZ
	m.StepsLeft = b - 1
	Fn23178(m, a0, l0+aZ)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ad = db * 24
	H = dc
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto P
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if dd != 0 {
		goto Q
	}
R:
	bw = 24
	ad = ad - bw
	H = H + bw
	goto O
g:
	m.G0 = c + 4496
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
L:
	cW = *(*int32)(unsafe.Add(a, _consts[67]))
	aU = 0
	m.StepsLeft = b - 1
	cX = Fn547(m, cW, aU, 8707630, aU)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	G = aa
	goto g
N:
	ab = aW | 32
	goto r
M:
	ab = aW | 64
	goto r
P:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = l2
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = ao
	if l2 == ao {
		goto S
	}
	m.StepsLeft = b - 1
	ei = Fn24556(m, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = ei
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	switch bC - 1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
l:
	e = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g) <= 91 {
		goto V
	}
	if uint32(g) <= 236 {
		goto W
	}
	if uint32(g) <= 240 {
		goto X
	}
	if uint32(g) < 244 {
		goto Y
	}
	bG = 7
	bH = 8545308
	if g != 244 {
		l = bG
		n = bH
		goto b
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -112 <= eo {
		l = bG
		n = bH
		goto b
	}
s:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -64 <= ey {
		goto c
	}
	bR = 2
Z:
	bS = bR + e
	ez = int32(*(*int8)(unsafe.Add(a, uint32(bS)+1)))
	if -64 <= ez {
		goto c
	}
	u = bS + 1
h:
	e = u + 1
	goto e
m:
	m.StepsLeft = b - 1
	Fn23165(m, a0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4618(m, ac)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+180))
	m.StepsLeft = b - 1
	ef = Fn3174(m, ee, 3)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	G = 0
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a4
	m.StepsLeft = b - 1
	ea = Fn547(m, a5, 0, 8471874, c+160)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto m
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	base.MemoryCopy(m, c+208, a1, int32(112))
	I = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if I != 0 {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if a2 != 0 {
		goto ac
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	m.StepsLeft = b - 1
	di = Fn23008(m, c+208, c+320, 1)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == -1 {
		goto ad
	}
	a8 = c + 208
	a9 = 0
	m.StepsLeft = b - 1
	dp = Fn22996(m, a8, a9, a9)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a3)+104))
	m.StepsLeft = b - 1
	ds = Fn22991(m, a8, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	dv = Fn3200(m, ds, a3, du, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 0
n:
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+256))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dD&64 == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = J
	m.StepsLeft = b - 1
	Fn23179(m, c+232)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+314)))
	bb = ba & 64
	bc = ba<<2&128 | dG&-193 | bb
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(bc)
	if bb != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	dI = bc | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dJ & -61441
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != 0 {
		goto aj
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+256))
	br = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if br != 0 {
		goto ak
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	bs = Fn4541(m, L+16, d0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bs
	bt = bs
al:
	*(*uint16)(unsafe.Add(a, uint32(c)+312)) = uint16(bt)
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	m.StepsLeft = b - 1
	bu = Fn4591(m, ac, d1, c+320)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if bu != 0 {
		goto an
	}
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+256))
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	m.StepsLeft = b - 1
	Fn23013(m, d, bv+16, d8)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto R
ab:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if de&64 != 0 {
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = df + 1
	goto n
ac:
	m.StepsLeft = b - 1
	dg = Fn5043(m, a2)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = dg
	goto n
ad:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+296))
	a4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	a5 = *(*int32)(unsafe.Add(a, _consts[72]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if a7 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = a4
	m.StepsLeft = b - 1
	dl = Fn547(m, a5, 0, 8522745, c+176)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4986(m, dn)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto m
ae:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+296))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = dz
	dA = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	dB = Fn547(m, dA, 0, 8471803, c+192)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto m
af:
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = dE + 1
	goto ag
ah:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+106)))
	if dH&8 != 0 {
		goto ap
	}
	bd = 48
aq:
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(bd)
	goto ai
ap:
	bd = 53
	goto aq
aj:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	be = 4096
	bf = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = af + ag
	if uint32(be) <= uint32(bg) {
		goto ar
	}
	w = bg
as:
	if uint32(af) < uint32(w) {
		goto at
	}
	x = w
au:
	if x != 0 {
		goto av
	}
aw:
	bh = w - x
	if uint32(bh) < uint32(ag) {
		goto ax
	}
	ah = ag
ay:
	if ah != 0 {
		goto az
	}
aA:
	h = c + 320
	K = w
	p = 5381
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(K) {
		goto aC
	}
	switch K - 1 {
	case 0:
		goto aD
	case 1:
		am = h
		bn = p
		goto t
	case 2:
		goto aE
	case 3:
		ak = h
		bl = p
		goto u
	case 4:
		goto aF
	case 5:
		ai = h
		bj = p
		goto v
	case 6:
		goto aG
	default:
		bq = p
	}
aH:
	dZ = bq | -2147483648
	*(*uint16)(unsafe.Add(a, uint32(c)+312)) = uint16(dZ)
	goto am
ar:
	w = be
	goto as
at:
	x = af
	goto au
av:
	base.MemoryCopy(m, c+320, ae+16, x)
	goto aw
ax:
	ah = bh
	goto ay
az:
	base.MemoryCopy(m, c+320+x, bf+16, ah)
	goto aA
aC:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	dN = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	dR = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	s = 33
	bi = 8
	h = h + bi
	K = K - bi
	p = dK + (dL+(dM+(dN+(dO+(dP+(dQ+(dR+p*s)*s)*s)*s)*s)*s)*s)*s
	goto aB
w:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	bq = dY + bo*33
	goto aH
t:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bo = dX + bn*33
	bp = am + 1
	goto w
x:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	am = al + 1
	bn = dW + bm*33
	goto t
u:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bm = dV + bl*33
	al = ak + 1
	goto x
y:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	ak = aj + 1
	bl = dU + bk*33
	goto u
v:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bk = dT + bj*33
	aj = ai + 1
	goto y
aG:
	dS = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ai = h + 1
	bj = dS + p*33
	goto v
aD:
	bo = p
	bp = h
	goto w
aE:
	bm = p
	al = h
	goto x
aF:
	bk = p
	aj = h
	goto y
ak:
	bt = br
	goto al
an:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if d3&128 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	d6 = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	an = d6
aJ:
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	base.MemoryCopy(m, an, c+208, int32(112))
	goto ao
aI:
	m.StepsLeft = b - 1
	d4 = Fn4984(m, 112)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	an = d4
	goto aJ
d:
	aS = 0
	if k == aS {
		G = aS
		goto g
	}
	m.StepsLeft = b - 1
	Fn23165(m, k+208)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4618(m, k+36)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4618(m, k+124)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4618(m, k+80)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if cR != 0 {
		goto aK
	}
aL:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == gy {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cS&64 != 0 {
		goto j
	}
	gz = *(*int32)(unsafe.Add(a, uint32(v)))
	cT = gz - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto j
	}
	if cS&128 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn4986(m, v)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4986(m, k)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	G = aS
	goto g
z:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eF&64 == 0 {
		goto aN
	}
	ar = j
aO:
	bX = ar + 16
	bY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = bY
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto aQ
	}
	bZ = as - 1
	b0 = bZ + bX
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if eI != 47 {
		as = bZ
		goto aP
	}
	at = b0
aR:
	if at != 0 {
		goto aS
	}
	A = bY
	b2 = bX
aT:
	m.StepsLeft = b - 1
	B = Fn5044(m, b2, A)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	T = -48
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	eL = Fn24556(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn24544(m, B, 46, eL+1)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto aW
	}
	cb = ca
aX:
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(eM)
aW:
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eN == 46 {
		goto aY
	}
	cd = az
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = B
	ce = 0
	m.StepsLeft = b - 1
	eO = Fn4500(m, c+4472, ce, 8517423, c+112)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, B)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	cf = Fn5044(m, j+16, eR-A)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cf
	eT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eT
	m.StepsLeft = b - 1
	i = Fn4502(m, 0, 8515326, c+96)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	m.StepsLeft = b - 1
	eX = Fn24556(m, eW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i + eV - eX + 15
	m.StepsLeft = b - 1
	Fn4986(m, cf)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	Fn4986(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if e1 != 1 {
		goto A
	}
	e2 = 57653372
	cg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cg == 0 {
		goto a0
	}
	aA = cg
a1:
	aB = *(*int32)(unsafe.Add(a, _consts[74]))
	e5 = *(*int32)(unsafe.Add(a, _consts[75]))
	ch = *(*int32)(unsafe.Add(a, uint32(aB+(e5|aA)<<2)))
	if ch == -1 {
		goto B
	}
	aC = ch + aB
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if ci == i {
		aE = aC
		goto C
	}
	U = aC
	V = ci
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(V == 0)|base.B2i32(e6 != aA) != 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cj != e7 {
		goto D
	}
	m.StepsLeft = b - 1
	e8 = Fn24543(m, V+16, i+16, cj)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		aE = U
		goto C
	}
D:
	ck = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ck == -1 {
		goto B
	}
	aD = ck + aB
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if cl != i {
		U = aD
		V = cl
		goto a2
	}
	aE = aD
C:
	cm = aE
a3:
	if cm == 0 {
		goto A
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e9
	fa = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	fb = Fn547(m, fa, 0, 8427455, c+80)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	t = d
k:
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cP&64 != 0 {
		k = t
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	cQ = gq - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		k = t
		goto d
	}
	if cP&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4986(m, j)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	k = t
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = z
	goto z
a5:
	if ap != 0 {
		goto a6
	}
	bW = 8953864
a7:
	z = bW
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if N&32 != 0 {
		goto a8
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if N&64 != 0 {
		goto a9
	}
	if O == 2097152 {
		goto ba
	}
	bA = 8557127
bb:
	if O == 1048576 {
		goto bc
	}
	bB = bA
bd:
	z = bB
	goto i
a8:
	if N&128 != 0 {
		goto be
	}
	bx = 8562123
bf:
	z = bx
	goto i
be:
	bx = 8562843
	goto bf
a9:
	ap = N & 128
	if O == 2097152 {
		goto a5
	}
	if ap != 0 {
		goto bg
	}
	by = 8389848
bh:
	if O == 1048576 {
		z = by
		goto i
	}
	if ap != 0 {
		goto bi
	}
	bz = 8556317
bj:
	z = bz
	goto i
bg:
	by = 8389853
	goto bh
bi:
	bz = 8556340
	goto bj
ba:
	bA = 8953878
	goto bb
bc:
	bB = 8389861
	goto bd
bk:
	if uint32(l) < 2 {
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, _consts[76]))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if eA&128 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bT
	m.StepsLeft = b - 1
	eD = Fn547(m, bU, 0, 8520015, c+128)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	k = d
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = n
	goto bk
U:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ek != 46 {
		goto l
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if el != 46 {
		goto l
	}
	l = 3
	n = 8736231
	goto b
T:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ej != 46 {
		goto l
	}
	l = 4
	n = 8736203
	goto b
bm:
	l = 7
	n = 8545308
	goto b
c:
	goto bm
o:
	bR = 1
	goto Z
bn:
	bM = 4
	bN = 8736203
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if S == 0 {
		l = bM
		n = bN
		goto b
	}
	if uint32(S) < 46 {
		e = y
		goto e
	}
	if S != 46 {
		goto bo
	}
	bO = 3
	bP = 8736231
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if bQ == 47 {
		l = bO
		n = bP
		goto b
	}
	if bQ != 0 {
		e = y
		goto e
	}
	l = bO
	n = bP
	goto b
Y:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= ex {
		goto c
	}
	goto s
bp:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 48 <= uint32((ew+112)&255) {
		goto c
	}
	goto s
bq:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -96 <= ev {
		goto c
	}
	goto o
E:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= eu {
		goto c
	}
	goto o
br:
	et = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= et {
		goto c
	}
	u = e + 1
	goto h
bs:
	y = e + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(aq) < 46 {
		e = y
		goto e
	}
	if aq == 46 {
		goto bn
	}
	if 48 <= uint32(aq) {
		e = y
		goto e
	}
	l = 2
	n = 8639780
	goto b
bt:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ep == 47 {
		goto bu
	}
	P = q
	Q = bC
bv:
	R = 1
	es = base.B2i32(e+R+(P^-1) == Q)
	if e+R+(P^-1) == Q {
		goto bw
	}
	bK = 7
bx:
	if e+R+(P^-1) == Q {
		goto by
	}
	bL = 8545308
bz:
	l = bK
	n = bL
	goto b
V:
	if uint32(g) <= 41 {
		goto bA
	}
	if uint32(g) <= 47 {
		goto bB
	}
	if g != 63 {
		u = e
		goto h
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if em == 47 {
		goto bC
	}
	bE = q
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = e + 1 + (bE ^ -1)
	bF = 0
	l = bF
	n = bF
	goto b
bA:
	if uint32(g) <= 12 {
		goto bE
	}
	if uint32(g) < 26 {
		goto c
	}
	u = e
	goto h
bE:
	if g == 0 {
		goto bt
	}
	goto c
bB:
	if g == 47 {
		goto bs
	}
	if g != 42 {
		u = e
		goto h
	}
	l = 6
	n = 8556233
	goto b
bC:
	bD = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = bD
	bE = bD
	goto bD
W:
	if uint32(g) <= 193 {
		goto bF
	}
	if uint32(g) < 224 {
		goto br
	}
	if g != 224 {
		goto E
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if en&224 != 160 {
		goto c
	}
	goto o
bF:
	if g == 92 {
		goto bG
	}
	if base.I32_extend8_s(g) < 0 {
		goto c
	}
	u = e
	goto h
bG:
	l = 5
	n = 8639769
	goto b
X:
	switch g - 237 {
	case 0:
		goto bq
	default:
		goto E
	case 3:
		goto bp
	}
bu:
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = q + bI
	eq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	bJ = eq - bI
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = bJ
	er = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	P = er
	Q = bJ
	goto bv
bw:
	bK = R
	goto bx
by:
	bL = 0
	goto bz
bo:
	if 48 <= uint32(S) {
		e = y
		goto e
	}
	l = bM
	n = bN
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bT
	m.StepsLeft = b - 1
	eB = Fn547(m, bU, 0, 8520010, c+144)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	k = d
	goto d
a6:
	bW = 8953869
	goto a7
aN:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eG + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = eH
	goto aO
aQ:
	at = 0
	goto aR
aS:
	b1 = at + 1
	m.StepsLeft = b - 1
	eJ = Fn24556(m, b1)
	a = m.M
	b = m.StepsLeft
	A = eJ
	b2 = b1
	goto aT
aV:
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	m.StepsLeft = b - 1
	C = Fn24556(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = 0
	if base.B2i32(C == b4)|base.B2i32(uint32(A) <= uint32(C)) == b4 {
		goto bH
	}
bI:
	T = T + 4
	goto aU
bH:
	b5 = B + (A - C)
	au = 0
	if C == au {
		ay = au
		goto F
	}
	av = b3
	aw = b5
	b6 = C
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if b7 == b8 {
		goto bK
	}
	ay = b7 - b8
F:
	if ay == 0 {
		cb = b5
		goto aX
	}
	goto bI
bK:
	ax = 1
	b9 = b6 - ax
	if b9 != 0 {
		av = av + ax
		aw = aw + ax
		b6 = b9
		goto bJ
	}
	ay = au
	goto F
aY:
	cc = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = cc
	cd = cc
	goto aZ
A:
	fd = 57653052
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cn == 0 {
		goto bL
	}
	aF = cn
bM:
	aG = *(*int32)(unsafe.Add(a, _consts[79]))
	fg = *(*int32)(unsafe.Add(a, _consts[80]))
	co = *(*int32)(unsafe.Add(a, uint32(aG+(fg|aF)<<2)))
	if co == -1 {
		goto G
	}
	aH = co + aG
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if cp == i {
		aJ = aH
		goto H
	}
	W = aH
	X = cp
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(fh != aF) != 0 {
		goto I
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cq != fi {
		goto I
	}
	m.StepsLeft = b - 1
	fj = Fn24543(m, X+16, i+16, cq)
	a = m.M
	b = m.StepsLeft
	if fj == 0 {
		aJ = W
		goto H
	}
I:
	cr = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cr == -1 {
		goto G
	}
	aI = cr + aG
	cs = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if cs != i {
		W = aI
		X = cs
		goto bN
	}
	aJ = aI
H:
	Y = aJ
bO:
	if Y != 0 {
		goto bP
	}
	r = i
	D = ce
	E = d
	f = d
bQ:
	F = r + 16
	cB = 0
	m.StepsLeft = b - 1
	fv = Fn3211(m, F, cB, c+320, cB)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv == 0 {
		goto bR
	}
	cC = f + 8
	cD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if fA&128 == 0 {
		goto bS
	}
	cH = 1
	m.StepsLeft = b - 1
	fT = Fn23182(m, F, cD, cC, c+4428, 0, cH, cH)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT == 0 {
		goto bT
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	fY = Fn547(m, fX, 0, 8519969, c+48)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
J:
	if f != D {
		t = E
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = f0 - 1
	t = E
	goto k
a0:
	m.StepsLeft = b - 1
	e3 = Fn4540(m, i)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = e4
	goto a1
B:
	cm = 0
	goto a3
p:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	gm = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	gn = Fn547(m, gm, 0, 8469444, c - -64)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	t = d
	goto k
bL:
	m.StepsLeft = b - 1
	fe = Fn4540(m, i)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = ff
	goto bM
G:
	Y = 0
	goto bO
bP:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK != Z {
		goto bU
	}
bV:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if fl != 0 {
		goto p
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(o)+236)))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	cy = fm&-65 | fn&64
	*(*uint16)(unsafe.Add(a, uint32(o)+236)) = uint16(cy)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	cz = cy&-33 | fo&32
	*(*uint16)(unsafe.Add(a, uint32(o)+236)) = uint16(cz)
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	fq = cz&65407 | fp&128
	*(*uint16)(unsafe.Add(a, uint32(o)+236)) = uint16(fq)
	fr = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = fs
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = cA
	m.StepsLeft = b - 1
	Fn23164(m, d)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(o)+176))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = fu + 1
	r = j
	D = o
	E = 0
	f = o
	goto bQ
bU:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aL != fk {
		goto p
	}
	ct = 16
	aM = 0
	if aL == aM {
		aQ = aM
		goto K
	}
	aN = aK + ct
	aO = Z + ct
	cu = aL
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cv == cw {
		goto bX
	}
	aQ = cv - cw
K:
	if aQ != 0 {
		goto p
	}
	goto bV
bX:
	aP = 1
	cx = cu - aP
	if cx != 0 {
		aN = aN + aP
		aO = aO + aP
		cu = cx
		goto bW
	}
	aQ = aM
	goto K
f:
	if f != D {
		goto bY
	}
	cI = 0
bZ:
	if cI == 0 {
		goto b0
	}
b1:
	m.StepsLeft = b - 1
	f4 = Fn23174(m, f, 0, 1, c+4436)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	if f6 != 0 {
		goto b2
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cJ&64 != 0 {
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(j)))
	cK = gf - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto q
	}
	if cJ&128 != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn4986(m, j)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
q:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = cL
	gh = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if gh&64 != 0 {
		goto b4
	}
	cM = 262
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = cM
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	if gi&128 != 0 {
		goto b6
	}
	cN = 57653004
b7:
	gj = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.StepsLeft = b - 1
	gk = Fn740(m, c+4456, gj, 1, c+4440, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk != 0 {
		k = E
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	if cO == 0 {
		k = E
		goto d
	}
	G = cO
	goto g
bT:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f1
	if f == D {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto f
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	fx = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	fy = Fn547(m, fx, 0, 8593024, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto J
bS:
	aR = 1
	m.StepsLeft = b - 1
	fB = Fn23182(m, F, cD, cC, c+4428, aR, aR, aR)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB != 0 {
		goto b8
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fI
	if f == D {
		goto f
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fJ == 0 {
		goto f
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	if cE&1 != 0 {
		goto b9
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cE&256 != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	fM = Fn5044(m, F, cF)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cG = fM
cb:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cG
	fO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fO
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	fQ = fP | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+236)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = f
	m.StepsLeft = b - 1
	fR = Fn4592(m, 57653100, r, c+4480)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto f
b8:
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fE
	fF = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	fG = Fn547(m, fF, 0, 8519974, c+32)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto J
b9:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto f
ca:
	m.StepsLeft = b - 1
	fK = Fn5045(m, F, cF)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cG = fK
	goto cb
bY:
	cI = Y
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = f
	m.StepsLeft = b - 1
	f2 = Fn4592(m, 57653052, r, c+4480)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b1
b2:
	m.StepsLeft = b - 1
	f7 = Fn4614(m, 57653052, r)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f9
	ga = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	gb = Fn547(m, ga, 0, 8527715, c+16)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	m.StepsLeft = b - 1
	Fn4986(m, gd)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	t = 0
	goto k
b3:
	m.StepsLeft = b - 1
	Fn24569(m, j)
	a = m.M
	b = m.StepsLeft
	goto q
b4:
	cM = 6
	goto b5
b6:
	cN = 57652996
	goto b7
a4:
	m.StepsLeft = b - 1
	Fn24569(m, j)
	a = m.M
	b = m.StepsLeft
	k = t
	goto d
aK:
	m.StepsLeft = b - 1
	gw = Fn3174(m, cR, 3)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn24569(m, v)
	a = m.M
	b = m.StepsLeft
	goto j
}
