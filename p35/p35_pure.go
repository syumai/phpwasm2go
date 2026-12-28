package p35

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p29"
	"unsafe"
)

func Fn1289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, u, g, v, h, w, i, x, c, d, e, y, q, j, k, l int32
	var n, z, A, r, s, o, t, B, C, f int32
	p = 0
	u = m.G0
	g = u - 16
	m.G0 = g
	if l0 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		f = p
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if x == 0 {
		f = p
		goto a
	}
	c = i
b:
	m.StepsLeft = a - 1
	d = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	e = -396
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto i
	}
	t = 0
	if l1 != 0 {
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	m.StepsLeft = a - 1
	Fn24279(m, 0, 2, 8932407, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	f = t
a:
	m.G0 = g + 16
	m.StepsLeft = a
	return f
d:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if v != 0 {
		c = l0
		goto b
	}
	goto e
f:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if w != 0 {
		c = h
		goto b
	}
	goto g
k:
	C = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[2])))
	f = C
	goto a
i:
	y = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3])))
	if y == d {
		goto l
	}
m:
	e = e + 12
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	if c == q {
		goto n
	}
	j = c
	k = q
	l = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto p
	}
	n = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[5]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[5]))))
	if r == s {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = r - s
c:
	if o == 0 {
		goto k
	}
	goto m
n:
	o = 0
	goto c
p:
	o = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
j:
	m.StepsLeft = a
	return 0
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	C = Fn1289(m, l4, l6)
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
	bS = 9693056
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
	ae = Fn5044(m, aC&-8+24)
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
	bV = 8388638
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
	a1 = 9630976
aC:
	if uint32(C) < 2 {
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[6])))
	a2 = E
	aB = E
	a3 = E
	a4 = a1
	S = dN
	goto C
ai:
	bR = 0
	m.StepsLeft = b - 1
	Fn24279(m, bR, 8, 8486688, bR)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto g
	}
	goto v
ak:
	bS = 9627808
	goto al
aB:
	a1 = 9630848
	goto aC
aD:
	a2 = 1
	aB = E
	a3 = E
	a4 = a1
	S = 0
	goto C
am:
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l3&48)>>2))+uint32(_consts[7])))
	a5 = dO
	goto an
aE:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8508575
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8982844, e)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = dQ
	goto D
ar:
	bT = 8
	goto as
at:
	af = bT
	goto au
av:
	bV = 8925778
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
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(dC)+20)) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	e2 = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = e2
	goto D
F:
	m.StepsLeft = b - 1
	Fn4984(m, dA)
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
	eK = Fn24540(m, z, dq, A)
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
	ay = Fn5037(m, g, s, 1, aU&-8+24)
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
	V = Fn5049(m, i, K, 1, 152)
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
	Fn24566(m, i)
	a = m.M
	b = m.StepsLeft
	goto t
P:
	m.StepsLeft = b - 1
	W = Fn5046(m, K, 1, 152)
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
	em = Fn1291(m, e+16, e+28)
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
	az = Fn5035(m, s, 1, aU&-8+24)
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
func Fn5804(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, ay, b8, eC, F, b9, ba, bb, ca, bc, eD, bd, az, eE, eF, N int32
	var O, eG, cb, eH, eI, eJ, aa, eK, eL, eM, cc, eN, cd, ce, cf, eO int32
	var cg, ch, eP, eQ, be, eR, ci, cj, ck, cl, cm, cn, c, aA, i, bf int32
	var C, j, w, eS, bg, eT, eU, eV, eW, eX, eY, eZ, bh, e0, co, bi int32
	var cp, bj, bk, cq, e1, cr, aB, e2, e3, bl, cs, bm, bn, ct, e4, cu int32
	var aC, e5, e6, cv, e7, T, e8, cw, cx, ab, e9, fa, cy, fb, fc, bo int32
	var cz, fd, bp, fe, ff, bq, br, aD, fg, fh, bs, fi, fj, cA, ac, cB int32
	var fk, ad, cC, cD, cE, fl, fm, x, fn, cF, fo, cG, r, cH, cI, aE int32
	var fp, aF, bt, fq, fr, bu, cJ, fs, ft, fu, fv, fw, cK, cL, cM, cN int32
	var cO, cP, cQ, bv, fx, fy, fz, cR, fA, fB, fC, fD, fE, fF, v, bw int32
	var fG, fH, cS, cT, cU, fI, fJ, U, fK, fL, fM, fN, cV, fO, fP, fQ int32
	var fR, fS, fT, fU, ae, bx, fV, cW, by, aG, fW, fX, fY, fZ, f0, cX int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, aH, ga, gb, gc, gd, y, z int32
	var A, cY, cZ, ge, bz, gf, gg, gh, gi, c0, gj, c1, gk, gl, V, B int32
	var gm, bA, gn, gp, gq, gr, gs, gt, aI, c2, c3, c4, c5, c6, bB, gu int32
	var gv, gw, c7, gx, gy, c8, c9, gz, gA, gB, gC, da, gD, gE, gF, bC int32
	var db, G, dc, gG, aJ, gH, gI, gJ, gK, gL, gM, dd, de, gN, aK, df int32
	var dg, dh, gO, di, dj, gP, P, gQ, gR, W, aL, gS, bD, e, D, H int32
	var I, J, K, gT, dk, gU, dl, aM, dm, dn, do, gV, dp, dq, gW, bE int32
	var gX, aN, af, gY, dr, gZ, g0, g1, aO, ds, dt, du, dv, dw, bF, g2 int32
	var g3, g4, dx, g5, g6, dy, dz, g7, g8, g9, ha, s, X, bG, hb, hc int32
	var dA, bH, dB, hd, dC, dD, dE, dF, Y, he, aP, f, g, d, l, h int32
	var dG, u, hf, hg, dH, hh, hi, ag, hj, aQ, hk, bI, bJ, dI, hl, dJ int32
	var ah, dK, hm, aR, aS, bK, bL, dL, hn, dM, ai, dN, ho, dO, aT, hp int32
	var aU, hq, aV, hr, bM, bN, dP, hs, dQ, aj, dR, ht, ak, hu, aW, hv int32
	var bO, bP, dS, hw, dT, al, am, dU, bQ, bR, bS, dV, hx, dW, an, dX int32
	var dY, Q, ao, hy, aX, hz, bT, bU, dZ, hA, d0, ap, d1, hB, aY, aZ int32
	var bV, bW, d2, hC, d3, aq, hD, d4, d5, bX, hE, hF, ar, E, d6, d7 int32
	var L, t, hG, a0, hH, a1, hI, bY, bZ, d8, hJ, d9, as, ea, hK, a2 int32
	var a3, b0, b1, eb, hL, ec, at, hM, ed, b2, hN, ee, hO, ef, eg, b3 int32
	var hP, eh, hQ, a4, au, a5, ei, hR, ej, hS, a6, a7, b4, b5, ek, hT int32
	var el, av, hU, k, n, o, p, q, em, hV, a8, en, eo, hW, ep, hX int32
	var eq, hY, hZ, h0, h1, er, a9, b6, es, h2, aw, h3, h4, h5, h6, et int32
	var ax, h7, h8, h9, eu, ia, ib, b7, ic, ev, ew, ex, ey, ez, eA, eB int32
	var R, S int32
	Z = 0
	if l0 == Z {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b8 != 0 {
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cb == 0 {
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eH == 0 {
		goto ap
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cj = ci
	ck = ci
	cl = eR
	cm = ay
	cn = 0
aq:
	c = l0
	aA = cj
	i = ck
	bf = cn
	C = cl
	j = cm
	w = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bg == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if eT != 0 {
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if 1 < uint32(eU-3) {
		goto s
	}
	m.StepsLeft = b - 1
	eV = Fn5806(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto s
	}
e:
	m.StepsLeft = b
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	goto e
i:
	m.StepsLeft = b
	return R
ao:
	if ay == 2 {
		R = Z
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = eC
	b9 = ay
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto at
	}
	if b9 == 4 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if int32(1)<<(uint(bb)%32)&540704 != 0 {
		goto au
	}
	ca = 0
av:
	if ca != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bc != 0 {
		goto aw
	}
	if bb != 2 {
		goto M
	}
	N = F
	O = 4
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	eG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(eG-19) < 2 {
		F = N
		b9 = O
		goto as
	}
	m.StepsLeft = b
	return 1
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	m.StepsLeft = b
	return 0
at:
	ba = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if ba == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ba
	N = ba
	O = 0
	goto p
M:
	bd = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bd != 0 {
		goto ax
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if az == 0 {
		N = F
		O = 2
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)+4))
	switch eE - 9 {
	case 0, 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = az
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eF - 1
	N = az
	O = 4
	goto p
au:
	ca = base.B2i32(uint32(bb) <= 19)
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bc
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eD + 1
	N = bc
	O = 0
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bd
	N = bd
	O = 0
	goto p
ay:
	cj = Z
	ck = be
	cl = Z
	cm = be
	cn = 1
	goto aq
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eI = Fn5805(m, l0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI < 0 {
		S = l0
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if eK != 0 {
		goto aA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eL != 3 {
		goto aB
	}
aC:
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cc == 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cd
	ce = cd
aE:
	if ce == 0 {
		S = l0
		goto l
	}
Y:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+436)) = 5
	goto ay
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cf == 0 {
		goto aF
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cg
	ch = cg
aG:
	if ch != 0 {
		goto Y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = eQ
	goto Y
a:
	m.StepsLeft = b
	return 0
aB:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eM != 5 {
		goto az
	}
	goto aC
aD:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ce = eN
	goto aE
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ch = eO
	goto aG
Z:
	c = ew
	aA = ex
	i = ey
	bf = 0
	C = ez
	j = eA
	w = eB
	goto W
m:
	bG = 1
	hb = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if hb <= 0 {
		goto n
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	switch hc - 2 {
	case 0, 2:
		goto n
	default:
	}
	dA = 0
	bH = dA
	dB = dA
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(s)+176))
	dC = *(*int32)(unsafe.Add(a, uint32(hd+bH)))
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if base.B2i32(dC == dD)|base.B2i32(dE == dD) != 0 {
		a9 = -1
		goto t
	}
	dF = 1
	Y = dC
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if he <= 0 {
		a9 = dF
		goto t
	}
	aP = 0
	f = aP
	g = dE
	d = aP
	l = aP
	h = aP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	u = dG + l*12
	hf = *(*int32)(unsafe.Add(a, uint32(u)))
	switch hf {
	case 0:
		a8 = f
		goto ab
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8:
		goto aQ
	default:
		k = f
		n = g
		o = d
		p = l
		q = h
	}
c:
	em = p + 1
	hV = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if em < hV {
		f = k
		g = n
		d = o
		l = em
		h = q
		goto aa
	}
	a8 = k
ab:
	if a8 == 0 {
		a9 = dF
		goto t
	}
	eq = a8
aR:
	hY = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[hY].(func(*base.Module, int32))(m, eq)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	b6 = 1
ac:
	if b6 != 1 {
		goto aS
	}
	if s == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if aw == 0 {
		goto n
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	switch h3 - 9 {
	case 0, 5:
		goto aT
	default:
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+58)))
	h5 = h4 | 6
	*(*uint16)(unsafe.Add(a, uint32(aw)+58)) = uint16(h5)
aT:
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+180))
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = h6 + 1
	et = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if et != 0 {
		goto aU
	}
n:
	ia = *(*int32)(unsafe.Add(a, uint32(X)))
	if ia != 4 {
		R = bG
		goto i
	}
	ib = *(*int32)(unsafe.Add(a, uint32(s)+148))
	if ib != 0 {
		R = bG
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+140))
	if b7 == 0 {
		R = bG
		goto i
	}
	if b7 != 0 {
		goto aV
	}
	ev = -1
aW:
	*(*int32)(unsafe.Add(a, uint32(s)+148)) = base.B2i32(ev == 0)
	m.StepsLeft = b
	return 1
N:
	af = e + 8
	gY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gY == 0 {
		s = e
		X = af
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dr == 1 {
		goto aX
	}
	if 1 < uint32(dr-3) {
		s = e
		X = af
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if aO == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	ds = Fn24553(m, aO)
	a = m.M
	b = m.StepsLeft
	dt = 0
	if dt < ds {
		goto aZ
	}
	du = dt
a0:
	dv = du
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw == 1 {
		goto a2
	}
	dy = dw
a3:
	if dy != 2 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if dz == 0 {
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if g7 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	g8 = Fn5768(m, dz, aO)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 1 {
		goto o
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ha + 1
o:
	s = e
	X = af
	goto m
O:
	s = aN
	X = aN + 8
	goto m
f:
	gT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if gT != 17 {
		goto N
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if dk == 0 {
		goto N
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if gU != D {
		goto N
	}
	dl = 0
	aM = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if dl < aM {
		goto a4
	}
	bE = dl
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bE
	gX = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = gX + 1
	ew = e
	ex = bE
	ey = H
	ez = I
	eA = J
	eB = K
	goto Z
a6:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cZ == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if ge == 1 {
		goto a7
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gk == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gl == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = V
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	switch gm - 1 {
	case 0:
		goto a9
	default:
	case 2, 3:
		goto ba
	case 4:
		goto bb
	}
g:
	da = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if da != 0 {
		W = da
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gD != 1 {
		goto v
	}
	m.StepsLeft = b - 1
	gE = Fn5809(m, c)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if 0 <= gE {
		goto v
	}
	aL = -1
P:
	if aL < 0 {
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bD = gS
bc:
	if bD == 0 {
		aN = c
		goto O
	}
	e = c
	D = bD
	H = i
	I = C
	J = j
	K = w
	goto f
ad:
	r = cG
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cI = base.B2i32(cH == 0)
	if cH == 0 {
		goto be
	}
	if j == 4 {
		goto q
	}
bf:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cL == cK {
		cQ = cI
		bv = cK
		goto bg
	}
	cM = cL
	cN = cI
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 19 < uint32(cO) {
		goto ae
	}
	cP = 1
	if cP<<(uint(cO)%32)&540704 == 0 {
		goto ae
	}
	cQ = cN
	bv = cP
bg:
	if cQ != 0 {
		goto bi
	}
	if j != 1 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(fx != 1)|bv != 0 {
		goto q
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	if fy&1 != 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if 0 < fz {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	y = r
	z = i
	A = 1
d:
	aA = y
	i = z
	bf = 1
	j = A
	goto W
ar:
	if aA != 0 {
		cG = aA
		goto ad
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if eS == 3 {
		R = w
		goto i
	}
	S = c
	goto l
s:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if eX == 0 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if eY != 0 {
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eZ == 4 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bh == 0 {
		aN = c
		goto O
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if e0 != 1 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(bh)+36))
	if co == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cp = 8719596
	if bi == cp {
		goto bj
	}
	if bi == 0 {
		goto bk
	}
	bj = bi
	bk = cp
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cq != e1 {
		goto bm
	}
	cr = 1
	if cq != 0 {
		bj = bj + cr
		bk = bk + cr
		goto bl
	}
	aB = 1
Q:
	if aB == 0 {
		goto bn
	}
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if e5 != 0 {
		goto R
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if cv != 0 {
		goto bp
	}
	ab = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ab
	if ab == 0 {
		goto br
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if ab != 0 {
		goto bs
	}
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if cy != 0 {
		goto bu
	}
bv:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if fb == 0 {
		goto bw
	}
bx:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bo != 0 {
		goto by
	}
af:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if cz == 0 {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bp != 0 {
		goto bz
	}
R:
	m.StepsLeft = b - 1
	fe = Fn5806(m, c)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+160))
	br = -1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aD == 0 {
		ac = br
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if base.B2i32(bq == 0)|base.B2i32(fg == 18) != 0 {
		ac = br
		goto w
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	if fh == 0 {
		ac = br
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn5710(m, bq, aD)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if bs < 0 {
		ac = bs
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bq)+40))
	if 0 < fj {
		goto bA
	}
	cA = bs
bB:
	ac = cA
w:
	if 0 <= ac {
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if cB != 0 {
		goto bC
	}
	ad = 115
bD:
	cC = 1
	cD = 2
	if base.B2i32(uint32(ad-cC) < uint32(cD))|base.B2i32(uint32(ad-115) < uint32(cD)) != 0 {
		cE = cC
		goto bE
	}
	cE = base.B2i32(uint32(ad-1500) < 100)
bE:
	if cE == 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn6068(m, fl, ad, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	S = c
	goto l
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if x == 0 {
		aN = c
		goto O
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	switch fn - 5 {
	case 0:
		goto a6
	default:
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	case 14:
		cF = 1
		goto ag
	case 15:
		goto bF
	}
bj:
	aB = 1
	goto Q
bk:
	aB = 0
	goto Q
bm:
	aB = 0
	goto Q
bn:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	cs = 8719628
	if bl == cs {
		goto bG
	}
	if bl == 0 {
		goto bH
	}
	bm = bl
	bn = cs
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if ct != e4 {
		goto bJ
	}
	cu = 1
	if ct != 0 {
		bm = bm + cu
		bn = bn + cu
		goto bI
	}
	aC = 1
S:
	if aC == 0 {
		goto j
	}
	goto bo
bG:
	aC = 1
	goto S
bH:
	aC = 0
	goto S
bJ:
	aC = 0
	goto S
bp:
	e7 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	T = m.T0[e7].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if T != 0 {
		goto bK
	}
	cx = 0
bL:
	ab = cx
	goto bq
bK:
	cw = 0
	base.MemoryFill(m, T+16, cw, int32(76))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cw
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	cx = T
	goto bL
br:
	m.StepsLeft = b - 1
	Fn5807(m, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto e
bs:
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = fa & -32769
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(cy)+68)) = 1
	goto bv
bw:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if fc == 0 {
		goto af
	}
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(bo)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = 2978
	goto af
bz:
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = fd
	*(*int32)(unsafe.Add(a, uint32(bp)+84)) = cz
	goto R
bA:
	cA = -1
	goto bB
bC:
	fk = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	ad = fk
	goto bD
ag:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fo + cF
	cG = x
	goto ad
bF:
	cF = -1
	goto ag
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	R = w
	goto i
h:
	goto bM
bN:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cY != 0 {
		r = cY
		goto bd
	}
	goto h
x:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fQ == 0 {
		ae = r
		goto ah
	}
	fR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fR != 1 {
		ae = r
		goto ah
	}
	m.StepsLeft = b - 1
	fS = Fn5809(m, c)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS < 0 {
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ae = fU
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if bx <= 0 {
		goto bO
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+58)))
	if fV&4 == 0 {
		by = 1
		goto ai
	}
	cW = bx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cW
	by = cW
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	if aG == 0 {
		goto aj
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	switch fW - 9 {
	case 0, 4:
		goto aj
	default:
	}
	if by != 0 {
		goto r
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if f8 != 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f9 != 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if aH == 0 {
		goto r
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+58)))
	if ga&2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5484(m, aH)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5810(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	gd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gd - 1
	y = ae
	z = i
	A = j
	goto d
bi:
	if j != 1 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(fO != 1)|bv != 0 {
		goto x
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	if fP&1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	y = r
	z = i
	A = 1
	goto d
q:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fB == 0 {
		v = r
		goto ak
	}
	fC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fC != 1 {
		v = r
		goto ak
	}
	m.StepsLeft = b - 1
	fD = Fn5809(m, c)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD < 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	v = fF
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if 0 < bw {
		goto bP
	}
	cT = bw
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	cU = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cU
	if cT != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if fI != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fJ != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(cU)+28))
	if U == 0 {
		y = v
		z = i
		A = j
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if fK == 14 {
		y = v
		z = i
		A = j
		goto d
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+58)))
	if fL&2 != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	m.StepsLeft = b - 1
	Fn5484(m, U)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5810(m, c, U)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if U != i {
		goto bR
	}
	cV = 0
bS:
	y = v
	z = cV
	A = j
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cR
	fA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fA + cR
	y = r
	z = i
	A = j
	goto d
y:
	if j == 4 {
		goto x
	}
	goto bf
bT:
	cM = aF
	cN = 1
	goto bh
be:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if fp != C {
		goto y
	}
	if j == 4 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aF == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bt == 5 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if fq == 3 {
		goto bU
	}
bV:
	if base.B2i32(int32(1)<<(uint(bt)%32)&25088 == 0)|base.B2i32(14 < uint32(bt)) != 0 {
		goto bT
	}
z:
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	cJ = 0
	if base.B2i32(bu == cJ)|base.B2i32(bu == r) == cJ {
		goto bW
	}
bX:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)+172))
	if ft == -1 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aE)+212))
	if 1 < fu {
		goto y
	}
	m.StepsLeft = b - 1
	fv = Fn5805(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if 0 <= fv {
		goto bN
	}
	S = c
	goto l
bU:
	fr = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if fr == 0 {
		goto z
	}
	goto bV
bW:
	fs = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bu != fs {
		goto y
	}
	goto bX
bP:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+58)))
	if fG&4 != 0 {
		cS = bw - 1
		*(*int32)(unsafe.Add(a, uint32(c)+180)) = cS
		cT = cS
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	fH = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fH
	y = v
	z = i
	A = j
	goto d
bR:
	cV = i
	goto bS
bO:
	by = bx
	goto ai
aj:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if fX == 3 {
		goto bY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	fZ = Fn6166(m, fY, 9076928, 0, 1)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	if fZ != 0 {
		S = c
		goto l
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cX
	if i == cX {
		goto h
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if f1 != 0 {
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if f2 != 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f3 != 0 {
		goto h
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f4 == 14 {
		goto h
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+58)))
	if f5&2 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5484(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5810(m, c, i)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto h
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bz == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if gf != 17 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if gg == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	m.StepsLeft = b - 1
	gh = Fn5811(m, c, x)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if gh < 0 {
		ew = c
		ex = c0
		ey = i
		ez = C
		eA = j
		eB = w
		goto Z
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1
	bD = c1
	goto bc
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = V
	aL = 0
	goto P
A:
	goto bZ
u:
	if W == 0 {
		goto A
	}
	if W != V {
		B = W
		goto a8
	}
	goto A
b0:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	W = gR
	goto u
v:
	bC = B
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	if db != 0 {
		W = db
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dc == 1 {
		goto b2
	}
	dd = dc
b3:
	if dd != 17 {
		P = G
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if de == 0 {
		P = G
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if gN != G {
		P = G
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aK <= 0 {
		goto b4
	}
	df = 1
	dg = aK - df
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aK != df {
		goto b5
	}
	di = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = di
	dj = dh + dg<<2
	gP = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	P = gP
B:
	if P != V {
		bC = P
		goto b1
	}
	W = P
	goto u
T:
	if B == V {
		goto A
	}
	goto v
ba:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if aI == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	c2 = Fn24553(m, aI)
	a = m.M
	b = m.StepsLeft
	c3 = 0
	if c3 < c2 {
		goto b8
	}
	c4 = c3
b9:
	c5 = c4
ca:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c6 == 1 {
		goto cb
	}
	c8 = c6
cc:
	if c8 != 2 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if c9 == 0 {
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if gz != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	gA = Fn5768(m, c9, aI)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 1 {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gC + 1
	goto g
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	m.StepsLeft = b - 1
	gs = Fn5812(m, c)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if 0 <= gs {
		goto g
	}
	aL = -1
	goto P
bb:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bA == 0 {
		goto T
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if gn != 17 {
		goto T
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if gp == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	gq = Fn5811(m, c, B)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if 0 <= gq {
		goto b0
	}
	if B != V {
		goto v
	}
	goto A
b7:
	c5 = 0
	goto ca
b8:
	c4 = c2
	goto b9
cb:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bB == 0 {
		goto g
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bB)+104))
	if gu != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	gv = Fn5421(m, bB+108, aI, c5)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(c7)+100))
	*(*int32)(unsafe.Add(a, uint32(c7)+100)) = gv & gx
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = gy
	goto cc
b2:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if gG != 0 {
		goto U
	}
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if aJ == 0 {
		goto U
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+58)))
	if gH&2 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5484(m, aJ)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5810(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto cd
U:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	m.StepsLeft = b - 1
	gK = Fn5809(m, c)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK < 0 {
		aL = -1
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dd = gM
	goto b3
b4:
	P = 0
	goto B
b5:
	gO = *(*int32)(unsafe.Add(a, uint32(dh+aK<<2-8)))
	di = gO
	goto b6
a4:
	dm = 1
	dn = aM - dm
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if aM != dm {
		goto ce
	}
	dp = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = dp
	dq = do + dn<<2
	gW = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	bE = gW
	goto a5
ce:
	gV = *(*int32)(unsafe.Add(a, uint32(do+aM<<2-8)))
	dp = gV
	goto cf
aX:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	switch gZ - 2 {
	case 0, 2:
		s = e
		X = af
		goto m
	default:
	}
	m.StepsLeft = b - 1
	g0 = Fn5812(m, e)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if 0 <= g0 {
		s = e
		X = af
		goto m
	}
	R = -1
	goto i
aY:
	dv = 0
	goto a1
aZ:
	du = ds
	goto a0
a2:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bF == 0 {
		goto o
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)+104))
	if g2 != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	g3 = Fn5421(m, bF+108, aO, dv)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(dx)+100))
	*(*int32)(unsafe.Add(a, uint32(dx)+100)) = g3 & g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dy = g6
	goto a3
t:
	b6 = a9
	goto ac
cg:
	a9 = 0
	goto t
al:
	er = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if er != 0 {
		Y = er
		goto aI
	}
	goto cg
ch:
	h0 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto al
b:
	if f == 0 {
		goto al
	}
	if h <= 0 {
		goto ch
	}
	en = h - 1
	eo = f + en<<3
	hW = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ep < hX {
		g = hW
		l = ep
		h = en
		goto aa
	}
	eq = f
	goto aR
aQ:
	hU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hU != 1 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
aP:
	hR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hR != 1 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if ej == 0 {
		goto ci
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if a6 == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a7 == 0 {
		goto b
	}
	if a7 == a6 {
		goto cj
	}
	if a7 == 0 {
		goto ck
	}
	if a6 == 0 {
		goto cl
	}
	b4 = a7
	b5 = a6
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if ek != hT {
		goto cn
	}
	el = 1
	if ek != 0 {
		b4 = b4 + el
		b5 = b5 + el
		goto cm
	}
	av = 1
C:
	if av != 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	goto b
aO:
	hD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hD != 0 {
		ar = u
		E = l
		goto am
	}
	d4 = 1
	d5 = l + d4
	bX = dG + d5*12
	hE = *(*int32)(unsafe.Add(a, uint32(bX)))
	switch hE - d4 {
	case 0:
		a8 = f
		goto ab
	case 1:
		goto co
	default:
		goto b
	}
aN:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if int32(1)<<(uint(dX)%32)&270848 != 0 {
		goto cp
	}
	dY = 0
cq:
	if dY != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if Q == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ao == 0 {
		k = f
		n = Q
		o = d
		p = l
		q = h
		goto c
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if hy != hz {
		goto b
	}
	if ao == aX {
		goto cr
	}
	if ao == 0 {
		goto cs
	}
	if aX == 0 {
		goto ct
	}
	bT = ao
	bU = aX
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dZ != hA {
		goto cv
	}
	d0 = 1
	if dZ != 0 {
		bT = bT + d0
		bU = bU + d0
		goto cu
	}
	ap = 1
D:
	if ap == 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if d1 == 0 {
		goto cw
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if aY == 0 {
		k = f
		n = Q
		o = d
		p = l
		q = h
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aZ == 0 {
		goto b
	}
	if aZ == aY {
		goto cx
	}
	if aZ == 0 {
		goto cy
	}
	if aY == 0 {
		goto cz
	}
	bV = aZ
	bW = aY
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if d2 != hC {
		goto cB
	}
	d3 = 1
	if d2 != 0 {
		bV = bV + d3
		bW = bW + d3
		goto cA
	}
	aq = 1
E:
	if aq == 0 {
		goto b
	}
	k = f
	n = Q
	o = d
	p = l
	q = h
	goto c
aM:
	ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ht != 2 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ak != 0 {
		goto cC
	}
cD:
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if dU == 0 {
		goto cE
	}
	if am == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if am == bQ {
		goto cF
	}
	if am == 0 {
		goto cG
	}
	if bQ == 0 {
		goto cH
	}
	bR = am
	bS = bQ
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dV != hx {
		goto cJ
	}
	dW = 1
	if dV != 0 {
		bR = bR + dW
		bS = bS + dW
		goto cI
	}
	an = 1
F:
	if an == 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
aL:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(13 < uint32(dN))|base.B2i32(int32(1)<<(uint(dN)%32)&8706 == 0) != 0 {
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ho == 0 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dO == 0 {
		goto b
	}
	aT = dO
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if hp != 1 {
		goto an
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if hq != hr {
		goto an
	}
	if aU == aV {
		goto cL
	}
	if aU == 0 {
		goto cM
	}
	if aV == 0 {
		goto cN
	}
	bM = aU
	bN = aV
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dP != hs {
		goto cP
	}
	dQ = 1
	if dP != 0 {
		bM = bM + dQ
		bN = bN + dQ
		goto cO
	}
	aj = 1
G:
	if aj != 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
an:
	dR = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if dR != 0 {
		aT = dR
		goto cK
	}
	goto b
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hi != 1 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ag == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if hj != hk {
		goto b
	}
	if ag == aQ {
		goto cQ
	}
	if ag == 0 {
		goto cR
	}
	if aQ == 0 {
		goto cS
	}
	bI = ag
	bJ = aQ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dI != hl {
		goto cU
	}
	dJ = 1
	if dI != 0 {
		bI = bI + dJ
		bJ = bJ + dJ
		goto cT
	}
	ah = 1
H:
	if ah == 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if dK == 0 {
		goto cV
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if aR == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aS == 0 {
		goto b
	}
	if aS == aR {
		goto cW
	}
	if aS == 0 {
		goto cX
	}
	if aR == 0 {
		goto cY
	}
	bK = aS
	bL = aR
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dL != hn {
		goto c0
	}
	dM = 1
	if dL != 0 {
		bK = bK + dM
		bL = bL + dM
		goto cZ
	}
	ai = 1
I:
	if ai == 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
aJ:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hg == 18 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	switch hh - 9 {
	case 0, 4:
		k = f
		n = dH
		o = d
		p = l
		q = h
		goto c
	default:
		goto b
	}
cQ:
	ah = 1
	goto H
cR:
	ah = 0
	goto H
cS:
	ah = 0
	goto H
cU:
	ah = 0
	goto H
cV:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm != 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
cW:
	ai = 1
	goto I
cX:
	ai = 0
	goto I
cY:
	ai = 0
	goto I
c0:
	ai = 0
	goto I
cL:
	aj = 1
	goto G
cM:
	aj = 0
	goto G
cN:
	aj = 0
	goto G
cP:
	aj = 0
	goto G
cC:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hu != hv {
		goto b
	}
	if ak == aW {
		goto c1
	}
	if ak == 0 {
		goto c2
	}
	if aW == 0 {
		goto c3
	}
	bO = ak
	bP = aW
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if dS != hw {
		goto c5
	}
	dT = 1
	if dS != 0 {
		bO = bO + dT
		bP = bP + dT
		goto c4
	}
	al = 1
J:
	if al == 0 {
		goto b
	}
	goto cD
c1:
	al = 1
	goto J
c2:
	al = 0
	goto J
c3:
	al = 0
	goto J
c5:
	al = 0
	goto J
cE:
	if am != 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
cF:
	an = 1
	goto F
cG:
	an = 0
	goto F
cH:
	an = 0
	goto F
cJ:
	an = 0
	goto F
cp:
	dY = base.B2i32(uint32(dX) <= 18)
	goto cq
cr:
	ap = 1
	goto D
cs:
	ap = 0
	goto D
ct:
	ap = 0
	goto D
cv:
	ap = 0
	goto D
cw:
	hB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hB != 0 {
		goto b
	}
	k = f
	n = Q
	o = d
	p = l
	q = h
	goto c
cx:
	aq = 1
	goto E
cy:
	aq = 0
	goto E
cz:
	aq = 0
	goto E
cB:
	aq = 0
	goto E
am:
	if g == 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if int32(1)<<(uint(d6)%32)&270848 != 0 {
		goto c6
	}
	d7 = 0
c7:
	if d7 != 0 {
		goto b
	}
	L = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if t == 0 {
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hG != 1 {
		L = t
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if hH != hI {
		L = t
		goto k
	}
	if a0 == a1 {
		goto c8
	}
	if a0 == 0 {
		goto c9
	}
	if a1 == 0 {
		goto da
	}
	bY = a0
	bZ = a1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if d8 != hJ {
		goto dc
	}
	d9 = 1
	if d8 != 0 {
		bY = bY + d9
		bZ = bZ + d9
		goto db
	}
	as = 1
K:
	if as == 0 {
		L = t
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if ea == 0 {
		goto dd
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if a2 == 0 {
		L = t
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if a3 == 0 {
		L = t
		goto k
	}
	if a3 == a2 {
		goto de
	}
	if a3 == 0 {
		goto df
	}
	if a2 == 0 {
		goto dg
	}
	b0 = a3
	b1 = a2
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if eb != hL {
		goto di
	}
	ec = 1
	if eb != 0 {
		b0 = b0 + ec
		b1 = b1 + ec
		goto dh
	}
	at = 1
L:
	if at == 0 {
		L = t
		goto k
	}
dj:
	hM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if hM == 6 {
		goto dk
	}
	ef = E - 1
	if h < d {
		goto dl
	}
	if d <= 0 {
		goto dm
	}
	if 268435455 < uint32(d) {
		k = f
		n = t
		o = d
		p = E
		q = h
		goto c
	}
	eg = 1
	b3 = int32(uint32(d+eg)>>(uint(eg)%32)) + d
dn:
	hP = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	eh = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, f, b3<<3)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if eh == 0 {
		k = f
		n = t
		o = d
		p = E
		q = h
		goto c
	}
	a4 = b3
	au = eh
	a5 = ef
V:
	ei = au + h<<3
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ei))) = a5
	k = au
	n = t
	o = a4
	p = E
	q = h + 1
	goto c
co:
	hF = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if hF != 0 {
		ar = bX
		E = d5
		goto am
	}
	b6 = -1
	goto ac
c6:
	d7 = base.B2i32(uint32(d6) <= 18)
	goto c7
c8:
	as = 1
	goto K
c9:
	as = 0
	goto K
da:
	as = 0
	goto K
dc:
	as = 0
	goto K
dd:
	hK = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if hK != 0 {
		L = t
		goto k
	}
	goto dj
de:
	at = 1
	goto L
df:
	at = 0
	goto L
dg:
	at = 0
	goto L
di:
	at = 0
	goto L
dk:
	if h < d {
		goto do
	}
	if d <= 0 {
		goto dp
	}
	if 268435455 < uint32(d) {
		k = f
		n = t
		o = d
		p = E
		q = h
		goto c
	}
	ed = 1
	b2 = int32(uint32(d+ed)>>(uint(ed)%32)) + d
dq:
	hN = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ee = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, f, b2<<3)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if ee != 0 {
		a4 = b2
		au = ee
		a5 = E
		goto V
	}
	k = f
	n = t
	o = d
	p = E
	q = h
	goto c
do:
	a4 = d
	au = f
	a5 = E
	goto V
dp:
	b2 = 4
	goto dq
dl:
	a4 = d
	au = f
	a5 = ef
	goto V
dm:
	b3 = 4
	goto dn
ci:
	hS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hS != 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
cj:
	av = 1
	goto C
ck:
	av = 0
	goto C
cl:
	av = 0
	goto C
cn:
	av = 0
	goto C
aS:
	es = dB + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if es < h2 {
		bH = bH + 4
		dB = es
		goto aH
	}
	goto n
aU:
	ax = et
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if h7 == 1 {
		goto ds
	}
dt:
	eu = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if eu != 0 {
		ax = eu
		goto dr
	}
	goto n
ds:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+58)))
	h9 = h8 | 2
	*(*uint16)(unsafe.Add(a, uint32(ax)+58)) = uint16(h9)
	goto dt
aV:
	ic = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	ev = base.B2i32(ic == 0)
	goto aW
}
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var u, g3, k, aC, cq, cr, cs, br, g4, x, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, b, ct, ht, hu, cu, b6, ax, hv, cv, ay, cw, b7, cx, cy int32
	var cz, cA, cB, cC, cD, hw, hx, cE, az, b8, cF, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, c, hJ, hK, cG, b9, aA, hL, cH, aB, cI int32
	var ca, cJ, cK, cL, cM, cN, cO, j, v, hM, cb, cP, U, cQ, aD, V int32
	var hN, cR, cS, cc, cT, cU, cV, cW, cd, cX, cY, cZ, hO, c0, c1, w int32
	var hP, hQ, hR, hS int32
	var hT, hU, hV, hW, aE, y, hX, hY, S, ce, c2, n, c3, f, aF, hZ int64
	var aG, p, aH, z, h0, au, h1, aI, aJ, A, h2, h3, aK, B, h4, bM int64
	var aL, C, h5, h6, bs, aM, D, c4, c5, r, h7, h8, c6, c7, c8, c9 int64
	var da, db, h9, ia, bt, dc, dd, de, df, aN, ib, ic, dg, dh, di, dj int64
	var aO, dk, dl, dm, dn, id, ie, do, dp, dq, dr, aP, aQ, ds, dt, du int64
	var dv, ig, ih, ii, dw, dx, aR, dy, dz, dA, dB, dC, dD, aS, ij, ik int64
	var il, dE, dF, dG, dH, im, in, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, cf, aT, bN, io, bu, dX, ip, iq, dY, cg int64
	var ir, bO, is, dZ, d0, it, bv, d1, iu, iv, d2, d3, iw, bw, ix, d4 int64
	var iy, d5, iz, bP, iA, iB, bx, iC, iD, iE, bQ, iF, iG, bR, iH, iI int64
	var by, iJ, iK, iL, bS, iM, iN, d6, ch, iO, iP, iQ, iR, aU, E, iS int64
	var iT, T, ci, d7, o, d8, g, aV, iU, aW, q, aX, F, iV, av, iW int64
	var aY, aZ, G, iX, iY, a0, H, iZ, bT, a1, I, i0, i1, bz, a2, J int64
	var d9, ea, s, i2, i3, eb, ec, ed, ee, ef, eg, i4, i5, bA, eh, ei int64
	var ej, ek, a3, i6, i7, el, em, en, eo, a4, ep, eq, er, es, i8, i9 int64
	var et, eu, ev, ew, a5, a6, ex, ey, ez, eA, ja, jb, jc, eB, eC, a7 int64
	var eD, eE, eF, eG, eH, eI, a8, jd, je, jf, eJ, eK, eL, eM, jg, jh int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, cj int64
	var a9, bU, ji, bB, e2, jj, jk, e3, ck, jl, bV, jm, e4, e5, jn, bC int64
	var e6, jo, jp, e7, e8, jq, bD, jr, e9, js, fa, jt, bW, ju, jv, bE int64
	var jw, jx, jy, bX, jz, jA, bY, jB, jC, bF, jD, jE, jF, bZ, jG, jH int64
	var fb, cl, jI, jJ, jK, jL, jM, jN, t, ba, W, X, jO, K, jP, aw int64
	var l, Y, Z, jQ, jR, aa, ab, jS, jT, ac, ad, jU, jV, bb, ae, jW int64
	var jX, af, fc, h, fd, d, fe, ff, fg, fh, fi, bc, L, fj, fk, bd int64
	var N, i, be, O, ag, ah, jY, jZ, bG, ai, j0, j1, aj, fl, fm, fn int64
	var fo, bf, P, j2, j3, ak, al, j4, bg, am, an, j5, j6, ao, j7, ap int64
	var aq, j8, j9, ar, ka, kb, as, at, kc, kd, fp, fq, fr, fs, ke, kf int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, bh, Q, fD, fE, fF, fG int64
	var fH, fI, bi, kg, kh, fJ, bj, R, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, bk, bl, ki, kj, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, bm, bn, gf, gg, gh int64
	var gi, gj, gk, bo, kk, kl, km, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, bp, kn, ko, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, cm, bq, b0, kp, bH int64
	var gT, kq, kr, gU, cn, ks, b1, co, kt, gV, gW, ku, bI, gX, kv, kw int64
	var gY, gZ, kx, bJ, ky, g0, kz, g1, kA, b2, kB, kC, bK, kD, kE, kF int64
	var b3, kG, kH, b4, kI, kJ, bL, kK, kL, kM, b5, kN, kO, g2, cp, kP int64
	var kQ, kR, kS int64
	u = 0
	g3 = m.G0
	k = g3 - 368
	m.G0 = k
	if l8 != 0 {
		goto d
	}
	aC = u
e:
	if aC != 0 {
		goto f
	}
	cq = 1
g:
	cr = 0
	if aC != 0 {
		goto h
	}
	cs = l7
i:
	m.StepsLeft = e - 1
	br = Fn8467(m, l10, 8957700, 0)
	a = m.M
	e = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m.StepsLeft = e - 1
	x = Fn8449(m)
	a = m.M
	e = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if base.B2i32(cq == cr)|cs|(base.B2i32(br == 0)|base.B2i32(x == 0)) != 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	g6 = Fn8456(m, x, br, 0)
	a = m.M
	e = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	g8 = Fn8457(m, x, l4, 32)
	a = m.M
	e = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	ha = Fn8459(m, x, k+304, k+12)
	a = m.M
	e = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha == 0 {
		w = u
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+304)))
	hd = hc & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+304)) = uint8(hd)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(k)+335)))
	hf = he&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(k)+335)) = uint8(hf)
	hg = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(k)+112)) = uint8(hg)
	hT = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(k)+104)) = hT
	hU = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(k)+96)) = hU
	hV = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = hV
	hW = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = hW
	m.StepsLeft = e - 1
	hh = Fn8456(m, x, br, 0)
	a = m.M
	e = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh == 0 {
		w = u
		goto b
	}
	if l5 == 0 {
		goto c
	}
	if 255 < uint32(aC) {
		w = u
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+241)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(k)+240)) = uint8(base.B2i32(l6 != 0))
	m.StepsLeft = e - 1
	hj = Fn8457(m, x, k+80, 32)
	a = m.M
	e = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if hj == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	hl = Fn8457(m, x, k+240, 2)
	a = m.M
	e = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if hl == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	hn = Fn8457(m, x, l8, aC)
	a = m.M
	e = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if hn != 0 {
		goto c
	}
	w = u
b:
	m.StepsLeft = e - 1
	Fn6422(m, k+240, 64)
	a = m.M
	e = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	m.StepsLeft = e - 1
	Fn6422(m, k+304, 64)
	a = m.M
	e = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m.StepsLeft = e - 1
	Fn8445(m, br)
	a = m.M
	e = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	m.StepsLeft = e - 1
	Fn8450(m, x)
	a = m.M
	e = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	m.G0 = k + 368
	m.StepsLeft = e
	return w
d:
	aC = l9
	goto e
f:
	cq = l5
	goto g
h:
	cs = cr
	goto i
a:
	m.StepsLeft = e
	return 0
c:
	m.StepsLeft = e - 1
	hp = Fn8457(m, x, k+336, 32)
	a = m.M
	e = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if hp == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	hr = Fn8457(m, x, l1, l2)
	a = m.M
	e = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr == 0 {
		w = u
		goto b
	}
	b = k + 240
	ct = k + 12
	m.StepsLeft = e - 1
	ht = Fn8459(m, x, b, ct)
	a = m.M
	e = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht == 0 {
		w = u
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b6 = 5
	ax = 2097151
	hv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = base.I64_extend_i32_u(int32(uint32(hv) >> 3))
	y = -683901
	hX = int64(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	S = 16
	ce = 2031616
	c2 = aE*y + (hX | hY<<(uint(S)%64)&ce)
	n = -1048576
	c3 = c2 - n
	f = 21
	aF = base.I64_extend_i32_u(int32(uint32(cu)>>(uint(b6)%32))&ax) + c3>>(uint(f)%64)
	hZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+49)))
	aG = 7
	p = 2097151
	aH = int64(uint64(hZ)>>(uint(aG)%64)) & p
	z = -997805
	cv = *(*int32)(unsafe.Add(a, uint32(b)+23))
	ay = 24
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	au = 8
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	aI = 2
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b7 = 4
	aJ = base.I64_extend_i32_u(int32(uint32(cw)>>(uint(b7)%32)) & ax)
	A = 654183
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	aK = int64(uint64(base.I64_extend_i32_u(int32(uint32(cu)>>(uint(ay)%32)))|h2<<(uint(au)%64)|h3<<(uint(S)%64))>>(uint(aI)%64)) & p
	B = 136657
	h4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+57)))
	bM = 6
	aL = int64(uint64(h4)>>(uint(bM)%64)) & p
	C = 666643
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	bs = 1
	aM = int64(uint64(base.I64_extend_i32_u(int32(uint32(cw)>>(uint(ay)%32)))|h5<<(uint(au)%64)|h6<<(uint(S)%64))>>(uint(bs)%64)) & p
	D = 470296
	c4 = aH*z + int64(uint64(base.I64_extend_i32_u(int32(uint32(cv)>>(uint(ay)%32)))|h0<<(uint(au)%64)|h1<<(uint(S)%64))>>(uint(aI)%64))&p + aJ*A + aK*B + aL*C + aM*D
	c5 = c4 - n
	r = -2097152
	h7 = int64(*(*uint16)(unsafe.Add(a, uint32(b)+21)))
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	c6 = aH*D + (h7 | h8<<(uint(S)%64)&ce) + aJ*C + aK*A
	c7 = c6 - n
	c8 = base.I64_extend_i32_u(int32(uint32(cv)>>(uint(b6)%32))&ax) + aH*A + aJ*D + aK*z + aM*C + int64(uint64(c7)>>(uint(f)%64))
	c9 = c8 - n
	da = aF*y + c4 - c5&r + c9>>(uint(f)%64)
	db = da - n
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	bt = 3
	cy = 6
	dc = base.I64_extend_i32_u(int32(uint32(cx)>>(uint(cy)%32))&ax) + aE*z + aL*B + aM*y
	dd = dc - n
	de = aE*B + int64(uint64(base.I64_extend_i32_u(int32(uint32(cx)>>(uint(ay)%32)))|h9<<(uint(au)%64)|ia<<(uint(S)%64))>>(uint(bt)%64)) + aL*y + dd>>(uint(f)%64)
	df = de - n
	aN = c2 - c3&r + df>>(uint(f)%64)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+15))
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	ic = int64(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dg = base.I64_extend_i32_u(int32(uint32(cz)>>(uint(cy)%32))&ax) + aK*C
	dh = dg - n
	di = aH*C + int64(uint64(base.I64_extend_i32_u(int32(uint32(cz)>>(uint(ay)%32)))|ib<<(uint(au)%64)|ic<<(uint(S)%64))>>(uint(bt)%64)) + aK*D + int64(uint64(dh)>>(uint(f)%64))
	dj = di - n
	aO = de - df&r
	dk = c6 - c7&17592183947264 + int64(uint64(dj)>>(uint(f)%64)) + aF*z + aN*B + aO*y
	dl = dk - n
	dm = c8 + aF*B - c9&r + aN*y + dl>>(uint(f)%64)
	dn = dm - n
	cA = *(*int32)(unsafe.Add(a, uint32(b)+31))
	id = int64(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	do = base.I64_extend_i32_u(int32(uint32(cA)>>(uint(b7)%32))&ax) + aH*y + aJ*B + aE*D + aL*A + aM*z
	dp = do - n
	dq = aJ*y + int64(uint64(base.I64_extend_i32_u(int32(uint32(cA)>>(uint(ay)%32)))|id<<(uint(au)%64)|ie<<(uint(S)%64))>>(uint(bs)%64))&p + aE*A + aL*z + aM*B + dp>>(uint(f)%64)
	dr = dq - n
	aP = dc - dd&r + dr>>(uint(f)%64)
	aQ = dq - dr&r
	ds = dg - dh&8796090925056 + aF*D + aN*A + aO*z + aP*B + aQ*y
	dt = ds - n
	du = di - dj&9223372036852678656 + aF*A + aN*z + aO*B + aP*y + dt>>(uint(f)%64)
	dv = du - n
	cB = *(*int32)(unsafe.Add(a, uint32(b)+10))
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dw = aH*B + int64(uint64(ii)>>(uint(aG)%64))&p + aJ*z + aK*y + aE*C + aL*D + aM*A + c5>>(uint(f)%64)
	dx = dw - n
	aR = do - dp&r + dx>>(uint(f)%64)
	dy = base.I64_extend_i32_u(int32(uint32(cB)>>(uint(b7)%32))&ax) + aN*C + aO*D + aP*A + aQ*z + aR*B
	dz = dy - n
	dA = aF*C + int64(uint64(base.I64_extend_i32_u(int32(uint32(cB)>>(uint(ay)%32)))|ig<<(uint(au)%64)|ih<<(uint(S)%64))>>(uint(bs)%64))&p + aN*D + aO*A + aP*z + aQ*B + aR*y + dz>>(uint(f)%64)
	dB = dA - n
	dC = dw - dx&r + db>>(uint(f)%64)
	dD = dC - n
	aS = dD >> (uint(f) % 64)
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(b)+7)))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+2))
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	il = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dE = aP*C + int64(uint64(base.I64_extend_i32_u(int32(uint32(cC)>>(uint(ay)%32)))|ik<<(uint(au)%64)|il<<(uint(S)%64))>>(uint(aI)%64))&p + aQ*D + aR*A
	dF = dE - n
	dG = aO*C + int64(uint64(ij)>>(uint(aG)%64))&p + aP*D + aQ*A + aR*z + dF>>(uint(f)%64)
	dH = dG - n
	im = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	in = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dI = aR*C + (im | in<<(uint(S)%64)&ce)
	dJ = dI - n
	dK = base.I64_extend_i32_u(int32(uint32(cC)>>(uint(b6)%32))&ax) + aQ*C + aR*D + dJ>>(uint(f)%64)
	dL = dK - n
	dM = dI - dJ&r + aS*C
	dN = aS*D + dK - dL&r + dM>>(uint(f)%64)
	dO = aS*A + dE - dF&r + dL>>(uint(f)%64) + dN>>(uint(f)%64)
	dP = dG + aS*z - dH&r + dO>>(uint(f)%64)
	dQ = aS*B + dy - dz&r + dH>>(uint(f)%64) + dP>>(uint(f)%64)
	dR = dA + aS*y - dB&r + dQ>>(uint(f)%64)
	dS = ds - dt&r + dB>>(uint(f)%64) + dR>>(uint(f)%64)
	dT = du - dv&r + dS>>(uint(f)%64)
	dU = dk - dl&r + dv>>(uint(f)%64) + dT>>(uint(f)%64)
	dV = dm - dn&r + dU>>(uint(f)%64)
	dW = da - db&r + dn>>(uint(f)%64) + dV>>(uint(f)%64)
	cf = dW>>(uint(f)%64) + (dC - dD&r)
	aT = cf >> (uint(f) % 64)
	bN = aT*C + dM&p
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bN)
	io = int64(uint64(bN) >> (uint(au) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(io)
	bu = aT*D + dN&p + bN>>(uint(f)%64)
	dX = 11
	ip = int64(uint64(bu) >> (uint(dX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ip)
	iq = int64(uint64(bu) >> (uint(bt) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(iq)
	dY = 31
	cg = 5
	ir = int64(uint64(bN)>>(uint(S)%64))&dY | bu<<(uint(cg)%64)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ir)
	bO = aT*A + dO&p + bu>>(uint(f)%64)
	is = int64(uint64(bO) >> (uint(bM) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(is)
	dZ = 1572864
	d0 = 19
	it = bO<<(uint(aI)%64) | int64(uint64(bu&dZ)>>(uint(d0)%64))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(it)
	bv = aT*z + dP&p + bO>>(uint(f)%64)
	d1 = 9
	iu = int64(uint64(bv) >> (uint(d1) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(iu)
	iv = int64(uint64(bv) >> (uint(bs) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(iv)
	d2 = 2080768
	d3 = 14
	iw = bv<<(uint(aG)%64) | int64(uint64(bO&d2)>>(uint(d3)%64))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(iw)
	bw = aT*B + dQ&p + bv>>(uint(f)%64)
	ix = int64(uint64(bw) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ix)
	d4 = 4
	iy = int64(uint64(bw) >> (uint(d4) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(iy)
	d5 = 17
	iz = bw<<(uint(d4)%64) | int64(uint64(bv&1966080)>>(uint(d5)%64))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(iz)
	bP = aT*y + dR&p + bw>>(uint(f)%64)
	iA = int64(uint64(bP) >> (uint(aG) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(iA)
	iB = bP<<(uint(bs)%64) | int64(uint64(bw&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(iB)
	bx = dS&p + bP>>(uint(f)%64)
	iC = int64(uint64(bx) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(iC)
	iD = int64(uint64(bx) >> (uint(aI) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(iD)
	iE = bx<<(uint(bM)%64) | int64(uint64(bP&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(iE)
	bQ = dT&p + bx>>(uint(f)%64)
	iF = int64(uint64(bQ) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(iF)
	iG = int64(uint64(bQ) >> (uint(cg) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(iG)
	bR = dU&p + bQ>>(uint(f)%64)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bR)
	iH = bQ<<(uint(bt)%64) | int64(uint64(bx&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(iH)
	iI = int64(uint64(bR) >> (uint(au) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(iI)
	by = dV&p + bR>>(uint(f)%64)
	iJ = int64(uint64(by) >> (uint(dX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(iJ)
	iK = int64(uint64(by) >> (uint(bt) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iK)
	iL = int64(uint64(bR)>>(uint(S)%64))&dY | by<<(uint(cg)%64)
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(iL)
	bS = dW&p + by>>(uint(f)%64)
	iM = int64(uint64(bS) >> (uint(bM) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(iM)
	iN = bS<<(uint(aI)%64) | int64(uint64(by&dZ)>>(uint(d0)%64))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(iN)
	d6 = bS >> (uint(f) % 64)
	ch = d6 + cf&p
	iO = int64(uint64(ch) >> (uint(d5) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(iO)
	iP = int64(uint64(ch) >> (uint(d1) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(iP)
	iQ = ch<<(uint(aG)%64) | int64(uint64(bS&d2)>>(uint(d3)%64))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(iQ)
	iR = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(d6)+base.I32_wrap_i64(cf)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(iR)
	cD = k + 80
	m.StepsLeft = e - 1
	Fn7327(m, cD, b)
	a = m.M
	e = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = m.G0
	cE = 176
	az = hx - cE
	m.G0 = az
	b8 = az + 96
	m.StepsLeft = e - 1
	Fn7334(m, b8, k+160)
	a = m.M
	e = m.StepsLeft
	cF = az + 48
	m.StepsLeft = e - 1
	Fn7332(m, cF, cD, b8)
	a = m.M
	e = m.StepsLeft
	m.StepsLeft = e - 1
	Fn7332(m, az, k+120, b8)
	a = m.M
	e = m.StepsLeft
	m.StepsLeft = e - 1
	Fn7335(m, l0, az)
	a = m.M
	e = m.StepsLeft
	m.StepsLeft = e - 1
	Fn7335(m, az+144, cF)
	a = m.M
	e = m.StepsLeft
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(az)+144)))
	hA = hy ^ hz<<7
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(hA)
	m.G0 = az + cE
	m.StepsLeft = e - 1
	hB = Fn7329(m, x, br, l5, l6, l8, aC)
	a = m.M
	e = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if hB == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	hD = Fn8457(m, x, l0, 32)
	a = m.M
	e = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	hF = Fn8457(m, x, l3, 32)
	a = m.M
	e = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF == 0 {
		w = u
		goto b
	}
	m.StepsLeft = e - 1
	hH = Fn8457(m, x, l1, l2)
	a = m.M
	e = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH == 0 {
		w = u
		goto b
	}
	c = k + 16
	m.StepsLeft = e - 1
	hJ = Fn8459(m, x, c, ct)
	a = m.M
	e = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ == 0 {
		w = u
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b9 = 5
	aA = 2097151
	hL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = base.I64_extend_i32_u(int32(uint32(hL) >> 3))
	E = -683901
	iS = int64(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	T = 16
	ci = 2031616
	d7 = aU*E + (iS | iT<<(uint(T)%64)&ci)
	o = -1048576
	d8 = d7 - o
	g = 21
	aV = base.I64_extend_i32_u(int32(uint32(cG)>>(uint(b9)%32))&aA) + d8>>(uint(g)%64)
	iU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+49)))
	aW = 7
	q = 2097151
	aX = int64(uint64(iU)>>(uint(aW)%64)) & q
	F = -997805
	cH = *(*int32)(unsafe.Add(a, uint32(c)+23))
	aB = 24
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	av = 8
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aY = 2
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ca = 4
	aZ = base.I64_extend_i32_u(int32(uint32(cI)>>(uint(ca)%32)) & aA)
	G = 654183
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	a0 = int64(uint64(base.I64_extend_i32_u(int32(uint32(cG)>>(uint(aB)%32)))|iX<<(uint(av)%64)|iY<<(uint(T)%64))>>(uint(aY)%64)) & q
	H = 136657
	iZ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+57)))
	bT = 6
	a1 = int64(uint64(iZ)>>(uint(bT)%64)) & q
	I = 666643
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	bz = 1
	a2 = int64(uint64(base.I64_extend_i32_u(int32(uint32(cI)>>(uint(aB)%32)))|i0<<(uint(av)%64)|i1<<(uint(T)%64))>>(uint(bz)%64)) & q
	J = 470296
	d9 = aX*F + int64(uint64(base.I64_extend_i32_u(int32(uint32(cH)>>(uint(aB)%32)))|iV<<(uint(av)%64)|iW<<(uint(T)%64))>>(uint(aY)%64))&q + aZ*G + a0*H + a1*I + a2*J
	ea = d9 - o
	s = -2097152
	i2 = int64(*(*uint16)(unsafe.Add(a, uint32(c)+21)))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eb = aX*J + (i2 | i3<<(uint(T)%64)&ci) + aZ*I + a0*G
	ec = eb - o
	ed = base.I64_extend_i32_u(int32(uint32(cH)>>(uint(b9)%32))&aA) + aX*G + aZ*J + a0*F + a2*I + int64(uint64(ec)>>(uint(g)%64))
	ee = ed - o
	ef = aV*E + d9 - ea&s + ee>>(uint(g)%64)
	eg = ef - o
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	bA = 3
	cK = 6
	eh = base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(cK)%32))&aA) + aU*F + a1*H + a2*E
	ei = eh - o
	ej = aU*H + int64(uint64(base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(aB)%32)))|i4<<(uint(av)%64)|i5<<(uint(T)%64))>>(uint(bA)%64)) + a1*E + ei>>(uint(g)%64)
	ek = ej - o
	a3 = d7 - d8&s + ek>>(uint(g)%64)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+15))
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	el = base.I64_extend_i32_u(int32(uint32(cL)>>(uint(cK)%32))&aA) + a0*I
	em = el - o
	en = aX*I + int64(uint64(base.I64_extend_i32_u(int32(uint32(cL)>>(uint(aB)%32)))|i6<<(uint(av)%64)|i7<<(uint(T)%64))>>(uint(bA)%64)) + a0*J + int64(uint64(em)>>(uint(g)%64))
	eo = en - o
	a4 = ej - ek&s
	ep = eb - ec&17592183947264 + int64(uint64(eo)>>(uint(g)%64)) + aV*F + a3*H + a4*E
	eq = ep - o
	er = ed + aV*H - ee&s + a3*E + eq>>(uint(g)%64)
	es = er - o
	cM = *(*int32)(unsafe.Add(a, uint32(c)+31))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	et = base.I64_extend_i32_u(int32(uint32(cM)>>(uint(ca)%32))&aA) + aX*E + aZ*H + aU*J + a1*G + a2*F
	eu = et - o
	ev = aZ*E + int64(uint64(base.I64_extend_i32_u(int32(uint32(cM)>>(uint(aB)%32)))|i8<<(uint(av)%64)|i9<<(uint(T)%64))>>(uint(bz)%64))&q + aU*G + a1*F + a2*H + eu>>(uint(g)%64)
	ew = ev - o
	a5 = eh - ei&s + ew>>(uint(g)%64)
	a6 = ev - ew&s
	ex = el - em&8796090925056 + aV*J + a3*G + a4*F + a5*H + a6*E
	ey = ex - o
	ez = en - eo&9223372036852678656 + aV*G + a3*F + a4*H + a5*E + ey>>(uint(g)%64)
	eA = ez - o
	cN = *(*int32)(unsafe.Add(a, uint32(c)+10))
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	jc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	eB = aX*H + int64(uint64(jc)>>(uint(aW)%64))&q + aZ*F + a0*E + aU*I + a1*J + a2*G + ea>>(uint(g)%64)
	eC = eB - o
	a7 = et - eu&s + eC>>(uint(g)%64)
	eD = base.I64_extend_i32_u(int32(uint32(cN)>>(uint(ca)%32))&aA) + a3*I + a4*J + a5*G + a6*F + a7*H
	eE = eD - o
	eF = aV*I + int64(uint64(base.I64_extend_i32_u(int32(uint32(cN)>>(uint(aB)%32)))|ja<<(uint(av)%64)|jb<<(uint(T)%64))>>(uint(bz)%64))&q + a3*J + a4*G + a5*F + a6*H + a7*E + eE>>(uint(g)%64)
	eG = eF - o
	eH = eB - eC&s + eg>>(uint(g)%64)
	eI = eH - o
	a8 = eI >> (uint(g) % 64)
	jd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+7)))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+2))
	je = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eJ = a5*I + int64(uint64(base.I64_extend_i32_u(int32(uint32(cO)>>(uint(aB)%32)))|je<<(uint(av)%64)|jf<<(uint(T)%64))>>(uint(aY)%64))&q + a6*J + a7*G
	eK = eJ - o
	eL = a4*I + int64(uint64(jd)>>(uint(aW)%64))&q + a5*J + a6*G + a7*F + eK>>(uint(g)%64)
	eM = eL - o
	jg = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eN = a7*I + (jg | jh<<(uint(T)%64)&ci)
	eO = eN - o
	eP = base.I64_extend_i32_u(int32(uint32(cO)>>(uint(b9)%32))&aA) + a6*I + a7*J + eO>>(uint(g)%64)
	eQ = eP - o
	eR = eN - eO&s + a8*I
	eS = a8*J + eP - eQ&s + eR>>(uint(g)%64)
	eT = a8*G + eJ - eK&s + eQ>>(uint(g)%64) + eS>>(uint(g)%64)
	eU = eL + a8*F - eM&s + eT>>(uint(g)%64)
	eV = a8*H + eD - eE&s + eM>>(uint(g)%64) + eU>>(uint(g)%64)
	eW = eF + a8*E - eG&s + eV>>(uint(g)%64)
	eX = ex - ey&s + eG>>(uint(g)%64) + eW>>(uint(g)%64)
	eY = ez - eA&s + eX>>(uint(g)%64)
	eZ = ep - eq&s + eA>>(uint(g)%64) + eY>>(uint(g)%64)
	e0 = er - es&s + eZ>>(uint(g)%64)
	e1 = ef - eg&s + es>>(uint(g)%64) + e0>>(uint(g)%64)
	cj = e1>>(uint(g)%64) + (eH - eI&s)
	a9 = cj >> (uint(g) % 64)
	bU = a9*I + eR&q
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bU)
	ji = int64(uint64(bU) >> (uint(av) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ji)
	bB = a9*J + eS&q + bU>>(uint(g)%64)
	e2 = 11
	jj = int64(uint64(bB) >> (uint(e2) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(jj)
	jk = int64(uint64(bB) >> (uint(bA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(jk)
	e3 = 31
	ck = 5
	jl = int64(uint64(bU)>>(uint(T)%64))&e3 | bB<<(uint(ck)%64)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(jl)
	bV = a9*G + eT&q + bB>>(uint(g)%64)
	jm = int64(uint64(bV) >> (uint(bT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(jm)
	e4 = 1572864
	e5 = 19
	jn = bV<<(uint(aY)%64) | int64(uint64(bB&e4)>>(uint(e5)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(jn)
	bC = a9*F + eU&q + bV>>(uint(g)%64)
	e6 = 9
	jo = int64(uint64(bC) >> (uint(e6) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(jo)
	jp = int64(uint64(bC) >> (uint(bz) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(jp)
	e7 = 2080768
	e8 = 14
	jq = bC<<(uint(aW)%64) | int64(uint64(bV&e7)>>(uint(e8)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(jq)
	bD = a9*H + eV&q + bC>>(uint(g)%64)
	jr = int64(uint64(bD) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(jr)
	e9 = 4
	js = int64(uint64(bD) >> (uint(e9) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(js)
	fa = 17
	jt = bD<<(uint(e9)%64) | int64(uint64(bC&1966080)>>(uint(fa)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(jt)
	bW = a9*E + eW&q + bD>>(uint(g)%64)
	ju = int64(uint64(bW) >> (uint(aW) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ju)
	jv = bW<<(uint(bz)%64) | int64(uint64(bD&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(jv)
	bE = eX&q + bW>>(uint(g)%64)
	jw = int64(uint64(bE) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(jw)
	jx = int64(uint64(bE) >> (uint(aY) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(jx)
	jy = bE<<(uint(bT)%64) | int64(uint64(bW&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(jy)
	bX = eY&q + bE>>(uint(g)%64)
	jz = int64(uint64(bX) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(jz)
	jA = int64(uint64(bX) >> (uint(ck) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jA)
	bY = eZ&q + bX>>(uint(g)%64)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(bY)
	jB = bX<<(uint(bA)%64) | int64(uint64(bE&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(jB)
	jC = int64(uint64(bY) >> (uint(av) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(jC)
	bF = e0&q + bY>>(uint(g)%64)
	jD = int64(uint64(bF) >> (uint(e2) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(jD)
	jE = int64(uint64(bF) >> (uint(bA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(jE)
	jF = int64(uint64(bY)>>(uint(T)%64))&e3 | bF<<(uint(ck)%64)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(jF)
	bZ = e1&q + bF>>(uint(g)%64)
	jG = int64(uint64(bZ) >> (uint(bT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(jG)
	jH = bZ<<(uint(aY)%64) | int64(uint64(bF&e4)>>(uint(e5)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(jH)
	fb = bZ >> (uint(g) % 64)
	cl = fb + cj&q
	jI = int64(uint64(cl) >> (uint(fa) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(jI)
	jJ = int64(uint64(cl) >> (uint(e6) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(jJ)
	jK = cl<<(uint(aW)%64) | int64(uint64(bZ&e7)>>(uint(e8)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(jK)
	jL = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(fb)+base.I32_wrap_i64(cj)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(jL)
	j = l0 + 32
	v = k + 304
	jM = int64(*(*uint16)(unsafe.Add(a, uint32(v)+21)))
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(v)+23)))
	t = 16
	ba = 2031616
	W = jM | jN<<(uint(t)%64)&ba
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = 7
	X = base.I64_extend_i32_u(int32(uint32(hM) >> (uint(cb) % 32)))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+23))
	U = 24
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	K = 8
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aw = 2
	l = 2097151
	Y = int64(uint64(base.I64_extend_i32_u(int32(uint32(cP)>>(uint(U)%32)))|jO<<(uint(K)%64)|jP<<(uint(t)%64))>>(uint(aw)%64)) & l
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+23))
	aD = 5
	V = 2097151
	Z = base.I64_extend_i32_u(int32(uint32(cQ)>>(uint(aD)%32)) & V)
	jQ = int64(*(*uint16)(unsafe.Add(a, uint32(c)+21)))
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	aa = jQ | jR<<(uint(t)%64)&ba
	hN = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ab = base.I64_extend_i32_u(int32(uint32(hN) >> (uint(cb) % 32)))
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(v)+27)))
	jT = int64(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	ac = int64(uint64(base.I64_extend_i32_u(int32(uint32(cQ)>>(uint(U)%32)))|jS<<(uint(K)%64)|jT<<(uint(t)%64))>>(uint(aw)%64)) & l
	ad = base.I64_extend_i32_u(int32(uint32(cP)>>(uint(aD)%32)) & V)
	cR = *(*int32)(unsafe.Add(a, uint32(v)+15))
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	jV = int64(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	bb = 3
	ae = int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(U)%32)))|jU<<(uint(K)%64)|jV<<(uint(t)%64)) >> (uint(bb) % 64))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+15))
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	af = int64(uint64(base.I64_extend_i32_u(int32(uint32(cS)>>(uint(U)%32)))|jW<<(uint(K)%64)|jX<<(uint(t)%64)) >> (uint(bb) % 64))
	fc = Z*ad + ae*X + W*Y + af*ab + ac*aa
	h = -1048576
	fd = fc - h
	d = 21
	fe = W*X + Y*Z + aa*ab + ac*ad + int64(uint64(fd)>>(uint(d)%64))
	ff = fe - h
	fg = ab*ad + X*Z + Y*ac
	fh = fg - h
	fi = 562949951324160
	bc = int64(uint64(ff)>>(uint(d)%64)) + (fg - fh&fi)
	L = 470296
	fj = X*ac + Y*ab + int64(uint64(fh)>>(uint(d)%64))
	fk = fj - h
	bd = fj - fk&fi
	N = 666643
	i = -2097152
	be = fe - ff&i
	O = 654183
	cc = 6
	ag = base.I64_extend_i32_u(int32(uint32(cR)>>(uint(cc)%32)) & V)
	ah = base.I64_extend_i32_u(int32(uint32(cS)>>(uint(cc)%32)) & V)
	cT = *(*int32)(unsafe.Add(a, uint32(v)+10))
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(v)+14)))
	jZ = int64(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	bG = 1
	ai = int64(uint64(base.I64_extend_i32_u(int32(uint32(cT)>>(uint(U)%32)))|jY<<(uint(K)%64)|jZ<<(uint(t)%64))>>(uint(bG)%64)) & l
	cU = *(*int32)(unsafe.Add(a, uint32(c)+10))
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	j1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aj = int64(uint64(base.I64_extend_i32_u(int32(uint32(cU)>>(uint(U)%32)))|j0<<(uint(K)%64)|j1<<(uint(t)%64))>>(uint(bG)%64)) & l
	fl = ai*X + Y*ag + ad*ae + Z*af + W*aa + aj*ab + ac*ah
	fm = fl - h
	fn = Y*ae + ag*X + Z*aa + W*ad + ab*ah + ac*af + int64(uint64(fm)>>(uint(d)%64))
	fo = fn - h
	bf = fc - fd&i + int64(uint64(fo)>>(uint(d)%64))
	P = -997805
	cV = *(*int32)(unsafe.Add(a, uint32(b)+23))
	j2 = int64(*(*uint16)(unsafe.Add(a, uint32(v))))
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	ak = j2 | j3<<(uint(t)%64)&ba
	cW = *(*int32)(unsafe.Add(a, uint32(v)+2))
	al = base.I64_extend_i32_u(int32(uint32(cW)>>(uint(aD)%32)) & V)
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(v)+7)))
	bg = 7
	am = int64(uint64(j4)>>(uint(bg)%64)) & l
	cd = 4
	an = base.I64_extend_i32_u(int32(uint32(cT)>>(uint(cd)%32)) & V)
	j5 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	j6 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	ao = int64(uint64(base.I64_extend_i32_u(int32(uint32(cW)>>(uint(U)%32)))|j5<<(uint(K)%64)|j6<<(uint(t)%64))>>(uint(aw)%64)) & l
	j7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+7)))
	ap = int64(uint64(j7)>>(uint(bg)%64)) & l
	aq = base.I64_extend_i32_u(int32(uint32(cU)>>(uint(cd)%32)) & V)
	cX = *(*int32)(unsafe.Add(a, uint32(c)+2))
	j8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	j9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ar = int64(uint64(base.I64_extend_i32_u(int32(uint32(cX)>>(uint(U)%32)))|j8<<(uint(K)%64)|j9<<(uint(t)%64))>>(uint(aw)%64)) & l
	ka = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	kb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = ka | kb<<(uint(t)%64)&ba
	at = base.I64_extend_i32_u(int32(uint32(cX)>>(uint(aD)%32)) & V)
	kc = int64(*(*uint16)(unsafe.Add(a, uint32(b)+21)))
	kd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	fp = kc + (ak*aa + af*al + aj*am + an*aq + ah*ao + ag*ar + ai*ap + ae*at + W*as) + kd<<(uint(t)%64)&ba
	fq = fp - h
	fr = base.I64_extend_i32_u(int32(uint32(cV)>>(uint(aD)%32))&V) + (ak*ad + aa*al + am*ah + aj*an + ao*af + ag*ap + ai*aq + ae*ar + as*Z + W*at) + int64(uint64(fq)>>(uint(d)%64))
	fs = fr - h
	cY = *(*int32)(unsafe.Add(a, uint32(b)+15))
	ke = int64(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	kf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	ft = base.I64_extend_i32_u(int32(uint32(cY)>>(uint(cc)%32))&V) + (ah*ak + aj*al + am*ap + an*ar + ao*aq + ag*as + ai*at)
	fu = ft - h
	fv = af*ak + ah*al + am*aq + an*ap + aj*ao + ag*at + ai*ar + ae*as + int64(uint64(base.I64_extend_i32_u(int32(uint32(cY)>>(uint(U)%32)))|ke<<(uint(K)%64)|kf<<(uint(t)%64))>>(uint(bb)%64)) + int64(uint64(fu)>>(uint(d)%64))
	fw = fv - h
	fx = fp + (be*L + bc*N + bf*O + int64(uint64(fw)>>(uint(d)%64))) - fq&i
	fy = fx - h
	fz = bc*L + bd*N + be*O + bf*P + fr - fs&i + fy>>(uint(d)%64)
	fA = fz - h
	fB = X * ab
	fC = fB - h
	bh = int64(uint64(fC) >> (uint(d) % 64))
	Q = -683901
	fD = Y*an + X*am + ag*aa + ad*ai + ae*af + Z*aj + W*ah + ab*ap + ac*aq
	fE = fD - h
	fF = ad*ag + X*an + Y*ai + ae*aa + Z*ah + W*af + ab*aq + ac*aj + int64(uint64(fE)>>(uint(d)%64))
	fG = fF - h
	fH = fl + bh*Q - fm&i + int64(uint64(fG)>>(uint(d)%64))
	fI = fH - h
	bi = fn - fo&i + fI>>(uint(d)%64)
	kg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	kh = int64(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	fJ = Y*ak + ad*al + af*am + ah*an + aa*ao + ag*aq + ai*aj + ae*ap + Z*at + W*ar + ac*as + int64(uint64(base.I64_extend_i32_u(int32(uint32(cV)>>(uint(U)%32)))|kg<<(uint(K)%64)|kh<<(uint(t)%64))>>(uint(aw)%64))&l
	bj = fB - fC&2251799811588096 + int64(uint64(fk)>>(uint(d)%64))
	R = 136657
	fK = fJ - h
	fL = fJ + (bd*L + bj*N + bc*O + be*P + bf*R + int64(uint64(fs)>>(uint(d)%64))) - fK&i
	fM = fL - h
	fN = fA>>(uint(d)%64) + bi*Q + fL - fM&i
	fO = ad*am + X*al + aa*an + Y*ao + ag*ah + af*ai + ae*aj + Z*ap + W*aq + ab*at + ac*ar
	fP = fO - h
	fQ = ad*an + Y*am + X*ao + af*ag + aa*ai + ae*ah + Z*aq + W*aj + ab*ar + ac*ap + int64(uint64(fP)>>(uint(d)%64))
	fR = fQ - h
	fS = fD + bh*P + bj*R + bd*Q - fE&i + int64(uint64(fR)>>(uint(d)%64))
	fT = fS - h
	fU = bj*Q + bh*R + fF - fG&i + fT>>(uint(d)%64)
	fV = fU - h
	bk = fH - fI&i + fV>>(uint(d)%64)
	bl = fU - fV&i
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+10))
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	kj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	fW = base.I64_extend_i32_u(int32(uint32(cZ)>>(uint(cd)%32))&V) + (ak*aq + al*ap + am*at + an*as + ao*ar)
	fX = fW - h
	fY = ak*aj + al*aq + am*ar + an*at + ao*ap + ai*as + int64(uint64(base.I64_extend_i32_u(int32(uint32(cZ)>>(uint(U)%32)))|ki<<(uint(K)%64)|kj<<(uint(t)%64))>>(uint(bG)%64))&l + int64(uint64(fX)>>(uint(d)%64))
	fZ = fY - h
	f0 = ft + bf*N - fu&i + int64(uint64(fZ)>>(uint(d)%64))
	f1 = f0 - h
	f2 = bf*L + be*N + fv + f1>>(uint(d)%64) - fw&i
	f3 = f2 - h
	f4 = fx + (bk*R + bi*P + bl*Q + f3>>(uint(d)%64)) - fy&i
	f5 = f4 - h
	f6 = fz + (bk*Q + bi*R) - fA&i + f5>>(uint(d)%64)
	f7 = f6 - h
	f8 = fN - h
	hO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f9 = base.I64_extend_i32_u(int32(uint32(hO)>>(uint(cb)%32))) + (X*ak + Y*al + aa*am + af*an + ad*ao + ag*aj + ah*ai + ae*aq + Z*ar + W*ap + ab*as + ac*at) + int64(uint64(fK)>>(uint(d)%64))
	ga = f9 - h
	gb = bj*O + bh*L + bd*P + fO + bc*R + be*Q - fP&i + int64(uint64(ga)>>(uint(d)%64))
	gc = gb - h
	gd = bj*P + bh*O + bd*R + bc*Q + fQ - fR&i + gc>>(uint(d)%64)
	ge = gd - h
	bm = fS - fT&i + ge>>(uint(d)%64)
	bn = gd - ge&i
	gf = f0 + bi*L - f1&i + bk*O + bl*P + bm*R + bn*Q
	gg = gf - h
	gh = bk*P + bi*O + bl*R + f2 - f3&i + bm*Q + gg>>(uint(d)%64)
	gi = gh - h
	gj = bj*L + bh*N + bd*O + bc*P + be*R + bf*Q + f9 - ga&i + fM>>(uint(d)%64)
	gk = gj - h
	bo = gb - gc&i + gk>>(uint(d)%64)
	kk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+7)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+2))
	kl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	km = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	gl = ak*ar + al*at + ao*as + int64(uint64(base.I64_extend_i32_u(int32(uint32(c0)>>(uint(U)%32)))|kl<<(uint(K)%64)|km<<(uint(t)%64))>>(uint(aw)%64))&l
	gm = gl - h
	gn = ak*ap + al*ar + am*as + ao*at + int64(uint64(kk)>>(uint(bg)%64))&l + int64(uint64(gm)>>(uint(d)%64))
	gp = gn - h
	gq = fW - fX&i + int64(uint64(gp)>>(uint(d)%64)) + bk*N + bl*L + bo*R + bm*O + bn*P
	gr = gq - h
	gs = bi*N + fY - fZ&i + bk*L + bl*O + bo*Q + bm*P + bn*R + gr>>(uint(d)%64)
	gt = gs - h
	gu = gj - gk&i + f8>>(uint(d)%64)
	gv = gu - h
	bp = gv >> (uint(d) % 64)
	kn = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	ko = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	gw = ak*as + (kn | ko<<(uint(t)%64)&ba)
	gx = gw - h
	gy = base.I64_extend_i32_u(int32(uint32(c0)>>(uint(aD)%32))&V) + (ak*at + al*as) + int64(uint64(gx)>>(uint(d)%64))
	gz = gy - h
	gA = gl + int64(uint64(gz)>>(uint(d)%64)) - gm&i + bo*O + bm*N + bn*L
	gB = gA - h
	gC = gn - gp&i + bl*N + bo*P + bm*L + bn*O + gB>>(uint(d)%64)
	gD = gC - h
	gE = gw - gx&17592183947264 + bo*N
	gF = gE - h
	gG = gy - gz&i + bo*L + bn*N + gF>>(uint(d)%64)
	gH = gG - h
	gI = gE - gF&i + bp*N
	gJ = gG + bp*L - gH&i + gI>>(uint(d)%64)
	gK = gA + bp*O - gB&i + gH>>(uint(d)%64) + gJ>>(uint(d)%64)
	gL = gC + bp*P - gD&i + gK>>(uint(d)%64)
	gM = gq + bp*R - gr&i + gD>>(uint(d)%64) + gL>>(uint(d)%64)
	gN = gs + bp*Q - gt&i + gM>>(uint(d)%64)
	gO = gf - gg&i + gt>>(uint(d)%64) + gN>>(uint(d)%64)
	gP = gh - gi&i + gO>>(uint(d)%64)
	gQ = f4 - f5&i + gi>>(uint(d)%64) + gP>>(uint(d)%64)
	gR = f6 - f7&i + gQ>>(uint(d)%64)
	gS = fN + f7>>(uint(d)%64) - f8&i + gR>>(uint(d)%64)
	cm = gS>>(uint(d)%64) + (gu - gv&i)
	bq = cm >> (uint(d) % 64)
	b0 = bq*N + gI&l
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b0)
	kp = int64(uint64(b0) >> (uint(K) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(kp)
	bH = bq*L + gJ&l + b0>>(uint(d)%64)
	gT = 11
	kq = int64(uint64(bH) >> (uint(gT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(kq)
	kr = int64(uint64(bH) >> (uint(bb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(kr)
	gU = 31
	cn = 5
	ks = int64(uint64(b0)>>(uint(t)%64))&gU | bH<<(uint(cn)%64)
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ks)
	b1 = bq*O + gK&l + bH>>(uint(d)%64)
	co = 6
	kt = int64(uint64(b1) >> (uint(co) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(kt)
	gV = 1572864
	gW = 19
	ku = b1<<(uint(aw)%64) | int64(uint64(bH&gV)>>(uint(gW)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(ku)
	bI = bq*P + gL&l + b1>>(uint(d)%64)
	gX = 9
	kv = int64(uint64(bI) >> (uint(gX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(kv)
	kw = int64(uint64(bI) >> (uint(bG) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(kw)
	gY = 2080768
	gZ = 14
	kx = bI<<(uint(bg)%64) | int64(uint64(b1&gY)>>(uint(gZ)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(kx)
	bJ = bq*R + gM&l + bI>>(uint(d)%64)
	ky = int64(uint64(bJ) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ky)
	g0 = 4
	kz = int64(uint64(bJ) >> (uint(g0) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(kz)
	g1 = 17
	kA = bJ<<(uint(g0)%64) | int64(uint64(bI&1966080)>>(uint(g1)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(kA)
	b2 = bq*Q + gN&l + bJ>>(uint(d)%64)
	kB = int64(uint64(b2) >> (uint(bg) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(kB)
	kC = b2<<(uint(bG)%64) | int64(uint64(bJ&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(kC)
	bK = gO&l + b2>>(uint(d)%64)
	kD = int64(uint64(bK) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(kD)
	kE = int64(uint64(bK) >> (uint(aw) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(kE)
	kF = bK<<(uint(co)%64) | int64(uint64(b2&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(kF)
	b3 = gP&l + bK>>(uint(d)%64)
	kG = int64(uint64(b3) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(kG)
	kH = int64(uint64(b3) >> (uint(cn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(kH)
	b4 = gQ&l + b3>>(uint(d)%64)
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(b4)
	kI = b3<<(uint(bb)%64) | int64(uint64(bK&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(kI)
	kJ = int64(uint64(b4) >> (uint(K) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+22)) = uint8(kJ)
	bL = gR&l + b4>>(uint(d)%64)
	kK = int64(uint64(bL) >> (uint(gT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+25)) = uint8(kK)
	kL = int64(uint64(bL) >> (uint(bb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(kL)
	kM = int64(uint64(b4)>>(uint(t)%64))&gU | bL<<(uint(cn)%64)
	*(*uint8)(unsafe.Add(a, uint32(j)+23)) = uint8(kM)
	b5 = gS&l + bL>>(uint(d)%64)
	kN = int64(uint64(b5) >> (uint(co) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(kN)
	kO = b5<<(uint(aw)%64) | int64(uint64(bL&gV)>>(uint(gW)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+26)) = uint8(kO)
	g2 = b5 >> (uint(d) % 64)
	cp = g2 + cm&l
	kP = int64(uint64(cp) >> (uint(g1) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+31)) = uint8(kP)
	kQ = int64(uint64(cp) >> (uint(gX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+30)) = uint8(kQ)
	kR = cp<<(uint(bg)%64) | int64(uint64(b5&gY)>>(uint(gZ)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(kR)
	c1 = 1
	kS = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(g2)+base.I32_wrap_i64(cm)) >> (uint(c1) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(j)+29)) = uint8(kS)
	w = c1
	goto b
}
func Fn10619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, kZ, i, k0, k1, k2, k3, k4, aD, e, eX, U, k5, s, k6, c int32
	var k7, aE, k8, j, bI, aF, eY, k9, la, u, eZ, lb, V, e0, e1, e2 int32
	var e3, W, k, aG, e4, aH, lc, d, e5, f, e6, e7, n, bJ, aI, e8 int32
	var v, ld, g, le, bK, w, e9, fa, aJ, X, x, bL, Y, bM, Z, fb int32
	var fc, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, fd, lp, lq, bN, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, fe, lD, bO, ff, lE int32
	var y, bP, aa, ab, fg, fh, aK, bQ, bR, ac, fi, fj, fk, bS, bT, fl int32
	var z, bU, bV, fm, fn, bW, fo, bX, fp, bY, fq, bZ, fr, fs, ft, fu int32
	var fv, lF, fw, lG, b0, fx, lH, A, b1, ad, ae, fy, fz, aL, b2, b3 int32
	var af, fA, fB, fC, b4, b5, fD, B, b6, b7, fE, fF, b8, fG, b9, fH int32
	var ca, fI, cb, fJ, fK, fL, fM, fN, lI, fO, lJ, cc, fP, lK, C, cd int32
	var ag, ah, fQ, fR, aM, ce, cf, ai, fS, fT, fU, cg, ch, fV, D, ci int32
	var cj, fW, fX, ck, fY, cl, fZ, cm, f0, cn, f1, f2, f3, f4, f5, lL int32
	var f6, lM, co, aN, cp, cq, lN, aO, cr, lO, lP, aj, lQ, lR, lS, lT int32
	var lU, aP, lV, lW, lX, E, aQ, lY, p, lZ, cs, ct, f7, f8, aR, l6 int32
	var cu, aS, f9, ga, gb, gc, aT, cv, aU, gd, aV, aW, ge, gf, gg, cw int32
	var gh, gi, gj, gk, gl, cx, gm, gn, gp, cy, gq, gr, aX, l7, q, l8 int32
	var cz, aY, gs, gt, aZ, l9, cA, a0, gu, gv, gw, gx, a1, cB, a2, gy int32
	var a3, a4, gz, gA, cC, gB, gC, gD, gE, cD, gF, gG, gH, cE, gI, ma int32
	var gJ, mb, mc, md, gK, gL, cF, me, mf, F, cG, ak, al, gM, gN, a5 int32
	var cH, cI, am, gO, gP, gQ, cJ, cK, gR, G, cL, cM, gS, gT, cN, gU int32
	var cO, gV, cP, gW, cQ, gX, gY, gZ, g0, g1, mg, mh, mi, g2, g3, cR int32
	var mj, g4, mk, H, cS, I, cT, g5, g6, g7, a6, cU, cV, ml, an, g8 int32
	var g9, ha, hb, cW, cX, hc, a7, hd, cY, he, cZ, hf, c0, hg, hh, hi int32
	var c1, c2, hj, c3, hk, hl, c4, hm, hn, ho, mm, mn, hp, hq, a8, mo int32
	var mp, a9, mq, hr, hs, ht, hu, hv, hw, mr, ms, J, mt, mu, mv, mw int32
	var mx, my, mz, hx, mA, mB, mC, mD, mE, mF, mG, K, c5, ao, ap, hy int32
	var hz, ba, c6, c7, aq, hA, hB, hC, c8, c9, hD, L, da, db, hE, hF int32
	var dc, hG, dd, hH, de, hI, df, hJ, hK, hL, hM, hN, bb, mH, mI, hO int32
	var ar, dg, hP, hQ, dh, hR, hS, hT, mJ, hU, hV, di, mK, hW, mL, N int32
	var dj, O, dk, hX, hY, hZ, bc, dl, dm, mM, as, h0, h1, h2, h3, dn int32
	var do, h4, bd, h5, dp, h6, dq, h7, dr, h8, h9, ia, ds, dt, ib, du int32
	var ic, id, dv, ie, ig, ih, mN, dw, ii, dx, mO, ij, at, dy, ik, il int32
	var dz, im, in, io, ip, iq, be, mP, P, dA, Q, dB, ir, is, it, bf int32
	var dC, dD, mQ, au, iu, iv, iw, ix, dE, dF, iy, bg, iz, dG, iA, dH int32
	var iB, dI, iC, iD, iE, dJ, dK, iF, dL, iG, iH, dM, iI, iJ, iK, mR int32
	var dN, dO, iL, dP, av, mS, mT, dQ, iM, iN, dR, iO, iP, dS, iQ, iR int32
	var mU, mV, dT, dU, iS, dV, aw, mW, mX, dW, iT, iU, dX, iV, iW, dY int32
	var iX, dZ, mY, iY, iZ, d0, mZ, d1, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, bh, jc, d2, jd, d3, ax, bi, je, d4, jf, jg, bj int32
	var d5, jh, d6, ji, jj, bk, jk, m0, jl, d7, jm, ay, d8, d9, ea, jn int32
	var eb, jo, bl, ec, jp, ed, jq, jr, bm, js, ee, ef, jt, ju, bn, m1 int32
	var m2, jv, az, eg, jw, jx, eh, jy, jz, jA, m3, jB, jC, jD, ei, m4 int32
	var jE, m5, R, ej, S, ek, jF, jG, jH, bo, el, em, m6, aA, jI, jJ int32
	var jK, jL, en, eo, jM, bp, jN, ep, jO, eq, jP, er, jQ, jR, jS, es int32
	var et, jT, eu, jU, jV, ev, jW, jX, jY, jZ, j0, j1, ew, ex, bq, j2 int32
	var m7, m8, T, m9, na, br, nb, nc, bs, j3, ey, ez, j4, j5, j6, eA int32
	var j7, eB, j8, j9, ka, kb, kc, kd, ke, kf, kg, eC, kh, ki, kj, kk int32
	var eD, kl, nd, eE, bt, ne, km, eF, kn, eG, aB, bu, ko, eH, kp, kq int32
	var bv, eI, kr, eJ, ks, kt, bw, ku, eK, kv, eL, kw, bx, nf, ng, nh int32
	var kx, ni, eM, ky, kz, by, eN, eO, t, bz, nj, l, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, kA, eP, kB, nt, nu, nv, kC, nw, nx, eQ, kD int32
	var eR, ny, nz, nA, kE, eS, kF, eT, bA, bB, bC, nB, nC, bD, nD, nE int32
	var kG, nF, bE, kH, nG, kI, nH, nI, nJ, nK, nL, nM, eU, h, nN, nO int32
	var nP, nQ, bF, nR, nS, bG, nT, nU, r, o, nV, eV, eW int32
	var bH, nW, nX, kJ, nY, nZ, kK, n0, n1, kL, n2, n3, n4, n5, n6, n7 int64
	var n8, n9, oa, ob, kM, kN, kO, oc, od, kP, oe, of, kQ, kR, kS, og int64
	var oh, kT, kU, kV, oi, oj, kW, kX, kY int64
	_, _, _ = lU, nH, nJ
	aC = 0
	kZ = m.G0
	i = kZ - 32
	m.G0 = i
	if l1 == aC {
		aD = aC
		goto h
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if k0 != 0 {
		aD = l0 + 268
		goto h
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if k1 == 1 {
		goto o
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	k3 = Fn8537(m, k2, i, 32, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 <= 0 {
		eV = aC
		eW = i
		goto i
	}
p:
	aD = i
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	s = 0
	k6 = m.G0
	c = k6 - 1360
	m.G0 = c
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if k7 == s {
		r = s
		o = i
		goto c
	}
	if l1 == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if uint32(l3) < uint32(k8) {
		r = s
		o = i
		goto c
	}
	j = 0
	if eX != 0 {
		goto r
	}
	if k5 != 0 {
		goto s
	}
	if l4 != 0 {
		V = l4
		e0 = aE
		e1 = l5
		goto j
	}
	r = s
	o = i
c:
	m.G0 = c + 1360
	if aD == l0+268 {
		eV = r
		eW = o
		goto i
	}
	m.StepsLeft = b - 1
	Fn6422(m, o, 32)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	eV = r
	eW = o
i:
	m.G0 = eW + 32
	m.StepsLeft = b
	return eV
o:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	goto p
a:
	m.StepsLeft = b
	return 0
d:
	if l2 != 0 {
		goto t
	}
u:
	r = bG
	o = i
	goto c
q:
	bG = 1
	goto d
k:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+24))
	e5 = d * 5
	f = *(*int32)(unsafe.Add(a, uint32(k)+28))
	e6 = f * 3
	e7 = d * f
	n = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if n == 95232 {
		goto v
	}
	bJ = 128
w:
	aI = bJ * d
	e8 = (e5+e6+e7)<<10 + d<<11 + aI + 1024
	m.StepsLeft = b - 1
	v = Fn11757(m, e8, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if v != 0 {
		goto x
	}
	bF = j
y:
	if W == l4 {
		bG = bF
		goto d
	}
	if W != c {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6422(m, c, 1024)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	bG = bF
	goto d
r:
	W = l4
	k = aE
	aG = l5
	e4 = 0
	goto k
j:
	if V != c {
		goto A
	}
	e2 = 0
B:
	if V != l4 {
		goto C
	}
	e3 = 0
D:
	W = V
	k = e0
	aG = e1
	e4 = e3
	goto k
s:
	if 255 < uint32(U) {
		r = s
		o = i
		goto c
	}
	bI = U + 2
	aF = bI + l5
	if uint32(aF) < uint32(bI) {
		r = s
		o = i
		goto c
	}
	if 1025 <= uint32(aF) {
		goto E
	}
	u = c
	eZ = aE
F:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(U)
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(lb)
	if U != 0 {
		goto G
	}
H:
	if l5 != 0 {
		goto I
	}
J:
	V = u
	e0 = eZ
	e1 = aF
	goto j
E:
	m.StepsLeft = b - 1
	eY = Fn11757(m, aF, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if eY == 0 {
		r = s
		o = i
		goto c
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = eY
	eZ = la
	goto F
G:
	base.MemoryCopy(m, u+2, l0+8, U)
	goto H
I:
	base.MemoryCopy(m, bI+u, l4, l5)
	goto J
A:
	e2 = V
	goto B
C:
	e3 = e2
	goto D
v:
	bJ = 192
	goto w
x:
	m.StepsLeft = b - 1
	g = Fn8449(m)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if g == 0 {
		h = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1252)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1248)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+1276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+1268)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = f
	bK = lc >> 2
	*(*int32)(unsafe.Add(a, uint32(c)+1240)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+1232)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+1224)) = f
	w = v + aI
	e9 = 1024
	fa = w + e9
	*(*int32)(unsafe.Add(a, uint32(c)+1244)) = fa
	aJ = 10
	X = fa + e7<<(uint(aJ)%32)
	x = X + e5<<(uint(aJ)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = x + f<<11
	bL = x + e6<<(uint(aJ)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+1228)) = bL
	Y = d << (uint(aJ) % 32)
	bM = bL + Y
	*(*int32)(unsafe.Add(a, uint32(c)+1220)) = bM
	Z = Y + X
	fb = Z + Y
	*(*int32)(unsafe.Add(a, uint32(c)+1272)) = fb
	fc = fb + Y
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = c + e9
	lf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	lg = Fn10048(m, g, lf, e+16, c+1244)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg == 0 {
		h = j
		goto b
	}
	if eX != 0 {
		goto K
	}
	li = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	lj = Fn8451(m, g, li, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	ll = Fn8457(m, g, e+48, 64)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if ll == 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	ln = Fn8457(m, g, W, aG)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln == 0 {
		h = j
		goto b
	}
	fd = c + 1152
	m.StepsLeft = b - 1
	lp = Fn8462(m, g, fd, 64)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp == 0 {
		h = j
		goto b
	}
	bN = fd
L:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ls = Fn8451(m, g, lr, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls == 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	lu = Fn8457(m, g, e+112, 32)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu == 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	lw = Fn8457(m, g, aD, 32)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	ly = Fn8457(m, g, bN, 64)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly == 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	lA = Fn8462(m, g, c+1088, 64)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA == 0 {
		h = j
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, uint32(e)+188))
	fe = lC << 10
	if fe != 0 {
		goto M
	}
N:
	if f != 0 {
		goto O
	}
P:
	lF = *(*int32)(unsafe.Add(a, uint32(e)+180))
	fw = lF << 10
	if fw != 0 {
		goto Q
	}
R:
	if d != 0 {
		goto S
	}
	lL = *(*int32)(unsafe.Add(a, uint32(e)+172))
	f6 = lL << 10
	if f6 == 0 {
		goto l
	}
	lM = *(*int32)(unsafe.Add(a, uint32(e)+168))
	base.MemoryCopy(m, Z, lM, f6)
l:
	co = f<<10 + x
	aN = fc + Y
	cp = f << 10
	cq = aC
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n2 = *(*int64)(unsafe.Add(a, uint32(c)+1144))
	*(*int64)(unsafe.Add(a, uint32(c)+1336)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(c)+1136))
	*(*int64)(unsafe.Add(a, uint32(c)+1328)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+1320)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+1312)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(c)+1112))
	*(*int64)(unsafe.Add(a, uint32(c)+1304)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+1296)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	*(*int64)(unsafe.Add(a, uint32(c)+1288)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	*(*int64)(unsafe.Add(a, uint32(c)+1280)) = n9
	if f != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn6422(m, c+1280, 66)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if cp != 0 {
		goto W
	}
X:
	md = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if md != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn10056(m, c+1244, c+1256, c+1272)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	if mi != 0 {
		goto aa
	}
ab:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	if mn != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn10045(m, c+1264, n, v, aI)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	J = 0
	mt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	mu = Fn8451(m, g, mt, J)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu == 0 {
		h = J
		goto b
	}
	m.StepsLeft = b - 1
	mw = Fn8457(m, g, bN, 64)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if mw == 0 {
		h = J
		goto b
	}
	m.StepsLeft = b - 1
	my = Fn8457(m, g, v, aI)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == 0 {
		h = J
		goto b
	}
	hx = c + 1024
	m.StepsLeft = b - 1
	mA = Fn8462(m, g, hx, bK)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		h = J
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	mE = Fn10052(m, w, hx, bK, g, mC, mD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE == 0 {
		h = J
		goto b
	}
	mG = m.G0
	K = mG - 16
	c5 = 256
	ao = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(uint32(c5) >> 1)
	if 0 < ao {
		goto af
	}
ag:
	hM = ao << 1
	if hM < 256 {
		c5 = ap
		ao = hM
		goto ae
	}
	if f != 0 {
		goto ah
	}
ai:
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if mJ != 0 {
		goto aj
	}
ak:
	if d != 0 {
		goto al
	}
am:
	if f != 0 {
		goto an
	}
ao:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	if iR != 0 {
		goto ap
	}
aq:
	dZ = 0
	mY = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	if mY != 0 {
		goto ar
	}
	bh = dZ
as:
	if f != 0 {
		goto at
	}
	bk = dZ
au:
	if bh == 0 {
		goto av
	}
	jk = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	jl = jk
	d7 = m0
	jm = jk
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = jl
	d8 = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d7+d8)))
	ea = -1
	jn = 31
	eb = (d9 ^ ea) >> (uint(jn) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = eb
	jo = eb ^ ea
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = jo
	bl = jo&(0-d9) | eb&d9
	ec = (ay - bl ^ bl | (ay ^ bl) ^ ay) >> (uint(jn) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = ec
	jp = ec ^ ea
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = jp
	ed = jp&ay | ec&bl
	jq = d8 + 4
	if jq != 1024 {
		ay = ed
		d8 = jq
		goto ax
	}
	jr = jm + 1
	if jr != bh {
		jl = ed
		d7 = d7 + 1024
		jm = jr
		goto aw
	}
	bm = ed
ay:
	js = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ee = aH - js
	ef = n - js
	jt = ((bk-ee^ee|(bk^ee)^bk)&(bm-ef^ef|(bm^ef)^bm) ^ -1) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = jt
	if jt != 0 {
		goto m
	}
	if d != 0 {
		goto az
	}
	jB = bh
aA:
	if jB == 0 {
		goto aB
	}
	jC = 0
	jD = jC
	ei = jC
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	jE = m4 + ei
	m5 = m.G0
	R = m5 - 16
	ej = 256
	S = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(uint32(ej) >> 1)
	if ek != 0 {
		goto aE
	}
	es = S << 1
aF:
	if es < 256 {
		ej = ek
		S = es
		goto aD
	}
	et = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = jE + et
	kY = int64(*(*uint32)(unsafe.Add(a, uint32(jT))))
	eu = base.I32_wrap_i64(int64(uint64(kY*8395782&4294967294*8380417+kY*41978) >> 32))
	jU = eu - 8380417
	jV = -1
	ev = jU & (eu ^ jV) >> 31
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ev
	jW = ev ^ jV
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU&jW | eu&ev
	jX = et + 4
	if jX != 1024 {
		et = jX
		goto aG
	}
	jY = jD + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	if uint32(jY) < uint32(jZ) {
		jD = jY
		ei = ei + 1024
		goto aC
	}
	j0 = jZ
aH:
	if d != 0 {
		goto aI
	}
	eE = j0
aJ:
	bt = 0
	if eE != 0 {
		goto aK
	}
	bw = bt
aL:
	if d != 0 {
		goto aM
	}
	by = bt
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= bw-n^n|(bw^n)^bw {
		goto aO
	}
	eO = (eN - by ^ by | (eN ^ by) ^ eN) >> 31
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = eO
	if eO != 0 {
		goto m
	}
	t = c + 1220
	bz = 0
	nj = m.G0
	l = nj - 32
	m.G0 = l
	if l1 == bz {
		eU = bz
		goto n
	}
	nk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(k)+56))
	m.StepsLeft = b - 1
	nm = Fn6707(m, l, l1, nl)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if nm == 0 {
		goto e
	}
	no = *(*int32)(unsafe.Add(a, uint32(t)+16))
	np = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	nq = Fn6714(m, l, no, np)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if nq == 0 {
		goto e
	}
	ns = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ns != 0 {
		goto aQ
	}
aR:
	nx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(k)+40))
	eR = eQ + kD
	m.StepsLeft = b - 1
	ny = Fn6702(m, l, eR, l+28)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny == 0 {
		goto e
	}
	if eR != 0 {
		goto aS
	}
aT:
	if 0 < eQ {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	nH = Fn6711(m, l)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	eU = 1
n:
	m.G0 = l + 32
	h = eU
b:
	m.StepsLeft = b - 1
	Fn8450(m, g)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, v, e8, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, c+1088, 64)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, c+1024, 64)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	bF = h
	goto y
K:
	if aG == 64 {
		bN = W
		goto L
	}
	h = j
	goto b
M:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+184))
	base.MemoryCopy(m, x, lD, fe)
	goto N
O:
	bO = x
	ff = f
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = m.G0
	y = lE - 16
	bP = 256
	aa = 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(uint32(bP) >> 1)
	if 0 < aa {
		goto aY
	}
aZ:
	fu = aa << 1
	if fu < 256 {
		bP = ab
		aa = fu
		goto aX
	}
	fv = ff - 1
	if fv != 0 {
		bO = bO + 1024
		ff = fv
		goto aW
	}
	goto P
aY:
	fg = 2
	fh = 0
	aK = fh
	bQ = bO
	bR = fh
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto a1
	}
a2:
	ft = bR + 1
	if ft != aa {
		aK = aK + bP&510
		bQ = bQ + ab<<3
		bR = ft
		goto a0
	}
	goto aZ
a1:
	nW = int64(*(*uint32)(unsafe.Add(a, uint32(aa<<(uint(fg)%32)+10933312+bR<<2))))
	ac = bQ
	fi = aK
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ac)))
	fk = ac + ab<<(uint(fg)%32)
	nX = int64(*(*uint32)(unsafe.Add(a, uint32(fk))))
	kJ = nX * nW
	bS = base.I32_wrap_i64(int64(uint64(kJ*4236238847&4294967295*8380417+kJ) >> 32))
	bT = 8380417
	fl = bS - bT
	z = -1
	bU = 31
	bV = fl & (bS ^ z) >> (uint(bU) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bV
	fm = bV ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fm
	fn = fl&fm | bS&bV
	bW = fj + fn
	fo = bW - bT
	bX = fo & (bW ^ z) >> (uint(bU) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bX
	fp = bX ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fp
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp&fo | bW&bX
	bY = fj - fn
	fq = bY + bT
	bZ = bY & (fq ^ z) >> (uint(bU) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	fr = bZ ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(fk))) = fr&bY | fq&bZ
	fs = fi + 1
	if uint32(fs) < uint32(ab+aK) {
		ac = ac + 4
		fi = fs
		goto a3
	}
	goto a2
Q:
	lG = *(*int32)(unsafe.Add(a, uint32(e)+176))
	base.MemoryCopy(m, X, lG, fw)
	goto R
S:
	b0 = X
	fx = d
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = m.G0
	A = lH - 16
	b1 = 256
	ad = 1
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(uint32(b1) >> 1)
	if 0 < ad {
		goto a6
	}
a7:
	fM = ad << 1
	if fM < 256 {
		b1 = ae
		ad = fM
		goto a5
	}
	fN = fx - 1
	if fN != 0 {
		b0 = b0 + 1024
		fx = fN
		goto a4
	}
	lI = *(*int32)(unsafe.Add(a, uint32(e)+172))
	fO = lI << 10
	if fO != 0 {
		goto a8
	}
a9:
	cc = Z
	fP = d
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = m.G0
	C = lK - 16
	cd = 256
	ag = 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(uint32(cd) >> 1)
	if 0 < ag {
		goto bc
	}
bd:
	f4 = ag << 1
	if f4 < 256 {
		cd = ah
		ag = f4
		goto bb
	}
	f5 = fP - 1
	if f5 != 0 {
		cc = cc + 1024
		fP = f5
		goto ba
	}
	goto l
a6:
	fy = 2
	fz = 0
	aL = fz
	b2 = b0
	b3 = fz
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto bf
	}
bg:
	fL = b3 + 1
	if fL != ad {
		aL = aL + b1&510
		b2 = b2 + ae<<3
		b3 = fL
		goto be
	}
	goto a7
bf:
	nY = int64(*(*uint32)(unsafe.Add(a, uint32(ad<<(uint(fy)%32)+10933312+b3<<2))))
	af = b2
	fA = aL
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	fC = af + ae<<(uint(fy)%32)
	nZ = int64(*(*uint32)(unsafe.Add(a, uint32(fC))))
	kK = nZ * nY
	b4 = base.I32_wrap_i64(int64(uint64(kK*4236238847&4294967295*8380417+kK) >> 32))
	b5 = 8380417
	fD = b4 - b5
	B = -1
	b6 = 31
	b7 = fD & (b4 ^ B) >> (uint(b6) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b7
	fE = b7 ^ B
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fE
	fF = fD&fE | b4&b7
	b8 = fB + fF
	fG = b8 - b5
	b9 = fG & (b8 ^ B) >> (uint(b6) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b9
	fH = b9 ^ B
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fH
	*(*int32)(unsafe.Add(a, uint32(af))) = fH&fG | b8&b9
	ca = fB - fF
	fI = ca + b5
	cb = ca & (fI ^ B) >> (uint(b6) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cb
	fJ = cb ^ B
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fJ
	*(*int32)(unsafe.Add(a, uint32(fC))) = fJ&ca | fI&cb
	fK = fA + 1
	if uint32(fK) < uint32(ae+aL) {
		af = af + 4
		fA = fK
		goto bh
	}
	goto bg
a8:
	lJ = *(*int32)(unsafe.Add(a, uint32(e)+168))
	base.MemoryCopy(m, Z, lJ, fO)
	goto a9
bc:
	fQ = 2
	fR = 0
	aM = fR
	ce = cc
	cf = fR
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != 0 {
		goto bj
	}
bk:
	f3 = cf + 1
	if f3 != ag {
		aM = aM + cd&510
		ce = ce + ah<<3
		cf = f3
		goto bi
	}
	goto bd
bj:
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(ag<<(uint(fQ)%32)+10933312+cf<<2))))
	ai = ce
	fS = aM
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ai)))
	fU = ai + ah<<(uint(fQ)%32)
	n1 = int64(*(*uint32)(unsafe.Add(a, uint32(fU))))
	kL = n1 * n0
	cg = base.I32_wrap_i64(int64(uint64(kL*4236238847&4294967295*8380417+kL) >> 32))
	ch = 8380417
	fV = cg - ch
	D = -1
	ci = 31
	cj = fV & (cg ^ D) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cj
	fW = cj ^ D
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fW
	fX = fV&fW | cg&cj
	ck = fT + fX
	fY = ck - ch
	cl = fY & (ck ^ D) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cl
	fZ = cl ^ D
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fZ
	*(*int32)(unsafe.Add(a, uint32(ai))) = fZ&fY | ck&cl
	cm = fT - fX
	f0 = cm + ch
	cn = cm & (f0 ^ D) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cn
	f1 = cn ^ D
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(fU))) = f1&cm | f0&cn
	f2 = fS + 1
	if uint32(f2) < uint32(ah+aM) {
		ai = ai + 4
		fS = f2
		goto bl
	}
	goto bk
U:
	aO = co
	cr = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = cr + cq
	*(*uint16)(unsafe.Add(a, uint32(c)+1344)) = uint16(lO)
	lP = m.G0
	aj = lP - 640
	m.G0 = aj
	m.StepsLeft = b - 1
	lQ = Fn8451(m, g, lN, 0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	lS = Fn8457(m, g, c+1280, 66)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if lS != 1 {
		goto f
	}
	lU = base.B2i32(aH == 524288)
	if aH == 524288 {
		goto bn
	}
	aP = 576
bo:
	m.StepsLeft = b - 1
	lV = Fn8462(m, g, aj, aP)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 1 {
		goto f
	}
	lX = m.G0
	E = lX - 16
	m.G0 = E
	if aP < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aj
	if aH == 524288 {
		goto bp
	}
	aX = E + 8
	l7 = m.G0
	q = l7 - 16
	l8 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cz = l8
	aY = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cz) < 9 {
		goto g
	}
	gs = 9
	gt = cz - gs
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = gt
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + gs
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = 131072
	gu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gv = 262143
	gw = gu & gv
	gx = a0 - gw
	a1 = 31
	cB = gx >> (uint(a1) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cB
	a2 = -1
	gy = cB ^ a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gy
	a3 = aO + aY
	a4 = 8511489
	*(*int32)(unsafe.Add(a, uint32(a3))) = gy&gx | cB&(a4-gw)
	gz = cA<<14&245760 | int32(uint32(gu)>>18)
	gA = a0 - gz
	cC = gA >> (uint(a1) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cC
	gB = cC ^ a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gB
	gC = 4
	*(*int32)(unsafe.Add(a, uint32(a3+gC))) = gB&gA | cC&(a4-gz)
	gD = int32(uint32(cA)>>(uint(gC)%32)) & gv
	gE = a0 - gD
	cD = gE >> (uint(a1) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cD
	gF = cD ^ a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = gF&gE | cD&(a4-gD)
	gG = l9<<10 | int32(uint32(cA)>>22)
	gH = a0 - gG
	cE = gH >> (uint(a1) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cE
	gI = cE ^ a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = gI&gH | cE&(a4-gG)
	if uint32(aY) < 1008 {
		cz = gt
		aY = aY + 16
		goto bq
	}
g:
	m.G0 = E + 16
f:
	m.StepsLeft = b - 1
	Fn6422(m, aj, 640)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	m.G0 = aj + 640
	gJ = cr + 1
	if f != gJ {
		aO = aO + 1024
		cr = gJ
		goto bm
	}
	goto V
bn:
	aP = 640
	goto bo
bp:
	aQ = E + 8
	lY = m.G0
	p = lY - 16
	lZ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cs = lZ
	ct = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cs) < 10 {
		goto bs
	}
	f7 = 10
	f8 = cs - f7
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = f8
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + f7
	l6 = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = 524288
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ga = 1048575
	gb = f9 & ga
	gc = aS - gb
	aT = 31
	cv = gc >> (uint(aT) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cv
	aU = -1
	gd = cv ^ aU
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gd
	aV = aO + ct
	aW = 8904705
	*(*int32)(unsafe.Add(a, uint32(aV))) = gd&gc | cv&(aW-gb)
	ge = 12
	gf = cu<<(uint(ge)%32)&1044480 | int32(uint32(f9)>>20)
	gg = aS - gf
	cw = gg >> (uint(aT) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cw
	gh = cw ^ aU
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gh
	gi = 4
	*(*int32)(unsafe.Add(a, uint32(aV+gi))) = gh&gg | cw&(aW-gf)
	gj = 8
	gk = int32(uint32(cu)>>(uint(gj)%32)) & ga
	gl = aS - gk
	cx = gl >> (uint(aT) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cx
	gm = cx ^ aU
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(aV+gj))) = gm&gl | cx&(aW-gk)
	gn = l6<<(uint(gi)%32) | int32(uint32(cu)>>28)
	gp = aS - gn
	cy = gp >> (uint(aT) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cy
	gq = cy ^ aU
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gq
	*(*int32)(unsafe.Add(a, uint32(aV+ge))) = gq&gp | cy&(aW-gn)
	gr = ct + 16
	if gr != 1024 {
		cs = f8
		ct = gr
		goto br
	}
bs:
	goto g
W:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+1256))
	base.MemoryCopy(m, mc, co, cp)
	goto X
Y:
	gK = 0
	gL = gK
	cF = gK
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+1256))
	mf = m.G0
	F = mf - 16
	cG = 256
	ak = 1
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(cG) >> 1)
	if 0 < ak {
		goto bv
	}
bw:
	g0 = ak << 1
	if g0 < 256 {
		cG = al
		ak = g0
		goto bu
	}
	g1 = gL + 1
	mg = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if uint32(g1) < uint32(mg) {
		gL = g1
		cF = cF + 1024
		goto bt
	}
	goto Z
bv:
	gM = 2
	gN = 0
	a5 = gN
	cH = me + cF
	cI = gN
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al != 0 {
		goto by
	}
bz:
	gZ = cI + 1
	if gZ != ak {
		a5 = a5 + cG&510
		cH = cH + al<<3
		cI = gZ
		goto bx
	}
	goto bw
by:
	oa = int64(*(*uint32)(unsafe.Add(a, uint32(ak<<(uint(gM)%32)+10933312+cI<<2))))
	am = cH
	gO = a5
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(am)))
	gQ = am + al<<(uint(gM)%32)
	ob = int64(*(*uint32)(unsafe.Add(a, uint32(gQ))))
	kM = ob * oa
	cJ = base.I32_wrap_i64(int64(uint64(kM*4236238847&4294967295*8380417+kM) >> 32))
	cK = 8380417
	gR = cJ - cK
	G = -1
	cL = 31
	cM = gR & (cJ ^ G) >> (uint(cL) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cM
	gS = cM ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = gS
	gT = gR&gS | cJ&cM
	cN = gP + gT
	gU = cN - cK
	cO = gU & (cN ^ G) >> (uint(cL) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cO
	gV = cO ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(am))) = gV&gU | cN&cO
	cP = gP - gT
	gW = cP + cK
	cQ = cP & (gW ^ G) >> (uint(cL) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cQ
	gX = cQ ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = gX
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gX&cP | gW&cQ
	gY = gO + 1
	if uint32(gY) < uint32(al+a5) {
		am = am + 4
		gO = gY
		goto bA
	}
	goto bz
aa:
	g2 = 0
	g3 = g2
	cR = g2
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	g4 = mj + cR
	mk = m.G0
	H = mk - 16
	cS = 256
	I = 1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(uint32(cS) >> 1)
	if cT != 0 {
		goto bD
	}
	c1 = I << 1
bE:
	if c1 < 256 {
		cS = cT
		I = c1
		goto bC
	}
	c2 = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = g4 + c2
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(hj))))
	c3 = base.I32_wrap_i64(int64(uint64(kO*8395782&4294967294*8380417+kO*41978) >> 32))
	hk = c3 - 8380417
	hl = -1
	c4 = hk & (c3 ^ hl) >> 31
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c4
	hm = c4 ^ hl
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hm
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk&hm | c3&c4
	hn = c2 + 4
	if hn != 1024 {
		c2 = hn
		goto bF
	}
	ho = g3 + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	if uint32(ho) < uint32(mm) {
		g3 = ho
		cR = cR + 1024
		goto bB
	}
	goto ab
bD:
	g5 = 2
	g6 = I << 1
	g7 = 0
	a6 = g7
	cU = g4
	cV = g7
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cS&510<<(uint(g5)%32)+10933312+(cV^-1)<<2)))
	an = cU
	g8 = a6
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = an + I<<(uint(g5)%32)
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(an)))
	cW = ha + hb
	cX = 8380417
	hc = cW - cX
	a7 = -1
	hd = 31
	cY = hc & (cW ^ a7) >> (uint(hd) % 32)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cY
	he = cY ^ a7
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(an))) = he&hc | cY&cW
	kN = base.I64_extend_i32_u(hb-ha+cX) * base.I64_extend_i32_u(8380417-ml)
	cZ = base.I32_wrap_i64(int64(uint64(kN*4236238847&4294967295*8380417+kN) >> 32))
	hf = cZ - cX
	c0 = hf & (cZ ^ a7) >> (uint(hd) % 32)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c0
	hg = c0 ^ a7
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(g9))) = hg&hf | c0&cZ
	hh = g8 + 1
	if hh < I+a6 {
		an = an + 4
		g8 = hh
		goto bH
	}
	hi = cV + 1
	if hi != cT {
		a6 = a6 + g6
		cU = cU + I<<3
		cV = hi
		goto bG
	}
	c1 = g6
	goto bE
ac:
	hp = 0
	hq = hp
	a8 = hp
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	mp = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	a9 = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(a9+(mo+a8))))
	hr = mq + 127
	hs = int32(uint32(hr) >> 7)
	if uint32(hr) <= 8285311 {
		goto bK
	}
	ht = 0
bL:
	if n == 261888 {
		goto bM
	}
	hu = ht
bN:
	*(*int32)(unsafe.Add(a, uint32(a9+(mp+a8)))) = hu
	hv = a9 + 4
	if hv != 1024 {
		a9 = hv
		goto bJ
	}
	hw = hq + 1
	mr = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	if uint32(hw) < uint32(mr) {
		hq = hw
		a8 = a8 + 1024
		goto bI
	}
	goto ad
bK:
	ht = int32(uint32(hs*11275+8388608) >> 24)
	goto bL
bM:
	hu = int32(uint32(hs*1025+2097152)>>22) & 15
	goto bN
af:
	hy = 2
	hz = 0
	ba = hz
	c6 = w
	c7 = hz
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != 0 {
		goto bP
	}
bQ:
	hL = c7 + 1
	if hL != ao {
		ba = ba + c5&510
		c6 = c6 + ap<<3
		c7 = hL
		goto bO
	}
	goto ag
bP:
	oc = int64(*(*uint32)(unsafe.Add(a, uint32(ao<<(uint(hy)%32)+10933312+c7<<2))))
	aq = c6
	hA = ba
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aq)))
	hC = aq + ap<<(uint(hy)%32)
	od = int64(*(*uint32)(unsafe.Add(a, uint32(hC))))
	kP = od * oc
	c8 = base.I32_wrap_i64(int64(uint64(kP*4236238847&4294967295*8380417+kP) >> 32))
	c9 = 8380417
	hD = c8 - c9
	L = -1
	da = 31
	db = hD & (c8 ^ L) >> (uint(da) % 32)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = db
	hE = db ^ L
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hE
	hF = hD&hE | c8&db
	dc = hB + hF
	hG = dc - c9
	dd = hG & (dc ^ L) >> (uint(da) % 32)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	hH = dd ^ L
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hH
	*(*int32)(unsafe.Add(a, uint32(aq))) = hH&hG | dc&dd
	de = hB - hF
	hI = de + c9
	df = de & (hI ^ L) >> (uint(da) % 32)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = df
	hJ = df ^ L
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hC))) = hJ&de | hI&df
	hK = hA + 1
	if uint32(hK) < uint32(ap+ba) {
		aq = aq + 4
		hA = hK
		goto bR
	}
	goto bQ
ah:
	hN = f
	bb = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = *(*int32)(unsafe.Add(a, uint32(c)+1256))
	mI = m.G0
	hO = mI - 16
	ar = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = int64(*(*uint32)(unsafe.Add(a, uint32(w+ar))))
	of = int64(*(*uint32)(unsafe.Add(a, uint32(bb+x+ar))))
	kQ = oe * of
	dg = base.I32_wrap_i64(int64(uint64(kQ*4236238847&4294967295*8380417+kQ) >> 32))
	hP = dg - 8380417
	hQ = -1
	dh = hP & (dg ^ hQ) >> 31
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = dh
	hR = dh ^ hQ
	*(*int32)(unsafe.Add(a, uint32(hO)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(mH+bb+ar))) = hP&hR | dg&dh
	hS = ar + 4
	if hS != 1024 {
		ar = hS
		goto bT
	}
	hT = hN - 1
	if hT != 0 {
		hN = hT
		bb = bb + 1024
		goto bS
	}
	goto ai
aj:
	hU = 0
	hV = hU
	di = hU
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+1256))
	hW = mK + di
	mL = m.G0
	N = mL - 16
	dj = 256
	O = 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(uint32(dj) >> 1)
	if dk != 0 {
		goto bW
	}
	ds = O << 1
bX:
	if ds < 256 {
		dj = dk
		O = ds
		goto bV
	}
	dt = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = hW + dt
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(ib))))
	du = base.I32_wrap_i64(int64(uint64(kS*8395782&4294967294*8380417+kS*41978) >> 32))
	ic = du - 8380417
	id = -1
	dv = ic & (du ^ id) >> 31
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dv
	ie = dv ^ id
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ie
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic&ie | du&dv
	ig = dt + 4
	if ig != 1024 {
		dt = ig
		goto bY
	}
	ih = hV + 1
	mN = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if uint32(ih) < uint32(mN) {
		hV = ih
		di = di + 1024
		goto bU
	}
	goto ak
bW:
	hX = 2
	hY = O << 1
	hZ = 0
	bc = hZ
	dl = hW
	dm = hZ
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dj&510<<(uint(hX)%32)+10933312+(dm^-1)<<2)))
	as = dl
	h0 = bc
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = as + O<<(uint(hX)%32)
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(as)))
	dn = h2 + h3
	do = 8380417
	h4 = dn - do
	bd = -1
	h5 = 31
	dp = h4 & (dn ^ bd) >> (uint(h5) % 32)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dp
	h6 = dp ^ bd
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = h6
	*(*int32)(unsafe.Add(a, uint32(as))) = h6&h4 | dp&dn
	kR = base.I64_extend_i32_u(h3-h2+do) * base.I64_extend_i32_u(8380417-mM)
	dq = base.I32_wrap_i64(int64(uint64(kR*4236238847&4294967295*8380417+kR) >> 32))
	h7 = dq - do
	dr = h7 & (dq ^ bd) >> (uint(h5) % 32)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dr
	h8 = dr ^ bd
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = h8
	*(*int32)(unsafe.Add(a, uint32(h1))) = h8&h7 | dr&dq
	h9 = h0 + 1
	if h9 < O+bc {
		as = as + 4
		h0 = h9
		goto b0
	}
	ia = dm + 1
	if ia != dk {
		bc = bc + hY
		dl = dl + O<<3
		dm = ia
		goto bZ
	}
	ds = hY
	goto bX
al:
	dw = aN
	ii = d
	dx = X
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = m.G0
	ij = mO - 16
	at = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = int64(*(*uint32)(unsafe.Add(a, uint32(w+at))))
	oh = int64(*(*uint32)(unsafe.Add(a, uint32(dx+at))))
	kT = og * oh
	dy = base.I32_wrap_i64(int64(uint64(kT*4236238847&4294967295*8380417+kT) >> 32))
	ik = dy - 8380417
	il = -1
	dz = ik & (dy ^ il) >> 31
	*(*int32)(unsafe.Add(a, uint32(ij)+8)) = dz
	im = dz ^ il
	*(*int32)(unsafe.Add(a, uint32(ij)+12)) = im
	*(*int32)(unsafe.Add(a, uint32(dw+at))) = ik&im | dy&dz
	in = at + 4
	if in != 1024 {
		at = in
		goto b2
	}
	io = 1024
	ip = ii - 1
	if ip != 0 {
		dw = dw + io
		ii = ip
		dx = dx + io
		goto b1
	}
	iq = d
	be = aN
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = m.G0
	P = mP - 16
	dA = 256
	Q = 1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(uint32(dA) >> 1)
	if dB != 0 {
		goto b5
	}
	dJ = Q << 1
b6:
	if dJ < 256 {
		dA = dB
		Q = dJ
		goto b4
	}
	dK = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = be + dK
	kV = int64(*(*uint32)(unsafe.Add(a, uint32(iF))))
	dL = base.I32_wrap_i64(int64(uint64(kV*8395782&4294967294*8380417+kV*41978) >> 32))
	iG = dL - 8380417
	iH = -1
	dM = iG & (dL ^ iH) >> 31
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dM
	iI = dM ^ iH
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = iI
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG&iI | dL&dM
	iJ = dK + 4
	if iJ != 1024 {
		dK = iJ
		goto b7
	}
	iK = iq - 1
	if iK != 0 {
		iq = iK
		be = be + 1024
		goto b3
	}
	goto am
b5:
	ir = 2
	is = Q << 1
	it = 0
	bf = it
	dC = be
	dD = it
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dA&510<<(uint(ir)%32)+10933312+(dD^-1)<<2)))
	au = dC
	iu = bf
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = au + Q<<(uint(ir)%32)
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(au)))
	dE = iw + ix
	dF = 8380417
	iy = dE - dF
	bg = -1
	iz = 31
	dG = iy & (dE ^ bg) >> (uint(iz) % 32)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dG
	iA = dG ^ bg
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = iA
	*(*int32)(unsafe.Add(a, uint32(au))) = iA&iy | dG&dE
	kU = base.I64_extend_i32_u(ix-iw+dF) * base.I64_extend_i32_u(8380417-mQ)
	dH = base.I32_wrap_i64(int64(uint64(kU*4236238847&4294967295*8380417+kU) >> 32))
	iB = dH - dF
	dI = iB & (dH ^ bg) >> (uint(iz) % 32)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dI
	iC = dI ^ bg
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = iC
	*(*int32)(unsafe.Add(a, uint32(iv))) = iC&iB | dI&dH
	iD = iu + 1
	if iD < Q+bf {
		au = au + 4
		iu = iD
		goto b9
	}
	iE = dD + 1
	if iE != dB {
		bf = bf + is
		dC = dC + Q<<3
		dD = iE
		goto b8
	}
	dJ = is
	goto b6
an:
	mR = *(*int32)(unsafe.Add(a, uint32(c)+1256))
	dN = mR
	dO = co
	iL = 0
	dP = bM
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = *(*int32)(unsafe.Add(a, uint32(av+dN)))
	mT = *(*int32)(unsafe.Add(a, uint32(av+dO)))
	dQ = mS + mT
	iM = dQ - 8380417
	iN = -1
	dR = iM & (dQ ^ iN) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = dR
	iO = dR ^ iN
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = iO
	*(*int32)(unsafe.Add(a, uint32(av+dP))) = iO&iM | dR&dQ
	iP = av + 4
	if iP != 1024 {
		av = iP
		goto cb
	}
	dS = 1024
	iQ = iL + 1
	if iQ != f {
		dN = dN + dS
		dO = dO + dS
		iL = iQ
		dP = dP + dS
		goto ca
	}
	goto ao
ap:
	mU = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	dT = mU
	dU = mV
	iS = 0
	dV = aN
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aw+dU)))
	mX = *(*int32)(unsafe.Add(a, uint32(aw+dV)))
	dW = mW - mX
	iT = dW + 8380417
	iU = -1
	dX = dW & (iT ^ iU) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = dX
	iV = dX ^ iU
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = iV
	*(*int32)(unsafe.Add(a, uint32(aw+dT))) = iV&dW | dX&iT
	iW = aw + 4
	if iW != 1024 {
		aw = iW
		goto cd
	}
	dY = 1024
	iX = iS + 1
	if iX != iR {
		dT = dT + dY
		dU = dU + dY
		iS = iX
		dV = dV + dY
		goto cc
	}
	goto aq
ar:
	iY = 0
	iZ = iY
	d0 = iY
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	d1 = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = d1 + (mZ + d0)
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = i1 + 127
	i3 = int32(uint32(i2) >> 7)
	i4 = 0
	if uint32(i2) <= 8285311 {
		goto cg
	}
	i5 = i4
ch:
	if n == 261888 {
		goto ci
	}
	i6 = i5
cj:
	i7 = i1 - i6*n<<1
	if 4190208 < i7 {
		goto ck
	}
	i8 = i4
cl:
	*(*int32)(unsafe.Add(a, uint32(i0))) = i8 + i7
	i9 = d1 + 4
	if i9 != 1024 {
		d1 = i9
		goto cf
	}
	ja = iZ + 1
	jb = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	if uint32(ja) < uint32(jb) {
		iZ = ja
		d0 = d0 + 1024
		goto ce
	}
	bh = jb
	goto as
cg:
	i5 = int32(uint32(i3*11275+8388608) >> 24)
	goto ch
ci:
	i6 = int32(uint32(i3*1025+2097152)>>22) & 15
	goto cj
ck:
	i8 = -8380417
	goto cl
at:
	jc = dZ
	d2 = bM
	jd = 0
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 0
	ax = jc
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d3+d2)))
	je = 31
	d4 = (4190208 - bi | bi) >> (uint(je) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = d4
	jf = -1
	jg = d4 ^ jf
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = jg
	bj = bi&jg | d4&(8380417-bi)
	d5 = (ax - bj ^ bj | (ax ^ bj) ^ ax) >> (uint(je) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = d5
	jh = d5 ^ jf
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = jh
	d6 = jh&ax | d5&bj
	ji = d3 + 4
	if ji != 1024 {
		d3 = ji
		ax = d6
		goto cn
	}
	jj = jd + 1
	if jj != f {
		jc = d6
		d2 = d2 + 1024
		jd = jj
		goto cm
	}
	bk = d6
	goto au
av:
	bm = 0
	goto ay
m:
	cq = f + cq
	goto T
az:
	ju = d
	bn = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	m2 = m.G0
	jv = m2 - 16
	az = 0
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(w+az))))
	oj = int64(*(*uint32)(unsafe.Add(a, uint32(bn+Z+az))))
	kW = oi * oj
	eg = base.I32_wrap_i64(int64(uint64(kW*4236238847&4294967295*8380417+kW) >> 32))
	jw = eg - 8380417
	jx = -1
	eh = jw & (eg ^ jx) >> 31
	*(*int32)(unsafe.Add(a, uint32(jv)+8)) = eh
	jy = eh ^ jx
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = jy
	*(*int32)(unsafe.Add(a, uint32(m1+bn+az))) = jw&jy | eg&eh
	jz = az + 4
	if jz != 1024 {
		az = jz
		goto cp
	}
	jA = ju - 1
	if jA != 0 {
		ju = jA
		bn = bn + 1024
		goto co
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	jB = m3
	goto aA
aB:
	j0 = 0
	goto aH
aE:
	jF = 2
	jG = S << 1
	jH = 0
	bo = jH
	el = jE
	em = jH
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ej&510<<(uint(jF)%32)+10933312+(em^-1)<<2)))
	aA = el
	jI = bo
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = aA + S<<(uint(jF)%32)
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(aA)))
	en = jK + jL
	eo = 8380417
	jM = en - eo
	bp = -1
	jN = 31
	ep = jM & (en ^ bp) >> (uint(jN) % 32)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ep
	jO = ep ^ bp
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jO
	*(*int32)(unsafe.Add(a, uint32(aA))) = jO&jM | ep&en
	kX = base.I64_extend_i32_u(jL-jK+eo) * base.I64_extend_i32_u(8380417-m6)
	eq = base.I32_wrap_i64(int64(uint64(kX*4236238847&4294967295*8380417+kX) >> 32))
	jP = eq - eo
	er = jP & (eq ^ bp) >> (uint(jN) % 32)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = er
	jQ = er ^ bp
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jQ
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jQ&jP | er&eq
	jR = jI + 1
	if jR < S+bo {
		aA = aA + 4
		jI = jR
		goto cr
	}
	jS = em + 1
	if jS != ek {
		bo = bo + jG
		el = el + S<<3
		em = jS
		goto cq
	}
	es = jG
	goto aF
aI:
	j1 = 0
	ew = aN
	ex = bL
	bq = j1
	j2 = j1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	T = 0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(T+(m7+bq))))
	na = m.G0
	br = na - 16
	nb = *(*int32)(unsafe.Add(a, uint32(T+(m8+bq))))
	nc = *(*int32)(unsafe.Add(a, uint32(ew+T)))
	bs = nb - nc
	j3 = 31
	ey = bs & (-8380418 - bs) >> (uint(j3) % 32)
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ey
	ez = -1
	j4 = ey ^ ez
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = j4
	j5 = 8380417
	j6 = j4&bs | ey&(bs+j5)
	eA = m9 + j6
	j7 = eA - j5
	eB = j7 & (eA ^ ez) >> (uint(j3) % 32)
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = eB
	j8 = eB ^ ez
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = j8
	j9 = 127
	ka = j8&j7 | eB&eA + j9
	kb = 7
	kc = int32(uint32(ka) >> (uint(kb) % 32))
	kd = 1025
	ke = 2097152
	kf = 22
	kg = 15
	eC = j6 + j9
	if n == 261888 {
		kj = base.B2i32(int32(uint32(kc*kd+ke)>>(uint(kf)%32))&kg != int32(uint32(int32(uint32(eC)>>(uint(kb)%32))*kd+ke)>>(uint(kf)%32))&kg)
		goto cu
	}
	if uint32(ka) <= 8285311 {
		goto cv
	}
	kh = 0
cw:
	if uint32(eC) <= 8285311 {
		goto cx
	}
	ki = 0
cy:
	kj = base.B2i32(kh != ki)
cu:
	*(*int32)(unsafe.Add(a, uint32(ex+T))) = kj
	kk = T + 4
	if kk != 1024 {
		T = kk
		goto ct
	}
	eD = 1024
	kl = j2 + 1
	if kl != d {
		ew = ew + eD
		ex = ex + eD
		bq = bq + eD
		j2 = kl
		goto cs
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	eE = nd
	goto aJ
cv:
	kh = int32(uint32(kc*11275+8388608) >> 24)
	goto cw
cx:
	ki = int32(uint32(int32(uint32(eC)>>7)*11275+8388608) >> 24)
	goto cy
aK:
	ne = *(*int32)(unsafe.Add(a, uint32(c)+1264))
	km = bt
	eF = ne
	kn = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = 0
	aB = km
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(eG+eF)))
	ko = 31
	eH = (4190208 - bu | bu) >> (uint(ko) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = eH
	kp = -1
	kq = eH ^ kp
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = kq
	bv = bu&kq | eH&(8380417-bu)
	eI = (aB - bv ^ bv | (aB ^ bv) ^ aB) >> (uint(ko) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = eI
	kr = eI ^ kp
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = kr
	eJ = kr&aB | eI&bv
	ks = eG + 4
	if ks != 1024 {
		eG = ks
		aB = eJ
		goto cA
	}
	kt = kn + 1
	if kt != eE {
		km = eJ
		eF = eF + 1024
		kn = kt
		goto cz
	}
	bw = eJ
	goto aL
aM:
	ku = 0
	eK = v + (d*(bJ|cp+5120) + f*3072)
	kv = bt
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 0
	kw = kv
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = eL + eK
	nf = *(*int32)(unsafe.Add(a, uint32(bx+1036)))
	ng = *(*int32)(unsafe.Add(a, uint32(bx+1032)))
	nh = *(*int32)(unsafe.Add(a, uint32(bx+1028)))
	kx = 1024
	ni = *(*int32)(unsafe.Add(a, uint32(bx+kx)))
	eM = nf + (ng + (nh + (ni + kw)))
	ky = eL + 16
	if ky != kx {
		eL = ky
		kw = eM
		goto cC
	}
	kz = ku + 1
	if kz != d {
		ku = kz
		eK = eK + 1024
		kv = eM
		goto cB
	}
	by = eM
	goto aN
aO:
	eO = -1
	goto aP
e:
	m.StepsLeft = b - 1
	nJ = Fn6711(m, l)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(k)+56))
	m.StepsLeft = b - 1
	Fn6422(m, l1, nL)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	eU = bz
	goto n
aQ:
	if nk == 524288 {
		goto cD
	}
	kA = 5311
cE:
	eP = 0
	kB = bz
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	nu = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, nt+eP, l)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu == 0 {
		goto e
	}
	kC = kB + 1
	nw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(kC) < uint32(nw) {
		eP = eP + 1024
		kB = kC
		goto cF
	}
	goto aR
cD:
	kA = 5310
	goto cE
aS:
	nA = *(*int32)(unsafe.Add(a, uint32(l)+28))
	base.MemoryFill(m, nA, int32(0), eR)
	goto aT
aU:
	kE = 0
	eS = kE
	kF = kE
	eT = nx
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = eT
	bB = 0
	bC = kF
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if nB != 0 {
		goto cI
	}
	bD = bC
cJ:
	nD = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	if nD != 0 {
		goto cK
	}
	bE = bD
cL:
	kH = bB + 2
	if kH != 256 {
		bA = bA + 8
		bB = kH
		bC = bE
		goto cH
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*uint8)(unsafe.Add(a, uint32(nG+kD+eS))) = uint8(bE)
	kI = eS + 1
	if kI != eQ {
		eS = kI
		kF = bE
		eT = eT + 1024
		goto cG
	}
	goto aV
cI:
	nC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*uint8)(unsafe.Add(a, uint32(nC+bC))) = uint8(bB)
	bD = bC + 1
	goto cJ
cK:
	nE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kG = 1
	nF = bB + kG
	*(*uint8)(unsafe.Add(a, uint32(nE+bD))) = uint8(nF)
	bE = bD + kG
	goto cL
z:
	m.StepsLeft = b - 1
	Fn11763(m, e4, aG, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	bG = bF
	goto d
t:
	nT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+56))
	*(*int32)(unsafe.Add(a, uint32(l2))) = nU
	goto u
}
func Fn11377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, bY, an, h, i, j, ao, ap, aq, bZ, ar, b0, n, c, b, b1 int32
	var d, e, b2, f, b3, g, b4, as, o, b5, b6, b7, b8, at, p, b9 int32
	var ca, cb, cc, au, av, aw, cd, ax, ay, ce, az, q, cf, cg, ch, ci int32
	var aA, r, cj, ck, cl, cm, aB, s, cn, co, cp, cq, aC, aD, cr, aE int32
	var cs, aF, t, ct, cu, cv, cw, aG, u, cx, cy, cz, cA, aH, v, cB int32
	var cC, cD, cE, aI, aJ, cF, aK, cG, aL, w, cH, cI, cJ, cK, aM, x int32
	var cL, cM, cN, cO, aN, y, cP, cQ, cR, cS, aO, aP, cT, aQ, cU, aR int32
	var z, cV, cW, cX, cY, aS, A, cZ, c0, c1, c2, aT, B, c3, c4, c5 int32
	var c6, aU, aV, c7, aW, c8, aX, C, c9, da, db, dc, aY, D, dd, de int32
	var df, dg, aZ, E, dh, di, dj, dk, a0, a1, dl, a2, dm, a3, F, dn int32
	var do, dp, dq, a4, G, dr, ds, dt, du, a5, H, dv, dw, dx, dy, a6 int32
	var a7, dz, a8, dA, a9, I, dB, dC, dD, dE, ba, J, dF, dG, dH, dI int32
	var bb, K, dJ, dK, dL, dM, bc, bd, dN, be, dO, bf, L, dP, dQ, dR int32
	var dS, bg, N, dT, dU, dV, dW, bh, O, dX, dY, dZ, d0, bi, bj, d1 int32
	var bk, d2, bl, P, d3, d4, d5, d6, bm, Q, d7, d8, d9, ea, bn, R int32
	var eb, ec, ed, ee, bo, bp, ef, bq, eg, br, S, eh, ei, ej, ek, bs int32
	var T, el, em, en, eo, bt, U, ep, eq, er, es, bu, bv, et, bw, eu int32
	var bx, V, ev, ew, ex, ey, by, W, ez, eA, eB, eC, bz, X, eD, eE int32
	var eF, eG, bA, bB, eH, bC, eI, bD, Y, eJ, eK, eL, eM, bE, Z, eN int32
	var eO, eP, eQ, bF, aa, eR, eS, eT, eU, bG, bH, eV, bI, eW, bJ, ab int32
	var eX, eY, eZ, e0, bK, ac, e1, e2, e3, e4, bL, ad, e5, e6, e7, e8 int32
	var bM, bN, e9, bO, fa, bP, ae, fb, fc, fd, fe, bQ, af, ff, fg, fh int32
	var fi, bR, ag, fj, fk, fl, fm, bS, k, fn, ah, fo, fp, l, fq, fr int32
	var fs, bT, ai, ft, fu, fv, fw, bU, aj, fx, fy, fz, fA, bV, ak, fB int32
	var fC, fD, fE, bW, al, fF, fG, fH, am, fI, fJ, fK int32
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 24
	i = 16711935
	j = 8
	ao = base.I32_rotr(an, h)&i | base.I32_rotr(an&i, j)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = base.I32_rotr(ap, h)&i | base.I32_rotr(ap&i, j)
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = aq ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = ao ^ (ar ^ b0)
	c = 6
	b = 1020
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(c)%32))&b)+uint32(_consts[19])))
	d = 255
	e = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(n&d<<(uint(e)%32))+uint32(_consts[20])))
	f = 14
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[21])))
	g = 22
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[22])))
	as = b1 ^ b2 ^ b3 ^ b4
	o = as + ar
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[19])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o&d<<(uint(e)%32))+uint32(_consts[20])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[21])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[22])))
	at = b5 ^ b6 ^ b7 ^ b8
	p = at + as
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ca = *(*int32)(unsafe.Add(a, uint32(p&d<<(uint(e)%32))+uint32(_consts[20])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[22])))
	au = b9 ^ ca ^ cb ^ cc
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = au ^ (base.I32_rotr(av&i, j) | base.I32_rotr(av, h)&i)
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = at + au ^ (base.I32_rotr(ax&i, j) | base.I32_rotr(ax, h)&i)
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	az = ay ^ ce
	q = aw ^ cd ^ az
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cg = *(*int32)(unsafe.Add(a, uint32(q&d<<(uint(e)%32))+uint32(_consts[20])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aA = cf ^ cg ^ ch ^ ci
	r = aA + az
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ck = *(*int32)(unsafe.Add(a, uint32(r&d<<(uint(e)%32))+uint32(_consts[20])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aB = cj ^ ck ^ cl ^ cm
	s = aB + aA
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[19])))
	co = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[20])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aC = cn ^ co ^ cp ^ cq
	aD = aC ^ ao
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aE = aC + aB ^ aq
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aF = aE ^ cs
	t = aD ^ cr ^ aF
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cu = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[20])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aG = ct ^ cu ^ cv ^ cw
	u = aG + aF
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cy = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[20])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aH = cx ^ cy ^ cz ^ cA
	v = aH + aG
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cC = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[20])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aI = cB ^ cC ^ cD ^ cE
	aJ = aI ^ aw
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aK = aI + aH ^ ay
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aL = aK ^ cG
	w = aJ ^ cF ^ aL
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cI = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[20])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aM = cH ^ cI ^ cJ ^ cK
	x = aM + aL
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cM = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[20])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aN = cL ^ cM ^ cN ^ cO
	y = aN + aM
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cQ = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[20])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aO = cP ^ cQ ^ cR ^ cS
	aP = aO ^ aD
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aQ = aO + aN ^ aE
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aR = aQ ^ cU
	z = aP ^ cT ^ aR
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cW = *(*int32)(unsafe.Add(a, uint32(z&d<<(uint(e)%32))+uint32(_consts[20])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aS = cV ^ cW ^ cX ^ cY
	A = aS + aR
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(c)%32))&b)+uint32(_consts[19])))
	c0 = *(*int32)(unsafe.Add(a, uint32(A&d<<(uint(e)%32))+uint32(_consts[20])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[21])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aT = cZ ^ c0 ^ c1 ^ c2
	B = aT + aS
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(c)%32))&b)+uint32(_consts[19])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B&d<<(uint(e)%32))+uint32(_consts[20])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[21])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aU = c3 ^ c4 ^ c5 ^ c6
	aV = aU ^ aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aW = aU + aT ^ aK
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aX = aW ^ c8
	C = aV ^ c7 ^ aX
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(c)%32))&b)+uint32(_consts[19])))
	da = *(*int32)(unsafe.Add(a, uint32(C&d<<(uint(e)%32))+uint32(_consts[20])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aY = c9 ^ da ^ db ^ dc
	D = aY + aX
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(c)%32))&b)+uint32(_consts[19])))
	de = *(*int32)(unsafe.Add(a, uint32(D&d<<(uint(e)%32))+uint32(_consts[20])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aZ = dd ^ de ^ df ^ dg
	E = aZ + aY
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(c)%32))&b)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(E&d<<(uint(e)%32))+uint32(_consts[20])))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a0 = dh ^ di ^ dj ^ dk
	a1 = a0 ^ aP
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	a2 = a0 + aZ ^ aQ
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	a3 = a2 ^ dm
	F = a1 ^ dl ^ a3
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(c)%32))&b)+uint32(_consts[19])))
	do = *(*int32)(unsafe.Add(a, uint32(F&d<<(uint(e)%32))+uint32(_consts[20])))
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a4 = dn ^ do ^ dp ^ dq
	G = a4 + a3
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ds = *(*int32)(unsafe.Add(a, uint32(G&d<<(uint(e)%32))+uint32(_consts[20])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[21])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a5 = dr ^ ds ^ dt ^ du
	H = a5 + a4
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dw = *(*int32)(unsafe.Add(a, uint32(H&d<<(uint(e)%32))+uint32(_consts[20])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a6 = dv ^ dw ^ dx ^ dy
	a7 = a6 ^ aV
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	a8 = a6 + a5 ^ aW
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	a9 = a8 ^ dA
	I = a7 ^ dz ^ a9
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dC = *(*int32)(unsafe.Add(a, uint32(I&d<<(uint(e)%32))+uint32(_consts[20])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&b)+uint32(_consts[22])))
	ba = dB ^ dC ^ dD ^ dE
	J = ba + a9
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dG = *(*int32)(unsafe.Add(a, uint32(J&d<<(uint(e)%32))+uint32(_consts[20])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bb = dF ^ dG ^ dH ^ dI
	K = bb + ba
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dK = *(*int32)(unsafe.Add(a, uint32(K&d<<(uint(e)%32))+uint32(_consts[20])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bc = dJ ^ dK ^ dL ^ dM
	bd = bc ^ a1
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	be = bc + bb ^ a2
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	bf = be ^ dO
	L = bd ^ dN ^ bf
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L&d<<(uint(e)%32))+uint32(_consts[20])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bg = dP ^ dQ ^ dR ^ dS
	N = bg + bf
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dU = *(*int32)(unsafe.Add(a, uint32(N&d<<(uint(e)%32))+uint32(_consts[20])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bh = dT ^ dU ^ dV ^ dW
	O = bh + bg
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dY = *(*int32)(unsafe.Add(a, uint32(O&d<<(uint(e)%32))+uint32(_consts[20])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[21])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bi = dX ^ dY ^ dZ ^ d0
	bj = bi ^ a7
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bk = bi + bh ^ a8
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	bl = bk ^ d2
	P = bj ^ d1 ^ bl
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(c)%32))&b)+uint32(_consts[19])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P&d<<(uint(e)%32))+uint32(_consts[20])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[21])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bm = d3 ^ d4 ^ d5 ^ d6
	Q = bm + bl
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(c)%32))&b)+uint32(_consts[19])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q&d<<(uint(e)%32))+uint32(_consts[20])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bn = d7 ^ d8 ^ d9 ^ ea
	R = bn + bm
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ec = *(*int32)(unsafe.Add(a, uint32(R&d<<(uint(e)%32))+uint32(_consts[20])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bo = eb ^ ec ^ ed ^ ee
	bp = bo ^ bd
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bq = bo + bn ^ be
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	br = bq ^ eg
	S = bp ^ ef ^ br
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ei = *(*int32)(unsafe.Add(a, uint32(S&d<<(uint(e)%32))+uint32(_consts[20])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bs = eh ^ ei ^ ej ^ ek
	T = bs + br
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(c)%32))&b)+uint32(_consts[19])))
	em = *(*int32)(unsafe.Add(a, uint32(T&d<<(uint(e)%32))+uint32(_consts[20])))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bt = el ^ em ^ en ^ eo
	U = bt + bs
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eq = *(*int32)(unsafe.Add(a, uint32(U&d<<(uint(e)%32))+uint32(_consts[20])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&b)+uint32(_consts[21])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bu = ep ^ eq ^ er ^ es
	bv = bu ^ bj
	et = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	bw = bu + bt ^ bk
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	bx = bw ^ eu
	V = bv ^ et ^ bx
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ew = *(*int32)(unsafe.Add(a, uint32(V&d<<(uint(e)%32))+uint32(_consts[20])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&b)+uint32(_consts[22])))
	by = ev ^ ew ^ ex ^ ey
	W = by + bx
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eA = *(*int32)(unsafe.Add(a, uint32(W&d<<(uint(e)%32))+uint32(_consts[20])))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bz = ez ^ eA ^ eB ^ eC
	X = bz + by
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eE = *(*int32)(unsafe.Add(a, uint32(X&d<<(uint(e)%32))+uint32(_consts[20])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bA = eD ^ eE ^ eF ^ eG
	bB = bA ^ bp
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	bC = bA + bz ^ bq
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bD = bC ^ eI
	Y = bB ^ eH ^ bD
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eK = *(*int32)(unsafe.Add(a, uint32(Y&d<<(uint(e)%32))+uint32(_consts[20])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bE = eJ ^ eK ^ eL ^ eM
	Z = bE + bD
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eO = *(*int32)(unsafe.Add(a, uint32(Z&d<<(uint(e)%32))+uint32(_consts[20])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bF = eN ^ eO ^ eP ^ eQ
	aa = bF + bE
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eS = *(*int32)(unsafe.Add(a, uint32(aa&d<<(uint(e)%32))+uint32(_consts[20])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bG = eR ^ eS ^ eT ^ eU
	bH = bG ^ bv
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	bI = bG + bF ^ bw
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bJ = bI ^ eW
	ab = bH ^ eV ^ bJ
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(ab&d<<(uint(e)%32))+uint32(_consts[20])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(f)%32))&b)+uint32(_consts[21])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bK = eX ^ eY ^ eZ ^ e0
	ac = bK + bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(c)%32))&b)+uint32(_consts[19])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac&d<<(uint(e)%32))+uint32(_consts[20])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(f)%32))&b)+uint32(_consts[21])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bL = e1 ^ e2 ^ e3 ^ e4
	ad = bL + bK
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(c)%32))&b)+uint32(_consts[19])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ad&d<<(uint(e)%32))+uint32(_consts[20])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(f)%32))&b)+uint32(_consts[21])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bM = e5 ^ e6 ^ e7 ^ e8
	bN = bM ^ bB
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	bO = bM + bL ^ bC
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bP = bO ^ fa
	ae = bN ^ e9 ^ bP
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fc = *(*int32)(unsafe.Add(a, uint32(ae&d<<(uint(e)%32))+uint32(_consts[20])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bQ = fb ^ fc ^ fd ^ fe
	af = bQ + bP
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fg = *(*int32)(unsafe.Add(a, uint32(af&d<<(uint(e)%32))+uint32(_consts[20])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bR = ff ^ fg ^ fh ^ fi
	ag = bR + bQ
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag&d<<(uint(e)%32))+uint32(_consts[20])))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bS = fj ^ fk ^ fl ^ fm
	k = bS ^ bH
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(k)
	fn = int32(uint32(k) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(fn)
	ah = 16
	fo = int32(uint32(k) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(fo)
	fp = int32(uint32(k) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(fp)
	l = bR + bS ^ bI
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(l)
	fq = int32(uint32(l) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(fq)
	fr = int32(uint32(l) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(fr)
	fs = int32(uint32(l) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(fs)
	bT = l ^ bX
	ai = bT ^ (k ^ bY)
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai&d<<(uint(e)%32))+uint32(_consts[20])))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bU = ft ^ fu ^ fv ^ fw
	aj = bU + bT
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj&d<<(uint(e)%32))+uint32(_consts[20])))
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bV = fx ^ fy ^ fz ^ fA
	ak = bV + bU
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fC = *(*int32)(unsafe.Add(a, uint32(ak&d<<(uint(e)%32))+uint32(_consts[20])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bW = fB ^ fC ^ fD ^ fE
	al = bW ^ bN
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(al)
	fF = int32(uint32(al) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(fF)
	fG = int32(uint32(al) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(fG)
	fH = int32(uint32(al) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(fH)
	am = bV + bW ^ bO
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(am)
	fI = int32(uint32(am) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(fI)
	fJ = int32(uint32(am) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(fJ)
	fK = int32(uint32(am) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(fK)
	return
}
func Fn11378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, bY, an, h, i, j, ao, ap, aq, bZ, ar, b0, n, c, b, b1 int32
	var d, e, b2, f, b3, g, b4, as, o, b5, b6, b7, b8, at, p, b9 int32
	var ca, cb, cc, au, av, aw, cd, ax, ay, ce, az, q, cf, cg, ch, ci int32
	var aA, r, cj, ck, cl, cm, aB, s, cn, co, cp, cq, aC, aD, cr, aE int32
	var cs, aF, t, ct, cu, cv, cw, aG, u, cx, cy, cz, cA, aH, v, cB int32
	var cC, cD, cE, aI, aJ, cF, aK, cG, aL, w, cH, cI, cJ, cK, aM, x int32
	var cL, cM, cN, cO, aN, y, cP, cQ, cR, cS, aO, aP, cT, aQ, cU, aR int32
	var z, cV, cW, cX, cY, aS, A, cZ, c0, c1, c2, aT, B, c3, c4, c5 int32
	var c6, aU, aV, c7, aW, c8, aX, C, c9, da, db, dc, aY, D, dd, de int32
	var df, dg, aZ, E, dh, di, dj, dk, a0, a1, dl, a2, dm, a3, F, dn int32
	var do, dp, dq, a4, G, dr, ds, dt, du, a5, H, dv, dw, dx, dy, a6 int32
	var a7, dz, a8, dA, a9, I, dB, dC, dD, dE, ba, J, dF, dG, dH, dI int32
	var bb, K, dJ, dK, dL, dM, bc, bd, dN, be, dO, bf, L, dP, dQ, dR int32
	var dS, bg, N, dT, dU, dV, dW, bh, O, dX, dY, dZ, d0, bi, bj, d1 int32
	var bk, d2, bl, P, d3, d4, d5, d6, bm, Q, d7, d8, d9, ea, bn, R int32
	var eb, ec, ed, ee, bo, bp, ef, bq, eg, br, S, eh, ei, ej, ek, bs int32
	var T, el, em, en, eo, bt, U, ep, eq, er, es, bu, bv, et, bw, eu int32
	var bx, V, ev, ew, ex, ey, by, W, ez, eA, eB, eC, bz, X, eD, eE int32
	var eF, eG, bA, bB, eH, bC, eI, bD, Y, eJ, eK, eL, eM, bE, Z, eN int32
	var eO, eP, eQ, bF, aa, eR, eS, eT, eU, bG, bH, eV, bI, eW, bJ, ab int32
	var eX, eY, eZ, e0, bK, ac, e1, e2, e3, e4, bL, ad, e5, e6, e7, e8 int32
	var bM, bN, e9, bO, fa, bP, ae, fb, fc, fd, fe, bQ, af, ff, fg, fh int32
	var fi, bR, ag, fj, fk, fl, fm, bS, k, fn, ah, fo, fp, l, fq, fr int32
	var fs, bT, ai, ft, fu, fv, fw, bU, aj, fx, fy, fz, fA, bV, ak, fB int32
	var fC, fD, fE, bW, al, fF, fG, fH, am, fI, fJ, fK int32
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 24
	i = 16711935
	j = 8
	ao = base.I32_rotr(an, h)&i | base.I32_rotr(an&i, j)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = base.I32_rotr(ap, h)&i | base.I32_rotr(ap&i, j)
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	ar = aq ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	n = ao ^ (ar ^ b0)
	c = 6
	b = 1020
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(c)%32))&b)+uint32(_consts[19])))
	d = 255
	e = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(n&d<<(uint(e)%32))+uint32(_consts[20])))
	f = 14
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[21])))
	g = 22
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[22])))
	as = b1 ^ b2 ^ b3 ^ b4
	o = as + ar
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[19])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o&d<<(uint(e)%32))+uint32(_consts[20])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[21])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[22])))
	at = b5 ^ b6 ^ b7 ^ b8
	p = at + as
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ca = *(*int32)(unsafe.Add(a, uint32(p&d<<(uint(e)%32))+uint32(_consts[20])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[22])))
	au = b9 ^ ca ^ cb ^ cc
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = au ^ (base.I32_rotr(av&i, j) | base.I32_rotr(av, h)&i)
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = at + au ^ (base.I32_rotr(ax&i, j) | base.I32_rotr(ax, h)&i)
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	az = ay ^ ce
	q = aw ^ cd ^ az
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cg = *(*int32)(unsafe.Add(a, uint32(q&d<<(uint(e)%32))+uint32(_consts[20])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aA = cf ^ cg ^ ch ^ ci
	r = aA + az
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ck = *(*int32)(unsafe.Add(a, uint32(r&d<<(uint(e)%32))+uint32(_consts[20])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aB = cj ^ ck ^ cl ^ cm
	s = aB + aA
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[19])))
	co = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[20])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aC = cn ^ co ^ cp ^ cq
	aD = aC ^ ao
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	aE = aC + aB ^ aq
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	aF = aE ^ cs
	t = aD ^ cr ^ aF
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cu = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[20])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aG = ct ^ cu ^ cv ^ cw
	u = aG + aF
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cy = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[20])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aH = cx ^ cy ^ cz ^ cA
	v = aH + aG
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cC = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[20])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aI = cB ^ cC ^ cD ^ cE
	aJ = aI ^ aw
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aK = aI + aH ^ ay
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	aL = aK ^ cG
	w = aJ ^ cF ^ aL
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cI = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[20])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aM = cH ^ cI ^ cJ ^ cK
	x = aM + aL
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cM = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[20])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aN = cL ^ cM ^ cN ^ cO
	y = aN + aM
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cQ = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[20])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aO = cP ^ cQ ^ cR ^ cS
	aP = aO ^ aD
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	aQ = aO + aN ^ aE
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aR = aQ ^ cU
	z = aP ^ cT ^ aR
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(c)%32))&b)+uint32(_consts[19])))
	cW = *(*int32)(unsafe.Add(a, uint32(z&d<<(uint(e)%32))+uint32(_consts[20])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[21])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aS = cV ^ cW ^ cX ^ cY
	A = aS + aR
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(c)%32))&b)+uint32(_consts[19])))
	c0 = *(*int32)(unsafe.Add(a, uint32(A&d<<(uint(e)%32))+uint32(_consts[20])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[21])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aT = cZ ^ c0 ^ c1 ^ c2
	B = aT + aS
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(c)%32))&b)+uint32(_consts[19])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B&d<<(uint(e)%32))+uint32(_consts[20])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[21])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aU = c3 ^ c4 ^ c5 ^ c6
	aV = aU ^ aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aW = aU + aT ^ aK
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	aX = aW ^ c8
	C = aV ^ c7 ^ aX
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(c)%32))&b)+uint32(_consts[19])))
	da = *(*int32)(unsafe.Add(a, uint32(C&d<<(uint(e)%32))+uint32(_consts[20])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aY = c9 ^ da ^ db ^ dc
	D = aY + aX
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(c)%32))&b)+uint32(_consts[19])))
	de = *(*int32)(unsafe.Add(a, uint32(D&d<<(uint(e)%32))+uint32(_consts[20])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[22])))
	aZ = dd ^ de ^ df ^ dg
	E = aZ + aY
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(c)%32))&b)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(E&d<<(uint(e)%32))+uint32(_consts[20])))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a0 = dh ^ di ^ dj ^ dk
	a1 = a0 ^ aP
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	a2 = a0 + aZ ^ aQ
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	a3 = a2 ^ dm
	F = a1 ^ dl ^ a3
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(c)%32))&b)+uint32(_consts[19])))
	do = *(*int32)(unsafe.Add(a, uint32(F&d<<(uint(e)%32))+uint32(_consts[20])))
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a4 = dn ^ do ^ dp ^ dq
	G = a4 + a3
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ds = *(*int32)(unsafe.Add(a, uint32(G&d<<(uint(e)%32))+uint32(_consts[20])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[21])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a5 = dr ^ ds ^ dt ^ du
	H = a5 + a4
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dw = *(*int32)(unsafe.Add(a, uint32(H&d<<(uint(e)%32))+uint32(_consts[20])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&b)+uint32(_consts[22])))
	a6 = dv ^ dw ^ dx ^ dy
	a7 = a6 ^ aV
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	a8 = a6 + a5 ^ aW
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	a9 = a8 ^ dA
	I = a7 ^ dz ^ a9
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dC = *(*int32)(unsafe.Add(a, uint32(I&d<<(uint(e)%32))+uint32(_consts[20])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&b)+uint32(_consts[22])))
	ba = dB ^ dC ^ dD ^ dE
	J = ba + a9
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dG = *(*int32)(unsafe.Add(a, uint32(J&d<<(uint(e)%32))+uint32(_consts[20])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bb = dF ^ dG ^ dH ^ dI
	K = bb + ba
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dK = *(*int32)(unsafe.Add(a, uint32(K&d<<(uint(e)%32))+uint32(_consts[20])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bc = dJ ^ dK ^ dL ^ dM
	bd = bc ^ a1
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	be = bc + bb ^ a2
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	bf = be ^ dO
	L = bd ^ dN ^ bf
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L&d<<(uint(e)%32))+uint32(_consts[20])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bg = dP ^ dQ ^ dR ^ dS
	N = bg + bf
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dU = *(*int32)(unsafe.Add(a, uint32(N&d<<(uint(e)%32))+uint32(_consts[20])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[21])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bh = dT ^ dU ^ dV ^ dW
	O = bh + bg
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(c)%32))&b)+uint32(_consts[19])))
	dY = *(*int32)(unsafe.Add(a, uint32(O&d<<(uint(e)%32))+uint32(_consts[20])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[21])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bi = dX ^ dY ^ dZ ^ d0
	bj = bi ^ a7
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	bk = bi + bh ^ a8
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	bl = bk ^ d2
	P = bj ^ d1 ^ bl
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(c)%32))&b)+uint32(_consts[19])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P&d<<(uint(e)%32))+uint32(_consts[20])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[21])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bm = d3 ^ d4 ^ d5 ^ d6
	Q = bm + bl
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(c)%32))&b)+uint32(_consts[19])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q&d<<(uint(e)%32))+uint32(_consts[20])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bn = d7 ^ d8 ^ d9 ^ ea
	R = bn + bm
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ec = *(*int32)(unsafe.Add(a, uint32(R&d<<(uint(e)%32))+uint32(_consts[20])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bo = eb ^ ec ^ ed ^ ee
	bp = bo ^ bd
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bq = bo + bn ^ be
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	br = bq ^ eg
	S = bp ^ ef ^ br
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ei = *(*int32)(unsafe.Add(a, uint32(S&d<<(uint(e)%32))+uint32(_consts[20])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bs = eh ^ ei ^ ej ^ ek
	T = bs + br
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(c)%32))&b)+uint32(_consts[19])))
	em = *(*int32)(unsafe.Add(a, uint32(T&d<<(uint(e)%32))+uint32(_consts[20])))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bt = el ^ em ^ en ^ eo
	U = bt + bs
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eq = *(*int32)(unsafe.Add(a, uint32(U&d<<(uint(e)%32))+uint32(_consts[20])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&b)+uint32(_consts[21])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bu = ep ^ eq ^ er ^ es
	bv = bu ^ bj
	et = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	bw = bu + bt ^ bk
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bx = bw ^ eu
	V = bv ^ et ^ bx
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(c)%32))&b)+uint32(_consts[19])))
	ew = *(*int32)(unsafe.Add(a, uint32(V&d<<(uint(e)%32))+uint32(_consts[20])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&b)+uint32(_consts[21])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&b)+uint32(_consts[22])))
	by = ev ^ ew ^ ex ^ ey
	W = by + bx
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eA = *(*int32)(unsafe.Add(a, uint32(W&d<<(uint(e)%32))+uint32(_consts[20])))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bz = ez ^ eA ^ eB ^ eC
	X = bz + by
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eE = *(*int32)(unsafe.Add(a, uint32(X&d<<(uint(e)%32))+uint32(_consts[20])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bA = eD ^ eE ^ eF ^ eG
	bB = bA ^ bp
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bC = bA + bz ^ bq
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bD = bC ^ eI
	Y = bB ^ eH ^ bD
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eK = *(*int32)(unsafe.Add(a, uint32(Y&d<<(uint(e)%32))+uint32(_consts[20])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bE = eJ ^ eK ^ eL ^ eM
	Z = bE + bD
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eO = *(*int32)(unsafe.Add(a, uint32(Z&d<<(uint(e)%32))+uint32(_consts[20])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bF = eN ^ eO ^ eP ^ eQ
	aa = bF + bE
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eS = *(*int32)(unsafe.Add(a, uint32(aa&d<<(uint(e)%32))+uint32(_consts[20])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(f)%32))&b)+uint32(_consts[21])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bG = eR ^ eS ^ eT ^ eU
	bH = bG ^ bv
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bI = bG + bF ^ bw
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bJ = bI ^ eW
	ab = bH ^ eV ^ bJ
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(c)%32))&b)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(ab&d<<(uint(e)%32))+uint32(_consts[20])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(f)%32))&b)+uint32(_consts[21])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bK = eX ^ eY ^ eZ ^ e0
	ac = bK + bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(c)%32))&b)+uint32(_consts[19])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac&d<<(uint(e)%32))+uint32(_consts[20])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(f)%32))&b)+uint32(_consts[21])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bL = e1 ^ e2 ^ e3 ^ e4
	ad = bL + bK
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(c)%32))&b)+uint32(_consts[19])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ad&d<<(uint(e)%32))+uint32(_consts[20])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(f)%32))&b)+uint32(_consts[21])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bM = e5 ^ e6 ^ e7 ^ e8
	bN = bM ^ bB
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bO = bM + bL ^ bC
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bP = bO ^ fa
	ae = bN ^ e9 ^ bP
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fc = *(*int32)(unsafe.Add(a, uint32(ae&d<<(uint(e)%32))+uint32(_consts[20])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bQ = fb ^ fc ^ fd ^ fe
	af = bQ + bP
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fg = *(*int32)(unsafe.Add(a, uint32(af&d<<(uint(e)%32))+uint32(_consts[20])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bR = ff ^ fg ^ fh ^ fi
	ag = bR + bQ
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag&d<<(uint(e)%32))+uint32(_consts[20])))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bS = fj ^ fk ^ fl ^ fm
	k = bS ^ bH
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(k)
	fn = int32(uint32(k) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(fn)
	ah = 16
	fo = int32(uint32(k) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(fo)
	fp = int32(uint32(k) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(fp)
	l = bR + bS ^ bI
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(l)
	fq = int32(uint32(l) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(fq)
	fr = int32(uint32(l) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(fr)
	fs = int32(uint32(l) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(fs)
	bT = l ^ bX
	ai = bT ^ (k ^ bY)
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai&d<<(uint(e)%32))+uint32(_consts[20])))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bU = ft ^ fu ^ fv ^ fw
	aj = bU + bT
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj&d<<(uint(e)%32))+uint32(_consts[20])))
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bV = fx ^ fy ^ fz ^ fA
	ak = bV + bU
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(c)%32))&b)+uint32(_consts[19])))
	fC = *(*int32)(unsafe.Add(a, uint32(ak&d<<(uint(e)%32))+uint32(_consts[20])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(f)%32))&b)+uint32(_consts[21])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[22])))
	bW = fB ^ fC ^ fD ^ fE
	al = bW ^ bN
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(al)
	fF = int32(uint32(al) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(fF)
	fG = int32(uint32(al) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(fG)
	fH = int32(uint32(al) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(fH)
	am = bV + bW ^ bO
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(am)
	fI = int32(uint32(am) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(fI)
	fJ = int32(uint32(am) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(fJ)
	fK = int32(uint32(am) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(fK)
	return
}
func Fn13012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cK, i, f, cL, cM, cN, g, cO, L, a0, cP, a1, a2, cQ, a3 int32
	var cR, cS, d, an, a4, cT, cU, cV, cW, e, ao, a5, cX, c, a6, a7 int32
	var ap, cY, cZ, c0, aq, c1, a8, a9, c2, ba, c3, N, c4, c5, c6, c7 int32
	var bb, ar, as, at, bc, c8, c9, da, bd, be, h, db, dc, bf, bg, O int32
	var dd, bh, de, bi, df, bj, bk, dg, x, au, dh, di, dj, dk, y, k int32
	var dl, P, bl, dm, u, dn, bm, v, av, do, bn, bo, dp, aw, ax, bp int32
	var dq, dr, ay, ds, dt, du, dv, z, bq, az, dw, dx, br, dy, dz, bs int32
	var dA, bt, dB, dC, bu, dD, bv, bw, dE, dF, bx, dG, aA, dH, dI, dJ int32
	var dK, A, by, aB, dL, bz, dM, dN, dO, Q, bA, bB, bC, R, dP, dQ int32
	var dR, dS, dT, aC, dU, bD, dV, bE, dW, bF, bG, dX, S, dY, dZ, bH int32
	var d0, d1, d2, d3, T, U, aD, d4, bI, bJ, d5, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, d6, B, V, aE, bS, d7, bT, aF, d8, d9, ea, eb, C int32
	var bU, bV, bW, j, ec, aG, aH, aI, W, p, aJ, ed, bX, bY, ee, bZ int32
	var ef, eg, eh, ei, b0, ej, ek, aK, el, r, aL, em, b1, b2, en, aM int32
	var aN, b3, eo, ep, eq, b4, aO, er, es, et, eu, D, b5, b6, ev, X int32
	var aP, ew, ex, ey, ez, E, Y, eA, aQ, eB, eC, eD, Z, eE, eF, eG int32
	var eH, eI, eJ, b7, b8, eK, eL, eM, eN, eO, b9, eP, eQ, n, aR, aS int32
	var aT, eR, eS, eT, eU, F, ca, aU, eV, cb, eW, eX, eY, aa, cc, cd int32
	var ab, eZ, e0, e1, e2, e3, ce, q, e4, e5, e6, G, cf, e7, e8, e9 int32
	var H, cg, ac, fa, ch, ci, I, ad, ae, cj, af, ck, ag, cl, fb, cm int32
	var cn, fc, w, aV, fd, co, cp, fe, cq, ff, fg, fh, fi, cr, fj, fk int32
	var s, fl, fm, fn, fo, ah, fp, cs, fq, ai, fr, fs, ct, cu, aW, ft int32
	var fu, fv, fw, J, fx, fy, fz, aX, fA, cv, cw, cx, cy, aY, fB, cz int32
	var fC, fD, fE, aj, cA, cB, ak, fF, fG, fH, fI, fJ, cC, al, cD, fK int32
	var fL, fM, fN, K, cE, aZ, fO, cF, fP, fQ, fR, am, cG, fS, fT, fU int32
	var fV, cH, fW, l, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, o, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv int32
	var cI, cJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = di, dt, dy, dB, dI, dM, dY, d0, d2, d9, es, ex, eK, eN, eS, eW
	_, _, _, _, _, _, _, _, _ = fu, fy, fC, fL, fP, f8, ga, gq, gs
	t = 0
	cK = m.G0
	i = cK - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	m.StepsLeft = b - 1
	cM = Fn13019(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	g = Fn13020(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a0 == 176 {
		goto F
	}
	a1 = a0
G:
	a2 = a1 & 255
	if a2 != 177 {
		goto H
	}
	a3 = L
I:
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	d = cS
J:
	an = d << 2
	cI = base.I64_extend_i32_u(an)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cV = Fn12235(m, cI)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e = cV
L:
	ao = 0
	if base.B2i32(e == ao)|base.B2i32(an == ao) == ao {
		goto M
	}
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+83)))
	if cX == 0 {
		goto O
	}
	l = a5
P:
	if e == 0 {
		goto h
	}
	if l == 0 {
		goto p
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)+364))
	if uint32(fX) <= uint32(e) {
		goto q
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(fY) <= uint32(e) {
		goto Q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+360))
	if uint32(e) < uint32(f0) {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = f1
	*(*int32)(unsafe.Add(a, uint32(l)+344)) = e
h:
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if uint32(ge) <= uint32(g) {
		goto s
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(gf) <= uint32(g) {
		goto R
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)+360))
	if uint32(g) < uint32(gh) {
		goto s
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = gi
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = g
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
F:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	a1 = cP
	goto G
H:
	if a2 != 139 {
		d = 1
		goto J
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	a3 = cQ
	goto I
K:
	m.StepsLeft = b - 1
	cT = Fn12249(m, a4, cI)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = cT
	goto L
M:
	base.MemoryFill(m, e, int32(0), an)
	goto N
O:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = base.B2i32(l2 != l3)
	if l2 != l3 {
		goto S
	}
	a7 = 0
T:
	m.StepsLeft = b - 1
	ap = Fn13021(m, l0, l1, 3, a7, e, i+4)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c0 = cZ & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c0)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aq == 176 {
		goto U
	}
	a8 = aq
V:
	a9 = a8 & 255
	if a9 != 177 {
		goto W
	}
	ba = f
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c3)))
	if N != 1 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	c4 = Fn13007(m, l0, f, i+8)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	h = c4
k:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dc = db&65407 | cL&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dc)
	switch ap - 1 {
	case 0:
		j = h
		goto d
	default:
	case 4:
		goto aa
	}
	if d == 1 {
		goto ab
	}
	m.StepsLeft = b - 1
	d2 = Fn12832(m, c, 97, h, d, 0, g, d)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d <= 0 {
		goto ac
	}
t:
	T = h
ad:
	U = 0
	aD = e
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if U != d4 {
		goto af
	}
	bI = U + 1
	if d != bI {
		U = bI
		aD = aD + 4
		goto ae
	}
	j = T
d:
	if l2 != l3 {
		goto ag
	}
	aH = 0
	aI = l2
ah:
	if 0 < d {
		goto ai
	}
aj:
	if ap == 1 {
		goto ak
	}
	if a6 == 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	eP = Fn12429(m, c, 28, b9, 0, j, d)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	n = b9
	aR = eP
u:
	if d != 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aS == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eR <= aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aT + 1
	eU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	F = eU + aT*20
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(F))) = 52
l:
	if l2 != l3 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eV <= aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aU + 1
	eY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aa = eY + aU*20
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(aa))) = 9
v:
	if aH == 0 {
		goto w
	}
	cd = aH ^ -1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if eZ+e0 < 0 {
		goto ao
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(e2+cd<<2))) = e3
w:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+112))
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if base.B2i32(d != 1)|base.B2i32(ap != 4) == 0 {
		goto ap
	}
	if ce <= q {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = e9 + q*20
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H))) = 35
	ac = q
ar:
	if 2 <= d {
		goto as
	}
	if d <= 0 {
		cw = l2
		cx = ac
		cy = t
		goto at
	}
	I = l2
	ad = ac
	ae = t
m:
	cj = l0 + 132
	af = e
	ck = d
	ag = 8
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cl == 0 {
		goto av
	}
	cn = cl - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cn)
	fc = *(*int32)(unsafe.Add(a, uint32(cj+cn&255<<2)))
	w = fc
aw:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aV == 139 {
		s = f
		goto n
	}
	if aV == 176 {
		goto ax
	}
	co = aV
ay:
	cp = co & 255
	if cp != 177 {
		goto az
	}
	cq = f
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg < 2 {
		s = f
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fh == 139 {
		goto aB
	}
	cr = f
aC:
	fj = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+ag)))
	s = fk
n:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if fl&16 == 0 {
		goto aD
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fm&2 != 0 {
		goto aE
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(fo+ag)))
	if ah != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	cs = Fn12452(m, l0, s)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if cs != 0 {
		ct = cs
		goto aH
	}
	ai = ah
o:
	m.StepsLeft = b - 1
	fr = Fn12452(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = fr
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ft <= aW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aW + 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = fw + aW*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J))) = 95
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	fy = Fn12832(m, c, 53, fx+j, I, w, ct, -2)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aX) {
		goto x
	}
	fA = aX + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(cj+aX<<2))) = w
x:
	cv = ck - 1
	if cv != 0 {
		af = af + 4
		ck = cv
		ag = ag + 16
		goto au
	}
	cw = I
	cx = ad
	cy = ae
at:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fB <= aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aY + 1
	fE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = fE + aY*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(aj))) = 9
aL:
	if cy == 0 {
		goto y
	}
	cB = cw ^ -1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if fF+fG < 0 {
		goto aM
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(fJ+cB<<2))) = cC
	al = cC
aN:
	cD = cx + 1
	fK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fK <= al {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	K = fN + al*20
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K))) = 39
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fO <= aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	fR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = fR + aZ*20
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(am))) = 9
y:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+83)))
	if fU != 0 {
		goto aR
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cH = fV + aR*20
aS:
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = fS
f:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = fW
	goto P
S:
	a7 = i + 12
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	if aq == 139 {
		goto aT
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bb + N
	ar = bb + 1
	if N <= 0 {
		h = ar
		goto k
	}
	as = 8
	at = ar
	bc = N
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+as)))
	m.StepsLeft = b - 1
	Fn12964(m, l0, c9, at)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		as = as + 16
		at = at + bd
		bc = be
		goto aU
	}
	h = ar
	goto k
U:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a8 = c1
	goto V
W:
	if a9 != 139 {
		goto Z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = c2
	goto X
aT:
	m.StepsLeft = b - 1
	c6 = Fn13006(m, l0, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	h = c6
	goto k
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = bf - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bg
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bh = Fn12452(m, l0, dd)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if l2 == l3 {
		k = 0
		goto z
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bi == 0 {
		goto aV
	}
	bk = bi - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bk)
	dg = *(*int32)(unsafe.Add(a, uint32(l0+bk&255<<2)+132))
	x = dg
aW:
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dh <= au {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au + 1
	dk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	y = dk + au*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y))) = 103
	k = x
z:
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 < dl {
		goto aY
	}
aZ:
	if k == 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dH <= aA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aA + 1
	dK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	A = dK + aA*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A))) = 51
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dL <= aB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aB + 1
	dO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Q = dO + aB*20
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(Q))) = 9
A:
	bB = 0
	bC = bB - bf
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+64))
	dQ = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if dP+dQ < bB {
		goto a3
	}
	dS = *(*int32)(unsafe.Add(a, uint32(R)+72))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(dS+bC<<2))) = dT
a4:
	if k == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aC) {
		goto f
	}
	dU = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dU)
	*(*int32)(unsafe.Add(a, uint32(l0+aC<<2)+132)) = k
	goto f
aV:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bj = df + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bj
	x = bj
	goto aW
aX:
	m.StepsLeft = b - 1
	di = Fn12428(m, c, 103, h, h, x)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	k = x
	goto z
aY:
	P = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = O + 8 + P<<4
	dm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	u = Fn13007(m, l0, dm, i)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	bm = bl
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(bm)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 2 <= uint32(av-173) {
		goto a7
	}
	bm = v + 12
	goto a6
b:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if bq == 0 {
		goto B
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(az) {
		goto B
	}
	dw = az + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(l0+132+az<<2))) = bq
B:
	if a6 == 0 {
		goto a8
	}
a9:
	if h == u {
		goto ba
	}
	br = 54
bb:
	m.StepsLeft = b - 1
	dy = Fn12832(m, c, br, h, bg, u, bh, -2)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bs <= 0 {
		goto C
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = bs
	bw = dA
bc:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dF = base.I32_extend8_s(bw)
	*(*uint16)(unsafe.Add(a, uint32(dE+bv*20-18))) = uint16(dF)
C:
	bx = P + 1
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if bx < dG {
		P = bx
		goto a5
	}
	goto aZ
a7:
	if av == 176 {
		goto bd
	}
	bn = av
be:
	bo = bn & 255
	switch bo - 154 {
	case 0, 1, 2:
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto i
	case 14:
		goto bf
	default:
	}
	if bo == 118 {
		goto b
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ds <= ay {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ay + 1
	dv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	z = dv + ay*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z))) = 103
	goto b
bf:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if dp&32 != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if aw == 0 {
		goto i
	}
	ax = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	if ax < 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bp == 0 {
		goto b
	}
	dq = int32(*(*int16)(unsafe.Add(a, uint32(aw)+34)))
	if dq <= ax {
		goto b
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ax*12)+4)))
	if dr&15 != 0 {
		goto b
	}
	goto i
bd:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bn = do
	goto be
bg:
	m.StepsLeft = b - 1
	dt = Fn12428(m, c, 103, k, u, k)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
bh:
	if h == u {
		goto bi
	}
	bt = 53
bj:
	m.StepsLeft = b - 1
	dB = Fn12832(m, c, bt, h, l2, u, bh, -2)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bu <= 0 {
		goto C
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = bu
	bw = dD | 16
	goto bc
a8:
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if dx-1 <= P {
		goto bh
	}
	goto a9
ba:
	br = 52
	goto bb
bi:
	bt = 51
	goto bj
a0:
	m.StepsLeft = b - 1
	dI = Fn12428(m, c, 51, k, l3, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto a1
a2:
	bz = 0
	m.StepsLeft = b - 1
	dM = Fn12428(m, c, 9, bz, l2, bz)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto A
a3:
	m.StepsLeft = b - 1
	Fn12980(m, R, c, bC)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto a4
j:
	V = T
	aE = e
	bS = d
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	bT = d7 + B
	aF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d8 <= aF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aF + 1
	eb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	C = eb + aF*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C))) = 81
bm:
	bV = 1
	bW = bS - bV
	if bW != 0 {
		V = V + bV
		aE = aE + 4
		bS = bW
		goto bk
	}
	j = B
	goto d
bn:
	bR = bJ - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bR)
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+bR&255<<2)+132))
	B = d6
	goto j
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bN - d
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ + d
	j = bQ
	goto d
bp:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bP + d
	B = bP + 1
	goto j
ac:
	if d == 0 {
		j = h
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d <= bN {
		goto bo
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bO + d
	j = bO + 1
	goto d
ab:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if bD < 66 {
		goto t
	}
	m.StepsLeft = b - 1
	dV = Fn12935(m, f)
	a = m.M
	b = m.StepsLeft
	if dV == bD {
		goto t
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bE == 0 {
		goto bq
	}
	bG = bE - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bG)
	dX = *(*int32)(unsafe.Add(a, uint32(l0+bG&255<<2)+132))
	S = dX
br:
	m.StepsLeft = b - 1
	dY = Fn12702(m, c, 81, h, S, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bH = 1
	m.StepsLeft = b - 1
	d0 = Fn12832(m, c, 97, S, bH, 0, g, bH)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	T = S
	goto ad
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bF = dW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bF
	S = bF
	goto br
af:
	if U == d {
		goto bs
	}
	if d == 1 {
		goto bt
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bL < d {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bL - d
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bM + d
	B = bM
	goto j
bs:
	j = T
	goto d
bt:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bJ != 0 {
		goto bn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bK
	B = bK
	goto j
bl:
	m.StepsLeft = b - 1
	d9 = Fn12428(m, c, 81, V, bT, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto bm
ag:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = ec - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aG
	aH = aG
	aI = aG
	goto ah
ai:
	W = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aJ == 176 {
		goto bv
	}
	bX = aJ
bw:
	bY = bX & 255
	if bY != 177 {
		goto bx
	}
	bZ = p
by:
	ef = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if eg < 2 {
		aK = p
		goto D
	}
	if aJ != 139 {
		goto bz
	}
bA:
	ei = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b0 = ei
bB:
	ej = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+W<<4)+8))
	aK = ek
D:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if el != 0 {
		goto f
	}
	r = aK
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 2 <= uint32(aL-173) {
		goto bD
	}
	ev = *(*int32)(unsafe.Add(a, uint32(r)+12))
	r = ev
	goto bC
bv:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bX = ed
	goto bw
bx:
	if bY != 139 {
		aK = p
		goto D
	}
	ee = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bZ = ee
	goto by
bz:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if eh != 139 {
		b0 = p
		goto bB
	}
	goto bA
bD:
	if aL == 176 {
		goto bE
	}
	b1 = aL
bF:
	b2 = b1 & 255
	switch b2 - 154 {
	case 0, 1, 2:
		goto c
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 14:
		goto bG
	default:
	}
	if b2 != 118 {
		goto g
	}
c:
	b6 = W + 1
	if b6 != d {
		W = b6
		goto bu
	}
	goto aj
g:
	eq = *(*int32)(unsafe.Add(a, uint32(e+W<<2)))
	b4 = eq + j
	aO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	er = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if er <= aO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aO + 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = eu + aO*20
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(D))) = 51
	goto c
bG:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if en&32 != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if aM == 0 {
		goto g
	}
	aN = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if aN < 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if b3 == 0 {
		goto c
	}
	eo = int32(*(*int16)(unsafe.Add(a, uint32(aM)+34)))
	if eo <= aN {
		goto c
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aN*12)+4)))
	if ep&15 != 0 {
		goto c
	}
	goto g
bE:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	b1 = em
	goto bF
bH:
	m.StepsLeft = b - 1
	es = Fn12428(m, c, 51, b4, aI, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto c
ak:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ew <= aP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = ez + aP*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E))) = 29
bJ:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eA <= Y {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Y + 1
	eD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = eD + Y*20
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+1)) = cJ
	eE = 9
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eE)
	*(*int64)(unsafe.Add(a, uint32(Z)+9)) = cJ
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	n = X
	aR = Y
	goto u
bI:
	m.StepsLeft = b - 1
	ex = Fn12428(m, c, 29, X, l2, j)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto bJ
bK:
	aQ = 0
	m.StepsLeft = b - 1
	eB = Fn12428(m, c, 9, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	n = X
	aR = eB
	goto u
al:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if eF&2 == 0 {
		goto E
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+83)))
	if eH != 0 {
		goto bL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b7 = eI + eJ*20
bM:
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if b8 <= 0 {
		goto E
	}
	m.StepsLeft = b - 1
	eK = Fn12429(m, c, 65, b8, l2, j, d)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
E:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	eN = Fn12429(m, c, 27, eM, l2, j, d)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto f
bL:
	b7 = 57637072
	goto bM
am:
	m.StepsLeft = b - 1
	eS = Fn12428(m, c, 52, aS, l2, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto l
an:
	cb = 0
	m.StepsLeft = b - 1
	eW = Fn12428(m, c, 9, cb, l2, cb)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto v
ao:
	m.StepsLeft = b - 1
	Fn12980(m, ab, c, cd)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto w
ap:
	if !(ce <= q) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
		e6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
		G = e6 + q*20
		cf = 0
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = cf
		*(*int32)(unsafe.Add(a, uint32(G)+12)) = cf
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(G))) = 31
		I = l2
		ad = q
		ae = t
		goto m
	}
	m.StepsLeft = b - 1
	e4 = Fn12428(m, c, 31, n, l2, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	I = l2
	ad = e4
	ae = t
	goto m
aq:
	m.StepsLeft = b - 1
	e7 = Fn12428(m, c, 35, n, l2, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ac = e7
	goto ar
as:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ch = 1
	ci = fa - ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ci
	I = ci
	ad = ac
	ae = ch
	goto m
av:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cm = fb + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cm
	w = cm
	goto aw
ax:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	co = fd
	goto ay
az:
	if cp != 139 {
		s = f
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cq = fe
	goto aA
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cr = fi
	goto aC
aD:
	ai = s
	goto o
aE:
	ai = s
	goto o
aF:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if fp&2 != 0 {
		ai = ah
		goto o
	}
	goto aG
aI:
	m.StepsLeft = b - 1
	fu = Fn12428(m, c, 95, n, cu, w)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto aJ
aK:
	cz = 0
	m.StepsLeft = b - 1
	fC = Fn12428(m, c, 9, cz, l3, cz)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn12980(m, ak, c, cB)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	al = fI
	goto aN
aO:
	m.StepsLeft = b - 1
	fL = Fn12428(m, c, 39, n, cD, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto aP
aQ:
	cF = 0
	m.StepsLeft = b - 1
	fP = Fn12428(m, c, 9, cF, l2, cF)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto y
aR:
	cH = 57637072
	goto aS
p:
	f4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if f4 != 0 {
		goto bN
	}
bO:
	gc = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto h
q:
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+536))
	if f2 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn12229(m, l, e)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto h
Q:
	fZ = *(*int32)(unsafe.Add(a, uint32(l)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = fZ
	*(*int32)(unsafe.Add(a, uint32(l)+352)) = e
	goto h
bN:
	f5 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	f6 = m.T0[f5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = 57636660
	f9 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = f9 - f6
	ga = 57636696
	gb = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gb - 1
	goto bO
r:
	gl = *(*int32)(unsafe.Add(a, _consts[23]))
	if gl != 0 {
		goto bP
	}
bQ:
	gu = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[gu].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto e
s:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+536))
	if gj == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn12229(m, o, g)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto e
R:
	gg = *(*int32)(unsafe.Add(a, uint32(o)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = gg
	*(*int32)(unsafe.Add(a, uint32(o)+352)) = g
	goto e
bP:
	gm = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	gn = m.T0[gm].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = 57636660
	gr = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = gr - gn
	gs = 57636696
	gt = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gt - 1
	goto bQ
}
func Fn13081(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, d, b, i, cH, ba, cI, f, q, an, w, ao, cJ, bb, bc, bd int32
	var be, bf, cK, bg, bh, ap, cL, V, n, k, cM, bi, aq, bj, bk, bl int32
	var bm, bn, bo, cN, bp, bq, br, cO, bs, ar, as, bt, bu, l, o, bv int32
	var at, cP, cQ, cR, cS, x, bw, t, cT, cU, au, bx, av, cV, by, cW int32
	var cX, cY, W, bz, bA, bB, aw, cZ, c0, c1, c2, y, u, c3, c4, c5 int32
	var c6, z, bC, bD, ax, c7, c8, c9, da, A, bE, bF, ay, db, dc, dd int32
	var de, B, az, df, aA, X, dg, aB, Y, aC, aD, dh, bG, di, dj, dk int32
	var bH, dl, dm, bI, dn, h, bJ, Z, do, dp, dq, dr, C, bK, aa, ds int32
	var aE, dt, du, dv, dw, D, bL, dx, dy, dz, bM, p, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, bN int32
	var dT, aF, E, dU, dV, dW, dX, F, aG, dY, bO, dZ, d0, d1, ab, bP int32
	var d2, d3, d4, d5, bQ, d6, d7, bR, bS, ac, d8, d9, ea, eb, ec, bT int32
	var ad, ed, ee, ef, eg, G, bU, aH, eh, ei, ej, bV, bW, bX, aI, ek int32
	var aJ, el, aK, em, aL, en, eo, ep, H, e, aM, ae, bY, aN, af, bZ int32
	var eq, b0, b1, er, g, b2, aO, es, b3, et, eu, ev, ag, b4, ew, ex int32
	var b5, b6, aP, ey, ez, eA, eB, eC, I, eD, aQ, eE, eF, eG, eH, ah int32
	var b7, b8, aR, eI, eJ, eK, eL, J, eM, b9, aS, eN, eO, eP, eQ, K int32
	var aT, eR, eS, eT, eU, L, ca, cb, cc, aU, eV, eW, eX, eY, N, cd int32
	var ce, ai, eZ, e0, e1, e2, e3, cf, e4, e5, cg, ch, aV, aj, ci, e6 int32
	var cj, ck, e7, j, v, cl, aW, e8, cm, e9, fa, fb, ak, cn, fc, co int32
	var cp, aX, fd, fe, ff, fg, O, aY, fh, fi, fj, fk, P, cq, cr, aZ int32
	var a0, fl, fm, fn, fo, Q, cs, ct, fp, cu, cv, fq, r, fr, cw, a1 int32
	var fs, ft, fu, fv, R, a2, a3, fw, fx, fy, fz, s, a4, a5, fA, a6 int32
	var fB, fC, fD, fE, S, cx, cy, a7, fF, fG, fH, fI, T, cz, cA, al int32
	var fJ, fK, fL, fM, fN, cB, a8, cC, fO, cD, cE, cF, a9, fP, fQ, fR int32
	var fS, U, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cW, c0, c4, c8, dc, du, dL, dN, dV, dZ, ee, et, ez, eF, eJ
	_, _, _, _, _, _, _, _, _, _, _, _ = eO, eS, eW, e9, fe, fi, fm, ft, fx, fC, fG, fQ
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if cH != 0 {
		goto p
	}
	H = d + 132
	e = i
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if base.B2i32(ae != 11134656)&base.B2i32(ae != 11134666) == 0 {
		goto r
	}
	if base.B2i32(ae != 11134438)&base.B2i32(ae != 11134443) != 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e5)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	aj = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ci == 0 {
		goto s
	}
	ck = ci - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ck)
	e7 = *(*int32)(unsafe.Add(a, uint32(H+ck&255<<2)))
	j = e7
t:
	v = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if cg <= 2 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+80))
	co = fc + 2
	cp = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fd <= aX {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = fg + aX*20
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O))) = 95
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fh <= aY {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = fk + aY*20
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(P))) = 136
x:
	cr = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if cg <= 1 {
		goto y
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ct == 0 {
		goto z
	}
	cv = ct - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cv)
	fq = *(*int32)(unsafe.Add(a, uint32(H+cv&255<<2)))
	r = fq
A:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+80))
	cw = fr + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fs <= a1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = fv + a1*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(R))) = 95
C:
	if cr == 11134438 {
		goto D
	}
	a2 = 108
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fw <= a3 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3 + 1
	fz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = fz + a3*20
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(a4)
G:
	if r == 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(a5) {
		goto e
	}
	fA = a5 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(H+a5<<2))) = r
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fB <= a6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = fE + a6*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S))) = 29
I:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fF <= a7 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = fI + a7*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(T))) = 95
K:
	cz = 0
	cA = cz - ch
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fK = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fJ+fK < cz {
		goto L
	}
	fM = *(*int32)(unsafe.Add(a, uint32(al)+72))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fM+cA<<2))) = fN
M:
	if j == 0 {
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(cB) {
		goto c
	}
	a8 = cB
	cC = j
N:
	fO = a8 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(H+a8<<2))) = cC
c:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cD != 0 {
		e = cD
		goto q
	}
O:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fP <= a9 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = fS + a9*20
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(U))) = 10
	m.StepsLeft = c
	return
p:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ba != 0 {
		goto Q
	}
	f = 0
R:
	q = *(*int32)(unsafe.Add(a, uint32(i)+60))
	an = *(*int32)(unsafe.Add(a, uint32(d)+64))
	w = an - 2
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ao == 0 {
		goto S
	}
	bc = ao - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bc)
	bd = bc & 255
	be = *(*int32)(unsafe.Add(a, uint32(d+bd<<2)+132))
	if bd != 0 {
		goto T
	}
	bf = be
U:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bg = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bg
	V = 0
	n = bf
	k = bg
V:
	if f == 0 {
		l = am
		o = am
		goto f
	}
	if f == 1 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aq < f {
		goto X
	}
	bj = aq - f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + f
	ar = bj
	as = bk
Y:
	if f <= ar {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bu + f
	l = bu + 1
	o = as
f:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cP <= at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cS + at*20
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(x))) = 136
ab:
	t = an - 1
	cT = *(*int32)(unsafe.Add(a, uint32(i)+48))
	m.StepsLeft = c - 1
	Fn13128(m, l0, cT, o)
	a = m.M
	c = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	au = i
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(au)+52))
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cV <= av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av + 1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = cY + av*20
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(W))) = 76
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if bA != 0 {
		au = bA
		goto ac
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ <= aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = c2 + aw*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y))) = 23
ag:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 <= u {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = c6 + u*20
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z))) = 136
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c7 <= ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 1
	da = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = da + ax*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(A))) = 55
ak:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	bF = bE - 67
	if bF == 0 {
		goto g
	}
	if bF == 19 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if az != 0 {
		goto am
	}
	h = 0
	bJ = bE
an:
	if bJ&255 != 95 {
		aa = am
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	do = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if do <= Z {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = dr + Z*20
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C))) = 54
	aa = Z
k:
	if h != 0 {
		goto ap
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY <= aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = d1 + aG*20
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(ab))) = 9
i:
	if aa == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+83)))
	if d4 != 0 {
		goto ar
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bQ = d5 + aa*20
as:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = d2
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn13129(m, l0, i, q, 0, d6)
	a = m.M
	c = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bR = 0
	bS = bR - an
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if d8+d9 < bR {
		goto at
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ec+bS<<2))) = bT
	ad = bT
au:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed <= ad {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = eg + ad*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G))) = 39
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+83)))
	if ei != 0 {
		goto ax
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = 20
	bW = ej + u*bV
	*(*int32)(unsafe.Add(a, uint32(bW-12))) = aH
	bX = bW + bV
ay:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aH
	if k == 0 {
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aI) {
		goto l
	}
	ek = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(d+aI<<2)+132)) = k
l:
	if n == 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aJ) {
		goto m
	}
	el = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(d+aJ<<2)+132)) = n
m:
	if f == 0 {
		goto d
	}
	if f == 1 {
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if f <= eo {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
d:
	m.StepsLeft = c - 1
	Fn13080(m, l0, 1)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto O
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = cI
	goto R
T:
	bh = 2
	ap = ao - bh
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ap)
	cL = *(*int32)(unsafe.Add(a, uint32(d+ap&255<<(uint(bh)%32))+132))
	V = ap
	n = be
	k = cL
	goto V
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bb = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	bf = bb
	goto U
X:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bs + f
	ar = aq
	as = bs + 1
	goto Y
aA:
	bq = 2
	br = V - bq
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(br)
	cO = *(*int32)(unsafe.Add(a, uint32(d+br&255<<(uint(bq)%32))+132))
	l = cO
	o = bn
	goto f
n:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bp = cN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bp
	l = bp
	o = bo
	goto f
aB:
	bl = V - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bl)
	bm = bl & 255
	bn = *(*int32)(unsafe.Add(a, uint32(d+bm<<2)+132))
	if bm != 0 {
		goto aA
	}
	bo = bn
	goto n
W:
	if V&255 != 0 {
		goto aB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = cM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	bo = bi
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar - f
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bt + f
	l = bt
	o = as
	goto f
aa:
	m.StepsLeft = c - 1
	cQ = Fn12428(m, b, 136, bv, n, 0)
	a = m.M
	c = m.StepsLeft
	cR = m.ExcPending
	if cR == 0 {
		goto ab
	}
a:
	m.StepsLeft = c
	return
ad:
	by = 0
	m.StepsLeft = c - 1
	cW = Fn12428(m, b, 76, by, bx, by)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = c - 1
	c0 = Fn12428(m, b, 23, q, w, bB)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ag
ah:
	m.StepsLeft = c - 1
	c4 = Fn12428(m, b, 136, q, k, 0)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	c8 = Fn12428(m, b, 55, bD, w, k)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ak
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	db = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(db <= ay) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay + 1
		de = *(*int32)(unsafe.Add(a, uint32(b)+104))
		B = de + ay*20
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(B))) = 54
		goto g
	}
	m.StepsLeft = c - 1
	dc = Fn12428(m, b, 54, n, t, k)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto g
am:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = c - 1
	X = Fn12931(m, df, aA, 1)
	a = m.M
	c = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aB = 0
	if base.B2i32(X == aB)|base.B2i32(aA <= aB) == aB {
		goto aC
	}
aD:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	h = X
	bJ = dn
	goto an
aC:
	Y = az + 8
	aC = 0
	aD = X + 20
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = c - 1
	bG = Fn12452(m, d, dh)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if bG != 0 {
		goto aF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	bH = dk
aG:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	dl = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	*(*uint8)(unsafe.Add(a, uint32(dl+aC))) = uint8(dm)
	bI = aC + 1
	if aA != bI {
		Y = Y + 16
		aC = bI
		aD = aD + 4
		goto aE
	}
	goto aD
aF:
	bH = bG
	goto aG
ao:
	m.StepsLeft = c - 1
	dp = Fn12428(m, b, 54, n, 0, k)
	a = m.M
	c = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aa = dp
	goto k
ap:
	m.StepsLeft = c - 1
	Fn13128(m, l0, q, l)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dt <= aE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = dw + aE*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = 91
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+83)))
	if dx != 0 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bN = dR + dS*20
	*(*int32)(unsafe.Add(a, uint32(bN-4))) = h
	dT = 247
	*(*uint8)(unsafe.Add(a, uint32(bN-19))) = uint8(dT)
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = aF + 1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dU <= aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = dX + aF*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = 14
	goto i
aH:
	m.StepsLeft = c - 1
	du = Fn12428(m, b, 91, l, o, f)
	a = m.M
	c = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aI
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(bL)+536))
	if dy != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	bM = dz - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(dA) <= uint32(h) {
		goto aL
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(dB) <= uint32(h) {
		goto aM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if !(uint32(h) < uint32(dD)) {
		dE = *(*int32)(unsafe.Add(a, uint32(p)+344))
		*(*int32)(unsafe.Add(a, uint32(h))) = dE
		*(*int32)(unsafe.Add(a, uint32(p)+344)) = h
		goto b
	}
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if dF != 0 {
		goto aN
	}
	dH = *(*int32)(unsafe.Add(a, _consts[23]))
	if dH != 0 {
		goto aO
	}
aP:
	dP = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = c - 1
	m.T0[dP].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = h
	goto b
aN:
	m.StepsLeft = c - 1
	Fn12229(m, p, h)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
aO:
	dI = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = c - 1
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = 57636660
	dM = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = dM - dJ
	dN = 57636696
	dO = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = dO - 1
	goto aP
aK:
	m.StepsLeft = c - 1
	dV = Fn12428(m, b, 14, E, t, E)
	a = m.M
	c = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto i
aq:
	bO = 0
	m.StepsLeft = c - 1
	dZ = Fn12428(m, b, 9, bO, t, bO)
	a = m.M
	c = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto i
ar:
	bQ = 57637072
	goto as
at:
	m.StepsLeft = c - 1
	Fn12980(m, ac, b, bS)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = eb
	goto au
av:
	m.StepsLeft = c - 1
	ee = Fn12428(m, b, 39, q, u, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[28])) = aH
	bX = 57637072
	goto ay
az:
	if l == 0 {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aK) {
		goto o
	}
	em = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d+aK<<2)+132)) = l
o:
	if o == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aL) {
		goto d
	}
	en = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(d+aL<<2)+132)) = o
	goto d
r:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aN = bY - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aN
	af = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bZ == 0 {
		goto aQ
	}
	b1 = bZ - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(b1)
	er = *(*int32)(unsafe.Add(a, uint32(H+b1&255<<2)))
	g = er
aR:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es <= aO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO + 1
	ev = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = ev + aO*20
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(ag))) = 76
aT:
	ew = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if ew == 11134656 {
		goto aU
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE <= aQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = eH + aQ*20
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967368
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI <= aR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = eL + aR*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J))) = 107
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+64))
	b9 = eM + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eN <= aS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = eQ + aS*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(K))) = 55
aZ:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eR <= aT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = eU + aT*20
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L))) = 29
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eV <= aU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU + 1
	eY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = eY + aU*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N))) = 95
a3:
	cd = 0
	ce = cd - bY
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if eZ+e0 < cd {
		goto a4
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(e2+ce<<2))) = e3
a5:
	if g == 0 {
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32(cf) < 8 {
		a8 = cf
		cC = g
		goto N
	}
	goto c
aQ:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b0 = eq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b0
	g = b0
	goto aR
aS:
	b3 = 0
	m.StepsLeft = c - 1
	et = Fn12428(m, b, 76, b3, b2, b3)
	a = m.M
	c = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aT
aU:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+80))
	b5 = ex + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ey <= aP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	eC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = eC + aP*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(I))) = 95
	m.StepsLeft = c - 1
	Fn13079(m, d, g, 2)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto j
a6:
	m.StepsLeft = c - 1
	ez = Fn12428(m, b, 95, b6, b5, g)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn13079(m, d, g, 2)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto j
aV:
	m.StepsLeft = c - 1
	eF = Fn12428(m, b, 72, 1, g, 0)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto j
aW:
	m.StepsLeft = c - 1
	eJ = Fn12428(m, b, 107, g, b8, g)
	a = m.M
	c = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = c - 1
	eO = Fn12428(m, b, 55, b9, aN, g)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = c - 1
	eS = Fn12428(m, b, 29, af, 0, g)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto a1
a2:
	m.StepsLeft = c - 1
	eW = Fn12428(m, b, 95, af, cc, cb)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn12980(m, ai, b, ce)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto a5
s:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cj = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cj
	j = cj
	goto t
u:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(e8 <= aW) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
		fb = *(*int32)(unsafe.Add(a, uint32(b)+104))
		ak = fb + aW*20
		cn = 0
		*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cn
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cn
		*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cl
		*(*int64)(unsafe.Add(a, uint32(ak))) = 76
		goto h
	}
	cm = 0
	m.StepsLeft = c - 1
	e9 = Fn12428(m, b, 76, cm, cl, cm)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto h
v:
	m.StepsLeft = c - 1
	fe = Fn12428(m, b, 95, v, co, cp)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto h
w:
	m.StepsLeft = c - 1
	fi = Fn12428(m, b, 136, v, j, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto x
y:
	if cr == 11134438 {
		goto a7
	}
	aZ = -1
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fl <= a0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = fo + a0*20
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(Q))) = 87
	goto e
a7:
	aZ = 1
	goto a8
a9:
	m.StepsLeft = c - 1
	fm = Fn12428(m, b, 87, j, aZ, 0)
	a = m.M
	c = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto e
z:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cu = fp + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cu
	r = cu
	goto A
B:
	m.StepsLeft = c - 1
	ft = Fn12428(m, b, 95, v, cw, r)
	a = m.M
	c = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto C
D:
	a2 = 107
	goto E
F:
	m.StepsLeft = c - 1
	fx = Fn12428(m, b, a2, r, j, j)
	a = m.M
	c = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = c - 1
	fC = Fn12428(m, b, 29, aj, aV, j)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = c - 1
	fG = Fn12428(m, b, 95, aj, cy, cx)
	a = m.M
	c = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = c - 1
	Fn12980(m, al, b, cA)
	a = m.M
	c = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto M
P:
	m.StepsLeft = c - 1
	fQ = Fn12428(m, b, 10, cF, cE, 0)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = c
	return
}
func Fn13136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ar, i, y, Q, as, at, au, av, aw, f, R, z, ax, S, ay int32
	var az, aA, A, l, aB, C, D, T, U, aC, aD, V, W, aE, aF, aG int32
	var aH, X, Y, E, aI, t, g, aJ, aK, aL, F, aM, aN, aO, aP, aQ int32
	var Z, aR, aa, aS, B, aT, aU, aV, aW, d, aX, ab, aY, aZ, a0, c int32
	var a1, ac, a2, a3, a4, G, ad, H, ae, a5, af, a6, a7, a8, I, a9 int32
	var u, h, ba, bb, bc, J, bd, be, bf, ag, bg, ah, bh, j, bi, e int32
	var bj, ai, bk, bl, K, bm, aj, ak, L, bn, al, bo, N, bp, bq, v int32
	var br, bs, n, bt, bu, bv, w, am, bw, an, O, bx, by, bz, bA, x int32
	var ao, bB, bC, ap, bD, bE, bF, aq int32
	var o, p, q, r, s, P int64
	_, _ = bt, by
	k = 0
	ar = m.G0
	i = ar - 48
	m.G0 = i
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == k {
		goto i
	}
	f = Q
j:
	if 0 <= l7 {
		l = k
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+108))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ax <= z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = z + 1
	aA = *(*int32)(unsafe.Add(a, uint32(f)+104))
	A = aA + z*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(A))) = 50
	l = z
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if 0 < aB {
		goto l
	}
	B = k
m:
	if l7 <= 0 {
		n = B
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 != aT {
		n = B
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if aU&128 != 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn12249(m, aW, 53)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	c = Fn12249(m, y, 53)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	a3 = Fn12774(m, l0, 53, d, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	v = a3
b:
	m.StepsLeft = b - 1
	br = Fn12811(m, l0, B, v)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = br
d:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = P
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	m.StepsLeft = b - 1
	bt = Fn12845(m, i+12, n)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv != 0 {
		goto e
	}
	w = 0
	m.StepsLeft = b - 1
	am = Fn12901(m, l0, l1, n, w, w, w, w, w)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if bx <= O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = O + 1
	bA = *(*int32)(unsafe.Add(a, uint32(f)+104))
	x = bA + O*20
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(x))) = 162
t:
	if am == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12912(m, am)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
e:
	if n != 0 {
		goto u
	}
v:
	if l == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if ap-1 == l {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+83)))
	if bE != 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aq = bF + l*20
y:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
f:
	m.G0 = i + 48
	m.StepsLeft = b
	return
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if as == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	av = Fn12415(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = av
	goto j
z:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	au = at | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(au)
	goto A
a:
	m.StepsLeft = b
	return
k:
	S = 0
	m.StepsLeft = b - 1
	ay = Fn12428(m, f, 50, R, S, S)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = ay
	goto c
l:
	C = k
	D = l5
	T = k
	U = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 != 0 {
		goto C
	}
	V = 65535
D:
	W = base.I32_extend16_s(V)
	m.StepsLeft = b - 1
	aE = Fn13141(m, l0, l2, l6, W)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if l5 != 0 {
		goto E
	}
	X = l4 + 36
F:
	Y = int32(*(*int16)(unsafe.Add(a, uint32(X))))
	E = *(*int32)(unsafe.Add(a, uint32(aH+Y*12)))
	if E != 0 {
		goto G
	}
	t = 0
H:
	m.StepsLeft = b - 1
	g = Fn12249(m, y, base.I64_extend_i32_u(t+53))
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g != 0 {
		goto I
	}
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	m.StepsLeft = b - 1
	aP = Fn13142(m, l0, aE, g, l2, W, aN, Y, base.B2i32(1 < aO))
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn12811(m, l0, T, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = U + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if aa < aS {
		C = C + 2
		D = D + 4
		T = Z
		U = aa
		goto B
	}
	B = Z
	goto m
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+C))))
	V = aD
	goto D
E:
	X = D
	goto F
G:
	m.StepsLeft = b - 1
	aI = Fn24553(m, E)
	a = m.M
	b = m.StepsLeft
	t = aI & 1073741823
	goto H
I:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = o
	aK = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(aK)
	aL = 60
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aL)
	F = g + 52
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	if t != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(t+F))) = uint8(aM)
	goto J
K:
	base.MemoryCopy(m, F, E, t)
	goto L
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn12249(m, bi, 52)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if e != 0 {
		goto M
	}
	N = 0
	if j == N {
		v = N
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12230(m, bp, j)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	v = N
	goto b
N:
	G = 0
	ad = G
	H = G
	ae = G
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	af = int32(*(*int16)(unsafe.Add(a, uint32(a5+H))))
	m.StepsLeft = b - 1
	a6 = Fn13141(m, l0, l2, l6, af)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(a8+af*12)))
	if I != 0 {
		goto P
	}
	u = 0
Q:
	m.StepsLeft = b - 1
	h = Fn12249(m, y, base.I64_extend_i32_u(u+53))
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if h != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	be = Fn12774(m, l0, 45, a6, h)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn12811(m, l0, ad, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = ae + 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+50)))
	if uint32(ah) < uint32(bh) {
		ad = ag
		H = H + 2
		ae = ah
		goto O
	}
	j = ag
	goto g
n:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+50)))
	if aV != 0 {
		goto N
	}
	j = 0
	goto g
o:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(ab)
	aY = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	aZ = 17584
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aZ)
	goto p
q:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ac)
	a2 = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a0
	goto r
P:
	m.StepsLeft = b - 1
	a9 = Fn24553(m, I)
	a = m.M
	b = m.StepsLeft
	u = a9 & 1073741823
	goto Q
R:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(h))) = r
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = r
	bb = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(bb)
	bc = 60
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bc)
	J = h + 52
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	if u != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(u+J))) = uint8(bd)
	goto S
T:
	base.MemoryCopy(m, J, I, u)
	goto U
M:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	bk = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bk)
	bl = 19
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bl)
	K = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	if j == ai {
		L = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bm & 4194824
	aj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aj <= 0 {
		L = K
		goto h
	}
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	L = ak
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+140))
	if L <= al {
		v = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	m.StepsLeft = b - 1
	Fn12288(m, l0, 8991578, i)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	v = e
	goto b
s:
	m.StepsLeft = b - 1
	by = Fn12428(m, f, 162, an, l7, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn12230(m, y, n)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = l
	goto f
x:
	aq = 57637072
	goto y
}
func Fn15303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, gs, c, gt, gu, aJ, ae, cu, cv, aK, gv, cw, gw, gx, cx, gy int32
	var H, gz, gA, aL, af, cy, cz, aM, gB, cA, gC, gD, cB, gE, ag, cC int32
	var gF, ah, aN, f, gG, cD, gH, gI, gJ, ai, gK, gL, cE, cF, cG, aO int32
	var aj, aP, aQ, cH, cI, aR, cJ, cK, cL, cM, cN, cO, gM, gN, gO, gP int32
	var aS, aT, ak, aU, cP, cQ, cR, cS, I, cT, gQ, aV, gR, cU, cV, n int32
	var cW, aW, aX, gS, cX, cY, aY, al, aZ, a0, cZ, c0, a1, c1, c2, c3 int32
	var c4, c5, c6, gT, gU, c7, c8, a2, am, a3, a4, c9, da, a5, db, dc int32
	var dd, de, df, dg, gV, dh, gW, an, a6, di, ao, dj, dk, gX, J, dl int32
	var gY, a7, a8, dm, gZ, ap, aq, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var dn, do, dp, i, a9, ba, bb, dq, bc, dr, g9, ds, dt, bd, ar, be int32
	var bf, du, dv, bg, dw, dx, dy, dz, dA, dB, ha, dC, hb, hc, hd, bh int32
	var he, hf, hg, dD, hh, dE, dF, hi, dG, hj, dH, dI, bi, as, bj, bk int32
	var dJ, dK, bl, dL, dM, dN, dO, dP, dQ, hk, dR, hl, hm, hn, ho, dS int32
	var hp, bm, hq, dT, hr, bn, dU, hs, dV, bo, dW, x, o, ht, hu, y int32
	var bp, hv, K, L, hw, dX, dY, bq, at, br, bs, dZ, d0, bt, d1, d2 int32
	var d3, d4, d5, d6, hx, hy, d7, au, d8, hz, hA, s, hB, hC, bu, av int32
	var d9, p, hD, bv, bw, bx, ea, eb, ec, by, ed, bz, ee, hE, hF, hG int32
	var hH, ef, hI, eg, hJ, N, eh, hK, hL, hM, ei, hN, hO, hP, O, hQ int32
	var ej, ek, hR, el, z, hS, hT, A, bA, hU, hV, bB, em, B, hW, hX int32
	var en, hY, hZ, t, P, eo, h0, q, ep, bC, eq, bD, bE, bF, er, es int32
	var et, eu, ev, h1, h2, aw, bG, C, ew, ex, Q, ax, h3, ey, ay, ez int32
	var eA, R, D, S, h4, h5, eB, h6, bH, bI, eC, h7, h8, az, eD, eE int32
	var eF, h9, u, eG, eH, ia, eI, ib, bJ, eJ, bK, eK, eL, E, ic, g int32
	var bL, v, r, id, eM, ie, ig, eN, T, eO, j, F, bM, bN, ih, U int32
	var k, ii, w, bO, eP, ij, ik, e, eQ, il, im, eR, in, io, eS, ip int32
	var eT, eU, V, eV, iq, aA, bP, bQ, eW, bR, eX, eY, eZ, e0, e1, e2 int32
	var bS, e3, e4, ir, e5, e6, e7, bT, e8, is, bU, e9, bV, it, fa, iu int32
	var fb, fc, fd, iv, iw, bW, fe, ff, fg, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, fh, iG, iH, iI, fi, iJ, fj, bX, fk, fl, fm, fn, bY, fo int32
	var fp, fq, aB, fr, bZ, aC, b0, aD, fs, ft, fu, fv, fw, fx, fy, fz int32
	var b1, b2, b3, fA, fB, fC, fD, fE, fF, b4, fG, fH, b5, fI, fJ, fK int32
	var fL, fM, W, fN, iK, iL, b6, fO, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, b7, fP, fQ, iW, iX, fR, iY, iZ, i0, i1, i2, b8, b9, fS int32
	var fT, fU, aE, aF, l, ca, i3, X, fV, fW, fX, i4, i5, i6, fY, fZ int32
	var i7, cb, f0, i8, f1, i9, Y, ja, jb, d, h, jc, jd, je, jf, jg int32
	var f2, f3, jh, cc, ji, jj, f4, cd, f5, Z, f6, aa, f7, ce, f8, f9 int32
	var ga, aG, cf, gb, gc, jk, gd, ge, ab, cg, gf, ch, ci, cj, aH, gg int32
	var ck, cl, cm, gh, cn, co, cp, aI, gi, cq, cr, jl, cs, jm, gj, gk int32
	var jn, ct, gl, gm, gn, jo, gp, gq, gr, ac, ad int32
	var jp, jq, jr, js, jt, ju int64
	G = 0
	gs = m.G0
	c = gs - 384
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if gt == G {
		goto G
	}
H:
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if gz == 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	cC = Fn14983(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if cC != 0 {
		ac = cC
		ad = c
		goto e
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ah
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	cD = c + 8
	base.MemoryFill(m, cD, ah, int32(100))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	m.StepsLeft = b - 1
	m.T0[gI].(func(*base.Module, int32, int32, int32, int32))(m, cD, ah, ah, aN)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	gK = Fn14991(m, f, 31)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		goto K
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cF = 8437362
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if cG == 0 {
		goto L
	}
	aO = cE + 1
	aj = cF
	aP = 30
	aQ = cG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if base.B2i32(aP == cH)|(base.B2i32(aQ != cI)|base.B2i32(cI == cH)) != 0 {
		cL = aj
		cM = aQ
		goto N
	}
	aR = 1
	cJ = aj + aR
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cK != 0 {
		aO = aO + aR
		aj = cJ
		aP = aP - aR
		aQ = cK
		goto M
	}
	cL = cJ
	cM = 0
N:
	cN = cL
	cO = cM
O:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	m.StepsLeft = b - 1
	Fn14993(m, f)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if cO-gM != 0 {
		goto P
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if gO == 0 {
		goto Q
	}
	aS = c + 112
	aT = 265
	ak = aS
	aU = G
	cP = G
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cS = cQ - cR
	if uint32(aT) < uint32(cS) {
		goto S
	}
	I = cS
T:
	if cQ != cR {
		goto U
	}
V:
	aV = ak + I
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(gR)
	cU = I + cP
	cV = c + 112
	if uint32(cV) < uint32(aV-6) {
		goto W
	}
	ao = aU
X:
	if uint32(cU) <= 9 {
		goto Y
	}
	dj = 9
	dk = aV - dj
	jp = *(*int64)(unsafe.Add(a, uint32(dk)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(gX)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = jp
	aT = 256
	ak = aS | 9
	aU = ao
	cP = dj
	goto R
e:
	m.G0 = ad + 384
	m.StepsLeft = b
	return ac
G:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	ae = 0
	if base.B2i32(aJ == ae)|0 != 0 {
		H = ae
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if cu == 0 {
		H = ae
		goto m
	}
	cv = aJ + 20
	aK = cv
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aK)))
	cw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	m.StepsLeft = b - 1
	gx = Fn24546(m, gw, 8409933)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto aa
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	H = gy
m:
	if H == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = H
	goto H
aa:
	cx = aK + 4
	if uint32(cx) < uint32(cv+cu<<2) {
		aK = cx
		goto Z
	}
	H = ae
	goto m
ab:
	ac = 11
	ad = c
	goto e
I:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	af = 0
	if base.B2i32(aL == af)|0 != 0 {
		ag = af
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if cy == 0 {
		ag = af
		goto n
	}
	cz = aL + 20
	aM = cz
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aM)))
	cA = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	m.StepsLeft = b - 1
	gD = Fn24546(m, gC, 8543231)
	a = m.M
	b = m.StepsLeft
	if gD != 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	ag = gE
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+320)) = ag
	goto J
ad:
	cB = aM + 4
	if uint32(cB) < uint32(cz+cy<<2) {
		aM = cB
		goto ac
	}
	ag = af
	goto n
a:
	m.StepsLeft = b
	return 0
f:
	jc = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if jc != 0 {
		goto ae
	}
af:
	jf = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	m.T0[jf].(func(*base.Module, int32))(m, h+8)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f2|base.B2i32(l2 < 0) != 0 {
		ac = f2
		ad = h
		goto e
	}
	if l2&65535 != 0 {
		goto ag
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 8556436
	jh = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = jh
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cc
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+188)))
	if jj != 0 {
		goto ah
	}
	f4 = 2065
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ji | f4 | 4096
	if cc != 0 {
		goto aj
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if gc == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = gc
d:
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	gd = 0
	ge = base.B2i32(jk != gd)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ge
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if ab == gd {
		goto q
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(cg == 0)|base.B2i32(cg != gf) != 0 {
		ck = cg
		cl = gf
		goto r
	}
	ch = ab + 1
	ci = 8748316
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if aH == 0 {
		ck = aH
		cl = cj
		goto r
	}
	gg = 1
	if aH == cj {
		ch = ch + gg
		ci = ci + gg
		goto ak
	}
	ck = aH
	cl = cj
r:
	if ck-cl != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ge | 2
q:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	jl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+198)))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = jl
	cs = int32(*(*int16)(unsafe.Add(a, uint32(l1)+202)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = cs
	jm = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	gj = 65535
	gk = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = (jm + gj) >> (uint(gk) % 32)
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	ct = (jn + gj) >> (uint(gk) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = ct
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	if gl == 0 {
		goto an
	}
	gn = gl
ao:
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(cs)
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(ct)
	jo = *(*int32)(unsafe.Add(a, uint32(l1)+190))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = jo
	gp = ct - cs
	gq = base.I32_div_u_s(gn*12, int32(10))
	if base.I32_extend16_s(gq) < gp {
		goto ap
	}
	gr = gq
aq:
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(gr)
	ac = 0
	ad = h
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	h = c
	goto f
K:
	d = 2
	goto b
L:
	cN = cF
	cO = 0
	goto O
P:
	d = 2
	goto b
s:
	m.StepsLeft = b - 1
	dl = Fn14983(m, f, ai)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if dl != 0 {
		d = dl
		goto b
	}
	a7 = J - ai
	a8 = c + 84
	m.StepsLeft = b - 1
	dm = Fn14990(m, f, a7, a8)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if dm != 0 {
		d = dm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = J
	ap = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7 + ap
	aq = c + 8
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	m.T0[g0].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[g2].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	m.T0[g5].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[g7].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = do - 6
	if uint32(dp) < uint32(dn) {
		goto ar
	}
	a9 = dn
	bb = g4
	bc = ap
	i = a9
	ba = bb
	dq = bc
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dr != 0 {
		d = dr
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(g9 != 83)|base.B2i32(uint32(do-9) < uint32(i)) != 0 {
		goto t
	}
	ds = 8814391
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dt == 0 {
		goto at
	}
	bd = i + 1
	ar = ds
	be = 8
	bf = dt
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 0
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(be == du)|(base.B2i32(bf != dv)|base.B2i32(dv == du)) != 0 {
		dy = ar
		dz = bf
		goto av
	}
	bg = 1
	dw = ar + bg
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if dx != 0 {
		bd = bd + bg
		ar = dw
		be = be - bg
		bf = dx
		goto au
	}
	dy = dw
	dz = 0
av:
	dA = dy
	dB = dz
aw:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if dB-ha != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	dC = c + 8
	hb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	m.T0[hb].(func(*base.Module, int32, int32))(m, dC, c+112)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hd-bh != 5 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bh+4))))
	if he^2019903528|(hf^41) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	hg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	dD = m.T0[hg].(func(*base.Module, int32) int32)(m, dC)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if dD < 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dD
u:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dF = i - dE + 10
	if dF == J {
		goto ay
	}
	bm = dF
az:
	m.StepsLeft = b - 1
	Fn14992(m, f, a8)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dT = Fn14983(m, f, ai)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if dT != 0 {
		d = dT
		goto b
	}
	bn = bm - ai
	m.StepsLeft = b - 1
	dU = Fn14990(m, f, bn, a8)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if dU != 0 {
		d = dU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bm
	dV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	bo = dV
	dW = bn
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	x = bo + dW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	o = bo
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ht = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[ht].(func(*base.Module, int32))(m, c+8)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(y) < uint32(x) {
		goto aB
	}
	bp = x - 18
aC:
	if uint32(o) < uint32(bp) {
		goto aD
	}
aE:
	if uint32(x) <= uint32(y) {
		goto o
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	m.T0[hz].(func(*base.Module, int32))(m, c+8)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) <= uint32(s) {
		goto o
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if hB != 0 {
		goto o
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(hC != 47)|base.B2i32(uint32(x) <= uint32(y+2)) != 0 {
		o = s
		goto g
	}
	bu = y + 1
	if s == bu {
		o = s
		goto g
	}
	av = s - bu
	if 21 < uint32(av) {
		o = s
		goto g
	}
	d9 = 11
	p = 22179456
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 != av {
		goto v
	}
	hD = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bv = 0
	if av == bv {
		bz = bv
		goto w
	}
	bw = bu
	bx = hD
	ea = av
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if eb == ec {
		goto aH
	}
	bz = eb - ec
w:
	if bz != 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ee == 11 {
		goto aI
	}
	hH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	switch hH - 1 {
	case 0:
		N = l1 + 140
		goto h
	default:
	case 2:
		goto aJ
	case 3:
		goto aK
	case 5:
		goto aL
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if uint32(hI) <= uint32(ef) {
		goto aM
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	N = hJ + ef*252
h:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	if uint32(ee-9) <= 1 {
		goto aN
	}
	ei = 0
	hN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+8, p, c+112, ei, ei)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	O = hO
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	if O != 0 {
		d = O
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = hQ
	goto g
Q:
	gP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = gP
	goto s
S:
	I = aT
	goto T
U:
	m.StepsLeft = b - 1
	cT = Fn14981(m, f, ak, I)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if cT != 0 {
		d = cT
		goto b
	}
	goto V
W:
	n = cV
	cW = ak + (aS ^ -6) + I
	aW = 0 - cU
	aX = aU
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if gS != 83 {
		goto y
	}
	cX = 8814391
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cY == 0 {
		goto aP
	}
	aY = n + 1
	al = cX
	aZ = 8
	a0 = cY
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if base.B2i32(aZ == cZ)|(base.B2i32(a0 != c0)|base.B2i32(c0 == cZ)) != 0 {
		c3 = al
		c4 = a0
		goto aR
	}
	a1 = 1
	c1 = al + a1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if c2 != 0 {
		aY = aY + a1
		al = c1
		aZ = aZ - a1
		a0 = c2
		goto aQ
	}
	c3 = c1
	c4 = 0
aR:
	c5 = c3
	c6 = c4
aS:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if c6-gT != 0 {
		goto y
	}
	dh = 10
aT:
	gW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = aW + (dh + gW)
z:
	a6 = 1
	di = cW - a6
	if di != 0 {
		n = n + a6
		cW = di
		aW = aW + a6
		aX = an
		goto aO
	}
	ao = an
	goto X
y:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if gU != 115 {
		an = aX
		goto z
	}
	c7 = 8471633
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c8 == 0 {
		goto aU
	}
	a2 = n + 1
	am = c7
	a3 = 5
	a4 = c8
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 0
	da = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(a3 == c9)|(base.B2i32(a4 != da)|base.B2i32(da == c9)) != 0 {
		dd = am
		de = a4
		goto aW
	}
	a5 = 1
	db = am + a5
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dc != 0 {
		a2 = a2 + a5
		am = db
		a3 = a3 - a5
		a4 = dc
		goto aV
	}
	dd = db
	de = 0
aW:
	df = dd
	dg = de
aX:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if dg-gV != 0 {
		an = aX
		goto z
	}
	dh = 7
	goto aT
aP:
	c5 = cX
	c6 = 0
	goto aS
aU:
	df = c7
	dg = 0
	goto aX
Y:
	if ao != 0 {
		J = ao
		goto s
	}
	d = 3
	goto b
ar:
	d = 3
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bo = dE
	dW = hp
	goto aA
aY:
	d = 3
	goto b
t:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if hj != 115 {
		goto A
	}
	dH = 8471633
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dI == 0 {
		goto aZ
	}
	bi = i + 1
	as = dH
	bj = 5
	bk = dI
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(bj == dJ)|(base.B2i32(bk != dK)|base.B2i32(dK == dJ)) != 0 {
		dN = as
		dO = bk
		goto a1
	}
	bl = 1
	dL = as + bl
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if dM != 0 {
		bi = bi + bl
		as = dL
		bj = bj - bl
		bk = dM
		goto a0
	}
	dN = dL
	dO = 0
a1:
	dP = dN
	dQ = dO
a2:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ-hk != 0 {
		goto A
	}
	d = 2
	goto b
at:
	dA = ds
	dB = 0
	goto aw
ax:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dG = i - hi + 10
	if dG != J {
		bm = dG
		goto az
	}
	d = 3
	goto b
A:
	dR = c + 8
	hl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	m.T0[hl].(func(*base.Module, int32))(m, dR)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[hn].(func(*base.Module, int32))(m, dR)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dS) <= uint32(dp) {
		a9 = dS
		bb = i
		bc = ba
		i = a9
		ba = bb
		dq = bc
		goto as
	}
	goto aY
aZ:
	dP = dH
	dQ = 0
	goto a2
a3:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if hR == 0 {
		goto a4
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = el
	if base.B2i32(l2 < 0)|el != 0 {
		h = c
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn14908(m, aN, 40, c+4)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+328)) = z
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hT != 0 {
		h = c
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bA != 0 {
		goto a5
	}
	jq = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(z))) = ju
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bH = h6
a6:
	*(*int32)(unsafe.Add(a, uint32(l1)+308)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	if bI == 0 {
		goto a7
	}
	if 4 < uint32(bI) {
		goto a8
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if 4 < uint32(eC) {
		goto a9
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	az = h8 - bH
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(az) < uint32(eD) {
		goto ba
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	if 536870911 < uint32(eE) {
		goto bb
	}
	if uint32(az-eD) < uint32(eE*(bI+eC)) {
		goto bc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if eF == 0 {
		goto B
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	u = h9 + 248
	eG = eF
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = u - 136
	ia = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1001 <= uint32(ia) {
		goto be
	}
bf:
	eI = u - 132
	ib = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1001 <= uint32(ib) {
		goto bg
	}
bh:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	eJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if base.B2i32(bJ == eJ)&base.B2i32(bK != eJ) != 0 {
		goto bi
	}
	if 4 < uint32(bJ) {
		goto bj
	}
	if 1073741823 < uint32(bK) {
		goto bk
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if uint32(az) < uint32(eK) {
		goto bl
	}
	if uint32(bJ*bK) <= uint32(az-eK) {
		goto bm
	}
	d = 3
	goto b
aB:
	bp = y - 17
	goto aC
aD:
	hv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	K = o
	L = hv
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if hw != 37 {
		au = L
		goto p
	}
	dX = 8460141
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dY == 0 {
		goto bo
	}
	bq = K + 1
	at = dX
	br = 16
	bs = dY
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(br == dZ)|(base.B2i32(bs != d0)|base.B2i32(d0 == dZ)) != 0 {
		d3 = at
		d4 = bs
		goto bq
	}
	bt = 1
	d1 = at + bt
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if d2 != 0 {
		bq = bq + bt
		at = d1
		br = br - bt
		bs = d2
		goto bp
	}
	d3 = d1
	d4 = 0
bq:
	d5 = d3
	d6 = d4
br:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if d6-hx != 0 {
		au = L
		goto p
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if hy == 0 {
		au = L
		goto p
	}
	d7 = L + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d7
	au = d7
p:
	d8 = K + 1
	if d8 != bp {
		K = d8
		L = au
		goto bn
	}
	goto aE
bo:
	d5 = dX
	d6 = 0
	goto br
o:
	goto a3
bs:
	o = s
	goto g
v:
	ej = p + 40
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if ek != 0 {
		d9 = ek
		p = ej
		goto aF
	}
	goto bs
aH:
	by = 1
	ed = ea - by
	if ed != 0 {
		bw = bw + by
		bx = bx + by
		ea = ed
		goto aG
	}
	bz = bv
	goto w
aI:
	hE = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	m.T0[hE].(func(*base.Module, int32, int32))(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = hG
	goto x
aL:
	N = l1 + 196
	goto h
aJ:
	N = l1 + 312
	goto h
aK:
	N = l1 + 164
	goto h
aM:
	eg = 160
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eg
	d = eg
	goto b
aN:
	eh = 0
	hK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	hL = m.T0[hK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+8, p, c+112, eh, eh)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	O = hL
	goto x
a4:
	d = 3
	goto b
a5:
	hU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bB = hU - hV
	if uint32(bB) < uint32(bA) {
		goto bt
	}
	em = bA
bu:
	m.StepsLeft = b - 1
	B = Fn14955(m, aN, em, c+4)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = B
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hX != 0 {
		h = c
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+96))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hZ = m.G0
	t = hZ - 256
	m.G0 = t
	P = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	m.StepsLeft = b - 1
	eo = Fn14983(m, P, hY)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if eo != 0 {
		R = B
		D = eo
		goto i
	}
	if en != 0 {
		goto bv
	}
	eA = B
bw:
	R = eA
	D = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = R - B
	m.G0 = t + 256
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if D != 0 {
		h = c
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = eB
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(S))) = h4
	*(*int64)(unsafe.Add(a, uint32(S)+20)) = 0
	bH = 0
	goto a6
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bB
	em = bB
	goto bu
bv:
	q = B
	ep = t
	bC = 1
	eq = t
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = ep
	bE = eq
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) <= uint32(bD) {
		goto bz
	}
	aw = bD
	bG = bE
bA:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ew = C - 48
	if uint32(ew) <= 9 {
		Q = ew
		ax = 1
		goto j
	}
	if uint32((C-97)&255) <= 5 {
		goto bB
	}
	if uint32((C-65)&255) <= 5 {
		goto bC
	}
	switch C {
	case 0, 9, 10, 12, 13, 32:
		goto bD
	default:
		R = q
		D = 160
		goto i
	case 62:
		goto bE
	}
bF:
	eA = ay
	goto bw
j:
	if bC&255 != 0 {
		goto bG
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ey = h3 + Q
	ay = q + 1
bH:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ey)
	ez = 1
	if ax&base.B2i32(uint32(ay) < uint32(B+en)) != 0 {
		q = ay
		ep = aw + ez
		bC = bC ^ ez
		eq = bG
		goto bx
	}
	goto bF
bE:
	ex = 0
	Q = ex
	ax = ex
	goto j
bz:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	er = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bF == er {
		goto bI
	}
	es = 256
	et = er - bF
	if uint32(es) <= uint32(et) {
		goto bJ
	}
	eu = et
bK:
	m.StepsLeft = b - 1
	ev = Fn14981(m, P, t, eu)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if ev != 0 {
		R = q
		D = ev
		goto i
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aw = t
	bG = t + h2 - bF
	goto bA
bI:
	R = q
	D = 160
	goto i
bJ:
	eu = es
	goto bK
bB:
	Q = C - 87
	ax = 1
	goto j
bC:
	Q = C - 55
	ax = 1
	goto j
bD:
	bD = aw + 1
	bE = bG
	goto by
bG:
	ey = Q << 4
	ay = q
	goto bH
a7:
	d = 3
	goto b
a8:
	d = 3
	goto b
a9:
	d = 3
	goto b
ba:
	d = 3
	goto b
bb:
	d = 3
	goto b
bc:
	d = 3
	goto b
B:
	E = 0
	ic = m.G0
	g = ic - 16
	m.G0 = g
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	id = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	m.StepsLeft = b - 1
	eM = Fn14913(m, r, 8, E, id, E, g+12)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+316)) = eM
	ig = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ig != 0 {
		Y = E
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if eN == 0 {
		Y = E
		goto k
	}
	T = E
	eO = eN
	j = eM
	F = E
	bM = G
	bN = G
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	U = ih + bM*252
	k = *(*int32)(unsafe.Add(a, uint32(U)+240))
	if k != 0 {
		goto bM
	}
	b8 = T
	b9 = eO
	fS = F
	fT = bN
bN:
	fU = bM + 1
	if uint32(fU) < uint32(b9) {
		T = b8
		eO = b9
		j = j + 8
		F = fS
		bM = fU
		bN = fT
		goto bL
	}
	Y = b8
k:
	m.StepsLeft = b - 1
	Fn14910(m, r, Y)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	d = jb
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(eH))) = 7
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(eI))) = 1
	goto bh
bi:
	d = 3
	goto b
bj:
	d = 3
	goto b
bk:
	d = 3
	goto b
bl:
	d = 3
	goto b
bm:
	eL = eG - 1
	if eL == 0 {
		goto B
	}
	u = u + 252
	eG = eL
	goto bd
c:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if ca == 0 {
		Y = l
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if i3 != 0 {
		goto bO
	}
	f1 = ca
bP:
	m.StepsLeft = b - 1
	Fn14910(m, r, f1)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+316)) = 0
	Y = l
	goto k
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	l = aF
	goto c
l:
	goto bQ
bM:
	ii = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = k + 1
	if uint32(F) < uint32(w) {
		goto bR
	}
	e = T
	eQ = F
bS:
	il = *(*int32)(unsafe.Add(a, uint32(U)+244))
	im = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	m.StepsLeft = b - 1
	eR = Fn14983(m, v, il+im)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eR
	if eR != 0 {
		l = e
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(U)+248))
	m.StepsLeft = b - 1
	eS = Fn14991(m, v, io*w)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eS
	if eS != 0 {
		l = e
		goto c
	}
	eT = 1
	if uint32(w) <= uint32(eT) {
		goto bT
	}
	eU = w
bU:
	V = *(*int32)(unsafe.Add(a, uint32(U)+248))
	eV = V & 3
	iq = *(*int32)(unsafe.Add(a, uint32(v)+32))
	aA = iq
	bP = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 0
	if V == bQ {
		bT = bQ
		goto C
	}
	if 4 <= uint32(V) {
		goto bW
	}
	e1 = aA
	e2 = bQ
bX:
	bS = e1
	e3 = eV
	e4 = e2
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	e5 = ir | e4<<8
	e6 = 1
	e7 = e3 - e6
	if e7 != 0 {
		bS = bS + e6
		e3 = e7
		e4 = e5
		goto bY
	}
	bT = e5
C:
	*(*int32)(unsafe.Add(a, uint32(e+bP<<2))) = bT
	e8 = bP + 1
	if e8 != eU {
		aA = aA + V
		bP = e8
		goto bV
	}
	m.StepsLeft = b - 1
	Fn14993(m, v)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bU = e
	e9 = 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 3
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	fa = bU + 4
	iu = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uint32(iu) < uint32(it) {
		aE = bV
		aF = e
		goto l
	}
	fb = e9 + 1
	if uint32(fb) <= uint32(k) {
		bU = fa
		e9 = fb
		goto bZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if uint32(fd-iv) < uint32(fc) {
		aE = bV
		aF = e
		goto l
	}
	iw = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = fc - iw
	fe = bW + bN
	if uint32(fd) < uint32(int32(uint32(fe)>>2)) {
		aE = bV
		aF = e
		goto l
	}
	ff = 0
	fg = g + 12
	m.StepsLeft = b - 1
	ix = Fn14966(m, r, 4, ff, w, ff, fg)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ix
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if iz != 0 {
		l = e
		goto c
	}
	m.StepsLeft = b - 1
	iA = Fn14955(m, r, bW, fg)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iA
	iD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if iD != 0 {
		l = e
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	m.StepsLeft = b - 1
	fh = Fn14983(m, v, iE+iF)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fh
	if fh != 0 {
		l = e
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	m.StepsLeft = b - 1
	fi = Fn14981(m, v, iI, bW)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fi
	if fi != 0 {
		l = e
		goto c
	}
	fj = 2
	if uint32(w) <= uint32(fj) {
		goto b0
	}
	bX = w
b1:
	fk = bX - 1
	fl = 3
	fm = fk & fl
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(fl) <= uint32(bX-2) {
		goto b2
	}
	fB = fn
	fC = fo
	fD = 1
b3:
	fE = fD << 2
	fF = fB
	b4 = e + fE
	fG = fC
	fH = fm
	b5 = fE + bY
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b4)))
	fJ = fG + (fI - fF)
	*(*int32)(unsafe.Add(a, uint32(b5))) = fJ
	fK = 4
	fL = fH - 1
	if fL != 0 {
		fF = fI
		b4 = b4 + fK
		fG = fJ
		fH = fL
		b5 = b5 + fK
		goto b4
	}
b5:
	if ii < 0 {
		goto D
	}
	fM = 0
	if k != 1 {
		goto b6
	}
	fP = fM
b7:
	fQ = fP << 2
	iW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(fQ+iW)))
	fR = fQ + e
	iY = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(fR)))
	i0 = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	m.StepsLeft = b - 1
	m.T0[i0].(func(*base.Module, int32, int32, int32))(m, iX, iY-iZ, 4330)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	b8 = e
	b9 = i2
	fS = eQ
	fT = fe
	goto bN
bR:
	bO = k&-4 + 4
	if uint32(bO) <= uint32(F) {
		goto b8
	}
	m.StepsLeft = b - 1
	eP = Fn14966(m, r, 4, F, bO, T, g+12)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ik != 0 {
		l = eP
		goto c
	}
	e = eP
	eQ = bO
	goto bS
b8:
	aE = 160
	aF = T
	goto l
bT:
	eU = eT
	goto bU
bW:
	eW = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = eW + 4
	if V&-4 != bR {
		eW = bR
		goto b9
	}
	eX = bR + aA
	eY = *(*int32)(unsafe.Add(a, uint32(eX-4)))
	eZ = 16711935
	e0 = base.I32_rotr(eY&eZ, int32(8)) | base.I32_rotr(eY, int32(24))&eZ
	if eV == 0 {
		bT = e0
		goto C
	}
	e1 = eX
	e2 = e0
	goto bX
b0:
	bX = fj
	goto b1
b2:
	fp = 0
	fq = fn
	aB = fp
	fr = fo
	bZ = fp
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = aB + bY
	b0 = 4
	aD = aB + e
	fs = *(*int32)(unsafe.Add(a, uint32(aD+b0)))
	ft = fr + (fs - fq)
	*(*int32)(unsafe.Add(a, uint32(aC+b0))) = ft
	fu = 8
	fv = *(*int32)(unsafe.Add(a, uint32(aD+fu)))
	fw = ft + (fv - fs)
	*(*int32)(unsafe.Add(a, uint32(aC+fu))) = fw
	fx = 12
	fy = *(*int32)(unsafe.Add(a, uint32(aD+fx)))
	fz = fw + (fy - fv)
	*(*int32)(unsafe.Add(a, uint32(aC+fx))) = fz
	b1 = 16
	b2 = *(*int32)(unsafe.Add(a, uint32(aD+b1)))
	b3 = fz + (b2 - fy)
	*(*int32)(unsafe.Add(a, uint32(aC+b1))) = b3
	fA = bZ + b0
	if fk&-4 != fA {
		fq = b2
		aB = aB + b1
		fr = b3
		bZ = fA
		goto ca
	}
	if fm == 0 {
		goto b5
	}
	fB = b2
	fC = b3
	fD = bZ + 5
	goto b3
b6:
	W = 0
	fN = fM
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+W)))
	b6 = W + e
	fO = b6 + 4
	iM = *(*int32)(unsafe.Add(a, uint32(fO)))
	iN = *(*int32)(unsafe.Add(a, uint32(b6)))
	iO = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	m.StepsLeft = b - 1
	m.T0[iO].(func(*base.Module, int32, int32, int32))(m, iL, iM-iN, 4330)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+W+4)))
	iS = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	iT = *(*int32)(unsafe.Add(a, uint32(fO)))
	iU = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	m.StepsLeft = b - 1
	m.T0[iU].(func(*base.Module, int32, int32, int32))(m, iR, iS-iT, 4330)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	b7 = fN + 2
	if k&-2 != b7 {
		W = W + 8
		fN = b7
		goto cb
	}
	if k&1 == 0 {
		goto D
	}
	fP = b7
	goto b7
bO:
	X = 4
	fV = ca
	fW = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(X+fV)))
	if fX != 0 {
		goto cd
	}
	fZ = 0
ce:
	m.StepsLeft = b - 1
	Fn14910(m, r, fZ)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	*(*int32)(unsafe.Add(a, uint32(cb+X))) = 0
	f0 = fW + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if uint32(f0) < uint32(i8) {
		X = X + 8
		fV = cb
		fW = f0
		goto cc
	}
	f1 = cb
	goto bP
cd:
	i4 = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.StepsLeft = b - 1
	Fn14910(m, r, i4)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	fY = *(*int32)(unsafe.Add(a, uint32(i6+X)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = fY
	goto ce
ae:
	jd = *(*int32)(unsafe.Add(a, uint32(h)+80))
	m.StepsLeft = b - 1
	Fn14992(m, jd, h+84)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto af
ag:
	ac = 6
	ad = h
	goto e
ah:
	f4 = 2069
	goto ai
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if cd == 0 {
		goto d
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if f5 == 0 {
		goto d
	}
	Z = cd
	f6 = f5
	aa = cc
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = f6 & 255
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if f7 == ce {
		goto cg
	}
	f9 = f7 - 32
	ga = 0
	if base.B2i32(f9 == ga)|base.B2i32(f9 == 13) == ga {
		goto ch
	}
	aG = Z + 1
	cf = aa
E:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if gb != 0 {
		Z = aG
		f6 = gb
		aa = cf
		goto cf
	}
	goto d
cg:
	f8 = 1
	aG = Z + f8
	cf = aa + f8
	goto E
ch:
	switch ce - 32 {
	case 0, 13:
		goto ci
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto d
	default:
	}
	if ce != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = Z
	goto d
ci:
	aG = Z
	cf = aa + 1
	goto E
al:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	gh = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if base.B2i32(cm == 0)|base.B2i32(cm != gh) != 0 {
		cq = cm
		cr = gh
		goto F
	}
	cn = ab + 1
	co = 8631285
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if aI == 0 {
		cq = aI
		cr = cp
		goto F
	}
	gi = 1
	if aI == cp {
		cn = cn + gi
		co = co + gi
		goto cj
	}
	cq = aI
	cr = cp
F:
	if cq-cr != 0 {
		goto q
	}
	goto am
an:
	gm = 1000
	*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(gm)
	gn = gm
	goto ao
ap:
	gr = gp
	goto aq
}
func Fn15528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, ld, c, dS, le, cb, au, dT, lf, lg, dU, dV, lh, dW, li, dX int32
	var dY, cc, av, lj, n, aw, cd, A, dZ, ce, cf, ax, d0, d1, cg, d2 int32
	var ba, d3, d4, d5, ch, ci, d6, i, d7, cj, d8, ck, cl, bb, d9, cm int32
	var ea, cn, J, bc, co, eb, bd, ec, lk, ll, ed, ee, ef, lm, eg, ln int32
	var eh, lo, lp, ei, lq, ac, ej, ek, el, em, lr, ad, en, eo, ep, eq int32
	var ay, er, ls, ae, es, et, eu, lt, af, ev, ew, ex, ey, be, ez, eA int32
	var bf, eB, bg, eC, eD, eE, eF, eG, bh, eH, bi, eI, eJ, eK, eL, eM int32
	var eN, bj, eO, eP, bk, eQ, eR, eS, eT, lu, eU, eV, eW, lv, eX, cp int32
	var lw, eY, lx, eZ, l, ag, e0, ly, K, ah, bl, lz, cq, cr, e1, cs int32
	var e2, B, d, lA, bm, ai, lB, lC, e3, e4, e5, az, e6, e7, e8, e9 int32
	var fa, ct, fb, lD, lE, fc, fd, fe, aA, ff, fg, fh, fi, fj, cu, fk int32
	var lF, bn, lG, cv, fl, fm, cw, aB, fn, w, fo, fp, fq, fr, fs, ft int32
	var fu, aC, lH, aD, fv, lI, fw, fx, fy, fz, fA, fB, fC, aE, lJ, aF int32
	var fD, lK, fE, fF, fG, fH, cx, lL, fI, fJ, lM, aG, aH, aI, lN, bo int32
	var aj, cy, fK, fL, lO, fM, lP, fN, fO, fP, o, L, fQ, bp, fR, lQ int32
	var fS, lR, bq, fT, lS, fU, lT, fV, fW, lU, cz, fX, fY, lV, cA, fZ int32
	var lW, N, cB, cC, cD, f0, cE, aJ, aK, lX, lY, f1, f2, f3, f4, f5 int32
	var f6, f, f7, lZ, cF, f8, f9, l4, ga, gb, gc, cG, br, cH, cI, l5 int32
	var cJ, cK, g, cL, x, cM, l6, gd, ge, bs, bt, gf, gg, gh, bu, l7 int32
	var gi, gj, gk, l8, ak, gl, gm, bv, gn, gp, l9, gq, gr, gs, gt, p int32
	var gu, bw, gv, ma, bx, gw, mb, gx, mc, gy, md, gz, gA, cN, gB, cO int32
	var O, by, gC, me, cP, cQ, gD, mf, cR, gE, mg, P, gF, gG, gH, cS int32
	var aL, gI, mh, aM, gJ, gK, mi, gL, gM, gN, gO, q, aN, mj, gP, gQ int32
	var j, gR, Q, al, mk, ml, gS, cT, gT, gU, mm, gV, gW, gX, cU, gY int32
	var cV, mn, mo, gZ, g0, g1, cW, g2, g3, mp, g4, g5, g6, cX, g7, cY int32
	var mq, mr, g8, g9, ha, hb, hc, ms, cZ, hd, c0, he, mt, hf, hg, hh int32
	var hi, mu, hj, mv, hk, hl, hm, mw, am, hn, ho, bz, hp, hq, mx, hr int32
	var hs, ht, hu, r, hv, bA, hw, my, bB, hx, mz, hy, mA, hz, mB, hA int32
	var hB, c1, hC, c2, R, bC, hD, mC, c3, c4, hE, mD, c5, hF, mE, S int32
	var hG, hH, hI, c6, aO, hJ, mF, aP, hK, hL, mG, hM, hN, hO, s, aQ int32
	var mH, hP, hQ, k, hR, T, an, mI, mJ, hS, c7, hT, hU, mK, hV, hW int32
	var hX, c8, hY, c9, mL, mM, hZ, h0, h1, da, h2, h3, mN, h4, h5, h6 int32
	var db, h7, dc, mO, mP, h8, h9, ia, ib, ic, mQ, dd, id, de, ie, mR int32
	var ig, ih, C, U, mS, ii, ij, ik, V, il, mT, im, in, mU, io, ip int32
	var W, X, iq, t, ir, mV, mW, df, bD, is, it, aR, iu, aS, mX, iv int32
	var mY, mZ, m0, m1, iw, bE, ix, dg, dh, iy, aT, iz, bF, m2, iA, m3 int32
	var m4, m5, m6, iB, di, iC, iD, iE, m7, u, iF, y, dj, ao, m8, m9 int32
	var na, nb, nc, Y, nd, bG, iG, ap, bH, ne, dk, dl, iH, dm, iI, iJ int32
	var nf, aU, iK, ng, nh, aq, bI, dn, ni, iL, do, iM, nj, bJ, iN, iO int32
	var nk, nl, nm, v, aV, aW, nn, iP, no, bK, bL, iQ, np, dp, D, iR int32
	var iS, h, ar, iT, iU, iV, nq, Z, dq, bM, nr, ns, iW, iX, nt, nu int32
	var iY, dr, ds, dt, nv, nw, iZ, du, i0, nx, ny, dv, nz, dw, i1, nA int32
	var dx, nB, i2, dy, bN, bO, nC, dz, dA, i3, dB, i4, i5, nD, aX, i6 int32
	var nE, i7, nF, i8, nG, nH, aY, bP, i9, ja, dC, jb, jc, bQ, jd, bR int32
	var je, nI, jf, E, dD, jg, nJ, dE, aZ, jh, aa, a0, nK, ji, F, nL int32
	var bS, bT, jj, ab, jk, jl, jm, jn, dF, dG, nM, dH, jo, nN, jp, bU int32
	var nO, a1, jq, jr, bV, js, jt, ju, nP, nQ, jv, nR, bW, bX, dI, jw int32
	var jx, nS, jy, nT, nU, nV, dJ, jz, e, as, nW, nX, jA, jB, jC, a2 int32
	var jD, jE, jF, jG, jH, dK, jI, nY, nZ, jJ, jK, jL, a3, jM, jN, jO int32
	var jP, jQ, dL, jR, n0, bY, n1, dM, jS, jT, dN, a4, jU, z, jV, jW int32
	var jX, jY, jZ, j0, j1, a5, n2, a6, j2, n3, j3, j4, j5, j6, j7, j8 int32
	var j9, a7, n4, a8, ka, n5, kb, kc, kd, ke, kf, kg, a9, G, n6, n7 int32
	var n8, n9, oa, ob, kh, oc, od, oe, of, og, oh, ki, oi, oj, ok, ol int32
	var dO int32
	var om, kj, kk, bZ, kl, km, kn, ko, on, kp, oo, kq, op, kr, ks, oq int64
	var kt, or, ku, dP, kv, H, os, kw, b0, b1, b2, ot, ou, kx, ov, ky int64
	var ow, kz, kA, ox, oy, kB, oz, oA, kC, b3, oB, kD, kE, kF, kG, b4 int64
	var kH, kI, kJ, kK, oC, kL, kM, kN, kO, b5, kP, kQ, kR, kS, oD, b6 int64
	var oE, kT, oF, kU, kV, b7, kW, kX, oG, kY, kZ, dQ, k0, oH, k1, oI int64
	var k2, k3, oJ, k4, oK, k5, dR, k6, I, oL, k7, b8, b9, ca, oM, oN int64
	var k8, oO, k9, oP, la, lb, oQ, oR, lc, oS, oT int64
	_, _, _, _, _ = lz, mj, mH, ne, nC
	at = 0
	ld = m.G0
	c = ld - 192
	m.G0 = c
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if dS == at {
		dO = at
		goto v
	}
	le = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if le == 0 {
		dO = at
		goto v
	}
	cb = 0
	base.MemoryFill(m, c+8, cb, int32(116))
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	dT = c + 128
	m.StepsLeft = b - 1
	lf = Fn14966(m, au, 44, cb, dS, cb, dT)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lf
	dU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dU != 0 {
		a9 = dU
		goto d
	}
	dV = 0
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b - 1
	dW = Fn14966(m, au, 8, dV, lh, dV, dT)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dX != 0 {
		a9 = dX
		goto d
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dY
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cc != 0 {
		goto ac
	}
ad:
	if dY != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	eX = c + 36
	m.StepsLeft = b - 1
	cp = Fn15522(m, eX, l0+16, l0+28, au)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cp
	if cp != 0 {
		a9 = cp
		goto d
	}
	m.StepsLeft = b - 1
	eY = Fn15522(m, c+76, l0+52, l0 - -64, au)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if eY != 0 {
		a9 = eY
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(eZ)+404))
	ag = *(*int32)(unsafe.Add(a, uint32(eZ)+200))
	e0 = 1
	ly = *(*int32)(unsafe.Add(a, uint32(l2)+412))
	if ly == 0 {
		cx = e0
		goto w
	}
	om = int64(*(*int32)(unsafe.Add(a, uint32(l2)+416)))
	kj = om * base.I64_extend_i32_s(l)
	K = base.I32_wrap_i64(int64(uint64(kj+kj>>63+32768) >> 16))
	ah = (K + 32) & -64
	if base.B2i32(ah == 0)|base.B2i32(K == ah) != 0 {
		cx = e0
		goto w
	}
	bl = 0
	kk = base.I64_extend_i32_s(K)
	lz = base.B2i32(K < bl)
	if K < bl {
		goto ag
	}
	bZ = kk
ah:
	if bZ == 0 {
		goto ai
	}
	kl = base.I64_extend_i32_s(ah)
	if ah < 0 {
		goto aj
	}
	km = kl
ak:
	kn = base.I64_extend_i32_s(l)
	if l < 0 {
		goto al
	}
	ko = kn
am:
	on = base.I64_div_u_s(km*ko+int64(uint64(bZ)>>1), bZ)
	cq = base.I32_wrap_i64(on)
an:
	cr = 0
	e1 = l>>31 | 1
	if ah < cr {
		goto ao
	}
	cs = e1
ap:
	if K < bl {
		goto aq
	}
	e2 = cs
ar:
	if e2 < 0 {
		goto as
	}
	B = cq
at:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lA = base.I32_div_s(ag, int32(-50))
	if ah < K {
		goto au
	}
	bm = ag
av:
	ai = 0
	lB = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if lB == bm {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = bm
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e3 == 0 {
		goto k
	}
	kp = base.I64_extend_i32_s(bm)
	oo = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	kq = kp * oo
	e4 = base.I32_wrap_i64(int64(uint64(kq+kq>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = (e4 + 32) & -64
	e5 = e3 - 1
	if e5 == 0 {
		goto k
	}
	az = d + 20
	e6 = e5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	op = int64(*(*int32)(unsafe.Add(a, uint32(az))))
	kr = op * kp
	e8 = base.I32_wrap_i64(int64(uint64(kr+kr>>63+32768) >> 16))
	e9 = e8 - e7
	fa = e9 >> 31
	if uint32(e9^fa-fa) < 128 {
		goto az
	}
	ct = e8
aA:
	*(*int32)(unsafe.Add(a, uint32(az+4))) = ct
	*(*int32)(unsafe.Add(a, uint32(az+8))) = (ct + 32) & -64
	fb = e6 - 1
	if fb != 0 {
		az = az + 12
		e6 = fb
		goto ay
	}
k:
	lD = *(*int32)(unsafe.Add(a, uint32(d)+404))
	if lD == B {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = B
	fc = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if fc == 0 {
		goto x
	}
	ks = base.I64_extend_i32_s(B)
	oq = int64(*(*int32)(unsafe.Add(a, uint32(d)+212)))
	kt = ks * oq
	fd = base.I32_wrap_i64(int64(uint64(kt+kt>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = fd
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = (fd + 32) & -64
	fe = fc - 1
	if fe == 0 {
		goto x
	}
	aA = d + 224
	ff = fe
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+216))
	or = int64(*(*int32)(unsafe.Add(a, uint32(aA))))
	ku = or * ks
	fh = base.I32_wrap_i64(int64(uint64(ku+ku>>63+32768) >> 16))
	fi = fh - fg
	fj = fi >> 31
	if uint32(fi^fj-fj) < 128 {
		goto aE
	}
	cu = fh
aF:
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = cu
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = (cu + 32) & -64
	fk = ff - 1
	if fk != 0 {
		aA = aA + 12
		ff = fk
		goto aD
	}
x:
	lF = *(*int32)(unsafe.Add(a, uint32(d)+2476))
	*(*uint8)(unsafe.Add(a, uint32(d)+2492)) = uint8(base.B2i32(B < lF))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+2480))
	if bn <= 0 {
		goto aG
	}
	dP = base.I64_extend_i32_s(B)
	kv = dP * base.I64_extend_i32_u(bn)
	if base.I32_wrap_i64(int64(uint64(kv+kv>>63+32768)>>16)) < 33 {
		cv = bn
		H = dP
		goto y
	}
	lG = base.I32_div_s(int32(2097152), B)
	cv = lG
	H = dP
y:
	fl = d + 412
	*(*int32)(unsafe.Add(a, uint32(d)+2484)) = cv
	fm = d + 928
	cw = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch cw {
	case 0:
		aB = fl
		goto l
	case 1:
		goto aI
	case 2:
		goto aJ
	default:
	}
	aB = d + 1960
l:
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if fn != 0 {
		goto aK
	}
aL:
	fr = cw + 1
	if fr != 4 {
		cw = fr
		goto aH
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fl)))
	if fs != 0 {
		goto aM
	}
aN:
	fA = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fA == 0 {
		goto z
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+1960))
	fC = fA
	aE = d + 932
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fB == 0 {
		goto A
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = d + 1992
	fD = fB
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aF-28)))
	fE = lJ - lK
	fF = fE >> 31
	kB = H * base.I64_extend_i32_u(fE^fF-fF)
	if 64 <= base.I32_wrap_i64(int64(uint64(kB+kB>>63+32768)>>16)) {
		goto aQ
	}
	oz = *(*int64)(unsafe.Add(a, uint32(aF-4)))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(aF-12)))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = oA
A:
	fH = fC - 1
	if fH != 0 {
		fC = fH
		aE = aE + 32
		goto aO
	}
z:
	cx = 0
w:
	lL = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(lL)
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(base.B2i32(l3 != fI))
	fJ = 2
	lM = base.B2i32(l3 == fJ) | base.B2i32(l3 == 4)
	*(*uint8)(unsafe.Add(a, uint32(c)+119)) = uint8(lM)
	*(*uint8)(unsafe.Add(a, uint32(c)+118)) = uint8(base.B2i32(l3&-2 == fJ))
	aG = 0
	aH = fI
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI == 0 {
		goto B
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aI&1 != 0 {
		goto aS
	}
	fN = aj
	fO = bo
	fP = aI
aT:
	if aI == 1 {
		goto B
	}
	o = fN
	L = fO
	fQ = fP
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = aH & 1
	if bp != 0 {
		goto aV
	}
	fR = L + 4
aW:
	lQ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if bp != 0 {
		goto aX
	}
	fS = 0
aY:
	lR = *(*int32)(unsafe.Add(a, uint32(L+fS)))
	*(*int32)(unsafe.Add(a, uint32(o+36))) = lR
	*(*int32)(unsafe.Add(a, uint32(o+32))) = lQ
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bq
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(o+72))) = bq
	*(*int32)(unsafe.Add(a, uint32(o+60))) = bq
	if bp != 0 {
		goto aZ
	}
	fT = 8
a0:
	lS = *(*int32)(unsafe.Add(a, uint32(L+fT)))
	if bp != 0 {
		goto a1
	}
	fU = 12
a2:
	lT = *(*int32)(unsafe.Add(a, uint32(L+fU)))
	*(*int32)(unsafe.Add(a, uint32(o+76))) = lT
	*(*int32)(unsafe.Add(a, uint32(o+80))) = lS
	fV = fQ - 2
	if fV != 0 {
		o = o + 88
		L = L + 16
		fQ = fV
		goto aU
	}
B:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fW != 0 {
		goto a3
	}
a4:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = eX + aG*40
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f7 != 0 {
		goto a5
	}
	ga = f6
a6:
	gb = *(*int32)(unsafe.Add(a, uint32(f)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(gb)))
	br = aG * 204
	cH = *(*int32)(unsafe.Add(a, uint32(ga+br)+200))
	cI = 0
	kC = base.I64_extend_i32_s(cH)
	l5 = base.B2i32(cH < cI)
	if cH < cI {
		goto a7
	}
	b3 = kC
a8:
	if b3 == 0 {
		goto a9
	}
	oB = base.I64_div_u_s(base.I64_extend_i32_s(int32(32))<<16+int64(uint64(b3)>>1), b3)
	cJ = base.I32_wrap_i64(oB)
ba:
	if 0^l5 != 0 {
		goto bb
	}
	cK = cJ
bc:
	if 12 <= cK {
		goto bd
	}
	g = cK
be:
	cL = aH & 1
	if cL != 0 {
		goto bf
	}
	x = 12
bg:
	if 2 <= uint32(cG) {
		goto bh
	}
	if cG != 1 {
		goto C
	}
bi:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	hl = 0
	hm = *(*int32)(unsafe.Add(a, uint32(hk)))
	mw = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == hl {
		goto D
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ho = am & 3
	if ho == 0 {
		goto bj
	}
	bz = hn
	hp = ho
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bz+24))) = -1
	hq = bz + 16
	mx = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = mx & -5
	hr = bz + 28
	hs = hp - 1
	if hs != 0 {
		bz = hr
		hp = hs
		goto bk
	}
	ht = hr
	hu = am & -4
bl:
	if uint32(am) < 4 {
		goto D
	}
	r = ht
	hv = hu
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = -1
	*(*int32)(unsafe.Add(a, uint32(r+24))) = bA
	*(*int32)(unsafe.Add(a, uint32(r+52))) = bA
	*(*int32)(unsafe.Add(a, uint32(r+80))) = bA
	*(*int32)(unsafe.Add(a, uint32(r+108))) = bA
	hw = r + 16
	my = *(*int32)(unsafe.Add(a, uint32(hw)))
	bB = -5
	*(*int32)(unsafe.Add(a, uint32(hw))) = my & bB
	hx = r + 44
	mz = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = mz & bB
	hy = r + 72
	mA = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = mA & bB
	hz = r + 100
	mB = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = mB & bB
	hA = hv - 4
	if hA != 0 {
		r = r + 112
		hv = hA
		goto bm
	}
D:
	if hm == 0 {
		goto bn
	}
	hB = 0
	c1 = hB
	hC = hB
	c2 = 16
	R = hl
	bC = mw
	hD = hm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c1 == 0 {
		goto bp
	}
	c3 = c1
	c4 = hC
	hE = bC
bq:
	if c3&c4 == 0 {
		S = R
		goto m
	}
	mD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c5 = mD + c2
	hF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hF&4 != 0 {
		S = R
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hF | 4
	if uint32(am) <= uint32(R) {
		S = R
		goto m
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+R<<2))) = c5 - 16
	S = R + 1
m:
	hG = 1
	hH = hD - hG
	if hH != 0 {
		c1 = int32(uint32(c3) >> (uint(hG) % 32))
		hC = c4
		c2 = c2 + 28
		R = S
		bC = hE
		hD = hH
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	if 2 <= uint32(S) {
		goto br
	}
E:
	if hj != 0 {
		goto bs
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == 0 {
		goto bt
	}
	if U&1 != 0 {
		goto bu
	}
	ij = C
	ik = U
bv:
	if U == 1 {
		W = C
		X = U
		goto n
	}
	V = ij + 60
	il = ik
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(V-32)))
	if mT == 0 {
		goto F
	}
	im = V - 44
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	if in&16 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = in | 16
F:
	mU = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if mU == 0 {
		goto G
	}
	io = *(*int32)(unsafe.Add(a, uint32(V)))
	if io&16 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = io | 16
G:
	ip = il - 2
	if ip != 0 {
		V = V + 88
		il = ip
		goto bw
	}
	W = C
	X = U
n:
	if aG&1 != 0 {
		goto bx
	}
by:
	iE = 0
	if X == iE {
		aq = W
		bI = iE
		goto H
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kD = int64(*(*int32)(unsafe.Add(a, uint32(m7+br)+200)))
	u = W + 40
	iF = X
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if y != 0 {
		goto bA
	}
bB:
	iK = iF - 1
	if iK != 0 {
		u = u + 44
		iF = iK
		goto bz
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = ng
	bI = nh
H:
	if bI == 0 {
		goto e
	}
	dn = aq + bI*44
	ni = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kL = int64(*(*int32)(unsafe.Add(a, uint32(ni+br)+200)))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	do = aq
	iM = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = *(*int32)(unsafe.Add(a, uint32(do+16)))
	bJ = int32(uint32(nj)>>4)&1 + iM
	iN = do + 44
	if uint32(iN) < uint32(dn) {
		do = iN
		iM = bJ
		goto bC
	}
	if bJ == 0 {
		goto e
	}
	if 17 <= uint32(bJ) {
		goto bD
	}
	v = c + 128
bE:
	aV = 0
	aW = aq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if nn&16 != 0 {
		goto bG
	}
	D = aV
bH:
	iR = aW + 44
	if uint32(iR) < uint32(dn) {
		aV = D
		aW = iR
		goto bF
	}
	iS = v + D<<2 - 4
	h = aq
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ar&16 != 0 {
		goto o
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iT&2 != 0 {
		goto bJ
	}
bK:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if D != 0 {
		goto bL
	}
bM:
	iX = *(*int32)(unsafe.Add(a, uint32(v)))
	nt = *(*int32)(unsafe.Add(a, uint32(iX)+40))
	nu = *(*int32)(unsafe.Add(a, uint32(iX)+32))
	kM = base.I64_extend_i32_s(Z-nu) * kL
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = nt + base.I32_wrap_i64(int64(uint64(kM+kM>>63+32768)>>16))
	aX = ar
f:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aX | 32
o:
	i6 = h + 44
	if uint32(i6) < uint32(dn) {
		h = i6
		goto bI
	}
	if v == c+128 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn14910(m, iL, v)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
e:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i7 != 0 {
		goto bN
	}
bO:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jt != 0 {
		goto bP
	}
bQ:
	if cx == 0 {
		goto bR
	}
bS:
	kf = 1
	kg = 0
	if aH&kf != 0 {
		aG = kf
		aH = kg
		goto aR
	}
	a9 = kg
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	Fn14910(m, G, n6)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn14910(m, G, n8)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn14910(m, G, oa)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kh
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = kh
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	oc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn14910(m, G, oc)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn14910(m, G, oe)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	og = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn14910(m, G, og)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ki
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ki
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn14910(m, G, oi)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ok = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn14910(m, G, ok)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	dO = a9
v:
	m.G0 = c + 192
	m.StepsLeft = b
	return dO
a:
	m.StepsLeft = b
	return 0
ac:
	lj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = dW
	aw = at
	cd = at
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = av + aw*44
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	dZ = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(lj+cd<<(uint(dZ)%32)))))
	cf = ce + dZ
	ax = cf - aw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ax
	if ax != 0 {
		goto bU
	}
bV:
	ea = cd + 1
	if ea != cc {
		n = n + 8
		aw = cf
		cd = ea
		goto bT
	}
	goto ad
bU:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	d0 = 44
	*(*int32)(unsafe.Add(a, uint32(A))) = av + cf*d0 - d0
	if ax == 1 {
		cm = A
		goto I
	}
	d1 = (ce - aw) & 3
	if d1 != 0 {
		goto bW
	}
	ci = A
	d6 = ax
bX:
	if 4294967292 < uint32(aw-ce) {
		cm = ci
		goto I
	}
	i = ci
	d7 = d6
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i+52))) = n
	cj = i + 44
	*(*int32)(unsafe.Add(a, uint32(cj))) = i
	d8 = 4
	*(*int32)(unsafe.Add(a, uint32(i+d8))) = cj
	*(*int32)(unsafe.Add(a, uint32(i+96))) = n
	ck = i + 88
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj
	*(*int32)(unsafe.Add(a, uint32(i+48))) = ck
	*(*int32)(unsafe.Add(a, uint32(i+140))) = n
	cl = i + 132
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck
	*(*int32)(unsafe.Add(a, uint32(i+92))) = cl
	*(*int32)(unsafe.Add(a, uint32(i+184))) = n
	bb = i + 176
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl
	*(*int32)(unsafe.Add(a, uint32(i+136))) = bb
	d9 = d7 - d8
	if 1 < uint32(d9) {
		i = bb
		d7 = d9
		goto bY
	}
	cm = bb
I:
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = A
	goto bV
bW:
	cg = 0
	d2 = ax
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = A + cg
	*(*int32)(unsafe.Add(a, uint32(ba+52))) = n
	d3 = 44
	d4 = ba + d3
	*(*int32)(unsafe.Add(a, uint32(d4))) = ba
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = d4
	d5 = d2 - 1
	ch = cg + d3
	if d1*44 != ch {
		cg = ch
		d2 = d5
		goto bZ
	}
	ci = A + ch
	d6 = d5
	goto bX
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = av
	bc = cn
	co = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = 12
	bd = J + eb
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = ec
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(lk+co))))
	ed = ll & 1
	ee = base.B2i32(ed == ec)
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	ef = 4
	lm = *(*int32)(unsafe.Add(a, uint32(J+ef)))
	eg = 44
	ln = base.I32_div_s(lm-av, eg)
	eh = *(*int32)(unsafe.Add(a, uint32(bc+ef)))
	lo = *(*int32)(unsafe.Add(a, uint32(J)))
	lp = base.I32_div_s(lo-av, eg)
	ei = cn + lp<<3
	lq = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	ac = eh - lq
	ej = 31
	ek = ac >> (uint(ej) % 32)
	el = ac ^ ek - ek
	em = *(*int32)(unsafe.Add(a, uint32(bc)))
	lr = *(*int32)(unsafe.Add(a, uint32(ei)))
	ad = em - lr
	en = ad >> (uint(ej) % 32)
	eo = ad ^ en - en
	if uint32(el*eb) < uint32(eo) {
		goto b1
	}
	if uint32(el) <= uint32(eo*12) {
		ay = 0
		goto J
	}
	if 0 <= ac {
		goto b2
	}
	eq = 2
b3:
	ay = eq
J:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = ay
	er = cn + ln<<3
	ls = *(*int32)(unsafe.Add(a, uint32(er)+4))
	ae = ls - eh
	es = 31
	et = ae >> (uint(es) % 32)
	eu = ae ^ et - et
	lt = *(*int32)(unsafe.Add(a, uint32(er)))
	af = lt - em
	ev = af >> (uint(es) % 32)
	ew = af ^ ev - ev
	if uint32(eu*12) < uint32(ew) {
		goto b4
	}
	if uint32(eu) <= uint32(ew*12) {
		be = 0
		goto K
	}
	if 0 <= ae {
		goto b5
	}
	ey = 2
b6:
	be = ey
K:
	*(*int32)(unsafe.Add(a, uint32(J+24))) = be
	if ed != 0 {
		goto b7
	}
	eV = 3
b8:
	*(*int32)(unsafe.Add(a, uint32(bd))) = eV
L:
	eW = co + 1
	lv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(eW) < uint32(lv) {
		J = J + 44
		bc = bc + 8
		co = eW
		goto b0
	}
	goto af
b1:
	if 0 <= ad {
		goto b9
	}
	ep = 4
ca:
	ay = ep
	goto J
b9:
	ep = 8
	goto ca
b2:
	eq = 1
	goto b3
b4:
	if 0 <= af {
		goto cb
	}
	ex = 4
cc:
	be = ex
	goto K
cb:
	ex = 8
	goto cc
b5:
	ey = 1
	goto b6
b7:
	if be != ay {
		goto L
	}
	if ay != 0 {
		goto cd
	}
	ez = 31
	eA = af >> (uint(ez) % 32)
	bf = af ^ eA - eA
	eB = ae >> (uint(ez) % 32)
	bg = ae ^ eB - eB
	if uint32(bf) < uint32(bg) {
		goto ce
	}
	eC = bg
cf:
	eD = 3
	if uint32(bg) < uint32(bf) {
		goto cg
	}
	eE = bg
ch:
	eF = 31
	eG = ad >> (uint(eF) % 32)
	bh = ad ^ eG - eG
	eH = ac >> (uint(eF) % 32)
	bi = ac ^ eH - eH
	if uint32(bh) < uint32(bi) {
		goto ci
	}
	eI = bi
cj:
	eJ = 3
	if uint32(bi) < uint32(bh) {
		goto ck
	}
	eK = bi
cl:
	eL = ad + af
	eM = 31
	eN = eL >> (uint(eM) % 32)
	bj = eL ^ eN - eN
	eO = ac + ae
	eP = eO >> (uint(eM) % 32)
	bk = eO ^ eP - eP
	if uint32(bj) < uint32(bk) {
		goto cm
	}
	eQ = bk
cn:
	eR = 3
	if uint32(bk) < uint32(bj) {
		goto co
	}
	eS = bk
cp:
	eT = int32(uint32(eQ*eR)>>(uint(eR)%32)) + eS
	if base.B2i32(int32(uint32(eC*eD)>>(uint(eD)%32))+eE+(int32(uint32(eI*eJ)>>(uint(eJ)%32))+eK)-eT < int32(uint32(eT)>>4)) == 0 {
		goto L
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bd)))
	eU = lu
cq:
	eV = eU | 2
	goto b8
cd:
	eU = ee
	goto cq
ce:
	eC = bf
	goto cf
cg:
	eE = bf
	goto ch
ci:
	eI = bh
	goto cj
ck:
	eK = bh
	goto cl
cm:
	eQ = bj
	goto cn
co:
	eS = bj
	goto cp
ag:
	bZ = 0 - kk
	goto ah
ai:
	cq = 2147483647
	goto an
aj:
	km = 0 - kl
	goto ak
al:
	ko = 0 - kn
	goto am
ao:
	cs = cr - e1
	goto ap
aq:
	e2 = cr - cs
	goto ar
as:
	B = bl - cq
	goto at
au:
	bm = lA + ag
	goto av
aw:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if ai == lC {
		goto k
	}
	goto ax
az:
	ct = e7
	goto aA
aB:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ai == lE {
		goto z
	}
	goto aC
aE:
	cu = fg
	goto aF
aG:
	cv = bn
	H = base.I64_extend_i32_s(B)
	goto y
aJ:
	aB = d + 1444
	goto l
aI:
	aB = fm
	goto l
aK:
	w = aB
	fo = fn
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int64(*(*int32)(unsafe.Add(a, uint32(w+8))))
	kw = H * os
	b0 = 63
	b1 = 32768
	b2 = 16
	ot = int64(uint64(kw+kw>>(uint(b0)%64)+b1) >> (uint(b2) % 64))
	*(*uint32)(unsafe.Add(a, uint32(w+24))) = uint32(ot)
	fp = w + 32
	ou = int64(*(*int32)(unsafe.Add(a, uint32(w+12))))
	kx = H * ou
	*(*int32)(unsafe.Add(a, uint32(fp))) = ai + base.I32_wrap_i64(int64(uint64(kx+kx>>(uint(b0)%64)+b1)>>(uint(b2)%64)))
	ov = int64(*(*int32)(unsafe.Add(a, uint32(w+16))))
	ky = H * ov
	*(*int32)(unsafe.Add(a, uint32(w+28))) = ai + base.I32_wrap_i64(int64(uint64(ky+ky>>(uint(b0)%64)+b1)>>(uint(b2)%64)))
	ow = int64(*(*int32)(unsafe.Add(a, uint32(w+4))))
	kz = H * ow
	*(*int32)(unsafe.Add(a, uint32(w+20))) = (32 + base.I32_wrap_i64(int64(uint64(kz+kz>>(uint(b0)%64)+b1)>>(uint(b2)%64)))) & -64
	fq = fo - 1
	if fq != 0 {
		w = fp
		fo = fq
		goto cr
	}
	goto aL
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(d)+1444))
	fu = fs
	aC = d + 416
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ft == 0 {
		goto M
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = d + 1476
	fv = ft
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aD-28)))
	fw = lH - lI
	fx = fw >> 31
	kA = H * base.I64_extend_i32_u(fw^fx-fx)
	if base.I32_wrap_i64(int64(uint64(kA+kA>>63+32768)>>16)) <= 63 {
		goto cu
	}
	fy = fv - 1
	if fy != 0 {
		aD = aD + 32
		fv = fy
		goto ct
	}
M:
	fz = fu - 1
	if fz != 0 {
		fu = fz
		aC = aC + 32
		goto cs
	}
	goto aN
cu:
	ox = *(*int64)(unsafe.Add(a, uint32(aD-4)))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(aD-12)))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = oy
	goto M
aQ:
	fG = fD - 1
	if fG != 0 {
		aF = aF + 32
		fD = fG
		goto aP
	}
	goto A
aS:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = cy
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cy
	fK = aH & 1
	if fK != 0 {
		goto cv
	}
	fL = 4
cw:
	lO = *(*int32)(unsafe.Add(a, uint32(bo+fL)))
	if fK != 0 {
		goto cx
	}
	fM = 0
cy:
	lP = *(*int32)(unsafe.Add(a, uint32(bo+fM)))
	*(*int32)(unsafe.Add(a, uint32(aj)+36)) = lP
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = lO
	fN = aj + 44
	fO = bo + 8
	fP = aI - 1
	goto aT
cv:
	fL = cy
	goto cw
cx:
	fM = 4
	goto cy
aV:
	fR = L
	goto aW
aX:
	fS = 4
	goto aY
aZ:
	fT = 12
	goto a0
a1:
	fU = 8
	goto a2
a3:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cz = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = 3
	fY = lU + cz<<(uint(fX)%32)
	lV = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if uint32(fX) <= uint32(lV) {
		goto cA
	}
cB:
	f5 = cz + 1
	if f5 != fW {
		cz = f5
		goto cz
	}
	goto a4
cA:
	cA = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	lW = *(*int32)(unsafe.Add(a, uint32(fZ)+32))
	cB = cA
	cD = lW
	cE = fZ
	N = cB
	cC = cD
	f0 = cE
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if cC < aK {
		goto cD
	}
cE:
	if aK < cC {
		goto cF
	}
cG:
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = f1 | 64
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+36))
	f3 = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	if f2 < f3 {
		goto cH
	}
	if f2 <= f3 {
		goto p
	}
	f4 = 320
cI:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = f4 | f1
p:
	if aJ != cA {
		cB = aJ
		cD = aK
		cE = N
		N = cB
		cC = cD
		f0 = cE
		goto cC
	}
	goto cB
cD:
	lX = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	if aK < lX {
		goto p
	}
	goto cE
cF:
	lY = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	if lY < aK {
		goto p
	}
	goto cG
cH:
	f4 = 192
	goto cI
a5:
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cF = lZ
	f8 = f7
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15524(m, cF, f6, aG, c+8)
	a = m.M
	b = m.StepsLeft
	f9 = f8 - 1
	if f9 != 0 {
		cF = cF + 28
		f8 = f9
		goto cJ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ga = l4
	goto a6
a7:
	b3 = 0 - kC
	goto a8
a9:
	cJ = 2147483647
	goto ba
bb:
	cK = cI - cJ
	goto bc
bd:
	g = 12
	goto be
bf:
	x = 3
	goto bg
bh:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM == 0 {
		goto cK
	}
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	if uint32(gd) < uint32(cM) {
		goto cL
	}
	ge = cM
cM:
	bs = gc + 28
	bt = ge
	gf = cG
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bs)))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(gg) < uint32(gh) {
		goto cO
	}
	bu = gh
cP:
	if uint32(bt) < uint32(bu) {
		goto cQ
	}
cR:
	hh = 1
	hi = gf - hh
	if uint32(hh) < uint32(hi) {
		bs = bs + 16
		bt = bu
		gf = hi
		goto cN
	}
	goto bi
cK:
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = l6
	X = 0
	goto n
cL:
	ge = gd
	goto cM
cO:
	bu = gg
	goto cP
cQ:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gi = bs - 12
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(gi)))
	l8 = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == gj {
		goto N
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gm = ak & 3
	if gm == 0 {
		goto cS
	}
	bv = gl
	gn = gm
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bv+24))) = -1
	gp = bv + 16
	l9 = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = l9 & -5
	gq = bv + 28
	gr = gn - 1
	if gr != 0 {
		bv = gq
		gn = gr
		goto cT
	}
	gs = gq
	gt = ak & -4
cU:
	if uint32(ak) < 4 {
		goto N
	}
	p = gs
	gu = gt
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = -1
	*(*int32)(unsafe.Add(a, uint32(p+24))) = bw
	*(*int32)(unsafe.Add(a, uint32(p+52))) = bw
	*(*int32)(unsafe.Add(a, uint32(p+80))) = bw
	*(*int32)(unsafe.Add(a, uint32(p+108))) = bw
	gv = p + 16
	ma = *(*int32)(unsafe.Add(a, uint32(gv)))
	bx = -5
	*(*int32)(unsafe.Add(a, uint32(gv))) = ma & bx
	gw = p + 44
	mb = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = mb & bx
	gx = p + 72
	mc = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = mc & bx
	gy = p + 100
	md = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = md & bx
	gz = gu - 4
	if gz != 0 {
		p = p + 112
		gu = gz
		goto cV
	}
N:
	if gk == 0 {
		goto cW
	}
	gA = 0
	cN = gA
	gB = gA
	cO = 16
	O = gj
	by = l8
	gC = gk
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == 0 {
		goto cY
	}
	cP = cN
	cQ = gB
	gD = by
cZ:
	if cP&cQ == 0 {
		P = O
		goto q
	}
	mf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cR = mf + cO
	gE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if gE&4 != 0 {
		P = O
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gE | 4
	if uint32(ak) <= uint32(O) {
		P = O
		goto q
	}
	mg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(mg+O<<2))) = cR - 16
	P = O + 1
q:
	gF = 1
	gG = gC - gF
	if gG != 0 {
		cN = int32(uint32(cP) >> (uint(gF) % 32))
		gB = cQ
		cO = cO + 28
		O = P
		by = gD
		gC = gG
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	if 2 <= uint32(P) {
		goto c0
	}
O:
	gO = bu - bt
	if gO != 0 {
		goto c1
	}
c2:
	goto cR
cS:
	gs = gl
	gt = ak
	goto cU
cW:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto O
cY:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	cP = 128
	cQ = me
	gD = by + 1
	goto cZ
c0:
	gH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = gH
	aL = 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(gH+aL<<2)))
	mh = *(*int32)(unsafe.Add(a, uint32(gI)))
	aM = cS
	gJ = aL - 1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aM)))
	mi = *(*int32)(unsafe.Add(a, uint32(gK)))
	if mh <= mi {
		goto c5
	}
c6:
	gN = aL + 1
	if gN != P {
		cS = cS + 4
		aL = gN
		goto c3
	}
	goto O
c5:
	*(*int32)(unsafe.Add(a, uint32(aM))) = gI
	gL = 4
	*(*int32)(unsafe.Add(a, uint32(aM+gL))) = gK
	gM = gJ - 1
	if uint32(gM) < uint32(aL) {
		aM = aM - gL
		gJ = gM
		goto c4
	}
	goto c6
c1:
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	mj = base.B2i32(x == 12)
	if x == 12 {
		goto c7
	}
	gP = 128
c8:
	if x == 12 {
		goto c9
	}
	gQ = 256
da:
	j = l7 + bt*44
	gR = gO
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Q&16 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+32))
	mk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ml = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gS = (mk | ml) & x
	if gS&10 != 0 {
		goto dc
	}
	if gS != 0 {
		goto dd
	}
	if Q&64 == 0 {
		goto b
	}
	if Q&gQ != 0 {
		goto de
	}
	if Q&gP == 0 {
		goto g
	}
	if q == 0 {
		goto g
	}
	cX = aN
	g7 = q
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	mq = *(*int32)(unsafe.Add(a, uint32(cY)))
	mr = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	g8 = al - (mq + mr)
	g9 = 0
	if base.B2i32(g8 < g)&base.B2i32(g9-g8 < g) == g9 {
		goto dg
	}
	hb = cY
	hc = 1040
dh:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = hb
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = hc | Q
g:
	ms = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ms|base.B2i32(q == 0) != 0 {
		goto b
	}
	cZ = aN
	hd = q
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	he = *(*int32)(unsafe.Add(a, uint32(c0)))
	if al < he {
		goto P
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if mt+he < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c0
b:
	hg = gR - 1
	if hg != 0 {
		j = j + 44
		gR = hg
		goto db
	}
	goto c2
c7:
	gP = 256
	goto c8
c9:
	gQ = 128
	goto da
dc:
	if q == 0 {
		goto b
	}
	cT = aN
	gT = q
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cT)))
	mm = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = al - mm
	gW = 0
	if base.B2i32(gV < g)&base.B2i32(gW-gV < g) != gW {
		*(*int32)(unsafe.Add(a, uint32(j)+28)) = gU
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q | 528
		goto b
	}
	gX = gT - 1
	if gX != 0 {
		cT = cT + 4
		gT = gX
		goto dj
	}
	goto b
dd:
	if q == 0 {
		goto b
	}
	cU = aN
	gY = q
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	mn = *(*int32)(unsafe.Add(a, uint32(cV)))
	mo = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	gZ = al - (mn + mo)
	g0 = 0
	if base.B2i32(gZ < g)&base.B2i32(g0-gZ < g) != g0 {
		*(*int32)(unsafe.Add(a, uint32(j)+28)) = cV
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q | 1040
		goto b
	}
	g1 = gY - 1
	if g1 != 0 {
		cU = cU + 4
		gY = g1
		goto dk
	}
	goto b
de:
	if q == 0 {
		goto b
	}
	cW = aN
	g2 = q
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	mp = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = al - mp
	g5 = 0
	if base.B2i32(g4 < g)&base.B2i32(g5-g4 < g) != g5 {
		hb = g3
		hc = 528
		goto dh
	}
	g6 = g2 - 1
	if g6 != 0 {
		cW = cW + 4
		g2 = g6
		goto dl
	}
	goto g
dg:
	ha = g7 - 1
	if ha != 0 {
		cX = cX + 4
		g7 = ha
		goto df
	}
	goto g
P:
	hf = hd - 1
	if hf != 0 {
		cZ = cZ + 4
		hd = hf
		goto di
	}
	goto b
bj:
	ht = hn
	hu = am
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto E
bp:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	c3 = 128
	c4 = mC
	hE = bC + 1
	goto bq
br:
	hI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c6 = hI
	aO = 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+aO<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(hJ)))
	aP = c6
	hK = aO - 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aP)))
	mG = *(*int32)(unsafe.Add(a, uint32(hL)))
	if mF <= mG {
		goto do
	}
dp:
	hO = aO + 1
	if hO != S {
		c6 = c6 + 4
		aO = hO
		goto dm
	}
	goto E
do:
	*(*int32)(unsafe.Add(a, uint32(aP))) = hJ
	hM = 4
	*(*int32)(unsafe.Add(a, uint32(aP+hM))) = hL
	hN = hK - 1
	if uint32(hN) < uint32(aO) {
		aP = aP - hM
		hK = hN
		goto dn
	}
	goto dp
bs:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	mH = base.B2i32(x == 12)
	if x == 12 {
		goto dq
	}
	hP = 128
dr:
	if x == 12 {
		goto ds
	}
	hQ = 256
dt:
	k = mu
	hR = hj
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T&16 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+32))
	mI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	mJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hS = (mI | mJ) & x
	if hS&10 != 0 {
		goto dv
	}
	if hS != 0 {
		goto dw
	}
	if T&64 == 0 {
		goto c
	}
	if T&hQ != 0 {
		goto dx
	}
	if T&hP == 0 {
		goto h
	}
	if s == 0 {
		goto h
	}
	db = aQ
	h7 = s
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	mO = *(*int32)(unsafe.Add(a, uint32(dc)))
	mP = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	h8 = an - (mO + mP)
	h9 = 0
	if base.B2i32(h8 < g)&base.B2i32(h9-h8 < g) == h9 {
		goto dz
	}
	ib = dc
	ic = 1040
dA:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ib
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ic | T
h:
	mQ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if mQ|base.B2i32(s == 0) != 0 {
		goto c
	}
	dd = aQ
	id = s
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ie = *(*int32)(unsafe.Add(a, uint32(de)))
	if an < ie {
		goto Q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if mR+ie < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = de
c:
	ih = hR - 1
	if ih != 0 {
		k = k + 44
		hR = ih
		goto du
	}
	goto C
dq:
	hP = 256
	goto dr
ds:
	hQ = 128
	goto dt
dv:
	if s == 0 {
		goto c
	}
	c7 = aQ
	hT = s
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c7)))
	mK = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = an - mK
	hW = 0
	if base.B2i32(hV < g)&base.B2i32(hW-hV < g) != hW {
		*(*int32)(unsafe.Add(a, uint32(k)+28)) = hU
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = T | 528
		goto c
	}
	hX = hT - 1
	if hX != 0 {
		c7 = c7 + 4
		hT = hX
		goto dC
	}
	goto c
dw:
	if s == 0 {
		goto c
	}
	c8 = aQ
	hY = s
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	mL = *(*int32)(unsafe.Add(a, uint32(c9)))
	mM = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	hZ = an - (mL + mM)
	h0 = 0
	if base.B2i32(hZ < g)&base.B2i32(h0-hZ < g) != h0 {
		*(*int32)(unsafe.Add(a, uint32(k)+28)) = c9
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = T | 1040
		goto c
	}
	h1 = hY - 1
	if h1 != 0 {
		c8 = c8 + 4
		hY = h1
		goto dD
	}
	goto c
dx:
	if s == 0 {
		goto c
	}
	da = aQ
	h2 = s
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(da)))
	mN = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = an - mN
	h5 = 0
	if base.B2i32(h4 < g)&base.B2i32(h5-h4 < g) != h5 {
		ib = h3
		ic = 528
		goto dA
	}
	h6 = h2 - 1
	if h6 != 0 {
		da = da + 4
		h2 = h6
		goto dE
	}
	goto h
dz:
	ia = h7 - 1
	if ia != 0 {
		db = db + 4
		h7 = ia
		goto dy
	}
	goto h
Q:
	ig = id - 1
	if ig != 0 {
		dd = dd + 4
		id = ig
		goto dB
	}
	goto c
bt:
	W = C
	X = 0
	goto n
bu:
	mS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if mS == 0 {
		goto R
	}
	ii = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ii&16 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ii | 16
R:
	ij = C + 44
	ik = U - 1
	goto bv
bx:
	iq = 0
	if X == iq {
		aq = W
		bI = iq
		goto H
	}
	t = W
	ir = X
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if mV&12 == 0 {
		goto dG
	}
dH:
	df = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if df&16 != 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	is = *(*int32)(unsafe.Add(a, uint32(l2)+412))
	if is == 0 {
		dg = df
		goto S
	}
	it = *(*int32)(unsafe.Add(a, uint32(l2)+2488))
	aR = l2 + 440
	iu = is
	aS = df
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aR-12)))
	iv = bD - mX
	if iv < 0-it {
		dg = aS
		goto S
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aR-16)))
	if mY+it < bD {
		bE = aS
		goto T
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2492)))
	if mZ == 0 {
		goto dJ
	}
dK:
	m1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = m1
	iw = aS | 48
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = iw
	bE = iw
T:
	ix = iu - 1
	if ix != 0 {
		aR = aR + 32
		iu = ix
		aS = bE
		goto dI
	}
	dg = bE
S:
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+928))
	if dh == 0 {
		goto i
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l2)+2488))
	aT = l2 + 928 + dh<<5
	iz = dh
	bF = dg
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aT-20)))
	iA = m2 - bD
	if iA < 0-iy {
		goto i
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aT-16)))
	if bD < m3-iy {
		di = bF
		goto U
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2492)))
	if m4 == 0 {
		goto dM
	}
dN:
	m6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = m6
	iB = bF | 48
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = iB
	di = iB
U:
	iC = iz - 1
	if iC != 0 {
		aT = aT - 32
		iz = iC
		bF = di
		goto dL
	}
i:
	iD = ir - 1
	if iD != 0 {
		t = t + 44
		ir = iD
		goto dF
	}
	goto by
dG:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if mW&12 == 0 {
		goto i
	}
	goto dH
dJ:
	m0 = *(*int32)(unsafe.Add(a, uint32(l2)+2484))
	if m0 < iv {
		bE = aS
		goto T
	}
	goto dK
dM:
	m5 = *(*int32)(unsafe.Add(a, uint32(l2)+2484))
	if m5 <= iA {
		di = bF
		goto U
	}
	goto dN
bA:
	dj = u - 24
	ao = *(*int32)(unsafe.Add(a, uint32(dj)))
	if ao&512 != 0 {
		goto dO
	}
	if ao&1024 != 0 {
		goto dP
	}
	nb = *(*int32)(unsafe.Add(a, uint32(u-8)))
	nc = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = nb - nc
	if Y <= 0 {
		goto dQ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ap <= Y {
		goto dR
	}
	bH = 0
	kG = base.I64_extend_i32_s(ap)
	ne = base.B2i32(ap < bH)
	if ap < bH {
		goto dS
	}
	b4 = kG
dT:
	if b4 == 0 {
		goto dU
	}
	kH = base.I64_extend_i32_s(bG)
	if bG < 0 {
		goto dV
	}
	kI = kH
dW:
	kJ = base.I64_extend_i32_s(Y)
	if Y < 0 {
		goto dX
	}
	kK = kJ
dY:
	oC = base.I64_div_u_s(kI*kK+int64(uint64(b4)>>1), b4)
	dk = base.I32_wrap_i64(oC)
dZ:
	dl = 0
	iH = Y>>31 | 1
	if bG < dl {
		goto d0
	}
	dm = iH
d1:
	if ap < bH {
		goto d2
	}
	iI = dm
d3:
	if iI < 0 {
		goto d4
	}
	iJ = dk
d5:
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ + iG
	nf = *(*int32)(unsafe.Add(a, uint32(dj)))
	aU = nf
j:
	*(*int32)(unsafe.Add(a, uint32(dj))) = aU | 32
	goto bB
dO:
	m8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = m8
	aU = ao
	goto j
dP:
	m9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	na = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = m9 + na
	aU = ao
	goto j
dQ:
	nd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	kE = base.I64_extend_i32_s(Y) * kD
	*(*int32)(unsafe.Add(a, uint32(u))) = nd + base.I32_wrap_i64(int64(uint64(kE+kE>>63+32768)>>16))
	aU = ao
	goto j
dR:
	kF = base.I64_extend_i32_u(Y-ap) * kD
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(int64(uint64(kF+kF>>63+32768)>>16)) + (bG + iG)
	aU = ao
	goto j
dS:
	b4 = 0 - kG
	goto dT
dU:
	dk = 2147483647
	goto dZ
dV:
	kI = 0 - kH
	goto dW
dX:
	kK = 0 - kJ
	goto dY
d0:
	dm = dl - iH
	goto d1
d2:
	iI = dl - dm
	goto d3
d4:
	iJ = bH - dk
	goto d5
bD:
	iO = 0
	m.StepsLeft = b - 1
	nk = Fn14966(m, iL, 4, iO, bJ, iO, c+124)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if nm != 0 {
		goto e
	}
	v = nk
	goto bE
bG:
	iP = v + aV<<2
	if aV == 0 {
		goto d6
	}
	no = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	bK = iP
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = bK - 4
	iQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	np = *(*int32)(unsafe.Add(a, uint32(iQ)+32))
	if np <= no {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = iQ
	if uint32(v) < uint32(bL) {
		bK = bL
		goto d7
	}
	dp = bL
V:
	*(*int32)(unsafe.Add(a, uint32(dp))) = aW
	D = aV + 1
	goto bH
d6:
	dp = iP
	goto V
d8:
	dp = bK
	goto V
bJ:
	iU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	iV = 0
	if base.B2i32(iU == iV)|base.B2i32(ar&64 == iV) != 0 {
		goto o
	}
	nq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if iU != nq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = iT & -3
	goto bK
W:
	dr = *(*int32)(unsafe.Add(a, uint32(v+iY<<2-4)))
	ds = iS
	dt = D
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ds)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+32))
	if nw < Z {
		du = dt
		goto ea
	}
	iZ = dt - 1
	if iZ != 0 {
		ds = ds - 4
		dt = iZ
		goto d9
	}
	du = 0
ea:
	if du == D {
		goto eb
	}
	dv = *(*int32)(unsafe.Add(a, uint32(dr)+32))
	if dv == Z {
		goto ec
	}
	dw = *(*int32)(unsafe.Add(a, uint32(v+du<<2)))
	i1 = *(*int32)(unsafe.Add(a, uint32(dw)+32))
	if i1 == Z {
		goto ed
	}
	dx = Z - dv
	nB = *(*int32)(unsafe.Add(a, uint32(dw)+40))
	i2 = *(*int32)(unsafe.Add(a, uint32(dr)+40))
	dy = nB - i2
	bN = i1 - dv
	bO = 0
	kO = base.I64_extend_i32_s(bN)
	nC = base.B2i32(bN < bO)
	if bN < bO {
		goto ee
	}
	b5 = kO
ef:
	if b5 == 0 {
		goto eg
	}
	kP = base.I64_extend_i32_s(dy)
	if dy < 0 {
		goto eh
	}
	kQ = kP
ei:
	kR = base.I64_extend_i32_s(dx)
	if dx < 0 {
		goto ej
	}
	kS = kR
ek:
	oD = base.I64_div_u_s(kQ*kS+int64(uint64(b5)>>1), b5)
	dz = base.I32_wrap_i64(oD)
el:
	dA = 0
	i3 = dx>>31 | 1
	if dy < dA {
		goto em
	}
	dB = i3
en:
	if bN < bO {
		goto eo
	}
	i4 = dB
ep:
	if i4 < 0 {
		goto eq
	}
	i5 = dz
er:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = i5 + i2
	nD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = nD
	goto f
bL:
	dq = v
	bM = 0
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+32))
	if Z < ns {
		goto et
	}
	iW = bM + 1
	if D != iW {
		dq = dq + 4
		bM = iW
		goto es
	}
	iY = D
	goto W
et:
	if bM != 0 {
		iY = bM
		goto W
	}
	goto bM
eb:
	i0 = *(*int32)(unsafe.Add(a, uint32(iS)))
	nx = *(*int32)(unsafe.Add(a, uint32(i0)+40))
	ny = *(*int32)(unsafe.Add(a, uint32(i0)+32))
	kN = base.I64_extend_i32_s(Z-ny) * kL
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = nx + base.I32_wrap_i64(int64(uint64(kN+kN>>63+32768)>>16))
	aX = ar
	goto f
ec:
	nz = *(*int32)(unsafe.Add(a, uint32(dr)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = nz
	aX = ar
	goto f
ed:
	nA = *(*int32)(unsafe.Add(a, uint32(dw)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = nA
	aX = ar
	goto f
ee:
	b5 = 0 - kO
	goto ef
eg:
	dz = 2147483647
	goto el
eh:
	kQ = 0 - kP
	goto ei
ej:
	kS = 0 - kR
	goto ek
em:
	dB = dA - i3
	goto en
eo:
	i4 = dA - dB
	goto ep
eq:
	i5 = bO - dz
	goto er
bN:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i8 = nF + br
	b6 = int64(*(*int32)(unsafe.Add(a, uint32(i8)+200)))
	nG = *(*int32)(unsafe.Add(a, uint32(i8)+204))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = nG
	bP = nH
	i9 = i7
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if ja == 0 {
		bV = aY
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	jb = dC + ja*44
	jc = 0
	bQ = dC
	jd = jc
	bR = jc
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR != 0 {
		goto ew
	}
	je = bQ
ex:
	nI = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	jf = nI & 32
	if jf != 0 {
		goto ey
	}
	E = bR
ez:
	dD = int32(uint32(jf)>>5) + jd
	jg = bQ + 44
	if uint32(jg) < uint32(jb) {
		bQ = jg
		jd = dD
		bR = E
		goto ev
	}
	if uint32(dD) < 2 {
		goto eA
	}
	aa = E
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a0 == E {
		bV = aY
		goto r
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if nK&32 != 0 {
		aa = a0
		goto X
	}
	ji = a0
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if nL&32 == 0 {
		ji = F
		goto eB
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if bS <= bT {
		goto eC
	}
	jj = bT
	ab = bS - bT
	jk = F
	jl = aa
eD:
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+40))
	jn = *(*int32)(unsafe.Add(a, uint32(jk)+40))
	if ab == 0 {
		goto eE
	}
	dF = jm - jn
	dG = 0
	kV = base.I64_extend_i32_s(ab)
	nM = base.B2i32(ab < dG)
	if ab < dG {
		goto eF
	}
	b7 = kV
eG:
	if b7 == 0 {
		goto eH
	}
	kW = base.I64_extend_i32_s(dF)
	if dF < 0 {
		goto eI
	}
	kX = kW
eJ:
	oG = base.I64_div_u_s(kX<<16+int64(uint64(b7)>>1), b7)
	dH = base.I32_wrap_i64(oG)
eK:
	if base.B2i32(dF < 0)^nM != 0 {
		goto eL
	}
	jo = dH
eM:
	nN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jp = nN
	kY = base.I64_extend_i32_s(jo)
eN:
	bU = jp
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(bU)+32))
	a1 = nO - jj
	if a1 <= 0 {
		goto eP
	}
	if ab <= a1 {
		goto eQ
	}
	kZ = kY * base.I64_extend_i32_u(a1)
eR:
	dQ = kZ
	jq = jn
eS:
	*(*int32)(unsafe.Add(a, uint32(bU)+40)) = jq + base.I32_wrap_i64(int64(uint64(dQ+dQ>>63+32768)>>16))
	jr = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if jr != F {
		bU = jr
		goto eO
	}
	if E != F {
		aa = F
		goto X
	}
	bV = aY
r:
	js = i9 - 1
	if js != 0 {
		aY = bV
		bP = bP + 8
		i9 = js
		goto eu
	}
	goto bO
ew:
	je = bR
	goto ex
ey:
	E = je
	goto ez
eA:
	if dD == 1 {
		goto eT
	}
	dE = aY
eU:
	aZ = dC
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != E {
		goto eW
	}
eX:
	jh = aZ + 44
	if uint32(jh) < uint32(jb) {
		aZ = jh
		goto eV
	}
	bV = dE
	goto r
eT:
	nJ = *(*int32)(unsafe.Add(a, uint32(E)+40))
	oE = int64(*(*int32)(unsafe.Add(a, uint32(E)+32)))
	kT = oE * b6
	dE = nJ - base.I32_wrap_i64(int64(uint64(kT+kT>>63+32768)>>16))
	goto eU
eW:
	oF = int64(*(*int32)(unsafe.Add(a, uint32(aZ+32))))
	kU = oF * b6
	*(*int32)(unsafe.Add(a, uint32(aZ+40))) = dE + base.I32_wrap_i64(int64(uint64(kU+kU>>63+32768)>>16))
	goto eX
eC:
	jj = bS
	ab = bT - bS
	jk = aa
	jl = F
	goto eD
eE:
	jp = a0
	kY = 65536
	goto eN
eF:
	b7 = 0 - kV
	goto eG
eH:
	dH = 2147483647
	goto eK
eI:
	kX = 0 - kW
	goto eJ
eL:
	jo = dG - dH
	goto eM
eP:
	kZ = base.I64_extend_i32_s(a1) * b6
	goto eR
eQ:
	dQ = base.I64_extend_i32_u(a1-ab) * b6
	jq = jm
	goto eS
bP:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nP = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	if cL != 0 {
		goto eY
	}
	jv = 64
eZ:
	nR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = nR + 40
	bX = nQ
	dI = 0
	jw = jt
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if cL != 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = jx
e2:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(bW-24))))
	if nS&16 != 0 {
		goto e3
	}
	dJ = jw
e4:
	jz = dI + 1
	if uint32(jz) < uint32(dJ) {
		bW = bW + 44
		bX = bX + 8
		dI = jz
		jw = dJ
		goto e0
	}
	goto bQ
eY:
	jv = 32
	goto eZ
e1:
	*(*int32)(unsafe.Add(a, uint32(bX))) = jx
	goto e2
e3:
	jy = nP + dI
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	nU = nT | jv
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(nU)
	nV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = nV
	goto e4
bR:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = 0
	nW = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if nW == ag {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ag
	jA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if jA == 0 {
		goto s
	}
	k0 = base.I64_extend_i32_s(ag)
	oH = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	k1 = k0 * oH
	jB = base.I32_wrap_i64(int64(uint64(k1+k1>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = jB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (jB + 32) & -64
	jC = jA - 1
	if jC == 0 {
		goto s
	}
	a2 = e + 20
	jD = jC
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oI = int64(*(*int32)(unsafe.Add(a, uint32(a2))))
	k2 = oI * k0
	jF = base.I32_wrap_i64(int64(uint64(k2+k2>>63+32768) >> 16))
	jG = jF - jE
	jH = jG >> 31
	if uint32(jG^jH-jH) < 128 {
		goto e8
	}
	dK = jF
e9:
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = dK
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = (dK + 32) & -64
	jI = jD - 1
	if jI != 0 {
		a2 = a2 + 12
		jD = jI
		goto e7
	}
s:
	nY = *(*int32)(unsafe.Add(a, uint32(e)+404))
	if nY == l {
		goto fa
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(e)+408)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+404)) = l
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if jJ == 0 {
		goto Y
	}
	k3 = base.I64_extend_i32_s(l)
	oJ = int64(*(*int32)(unsafe.Add(a, uint32(e)+212)))
	k4 = k3 * oJ
	jK = base.I32_wrap_i64(int64(uint64(k4+k4>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = jK
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = (jK + 32) & -64
	jL = jJ - 1
	if jL == 0 {
		goto Y
	}
	a3 = e + 224
	jM = jL
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e)+216))
	oK = int64(*(*int32)(unsafe.Add(a, uint32(a3))))
	k5 = oK * k3
	jO = base.I32_wrap_i64(int64(uint64(k5+k5>>63+32768) >> 16))
	jP = jO - jN
	jQ = jP >> 31
	if uint32(jP^jQ-jQ) < 128 {
		goto fd
	}
	dL = jO
fe:
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = dL
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = (dL + 32) & -64
	jR = jM - 1
	if jR != 0 {
		a3 = a3 + 12
		jM = jR
		goto fc
	}
Y:
	n0 = *(*int32)(unsafe.Add(a, uint32(e)+2476))
	*(*uint8)(unsafe.Add(a, uint32(e)+2492)) = uint8(base.B2i32(l < n0))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+2480))
	if bY <= 0 {
		goto ff
	}
	dR = base.I64_extend_i32_s(l)
	k6 = dR * base.I64_extend_i32_u(bY)
	if base.I32_wrap_i64(int64(uint64(k6+k6>>63+32768)>>16)) < 33 {
		dM = bY
		I = dR
		goto Z
	}
	n1 = base.I32_div_s(int32(2097152), l)
	dM = n1
	I = dR
Z:
	jS = e + 412
	*(*int32)(unsafe.Add(a, uint32(e)+2484)) = dM
	jT = e + 928
	dN = 0
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch dN {
	case 0:
		a4 = jS
		goto t
	case 1:
		goto fh
	case 2:
		goto fi
	default:
	}
	a4 = e + 1960
t:
	jU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if jU != 0 {
		goto fj
	}
fk:
	jY = dN + 1
	if jY != 4 {
		dN = jY
		goto fg
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(jS)))
	if jZ != 0 {
		goto fl
	}
fm:
	j7 = *(*int32)(unsafe.Add(a, uint32(jT)))
	if j7 == 0 {
		goto aa
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+1960))
	j9 = j7
	a7 = e + 932
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j8 == 0 {
		goto u
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = e + 1992
	ka = j8
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(a8-28)))
	kb = n4 - n5
	kc = kb >> 31
	lc = I * base.I64_extend_i32_u(kb^kc-kc)
	if 64 <= base.I32_wrap_i64(int64(uint64(lc+lc>>63+32768)>>16)) {
		goto fp
	}
	oS = *(*int64)(unsafe.Add(a, uint32(a8-4)))
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(a8-12)))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = oT
u:
	ke = j9 - 1
	if ke != 0 {
		j9 = ke
		a7 = a7 + 32
		goto fn
	}
aa:
	goto bS
e5:
	nX = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if as == nX {
		goto s
	}
	goto e6
e8:
	dK = jE
	goto e9
fa:
	nZ = *(*int32)(unsafe.Add(a, uint32(e)+408))
	if as == nZ {
		goto aa
	}
	goto fb
fd:
	dL = jN
	goto fe
ff:
	dM = bY
	I = base.I64_extend_i32_s(l)
	goto Z
fi:
	a4 = e + 1444
	goto t
fh:
	a4 = jT
	goto t
fj:
	z = a4
	jV = jU
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = int64(*(*int32)(unsafe.Add(a, uint32(z+8))))
	k7 = I * oL
	b8 = 63
	b9 = 32768
	ca = 16
	oM = int64(uint64(k7+k7>>(uint(b8)%64)+b9) >> (uint(ca) % 64))
	*(*uint32)(unsafe.Add(a, uint32(z+24))) = uint32(oM)
	jW = z + 32
	oN = int64(*(*int32)(unsafe.Add(a, uint32(z+12))))
	k8 = I * oN
	*(*int32)(unsafe.Add(a, uint32(jW))) = as + base.I32_wrap_i64(int64(uint64(k8+k8>>(uint(b8)%64)+b9)>>(uint(ca)%64)))
	oO = int64(*(*int32)(unsafe.Add(a, uint32(z+16))))
	k9 = I * oO
	*(*int32)(unsafe.Add(a, uint32(z+28))) = as + base.I32_wrap_i64(int64(uint64(k9+k9>>(uint(b8)%64)+b9)>>(uint(ca)%64)))
	oP = int64(*(*int32)(unsafe.Add(a, uint32(z+4))))
	la = I * oP
	*(*int32)(unsafe.Add(a, uint32(z+20))) = (32 + base.I32_wrap_i64(int64(uint64(la+la>>(uint(b8)%64)+b9)>>(uint(ca)%64)))) & -64
	jX = jV - 1
	if jX != 0 {
		z = jW
		jV = jX
		goto fq
	}
	goto fk
fl:
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+1444))
	j1 = jZ
	a5 = e + 416
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j0 == 0 {
		goto ab
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = e + 1476
	j2 = j0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(a6-28)))
	j3 = n2 - n3
	j4 = j3 >> 31
	lb = I * base.I64_extend_i32_u(j3^j4-j4)
	if base.I32_wrap_i64(int64(uint64(lb+lb>>63+32768)>>16)) <= 63 {
		goto ft
	}
	j5 = j2 - 1
	if j5 != 0 {
		a6 = a6 + 32
		j2 = j5
		goto fs
	}
ab:
	j6 = j1 - 1
	if j6 != 0 {
		j1 = j6
		a5 = a5 + 32
		goto fr
	}
	goto fm
ft:
	oQ = *(*int64)(unsafe.Add(a, uint32(a6-4)))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(a6-12)))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = oR
	goto ab
fp:
	kd = ka - 1
	if kd != 0 {
		a8 = a8 + 32
		ka = kd
		goto fo
	}
	goto u
	goto u
}
func Fn15626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d5, c, d, bv, bw, p, bx, by, z, A, bz, bA, T, U, bB int32
	var B, C, bC, V, W, bD, D, E, bE, bF, X, Y, bG, F, G, bH int32
	var Z, aa, ab, ac, ad, aB, bI, bJ, bK, bL, bM, aC, bN, H, I, bO int32
	var ae, af, aD, aE, aF, bP, bQ, bR, bS, aG, bT, aH, J, aI, ag, ah int32
	var d6, d7, bU, ai, d8, d9, bV, bW, aj, ea, eb, bX, ak, ec, ed, bY int32
	var al, ee, ef, bZ, q, eg, b0, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, aJ, b1, b2, eu, ev, b3, b4, aK, ew, b5, ex, b6 int32
	var ey, b7, aL, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var aM, eM, eN, aN, eO, eP, b8, eQ, eR, eS, eT, b9, eU, eV, ca, am int32
	var eW, aO, eX, eY, aP, eZ, e0, cb, e1, e2, e3, e4, an, cc, r, e5 int32
	var e6, cd, e7, e8, e9, fa, fb, ce, fc, fd, fe, cf, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, k, l, fr, fs, cg, ft, fu, ch int32
	var fv, ci, fw, fx, cj, fy, ck, fz, cl, cm, fA, fB, cn, co, fC, cp int32
	var fD, cq, cr, fE, fF, cs, ct, fG, fH, fI, fJ, fK, fL, cu, fM, fN int32
	var fO, ao, ap, cv, fP, cw, aQ, fQ, fR, aR, fS, aS, fT, cx, fU, cy int32
	var cz, cA, cB, fV, fW, fX, fY, fZ, cC, f0, f1, f2, cD, f3, cE, aT int32
	var aU, aq, aV, f4, f5, f6, f7, cF, f8, s, cG, cH, f9, cI, aW, aX int32
	var ar, aY, ga, gb, gc, gd, cJ, ge, t, cK, cL, gf, n, aZ, a0, K int32
	var a1, gg, a2, h, cM, gh, cN, gi, a3, as, cO, gj, cP, gk, cQ, cR int32
	var a4, u, cS, gl, cT, gm, gn, gp, gq, gr, cU, a5, L, cV, gs, cW int32
	var gt, gu, cX, at, cY, cZ, a6, f, c0, gv, c1, gw, gx, gy, gz, gA int32
	var gB, gC, c2, a7, N, c3, gD, c4, gE, gF, c5, v, au, gG, c6, i int32
	var av, a8, gH, w, c7, gI, c8, gJ, gK, c9, a9, ba, da, gL, db, gM int32
	var gN, gO, dc, gP, aw, dd, de, bb, g, df, gQ, dg, gR, gS, gT, gU int32
	var gV, gW, gX, dh, bc, O, di, gY, dj, gZ, g0, dk, P, bd, g1, be int32
	var g2, dl, g3, g4, bf, g5, dm, ax, g6, dn, j, o, do, g7, dp, bg int32
	var dq, dr, g8, ds, g9, dt, ha, du, bh, Q, dv, hb, dw, hc, hd, dx int32
	var he, dy, hf, hg, dz, hh, dA, ay, hi, dB, dC, bi, dD, hj, bj, dE int32
	var az, bk, hk, dF, dG, hl, dH, bl, hm, dI, R, bm, dJ, hn, ho, dK int32
	var bn, dL, dM, dN, hp, hq, hr, dO, dP, hs, ht, dQ, aA, x, hu, hv int32
	var dR, hw, S, hx, bo, hy, bp, dS, dT, hz, dU, y, dV, hA, hB, hC int32
	var bq, dW, dX, hD, hE, hF, hG, hH, dY, hI, hJ, dZ, d0, hK, hL, br int32
	var bs, hM, hN, bt, bu, hO, hP, d1, d2, hQ, hR, hS, hT, d3, hU, d4 int32
	var hV, hW, hX, hY int32
	_, _, _, _, _, _, _, _, _, _, _ = eA, eD, eG, e7, fa, fd, ff, fi, fl, fo, f1
	e = 0
	d5 = m.G0
	c = d5 - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+580))
	if e < l3 {
		goto Y
	}
	aG = e
	bT = 1
	aH = e
Z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	ag = J + aI<<4
	if aI == 0 {
		ai = e
		goto w
	}
	ah = J
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if d6 != 1196185926 {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if d7 == 0 {
		goto x
	}
	ai = 1
w:
	*(*uint8)(unsafe.Add(a, uint32(l1)+304)) = uint8(ai)
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+52))
	bV = 0
	bW = ai | base.B2i32(d9 != bV)
	if bW|base.B2i32(aI == bV) != 0 {
		q = bW
		goto h
	}
	aj = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ea != 1735162214 {
		goto y
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if eb == 0 {
		goto y
	}
	q = 1
h:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	b0 = m.T0[eg].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1128418371, l0, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	ej = m.T0[ei].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1128416340, l0, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1161972803, l0, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1651273571, l0, 0)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	m.StepsLeft = b - 1
	es = m.T0[er].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1935829368, l0, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aJ = bT & base.B2i32(es == 0)
	b1 = 1
	if q != 0 {
		aK = b1
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if b2 == 0 {
		aK = b1
		goto z
	}
	m.StepsLeft = b - 1
	eu = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b3 = 0
	b4 = base.B2i32(eu != b3)
	if aJ|b4 == b3 {
		b6 = 0
		goto ac
	}
	aK = b4
z:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	b5 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	if b5 != 0 {
		goto b
	}
	b6 = aK
ac:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+178)))
	if uint32((ey-16385)&65535) <= 49166 {
		goto ad
	}
	b7 = 0
	aL = base.B2i32(b0 != b7) & base.B2i32(ej != b7) & q
	ez = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	eJ = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if b6 == 0 {
		goto ae
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aM = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	if aM == 0 {
		goto af
	}
	if aM&255 != 142 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if eS == 1953658213 {
		am = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 143
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+52))
	if b9 == 0 {
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b9)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if eV == 0 {
		goto b
	}
ag:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = ca
	*(*uint16)(unsafe.Add(a, uint32(l1)+250)) = uint16(ca)
	am = aL
A:
	eW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aO = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 1)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aO
	if aO != 0 {
		cb = aO
		goto B
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	aP = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 1)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	if aP != 0 {
		cb = aP
		goto B
	}
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+305)) = uint8(e0)
ah:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	e2 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		an = am
		goto C
	}
	e4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(l1)+388)) = uint16(e4)
	an = am
C:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+104))
	r = 0
	if base.B2i32(cc == r)|base.B2i32(aJ|(base.B2i32(ep == r)|(base.B2i32(b0 == r)|base.B2i32(em == r))) == r) == r {
		goto ai
	}
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if cd != 0 {
		goto ak
	}
al:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	if ce != 0 {
		goto am
	}
an:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if cf != 0 {
		goto ao
	}
ap:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+68))
	m.StepsLeft = b - 1
	fi = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = fq
	k = l1 + 24
	l = l1 + 20
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+388)))
	if fr == 65535 {
		goto D
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+453)))
	if fs&1 == 0 {
		goto D
	}
	if aG&255 == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	ch = Fn15627(m, l1, 1, l)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ch
	if ch != 0 {
		goto b
	}
as:
	if aH == 0 {
		goto at
	}
au:
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if fx != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	cj = Fn15627(m, l1, 2, k)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cj
	if cj == 0 {
		goto i
	}
b:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return hY
Y:
	bv = l3 & 3
	bw = 0
	if 4 <= uint32(l3) {
		goto av
	}
	bI = e
	bJ = bw
	bK = e
	bL = e
aw:
	bM = bI
	aC = l4 + bJ<<3
	bN = bv
	H = bK
	I = bL
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	switch bO - 1768386662 {
	case 0:
		aD = 1
		aE = H
		aF = I
		goto ay
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		ae = H
		af = I
		goto m
	case 13:
		goto az
	default:
	}
	if bO != 1769169528 {
		ae = H
		af = I
		goto m
	}
	ae = H
	af = 1
m:
	aD = bM
	aE = ae
	aF = af
ay:
	bP = bN - 1
	if bP != 0 {
		bM = aD
		aC = aC + 8
		bN = bP
		H = aE
		I = aF
		goto ax
	}
	bQ = aD
	bR = aE
	bS = aF
aA:
	aG = bQ
	bT = base.B2i32(bS == 0)
	aH = bR
	goto Z
av:
	p = l4
	bx = e
	by = bw
	z = e
	A = e
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 1
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	switch bA - 1768386662 {
	case 0:
		bB = bz
		B = z
		C = A
		goto aC
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		T = z
		U = A
		goto n
	case 13:
		goto aD
	default:
	}
	if bA != 1769169528 {
		T = z
		U = A
		goto n
	}
	T = z
	U = 1
n:
	bB = bx
	B = T
	C = U
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	switch bC - 1768386662 {
	case 0:
		bD = bz
		D = B
		E = C
		goto aE
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		V = B
		W = C
		goto o
	case 13:
		goto aF
	default:
	}
	if bC != 1769169528 {
		V = B
		W = C
		goto o
	}
	V = B
	W = 1
o:
	bD = bB
	D = V
	E = W
aE:
	bE = 1
	bF = *(*int32)(unsafe.Add(a, uint32(p+16)))
	switch bF - 1768386662 {
	case 0:
		bG = bE
		F = D
		G = E
		goto aG
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		X = D
		Y = E
		goto p
	case 13:
		goto aH
	default:
	}
	if bF != 1769169528 {
		X = D
		Y = E
		goto p
	}
	X = D
	Y = 1
p:
	bG = bD
	F = X
	G = Y
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(p+24)))
	switch bH - 1768386662 {
	case 0:
		ab = bE
		ac = F
		ad = G
		goto aI
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		Z = F
		aa = G
		goto q
	case 13:
		goto aJ
	default:
	}
	if bH != 1769169528 {
		Z = F
		aa = G
		goto q
	}
	Z = F
	aa = 1
q:
	ab = bG
	ac = Z
	ad = aa
aI:
	aB = by + 4
	if l3&2147483644 != aB {
		p = p + 32
		bx = ab
		by = aB
		z = ac
		A = ad
		goto aB
	}
	if bv == 0 {
		bQ = ab
		bR = ac
		bS = ad
		goto aA
	}
	bI = ab
	bJ = aB
	bK = ac
	bL = ad
	goto aw
aD:
	T = 1
	U = A
	goto n
aF:
	V = 1
	W = C
	goto o
aH:
	X = 1
	Y = E
	goto p
aJ:
	Z = 1
	aa = G
	goto q
az:
	ae = 1
	af = I
	goto m
aK:
	ai = e
	goto w
x:
	bU = ah + 16
	if uint32(bU) < uint32(ag) {
		ah = bU
		goto aa
	}
	goto aK
aL:
	ak = J
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ec != 1128678944 {
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if ed == 0 {
		goto E
	}
	q = 1
	goto h
y:
	bX = aj + 16
	if uint32(bX) < uint32(ag) {
		aj = bX
		goto ab
	}
	goto aL
aN:
	al = J
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(al)))
	if ee != 1128678962 {
		goto F
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if ef == 0 {
		goto F
	}
	q = 1
	goto h
E:
	bY = ak + 16
	if uint32(bY) < uint32(ag) {
		ak = bY
		goto aM
	}
	goto aN
aP:
	q = 0
	goto h
F:
	bZ = al + 16
	if uint32(bZ) < uint32(ag) {
		al = bZ
		goto aO
	}
	goto aP
a:
	m.StepsLeft = b
	return 0
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	goto b
ae:
	an = aL
	goto C
aQ:
	if aN != 0 {
		goto b
	}
	am = aL
	goto A
af:
	eN = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	aN = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	if aN&255 != 142 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 147
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	b8 = *(*int32)(unsafe.Add(a, uint32(eP)+52))
	if b8 == 0 {
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if eR != 0 {
		goto ag
	}
	goto b
B:
	if cb&255 != 142 {
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	e5 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e5
	goto aj
ak:
	m.StepsLeft = b - 1
	e7 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	m.StepsLeft = b - 1
	fa = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto al
am:
	fc = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.StepsLeft = b - 1
	fd = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	ff = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto ap
i:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	fJ = Fn15012(m, fH, fI, c+28)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+804)) = fJ
	fL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fL != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+852))
	if fM&-2 == 2 {
		goto G
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+928))
	if fN != 0 {
		goto G
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+932))
	if fO == 0 {
		ao = cu
		goto aR
	}
G:
	ao = cu | 16384
aR:
	if an == 0 {
		ap = ao
		goto H
	}
	if aJ != 0 {
		goto aS
	}
	ap = ao | 1
H:
	cv = ap | 24
	if eJ == 0 {
		goto aT
	}
	aQ = cv
aU:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+788))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+504))
	if fR != 0 {
		goto aV
	}
	aR = aQ
aW:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+305)))
	if fS != 0 {
		goto aX
	}
	aS = aR
aY:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+876))
	if fT != 0 {
		goto aZ
	}
	cx = aS
a0:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fQ<<8&256 | cx
	if an == 0 {
		goto I
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+388)))
	if fU == 65535 {
		goto I
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+452)))
	cB = int32(uint32(cy)>>4)&2 | base.B2i32(cy&513 != 0)
a1:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cB | fV
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+524))
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+528))
	m.StepsLeft = b - 1
	fY = Fn15675(m, l1, fW, fX, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 0 {
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+532))
	if cC == 0 {
		goto J
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+536))
	m.StepsLeft = b - 1
	f1 = Fn15675(m, l1, cC, f0, 1)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
J:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < cD {
		goto a2
	}
a3:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if cH != 0 {
		goto a4
	}
a5:
	cL = 0
	gf = m.G0
	n = gf - 16
	m.G0 = n
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if aZ == cL {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < a0 {
		goto a6
	}
a7:
	i = a0
	av = aZ
	a8 = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	w = *(*int32)(unsafe.Add(a, uint32(gH+a8<<2)))
	if w == 0 {
		j = i
		o = av
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if c7 != 0 {
		goto a9
	}
	gI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c8 = gI
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(c8)+40))
	if gJ&-2 == 14 {
		j = i
		o = av
		goto r
	}
	if 0 < i {
		goto bb
	}
bc:
	gP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if gP == 1970170211 {
		goto bd
	}
	bd = w
be:
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	be = i + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	dl = Fn14966(m, g1, 4, i, be, g2, n+8)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = dl
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g4 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(dl+i<<2))) = bd
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if bf == 0 {
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	dm = bf
	ax = g5
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bd != g6 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
K:
	j = be
	o = bf
r:
	do = a8 + 1
	if uint32(do) < uint32(o) {
		i = j
		av = o
		a8 = do
		goto a8
	}
	if 0 < j {
		goto bh
	}
bi:
	if o == 0 {
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	du = o
	bh = ha
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bh)))
	if Q == 0 {
		goto L
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if dv != 0 {
		goto bk
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dw = hb
bl:
	hc = *(*int32)(unsafe.Add(a, uint32(dw)+40))
	if hc&-2 != 14 {
		goto L
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	dx = j + 1
	he = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	dy = Fn14966(m, hd, 4, j, dx, he, n+12)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = dy
	hg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dx
	*(*int32)(unsafe.Add(a, uint32(dy+j<<2))) = Q
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if dz == 0 {
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	dA = dz
	ay = hh
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if Q != hi {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
c:
	m.G0 = n + 16
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bi <= 0 {
		goto bo
	}
	dD = 1
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bj = 0
	dE = dD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = bj
	bk = hj + bj<<2
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bk)))
	dF = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if base.B2i32(dF == 1937337698)|base.B2i32(dF == 1970170211) != 0 {
		goto br
	}
	dG = az + 1
	if bi != dG {
		az = dG
		bk = bk + 4
		goto bq
	}
	if dE&1 == 0 {
		goto s
	}
bo:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if hl&2 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 281489831782755
	dH = 0
	m.StepsLeft = b - 1
	bl = Fn14967(m, 22249916, dH, c, dH)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	if bl == 0 {
		goto M
	}
	dI = bl & 255
	if dI == 163 {
		goto M
	}
	if dI != 7 {
		goto b
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+856))
	if R == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+178)))
	if dJ == 0 {
		goto O
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+388)))
	if hn == 65535 {
		goto O
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+390)))
	bn = dJ
	dL = ho
bs:
	dM = 0
	dN = c + 28
	m.StepsLeft = b - 1
	hp = Fn14913(m, bm, 16, dM, R, dM, dN)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = hp
	hr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hr != 0 {
		goto b
	}
	dO = 0
	m.StepsLeft = b - 1
	dP = Fn14966(m, bm, 4, dO, R, dO, dN)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ht != 0 {
		goto b
	}
	dQ = 0
	aA = dQ
	x = dQ
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+116))
	m.StepsLeft = b - 1
	dR = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, l1, aA, c)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dR
	if dR != 0 {
		y = x
		goto P
	}
	S = hu + x<<4
	hx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = 6
	hy = int32(uint32(hx) >> (uint(bo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(hy)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bp << (uint(bo) % 32)
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	dT = dS << (uint(bo) % 32)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dT
	hz = base.I32_div_s(bp*base.I32_extend16_s(dL)+int32(uint32(bn)>>1), bn)
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(hz)
	dU = 0
	if base.B2i32(bp == dU)|base.B2i32(dS == dU) != 0 {
		y = x
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(dP+x<<2))) = aA
	y = x + 1
P:
	dV = aA + 1
	if R != dV {
		aA = dV
		x = y
		goto bt
	}
	m.StepsLeft = b - 1
	hA = Fn14966(m, bm, 4, R, y, dP, c+28)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if y == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+860)) = hA
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = hC | 2
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq&3 == 0 {
		goto bu
	}
	dX = bq
bv:
	if dX&131073 == 0 {
		goto b
	}
	hD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+196)))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = hD
	hE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+198)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = hE
	hF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+200)))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = hF
	hG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+202)))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = hG
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+178)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(hH)
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+388)))
	hI = base.B2i32(dY == 65535)
	if dY == 65535 {
		goto Q
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+452)))
	if hJ&128 == 0 {
		goto Q
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+458)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(dZ)
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+460)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(d0)
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+462)))
	hL = hK + (dZ - d0)
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(hL)
t:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+226)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(hS)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+305)))
	if hT != 0 {
		goto bw
	}
	d3 = 74
bx:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(l1+d3))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(hU)
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+502)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+82)) = uint16(d4)
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+500)))
	hW = base.I32_div_s(d4, int32(-2))
	hX = hV + hW
	*(*uint16)(unsafe.Add(a, uint32(l1)+80)) = uint16(hX)
	goto b
D:
	m.StepsLeft = b - 1
	ck = Fn15627(m, l1, 21, l)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ck
	if ck != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if cl|aG&255 != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	cm = Fn15627(m, l1, 16, l)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cm
	if cm != 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	cn = fB
bz:
	if cn == 0 {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	cp = Fn15627(m, l1, 22, k)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cp
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if cq|aH != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	cr = Fn15627(m, l1, 17, k)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cr
	if cr != 0 {
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = fF
bD:
	if cs != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ct = Fn15627(m, l1, 2, k)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ct
	if ct != 0 {
		goto b
	}
	goto i
aq:
	m.StepsLeft = b - 1
	cg = Fn15627(m, l1, 16, l)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg
	if cg != 0 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l)))
	if fu != 0 {
		goto as
	}
	goto ar
at:
	m.StepsLeft = b - 1
	ci = Fn15627(m, l1, 17, k)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ci
	if ci != 0 {
		goto b
	}
	goto au
by:
	cn = cl
	goto bz
bA:
	m.StepsLeft = b - 1
	co = Fn15627(m, l1, 1, l)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	if co != 0 {
		goto b
	}
	goto bB
bC:
	cs = cq
	goto bD
aS:
	ap = ao | 131072
	goto H
aT:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	if fP == 196608 {
		goto bE
	}
	cw = ap | 536
bF:
	aQ = cw
	goto aU
bE:
	cw = cv
	goto bF
aV:
	aR = aQ | 4
	goto aW
aX:
	aS = aR | 32
	goto aY
aZ:
	cx = aS | 64
	goto a0
I:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+204)))
	cA = 1
	cB = (cz<<(uint(cA)%32) | int32(uint32(cz&2)>>(uint(cA)%32))) & 3
	goto a1
a2:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cE = cD
	aT = f3
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+10)))
	aV = 0
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+8)))
	switch f4 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		cF = 22250160
		goto R
	case 3:
		goto bJ
	default:
		s = aV
	}
f:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = s
	cG = cE - 1
	if cG != 0 {
		cE = cG
		aT = aT + 4
		goto bG
	}
	goto a3
R:
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	s = f8
	goto f
bJ:
	if base.B2i32(int32(base.Ui32(int32(1151))>>(uint(aq)%32))&1 == 0)|base.B2i32(10 < uint32(aq)) != 0 {
		s = aV
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[31])))
	cF = f7
	goto R
bI:
	if aq != 0 {
		s = aV
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[32]))
	s = f6
	goto f
bH:
	f5 = *(*int32)(unsafe.Add(a, _consts[33]))
	s = f5
	goto f
a4:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	cI = cH
	aW = f9
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+10)))
	aY = 0
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+8)))
	switch ga {
	case 0:
		goto bL
	case 1:
		goto bM
	case 2:
		cJ = 22250160
		goto S
	case 3:
		goto bN
	default:
		t = aY
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = t
	cK = cI - 1
	if cK != 0 {
		cI = cK
		aW = aW + 4
		goto bK
	}
	goto a5
S:
	ge = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	t = ge
	goto g
bN:
	if base.B2i32(int32(base.Ui32(int32(1151))>>(uint(ar)%32))&1 == 0)|base.B2i32(10 < uint32(ar)) != 0 {
		t = aY
		goto g
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[31])))
	cJ = gd
	goto S
bM:
	if ar != 0 {
		t = aY
		goto g
	}
	gc = *(*int32)(unsafe.Add(a, _consts[32]))
	t = gc
	goto g
bL:
	gb = *(*int32)(unsafe.Add(a, _consts[33]))
	t = gb
	goto g
a6:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	a1 = K + aZ<<2 - 4
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a2 = cL
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(gg+a2<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cM != 0 {
		goto bP
	}
	gh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cN = gh
bQ:
	gi = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	if gi&-2 == 14 {
		goto bR
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cR != 1970170211 {
		goto bS
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	if at == 0 {
		goto T
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if cY == 0 {
		goto T
	}
	cZ = at + cY<<2 - 4
	a6 = cZ
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	if f == 0 {
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if c0 != 0 {
		goto bU
	}
	gv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c1 = gv
bV:
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+40))
	if gw&-2 == 14 {
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gx != 1970170211 {
		goto d
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	switch gy {
	case 0:
		goto bW
	default:
	case 3:
		goto bX
	}
d:
	c2 = a6 - 4
	if uint32(at) <= uint32(c2) {
		a6 = c2
		goto bT
	}
	a7 = cZ
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(a7)))
	if N == 0 {
		goto U
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if c3 != 0 {
		goto bZ
	}
	gD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c4 = gD
b0:
	gE = *(*int32)(unsafe.Add(a, uint32(c4)+40))
	if gE&-2 == 14 {
		goto U
	}
	gF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if gF == 1970170211 {
		v = N
		goto k
	}
U:
	c5 = a7 - 4
	if uint32(at) <= uint32(c5) {
		a7 = c5
		goto bY
	}
T:
	v = 0
k:
	if v == 0 {
		goto j
	}
	au = v
u:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = au
	gG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 22249968
j:
	c6 = a2 + 1
	if c6 != a0 {
		a2 = c6
		goto bO
	}
	goto a7
bP:
	cN = cM
	goto bQ
bR:
	a3 = a1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a3)))
	if as != 0 {
		goto b2
	}
b3:
	cQ = a3 - 4
	if uint32(K) <= uint32(cQ) {
		a3 = cQ
		goto b1
	}
	goto j
b2:
	cO = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if cO != 0 {
		goto b4
	}
	gj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	cP = gj
b5:
	gk = *(*int32)(unsafe.Add(a, uint32(cP)+40))
	if gk&-2 == 14 {
		au = as
		goto u
	}
	goto b3
b4:
	cP = cO
	goto b5
bS:
	a4 = a1
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(a4)))
	if u == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if cS != 0 {
		goto b7
	}
	gl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cT = gl
b8:
	gm = *(*int32)(unsafe.Add(a, uint32(cT)+40))
	if gm&-2 == 14 {
		goto v
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if gn != gp {
		goto v
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if gq == gr {
		au = u
		goto u
	}
v:
	cU = a4 - 4
	if uint32(K) <= uint32(cU) {
		a4 = cU
		goto b6
	}
	a5 = a1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	if L == 0 {
		goto V
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if cV != 0 {
		goto ca
	}
	gs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cW = gs
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(cW)+40))
	if gt&-2 == 14 {
		goto V
	}
	gu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if gu == cR {
		au = L
		goto u
	}
V:
	cX = a5 - 4
	if uint32(K) <= uint32(cX) {
		a5 = cX
		goto b9
	}
	goto j
b7:
	cT = cS
	goto b8
ca:
	cW = cV
	goto cb
bU:
	c1 = c0
	goto bV
bW:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	switch gA - 4 {
	case 0:
		v = f
		goto k
	default:
		goto d
	case 2:
		goto cc
	}
bX:
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if gz != 10 {
		goto d
	}
	v = f
	goto k
cc:
	gB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+40))
	if gC == 13 {
		v = f
		goto k
	}
	goto d
bZ:
	c4 = c3
	goto b0
a9:
	c8 = c7
	goto ba
bb:
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c9 = i
	a9 = gK
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	da = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	if da != 0 {
		goto ce
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	db = gL
cf:
	gM = *(*int32)(unsafe.Add(a, uint32(db)+40))
	if gM&-2 != 14 {
		goto cg
	}
ch:
	dc = c9 - 1
	if dc != 0 {
		c9 = dc
		a9 = a9 + 4
		goto cd
	}
	goto bc
ce:
	db = da
	goto cf
cg:
	gN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if gN == gO {
		j = i
		o = av
		goto r
	}
	goto ch
bd:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	if aw == 0 {
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	if dd == 0 {
		goto W
	}
	de = aw + dd<<2 - 4
	bb = de
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	if g == 0 {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if df != 0 {
		goto cj
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dg = gQ
ck:
	gR = *(*int32)(unsafe.Add(a, uint32(dg)+40))
	if gR&-2 == 14 {
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gS != 1970170211 {
		goto e
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	switch gT {
	case 0:
		goto cl
	default:
	case 3:
		goto cm
	}
e:
	dh = bb - 4
	if uint32(aw) <= uint32(dh) {
		bb = dh
		goto ci
	}
	bc = de
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bc)))
	if O == 0 {
		goto X
	}
	di = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if di != 0 {
		goto co
	}
	gY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dj = gY
cp:
	gZ = *(*int32)(unsafe.Add(a, uint32(dj)+40))
	if gZ&-2 == 14 {
		goto X
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if g0 == 1970170211 {
		P = O
		goto l
	}
X:
	dk = bc - 4
	if uint32(aw) <= uint32(dk) {
		bc = dk
		goto cn
	}
W:
	P = 0
l:
	bd = P
	goto be
cj:
	dg = df
	goto ck
cl:
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	switch gV - 4 {
	case 0:
		P = g
		goto l
	default:
		goto e
	case 2:
		goto cq
	}
cm:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if gU != 10 {
		goto e
	}
	P = g
	goto l
cq:
	gW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+40))
	if gX == 13 {
		P = g
		goto l
	}
	goto e
co:
	dj = di
	goto cp
bg:
	dn = dm - 1
	if dn != 0 {
		dm = dn
		ax = ax + 4
		goto bf
	}
	goto K
bh:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dp = j
	bg = g7
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+24))
	if dr != 0 {
		goto cs
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	ds = g8
ct:
	g9 = *(*int32)(unsafe.Add(a, uint32(ds)+40))
	if g9&-2 == 14 {
		goto c
	}
	dt = dp - 1
	if dt != 0 {
		dp = dt
		bg = bg + 4
		goto cr
	}
	goto bi
cs:
	ds = dr
	goto ct
L:
	dC = du - 1
	if dC != 0 {
		du = dC
		bh = bh + 4
		goto bj
	}
	goto c
bk:
	dw = dv
	goto bl
bn:
	dB = dA - 1
	if dB != 0 {
		dA = dB
		ay = ay + 4
		goto bm
	}
	goto c
br:
	if bi-dD != az {
		bj = az + 1
		dE = 0
		goto bp
	}
	goto s
O:
	dK = 1
	bn = dK
	dL = dK
	goto bs
bu:
	dW = bq | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dW
	dX = dW
	goto bv
Q:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+220)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(br)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+222)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(bs)
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+224)))
	hN = hM + (br - bs)
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(hN)
	if bs|(br|hI) != 0 {
		goto t
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+458)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+460)))
	if bt|bu == 0 {
		d1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+464)))
		*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(d1)
		d2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+466)))
		hQ = d1 + d2
		*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(hQ)
		hR = 0 - d2
		*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(hR)
		goto t
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(bt)
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+462)))
	hP = hO + (bt - bu)
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(hP)
	goto t
bw:
	d3 = 318
	goto bx
}
func Fn15664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var d, do, c, b, dp, aF, dq, aG, dr, aH, ds, aI, aJ, aK, dt, aL int32
	var v, du, ai, dv, dw, dx, dy, aM, aN, aO, aP, aQ, dz, dA, aR, dB int32
	var dC, aS, h, aT, dD, dE, aj, aU, Y, Q, aV, ak, aW, aX, aY, dF int32
	var aZ, Z, dG, a0, dH, a1, dI, dJ, dK, a2, a3, dL, dM, dN, dO, dP int32
	var dQ, a4, R, w, dR, dS, dT, a5, dU, dV, dW, a6, al, dX, x, f int32
	var a7, y, S, am, dY, dZ, d0, a8, d1, d2, aa, j, d3, d4, d5, a9 int32
	var z, A, B, ba, bb, bc, bd, be, bf, d6, d7, d8, bg, bh, d9, ea int32
	var eb, C, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bi, D, T, an int32
	var em, en, eo, bj, ep, eq, ab, k, er, es, et, bk, ao, ap, aq, bl int32
	var bm, bn, bo, bp, bq, ar, as, at, br, bs, bt, bu, bv, bw, eu, ev int32
	var ew, bx, by, ex, ey, ez, E, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, bz, F, U, au, eK, eL, eM, bA, eN, eO, ac, n, eP, eQ, eR int32
	var bB, bC, s, bD, bE, bF, bG, bH, bI, eS, eT, eU, bJ, bK, eV, eW int32
	var eX, bL, eY, eZ, e0, e1, bM, e2, e3, V, e4, e5, e6, e7, bN, e8 int32
	var e9, bO, bP, fa, bQ, G, fb, bR, H, fc, fd, fe, bS, ff, fg, fh int32
	var bT, av, fi, I, l, fj, fk, fl, bU, i, J, K, bV, bW, bX, bY int32
	var bZ, fm, b0, fn, fo, fp, b1, b2, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, L, fF, fG, fH, b3, b4, b5, b6, b7 int32
	var b8, fI, fJ, fK, b9, ca, fL, fM, fN, cb, fO, fP, fQ, fR, N, fS int32
	var fT, fU, cc, cd, ce, cf, aw, fV, fW, fX, cg, ch, t, ci, cj, fY int32
	var fZ, f0, ck, cl, cm, cn, co, cp, cq, W, f1, f2, f3, cr, cs, ad int32
	var f4, f5, f6, ct, f7, f8, f9, ax, ga, gb, gc, cu, gd, ge, gf, gg int32
	var cv, gh, gi, gj, ay, gk, gl, cw, gm, gn, gp, cx, gq, gr, cy, gs int32
	var gt, gu, gv, cz, gw, gx, gy, gz, u, gA, gB, gC, cA, cB, cC, az int32
	var gD, gE, gF, cD, cE, cF, cG, cH, cI, ae, cJ, gG, gH, gI, cK, aA int32
	var cL, cM, gJ, gK, gL, gM, gN, cN, gO, gP, gQ, gR, o, gS, gT, gU int32
	var cO, af, cP, cQ, aB, gV, gW, gX, cR, cS, aC, cT, cU, cV, ag, cW int32
	var gY, gZ, g0, cX, cY, cZ, g1, g2, g3, c0, g4, g5, g6, c1, g7, g8 int32
	var g9, c2, ha, hb, hc, hd, c3, he, hf, hg, hh, ah, hi, hj, hk, c4 int32
	var c5, X, O, hl, hm, hn, c6, ho, hp, hq, c7, aD, hr, P, hs, ht int32
	var e int32
	var c8, c9, da, p, q, r, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, aE int64
	_ = e7
	d = 0
	do = m.G0
	c = do - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	if b == d {
		e = d
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dp == 0 {
		e = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF == 0 {
		e = d
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dq != 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	if h == aT {
		e = d
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(h) < uint32(dD) {
		e = d
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = aF + dE
	aU = aj - 2
	if uint32(aU) < uint32(h) {
		e = d
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	Q = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	if 33 < uint32(Y) {
		e = d
		goto a
	}
	switch Y - 1 {
	case 0:
		goto o
	case 1, 2:
		goto p
	default:
	case 10:
		goto q
	}
	a4 = c + 28
	R = 0
	w = *(*int32)(unsafe.Add(a, uint32(a4)))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(w) < uint32(dR) {
		x = R
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a5 = dS + dT
	if uint32(a5-4) < uint32(w) {
		x = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = w + 3
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a6 = dU | (dV<<8 | dW<<16)
	if a6 == 0 {
		x = R
		goto d
	}
	al = h + a6
	if uint32(a5) <= uint32(al) {
		x = R
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(al) < uint32(dX) {
		x = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = al
	x = 1
d:
	if x == 0 {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != 4 {
		goto r
	}
	a7 = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = l2 + 4
	am = 0
	dY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(y) < uint32(dY) {
		aa = am
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(dZ+d0-3) < uint32(y) {
		aa = am
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 2 < uint32(a8) {
		aa = am
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = y + 3
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = d1 | d2<<8
	aa = 1
g:
	if aa == 0 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(j) < uint32(d3) {
		e = d
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(d4+d5-12) < uint32(j) {
		e = d
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	z = 24
	A = 8
	B = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = a9<<(uint(z)%32) | a9<<(uint(A)%32)&B
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ba<<(uint(z)%32) | ba<<(uint(A)%32)&B
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bb<<(uint(z)%32) | bb<<(uint(A)%32)&B
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bc<<(uint(z)%32) | bc<<(uint(A)%32)&B
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bd<<(uint(z)%32) | bd<<(uint(A)%32)&B
	be = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = be<<(uint(z)%32) | be<<(uint(A)%32)&B
	if f != 4 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
b:
	e = 1
a:
	m.G0 = c + 32
	m.StepsLeft = g
	return e
n:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dr
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aI = 32
	aJ = 6
	aK = (ds + aI) >> (uint(aJ) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	dt = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	aL = (dt + aI) >> (uint(aJ) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if du&1 != 0 {
		goto v
	}
	aM = aK
	aN = aG
	aO = d
	aP = aL
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aM
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+24)))
	if dz&2 != 0 {
		goto x
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aS
	goto b
v:
	ai = 0
	if base.B2i32(v == ai)|base.B2i32(c == ai) == ai {
		goto y
	}
z:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = dx
	aN = dw
	aO = dv
	aP = dy
	goto w
y:
	c8 = int64(*(*int32)(unsafe.Add(a, uint32(v)+12)))
	c9 = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	da = c8 * c9
	p = 63
	q = 32768
	r = 16
	db = int64(*(*int32)(unsafe.Add(a, uint32(v)+8)))
	dc = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	dd = db * dc
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(da+da>>(uint(p)%64)+q)>>(uint(r)%64))) + base.I32_wrap_i64(int64(uint64(dd+dd>>(uint(p)%64)+q)>>(uint(r)%64)))
	de = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	df = c8 * de
	dg = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	dh = db * dg
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(df+df>>(uint(p)%64)+q)>>(uint(r)%64))) + base.I32_wrap_i64(int64(uint64(dh+dh>>(uint(p)%64)+q)>>(uint(r)%64)))
	di = int64(*(*int32)(unsafe.Add(a, uint32(v)+4)))
	dj = c9 * di
	dk = int64(*(*int32)(unsafe.Add(a, uint32(v))))
	dl = dc * dk
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_wrap_i64(int64(uint64(dj+dj>>(uint(p)%64)+q)>>(uint(r)%64))) + base.I32_wrap_i64(int64(uint64(dl+dl>>(uint(p)%64)+q)>>(uint(r)%64)))
	dm = di * de
	dn = dg * dk
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(int64(uint64(dm+dm>>(uint(p)%64)+q)>>(uint(r)%64))) + base.I32_wrap_i64(int64(uint64(dn+dn>>(uint(p)%64)+q)>>(uint(r)%64)))
	goto z
x:
	dA = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	aR = 10
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dA << (uint(aR) % 32)
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dC << (uint(aR) % 32)
	goto b
q:
	if uint32(aU) < uint32(Q) {
		e = d
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dP | dQ<<8
	goto b
p:
	if uint32(aj-4) < uint32(Q) {
		e = d
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1)))
	Z = 8
	dG = aZ<<(uint(Z)%32) | int32(uint32(aZ)>>(uint(Z)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(dG)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+3)))
	dH = a0<<(uint(Z)%32) | int32(uint32(a0)>>(uint(Z)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(dH)
	if Y == 3 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
o:
	if uint32(aj-5) < uint32(Q) {
		e = d
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32(aV) < uint32(ak) {
		e = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+2))
	aX = 16711935
	aY = base.I32_rotr(aW&aX, int32(8)) | base.I32_rotr(aW, int32(24))&aX
	if uint32(aV) < uint32(aY+ak) {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = dF + aY<<2 + 4
	goto b
A:
	a1 = h + 5
	dI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(a1) < uint32(dI) {
		e = d
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(dJ+dK-4) < uint32(a1) {
		e = d
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+5))
	a3 = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(a2&a3, int32(8))|base.I32_rotr(a2, int32(24))&a3, 1, c)
	a = m.M
	g = m.StepsLeft
	dL = m.ExcPending
	if dL == 0 {
		dM = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
		dN = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		dO = dM + dN
		*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(dO)
		goto B
	}
c:
	m.StepsLeft = g
	return 0
C:
	if f != 6 {
		goto D
	}
	bi = 0
E:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = l2 + 4
	an = 0
	em = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(D) < uint32(em) {
		ab = an
		goto h
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(en+eo-3) < uint32(D) {
		ab = an
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 2 < uint32(bj) {
		ab = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = D + 3
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ep | eq<<8
	ab = 1
h:
	if ab == 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	er = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) < uint32(er) {
		e = d
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+80))
	et = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(es+et-12) < uint32(k) {
		e = d
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ao = 24
	ap = 8
	aq = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bk<<(uint(ao)%32) | bk<<(uint(ap)%32)&aq
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = bl<<(uint(ao)%32) | bl<<(uint(ap)%32)&aq
	bm = 2147483647
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	bo = bn<<(uint(ao)%32) | bn<<(uint(ap)%32)&aq
	if uint32(bm) <= uint32(bo) {
		goto F
	}
	bp = bo
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bp
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	ar = 24
	as = 8
	at = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bq<<(uint(ar)%32) | bq<<(uint(as)%32)&at
	br = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = br<<(uint(ar)%32) | br<<(uint(as)%32)&at
	bs = 2147483647
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	bu = bt<<(uint(ar)%32) | bt<<(uint(as)%32)&at
	if uint32(bs) <= uint32(bu) {
		goto H
	}
	bv = bu
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = bv
	if f != 6 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 6
	goto b
r:
	if f != 5 {
		goto C
	}
	a7 = 1
	goto s
t:
	bf = j + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bf) < uint32(d6) {
		e = d
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(d7+d8-4) < uint32(bf) {
		e = d
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(bg&bh, int32(8))|base.I32_rotr(bg, int32(24))&bh, 6, c)
	a = m.M
	g = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	C = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ea + eb<<(uint(C)%32)
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ec + ed<<(uint(C)%32)
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ee + ef<<(uint(C)%32)
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = eg + eh<<(uint(C)%32)
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = ei + ej<<(uint(C)%32)
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = ek + el<<(uint(C)%32)
	goto u
L:
	if f == 8 {
		bz = 0
		goto k
	}
	switch f - 9 {
	case 0:
		bz = 1
		goto k
	case 1, 24:
		goto M
	default:
	case 3, 4:
		goto N
	case 5, 6:
		goto O
	}
	if f&-8 == 16 {
		goto P
	}
	switch f - 24 {
	case 0, 1, 2, 3:
		goto Q
	case 4, 5, 6, 7:
		goto R
	case 8:
		goto S
	default:
		e = d
		goto a
	}
D:
	if f != 7 {
		goto L
	}
	bi = 1
	goto E
F:
	bp = bm
	goto G
H:
	bv = bs
	goto I
J:
	bw = k + 12
	eu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bw) < uint32(eu) {
		e = d
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ev+ew-4) < uint32(bw) {
		e = d
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(bx&by, int32(8))|base.I32_rotr(bx, int32(24))&by, 6, c)
	a = m.M
	g = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	E = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ey + ez<<(uint(E)%32)
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = eA + eB<<(uint(E)%32)
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = eC + eD<<(uint(E)%32)
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = eE + eF<<(uint(E)%32)
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = eG + eH<<(uint(E)%32)
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = eI + eJ<<(uint(E)%32)
	goto K
O:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = fE
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(L) < uint32(fF) {
		e = d
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fG+fH-4) < uint32(L) {
		e = d
		goto a
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	b4 = 24
	b5 = 8
	b6 = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b3<<(uint(b4)%32) | b3<<(uint(b5)%32)&b6
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = b7<<(uint(b4)%32) | b7<<(uint(b5)%32)&b6
	if f == 15 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto b
N:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(G)
	fb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = fb
	bR = c + 28
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(H) < uint32(fc) {
		I = G
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bS = fd + fe
	if uint32(bS-4) < uint32(H) {
		I = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = H + 3
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bT = ff | (fg<<8 | fh<<16)
	if bT == 0 {
		I = G
		goto e
	}
	av = h + bT
	if uint32(bS) <= uint32(av) {
		I = G
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(av) < uint32(fi) {
		I = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = av
	I = 1
e:
	if I == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(l) < uint32(fj) {
		e = d
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fk+fl-24) < uint32(l) {
		e = d
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	i = 16711935
	J = 8
	K = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = base.I32_rotr(bU&i, J) | base.I32_rotr(bU, K)&i
	bV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = base.I32_rotr(bV&i, J) | base.I32_rotr(bV, K)&i
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = base.I32_rotr(bW&i, J) | base.I32_rotr(bW, K)&i
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = base.I32_rotr(bX&i, J) | base.I32_rotr(bX, K)&i
	bY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = base.I32_rotr(bY&i, J) | base.I32_rotr(bY, K)&i
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = base.I32_rotr(bZ&i, J) | base.I32_rotr(bZ, K)&i
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fm == 13 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto b
M:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(V) < uint32(e4) {
		e = d
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e7 = base.B2i32(f == 33)
	if f == 33 {
		goto X
	}
	bN = -2
Y:
	if uint32(e5+e6+bN) < uint32(V) {
		e = d
		goto a
	}
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = e9
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if f == 33 {
		goto Z
	}
	bQ = bP<<8 | bO
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bQ
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = l2 + 4
	au = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(F) < uint32(eK) {
		ac = au
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(eL+eM-3) < uint32(F) {
		ac = au
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 2 < uint32(bA) {
		ac = au
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = F + 3
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = eN | eO<<8
	ac = 1
i:
	if ac == 0 {
		e = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(n) < uint32(eP) {
		e = d
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(eQ+eR-8) < uint32(n) {
		e = d
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bC = 24
	s = 8
	bD = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bB<<(uint(bC)%32) | bB<<(uint(s)%32)&bD
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = bE<<(uint(bC)%32) | bE<<(uint(s)%32)&bD
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	bG = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = base.I32_extend16_s(bF<<(uint(s)%32)|int32(uint32(bF)>>(uint(s)%32))) << (uint(bG) % 32)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = base.I32_extend16_s(bH<<(uint(s)%32)|int32(uint32(bH)>>(uint(s)%32))) << (uint(bG) % 32)
	if f != s {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto b
ab:
	bI = n + 8
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bI) < uint32(eS) {
		e = d
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(eT+eU-4) < uint32(bI) {
		e = d
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bK = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(bJ&bK, int32(8))|base.I32_rotr(bJ, int32(24))&bK, 4, c)
	a = m.M
	g = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = eW + eX<<(uint(bL)%32)
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = eY + eZ<<(uint(bL)%32)
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = e0 + e1<<(uint(bM)%32)
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = e2 + e3<<(uint(bM)%32)
	goto ac
X:
	bN = -3
	goto Y
Z:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	bQ = fa | (bO<<8 | bP<<16)
	goto aa
V:
	b0 = l + 24
	fn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(b0) < uint32(fn) {
		e = d
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fo+fp-4) < uint32(b0) {
		e = d
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	b2 = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(b1&b2, int32(8))|base.I32_rotr(b1, int32(24))&b2, 6, c)
	a = m.M
	g = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = fr + fs
	ft = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ft + fu
	fv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = fv + fw
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = fx + fy
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = fz + fA
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = fB + fC
	goto W
T:
	b8 = L + 4
	fI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(b8) < uint32(fI) {
		e = d
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fJ+fK-4) < uint32(b8) {
		e = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ca = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(b9&ca, int32(8))|base.I32_rotr(b9, int32(24))&ca, 2, c)
	a = m.M
	g = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = fM + fN<<(uint(cb)%32)
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = fO + fP<<(uint(cb)%32)
	goto U
P:
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(fQ)
	fR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = fR
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(N) < uint32(fS) {
		e = d
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fT+fU-2) < uint32(N) {
		e = d
		goto a
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	cd = 8
	ce = 2
	cf = base.I32_extend16_s(cc<<(uint(cd)%32)|int32(uint32(cc)>>(uint(cd)%32))) << (uint(ce) % 32)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cf
	aw = N + ce
	if uint32(f) <= 19 {
		goto ad
	}
	t = aw
	ci = cf
ae:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ci
	cj = 0
	if base.B2i32(int32(1)<<(uint(f)%32)&13369344 == cj)|base.B2i32(23 < uint32(f)) == cj {
		goto af
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = cp
	cq = cp
	W = t
ag:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = cq
	if base.B2i32(int32(1)<<(uint(f)%32)&11141120 == 0)|base.B2i32(23 < uint32(f)) != 0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(W) < uint32(f1) {
		e = d
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(f2+f3-4) < uint32(W) {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W + 4
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	cs = 16711935
	ad = base.I32_rotr(cr&cs, int32(8)) | base.I32_rotr(cr, int32(24))&cs
	if f == 17 {
		goto ah
	}
	ax = f
ai:
	if ax == 19 {
		goto aj
	}
	ay = ax
ak:
	if ay == 21 {
		goto al
	}
	cx = ay
am:
	if cx != 23 {
		goto l
	}
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, ad, 3, c)
	a = m.M
	g = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = gr << 2
	gs = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cy + gs
	gt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = gt + cy
	gu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = gu + gv<<(uint(cz)%32)
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = gw + gx<<(uint(cz)%32)
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
ad:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aw) < uint32(fV) {
		e = d
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fW+fX-2) < uint32(aw) {
		e = d
		goto a
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	ch = 8
	t = N + 4
	ci = base.I32_extend16_s(cg<<(uint(ch)%32)|int32(uint32(cg)>>(uint(ch)%32))) << 2
	goto ae
af:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(t) < uint32(fY) {
		e = d
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(fZ+f0-4) < uint32(t) {
		e = d
		goto a
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	cl = 24
	cm = 8
	cn = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ck<<(uint(cl)%32) | ck<<(uint(cm)%32)&cn
	co = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	cq = co<<(uint(cl)%32) | co<<(uint(cm)%32)&cn
	W = t + 4
	goto ag
ah:
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, ad, 2, c)
	a = m.M
	g = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f5 + f6<<(uint(ct)%32)
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = f7 + f8<<(uint(ct)%32)
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = f9
	goto ai
aj:
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, ad, 4, c)
	a = m.M
	g = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = gb + gc<<(uint(cu)%32)
	gd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = gd + ge<<(uint(cu)%32)
	gf = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = gf + gg<<(uint(cv)%32)
	gh = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = gh + gi<<(uint(cv)%32)
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = gj
	goto ak
al:
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, ad, 1, c)
	a = m.M
	g = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = gl << 2
	gm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cw + gm
	gn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = gn + cw
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	cx = gp
	goto am
S:
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = hh
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ah) < uint32(hi) {
		e = d
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(hj+hk-1) < uint32(ah) {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah + 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 27 < uint32(c4) {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c4
	c5 = c + 28
	X = 0
	O = *(*int32)(unsafe.Add(a, uint32(c5)))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(O) < uint32(hl) {
		P = X
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c6 = hm + hn
	if uint32(c6-4) < uint32(O) {
		P = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = O + 3
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	c7 = ho | (hp<<8 | hq<<16)
	if c7 == 0 {
		P = X
		goto f
	}
	aD = h + c7
	if uint32(c6) <= uint32(aD) {
		P = X
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aD) < uint32(hr) {
		P = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aD
	P = 1
f:
	if P == 0 {
		e = d
		goto a
	}
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ht
	goto b
R:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = gR
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(o) < uint32(gS) {
		e = d
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(gT+gU-4) < uint32(o) {
		e = d
		goto a
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	af = 8
	cP = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = base.I32_extend16_s(cO<<(uint(af)%32)|int32(uint32(cO)>>(uint(af)%32))) << (uint(cP) % 32)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = base.I32_extend16_s(cQ<<(uint(af)%32)|int32(uint32(cQ)>>(uint(af)%32))) << (uint(cP) % 32)
	aB = o + 4
	if f&-2 == 30 {
		goto an
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = cV
	ag = aB
	cW = cV
ao:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = cW
	switch f - 29 {
	case 0, 2:
		goto ap
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 28
	goto b
Q:
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = gz
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(u) < uint32(gA) {
		e = d
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(gB+gC-2) < uint32(u) {
		e = d
		goto a
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	cB = 8
	cC = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = base.I32_extend16_s(cA<<(uint(cB)%32)|int32(uint32(cA)>>(uint(cB)%32))) << (uint(cC) % 32)
	az = u + cC
	if f&-2 == 26 {
		goto aq
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cI
	ae = az
	cJ = cI
ar:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = cJ
	switch f - 25 {
	case 0, 2:
		goto as
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 24
	goto b
aq:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(az) < uint32(gD) {
		e = d
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(gE+gF-4) < uint32(az) {
		e = d
		goto a
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	cE = 24
	cF = 8
	cG = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cD<<(uint(cE)%32) | cD<<(uint(cF)%32)&cG
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	ae = u + 6
	cJ = cH<<(uint(cE)%32) | cH<<(uint(cF)%32)&cG
	goto ar
as:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ae) < uint32(gG) {
		e = d
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(gH+gI-4) < uint32(ae) {
		e = d
		goto a
	}
	if f == 27 {
		goto at
	}
	cK = 0
au:
	if f == 25 {
		goto av
	}
	aA = cK
aw:
	if aA == 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	cM = 16711935
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, base.I32_rotr(cL&cM, int32(8))|base.I32_rotr(cL, int32(24))&cM, aA, c)
	a = m.M
	g = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = gK + gL<<2
	if f != 27 {
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = gM + gN<<(uint(cN)%32)
	gO = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = gO + gP<<(uint(cN)%32)
	goto j
at:
	cK = 3
	goto au
av:
	aA = 1
	goto aw
an:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aB) < uint32(gV) {
		e = d
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(gW+gX-4) < uint32(aB) {
		e = d
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	cS = 24
	aC = 8
	cT = 16711680
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = cR<<(uint(cS)%32) | cR<<(uint(aC)%32)&cT
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	ag = o + aC
	cW = cU<<(uint(cS)%32) | cU<<(uint(aC)%32)&cT
	goto ao
ap:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ag) < uint32(gY) {
		e = d
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(gZ+g0-4) < uint32(ag) {
		e = d
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = 16711935
	cZ = base.I32_rotr(cX&cY, int32(8)) | base.I32_rotr(cX, int32(24))&cY
	if f == 29 {
		goto ax
	}
	c1 = f
ay:
	if c1 != 31 {
		goto m
	}
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, cZ, 4, c)
	a = m.M
	g = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g8 + g9<<(uint(c2)%32)
	ha = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ha + hb<<(uint(c2)%32)
	hc = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = 16
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = hc + hd<<(uint(c3)%32)
	he = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = he + hf<<(uint(c3)%32)
	goto m
ax:
	m.StepsLeft = g - 1
	Fn15661(m, l0, b, cZ, 2, c)
	a = m.M
	g = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	c0 = 2
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g2 + g3<<(uint(c0)%32)
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g4 + g5<<(uint(c0)%32)
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = g6
	goto ay
}
func Fn16547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	a := m.M
	var o, p, k, iq, ad, ae, af, ir, c8, is, it, iu, c9, iv, iw, ix int32
	var iy, da, db, iz, iA, iB, iC, iD, iE, iF, dc, iG, iH, iI, dd, iJ int32
	var de, iK, ag, iL, ah, ai, iM, df, iN, iO, iP, dg, dh, iQ, iR, iS int32
	var iT, di, dj, iU, iV, aj, iW, ak, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var dk, dl, i5, Q, i6, al, am, an, i7, dm, i8, i9, ja, dn, jb, jc int32
	var jd, je, do, dp, jf, jg, jh, ji, jj, jk, jl, dq, jm, jn, jo, jp int32
	var jq, jr, js, ao, jt, ju, A1, jv, A2, ap, jw, jx, jy, jz, g, aq int32
	var R, jA, dr, jB, jC, jD, ds, dt, jE, jF, jG, jH, du, dv, jI, jJ int32
	var ar, jK, as, jL, jM, jN, jO, jP, jQ, jR, jS, dw, dx, jT, at, au int32
	var av, jU, dy, jV, jW, jX, dz, jY, jZ, j0, j1, dA, dB, j2, j3, j4 int32
	var j5, j6, j7, j8, dC, j9, ka, kb, kc, kd, ke, kf, kg, aw, kh, ax int32
	var ay, ki, dD, kj, kk, kl, dE, dF, km, kn, ko, kp, dG, dH, kq, kr int32
	var az, ks, aA, kt, ku, kv, kw, kx, ky, kz, kA, dI, dJ, kB, aB, aC int32
	var aD, kC, dK, kD, kE, kF, dL, kG, kH, kI, kJ, dM, dN, kK, kL, kM int32
	var kN, kO, kP, kQ, dO, kR, kS, kT, kU, dP, kV, kW, aE, kX, q, kY int32
	var A3, kZ, A4, aF, k0, aG, S, k1, dQ, k2, k3, k4, dR, dS, k5, k6 int32
	var k7, k8, dT, dU, k9, la, aH, lb, aI, lc, ld, le, lf, lg, lh, li int32
	var lj, dV, dW, lk, aJ, aK, aL, ll, dX, lm, ln, lo, dY, lp, lq, lr int32
	var ls, dZ, d0, lt, lu, lv, lw, lx, ly, lz, d1, lA, lB, lC, lD, lE int32
	var lF, lG, lH, aM, lI, lJ, f, aN, aO, lK, d2, lL, lM, lN, d3, d4 int32
	var lO, lP, lQ, lR, d5, d6, lS, lT, aP, lU, aQ, lV, lW, lX, lY, lZ int32
	var l8, l9, ma, d7, d8, mb, mc, d, md, A, me, aR, aS, aT, mf, d9 int32
	var mg, mh, mi, ea, mj, mk, ml, mm, eb, ec, mn, mo, mp, mq, mr, ms int32
	var mt, ed, mu, mv, mw, mx, aU, A5, i, my, A6, mz, A7, aV, mA, ee int32
	var c, B, mB, h, aW, mC, ef, mD, mE, mF, eg, eh, mG, mH, mI, mJ int32
	var ei, ej, mK, mL, aX, mM, aY, mN, mO, mP, mQ, mR, mS, mT, mU, ek int32
	var el, mV, aZ, a0, a1, mW, em, mX, mY, mZ, en, m0, m1, m2, m3, eo int32
	var ep, m4, m5, m6, m7, m8, m9, na, eq, nb, nc, nd, ne, nf, ng, nh int32
	var ni, a2, nj, nk, a3, a4, a5, nl, nm, nn, A8, er, no, es, np, A9 int32
	var et, nq, nr, eu, ns, nt, nu, nv, nw, nx, ny, nz, Ba, Bb, nA, a6 int32
	var a7, a8, nB, ev, nC, nD, nE, ew, nF, nG, nH, nI, nJ, ex, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, Bc, Bd, a9, ba, nS, ey, nT, nU, nV, ez int32
	var eA, nW, nX, nY, nZ, eB, eC, n0, n1, bb, n2, bc, n3, n4, n5, n6 int32
	var n7, n8, n9, oa, eD, eE, ob, bd, oc, be, bf, bg, od, eF, oe, of int32
	var og, eG, oh, oi, oj, ok, eH, eI, ol, om, on, oo, op, oq, or, eJ int32
	var os, ot, ou, ov, eK, ow, Be, e, r, ox, Bf, Bg, bh, oy, bi, T int32
	var oz, eL, oA, oB, oC, eM, eN, oD, oE, oF, oG, eO, eP, oH, oI, bj int32
	var oJ, bk, oK, oL, oM, oN, oO, oP, oQ, oR, eQ, eR, oS, bl, bm, bn int32
	var oT, eS, oU, oV, oW, eT, oX, oY, oZ, o0, eU, eV, o1, o2, o3, o4 int32
	var o5, o6, o7, eW, o8, o9, pa, pb, pc, pd, pe, pf, bo, pg, ph, bp int32
	var bq, br, pi, eX, pj, pk, pl, eY, pm, pn, po, pp, pq, eZ, pr, ps int32
	var pt, pu, pv, pw, px, py, Bh, Bi, pz, bs, bt, bu, pA, pB, pC, Bj int32
	var e0, pD, e1, pE, Bk, e2, pF, pG, e3, pH, pI, pJ, pK, pL, pM, pN int32
	var pO, Bl, Bm, pP, l, pQ, bv, bw, bx, pR, e4, pS, pT, pU, e5, pV int32
	var pW, pX, pY, e6, e7, pZ, p0, p1, p2, p3, p4, p5, e8, p6, p7, p8 int32
	var p9, e9, Bn, qa, fa, by, fb, qb, fc, qc, qd, bz, qe, qf, qg, qh int32
	var qi, fd, qj, qk, ql, qm, qn, qo, Bo, U, s, qp, qq, qr, bA, fe int32
	var qs, qt, qu, ff, fg, fh, qv, qw, fi, qx, fj, fk, qy, qz, qA, qB int32
	var qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, fl, fm, qO, fn int32
	var qP, fo, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, fp, bB int32
	var fq, q2, q3, q4, q5, q6, q7, q8, bC, q9, ra, fr, fs, rb, rc, rd int32
	var re, rf, rg, rh, ft, fu, ri, fv, rj, bD, bE, rk, fw, fx, rl, rm int32
	var rn, ro, rp, bF, fy, rq, fz, rr, rs, Bp, fA, fB, rt, ru, rv, rw int32
	var fC, fD, rx, ry, bG, rz, bH, rA, rB, rC, rD, rE, rF, rG, rH, fE int32
	var fF, rI, bI, bJ, bK, rJ, fG, rK, rL, rM, fH, rN, rO, rP, rQ, rR int32
	var fI, rS, rT, rU, rV, rW, rX, rY, rZ, Bq, Br, r0, fJ, bL, fK, r1 int32
	var fL, r2, r3, bM, r4, r5, r6, r7, r8, fM, r9, sa, sb, sc, sd, se int32
	var bN, fN, sf, fO, sg, sh, Bs, fP, fQ, si, sj, sk, sl, fR, fS, sm int32
	var sn, bO, so, bP, sp, sq, sr, ss, st, su, sv, sw, fT, fU, sx, bQ int32
	var bR, bS, sy, fV, sz, sA, sB, fW, sC, sD, sE, sF, sG, fX, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, Bt, Bu, sP, sQ, sR, sS, sT, Bv, sU, sV int32
	var fY, sW, sX, fZ, f0, sY, f1, sZ, f2, s0, s1, s2, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, f3, bT, f4, tb, f5, tc, td, bU, te, tf, tg, th int32
	var ti, f6, tj, tk, tl, tm, tn, to, Bw, V, t, tp, tq, tr, bV, f7 int32
	var ts, tt, tu, f8, f9, ga, tv, tw, gb, tx, gc, gd, ty, tz, tA, tB int32
	var tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, ge, gf, tO, gg int32
	var tP, gh, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, bW, bX, bY int32
	var t1, gi, t2, t3, t4, gj, t5, t6, t7, t8, t9, gk, ua, ub, uc, ud int32
	var ue, uf, ug, uh, Bx, By, ui, bZ, b0, b1, uj, gl, uk, ul, um, gm int32
	var un, uo, up, uq, ur, gn, us, ut, uu, uv, uw, ux, uy, uz, Bz, BA int32
	var u, W, BB, gp, b2, uA, gq, uB, uC, uD, uE, uF, gr, uG, uH, uI int32
	var uJ, uK, uL, gs, uM, gt, uN, C, D, uO, uP, uQ, uR, gu, uS, uT int32
	var uU, uV, uW, uX, uY, uZ, gv, gw, u0, b3, b4, b5, u1, gx, u2, u3 int32
	var u4, gy, u5, u6, u7, u8, u9, gz, va, vb, vc, vd, ve, vf, vg, vh int32
	var BC, BD, vi, b6, b7, b8, vj, vk, vl, BE, gA, vm, gB, vn, BF, gC int32
	var vo, vp, gD, vq, vr, vs, vt, vu, vv, vw, vx, BG, BH, v, X, BI int32
	var gE, b9, vy, gF, vz, vA, vB, vC, vD, gG, vE, vF, vG, vH, vI, vJ int32
	var gH, vK, gI, vL, E, F, vM, vN, vO, vP, gJ, vQ, vR, vS, vT, vU int32
	var vV, vW, vX, gK, gL, vY, ca, cb, cc, vZ, gM, v0, v1, v2, gN, v3 int32
	var v4, v5, v6, v7, gO, v8, v9, wa, wb, wc, wd, we, wf, BJ, BK, wg int32
	var cd, ce, cf, wh, gP, wi, wj, wk, gQ, wl, wm, wn, wo, wp, gR, wq int32
	var wr, ws, wt, wu, wv, ww, wx, BL, BM, cg, ch, wy, ci, cj, ck, wz int32
	var wA, wB, BN, gS, wC, gT, wD, BO, gU, wE, gV, gW, wF, wG, wH, wI int32
	var wJ, wK, wL, wM, wN, BP, gX, wO, wP, wQ, wR, wS, wT, wU, gY, gZ int32
	var cl, BQ, wV, wW, wX, wY, wZ, Y, w0, w1, w2, w3, g0, g1, BR, w4 int32
	var g2, g3, w5, w6, G, H, w7, BS, g4, BT, w8, BU, w9, BV, xa, xb int32
	var xc, xd, xe, xf, cm, g5, cn, g6, co, BW, xg, BX, xh, BY, g7, BZ int32
	var xi, xj, xk, xl, xm, g8, g9, B0, xn, xo, w, cp, xp, xq, cq, B1 int32
	var xr, B2, xs, cr, cs, ct, xt, xu, xv, B3, ha, xw, hb, xx, B4, hc int32
	var xy, hd, he, xz, xA, xB, xC, xD, xE, xF, xG, xH, B5, hf, xI, xJ int32
	var xK, xL, xM, cu, B6, xN, hg, x, cv, xO, cw, cx, cy, xP, xQ, xR int32
	var B7, hh, xS, hi, xT, B8, hj, xU, hk, hl, xV, xW, xX, xY, xZ, x0 int32
	var x1, x2, x3, B9, hm, x4, x5, Ca, x6, x7, x8, hn, x9, ho, hp, cz int32
	var Cb, ya, yb, yc, yd, ye, Z, cA, yf, yg, yh, yi, hq, hr, Cc, yj int32
	var hs, ht, yk, yl, I, J, ym, Cd, hu, Ce, yn, Cf, yo, Cg, yp, yq int32
	var yr, ys, yt, yu, yv, cB, hv, cC, hw, cD, Ch, yw, Ci, yx, Cj, hx int32
	var Ck, yy, yz, yA, yB, yC, hy, hz, Cl, yD, yE, y, cE, yF, yG, cF int32
	var Cm, yH, Cn, yI, cG, cH, cI, yJ, yK, yL, Co, hA, yM, hB, yN, Cp int32
	var hC, yO, hD, hE, yP, yQ, yR, yS, yT, yU, yV, yW, yX, Cq, hF, yY int32
	var yZ, hG, y0, y1, cJ, Cr, y2, aa, j, cK, y3, cL, cM, cN, y4, y5 int32
	var y6, Cs, hH, y7, hI, y8, Ct, hJ, y9, hK, hL, za, zb, zc, zd, ze int32
	var zf, zg, zh, zi, Cu, hM, zj, zk, Cv, cO, zl, z, Cw, hN, hO, zm int32
	var hP, hQ, cP, Cx, zn, zo, zp, zq, zr, ab, cQ, zs, zt, zu, zv, hR int32
	var hS, Cy, zw, hT, hU, zx, zy, K, L, zz, Cz, hV, CA, zA, CB, zB int32
	var CC, zC, zD, hW, zE, zF, zG, zH, hX, cR, cS, hY, cT, CD, zI, CE int32
	var zJ, CF, hZ, CG, zK, zL, zM, zN, zO, h0, h1, CH, zP, zQ, zR, zS int32
	var h2, h3, cU, CI, zT, zU, zV, zW, zX, ac, zY, zZ, z0, z1, h4, h5 int32
	var CJ, z2, h6, h7, z3, z4, N, O, z5, CK, h8, CL, z6, CM, z7, CN int32
	var z8, z9, Aa, Ab, Ac, Ad, h9, cV, cW, ia, cX, CO, Ae, CP, Af, CQ int32
	var ib, CR, Ag, Ah, Ai, Aj, Ak, ic, id, CS, Al, Am, n, P, An, Ao int32
	var cY, CT, Ap, CU, cZ, Aq, c0, c1, c2, Ar, As, At, CV, ie, Au, ig int32
	var Av, CW, ih, Aw, ii, ij, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, CX int32
	var ik, AG, AH, il, AI, AJ, c3, CY, AK, c4, AL, c5, c6, c7, AM, AN int32
	var AO, CZ, im, AP, in, AQ, C0, io, AR, AS, ip, AT, AU, AV, AW, AX int32
	var AY, AZ, A0, C1, C2 int32
	o = 0
	p = l4 * 3
	if l6 == o {
		goto e
	}
	k = l0 + l4*44
	iq = 0
	if l5 != 1 {
		goto t
	}
	iD = l2
	iE = l2
	iF = k
	dc = iq
u:
	iG = *(*int32)(unsafe.Add(a, uint32(iE)))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)))
	iI = iG - iH
	*(*int32)(unsafe.Add(a, uint32(iD))) = iI - dc
	dd = base.B2i32(uint32(iG) < uint32(iH)) | base.B2i32(uint32(iI) < uint32(dc))
v:
	iJ = l5 << 2
	de = l2 + iJ
	iK = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = iK - dd
	if uint32(iK) < uint32(dd) {
		goto w
	}
x:
	ah = 10
	ai = 22
	iM = l5 << 2
	df = l7 + iM
	iN = k + iM
	iO = iN - 4
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	dg = iP << (uint(ah) % 32)
	dh = l5 - 1
	if dh == 0 {
		dk = dg
		dl = df
		goto f
	}
	if dh&1 != 0 {
		goto y
	}
	iT = iO
	di = dg
	dj = df
	iU = dh
z:
	if l5 == 2 {
		dk = di
		dl = dj
		goto f
	}
	iV = 8
	aj = iT - iV
	iW = di
	ak = dj - iV
	iX = iU
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = 4
	iZ = *(*int32)(unsafe.Add(a, uint32(aj+iY)))
	*(*int32)(unsafe.Add(a, uint32(ak+iY))) = iW | int32(uint32(iZ)>>(uint(ai)%32))
	i0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = iZ<<(uint(ah)%32) | int32(uint32(i0)>>(uint(ai)%32))
	i1 = 8
	i2 = ak - i1
	i3 = i0 << (uint(ah) % 32)
	i4 = iX - 2
	if i4 != 0 {
		aj = aj - i1
		iW = i3
		ak = i2
		iX = i4
		goto A
	}
	dk = i3
	dl = i2 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(dl-4))) = dk
	i5 = l4 * 28
	Q = l0 + i5
	i6 = 0
	if l5 != 1 {
		goto B
	}
	jj = Q
	jk = Q
	jl = l7
	dq = i6
C:
	jm = *(*int32)(unsafe.Add(a, uint32(jk)))
	jn = *(*int32)(unsafe.Add(a, uint32(jl)))
	jo = jm - jn
	*(*int32)(unsafe.Add(a, uint32(jj))) = jo - dq
	jp = base.B2i32(uint32(jm) < uint32(jn)) | base.B2i32(uint32(jo) < uint32(dq))
D:
	jq = Q + iJ
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = int32(uint32(iP)>>(uint(ai)%32)) + jp
	*(*int32)(unsafe.Add(a, uint32(jq))) = jr - js
	if uint32(jr) < uint32(js) {
		goto E
	}
F:
	ju = *(*int32)(unsafe.Add(a, uint32(l3)))
	A1 = *(*int32)(unsafe.Add(a, uint32(k)))
	jv = 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = ju - int32(uint32(A1)>>(uint(jv)%32))
	A2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ju) < uint32(int32(uint32(A2)>>(uint(jv)%32))) {
		goto G
	}
H:
	jx = 4
	jy = k + jx
	jz = 1
	g = l5 - jz
	aq = 30
	R = 2
	jA = g << (uint(R) % 32)
	dr = l7 + jA
	jB = jy + jA
	jC = jB - jx
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	ds = jD << (uint(aq) % 32)
	dt = g - jz
	if dt == 0 {
		dw = ds
		dx = dr
		goto g
	}
	if dt&1 != 0 {
		goto I
	}
	jH = jC
	du = ds
	dv = dr
	jI = dt
J:
	if g == 2 {
		dw = du
		dx = dv
		goto g
	}
	jJ = 8
	ar = jH - jJ
	jK = du
	as = dv - jJ
	jL = jI
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = 4
	jN = *(*int32)(unsafe.Add(a, uint32(ar+jM)))
	*(*int32)(unsafe.Add(a, uint32(as+jM))) = jK | int32(uint32(jN)>>(uint(R)%32))
	jO = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = jN<<(uint(aq)%32) | int32(uint32(jO)>>(uint(R)%32))
	jP = 8
	jQ = as - jP
	jR = jO << (uint(aq) % 32)
	jS = jL - 2
	if jS != 0 {
		ar = ar - jP
		jK = jR
		as = jQ
		jL = jS
		goto K
	}
	dw = jR
	dx = jQ + 8
g:
	*(*int32)(unsafe.Add(a, uint32(dx-4))) = dw
	jT = 0
	if g != 1 {
		goto L
	}
	j6 = l3
	j7 = l3
	j8 = l7
	dC = jT
M:
	j9 = *(*int32)(unsafe.Add(a, uint32(j7)))
	ka = *(*int32)(unsafe.Add(a, uint32(j8)))
	kb = j9 - ka
	*(*int32)(unsafe.Add(a, uint32(j6))) = kb - dC
	kc = base.B2i32(uint32(j9) < uint32(ka)) | base.B2i32(uint32(kb) < uint32(dC))
N:
	kd = l3 + l5<<2
	ke = kd - 4
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = int32(uint32(jD)>>(uint(R)%32)) + kc
	*(*int32)(unsafe.Add(a, uint32(ke))) = kf - kg
	if uint32(kf) < uint32(kg) {
		goto O
	}
P:
	ax = 20
	ay = 12
	ki = l5 << 2
	dD = l7 + ki
	kj = k + ki
	kk = kj - 4
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	dE = kl << (uint(ax) % 32)
	dF = l5 - 1
	if dF == 0 {
		dI = dE
		dJ = dD
		goto h
	}
	if dF&1 != 0 {
		goto Q
	}
	kp = kk
	dG = dE
	dH = dD
	kq = dF
R:
	if l5 == 2 {
		dI = dG
		dJ = dH
		goto h
	}
	kr = 8
	az = kp - kr
	ks = dG
	aA = dH - kr
	kt = kq
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = 4
	kv = *(*int32)(unsafe.Add(a, uint32(az+ku)))
	*(*int32)(unsafe.Add(a, uint32(aA+ku))) = ks | int32(uint32(kv)>>(uint(ay)%32))
	kw = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = kv<<(uint(ax)%32) | int32(uint32(kw)>>(uint(ay)%32))
	kx = 8
	ky = aA - kx
	kz = kw << (uint(ax) % 32)
	kA = kt - 2
	if kA != 0 {
		az = az - kx
		ks = kz
		aA = ky
		kt = kA
		goto S
	}
	dI = kz
	dJ = ky + 8
h:
	*(*int32)(unsafe.Add(a, uint32(dJ-4))) = dI
	kB = 0
	if l5 != 1 {
		goto T
	}
	kO = l1
	kP = l1
	kQ = l7
	dO = kB
U:
	kR = *(*int32)(unsafe.Add(a, uint32(kP)))
	kS = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kT = kR - kS
	*(*int32)(unsafe.Add(a, uint32(kO))) = kT - dO
	kU = base.B2i32(uint32(kR) < uint32(kS)) | base.B2i32(uint32(kT) < uint32(dO))
V:
	dP = l1 + l5<<2
	kV = *(*int32)(unsafe.Add(a, uint32(dP)))
	kW = int32(uint32(kl)>>(uint(ay)%32)) + kU
	*(*int32)(unsafe.Add(a, uint32(dP))) = kV - kW
	if uint32(kV) < uint32(kW) {
		goto W
	}
X:
	q = l0 + p<<2
	kY = *(*int32)(unsafe.Add(a, uint32(q)))
	A3 = *(*int32)(unsafe.Add(a, uint32(k)))
	kZ = 4
	*(*int32)(unsafe.Add(a, uint32(q))) = kY - int32(uint32(A3)>>(uint(kZ)%32))
	A4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(kY) < uint32(int32(uint32(A4)>>(uint(kZ)%32))) {
		goto Y
	}
Z:
	aG = 28
	S = 4
	k1 = g << 2
	dQ = l7 + k1
	k2 = jy + k1
	k3 = k2 - S
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	dR = k4 << (uint(aG) % 32)
	dS = g - 1
	if dS == 0 {
		dV = dR
		dW = dQ
		goto i
	}
	if dS&1 != 0 {
		goto aa
	}
	k8 = k3
	dT = dR
	dU = dQ
	k9 = dS
ab:
	if g == 2 {
		dV = dT
		dW = dU
		goto i
	}
	la = 8
	aH = k8 - la
	lb = dT
	aI = dU - la
	lc = k9
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = 4
	le = *(*int32)(unsafe.Add(a, uint32(aH+ld)))
	*(*int32)(unsafe.Add(a, uint32(aI+ld))) = lb | int32(uint32(le)>>(uint(S)%32))
	lf = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = le<<(uint(aG)%32) | int32(uint32(lf)>>(uint(S)%32))
	lg = 8
	lh = aI - lg
	li = lf << (uint(aG) % 32)
	lj = lc - 2
	if lj != 0 {
		aH = aH - lg
		lb = li
		aI = lh
		lc = lj
		goto ac
	}
	dV = li
	dW = lh + 8
i:
	*(*int32)(unsafe.Add(a, uint32(dW-4))) = dV
	lk = 0
	if g != 1 {
		goto ad
	}
	lx = q
	ly = q
	lz = l7
	d1 = lk
ae:
	lA = *(*int32)(unsafe.Add(a, uint32(ly)))
	lB = *(*int32)(unsafe.Add(a, uint32(lz)))
	lC = lA - lB
	*(*int32)(unsafe.Add(a, uint32(lx))) = lC - d1
	lD = base.B2i32(uint32(lA) < uint32(lB)) | base.B2i32(uint32(lC) < uint32(d1))
af:
	lE = q + l5<<2
	lF = lE - 4
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = int32(uint32(k4)>>(uint(S)%32)) + lD
	*(*int32)(unsafe.Add(a, uint32(lF))) = lG - lH
	if uint32(lH) <= uint32(lG) {
		goto e
	}
	aM = lE
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = lI - 1
	if lI == 0 {
		aM = aM + 4
		goto ag
	}
e:
	lJ = 1
	f = l4 << (uint(lJ) % 32)
	aN = 20
	aO = 12
	lK = f << 2
	d2 = l7 + lK
	lL = l0 + lK
	lM = lL - 4
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	d3 = lN << (uint(aN) % 32)
	d4 = f - lJ
	if d4 == 0 {
		d7 = d3
		d8 = d2
		goto j
	}
	if d4&1 != 0 {
		goto ah
	}
	lR = lM
	d5 = d3
	d6 = d2
	lS = d4
ai:
	if f == 2 {
		d7 = d5
		d8 = d6
		goto j
	}
	lT = 8
	aP = lR - lT
	lU = d5
	aQ = d6 - lT
	lV = lS
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = 4
	lX = *(*int32)(unsafe.Add(a, uint32(aP+lW)))
	*(*int32)(unsafe.Add(a, uint32(aQ+lW))) = lU | int32(uint32(lX)>>(uint(aO)%32))
	lY = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lX<<(uint(aN)%32) | int32(uint32(lY)>>(uint(aO)%32))
	lZ = 8
	l8 = aQ - lZ
	l9 = lY << (uint(aN) % 32)
	ma = lV - 2
	if ma != 0 {
		aP = aP - lZ
		lU = l9
		aQ = l8
		lV = ma
		goto aj
	}
	d7 = l9
	d8 = l8 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(d8-4))) = d7
	mb = 2
	mc = p << (uint(mb) % 32)
	d = l0 + mc
	md = l4 << (uint(mb) % 32)
	A = d + md
	me = 0
	if f != 1 {
		goto ak
	}
	mr = A
	ms = A
	mt = l7
	ed = me
al:
	mu = *(*int32)(unsafe.Add(a, uint32(ms)))
	mv = *(*int32)(unsafe.Add(a, uint32(mt)))
	mw = mu - mv
	*(*int32)(unsafe.Add(a, uint32(mr))) = mw - ed
	mx = base.B2i32(uint32(mu) < uint32(mv)) | base.B2i32(uint32(mw) < uint32(ed))
am:
	aU = mc + d
	A5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = A5 - (int32(uint32(lN)>>(uint(aO)%32)) + mx)
	i = l1 + md
	my = *(*int32)(unsafe.Add(a, uint32(i)))
	A6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mz = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = my - int32(uint32(A6)>>(uint(mz)%32))
	A7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(my) < uint32(int32(uint32(A7)>>(uint(mz)%32))) {
		goto an
	}
ao:
	ee = 1
	c = p + ee
	B = 4
	mB = l0 + B
	h = f - ee
	aW = 28
	mC = h << 2
	ef = l7 + mC
	mD = mB + mC
	mE = mD - B
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	eg = mF << (uint(aW) % 32)
	eh = h - ee
	if eh == 0 {
		ek = eg
		el = ef
		goto k
	}
	if eh&1 != 0 {
		goto ap
	}
	mJ = mE
	ei = eg
	ej = ef
	mK = eh
aq:
	if h == 2 {
		ek = ei
		el = ej
		goto k
	}
	mL = 8
	aX = mJ - mL
	mM = ei
	aY = ej - mL
	mN = mK
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = 4
	mP = *(*int32)(unsafe.Add(a, uint32(aX+mO)))
	*(*int32)(unsafe.Add(a, uint32(aY+mO))) = mM | int32(uint32(mP)>>(uint(B)%32))
	mQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = mP<<(uint(aW)%32) | int32(uint32(mQ)>>(uint(B)%32))
	mR = 8
	mS = aY - mR
	mT = mQ << (uint(aW) % 32)
	mU = mN - 2
	if mU != 0 {
		aX = aX - mR
		mM = mT
		aY = mS
		mN = mU
		goto ar
	}
	ek = mT
	el = mS + 8
k:
	*(*int32)(unsafe.Add(a, uint32(el-4))) = ek
	mV = 0
	if h != 1 {
		goto as
	}
	m8 = i
	m9 = i
	na = l7
	eq = mV
at:
	nb = *(*int32)(unsafe.Add(a, uint32(m9)))
	nc = *(*int32)(unsafe.Add(a, uint32(na)))
	nd = nb - nc
	*(*int32)(unsafe.Add(a, uint32(m8))) = nd - eq
	ne = base.B2i32(uint32(nb) < uint32(nc)) | base.B2i32(uint32(nd) < uint32(eq))
au:
	nf = i + f<<2
	ng = nf - 4
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = int32(uint32(mF)>>(uint(B)%32)) + ne
	*(*int32)(unsafe.Add(a, uint32(ng))) = nh - ni
	if uint32(nh) < uint32(ni) {
		goto av
	}
aw:
	nk = 0
	if c != 1 {
		goto ax
	}
	nw = l7
	nx = l1
	ny = d
	nz = nk
ay:
	Ba = *(*int32)(unsafe.Add(a, uint32(ny)))
	Bb = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = Ba + Bb + nz
az:
	nA = 0
	if c != 1 {
		goto aA
	}
	nO = d
	nP = d
	nQ = l1
	nR = nA
aB:
	Bc = *(*int32)(unsafe.Add(a, uint32(nP)))
	Bd = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = Bc - Bd - nR
aC:
	a9 = 10
	ba = 22
	nS = f << 2
	ey = l1 + nS
	nT = l0 + nS
	nU = nT - 4
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	ez = nV << (uint(a9) % 32)
	eA = f - 1
	if eA == 0 {
		eD = ez
		eE = ey
		goto l
	}
	if eA&1 != 0 {
		goto aD
	}
	nZ = nU
	eB = ez
	eC = ey
	n0 = eA
aE:
	if f == 2 {
		eD = eB
		eE = eC
		goto l
	}
	n1 = 8
	bb = nZ - n1
	n2 = eB
	bc = eC - n1
	n3 = n0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = 4
	n5 = *(*int32)(unsafe.Add(a, uint32(bb+n4)))
	*(*int32)(unsafe.Add(a, uint32(bc+n4))) = n2 | int32(uint32(n5)>>(uint(ba)%32))
	n6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n5<<(uint(a9)%32) | int32(uint32(n6)>>(uint(ba)%32))
	n7 = 8
	n8 = bc - n7
	n9 = n6 << (uint(a9) % 32)
	oa = n3 - 2
	if oa != 0 {
		bb = bb - n7
		n2 = n9
		bc = n8
		n3 = oa
		goto aF
	}
	eD = n9
	eE = n8 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(eE-4))) = eD
	ob = l4 << 2
	bd = l3 + ob
	oc = 0
	if f != 1 {
		goto aG
	}
	op = bd
	oq = bd
	or = l1
	eJ = oc
aH:
	os = *(*int32)(unsafe.Add(a, uint32(oq)))
	ot = *(*int32)(unsafe.Add(a, uint32(or)))
	ou = os - ot
	*(*int32)(unsafe.Add(a, uint32(op))) = ou - eJ
	ov = base.B2i32(uint32(os) < uint32(ot)) | base.B2i32(uint32(ou) < uint32(eJ))
aI:
	eK = 2
	ow = l3 + p<<(uint(eK)%32)
	Be = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = Be - (int32(uint32(nV)>>(uint(ba)%32)) + ov)
	e = l0 + l4*28
	r = e + ob
	ox = *(*int32)(unsafe.Add(a, uint32(r)))
	Bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ox - int32(uint32(Bf)>>(uint(eK)%32))
	Bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ox) < uint32(int32(uint32(Bg)>>(uint(eK)%32))) {
		goto aJ
	}
aK:
	bi = 30
	T = 2
	oz = h << (uint(T) % 32)
	eL = l1 + oz
	oA = mB + oz
	oB = oA - 4
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	eM = oC << (uint(bi) % 32)
	eN = h - 1
	if eN == 0 {
		eQ = eM
		eR = eL
		goto m
	}
	if eN&1 != 0 {
		goto aL
	}
	oG = oB
	eO = eM
	eP = eL
	oH = eN
aM:
	if h == 2 {
		eQ = eO
		eR = eP
		goto m
	}
	oI = 8
	bj = oG - oI
	oJ = eO
	bk = eP - oI
	oK = oH
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = 4
	oM = *(*int32)(unsafe.Add(a, uint32(bj+oL)))
	*(*int32)(unsafe.Add(a, uint32(bk+oL))) = oJ | int32(uint32(oM)>>(uint(T)%32))
	oN = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = oM<<(uint(bi)%32) | int32(uint32(oN)>>(uint(T)%32))
	oO = 8
	oP = bk - oO
	oQ = oN << (uint(bi) % 32)
	oR = oK - 2
	if oR != 0 {
		bj = bj - oO
		oJ = oQ
		bk = oP
		oK = oR
		goto aN
	}
	eQ = oQ
	eR = oP + 8
m:
	*(*int32)(unsafe.Add(a, uint32(eR-4))) = eQ
	oS = 0
	if h != 1 {
		goto aO
	}
	o5 = r
	o6 = r
	o7 = l1
	eW = oS
aP:
	o8 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o7)))
	pa = o8 - o9
	*(*int32)(unsafe.Add(a, uint32(o5))) = pa - eW
	pb = base.B2i32(uint32(o8) < uint32(o9)) | base.B2i32(uint32(pa) < uint32(eW))
aQ:
	pc = r + f<<2
	pd = pc - 4
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = pb + int32(uint32(oC)>>(uint(T)%32))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pe - pf
	if uint32(pe) < uint32(pf) {
		goto aR
	}
aS:
	ph = 0
	if c != 1 {
		goto aT
	}
	pv = l1
	pw = l3
	px = e
	py = ph
aU:
	Bh = *(*int32)(unsafe.Add(a, uint32(pw)))
	Bi = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = Bh - Bi - py
aV:
	pz = 0
	if c != 1 {
		goto aW
	}
	pL = e
	pM = e
	pN = l3
	pO = pz
aX:
	Bl = *(*int32)(unsafe.Add(a, uint32(pN)))
	Bm = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = Bl + Bm + pO
aY:
	pP = l4 << 2
	l = l2 + pP
	pQ = 0
	if f != 1 {
		goto aZ
	}
	p3 = l
	p4 = l
	p5 = l0
	e8 = pQ
a0:
	p6 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p7 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p8 = p6 - p7
	*(*int32)(unsafe.Add(a, uint32(p3))) = p8 - e8
	p9 = base.B2i32(uint32(p6) < uint32(p7)) | base.B2i32(uint32(p8) < uint32(e8))
a1:
	e9 = l2 + p<<2
	Bn = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = Bn - p9
	qa = 257
	fa = 0
	by = d
	fb = l1
	qb = c
	fc = fa
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = *(*int32)(unsafe.Add(a, uint32(by)))
	qd = *(*int32)(unsafe.Add(a, uint32(fb)))
	bz = 16
	qe = int32(uint32(qd) >> (uint(bz) % 32))
	qf = qe * qa
	qg = 65535
	qh = qd & qg
	qi = qh * qa
	fd = qf + qh*fa + int32(uint32(qi)>>(uint(bz)%32))
	qj = fd<<(uint(bz)%32) | qi&qg
	qk = qc - qj
	*(*int32)(unsafe.Add(a, uint32(by))) = qk - fc
	ql = qe * fa
	if uint32(fd) < uint32(qf) {
		goto a3
	}
	qm = ql
a4:
	qn = 4
	qo = qb - 1
	if qo != 0 {
		by = by + qn
		fb = fb + qn
		qb = qo
		fc = int32(uint32(fd)>>(uint(bz)%32)) + qm + base.B2i32(uint32(qc) < uint32(qj)) + base.B2i32(uint32(qk) < uint32(fc))
		goto a2
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	U = Bo - 2
	s = int32(base.Ui32(int32(11340)) >> (uint(U) % 32))
	qp = 2
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>1)&127)+uint32(_consts[35]))))
	qr = (qp - s*qq) * qq
	bA = qr * (qp - s*qr)
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 0 {
		goto a5
	}
	qJ = fe * bA
	*(*int32)(unsafe.Add(a, uint32(d))) = qJ
	if 2 <= c {
		goto a6
	}
n:
	q0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 536870912 <= uint32(q0) {
		goto a7
	}
a8:
	q1 = 60
	fp = 0
	bB = l1
	fq = d
	q2 = c
	q3 = fp
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	q5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	q6 = 65535
	q7 = q5 & q6
	q8 = q7 * q1
	bC = 16
	q9 = int32(uint32(q5) >> (uint(bC) % 32))
	ra = q9 * q1
	fr = ra + q7*fp + int32(uint32(q8)>>(uint(bC)%32))
	fs = q4 + q8&q6 + fr<<(uint(bC)%32)
	rb = q3 + fs
	*(*int32)(unsafe.Add(a, uint32(bB))) = rb
	rc = fp * q9
	if uint32(fr) < uint32(ra) {
		goto ba
	}
	rd = rc
bb:
	re = 4
	rf = q2 - 1
	if rf != 0 {
		bB = bB + re
		fq = fq + re
		q2 = rf
		q3 = int32(uint32(fr)>>(uint(bC)%32)) + rd + base.B2i32(uint32(fs) < uint32(q4)) + base.B2i32(uint32(rb) < uint32(fs))
		goto a9
	}
	rg = 0
	if rg < c {
		goto bc
	}
bd:
	bF = 5
	fy = 27
	rq = c << 2
	fz = l3 + rq
	rr = l2 + rq
	rs = rr - 4
	Bp = *(*int32)(unsafe.Add(a, uint32(rs)))
	fA = Bp << (uint(bF) % 32)
	fB = c - 1
	if fB == 0 {
		fE = fA
		fF = fz
		goto o
	}
	if fB&1 != 0 {
		goto be
	}
	rw = rs
	fC = fA
	fD = fz
	rx = fB
bf:
	if c == 2 {
		fE = fC
		fF = fD
		goto o
	}
	ry = 8
	bG = rw - ry
	rz = fC
	bH = fD - ry
	rA = rx
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rB = 4
	rC = *(*int32)(unsafe.Add(a, uint32(bG+rB)))
	*(*int32)(unsafe.Add(a, uint32(bH+rB))) = rz | int32(uint32(rC)>>(uint(fy)%32))
	rD = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = rC<<(uint(bF)%32) | int32(uint32(rD)>>(uint(fy)%32))
	rE = 8
	rF = bH - rE
	rG = rD << (uint(bF) % 32)
	rH = rA - 2
	if rH != 0 {
		bG = bG - rE
		rz = rG
		bH = rF
		rA = rH
		goto bg
	}
	fE = rG
	fF = rF + 8
o:
	*(*int32)(unsafe.Add(a, uint32(fF-4))) = fE
	rI = 0
	if c != 1 {
		goto bh
	}
	rW = e
	rX = e
	rY = l3
	rZ = rI
bi:
	Bq = *(*int32)(unsafe.Add(a, uint32(rX)))
	Br = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = Bq - Br - rZ
bj:
	r0 = 100
	fJ = 0
	bL = l7
	fK = e
	r1 = c
	fL = fJ
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	r3 = *(*int32)(unsafe.Add(a, uint32(fK)))
	bM = 16
	r4 = int32(uint32(r3) >> (uint(bM) % 32))
	r5 = r4 * r0
	r6 = 65535
	r7 = r3 & r6
	r8 = r7 * r0
	fM = r5 + r7*fJ + int32(uint32(r8)>>(uint(bM)%32))
	r9 = fM<<(uint(bM)%32) | r8&r6
	sa = r2 - r9
	*(*int32)(unsafe.Add(a, uint32(bL))) = sa - fL
	sb = r4 * fJ
	if uint32(fM) < uint32(r5) {
		goto bl
	}
	sc = sb
bm:
	sd = 4
	se = r1 - 1
	if se != 0 {
		bL = bL + sd
		fK = fK + sd
		r1 = se
		fL = int32(uint32(fM)>>(uint(bM)%32)) + sc + base.B2i32(uint32(r2) < uint32(r9)) + base.B2i32(uint32(sa) < uint32(fL))
		goto bk
	}
	bN = 9
	fN = 23
	sf = c << 2
	fO = l3 + sf
	sg = l2 + sf
	sh = sg - 4
	Bs = *(*int32)(unsafe.Add(a, uint32(sh)))
	fP = Bs << (uint(bN) % 32)
	fQ = c - 1
	if fQ == 0 {
		fT = fP
		fU = fO
		goto p
	}
	if fQ&1 != 0 {
		goto bn
	}
	sl = sh
	fR = fP
	fS = fO
	sm = fQ
bo:
	if c == 2 {
		fT = fR
		fU = fS
		goto p
	}
	sn = 8
	bO = sl - sn
	so = fR
	bP = fS - sn
	sp = sm
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = 4
	sr = *(*int32)(unsafe.Add(a, uint32(bO+sq)))
	*(*int32)(unsafe.Add(a, uint32(bP+sq))) = so | int32(uint32(sr)>>(uint(fN)%32))
	ss = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = sr<<(uint(bN)%32) | int32(uint32(ss)>>(uint(fN)%32))
	st = 8
	su = bP - st
	sv = ss << (uint(bN) % 32)
	sw = sp - 2
	if sw != 0 {
		bO = bO - st
		so = sv
		bP = su
		sp = sw
		goto bp
	}
	fT = sv
	fU = su + 8
p:
	*(*int32)(unsafe.Add(a, uint32(fU-4))) = fT
	sx = 0
	if c != 1 {
		goto bq
	}
	sL = l7
	sM = l7
	sN = l3
	sO = sx
br:
	Bt = *(*int32)(unsafe.Add(a, uint32(sM)))
	Bu = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = Bt - Bu - sO
bs:
	sP = 42525
	sQ = 2
	sR = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	sS = (sQ - sP*sR) * sR
	sT = sS * (sQ - sP*sS)
	Bv = *(*int32)(unsafe.Add(a, uint32(l7)))
	sU = Bv * sT
	*(*int32)(unsafe.Add(a, uint32(l7))) = sU
	if 2 <= c {
		goto bt
	}
bu:
	ta = 225
	f3 = 0
	bT = e
	f4 = l7
	tb = c
	f5 = f3
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = *(*int32)(unsafe.Add(a, uint32(bT)))
	td = *(*int32)(unsafe.Add(a, uint32(f4)))
	bU = 16
	te = int32(uint32(td) >> (uint(bU) % 32))
	tf = te * ta
	tg = 65535
	th = td & tg
	ti = th * ta
	f6 = tf + th*f3 + int32(uint32(ti)>>(uint(bU)%32))
	tj = f6<<(uint(bU)%32) | ti&tg
	tk = tc - tj
	*(*int32)(unsafe.Add(a, uint32(bT))) = tk - f5
	tl = te * f3
	if uint32(f6) < uint32(tf) {
		goto bw
	}
	tm = tl
bx:
	tn = 4
	to = tb - 1
	if to != 0 {
		bT = bT + tn
		f4 = f4 + tn
		tb = to
		f5 = int32(uint32(f6)>>(uint(bU)%32)) + tm + base.B2i32(uint32(tc) < uint32(tj)) + base.B2i32(uint32(tk) < uint32(f5))
		goto bv
	}
	Bw = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	V = Bw - 2
	t = int32(base.Ui32(int32(36)) >> (uint(V) % 32))
	tp = 2
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>1)&127)+uint32(_consts[35]))))
	tr = (tp - t*tq) * tq
	bV = tr * (tp - t*tr)
	f7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto by
	}
	tJ = f7 * bV
	*(*int32)(unsafe.Add(a, uint32(e))) = tJ
	if 2 <= c {
		goto bz
	}
q:
	t0 = 0
	if c != 1 {
		goto bA
	}
	ue = l2
	uf = l2
	ug = e
	uh = t0
bB:
	Bx = *(*int32)(unsafe.Add(a, uint32(uf)))
	By = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = Bx - By - uh
bC:
	ui = 0
	if c != 1 {
		goto bD
	}
	uw = d
	ux = e
	uy = d
	uz = ui
bE:
	Bz = *(*int32)(unsafe.Add(a, uint32(ux)))
	BA = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = Bz - BA - uz
bF:
	u = 1
	W = 31
	BB = *(*int32)(unsafe.Add(a, uint32(d)))
	gp = int32(uint32(BB) >> (uint(u) % 32))
	b2 = c - u
	if b2 == 0 {
		gv = d
		gw = gp
		goto r
	}
	uA = b2 & 3
	if uA != 0 {
		goto bG
	}
	gs = d
	uM = d
	gt = gp
	uN = b2
bH:
	if uint32(c-2) < 3 {
		gv = gs
		gw = gt
		goto r
	}
	C = gs
	D = uM + 16
	uO = gt
	uP = uN
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uQ = 12
	uR = *(*int32)(unsafe.Add(a, uint32(D-uQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = uR<<(uint(W)%32) + uO
	gu = 4
	uS = 8
	uT = *(*int32)(unsafe.Add(a, uint32(D-uS)))
	*(*int32)(unsafe.Add(a, uint32(C+gu))) = uT<<(uint(W)%32) | int32(uint32(uR)>>(uint(u)%32))
	uU = *(*int32)(unsafe.Add(a, uint32(D-gu)))
	*(*int32)(unsafe.Add(a, uint32(C+uS))) = uU<<(uint(W)%32) | int32(uint32(uT)>>(uint(u)%32))
	uV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C+uQ))) = uV<<(uint(W)%32) | int32(uint32(uU)>>(uint(u)%32))
	uW = 16
	uX = C + uW
	uY = int32(uint32(uV) >> (uint(u) % 32))
	uZ = uP - gu
	if uZ != 0 {
		C = uX
		D = D + uW
		uO = uY
		uP = uZ
		goto bI
	}
	gv = uX
	gw = uY
r:
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	u0 = 0
	if c != 1 {
		goto bJ
	}
	ve = e
	vf = e
	vg = d
	vh = u0
bK:
	BC = *(*int32)(unsafe.Add(a, uint32(vf)))
	BD = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = BC - BD - vh
bL:
	vi = 0
	if c != 1 {
		goto bM
	}
	vu = l1
	vv = l1
	vw = l7
	vx = vi
bN:
	BG = *(*int32)(unsafe.Add(a, uint32(vw)))
	BH = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = BG + BH + vx
bO:
	v = 1
	X = 31
	BI = *(*int32)(unsafe.Add(a, uint32(l1)))
	gE = int32(uint32(BI) >> (uint(v) % 32))
	b9 = c - v
	if b9 == 0 {
		gK = l1
		gL = gE
		goto s
	}
	vy = b9 & 3
	if vy != 0 {
		goto bP
	}
	gH = l1
	vK = l1
	gI = gE
	vL = b9
bQ:
	if uint32(c-2) < 3 {
		gK = gH
		gL = gI
		goto s
	}
	E = gH
	F = vK + 16
	vM = gI
	vN = vL
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vO = 12
	vP = *(*int32)(unsafe.Add(a, uint32(F-vO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = vP<<(uint(X)%32) + vM
	gJ = 4
	vQ = 8
	vR = *(*int32)(unsafe.Add(a, uint32(F-vQ)))
	*(*int32)(unsafe.Add(a, uint32(E+gJ))) = vR<<(uint(X)%32) | int32(uint32(vP)>>(uint(v)%32))
	vS = *(*int32)(unsafe.Add(a, uint32(F-gJ)))
	*(*int32)(unsafe.Add(a, uint32(E+vQ))) = vS<<(uint(X)%32) | int32(uint32(vR)>>(uint(v)%32))
	vT = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E+vO))) = vT<<(uint(X)%32) | int32(uint32(vS)>>(uint(v)%32))
	vU = 16
	vV = E + vU
	vW = int32(uint32(vT) >> (uint(v) % 32))
	vX = vN - gJ
	if vX != 0 {
		E = vV
		F = F + vU
		vM = vW
		vN = vX
		goto bR
	}
	gK = vV
	gL = vW
s:
	*(*int32)(unsafe.Add(a, uint32(gK))) = gL
	vY = 0
	if c != 1 {
		goto bS
	}
	wc = l2
	wd = l2
	we = l7
	wf = vY
bT:
	BJ = *(*int32)(unsafe.Add(a, uint32(wd)))
	BK = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = BJ - BK - wf
bU:
	wg = 0
	if c != 1 {
		goto bV
	}
	wu = l7
	wv = l7
	ww = l1
	wx = wg
bW:
	BL = *(*int32)(unsafe.Add(a, uint32(wv)))
	BM = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = BL - BM - wx
bX:
	cg = l0 + f<<2
	ch = l0 + pP
	wy = 0
	if l4 != 1 {
		goto bY
	}
	wJ = ch
	wK = ch
	wL = l1
	wM = wy
bZ:
	wN = *(*int32)(unsafe.Add(a, uint32(wL)))
	BP = *(*int32)(unsafe.Add(a, uint32(wK)))
	gX = wN + BP
	wO = gX + wM
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wO
	wP = base.B2i32(uint32(gX) < uint32(wN)) | base.B2i32(uint32(wO) < uint32(gX))
b0:
	wQ = *(*int32)(unsafe.Add(a, uint32(i)))
	wR = wP + wQ
	*(*int32)(unsafe.Add(a, uint32(cg))) = wR
	if uint32(wR) < uint32(wQ) {
		goto b1
	}
	if base.B2i32(i == cg)|base.B2i32(l4 < 2) != 0 {
		w = o
		goto c
	}
	xc = l4 - 1
	xd = 3
	xe = xc & xd
	if uint32(xd) <= uint32(l4-2) {
		goto b2
	}
	xj = 1
b3:
	xk = 2
	xl = xj << (uint(xk) % 32)
	xm = xe
	g8 = l1 + (xl + l4<<(uint(xk)%32))
	g9 = l0 + (l4<<3 + xl)
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = B0
	xn = 4
	xo = xm - 1
	if xo != 0 {
		xm = xo
		g8 = g8 + xn
		g9 = g9 + xn
		goto b4
	}
b5:
	w = o
c:
	cp = l1 + f<<2
	xp = *(*int32)(unsafe.Add(a, uint32(cp)))
	xq = xp + w
	*(*int32)(unsafe.Add(a, uint32(cp))) = xq
	if uint32(xq) < uint32(xp) {
		goto b6
	}
b7:
	B2 = *(*int32)(unsafe.Add(a, uint32(l1+p<<2)))
	xs = 0
	if l4 != 1 {
		goto b8
	}
	xD = d
	xE = d
	xF = cp
	xG = xs
b9:
	xH = *(*int32)(unsafe.Add(a, uint32(xF)))
	B5 = *(*int32)(unsafe.Add(a, uint32(xE)))
	hf = xH + B5
	xI = hf + xG
	*(*int32)(unsafe.Add(a, uint32(xD))) = xI
	xJ = base.B2i32(uint32(hf) < uint32(xH)) | base.B2i32(uint32(xI) < uint32(hf))
ca:
	xK = *(*int32)(unsafe.Add(a, uint32(A)))
	xL = xK + (B2 + xJ)
	*(*int32)(unsafe.Add(a, uint32(A))) = xL
	if uint32(xL) < uint32(xK) {
		goto cb
	}
cc:
	hg = l4 * 24
	x = l0 + hg
	cv = l0 + l4*20
	xO = 0
	if l4 != 1 {
		goto cd
	}
	xZ = cv
	x0 = cv
	x1 = l2
	x2 = xO
ce:
	x3 = *(*int32)(unsafe.Add(a, uint32(x1)))
	B9 = *(*int32)(unsafe.Add(a, uint32(x0)))
	hm = x3 + B9
	x4 = hm + x2
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x4
	x5 = base.B2i32(uint32(hm) < uint32(x3)) | base.B2i32(uint32(x4) < uint32(hm))
cf:
	Ca = *(*int32)(unsafe.Add(a, uint32(x)))
	x6 = x5 + Ca
	*(*int32)(unsafe.Add(a, uint32(x))) = x6
	x7 = *(*int32)(unsafe.Add(a, uint32(l)))
	x8 = x6 + x7
	*(*int32)(unsafe.Add(a, uint32(x))) = x8
	if uint32(x8) < uint32(x7) {
		goto cg
	}
	yr = 0
	if base.B2i32(x == l)|base.B2i32(l4 < 2) != 0 {
		y = yr
		goto d
	}
	ys = l4 - 1
	yt = 3
	yu = ys & yt
	if uint32(yt) <= uint32(l4-2) {
		goto ch
	}
	yz = 1
ci:
	yA = 2
	yB = yz << (uint(yA) % 32)
	yC = yu
	hy = l2 + (yB + l4<<(uint(yA)%32))
	hz = l0 + (yB + hg)
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = Cl
	yD = 4
	yE = yC - 1
	if yE != 0 {
		yC = yE
		hy = hy + yD
		hz = hz + yD
		goto cj
	}
ck:
	y = yr
d:
	cE = l2 + f<<2
	yF = *(*int32)(unsafe.Add(a, uint32(cE)))
	yG = yF + y
	*(*int32)(unsafe.Add(a, uint32(cE))) = yG
	if uint32(yG) < uint32(yF) {
		goto cl
	}
cm:
	Cn = *(*int32)(unsafe.Add(a, uint32(e9)))
	yI = 0
	if l4 != 1 {
		goto cn
	}
	yT = e
	yU = e
	yV = cE
	yW = yI
co:
	yX = *(*int32)(unsafe.Add(a, uint32(yV)))
	Cq = *(*int32)(unsafe.Add(a, uint32(yU)))
	hF = yX + Cq
	yY = hF + yW
	*(*int32)(unsafe.Add(a, uint32(yT))) = yY
	yZ = base.B2i32(uint32(hF) < uint32(yX)) | base.B2i32(uint32(yY) < uint32(hF))
cp:
	hG = l0 + l4<<5
	y0 = *(*int32)(unsafe.Add(a, uint32(hG)))
	y1 = y0 + (Cn + yZ)
	*(*int32)(unsafe.Add(a, uint32(hG))) = y1
	if uint32(y1) < uint32(y0) {
		goto cq
	}
cr:
	aa = l4 * 40
	j = l0 + aa
	cK = l0 + l4*36
	y3 = 0
	if l4 != 1 {
		goto cs
	}
	ze = cK
	zf = cK
	zg = l7
	zh = y3
ct:
	zi = *(*int32)(unsafe.Add(a, uint32(zg)))
	Cu = *(*int32)(unsafe.Add(a, uint32(zf)))
	hM = zi + Cu
	zj = hM + zh
	*(*int32)(unsafe.Add(a, uint32(ze))) = zj
	zk = base.B2i32(uint32(hM) < uint32(zi)) | base.B2i32(uint32(zj) < uint32(hM))
cu:
	Cv = *(*int32)(unsafe.Add(a, uint32(j)))
	cO = zk + Cv
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	zl = l4 << 2
	z = l7 + zl
	Cw = *(*int32)(unsafe.Add(a, uint32(z)))
	hN = Cw + cO
	*(*int32)(unsafe.Add(a, uint32(j))) = hN
	if l6 != 0 {
		goto cv
	}
	if uint32(hN) < uint32(cO) {
		goto cw
	}
	if base.B2i32(j == z)|base.B2i32(l5 < 2) != 0 {
		goto a
	}
	Aa = l5 - 1
	Ab = 3
	Ac = Aa & Ab
	if uint32(Ab) <= uint32(l5-2) {
		goto cx
	}
	Ah = 1
cy:
	Ai = 2
	Aj = Ah << (uint(Ai) % 32)
	Ak = Ac
	ic = l0 + (Aj + aa)
	id = l7 + (Aj + l4<<(uint(Ai)%32))
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CS = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = CS
	Al = 4
	Am = Ak - 1
	if Am != 0 {
		Ak = Am
		ic = ic + Al
		id = id + Al
		goto cz
	}
a:
	m.StepsLeft = b
	return
t:
	ad = l2
	ae = l2
	af = k
	ir = l5 & -2
	c8 = iq
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(ae)))
	it = *(*int32)(unsafe.Add(a, uint32(af)))
	iu = is - it
	*(*int32)(unsafe.Add(a, uint32(ad))) = iu - c8
	c9 = 4
	iv = *(*int32)(unsafe.Add(a, uint32(ae+c9)))
	iw = *(*int32)(unsafe.Add(a, uint32(af+c9)))
	ix = iv - iw
	iy = base.B2i32(uint32(is) < uint32(it)) | base.B2i32(uint32(iu) < uint32(c8))
	*(*int32)(unsafe.Add(a, uint32(ad+c9))) = ix - iy
	da = base.B2i32(uint32(iv) < uint32(iw)) | base.B2i32(uint32(ix) < uint32(iy))
	db = 8
	iz = ad + db
	iA = af + db
	iB = ae + db
	iC = ir - 2
	if iC != 0 {
		ad = iz
		ae = iB
		af = iA
		ir = iC
		c8 = da
		goto cA
	}
	if l5&1 == 0 {
		dd = da
		goto v
	}
	iD = iz
	iE = iB
	iF = iA
	dc = da
	goto u
w:
	ag = de + 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = iL - 1
	if iL == 0 {
		ag = ag + 4
		goto cB
	}
	goto x
y:
	iQ = df - 4
	iR = iN - 8
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = dg | int32(uint32(iS)>>(uint(ai)%32))
	iT = iR
	di = iS << (uint(ah) % 32)
	dj = iQ
	iU = l5 - 2
	goto z
B:
	al = Q
	am = Q
	an = l7
	i7 = l5 & -2
	dm = i6
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(am)))
	i9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ja = i8 - i9
	*(*int32)(unsafe.Add(a, uint32(al))) = ja - dm
	dn = 4
	jb = *(*int32)(unsafe.Add(a, uint32(am+dn)))
	jc = *(*int32)(unsafe.Add(a, uint32(an+dn)))
	jd = jb - jc
	je = base.B2i32(uint32(i8) < uint32(i9)) | base.B2i32(uint32(ja) < uint32(dm))
	*(*int32)(unsafe.Add(a, uint32(al+dn))) = jd - je
	do = base.B2i32(uint32(jb) < uint32(jc)) | base.B2i32(uint32(jd) < uint32(je))
	dp = 8
	jf = al + dp
	jg = an + dp
	jh = am + dp
	ji = i7 - 2
	if ji != 0 {
		al = jf
		am = jh
		an = jg
		i7 = ji
		dm = do
		goto cC
	}
	if l5&1 == 0 {
		jp = do
		goto D
	}
	jj = jf
	jk = jh
	jl = jg
	dq = do
	goto C
E:
	ao = i5 + l5<<2 + l0 + 4
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = jt - 1
	if jt == 0 {
		ao = ao + 4
		goto cD
	}
	goto F
G:
	ap = l3 + 4
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = jw - 1
	if jw == 0 {
		ap = ap + 4
		goto cE
	}
	goto H
I:
	jE = dr - 4
	jF = jB - 8
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = ds | int32(uint32(jG)>>(uint(R)%32))
	jH = jF
	du = jG << (uint(aq) % 32)
	dv = jE
	jI = g - 2
	goto J
L:
	at = l3
	au = l3
	av = l7
	jU = g & -2
	dy = jT
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(au)))
	jW = *(*int32)(unsafe.Add(a, uint32(av)))
	jX = jV - jW
	*(*int32)(unsafe.Add(a, uint32(at))) = jX - dy
	dz = 4
	jY = *(*int32)(unsafe.Add(a, uint32(au+dz)))
	jZ = *(*int32)(unsafe.Add(a, uint32(av+dz)))
	j0 = jY - jZ
	j1 = base.B2i32(uint32(jV) < uint32(jW)) | base.B2i32(uint32(jX) < uint32(dy))
	*(*int32)(unsafe.Add(a, uint32(at+dz))) = j0 - j1
	dA = base.B2i32(uint32(jY) < uint32(jZ)) | base.B2i32(uint32(j0) < uint32(j1))
	dB = 8
	j2 = at + dB
	j3 = av + dB
	j4 = au + dB
	j5 = jU - 2
	if j5 != 0 {
		at = j2
		au = j4
		av = j3
		jU = j5
		dy = dA
		goto cF
	}
	if g&1 == 0 {
		kc = dA
		goto N
	}
	j6 = j2
	j7 = j4
	j8 = j3
	dC = dA
	goto M
O:
	aw = kd
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = kh - 1
	if kh == 0 {
		aw = aw + 4
		goto cG
	}
	goto P
Q:
	km = dD - 4
	kn = kj - 8
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = dE | int32(uint32(ko)>>(uint(ay)%32))
	kp = kn
	dG = ko << (uint(ax) % 32)
	dH = km
	kq = l5 - 2
	goto R
T:
	aB = l1
	aC = l1
	aD = l7
	kC = l5 & -2
	dK = kB
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aC)))
	kE = *(*int32)(unsafe.Add(a, uint32(aD)))
	kF = kD - kE
	*(*int32)(unsafe.Add(a, uint32(aB))) = kF - dK
	dL = 4
	kG = *(*int32)(unsafe.Add(a, uint32(aC+dL)))
	kH = *(*int32)(unsafe.Add(a, uint32(aD+dL)))
	kI = kG - kH
	kJ = base.B2i32(uint32(kD) < uint32(kE)) | base.B2i32(uint32(kF) < uint32(dK))
	*(*int32)(unsafe.Add(a, uint32(aB+dL))) = kI - kJ
	dM = base.B2i32(uint32(kG) < uint32(kH)) | base.B2i32(uint32(kI) < uint32(kJ))
	dN = 8
	kK = aB + dN
	kL = aD + dN
	kM = aC + dN
	kN = kC - 2
	if kN != 0 {
		aB = kK
		aC = kM
		aD = kL
		kC = kN
		dK = dM
		goto cH
	}
	if l5&1 == 0 {
		kU = dM
		goto V
	}
	kO = kK
	kP = kM
	kQ = kL
	dO = dM
	goto U
W:
	aE = dP + 4
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = kX - 1
	if kX == 0 {
		aE = aE + 4
		goto cI
	}
	goto X
Y:
	aF = l4*12 + l0 + 4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = k0 - 1
	if k0 == 0 {
		aF = aF + 4
		goto cJ
	}
	goto Z
aa:
	k5 = dQ - 4
	k6 = k2 - 8
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = dR | int32(uint32(k7)>>(uint(S)%32))
	k8 = k6
	dT = k7 << (uint(aG) % 32)
	dU = k5
	k9 = g - 2
	goto ab
ad:
	aJ = q
	aK = q
	aL = l7
	ll = g & -2
	dX = lk
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aK)))
	ln = *(*int32)(unsafe.Add(a, uint32(aL)))
	lo = lm - ln
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lo - dX
	dY = 4
	lp = *(*int32)(unsafe.Add(a, uint32(aK+dY)))
	lq = *(*int32)(unsafe.Add(a, uint32(aL+dY)))
	lr = lp - lq
	ls = base.B2i32(uint32(lm) < uint32(ln)) | base.B2i32(uint32(lo) < uint32(dX))
	*(*int32)(unsafe.Add(a, uint32(aJ+dY))) = lr - ls
	dZ = base.B2i32(uint32(lp) < uint32(lq)) | base.B2i32(uint32(lr) < uint32(ls))
	d0 = 8
	lt = aJ + d0
	lu = aL + d0
	lv = aK + d0
	lw = ll - 2
	if lw != 0 {
		aJ = lt
		aK = lv
		aL = lu
		ll = lw
		dX = dZ
		goto cK
	}
	if g&1 == 0 {
		lD = dZ
		goto af
	}
	lx = lt
	ly = lv
	lz = lu
	d1 = dZ
	goto ae
ah:
	lO = d2 - 4
	lP = lL - 8
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = d3 | int32(uint32(lQ)>>(uint(aO)%32))
	lR = lP
	d5 = lQ << (uint(aN) % 32)
	d6 = lO
	lS = f - 2
	goto ai
ak:
	aR = A
	aS = A
	aT = l7
	mf = f & -2
	d9 = me
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aS)))
	mh = *(*int32)(unsafe.Add(a, uint32(aT)))
	mi = mg - mh
	*(*int32)(unsafe.Add(a, uint32(aR))) = mi - d9
	ea = 4
	mj = *(*int32)(unsafe.Add(a, uint32(aS+ea)))
	mk = *(*int32)(unsafe.Add(a, uint32(aT+ea)))
	ml = mj - mk
	mm = base.B2i32(uint32(mg) < uint32(mh)) | base.B2i32(uint32(mi) < uint32(d9))
	*(*int32)(unsafe.Add(a, uint32(aR+ea))) = ml - mm
	eb = base.B2i32(uint32(mj) < uint32(mk)) | base.B2i32(uint32(ml) < uint32(mm))
	ec = 8
	mn = aR + ec
	mo = aT + ec
	mp = aS + ec
	mq = mf - 2
	if mq != 0 {
		aR = mn
		aS = mp
		aT = mo
		mf = mq
		d9 = eb
		goto cL
	}
	if f&1 == 0 {
		mx = eb
		goto am
	}
	mr = mn
	ms = mp
	mt = mo
	ed = eb
	goto al
an:
	aV = i + 4
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = mA - 1
	if mA == 0 {
		aV = aV + 4
		goto cM
	}
	goto ao
ap:
	mG = ef - 4
	mH = mD - 8
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = eg | int32(uint32(mI)>>(uint(B)%32))
	mJ = mH
	ei = mI << (uint(aW) % 32)
	ej = mG
	mK = h - 2
	goto aq
as:
	aZ = i
	a0 = i
	a1 = l7
	mW = h & -2
	em = mV
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = *(*int32)(unsafe.Add(a, uint32(a0)))
	mY = *(*int32)(unsafe.Add(a, uint32(a1)))
	mZ = mX - mY
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mZ - em
	en = 4
	m0 = *(*int32)(unsafe.Add(a, uint32(a0+en)))
	m1 = *(*int32)(unsafe.Add(a, uint32(a1+en)))
	m2 = m0 - m1
	m3 = base.B2i32(uint32(mX) < uint32(mY)) | base.B2i32(uint32(mZ) < uint32(em))
	*(*int32)(unsafe.Add(a, uint32(aZ+en))) = m2 - m3
	eo = base.B2i32(uint32(m0) < uint32(m1)) | base.B2i32(uint32(m2) < uint32(m3))
	ep = 8
	m4 = aZ + ep
	m5 = a1 + ep
	m6 = a0 + ep
	m7 = mW - 2
	if m7 != 0 {
		aZ = m4
		a0 = m6
		a1 = m5
		mW = m7
		em = eo
		goto cN
	}
	if h&1 == 0 {
		ne = eo
		goto au
	}
	m8 = m4
	m9 = m6
	na = m5
	eq = eo
	goto at
av:
	a2 = nf
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = nj - 1
	if nj == 0 {
		a2 = a2 + 4
		goto cO
	}
	goto aw
ax:
	a3 = l7
	a4 = l1
	a5 = d
	nl = c & -2
	nm = nk
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = *(*int32)(unsafe.Add(a, uint32(a5)))
	A8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	er = nn + A8
	no = nm + er
	*(*int32)(unsafe.Add(a, uint32(a3))) = no
	es = 4
	np = *(*int32)(unsafe.Add(a, uint32(a5+es)))
	A9 = *(*int32)(unsafe.Add(a, uint32(a4+es)))
	et = np + A9
	nq = et + (base.B2i32(uint32(er) < uint32(nn)) | base.B2i32(uint32(no) < uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(a3+es))) = nq
	nr = base.B2i32(uint32(et) < uint32(np)) | base.B2i32(uint32(nq) < uint32(et))
	eu = 8
	ns = a3 + eu
	nt = a5 + eu
	nu = a4 + eu
	nv = nl - 2
	if nv != 0 {
		a3 = ns
		a4 = nu
		a5 = nt
		nl = nv
		nm = nr
		goto cP
	}
	if c&1 == 0 {
		goto az
	}
	nw = ns
	nx = nu
	ny = nt
	nz = nr
	goto ay
aA:
	a6 = d
	a7 = d
	a8 = l1
	nB = c & -2
	ev = nA
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(a7)))
	nD = *(*int32)(unsafe.Add(a, uint32(a8)))
	nE = nC - nD
	*(*int32)(unsafe.Add(a, uint32(a6))) = nE - ev
	ew = 4
	nF = *(*int32)(unsafe.Add(a, uint32(a7+ew)))
	nG = *(*int32)(unsafe.Add(a, uint32(a8+ew)))
	nH = nF - nG
	nI = base.B2i32(uint32(nC) < uint32(nD)) | base.B2i32(uint32(nE) < uint32(ev))
	*(*int32)(unsafe.Add(a, uint32(a6+ew))) = nH - nI
	nJ = base.B2i32(uint32(nF) < uint32(nG)) | base.B2i32(uint32(nH) < uint32(nI))
	ex = 8
	nK = a6 + ex
	nL = a8 + ex
	nM = a7 + ex
	nN = nB - 2
	if nN != 0 {
		a6 = nK
		a7 = nM
		a8 = nL
		nB = nN
		ev = nJ
		goto cQ
	}
	if c&1 == 0 {
		goto aC
	}
	nO = nK
	nP = nM
	nQ = nL
	nR = nJ
	goto aB
aD:
	nW = ey - 4
	nX = nT - 8
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = ez | int32(uint32(nY)>>(uint(ba)%32))
	nZ = nX
	eB = nY << (uint(a9) % 32)
	eC = nW
	n0 = f - 2
	goto aE
aG:
	be = bd
	bf = bd
	bg = l1
	od = f & -2
	eF = oc
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bf)))
	of = *(*int32)(unsafe.Add(a, uint32(bg)))
	og = oe - of
	*(*int32)(unsafe.Add(a, uint32(be))) = og - eF
	eG = 4
	oh = *(*int32)(unsafe.Add(a, uint32(bf+eG)))
	oi = *(*int32)(unsafe.Add(a, uint32(bg+eG)))
	oj = oh - oi
	ok = base.B2i32(uint32(oe) < uint32(of)) | base.B2i32(uint32(og) < uint32(eF))
	*(*int32)(unsafe.Add(a, uint32(be+eG))) = oj - ok
	eH = base.B2i32(uint32(oh) < uint32(oi)) | base.B2i32(uint32(oj) < uint32(ok))
	eI = 8
	ol = be + eI
	om = bg + eI
	on = bf + eI
	oo = od - 2
	if oo != 0 {
		be = ol
		bf = on
		bg = om
		od = oo
		eF = eH
		goto cR
	}
	if f&1 == 0 {
		ov = eH
		goto aI
	}
	op = ol
	oq = on
	or = om
	eJ = eH
	goto aH
aJ:
	bh = l4<<5 + l0 + 4
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = oy - 1
	if oy == 0 {
		bh = bh + 4
		goto cS
	}
	goto aK
aL:
	oD = eL - 4
	oE = oA - 8
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = eM | int32(uint32(oF)>>(uint(T)%32))
	oG = oE
	eO = oF << (uint(bi) % 32)
	eP = oD
	oH = h - 2
	goto aM
aO:
	bl = r
	bm = r
	bn = l1
	oT = h & -2
	eS = oS
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bm)))
	oV = *(*int32)(unsafe.Add(a, uint32(bn)))
	oW = oU - oV
	*(*int32)(unsafe.Add(a, uint32(bl))) = oW - eS
	eT = 4
	oX = *(*int32)(unsafe.Add(a, uint32(bm+eT)))
	oY = *(*int32)(unsafe.Add(a, uint32(bn+eT)))
	oZ = oX - oY
	o0 = base.B2i32(uint32(oU) < uint32(oV)) | base.B2i32(uint32(oW) < uint32(eS))
	*(*int32)(unsafe.Add(a, uint32(bl+eT))) = oZ - o0
	eU = base.B2i32(uint32(oX) < uint32(oY)) | base.B2i32(uint32(oZ) < uint32(o0))
	eV = 8
	o1 = bl + eV
	o2 = bn + eV
	o3 = bm + eV
	o4 = oT - 2
	if o4 != 0 {
		bl = o1
		bm = o3
		bn = o2
		oT = o4
		eS = eU
		goto cT
	}
	if h&1 == 0 {
		pb = eU
		goto aQ
	}
	o5 = o1
	o6 = o3
	o7 = o2
	eW = eU
	goto aP
aR:
	bo = pc
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = pg - 1
	if pg == 0 {
		bo = bo + 4
		goto cU
	}
	goto aS
aT:
	bp = l1
	bq = l3
	br = e
	pi = c & -2
	eX = ph
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bq)))
	pk = *(*int32)(unsafe.Add(a, uint32(br)))
	pl = pj - pk
	*(*int32)(unsafe.Add(a, uint32(bp))) = pl - eX
	eY = 4
	pm = *(*int32)(unsafe.Add(a, uint32(bq+eY)))
	pn = *(*int32)(unsafe.Add(a, uint32(br+eY)))
	po = pm - pn
	pp = base.B2i32(uint32(pj) < uint32(pk)) | base.B2i32(uint32(pl) < uint32(eX))
	*(*int32)(unsafe.Add(a, uint32(bp+eY))) = po - pp
	pq = base.B2i32(uint32(pm) < uint32(pn)) | base.B2i32(uint32(po) < uint32(pp))
	eZ = 8
	pr = bp + eZ
	ps = br + eZ
	pt = bq + eZ
	pu = pi - 2
	if pu != 0 {
		bp = pr
		bq = pt
		br = ps
		pi = pu
		eX = pq
		goto cV
	}
	if c&1 == 0 {
		goto aV
	}
	pv = pr
	pw = pt
	px = ps
	py = pq
	goto aU
aW:
	bs = e
	bt = e
	bu = l3
	pA = c & -2
	pB = pz
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = *(*int32)(unsafe.Add(a, uint32(bu)))
	Bj = *(*int32)(unsafe.Add(a, uint32(bt)))
	e0 = pC + Bj
	pD = pB + e0
	*(*int32)(unsafe.Add(a, uint32(bs))) = pD
	e1 = 4
	pE = *(*int32)(unsafe.Add(a, uint32(bu+e1)))
	Bk = *(*int32)(unsafe.Add(a, uint32(bt+e1)))
	e2 = pE + Bk
	pF = e2 + (base.B2i32(uint32(e0) < uint32(pC)) | base.B2i32(uint32(pD) < uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bs+e1))) = pF
	pG = base.B2i32(uint32(e2) < uint32(pE)) | base.B2i32(uint32(pF) < uint32(e2))
	e3 = 8
	pH = bs + e3
	pI = bu + e3
	pJ = bt + e3
	pK = pA - 2
	if pK != 0 {
		bs = pH
		bt = pJ
		bu = pI
		pA = pK
		pB = pG
		goto cW
	}
	if c&1 == 0 {
		goto aY
	}
	pL = pH
	pM = pJ
	pN = pI
	pO = pG
	goto aX
aZ:
	bv = l
	bw = l
	bx = l0
	pR = f & -2
	e4 = pQ
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bw)))
	pT = *(*int32)(unsafe.Add(a, uint32(bx)))
	pU = pS - pT
	*(*int32)(unsafe.Add(a, uint32(bv))) = pU - e4
	e5 = 4
	pV = *(*int32)(unsafe.Add(a, uint32(bw+e5)))
	pW = *(*int32)(unsafe.Add(a, uint32(bx+e5)))
	pX = pV - pW
	pY = base.B2i32(uint32(pS) < uint32(pT)) | base.B2i32(uint32(pU) < uint32(e4))
	*(*int32)(unsafe.Add(a, uint32(bv+e5))) = pX - pY
	e6 = base.B2i32(uint32(pV) < uint32(pW)) | base.B2i32(uint32(pX) < uint32(pY))
	e7 = 8
	pZ = bv + e7
	p0 = bx + e7
	p1 = bw + e7
	p2 = pR - 2
	if p2 != 0 {
		bv = pZ
		bw = p1
		bx = p0
		pR = p2
		e4 = e6
		goto cX
	}
	if f&1 == 0 {
		p9 = e6
		goto a1
	}
	p3 = pZ
	p4 = p1
	p5 = p0
	e8 = e6
	goto a0
a3:
	qm = ql + 65536
	goto a4
a5:
	qs = 0
	if 2 <= c {
		goto cY
	}
	qH = qs
	qI = fe
cZ:
	*(*int32)(unsafe.Add(a, uint32(d+c<<2-4))) = (int32(uint32(qI)>>(uint(U)%32)) - qH) * bA
	goto n
cY:
	qt = int32(uint32(s) >> 16)
	qu = s & 65535
	ff = d + 4
	fg = qs
	fh = d
	qv = fe
	qw = c - 1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ff)))
	qx = int32(int64(int32(uint32(qv)>>(uint(U)%32))) | int64(fi<<(uint(32-U)%32)))
	fj = (qx - fg) * bA
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj
	fk = 16
	qy = int32(uint32(fj) >> (uint(fk) % 32))
	qz = qy * qu
	qA = fj & 65535
	qB = qz + qA*qt + int32(uint32(qu*qA)>>(uint(fk)%32))
	qC = qt * qy
	if uint32(qB) < uint32(qz) {
		goto c1
	}
	qD = qC
c2:
	qE = int32(uint32(qB)>>(uint(fk)%32)) + base.B2i32(uint32(qx) < uint32(fg)) + qD
	qF = 4
	qG = qw - 1
	if qG != 0 {
		ff = ff + qF
		fg = qE
		fh = fh + qF
		qv = fi
		qw = qG
		goto c0
	}
	qH = qE
	qI = fi
	goto cZ
c1:
	qD = qC + 65536
	goto c2
a6:
	qK = d + 4
	qL = int32(uint32(s) >> 16)
	qM = s & 65535
	qN = c - 1
	fl = qK
	fm = qJ
	qO = 0
	fn = qK
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = *(*int32)(unsafe.Add(a, uint32(fl)))
	fo = 16
	qQ = int32(uint32(fm) >> (uint(fo) % 32))
	qR = qQ * qM
	qS = fm & 65535
	qT = qR + qS*qL + int32(uint32(qM*qS)>>(uint(fo)%32))
	qU = qL * qQ
	if uint32(qT) < uint32(qR) {
		goto c4
	}
	qV = qU
c5:
	qW = qO + int32(uint32(qT)>>(uint(fo)%32)) + qV
	qX = (qP - qW) * bA
	*(*int32)(unsafe.Add(a, uint32(fn))) = qX
	qY = 4
	qZ = qN - 1
	if qZ != 0 {
		qN = qZ
		fl = fl + qY
		fm = qX
		qO = base.B2i32(uint32(qP) < uint32(qW))
		fn = fn + qY
		goto c3
	}
	goto n
c4:
	qV = qU + 65536
	goto c5
a7:
	*(*int32)(unsafe.Add(a, uint32(aU))) = q0 | -1073741824
	goto a8
ba:
	rd = rc + 65536
	goto bb
bc:
	rh = 257
	ft = l1
	fu = l1
	ri = c
	fv = rg
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(fu)))
	bD = 16
	bE = int32(uint32(rj)>>(uint(bD)%32)) * rh
	rk = 65535
	fw = rj & rk * rh
	fx = bE + fw + int32(uint32(fw)>>(uint(bD)%32))
	rl = fx<<(uint(bD)%32) | fw&rk
	rm = fv - rl
	*(*int32)(unsafe.Add(a, uint32(ft))) = rm
	if uint32(fx) < uint32(bE) {
		goto c7
	}
	rn = bE
c8:
	ro = 4
	rp = ri - 1
	if rp != 0 {
		ft = ft + ro
		fu = fu + ro
		ri = rp
		fv = rm - (int32(uint32(fx)>>(uint(bD)%32)) + rn) - base.B2i32(uint32(fv) < uint32(rl))
		goto c6
	}
	goto bd
c7:
	rn = bE + 65536
	goto c8
be:
	rt = fz - 4
	ru = rr - 8
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = fA | int32(uint32(rv)>>(uint(fy)%32))
	rw = ru
	fC = rv << (uint(bF) % 32)
	fD = rt
	rx = c - 2
	goto bf
bh:
	bI = e
	bJ = e
	bK = l3
	rJ = c & -2
	fG = rI
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(bK)))
	rM = rK - rL
	*(*int32)(unsafe.Add(a, uint32(bI))) = rM - fG
	fH = 4
	rN = *(*int32)(unsafe.Add(a, uint32(bJ+fH)))
	rO = *(*int32)(unsafe.Add(a, uint32(bK+fH)))
	rP = rN - rO
	rQ = base.B2i32(uint32(rK) < uint32(rL)) | base.B2i32(uint32(rM) < uint32(fG))
	*(*int32)(unsafe.Add(a, uint32(bI+fH))) = rP - rQ
	rR = base.B2i32(uint32(rN) < uint32(rO)) | base.B2i32(uint32(rP) < uint32(rQ))
	fI = 8
	rS = bI + fI
	rT = bK + fI
	rU = bJ + fI
	rV = rJ - 2
	if rV != 0 {
		bI = rS
		bJ = rU
		bK = rT
		rJ = rV
		fG = rR
		goto c9
	}
	if c&1 == 0 {
		goto bj
	}
	rW = rS
	rX = rU
	rY = rT
	rZ = rR
	goto bi
bl:
	sc = sb + 65536
	goto bm
bn:
	si = fO - 4
	sj = sg - 8
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = fP | int32(uint32(sk)>>(uint(fN)%32))
	sl = sj
	fR = sk << (uint(bN) % 32)
	fS = si
	sm = c - 2
	goto bo
bq:
	bQ = l7
	bR = l7
	bS = l3
	sy = c & -2
	fV = sx
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(bR)))
	sA = *(*int32)(unsafe.Add(a, uint32(bS)))
	sB = sz - sA
	*(*int32)(unsafe.Add(a, uint32(bQ))) = sB - fV
	fW = 4
	sC = *(*int32)(unsafe.Add(a, uint32(bR+fW)))
	sD = *(*int32)(unsafe.Add(a, uint32(bS+fW)))
	sE = sC - sD
	sF = base.B2i32(uint32(sz) < uint32(sA)) | base.B2i32(uint32(sB) < uint32(fV))
	*(*int32)(unsafe.Add(a, uint32(bQ+fW))) = sE - sF
	sG = base.B2i32(uint32(sC) < uint32(sD)) | base.B2i32(uint32(sE) < uint32(sF))
	fX = 8
	sH = bQ + fX
	sI = bS + fX
	sJ = bR + fX
	sK = sy - 2
	if sK != 0 {
		bQ = sH
		bR = sJ
		bS = sI
		sy = sK
		fV = sG
		goto da
	}
	if c&1 == 0 {
		goto bs
	}
	sL = sH
	sM = sJ
	sN = sI
	sO = sG
	goto br
bt:
	sV = l7 + 4
	fY = 0
	sW = 42525
	sX = c - 1
	fZ = sV
	f0 = sU
	sY = fY
	f1 = sV
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f2 = 16
	s0 = int32(uint32(f0) >> (uint(f2) % 32))
	s1 = s0 * sW
	s2 = f0 & 65535
	s3 = s1 + s2*fY + int32(uint32(sW*s2)>>(uint(f2)%32))
	s4 = fY * s0
	if uint32(s3) < uint32(s1) {
		goto dc
	}
	s5 = s4
dd:
	s6 = sY + int32(uint32(s3)>>(uint(f2)%32)) + s5
	s7 = (sZ - s6) * sT
	*(*int32)(unsafe.Add(a, uint32(f1))) = s7
	s8 = 4
	s9 = sX - 1
	if s9 != 0 {
		sX = s9
		fZ = fZ + s8
		f0 = s7
		sY = base.B2i32(uint32(sZ) < uint32(s6))
		f1 = f1 + s8
		goto db
	}
	goto bu
dc:
	s5 = s4 + 65536
	goto dd
bw:
	tm = tl + 65536
	goto bx
by:
	ts = 0
	if 2 <= c {
		goto de
	}
	tH = ts
	tI = f7
df:
	*(*int32)(unsafe.Add(a, uint32(e+c<<2-4))) = (int32(uint32(tI)>>(uint(V)%32)) - tH) * bV
	goto q
de:
	tt = int32(uint32(t) >> 16)
	tu = t & 65535
	f8 = e + 4
	f9 = ts
	ga = e
	tv = f7
	tw = c - 1
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(f8)))
	tx = int32(int64(int32(uint32(tv)>>(uint(V)%32))) | int64(gb<<(uint(32-V)%32)))
	gc = (tx - f9) * bV
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc
	gd = 16
	ty = int32(uint32(gc) >> (uint(gd) % 32))
	tz = ty * tu
	tA = gc & 65535
	tB = tz + tA*tt + int32(uint32(tu*tA)>>(uint(gd)%32))
	tC = tt * ty
	if uint32(tB) < uint32(tz) {
		goto dh
	}
	tD = tC
di:
	tE = int32(uint32(tB)>>(uint(gd)%32)) + base.B2i32(uint32(tx) < uint32(f9)) + tD
	tF = 4
	tG = tw - 1
	if tG != 0 {
		f8 = f8 + tF
		f9 = tE
		ga = ga + tF
		tv = gb
		tw = tG
		goto dg
	}
	tH = tE
	tI = gb
	goto df
dh:
	tD = tC + 65536
	goto di
bz:
	tK = e + 4
	tL = int32(uint32(t) >> 16)
	tM = t & 65535
	tN = c - 1
	ge = tK
	gf = tJ
	tO = 0
	gg = tK
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = *(*int32)(unsafe.Add(a, uint32(ge)))
	gh = 16
	tQ = int32(uint32(gf) >> (uint(gh) % 32))
	tR = tQ * tM
	tS = gf & 65535
	tT = tR + tS*tL + int32(uint32(tM*tS)>>(uint(gh)%32))
	tU = tL * tQ
	if uint32(tT) < uint32(tR) {
		goto dk
	}
	tV = tU
dl:
	tW = tO + int32(uint32(tT)>>(uint(gh)%32)) + tV
	tX = (tP - tW) * bV
	*(*int32)(unsafe.Add(a, uint32(gg))) = tX
	tY = 4
	tZ = tN - 1
	if tZ != 0 {
		tN = tZ
		ge = ge + tY
		gf = tX
		tO = base.B2i32(uint32(tP) < uint32(tW))
		gg = gg + tY
		goto dj
	}
	goto q
dk:
	tV = tU + 65536
	goto dl
bA:
	bW = l2
	bX = l2
	bY = e
	t1 = c & -2
	gi = t0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	t3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	t4 = t2 - t3
	*(*int32)(unsafe.Add(a, uint32(bW))) = t4 - gi
	gj = 4
	t5 = *(*int32)(unsafe.Add(a, uint32(bX+gj)))
	t6 = *(*int32)(unsafe.Add(a, uint32(bY+gj)))
	t7 = t5 - t6
	t8 = base.B2i32(uint32(t2) < uint32(t3)) | base.B2i32(uint32(t4) < uint32(gi))
	*(*int32)(unsafe.Add(a, uint32(bW+gj))) = t7 - t8
	t9 = base.B2i32(uint32(t5) < uint32(t6)) | base.B2i32(uint32(t7) < uint32(t8))
	gk = 8
	ua = bW + gk
	ub = bY + gk
	uc = bX + gk
	ud = t1 - 2
	if ud != 0 {
		bW = ua
		bX = uc
		bY = ub
		t1 = ud
		gi = t9
		goto dm
	}
	if c&1 == 0 {
		goto bC
	}
	ue = ua
	uf = uc
	ug = ub
	uh = t9
	goto bB
bD:
	bZ = d
	b0 = e
	b1 = d
	uj = c & -2
	gl = ui
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = *(*int32)(unsafe.Add(a, uint32(b0)))
	ul = *(*int32)(unsafe.Add(a, uint32(b1)))
	um = uk - ul
	*(*int32)(unsafe.Add(a, uint32(bZ))) = um - gl
	gm = 4
	un = *(*int32)(unsafe.Add(a, uint32(b0+gm)))
	uo = *(*int32)(unsafe.Add(a, uint32(b1+gm)))
	up = un - uo
	uq = base.B2i32(uint32(uk) < uint32(ul)) | base.B2i32(uint32(um) < uint32(gl))
	*(*int32)(unsafe.Add(a, uint32(bZ+gm))) = up - uq
	ur = base.B2i32(uint32(un) < uint32(uo)) | base.B2i32(uint32(up) < uint32(uq))
	gn = 8
	us = bZ + gn
	ut = b1 + gn
	uu = b0 + gn
	uv = uj - 2
	if uv != 0 {
		bZ = us
		b0 = uu
		b1 = ut
		uj = uv
		gl = ur
		goto dn
	}
	if c&1 == 0 {
		goto bF
	}
	uw = us
	ux = uu
	uy = ut
	uz = ur
	goto bE
bG:
	gq = d
	uB = d
	uC = uA
	uD = gp
	uE = b2
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uF = 4
	gr = uB + uF
	uG = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = uD + uG<<(uint(W)%32)
	uH = 1
	uI = uE - uH
	uJ = gq + uF
	uK = int32(uint32(uG) >> (uint(u) % 32))
	uL = uC - uH
	if uL != 0 {
		gq = uJ
		uB = gr
		uC = uL
		uD = uK
		uE = uI
		goto do
	}
	gs = uJ
	uM = gr
	gt = uK
	uN = uI
	goto bH
bJ:
	b3 = e
	b4 = e
	b5 = d
	u1 = c & -2
	gx = u0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	u3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	u4 = u2 - u3
	*(*int32)(unsafe.Add(a, uint32(b3))) = u4 - gx
	gy = 4
	u5 = *(*int32)(unsafe.Add(a, uint32(b4+gy)))
	u6 = *(*int32)(unsafe.Add(a, uint32(b5+gy)))
	u7 = u5 - u6
	u8 = base.B2i32(uint32(u2) < uint32(u3)) | base.B2i32(uint32(u4) < uint32(gx))
	*(*int32)(unsafe.Add(a, uint32(b3+gy))) = u7 - u8
	u9 = base.B2i32(uint32(u5) < uint32(u6)) | base.B2i32(uint32(u7) < uint32(u8))
	gz = 8
	va = b3 + gz
	vb = b5 + gz
	vc = b4 + gz
	vd = u1 - 2
	if vd != 0 {
		b3 = va
		b4 = vc
		b5 = vb
		u1 = vd
		gx = u9
		goto dp
	}
	if c&1 == 0 {
		goto bL
	}
	ve = va
	vf = vc
	vg = vb
	vh = u9
	goto bK
bM:
	b6 = l1
	b7 = l1
	b8 = l7
	vj = c & -2
	vk = vi
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b8)))
	BE = *(*int32)(unsafe.Add(a, uint32(b7)))
	gA = vl + BE
	vm = vk + gA
	*(*int32)(unsafe.Add(a, uint32(b6))) = vm
	gB = 4
	vn = *(*int32)(unsafe.Add(a, uint32(b8+gB)))
	BF = *(*int32)(unsafe.Add(a, uint32(b7+gB)))
	gC = vn + BF
	vo = gC + (base.B2i32(uint32(gA) < uint32(vl)) | base.B2i32(uint32(vm) < uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(b6+gB))) = vo
	vp = base.B2i32(uint32(gC) < uint32(vn)) | base.B2i32(uint32(vo) < uint32(gC))
	gD = 8
	vq = b6 + gD
	vr = b8 + gD
	vs = b7 + gD
	vt = vj - 2
	if vt != 0 {
		b6 = vq
		b7 = vs
		b8 = vr
		vj = vt
		vk = vp
		goto dq
	}
	if c&1 == 0 {
		goto bO
	}
	vu = vq
	vv = vs
	vw = vr
	vx = vp
	goto bN
bP:
	gF = l1
	vz = l1
	vA = vy
	vB = gE
	vC = b9
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = 4
	gG = vz + vD
	vE = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = vB + vE<<(uint(X)%32)
	vF = 1
	vG = vC - vF
	vH = gF + vD
	vI = int32(uint32(vE) >> (uint(v) % 32))
	vJ = vA - vF
	if vJ != 0 {
		gF = vH
		vz = gG
		vA = vJ
		vB = vI
		vC = vG
		goto dr
	}
	gH = vH
	vK = gG
	gI = vI
	vL = vG
	goto bQ
bS:
	ca = l2
	cb = l2
	cc = l7
	vZ = c & -2
	gM = vY
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	v1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	v2 = v0 - v1
	*(*int32)(unsafe.Add(a, uint32(ca))) = v2 - gM
	gN = 4
	v3 = *(*int32)(unsafe.Add(a, uint32(cb+gN)))
	v4 = *(*int32)(unsafe.Add(a, uint32(cc+gN)))
	v5 = v3 - v4
	v6 = base.B2i32(uint32(v0) < uint32(v1)) | base.B2i32(uint32(v2) < uint32(gM))
	*(*int32)(unsafe.Add(a, uint32(ca+gN))) = v5 - v6
	v7 = base.B2i32(uint32(v3) < uint32(v4)) | base.B2i32(uint32(v5) < uint32(v6))
	gO = 8
	v8 = ca + gO
	v9 = cc + gO
	wa = cb + gO
	wb = vZ - 2
	if wb != 0 {
		ca = v8
		cb = wa
		cc = v9
		vZ = wb
		gM = v7
		goto ds
	}
	if c&1 == 0 {
		goto bU
	}
	wc = v8
	wd = wa
	we = v9
	wf = v7
	goto bT
bV:
	cd = l7
	ce = l7
	cf = l1
	wh = c & -2
	gP = wg
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = *(*int32)(unsafe.Add(a, uint32(ce)))
	wj = *(*int32)(unsafe.Add(a, uint32(cf)))
	wk = wi - wj
	*(*int32)(unsafe.Add(a, uint32(cd))) = wk - gP
	gQ = 4
	wl = *(*int32)(unsafe.Add(a, uint32(ce+gQ)))
	wm = *(*int32)(unsafe.Add(a, uint32(cf+gQ)))
	wn = wl - wm
	wo = base.B2i32(uint32(wi) < uint32(wj)) | base.B2i32(uint32(wk) < uint32(gP))
	*(*int32)(unsafe.Add(a, uint32(cd+gQ))) = wn - wo
	wp = base.B2i32(uint32(wl) < uint32(wm)) | base.B2i32(uint32(wn) < uint32(wo))
	gR = 8
	wq = cd + gR
	wr = cf + gR
	ws = ce + gR
	wt = wh - 2
	if wt != 0 {
		cd = wq
		ce = ws
		cf = wr
		wh = wt
		gP = wp
		goto dt
	}
	if c&1 == 0 {
		goto bX
	}
	wu = wq
	wv = ws
	ww = wr
	wx = wp
	goto bW
bY:
	ci = ch
	cj = ch
	ck = l1
	wz = l4 & -2
	wA = wy
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wB = *(*int32)(unsafe.Add(a, uint32(ck)))
	BN = *(*int32)(unsafe.Add(a, uint32(cj)))
	gS = wB + BN
	wC = wA + gS
	*(*int32)(unsafe.Add(a, uint32(ci))) = wC
	gT = 4
	wD = *(*int32)(unsafe.Add(a, uint32(ck+gT)))
	BO = *(*int32)(unsafe.Add(a, uint32(cj+gT)))
	gU = wD + BO
	wE = gU + (base.B2i32(uint32(gS) < uint32(wB)) | base.B2i32(uint32(wC) < uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ci+gT))) = wE
	gV = base.B2i32(uint32(gU) < uint32(wD)) | base.B2i32(uint32(wE) < uint32(gU))
	gW = 8
	wF = ci + gW
	wG = ck + gW
	wH = cj + gW
	wI = wz - 2
	if wI != 0 {
		ci = wF
		cj = wH
		ck = wG
		wz = wI
		wA = gV
		goto du
	}
	if l4&1 == 0 {
		wP = gV
		goto b0
	}
	wJ = wF
	wK = wH
	wL = wG
	wM = gV
	goto bZ
b1:
	wS = 1
	if l4 <= wS {
		goto dv
	}
	wT = l4
dw:
	wU = 4
	gY = l4<<3 + l0 + wU
	gZ = l4<<2 + l1 + wU
	cl = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wT-1 == cl {
		goto dy
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	wV = 1
	wW = BQ + wV
	*(*int32)(unsafe.Add(a, uint32(gY))) = wW
	wX = 4
	wY = gY + wX
	wZ = gZ + wX
	Y = cl + wV
	if wW == 0 {
		gY = wY
		gZ = wZ
		cl = Y
		goto dx
	}
	if i == cg {
		w = o
		goto c
	}
	w0 = cl + 2
	if l4 <= w0 {
		w = o
		goto c
	}
	w1 = l4 ^ 2
	if (w1-Y+1)&3 != 0 {
		goto dz
	}
	g3 = w0
dA:
	if uint32(l4-Y-2) < 3 {
		w = o
		goto c
	}
	w5 = 2
	w6 = g3 << (uint(w5) % 32)
	G = l0 + (w6 + l4<<3)
	H = l1 + (w6 + l4<<(uint(w5)%32))
	w7 = l4 - g3
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = BS
	g4 = 4
	BT = *(*int32)(unsafe.Add(a, uint32(H+g4)))
	*(*int32)(unsafe.Add(a, uint32(G+g4))) = BT
	w8 = 8
	BU = *(*int32)(unsafe.Add(a, uint32(H+w8)))
	*(*int32)(unsafe.Add(a, uint32(G+w8))) = BU
	w9 = 12
	BV = *(*int32)(unsafe.Add(a, uint32(H+w9)))
	*(*int32)(unsafe.Add(a, uint32(G+w9))) = BV
	xa = 16
	xb = w7 - g4
	if xb != 0 {
		G = G + xa
		H = H + xa
		w7 = xb
		goto dB
	}
	w = o
	goto c
dv:
	wT = wS
	goto dw
dy:
	w = 1
	goto c
dz:
	w2 = 0
	w3 = w2
	g0 = wY
	g1 = wZ
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BR = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = BR
	w4 = 4
	g2 = w3 - 1
	if w2-(w1-(Y-1))&3 != g2 {
		w3 = g2
		g0 = g0 + w4
		g1 = g1 + w4
		goto dC
	}
	g3 = Y - g2 + 1
	goto dA
b2:
	xf = 0
	cm = xf
	g5 = xf
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = cm + cg
	g6 = 4
	co = cm + i
	BW = *(*int32)(unsafe.Add(a, uint32(co+g6)))
	*(*int32)(unsafe.Add(a, uint32(cn+g6))) = BW
	xg = 8
	BX = *(*int32)(unsafe.Add(a, uint32(co+xg)))
	*(*int32)(unsafe.Add(a, uint32(cn+xg))) = BX
	xh = 12
	BY = *(*int32)(unsafe.Add(a, uint32(co+xh)))
	*(*int32)(unsafe.Add(a, uint32(cn+xh))) = BY
	g7 = 16
	BZ = *(*int32)(unsafe.Add(a, uint32(co+g7)))
	*(*int32)(unsafe.Add(a, uint32(cn+g7))) = BZ
	xi = g5 + g6
	if xc&-4 != xi {
		cm = cm + g7
		g5 = xi
		goto dD
	}
	if xe == 0 {
		goto b5
	}
	xj = g5 + 5
	goto b3
b6:
	cq = l4<<3 + l1 + 4
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	xr = B1 + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = xr
	if xr == 0 {
		cq = cq + 4
		goto dE
	}
	goto b7
b8:
	cr = d
	cs = d
	ct = cp
	xt = l4 & -2
	xu = xs
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xv = *(*int32)(unsafe.Add(a, uint32(ct)))
	B3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ha = xv + B3
	xw = xu + ha
	*(*int32)(unsafe.Add(a, uint32(cr))) = xw
	hb = 4
	xx = *(*int32)(unsafe.Add(a, uint32(ct+hb)))
	B4 = *(*int32)(unsafe.Add(a, uint32(cs+hb)))
	hc = xx + B4
	xy = hc + (base.B2i32(uint32(ha) < uint32(xv)) | base.B2i32(uint32(xw) < uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(cr+hb))) = xy
	hd = base.B2i32(uint32(hc) < uint32(xx)) | base.B2i32(uint32(xy) < uint32(hc))
	he = 8
	xz = cr + he
	xA = ct + he
	xB = cs + he
	xC = xt - 2
	if xC != 0 {
		cr = xz
		cs = xB
		ct = xA
		xt = xC
		xu = hd
		goto dF
	}
	if l4&1 == 0 {
		xJ = hd
		goto ca
	}
	xD = xz
	xE = xB
	xF = xA
	xG = hd
	goto b9
cb:
	xM = 4
	cu = l4<<(uint(xM)%32) + l0 + xM
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	xN = B6 + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = xN
	if xN == 0 {
		cu = cu + 4
		goto dG
	}
	goto cc
cd:
	cw = cv
	cx = cv
	cy = l2
	xP = l4 & -2
	xQ = xO
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xR = *(*int32)(unsafe.Add(a, uint32(cy)))
	B7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	hh = xR + B7
	xS = xQ + hh
	*(*int32)(unsafe.Add(a, uint32(cw))) = xS
	hi = 4
	xT = *(*int32)(unsafe.Add(a, uint32(cy+hi)))
	B8 = *(*int32)(unsafe.Add(a, uint32(cx+hi)))
	hj = xT + B8
	xU = hj + (base.B2i32(uint32(hh) < uint32(xR)) | base.B2i32(uint32(xS) < uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(cw+hi))) = xU
	hk = base.B2i32(uint32(hj) < uint32(xT)) | base.B2i32(uint32(xU) < uint32(hj))
	hl = 8
	xV = cw + hl
	xW = cy + hl
	xX = cx + hl
	xY = xP - 2
	if xY != 0 {
		cw = xV
		cx = xX
		cy = xW
		xP = xY
		xQ = hk
		goto dH
	}
	if l4&1 == 0 {
		x5 = hk
		goto cf
	}
	xZ = xV
	x0 = xX
	x1 = xW
	x2 = hk
	goto ce
cg:
	hn = 1
	if l4 <= hn {
		goto dI
	}
	x9 = l4
dJ:
	ho = x + 4
	hp = l4<<2 + l2 + 4
	cz = 0
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x9-1 == cz {
		y = hn
		goto d
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(hp)))
	ya = 1
	yb = Cb + ya
	*(*int32)(unsafe.Add(a, uint32(ho))) = yb
	yc = 4
	yd = ho + yc
	ye = hp + yc
	Z = cz + ya
	if yb == 0 {
		ho = yd
		hp = ye
		cz = Z
		goto dK
	}
	cA = 0
	if x == l {
		y = cA
		goto d
	}
	yf = cz + 2
	if l4 <= yf {
		y = cA
		goto d
	}
	yg = l4 ^ 2
	if (yg-Z+1)&3 != 0 {
		goto dL
	}
	ht = yf
dM:
	if uint32(l4-Z-2) < 3 {
		y = cA
		goto d
	}
	yk = 2
	yl = ht << (uint(yk) % 32)
	I = l2 + (yl + l4<<(uint(yk)%32))
	J = l0 + (yl + hg)
	ym = l4 - ht
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Cd
	hu = 4
	Ce = *(*int32)(unsafe.Add(a, uint32(I+hu)))
	*(*int32)(unsafe.Add(a, uint32(J+hu))) = Ce
	yn = 8
	Cf = *(*int32)(unsafe.Add(a, uint32(I+yn)))
	*(*int32)(unsafe.Add(a, uint32(J+yn))) = Cf
	yo = 12
	Cg = *(*int32)(unsafe.Add(a, uint32(I+yo)))
	*(*int32)(unsafe.Add(a, uint32(J+yo))) = Cg
	yp = 16
	yq = ym - hu
	if yq != 0 {
		I = I + yp
		J = J + yp
		ym = yq
		goto dN
	}
	y = cA
	goto d
dI:
	x9 = hn
	goto dJ
dL:
	yh = 0
	yi = yh
	hq = yd
	hr = ye
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = Cc
	yj = 4
	hs = yi - 1
	if yh-(yg-(Z-1))&3 != hs {
		yi = hs
		hq = hq + yj
		hr = hr + yj
		goto dO
	}
	ht = Z - hs + 1
	goto dM
ch:
	yv = 0
	cB = yv
	hv = yv
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = x + cB
	hw = 4
	cD = cB + l
	Ch = *(*int32)(unsafe.Add(a, uint32(cD+hw)))
	*(*int32)(unsafe.Add(a, uint32(cC+hw))) = Ch
	yw = 8
	Ci = *(*int32)(unsafe.Add(a, uint32(cD+yw)))
	*(*int32)(unsafe.Add(a, uint32(cC+yw))) = Ci
	yx = 12
	Cj = *(*int32)(unsafe.Add(a, uint32(cD+yx)))
	*(*int32)(unsafe.Add(a, uint32(cC+yx))) = Cj
	hx = 16
	Ck = *(*int32)(unsafe.Add(a, uint32(cD+hx)))
	*(*int32)(unsafe.Add(a, uint32(cC+hx))) = Ck
	yy = hv + hw
	if ys&-4 != yy {
		cB = cB + hx
		hv = yy
		goto dP
	}
	if yu == 0 {
		goto ck
	}
	yz = hv + 5
	goto ci
cl:
	cF = l4<<3 + l2 + 4
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(cF)))
	yH = Cm + 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = yH
	if yH == 0 {
		cF = cF + 4
		goto dQ
	}
	goto cm
cn:
	cG = e
	cH = e
	cI = cE
	yJ = l4 & -2
	yK = yI
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = *(*int32)(unsafe.Add(a, uint32(cI)))
	Co = *(*int32)(unsafe.Add(a, uint32(cH)))
	hA = yL + Co
	yM = yK + hA
	*(*int32)(unsafe.Add(a, uint32(cG))) = yM
	hB = 4
	yN = *(*int32)(unsafe.Add(a, uint32(cI+hB)))
	Cp = *(*int32)(unsafe.Add(a, uint32(cH+hB)))
	hC = yN + Cp
	yO = hC + (base.B2i32(uint32(hA) < uint32(yL)) | base.B2i32(uint32(yM) < uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(cG+hB))) = yO
	hD = base.B2i32(uint32(hC) < uint32(yN)) | base.B2i32(uint32(yO) < uint32(hC))
	hE = 8
	yP = cG + hE
	yQ = cI + hE
	yR = cH + hE
	yS = yJ - 2
	if yS != 0 {
		cG = yP
		cH = yR
		cI = yQ
		yJ = yS
		yK = hD
		goto dR
	}
	if l4&1 == 0 {
		yZ = hD
		goto cp
	}
	yT = yP
	yU = yR
	yV = yQ
	yW = hD
	goto co
cq:
	cJ = hG + 4
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	y2 = Cr + 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y2
	if y2 == 0 {
		cJ = cJ + 4
		goto dS
	}
	goto cr
cs:
	cL = cK
	cM = cK
	cN = l7
	y4 = l4 & -2
	y5 = y3
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	Cs = *(*int32)(unsafe.Add(a, uint32(cM)))
	hH = y6 + Cs
	y7 = y5 + hH
	*(*int32)(unsafe.Add(a, uint32(cL))) = y7
	hI = 4
	y8 = *(*int32)(unsafe.Add(a, uint32(cN+hI)))
	Ct = *(*int32)(unsafe.Add(a, uint32(cM+hI)))
	hJ = y8 + Ct
	y9 = hJ + (base.B2i32(uint32(hH) < uint32(y6)) | base.B2i32(uint32(y7) < uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(cL+hI))) = y9
	hK = base.B2i32(uint32(hJ) < uint32(y8)) | base.B2i32(uint32(y9) < uint32(hJ))
	hL = 8
	za = cL + hL
	zb = cN + hL
	zc = cM + hL
	zd = y4 - 2
	if zd != 0 {
		cL = za
		cM = zc
		cN = zb
		y4 = zd
		y5 = hK
		goto dT
	}
	if l4&1 == 0 {
		zk = hK
		goto cu
	}
	ze = za
	zf = zc
	zg = zb
	zh = hK
	goto ct
b:
	P = l7 + f<<2
	An = *(*int32)(unsafe.Add(a, uint32(P)))
	Ao = An + n
	*(*int32)(unsafe.Add(a, uint32(P))) = Ao
	if uint32(Ao) < uint32(An) {
		goto dU
	}
dV:
	if l4 < l5 {
		goto dW
	}
	c4 = l0 + l4*44
	AL = 0
	if l5 != 1 {
		goto dX
	}
	AX = c4
	AY = c4
	AZ = P
	A0 = AL
dY:
	C1 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	C2 = *(*int32)(unsafe.Add(a, uint32(AY)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = C1 + C2 + A0
dZ:
	goto a
cv:
	if uint32(hN) < uint32(cO) {
		goto d0
	}
	hW = 0
	if base.B2i32(j == z)|base.B2i32(l4 < 2) != 0 {
		n = hW
		goto b
	}
	zE = l4 - 1
	zF = 3
	zG = zE & zF
	if uint32(zF) <= uint32(l4-2) {
		goto d1
	}
	zL = 1
d2:
	zM = 2
	zN = zL << (uint(zM) % 32)
	zO = zG
	h0 = l7 + (zN + l4<<(uint(zM)%32))
	h1 = l0 + (zN + aa)
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CH = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = CH
	zP = 4
	zQ = zO - 1
	if zQ != 0 {
		zO = zQ
		h0 = h0 + zP
		h1 = h1 + zP
		goto d3
	}
	n = hW
	goto b
d0:
	hO = 1
	if l4 <= hO {
		goto d4
	}
	zm = l4
d5:
	hP = j + 4
	hQ = l7 + zl + 4
	cP = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if zm-1 == cP {
		n = hO
		goto b
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(hQ)))
	zn = 1
	zo = Cx + zn
	*(*int32)(unsafe.Add(a, uint32(hP))) = zo
	zp = 4
	zq = hP + zp
	zr = hQ + zp
	ab = cP + zn
	if zo == 0 {
		hP = zq
		hQ = zr
		cP = ab
		goto d6
	}
	cQ = 0
	if j == z {
		n = cQ
		goto b
	}
	zs = cP + 2
	if l4 <= zs {
		n = cQ
		goto b
	}
	zt = l4 ^ 2
	if (zt-ab+1)&3 != 0 {
		goto d7
	}
	hU = zs
d8:
	if uint32(l4-ab-2) < 3 {
		n = cQ
		goto b
	}
	zx = 2
	zy = hU << (uint(zx) % 32)
	K = l7 + (zy + l4<<(uint(zx)%32))
	L = l0 + (zy + aa)
	zz = l4 - hU
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = Cz
	hV = 4
	CA = *(*int32)(unsafe.Add(a, uint32(K+hV)))
	*(*int32)(unsafe.Add(a, uint32(L+hV))) = CA
	zA = 8
	CB = *(*int32)(unsafe.Add(a, uint32(K+zA)))
	*(*int32)(unsafe.Add(a, uint32(L+zA))) = CB
	zB = 12
	CC = *(*int32)(unsafe.Add(a, uint32(K+zB)))
	*(*int32)(unsafe.Add(a, uint32(L+zB))) = CC
	zC = 16
	zD = zz - hV
	if zD != 0 {
		K = K + zC
		L = L + zC
		zz = zD
		goto d9
	}
	n = cQ
	goto b
d4:
	zm = hO
	goto d5
d7:
	zu = 0
	zv = zu
	hR = zq
	hS = zr
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = Cy
	zw = 4
	hT = zv - 1
	if zu-(zt-(ab-1))&3 != hT {
		zv = hT
		hR = hR + zw
		hS = hS + zw
		goto ea
	}
	hU = ab - hT + 1
	goto d8
d1:
	zH = 0
	hX = zH
	cR = zH
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = j + cR
	hY = 4
	cT = cR + z
	CD = *(*int32)(unsafe.Add(a, uint32(cT+hY)))
	*(*int32)(unsafe.Add(a, uint32(cS+hY))) = CD
	zI = 8
	CE = *(*int32)(unsafe.Add(a, uint32(cT+zI)))
	*(*int32)(unsafe.Add(a, uint32(cS+zI))) = CE
	zJ = 12
	CF = *(*int32)(unsafe.Add(a, uint32(cT+zJ)))
	*(*int32)(unsafe.Add(a, uint32(cS+zJ))) = CF
	hZ = 16
	CG = *(*int32)(unsafe.Add(a, uint32(cT+hZ)))
	*(*int32)(unsafe.Add(a, uint32(cS+hZ))) = CG
	zK = hX + hY
	if zE&-4 != zK {
		hX = zK
		cR = cR + hZ
		goto eb
	}
	if zG == 0 {
		n = hW
		goto b
	}
	zL = hX + 5
	goto d2
cw:
	zR = 1
	if l5 <= zR {
		goto ec
	}
	zS = l5
ed:
	h2 = j + 4
	h3 = l4<<2 + l7 + 4
	cU = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if zS-1 == cU {
		goto a
	}
	CI = *(*int32)(unsafe.Add(a, uint32(h3)))
	zT = 1
	zU = CI + zT
	*(*int32)(unsafe.Add(a, uint32(h2))) = zU
	zV = 4
	zW = h2 + zV
	zX = h3 + zV
	ac = cU + zT
	if zU == 0 {
		h2 = zW
		h3 = zX
		cU = ac
		goto ee
	}
	if j == z {
		goto a
	}
	zY = cU + 2
	if l5 <= zY {
		goto a
	}
	zZ = l5 ^ 2
	if (zZ-ac+1)&3 != 0 {
		goto ef
	}
	h7 = zY
eg:
	if uint32(l5-ac-2) < 3 {
		goto a
	}
	z3 = 2
	z4 = h7 << (uint(z3) % 32)
	N = l0 + (z4 + aa)
	O = l7 + (z4 + l4<<(uint(z3)%32))
	z5 = l5 - h7
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CK = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = CK
	h8 = 4
	CL = *(*int32)(unsafe.Add(a, uint32(O+h8)))
	*(*int32)(unsafe.Add(a, uint32(N+h8))) = CL
	z6 = 8
	CM = *(*int32)(unsafe.Add(a, uint32(O+z6)))
	*(*int32)(unsafe.Add(a, uint32(N+z6))) = CM
	z7 = 12
	CN = *(*int32)(unsafe.Add(a, uint32(O+z7)))
	*(*int32)(unsafe.Add(a, uint32(N+z7))) = CN
	z8 = 16
	z9 = z5 - h8
	if z9 != 0 {
		N = N + z8
		O = O + z8
		z5 = z9
		goto eh
	}
	goto a
ec:
	zS = zR
	goto ed
ef:
	z0 = 0
	z1 = z0
	h4 = zW
	h5 = zX
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = CJ
	z2 = 4
	h6 = z1 - 1
	if z0-(zZ-(ac-1))&3 != h6 {
		z1 = h6
		h4 = h4 + z2
		h5 = h5 + z2
		goto ei
	}
	h7 = ac - h6 + 1
	goto eg
cx:
	Ad = 0
	h9 = Ad
	cV = Ad
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = j + cV
	ia = 4
	cX = cV + z
	CO = *(*int32)(unsafe.Add(a, uint32(cX+ia)))
	*(*int32)(unsafe.Add(a, uint32(cW+ia))) = CO
	Ae = 8
	CP = *(*int32)(unsafe.Add(a, uint32(cX+Ae)))
	*(*int32)(unsafe.Add(a, uint32(cW+Ae))) = CP
	Af = 12
	CQ = *(*int32)(unsafe.Add(a, uint32(cX+Af)))
	*(*int32)(unsafe.Add(a, uint32(cW+Af))) = CQ
	ib = 16
	CR = *(*int32)(unsafe.Add(a, uint32(cX+ib)))
	*(*int32)(unsafe.Add(a, uint32(cW+ib))) = CR
	Ag = h9 + ia
	if Aa&-4 != Ag {
		h9 = Ag
		cV = cV + ib
		goto ej
	}
	if Ac == 0 {
		goto a
	}
	Ah = h9 + 5
	goto cy
dU:
	cY = l4<<3 + l7 + 4
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = *(*int32)(unsafe.Add(a, uint32(cY)))
	Ap = CT + 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Ap
	if Ap == 0 {
		cY = cY + 4
		goto ek
	}
	goto dV
dW:
	CU = *(*int32)(unsafe.Add(a, uint32(l7+p<<2)))
	cZ = l0 + l4*44
	Aq = 0
	if l4 != 1 {
		goto el
	}
	AB = cZ
	AC = cZ
	AD = P
	AE = Aq
em:
	AF = *(*int32)(unsafe.Add(a, uint32(AD)))
	CX = *(*int32)(unsafe.Add(a, uint32(AC)))
	ik = AF + CX
	AG = ik + AE
	*(*int32)(unsafe.Add(a, uint32(AB))) = AG
	AH = base.B2i32(uint32(ik) < uint32(AF)) | base.B2i32(uint32(AG) < uint32(ik))
en:
	il = l0 + l4*48
	AI = *(*int32)(unsafe.Add(a, uint32(il)))
	AJ = AI + (AH + CU)
	*(*int32)(unsafe.Add(a, uint32(il))) = AJ
	if uint32(AI) <= uint32(AJ) {
		goto a
	}
	c3 = il + 4
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CY = *(*int32)(unsafe.Add(a, uint32(c3)))
	AK = CY + 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = AK
	if AK == 0 {
		c3 = c3 + 4
		goto eo
	}
	goto a
el:
	c0 = cZ
	c1 = cZ
	c2 = P
	Ar = l4 & -2
	As = Aq
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	At = *(*int32)(unsafe.Add(a, uint32(c2)))
	CV = *(*int32)(unsafe.Add(a, uint32(c1)))
	ie = At + CV
	Au = As + ie
	*(*int32)(unsafe.Add(a, uint32(c0))) = Au
	ig = 4
	Av = *(*int32)(unsafe.Add(a, uint32(c2+ig)))
	CW = *(*int32)(unsafe.Add(a, uint32(c1+ig)))
	ih = Av + CW
	Aw = ih + (base.B2i32(uint32(ie) < uint32(At)) | base.B2i32(uint32(Au) < uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(c0+ig))) = Aw
	ii = base.B2i32(uint32(ih) < uint32(Av)) | base.B2i32(uint32(Aw) < uint32(ih))
	ij = 8
	Ax = c0 + ij
	Ay = c2 + ij
	Az = c1 + ij
	AA = Ar - 2
	if AA != 0 {
		c0 = Ax
		c1 = Az
		c2 = Ay
		Ar = AA
		As = ii
		goto ep
	}
	if l4&1 == 0 {
		AH = ii
		goto en
	}
	AB = Ax
	AC = Az
	AD = Ay
	AE = ii
	goto em
dX:
	c5 = c4
	c6 = c4
	c7 = P
	AM = l5 & -2
	AN = AL
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AO = *(*int32)(unsafe.Add(a, uint32(c7)))
	CZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	im = AO + CZ
	AP = AN + im
	*(*int32)(unsafe.Add(a, uint32(c5))) = AP
	in = 4
	AQ = *(*int32)(unsafe.Add(a, uint32(c7+in)))
	C0 = *(*int32)(unsafe.Add(a, uint32(c6+in)))
	io = AQ + C0
	AR = io + (base.B2i32(uint32(im) < uint32(AO)) | base.B2i32(uint32(AP) < uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(c5+in))) = AR
	AS = base.B2i32(uint32(io) < uint32(AQ)) | base.B2i32(uint32(AR) < uint32(io))
	ip = 8
	AT = c5 + ip
	AU = c7 + ip
	AV = c6 + ip
	AW = AM - 2
	if AW != 0 {
		c5 = AT
		c6 = AV
		c7 = AU
		AM = AW
		AN = AS
		goto eq
	}
	if l5&1 == 0 {
		goto dZ
	}
	AX = AT
	AY = AV
	AZ = AU
	A0 = AS
	goto dY
}
func Fn20117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, a4, cU, a5, a6 int32
	var a7, l, cV, cW, cX, a8, cY, cZ, c0, a9, c1, ba, c2, c3, bb, c4 int32
	var c5, d, c6, c7, j, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, bc, dl, dm, bd, dn, do, dp, be, dq, dr, bf, ds, dt, du int32
	var bg, dv, dw, dx, dy, o, dz, dA, dB, dC, dD, h, bh, g, dE, P int32
	var s, dF, bi, dG, dH, dI, dJ, dK, dL, bj, dM, Q, R, bk, S, T int32
	var U, B, bl, V, W, bm, dN, X, Y, bn, Z, aa, ab, C, bo, ac int32
	var ad, ae, dO, af, dP, dQ, dR, dS, dT, dU, bp, dV, ag, ah, bq, ai int32
	var aj, ak, D, br, al, am, dW, dX, bs, dY, bt, bu, dZ, d0, d1, d2 int32
	var t, d3, bv, d4, d5, d6, d7, d8, d9, an, bw, ea, bx, by, eb, ao int32
	var ec, E, ap, bz, aq, ar, as, F, bA, at, au, ed, ee, av, bB, ef int32
	var bC, bD, eg, aw, eh, G, ax, bE, ay, az, aA, H, bF, aB, aC, ei int32
	var ej, ek, el, bG, em, bH, bI, bJ, en, aD, eo, bK, I, ep, bL, eq int32
	var bM, bN, er, es, et, eu, J, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var bO, eE, K, eF, bP, eG, bQ, bR, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, e, eQ, eR, eS, eT, eU, eV, bS, aE, bT, eW, eX, bU, eY, eZ int32
	var e0, bV, bW, e1, e2, bX, e3, e4, e5, e6, e7, e8, p, e9, fa, bY int32
	var fb, fc, bZ, fd, fe, ff, fg, fh, fi, fj, fk, b0, fl, fm, b1, aF int32
	var b2, fn, fo, b3, fp, fq, fr, b4, b5, fs, ft, b6, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, b7, f, aG, fE, fF, aH, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, aI, fO, b8, fP, b9, ca, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, aJ, f1, f2, f3, aK, f4, f5, f6, f7, cb, f8 int32
	var i, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, cc, gA, cd, gB, q int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, aL, ce, gM, gN, gO, gP int32
	var aM, gQ, r, gR, gS, u, gT, cf, gU, cg, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, aN, ch, g5, g6, g7, ci, cj, g8, g9, ck, cl, cm int32
	var ha, hb, cn, v, hc, hd, he, hf, hg, w, aO, aP, hh, aQ, aR, co int32
	var aS, aT, aU, L, cp, aV, aW, hi, hj, hk, hl, N, hm, cq, hn, cr int32
	var cs, ho, hp, hq, hr, hs, ht, hu, hv, hw, ct, hx, k, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, cu, hM, hN, hO, hP int32
	var cv, hQ, cw, hR, hS, hT, hU, hV, aX, hW, hX, hY, cx, hZ, h0, h1 int32
	var h2, h3, aY, h4, h5, cy, h6, h7, cz, cA, h8, n, c, aZ, h9, ia int32
	var ib, ic, a0, id, ie, ig, ih, a1, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, cB, is, cC, cD, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, iH, cE, a2, cF, x, cG, cH, iI, O, cI, iJ, iK int32
	var iL int32
	var iM, y, z, a3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cX, da, dc, df, dh, dl, do, dq, dv, dA, dK, dR, dT, dW, dZ, d1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d8, ed, ei, ek, er, et, ev, ey, eC, eH, eJ, eM, eR, eW, eZ, e1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e7, fb, fe, fg, fj, fl, fn, fq, fs, fw, fz, fB, fN, fQ, fS, fU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fX, fZ, f2, f5, f9, gb, gd, gf, gh, gj, gl, gn, gq, gs, gu, gx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gC, gE, gG, gI, gK, gN, g1, g3, g6, g8, ha, hd, hh, hi, hk, ho
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hq, hu, hy, hA, hC, hE, hG, hI, hK, hN, hS, hX, h0, h6, ip, it
	_, _, _ = iv, ix, iA
	A = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < cJ {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cL == 3 {
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if cN == 9 {
		goto M
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cP == -3 {
		goto N
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if cR == 1 {
		goto O
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a4 = 1
	if uint32(cT-a4) <= uint32(a4) {
		goto P
	}
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if 0 < a5 {
		l = a5
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if 0 < a6 {
		l = a6
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if a7 <= 0 {
		goto R
	}
	l = a7
e:
	cV = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	m.StepsLeft = b - 1
	Fn17175(m, l0)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	m.StepsLeft = b
	return
K:
	cK = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cK)
	goto S
R:
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	if cW == 2 {
		goto n
	}
	cX = 57648164
	a8 = 0
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if cY == a8 {
		goto T
	}
U:
	c0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c0 == 0 {
		goto V
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c1 != 1 {
		ba = a8
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = cM
	goto e
M:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	l = cO
	goto e
N:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	l = cQ
	goto e
O:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	l = cS
	goto e
P:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if cU == 0 {
		l = 7
		goto e
	}
	goto Q
j:
	c4 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	c5 = m.G0
	d = c5 - 80
	m.G0 = d
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c6 {
		goto b
	}
	c7 = m.G0
	j = c7 - 32
	m.G0 = j
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch c8 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		o = A
	}
g:
	m.G0 = j + 32
	if o != 0 {
		goto Y
	}
Z:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dC {
		goto b
	}
	dD = m.G0
	h = dD - 112
	m.G0 = h
	bh = l1 + 16
	m.StepsLeft = b - 1
	g = Fn18580(m, h+100, bh)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	P = l1 + 28
	s = h + 24
	dF = 16
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(dF)
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(s))) = 55391088
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	m.StepsLeft = b - 1
	dI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, P, s)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dK = Fn18589(m, s)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dI == 0 {
		goto aa
	}
ab:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if bp == -1 {
		goto ac
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[39])))
	ag = dV
ad:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(ah == 0)|base.B2i32(ah != bq) != 0 {
		al = ah
		am = bq
		goto p
	}
	ai = 8407275
	aj = ag + 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if D == 0 {
		al = D
		am = ak
		goto p
	}
	br = 1
	if D == ak {
		ai = ai + br
		aj = aj + br
		goto ae
	}
	al = D
	am = ak
p:
	if al-am == 0 {
		goto af
	}
	t = h + 24
	d3 = 16
	*(*uint8)(unsafe.Add(a, uint32(t)+10)) = uint8(d3)
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(t))) = 55391088
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	m.StepsLeft = b - 1
	d6 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, g, t)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d8 = Fn18589(m, t)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d6 != 0 {
		J = 0
		goto k
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if an == -1 {
		goto ag
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw != 0 {
		goto ah
	}
	bx = -1
	if an < 0 {
		ao = bx
		goto q
	}
	by = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if by < 0 {
		ao = bx
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[41])))
	ao = eb + by
q:
	ec = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[42])))
	E = ec
r:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(ap == 0)|base.B2i32(ap != bz) != 0 {
		at = ap
		au = bz
		goto s
	}
	aq = 8447724
	ar = E + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if F == 0 {
		at = F
		au = as
		goto s
	}
	bA = 1
	if F == as {
		aq = aq + bA
		ar = ar + bA
		goto ai
	}
	at = F
	au = as
s:
	if at-au == 0 {
		goto aj
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if av == -1 {
		goto ak
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bB != 0 {
		goto al
	}
	bC = -1
	if av < 0 {
		aw = bC
		goto t
	}
	bD = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if bD < 0 {
		aw = bC
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[41])))
	aw = eg + bD
t:
	eh = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[42])))
	G = eh
u:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(ax == 0)|base.B2i32(ax != bE) != 0 {
		aB = ax
		aC = bE
		goto v
	}
	ay = 8706272
	az = G + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if H == 0 {
		aB = H
		aC = aA
		goto v
	}
	bF = 1
	if H == aA {
		ay = ay + bF
		az = az + bF
		goto am
	}
	aB = H
	aC = aA
v:
	if aB-aC == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	ek = Fn17173(m, l0, 55438348, 0, -1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 55438348
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bG != 0 {
		goto ao
	}
	bH = -1
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if bI < 0 {
		aD = bH
		goto w
	}
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if bJ < 0 {
		aD = bH
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[41])))
	aD = en + bJ
w:
	eo = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[42])))
	bK = eo
ap:
	m.StepsLeft = b - 1
	I = Fn19260(m, h+24, bK)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bL = 0
	eq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bM = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if bM < bL {
		goto aq
	}
	bN = bM >> 5
ar:
	m.StepsLeft = b - 1
	er = Fn17230(m, l0, I, bL, bN)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	et = Fn17192(m, I)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
x:
	J = 1
k:
	m.StepsLeft = b - 1
	ev = Fn18589(m, g)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.G0 = h + 112
	if J != 0 {
		goto as
	}
at:
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eA {
		goto b
	}
	eB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+152)))
	if 0 < eB {
		goto au
	}
av:
	eP = m.G0
	e = eP - 160
	m.G0 = e
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch eQ - 1 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4, 5, 6:
		goto aA
	case 7:
		goto aB
	default:
		aK = 0
	}
y:
	m.G0 = e + 160
	if aK != 0 {
		goto aC
	}
aD:
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < f7 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if cb != 4 {
		goto aE
	}
aF:
	cc = 0
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+76)))
	if gA == 65533 {
		aL = cc
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch cd - 2 {
	case 0:
		aL = cc
		goto l
	default:
	case 3:
		goto aG
	}
	gB = m.G0
	q = gB - 32
	m.G0 = q
	switch cd {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bb = *(*int32)(unsafe.Add(a, _consts[45]))
	if bb <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	goto j
aM:
	if ba == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn20113(m, l2)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[45])) = c3
	*(*int32)(unsafe.Add(a, _consts[37])) = 2
	goto j
T:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cZ)
	goto U
o:
	goto aM
V:
	a9 = 1
	*(*int32)(unsafe.Add(a, _consts[37])) = a9
	ba = a9
	goto o
a:
	m.StepsLeft = b
	return
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return
W:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if de == 3 {
		goto aN
	}
	m.StepsLeft = b - 1
	dh = Fn17173(m, l0, 55438272, 0, -1)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 55438272
aO:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	if 2 <= dj {
		goto aP
	}
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dt == 0 {
		goto aR
	}
	du = 47
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(du)
	bg = 1
	m.StepsLeft = b - 1
	dv = Fn17173(m, l0, j+30, 0, bg)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn20112(m, dx, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	o = bg
	goto g
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch c9 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	o = A
	goto g
aS:
	m.StepsLeft = b - 1
	dc = Fn17173(m, l0, 55438220, 0, -1)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 55438220
	o = 1
	goto g
aT:
	m.StepsLeft = b - 1
	da = Fn17173(m, l0, 55438194, 0, -1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 55438194
	o = 1
	goto g
aN:
	m.StepsLeft = b - 1
	df = Fn17173(m, l0, 55438248, 0, -1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 55438248
	goto aO
aP:
	dk = 47
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(dk)
	bc = j + 30
	m.StepsLeft = b - 1
	dl = Fn17173(m, l0, bc, 0, 1)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	dn = 42
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(dn)
	m.StepsLeft = b - 1
	do = Fn17173(m, l0, bc, 0, 1)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if 0 < bd {
		goto aU
	}
aV:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ds {
		o = A
		goto g
	}
	goto aQ
aU:
	be = bd
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dq = Fn17203(m, l0, 101)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bf = be - 1
	if bf != 0 {
		be = bf
		goto aW
	}
	goto aV
aR:
	o = 1
	goto g
Y:
	dz = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dz)
	m.StepsLeft = b - 1
	dA = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto Z
aa:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bh)+10)))
	if bj == -1 {
		goto aX
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[39])))
	Q = dM
aY:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(R == 0)|base.B2i32(R != bk) != 0 {
		V = R
		W = bk
		goto z
	}
	S = 8407275
	T = Q + 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if B == 0 {
		V = B
		W = U
		goto z
	}
	bl = 1
	if B == U {
		S = S + bl
		T = T + bl
		goto aZ
	}
	V = B
	W = U
z:
	if V-W != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	J = 0
	goto k
a2:
	ae = h + 88
	m.StepsLeft = b - 1
	Fn18905(m, ae, P, l2)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	af = h + 24
	m.StepsLeft = b - 1
	Fn18906(m, af, g, ae, l2)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18587(m, g, af)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dR = Fn18589(m, af)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dT = Fn18589(m, ae)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto ab
aX:
	Q = 9076928
	goto aY
a0:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(P)+10)))
	if bm == -1 {
		goto a3
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[39])))
	X = dN
a4:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(Y == 0)|base.B2i32(Y != bn) != 0 {
		ac = Y
		ad = bn
		goto A
	}
	Z = 8407275
	aa = X + 1
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if C == 0 {
		ac = C
		ad = ab
		goto A
	}
	bo = 1
	if C == ab {
		Z = Z + bo
		aa = aa + bo
		goto a5
	}
	ac = C
	ad = ab
A:
	if ac-ad != 0 {
		goto a2
	}
	goto a1
a3:
	X = 9076928
	goto a4
ac:
	ag = 9076928
	goto ad
af:
	m.StepsLeft = b - 1
	dW = Fn17173(m, l0, 55438294, 0, -1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55438294
	m.StepsLeft = b - 1
	bs = Fn18598(m, h+24, g, l2)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bt <= 0 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	d1 = Fn18589(m, bs)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	J = base.B2i32(bt <= 0)
	goto k
a6:
	bu = bs + 12
	m.StepsLeft = b - 1
	dZ = Fn17173(m, l0, bu, 0, -1)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bu
	goto a7
ag:
	E = 9076928
	goto r
ah:
	ea = *(*int32)(unsafe.Add(a, uint32(bw+52)))
	E = ea
	goto r
aj:
	m.StepsLeft = b - 1
	ed = Fn17173(m, l0, 55438314, 0, -1)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 55438314
	goto x
ak:
	G = 9076928
	goto u
al:
	ef = *(*int32)(unsafe.Add(a, uint32(bB+52)))
	G = ef
	goto u
an:
	m.StepsLeft = b - 1
	ei = Fn17173(m, l0, 55438330, 0, -1)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 55438330
	goto x
ao:
	em = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	bK = em
	goto ap
aq:
	bN = eq
	goto ar
as:
	ex = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ex)
	m.StepsLeft = b - 1
	ey = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	eC = Fn17173(m, l0, 55438360, 0, -1)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 55438360
	bO = d + 16
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	m.StepsLeft = b - 1
	K = Fn17184(m, bO, eE, -1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bP = 0
	eG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if bQ < bP {
		goto a8
	}
	bR = bQ >> 5
a9:
	m.StepsLeft = b - 1
	eH = Fn17230(m, l0, K, bP, bR)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eJ = Fn17192(m, K)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eL)
	m.StepsLeft = b - 1
	eM = Fn17173(m, l0, bO, 0, 1)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eO {
		goto b
	}
	goto av
a8:
	bR = eG
	goto a9
c:
	aJ = 1
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if f1 != aJ {
		aK = aJ
		goto y
	}
	m.StepsLeft = b - 1
	f2 = Fn17173(m, l0, 55438560, 0, -1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 55438560
	aK = aJ
	goto y
aB:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if fW == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	fZ = Fn17173(m, l0, 55438512, 0, -1)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 55438512
	goto c
aA:
	m.StepsLeft = b - 1
	fB = Fn17173(m, l0, 55438414, 0, -1)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 55438414
	fD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+58)))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+56)))
	iM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	f = e + 96
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(f))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = y
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(aG)
	m.StepsLeft = b - 1
	Fn18518(m, f, iM)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = m.G0
	aH = fF - 16
	m.G0 = aH
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fG == 0 {
		goto B
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	fI = Fn17158(m, fH, b7, e+104)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	fK = Fn17158(m, fJ, b7, e+128)
	a = m.M
	b = m.StepsLeft
	if (fI|fK)&255 != 0 {
		goto B
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	fN = Fn17158(m, fL, fM, aH+12)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = aH + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0 - fD
	aI = e + 32
	m.StepsLeft = b - 1
	Fn18547(m, aI, f)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	b8 = 0
	fP = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(e)+36)))
	if b9 < b8 {
		goto bb
	}
	ca = b9 >> 5
bc:
	m.StepsLeft = b - 1
	fQ = Fn17230(m, l0, aI, b8, ca)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fS = Fn17192(m, aI)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fU = Fn18502(m, f)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto c
az:
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	e4 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	m.StepsLeft = b - 1
	Fn20116(m, e3, e4, l0)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = 47
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(e6)
	m.StepsLeft = b - 1
	e7 = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if e9 == 1 {
		goto bd
	}
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < aF {
		goto be
	}
bf:
	if p == -1 {
		goto bg
	}
	b4 = p - aF
	if b4 <= 0 {
		goto C
	}
	b5 = b4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fs = Fn17203(m, l0, 35)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	b6 = b5 - 1
	if b6 != 0 {
		b5 = b6
		goto bh
	}
C:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if fu == 0 {
		goto bi
	}
	fy = 115
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(fy)
	m.StepsLeft = b - 1
	fz = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto c
ay:
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < aE {
		goto bj
	}
bk:
	if bS == -1 {
		goto bl
	}
	bV = bS - aE
	if bV <= 0 {
		goto c
	}
	bW = bV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e1 = Fn17203(m, l0, 35)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bX = bW - 1
	if bX != 0 {
		bW = bX
		goto bm
	}
	goto c
ax:
	eT = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	m.StepsLeft = b - 1
	Fn20116(m, eT, eU, l0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto c
aw:
	m.StepsLeft = b - 1
	eR = Fn17173(m, l0, 55438374, 0, -1)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 55438374
	goto c
bj:
	bT = aE
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eW = Fn17203(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bU = bT - 1
	if bU != 0 {
		bT = bU
		goto bn
	}
	goto bk
bl:
	eY = 42
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(eY)
	m.StepsLeft = b - 1
	eZ = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto c
bd:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if fa == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fg = Fn17203(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if p == -1 {
		goto bp
	}
	if p < 2 {
		goto c
	}
	b0 = (p-2)&65535 + 1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fl = Fn17203(m, l0, 35)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	b1 = b0 - 1
	if b1 != 0 {
		b0 = b1
		goto bq
	}
	goto c
bo:
	if 0 < p {
		goto br
	}
bs:
	fd = 42
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(fd)
	m.StepsLeft = b - 1
	fe = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
br:
	bY = p
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fb = Fn17203(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bZ = bY - 1
	if bZ != 0 {
		bY = bZ
		goto bt
	}
	goto bs
bp:
	fi = 42
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(fi)
	m.StepsLeft = b - 1
	fj = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto c
be:
	b2 = aF
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fn = Fn17203(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	b3 = b2 - 1
	if b3 != 0 {
		b2 = b3
		goto bu
	}
	goto bf
bg:
	fp = 42
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(fp)
	m.StepsLeft = b - 1
	fq = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto C
bi:
	fv = 114
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(fv)
	m.StepsLeft = b - 1
	fw = Fn17173(m, l0, e+96, 0, 1)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto c
bb:
	ca = fP
	goto bc
ba:
	m.StepsLeft = b - 1
	fX = Fn17173(m, l0, 55438456, 0, -1)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 55438456
	goto c
aC:
	f4 = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(f4)
	m.StepsLeft = b - 1
	f5 = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto aD
aE:
	f8 = m.G0
	i = f8 - 48
	m.G0 = i
	switch cb {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	case 5:
		goto bA
	case 6:
		goto bB
	case 7:
		goto bC
	case 8:
		goto bD
	case 9:
		goto bE
	case 10:
		goto bF
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = i + 48
	gw = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gw)
	m.StepsLeft = b - 1
	gx = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gz {
		goto b
	}
	goto aF
bv:
	m.StepsLeft = b - 1
	gu = Fn17173(m, l0, 55436896, 0, -1)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55436896
	goto d
bC:
	m.StepsLeft = b - 1
	gs = Fn17173(m, l0, 55437342, 0, -1)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 55437342
	goto d
bB:
	m.StepsLeft = b - 1
	gq = Fn17173(m, l0, 55437298, 0, -1)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 55437298
	goto d
bA:
	m.StepsLeft = b - 1
	gn = Fn17173(m, l0, 55437250, 0, -1)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 55437250
	goto d
bF:
	m.StepsLeft = b - 1
	gl = Fn17173(m, l0, 55437200, 0, -1)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 55437200
	goto d
bE:
	m.StepsLeft = b - 1
	gj = Fn17173(m, l0, 55437146, 0, -1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 55437146
	goto d
bD:
	m.StepsLeft = b - 1
	gh = Fn17173(m, l0, 55437100, 0, -1)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 55437100
	goto d
bz:
	m.StepsLeft = b - 1
	gf = Fn17173(m, l0, 55437052, 0, -1)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 55437052
	goto d
by:
	m.StepsLeft = b - 1
	gd = Fn17173(m, l0, 55437018, 0, -1)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 55437018
	goto d
bx:
	m.StepsLeft = b - 1
	gb = Fn17173(m, l0, 55436980, 0, -1)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 55436980
	goto d
bw:
	m.StepsLeft = b - 1
	f9 = Fn17173(m, l0, 55436940, 0, -1)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 55436940
	goto d
D:
	if ce != 0 {
		goto bG
	}
bH:
	gP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gP {
		goto b
	}
	aM = 0
	gQ = m.G0
	r = gQ - 32
	m.G0 = r
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if gR != 0 {
		v = aM
		goto h
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if gS == 65535 {
		v = aM
		goto h
	}
	u = r + 20
	gT = 1
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(cf)
	gU = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(gU)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gT)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(cf)
	cg = l1 + 100
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+2)))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if base.B2i32(gV == gW)&base.B2i32(gX == gY) != 0 {
		v = aM
		goto h
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	if gZ|g0 == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	g3 = Fn17173(m, l0, 55438606, 0, -1)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 55438606
	aN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+100)))
	ch = int32(*(*int16)(unsafe.Add(a, uint32(l1)+102)))
	if ch == -1 {
		goto bJ
	}
	ci = ch - aN
	if ci <= 0 {
		goto E
	}
	cj = ci
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g8 = Fn17203(m, l0, 35)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ck = cj - 1
	if ck != 0 {
		cj = ck
		goto bK
	}
E:
	cl = 1
	if aN <= 0 {
		v = cl
		goto h
	}
	cm = aN
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ha = Fn17203(m, l0, 48)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cn = cm - 1
	if cn != 0 {
		cm = cn
		goto bL
	}
	v = cl
h:
	m.G0 = r + 32
	if v != 0 {
		goto bM
	}
bN:
	hf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hf {
		goto b
	}
	hg = m.G0
	w = hg - 80
	m.G0 = w
	aO = l1 + 112
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	hh = base.B2i32(aP == 2)
	if aP == 2 {
		goto bO
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(hs == 1) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
m:
	m.G0 = w + 80
	if aP == 2 {
		goto bP
	}
bQ:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hw {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	switch ct - 1 {
	case 0, 6:
		cu = 0
		goto F
	default:
	}
	hx = m.G0
	k = hx - 32
	m.G0 = k
	switch ct {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	case 3:
		goto bU
	case 4:
		goto bV
	case 5:
		goto bW
	case 6:
		goto bX
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = aL
	goto D
aG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	ce = 0
	goto D
i:
	m.G0 = q + 32
	aL = 1
	goto l
aH:
	m.StepsLeft = b - 1
	gK = Fn17173(m, l0, 55437394, 0, -1)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 55437394
	goto i
aL:
	m.StepsLeft = b - 1
	gI = Fn17173(m, l0, 55437492, 0, -1)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 55437492
	goto i
aK:
	m.StepsLeft = b - 1
	gG = Fn17173(m, l0, 55437458, 0, -1)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 55437458
	goto i
aJ:
	m.StepsLeft = b - 1
	gE = Fn17173(m, l0, 55437436, 0, -1)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 55437436
	goto i
aI:
	m.StepsLeft = b - 1
	gC = Fn17173(m, l0, 55437414, 0, -1)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 55437414
	goto i
bG:
	gM = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gM)
	m.StepsLeft = b - 1
	gN = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	g1 = Fn17173(m, l0, 55438566, 0, -1)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 55438566
	v = 1
	goto h
bJ:
	g5 = 42
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(g5)
	m.StepsLeft = b - 1
	g6 = Fn17173(m, l0, r+20, 0, 1)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto E
bM:
	hc = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(hc)
	m.StepsLeft = b - 1
	hd = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto bN
bO:
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+73))))
	co = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(aR == 0)|base.B2i32(aR != co) != 0 {
		aV = aR
		aW = co
		goto G
	}
	aS = aQ + 74
	aT = 8572451
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if L == 0 {
		aV = L
		aW = aU
		goto G
	}
	cp = 1
	if L == aU {
		aS = aS + cp
		aT = aT + cp
		goto bY
	}
	aV = L
	aW = aU
G:
	if aV-aW == 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	hk = Fn17173(m, l0, 55438648, 0, -1)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 55438648
	m.StepsLeft = b - 1
	N = Fn17184(m, w+16, aQ+73, -1)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	cq = 0
	hn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	if cr < cq {
		goto b0
	}
	cs = cr >> 5
b1:
	m.StepsLeft = b - 1
	ho = Fn17230(m, l0, N, cq, cs)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hq = Fn17192(m, N)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto m
bZ:
	m.StepsLeft = b - 1
	hi = Fn17173(m, l0, 55438636, 0, -1)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 55438636
	goto m
b0:
	cs = hn
	goto b1
bP:
	ht = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ht)
	m.StepsLeft = b - 1
	hu = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bQ
F:
	if cu != 0 {
		goto b2
	}
b3:
	hP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hP {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	switch cv {
	case 0, 9:
		cw = 0
		goto b4
	default:
	}
	m.StepsLeft = b - 1
	Fn20112(m, cv, l0)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	cw = 1
b4:
	if cw != 0 {
		goto b5
	}
b6:
	hU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hU {
		goto b
	}
	hV = m.G0
	aX = hV - 16
	m.G0 = aX
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch hW {
	case 0, 2:
		cx = 0
		goto H
	case 1:
		goto b7
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = k + 32
	cu = 1
	goto F
bR:
	m.StepsLeft = b - 1
	hK = Fn17173(m, l0, 55437524, 0, -1)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55437524
	goto f
bX:
	m.StepsLeft = b - 1
	hI = Fn17173(m, l0, 55437750, 0, -1)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 55437750
	goto f
bW:
	m.StepsLeft = b - 1
	hG = Fn17173(m, l0, 55437712, 0, -1)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 55437712
	goto f
bV:
	m.StepsLeft = b - 1
	hE = Fn17173(m, l0, 55437676, 0, -1)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 55437676
	goto f
bU:
	m.StepsLeft = b - 1
	hC = Fn17173(m, l0, 55437636, 0, -1)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 55437636
	goto f
bT:
	m.StepsLeft = b - 1
	hA = Fn17173(m, l0, 55437594, 0, -1)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 55437594
	goto f
bS:
	m.StepsLeft = b - 1
	hy = Fn17173(m, l0, 55437560, 0, -1)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 55437560
	goto f
b2:
	hM = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(hM)
	m.StepsLeft = b - 1
	hN = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto b3
b5:
	hR = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(hR)
	m.StepsLeft = b - 1
	hS = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto b6
H:
	m.G0 = aX + 16
	if cx != 0 {
		goto b8
	}
b9:
	h2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < h2 {
		goto b
	}
	h3 = m.G0
	aY = h3 - 16
	m.G0 = aY
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	cy = h4 | h5
	if cy != 0 {
		goto ca
	}
cb:
	m.G0 = aY + 16
	if cy != 0 {
		goto cc
	}
cd:
	iC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < iC {
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iD != -2 {
		goto ce
	}
	iE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+164)))
	if 0 < iE {
		goto cf
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if iF != 0 {
		goto cg
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if iG != 0 {
		goto ch
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if cE < 0 {
		goto ci
	}
	a2 = cE >> 5
cj:
	if a2 <= 0 {
		goto b
	}
	cF = 1
	x = a2 - cF
	cG = 0
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if x|base.B2i32(cH&cF == cG) == cG {
		goto ck
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = base.I32_extend16_s(cH)
	if O < 0 {
		goto cl
	}
	cI = O >> 5
cm:
	if uint32(x) < uint32(cI) {
		goto cn
	}
I:
	goto b
b7:
	m.StepsLeft = b - 1
	hX = Fn17173(m, l0, 55438124, 0, -1)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = 55438124
	cx = 1
	goto H
b8:
	hZ = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(hZ)
	m.StepsLeft = b - 1
	h0 = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	h6 = Fn17173(m, l0, 55438684, 0, -1)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 55438684
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	h8 = m.G0
	n = h8 - 128
	m.G0 = n
	c = n - -64
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aZ)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aZ)
	if cA != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn18537(m, c, 1)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
cp:
	ih = m.G0
	a1 = ih - 16
	m.G0 = a1
	ii = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ii == 0 {
		goto J
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ik = Fn17158(m, ij, cz, c+8)
	a = m.M
	b = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	im = Fn17158(m, il, cz, c+32)
	a = m.M
	b = m.StepsLeft
	if (ik|im)&255 != 0 {
		goto J
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+8))
	io = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ip = Fn17158(m, in, io, a1+12)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = a1 + 16
	m.StepsLeft = b - 1
	Fn18544(m, c)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18547(m, n, c)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	cB = 0
	is = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if cC < cB {
		goto cq
	}
	cD = cC >> 5
cr:
	m.StepsLeft = b - 1
	it = Fn17230(m, l0, n, cB, cD)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iv = Fn17192(m, n)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
cs:
	m.StepsLeft = b - 1
	ix = Fn18502(m, c)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	m.G0 = n + 128
	goto cb
co:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if h9 == 1 {
		goto ct
	}
cu:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a0)
	m.StepsLeft = b - 1
	Fn18520(m, c, cA, l2)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ie <= 0 {
		goto cp
	}
	goto cs
ct:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn17080(m, ia)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ic)
	goto cu
cq:
	cD = is
	goto cr
cc:
	iz = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(iz)
	m.StepsLeft = b - 1
	iA = Fn17173(m, l0, d+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
ch:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
ci:
	a2 = iH
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn17223(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
cl:
	cI = iI
	goto cm
cn:
	if x <= 1023 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	iK = O | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(iK)
cw:
	goto I
cv:
	iJ = O&31 | x<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(iJ)
	goto cw
}
func Fn24277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bY, c, bZ, t, b0, b1, b2, aK, b3, aL, b4, b5, aM, j, b6 int32
	var b7, b8, ab, aN, b9, ac, ca, aO, aP, aQ, cb, ad, ae, aR, cc, af int32
	var cd, aS, aT, aU, ce, ag, O, cf, C, ah, aV, cg, aW, ch, aX, aY int32
	var ai, aZ, ci, a0, aj, k, l, u, cj, ck, d, P, a1, cl, Q, cm int32
	var cn, co, cp, a2, cq, ak, al, cr, e, n, cs, ct, cu, D, cv, cw int32
	var v, cx, a3, a4, a5, a6, cy, cz, cA, R, cB, cC, E, am, cD, cE int32
	var cF, a7, cG, a8, cH, a9, ba, S, cI, cJ, T, bb, cK, o, cL, F int32
	var an, bc, cM, bd, ao, be, U, V, cN, bf, cO, cP, bg, ap, bh, aq int32
	var ar, cQ, as, at, cR, f, p, cS, cT, cU, G, cV, cW, w, cX, bi int32
	var bj, bk, bl, cY, cZ, c0, x, au, c1, q, g, c2, bm, H, c3, bn int32
	var c4, bo, c5, c6, bp, h, bq, c7, c8, y, z, A, r, c9, da, br int32
	var db, dc, dd, I, bs, de, bt, bu, df, bv, av, bw, W, dg, dh, di int32
	var dj, dk, dl, dm, bx, aw, by, bz, dn, ax, do, J, dp, dq, dr, s int32
	var K, bA, ds, ay, dt, bB, bC, az, X, aA, aB, bD, bE, aC, bF, bG int32
	var bH, bI, bJ, bK, du, L, dv, bL, dw, bM, dx, aD, aE, dy, dz, Y int32
	var Z, aF, dA, dB, dC, dD, bN, dE, aG, bO, bP, bQ, dF, dG, dH, dI int32
	var dJ, dK, aH, aI, dL, dM, dN, dO, i, bR, dP, dQ, dR, bS, dS, bT int32
	var dT, dU, B, N, bU, dV, dW, dX, dY, dZ, d0, bV, aJ, d1, d2, d3 int32
	var d4, d5, d6, bW, d7, bX, d8 int32
	_ = dB
	aa = 0
	bY = m.G0
	c = bY - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 9076928
	bZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if bZ != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn4499(m, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if b1 == 1 {
		goto I
	}
	j = t
J:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b6 == 0 {
		goto K
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if b7 != 0 {
		goto L
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if b8 != 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	if ab == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aN == 0 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b9 == 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto d
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if ca != 73 {
		goto d
	}
	aO = 8571835
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if base.I32_popcnt(aP) != 1 {
		h = aO
		goto b
	}
	aQ = base.I32_ctz(aP)
	if 5 <= uint32(aQ) {
		h = aO
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[53])))
	k = cb
	l = 9076928
N:
	u = 1
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if cj == u {
		goto O
	}
	g = aa
P:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = k
	if g != 0 {
		goto Q
	}
	bm = 9076928
R:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bm
	m.StepsLeft = b - 1
	H = Fn4498(m, c+148, 0, 8985044, c+128)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if g == 0 {
		y = k
		z = H
		A = l
		r = u
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bn&64 != 0 {
		y = k
		z = H
		A = l
		r = u
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		y = k
		z = H
		A = l
		r = u
		goto e
	}
	if bn&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	y = k
	z = H
	A = l
	r = u
e:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if c9 == 1 {
		goto T
	}
	I = 0
U:
	bs = 9076928
	if l0 != 0 {
		goto V
	}
	av = bs
W:
	if r == 0 {
		goto X
	}
	bw = y - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = bw + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dg == 95 {
		bw = W
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if di == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	m.StepsLeft = b - 1
	dl = Fn4498(m, c+156, 0, 8517410, c+112)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bx = dl
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	by = 95
	m.StepsLeft = b - 1
	bz = Fn24545(m, aw, by)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dn == by {
		goto aa
	}
	ax = 0
ab:
	if ax != 0 {
		goto ac
	}
	J = aw
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(aw+bx) {
		goto ae
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+156))
	s = dr
	K = av
q:
	bA = 0
	if base.B2i32(r == bA)|base.B2i32(s == bA) != 0 {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ds&1 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dt == 0 {
		goto i
	}
	bB = 8975416
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bC == 0 {
		goto af
	}
	az = s + 1
	X = bB
	aA = 6
	aB = bC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(aA == bD)|(base.B2i32(aB != bE)|base.B2i32(bE == bD)) != 0 {
		bH = X
		bI = aB
		goto ah
	}
	aC = 1
	bF = X + aC
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bG != 0 {
		az = az + aC
		X = bF
		aA = aA - aC
		aB = bG
		goto ag
	}
	bH = bF
	bI = 0
ah:
	bJ = bH
	bK = bI
ai:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK-du == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	L = Fn5041(m, s)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bL != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = L
	bM = 0
	m.StepsLeft = b - 1
	dx = Fn24553(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn24541(m, L, 35, dx+1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		Y = bM
		Z = K
		goto r
	}
	m.StepsLeft = b - 1
	aE = Fn5041(m, aD)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if aE == 0 {
		Y = bM
		Z = K
		goto r
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dz)
	Y = aE
	Z = aE
r:
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	if aF == 0 {
		goto s
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dA == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	m.StepsLeft = b - 1
	dB = Fn4498(m, c+156, 0, 8515313, c+80)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+156))
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if dE != 1 {
		goto am
	}
	aG = bN
	bO = Y
	bP = Z
	bQ = ay
an:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+36))) = j
	dF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	m.StepsLeft = b - 1
	dG = Fn4500(m, 0, 8851042, c+16)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aH = bO
	aI = dG
ao:
	if aH == 0 {
		i = aI
		goto t
	}
	m.StepsLeft = b - 1
	Fn4984(m, aH)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	i = aI
t:
	if I != 0 {
		goto ap
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4984(m, dQ)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
j:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bS != 0 {
		goto aq
	}
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bT&64 != 0 {
		goto u
	}
	if bT&128 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4984(m, j)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
u:
	dU = m.G0
	B = dU - 16
	m.G0 = B
	N = B + 12
	if base.I32_popcnt(l1) != 1 {
		goto k
	}
	bU = base.I32_ctz(l1)
	if base.B2i32(14 < uint32(bU))|base.B2i32(int32(1)<<(uint(bU)%32)&30671 == 0) != 0 {
		goto k
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if dV != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	dY = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dZ = Fn3250(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	m.StepsLeft = b - 1
	d0 = Fn3251(m)
	a = m.M
	b = m.StepsLeft
	aJ = d0
v:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = aJ
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if d1 == 0 {
		goto au
	}
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	Fn4512(m, l1, d4, d5, i)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.G0 = B + 16
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bW&64 != 0 {
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bX = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto g
	}
	if bW&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
g:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	aK = Fn24278(m, t+16, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL&64 != 0 {
		goto w
	}
	if aL&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4984(m, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
w:
	b5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if aK != 0 {
		goto ay
	}
	aM = b5
az:
	j = aM
	goto J
ax:
	m.StepsLeft = b - 1
	Fn24566(m, t)
	a = m.M
	b = m.StepsLeft
	goto w
ay:
	aM = aK
	goto az
b:
	m.StepsLeft = b - 1
	bq = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c7 = Fn5042(m, h, bq)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c7
	y = h
	z = bq
	A = 9076928
	r = aa
	goto e
K:
	h = 8559578
	goto b
L:
	h = 8572100
	goto b
M:
	h = 8559558
	goto b
x:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if c6&1 != 0 {
		goto aA
	}
	bp = 8571835
aB:
	h = bp
	goto b
d:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[52]))
	if ae == ad {
		ag = ad
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cc == 1 {
		aU = aR
		goto z
	}
	m.StepsLeft = b - 1
	af = Fn3242(m, ae)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch cd - 1 {
	case 0:
		aU = af
		goto z
	case 1:
		goto aC
	default:
		ag = ad
	}
y:
	O = ag
aD:
	if O == 0 {
		goto x
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 0 {
		goto x
	}
	C = c + 152
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if ah == 0 {
		goto aE
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cg != 1 {
		goto aF
	}
	aY = aV
aG:
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if C != 0 {
		goto aH
	}
aI:
	if ai == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = ci + 16
A:
	k = O
	l = aj
	goto N
z:
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ag = ce + 16
	goto y
aC:
	aS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aS != 0 {
		goto aJ
	}
	aT = 8597790
aK:
	O = aT
	goto aD
aJ:
	aT = aS + 16
	goto aK
l:
	aj = 9076928
	goto A
B:
	a0 = 9076928
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	aj = a0
	goto A
aE:
	if C != 0 {
		goto B
	}
	goto l
aL:
	if C == 0 {
		goto l
	}
	goto B
aF:
	m.StepsLeft = b - 1
	aW = Fn3242(m, ah)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = 1
	if uint32(aX) < uint32((ch-aX)&255) {
		goto aL
	}
	aY = aW
	goto aG
aH:
	if ai != 0 {
		goto aM
	}
	aZ = 9076928
aN:
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	goto aI
aM:
	aZ = 8926907
	goto aN
O:
	ck = m.G0
	d = ck - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if P == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if a1 == 0 {
		goto h
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cl == 1 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if cm != 73 {
		goto h
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+25)))
	if cn == 1 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = P + cp
aP:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn538(m, a2, d)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak != 0 {
		goto aQ
	}
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	q = cA
c:
	m.G0 = d + 16
	g = q
	goto P
h:
	R = 0
	m.StepsLeft = b - 1
	Fn509(m, d, R, R, 1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cC != 7 {
		au = R
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	am = 0
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cD&4 != 0 {
		goto aR
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a9 = a8 + (cH|am)<<2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == -1 {
		goto n
	}
	S = ba + a8
	cI = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if am == cI {
		goto aT
	}
aU:
	a9 = S + 12
	goto aS
aO:
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = co
	goto aP
aQ:
	al = 0
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+cr)+16)) = uint8(al)
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == al {
		q = al
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(cs) <= uint32(n) {
		goto aV
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ct&64 != 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if cu != 1 {
		goto C
	}
	m.StepsLeft = b - 1
	D = Fn5037(m, e, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cw & -513
	q = D
	goto c
aV:
	q = e
	goto c
C:
	m.StepsLeft = b - 1
	v = Fn5032(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n) < uint32(a3) {
		goto aW
	}
	a4 = a3
aX:
	a5 = a4 + 1
	if a5 != 0 {
		goto aY
	}
aZ:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cy&64 != 0 {
		q = v
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cz - 1
	q = v
	goto c
aW:
	a4 = n
	goto aX
aY:
	a6 = 16
	base.MemoryCopy(m, v+a6, e+a6, a5)
	goto aZ
m:
	m.StepsLeft = b - 1
	Fn4700(m, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	q = au
	goto c
a0:
	if T == 0 {
		au = R
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	cK = m.G0
	o = cK - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	cL = *(*int32)(unsafe.Add(a, _consts[59]))
	F = *(*int32)(unsafe.Add(a, uint32(cL)+32))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(an+(bc|cM)<<2)))
	if bd == -1 {
		goto D
	}
	ao = bd + an
	be = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if be == F {
		aq = ao
		goto E
	}
	U = ao
	V = be
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(V == 0)|base.B2i32(cN != bc) != 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bf != cO {
		goto F
	}
	m.StepsLeft = b - 1
	cP = Fn24540(m, V+16, F+16, bf)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		aq = U
		goto E
	}
F:
	bg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bg == -1 {
		goto D
	}
	ap = bg + an
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bh != F {
		U = ap
		V = bh
		goto a1
	}
	aq = ap
E:
	ar = aq
a2:
	if ar == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn537(m, ar, o+8)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if as == 0 {
		goto G
	}
	at = 0
	cR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*uint8)(unsafe.Add(a, uint32(as+cR)+16)) = uint8(at)
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f == at {
		x = at
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(cS) <= uint32(p) {
		goto a3
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cT&64 != 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU != 1 {
		goto H
	}
	m.StepsLeft = b - 1
	G = Fn5037(m, f, 1, p, 24)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = p
	cW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cW & -513
	x = G
f:
	m.G0 = o + 16
	au = x
	goto m
o:
	goto a0
n:
	T = 0
	goto o
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if uint32(cE) <= uint32(am) {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a7 = cF + 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if cG != 0 {
		T = a7
		goto o
	}
	goto n
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if cJ == 0 {
		T = S
		goto o
	}
	goto aU
G:
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	x = c0
	goto f
D:
	ar = 0
	goto a2
a3:
	x = f
	goto f
H:
	m.StepsLeft = b - 1
	w = Fn5032(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(p) < uint32(bi) {
		goto a4
	}
	bj = bi
a5:
	bk = bj + 1
	if bk != 0 {
		goto a6
	}
a7:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cY&64 != 0 {
		x = w
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ - 1
	x = w
	goto f
a4:
	bj = p
	goto a5
a6:
	bl = 16
	base.MemoryCopy(m, w+bl, f+bl, bk)
	goto a7
Q:
	bm = g + 16
	goto R
S:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	y = k
	z = H
	A = l
	r = u
	goto e
aA:
	bp = 8572079
	goto aB
T:
	da = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	br = Fn24278(m, da, z)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4984(m, dc)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = br + 16
	I = br
	goto U
V:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if de != 35 {
		s = l0
		K = bs
		goto q
	}
	bt = 35
	m.StepsLeft = b - 1
	bu = Fn24545(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if df == bt {
		goto a8
	}
	bv = 0
a9:
	av = bv
	goto W
a8:
	bv = bu
	goto a9
X:
	s = 0
	K = av
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = W
	m.StepsLeft = b - 1
	dj = Fn4498(m, c+156, 0, 8517427, c+96)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bx = dj
	goto p
aa:
	ax = bz
	goto ab
ac:
	do = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(do)
	goto p
ae:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(dq)
	J = J + 1
	goto ad
i:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	dN = Fn4500(m, 0, 8850953, c)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i = dN
	goto t
am:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = j
	dI = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	m.StepsLeft = b - 1
	dJ = Fn4500(m, 0, 8851026, c+48)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aH = Y
	aI = dJ
	goto ao
af:
	bJ = bB
	bK = 0
	goto ai
aj:
	aG = s
	bO = 0
	bP = K
	bQ = 9076928
	goto an
ak:
	m.StepsLeft = b - 1
	Fn4984(m, bL)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto al
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bR&64 != 0 {
		goto j
	}
	if bR&128 != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn4984(m, I)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto j
ba:
	m.StepsLeft = b - 1
	Fn24566(m, I)
	a = m.M
	b = m.StepsLeft
	goto j
aq:
	m.StepsLeft = b - 1
	Fn4984(m, bS)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn24566(m, j)
	a = m.M
	b = m.StepsLeft
	goto u
k:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	aJ = bV
	goto v
at:
	dW = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	dX = *(*int32)(unsafe.Add(a, _consts[61]))
	aJ = dX
	goto v
au:
	d2 = *(*int32)(unsafe.Add(a, _consts[59]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+44))
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	goto av
aw:
	m.StepsLeft = b - 1
	Fn24566(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn24278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, j, f, g, k, l, h int32
	d = 0
	e = 1
	m.StepsLeft = a - 1
	b = Fn1296(m, l0, l1, d, 2, d, e, e)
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
	k = Fn1296(m, l0, l1, f, 10, f, g, g)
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
func Fn24279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	Fn24277(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
