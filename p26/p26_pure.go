package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p20"
	"math"
	"unsafe"
)

func Fn134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, bU, C, bV, aM, aN, K, L, aO, bW, bX, aP, bY, bZ, b0, x int32
	var aQ, N, aR, aS, O, r, b1, c, h, P, Q, aT, i, d, y, aU int32
	var b2, b3, b4, b5, b6, b7, b8, b9, n, aV, t, ca, aW, R, cb, aX int32
	var S, cc, aY, T, cd, aZ, U, ce, a0, V, cf, a1, a2, cg, W, a3 int32
	var ch, a4, a5, D, ci, X, cj, ck, Y, cl, a6, Z, aa, a7, j, e int32
	var z, a8, cm, cn, co, cp, cq, cr, cs, ct, o, a9, u, cu, ba, ab int32
	var cv, bb, ac, cw, bc, ad, cx, bd, ae, cy, be, af, cz, bf, bg, cA int32
	var ag, bh, cB, bi, bj, E, cC, ah, cD, cE, ai, cF, bk, cG, s, bl int32
	var cH, cI, aj, ak, cJ, bm, al, bn, F, G, cK, bo, cL, cM, bp, am int32
	var bq, an, ao, cN, br, ap, aq, bs, k, f, A, bt, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, p, bu, v, cW, bv, ar, cX, bw, as, cY, bx, at int32
	var cZ, by, au, c0, bz, av, c1, bA, bB, c2, aw, bC, c3, bD, bE, H int32
	var c4, ax, c5, c6, ay, c7, bF, az, aA, bG, l, g, B, bH, c8, c9 int32
	var da, db, dc, dd, de, df, q, bI, w, dg, bJ, aB, dh, bK, aC, di int32
	var bL, aD, dj, bM, aE, dk, bN, aF, dl, bO, bP, dm, aG, bQ, dn, bR int32
	var bS, I, do, aH, dp, dq, aI, dr, aJ, J, bT, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD int32
	var aK int64
	_ = cH
	aL = 0
	bU = m.G0
	C = bU - 16
	m.G0 = C
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if aM == aL {
		goto N
	}
	aN = aM + 1
	K = aL
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = aN - 1
	aO = 0
	if L == aO {
		goto P
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+K)))
	if bX != bV {
		aN = L
		K = K + 4
		goto O
	}
P:
	aP = base.B2i32(L != aO)
Q:
	if aP == 0 {
		goto R
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8485969, C)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aP = 0
	goto Q
R:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bY == 1 {
		goto S
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 24 <= uint32(aQ-N) {
		goto T
	}
	aR = 40
	aS = aQ - x
	if uint32(aS) <= uint32(aR) {
		goto U
	}
	O = aS
V:
	m.StepsLeft = b - 1
	r = Fn4873(m, O)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + O
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 40
	c = r + 16
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = c
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	h = l1 + 44
	P = 8498800
	Q = 6
	aT = 0
	i = 5381
	d = aT
	y = aT
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = Q + y
	if 8 <= uint32(aU) {
		goto X
	}
	t = P - y
	switch aU - 1 {
	case 0:
		goto Y
	case 1:
		a0 = i
		V = t
		goto i
	case 2:
		goto Z
	case 3:
		aY = i
		T = t
		goto j
	case 4:
		goto aa
	case 5:
		aW = i
		R = t
		goto k
	case 6:
		goto ab
	default:
		W = i
	}
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = a3 + (ch|W)<<2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == -1 {
		goto ae
	}
	D = a5 + a3
	ci = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ci != W|-2147483648 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if X == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if cj != Q {
		goto b
	}
	m.StepsLeft = b - 1
	ck = Fn6380(m, X+16, P, Q)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		Y = D
		goto l
	}
b:
	a4 = D + 12
	goto ad
S:
	m.StepsLeft = b - 1
	bZ = Fn4825(m, 24)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 == 0 {
		c = bZ
		goto h
	}
g:
	m.StepsLeft = b
	return 0
T:
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 24
	c = N
	goto h
U:
	O = aR
	goto V
af:
	if Y != 0 {
		goto ag
	}
	a6 = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	Z = 8499992
	aa = 5
	a7 = 0
	j = 5381
	e = a7
	z = a7
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = aa + z
	if 8 <= uint32(a8) {
		goto aj
	}
	u = Z - z
	switch a8 - 1 {
	case 0:
		goto ak
	case 1:
		be = j
		af = u
		goto m
	case 2:
		goto al
	case 3:
		bc = j
		ad = u
		goto n
	case 4:
		goto am
	case 5:
		ba = j
		ab = u
		goto o
	case 6:
		goto an
	default:
		ag = j
	}
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = bh + (cB|ag)<<2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == -1 {
		goto aq
	}
	E = bj + bh
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cC != ag|-2147483648 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ah == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cD != aa {
		goto c
	}
	m.StepsLeft = b - 1
	cE = Fn6380(m, ah+16, Z, aa)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		ai = E
		goto p
	}
c:
	bi = E + 12
	goto ap
X:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	n = 33
	aV = 8
	i = b2 + (b3+(b4+(b5+(b6+(b7+(b8+(b9+i*n)*n)*n)*n)*n)*n)*n)*n
	d = d + aV
	y = y - aV
	goto W
q:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	W = cg + a1*33
	goto ac
i:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	a1 = cf + a0*33
	a2 = V + 1
	goto q
r:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	a0 = ce + aZ*33
	V = U + 1
	goto i
j:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aZ = cd + aY*33
	U = T + 1
	goto r
s:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aY = cc + aX*33
	T = S + 1
	goto j
k:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aX = cb + aW*33
	S = R + 1
	goto s
ab:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	aW = ca + i*33
	R = P - y + 1
	goto k
Y:
	a1 = i
	a2 = t
	goto q
Z:
	aZ = i
	U = t
	goto r
aa:
	aX = i
	S = t
	goto s
l:
	goto af
ae:
	Y = 0
	goto l
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	a6 = cl
	goto ah
ar:
	if ai != 0 {
		goto as
	}
	bk = 0
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(cG)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bl == 0 {
		goto au
	}
	aj = bl
av:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ak+(cJ|aj)<<2)))
	if bm == -1 {
		goto t
	}
	al = bm + ak
	bn = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bn == s {
		an = al
		goto u
	}
	F = al
	G = bn
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if base.B2i32(G == 0)|base.B2i32(cK != aj) != 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bo != cL {
		goto v
	}
	m.StepsLeft = b - 1
	cM = Fn6380(m, G+16, s+16, bo)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		an = F
		goto u
	}
v:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bp == -1 {
		goto t
	}
	am = bp + ak
	bq = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bq != s {
		F = am
		G = bq
		goto aw
	}
	an = am
u:
	ao = an
ax:
	if ao != 0 {
		goto ay
	}
	br = 0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	ap = 8404445
	aq = 7
	bs = 0
	k = 5381
	f = bs
	A = bs
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = aq + A
	if 8 <= uint32(bt) {
		goto aB
	}
	v = ap - A
	switch bt - 1 {
	case 0:
		goto aC
	case 1:
		bz = k
		av = v
		goto w
	case 2:
		goto aD
	case 3:
		bx = k
		at = v
		goto x
	case 4:
		goto aE
	case 5:
		bv = k
		ar = v
		goto y
	case 6:
		goto aF
	default:
		aw = k
	}
aG:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = bC + (c3|aw)<<2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == -1 {
		goto aI
	}
	H = bE + bC
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c4 != aw|-2147483648 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ax == 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if c5 != aq {
		goto d
	}
	m.StepsLeft = b - 1
	c6 = Fn6380(m, ax+16, ap, aq)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		ay = H
		goto z
	}
d:
	bD = H + 12
	goto aH
aj:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	cq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	o = 33
	a9 = 8
	j = cm + (cn+(co+(cp+(cq+(cr+(cs+(ct+j*o)*o)*o)*o)*o)*o)*o)*o
	e = e + a9
	z = z - a9
	goto ai
A:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	ag = cA + bf*33
	goto ao
m:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bf = cz + be*33
	bg = af + 1
	goto A
B:
	cy = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	be = cy + bd*33
	af = ae + 1
	goto m
n:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bd = cx + bc*33
	ae = ad + 1
	goto B
C:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bc = cw + bb*33
	ad = ac + 1
	goto n
o:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bb = cv + ba*33
	ac = ab + 1
	goto C
an:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	ba = cu + j*33
	ab = Z - z + 1
	goto o
ak:
	bf = j
	bg = u
	goto A
al:
	bd = j
	ae = u
	goto B
am:
	bb = j
	ac = u
	goto C
p:
	goto ar
aq:
	ai = 0
	goto p
as:
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	bk = cF
	goto at
au:
	m.StepsLeft = b - 1
	cH = Fn4386(m, s)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aj = cI
	goto av
t:
	ao = 0
	goto ax
ay:
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	br = cN
	goto az
aJ:
	if ay != 0 {
		goto aK
	}
	bF = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	az = 8398844
	aA = 4
	bG = 0
	l = 5381
	g = bG
	B = bG
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = aA + B
	if 8 <= uint32(bH) {
		goto aN
	}
	w = az - B
	switch bH - 1 {
	case 0:
		goto aO
	case 1:
		bN = l
		aF = w
		goto D
	case 2:
		goto aP
	case 3:
		bL = l
		aD = w
		goto E
	case 4:
		goto aQ
	case 5:
		bJ = l
		aB = w
		goto F
	case 6:
		goto aR
	default:
		aG = l
	}
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bR = bQ + (dn|aG)<<2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == -1 {
		goto aU
	}
	I = bS + bQ
	do = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if do != aG|-2147483648 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aH == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if dp != aA {
		goto e
	}
	m.StepsLeft = b - 1
	dq = Fn6380(m, aH+16, az, aA)
	a = m.M
	b = m.StepsLeft
	if dq == 0 {
		aI = I
		goto G
	}
e:
	bR = I + 12
	goto aT
aB:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	cV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	p = 33
	bu = 8
	k = cO + (cP+(cQ+(cR+(cS+(cT+(cU+(cV+k*p)*p)*p)*p)*p)*p)*p)*p
	f = f + bu
	A = A - bu
	goto aA
H:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	aw = c2 + bA*33
	goto aG
w:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bA = c1 + bz*33
	bB = av + 1
	goto H
I:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bz = c0 + by*33
	av = au + 1
	goto w
x:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	by = cZ + bx*33
	au = at + 1
	goto I
J:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bx = cY + bw*33
	at = as + 1
	goto x
y:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bw = cX + bv*33
	as = ar + 1
	goto J
aF:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	bv = cW + k*33
	ar = ap - A + 1
	goto y
aC:
	bA = k
	bB = v
	goto H
aD:
	by = k
	au = v
	goto I
aE:
	bw = k
	as = v
	goto J
z:
	goto aJ
aI:
	ay = 0
	goto z
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bF = c7
	goto aL
aV:
	if aI != 0 {
		goto aW
	}
	aJ = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	if base.B2i32(J == 26)|base.B2i32(J == 0)|base.B2i32(J == 27) != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bT == 0 {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bT)+256))
	if ds != J {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if du == l1 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if dw == l1 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if dy == l1 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	if dA == l1 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if dB != l1 {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 27
f:
	m.G0 = C + 16
	m.StepsLeft = b
	return 0
aN:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))))
	da = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	db = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	dc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	dd = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))))
	de = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	df = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	q = 33
	bI = 8
	l = c8 + (c9+(da+(db+(dc+(dd+(de+(df+l*q)*q)*q)*q)*q)*q)*q)*q
	g = g + bI
	B = B - bI
	goto aM
K:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	aG = dm + bO*33
	goto aS
D:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	bO = dl + bN*33
	bP = aF + 1
	goto K
L:
	dk = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bN = dk + bM*33
	aF = aE + 1
	goto D
E:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bM = dj + bL*33
	aE = aD + 1
	goto L
M:
	di = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bL = di + bK*33
	aD = aC + 1
	goto E
F:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bK = dh + bJ*33
	aC = aB + 1
	goto M
aR:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	bJ = dg + l*33
	aB = az - B + 1
	goto F
aO:
	bO = l
	bP = w
	goto K
aP:
	bM = l
	aE = w
	goto L
aQ:
	bK = l
	aC = w
	goto M
G:
	goto aV
aU:
	aI = 0
	goto G
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dr
	goto aX
}
func Fn196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, C, D, E, F, g, i, G, d, H, k, I, l, J, n int32
	var K, o, p, L, q, N, O, P, r, f, Q, s, R, S, T, U int32
	var V, j, W, t, X, Y, Z, h, u, aa, e, ab, v, ac, w, ad int32
	var x, ae, y, z, af, A, ag, ah int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if B&16 != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	g = c + 48
	i = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&134217728 != 0 {
		goto l
	}
	r = q
m:
	if r&2097152 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	s = Q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if U == 1 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if V&8 != 0 {
		goto p
	}
q:
	if l1 == 0 {
		goto r
	}
e:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn3179(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if G == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 26 {
		goto t
	}
	o = d
	p = l
u:
	if p&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	g = g + 16
	i = i - 1
	goto j
s:
	m.StepsLeft = b - 1
	Fn4546(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
t:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if J&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = K
	goto u
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = P
	goto m
n:
	m.StepsLeft = b - 1
	Fn4270(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b
	return
p:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+60))
	t = 4
	X = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = c + W<<(uint(t)%32) + X<<(uint(t)%32) + 48
	u = Y - Z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aa == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w == 26 {
		goto x
	}
	y = e
	z = w
y:
	if z&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	A = u + 1
	if A != 0 {
		h = h + 16
		u = A
		goto v
	}
	goto q
w:
	m.StepsLeft = b - 1
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
x:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if ad&2 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = x
	z = ae
	goto y
r:
	m.StepsLeft = b - 1
	Fn197(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn245(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, c, e, p, t, u, ae, d, g, af, ag, ah, k, ai, aj int32
	var h, ak, D, E, F, G, al, am, an, i, v, w, ao, ap, aq, H int32
	var ar, I, J, as, K, l, f, at, q, au, r, av, L, s, aw, x int32
	var j, N, O, P, Q, y, R, S, T, z, U, V, ax, n, o, W int32
	var A, ay, B, az, aA, X, aB, Y, Z, aa, ab, ac int32
	_, _ = ap, az
	C = 0
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	e = C
	p = C
	t = 8595936
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 7 {
		goto h
	}
	if int32(uint32(l0)>>(uint(p)%32))&1 != 0 {
		goto i
	}
	ac = e
j:
	e = ac
	p = p + 1
	t = t + 4
	goto g
h:
	if e != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	i = an
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
k:
	u = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+ae)+16)) = uint8(u)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == u {
		i = u
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(af) <= uint32(g) {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn4877(m, d, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj & -513
	i = k
	goto a
l:
	i = d
	goto a
e:
	m.StepsLeft = b - 1
	h = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(D) {
		goto m
	}
	E = D
n:
	F = E + 1
	if F != 0 {
		goto o
	}
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		i = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am - 1
	i = h
	goto a
b:
	m.StepsLeft = b
	return 0
m:
	E = g
	goto n
o:
	G = 16
	base.MemoryCopy(m, h+G, d+G, F)
	goto p
i:
	if e == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		l = e
		goto f
	}
	w = v + 2
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ao) <= uint32(w) {
		goto r
	}
	I = e
	J = v
s:
	as = 8236
	*(*uint16)(unsafe.Add(a, uint32(I+J)+16)) = uint16(as)
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = w
	l = K
f:
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f&3 == 0 {
		j = f
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if at == 0 {
		goto t
	}
	q = f + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 0 {
		n = q
		goto d
	}
	r = f + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 0 {
		n = r
		goto d
	}
	L = 3
	s = f + L
	if s&L == 0 {
		j = s
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 0 {
		n = s
		goto d
	}
	x = f + 4
	if x&3 != 0 {
		n = x
		goto d
	}
	j = x
c:
	N = j - 5
	O = j - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	y = O + P
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = y
		goto u
	}
	T = Q
	z = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax != 0 {
		T = V
		z = z + U
		goto v
	}
	n = V
d:
	o = n - f
w:
	if l != 0 {
		goto x
	}
	B = o
y:
	m.StepsLeft = b - 1
	az = Fn4905(m, c+8, B, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = B
	aa = aB
z:
	if o != 0 {
		goto A
	}
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	ac = ab
	goto j
q:
	l = 0
	goto f
r:
	m.StepsLeft = b - 1
	ap = Fn4905(m, c+8, w, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = H
	J = ar
	goto s
t:
	o = 0
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = W + o
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) < uint32(ay) {
		Y = l
		Z = A
		aa = W
		goto z
	}
	B = A
	goto y
A:
	base.MemoryCopy(m, Y+aa+16, f, o)
	goto B
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, d, r, c, s, t, u, v, j, w, x, y, z, A int32
	var B, f, C, D, k, E, F, G, h, H, l, I, J, K, L, N int32
	var O, P, Q, g, R, S, T, U, n, V, W, X, Y, i, o, Z int32
	var aa, ab, ac, ad int32
	var ae, af int64
	_ = ac
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	d = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto f
	}
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	h = Fn4359(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P != F {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if R&64 == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	T = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
b:
	d = d + 36
	goto e
f:
	m.StepsLeft = b - 1
	c = Fn4825(m, 44)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+32))))
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, u, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	ae = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = af
	y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	A = Fn4436(m, q, j, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn314(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if n != 0 {
		goto m
	}
	i = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ac = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, i, Z, aa, ab, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	N = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, I, J, K, L, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d+28)))
	W = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, n, V, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
	goto n
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, f, r, s, N, O, k, l, P, t, n, u, h, i, Q int32
	var v, R, S, w, o, x, p, q, c, y, z, T, A, U, B, V int32
	var W, X, Y, Z, aa, ab, e, ac, ad, C, ae, af, ag, ah, ai, aj int32
	var D, ak, E, al, am, j, F, an, G, H, ao, I, J, ap, K, d int32
	_, _ = N, aa
	L = m.G0
	g = L - 16
	m.G0 = g
	f = -1
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto h
	}
	k = s
i:
	l = *(*int32)(unsafe.Add(a, uint32(r)+16))
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l+(P|k)<<2)))
	if t == -1 {
		goto d
	}
	n = t + l
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if u == l0 {
		p = n
		goto e
	}
	h = n
	i = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(Q != k) != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != R {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn6380(m, i+16, l0+16, v)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		p = h
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == -1 {
		goto d
	}
	o = w + l
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x != l0 {
		h = o
		i = x
		goto j
	}
	p = o
e:
	q = p
k:
	if q == 0 {
		d = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if y&1 == 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	if T == 0 {
		goto l
	}
m:
	if z&1 == 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 == 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto r
	}
s:
	if z&1 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj == e {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ak - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	if D&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == am {
		goto u
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F&64 != 0 {
		d = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if G != 0 {
		d = j
		goto a
	}
	if F&128 == 0 {
		J = j
		goto g
	}
	K = j
v:
	m.StepsLeft = b - 1
	Fn6405(m, l1)
	a = m.M
	b = m.StepsLeft
	d = K
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
h:
	m.StepsLeft = b - 1
	N = Fn4386(m, l0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = O
	goto i
d:
	q = 0
	goto k
l:
	m.StepsLeft = b - 1
	A = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = A
	B = 0
	m.StepsLeft = b - 1
	Fn4405(m, A, 8, B, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return 0
n:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(y)
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	m.StepsLeft = b - 1
	aa = Fn4436(m, Z, Y, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	goto q
g:
	m.StepsLeft = b - 1
	Fn4827(m, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	d = J
	goto a
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H&64 != 0 {
		d = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if I != 0 {
		d = f
		goto a
	}
	if H&128 != 0 {
		K = f
		goto v
	}
	J = f
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ah = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, ae, af, ag, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto w
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	d = 0
	goto a
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, i, j, s, t, u, v, w, x, y, k, z, A, d int32
	var h, f, B, C, l, n, D, E, o, p, q, F, G, r, H, I int32
	var J, K int32
	g = m.G0
	c = g + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&512 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if w&33554431 != 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = x + (y-32)&-16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if z != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	d = A
a:
	h = int32(uint32(i&64) >> 6)
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 8 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+d)))
	if l != 0 {
		goto h
	}
	o = h
i:
	h = o
	f = f + 4
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8494595, g+-32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == -1 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+(j-32)&-16)+8)))
	if t == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8527151, g+-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	d = e
	goto a
b:
	m.StepsLeft = b
	return
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = 0
	if base.B2i32(p&512 == q)|base.B2i32(p&7168 == q) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto m
	}
	r = 8392065
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8390609, g+-48)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto l
g:
	if h == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8465990, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f|base.B2i32(n&4096 == 0) != 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if D&2 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E != 0 {
		goto j
	}
d:
	o = base.B2i32(n&64 == 0) & h
	goto i
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		goto c
	}
	r = 8392074
	goto n
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, H, I, k, l, d, al, am, an, e, J, ao, K, n, o int32
	var p, q, ap, aq, L, N, r, s, t, O, P, ar, as, at, g, au int32
	var av, aw, ax, ay, Q, az, R, S, aA, aB, u, v, aC, T, w, U int32
	var i, j, aD, V, aE, aF, W, x, X, y, Y, aG, z, Z, aa, A int32
	var B, h, aH, aI, aJ, aK, f, ab, aL, ac, C, D, E, F, aM, aN int32
	var ad, ae, G, af, ag, ah, ai, aO, aj, aP, aQ, aR int32
	_ = aA
	ak = m.G0
	c = ak - 160
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if H == 0 {
		goto d
	}
	I = l0 + 16
	k = l4
	l = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if am != an {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e != ao {
		goto a
	}
	K = J + 16
	if K == I {
		goto m
	}
	n = K
	o = I
	p = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	q = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[42]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[42]))))
	if L == N {
		n = n + q
		o = o + q
		p = p - q
		goto n
	}
	r = L - N
e:
	if r != 0 {
		goto a
	}
	s = c + 4
	base.MemoryCopy(m, s, l1, int32(156))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O&7 != 0 {
		goto p
	}
	P = t
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P | O
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn391(m, t, s, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	g = Fn4626(m, at, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn392(m, l2, av, g, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ax&64 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
a:
	R = 4
	k = k + R
	l = l + R
	goto l
d:
	if l3 != 0 {
		goto r
	}
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aG == 2 {
		goto t
	}
	z = 92
u:
	if z != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if Z == 0 {
		goto f
	}
	aa = l0 + 16
	A = l4
	B = Z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aH != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aI == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ != aK {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if f != aL {
		goto c
	}
	ac = ab + 16
	if ac == aa {
		goto y
	}
	C = ac
	D = aa
	E = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto A
	}
	F = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[42]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[42]))))
	if ad == ae {
		C = C + F
		D = D + F
		E = E - F
		goto z
	}
	G = ad - ae
g:
	if G != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag&7 != 0 {
		goto B
	}
	ah = af
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah | ag
c:
	ai = 4
	A = A + ai
	B = B + ai
	goto x
m:
	r = 0
	goto e
o:
	r = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto e
p:
	P = t & -8
	goto q
b:
	m.StepsLeft = b
	return
h:
	m.G0 = c + 160
	m.StepsLeft = b
	return
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto D
	}
	u = S
E:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	T = *(*int32)(unsafe.Add(a, uint32(v+(aC|u)<<2)))
	if T == -1 {
		goto i
	}
	w = T + v
	U = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if U == l0 {
		y = w
		goto j
	}
	i = w
	j = U
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aD != u) != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V != aE {
		goto k
	}
	m.StepsLeft = b - 1
	aF = Fn6380(m, j+16, l0+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		y = i
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W == -1 {
		goto i
	}
	x = W + v
	X = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if X != l0 {
		i = x
		j = X
		goto F
	}
	y = x
j:
	Y = y
G:
	if Y != 0 {
		goto h
	}
	goto s
D:
	m.StepsLeft = b - 1
	aA = Fn4386(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = aB
	goto E
i:
	Y = 0
	goto G
t:
	z = 156
	goto u
v:
	base.MemoryCopy(m, c+4, l1, z)
	goto w
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = c + 4
	m.StepsLeft = b - 1
	Fn391(m, aO, aj, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn392(m, l2, aQ, l0, aj)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto h
y:
	G = 0
	goto g
A:
	G = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto g
B:
	ah = af & -8
	goto C
}
func Fn433(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, t, u, v, T, U, k, w, V, W, l, x, y, X, Y int32
	var Z, z, A, g, B, C, aa, e, n, D, ab, E, o, F, h, i int32
	var ac, G, ad, ae, H, p, I, q, r, J, c, af, K, L, ag, N int32
	var ah, ai, O, aj, ak, al, am, an, ao, ap, f, aq, ar, as, P, at int32
	var au, av, aw, ax, j, s, Q, R, ay int32
	S = m.G0
	d = S - 32
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(t) {
		goto i
	}
	if t == 0 {
		goto j
	}
	k = l0 + 48
	w = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch V - w {
	case 0:
		l = 0
		x = w
		goto d
	default:
	case 3:
		goto k
	}
	y = 1
	m.StepsLeft = b - 1
	X = Fn685(m, k, d+12, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		s = y
		Q = 9
		R = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = Z
	A = 0
l:
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	if A|base.B2i32(g == z) != 0 {
		j = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if B == 0 {
		goto m
	}
	c = B
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if af == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == aq {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	P = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	av = Fn4564(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, _consts[43])) = ax
	j = g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, Q, s, 0, s, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto p
i:
	u = 1
	v = 0
	m.StepsLeft = b - 1
	Fn660(m, v, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		s = v
		Q = u
		R = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
j:
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	j = U
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	z = l
	A = x
	goto l
k:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = W
	x = 0
	goto d
m:
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	e = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	n = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n+(D|ab)<<2)))
	if E == -1 {
		goto f
	}
	o = E + n
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F == e {
		q = o
		goto g
	}
	h = o
	i = F
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != D) != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != ad {
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn6380(m, i+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		q = h
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == -1 {
		goto f
	}
	p = H + n
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I != e {
		h = p
		i = I
		goto q
	}
	q = p
g:
	r = q
r:
	if r == 0 {
		j = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[44])) = J
	c = J
	goto n
f:
	r = 0
	goto r
o:
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	if K == 0 {
		goto s
	}
	O = K
t:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	al = Fn4436(m, O, ak, d+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(ap)
	goto b
s:
	m.StepsLeft = b - 1
	L = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = L
	N = 0
	m.StepsLeft = b - 1
	Fn4405(m, L, 8, N, N)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	O = ai
	goto t
}
func Fn449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, e, X, y, Y, j, Z, aa, z, A, ab, B, C, D, E int32
	var ac, c, f, ad, ae, F, af, ag, ah, ai, g, k, aj, G, H, ak int32
	var al, I, l, J, am, an, d, ao, ap, K, aq, ar, as, L, N, n int32
	var o, p, q, at, au, O, P, r, Q, s, h, av, aw, R, ax, ay int32
	var az, aA, S, T, t, u, v, w, aB, aC, U, V, x int32
	i = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto k
	}
	j = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 6 {
		goto l
	}
	z = 2
	m.StepsLeft = b - 1
	A = Fn678(m, j, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto d
	}
	B = j
	C = 4
	D = z
	E = 9
m:
	m.StepsLeft = b - 1
	Fn661(m, E, D, 0, C, B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	f = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ad - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 34, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	y = 2
	m.StepsLeft = b - 1
	Fn660(m, y, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		B = i
		C = i
		D = i
		E = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
l:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	c = aa
	goto d
e:
	m.StepsLeft = b - 1
	k = Fn4403(m, g+44, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 0 {
		goto p
	}
	if G == 8 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, _consts[45]))
	if g != az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA != 8 {
		goto c
	}
	S = c + 16
	T = 8490563
	if S == T {
		goto r
	}
	t = S
	u = T
	v = 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto t
	}
	w = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[42]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[42]))))
	if U == V {
		t = t + w
		u = u + w
		v = v - w
		goto s
	}
	x = U - V
f:
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	g = ai
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn3112(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if F != 0 {
		g = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	H = 3
	if G == 8 {
		l = H
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ak&4 == 0 {
		l = H
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if al == g {
		goto u
	}
	I = 2
v:
	l = I
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto b
u:
	I = 3
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	am = *(*int32)(unsafe.Add(a, uint32(J)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+60))
	m.StepsLeft = b - 1
	d = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, e+12, c, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ap&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	K = 2
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
	if aq != ar {
		s = K
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as != 8 {
		s = K
		goto h
	}
	L = c + 16
	N = 8490563
	if L == N {
		goto w
	}
	n = L
	o = N
	p = 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto y
	}
	q = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[42]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[42]))))
	if O == P {
		n = n + q
		o = o + q
		p = p - q
		goto x
	}
	r = O - P
i:
	if r != 0 {
		goto z
	}
	Q = 3
A:
	s = Q
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if av&64 != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4323(m, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
w:
	r = 0
	goto i
y:
	r = 0
	goto i
z:
	Q = 2
	goto A
r:
	x = 0
	goto f
t:
	x = 0
	goto f
}
func Fn464(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, y, b, p, q, z, r, A, e, s, B, C, f, t, u, D int32
	var g, E, F, v, G, H, I, h, i, j, k, l, J, K, n, L int32
	var w, N, O, P, Q, R, S, x, T, o, U, V int32
	_, _ = O, Q
	d = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 30719
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if uint32(p-3) <= 4294967293 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 1 {
		goto h
	}
	s = l0 + 48
	m.StepsLeft = c - 1
	B = Fn696(m, s, b+32, b+12, b+4)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto i
	}
	t = 13
j:
	if f != 0 {
		goto k
	}
	u = 9
l:
	h = 1
	i = t
	j = u
	k = s
	l = f
d:
	m.StepsLeft = c - 1
	Fn661(m, j, h, l, i, k)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return
b:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if K == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	w = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if w&65280 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
f:
	m.StepsLeft = c - 1
	O = Fn408(m, 11295872, 11295832)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Q = Fn408(m, 11295888, 11295840)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[46])) = x
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[48])) = T
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	if x&65280 != 0 {
		goto n
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[49])) = V
	goto e
g:
	q = 1
	m.StepsLeft = c - 1
	Fn660(m, q, 2)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		r = 0
		h = r
		i = r
		j = q
		k = d
		l = d
		goto d
	}
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn697(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 1 {
		goto b
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto p
	}
	v = 2
	m.StepsLeft = c - 1
	G = Fn685(m, g, b+8, v)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = v
	i = 0
	j = 9
	k = g
	l = I
	goto d
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto c
i:
	t = 0
	goto j
k:
	u = 11
	goto l
p:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	goto e
n:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	goto o
}
func Fn553(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, C, d, c, e, s, o, D, t, u, E, h, p, v, F, G int32
	var H, I, i, J, K, L, N, O, P, j, w, Q, R, S, T, x int32
	var y, f, k, U, V, W, X, z, Y, Z, A, B, aa, l, q, ab int32
	var ac, ad, ae, n, af, ag, ah, ai, aj, ak, g int32
	var al, am int64
	r = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c&33554431 == r {
		g = r
		goto b
	}
	if c&262144 != 0 {
		goto c
	}
	e = c & 262143
	if e != 0 {
		goto e
	}
	s = 0
f:
	if s != 0 {
		goto c
	}
	if base.B2i32(e&(e-1) == 0)|base.B2i32(e == 12)|base.B2i32(e == 1022) != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	o = Fn580(m, 144)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c&4194304 != 0 {
		goto h
	}
	if c&16777216 == 0 {
		j = o
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	if J&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	L = Fn563(m, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn585(m, o, L)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
d:
	w = 12
	if c&w != w {
		goto k
	}
	m.StepsLeft = a - 1
	Q = Fn564(m, 12)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn585(m, j, Q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = S
	y = c & 262131
l:
	f = 1
	k = x
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 262142 < uint32(f) {
		g = k
		goto b
	}
	if f&y != 0 {
		goto n
	}
	z = k
o:
	f = f << 1
	k = z
	goto m
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
g:
	if c&524288 != 0 {
		goto p
	}
	if c&16777216 != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	aj = Fn564(m, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto b
e:
	s = c & 29360128
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = t + 4
	E = *(*int32)(unsafe.Add(b, uint32(t)))
	h = u
	p = o
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u+E<<3) <= uint32(h) {
		j = p
		goto d
	}
	al = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = al
	v = 8
	m.StepsLeft = a - 1
	F = Fn553(m, d+v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn585(m, p, F)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = h + v
	p = H
	goto r
i:
	K = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = K + 1
	goto j
k:
	x = j
	y = c & 262143
	goto l
n:
	m.StepsLeft = a - 1
	U = Fn564(m, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn585(m, k, U)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = W
	goto o
p:
	m.StepsLeft = a - 1
	Y = Fn580(m, 145)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = A + 4
	aa = *(*int32)(unsafe.Add(b, uint32(A)))
	l = B
	q = Y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(B+aa<<3) <= uint32(l) {
		g = q
		goto b
	}
	am = *(*int64)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(d))) = am
	m.StepsLeft = a - 1
	ab = Fn553(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn585(m, q, ab)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = l + 8
	q = ad
	goto s
q:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n)+4)))
	if af&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	ah = Fn563(m, n)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto b
t:
	ag = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = ag + 1
	goto u
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, r, e, O, f, P, Q, s, R, t, u, v, w, S, T int32
	var U, V, W, X, x, c, g, y, h, Y, i, Z, aa, z, ab, A int32
	var B, C, D, ac, ad, ae, j, E, k, af, l, ag, ah, F, ai, G int32
	var H, I, J, aj, ak, al, K, am, an, ao, n, ap, o, aq, p, ar int32
	var as, at, L, q, au, av int32
	var aw int64
	_, _, _, _ = P, Z, ag, ar
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if N != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if W != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = E + 3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(af) {
		G = j
		H = k
		I = E
		goto g
	}
	l = k
h:
	m.StepsLeft = b - 1
	ag = Fn4905(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = F
	H = l
	I = ai
g:
	J = G + I
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(J)+18)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = H
	K = 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn600(m, l0, am, l2+K)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn601(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto i
	}
	p = K
j:
	m.StepsLeft = b - 1
	ar = Fn4905(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = at
	q = p
k:
	au = 125
	*(*uint8)(unsafe.Add(a, uint32(L+q+15))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = q
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = r + 9
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(O) {
		t = d
		u = e
		v = r
		goto m
	}
	f = e
n:
	m.StepsLeft = b - 1
	P = Fn4905(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = s
	u = f
	v = R
m:
	w = t + v
	S = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(S)
	aw = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aw
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = u
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn609(m, l0, U, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	f = 9
	goto n
a:
	m.StepsLeft = b
	return
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	x = X & 1
	if x != 0 {
		goto o
	}
	c = 12
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto q
	}
	i = c
r:
	m.StepsLeft = b - 1
	Z = Fn4905(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = i
	B = z
	C = ab
s:
	if c != 0 {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	Fn596(m, l0, ad, 0, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
o:
	c = 9
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = y + c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(Y) {
		A = h
		B = g
		C = y
		goto s
	}
	i = h
	goto r
t:
	if x != 0 {
		goto v
	}
	D = 8578942
w:
	base.MemoryCopy(m, B+C+16, D, c)
	goto u
v:
	D = 8579110
	goto w
f:
	l = 3
	goto h
i:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(aq) {
		L = n
		q = o
		goto k
	}
	p = o
	goto j
}
func Fn628(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var d, w, x, y, z, A, B, C, D, E, F, G, H, I, c, J int32
	var K, e, L int32
	var N, O, P, Q, R, S int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[54])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, _consts[57])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[58])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, _consts[59])) = k
	m.StepsLeft = b - 1
	Fn412(m, 11202028)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, _consts[60])) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, _consts[61])) = O
	m.StepsLeft = b - 1
	Fn412(m, 11202064)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, _consts[62])) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, _consts[63])) = Q
	m.StepsLeft = b - 1
	Fn525(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn524(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[64])) = q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, _consts[65])) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, _consts[66])) = S
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, _consts[67])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[68])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, _consts[69])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if d == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, _consts[71])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, _consts[72])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, _consts[70])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, _consts[73])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, _consts[74])) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[75])) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[76])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, _consts[77])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, _consts[78])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, _consts[79])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, _consts[80])) = I
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	e = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	goto e
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, w, c, u, o, x, d, e, y, S, z, A, T, B, h, p int32
	var U, C, v, D, E, g, k, q, f, F, V, G, H, W, I, i int32
	var r, J, l, j, n, s, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, K, ai, L, aj, ak, N, al, O, t, am, P, Q int32
	_, _, _, _ = X, aa, ac, af
	R = m.G0
	w = 16
	c = R - w
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + w
	x = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = o + x
	if l3 != 0 {
		goto j
	}
	e = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(e) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch S - 10 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	e = e + 1
	goto k
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return Q
e:
	Q = 1
	goto d
f:
	E = C
	g = v
	k = v
	q = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(d) < uint32(g)) != 0 {
		goto g
	}
	f = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(f) {
		goto q
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch V - 10 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
	f = f + 1
	goto p
j:
	C = o
	v = o
	D = 0
	goto f
t:
	if h == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = h
	v = h + U
	D = 1
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	goto t
m:
	h = e
	p = 1
	goto a
l:
	y = 0
	h = y
	p = y
	goto a
n:
	z = 1
	A = e + z
	if uint32(d) <= uint32(A) {
		h = e
		p = z
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T == 10 {
		goto u
	}
	B = 1
v:
	h = e
	p = B
	goto a
u:
	B = 2
	goto v
w:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k - P - 16
	goto e
g:
	goto w
x:
	if i != 0 {
		goto y
	}
	J = d
z:
	if l4 != 0 {
		goto A
	}
	l = i
B:
	j = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = g + j
	if base.B2i32(n == l)|base.B2i32(uint32(l1) <= uint32(j)) == 0 {
		goto D
	}
	if n == d {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto E
	}
	O = u + x + 16 - g
F:
	t = O - j
	if t != 0 {
		goto G
	}
H:
	E = l
	g = g + t + j
	k = k + t
	q = q + 1
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	goto x
r:
	i = f
	r = 1
	goto b
q:
	F = 0
	i = F
	r = F
	goto b
s:
	G = 1
	H = f + G
	if uint32(d) <= uint32(H) {
		i = f
		r = G
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if W == 10 {
		goto I
	}
	I = 1
J:
	i = f
	r = I
	goto b
I:
	I = 2
	goto J
y:
	J = i
	goto z
A:
	l = J
	goto B
h:
	j = j + 1
	goto C
D:
	if n != d {
		goto K
	}
L:
	X = 11294912
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = Y + q
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	aa = Fn519(m, Z, 0, 8570592, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ah == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ai - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4827(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	Q = N
	goto d
N:
	if l2 == 0 {
		goto O
	}
	if s != 9 {
		goto h
	}
P:
	ac = 11294912
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = ad + q
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	af = Fn498(m, ae, 8500754, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto M
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(s == 9)|base.B2i32(s == 32) != 0 {
		goto N
	}
	goto L
c:
	m.StepsLeft = b
	return 0
O:
	if s == 32 {
		goto P
	}
	goto h
E:
	O = al + (l - g)
	goto F
G:
	base.MemoryCopy(m, k, n, t)
	goto H
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, o, p, A, B, q, C, k, D, r, E, F, G, H, f int32
	var g, l, s, I, J, K, L, N, O, t, P, Q, R, d, e, S int32
	var u, v, T, w, h, U, V, W, X, n, Y, Z, aa, x, ab, y int32
	var ac, i, ad, ae, af, j int32
	var ag, ah, ai int64
	z = m.G0
	c = z - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o&262143 != 1022 {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if q&65280 != 0 {
		goto i
	}
j:
	r = -1
	m.StepsLeft = b - 1
	E = Fn3103(m, c, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto k
	}
	H = m.G0
	f = H - 16
	m.G0 = f
	g = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(l)>>(uint(s)%32))&g != 0 {
		i = g
		goto b
	}
	if base.B2i32(l&29392896 == 0)|base.B2i32(s != 8) != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+28)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	m.StepsLeft = b - 1
	L = Fn3139(m, I, f+8, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		i = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = O
m:
	m.StepsLeft = b - 1
	P = Fn3130(m, t, c, 1, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		i = g
		goto b
	}
	R = m.G0
	d = R - 32
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	m.StepsLeft = b - 1
	e = Fn4662(m, d+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 10 {
		goto n
	}
	w = c
	h = u
o:
	if h == 0 {
		goto p
	}
	if h == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	X = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	n = X
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	Fn4373(m, 8530641, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	i = 0
b:
	m.G0 = f + 16
	if i == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ai = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	j = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
f:
	p = o & 33554431
	goto g
h:
	m.StepsLeft = b - 1
	A = Fn3103(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		j = A
		goto d
	}
a:
	m.StepsLeft = b
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = r
	goto d
l:
	t = l
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	h = T
	goto o
p:
	n = 8463158
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	n = W + 16
	goto e
r:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = r
	goto d
}
func Fn707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, h, f, G, p, k, H, I, J, q, r, K, s, t, u int32
	var L, v, N, O, w, l, P, c, d, x, Q, n, y, z, R, A int32
	var S, B, C, i, j, D, o, E, T, U, e int32
	var V, W int64
	g = 0
	F = m.G0
	h = F - 16
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&268435539 != 0 {
		goto f
	}
	if f&4096 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn703(m, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if f&1 != 0 {
		k = 8531413
		goto d
	}
	if f&2 != 0 {
		k = 8527953
		goto d
	}
	if f&268435456 != 0 {
		goto g
	}
	p = 8528167
h:
	k = p
d:
	m.StepsLeft = b - 1
	Fn4371(m, 0, k, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
	goto a
g:
	p = 8529544
	goto h
b:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if q == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	T = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	e = g
	goto a
i:
	m.StepsLeft = b - 1
	r = Fn4263(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 0 {
		e = g
		goto a
	}
	t = r + 32
	u = s << 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if L&2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if v == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	O = *(*int32)(unsafe.Add(a, uint32(N+v)))
	w = O
j:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 1 {
		goto k
	}
	i = l
	j = t
	D = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = W
	o = 16
	E = D - o
	if E != 0 {
		i = i + o
		j = j + o
		D = E
		goto l
	}
	e = g
	goto a
e:
	w = l1 + 32
	goto j
k:
	c = l
	d = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	Q = *(*int32)(unsafe.Add(a, uint32(c+x)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(d+y))) = z
	*(*int32)(unsafe.Add(a, uint32(d+x))) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if z&65280 != 0 {
		goto n
	}
o:
	A = 12
	S = *(*int32)(unsafe.Add(a, uint32(c+A)))
	*(*int32)(unsafe.Add(a, uint32(d+A))) = S
	B = 16
	C = c + B
	if C != l+u {
		c = C
		d = d + B
		goto m
	}
	e = g
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	goto o
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, k, h, D, i, p, q, E, l, v, j, F, r, s, w, x int32
	var f, n, G, H, y, g, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, o, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, d, t, ap, z, aq, e int32
	var c, A, u, B float64
	C = m.G0
	k = C - 16
	m.G0 = k
	h = -1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch D - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	case 8:
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+184))
	m.StepsLeft = b - 1
	Fn4372(m, al, l1, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = h
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return e
b:
	if d == 0 {
		e = h
		goto c
	}
	t = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap == t {
		e = t
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aq + 1
	e = t
	goto c
e:
	m.StepsLeft = b - 1
	an = Fn4437(m, l0, i, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto b
h:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	if ag != 0 {
		e = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	ai = Fn4437(m, l0, ah, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	goto b
l:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto o
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto p
	}
	o = base.I32_trunc_sat_f64_s(c)
f:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto q
	}
g:
	ac = *(*int32)(unsafe.Add(a, _consts[84]))
	if ac != 0 {
		e = h
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn4453(m, l0, o, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = ad
	goto b
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn4453(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto b
j:
	m.StepsLeft = b - 1
	U = Fn4453(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto b
i:
	m.StepsLeft = b - 1
	S = Fn4453(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto b
n:
	m.StepsLeft = b - 1
	Fn3162(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	if N != 0 {
		e = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	Q = Fn4453(m, l0, P, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
m:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p <= 47 {
		goto r
	}
s:
	l = i + 16
	v = k + 12
	j = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	r = base.B2i32(F == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(l+r))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		g = j
		goto d
	}
	w = q - r
	x = 10
	if base.B2i32(x < w)|base.B2i32(w == x)&base.B2i32(51 <= s) != 0 {
		g = j
		goto d
	}
	f = s - 48
	n = r + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	if q == n {
		goto u
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	y = (H - 48) & 255
	if 9 < uint32(y) {
		g = j
		goto d
	}
	f = f*10 + y
	n = n + 1
	goto t
r:
	if p != 45 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((E-58)&255) < 246 {
		goto e
	}
	goto s
v:
	if g == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	J = Fn4453(m, l0, I, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto b
d:
	goto v
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if G == 45 {
		goto w
	}
	if f < 0 {
		g = j
		goto d
	}
x:
	g = 1
	goto d
w:
	if f-1 < 0 {
		g = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - f
	goto x
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	goto f
p:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), A)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto y
	}
	B = u
z:
	o = base.I32_trunc_sat_f64_u(B)
	goto f
y:
	B = base.F64_add(base.F64_ceil(u), A)
	goto z
q:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, f, a3, q, a4, r, a5, Z, s, a6, F, g, aa, ab, ac, ad int32
	var G, ae, af, ag, H, ah, ai, a7, k, aj, a8, a9, ba, e, bb, t int32
	var bc, u, bd, ak, v, be, I, h, al, am, an, ao, J, ap, aq, ar int32
	var K, as, at, bf, l, au, bg, bh, bi, av, L, aw, N, d, w, O int32
	var ax, ay, az, bj, P, aA, bk, x, bl, y, bm, aB, z, bn, Q, i int32
	var aC, aD, aE, aF, R, aG, aH, aI, S, aJ, aK, bo, n, aL, bp, aM int32
	var bq, br, bs, aN, T, bt, bu, c, A, bv, aO, aP, bw, o, bx, B int32
	var by, C, bz, aQ, D, bA, U, j, aR, aS, aT, aU, V, aV, aW, aX int32
	var W, aY, aZ, bB, p, a0, a1, a2, bC, bD, bE, E, bF, bG int32
	var X int64
	if l2 == 0 {
		goto l
	}
	av = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = av
	L = av
j:
	aw = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aw
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = L
	X = *(*int64)(unsafe.Add(b, uint32(l1)+4))
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = X
	N = base.I32_wrap_i64(int64(uint64(X) >> 32))
	if N&8388608 == aw {
		E = N
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = N & -8388609
	d = base.I32_wrap_i64(X)
	w = 1
	O = 12
	ax = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 124
	m.StepsLeft = a - 1
	az = Fn6385(m, ax, ay)
	b = m.M
	a = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if bj == ay {
		goto n
	}
	P = 0
o:
	if P != 0 {
		goto p
	}
	if w == 1 {
		goto q
	}
	m.StepsLeft = a - 1
	T = Fn4825(m, O)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(b, uint32(T))) = w
	bu = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = bu&-29622273 | 4456448
	c = d
	A = T + 8
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, _consts[39]))
	aO = 124
	m.StepsLeft = a - 1
	aP = Fn6385(m, c, aO)
	b = m.M
	a = m.StepsLeft
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if bw == aO {
		goto s
	}
	o = 0
t:
	if o != 0 {
		goto u
	}
	if c&3 == 0 {
		j = c
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bx == 0 {
		goto v
	}
	B = c + 1
	if B&3 == 0 {
		j = B
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if by == 0 {
		p = B
		goto c
	}
	C = c + 2
	if C&3 == 0 {
		j = C
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bz == 0 {
		p = C
		goto c
	}
	aQ = 3
	D = c + aQ
	if D&aQ == 0 {
		j = D
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bA == 0 {
		p = D
		goto c
	}
	U = c + 4
	if U&3 != 0 {
		p = U
		goto c
	}
	j = U
b:
	aR = j - 5
	aS = j - 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = 4
	aU = aR + aT
	V = aS + aT
	aV = *(*int32)(unsafe.Add(b, uint32(V)))
	aW = -2139062144
	if (16843008-aV|aV)&aW == aW {
		aR = aU
		aS = V
		goto w
	}
	aX = aU
	W = V
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = 1
	aZ = aX + aY
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bB != 0 {
		aX = aZ
		W = W + aY
		goto x
	}
	p = aZ
c:
	a0 = p - c
y:
	a1 = a0
z:
	m.StepsLeft = a - 1
	a2 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, 1)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4378(m, a2)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(A))) = 16777216
	*(*int32)(unsafe.Add(b, uint32(A-4))) = a2
	if o != 0 {
		c = o + 1
		A = A + 8
		goto r
	}
	bE = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	E = bE
k:
	if E&2097152 != 0 {
		goto A
	}
B:
	m.StepsLeft = a
	return
l:
	Y = 0
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f&3 == Y {
		g = f
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if a3 == 0 {
		goto C
	}
	q = f + 1
	if q&3 == 0 {
		g = q
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if a4 == 0 {
		k = q
		goto e
	}
	r = f + 2
	if r&3 == 0 {
		g = r
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a5 == 0 {
		k = r
		goto e
	}
	Z = 3
	s = f + Z
	if s&Z == 0 {
		g = s
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a6 == 0 {
		k = s
		goto e
	}
	F = f + 4
	if F&3 != 0 {
		k = F
		goto e
	}
	g = F
d:
	aa = g - 5
	ab = g - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(b, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto D
	}
	ag = ad
	H = G
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = 1
	ai = ag + ah
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if a7 != 0 {
		ag = ai
		H = H + ah
		goto E
	}
	k = ai
e:
	aj = k - f
F:
	a8 = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, f, aj, 1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a9
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e == 0 {
		L = Y
		goto j
	}
	if e&3 == 0 {
		h = e
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bb == 0 {
		goto G
	}
	t = e + 1
	if t&3 == 0 {
		h = t
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if bc == 0 {
		l = t
		goto g
	}
	u = e + 2
	if u&3 == 0 {
		h = u
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bd == 0 {
		l = u
		goto g
	}
	ak = 3
	v = e + ak
	if v&ak == 0 {
		h = v
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if be == 0 {
		l = v
		goto g
	}
	I = e + 4
	if I&3 != 0 {
		l = I
		goto g
	}
	h = I
f:
	al = h - 5
	am = h - 4
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = 4
	ao = al + an
	J = am + an
	ap = *(*int32)(unsafe.Add(b, uint32(J)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = J
		goto H
	}
	ar = ao
	K = J
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = 1
	at = ar + as
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bf != 0 {
		ar = at
		K = K + as
		goto I
	}
	l = at
g:
	au = l - e
J:
	bg = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, e, au, 1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = bh
	goto j
C:
	aj = 0
	goto F
a:
	m.StepsLeft = a
	return
G:
	au = 0
	goto J
n:
	P = az
	goto o
p:
	aA = 1
	w = w + aA
	O = O + 8
	ax = P + aA
	goto m
q:
	if d&3 == 0 {
		i = d
		goto h
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bk == 0 {
		goto K
	}
	x = d + 1
	if x&3 == 0 {
		i = x
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bl == 0 {
		n = x
		goto i
	}
	y = d + 2
	if y&3 == 0 {
		i = y
		goto h
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bm == 0 {
		n = y
		goto i
	}
	aB = 3
	z = d + aB
	if z&aB == 0 {
		i = z
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bn == 0 {
		n = z
		goto i
	}
	Q = d + 4
	if Q&3 != 0 {
		n = Q
		goto i
	}
	i = Q
h:
	aC = i - 5
	aD = i - 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 4
	aF = aC + aE
	R = aD + aE
	aG = *(*int32)(unsafe.Add(b, uint32(R)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = R
		goto L
	}
	aI = aF
	S = R
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 1
	aK = aI + aJ
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bo != 0 {
		aI = aK
		S = S + aJ
		goto M
	}
	n = aK
i:
	aL = n - d
N:
	bp = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	aM = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, aL, 1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4378(m, aM)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = aM
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aN = bs | 16777216
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = aN
	E = aN
	goto k
K:
	aL = 0
	goto N
s:
	o = aP
	goto t
u:
	a1 = o - c
	goto z
v:
	a0 = 0
	goto y
A:
	bF = *(*int32)(unsafe.Add(b, _consts[10]))
	bG = *(*int32)(unsafe.Add(b, uint32(bF)+256))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = E | 16777344
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = bG
	goto B
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, e, z, b, A, q, c, p, B, i, C, D, f, E, r, s int32
	var F, G, l, H, I, j, J, K, g, L, t, u, v, w, N, O int32
	var n, x, P, o, Q, y, h int32
	if l1 != 10 {
		goto h
	}
	switch l2 {
	case 0:
		h = l2
		goto a
	case 1:
		goto i
	default:
	}
h:
	h = -2
a:
	m.StepsLeft = d
	return h
i:
	k = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z&1 != 0 {
		h = k
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = A & 64
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) <= uint32(p) {
		goto j
	}
	if q != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 1 {
		goto c
	}
	m.StepsLeft = d - 1
	j = Fn4889(m, b, 1, c, 24)
	a = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if j == 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K & -513
	n = j
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	x = c - p
	if x != 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	o = P
e:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(o+Q)+16)) = uint8(y)
	m.StepsLeft = d
	return y
j:
	if q != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 1 {
		goto f
	}
	m.StepsLeft = d - 1
	i = Fn4889(m, b, 1, c, 24)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if i == 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D & -513
	l = i
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(H) <= uint32(c) {
		o = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	o = l
	goto e
f:
	m.StepsLeft = d - 1
	f = Fn4884(m, c&-8+24)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = c + 1
	if r != 0 {
		goto m
	}
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F&64 != 0 {
		l = f
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G - 1
	l = f
	goto g
b:
	m.StepsLeft = d
	return 0
m:
	s = 16
	base.MemoryCopy(m, f+s, b+s, r)
	goto n
c:
	m.StepsLeft = d - 1
	g = Fn4884(m, c&-8+24)
	a = m.M
	d = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if g == 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < uint32(t) {
		goto o
	}
	u = t
p:
	v = u + 1
	if v != 0 {
		goto q
	}
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N&64 != 0 {
		n = g
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O - 1
	n = g
	goto d
o:
	u = c
	goto p
q:
	w = 16
	base.MemoryCopy(m, g+w, b+w, v)
	goto r
k:
	base.MemoryFill(m, n+p+16, int32(0), x)
	goto l
}
func Fn1096(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, P, c, p, q, Q, i, R, S, r, s, T, f, j, k, U int32
	var V, t, u, v, W, X, w, x, y, z, A, B, C, Y, l, Z int32
	var n, aa, d, ab, ac, g, ad, ae, af, D, E, e, ag, F, ah, ai int32
	var aj, ak, al, am, h, G, H, I, an, ao, ap, J, aq int32
	var ar, as, at, K, L, N, au, O int64
	o = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto f
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn678(m, i, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto d
	}
	w = i
	x = r
	y = 4
h:
	z = 9
	A = w
	B = y
	C = x
i:
	m.StepsLeft = b - 1
	Fn661(m, z, C, 0, B, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn955(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = n
	if l == 0 {
		goto k
	}
	ac = m.G0
	g = ac - 16
	m.G0 = g
	m.StepsLeft = b - 1
	ad = Fn6225(m, g)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto l
	}
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	K = at
m:
	m.G0 = g + 16
	L = K
n:
	m.StepsLeft = b - 1
	Fn937(m, d, L)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	if D != 0 {
		goto o
	}
	E = 9024116
p:
	m.StepsLeft = b - 1
	e = Fn1016(m, f+16, af, c+8, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	Fn965(m, F)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1036(m, e, d, 2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn953(m, e, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = c + 12
	N = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if uint64(N-2147483648) <= 18446744069414584319 {
		goto r
	}
	if h != 0 {
		goto s
	}
	O = N
t:
	H = base.I32_wrap_i64(O)
u:
	I = H
v:
	m.StepsLeft = b - 1
	Fn956(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn956(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
x:
	l = 0
	goto c
f:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, q, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		z = q
		A = o
		B = 0
		C = o
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	j = 1
	if p == j {
		l = j
		goto c
	}
	k = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch U - 1 {
	case 0:
		t = 0
		u = j
		goto e
	default:
	case 3:
		goto y
	}
	v = 2
	m.StepsLeft = b - 1
	W = Fn685(m, k, c+4, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto x
	}
	w = k
	x = v
	y = 1
	goto h
g:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	f = S
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	l = u
	goto c
y:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	t = V
	u = 0
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ar = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	L = ar
	goto n
l:
	m.StepsLeft = b - 1
	as = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	K = as
	goto m
o:
	E = D
	goto p
q:
	m.StepsLeft = b - 1
	Fn956(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn956(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	G = 0
	if h == G {
		H = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	I = 0
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	au = *(*int64)(unsafe.Add(a, uint32(e)+176))
	O = au
	goto t
w:
	J = 0
	m.StepsLeft = b - 1
	Fn6150(m, J, 2, 8441095, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, d, o, p, e, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, f, R, S, T, g, h, U, V int32
	var W, X, Y, Z, aa, ab, ac, i int64
	_, _, _, _, _, _, _, _, _, _, _ = l, r, u, x, A, D, G, J, O, R, U
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k == 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(W)
	m.StepsLeft = c - 1
	r = Fn4444(m, l1, 8394933, 1, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(X)
	m.StepsLeft = c - 1
	u = Fn4444(m, l1, 8461863, 1, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Y)
	m.StepsLeft = c - 1
	x = Fn4444(m, l1, 8517286, 1, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Z)
	m.StepsLeft = c - 1
	A = Fn4444(m, l1, 8469514, 1, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aa)
	m.StepsLeft = c - 1
	D = Fn4444(m, l1, 8467965, 1, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ab)
	m.StepsLeft = c - 1
	G = Fn4444(m, l1, 8432874, 1, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int64)(unsafe.Add(a, uint32(I)+48))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_div(base.F64_convert_i64_s(ac), float64(1e+06))
	m.StepsLeft = c - 1
	J = Fn4444(m, l1, 8475784, 1, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	m.StepsLeft = c - 1
	O = Fn4444(m, l1, 8402475, 6, b)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(Q)+72))
	if i != -9999999 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	m.StepsLeft = c - 1
	R = Fn4444(m, l1, 8412745, 4, b)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto e
	}
	g = 2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = 8470836
g:
	m.StepsLeft = c - 1
	U = Fn4444(m, l1, h, 11, b)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	m.StepsLeft = c - 1
	l = Fn4444(m, l1, 8470836, 11, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	e = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	h = 8470904
	goto g
a:
	m.StepsLeft = c
	return
h:
	e = 6
	goto i
c:
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(i)
	f = 4
	goto d
e:
	g = 3
	goto f
}
func Fn1268(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, x, y, n, z, o, i, d, A, B, p, C, q, j, e int32
	var D, E, r, F, s, k, f, G, H, t, I, u, l, g, J, K int32
	var v, L, w int32
	if l0 != 0 {
		goto g
	}
	h = 944
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	if c != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
	o = 11291588
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if l0 != 0 {
		goto m
	}
	i = 936
n:
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	if d != 0 {
		goto o
	}
p:
	if l0 != 0 {
		goto q
	}
	q = 11291580
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if l0 != 0 {
		goto s
	}
	j = 912
t:
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	if e != 0 {
		goto u
	}
v:
	if l0 != 0 {
		goto w
	}
	s = 11291556
x:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if l0 != 0 {
		goto y
	}
	k = 920
z:
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	if f != 0 {
		goto A
	}
B:
	if l0 != 0 {
		goto C
	}
	u = 11291564
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if l0 != 0 {
		goto E
	}
	l = 984
F:
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	if g != 0 {
		goto G
	}
H:
	if l0 != 0 {
		goto I
	}
	w = 11291628
J:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b
	return
g:
	h = 808
	goto h
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = 0
	goto j
a:
	m.StepsLeft = b
	return
k:
	o = 11291452
	goto l
m:
	i = 800
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = 0
	goto p
q:
	q = 11291444
	goto r
s:
	j = 776
	goto t
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	r = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86]))) = 0
	goto v
w:
	s = 11291420
	goto x
y:
	k = 784
	goto z
A:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	t = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = 0
	goto B
C:
	u = 11291428
	goto D
E:
	l = 848
	goto F
G:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	v = K - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))) = 0
	goto H
I:
	w = 11291492
	goto J
}
func Fn1273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, al, o, am, h, H, an, ao, y, ap, I, aq, J, p, K int32
	var z, ar, i, as, L, at, A, au, av, q, j, N, O, aw, e, P int32
	var f, Q, r, R, c, ax, S, T, k, ay, s, az, t, aA, u, aB int32
	var B, g, U, V, W, X, C, Y, Z, aa, D, ab, ac, aC, l, ad int32
	var ae, aD, v, aE, aF, aG, aH, aI, E, aJ, aK, af, ag, w, F, aL int32
	var n, aM, ah, aN, G, aO, aP, x, aQ, ai, aj int32
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn4882(m, l0+16, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l1 != 0 {
		goto j
	}
	h = 1000
k:
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	if H != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	y = Fn6404(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = y
	if y != 0 {
		I = y
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ai = -1
m:
	m.G0 = d + 32
	m.StepsLeft = b
	return ai
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4405(m, I, 0, 494, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = 8566907
	p = d + 12
	if o != 0 {
		z = o
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K != 0 {
		z = K
		goto h
	}
	q = 0
d:
	j = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ai = 0
	goto m
j:
	h = 864
	goto k
l:
	m.StepsLeft = b - 1
	Fn4463(m, H)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	I = ao
	goto g
h:
	m.StepsLeft = b - 1
	ar = Fn6400(m, z, J)
	a = m.M
	b = m.StepsLeft
	i = ar + z
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if as == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	at = Fn6388(m, i, J)
	a = m.M
	b = m.StepsLeft
	A = at + i
	au = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if au != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = i
	goto d
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	q = L
	goto d
q:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	q = i
	goto d
o:
	N = 61
	m.StepsLeft = b - 1
	O = Fn6385(m, j, N)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aw == N {
		goto r
	}
	e = 0
s:
	if e == 0 {
		goto e
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	f = P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = f + j
	r = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if r != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	c = Fn4825(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	if f != 0 {
		goto v
	}
w:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	k = e + 1
	if k&3 == S {
		g = k
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		goto x
	}
	s = e + 2
	if s&3 == 0 {
		g = s
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if az == 0 {
		l = s
		goto c
	}
	aj = 3
	t = e + aj
	if t&aj == 0 {
		g = t
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA == 0 {
		l = t
		goto c
	}
	u = e + 4
	if u&3 == 0 {
		g = u
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB == 0 {
		l = u
		goto c
	}
	B = e + 5
	if B&3 != 0 {
		l = B
		goto c
	}
	g = B
b:
	U = g - 5
	V = g - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 4
	X = U + W
	C = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = C
		goto y
	}
	aa = X
	D = C
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aa + ab
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aC != 0 {
		aa = ac
		D = D + ab
		goto z
	}
	l = ac
c:
	ad = l - k
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	ae = Fn4436(m, T, c, d+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ae == 0 {
		goto i
	}
	v = ad + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if aE&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aH = Fn4873(m, v)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = aH
C:
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	if v == 0 {
		goto i
	}
	base.MemoryCopy(m, E, k, v)
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
e:
	ag = 8566907
	w = d + 12
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F != 0 {
		goto D
	}
	x = 0
f:
	j = x
	goto n
r:
	e = O
	goto s
u:
	if uint32(r-65) < 26 {
		goto E
	}
	R = r
F:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	f = f + 1
	goto t
E:
	R = r | 32
	goto F
v:
	base.MemoryCopy(m, c+16, j, f)
	goto w
x:
	ad = 0
	goto A
B:
	m.StepsLeft = b - 1
	aF = Fn4825(m, v)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	E = aF
	goto C
D:
	m.StepsLeft = b - 1
	aL = Fn6400(m, F, ag)
	a = m.M
	b = m.StepsLeft
	n = aL + F
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aM == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aN = Fn6388(m, n, ag)
	a = m.M
	b = m.StepsLeft
	G = aN + n
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = n
	goto f
G:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	x = ah
	goto f
H:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
	x = n
	goto f
}
func Fn1291(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, E, b, d, g, F, h, G, H, p, q, I, r, s, t, u int32
	var J, K, L, N, e, v, w, O, x, i, j, y, z, P, k, Q int32
	var R, S, A, T, U, l, V, B, C, D, W, X, Y, Z, n int32
	var f int64
	_, _, _, _ = J, Q, S, W
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == o {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l0&1|h&64 == 0 {
		goto g
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8
	if h&8192 == 0 {
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	e = N
k:
	if e == 0 {
		k = o
		goto b
	}
	v = 0
	if v < e {
		goto l
	}
	w = v
m:
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	x = w + 1
	i = O
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = x - 1
	y = 0
	z = base.B2i32(j != y)
	if j == y {
		k = z
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != P {
		x = j
		i = i + 4
		goto n
	}
	k = z
b:
	Q = 11202972
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = R - 1
	S = 11202972
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	if A <= 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, _consts[89]))
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	l = T + U*(A-1)
p:
	if l != 0 {
		goto q
	}
	B = 0
r:
	*(*int32)(unsafe.Add(a, _consts[87])) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if base.B2i32(D == 0)|base.B2i32(15 < uint32(l0)) != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	W = Fn1284(m, C, D)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	if k != 0 {
		goto s
	}
d:
	m.StepsLeft = c - 1
	Fn1288(m, b+44)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 1
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return n
f:
	if uint32(l0) < 16 {
		goto t
	}
	g = 8496746
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn6150(m, 8462320, 8, 8430381, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	goto e
t:
	g = 8498828
	goto u
a:
	m.StepsLeft = c
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + p
	if uint32(l0) < uint32(p) {
		goto v
	}
	q = 8496746
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	m.StepsLeft = c - 1
	Fn6150(m, 8462320, 8, 8570414, b+16)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	goto e
v:
	q = 8498828
	goto w
h:
	r = h & 4096
	if uint32(l0) < 16 {
		goto x
	}
	s = 0
y:
	if s == 0 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	J = Fn1287(m, d, b+44)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
x:
	s = r
	goto y
z:
	if r != 0 {
		goto B
	}
	t = 11
C:
	if uint32(l0) <= 15 {
		goto D
	}
	u = t
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	goto A
B:
	t = 10
	goto C
D:
	u = 9
	goto E
j:
	e = 0
	goto k
l:
	w = e
	goto m
o:
	l = 0
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	B = V
	goto r
s:
	m.StepsLeft = c - 1
	Fn1283(m, b+40)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, n, ad, c, F, G, ae, af, H, o, ag, p, I, d, r, j int32
	var e, J, ah, ai, aj, ak, al, am, an, ao, f, K, h, ap, L, s int32
	var aq, N, t, ar, O, u, as, P, v, at, Q, w, au, R, S, av int32
	var x, T, aw, U, V, q, ax, y, ay, az, z, aA, A, W, aB, aC int32
	var aD, B, g, aE, aF, aG, aH, X, aI, aJ, Y, aK, Z, C, aL, D int32
	var aM, aN, aO, aP, aQ, aR, k, l, aS, aT, aa, aU, i, aV, aW, E int32
	var aX, aY, aZ, ab int32
	_ = ag
	ac = m.G0
	n = ac - 16
	m.G0 = n
	if l0 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aV = Fn1297(m, 9213680, 22, 503, l1, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = aV
m:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	m.StepsLeft = b - 1
	aX = Fn1298(m, E)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto n
	}
	ab = 0
o:
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
l:
	ad = m.G0
	c = ad - 16
	m.G0 = c
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if G != 6 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if o == 0 {
		goto c
	}
	ag = 11203008
	p = H + 16
	I = 0
	d = 5381
	r = I
	j = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = p + r
	J = o + j
	if 8 <= uint32(J) {
		goto r
	}
	h = p - j
	switch J - 1 {
	case 0:
		goto s
	case 1:
		Q = d
		w = h
		goto e
	case 2:
		goto t
	case 3:
		O = d
		u = h
		goto f
	case 4:
		goto u
	case 5:
		L = d
		s = h
		goto g
	case 6:
		goto v
	default:
		x = d
	}
w:
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	aw = *(*int32)(unsafe.Add(a, _consts[92]))
	U = T + (aw|x)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == -1 {
		goto y
	}
	q = V + T
	ax = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ax != x|-2147483648 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ay != o {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn6380(m, y+16, p, o)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		z = q
		goto h
	}
d:
	U = q + 12
	goto x
b:
	m.G0 = c + 16
	E = i
	goto m
c:
	B = 0
	m.StepsLeft = b - 1
	g = Fn4880(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn753(m, l0, B, B, c+12, g, c+8)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	m.StepsLeft = b - 1
	Fn6150(m, 8462320, 2, 8432873, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4827(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = B
A:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		i = k
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aS&64 != 0 {
		i = k
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = aT - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = k
	goto b
p:
	if G != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn1297(m, 9213680, 22, 503, l1, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		i = ae
		goto b
	}
a:
	m.StepsLeft = b
	return 0
B:
	if z != 0 {
		goto C
	}
	A = 0
D:
	if A == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	aC = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, W+16, aB, l1, l2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = aC
	goto b
r:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	K = 8
	d = ah + (ai+(aj+(ak+(al+(am+(an+(ao+d*f)*f)*f)*f)*f)*f)*f)*f
	r = r + K
	j = j - K
	goto q
i:
	av = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	x = av + R*33
	goto w
e:
	au = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	R = au + Q*33
	S = w + 1
	goto i
j:
	at = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	Q = at + P*33
	w = v + 1
	goto e
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	P = as + O*33
	v = u + 1
	goto j
k:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	O = ar + N*33
	u = t + 1
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	N = aq + L*33
	t = s + 1
	goto k
v:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	L = ap + d*33
	s = p - j + 1
	goto g
s:
	R = d
	S = h
	goto i
t:
	P = d
	v = h
	goto j
u:
	N = d
	t = h
	goto k
h:
	goto B
y:
	z = 0
	goto h
C:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aA
	goto D
z:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	X = Fn1299(m, aH, l1, l2&-61456|1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 11296320 {
		goto E
	}
F:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != 0 {
		goto G
	}
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if D != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = g
	k = X
	goto A
E:
	m.StepsLeft = b - 1
	Y = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, Y, Z, int32(156))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aL + 1
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
	goto J
n:
	m.StepsLeft = b - 1
	Fn1283(m, n+12)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = -1
	goto o
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, W, aT, X, l, Y, aU, aV, aW, aX, aY, Z, e, aa, ab, aZ int32
	var a0, c, a1, a2, v, a3, w, a4, ac, x, a5, F, h, ad, ae, af int32
	var ag, G, ah, ai, aj, H, ak, al, a6, n, i, am, a7, a8, a9, ba int32
	var bb, an, f, ao, bc, bd, be, o, y, ap, I, bf, J, aq, K, L int32
	var bg, ar, bh, as, p, d, bi, z, bj, A, bk, at, B, bl, N, j int32
	var au, av, aw, ax, O, ay, az, aA, P, aB, aC, bm, q, Q, r, s int32
	var bn, C, bo, D, bp, E, bq, R, k, aD, aE, aF, aG, S, aH, aI int32
	var aJ, T, aK, aL, br, t, U, bs, V, u, aM, bt, bu, bv, bw, bx int32
	var aN, g, aO, aP, aQ, aR, by int32
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	W = Fn4359(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if W != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a0 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	c = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, ab+16, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = be + 16
	y = 0
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn6385(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == ap {
		goto m
	}
	I = ap - o
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o+I))))
	if bf != 0 {
		p = y
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[94]))
	if J == 0 {
		p = y
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if aq == 0 {
		p = y
		goto b
	}
	K = aq
	L = J + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bg = Fn6395(m, o, K, I)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as != 0 {
		K = as
		L = L + 4
		goto n
	}
	p = y
b:
	d = p
q:
	if d != 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1402(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR))) = uint8(by)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = l&-8 + 24
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aU == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	aX = Fn4873(m, Y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 22
	e = aX
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	aa = e + 16
	if l != 0 {
		goto v
	}
w:
	aP = e
	aQ = aa
	aR = l
	goto i
t:
	m.StepsLeft = b - 1
	aV = Fn4825(m, Y)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = 150
	e = aV
	goto u
v:
	base.MemoryCopy(m, aa, X+16, l)
	goto w
l:
	if c&3 == 0 {
		h = c
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a2 == 0 {
		goto x
	}
	v = c + 1
	if v&3 == 0 {
		h = v
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a3 == 0 {
		n = v
		goto d
	}
	w = c + 2
	if w&3 == 0 {
		h = w
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a4 == 0 {
		n = w
		goto d
	}
	ac = 3
	x = c + ac
	if x&ac == 0 {
		h = x
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a5 == 0 {
		n = x
		goto d
	}
	F = c + 4
	if F&3 != 0 {
		n = F
		goto d
	}
	h = F
c:
	ad = h - 5
	ae = h - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	G = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = G
		goto y
	}
	aj = ag
	H = G
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a6 != 0 {
		aj = al
		H = H + ak
		goto z
	}
	n = al
d:
	i = n - c
A:
	am = i&-8 + 24
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a7 == 1 {
		goto B
	}
	m.StepsLeft = b - 1
	ba = Fn4873(m, am)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	an = 22
	f = ba
C:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	ao = f + 16
	if i != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+i))) = uint8(bc)
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b
	return
x:
	i = 0
	goto A
B:
	m.StepsLeft = b - 1
	a8 = Fn4825(m, am)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	an = 150
	f = a8
	goto C
D:
	base.MemoryCopy(m, ao, c, i)
	goto E
j:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bt == 1 {
		goto F
	}
	m.StepsLeft = b - 1
	bw = Fn4873(m, V)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aN = 22
	g = bw
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	aO = g + 16
	if u != 0 {
		goto H
	}
I:
	aP = g
	aQ = aO
	aR = u
	goto i
m:
	d = 0
	goto q
J:
	p = ar + 1
	goto b
o:
	ar = K + I
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bh == 61 {
		goto J
	}
	goto p
r:
	if d&3 == 0 {
		j = d
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto K
	}
	z = d + 1
	if z&3 == 0 {
		j = z
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bj == 0 {
		q = z
		goto f
	}
	A = d + 2
	if A&3 == 0 {
		j = A
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 0 {
		q = A
		goto f
	}
	at = 3
	B = d + at
	if B&at == 0 {
		j = B
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bl == 0 {
		q = B
		goto f
	}
	N = d + 4
	if N&3 != 0 {
		q = N
		goto f
	}
	j = N
e:
	au = j - 5
	av = j - 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	ax = au + aw
	O = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = O
		goto L
	}
	aA = ax
	P = O
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bm != 0 {
		aA = aC
		P = P + aB
		goto M
	}
	q = aC
f:
	Q = q - d
N:
	V = Q&-8 + 24
	u = Q
	aM = d
	goto j
K:
	Q = 0
	goto N
s:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = r + 16
	if s&3 == 0 {
		k = s
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bn == 0 {
		goto O
	}
	C = r + 17
	if C&3 == 0 {
		k = C
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bo == 0 {
		t = C
		goto h
	}
	D = r + 18
	if D&3 == 0 {
		k = D
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bp == 0 {
		t = D
		goto h
	}
	E = r + 19
	if E&3 == 0 {
		k = E
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bq == 0 {
		t = E
		goto h
	}
	R = r + 20
	if R&3 != 0 {
		t = R
		goto h
	}
	k = R
g:
	aD = k - 5
	aE = k - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 4
	aG = aD + aF
	S = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = S
		goto P
	}
	aJ = aG
	T = S
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if br != 0 {
		aJ = aL
		T = T + aK
		goto Q
	}
	t = aL
h:
	U = t - s
R:
	V = U&-8 + 24
	u = U
	aM = s
	goto j
O:
	U = 0
	goto R
F:
	m.StepsLeft = b - 1
	bu = Fn4825(m, V)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aN = 150
	g = bu
	goto G
H:
	base.MemoryCopy(m, aO, aM, u)
	goto I
}
func Fn1457(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, S, v, T, l, U, w, V, n, W, x, X, y, z, A, B int32
	var C, D, Y, Z int32
	var aa, o, E, ab, p, F, f, g, h, c, G, H, d, e, q, I float64
	var J, K, L, i, r, N, j, s, k, O float64
	var t, P, Q, R int64
	_ = Z
	u = 0
	S = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if S != 2 {
		goto e
	}
	l = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if U == 5 {
		goto f
	}
	w = 1
	m.StepsLeft = a - 1
	o = Fn688(m, l, w)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.F64_ne(o, o) != 0 {
		y = l
		z = w
		goto g
	}
	E = o
h:
	n = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if W == 5 {
		goto i
	}
	x = 2
	m.StepsLeft = a - 1
	p = Fn688(m, n, x)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_eq(p, p) != 0 {
		F = p
		goto c
	}
	y = n
	z = x
g:
	A = 20
	B = y
	C = z
	D = 9
j:
	m.StepsLeft = a - 1
	Fn661(m, D, C, 0, A, B)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	f = base.F64_abs(E)
	g = base.F64_abs(F)
	Z = base.B2i32(uint64(base.I64_reinterpret_f64(f)) < uint64(base.I64_reinterpret_f64(g)))
	if uint64(base.I64_reinterpret_f64(f)) < uint64(base.I64_reinterpret_f64(g)) {
		goto k
	}
	h = g
l:
	t = base.I64_reinterpret_f64(h)
	P = int64(uint64(t) >> 52)
	if P != 2047 {
		goto m
	}
	O = h
n:
	*(*float64)(unsafe.Add(b, uint32(l1))) = O
	m.StepsLeft = a
	return
e:
	v = 2
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		A = 0
		B = u
		C = u
		D = 1
		goto j
	}
a:
	m.StepsLeft = a
	return
f:
	aa = *(*float64)(unsafe.Add(b, uint32(l)))
	E = aa
	goto h
i:
	ab = *(*float64)(unsafe.Add(b, uint32(n)))
	F = ab
	goto c
k:
	h = f
	goto l
m:
	if uint64(base.I64_reinterpret_f64(f)) < uint64(base.I64_reinterpret_f64(g)) {
		goto o
	}
	c = f
p:
	if t == 0 {
		k = c
		goto b
	}
	Q = base.I64_reinterpret_f64(c)
	R = int64(uint64(Q) >> 52)
	if R == 2047 {
		k = c
		goto b
	}
	if 65 <= base.I32_wrap_i64(R)-base.I32_wrap_i64(P) {
		k = base.F64_add(f, g)
		goto b
	}
	if 6908521828386340864 <= uint64(Q) {
		goto q
	}
	if 2580562586483294207 < uint64(t) {
		d = h
		e = c
		q = float64(1)
		goto d
	}
	H = float64(5.260135901548374e+210)
	d = base.F64_mul(h, H)
	e = base.F64_mul(c, H)
	q = float64(1.90109156629516e-211)
d:
	I = base.F64_mul(e, e)
	J = base.F64_mul(d, d)
	K = float64(1.34217729e+08)
	L = base.F64_mul(d, K)
	i = base.F64_add(L, base.F64_sub(d, L))
	r = base.F64_sub(d, i)
	N = base.F64_mul(e, K)
	j = base.F64_add(N, base.F64_sub(e, N))
	s = base.F64_sub(e, j)
	k = base.F64_mul(q, base.F64_sqrt(base.F64_add(I, base.F64_add(J, base.F64_add(base.F64_add(base.F64_mul(r, r), base.F64_add(base.F64_mul(base.F64_add(i, i), r), base.F64_sub(base.F64_mul(i, i), J))), base.F64_add(base.F64_mul(s, s), base.F64_add(base.F64_mul(base.F64_add(j, j), s), base.F64_sub(base.F64_mul(j, j), I))))))))
b:
	O = k
	goto n
o:
	c = g
	goto p
q:
	G = float64(1.90109156629516e-211)
	d = base.F64_mul(h, G)
	e = base.F64_mul(c, G)
	q = float64(5.260135901548374e+210)
	goto d
}
func Fn1576(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, J, i, K, L, u, v, N, j, k, O, P, w, x, Q int32
	var y, R, z, A, B, S, g, l, T, C, n, D, E, U, h, c int32
	var d, V, F, W, e, f, X, G, Y, H, I, o, p, q, r, Z int32
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t&-2 != 2 {
		goto e
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	u = 1
	m.StepsLeft = b - 1
	v = Fn678(m, i, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v == 0 {
		H = i
		I = u
		goto c
	}
	j = v
g:
	k = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto h
	}
	w = 2
	m.StepsLeft = b - 1
	x = Fn678(m, k, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x == 0 {
		H = k
		I = w
		goto c
	}
	y = x
i:
	if t == 2 {
		g = 0
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch R - 2 {
	case 0:
		goto j
	case 1:
		g = 1
		goto b
	default:
	}
	z = 3
	A = l0 + 80
	m.StepsLeft = b - 1
	B = Fn682(m, A, z)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if B != 2 {
		goto k
	}
	o = A
	p = 2
	q = z
	r = 9
d:
	m.StepsLeft = b - 1
	Fn661(m, r, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		o = s
		p = 0
		q = s
		r = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	o = H
	p = 4
	q = I
	r = 9
	goto d
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	j = L
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	y = P
	goto i
b:
	l = j + 16
	T = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto m
	}
	D = n - 1
	E = D + l
	U = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if U != T&255 {
		n = D
		goto l
	}
	h = E
n:
	if h == 0 {
		goto o
	}
	c = h - l
	if g != 0 {
		goto p
	}
	e = C - c
	m.StepsLeft = b - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	G = f + 16
	if e != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(Y)
	m.StepsLeft = b
	return
k:
	g = base.B2i32(B != 0)
	goto b
j:
	g = 0
	goto b
m:
	h = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	d = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	F = d + 16
	if c != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(W)
	m.StepsLeft = b
	return
s:
	base.MemoryCopy(m, F, l, c)
	goto t
q:
	base.MemoryCopy(m, G, h, e)
	goto r
}
func Fn1583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, D, u, E, i, F, G, v, w, H, x, y, z, A, I int32
	var j, h, J, c, K, k, d, l, n, o, B, L, f, N, O, g int32
	var P, Q, e, R, C, S, T, p, U, q, r int32
	s = 0
	t = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != t {
		goto g
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn678(m, i, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w != 0 {
		j = w
		goto b
	}
	x = i
	y = v
	z = 9
	A = 4
i:
	m.StepsLeft = b - 1
	Fn661(m, z, y, 0, A, x)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	c = Fn4876(m, 2, h, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	d = k
	l = h
	n = j + 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto l
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	f = d - k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4877(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q & -513
	p = g
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return
g:
	u = 1
	m.StepsLeft = b - 1
	Fn660(m, u, u)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		x = s
		y = s
		z = t
		A = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	j = G
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	m.StepsLeft = b
	return
e:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(o)
	r = 1
	d = q + r
	l = l - r
	n = n + r
	goto k
f:
	U = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(U)
	q = d + 1
	goto e
m:
	if 4 <= uint32(o-91) {
		q = d
		goto e
	}
	goto f
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = o - 36
	if base.B2i32(27 < uint32(B))|base.B2i32(int32(1)<<(uint(B)%32)&134218993 == 0) != 0 {
		goto m
	}
	goto f
c:
	m.StepsLeft = b - 1
	e = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = f + 1
	if C != 0 {
		goto n
	}
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		p = e
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T - 1
	p = e
	goto d
n:
	base.MemoryCopy(m, e+16, k, C)
	goto o
}
func Fn1638(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, H, d, o, I, p, J, j, K, L, q, r, N, s, t, u int32
	var v, O, k, i, w, c, P, x, l, y, e, z, A, B, C, D int32
	var Q, E, R, S, T, U, g, V, W, f, X, F, Y, Z, h, aa int32
	var G int32
	n = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	o = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != o {
		goto e
	}
	j = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn678(m, j, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		k = r
		goto c
	}
	s = j
	t = 9
	u = q
	v = 4
g:
	m.StepsLeft = b - 1
	Fn661(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	m.StepsLeft = b - 1
	c = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 16
	l = c + x
	y = 0
	e = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(i) {
		goto j
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(S)
	if uint32(i) <= uint32(e) {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4877(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W & -513
	h = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto l
	}
	G = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto h
e:
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, p, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		s = n
		t = o
		u = n
		v = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	k = L
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	m.StepsLeft = b - 1
	z = Fn1248(m, 0, k+x, i, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	C = 63
	if 255 < uint32(z) {
		goto n
	}
	D = z
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == -1 {
		goto p
	}
	E = D
q:
	*(*uint8)(unsafe.Add(a, uint32(l+A))) = uint8(E)
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = R
	e = B
	goto i
n:
	D = C
	goto o
p:
	E = C
	goto q
k:
	h = c
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = e + 1
	if F != 0 {
		goto r
	}
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		h = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z - 1
	h = f
	goto b
r:
	base.MemoryCopy(m, f+16, l, F)
	goto s
l:
	G = 6
	goto m
}
func Fn1646(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, T, c, t, U, u, V, v, w, x, k, W, y, z, X, Y int32
	var A, B, C, D, Z, aa, d, E, ab, e, ac, F, f, G, H, ad int32
	var ae, af, l, I, J, g, n, h, o, i, K, L, p, N, O, ag int32
	var ah, ai, aj, ak, al int32
	var P, q, Q, r, j, R, S, am int64
	s = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	t = 1
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != t {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v-12)))
	x = *(*int32)(unsafe.Add(b, uint32(v-16)))
	k = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if W == 4 {
		goto g
	}
	z = 1
	m.StepsLeft = a - 1
	X = Fn685(m, k, c+28, z)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto h
	}
	A = z
	B = 9
	C = k
i:
	D = 0
	m.StepsLeft = a - 1
	Fn661(m, B, A, D, D, C)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	E = 0
	if d <= E {
		goto j
	}
	m.StepsLeft = a - 1
	e = Fn4873(m, d&2147483640+24)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	F = e + 16
	f = E
	G = s
	P = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = f + 8
	if uint32(H) <= uint32(d) {
		goto l
	}
	I = G
	Q = P
	J = 0
m:
	g = f
	n = J
	h = I
	r = Q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n != 0 {
		goto n
	}
	if uint32(g) < uint32(d) {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	ak = 0
	*(*uint8)(unsafe.Add(b, uint32(d+F))) = uint8(ak)
	goto b
h:
	aa = *(*int32)(unsafe.Add(b, uint32(c)+28))
	d = aa
	goto c
f:
	u = 1
	m.StepsLeft = a - 1
	Fn660(m, u, u)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		A = 0
		B = t
		C = s
		goto i
	}
a:
	m.StepsLeft = a
	return
g:
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = y
	d = y
	goto c
j:
	m.StepsLeft = a - 1
	Fn668(m, 1, 8564782, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	I = l
	Q = q
	J = 1
	goto m
l:
	ad = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[84]))
	if af != 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(b, uint32(c)+8))
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l != 8 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(f+e+16))) = q
	f = H
	G = l
	P = q
	goto k
n:
	o = g
	i = h
	j = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto r
	}
	N = g + h
	O = i
	S = j
s:
	g = N
	n = 0
	h = O
	r = S
	goto d
r:
	*(*uint8)(unsafe.Add(b, uint32(o+F))) = uint8(j)
	K = 1
	L = i - K
	R = int64(uint64(j) >> 8)
	p = o + K
	if uint32(p) < uint32(d) {
		o = p
		i = L
		j = R
		goto q
	}
	N = p
	O = L
	S = R
	goto s
o:
	ag = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+16))
	am = *(*int64)(unsafe.Add(b, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(b, _consts[84]))
	if aj != 0 {
		goto e
	}
	n = 1
	h = ai
	r = am
	goto d
}
func Fn1682(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, c, B, C, al, q, am, D, E, an, ao, F, G, H, I int32
	var ap, aq, r, ar, J, f, as, K, at, L, au, N, d, av, aw, ax int32
	var ay, az, aA, aB, g, h, aC, O, P, s, t, Q, R, aD, aE, S int32
	var i, T, j, U, aF, V, W, aG, e, X, aH, aI, u, v, aJ, Y int32
	var w, Z, k, l, aK, aa, aL, aM, ab, x, ac, y, z, aN, ad, aO int32
	var n, aP, aQ, aR, ae, aS, aT, aU, af, ag, ah, aV, ai, A, aW, aX int32
	var aY, aZ, aj, o, a0 int32
	_ = aH
	p = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B-3) <= 4294967293 {
		goto k
	}
	if B == 1 {
		J = p
		goto e
	}
	q = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am == 4 {
		goto l
	}
	E = 2
	m.StepsLeft = b - 1
	an = Fn685(m, q, c+28, E)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto m
	}
	F = 9
	G = q
	H = E
n:
	I = 0
	m.StepsLeft = b - 1
	Fn661(m, F, H, I, I, G)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	f = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch as - 7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ag == 10 {
		goto r
	}
	ai = f
	A = ag
s:
	switch A {
	case 0:
		aj = 8463158
		goto f
	default:
	case 2:
		goto t
	case 3:
		goto u
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	aZ = Fn656(m, A)
	a = m.M
	b = m.StepsLeft
	o = aZ
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn667(m, 1, 8455794, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
g:
	if uint32(r) < 2 {
		J = r
		goto e
	}
	m.StepsLeft = b - 1
	Fn668(m, 2, 8539310, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = aq
	goto g
k:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, C, 2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		F = C
		G = p
		H = 0
		goto n
	}
a:
	m.StepsLeft = b
	return
l:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	r = D
	goto g
p:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if aw != 0 {
		goto w
	}
x:
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	if g != h {
		goto y
	}
	V = g
z:
	W = V + 44
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	e = *(*int32)(unsafe.Add(a, uint32(aG)+304))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto A
	}
	u = X
B:
	v = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(v+(aJ|u)<<2)))
	if Y == -1 {
		goto h
	}
	w = Y + v
	Z = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Z == e {
		y = w
		goto i
	}
	k = w
	l = Z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aK != u) != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aL {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn6380(m, l+16, e+16, aa)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		y = k
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ab == -1 {
		goto h
	}
	x = ab + v
	ac = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ac != e {
		k = x
		l = ac
		goto C
	}
	y = x
i:
	z = y
D:
	if z != 0 {
		goto E
	}
	ad = 0
F:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3107(m, ad, d, aO, c+8, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch aQ {
	case 0:
		goto b
	default:
	case 4:
		goto G
	}
	ae = c + 8
	m.StepsLeft = b - 1
	aS = Fn4559(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, ae)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	af = aS
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	L = Fn1681(m, K)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L < 0 {
		goto b
	}
	N = L
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
I:
	at = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = at
	goto J
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[84]))
	if aB != 0 {
		goto b
	}
	goto x
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aC&1 != 0 {
		goto K
	}
	S = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(i == h)
	if i == h {
		j = T
		goto d
	}
	if i != 0 {
		S = i
		goto L
	}
	j = T
d:
	U = j
M:
	if U == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = aF
	goto z
K:
	O = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if O == 0 {
		goto N
	}
	P = O + 1
	s = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = P - 1
	Q = 0
	R = base.B2i32(t != Q)
	if t == Q {
		j = R
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+288))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+s)))
	if aE != h {
		P = t
		s = s + 4
		goto O
	}
	j = R
	goto d
N:
	U = 0
	goto M
A:
	m.StepsLeft = b - 1
	aH = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = aI
	goto B
h:
	z = 0
	goto D
E:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = aN
	goto F
G:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = aR
	goto H
r:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	ai = ah + 8
	A = aV
	goto s
f:
	o = aj
	goto c
u:
	aj = 8477279
	goto f
t:
	o = 8481381
	goto c
v:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	o = aY + 16
	goto c
}
func Fn1729(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, d, D, E, l, n, o, e, F, G, p, q, H, I, f int32
	var J, r, K, L, N, g, h, O, P, s, t, u, i, Q, R, v int32
	var w, S, T, U, V, W, X, Y, j, x, y, z, Z, aa, ab, ac int32
	var k, A, B int32
	_, _ = H, S
	C = m.G0
	b = C - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto d
	}
	l = 262
e:
	n = d
	o = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		goto h
	}
	p = 262
i:
	q = p
j:
	*(*int32)(unsafe.Add(a, _consts[97])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, _consts[98])) = b + 16
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	m.StepsLeft = c - 1
	H = Fn3105(m, 11290968, 11291016)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f&254 != 2 {
		z = f
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if J == 0 {
		goto k
	}
	g = f
l:
	if g&255 != 2 {
		z = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P&64 != 0 {
		goto n
	}
	s = 262
o:
	t = h
	u = s
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if R&64 != 0 {
		goto r
	}
	v = 262
s:
	w = v
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	m.StepsLeft = c - 1
	S = Fn3105(m, 11290968, 11291016)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = c - 1
	W = Fn4559(m, b, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = W
v:
	if 0 <= j {
		goto w
	}
	x = 1
x:
	if j != 0 {
		goto y
	}
	y = 0
z:
	B = y
A:
	m.G0 = b + 48
	m.StepsLeft = c
	return B
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = D
	o = 4
	goto f
d:
	l = 6
	goto e
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	q = 4
	goto j
h:
	p = 6
	goto i
a:
	m.StepsLeft = c
	return 0
b:
	if z&255 == 4 {
		goto B
	}
	m.StepsLeft = c - 1
	aa = Fn4559(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = aa
C:
	A = 0
	B = base.B2i32(A < k) - base.B2i32(k < A)
	goto A
k:
	r = 0
	m.StepsLeft = c - 1
	Fn6150(m, r, 8192, 8446429, r)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = N
	goto l
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = O
	u = 4
	goto p
n:
	s = 6
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	w = 4
	goto t
r:
	v = 6
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	j = V
	goto v
w:
	x = -1
	goto x
y:
	y = x
	goto z
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Z
	goto C
}
func Fn1757(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, L, i, N, w, O, P, x, y, z, A, Q, R, S, T, U int32
	var j, p, V, W, X, g, q, r, B, Y, k, C, Z, aa, ab, ac int32
	var ad, D, ae, c, d, E, s, t, af, l, F, h, ag, u, v, G int32
	var H, e, n, ah, ai, I, f, aj, ak, al, am, an, ao, ap, J, aq int32
	var ar, K, as, at, au int32
	_, _, _ = ab, ak, am
	o = 0
	L = m.G0
	i = L - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 2 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto h
	}
	x = 1
	y = l0 + 48
	z = 6
	A = 9
i:
	m.StepsLeft = b - 1
	Fn661(m, A, x, 0, z, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	m.StepsLeft = b - 1
	T = Fn4409(m, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	j = l0 - -64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = *(*int32)(unsafe.Add(a, uint32(p)+20))
	g = W
	q = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ar == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + au
	goto e
g:
	w = 2
	m.StepsLeft = b - 1
	Fn660(m, w, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		x = o
		y = o
		z = o
		A = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if r == 0 {
		goto b
	}
	if r == 10 {
		goto l
	}
	k = g
	C = r
m:
	switch C&255 - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn4570(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = D
	d = D
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s <= 47 {
		goto q
	}
r:
	l = d + 16
	F = i + 12
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = base.B2i32(ag == 45)
	v = int32(*(*int8)(unsafe.Add(a, uint32(l+u))))
	if base.B2i32(v == 48)&base.B2i32(2 <= uint32(t)) != 0 {
		f = h
		goto c
	}
	G = t - u
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= v) != 0 {
		f = h
		goto c
	}
	e = v - 48
	n = u + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	if t == n {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	I = (ai - 48) & 255
	if 9 < uint32(I) {
		f = h
		goto c
	}
	e = e*10 + I
	n = n + 1
	goto s
b:
	g = g + (V<<1&8 ^ 24)
	q = q - 1
	goto j
o:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	c = 0
	d = ad
	goto p
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ab = Fn4448(m, Z, aa, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	k = B + 8
	C = Y
	goto m
f:
	if c == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	am = Fn4436(m, E, d, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto f
q:
	if s != 45 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((af-58)&255) < 246 {
		goto d
	}
	goto r
u:
	if f == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	ak = Fn4448(m, E, aj, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
c:
	goto u
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 45 {
		goto v
	}
	if e < 0 {
		f = h
		goto c
	}
w:
	f = 1
	goto c
v:
	if e-1 < 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0 - e
	goto w
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var P, Q, ai, aj, R, ak, al, am, an, ao, ap, aq, S, T, U, V int32
	var g, W, v, w, k, I, x, y, c, z, J, b, e, f, X, Y int32
	var Z, aa, ab, A, B, ar, l, n, ac, ad, K, L, N, O, o, p int32
	var q, r, h, s, t, i, u, j, C, D, E, F, G, H, ae, af int32
	var ag, ah int32
	P = 0
	if l2 != 0 {
		goto d
	}
	Q = P
e:
	if Q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = aq
	T = al
	U = ak
	V = am
	g = an
	W = ao
	v = ap
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	w = 8
	k = S
	I = 0
	x = T
	y = U
	c = V
	z = W
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(w) < uint32(x) {
		goto i
	}
	b = w - x
	e = int32(int64(c<<(uint(b)%32)) | int64(I))
	f = 0
	if b != 0 {
		goto j
	}
	X = e
	Y = f
	Z = c
k:
	o = 0
	p = k
	q = X
	r = Y
	h = y
	s = Z
	t = z
b:
	if o|h != 0 {
		w = o
		k = p
		I = q
		x = r
		y = h
		c = s
		z = t
		goto h
	}
	if g != 0 {
		goto l
	}
	i = o
	u = q
	j = r
	C = h
	D = s
	E = 0
	F = t
	G = p
	H = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	ae = j - i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae + 8
	if uint32(j) < uint32(i) {
		goto m
	}
	af = u << (uint(ae) % 32)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af | D
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	ah = H
o:
	m.StepsLeft = d
	return ah
d:
	Q = l1
	goto e
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai != 0 {
		ah = P
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 0 {
		goto p
	}
	R = 0
q:
	m.StepsLeft = d
	return R
p:
	R = 4
	goto q
l:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(q)
	ag = 1
	S = p
	T = r
	U = h
	V = s
	g = g - ag
	W = t
	v = v + ag
	goto g
j:
	if z == 0 {
		goto r
	}
	ab = 1
	A = z - ab
	B = k + ab
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[101])))
	n = l&128 | y
	if l&192 == 0 {
		goto s
	}
	if n != 0 {
		goto t
	}
	K = b
	L = e
	N = f
	O = c
c:
	o = K
	p = B
	q = L
	r = N
	h = 0
	s = O
	t = A
	goto b
i:
	J = x - w
	X = int32(uint32(c)>>(uint(J)%32)) | I
	Y = J
	Z = int32(base.Ui32(int32(65535))>>(uint(16-J)%32)) & c
	goto k
r:
	aa = 0
	i = b
	u = e
	j = f
	C = y
	D = c
	E = g
	F = aa
	G = k
	H = aa
	goto a
t:
	if base.B2i32(b == 2)|base.B2i32(b == 8) != 0 {
		i = b
		u = e
		j = f
		C = n
		D = c
		E = g
		F = A
		G = B
		H = 3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	o = b
	p = B
	q = e
	r = f
	h = n
	s = c
	t = A
	goto b
s:
	if n != 0 {
		i = b
		u = e
		j = f
		C = n
		D = c
		E = g
		F = A
		G = B
		H = 3
		goto a
	}
	if !(6 <= uint32(b)) {
		ad = 6 - b
		K = 0
		L = int32(uint32(l)>>(uint(ad)%32)) | e
		N = ad
		O = l & int32(base.Ui32(int32(63))>>(uint(b)%32))
		goto c
	}
	ac = b - 6
	K = ac
	L = int32(int64(l<<(uint(ac)%32)) | int64(e))
	N = f
	O = 0
	goto c
m:
	af = int32(uint32(u) >> (uint(i-j) % 32))
	goto n
}
func Fn1932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, p, G, q, r, H, I, f, J, K, L, N, s, t int32
	var u, v, g, h, O, P, w, x, Q, i, j, k, l, R, n, d int32
	var S, T, U, V, W, o, y, X, e, Y, Z, aa, ab, ac, ad, ae int32
	var z, af, ag, A, ah, B, ai, aj, ak, al, C, am, an, ao, D, ap int32
	var aq, ar int32
	_ = ad
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto e
	}
	r = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 9 {
		goto f
	}
g:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[84]))
	if t != 0 {
		goto h
	}
	u = 9
i:
	if t != 0 {
		goto j
	}
	v = 14
k:
	i = s
	j = u
	k = r
	l = v
b:
	m.StepsLeft = b - 1
	Fn661(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	if S&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	V = Fn4873(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = V
n:
	if d != 0 {
		goto o
	}
p:
	y = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	m.StepsLeft = b - 1
	e = Fn1340(m, h, o, d, y, X&y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	aa = Fn81(m, e, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ac = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	ad = Fn707(m, l1, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	Fn769(m, af, z, 8408641, 6, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ah - 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn776(m, ai, B, aj, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(C)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn773(m, am, C, 8459254, 7, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn773(m, ap, D, 8468349, 10, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
e:
	p = 2
	m.StepsLeft = b - 1
	Fn660(m, p, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		q = 0
		i = q
		j = 1
		k = 0
		l = q
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = l0 - -64
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto q
	}
	w = 2
	m.StepsLeft = b - 1
	x = Fn678(m, g, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto c
	}
	i = w
	j = 9
	k = g
	l = 4
	goto b
f:
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
h:
	u = s
	goto i
j:
	v = 0
	goto k
q:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	n = P
	goto c
m:
	m.StepsLeft = b - 1
	T = Fn4825(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = T
	goto n
o:
	base.MemoryCopy(m, o, n+16, d)
	goto p
}
func Fn1975(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, d, p, q, r, s, t, u, e, v, w, x int32
	var y, z, A, f, B, C, D, E, F, G, g, H, I, J, K, L int32
	var N, h, O, P, Q, R, S, T, i, U, V, W, X, Y, Z, j int32
	var aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _ = s, y, E, K, R, X, ad
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l0&1 != 0 {
		goto c
	}
d:
	if l0&2 != 0 {
		goto e
	}
f:
	if l0&4 != 0 {
		goto g
	}
h:
	if l0&8 != 0 {
		goto i
	}
j:
	if l0&16 != 0 {
		goto k
	}
l:
	if l0&32 != 0 {
		goto m
	}
n:
	if l0&64 != 0 {
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	d = Fn268(m, o, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4451(m, r, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	e = Fn268(m, u, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4451(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	f = Fn268(m, A, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4451(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	g = Fn268(m, G, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	K = Fn4451(m, J, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	h = Fn268(m, N, 5)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	R = Fn4451(m, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	i = Fn268(m, T, 6)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn4451(m, W, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	j = Fn268(m, Z, 7)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn4451(m, ac, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, C, c, U, V, d, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, r int64
	var s, t, u, v, w, x, y, i, D, j, E, k, F, z, G, g int64
	var H, I, J, K, L, h, N, aR, aS, am, aT, aU, O, P, e, an int64
	var ao, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA int64
	var Q, A, aB, aC, aD, aE, aV, l, aF, R, n, aG, B, o, S, p int32
	var aH, q int32
	T = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	c = T + C
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if uint64(c) < uint64(T) {
		V = U + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = V
		d = V
	} else {
		d = U
	}
	Q = l0 + 88
	if 111 < uint64(C) {
		A = 240
	} else {
		A = 112
	}
	aB = base.I32_wrap_i64(C)
	aC = A - aB
	if aC != 0 {
		base.MemoryCopy(m, Q+aB, int32(9224912), aC)
	} else {
	}
	aD = Q + A
	W = 37
	X = 65280
	Y = 21
	Z = 16711680
	aa = 5
	ab = 4278190080
	ac = 11
	ad = 1095216660480
	ae = 27
	af = 280375465082880
	ag = 43
	ah = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(aD+8))) = int64(uint64(c)>>53)&255 | (int64(uint64(c)>>(uint(W)%64))&X | (int64(uint64(c)>>(uint(Y)%64))&Z | (int64(uint64(c)>>(uint(aa)%64))&ab | (c<<(uint(ac)%64)&ad | (c<<(uint(ae)%64)&af | (c<<(uint(ag)%64)&ah | c<<59))))))
	ai = d << 3
	aj = 56
	*(*int64)(unsafe.Add(a, uint32(aD))) = int64(uint64(d)>>(uint(W)%64))&X | (int64(uint64(d)>>(uint(Y)%64))&Z | (int64(uint64(d)>>(uint(aa)%64))&ab | (d<<(uint(ac)%64)&ad | (d<<(uint(ae)%64)&af | (d<<(uint(ag)%64)&ah | (ai|int64(uint64(c)>>61))<<(uint(aj)%64)))))) | int64(uint64(ai)>>(uint(aj)%64))
	aE = A + 16
	aV = m.G0
	l = aV - 640
	m.G0 = l
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	al = ak + base.I64_extend_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = al
	if uint64(al) < uint64(ak) {
		aI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aI + 1
	} else {
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	aF = Q
	r = aJ
	s = aK
	t = aL
	u = aM
	v = aN
	w = aO
	x = aP
	y = aQ
	R = int32(uint32(aE) >> 3)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if R != 0 {
			n = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aG = aF + n
				if n == 128 {
					break
				}
				e = *(*int64)(unsafe.Add(a, uint32(aG)))
				an = 56
				ao = 65280
				ap = 40
				aq = 16711680
				ar = 24
				as = 4278190080
				at = 8
				*(*int64)(unsafe.Add(a, uint32(n+l))) = e<<(uint(an)%64) | e&ao<<(uint(ap)%64) | (e&aq<<(uint(ar)%64) | e&as<<(uint(at)%64)) | (int64(uint64(e)>>(uint(at)%64))&as | int64(uint64(e)>>(uint(ar)%64))&aq | (int64(uint64(e)>>(uint(ap)%64))&ao | int64(uint64(e)>>(uint(an)%64))))
				n = n + 8
				continue
				break
			}
			B = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if B == 512 {
					break
				}
				p = B + l
				aT = *(*int64)(unsafe.Add(a, uint32(p)))
				aU = *(*int64)(unsafe.Add(a, uint32(p+72)))
				O = *(*int64)(unsafe.Add(a, uint32(p+112)))
				aH = 8
				P = *(*int64)(unsafe.Add(a, uint32(p+aH)))
				*(*int64)(unsafe.Add(a, uint32(p+128))) = aT + (aU + (base.I64_rotl(O, int64(45)) ^ base.I64_rotl(O, int64(3)) ^ int64(uint64(O)>>6))) + (base.I64_rotl(P, int64(63)) ^ base.I64_rotl(P, int64(56)) ^ int64(uint64(P)>>7))
				B = B + aH
				continue
				break
			}
			S = 0
			D = w
			E = x
			F = s
			G = t
			H = u
			J = r
			L = v
			N = y
			o = S
			i = D
			j = E
			k = F
			z = G
			g = H
			I = J
			K = L
			h = N
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if o != 640 {
					aR = *(*int64)(unsafe.Add(a, uint32(o+l)))
					aS = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
					am = aR + (aS + ((k^z)&g ^ k + I + (base.I64_rotl(g, int64(50)) ^ base.I64_rotl(g, int64(46)) ^ base.I64_rotl(g, int64(23)))))
					S = o + 8
					D = j
					E = h
					F = z
					G = g
					H = am + K
					J = k
					L = i
					N = base.I64_rotl(h, int64(36)) ^ base.I64_rotl(h, int64(30)) ^ base.I64_rotl(h, int64(25)) + (i&j ^ h&(i^j)) + am
					o = S
					i = D
					j = E
					k = F
					z = G
					g = H
					I = J
					K = L
					h = N
					continue
				}
				break
				break
			}
			aF = aG
			r = r + I
			s = k + s
			t = z + t
			u = u + g
			v = v + K
			w = i + w
			x = j + x
			y = y + h
			R = R - 16
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = l + 640
	q = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if q != 64 {
			f = *(*int64)(unsafe.Add(a, uint32(l0+q)))
			au = 56
			av = 65280
			aw = 40
			ax = 16711680
			ay = 24
			az = 4278190080
			aA = 8
			*(*int64)(unsafe.Add(a, uint32(l1+q))) = f<<(uint(au)%64) | f&av<<(uint(aw)%64) | (f&ax<<(uint(ay)%64) | f&az<<(uint(aA)%64)) | (int64(uint64(f)>>(uint(aA)%64))&az | int64(uint64(f)>>(uint(ay)%64))&ax | (int64(uint64(f)>>(uint(aw)%64))&av | int64(uint64(f)>>(uint(au)%64))))
			q = q + 8
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, x, y, Z, i, aa, z, A, ab, B, ac, d, C, D, j, ad int32
	var k, ae, l, af, n, ag, t, e, E, F, G, H, u, I, J, K int32
	var v, L, N, ah, g, O, f, P, Q, R, S, o, p, q, r, ai int32
	var aj, ak, al, T, U, am, w, V, c, an, ao, ap, aq, ar, as, at int32
	var W, h, au, X, av, aw, Y, ax, ay, az, aA, aB int32
	_ = as
	s = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto h
	}
	i = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		d = B
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, 12))
	f = ac
	P = 0
j:
	if x == 1 {
		goto g
	}
	Q = l0 - -64
	R = 9
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == R {
		goto k
	}
	if S == 1 {
		goto g
	}
	o = 2
	p = R
	q = Q
	r = 15
d:
	m.StepsLeft = b - 1
	Fn661(m, p, o, 0, r, q)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	V = P + 16
	m.StepsLeft = b - 1
	c = Fn3060(m, V, w)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ao | 128
	ap = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn2073(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l2 != 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	aB = aA | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(aB)
	m.StepsLeft = b
	return
g:
	T = *(*int32)(unsafe.Add(a, _consts[108]))
	if T != 0 {
		w = T
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = U
	w = U
	goto e
k:
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	ak = Fn84(m, Q, 8398808, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = ak
	goto e
h:
	y = 1
	m.StepsLeft = b - 1
	Fn660(m, y, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		o = s
		p = y
		q = s
		r = s
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = d + C
	if j&3 == 0 {
		e = j
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == 0 {
		goto n
	}
	k = d + 17
	if k&3 == 0 {
		e = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		g = k
		goto c
	}
	l = d + 18
	if l&3 == 0 {
		e = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		g = l
		goto c
	}
	n = d + 19
	if n&3 == 0 {
		e = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		g = n
		goto c
	}
	t = d + 20
	if t&3 != 0 {
		g = t
		goto c
	}
	e = t
b:
	E = e - 5
	F = e - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	u = F + G
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = u
		goto o
	}
	K = H
	v = u
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ah != 0 {
		K = N
		v = v + L
		goto p
	}
	g = N
c:
	O = g - j
q:
	if D == O {
		f = D
		P = d
		goto j
	}
	o = 1
	p = 9
	q = i
	r = C
	goto d
i:
	z = 1
	m.StepsLeft = b - 1
	A = Fn678(m, i, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto f
	}
	o = z
	p = 9
	q = i
	r = 16
	goto d
n:
	O = 0
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
m:
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	as = Fn707(m, l1, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	X = h + 16
	if f != 0 {
		goto r
	}
s:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f+X))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = 265
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = aw
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	ay = ax | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(ay)
	m.StepsLeft = b
	return
r:
	base.MemoryCopy(m, X, V, f)
	goto s
}
func Fn2087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(c, _consts[111])) = 52
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8522659, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(l3)+8)) = 2
	m.G0 = b + 16
	m.StepsLeft = a
	return -1
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, l, n, d, q, r, s, t, u, v, w, x, o, y int32
	var g, z, A, j, B, C, D, e, E, k, F, G, H, I, J, K int32
	var p, L, N, O, P, Q, R, S, f, T, U int32
	var V, W int64
	h = m.G0
	c = h + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l | 128
	n = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	V = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = s
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	u = Fn3109(m, t, d, h+-16, 2, h+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	o = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	g = -1
	switch u + 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		f = g
	}
b:
	m.StepsLeft = b - 1
	Fn4547(m, h+-16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = U&-129 | l&128
		m.G0 = c - -64
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if A == 0 {
		f = g
		goto b
	}
	j = h + -16
	m.StepsLeft = b - 1
	B = Fn4584(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(k)
	W = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = W
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = F
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	H = Fn3109(m, G, e, j, k, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	switch H + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = g
		goto b
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = z | 1
	f = g
	goto b
g:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 39, 8578195, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = g
	goto b
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if N != 4 {
		f = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	f = 0
	goto b
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, A, ad, ae, af, n, ag, o, ah, B, p, ai, t, e, C int32
	var D, E, F, u, G, H, I, v, J, K, aj, i, f, j, ak, L int32
	var N, al, q, am, r, an, O, s, ao, w, g, P, Q, R, S, x int32
	var T, U, V, y, W, X, ap, k, h, l, aq, Y, ar, d, as, at int32
	var au, av, aw, ax, ay, az, aA, Z, aB, aC, aD, aE, aF, aG, aH, aa int32
	var z, aI, ab int32
	ac = m.G0
	c = ac - 80
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2118(m, A, l4, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ae == 0 {
		goto h
	}
	if l1&3 == 0 {
		e = l1
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if af == 0 {
		goto i
	}
	n = l1 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		i = n
		goto c
	}
	o = l1 + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ah == 0 {
		i = o
		goto c
	}
	B = 3
	p = l1 + B
	if p&B == 0 {
		e = p
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ai == 0 {
		i = p
		goto c
	}
	t = l1 + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	e = t
b:
	C = e - 5
	D = e - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	u = D + E
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = u
		goto j
	}
	I = F
	v = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aj != 0 {
		I = K
		v = v + J
		goto k
	}
	i = K
c:
	f = i - l1
l:
	m.StepsLeft = b - 1
	j = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	L = j + 16
	if f != 0 {
		goto m
	}
n:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f+L))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if l2&3 == N {
		g = l2
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if al == 0 {
		goto o
	}
	q = l2 + 1
	if q&3 == 0 {
		g = q
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		k = q
		goto e
	}
	r = l2 + 2
	if r&3 == 0 {
		g = r
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		k = r
		goto e
	}
	O = 3
	s = l2 + O
	if s&O == 0 {
		g = s
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		k = s
		goto e
	}
	w = l2 + 4
	if w&3 != 0 {
		k = w
		goto e
	}
	g = w
d:
	P = g - 5
	Q = g - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 4
	S = P + R
	x = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = x
		goto p
	}
	V = S
	y = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	X = V + W
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ap != 0 {
		V = X
		y = y + W
		goto q
	}
	k = X
e:
	h = k - l2
r:
	m.StepsLeft = b - 1
	l = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	Y = l + 16
	if h != 0 {
		goto s
	}
t:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(h+Y))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	av = int32(*(*uint16)(unsafe.Add(a, _consts[117])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ax = Fn3109(m, aw, d, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4547(m, c+48)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ax == -1 {
		goto u
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aa&254 != 2 {
		z = 0
		goto g
	}
	z = base.B2i32(aa == 3)
g:
	m.StepsLeft = b - 1
	Fn4547(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ab = z
v:
	m.G0 = c + 80
	m.StepsLeft = b
	return ab
a:
	m.StepsLeft = b
	return 0
h:
	ab = 0
	goto v
i:
	f = 0
	goto l
m:
	base.MemoryCopy(m, L, l1, f)
	goto n
o:
	h = 0
	goto r
s:
	base.MemoryCopy(m, Y, l2, h)
	goto t
u:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 16
	m.StepsLeft = b - 1
	Fn2960(m, l0, l4, 8, 2, 1, 39, 8578375, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	goto g
}
func Fn2195(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, q, r, s, d, t, e, u, v, w, f, x, y, z int32
	var g, A, B, C, h, D, E, F, l, G, H, n, I, J, K, i int32
	var L, N, O, P, Q, R, j, S, T, U, k, V, W, X int32
	_ = P
	if l0 == 0 {
		goto g
	}
	c = 0
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if o == c {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[119]))
	if p == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[120]))
	if q == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	if r == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[122]))
	d = base.B2i32(s != 0)
b:
	if d != 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != h {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if K == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L != i {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
e:
	m.StepsLeft = b - 1
	P = Fn2146(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		goto v
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if V != k {
		goto x
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
c:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != e {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
y:
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, 9230784, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != f {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto k
A:
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, 9230784, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto B
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A != g {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto m
C:
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, 9230784, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto D
n:
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9230784, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
p:
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, 9230784, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto q
r:
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, 9230784, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
t:
	N = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, 9230784, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto u
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if S != j {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto w
E:
	T = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, 9230784, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto F
x:
	W = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, 9230784, k)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, h, j, K, L, N, O, P, k, t, Q, R, S, o, u int32
	var d, T, e, U, V, W, v, f, w, X, p, Y, x, Z, y, aa int32
	var ab, ac, q, z, r, A, l, ad, ae, g, af, ag, ah, B, C, ai int32
	var D, aj, ak, al, E, F, am, an, ao, ap, aq, ar, as, G, at, au int32
	var av, s, H, i, aw, ax, ay, az, aA, aB, aC, aD, aE, I, c int32
	var aF int64
	n = 0
	J = m.G0
	h = J - 96
	m.G0 = h
	if base.B2i32(l0 == n)|base.B2i32(base.B2i32(l1 == n) == base.B2i32(l2 != n)) != 0 {
		c = 2
		goto b
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	if K == j {
		k = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[119]))
	if L == 0 {
		k = j
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	if N == 0 {
		k = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[121]))
	if O == 0 {
		k = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[122]))
	k = base.B2i32(P != 0)
d:
	if k != 1 {
		goto k
	}
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto l
	}
	t = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		o = t
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R != 0 {
		o = t
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = base.B2i32(S != 0)
g:
	u = o
m:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		f = d
		goto c
	}
	if u == 1 {
		goto n
	}
o:
	e = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(e) {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch U - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		v = e
		goto h
	default:
		f = d
	case 4:
		goto r
	}
c:
	if f != 0 {
		goto f
	}
	c = 1
b:
	m.G0 = h + 96
	m.StepsLeft = b
	return c
k:
	c = 10
	goto b
f:
	m.StepsLeft = b - 1
	w = Fn2146(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p
	if l1 == p {
		c = p
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Y == 0 {
		goto s
	}
t:
	if l0 == 0 {
		goto u
	}
	y = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa != 0 {
		q = y
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab != 0 {
		q = y
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(ac != 0)
i:
	z = q
v:
	if z == 1 {
		goto w
	}
	if l1 == l2 {
		c = 0
		goto b
	}
	r = l1
x:
	A = 3
	l = l2 - r
	if 4294967291 < uint32(l) {
		c = A
		goto b
	}
	ad = 9230784
	ae = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	g = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ad, l+4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g == 0 {
		c = A
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ah)
	B = g + 3
	if l != 0 {
		goto y
	}
z:
	C = B + l
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ai)
	m.StepsLeft = b - 1
	D = Fn2194(m, h+12, g, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if D != 0 {
		goto A
	}
	E = h + 12
	m.StepsLeft = b - 1
	F = Fn2171(m, E)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if F != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aF = *(*int64)(unsafe.Add(a, uint32(h)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(h)+60)) = 0
	m.StepsLeft = b - 1
	Fn2195(m, h+12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, 9230784, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l0 == 0 {
		goto C
	}
	G = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at != 0 {
		s = G
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au != 0 {
		s = G
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = base.B2i32(av != 0)
j:
	H = s
D:
	if H == 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aw != ax {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, 9230784, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
e:
	m.StepsLeft = b - 1
	aB = Fn2156(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aD = Fn2158(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto F
	}
	I = 3
G:
	c = I
	goto b
l:
	u = 0
	goto m
n:
	if uint32(l2) <= uint32(l1) {
		f = d
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 47 {
		f = d
		goto c
	}
	goto o
q:
	f = 1
	goto c
h:
	e = v + 1
	goto p
r:
	if l2-e < 3 {
		f = d
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch V - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = d
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch W - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		v = e + 2
		goto h
	default:
		f = d
		goto c
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	x = Fn2171(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto b
	}
	goto t
u:
	z = 0
	goto v
w:
	r = l1 + 1
	goto x
y:
	base.MemoryCopy(m, B, r, l)
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32))(m, 9230784, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = D
	goto b
B:
	m.StepsLeft = b - 1
	Fn2195(m, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, 9230784, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = F
	goto b
C:
	H = 0
	goto D
E:
	c = 3
	goto b
F:
	I = 0
	goto G
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, c, e, y, z, f, A, B, C, g, D, E, F, G, h int32
	var l, H, I, n, J, K, o, i, p, L, j, q, N, O, P, Q int32
	var k, r, R, s, t, u, S, v, T, U, V, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = x
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 127 {
		goto e
	}
	if c != 8254 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = 126
	*(*uint8)(unsafe.Add(a, uint32(E+g))) = uint8(F)
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = V + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	d = w
	goto c
g:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto g
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(c)
	goto b
h:
	if uint32(c-65377) <= 62 {
		goto i
	}
	if c == 8722 {
		goto j
	}
	o = c
k:
	m.StepsLeft = b - 1
	i = Fn6446(m, o, -127570, 11193424, 65510, 63785, 11151616, 40865, -16416, 11141504, 8207, -334, 11139616, 939, 167, 13261)
	a = m.M
	b = m.StepsLeft
	if i == 65535 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q) < uint32(k+2) {
		goto a
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + r
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 94
	t = base.I32_div_u_s(i&65535, s)
	u = 95
	S = t - u
	*(*uint8)(unsafe.Add(a, uint32(R+k))) = uint8(S)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + r
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = i - t*s - u
	*(*uint8)(unsafe.Add(a, uint32(v+T))) = uint8(U)
	goto b
f:
	if c != 165 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 92
	*(*uint8)(unsafe.Add(a, uint32(B+f))) = uint8(C)
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(h+2) {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + l
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 142
	*(*uint8)(unsafe.Add(a, uint32(H+h))) = uint8(I)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = c - -64
	*(*uint8)(unsafe.Add(a, uint32(n+J))) = uint8(K)
	goto b
j:
	o = 65293
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(j+q) {
		goto a
	}
	if j != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
m:
	m.StepsLeft = b
	return 1
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+q, p, j)
	goto o
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var A, e, b, f, B, C, p, D, g, q, E, F, G, h, H, I int32
	var J, i, j, K, d, k, r, L, l, s, N, O, P, Q, n, t int32
	var R, u, v, w, S, x, T, y, o, U, V, W, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = A
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(e) {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b) <= 127 {
		goto h
	}
	if b != 8364 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 128
	*(*uint8)(unsafe.Add(a, uint32(I+h))) = uint8(J)
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = W + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	e = z
	goto f
a:
	m.StepsLeft = c
	return 15
j:
	m.StepsLeft = c
	return 1
g:
	m.StepsLeft = c
	return 0
d:
	goto j
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(b)
	goto b
k:
	if 65510 < uint32(b) {
		d = 65535
		goto c
	}
	if uint32(b) <= 40891 {
		goto l
	}
	if uint32(b) < 57344 {
		d = 65535
		goto c
	}
	if b == 65510 {
		d = 65535
		goto c
	}
	i = 11123280
	j = -114688
e:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(j+(i+b<<1)))))
	d = K
c:
	k = d & 65535
	if k == 65535 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q) < uint32(n+2) {
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + t
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 65535
	v = 190
	w = base.I32_div_u_s(k&u, v)
	S = w - 127
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + t
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x + T
	o = k - w*v
	if uint32(o&u) <= 62 {
		goto n
	}
	V = o + 65
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(V)
	goto b
i:
	if b != 58853 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(g+q) {
		goto a
	}
	if g != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + G
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, E+q, p, g)
	goto p
l:
	if uint32(b-164) < 942 {
		goto q
	}
	if uint32(b) <= 7742 {
		d = 65535
		goto c
	}
	i = 11056976
	j = -15486
	goto e
q:
	i = 11055088
	j = -328
	goto e
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(l+s) {
		goto a
	}
	if l != 0 {
		goto r
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+s, r, l)
	goto s
n:
	U = o | 64
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(U)
	goto b
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, c, e, A, B, f, C, D, E, g, F, G, H, h, I int32
	var J, K, l, n, o, i, p, L, j, q, N, O, P, Q, k, R int32
	var r, s, t, u, S, v, T, w, x, U, V, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 128 {
		goto e
	}
	if uint32(c-65377) <= 62 {
		goto f
	}
	if c != 8722 {
		goto g
	}
	l = 65293
h:
	m.StepsLeft = b - 1
	n = Fn2293(m, l)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(n) {
		goto i
	}
	o = n
j:
	i = o & 65535
	if i == 65535 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q) < uint32(k+2) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = i & 65535
	if uint32(r) < 5828 {
		goto l
	}
	s = 193
m:
	t = 188
	u = base.I32_div_u_s(r, t)
	S = s + u
	*(*uint8)(unsafe.Add(a, uint32(R+k))) = uint8(S)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = i - u*t
	if uint32(w&65535) < 63 {
		goto n
	}
	x = 65
o:
	U = x + w
	*(*uint8)(unsafe.Add(a, uint32(v+T))) = uint8(U)
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = V + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	d = y
	goto c
p:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto p
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(c)
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == C {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = c - -64
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(E)
	goto b
g:
	if c != 8254 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 126
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(K)
	goto b
q:
	if c != 165 {
		l = c
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == F {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 92
	*(*uint8)(unsafe.Add(a, uint32(G+g))) = uint8(H)
	goto b
i:
	o = -1
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(j+q) {
		goto a
	}
	if j != 0 {
		goto s
	}
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
r:
	m.StepsLeft = b
	return 1
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+q, p, j)
	goto t
l:
	s = 129
	goto m
n:
	x = 64
	goto o
}
func Fn2530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, W, g, x, d, j, i, k, e, y, z, X, A, B, C, D int32
	var Y, E, F, G, H, I, J, Z, l, K, L, s, N, c, f, O int32
	var P, aa, Q, ab, ac, R, S, t, u, n, v, o, ad, T, ae, U int32
	var V, w, af, p, q, r, ag, ah, ai int32
	_, _ = Y, Z
	h = 0
	W = m.G0
	g = W - 128
	m.G0 = g
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = base.B2i32(x == h)
	j = h
	i = l0
	k = h
	e = h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 14 {
		goto c
	}
	Z = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto d
	}
	l = k
e:
	if x != 0 {
		goto f
	}
	K = l0
g:
	if l == l0+2 {
		goto h
	}
	L = l
i:
	if uint32(e) < uint32(d) {
		goto j
	}
	s = e
k:
	if 2 <= uint32(s) {
		goto l
	}
	N = 0
m:
	c = g
	f = 0
	O = h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= 7 {
		goto o
	}
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ag)
	m.StepsLeft = a - 1
	ah = Fn2559(m, g, c-g, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	m.G0 = g + 128
	m.StepsLeft = a
	return ah
c:
	y = l0 + j
	z = y + 2
	X = int32(*(*uint16)(unsafe.Add(b, uint32(z))))
	if X == 0 {
		goto q
	}
	Y = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto r
	}
	E = k
s:
	if uint32(e) < uint32(d) {
		goto t
	}
	F = e
u:
	G = d
	H = i
	I = E
	J = F
v:
	d = G
	j = j + 2
	i = H
	k = I
	e = J
	goto b
q:
	A = 1
	B = int32(*(*uint16)(unsafe.Add(b, uint32(y))))
	if B != 0 {
		goto w
	}
	C = d + A
x:
	if B != 0 {
		goto y
	}
	D = i
z:
	G = C
	H = D
	I = k
	J = e
	goto v
w:
	C = A
	goto x
y:
	D = z
	goto z
r:
	E = i
	goto s
t:
	F = d
	goto u
d:
	l = i
	goto e
f:
	K = l
	goto g
h:
	L = K
	goto i
j:
	s = d
	goto k
l:
	N = L
	goto m
o:
	if O != 0 {
		goto A
	}
B:
	Q = l0 + f<<1
	if Q == N {
		goto C
	}
	S = 0
	t = int32(*(*uint16)(unsafe.Add(b, uint32(Q))))
	if t != 0 {
		goto D
	}
	T = 0
	if g+128-c == T {
		V = T
		goto E
	}
	ae = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ae)
	U = 1
F:
	V = U
E:
	w = V + c
	if f == 7 {
		goto G
	}
	af = 58
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(af)
	p = w + 1
	q = f
	r = S
a:
	c = p
	f = q + 1
	O = r
	goto n
A:
	P = 1
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(l0+f<<(uint(P)%32)))))
	if aa == 0 {
		p = c
		q = f
		r = P
		goto a
	}
	goto B
C:
	ab = 58
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ab)
	if f != 0 {
		goto H
	}
	ac = 58
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(ac)
	R = c + 2
I:
	p = R
	q = f + (s - 1)
	r = 1
	goto a
H:
	R = c + 1
	goto I
D:
	u = t
	n = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto K
	}
	v = n + (c - 1)
	o = t
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		U = n
		goto F
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(o&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ad)
	v = v - 1
	o = int32(uint32(o) >> 4)
	goto L
K:
	u = int32(uint32(u) >> 4)
	n = n + 1
	goto J
G:
	p = w
	q = 7
	r = S
	goto a
p:
	m.StepsLeft = a
	return 0
}
func Fn2580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, h, o, g, p, d, e, q, i, j, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, k int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	h = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, f, f, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = f
d:
	if d != 0 {
		goto e
	}
f:
	k = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	g = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	d = g
	goto d
e:
	m.StepsLeft = b - 1
	e = Fn4880(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 6 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 6 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 0, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 6 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 0, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 6 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 0, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V == 4 {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 6 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 0, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aj == 6 {
		goto t
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+76))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 0, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aq == 6 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn2579(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = e
	goto g
b:
	m.StepsLeft = b - 1
	Fn2579(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2581(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	goto m
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ar
	goto w
}
func Fn2581(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, y, k, z, d, l, A, n, B, e, o, C, p, D, f int32
	var q, E, r, F, g, s, G, t, H, h, u, I, v, J, i, w int32
	var K, x, L, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	p = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	if o&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	r = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	t = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto f
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	v = I - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto g
	}
	if u&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w&64 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	x = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto h
	}
	if w&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4827(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
m:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
n:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
o:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn2636(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, K, y, L, r, N, O, z, A, P, s, h, f, Q, t, i int32
	var R, B, C, u, v, D, E, S, T, F, j, G, k, H, U, V int32
	var w, I, W, l, n, o, p, q, X, x, d, e, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, J, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, c, ax, ay, az int32
	_, _, _ = ah, am, ay
	g = 0
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	r = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	z = 1
	m.StepsLeft = a - 1
	A = Fn678(m, r, z)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if A != 0 {
		s = A
		goto f
	}
	l = 4
	n = r
	o = z
	p = g
	q = 9
c:
	m.StepsLeft = a - 1
	Fn661(m, q, o, p, l, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	d = s + 16
	e = *(*int32)(unsafe.Add(b, uint32(s)+12))
	Y = *(*int32)(unsafe.Add(b, uint32(x-8)))
	switch Y - 3 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	}
	m.StepsLeft = a - 1
	Z = Fn2536(m, d, e, 32, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
b:
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
g:
	y = 2
	m.StepsLeft = a - 1
	Fn660(m, y, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		l = g
		n = g
		o = g
		p = g
		q = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	h = l0 - -64
	f = *(*int32)(unsafe.Add(b, _consts[126]))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Q == 8 {
		goto r
	}
	w = f
s:
	I = 2
	if w == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(b, uint32(w)+4))
	l = 0
	n = h
	o = I
	p = W + 16
	q = 3
	goto c
h:
	O = *(*int32)(unsafe.Add(b, uint32(r)))
	s = O
	goto f
r:
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if f == 0 {
		x = t
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(t)+16))
	if i == f {
		x = t
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if R&1 != 0 {
		goto u
	}
	F = i
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(j == f)
	if j == f {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto v
	}
	k = G
e:
	H = k
w:
	if H != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(b, _consts[126]))
	w = V
	goto s
u:
	B = *(*int32)(unsafe.Add(b, uint32(i)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	u = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = C - 1
	D = 0
	E = base.B2i32(v != D)
	if v == D {
		k = E
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(i)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+u)))
	if T != f {
		C = v
		u = u + 4
		goto z
	}
	k = E
	goto e
y:
	H = 0
	goto w
x:
	U = *(*int32)(unsafe.Add(b, uint32(h)))
	x = U
	goto d
t:
	l = 18
	n = h
	o = I
	p = g
	q = 9
	goto c
p:
	m.StepsLeft = a - 1
	av = Fn2536(m, d, e, 2, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	goto b
o:
	m.StepsLeft = a - 1
	at = Fn2536(m, d, e, 128, 1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
	goto b
n:
	m.StepsLeft = a - 1
	ar = Fn2536(m, d, e, 8, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	goto b
m:
	m.StepsLeft = a - 1
	ap = Fn2536(m, d, e, 4, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto b
l:
	ah = 11290047
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	J = 16
	aj = ai | J
	*(*uint8)(unsafe.Add(b, _consts[127])) = uint8(aj)
	m.StepsLeft = a - 1
	ak = Fn2536(m, d, e, J, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 11290047
	an = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	ao = an & 239
	*(*uint8)(unsafe.Add(b, _consts[127])) = uint8(ao)
	c = ak
	goto b
k:
	m.StepsLeft = a - 1
	af = Fn2537(m, d, e)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto b
j:
	m.StepsLeft = a - 1
	ad = Fn2536(m, d, e, 16, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto b
i:
	m.StepsLeft = a - 1
	ab = Fn2537(m, d, e)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
q:
	ax = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	ay = Fn498(m, ax, 8399008, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, R, x, k, l, n, o, S, T, y, z, p int32
	var e, A, q, B, r, U, s, V, W, C, X, D, E, F, Y, t int32
	var G, u, Z, v, aa, ab, H, ac, I, J, K, ad, ae, f, w, L int32
	var N, g, O, P, Q, af int32
	_, _ = V, aa
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(h == 9)|base.B2i32(h == 32) != 0 {
		goto i
	}
	d = 1
	i = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i & 255
	switch j - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		goto k
	default:
	}
	if j == 0 {
		goto b
	}
	if j == 58 {
		goto l
	}
k:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c+d))))
	d = d + 1
	i = R
	goto j
m:
	m.StepsLeft = a
	return -1
i:
	c = c + 1
	goto a
c:
	g = L
	O = N
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = O & 255
	switch P - 10 {
	case 0, 3:
		goto o
	case 1, 2:
		c = g
		goto a
	default:
	}
	if P != 0 {
		c = g
		goto a
	}
	goto m
d:
	f = c + d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch w - 10 {
	case 0, 3:
		goto q
	case 1, 2:
		goto e
	default:
	}
	if w != 0 {
		goto e
	}
q:
	L = f
	N = w
	goto c
b:
	L = c + d - 1
	N = i
	goto c
l:
	if d != 20 {
		goto d
	}
	x = 8558424
	if c == x {
		goto r
	}
	k = c
	l = x
	n = 20
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto t
	}
	o = 1
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[42]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[42]))))
	if y == z {
		k = k + o
		l = l + o
		n = n - o
		goto s
	}
	p = y - z
f:
	if p != 0 {
		goto d
	}
	e = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+e))))
	switch A - 10 {
	case 0, 3:
		goto g
	case 1, 2:
		goto v
	default:
	}
	if A == 0 {
		goto g
	}
v:
	e = e + 1
	goto u
r:
	p = 0
	goto f
t:
	p = 0
	goto f
w:
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q != 0 {
		goto x
	}
	s = e
y:
	m.StepsLeft = a - 1
	V = Fn4905(m, l1, s, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	X = *(*int32)(unsafe.Add(b, uint32(C)+12))
	D = s
	E = C
	F = X
z:
	if e != 0 {
		goto A
	}
B:
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(Y)+12)) = D
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(b, uint32(t)+12))
	u = G + 2
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(u) < uint32(Z) {
		I = u
		J = G
		K = t
		goto D
	}
	v = u
E:
	m.StepsLeft = a - 1
	aa = Fn4905(m, l1, v, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	ac = *(*int32)(unsafe.Add(b, uint32(H)+12))
	I = v
	J = ac
	K = H
D:
	ad = 2573
	*(*uint16)(unsafe.Add(b, uint32(J+K)+16)) = uint16(ad)
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(ae)+12)) = I
	m.StepsLeft = a
	return 0
g:
	goto w
x:
	B = *(*int32)(unsafe.Add(b, uint32(q)+12))
	r = B + e
	U = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(r) < uint32(U) {
		D = r
		E = q
		F = B
		goto z
	}
	s = r
	goto y
h:
	m.StepsLeft = a
	return 0
A:
	base.MemoryCopy(m, E+F+16, c, e)
	goto B
C:
	v = 2
	goto E
e:
	f = f + 1
	goto p
o:
	Q = g + 1
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	g = Q
	O = af
	goto n
}
func Fn2779(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, c, l, n, D, i, E, o, p, F, G, q, r, s, t int32
	var H, I, u, v, w, x, d, J, y, e, K, L, j, N, O, P int32
	var Q, R, S, T, U, V, W int32
	var f, g, X, Y, z, A, B, h int64
	_ = K
	k = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(l) {
		goto f
	}
	if l == 0 {
		x = 1
		goto b
	}
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 4 {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	F = Fn685(m, i, c+12, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	q = p
	r = 9
	s = i
i:
	t = 0
	m.StepsLeft = b - 1
	Fn661(m, r, q, t, t, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	d = c + 16
	switch x - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 28
	j = -1
d:
	if j == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	N = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8518605, 16, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8518644, 15, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8518622, 16, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8518660, 15, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
e:
	v = 1
	if u == v {
		goto m
	}
	w = v
n:
	x = w
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = I
	goto e
f:
	n = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		q = 0
		r = n
		s = k
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	u = o
	goto e
m:
	w = 2
	goto n
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	j = 0
	goto d
j:
	J = m.G0
	y = 16
	e = J - y
	m.G0 = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	K = Fn6234(m, 1, g, e+8)
	a = m.M
	b = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, _consts[129]))
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	z = Y - X
	A = 1000000000
	B = base.I64_div_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	L = base.I32_div_u_s(base.I32_wrap_i64(z-B*A), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(L)
	j = 0
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, u, K, v, k, L, N, w, x, O, y, z, A, B, P int32
	var i, l, Q, g, R, n, C, D, j, c, d, E, o, F, e, f int32
	var G, p, H, q, S, T, h, I, r, U, V, s int32
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != t {
		goto k
	}
	k = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn678(m, k, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if x != 0 {
		i = x
		goto d
	}
	y = w
	z = 9
	A = k
	B = 4
m:
	m.StepsLeft = b - 1
	Fn661(m, z, y, 0, B, A)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	g = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = 16
	D = i + C
	j = g + C
	c = n
	d = n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = c + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if o != 61 {
		goto o
	}
	F = c + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	if e == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	if f == 0 {
		goto b
	}
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto b
	}
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 6) == 0 {
		goto b
	}
	G = e - 48
	if uint32(G) <= 9 {
		p = G
		goto e
	}
	if uint32(e-65) <= 5 {
		goto p
	}
	p = e - 87
e:
	H = f - 48
	if uint32(H) <= 9 {
		q = H
		goto f
	}
	if uint32(f-65) <= 5 {
		goto q
	}
	q = f - 87
f:
	S = base.I32_extend8_s(p)<<4 | base.I32_extend8_s(q)
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(S)
	s = c + 3
g:
	c = s
	d = d + 1
	goto a
k:
	u = 1
	m.StepsLeft = b - 1
	Fn660(m, u, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		v = 0
		y = v
		z = t
		A = 0
		B = v
		goto m
	}
c:
	m.StepsLeft = b
	return
l:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	m.StepsLeft = b
	return
b:
	h = c + 17
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = h + i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch r - 9 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3:
		goto j
	case 4:
		goto s
	default:
	}
	if r == 32 {
		goto h
	}
	if r != 0 {
		goto j
	}
	c = h - 16
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(T)
	m.StepsLeft = b
	return
o:
	if o == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(o)
	s = c + 1
	goto g
p:
	p = e - 55
	goto e
q:
	q = f - 55
	goto f
j:
	V = 61
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(V)
	s = F
	goto g
i:
	c = h - 15
	goto a
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	if U != 10 {
		goto i
	}
	c = h - 14
	goto a
h:
	h = h + 1
	goto r
}
func Fn2790(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, e, G, o, H, p, I, J, g, K, L, N, O, q, r int32
	var s, t, P, u, v, w, Q, h, i, j, k, R, l, S, T, d int32
	var x, y, n, z, A, B, U, V, W, C, X, c, Y, Z, aa, ab int32
	var D, ac, ad, E int32
	f = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto g
	}
	p = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 9 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if q != 0 {
		goto j
	}
	r = 9
k:
	if q != 0 {
		goto l
	}
	s = 14
m:
	h = r
	i = p
	j = s
	k = 1
d:
	m.StepsLeft = b - 1
	Fn661(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = m.G0
	d = T - 80
	m.G0 = d
	x = 12
	y = 0
	base.MemoryFill(m, d+x, y, int32(68))
	n = e + x
	if n != 0 {
		goto n
	}
	z = y
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(z)
	if l != 0 {
		goto p
	}
	A = 5
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	m.StepsLeft = b - 1
	B = Fn3032(m, t, 7, 0, d+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	C = B
s:
	m.G0 = d + 80
	m.StepsLeft = b - 1
	Fn2956(m, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	l = base.B2i32(w != 0)
	goto c
w:
	l = 0
	goto c
g:
	o = 2
	m.StepsLeft = b - 1
	Fn660(m, o, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = 1
		i = f
		j = f
		k = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch P - 2 {
	case 0:
		goto w
	case 1:
		l = 1
		goto c
	default:
	}
	u = 2
	v = l0 - -64
	m.StepsLeft = b - 1
	w = Fn682(m, v, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 2 {
		goto v
	}
	h = 9
	i = v
	j = u
	k = 2
	goto d
h:
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[105]))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == N {
		goto e
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	r = 1
	goto k
l:
	s = 0
	goto m
n:
	z = 2
	goto o
p:
	A = 6
	goto q
r:
	if n != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+72))
	C = W
	goto s
x:
	V = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	goto y
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != 0 {
		goto A
	}
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != 0 {
		goto z
	}
	goto u
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad&64 != 0 {
		goto D
	}
	E = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
A:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Z != 0 {
		goto C
	}
	goto B
D:
	E = 6
	goto E
}
func Fn2805(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, r, F, G, H, c, I, s, d, J, e, K, L, t, u, N int32
	var v, O, w, n, x, o, y, z, A, B, P, C, D, p, E, f int32
	var g, q, Q, R, h, i, j, k, S, T, U, V, W, X, Y, Z int32
	l = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == 2 {
		goto e
	}
	c = r
f:
	if uint32(c-5) <= 4294967292 {
		goto g
	}
	s = l0 + 48
	d = 9
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != d {
		goto h
	}
	e = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch K - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	t = 2
	m.StepsLeft = a - 1
	u = Fn678(m, e, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	v = u
l:
	w = v
	n = 0
m:
	if c == 2 {
		goto n
	}
	o = l0 + 80
	y = 0
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if z != 6 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(o)))
	if C == 0 {
		p = y
		goto d
	}
	D = C
p:
	p = D + 16
d:
	if c == 4 {
		goto q
	}
	E = 0
r:
	f = p
	g = E
s:
	m.StepsLeft = a - 1
	q = Fn2804(m, s)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8398032, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
t:
	if n != 0 {
		goto u
	}
	if f == 0 {
		goto v
	}
	if g == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn3067(m, q, w+16, f, g)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
b:
	m.StepsLeft = a - 1
	Fn661(m, j, h, 0, k, i)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4365(m, 8192, 8514974, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[84]))
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	c = H
	goto f
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn660(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = l
	i = l
	j = 1
	k = 0
	goto b
h:
	h = 1
	i = s
	j = d
	k = 14
	goto b
k:
	h = t
	i = e
	j = d
	k = 26
	goto b
j:
	O = *(*int32)(unsafe.Add(b, uint32(e)))
	w = l
	n = O
	goto m
i:
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	v = L
	goto l
n:
	x = 0
	f = x
	g = x
	goto s
o:
	if z == 1 {
		p = y
		goto d
	}
	A = 3
	m.StepsLeft = a - 1
	B = Fn678(m, o, A)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if B != 0 {
		D = B
		goto p
	}
	h = A
	i = o
	j = d
	k = 5
	goto b
q:
	E = l0 + 96
	goto r
u:
	if f != 0 {
		goto x
	}
	if g != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	V = Fn2806(m, q, n)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
x:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8394205, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	Fn668(m, 4, 8394269, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
v:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8471719, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return
w:
	m.StepsLeft = a - 1
	Fn668(m, 4, 8471785, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, c, h, v, K, i, L, N, w, x, O, y, f, P, z int32
	var A, B, Q, j, k, l, n, R, o, p, g, q, S, e, T, U int32
	var C, D, V, W, X, Y, E, F, Z, aa, ab, ac, r, ad, G int32
	var H, I, J, s, t, ae, af, ag, ah int64
	_ = T
	u = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto f
	}
	if h == 0 {
		goto g
	}
	i = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto h
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn678(m, i, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x != 0 {
		y = x
		goto d
	}
	j = 4
	k = i
	l = w
	n = 9
e:
	m.StepsLeft = b - 1
	Fn661(m, n, l, 0, j, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = d + -16
	S = m.G0
	e = S - 16
	m.G0 = e
	if q != 0 {
		goto j
	}
k:
	m.G0 = e + 16
	s = *(*int64)(unsafe.Add(a, uint32(c)+56))
	t = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ae = *(*int64)(unsafe.Add(a, _consts[130]))
	if t != ae {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, _consts[131]))
	if s == af {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, _consts[131])) = s
	*(*int64)(unsafe.Add(a, _consts[130])) = t
	ag = base.I64_rem_s(s, int64(1048576))
	C = base.I32_wrap_i64(ag)
	D = base.I32_wrap_i64(t)
	if p != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	ab = Fn4348(m, 0, 8395424, d+-32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = ab
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ad&64 != 0 {
		goto o
	}
	G = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto i
c:
	p = 0
	g = o
	goto b
q:
	p = base.B2i32(B != 0)
	g = f
	goto b
f:
	v = 0
	m.StepsLeft = b - 1
	Fn660(m, v, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		j = v
		k = u
		l = u
		n = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	o = 8593637
	goto c
d:
	f = y + 16
	if h != 2 {
		o = f
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch P - 2 {
	case 0:
		o = f
		goto c
	case 1:
		p = 1
		g = f
		goto b
	default:
	}
	z = 2
	A = l0 - -64
	m.StepsLeft = b - 1
	B = Fn682(m, A, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if B != 2 {
		goto q
	}
	j = z
	k = A
	l = 2
	n = 9
	goto e
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	y = N
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	T = Fn6234(m, 0, 1000, e+8)
	a = m.M
	b = m.StepsLeft
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	I = 1000000000
	J = base.I64_div_u_s(H, I)
	*(*int64)(unsafe.Add(a, uint32(q))) = J
	U = base.I32_div_u_s(base.I32_wrap_i64(H-J*I), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(U)
	goto k
m:
	m.StepsLeft = b - 1
	V = Fn1476(m, d+-20, 4, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn1662(m, 11208102)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = base.I32_wrap_i64(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	F = E
s:
	*(*float64)(unsafe.Add(a, uint32(d+-48))) = base.F64_mul(base.F64_div(base.F64_convert_i32_u(F), float64(4.294967295e+09)), float64(10))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Z = Fn4348(m, 0, 8538967, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = Z
	goto n
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = X
	goto s
o:
	G = 6
	goto p
}
func Fn2854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, p, T, q, U, r, j, V, s, W, t, u, v, w, X int32
	var k, Y, e, Z, aa, l, ab, f, ac, x, ad, y, ae, z, A, af int32
	var n, ag, g, ah, B int32
	var ai, o, h float64
	var C, D, E, F, G, H, I, aj, J, ak, al, K, am, an, i, ao int64
	var L, ap, N, O, P, Q, aq, ar, as, R, S, at int64
	_ = Z
	d = m.G0
	c = d + -64
	m.G0 = c
	p = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != p {
		goto e
	}
	j = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 5 {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	o = Fn688(m, j, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		h = o
		goto c
	}
	t = s
	u = j
	v = 9
	w = 20
g:
	m.StepsLeft = b - 1
	Fn661(m, v, t, 0, w, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	k = d + -32
	Y = m.G0
	e = Y - 16
	m.G0 = e
	if k != 0 {
		goto h
	}
i:
	m.G0 = e + 16
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	l = d + -16
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	x = Fn6234(m, ac, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(l))) = I
	aj = G - I*H
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(aj)
k:
	m.G0 = f + 16
	if base.F64_le(h, float64(1.8446744073e+10))&base.F64_ge(h, float64(0)) == 0 {
		goto l
	}
	J = base.I64_trunc_sat_f64_u(base.F64_mul(h, float64(1e+09)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	K = ak*1000 + al*1000000000
	if uint64(J) < uint64(K) {
		goto m
	}
	am = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	an = *(*int64)(unsafe.Add(a, uint32(c)+48))
	i = J - K
	ao = base.I64_div_u_s(i, int64(1000000000))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	L = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.I64_rem_u_s(L, int64(1000000000))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(ap)
	m.StepsLeft = b - 1
	z = Fn6227(m, d+-48)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto o
	}
	A = 0
p:
	if A == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[111]))
	if af != 27 {
		goto q
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = N
	n = d + -16
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	B = Fn6234(m, ah, 1, g+8)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	P = 1000000000
	Q = base.I64_div_u_s(O, P)
	*(*int64)(unsafe.Add(a, uint32(n))) = Q
	aq = O - Q*P
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(aq)
s:
	m.G0 = g + 16
	ar = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	as = *(*int64)(unsafe.Add(a, uint32(c)+48))
	R = ar - am + (as-an)*1000000000
	if uint64(i) <= uint64(R) {
		goto d
	}
	S = i - R
	at = base.I64_div_u_s(S, int64(1000000000))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	L = S
	goto n
e:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, q, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		r = 0
		t = r
		u = 0
		v = p
		w = r
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	ai = *(*float64)(unsafe.Add(a, uint32(j)))
	h = ai
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	Z = Fn6234(m, 0, 1000, e+8)
	a = m.M
	b = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(k))) = E
	aa = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aa)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[111])) = x
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 18446744073
	m.StepsLeft = b - 1
	Fn668(m, 1, 8397535, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	y = 0
	m.StepsLeft = b - 1
	Fn6150(m, y, 2, 8485894, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	goto t
o:
	*(*int32)(unsafe.Add(a, _consts[111])) = z
	A = -1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[111])) = B
	goto s
}
func Fn2863(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, c, k, A, T, l, U, V, n, B, C, W, D, E, X int32
	var Y, o, p, q, r, s, Z, F, aa, ab, G, ac, f, t, ad, ae int32
	var u, af, ag, ah, v, d, g, ai, H, I, w, x, J, K, aj, ak int32
	var L, i, N, j, O, al, am, P, h, Q, an, ao, y, z, R, ap int32
	var aq, ar int32
	var as, at int64
	e = 0
	S = m.G0
	c = S - 96
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	if k == e {
		goto j
	}
	l = l0 + 48
	m.StepsLeft = b - 1
	U = Fn696(m, l, c+32, c+12, c+80)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn697(m, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = k - 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	if D != 0 {
		goto l
	}
	E = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if X&8 == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	o = 10
	p = k
	q = Y
	r = l
	s = e
g:
	m.StepsLeft = b - 1
	Fn661(m, o, p, q, s, r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F != 0 {
		goto o
	}
p:
	G = 0
	m.StepsLeft = b - 1
	Fn4371(m, G, 8476325, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	A = 1
	m.StepsLeft = b - 1
	Fn660(m, A, -1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		o = A
		p = 0
		q = e
		r = e
		s = e
		goto g
	}
a:
	m.StepsLeft = b
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if n != 0 {
		goto q
	}
	B = 12
r:
	if n != 0 {
		goto s
	}
	C = 9
t:
	o = C
	p = 1
	q = n
	r = l
	s = B
	goto g
q:
	B = 0
	goto r
s:
	C = 2
	goto t
l:
	E = l0 - -64
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 80
	f = l0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if ad == 8 {
		goto w
	}
	if t != 0 {
		v = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != 0 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = ah
	goto v
o:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto u
	}
	goto p
c:
	m.StepsLeft = b - 1
	al = Fn3105(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if P == 0 {
		goto b
	}
	if P != 10 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q - 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = z
	if R&65280 == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aq + 1
d:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	at = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = at
	goto b
i:
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == 0 {
		goto c
	}
	if d != g {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	goto c
h:
	d = 0
	goto i
C:
	d = v
	goto i
e:
	goto C
w:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = ae
	goto e
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != 1 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ag != 0 {
		v = 0
		goto e
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ai&1 != 0 {
		goto D
	}
	L = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(i == g)
	if i == g {
		j = N
		goto f
	}
	if i != 0 {
		L = i
		goto E
	}
	j = N
f:
	O = j
F:
	if O == 0 {
		goto c
	}
	goto B
D:
	H = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if H == 0 {
		goto G
	}
	I = H + 1
	w = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = I - 1
	J = 0
	K = base.B2i32(x != J)
	if x == J {
		j = K
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+w)))
	if ak != g {
		I = x
		w = w + 4
		goto H
	}
	j = K
	goto f
G:
	O = 0
	goto F
z:
	as = *(*int64)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = as
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2883(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, b, z, A, B, C, o, D, p, h, E, i, F, q, r, G int32
	var H, f, j, I, J, k, s, l, t, K, L, n, u, N, v, d int32
	var O, w, P, e, Q, R, x, S int32
	var g int64
	y = m.G0
	b = y - 112
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	m.StepsLeft = c - 1
	A = Fn698(m, z, 8566943, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto c
	}
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 11296320 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto b
	}
	r = 0
	m.StepsLeft = c - 1
	G = Fn4876(m, q, 16, r)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	f = 8
	j = r
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(I) <= uint32(j) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = J + f
	s = 8
	l = *(*int32)(unsafe.Add(a, uint32(k-s)))
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(k-t)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = L + f
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n-t))) = K
	*(*int32)(unsafe.Add(a, uint32(n-s))) = l
	if u&65280 != 0 {
		goto l
	}
m:
	f = f + 16
	j = j + 1
	goto k
e:
	m.StepsLeft = c - 1
	o = Fn4859(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, o, p, int32(156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	goto j
b:
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	if v != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	d = Fn4851(m)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1143
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	P = m.G0
	e = P - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1144
	m.StepsLeft = c - 1
	Fn70(m, 11299020, e+8)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = e + 16
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	x = R
o:
	m.StepsLeft = c - 1
	Fn70(m, x, b+80)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
l:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	goto m
n:
	x = v
	goto o
}
func Fn2894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, c, k, t, G, l, H, I, u, v, J, n, w, d, K int32
	var x, y, z, L, e, o, N, O, A, P, Q, B, C, D, p, q int32
	var r, s, R, g, E, h, S, i, T, U, V, W, X, Y, Z, aa int32
	var j int64
	f = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-4) <= 4294967292 {
		goto f
	}
	l = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	u = 1
	m.StepsLeft = b - 1
	v = Fn678(m, l, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if v != 0 {
		n = v
		goto c
	}
	B = l
	C = u
	D = 4
h:
	p = 9
	q = D
	r = B
	s = C
d:
	m.StepsLeft = b - 1
	Fn661(m, p, s, 0, q, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if d&-32 == 2147483616 {
		goto j
	}
k:
	if g != 0 {
		goto l
	}
	E = 1148
m:
	m.StepsLeft = b - 1
	h = Fn4873(m, d+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	i = h + d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	m.StepsLeft = b - 1
	T = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	W = Fn1409(m, h, 0, V, E, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto i
f:
	t = 1
	m.StepsLeft = b - 1
	Fn660(m, t, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		p = t
		q = f
		r = f
		s = f
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	w = 1
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if k == w {
		goto r
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch K - 2 {
	case 0:
		goto s
	case 1:
		e = w
		goto e
	default:
	}
	x = 2
	y = l0 - -64
	m.StepsLeft = b - 1
	z = Fn682(m, y, x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if z == 2 {
		goto t
	}
	e = base.B2i32(z != 0)
e:
	if k != 3 {
		g = e
		goto b
	}
	o = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto u
	}
	A = 3
	m.StepsLeft = b - 1
	P = Fn685(m, o, c+12, A)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		g = e
		goto b
	}
	B = o
	C = A
	D = 0
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I
	goto c
r:
	g = 0
	goto b
s:
	e = 0
	goto e
t:
	p = 9
	q = x
	r = y
	s = 2
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	g = e
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[134])) = 0
	E = 1147
	goto m
n:
	base.MemoryCopy(m, h, n+16, d)
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4465(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, T, c, A, B, k, f, l, g, n, C, U, V, o, D, E int32
	var F, p, q, W, X, Y, G, H, r, h, s, i, t, I, Z, aa int32
	var u, J, K, L, v, w, ab, ac, ad, N, j, ae, af, O, x, ag int32
	var ah, ai, P, Q, aj, ak, al, y, am, an, ao, ap, z, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, R, S, aG int32
	var e int32
	_ = au
	d = 0
	T = m.G0
	c = T - 480
	m.G0 = c
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	A = 8565104
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 0 {
		goto e
	}
	F = A
f:
	p = F
	q = 0
c:
	m.StepsLeft = a - 1
	W = Fn6299(m, q)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	Y = Fn6299(m, X)
	b = m.M
	a = m.StepsLeft
	G = 8565104
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if H != 0 {
		goto g
	}
	L = G
h:
	v = L
	w = 0
d:
	m.StepsLeft = a - 1
	ab = Fn6299(m, w)
	b = m.M
	a = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	m.StepsLeft = a - 1
	ad = Fn6299(m, ac)
	b = m.M
	a = m.StepsLeft
	if W-Y != 0 {
		goto i
	}
	N = 7
j:
	j = l1 + N
	m.StepsLeft = a - 1
	ae = Fn1387(m, j)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		e = d
		goto b
	}
	if ab-ad != 0 {
		goto k
	}
	O = 7
l:
	x = l2 + O
	m.StepsLeft = a - 1
	ag = Fn1387(m, x)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn6259(m, j, x)
	b = m.M
	a = m.StepsLeft
	if ai == -1 {
		goto m
	}
	R = 1
	S = 0
	m.StepsLeft = a - 1
	Fn2898(m, R, S, S)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = R
b:
	m.G0 = c + 480
	m.StepsLeft = a
	return e
e:
	k = l1 + 1
	f = A
	l = 6
	g = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = 0
	if base.B2i32(n == C)|base.B2i32(l == C) != 0 {
		p = f
		q = g
		goto c
	}
	if g != n {
		goto o
	}
p:
	o = 1
	D = f + o
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E != 0 {
		k = k + o
		f = D
		l = l - o
		g = E
		goto n
	}
	F = D
	goto f
o:
	m.StepsLeft = a - 1
	U = Fn6299(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn6299(m, n)
	b = m.M
	a = m.StepsLeft
	if U != V {
		p = f
		q = g
		goto c
	}
	goto p
g:
	r = l2 + 1
	h = G
	s = 6
	i = H
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	I = 0
	if base.B2i32(t == I)|base.B2i32(s == I) != 0 {
		v = h
		w = i
		goto d
	}
	if i != t {
		goto r
	}
s:
	u = 1
	J = h + u
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if K != 0 {
		r = r + u
		h = J
		s = s - u
		i = K
		goto q
	}
	L = J
	goto h
r:
	m.StepsLeft = a - 1
	Z = Fn6299(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn6299(m, t)
	b = m.M
	a = m.StepsLeft
	if Z != aa {
		v = h
		w = i
		goto d
	}
	goto s
i:
	N = 0
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	O = 0
	goto l
m:
	P = *(*int32)(unsafe.Add(b, _consts[111]))
	if P == 75 {
		goto t
	}
	m.StepsLeft = a - 1
	aD = Fn808(m, P, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = aD
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, 1, 25, 8432873, c - -64)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = d
	goto b
t:
	Q = 0
	m.StepsLeft = a - 1
	aj = Fn3003(m, j, x, Q, Q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	aA = Fn808(m, az, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aA
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, 0, 32, 8432873, c+48)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = d
	goto b
u:
	m.StepsLeft = a - 1
	al = Fn6505(m, j, c+80, 0)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	aw = Fn808(m, av, c+224, 256)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = aw
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, 0, 28, 8432873, c+32)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = d
	goto b
v:
	*(*int32)(unsafe.Add(b, _consts[111])) = 52
	y = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	am = Fn808(m, y, c+224, 256)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = am
	ao = base.B2i32(y != 63)
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, ao, 31, 8432873, c+16)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if y != 63 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[111])) = 52
	z = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	aq = Fn808(m, z, c+224, 256)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = aq
	as = base.B2i32(z != 63)
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, as, 31, 8432873, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if z != 63 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	au = Fn6256(m, j)
	b = m.M
	a = m.StepsLeft
	e = 1
	goto b
}
func Fn2977(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, ad, n, ae, A, B, af, C, c, D, ag, o, ah, p, ai int32
	var q, aj, r, ak, w, e, E, F, G, H, x, I, J, K, y, L int32
	var N, al, j, O, P, z, am, an, Q, R, ao, S, ap, T, U, V int32
	var aq, k, W, X, Y, Z, f, g, h, i, ar, s, l, aa, as, at int32
	var au, av, ab, ac, aw, t, u, ax, ay, az, aA, aB int32
	d = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(v-5) <= 4294967292 {
		goto j
	}
	n = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ae != 6 {
		goto k
	}
	C = *(*int32)(unsafe.Add(b, uint32(n)))
	if C != 0 {
		c = C
		goto f
	}
	P = 0
l:
	z = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if am == 6 {
		goto m
	}
	Q = 2
	m.StepsLeft = a - 1
	R = Fn678(m, z, Q)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if R != 0 {
		S = R
		goto g
	}
	f = z
	g = 9
	h = 4
	i = Q
b:
	m.StepsLeft = a - 1
	Fn661(m, g, i, 0, h, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	aa = 16
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(b, _consts[108]))
	if ab != 0 {
		t = ab
		goto h
	}
	m.StepsLeft = a - 1
	ac = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[108])) = ac
	t = ac
h:
	m.StepsLeft = a - 1
	u = Fn3062(m, P+aa, S+aa, s|8, 0, t)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2954(m, t)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(b, uint32(u)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = az
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(u)+64)))
	aB = aA | 16
	*(*uint16)(unsafe.Add(b, uint32(u)+64)) = uint16(aB)
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn660(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		f = d
		g = 1
		h = d
		i = d
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	D = 16
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = c + D
	if o&3 == 0 {
		e = o
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ah == 0 {
		goto p
	}
	p = c + 17
	if p&3 == 0 {
		e = p
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ai == 0 {
		j = p
		goto e
	}
	q = c + 18
	if q&3 == 0 {
		e = q
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aj == 0 {
		j = q
		goto e
	}
	r = c + 19
	if r&3 == 0 {
		e = r
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ak == 0 {
		j = r
		goto e
	}
	w = c + 20
	if w&3 != 0 {
		j = w
		goto e
	}
	e = w
d:
	E = e - 5
	F = e - 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	H = E + G
	x = F + G
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = x
		goto q
	}
	K = H
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 1
	N = K + L
	al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if al != 0 {
		K = N
		y = y + L
		goto r
	}
	j = N
e:
	O = j - o
s:
	if ag == O {
		P = c
		goto l
	}
	f = n
	g = 9
	h = D
	i = 1
	goto b
k:
	A = 1
	m.StepsLeft = a - 1
	B = Fn678(m, n, A)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if B != 0 {
		c = B
		goto f
	}
	f = n
	g = 9
	h = 16
	i = A
	goto b
p:
	O = 0
	goto s
g:
	if v == 2 {
		goto t
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch ap - 2 {
	case 0:
		goto u
	case 1:
		k = 1
		goto i
	default:
	}
	T = 3
	U = l0 + 80
	m.StepsLeft = a - 1
	V = Fn682(m, U, T)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if V == 2 {
		goto v
	}
	k = base.B2i32(V != 0)
i:
	W = 4
	if v != W {
		s = k
		l = d
		goto c
	}
	X = l0 + 96
	Y = 9
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if Z == Y {
		goto w
	}
	if Z == 1 {
		s = k
		l = d
		goto c
	}
	f = X
	g = Y
	h = 15
	i = W
	goto b
m:
	an = *(*int32)(unsafe.Add(b, uint32(z)))
	S = an
	goto g
t:
	s = 0
	l = d
	goto c
u:
	k = 0
	goto i
v:
	f = U
	g = 9
	h = 2
	i = T
	goto b
w:
	s = k
	l = X
	goto c
n:
	at = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	au = Fn84(m, l, 8398808, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = au
	goto h
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn3243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h, B, g, C, D, c, d, k, E, l, F, n, o, G, p int32
	var H, I, q, J, K, r, L, N, s, f, O, t, i, P, u, Q int32
	var v, R, S, w, T, U, x, V, W, X, Y, j, Z, y, aa, z int32
	var ab, ac, ad, ae, e int32
	_ = W
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if D != 6 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = k + o
	m.StepsLeft = b - 1
	f = Fn4873(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	t = f + 16
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = P + 1
	if u != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L&N&512 | 22
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 262
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		e = l1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		goto d
	}
	e = l1
a:
	m.StepsLeft = b
	return e + 28
d:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	e = l1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 0 {
		goto l
	}
	x = g
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	W = Fn4593(m, l0+V, x, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ad
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + E
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&64 != 0 {
		goto n
	}
	n = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	e = l1
	goto a
n:
	n = 6
	goto o
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + G
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	q = 262
q:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		e = l1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		e = l1
		goto a
	}
	goto d
p:
	q = 6
	goto q
b:
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, t, d+16, i)
	goto i
j:
	base.MemoryCopy(m, t+i, c+16, u)
	goto k
l:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	x = 11295328
	goto m
}
func Fn3390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, B, C, p, q, D, h, E, F, G, H, I, i, J int32
	var r, s, t, K, j, u, L, e, v, N, w, k, x, O, P, Q int32
	var R, S, T, U, y, l, V, W, X, Y, Z, aa, ab, n, ac, ad int32
	var ae, af, ag, z, ah, o, ai, d, aj, ak, al, f int32
	var am int64
	A = m.G0
	c = A - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&7296 == 0 {
		goto c
	}
	if g&128 == 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if B&2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3133(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 11295328
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r&65280 == 0 {
		e = l2
		goto f
	}
	if r&255 == 10 {
		goto i
	}
	j = l2
j:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	e = j
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = w & 255
	if int32(uint32(k)>>(uint(x)%32))&1 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if base.B2i32(k&29360128 == 0)|base.B2i32(x != 8) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	m.StepsLeft = b - 1
	S = Fn3139(m, R, c+8, Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = U
l:
	l = c + 16
	m.StepsLeft = b - 1
	V = Fn3130(m, y, l, int32(uint32(P)>>31), 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3140(m, l0, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 11295328
	goto b
e:
	p = 0
	if base.B2i32(l4 == p)|base.B2i32(g&7168 == p) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	if q == 0 {
		goto m
	}
	h = q
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == E {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if F&8 == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	I = Fn4293(m, H, h)
	a = m.M
	b = m.StepsLeft
	i = I
g:
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3137(m, l0, 8392698)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		f = 11295328
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	D = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	h = D
	goto n
o:
	i = 1
	goto g
p:
	i = 0
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if K == 0 {
		e = t
		goto f
	}
	j = t
	goto j
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Z & -3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aa == 0 {
		d = l1
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ab == 10 {
		goto q
	}
	o = l1
r:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	d = o
h:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	f = d
	goto b
k:
	y = k
	goto l
q:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ac != 0 {
		goto s
	}
	z = n + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if ah == 0 {
		d = z
		goto h
	}
	o = z
	goto r
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	af = Fn3174(m, l1, c+16, 2, int32(uint32(ae)>>31), l3)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	goto b
}
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, l, n, G, H, f, I, o, J, p, q, K, h, L, N int32
	var i, O, P, Q, R, S, T, r, c, U, V, s, W, X, t, Y int32
	var Z, aa, u, ab, ac, v, d, w, x, y, ad, j, z, ae, g, af int32
	var A, B, C, ag, k, ah, D, ai, E, aj, ak, al int32
	var am int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + F
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + l
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if G == 0 {
		goto h
	}
	f = n
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch I - 8 {
	case 0:
		p = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, e, l0+R, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	d = 11295328
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		g = d
		goto e
	}
	if w&255 == 10 {
		goto m
	}
	j = d
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
	g = j
e:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+A))) = am
	B = af
	C = A
o:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = B
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ah == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ai - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 56
h:
	m.StepsLeft = b - 1
	Fn3171(m, l, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		f = 11295328
		goto i
	}
a:
	m.StepsLeft = b
	return 0
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 10 {
		goto p
	}
	s = f
q:
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, r, s, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	v = 0
	if base.B2i32(ac == v)|base.B2i32(t == v) != 0 {
		goto b
	}
	d = t
	goto l
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	i = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		r = i
		c = i
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = 0
	C = Q
	goto o
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto k
	}
	p = o + 8
	goto d
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = N
	c = 0
	goto g
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	s = V + 8
	goto q
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if ad == 0 {
		g = y
		goto e
	}
	j = y
	goto n
}
func Fn3416(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, k, l, K, L, f, N, n, O, o, p, q, r, s, P int32
	var Q, h, t, R, u, v, S, T, w, U, V, i, W, X, Y, x int32
	var c, Z, aa, y, ab, ac, z, ad, ae, af, A, ag, ah, B, d, C int32
	var D, E, ai, j, F, aj, g, ak, G, H, I, al int32
	var am int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if K == 0 {
		goto g
	}
	f = l
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch N - 8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3171(m, u, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 11295328
l:
	m.StepsLeft = b - 1
	Fn3389(m, e, w, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	d = 11295328
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		g = d
		goto e
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
	g = j
e:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+G))) = am
	H = G
	I = ak
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = I
b:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 56
g:
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		f = 11295328
		goto h
	}
a:
	m.StepsLeft = b
	return 0
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z == 10 {
		goto q
	}
	y = f
r:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	z = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, x, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(ah == B)|base.B2i32(z == B) != 0 {
		goto b
	}
	d = z
	goto m
s:
	m.StepsLeft = b - 1
	i = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i != 0 {
		x = i
		c = i
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = Y
	I = 0
	goto p
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3171(m, q, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	h = 11295328
	t = Q
u:
	if t&255 != 6 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	x = R
	c = 0
	goto f
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if O != 8 {
		goto j
	}
	o = n + 8
	goto d
t:
	h = r
	t = s
	goto u
k:
	w = v
	goto l
q:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aa + 8
	goto r
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ai == 0 {
		g = E
		goto e
	}
	j = E
	goto o
}
func Fn3428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, c, v, w, x, e, f, h, o, y, z, d, A, B, i int32
	var C, D, E, F, G, H, I, J, p, K, L, N, j, q, O, k int32
	var P, Q, R, g, S, T, U, V, W, X, Y, l, Z, r, aa, s int32
	var ab, ac, ad, t, ae int32
	n = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	if l1 == n {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w != 0 {
		e = l1
		goto d
	}
	m.StepsLeft = b - 1
	Fn3164(m, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 11295328
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if h&6 != 0 {
		goto i
	}
	if h != 8 {
		goto j
	}
	o = l3 + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y != 0 {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn3171(m, f, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 11295328
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.StepsLeft = b - 1
	i = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, 0, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
	R = m.G0
	g = R - 16
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8394052, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = g + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+W)+8)) = 1
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if X&6 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	l = l3 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Z == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = ad - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if t == 0 {
		goto l
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	e = 0
	goto d
a:
	m.StepsLeft = b
	return
i:
	d = l3 + f
	goto b
j:
	if h != 1 {
		d = n
		goto b
	}
	d = f
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[137])))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, i, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto m
	}
n:
	p = c + 16
	if p == i {
		goto o
	}
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if L == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = l3 + N
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if q&65280 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
g:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, l0, e, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4547(m, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
l:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, h, q, y, z, c, i, r, A, B, j, C, D, g, E int32
	var s, k, t, F, G, H, I, d, l, J, K, L, N, O, P, e int32
	var Q, n, R, S, o, u, T, U, V, W, p, X, v, Y, w, Z int32
	var aa, ab int32
	_ = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if h&6 != 0 {
		goto h
	}
	if h != 8 {
		goto i
	}
	q = l0 + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y != 0 {
		c = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn3171(m, f, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 11295328
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = A + B
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, r, 2, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3441(m, i, r, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if V&6 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 56
h:
	c = l0 + f
	goto c
i:
	if h != 1 {
		c = 0
		goto c
	}
	c = f
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 15 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto b
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if u&65280 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if J&33554431 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3440(m, l, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = d
	goto e
k:
	if s != 10 {
		d = g
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	t = k + 8
	F = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if F == 0 {
		d = t
		goto f
	}
	m.StepsLeft = b - 1
	Fn3421(m, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = t
	goto e
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[137])))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = d
	goto e
}
func Fn3550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, z, e, A, f, B, g, C, D, E, F, G, H, I, J, K int32
	var k, l, L, h, N, O, t, P, Q, R, S, n, o, p, i, u int32
	var T, U, V, d, W, v, w, q, r, j, X, c, x, Y, Z, aa int32
	var y, ab, ac int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 6 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	H = Fn4570(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+J<<2))) = H
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	if K == 0 {
		goto b
	}
	k = s
	l = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(k) <= uint32(L) {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = e
	o = S + 1
	p = 512
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	w = l0 + V
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 22
	q = v
	r = e
	j = d + 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(q) <= uint32(X) {
		goto m
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ac)
	m.StepsLeft = b
	return l1 + 28
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if C&64 == 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+E<<2))) = g
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto o
f:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	k = k + 1
	l = l + 4
	goto h
k:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = n + 4
	o = o - 1
	p = p & U & 512
	i = T + i
	goto j
m:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	q = q + 1
	r = r + 4
	j = Y + j
	goto l
p:
	base.MemoryCopy(m, j, c+16, x)
	goto q
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, o, z, A, B, C, d, D, E, F, g, k, G, p, q int32
	var H, r, I, J, K, c, s, e, L, N, t, O, P, u, Q, h int32
	var l, R, S, v, w, T, n, x, U, i, V, j int32
	var W, X int64
	y = m.G0
	f = y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = l0 + 4
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3190(m, o, A, f+12, B+C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(k) <= 12 {
		goto f
	}
	p = k - 1
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(q) <= uint32(p) {
		goto g
	}
	r = p
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+r*20)+11)))
	if J&6 == 0 {
		goto b
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + K
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	u = P
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	j = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = E
	goto c
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + Q
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		goto l
	}
	if l&65280 == 0 {
		i = h
		goto d
	}
	if l&255 == 10 {
		goto m
	}
	n = h
n:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	i = n
d:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	j = l1 + 28
	goto c
f:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if int32(uint32(G)>>(uint(k<<1)%32))&192 != 0 {
		goto i
	}
	goto b
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if H&64 == 0 {
		goto b
	}
	r = q
	goto h
j:
	if s == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	u = e
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = S + 28
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = v + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if T == 0 {
		i = w
		goto d
	}
	n = w
	goto n
}
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, h, n, R, o, S, c, f, T, U, V, W, X, Y, Z, aa int32
	var ab, x, ac, d, p, y, ad, z, q, A, i, j, ae, B, af, ag int32
	var C, r, D, s, t, ah, g, ai, aj, ak, E, al, F, am, G, H int32
	var k, an, ao, u, ap, e, I, J, K, aq, v, L, ar, l, as, N int32
	var at, au, w, av, O, aw, P, ax, ay, az int32
	var aA int64
	Q = m.G0
	h = Q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if S == 7 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 1 {
		goto n
	}
	x = 0
o:
	m.StepsLeft = b - 1
	Fn3661(m, o, n+x, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if av == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return az + 28
b:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I&65280 == 0 {
		l = e
		goto f
	}
	if I&255 == 10 {
		goto q
	}
	v = e
r:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
	l = v
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(N))) = aA
	goto p
c:
	e = 11295328
	goto b
g:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai&4 != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = F + (am|g)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto u
	}
	k = H + F
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g == an {
		goto v
	}
w:
	G = k + 12
	goto t
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(p+(y|ad)<<2)))
	if z == -1 {
		goto i
	}
	q = z + p
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A == d {
		s = q
		goto j
	}
	i = q
	j = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != y) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != af {
		goto k
	}
	m.StepsLeft = b - 1
	ag = Fn6380(m, j+16, d+16, B)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == -1 {
		goto i
	}
	r = C + p
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D != d {
		i = r
		j = D
		goto x
	}
	s = r
j:
	t = s
y:
	if t != 0 {
		e = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn3157(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
m:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	f = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch T - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	m.StepsLeft = b - 1
	X = Fn3166(m, c, f, h+8, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch X - 4 {
	case 0:
		goto D
	default:
		goto c
	case 2:
		goto E
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	f = W + 8
	goto z
B:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	d = V
	goto h
A:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	g = U
	goto g
D:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = aa
	goto g
E:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = Z
	goto h
a:
	m.StepsLeft = b
	return 0
n:
	x = 16
	goto o
i:
	t = 0
	goto y
d:
	m.StepsLeft = b - 1
	Fn3155(m, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
s:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aj) <= uint32(g) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = ak + g<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if al == 0 {
		goto d
	}
	e = E
	goto b
F:
	if u != 0 {
		e = u
		goto b
	}
	goto d
l:
	goto F
u:
	u = 0
	goto l
v:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ao == 0 {
		u = k
		goto l
	}
	goto w
q:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = J + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aq == 0 {
		l = K
		goto f
	}
	v = K
	goto r
}
func Fn3699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, h, p, q, y, z, g, A, B, c, C, r, D, s int32
	var i, E, F, t, G, e, k, H, I, l, J, K, L, f, N, O int32
	var j, P, Q, R, S, T, n, u, o, U, V, W, X, v, Y, Z int32
	var aa int32
	var ab int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y == 0 {
		goto f
	}
	g = q
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch C - 8 {
	case 0:
		s = h
		goto d
	default:
	case 2:
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn3389(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aa + 28
f:
	m.StepsLeft = b - 1
	Fn3171(m, p, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = 11295328
		goto g
	}
b:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	t = Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = t
	k = t
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 1, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 15 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if D != 8 {
		goto i
	}
	s = r + 8
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	u = A & 3
	if u == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if U&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, n, o, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = F
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	f = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if c == f {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if S == 0 {
		n = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P != 1 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn4869(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, z, c, g, h, o, p, A, q, i, B, C, D int32
	var E, r, F, e, k, G, H, l, I, J, K, f, L, N, j, O int32
	var P, Q, R, S, s, T, U, t, V, W, n, X, u, Y, v, Z int32
	var aa, ab int32
	var ac int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	g = l0 + y
	h = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch o - 8 {
	case 0:
		q = h
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3389(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if X == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ab + 28
g:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 2, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 15 {
		s = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	r = Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = r
	k = r
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = C
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 2, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == f {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if R == 0 {
		s = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O != 1 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = ac
	m.StepsLeft = b - 1
	Fn4869(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, A, c, i, o, p, B, q, g, j, C, D, E int32
	var r, F, e, k, G, H, l, I, J, K, f, L, N, h, O, P int32
	var Q, R, s, t, S, T, u, U, V, n, W, v, X, w, Y, Z int32
	var aa int32
	var ab int64
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + A
	i = l0 + y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o - 8 {
	case 0:
		q = i
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if W == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aa + 28
g:
	G = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, 5, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if s == 15 {
		goto k
	}
	if s != 0 {
		t = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	r = Fn4570(m, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = r
	k = r
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	j = l0 + z
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	k = D
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 8 {
		goto d
	}
	q = p + 8
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, k, 5, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == f {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if R == 0 {
		t = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O != 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ab, ac, d, g, ad, ae, h, D, E, F, af, ag, ah, G, H int32
	var ai, aj, i, I, e, r, J, ak, K, s, L, j, k, al, N, am int32
	var an, O, t, P, u, v, Q, f, w, R, ao, S, x, T, l, n int32
	var ap, U, aq, ar, V, y, W, z, A, X, c, as, at, au, av, o int32
	var aw, ax, p, Y, Z, aa, ay, az, B, aA, aB, aC, aD, aE, aF, q int32
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	if base.B2i32(d == C)|d&1 == C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 16
	H = ah + G
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G0
	i = aj - G
	m.G0 = i
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	r = *(*int32)(unsafe.Add(a, uint32(I)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r+(J|ak)<<2)))
	if K == -1 {
		goto d
	}
	s = K + r
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L == e {
		u = s
		goto e
	}
	j = s
	k = L
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(al != J) != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != am {
		goto f
	}
	m.StepsLeft = b - 1
	an = Fn6380(m, k+16, e+16, N)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		u = j
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto d
	}
	t = O + r
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if P != e {
		j = t
		k = P
		goto m
	}
	u = t
e:
	v = u
n:
	if v == 0 {
		goto o
	}
	X = v
p:
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	if c != 0 {
		goto q
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8575757, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
b:
	m.G0 = i + 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = aF
c:
	m.StepsLeft = b
	return q + 28
l:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + ae
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if D&65280 == 0 {
		q = l1
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&15 != 8 {
		goto r
	}
	F = 0
s:
	if F == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4551(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = l1
	goto c
r:
	F = E & 128
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
	q = l1
	goto c
a:
	m.StepsLeft = b
	return 0
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ax
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if Y&65280 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Z&15 != 8 {
		goto u
	}
	aa = 0
v:
	if aa == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4551(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B&4 != 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+aE))) = c
	goto b
d:
	v = 0
	goto n
o:
	if ai&2048 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[138]))
	f = *(*int32)(unsafe.Add(a, uint32(H)+16))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(w+(R|ao)<<2)))
	if S == -1 {
		goto i
	}
	x = S + w
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if T == f {
		z = x
		goto j
	}
	l = x
	n = T
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(ap != R) != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U != aq {
		goto k
	}
	m.StepsLeft = b - 1
	ar = Fn6380(m, n+16, f+16, U)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		z = l
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V == -1 {
		goto i
	}
	y = V + w
	W = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if W != f {
		l = y
		n = W
		goto y
	}
	z = y
j:
	A = z
z:
	if A == 0 {
		goto g
	}
	X = A
	goto p
i:
	A = 0
	goto z
u:
	aa = Z & 128
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
	goto h
x:
	if B&16 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B | 16
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3152(m, c, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC & -17
	goto b
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, B, h, o, p, C, i, f, q, D, E, F, c, G, H int32
	var I, J, K, L, j, N, O, r, P, Q, R, s, k, g, S, t int32
	var T, U, u, v, w, l, V, n, W, X, d, x, Y, Z, aa, y int32
	var ab, ac, z int32
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + B
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch o - 6 {
	case 0:
		i = h
		goto d
	case 1, 2, 3:
		goto b
	case 4:
		goto f
	default:
	}
	if o == 0 {
		goto g
	}
b:
	y = 0
	m.StepsLeft = b - 1
	Fn4371(m, y, 8472083, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ac
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
g:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	if aa != 0 {
		goto c
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j&1 != 0 {
		goto j
	}
	r = j
k:
	if r != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	s = q
	k = 0
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = g + S + 3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 1 {
		goto n
	}
	w = t
o:
	l = w << 4
	V = *(*int32)(unsafe.Add(a, _consts[139]))
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(V-n) < uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = n + l
	d = n
	x = k
q:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	z = l1 + 28
	goto h
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	c = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, e+12, D, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3158(m, I, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if C != 6 {
		goto b
	}
	i = p + 8
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	r = O
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = R
	k = 776
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(u) < uint32(g) {
		goto r
	}
	v = g
s:
	w = U + t - v
	goto o
r:
	v = u
	goto s
p:
	m.StepsLeft = b - 1
	W = Fn3126(m, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	x = k | 262144
	goto q
}
func Fn3853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, O, f, P, Q, u, v, R, S, l, T, U, V, d, c, w int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag, x, ah, ai, aj int32
	var y, z, g, ak, A, B, o, p, C, D, al, am, E, h, F, i int32
	var G, an, q, j, k, ao, H, ap, aq, I, J, K, r, ar, s, as int32
	var at, e, L, au, av, aw, N int32
	t = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	if u == t {
		goto h
	}
	d = u
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if c == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 8 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == aa {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&4 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8571648, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = aw
k:
	m.G0 = f + 16
	m.StepsLeft = b
	return N
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	l = Fn3121(m, R, S, 512)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(U+V))) = l
	d = l
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	w = 0
	m.StepsLeft = b - 1
	Fn4371(m, w, 8434370, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto l
	}
	x = n
m:
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&16 != 0 {
		q = d
		j = t
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 8 {
		goto g
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if d == g {
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ak&1 != 0 {
		goto o
	}
	E = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(h == d)
	if h == d {
		i = F
		goto d
	}
	if h != 0 {
		E = h
		goto p
	}
	i = F
d:
	G = i
q:
	if G == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = an
	j = y
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = k + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 1 {
		goto r
	}
	K = H
s:
	r = K << 4
	ar = *(*int32)(unsafe.Add(a, _consts[139]))
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(ar-s) < uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = s + r
	e = s
	L = j
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	N = l1 + 28
	goto k
l:
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+n)))
	x = ag
	goto m
g:
	m.StepsLeft = b - 1
	Fn3159(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
n:
	q = z
	j = y
	goto f
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto v
	}
	B = A + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		i = D
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+288))
	am = *(*int32)(unsafe.Add(a, uint32(al+o)))
	if am != d {
		B = p
		o = o + 4
		goto w
	}
	i = D
	goto d
v:
	G = 0
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(I) < uint32(k) {
		goto x
	}
	J = k
y:
	K = aq + H - J
	goto s
x:
	J = I
	goto y
t:
	m.StepsLeft = b - 1
	as = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = as
	L = j | 262144
	goto u
}
func Fn3855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, t, Q, R, l, u, v, S, T, U, V, d, W int32
	var X, Y, Z, aa, ab, ac, ad, w, ae, n, af, ag, x, ah, e, ai int32
	var aj, y, z, g, ak, A, B, o, p, C, D, al, am, E, h, F int32
	var i, G, an, q, j, k, ao, H, ap, aq, I, J, K, r, ar, s int32
	var as, at, f, L, au, av, aw int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if c == Q {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if v != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	U = Fn4330(m, c, u, l+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
j:
	if d == 0 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if Z&12 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if ab&2 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = ac + ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = c
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 2 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto l
	}
	x = n
m:
	if x != 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&16 != 0 {
		q = c
		j = 0
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 8 {
		goto g
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if c == g {
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak&1 != 0 {
		goto o
	}
	E = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(h == c)
	if h == c {
		i = F
		goto c
	}
	if h != 0 {
		E = h
		goto p
	}
	i = F
c:
	G = i
q:
	if G == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = an
	j = y
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+44))
	H = k + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap != 1 {
		goto r
	}
	K = H
s:
	r = K << 4
	ar = *(*int32)(unsafe.Add(a, _consts[139]))
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(ar-s) < uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = s + r
	f = s
	L = j
u:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw
h:
	R = *(*int32)(unsafe.Add(a, uint32(t+4)))
	e = R
	goto b
i:
	m.StepsLeft = b - 1
	S = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = S
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3158(m, c, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
l:
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+n)))
	x = ag
	goto m
g:
	m.StepsLeft = b - 1
	Fn3159(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
n:
	q = z
	j = y
	goto f
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto v
	}
	B = A + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		i = D
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+288))
	am = *(*int32)(unsafe.Add(a, uint32(al+o)))
	if am != c {
		B = p
		o = o + 4
		goto w
	}
	i = D
	goto c
v:
	G = 0
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+60))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) < uint32(k) {
		goto x
	}
	J = k
y:
	K = aq + H - J
	goto s
x:
	J = I
	goto y
t:
	m.StepsLeft = b - 1
	as = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	L = j | 262144
	goto u
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d, P, k, t, u, Q, l, v, w, R, S, T, U, c, V int32
	var W, X, Y, n, Z, aa, x, ab, ac, ad, y, z, f, ae, A, B int32
	var o, p, C, D, af, ag, E, g, F, h, G, ah, q, i, j, ai int32
	var H, aj, ak, I, J, K, r, al, s, am, an, e, L, ao, ap, aq int32
	var ar, N, as, at int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + P
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch t - 6 {
	case 0:
		l = k
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto j
	default:
	}
	if t == 0 {
		goto k
	}
c:
	N = 0
	m.StepsLeft = b - 1
	Fn4371(m, N, 8472083, N)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at
k:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[84]))
	if ar != 0 {
		goto b
	}
	goto c
f:
	if c == 0 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto m
	}
	x = n
n:
	if x != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&16 != 0 {
		q = d
		i = 0
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ad != 8 {
		goto i
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if d == f {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto p
	}
	E = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == d)
	if g == d {
		h = F
		goto d
	}
	if g != 0 {
		E = g
		goto q
	}
	h = F
d:
	G = h
r:
	if G == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = ah
	i = y
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = j + ai + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj != 1 {
		goto s
	}
	K = H
t:
	r = K << 4
	al = *(*int32)(unsafe.Add(a, _consts[139]))
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(al-s) < uint32(r) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = s + r
	e = s
	L = i
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
w:
	m.StepsLeft = b - 1
	T = Fn4330(m, d, v, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = T
	goto f
e:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if w == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if Q != 6 {
		goto c
	}
	l = u + 8
	goto e
a:
	m.StepsLeft = b
	return 0
l:
	V = *(*int32)(unsafe.Add(a, _consts[84]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3158(m, d, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	x = aa
	goto n
i:
	m.StepsLeft = b - 1
	Fn3159(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	q = z
	i = y
	goto h
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if A == 0 {
		goto x
	}
	B = A + 1
	o = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		h = D
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o)))
	if ag != d {
		B = p
		o = o + 4
		goto y
	}
	h = D
	goto d
x:
	G = 0
	goto r
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(I) < uint32(j) {
		goto z
	}
	J = j
A:
	K = ak + H - J
	goto t
z:
	J = I
	goto A
u:
	m.StepsLeft = b - 1
	am = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	L = i | 262144
	goto v
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, i, O, d, P, c, t, Q, R, S, T, U, V, W, X int32
	var Y, o, Z, aa, u, ab, ac, ad, v, w, j, ae, x, y, p, q int32
	var z, A, af, ag, B, k, C, l, D, ah, ai, aj, E, F, ak, al int32
	var g, f, n, am, G, an, ao, H, I, J, r, ap, s, aq, ar, e int32
	var K, as, at, L int32
	h = 0
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3118(m, h, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if c == 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if R != 8 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == U {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&4 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8571648, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = at
h:
	m.G0 = i + 16
	m.StepsLeft = b
	return L
a:
	m.StepsLeft = b
	return 0
g:
	t = 0
	m.StepsLeft = b - 1
	Fn4371(m, t, 8434370, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto i
	}
	u = o
j:
	if u != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&16 == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 1
	if uint32(E) < uint32(aj&15-E) {
		g = d
		f = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 8 {
		g = F
		f = h
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)+16))
	g = al
	f = h
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	G = n + am + 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an != 1 {
		goto l
	}
	J = G
m:
	r = J << 4
	ap = *(*int32)(unsafe.Add(a, _consts[139]))
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(ap-s) < uint32(r) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = s + r
	e = s
	K = f
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	L = l1 + 28
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	u = aa
	goto j
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ad != 8 {
		goto p
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == j {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto r
	}
	B = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(k == d)
	if k == d {
		l = C
		goto e
	}
	if k != 0 {
		B = k
		goto s
	}
	l = C
e:
	D = l
t:
	if D != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = ah
		f = v
		goto b
	}
p:
	m.StepsLeft = b - 1
	Fn3159(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
q:
	g = w
	f = v
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if x == 0 {
		goto u
	}
	y = x + 1
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = y - 1
	z = 0
	A = base.B2i32(q != z)
	if q == z {
		l = A
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+p)))
	if ag != d {
		y = q
		p = p + 4
		goto v
	}
	l = A
	goto e
u:
	D = 0
	goto t
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(H) < uint32(n) {
		goto w
	}
	I = n
x:
	J = ao + G - I
	goto m
w:
	I = H
	goto x
n:
	m.StepsLeft = b - 1
	aq = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
	K = f | 262144
	goto o
}
func Fn3889(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, b, E, F, G, H, q, d, r, s, I, i, t, u, j int32
	var J, K, g, k, v, l, L, N, w, O, P, n, h, Q, x, R int32
	var y, z, A, o, S, p, T, U, e, B, V, W, X, Y, Z, aa int32
	var ab, ac, C int32
	f = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	F = Fn753(m, E, f, f, f, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	m.StepsLeft = c - 1
	Fn4373(m, 8432524, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4827(m, aa)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = ac
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return C
a:
	m.StepsLeft = c
	return 0
d:
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&4194304 != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 35652360
	k = K
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v != 2 {
		n = v
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto i
	}
	w = l
j:
	if w != 0 {
		n = 2
		goto c
	}
	m.StepsLeft = c - 1
	Fn3183(m, d)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = P
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = h + Q + 3
	if n != 1 {
		goto k
	}
	A = x
l:
	o = A << 4
	S = *(*int32)(unsafe.Add(a, _consts[139]))
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(S-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = p + o
	e = p
	B = g
n:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	C = l1 + 28
	goto f
g:
	s = d - 48
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto o
	}
	t = 37748736
p:
	if i != 0 {
		goto q
	}
	u = q
r:
	g = r&8388608 | t
	k = u
	goto b
o:
	t = 37749512
	goto p
q:
	u = i
	goto r
h:
	g = 33554432
	k = q
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	N = *(*int32)(unsafe.Add(a, uint32(L+l)))
	w = N
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)+60))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(y) < uint32(h) {
		goto s
	}
	z = h
t:
	A = R + x - z
	goto l
s:
	z = y
	goto t
m:
	m.StepsLeft = c - 1
	T = Fn3126(m, o)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	B = g | 262144
	goto n
}
func Fn3918(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, r, I, J, s, i, K, t, L, u, N, j, v, w int32
	var k, O, P, x, Q, R, S, T, d, l, g, y, n, U, V, z int32
	var W, A, X, e, o, Y, B, Z, C, D, E, p, aa, f, q, ab int32
	var h, F int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if r == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	I = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, b+12, b+4, 0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if K&64 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto f
	}
	d = i
	l = s
	g = 33554432
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 2 {
		e = d
		o = y
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto g
	}
	z = n
h:
	if z != 0 {
		e = d
		o = 2
		goto d
	}
	m.StepsLeft = c - 1
	Fn3183(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	e = A
	o = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	B = l1 + Y + 3
	if o != 1 {
		goto i
	}
	E = B
j:
	p = E << 4
	aa = *(*int32)(unsafe.Add(a, _consts[139]))
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(aa-f) < uint32(p) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = f + p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	h = f
l:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = h
m:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
f:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = S
	l = T
	g = 35652360
	goto c
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	x = 0
	m.StepsLeft = c - 1
	Fn4371(m, x, 8489576, b)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		F = x
		goto m
	}
a:
	m.StepsLeft = c
	return 0
e:
	t = i - 48
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 0 {
		goto n
	}
	v = 37748736
o:
	if j != 0 {
		goto p
	}
	w = s
q:
	d = u
	l = w
	g = N&8388608 | v
	goto c
n:
	v = 37749512
	goto o
p:
	w = j
	goto q
g:
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	V = *(*int32)(unsafe.Add(a, uint32(U+n)))
	z = V
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+60))
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(C) < uint32(l1) {
		goto r
	}
	D = l1
s:
	E = Z + B - D
	goto j
r:
	D = C
	goto s
k:
	m.StepsLeft = c - 1
	q = Fn3126(m, p)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = g | 262144
	h = q
	goto l
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, e, D, g, p, q, E, f, r, s, F, t, h, G int32
	var H, i, I, J, K, L, j, d, N, O, k, P, Q, R, S, l int32
	var T, u, v, U, V, W, X, w, Y, Z, n, aa, x, ab, y, ac int32
	var ad, ae, o, af, z, ag, A, ah, ai, aj int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto h
	}
	f = g
	r = p
i:
	switch r&255 - 8 {
	case 0:
		t = f
		goto d
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3389(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aa == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if af == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return aj + 28
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	m.StepsLeft = b - 1
	k = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3930(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J&6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 0
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if F != 8 {
		goto k
	}
	t = s + 8
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	f = q
	r = E
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	j = H
	d = 0
	goto g
a:
	m.StepsLeft = b
	return 0
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Q == 15 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto o
	}
	v = 0
p:
	m.StepsLeft = b - 1
	Fn3503(m, k, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 1
	goto c
o:
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if T&33554431 != 0 {
		goto q
	}
	u = 0
r:
	v = u
	goto p
q:
	u = l
	goto r
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, e, D, g, p, q, E, f, r, s, F, t, h, G int32
	var H, i, I, J, K, j, d, L, N, k, O, P, Q, l, R, u int32
	var v, S, T, U, V, w, W, X, n, Y, x, Z, y, aa, ab, ac int32
	var o, ad, z, ae, A, af, ag, ah int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto h
	}
	f = g
	r = p
i:
	switch r&255 - 8 {
	case 0:
		t = f
		goto c
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3389(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ad == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ah + 28
f:
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	m.StepsLeft = b - 1
	k = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3940(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	if d == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if F != 8 {
		goto k
	}
	t = s + 8
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	f = q
	r = E
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	j = H
	d = 0
	goto f
a:
	m.StepsLeft = b
	return 0
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 15 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto o
	}
	v = 0
p:
	m.StepsLeft = b - 1
	Fn3505(m, k, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 1
	goto g
o:
	R = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if R&33554431 != 0 {
		goto q
	}
	u = 0
r:
	v = u
	goto p
q:
	u = l
	goto r
}
func Fn4020(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, s, t, u, v, w, j, d, g, x, y, e, z, A, B, C int32
	var f, k, h, i, D, l, E, F, G, n, H, o, I, J, p, K int32
	var q, L, N, r int32
	var O, P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if s&2 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if y&16 != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	f = d
	k = g
g:
	if k&255 == 10 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if G == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
	m.StepsLeft = c - 1
	t = Fn4002(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = c
		return t
	}
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J
	goto c
e:
	if g == 10 {
		goto k
	}
	if g == 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	e = Fn4851(m)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	p = e
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto m
f:
	m.StepsLeft = c - 1
	Fn3171(m, j, l0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	f = 11295328
	k = C
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if l&65280 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	goto j
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, f, o, x, y, z, i, d, j, l, A, p, B, C, g int32
	var q, r, s, D, n, t, E, k, F, G, e, H, I, u, J, K int32
	var v, L, N, w, O, P, Q, R int32
	var S, T, U int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if f&6 != 0 {
		i = f
		d = h + l0
		goto c
	}
	if f != 8 {
		goto g
	}
	o = l0 + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x != 0 {
		g = o
		goto d
	}
	m.StepsLeft = b - 1
	Fn3623(m, h, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	i = z
	d = 11295328
c:
	if i&3 == 0 {
		goto h
	}
	j = d
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if base.B2i32(p&65280 == 0)|base.B2i32(B != 1) != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = *(*int32)(unsafe.Add(a, _consts[141]))
	if w == O {
		goto j
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[142])) = Q
	m.StepsLeft = b - 1
	Fn196(m, c, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G == 10 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = U
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q&65280 == 0 {
		k = g
		goto f
	}
	if q&255 == 10 {
		goto m
	}
	n = g
n:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	k = n
f:
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = S
	goto a
h:
	if i != 8 {
		goto k
	}
	g = d
	goto d
g:
	if f != 1 {
		i = f
		d = 0
		goto c
	}
	j = h
	goto i
b:
	m.StepsLeft = b
	return 0
m:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = r + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if D == 0 {
		k = s
		goto f
	}
	n = s
	goto n
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = T
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	u = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if K == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto a
o:
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn144(m, w, c+88)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, h, y, z, A, B, c, C, D, i, E, n, F, o, G, H int32
	var I, J, g, j, K, L, p, N, d, q, r, O, P, e, Q, R int32
	var s, S, k, T, t, U, u, V, W, f, X, Y, v, Z, aa, w int32
	var ab, l int32
	var ac, ad, ae int64
	x = m.G0
	h = x - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3190(m, l0+4, z, h+12, A+B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L < 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 10 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = f
b:
	l = l1 + 28
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = I
	goto c
g:
	if j == 12 {
		goto i
	}
	d = g
	q = j
j:
	if q&255 == 10 {
		goto k
	}
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	ac = *(*int64)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	s = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	l = l1 + 28
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	d = p
	q = N
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	s = P
	goto l
h:
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v == 0 {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	goto b
m:
	m.StepsLeft = b - 1
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, k, w, d, l, n, x, y, e, z int32
	var A, o, B, i, C, p, D, q, E, F, f, G, H, r, I, J int32
	var s, K int32
	var L, N, O int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 10 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = f
a:
	m.StepsLeft = b
	return l1 + 28
c:
	if h == 12 {
		goto e
	}
	d = g
	l = h
f:
	if l&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = w
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = y
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	goto a
i:
	m.StepsLeft = b - 1
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, p, f, q, r, k, s, i, t, u, v, w, g, x, l int32
	var y, z, A, B, e, C, n, D, E, F, G, H, I, d, j, J int32
	var K, L, o, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	_, _, _, _, _ = I, O, Q, U, W
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != -1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn192(m, l0+z, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if B&32 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	n = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if H&4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = c
c:
	m.StepsLeft = b
	return l1 + 28
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(a, uint32(p+h)))
	if f != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	i = Fn4455(m, 11296644, base.I32_rotl(s, int32(26)))
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if u == 1 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(y+h))) = g
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	k = l0 + q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn192(m, i, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
g:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	I = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[140])) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, _consts[139])) = K
	*(*int32)(unsafe.Add(a, _consts[143])) = j
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = L - d
	if o == 16384 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[146]))
	if 31 < uint32(S) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[147]))
	if o == T {
		U = 11296748
		V = *(*int32)(unsafe.Add(a, _consts[148]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
		*(*int32)(unsafe.Add(a, _consts[148])) = d
		W = 11296752
		X = *(*int32)(unsafe.Add(a, _consts[146]))
		*(*int32)(unsafe.Add(a, _consts[146])) = X + 1
		goto c
	}
e:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
l:
	N = *(*int32)(unsafe.Add(a, _consts[144]))
	if 31 < uint32(N) {
		goto e
	}
	O = 11296756
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, _consts[145])) = d
	Q = 11296760
	R = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = R + 1
	goto c
}
func Fn4297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, U, g, c, V, f, k, W, z, l, n, o, A, B int32
	var C, p, D, q, r, X, Y, Z, E, aa, ab, ac, ad, h, ae, af int32
	var ag, ah, ai, F, aj, G, ak, al, s, H, am, an, t, u, ao, I int32
	var v, J, i, j, ap, K, aq, ar, L, w, N, x, y, as, at, au int32
	var O, av, P, Q, aw, R, ax, ay, e int32
	_, _ = ag, am
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	g = l0 + U<<4
	c = g + 32
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+40))))
	switch V - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if at&64 != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 1
	O = 262
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av & -32
	e = g + 44
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	Q = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	m.StepsLeft = b - 1
	R = Fn4439(m, P, l1, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if R == 0 {
		e = 0
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	e = ay
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto o
	}
	t = H
p:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u+(ao|t)<<2)))
	if I == -1 {
		goto d
	}
	v = I + u
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == l1 {
		x = v
		goto e
	}
	i = v
	j = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ap != t) != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if K != aq {
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn6380(m, j+16, l1+16, K)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = i
		goto e
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto d
	}
	w = L + u
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N != l1 {
		i = w
		j = N
		goto q
	}
	x = w
e:
	y = x
r:
	if y == 0 {
		P = s
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	e = as & -2
	goto b
k:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != f {
		goto s
	}
t:
	e = g + 44
	goto b
g:
	r = g + 44
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	h = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4405(m, h, 8, 2722, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 1
	m.StepsLeft = b - 1
	ag = Fn4439(m, h, f, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ai == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4827(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	P = h
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != W {
		goto g
	}
	z = 16
	l = 0
	if k == l {
		q = l
		goto i
	}
	n = f + z
	o = l1 + z
	A = k
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto w
	}
	q = B - C
i:
	if q != 0 {
		goto g
	}
	goto t
w:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto v
	}
	q = l
	goto i
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if Y == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	E = Z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4827(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	e = r
	goto b
a:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	e = r
	goto b
o:
	m.StepsLeft = b - 1
	am = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = an
	goto p
d:
	y = 0
	goto r
m:
	O = 6
	goto n
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, j, aB, aC, P, t, aD, aE, Q, f, R, u, S, T, U, k int32
	var V, aF, aG, aH, c, v, aI, W, X, aJ, aK, w, x, aL, Y, y int32
	var Z, l, n, aM, aa, aN, aO, ab, z, ac, A, B, ad, aP, aQ, ae int32
	var aR, aS, e, aT, af, C, D, ag, aU, d, aV, ah, E, ai, aj, o int32
	var ak, al, am, aW, aX, F, G, aY, an, H, ao, p, q, aZ, ap, a0 int32
	var a1, aq, I, ar, J, K, L, a2, a3, g, as, at, au, av, aw, r int32
	var h, ax, a4, ay, a5, a6, az, a7, aA, a8, i, a9, ba, N, bb, s int32
	_, _ = aJ, aW
	O = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = aC & -8
	t = P + 24
	if 32769 <= uint32(t) {
		goto q
	}
	Q = O - (P+39)&-16
	m.G0 = Q
	f = Q
r:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	S = 16
	T = f + S
	U = l1 + S
	k = R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + k
	if uint32(V) < uint32(U+u) {
		goto t
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(T+u))) = uint8(aH)
	c = f
	v = base.B2i32(32768 < uint32(t))
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	W = aI + 44
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto v
	}
	w = X
w:
	x = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(x+(aL|w)<<2)))
	if Y == -1 {
		goto g
	}
	y = Y + x
	Z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Z == c {
		A = y
		goto h
	}
	l = y
	n = Z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aM != w) != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != aN {
		goto i
	}
	m.StepsLeft = b - 1
	aO = Fn6380(m, n+16, c+16, aa)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		A = l
		goto h
	}
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == -1 {
		goto g
	}
	z = ab + x
	ac = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ac != c {
		l = z
		n = ac
		goto x
	}
	A = z
h:
	B = A
y:
	if B == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&14 == 0 {
		goto b
	}
	af = 11295648
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if C == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D != 0 {
		goto C
	}
D:
	af = C + 32
	goto A
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = aB
	v = 0
	goto u
q:
	m.StepsLeft = b - 1
	aD = Fn4873(m, t)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		f = aD
		goto r
	}
a:
	m.StepsLeft = b
	return 0
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(aG)
	k = k + 1
	goto s
c:
	m.G0 = O
	m.StepsLeft = b
	return s
v:
	m.StepsLeft = b - 1
	aJ = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aK
	goto w
g:
	B = 0
	goto y
z:
	ad = 0
	if l2|base.B2i32(v == ad) == ad {
		goto E
	}
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(aQ)+216))
	if ae == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aR = Fn4322(m, ae, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = aR
	goto c
E:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto F
G:
	s = 0
	goto c
j:
	if l2|base.B2i32(v == 0) != 0 {
		s = N
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = N
	goto c
d:
	N = 0
	goto j
e:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a9&64 == 0 {
		N = i
		goto j
	}
	m.StepsLeft = b - 1
	Fn4328(m, i)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
b:
	i = e
	goto e
H:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == aV {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah&8 != 0 {
		goto I
	}
	at = ah
J:
	if at&4 == 0 {
		goto K
	}
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(a6)+216))
	if az == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aA = Fn4322(m, az, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aA == 0 {
		goto d
	}
	i = aA
	goto e
k:
	goto H
B:
	d = 0
	goto k
C:
	ag = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ag|base.B2i32(aU != 1) != 0 {
		d = ag
		goto k
	}
	goto D
I:
	E = 0
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(d == E)|base.B2i32(ai == d) != 0 {
		g = E
		goto f
	}
	aj = ai
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if d != o {
		goto O
	}
	ak = 0
P:
	if ak != 0 {
		aj = o
		goto N
	}
	if o == 0 {
		g = E
		goto f
	}
	al = d + 44
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto Q
	}
	F = am
R:
	G = *(*int32)(unsafe.Add(a, uint32(al)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = *(*int32)(unsafe.Add(a, uint32(G+(aY|F)<<2)))
	if an == -1 {
		goto l
	}
	H = an + G
	ao = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ao == c {
		J = H
		goto m
	}
	p = H
	q = ao
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aZ != F) != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != a0 {
		goto n
	}
	m.StepsLeft = b - 1
	a1 = Fn6380(m, q+16, c+16, ap)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		J = p
		goto m
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aq == -1 {
		goto l
	}
	I = aq + G
	ar = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ar != c {
		p = I
		q = ar
		goto S
	}
	J = I
m:
	K = J
T:
	if K == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if a2&4 == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if a3 == d {
		g = L
		goto f
	}
o:
	g = 0
f:
	if g != 0 {
		i = g
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as&1 != 0 {
		goto b
	}
	at = as
	goto J
O:
	ak = o
	goto P
Q:
	m.StepsLeft = b - 1
	aW = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = aX
	goto R
l:
	K = 0
	goto T
K:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if au != 0 {
		goto U
	}
	av = e
V:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	r = aw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto X
	}
	if d != r {
		goto Y
	}
	ay = 1
Z:
	if ay != 0 {
		goto b
	}
	goto L
U:
	av = au
	goto V
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = a5
	goto W
X:
	h = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 0
	if base.B2i32(h == ax)|base.B2i32(aw == h) != 0 {
		ay = base.B2i32(h != ax)
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = a4
	goto aa
M:
	m.StepsLeft = b - 1
	Fn4327(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4331(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, B, d, C, D, q, r, E, F, g, G, H, I, J, K, L int32
	var N, c, h, O, P, i, s, Q, R, j, S, T, t, k, U, V int32
	var u, l, W, X, v, n, Y, Z, w, aa, e, o, ab, ac, x, f int32
	var y, z, A, ad, ae int32
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == p {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d&1 != 0 {
		goto d
	}
	q = d
e:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto f
	}
	g = d
g:
	if g&1 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	L = Fn4873(m, K<<4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
i:
	c = 0
	h = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(O) <= uint32(h) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = P + c
	s = i + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q == 12 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o&1 != 0 {
		goto l
	}
	x = o
m:
	f = x + c
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = y
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if y&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&15 != 8 {
		goto n
	}
	A = 0
o:
	if A == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4551(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
c:
	c = c + 16
	h = h + 1
	goto j
a:
	m.StepsLeft = b
	return
d:
	C = *(*int32)(unsafe.Add(a, _consts[83]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	q = D
	goto e
f:
	m.StepsLeft = b - 1
	Fn4331(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		g = F
		goto g
	}
b:
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	I = Fn4873(m, H<<4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G+g))) = I
	goto i
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if j&1 != 0 {
		goto q
	}
	t = j
r:
	k = t + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if U == 12 {
		goto s
	}
	u = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l&1 != 0 {
		goto u
	}
	v = l
v:
	*(*int32)(unsafe.Add(a, uint32(v+c))) = u
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n&1 != 0 {
		goto w
	}
	w = n
x:
	*(*int32)(unsafe.Add(a, uint32(w+c+8))) = 12
	goto c
q:
	S = *(*int32)(unsafe.Add(a, _consts[83]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	t = T
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	u = V
	goto t
u:
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	v = X
	goto v
w:
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	w = Z
	goto x
l:
	ab = *(*int32)(unsafe.Add(a, _consts[83]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+o)))
	x = ac
	goto m
n:
	A = z & 128
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
	goto c
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, C, D, ad, ae, o, p, af, E, q, F, g, h, ag, G int32
	var ah, ai, H, r, I, s, t, d, u, J, K, v, w, L, aj, N int32
	var ak, i, f, al, am, x, O, P, j, Q, R, k, S, y, T, U int32
	var an, z, ao, V, ap, aq, ar, as, l, W, at, au, X, av, Y, A int32
	var Z, aw, ax, aa, ay, B, az, aA, n, aB, aC, aD, aE, ab, aF, aG int32
	var aH, aI, aJ, e int32
	_ = ad
	ac = m.G0
	c = ac - 48
	m.G0 = c
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto l
	}
	o = D
m:
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(af|o)<<2)))
	if E == -1 {
		goto e
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == l1 {
		s = q
		goto f
	}
	g = q
	h = F
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ag != o) != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != ah {
		goto g
	}
	m.StepsLeft = b - 1
	ai = Fn6380(m, h+16, l1+16, G)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		s = g
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto e
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != l1 {
		g = r
		h = I
		goto n
	}
	s = r
f:
	t = s
o:
	if t == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&1 != 0 {
		z = u
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[135]))
	if J == 0 {
		goto q
	}
	i = u
	f = J
r:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if al == f {
		z = i
		goto c
	}
	if i&4 == 0 {
		goto s
	}
t:
	U = 0
	if l2 == 3 {
		e = U
		goto a
	}
	m.StepsLeft = b - 1
	Fn4294(m, d, l0, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = U
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
h:
	e = 0
	goto a
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aq&16 == 0 {
		goto v
	}
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = l & 1
	if W != 0 {
		goto x
	}
	X = l
y:
	if X != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4331(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = Y
	Z = Y & 1
A:
	if Z != 0 {
		goto B
	}
	aa = A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aa + ay<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if az == 12 {
		goto D
	}
	n = B
E:
	if l2&-3 != 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aB != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aC&33554431 == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	ab = 0
	m.StepsLeft = b - 1
	Fn4371(m, ab, 8452115, c+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	e = ab
	goto a
i:
	if l2 == 3 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	V = 0
	m.StepsLeft = b - 1
	Fn4371(m, V, 8527306, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	e = V
	goto a
l:
	m.StepsLeft = b - 1
	ad = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = ae
	goto m
e:
	t = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto i
c:
	if z&16 != 0 {
		goto u
	}
	goto i
q:
	K = 11295648
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	if v == 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto H
	}
I:
	K = v + 32
	goto F
J:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ak
	f = N
	goto r
j:
	goto J
G:
	N = 0
	goto j
H:
	L = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L|base.B2i32(aj != 1) != 0 {
		N = L
		goto j
	}
	goto I
s:
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	x = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if f == 0 {
		goto K
	}
	O = 1
	if x == f {
		y = O
		goto k
	}
	P = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if f != j {
		goto M
	}
	Q = 0
N:
	if Q != 0 {
		P = j
		goto L
	}
	if j != 0 {
		y = O
		goto k
	}
	R = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if k != 0 {
		goto P
	}
	S = 0
Q:
	if S != 0 {
		R = k
		goto O
	}
	y = base.B2i32(k != 0)
k:
	T = y
R:
	if T != 0 {
		z = i
		goto c
	}
	goto t
K:
	T = 0
	goto R
M:
	Q = j
	goto N
P:
	S = base.B2i32(x != k)
	goto Q
b:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	ar = Fn703(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto h
	}
	goto w
x:
	at = *(*int32)(unsafe.Add(a, _consts[83]))
	au = *(*int32)(unsafe.Add(a, uint32(at+l)))
	X = au
	goto y
z:
	A = l
	Z = W
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, _consts[83]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+A)))
	aa = ax
	goto C
D:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	n = aA
	goto E
d:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aG&2 == 0 {
		e = n
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8407291, c+16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = n
	goto a
}
func Fn4389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, x, W, X, Y, h, y, z, Z, A, B, i, aa, e int32
	var j, ab, k, l, n, C, D, E, o, F, p, G, ac, H, I, ad int32
	var J, K, q, ae, f, r, af, s, t, u, L, N, O, v, P, w int32
	var Q, ag, R, S, ah, ai, aj, ak, d, al, am, an, T, c int32
	_ = am
	U = m.G0
	g = U - 16
	m.G0 = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto j
	}
	h = x
k:
	y = l0 + 16
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	Z = *(*int32)(unsafe.Add(a, _consts[150]))
	A = z + (Z|h)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto m
	}
	i = B + z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != h {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != ab {
		goto c
	}
	k = 0
	if j == k {
		p = k
		goto d
	}
	l = e + 16
	n = y
	C = j
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D == E {
		goto o
	}
	p = D - E
d:
	if p == 0 {
		goto p
	}
c:
	A = i + 12
	goto l
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
i:
	c = l0
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	X = Fn4387(m, l0+16, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Y
	goto k
e:
	m.StepsLeft = b - 1
	Fn6405(m, l0)
	a = m.M
	b = m.StepsLeft
	c = T
	goto a
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ai) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	aj = Fn4396(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	d = aj
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al | 64
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	m.StepsLeft = b - 1
	am = Fn4439(m, 11295116, d, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = b - 1
	Fn4827(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = S
	goto a
m:
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	ad = *(*int32)(unsafe.Add(a, _consts[152]))
	J = I + (ad|h)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto q
	}
	q = K + I
	ae = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ae != h {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != af {
		goto g
	}
	s = 0
	if r == s {
		w = s
		goto h
	}
	t = f + 16
	u = y
	L = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto v
	}
	w = N - O
h:
	if w == 0 {
		goto w
	}
g:
	J = q + 12
	goto t
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G&64 != 0 {
		c = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ac - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	if H != 0 {
		c = e
		goto a
	}
	if G&128 == 0 {
		S = e
		goto f
	}
	T = e
	goto e
o:
	o = 1
	F = C - o
	if F != 0 {
		l = l + o
		n = n + o
		C = F
		goto n
	}
	p = k
	goto d
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&64 != 0 {
		c = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	if R != 0 {
		c = f
		goto a
	}
	if Q&128 != 0 {
		T = f
		goto e
	}
	S = f
	goto f
v:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto u
	}
	w = s
	goto h
b:
	m.StepsLeft = b
	return 0
r:
	d = l0
	goto s
}
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, c, i, g, d, x, P, Q, R, S, T, U, V, W, e, y int32
	var f, X, z, j, Y, A, k, Z, B, l, aa, C, n, ab, D, o int32
	var ac, E, F, ad, p, G, ae, H, I, h, af, q, ag, r, s, t int32
	var J, K, L, u, N, v, O int32
	w = 0
	c = 5381
	i = w
	g = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + i
	x = l2 + g
	if 8 <= uint32(x) {
		goto k
	}
	f = l1 - g
	switch x - 1 {
	case 0:
		goto l
	case 1:
		D = c
		o = f
		goto b
	case 2:
		goto m
	case 3:
		B = c
		l = f
		goto c
	case 4:
		goto n
	case 5:
		z = c
		j = f
		goto d
	case 6:
		goto o
	default:
		p = c
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ae|p)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto r
	}
	h = I + G
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if af != p|-2147483648 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag != l2 {
		goto a
	}
	r = 0
	if l2 == r {
		v = r
		goto e
	}
	s = q + 16
	t = l1
	J = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K == L {
		goto t
	}
	v = K - L
e:
	if v == 0 {
		O = h
		goto f
	}
a:
	H = h + 12
	goto q
k:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	y = 8
	c = P + (Q+(R+(S+(T+(U+(V+(W+c*e)*e)*e)*e)*e)*e)*e)*e
	i = i + y
	g = g - y
	goto j
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	p = ad + E*33
	goto p
b:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	E = ac + D*33
	F = o + 1
	goto g
h:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	D = ab + C*33
	o = n + 1
	goto b
c:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	C = aa + B*33
	n = l + 1
	goto h
i:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = Z + A*33
	l = k + 1
	goto c
d:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	A = Y + z*33
	k = j + 1
	goto i
o:
	X = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	z = X + c*33
	j = l1 - g + 1
	goto d
l:
	E = c
	F = f
	goto g
m:
	C = c
	n = f
	goto h
n:
	A = c
	k = f
	goto i
u:
	m.StepsLeft = b
	return O
f:
	goto u
r:
	O = 0
	goto f
t:
	u = 1
	N = J - u
	if N != 0 {
		s = s + u
		t = t + u
		J = N
		goto s
	}
	v = r
	goto e
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, g, c, w, p, q, K, x, L, y, N, z, A, O, h int32
	var B, P, Q, C, D, R, i, E, S, T, k, U, V, W, X, F int32
	var Y, Z, aa, ab, G, ac, d, l, H, ad, f, I, j, ae, n, r int32
	var af, ag, o, s, ah, ai, J, t, u, aj int32
	var ak int64
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	e = v + l0*12
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == c {
		u = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l0 != w {
		goto f
	}
	k = g
g:
	if 4294967293 < uint32(k-1) {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if U == 255 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	W = V - 1
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(W)
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(X) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn4433(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 == 0 {
		goto j
	}
	G = F
k:
	ac = *(*int32)(unsafe.Add(a, _consts[153]))
	d = G
	l = ac + l0*12
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if H != 255 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(I) < uint32(f) {
		goto o
	}
	j = I
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae&4 != 0 {
		goto q
	}
	o = f
	s = f*24 + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == j {
		t = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+s))))
	if ai != 0 {
		J = o
		goto d
	}
	o = o + 1
	s = s + 24
	goto r
a:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b
	return aj
f:
	p = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != p {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	D = C + l0*12
	R = *(*int32)(unsafe.Add(a, uint32(D)+8))
	i = R
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != i {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l0
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	k = T
	goto g
t:
	q = v + p*12
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if c != K {
		Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
		p = Q
		goto s
	}
	if 4294967293 < uint32(g-1) {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if x == 255 {
		goto e
	}
	L = x - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(L)
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if y != 255 {
		goto w
	}
x:
	ak = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	A = z + l0*12
	O = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != h {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l0
	u = e
	goto a
w:
	N = y + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(N)
	goto x
z:
	B = z + h*12
	P = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	m.StepsLeft = b - 1
	Fn4435(m, h)
	a = m.M
	b = m.StepsLeft
	h = P
	goto y
v:
	E = C + i*12
	S = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	m.StepsLeft = b - 1
	Fn4435(m, i)
	a = m.M
	b = m.StepsLeft
	i = S
	goto u
h:
	d = c
	l = e
	goto l
i:
	m.StepsLeft = b
	return 0
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = ab
	goto k
m:
	ad = H + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ad)
	goto n
o:
	j = f
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	u = l
	goto a
d:
	t = J
	goto b
q:
	n = f
	r = f<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == j {
		t = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if ag != 0 {
		J = n
		goto d
	}
	n = n + 1
	r = r + 16
	goto A
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, W, X, Y, Z, aa, ab, ac, ad, e, x, ae, k, y int32
	var af, z, l, ag, n, A, ah, B, o, ai, p, C, aj, D, E, ak int32
	var F, i, G, al, H, am, I, J, f, an, q, ao, r, s, t, K int32
	var L, N, u, O, v, P, ap, aq, ar, as, at, au, av, w, Q, aw int32
	var R, S, ax, ay, T, az, aA, aB, aC, g, U, aD, h, aE, aF, aG int32
	var V, aH, aI, aJ int32
	var aK, aL int64
	_ = au
	c = l1
	j = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(j) {
		goto m
	}
	switch j - 1 {
	case 0:
		goto n
	case 1:
		p = c
		C = d
		goto d
	case 2:
		goto o
	case 3:
		n = c
		A = d
		goto e
	case 4:
		goto p
	case 5:
		k = c
		y = d
		goto f
	case 6:
		goto q
	default:
		F = d
	}
r:
	i = F | -2147483648
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G&12 != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = H + (am|i)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto g
	}
	f = J + H
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if an != i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ao != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		v = r
		goto h
	}
	s = q + 16
	t = l1
	K = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == N {
		goto v
	}
	v = L - N
h:
	if v == 0 {
		goto w
	}
b:
	I = f + 12
	goto t
m:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	x = 8
	c = c + x
	j = j - x
	d = W + (X+(Y+(Z+(aa+(ab+(ac+(ad+d*e)*e)*e)*e)*e)*e)*e)*e
	goto l
i:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	F = ak + D*33
	goto r
d:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = aj + C*33
	E = p + 1
	goto i
j:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	C = ai + B*33
	goto d
e:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = ah + A*33
	o = n + 1
	goto j
k:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	A = ag + z*33
	goto e
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = af + y*33
	l = k + 1
	goto k
q:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	y = ae + d*33
	goto f
n:
	D = d
	E = c
	goto i
o:
	B = d
	o = c
	goto j
p:
	z = d
	l = c
	goto k
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + Q
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw + Q
	R = 24
	S = l2&-8 + R
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = ay & 128
	if T != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aB = Fn4873(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = aB
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T | 22
	U = g + 16
	if l2 != 0 {
		goto z
	}
A:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+U))) = uint8(aD)
	h = w*R + ax
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE & -17
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(h))) = aL
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = (aG | i) << 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(V+aH)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ+V))) = w * 24
	m.StepsLeft = b
	return h
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(as) < uint32(at) {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn4423(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
s:
	if G&8 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4417(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if P != 0 {
		goto C
	}
D:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(f))) = aK
	m.StepsLeft = b
	return f
v:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto u
	}
	v = r
	goto h
C:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto D
x:
	m.StepsLeft = b - 1
	az = Fn4825(m, S)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = az
	goto y
z:
	base.MemoryCopy(m, U, l1, l2)
	goto A
}
func Fn4445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, d, X, Y, Z, aa, ab, ac, ad, ae, e, y, af, l, z int32
	var ag, A, n, ah, o, B, ai, C, p, aj, q, D, ak, E, F, al int32
	var G, i, H, am, I, an, J, K, g, ao, r, ap, s, t, u, L int32
	var N, O, v, P, w, aq, ar, j, Q, as, at, au, av, aw, ax, ay int32
	var x, R, az, S, T, aA, aB, U, aC, aD, aE, aF, f, V, aG, h int32
	var aH, aI, aJ, W, aK, aL, aM int32
	var aN, aO int64
	_ = ax
	c = l1
	k = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(k) {
		goto m
	}
	switch k - 1 {
	case 0:
		goto n
	case 1:
		q = c
		D = d
		goto d
	case 2:
		goto o
	case 3:
		o = c
		B = d
		goto e
	case 4:
		goto p
	case 5:
		l = c
		z = d
		goto f
	case 6:
		goto q
	default:
		G = d
	}
r:
	i = G | -2147483648
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H&12 != 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = I + (an|i)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto g
	}
	g = K + I
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ao != i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ap != l2 {
		goto b
	}
	s = 0
	if l2 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l1
	L = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto v
	}
	w = N - O
h:
	if w == 0 {
		goto w
	}
b:
	J = g + 12
	goto t
m:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	y = 8
	c = c + y
	k = k - y
	d = X + (Y+(Z+(aa+(ab+(ac+(ad+(ae+d*e)*e)*e)*e)*e)*e)*e)*e
	goto l
i:
	al = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	G = al + E*33
	goto r
d:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = ak + D*33
	F = q + 1
	goto i
j:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	D = aj + C*33
	goto d
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = ai + B*33
	p = o + 1
	goto j
k:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	B = ah + A*33
	goto e
f:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	A = ag + z*33
	n = l + 1
	goto k
q:
	af = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	l = c + 1
	z = af + d*33
	goto f
n:
	E = d
	F = c
	goto i
o:
	C = d
	p = c
	goto j
p:
	A = d
	n = c
	goto k
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + R
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az + R
	S = 24
	T = l2&-8 + S
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = aB & 128
	if U != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn4873(m, T)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U | 22
	V = f + 16
	if l2 != 0 {
		goto z
	}
A:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+V))) = uint8(aG)
	h = x*S + aA
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH & -17
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(h))) = aO
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = (aJ | i) << 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(W+aK)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aM+W))) = x * 24
	m.StepsLeft = b
	return h
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(av) < uint32(aw) {
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn4423(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
s:
	if H&8 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4417(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 12 {
		goto C
	}
	j = g
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q != 0 {
		goto E
	}
F:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(j))) = aN
	m.StepsLeft = b
	return j
v:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto u
	}
	w = s
	goto h
C:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	j = ar
	goto D
E:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto F
x:
	m.StepsLeft = b - 1
	aC = Fn4825(m, T)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
	goto y
z:
	base.MemoryCopy(m, V, l1, l2)
	goto A
}
func Fn4456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, T, U, V, l, f, w, x, n, y, g, h, W, o, X, p int32
	var q, r, z, A, B, s, C, t, D, u, E, i, F, Y, Z, aa int32
	var ab, ac, c, G, ad, H, I, d, ae, J, K, L, af, e, N, ag int32
	var O, ah, P, ai, Q, j, R, S, k int32
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto f
	}
	l = v
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(f+(w|l)<<2)))
	if x == -1 {
		goto b
	}
	n = x + f
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y == l2 {
		i = n
		goto c
	}
	g = n
	h = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(W != l) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != X {
		goto d
	}
	p = 0
	if o == p {
		t = p
		goto e
	}
	q = h + 16
	r = l2 + 16
	z = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A == B {
		goto j
	}
	t = A - B
e:
	if t == 0 {
		i = g
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto b
	}
	u = D + f
	E = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if E != l2 {
		g = u
		h = E
		goto h
	}
	i = u
c:
	if l1 == i {
		goto k
	}
	F = 0
l:
	m.StepsLeft = b
	return F
f:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	U = Fn4387(m, l2+16, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = V
	goto g
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if Y&64 == 0 {
		goto m
	}
	c = f
	G = w
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = c + (G|ad)<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = l1 - c
	if I == d {
		goto o
	}
	J = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + c
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != d {
		J = L
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
q:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N&64 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ag - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	if N&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto s
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = c + (P|ai)<<2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(j == -1)|base.B2i32(uint32(j) < uint32(d)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	m.StepsLeft = b
	return l1
j:
	s = 1
	C = z - s
	if C != 0 {
		q = q + s
		r = r + s
		z = C
		goto i
	}
	t = p
	goto e
k:
	F = i
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa & -17
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = ac
	G = ab
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	goto q
r:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	m.StepsLeft = b
	return 0
t:
	R = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + c
	k = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if base.B2i32(k != -1)&base.B2i32(uint32(d) < uint32(k)) != 0 {
		R = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = d
	m.StepsLeft = b
	return l1
}
func Fn4458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, g, D, E, l, h, n, o, p, i, d, q, F, r, G int32
	var s, H, I, J, K, t, u, v, L, c, j, N, O, w, x, P int32
	var Q, R, k, f, S, y, z, A, B, T, U, V, W int32
	var X int64
	C = m.G0
	e = C - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(g+(D|E)<<2)))
	h = l1 - g
	if l != h {
		goto e
	}
	i = 0
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(H+(I|J)<<2))) = s
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K - t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = u - t
	L = base.I32_div_u_s(h, int32(24))
	if v != L {
		goto a
	}
	c = v
	j = u*24 - 40
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+j))))
	if O == 0 {
		c = c - 1
		j = j - 24
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(w) < uint32(c) {
		goto m
	}
	x = c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[154]))
	R = *(*int32)(unsafe.Add(a, _consts[153]))
	k = Q * 12
	f = R
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == S {
		goto p
	}
q:
	B = 12
	k = k - B
	f = f + B
	goto o
e:
	n = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = g + n
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != h {
		n = p
		goto r
	}
	i = o
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto h
s:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	goto j
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if T != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
m:
	x = w
	goto n
p:
	y = f + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) < uint32(c) {
		goto u
	}
	A = c
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	goto q
u:
	A = z
	goto v
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, i, l, n, o, d, p, E, F, q, G, H, I, J, K int32
	var L, r, j, N, f, s, k, t, u, v, g, w, O, P, x, Q int32
	var R, S, T, U, V, y, z, W, h, X, Y, Z, A, aa, ab, B int32
	var ac, C, ad, c, ae int32
	_ = aa
	D = m.G0
	e = D - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		j = l1
		goto c
	}
	if i == 10 {
		goto j
	}
	d = l1
	p = i
k:
	if p != 8 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	q = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = 0
		goto b
	}
d:
	m.StepsLeft = b - 1
	I = Fn4554(m, d, e+15)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if K != 1 {
		f = d
		s = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8574325, d, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = -1
	if l0 == d {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = r
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8446397, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 4 {
		z = l2
		goto g
	}
	if k == 10 {
		goto l
	}
	g = l2
	w = k
m:
	if w != 8 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Q = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, f, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = 0
		goto b
	}
h:
	m.StepsLeft = b - 1
	S = Fn4554(m, g, e+14)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if U != 1 {
		h = S
		goto i
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8574325, f, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = -1
	if l0 == f {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = y
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	f = j
	s = N
	goto e
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		j = n
		goto c
	}
	d = n
	p = o
	goto k
a:
	m.StepsLeft = b
	return 0
i:
	if h == 0 {
		goto n
	}
	if l0 == f {
		goto o
	}
p:
	if h == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ad = base.I32_rem_s(s, h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	c = 0
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	h = W
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 4 {
		z = u
		goto g
	}
	g = u
	w = v
	goto m
n:
	X = *(*int32)(unsafe.Add(a, _consts[142]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if Y&1 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[156]))
	A = 0
	m.StepsLeft = b - 1
	aa = Fn519(m, Z, A, 8446397, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if l0 == f {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = B
	goto b
o:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	c = C
	goto b
}
func Fn4602(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, K, b, k, L, N, s, t, O, P, u, Q, v, l, R, d int32
	var n, w, x, y, S, T, z, A, B, C, f, D, g, U, E, F int32
	var G, o, H, e int32
	var I int64
	var p, V, W, X, h, q, i, j, J float64
	r = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	k = l0 + 16
	L = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 0
	m.StepsLeft = c - 1
	t = Fn4553(m, k, N, b+20, b+8, s, b+28, s)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if t == 0 {
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < P {
		goto a
	}
	u = 16
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = 0
	m.StepsLeft = c - 1
	l = Fn4553(m, l1+u, Q, b+u, b, v, b+24, v)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if l == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(d == 0)|base.B2i32(d != n) != 0 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+8))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(p, V), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(d == 1)&base.F64_gt(p, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if d != -1 {
		goto c
	}
	if base.F64_lt(p, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	w = 5
	x = base.B2i32(t == w)
	y = 0
	if base.B2i32(x == y)&base.B2i32(l != w) == y {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = base.B2i32(C < B) - base.B2i32(B < C)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = l1 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == D {
		goto g
	}
	U = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto h
	}
	E = g
i:
	m.StepsLeft = c - 1
	F = Fn6380(m, k, D, E)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto j
	}
	G = base.B2i32(uint32(g) < uint32(f)) - U
k:
	o = G
l:
	H = 0
	e = base.B2i32(H < o) - base.B2i32(o < H)
	goto b
e:
	m.StepsLeft = c
	return 0
f:
	if x == 0 {
		goto m
	}
	if l != 5 {
		goto n
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	q = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, q) != 0 {
		i = h
		j = q
		goto d
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		goto a
	}
	i = h
	j = q
d:
	J = base.F64_sub(i, j)
	if base.F64_lt(J, float64(0)) != 0 {
		goto o
	}
	z = 1
p:
	if base.F64_ne(J, float64(0)) != 0 {
		goto q
	}
	A = 0
r:
	e = A
	goto b
m:
	if n == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+20))
		W = *(*float64)(unsafe.Add(a, uint32(b)))
		i = base.F64_convert_i32_s(S)
		j = W
		goto d
	}
	e = 0 - n
	goto b
n:
	if d != 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*float64)(unsafe.Add(a, uint32(b)+8))
	i = X
	j = base.F64_convert_i32_s(T)
	goto d
o:
	z = -1
	goto p
q:
	A = z
	goto r
g:
	o = 0
	goto l
h:
	E = f
	goto i
j:
	G = F
	goto k
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, y, z, A, B, C, D, E, F, g, h, G int32
	var H, e, I, J, K, L, N, i, j, k, O, P, Q, R, l, S int32
	var T, U, d, V, W, X, Y, Z, aa, ab, n, ac, ad, o, ae, af int32
	var p, ag, f, ah, q, r, ai, aj, ak, s, al, am, t, an, ao int32
	var ap int64
	_ = ae
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	if 0 <= v {
		goto d
	}
	if l3 != 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = am - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ao)
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	m.StepsLeft = b - 1
	y = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 151
	*(*uint8)(unsafe.Add(a, uint32(y)+24)) = uint8(A)
	if l3 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if B != 1 {
		goto f
	}
g:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if E&64 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + 1
	g = 262
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	h = 0
	m.StepsLeft = b - 1
	G = Fn4673(m, h, 61, h, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = G
j:
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 1 {
		goto k
	}
	o = l1
l:
	m.StepsLeft = b - 1
	ae = Fn4805(m, l0, o, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+68))
	f = ag + x*28
	ah = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(q)
	r = l0 + 8
	if q == 1 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ak
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	goto e
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	e = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(J)
	K = 69
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(K)
	m.StepsLeft = b - 1
	L = Fn4802(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	i = e
	goto j
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	if C&2 == 0 {
		goto c
	}
	goto g
h:
	g = 6
	goto i
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Q = Fn595(m, 8573164, P, 8573162)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn569(m, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if U == 549 {
		goto o
	}
	n = l
p:
	m.StepsLeft = b - 1
	ac = Fn585(m, l1, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = ac
	goto l
o:
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(W)
	ap = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	X = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = X
	m.StepsLeft = b - 1
	Y = Fn569(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn573(m, 549, Y, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = aa
	goto p
m:
	m.StepsLeft = b - 1
	ai = Fn4675(m, r)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = ai
	goto n
}
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, h, v, w, x, y, i, z, A, B int32
	var C, D, j, d, k, e, c, l, E, n, F, o, G, H, p, I int32
	var J, K int32
	var L int64
	_, _ = r, D
	switch l1 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	C = 56
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(C)
	m.StepsLeft = b - 1
	Fn6476(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	D = 11294916
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	d = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	e = int32(uint32(l1<<2+15) >> 4)
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= 1 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+44))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = H + p
	e = e - p
	goto e
b:
	m.StepsLeft = b
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 6
	I = 51
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(I)
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+26)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = K
	m.StepsLeft = b - 1
	Fn6476(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	z = 53
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = B
	m.StepsLeft = b - 1
	Fn6476(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = -1
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	if f != 1 {
		goto g
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	r = 11294916
	s = *(*int32)(unsafe.Add(a, _consts[158]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+124))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = 4
	h = t + u<<(uint(g)%32)
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(x+y<<(uint(g)%32))+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = -1
	m.StepsLeft = b
	return
f:
	c = l3 - 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + 24
	if l == l2 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	switch E - 54 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	c = c - 28
	goto h
i:
	o = c + 8
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto a
j:
	n = c + 8
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	goto a
}
func Fn4840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, c, x, i, l, n, y, e, z, o, A, d, p, B, j int32
	var C, q, f, D, r, s, t, g, u, E, v, F, w, G, H, I int32
	var J, K, L, N, O int32
	if l1&2097151 == 0 {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d != 0 {
		goto e
	}
f:
	goto a
g:
	m.StepsLeft = b - 1
	Fn4824(m, 8569732)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = l0 + 168
	k = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != x {
		k = c + 8
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = i + 8
	if i != 0 {
		goto i
	}
	n = h
j:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y != c {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto k
	}
l:
	if i != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto o
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = c & 2097151
	if p == 0 {
		goto q
	}
	j = c & -2097152
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C != l0 {
		goto a
	}
	q = int32(uint32(p) >> 12)
	f = *(*int32)(unsafe.Add(a, uint32(j|q<<2)+432))
	if f < 0 {
		goto r
	}
	if c&4095|base.B2i32(uint32(f) <= 1073741823) != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = f & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F - w<<12
	m.StepsLeft = b - 1
	Fn4841(m, l0, j, q, w)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto c
i:
	n = l
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != c {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	goto n
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	goto p
q:
	m.StepsLeft = b - 1
	Fn4840(m, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = f << 2 & 124
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D - s
	t = l0 + r
	g = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if c == g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	u = c + s - 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 16711935
	*(*int32)(unsafe.Add(a, uint32(u))) = E ^ (u ^ (base.I32_rotr(g, int32(24))&v | base.I32_rotr(g&v, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = c
	goto c
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(d) <= uint32(J) {
		goto t
	}
	goto a
e:
	I = *(*int32)(unsafe.Add(a, _consts[162]))
	if (I-1)&d == 0 {
		goto s
	}
	goto f
t:
	m.StepsLeft = b - 1
	Fn4829(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = L - d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N - d
	m.StepsLeft = b
	return
}
func Fn4900(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aR, b6, L, G, N, r, al, aS, aT, aU, u, H, am, b7, b8, O int32
	var aV, aW, b9, ca, g, cb, aX, af, p, e, cc, v, an, cd, ce, P int32
	var aY, aZ, a0, a1, a2, ao, Q, w, R, a3, a4, a5, a6, k, a7, a8 int32
	var cf, cg, ch, ci, ap, aq, b, i, S, cj, ck, cl, a9, cm, ba, bb int32
	var cn, co, ag, T, x, ar, cp, cq, U, bc, bd, be, bf, bg, as, V int32
	var y, W, bh, bi, l, bj, bk, cr, cs, ct, cu, at, au, s, av, bl int32
	var bm, bn, cv, aw, bo, bp, I, ax, bq, br, bs, cw, z, ay, cx, bt int32
	var bu, bv, A, az, aA, aB, J, ah, bw, cy, h, bx, ai, q, f, cz int32
	var B, aC, cA, cB, X, by, bz, bA, bB, bC, aD, Y, C, Z, bD, bE int32
	var bF, bG, n, bH, bI, cC, cD, cE, cF, aE, aF, c, j, aa, cG, cH int32
	var cI, bJ, cJ, bK, bL, cK, cL, aj, ab, D, aG, cM, cN, ac, bM, bN int32
	var bO, bP, bQ, aH, ad, E, ae, bR, bS, o, bT, bU, cO, cP, cQ, cR int32
	var aI, aJ, t, aK, bV, bW, bX, cS, aL, bY, bZ, K, aM, b0, b1, b2 int32
	var cT, F, aN, cU, b3, b4, b5, ak, aO, aP, aQ int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cd, cg, ck, cn, cp, cs, cA, cD, cH, cK, cM, cP
	aR = 0
	b6 = m.G0
	L = b6 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aR
	if 4292870080 < uint32(l0) {
		aO = 48
		goto m
	}
	if 4292870080 <= uint32(l0) {
		goto u
	}
	if uint32(l0) < 11 {
		goto v
	}
	G = (l0 + 19) & -16
w:
	m.StepsLeft = d - 1
	N = Fn6404(m, G+2097164)
	a = m.M
	d = m.StepsLeft
	if N == 0 {
		ak = 0
		goto n
	}
	r = N - 8
	if N&2097151 == 0 {
		goto x
	}
	al = N - 4
	aS = *(*int32)(unsafe.Add(a, uint32(al)))
	aT = (N+2097151)&-2097152 - 8
	if uint32(aT-r) <= 15 {
		goto y
	}
	aU = 0
z:
	u = aT + aU
	H = u - r
	am = aS&-8 - H
	if aS&3 == 0 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	O = 1
	aV = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = am | b8&O | aV
	aW = u + am
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b9 | O
	ca = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H | ca&O | aV
	g = r + H
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cb | O
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aX&O != 0 {
		b = r
		i = H
		goto a
	}
	if aX&2 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	p = af + H
	e = r - af
	cc = *(*int32)(unsafe.Add(a, _consts[163]))
	if e != cc {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = 3
	if a5&a6 != a6 {
		b = e
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a5 & -2
	*(*int32)(unsafe.Add(a, _consts[164])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
d:
	A = u
o:
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&3 == 0 {
		goto b
	}
	aA = az & -8
	if uint32(aA) <= uint32(G+16) {
		goto b
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G | az&aB | 2
	J = A + G
	ah = aA - G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah | 3
	bw = A + aA
	cy = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cy | aB
	h = J + ah
	bx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bx&aB != 0 {
		c = J
		j = ah
		goto c
	}
	if bx&2 == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	q = ai + ah
	f = J - ai
	cz = *(*int32)(unsafe.Add(a, _consts[163]))
	if f != cz {
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = 3
	if bF&bG != bG {
		c = f
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bF & -2
	*(*int32)(unsafe.Add(a, _consts[164])) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q | 1
b:
	ak = A + 8
n:
	if ak == 0 {
		aO = 48
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(L+12))) = ak
	aO = 0
m:
	if aO != 0 {
		aQ = aR
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if l0 != 2097152 {
		aQ = aP
		goto p
	}
	base.MemoryFill(m, aP, int32(0), int32(2480))
	aQ = aP
p:
	m.G0 = L + 16
	m.StepsLeft = d
	return aQ
u:
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
	ak = 0
	goto n
v:
	G = 16
	goto w
x:
	A = r
	goto o
y:
	aU = 2097152
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = am
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b7 + H
	A = u
	goto o
g:
	goto d
a:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S&2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S & -2
	*(*int32)(unsafe.Add(a, uint32(b+i))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i | 1
	s = i
E:
	if uint32(s) <= 255 {
		goto F
	}
	if uint32(s) <= 16777215 {
		goto G
	}
	I = 31
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ax = I << 2
	bq = *(*int32)(unsafe.Add(a, _consts[165]))
	br = int32(1) << (uint(I) % 32)
	if bq&br == 0 {
		goto I
	}
	if I != 31 {
		goto J
	}
	bs = 0
K:
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[166])))
	z = cw
	ay = s << (uint(bs) % 32)
L:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cx&-8 == s {
		goto M
	}
	bt = z + int32(uint32(ay)>>29)&4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if bu != 0 {
		z = bu
		ay = ay << 1
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bt+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
i:
	if P == 0 {
		b = e
		i = p
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = a7 << 2
	cf = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[166])))
	if cf == e {
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if e == ci {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = k
P:
	if k == 0 {
		b = e
		i = p
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ap != 0 {
		goto R
	}
S:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aq == 0 {
		b = e
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = k
	b = e
	i = p
	goto a
T:
	k = 0
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = v
	b = e
	i = p
	goto a
B:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(af) <= 255 {
		goto V
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != v {
		goto W
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aZ != 0 {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a0 == 0 {
		goto T
	}
	a1 = a0
	a2 = e + 16
Y:
	Q = a2
	R = a1
	ao = Q
	w = R
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a3 != 0 {
		Q = w + 20
		R = a3
		ao = Q
		w = R
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a4 != 0 {
		Q = w + 16
		R = a4
		ao = Q
		w = R
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	k = w
	goto i
V:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != an {
		goto U
	}
	cd = 28079004
	ce = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ce & base.I32_rotl(int32(-2), int32(uint32(af)>>3))
	b = e
	i = p
	goto a
W:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aY
	k = v
	goto i
X:
	a1 = aZ
	a2 = e + 20
	goto Y
N:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[166]))) = k
	if k != 0 {
		goto Q
	}
	cg = 28079008
	ch = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ch & base.I32_rotl(int32(-2), a7)
	b = e
	i = p
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = k
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = k
	goto S
e:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T | 1
	if b != bb {
		s = T
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bk = bj << 2
	cr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[166])))
	if cr == g {
		goto Z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if g == cu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = l
ab:
	if l == 0 {
		goto e
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = U
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if at != 0 {
		goto ad
	}
ae:
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if au == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = l
	goto e
af:
	l = 0
	goto j
D:
	cj = *(*int32)(unsafe.Add(a, _consts[168]))
	if cj == g {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, _consts[163]))
	if bb == g {
		goto ah
	}
	T = S&-8 + i
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(S) <= 255 {
		goto ai
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if x != g {
		goto aj
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bd != 0 {
		goto ak
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if be == 0 {
		goto af
	}
	bf = be
	bg = g + 16
al:
	V = bg
	W = bf
	as = V
	y = W
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bh != 0 {
		V = y + 20
		W = bh
		as = V
		y = W
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bi != 0 {
		V = y + 16
		W = bi
		as = V
		y = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	l = y
	goto j
ag:
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	ck = 28079016
	cl = *(*int32)(unsafe.Add(a, _consts[169]))
	a9 = cl + i
	*(*int32)(unsafe.Add(a, _consts[169])) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9 | 1
	cm = *(*int32)(unsafe.Add(a, _consts[163]))
	if b != cm {
		goto g
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[164])) = ba
	*(*int32)(unsafe.Add(a, _consts[163])) = ba
	goto d
ah:
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	cn = 28079012
	co = *(*int32)(unsafe.Add(a, _consts[164]))
	ag = co + i
	*(*int32)(unsafe.Add(a, _consts[164])) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag | 1
	*(*int32)(unsafe.Add(a, uint32(b+ag))) = ag
	goto d
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ar != x {
		*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
		*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
		goto e
	}
	cp = 28079004
	cq = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = cq & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
	goto e
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bc
	l = x
	goto j
ak:
	bf = bd
	bg = g + 20
	goto al
Z:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[166]))) = l
	if l != 0 {
		goto ac
	}
	cs = 28079008
	ct = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ct & base.I32_rotl(int32(-2), bj)
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = l
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = l
	goto ae
F:
	av = s & 248
	bl = av + 28079044
	bm = *(*int32)(unsafe.Add(a, _consts[167]))
	bn = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bm&bn == 0 {
		goto am
	}
	cv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[170])))
	aw = cv
an:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[170]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto d
am:
	*(*int32)(unsafe.Add(a, _consts[167])) = int32(int64(bn) | int64(bm))
	aw = bl
	goto an
G:
	bo = base.I32_clz(int32(uint32(s) >> 8))
	bp = 1
	I = int32(uint32(s)>>(uint(38-bo)%32))&bp | bo<<(uint(bp)%32) ^ 62
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[166]))) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(bq) | int64(br))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 28079308
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
J:
	bs = 25 - int32(uint32(I)>>1)
	goto K
M:
	bv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	goto g
h:
	goto b
c:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&2 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa & -2
	*(*int32)(unsafe.Add(a, uint32(c+j))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j | 1
	t = j
ap:
	if uint32(t) <= 255 {
		goto aq
	}
	if uint32(t) <= 16777215 {
		goto ar
	}
	K = 31
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aM = K << 2
	b0 = *(*int32)(unsafe.Add(a, _consts[165]))
	b1 = int32(1) << (uint(K) % 32)
	if b0&b1 == 0 {
		goto at
	}
	if K != 31 {
		goto au
	}
	b2 = 0
av:
	cT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[166])))
	F = cT
	aN = t << (uint(b2) % 32)
aw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cU&-8 == t {
		goto ax
	}
	b3 = F + int32(uint32(aN)>>29)&4
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if b4 != 0 {
		F = b4
		aN = aN << 1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b3+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto b
k:
	if X == 0 {
		c = f
		j = q
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = bH << 2
	cC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166])))
	if cC == f {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if f == cF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = n
aA:
	if n == 0 {
		c = f
		j = q
		goto c
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aE != 0 {
		goto aC
	}
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aF == 0 {
		c = f
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = n
	c = f
	j = q
	goto c
aE:
	n = 0
	goto k
aF:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = B
	c = f
	j = q
	goto c
C:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ai) <= 255 {
		goto aG
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != B {
		goto aH
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bz != 0 {
		goto aI
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bA == 0 {
		goto aE
	}
	bB = bA
	bC = f + 16
aJ:
	Y = bC
	Z = bB
	aD = Y
	C = Z
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bD != 0 {
		Y = C + 20
		Z = bD
		aD = Y
		C = Z
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bE != 0 {
		Y = C + 16
		Z = bE
		aD = Y
		C = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	n = C
	goto k
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B != aC {
		goto aF
	}
	cA = 28079004
	cB = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = cB & base.I32_rotl(int32(-2), int32(uint32(ai)>>3))
	c = f
	j = q
	goto c
aH:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = by
	n = B
	goto k
aI:
	bB = bz
	bC = f + 20
	goto aJ
ay:
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166]))) = n
	if n != 0 {
		goto aB
	}
	cD = 28079008
	cE = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = cE & base.I32_rotl(int32(-2), bH)
	c = f
	j = q
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = n
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = n
	goto aD
f:
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab | 1
	if c != bL {
		t = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = ab
	goto b
l:
	if ac == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bU = bT << 2
	cO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[166])))
	if cO == h {
		goto aK
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if h == cR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = o
aM:
	if o == 0 {
		goto f
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI != 0 {
		goto aO
	}
aP:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aJ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = o
	goto f
aQ:
	o = 0
	goto l
ao:
	cG = *(*int32)(unsafe.Add(a, _consts[168]))
	if cG == h {
		goto aR
	}
	bL = *(*int32)(unsafe.Add(a, _consts[163]))
	if bL == h {
		goto aS
	}
	ab = aa&-8 + j
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aa) <= 255 {
		goto aT
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != h {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bN != 0 {
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bO == 0 {
		goto aQ
	}
	bP = bO
	bQ = h + 16
aW:
	ad = bQ
	ae = bP
	aH = ad
	E = ae
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bR != 0 {
		ad = E + 20
		ae = bR
		aH = ad
		E = ae
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bS != 0 {
		ad = E + 16
		ae = bS
		aH = ad
		E = ae
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	o = E
	goto l
aR:
	*(*int32)(unsafe.Add(a, _consts[168])) = c
	cH = 28079016
	cI = *(*int32)(unsafe.Add(a, _consts[169]))
	bJ = cI + j
	*(*int32)(unsafe.Add(a, _consts[169])) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ | 1
	cJ = *(*int32)(unsafe.Add(a, _consts[163]))
	if c != cJ {
		goto h
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[164])) = bK
	*(*int32)(unsafe.Add(a, _consts[163])) = bK
	goto b
aS:
	*(*int32)(unsafe.Add(a, _consts[163])) = c
	cK = 28079012
	cL = *(*int32)(unsafe.Add(a, _consts[164]))
	aj = cL + j
	*(*int32)(unsafe.Add(a, _consts[164])) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj | 1
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aj
	goto b
aT:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aG != D {
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
		*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
		goto f
	}
	cM = 28079004
	cN = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = cN & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
	goto f
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bM
	o = D
	goto l
aV:
	bP = bN
	bQ = h + 20
	goto aW
aK:
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[166]))) = o
	if o != 0 {
		goto aN
	}
	cP = 28079008
	cQ = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = cQ & base.I32_rotl(int32(-2), bT)
	goto f
aL:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = o
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = o
	goto aP
aq:
	aK = t & 248
	bV = aK + 28079044
	bW = *(*int32)(unsafe.Add(a, _consts[167]))
	bX = int32(1) << (uint(int32(uint32(t)>>3)) % 32)
	if bW&bX == 0 {
		goto aX
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[170])))
	aL = cS
aY:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[170]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	goto b
aX:
	*(*int32)(unsafe.Add(a, _consts[167])) = int32(int64(bX) | int64(bW))
	aL = bV
	goto aY
ar:
	bY = base.I32_clz(int32(uint32(t) >> 8))
	bZ = 1
	K = int32(uint32(t)>>(uint(38-bY)%32))&bZ | bY<<(uint(bZ)%32) ^ 62
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[166]))) = c
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(b0) | int64(b1))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 28079308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto b
au:
	b2 = 25 - int32(uint32(K)>>1)
	goto av
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	goto h
}
func Fn4927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var j, a, c, z, h, A, B, k, C, l, D, i, n, E, o, F int32
	var p, G, q, H, d, e, r, s, I, t, u, v, J, w, x, f int32
	var y int32
	if l4 != 0 {
		goto d
	}
	q = l0 - 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	d = q
	e = H
b:
	if l1 == 2 {
		goto e
	}
	u = 1
	switch e - 10 {
	case 0:
		goto f
	case 1, 2, 3:
		f = u
		goto a
	default:
	}
	if uint32(e-8232) < 2 {
		goto g
	}
	if e == 133 {
		goto h
	}
	m.StepsLeft = g
	return 0
d:
	j = l0
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a = j - 1
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c&192 == 128 {
		j = a
		goto i
	}
	if uint32(c) < 192 {
		d = a
		e = c
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	h = z & 63
	if c&32 == 0 {
		goto j
	}
	if c&16 == 0 {
		goto k
	}
	if c&8 == 0 {
		goto l
	}
	l = 4
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+l))))
	i = 63
	n = D & i
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	o = E & i
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	p = F & i
	if c&l == 0 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	d = a
	e = G&63 | (c<<30&1073741824 | h<<24 | p<<18 | o<<12 | n<<6)
	goto b
j:
	d = a
	e = c<<6&1984 | h
	goto b
k:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	d = a
	e = A&63 | (c<<12&61440 | h<<6)
	goto b
l:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	k = 63
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	d = a
	e = B&k | (c<<18&1835008 | h<<12 | C&k<<6)
	goto b
m:
	d = a
	e = c<<24&50331648 | h<<18 | p<<12 | o<<6 | n
	goto b
c:
	m.StepsLeft = g
	return y
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	y = 1
	goto c
e:
	r = 1
	switch e - 10 {
	case 0:
	default:
		y = 0
		goto c
	case 3:
		f = r
		goto a
	}
	if uint32(d) <= uint32(l2) {
		f = r
		goto a
	}
	s = 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d-s))))
	if I == 13 {
		goto n
	}
	t = s
o:
	f = t
	goto a
n:
	t = 2
	goto o
g:
	f = 3
	goto a
h:
	if l4 != 0 {
		goto p
	}
	x = 1
q:
	f = x
	goto a
f:
	if uint32(d) <= uint32(l2) {
		f = u
		goto a
	}
	v = 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d-v))))
	if J == 13 {
		goto r
	}
	w = v
s:
	f = w
	goto a
r:
	w = 2
	goto s
p:
	x = 2
	goto q
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, i, t, g, u, v, w, x, y, j, z int32
	var h, A, k, d, e, B, l, C, D, E, F, f, G, n, H, I int32
	var J, K, L int32
	_ = K
	o = m.G0
	c = o - 48
	m.G0 = c
	if l2 == -1 {
		goto e
	}
	k = l1 + l2
	d = l3 - l2
	if 2 <= uint32(d) {
		goto f
	}
	if l2 == l3 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[173])))
	f = F
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	if G&64 != 0 {
		goto h
	}
	n = 262
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	m.StepsLeft = b - 1
	H = Fn4411(m, c+16, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
b:
	if l4 != 0 {
		goto j
	}
d:
	m.StepsLeft = b - 1
	K = Fn4452(m, l0, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	if l5 != 0 {
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if v == 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	z = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	h = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	if j&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	goto b
k:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if p == 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	t = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	g = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	if i&65280 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	goto b
n:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if q&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4981(m, 11296944)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4981(m, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if w&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4982(m, 11296960)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto m
q:
	m.StepsLeft = b - 1
	Fn4982(m, c+32)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	e = Fn4876(m, d, 1, 24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto r
	}
s:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(C)
	f = e
	goto c
r:
	base.MemoryCopy(m, l, k, d)
	goto s
g:
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	f = D
	goto c
h:
	n = 6
	goto i
j:
	m.StepsLeft = b - 1
	Fn4983(m, l0, l4, c+32, base.B2i32(l2 == -1))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5218(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, c, u, v, w, x, d, y, z, A, B, C, o, D, E int32
	var F, G, H, h, e, I, J, K, L, p, q, r, N, f, O, g int32
	var n, i, P, Q, R, S, T, U, V, W, j, k, s, X, Y, Z int32
	var aa int32
	_ = G
	l = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	m.StepsLeft = b - 1
	v = Fn698(m, u, 8469506, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5200(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if A&1 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if B&1 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8501882, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8460673, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	F = *(*int32)(unsafe.Add(a, _consts[179]))
	m.StepsLeft = b - 1
	G = Fn707(m, l1, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	e = Fn5210(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, e, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-12))) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = h - 4
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(h-8))) = p
	if p&1 == r {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn4873(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(g) < uint32(i) {
		goto k
	}
	if i == 0 {
		j = g
		goto d
	}
	base.MemoryCopy(m, f, n+16, i)
	j = g
d:
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != j {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, e, f, j)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto b
f:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8501923, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if D != 0 {
		goto c
	}
	goto h
i:
	base.MemoryFill(m, f, int32(0), g)
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, e, n+16, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, f, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, e, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	j = W
	goto d
m:
	s = k + f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Y = X ^ 54
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	k = k + 1
	goto l
}
func Fn5231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, o, ai, aj, ak, A, al, B, am, an, e, w, ao, ap, aq int32
	var C, ar, D, as, E, F, p, at, au, f, g, x, av, aw, ax, G int32
	var ay, H, az, I, J, q, aA, aB, h, i, y, aC, aD, aE, K, aF int32
	var L, aG, N, O, r, aH, aI, s, j, z, aJ, aK, aL, P, aM, Q int32
	var aN, R, S, t, aO, aP, k, l, u, aQ, aR, aS, T, aT, U, aU int32
	var V, W, v, aV, aW, n, aX, aY, X, aZ, a0, Y, a1, a2, Z, aa int32
	var a3, a4, a5, a6, d, a7, ab, a8, a9, ba, bb, ac, bc, bd, ad, ae int32
	var be, bf, bg, bh, af, bi, bj, ag, bk, bl, bm, bn, bo, bp int32
	_, _, _, _, _, _ = am, a1, a3, a8, bc, bk
	ah = m.G0
	c = ah - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	aj = Fn698(m, ai, 8469514, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	A = o - 12
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if al != 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ao&4 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = D + (as|w)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	p = F + D
	at = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if w == at {
		goto q
	}
r:
	E = p + 12
	goto p
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	B = 0
	m.StepsLeft = b - 1
	am = Fn498(m, B, 8410812, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av&4 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = H + (az|x)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto e
	}
	q = J + H
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if x == aA {
		goto v
	}
w:
	I = q + 12
	goto u
f:
	goto s
d:
	f = 0
	goto f
o:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ap) <= uint32(w) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = aq + 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		f = C
		goto f
	}
	goto d
q:
	au = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if au == 0 {
		f = p
		goto f
	}
	goto r
x:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC&4 != 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = L + (aG|y)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto g
	}
	r = O + L
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if y == aH {
		goto A
	}
B:
	N = r + 12
	goto z
h:
	goto x
e:
	h = 0
	goto h
t:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aw) <= uint32(x) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = ax + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ay != 0 {
		h = G
		goto h
	}
	goto e
v:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aB == 0 {
		h = q
		goto h
	}
	goto w
C:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	z = 3
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aJ&4 != 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = Q + (aN|z)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto i
	}
	t = S + Q
	aO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if z == aO {
		goto F
	}
G:
	R = t + 12
	goto E
j:
	goto C
g:
	s = 0
	goto j
y:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aD) <= uint32(y) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	K = aE + 32
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aF != 0 {
		s = K
		goto j
	}
	goto g
A:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aI == 0 {
		s = r
		goto j
	}
	goto B
H:
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aQ&u != 0 {
		goto I
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = U + (aU|u)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto k
	}
	v = W + U
	aV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == aV {
		goto K
	}
L:
	V = v + 12
	goto J
l:
	goto H
i:
	k = 0
	goto l
D:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aK) <= uint32(z) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	P = aL + 48
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aM != 0 {
		k = P
		goto l
	}
	goto i
F:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP == 0 {
		k = t
		goto l
	}
	goto G
M:
	if f == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if base.B2i32(k == 0)|base.B2i32(aX != 6) != 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if base.B2i32(h == 0)|base.B2i32(aY != 4) != 0 {
		goto c
	}
	X = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if base.B2i32(n == X)|(base.B2i32(s == X)|base.B2i32(aZ != 4)) != 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a0 == 7 {
		goto N
	}
c:
	Y = 0
	m.StepsLeft = b - 1
	a1 = Fn498(m, Y, 8520118, Y)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
m:
	goto M
k:
	n = 0
	goto m
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aR) <= uint32(u) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = aS + 64
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aT != 0 {
		n = T
		goto m
	}
	goto k
K:
	aW = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aW == 0 {
		n = v
		goto m
	}
	goto L
N:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z&1 != 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	d = Fn5200(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ba == 0 {
		goto Q
	}
	ad = o - 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	m.StepsLeft = b - 1
	ae = Fn5210(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o-8))) = Z
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32, int32))(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	af = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ad, a5, s)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if af != 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn706(m, o, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
O:
	aa = 0
	m.StepsLeft = b - 1
	a3 = Fn498(m, aa, 8500601, aa)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
P:
	ab = 0
	m.StepsLeft = b - 1
	a8 = Fn498(m, ab, 8460607, ab)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ac = 0
	m.StepsLeft = b - 1
	bc = Fn519(m, ac, ac, 8500558, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
R:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	ag = 0
	m.StepsLeft = b - 1
	bk = Fn519(m, ag, ag, 8570685, c+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5232(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5280(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Y, f, y, Z, z, aa, A, e, c, B, d, C, g, ab, D int32
	var E, n, o, F, G, ac, ad, H, h, I, i, J, ae, K, af, p int32
	var L, ag, N, O, ah, q, r, s, t, u, ai, P, j, Q, aj, ak int32
	var al, am, v, k, w, R, S, T, an, ao, ap, aq, U, l, ar, as int32
	var V, W, at, X int32
	_ = al
	x = 0
	Y = m.G0
	f = Y - 16
	m.G0 = f
	y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != y {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto j
	}
	K = B
k:
	if K&255 == 6 {
		goto l
	}
	p = 1
	m.StepsLeft = b - 1
	L = Fn678(m, c, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if L != 0 {
		j = L
		goto b
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if O == N {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = ah + 16
	r = 5
	s = c
	t = p
	u = 0
d:
	m.StepsLeft = b - 1
	Fn661(m, r, t, q, u, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	S = e - 32
	T = e - 16
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if an != 0 {
		goto n
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = l
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	V = 262
q:
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	W = 0
	if R == W {
		goto r
	}
	X = W
s:
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e-24))) = X
	goto e
g:
	k = v
	w = v + 48
	R = 0
	goto f
b:
	m.StepsLeft = b - 1
	Q = Fn3181(m, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if Q != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	ak = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	al = Fn519(m, ak, 0, 8400329, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		v = P
		goto g
	}
	j = 0
	goto b
i:
	z = 1
	m.StepsLeft = b - 1
	Fn660(m, z, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		A = 0
		q = A
		r = y
		s = x
		t = x
		u = A
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	if d == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if g == d {
		v = C
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 != 0 {
		goto u
	}
	H = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(h == d)
	if h == d {
		i = I
		goto c
	}
	if h != 0 {
		H = h
		goto v
	}
	i = I
c:
	J = i
w:
	if J != 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	K = ae
	goto k
u:
	D = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if D == 0 {
		goto x
	}
	E = D + 1
	n = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = E - 1
	F = 0
	G = base.B2i32(o != F)
	if o == F {
		i = G
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	if ad != d {
		E = o
		n = n + 4
		goto y
	}
	i = G
	goto c
x:
	J = 0
	goto w
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	j = af
	goto b
m:
	q = N
	r = 9
	s = c
	t = p
	u = 34
	goto d
t:
	k = 0
	w = Q
	R = 1
	goto f
n:
	m.StepsLeft = b - 1
	Fn4547(m, S)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4547(m, ap+32)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	V = 6
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	X = 776
	goto s
}
func Fn5414(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, u, v, w, x, d, j, y, z, k, A, B, C, D, E int32
	var F, e, G, H, l, n, o, I, h, p, J, f, K, q, L, N int32
	var O, r, P, Q, R, S, T, g, i, U, s, V int32
	var W int64
	_, _ = D, S
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	m.StepsLeft = c - 1
	v = Fn698(m, u, 8388944, b+32)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	B = Fn703(m, d)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto a
	}
	D = 11295652
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = d
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	e = Fn4333(m, d, F, 3)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = E
	if e != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r != 0 {
		g = r
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = c - 1
	S = Fn519(m, R, 0, 8400201, b)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	if j != 0 {
		goto g
	}
h:
	k = 0
	m.StepsLeft = c - 1
	Fn4371(m, k, 8410174, k)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	if y == z {
		goto a
	}
	goto h
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if s&65280 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	goto a
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		g = q
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	m.StepsLeft = c - 1
	Fn4371(m, 0, 8452047, b+16)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&65280 == 0 {
		f = e
		goto d
	}
	if l&255 == 10 {
		goto j
	}
	h = e
k:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	f = h
d:
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = n + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if I == 0 {
		f = o
		goto d
	}
	h = o
	goto k
}
func Fn5438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, D, h, d, o, E, F, p, G, H, I int32
	var J, K, e, i, L, N, O, q, j, k, P, r, Q, R, S, s int32
	var T, U, t, V, W, l, X, Y, Z, u, f, n, aa, ab, g, v int32
	var w, x, ac, ad, ae, af int32
	_, _ = R, ae
	y = m.G0
	c = y - 32
	m.G0 = c
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	B = Fn698(m, A, 8577942, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if D == 1 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	H = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(d)+108))
	K = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = K
	i = J * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h-24))))
	if T == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if U&1 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h-32)))
	V = *(*int32)(unsafe.Add(a, uint32(t)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	l = m.T0[W].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = 0
	f = Z
	n = Y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aa&4 != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = ab
	v = f + 24
l:
	if g == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if base.B2i32(w == 0)|base.B2i32(w == 12) != 0 {
		goto d
	}
	x = c + 16
	m.StepsLeft = b - 1
	Fn5437(m, d, g, 0, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ae = Fn4451(m, ad, x)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	u = g
	f = v
	n = n - 1
	goto j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	if o != 0 {
		goto m
	}
n:
	p = 0
	m.StepsLeft = b - 1
	Fn4371(m, p, 8410174, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = *(*int32)(unsafe.Add(a, _consts[180]))
	if E == F {
		goto b
	}
	goto n
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+20)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&4 != 0 {
		goto o
	}
	if q&k == 0 {
		goto c
	}
p:
	r = c + 16
	m.StepsLeft = b - 1
	Fn5437(m, d, N, j, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn4452(m, O, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	s = 24
	e = e + s
	i = i - s
	goto h
o:
	if q&k == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if P == d {
		goto p
	}
	goto c
k:
	g = u
	v = f + 16
	goto l
}
func Fn5440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, y, z, A, e, j, B, C, k, D, E, l int32
	var F, n, o, G, H, f, I, J, K, L, N, g, i, O, p, d int32
	var P, Q, R, S, T, U, h, V, q, r, s, W, X, Y, Z, aa int32
	var t int32
	_ = Z
	u = m.G0
	c = u - 32
	m.G0 = c
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	x = Fn698(m, w, 8577942, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if z == 1 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if e == 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if E&1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if l == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[83]))
	n = *(*int32)(unsafe.Add(a, uint32(F+l)))
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	G = Fn700(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
d:
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if I == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = N
	i = L * 24
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if O == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+20)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 11 {
		goto n
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T&U == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if q&65280 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&15 != 8 {
		goto p
	}
	s = 0
q:
	if s == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4551(m, c+8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Z = Fn4439(m, Y, p, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	t = 24
	g = g + t
	i = i - t
	goto m
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 7
	goto h
i:
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	if j != 0 {
		goto s
	}
t:
	k = 0
	m.StepsLeft = b - 1
	Fn4371(m, k, 8410174, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	C = *(*int32)(unsafe.Add(a, _consts[180]))
	if B == C {
		goto b
	}
	goto t
c:
	f = e + 132
	goto d
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o != 0 {
		f = o
		goto d
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	R = Fn702(m, d, p, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	goto o
p:
	s = r & 128
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	goto f
}
func Fn5465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Q, d, t, R, S, u, T, v, U, w, V, x, n, W, y int32
	var e, X, z, A, o, p, B, C, Y, Z, D, f, E, g, F, aa int32
	var c, ab, G, h, ac, H, ad, ae, I, af, ag, i, q, ah, j, J int32
	var ai, k, r, aj, K, ak, al, am, an, ao, ap, aq, l, ar, as, L int32
	var N, O, P, at int32
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if d == s {
		goto g
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != v {
		goto h
	}
	n = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W != 8 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if d != e {
		goto i
	}
	c = y
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab < 0 {
		goto k
	}
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ao&64 != 0 {
		goto m
	}
	l = c
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, _consts[84]))
	if t != 0 {
		goto o
	}
p:
	u = 0
	m.StepsLeft = b - 1
	Fn4371(m, u, 8410174, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	R = *(*int32)(unsafe.Add(a, uint32(t)+16))
	S = *(*int32)(unsafe.Add(a, _consts[180]))
	if R == S {
		goto b
	}
	goto p
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, N, P, L, 0, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	w = 1
	m.StepsLeft = b - 1
	Fn660(m, w, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	L = x
	N = v
	O = s
	P = x
	goto e
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = as + 16
	N = 3
	O = n
	P = 1
	goto e
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X&1 != 0 {
		goto q
	}
	D = e
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(f == d)
	if f == d {
		g = E
		goto c
	}
	if f != 0 {
		D = f
		goto r
	}
	g = E
c:
	F = g
s:
	if F == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	c = aa
	goto j
q:
	z = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if z == 0 {
		goto t
	}
	A = z + 1
	o = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = A - 1
	B = 0
	C = base.B2i32(p != B)
	if p == B {
		g = C
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+288))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if Z != d {
		A = p
		o = o + 4
		goto u
	}
	g = C
	goto c
t:
	F = 0
	goto s
k:
	G = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if ac&2 == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if H == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+H)))
	I = ae
v:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag & 1073741823
	i = 0
	q = G
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if q < ah {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4275(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an < 0 {
		goto b
	}
	goto l
f:
	I = h + 32
	goto v
x:
	j = c + i
	J = j + 44
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai&4 != 0 {
		goto y
	}
z:
	i = i + 16
	q = q + 1
	goto w
y:
	k = i + af
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k+4)))
	K = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(j+40))) = K
	*(*int32)(unsafe.Add(a, uint32(j+36))) = aj
	*(*int32)(unsafe.Add(a, uint32(j+32))) = r
	if K&65280 != 0 {
		goto A
	}
B:
	al = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	goto B
m:
	m.StepsLeft = b - 1
	ap = Fn4273(m, c)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto n
}
func Fn5471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, af, ag, ah, e, C, ai, aj, D, ak, al, am, an, p, E int32
	var ao, f, ap, F, aq, c, ar, q, G, H, as, at, I, d, J, au int32
	var av, r, s, aw, K, t, L, j, k, ax, N, ay, az, O, u, P int32
	var v, Q, R, S, T, aA, aB, w, x, aC, U, y, V, l, n, aD int32
	var W, aE, aF, X, z, Y, A, Z, aG, o, aH, aI, aa, aJ, h, aK int32
	var aL, aM, ab, ac, i, aN, aO, B, aP, aQ, aR, aS, ad, aT, aU int32
	_, _, _ = au, aA, aP
	ae = m.G0
	g = ae - 16
	m.G0 = g
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ah-16)))
	if e == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+296))
	if al == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	am = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	p = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = p << 2
	ao = *(*int32)(unsafe.Add(a, uint32(e)+296))
	f = *(*int32)(unsafe.Add(a, uint32(E+ao)))
	if f == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap != 0 {
		goto n
	}
o:
	p = p + 1
	goto m
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	C = *(*int32)(unsafe.Add(a, _consts[84]))
	if C != 0 {
		goto p
	}
q:
	D = 0
	m.StepsLeft = b - 1
	Fn4371(m, D, 8410174, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[180]))
	if ai == aj {
		goto b
	}
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F != 0 {
		h = F
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	c = Fn4626(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 4
	G = -1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if uint32(as) <= uint32(H) {
		o = 0
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+292))
	I = *(*int32)(unsafe.Add(a, _consts[181]))
	d = *(*int32)(unsafe.Add(a, uint32(at+q)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto t
	}
	r = J
u:
	s = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(s+(aw|r)<<2)))
	if K == -1 {
		goto d
	}
	t = K + s
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L == d {
		v = t
		goto e
	}
	j = t
	k = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ax != r) != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != ay {
		goto f
	}
	m.StepsLeft = b - 1
	az = Fn6380(m, k+16, d+16, N)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		v = j
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto d
	}
	u = O + s
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if P != d {
		j = u
		k = P
		goto v
	}
	v = u
e:
	Q = v
w:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R + 44
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto x
	}
	w = T
y:
	x = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(aC|w)<<2)))
	if U == -1 {
		goto g
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == c {
		A = y
		goto h
	}
	l = y
	n = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aD != w) != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aE {
		goto i
	}
	m.StepsLeft = b - 1
	aF = Fn6380(m, n+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		A = l
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == -1 {
		goto g
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != c {
		l = z
		n = Y
		goto z
	}
	A = z
h:
	Z = A
A:
	if Z == 0 {
		q = q + 8
		G = H
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o = aG
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aH&64 != 0 {
		h = o
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aI - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = o
c:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = aL + aM
	ac = ab + 2
	m.StepsLeft = b - 1
	i = Fn4873(m, ac&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = h + B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aO + B
	m.StepsLeft = b - 1
	aP = Fn864(m, i+B, ab+3, 8429198, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+296))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E)))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.StepsLeft = b - 1
	Fn714(m, l1, ad+16, aT, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto o
t:
	m.StepsLeft = b - 1
	au = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = av
	goto u
d:
	Q = 0
	goto w
x:
	m.StepsLeft = b - 1
	aA = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aB
	goto y
g:
	Z = 0
	goto A
}
func Fn5508(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, g, E, Y, Z, F, aa, ab, G, ac, H, h, p, d, ad int32
	var q, i, ae, I, J, r, s, K, L, af, ag, N, j, O, k, P int32
	var ah, ai, f, t, l, u, c, aj, ak, al, am, Q, R, an, S, ao int32
	var v, n, ap, aq, ar, e, T, as, at, w, U, au, av, aw, ax, ay int32
	var V, az, W, aA, aB, x, X, aC, y, z, A, B, C, aD int32
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if g == o {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 2 {
		goto i
	}
	h = l0 + 48
	p = D - 12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto j
	}
	x = d
k:
	X = 1
	if x == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aC + 16
	z = 0
	A = X
	B = h
	C = 3
e:
	m.StepsLeft = b - 1
	Fn661(m, C, A, y, z, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[84]))
	if E != 0 {
		goto n
	}
o:
	F = 0
	m.StepsLeft = b - 1
	Fn4371(m, F, 8410174, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	Y = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[180]))
	if Y == Z {
		goto m
	}
	goto o
a:
	m.StepsLeft = b
	return
i:
	G = 2
	m.StepsLeft = b - 1
	Fn660(m, G, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	y = H
	z = H
	A = o
	B = o
	C = 1
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i == d {
		f = d
		t = q
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto q
	}
	N = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(j == d)
	if j == d {
		k = O
		goto c
	}
	if j != 0 {
		N = j
		goto r
	}
	k = O
c:
	P = k
s:
	if P == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	f = ah
	t = ai
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj&-1073741824 == 1073741824 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == R {
		v = l
		goto g
	}
	if l != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	S = Fn4404(m, R+88, u)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	v = ao
g:
	n = v
z:
	m.StepsLeft = b - 1
	ap = Fn5507(m, n, u, f, c, 8452190)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	e = c + ar
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T & -5
	m.StepsLeft = b - 1
	Fn5505(m, n, u, g+8, f, c, l0 - -64)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[84]))
	w = 0
	U = T & 4
	if base.B2i32(at == w)|base.B2i32(U == w) == w {
		goto A
	}
	if U == 0 {
		goto b
	}
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ax&4 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= ay {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4273(m, c)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(V)+44))
	W = az - 1
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = W
	if base.B2i32(W == 0) == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4281(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	x = aB
	goto k
p:
	f = 0
	t = q
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if I == 0 {
		goto B
	}
	J = I + 1
	r = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = J - 1
	K = 0
	L = base.B2i32(s != K)
	if s == K {
		k = L
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+r)))
	if ag != d {
		J = s
		r = r + 4
		goto C
	}
	k = L
	goto c
B:
	P = 0
	goto s
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ak&64 != 0 {
		goto D
	}
	Q = c
E:
	c = Q
	goto u
D:
	m.StepsLeft = b - 1
	al = Fn4273(m, c)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	Q = am
	goto E
w:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if an&4 != 0 {
		v = l
		goto g
	}
	goto x
y:
	n = 0
	goto z
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= av {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw | 4
	goto d
l:
	y = 0
	z = 18
	A = X
	B = h
	C = 9
	goto e
}
func Fn5511(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, T, r, s, t, u, v, w, x, U, d, k, c, y int32
	var V, W, z, X, g, Y, Z, aa, A, ab, ac, B, ad, C, e, D int32
	var E, f, ae, F, G, l, n, H, I, af, ag, J, h, K, i, L int32
	var N, ah, o, O, ai, P, aj, ak, Q, al, am, an, R, ao, ap, aq int32
	var ar, as, S, at, au, av int32
	_, _ = al, au
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(p) {
		goto g
	}
	if p == 0 {
		d = j
		goto b
	}
	s = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 8 {
		goto h
	}
	if t == 1 {
		d = j
		goto b
	}
	u = 9
	v = s
	w = 19
	x = 1
i:
	m.StepsLeft = b - 1
	Fn661(m, u, x, 0, w, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&16 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn779(m, Z, aa, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		r = 0
		u = q
		v = r
		w = j
		x = r
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	d = s
	goto b
l:
	at = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	au = Fn498(m, at, 8455345, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
j:
	y = *(*int32)(unsafe.Add(a, _consts[84]))
	if y != 0 {
		goto m
	}
n:
	z = 0
	m.StepsLeft = b - 1
	Fn4371(m, z, 8410174, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(y)+16))
	W = *(*int32)(unsafe.Add(a, _consts[180]))
	if V == W {
		goto f
	}
	goto n
e:
	if d == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = k - 12
	if g != 0 {
		goto p
	}
	E = D
q:
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if e != f {
		goto r
	}
	o = C
	O = e
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != ai {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P < 16 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P+o)+8)))
	if aj != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 1073741823 < uint32(ak) {
		goto c
	}
	Q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	m.StepsLeft = b
	return
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ac != 0 {
		goto v
	}
	B = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	m.StepsLeft = b
	return
v:
	B = 3
	goto w
o:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8426270, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	al = 11295652
	am = *(*int32)(unsafe.Add(a, _consts[135]))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[135])) = an
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, ao, 2, c+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = am
	if ar != 0 {
		goto x
	}
	S = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto f
p:
	E = g + 20
	goto q
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ae&1 != 0 {
		goto z
	}
	J = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(h == f)
	if h == f {
		i = K
		goto d
	}
	if h != 0 {
		J = h
		goto A
	}
	i = K
d:
	L = i
B:
	if L == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)+16))
	o = N
	O = ah
	goto s
z:
	F = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if F == 0 {
		goto C
	}
	G = F + 1
	l = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = G - 1
	H = 0
	I = base.B2i32(n != H)
	if n == H {
		i = I
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+l)))
	if ag != f {
		G = n
		l = l + 4
		goto D
	}
	i = I
	goto d
C:
	L = 0
	goto B
t:
	Q = 3
	goto u
x:
	S = 3
	goto y
}
func Fn5602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, D, E, F, h, j, p, q, G, k, v, i, H, r, s int32
	var w, x, e, l, I, J, y, f, K, L, n, N, O, P, Q, R int32
	var S, o, z, T, U, A, V, W, X, Y, g int32
	var c, B, t, C float64
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	d = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	case 8:
		goto m
	case 9:
		goto n
	}
	g = -1
c:
	m.StepsLeft = b
	return g
a:
	o = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if z&33554432 != 0 {
		goto p
	}
	if z&16777216 != 0 {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	A = base.B2i32(U == 8)
r:
	if A == 0 {
		g = 0
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	W = Fn4564(m, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3162(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	d = P + 8
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto s
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto t
	}
	n = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
l:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 0
	p = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < p {
		g = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p <= 47 {
		goto w
	}
x:
	k = h + 16
	v = l0 + 4
	i = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	r = base.B2i32(H == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(k+r))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		f = i
		goto b
	}
	w = q - r
	x = 10
	if base.B2i32(x < w)|base.B2i32(w == x)&base.B2i32(51 <= s) != 0 {
		f = i
		goto b
	}
	e = s - 48
	l = r + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	if q == l {
		goto z
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	y = (J - 48) & 255
	if 9 < uint32(y) {
		f = i
		goto b
	}
	e = e*10 + y
	l = l + 1
	goto y
g:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[36]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = F
		m.StepsLeft = b
		return 0
	}
d:
	m.StepsLeft = b
	return 0
w:
	if p != 45 {
		g = j
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((G-58)&255) < 246 {
		g = j
		goto c
	}
	goto x
A:
	if f == 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	goto A
z:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == 45 {
		goto B
	}
	if e < 0 {
		f = i
		goto b
	}
C:
	f = 1
	goto b
B:
	if e-1 < 0 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - e
	goto C
s:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	n = u
	goto e
t:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	B = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(t, float64(0)) != 0 {
		goto D
	}
	C = t
E:
	n = base.I32_trunc_sat_f64_u(C)
	goto e
D:
	C = base.F64_add(base.F64_ceil(t), B)
	goto E
u:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	goto v
p:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	o = T - 56
	goto o
q:
	A = 1
	goto r
}
func Fn5640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, f, af, ag, ah, g, v, ai, aj, ak, C, al, D, am, E int32
	var F, p, an, ao, h, i, w, ap, aq, ar, G, as, H, at, I, J int32
	var q, au, av, j, k, x, aw, ax, ay, K, az, L, aA, N, O, r int32
	var aB, aC, l, n, y, aD, aE, aF, P, aG, Q, aH, R, S, s, aI int32
	var aJ, d, z, aK, aL, T, aM, aN, aO, U, V, aP, W, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, o, a6 int32
	var X, Y, A, B, Z, aa, a7, a8, ab, t, ac, u, ad, a9, ba, bb int32
	var bc int32
	_, _, _, _ = aN, aT, a4, bb
	ae = m.G0
	c = ae - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	ag = Fn698(m, af, 8469514, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai&4 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = D + (am|v)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto c
	}
	p = F + D
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if v == an {
		goto q
	}
r:
	E = p + 12
	goto p
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
s:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ap&4 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = H + (at|w)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto d
	}
	q = J + H
	au = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if w == au {
		goto v
	}
w:
	I = q + 12
	goto u
e:
	goto s
c:
	h = 0
	goto e
o:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aj) <= uint32(v) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = ak + 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if al != 0 {
		h = C
		goto e
	}
	goto c
q:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ao == 0 {
		h = p
		goto e
	}
	goto r
x:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aw&4 != 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = L + (aA|x)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto f
	}
	r = O + L
	aB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if x == aB {
		goto A
	}
B:
	N = r + 12
	goto z
g:
	goto x
d:
	j = 0
	goto g
t:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aq) <= uint32(w) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = ar + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if as != 0 {
		j = G
		goto g
	}
	goto d
v:
	av = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if av == 0 {
		j = q
		goto g
	}
	goto w
C:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = 3
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aD&4 != 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (aH|y)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto h
	}
	s = S + Q
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if y == aI {
		goto F
	}
G:
	R = s + 12
	goto E
i:
	goto C
f:
	l = 0
	goto i
y:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(ax) <= uint32(x) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	K = ay + 32
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if az != 0 {
		l = K
		goto i
	}
	goto f
A:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aC == 0 {
		l = r
		goto i
	}
	goto B
H:
	z = 0
	if base.B2i32(l == z)|(base.B2i32(h == z)|base.B2i32(j == z)) != 0 {
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aK != 4 {
		goto j
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aL != 7 {
		goto j
	}
	if d == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if base.B2i32(T == 1)|base.B2i32(T == 6) != 0 {
		goto m
	}
j:
	aM = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	aN = Fn498(m, aM, 8520075, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
k:
	goto H
h:
	d = 0
	goto k
D:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aE) <= uint32(y) {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = aF + 48
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aG != 0 {
		d = P
		goto k
	}
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aJ == 0 {
		d = s
		goto k
	}
	goto G
m:
	U = f - 56
	V = f - 32
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aP&-16842752 | W&16842751
	if W&16777216 != 0 {
		goto I
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if 2 <= uint32((aR-7)&255) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5620(m, l0+16, U, j, 0, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
K:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn706(m, f, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[84]))
	if aY != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ != 6 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = Fn3112(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e == 0 {
		goto L
	}
	o = *(*int32)(unsafe.Add(a, _consts[183]))
	if e == o {
		goto n
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if a6&1 != 0 {
		goto M
	}
	ab = e
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(t == o)
	if t == o {
		u = ac
		goto l
	}
	if t != 0 {
		ab = t
		goto N
	}
	u = ac
l:
	ad = u
O:
	if ad != 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	bb = Fn519(m, ba, 0, 8435153, c+16)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
I:
	m.StepsLeft = b - 1
	Fn4547(m, U)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-48))) = 0
	goto K
J:
	aS = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	aT = Fn498(m, aS, 8409851, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	a4 = Fn519(m, a3, 0, 8414042, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f-4))) = e
	goto b
M:
	X = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if X == 0 {
		goto P
	}
	Y = X + 1
	A = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = Y - 1
	Z = 0
	aa = base.B2i32(B != Z)
	if B == Z {
		u = aa
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+288))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+A)))
	if a8 != o {
		Y = B
		A = A + 4
		goto Q
	}
	u = aa
	goto l
P:
	ad = 0
	goto O
}
func Fn5730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, c, x, k, y, l, z, n, A, B, C, D, E int32
	var F, o, p, G, f, H, I, g, J, K, h, L, N, q, O, r int32
	var e, s, P, Q, i, j, R, t, S int32
	var T, U, V int64
	u = m.G0
	d = u - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if x == -1 {
		goto e
	}
	l = c - 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4371(m, k, 8508962, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(c-84)))
	C = *(*int32)(unsafe.Add(a, uint32(c-88)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	T = *(*int64)(unsafe.Add(a, uint32(c-72)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	F = *(*int32)(unsafe.Add(a, uint32(c-120)))
	U = *(*int64)(unsafe.Add(a, uint32(c-116)))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	o = c - 40
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if G&4 == 0 {
		h = p
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, f, I, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if J&64 != 0 {
		h = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	h = f
c:
	L = *(*int32)(unsafe.Add(a, uint32(c-28)))
	N = *(*int32)(unsafe.Add(a, uint32(c-32)))
	q = 0
	m.StepsLeft = b - 1
	Fn3107(m, h, L, N, l1, 3, d, q, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 10 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s - 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if t&65280 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	goto a
f:
	n = c + -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		goto h
	}
	goto g
i:
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
j:
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5751(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, i, q, z, A, B, r, C, D, E, F, G, g int32
	var s, H, I, J, K, L, j, N, O, P, Q, k, t, R, S, T int32
	var U, V, h, W, X, Y, Z, aa, l, ab, ac, ad, ae, n, af, ag int32
	var ah, ai, aj, ak, o, al, am, an, ao, p, ap, u, aq, e, ar, as int32
	var at, au, v, av, f, aw, ax, ay, az, d, aA int32
	_, _, _ = C, H, W
	w = m.G0
	c = w - 48
	m.G0 = c
	m.StepsLeft = b - 1
	x = Fn5713(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i & -65537
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i | 65536
	if i&256 != 0 {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if E != 3 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	s = c + 32
	m.StepsLeft = b - 1
	H = Fn112(m, F, G, g, 8458783, 11, s, g, g, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[84]))
	if J != 0 {
		goto l
	}
	t = c + 32
	m.StepsLeft = b - 1
	R = Fn4584(m, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	m.StepsLeft = b - 1
	W = Fn112(m, U, V, h, 8458767, 11, c, h, h, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[84]))
	if Y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	ah = Fn708(m, l0+88, ag, 2, c, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ah != -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = 0
	if ak&16 == o {
		p = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	am = Fn490(m, al)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		p = o
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	ao = Fn491(m, an)
	a = m.M
	b = m.StepsLeft
	p = ao ^ 1
e:
	if p == 0 {
		goto c
	}
f:
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u&9 != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn5719(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
j:
	q = l0 + 32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if A == 10 {
		goto p
	}
	r = q
q:
	m.StepsLeft = b - 1
	C = Fn725(m, z, l0+48, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
p:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	r = B + 8
	goto q
l:
	m.StepsLeft = b - 1
	Fn4547(m, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = 0
	if L&16 == j {
		k = j
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	O = Fn490(m, N)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		k = j
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	Q = Fn491(m, P)
	a = m.M
	b = m.StepsLeft
	k = Q ^ 1
g:
	if k != 0 {
		goto f
	}
	goto c
m:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = 0
	if aa&16 == l {
		n = l
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	ac = Fn490(m, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		n = l
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	ae = Fn491(m, ad)
	a = m.M
	b = m.StepsLeft
	n = ae ^ 1
h:
	if n != 0 {
		goto f
	}
	goto c
n:
	if u&8 != 0 {
		goto r
	}
	v = l0 + 32
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if av == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	ay = Fn4570(m, v)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	goto o
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq == 6 {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn4570(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	goto b
t:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ar&64 != 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	d = e
	goto b
s:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		d = f
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	d = f
	goto b
}
func Fn5839(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, x, q, y, j, r, z, k, l, A, c, f, B, s, C int32
	var D, E, n, t, g, F, o, e, u, G, v, H, h, i, I, w int32
	var J int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	q = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	if p&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(j) < 2 {
		goto d
	}
	r = l1 + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r+j-1))))
	if z != 47 {
		goto d
	}
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k - 1
	if uint32(l) < 2 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14+k))))
	if A == 47 {
		k = l
		goto f
	}
	c = l
h:
	m.StepsLeft = b - 1
	f = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = f + 16
	if c != 0 {
		goto i
	}
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(C)
	n = c
	t = f
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	g = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(g) {
		goto m
	}
	o = base.B2i32(n != 0)
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	v = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	if u&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	h = o - base.B2i32(o != 0)
	m.StepsLeft = b - 1
	i = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	w = i + 16
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(J)
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	m.StepsLeft = b
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if D&64 == 0 {
		goto r
	}
s:
	n = j
	t = l1
	goto k
g:
	c = 1
	goto h
i:
	base.MemoryCopy(m, s, r, c)
	goto j
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	goto s
t:
	g = g - 1
	goto l
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+(l1+15)))))
	if F != 47 {
		goto t
	}
	o = g
	goto n
o:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	base.MemoryCopy(m, w, l1+16, h)
	goto q
}
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, c, B, q, C, D, E, F, n, G, H, r, s, I, t int32
	var u, J, d, K, o, L, v, N, O, P, w, Q, x, i, p, R int32
	var j, k, l, y, S, T, U, V, W, e, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, f, ag, ah, ai, z, aj, g int32
	var ak int64
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[186]))
	if B != 0 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if D&2 == 0 {
		goto g
	}
	n = c + 8
	m.StepsLeft = b - 1
	G = Fn5935(m, n, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		g = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if r != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	t = Fn4475(m, l0, I)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto c
	}
	u = t
i:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	d = J
j:
	if d != 0 {
		goto k
	}
	w = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + w
	if l2 == 0 {
		j = w
		k = h
		l = h
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p&65280 == 0 {
		j = p
		k = i
		l = x
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	j = p
	k = i
	l = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ab&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ae = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = ae
n:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	ag = Fn4453(m, l0, aa, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	z = ai
o:
	m.StepsLeft = b - 1
	Fn5937(m, c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = z
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
f:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8503150, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	E = Fn5934(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto b
c:
	d = 0
	goto j
h:
	m.StepsLeft = b - 1
	s = Fn4404(m, l0, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		u = s
		goto i
	}
	goto c
k:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	if l2 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
e:
	m.StepsLeft = b - 1
	Fn5937(m, c+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = d
	goto b
p:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	if v&65280 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	goto e
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if S&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	V = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	X = Fn4437(m, l0, y, c+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	z = Z
	goto o
q:
	m.StepsLeft = b - 1
	T = Fn4825(m, 24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto r
m:
	m.StepsLeft = b - 1
	ac = Fn4825(m, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
	goto n
}
func Fn6039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, f, A, B, C, e, D, E, F, i, G, H, I, J, j int32
	var k, K, L, d, l, p, N, O, g, q, P, r, s, t, Q, n int32
	var u, R, h, S, T, v, U, V, W, w, X, Y, Z, aa, o, x int32
	var ab, ac, ad, y, ae, af, ag int32
	var ah int64
	_ = Z
	z = m.G0
	c = z - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	B = Fn698(m, A, 8469514, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	e = f - 16
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if 0 <= E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	G = Fn6035(m, e, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.B2i32(G == -1)|base.B2i32(i == 0) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	j = f - 12
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = L
	l = K
	p = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != o {
		goto g
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn706(m, f, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N&4 != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = O
	q = d + 24
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 0 {
		goto c
	}
	if g == 0 {
		goto k
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if W != 0 {
		goto l
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Z = Fn4436(m, Y, g, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	d = q
	l = l - 1
	p = g
	goto e
i:
	g = p
	q = d + 16
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		h = d
		goto d
	}
	if r&255 == 10 {
		goto n
	}
	n = d
o:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
	h = n
d:
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = S + T<<4
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(v))) = ah
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	goto c
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if Q == 0 {
		h = t
		goto d
	}
	n = t
	goto o
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	goto m
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
q:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	goto h
p:
	m.StepsLeft = b - 1
	ab = Fn4874(m, x, o<<4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = ab
	goto q
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, s, t, i, f, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, g, L, N, O, P, j, Q, k, l int32
	var h, n, R, S, d, T, U, V, W, o, X, p, Y, Z, q, aa int32
	var ab, ac, ad, ae, af, r, ag, ah, ai, aj, ak int32
	_, _, _, _, _ = z, I, ab, ad, aj
	e = m.G0
	c = e + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 16
	m.StepsLeft = b - 1
	u = Fn6073(m, f, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if x&2 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	D = Fn4286(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn4433(m, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	I = Fn4451(m, H, e+-48)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	L = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	O = *(*int32)(unsafe.Add(a, uint32(i-12)))
	m.StepsLeft = b - 1
	Fn710(m, c, 8423479, 5, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4409(m, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	if g == 0 {
		goto c
	}
	k = 0
	if k < g {
		goto g
	}
	l = k
h:
	h = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	d = R + S*h
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ad = Fn4451(m, j, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if af == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
d:
	h = h + 1
	goto i
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, _consts[187]))
	m.StepsLeft = b - 1
	z = Fn498(m, y, 8566687, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn717(m, c, 8415520, 13, e+-16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aj = Fn4451(m, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
g:
	l = g
	goto h
j:
	m.StepsLeft = b - 1
	T = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	m.StepsLeft = b - 1
	Fn717(m, e+-32, 8520443, 4, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if W != 0 {
		goto k
	}
l:
	p = d + 16
	m.StepsLeft = b - 1
	Fn717(m, e+-32, 8389915, 8, p)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if Z != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ab = Fn4451(m, j, e+-32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	goto l
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
	goto n
}
func Fn6104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, by, k, s, K, L, g, c, x, aB, bz, bA, bB, bC, bD, bE int32
	var bF, bG, l, aC, t, bH, aD, N, bI, aE, O, bJ, aF, P, bK, aG int32
	var Q, bL, aH, R, bM, aI, aJ, bN, S, aK, bO, aL, aM, D, bP, T int32
	var bQ, bR, E, bS, aN, aO, aP, U, V, aQ, h, d, y, aR, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, n, aS, u, b1, aT, W, b2, aU, X, b3 int32
	var aV, Y, b4, aW, Z, b5, aX, aa, b6, aY, aZ, b7, ab, a0, b8, a1 int32
	var a2, F, b9, ac, ca, cb, G, cc, ad, cd, ce, cf, o, H, a3, ae int32
	var cg, af, ag, a4, i, e, z, a5, ch, ci, cj, ck, cl, cm, cn, co int32
	var p, a6, v, cp, a7, ah, cq, a8, ai, cr, a9, aj, cs, ba, ak, ct int32
	var bb, al, cu, bc, bd, cv, am, be, cw, bf, bg, I, cx, an, cy, cz int32
	var A, ao, bh, ap, aq, j, f, B, bi, cA, cB, cC, cD, cE, cF, cG int32
	var cH, q, bj, w, cI, bk, ar, cJ, bl, as, cK, bm, at, cL, bn, au int32
	var cM, bo, av, cN, bp, bq, cO, aw, br, cP, bs, bt, J, cQ, ax, cR int32
	var cS, C, ay, cT, bu, cU, az, cV, bv, cW, cX, cY, cZ, c0, bw, c1 int32
	var c2, c3, c4, bx, r int32
	aA = 0
	by = m.G0
	k = by - 32
	m.G0 = k
	s = -1
	K = 8423479
	L = 5
	g = 5381
	c = aA
	x = aA
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = L + x
	if 8 <= uint32(aB) {
		goto L
	}
	t = K - x
	switch aB - 1 {
	case 0:
		goto M
	case 1:
		aH = g
		R = t
		goto g
	case 2:
		goto N
	case 3:
		aF = g
		P = t
		goto h
	case 4:
		goto O
	case 5:
		aD = g
		N = t
		goto i
	case 6:
		goto P
	default:
		S = g
	}
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = aK + (bO|S)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto S
	}
	D = aM + aK
	bP = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bP != S|-2147483648 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if T == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bQ != L {
		goto c
	}
	m.StepsLeft = b - 1
	bR = Fn6380(m, T+16, K, L)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		E = D
		goto j
	}
c:
	aL = D + 12
	goto R
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return r
T:
	if E == 0 {
		r = s
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bS != 4 {
		r = s
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if l3 != 0 {
		goto U
	}
	if aN != 0 {
		r = s
		goto a
	}
	aP = 0
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aP
	U = 8415520
	V = 13
	aQ = 0
	h = 5381
	d = aQ
	y = aQ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = V + y
	if 8 <= uint32(aR) {
		goto X
	}
	u = U - y
	switch aR - 1 {
	case 0:
		goto Y
	case 1:
		aX = h
		aa = u
		goto k
	case 2:
		goto Z
	case 3:
		aV = h
		Y = u
		goto l
	case 4:
		goto aa
	case 5:
		aT = h
		W = u
		goto m
	case 6:
		goto ab
	default:
		ab = h
	}
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = a0 + (b8|ab)<<2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == -1 {
		goto ae
	}
	F = a2 + a0
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if b9 != ab|-2147483648 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ac == 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ca != V {
		goto d
	}
	m.StepsLeft = b - 1
	cb = Fn6380(m, ac+16, U, V)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		G = F
		goto n
	}
d:
	a1 = F + 12
	goto ad
L:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	l = 33
	aC = 8
	g = bz + (bA+(bB+(bC+(bD+(bE+(bF+(bG+g*l)*l)*l)*l)*l)*l)*l)*l
	c = c + aC
	x = x - aC
	goto K
o:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	S = bN + aI*33
	goto Q
g:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aI = bM + aH*33
	aJ = R + 1
	goto o
p:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aH = bL + aG*33
	R = Q + 1
	goto g
h:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aG = bK + aF*33
	Q = P + 1
	goto p
q:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aF = bJ + aE*33
	P = O + 1
	goto h
i:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aE = bI + aD*33
	O = N + 1
	goto q
P:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	aD = bH + g*33
	N = K - x + 1
	goto i
M:
	aI = g
	aJ = t
	goto o
N:
	aG = g
	Q = t
	goto p
O:
	aE = g
	O = t
	goto q
j:
	goto T
S:
	E = 0
	goto j
U:
	aO = aN & 3
	if aO != 0 {
		aP = aO
		goto V
	}
	r = s
	goto a
af:
	if G == 0 {
		r = s
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if cc != 7 {
		r = s
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	o = ce
	H = cf
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if a3 == 0 {
		goto r
	}
	if l3 != 0 {
		goto ah
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if c0 != 0 {
		goto ai
	}
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6074(m, c2, o, l2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[84]))
	if c4 != 0 {
		goto b
	}
r:
	o = o + (cd<<1&8 ^ 24)
	H = H - 1
	goto ag
X:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[196]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[197]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[198]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[199]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[201]))))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[202]))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[203]))))
	n = 33
	aS = 8
	h = bT + (bU+(bV+(bW+(bX+(bY+(bZ+(b0+h*n)*n)*n)*n)*n)*n)*n)*n
	d = d + aS
	y = y - aS
	goto W
t:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ab = b7 + aY*33
	goto ac
k:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aY = b6 + aX*33
	aZ = aa + 1
	goto t
u:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aX = b5 + aW*33
	aa = Z + 1
	goto k
l:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aW = b4 + aV*33
	Z = Y + 1
	goto u
v:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aV = b3 + aU*33
	Y = X + 1
	goto l
m:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aU = b2 + aT*33
	X = W + 1
	goto v
ab:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[203]))))
	aT = b1 + h*33
	W = U - y + 1
	goto m
Y:
	aY = h
	aZ = u
	goto t
Z:
	aW = h
	Z = u
	goto u
aa:
	aU = h
	X = u
	goto v
n:
	goto af
ae:
	G = 0
	goto n
ak:
	if H != 0 {
		goto al
	}
	bx = 0
am:
	r = bx
	goto a
b:
	goto ak
ah:
	if a3 != 7 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if cg != 2 {
		goto b
	}
	af = 8520443
	ag = 4
	a4 = 0
	i = 5381
	e = a4
	z = a4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = ag + z
	if 8 <= uint32(a5) {
		goto ao
	}
	v = af - z
	switch a5 - 1 {
	case 0:
		goto ap
	case 1:
		bb = i
		al = v
		goto w
	case 2:
		goto aq
	case 3:
		a9 = i
		aj = v
		goto x
	case 4:
		goto ar
	case 5:
		a7 = i
		ah = v
		goto y
	case 6:
		goto as
	default:
		am = i
	}
at:
	be = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bf = be + (cw|am)<<2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == -1 {
		goto av
	}
	I = bg + be
	cx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cx != am|-2147483648 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if an == 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if cy != ag {
		goto e
	}
	m.StepsLeft = b - 1
	cz = Fn6380(m, an+16, af, ag)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		A = I
		goto z
	}
e:
	bf = I + 12
	goto au
aw:
	ao = 0
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = 8389915
	aq = 8
	j = 5381
	f = ao
	B = ao
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = aq + B
	if 8 <= uint32(bi) {
		goto ay
	}
	w = ap - B
	switch bi - 1 {
	case 0:
		goto az
	case 1:
		bo = j
		av = w
		goto A
	case 2:
		goto aA
	case 3:
		bm = j
		at = w
		goto B
	case 4:
		goto aB
	case 5:
		bk = j
		ar = w
		goto C
	case 6:
		goto aC
	default:
		aw = j
	}
aD:
	br = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bs = br + (cP|aw)<<2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == -1 {
		goto aF
	}
	J = bt + br
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cQ != aw|-2147483648 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ax == 0 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if cR != aq {
		goto f
	}
	m.StepsLeft = b - 1
	cS = Fn6380(m, ax+16, ap, aq)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		C = J
		goto D
	}
f:
	bs = J + 12
	goto aE
ao:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[207]))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[208]))))
	cm = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))))
	p = 33
	a6 = 8
	i = ch + (ci+(cj+(ck+(cl+(cm+(cn+(co+i*p)*p)*p)*p)*p)*p)*p)*p
	e = e + a6
	z = z - a6
	goto an
E:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	am = cv + bc*33
	goto at
w:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bc = cu + bb*33
	bd = al + 1
	goto E
F:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bb = ct + ba*33
	al = ak + 1
	goto w
x:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	ba = cs + a9*33
	ak = aj + 1
	goto F
G:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a9 = cr + a8*33
	aj = ai + 1
	goto x
y:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a8 = cq + a7*33
	ai = ah + 1
	goto G
as:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))))
	a7 = cp + i*33
	ah = af - z + 1
	goto y
ap:
	bc = i
	bd = v
	goto E
aq:
	ba = i
	ak = v
	goto F
ar:
	a8 = i
	ai = v
	goto G
z:
	goto aw
av:
	A = 0
	goto z
aG:
	if base.B2i32(A == ao)|base.B2i32(C == 0) != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if bu&65280 != 0 {
		goto aH
	}
aI:
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = az
	if bv&65280 != 0 {
		goto aJ
	}
aK:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6074(m, cX, k, l2)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[84]))
	if cZ == 0 {
		goto r
	}
	goto b
ay:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[212]))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))))
	cE = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[216]))))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[217]))))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))))
	q = 33
	bj = 8
	j = cA + (cB+(cC+(cD+(cE+(cF+(cG+(cH+j*q)*q)*q)*q)*q)*q)*q)*q
	f = f + bj
	B = B - bj
	goto ax
H:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aw = cO + bp*33
	goto aD
A:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bp = cN + bo*33
	bq = av + 1
	goto H
I:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bo = cM + bn*33
	av = au + 1
	goto A
B:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bn = cL + bm*33
	au = at + 1
	goto I
J:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bm = cK + bl*33
	at = as + 1
	goto B
C:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bl = cJ + bk*33
	as = ar + 1
	goto J
aC:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))))
	bk = cI + j*33
	ar = ap - B + 1
	goto C
az:
	bp = j
	bq = w
	goto H
aA:
	bn = j
	au = w
	goto I
aB:
	bl = j
	as = w
	goto J
D:
	goto aG
aF:
	C = 0
	goto D
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU + 1
	goto aI
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cW + 1
	goto aK
s:
	m.StepsLeft = b
	return 0
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1 + 1
	goto aj
al:
	bx = -1
	goto am
}
func Fn6277(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, v, d, w, W, e, j, x, X, f, k, y, Y, g, z int32
	var b, A, B, l, C, n, D, E, h, Z, o, F, G, H, I, J int32
	var i, aa, K, L, ab, N, p int32
	var O, P, Q, q, R, r, S, T, s, U, V int64
	t = 0
	u = -1
	if uint64(l0-67908586878892801) < 18310926899920143615 {
		p = u
	} else {
		O = l0 - 951868800
		P = 86400
		Q = base.I64_div_s(O, P)
		q = O - Q*P
		R = 63
		r = q>>(uint(R)%64) + Q
		S = 146097
		T = base.I64_div_s(r, S)
		s = r - T*S
		v = base.I32_wrap_i64(s)
		if s < 0 {
			d = v + 146097
		} else {
			d = v
		}
		w = 36524
		W = base.I32_div_u_s(d, w)
		if uint32(d-146096) < uint32(w) {
			e = 3
		} else {
			e = W
		}
		j = e*-36524 + d
		x = 1461
		X = base.I32_div_s(j, x)
		if uint32(j-36525) < uint32(x) {
			f = 24
		} else {
			f = X
		}
		k = f*-1461 + j
		y = 365
		Y = base.I32_div_s(k, y)
		if uint32(k-1460) < uint32(y) {
			g = 3
		} else {
			g = Y
		}
		z = 31
		b = g*-365 + k
		if z <= b {
			A = b
			B = z
			l = t
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				C = l + 1
				n = A - B
				D = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[220]))))
				if D <= n {
					A = n
					B = D
					l = C
					continue
				}
				break
				break
			}
			E = n
			h = C
		} else {
			E = b
			h = t
		}
		Z = base.B2i32(9 < uint32(h))
		U = (s>>(uint(R)%64)+T)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(Z)
		if uint64(U-2147483548) < 18446744069414584320 {
			p = u
		} else {
			o = 0
			F = 306
			if b < F {
				G = b + base.B2i32(g == o)&(base.B2i32(e == o)|base.B2i32(f != o)) + 59
			} else {
				G = b - F
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = G
			V = base.I64_rem_s(r+3, int64(7))
			H = base.I32_wrap_i64(V)
			if V < 0 {
				I = H + 7
			} else {
				I = H
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E + 1
			J = base.I32_wrap_i64(q)
			if q < 0 {
				i = J + 86400
			} else {
				i = J
			}
			aa = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(U) + 100
			K = 60
			L = base.I32_div_u_s(i, K)
			ab = base.I32_rem_u_s(L, K)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
			if 9 < uint32(h) {
				N = -10
			} else {
				N = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - L*60
			p = 0
		}
	}
	m.StepsLeft = c
	return p
}
func Fn6280(m *base.Module, l0 int32) int64 {
	b := m.M
	var j, S, f, g, k, z, h, A, l, c, n, o, B, C, D, p int32
	var E, a, T, F, d, e, q, r, G, H, I, s, J, K, t, u int32
	var v, w, U, L, N, V int32
	var O, i, x, P, Q, y, R, W, X, Y int64
	j = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	O = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if 12 <= uint32(g) {
		goto e
	}
	l = g
	i = O
f:
	c = f + 12
	if uint64(i-2) <= 136 {
		goto g
	}
	x = i - 100
	P = 400
	Q = base.I64_div_s(x, P)
	y = x - Q*P
	E = base.I32_wrap_i64(y)
	if y < 0 {
		goto h
	}
	a = E
i:
	if a != 0 {
		goto j
	}
	q = j
	r = 1
k:
	if c != 0 {
		s = r
		J = q
		K = j
		goto a
	}
	t = r
	u = q
	v = j
b:
	R = x*31536000 + base.I64_extend_i32_s(v+(u*24+(base.I32_wrap_i64(y>>63)+base.I32_wrap_i64(Q))*97)-t)*86400 + 946771200
l:
	w = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[221])))
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if U != 0 {
		goto m
	}
	L = w
n:
	if 1 < l {
		goto o
	}
	N = w
p:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Y + (R + base.I64_extend_i32_s(N) + base.I64_extend_i32_s(V-1)*86400 + W*3600 + X*60)
e:
	k = 12
	z = base.I32_div_s(g, k)
	h = g - z*k
	if h < 0 {
		goto q
	}
	A = h
r:
	l = A
	i = base.I64_extend_i32_s(z+h>>31) + O
	goto f
q:
	A = h + k
	goto r
g:
	n = base.I32_wrap_i64(i)
	o = (n - 68) >> 2
	if n&3 == 0 {
		goto s
	}
	if c == 0 {
		p = o
		goto c
	}
	C = o
	D = 0
t:
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	p = C
c:
	R = base.I64_extend_i32_s(n*31536000 + p*86400 + 2087447296)
	goto l
s:
	B = o - 1
	if c == 0 {
		p = B
		goto c
	}
	C = B
	D = 1
	goto t
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	u = J
	v = K
	goto b
u:
	G = int32(uint32(e) >> 2)
	H = 0
	I = base.B2i32(e&3 == H)
	if c == H {
		t = I
		u = d
		v = G
		goto b
	}
	s = I
	J = d
	K = G
	goto a
h:
	a = E + 400
	goto i
j:
	if 200 <= a {
		goto v
	}
	T = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	F = a
x:
	d = T
	e = F
d:
	if e != 0 {
		goto u
	}
	q = d
	r = 0
	goto k
v:
	if !(300 <= uint32(a)) {
		d = 2
		e = a - 200
		goto d
	}
	d = 3
	e = a - 300
	goto d
w:
	F = a - 100
	goto x
m:
	L = w + 86400
	goto n
o:
	N = L
	goto p
}
func Fn6308(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1141899264 <= uint32(d) {
		goto c
	}
	if uint32(d) <= 1071382527 {
		goto d
	}
	c = base.F64_abs(l0)
	if uint32(d) <= 1072889855 {
		goto e
	}
	if uint32(d) <= 1073971199 {
		goto f
	}
	a = base.F64_div(float64(-1), c)
	e = 3
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(d) <= 1071382527 {
		goto g
	}
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[222])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[223])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto h
	}
	n = l
i:
	g = n
b:
	return g
c:
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
d:
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
e:
	if !(uint32(d) <= 1072037887) {
		a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
h:
	n = base.F64_neg(l)
	goto i
}
func Fn6320(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	var c, h, b, v, w, x, y, i, z, A, B, j, k, l, C, D int64
	var n, o, d, p, E, q, F int64
	var G, r, H, I, J, K, s, e, L, M, N, t, f, O, P, u int32
	var Q, R, g int32
	var S, T float64
	c = base.I64_reinterpret_f64(l1)
	h = c << 1
	if base.B2i32(h == 0)|base.F64_ne(l1, l1) == 0 {
		goto c
	}
d:
	S = base.F64_mul(l0, l1)
	m.StepsLeft = a
	return base.F64_div(S, S)
e:
	v = b << 1
	if uint64(v) <= uint64(h) {
		goto f
	}
	H = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if r == 0 {
		goto g
	}
	e = r
	i = b&4503599627370495 | 4503599627370496
h:
	if H == 0 {
		goto i
	}
	f = H
	j = c&4503599627370495 | 4503599627370496
j:
	if f < e {
		goto k
	}
	n = i
	u = e
l:
	o = n - j
	if o < 0 {
		d = n
		goto a
	}
	if o != 0 {
		d = o
		goto a
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
c:
	b = base.I64_reinterpret_f64(l0)
	G = 2047
	r = base.I32_wrap_i64(int64(uint64(b)>>52)) & G
	if r != G {
		goto e
	}
	goto d
f:
	if v == h {
		goto m
	}
	T = l0
n:
	m.StepsLeft = a
	return T
m:
	T = base.F64_mul(l0, float64(0))
	goto n
g:
	I = 0
	w = b << 12
	if 0 <= w {
		goto o
	}
	s = I
p:
	e = s
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	goto h
o:
	x = w
	J = I
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = J - 1
	y = x << 1
	if 0 <= y {
		x = y
		J = K
		goto q
	}
	s = K
	goto p
i:
	L = 0
	z = c << 12
	if 0 <= z {
		goto r
	}
	t = L
s:
	f = t
	j = c << (uint(base.I64_extend_i32_u(1-t)) % 64)
	goto j
r:
	A = z
	M = L
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = M - 1
	B = A << 1
	if 0 <= B {
		A = B
		M = N
		goto t
	}
	t = N
	goto s
k:
	k = i
	O = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k - j
	if l < 0 {
		C = k
		goto b
	}
	if l != 0 {
		C = l
		goto b
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
v:
	n = D
	u = f
	goto l
b:
	D = C << 1
	P = O - 1
	if f < P {
		k = D
		O = P
		goto u
	}
	goto v
a:
	if uint64(d) <= 4503599627370495 {
		goto w
	}
	q = d
	g = u
x:
	if 0 < g {
		goto y
	}
	F = int64(uint64(q) >> (uint(base.I64_extend_i32_u(1-g)) % 64))
z:
	m.StepsLeft = a
	return base.F64_reinterpret_i64(b&int64(-9223372036854775807-1) | F)
w:
	p = d
	Q = u
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = Q - 1
	E = p << 1
	if uint64(p) < 2251799813685248 {
		p = E
		Q = R
		goto A
	}
	q = E
	g = R
	goto x
y:
	F = q - 4503599627370496 | base.I64_extend_i32_u(g)<<52
	goto z
}
func Fn6325(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if a <= 4503599627370495 {
		goto c
	}
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k != 1072693248 {
		goto d
	}
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(int32(uint32(o)>>20) + e)
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(d&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	if 0 <= a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	return base.F64_div(float64(-1), base.F64_mul(l0, l0))
d:
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
}
func Fn6326(m *base.Module, l0 float64) float64 {
	var h, i, d, j, k, l, a, n, o, f, p, g, b, q float64
	var c, r int64
	var e int32
	h = float64(0)
	c = base.I64_reinterpret_f64(l0)
	if c <= 4601133429810003967 {
		goto d
	}
	if uint64(c) <= 9218868437227405311 {
		goto a
	}
	return l0
b:
	return q
c:
	f = base.F64_div(a, base.F64_add(a, float64(2)))
	p = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	g = base.F64_mul(f, f)
	b = base.F64_mul(g, g)
	q = base.F64_add(base.F64_mul(n, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(f, base.F64_add(p, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), o), p)))
	goto b
a:
	i = float64(1)
	d = base.F64_add(l0, i)
	r = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(r)>>32)) + 614242
	if 1074790399 < uint32(e) {
		goto e
	}
	j = base.F64_sub(l0, base.F64_add(d, float64(-1)))
f:
	if uint32(e) <= 1129316351 {
		goto g
	}
	k = float64(0)
h:
	l = base.F64_convert_i32_s(int32(uint32(e)>>20) - 1023)
	a = base.F64_add(base.F64_reinterpret_i64(r&4294967295|base.I64_extend_i32_u(e&1048575+1072079006)<<32), float64(-1))
	n = l
	o = base.F64_add(base.F64_mul(l, float64(1.9082149292705877e-10)), k)
	goto c
d:
	if 13830554455654793216 <= uint64(c) {
		goto i
	}
	if uint32(base.I32_wrap_i64(int64(uint64(c)>>31))) < 2034237440 {
		goto j
	}
	if 13822319959671308288 <= uint64(c) {
		goto a
	}
	a = l0
	n = h
	o = h
	goto c
i:
	if base.F64_eq(l0, float64(-1)) != 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
j:
	return l0
e:
	j = base.F64_add(base.F64_sub(l0, d), i)
	goto f
g:
	k = base.F64_div(j, d)
	goto h
}
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var O, P, Q, v, w, i, j, x, R, y, z, k, l, A, S, n int32
	var B, o, p, C, T, D, U, b, e, c, h, ae, E, q, r, F int32
	var V, G, W, X, H, s, I, t, Y, Z, aa, J, K, u, ab, L int32
	var ac, ad, N, f, g int32
	if (l0^l1)&3 != 0 {
		goto e
	}
	O = 0
	P = base.B2i32(l2 != O)
	if l1&3 == O {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	if Q == 0 {
		goto h
	}
	v = 1
	w = l0 + v
	i = l2 - v
	j = 0
	x = l1 + v
	if base.B2i32(x&3 == j)|base.B2i32(i == j) == j {
		goto i
	}
	b = i
	e = x
	c = w
	h = base.B2i32(i != j)
b:
	if h == 0 {
		N = c
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae == 0 {
		goto j
	}
	if uint32(b) < 4 {
		s = b
		I = e
		t = c
		goto d
	}
	E = b
	q = e
	r = c
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	V = -2139062144
	if (16843008-F|F)&V != V {
		Y = E
		Z = q
		aa = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	G = 4
	W = r + G
	X = q + G
	H = E - G
	if 3 < uint32(H) {
		E = H
		q = X
		r = W
		goto k
	}
	s = H
	I = X
	t = W
d:
	if s == 0 {
		N = t
		goto c
	}
	Y = s
	Z = I
	aa = t
l:
	J = Y
	K = Z
	u = aa
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ab)
	if ab == 0 {
		goto n
	}
	L = 1
	ac = u + L
	ad = J - L
	if ad != 0 {
		J = ad
		K = K + L
		u = ac
		goto m
	}
	N = ac
c:
	f = 0
	g = N
a:
	if f != 0 {
		goto o
	}
p:
	m.StepsLeft = d
	return l0
e:
	s = l2
	I = l1
	t = l0
	goto d
f:
	b = l2
	e = l1
	c = l0
	h = P
	goto b
g:
	b = l2
	e = l1
	c = l0
	h = P
	goto b
h:
	f = l2
	g = l0
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(R)
	if R == 0 {
		f = i
		g = w
		goto a
	}
	y = 2
	z = l0 + y
	k = l2 - y
	l = 0
	A = l1 + y
	if base.B2i32(A&3 == l)|base.B2i32(k == l) != l {
		b = k
		e = A
		c = z
		h = base.B2i32(k != l)
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(S)
	if S == 0 {
		f = k
		g = z
		goto a
	}
	n = 3
	B = l0 + n
	o = l2 - n
	p = 0
	C = l1 + n
	if base.B2i32(C&n == p)|base.B2i32(o == p) != p {
		b = o
		e = C
		c = B
		h = base.B2i32(o != p)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(T)
	if T == 0 {
		f = o
		g = B
		goto a
	}
	D = 4
	U = l2 - D
	b = U
	e = l1 + D
	c = l0 + D
	h = base.B2i32(U != 0)
	goto b
j:
	f = b
	g = c
	goto a
n:
	f = J
	g = u
	goto a
o:
	base.MemoryFill(m, g, int32(0), f)
	goto p
}
func Fn6457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, as, c, at, F, au, j, av, G, H, aw, I, d, J, ax, k int32
	var ay, l, az, n, aA, o, aB, s, e, K, L, N, O, t, P, Q int32
	var R, u, S, T, aC, f, U, V, p, aD, aE, W, aF, aG, v, w int32
	var x, X, Y, Z, aa, aH, aI, g, ab, q, aJ, ac, y, h, z, i int32
	var A, ad, aK, aL, B, ae, af, ag, C, D, aM, aN, aO, ah, aP, aQ int32
	var ai, E, aj, ak, aR, aS, al, am, aT, aU, aV, an, ao, ap, aq, ar int32
	var aW, aX, aY, aZ int32
	r = 0
	as = m.G0
	c = as - 32
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 2 {
		goto j
	}
	j = l0 + 48
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if av != 6 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		d = I
		goto f
	}
	V = 0
l:
	p = l0 - -64
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aD - 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	W = 2
	m.StepsLeft = b - 1
	aF = Fn692(m, p, c+28, c+24, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto e
	}
	v = p
	w = W
	x = 28
g:
	X = v
	Y = w
	Z = x
	aa = 9
o:
	m.StepsLeft = b - 1
	Fn661(m, aa, Y, 0, Z, X)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	g = V + 16
	ab = 0
	m.StepsLeft = b - 1
	q = Fn3058(m, g, ab, ab)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if q == 11198096 {
		goto p
	}
	if q == 0 {
		goto h
	}
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	if ai == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E != 0 {
		goto r
	}
	aj = l3
s:
	if E != 0 {
		goto t
	}
	ak = c + 24
u:
	m.StepsLeft = b - 1
	aR = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, g, aj, ak, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto v
	}
	al = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto b
n:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI
	goto e
j:
	F = 2
	m.StepsLeft = b - 1
	Fn660(m, F, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		X = r
		Y = r
		Z = r
		aa = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
f:
	J = 16
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = d + J
	if k&3 == 0 {
		e = k
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		goto x
	}
	l = d + 17
	if l&3 == 0 {
		e = l
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		f = l
		goto d
	}
	n = d + 18
	if n&3 == 0 {
		e = n
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aA == 0 {
		f = n
		goto d
	}
	o = d + 19
	if o&3 == 0 {
		e = o
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aB == 0 {
		f = o
		goto d
	}
	s = d + 20
	if s&3 != 0 {
		f = s
		goto d
	}
	e = s
c:
	K = e - 5
	L = e - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	t = L + N
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = t
		goto y
	}
	R = O
	u = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aC != 0 {
		R = T
		u = u + S
		goto z
	}
	f = T
d:
	U = f - k
A:
	if ax == U {
		V = d
		goto l
	}
	v = j
	w = 1
	x = J
	goto g
k:
	G = 1
	m.StepsLeft = b - 1
	H = Fn678(m, j, G)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if H != 0 {
		d = H
		goto f
	}
	v = j
	w = G
	x = 16
	goto g
x:
	U = 0
	goto A
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	goto e
B:
	m.StepsLeft = b - 1
	aU = Fn1387(m, g)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 52
	an = *(*int32)(unsafe.Add(a, _consts[111]))
	ao = *(*int32)(unsafe.Add(a, _consts[224]))
	if ao == 0 {
		goto D
	}
	aq = ao
E:
	if uint32(an) <= 76 {
		goto F
	}
	ar = 0
G:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[225]))))
	aX = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	aY = Fn6301(m, aW+10453308, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432873, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	am = 0
	m.StepsLeft = b - 1
	Fn6150(m, am, 2, l2, am)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[226])))
	if ac != 0 {
		goto H
	}
	ag = g
I:
	C = ag
	D = 0
i:
	m.StepsLeft = b - 1
	aM = Fn6299(m, D)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b - 1
	aO = Fn6299(m, aN)
	a = m.M
	b = m.StepsLeft
	if aM-aO == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ah == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, l5, c+16)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	y = 8565105
	h = g
	z = 6
	i = ac
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ad = 0
	if base.B2i32(A == ad)|base.B2i32(z == ad) != 0 {
		C = h
		D = i
		goto i
	}
	if i != A {
		goto K
	}
L:
	B = 1
	ae = h + B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if af != 0 {
		y = y + B
		h = ae
		z = z - B
		i = af
		goto J
	}
	ag = ae
	goto I
K:
	m.StepsLeft = b - 1
	aK = Fn6299(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aL = Fn6299(m, A)
	a = m.M
	b = m.StepsLeft
	if aK != aL {
		C = h
		D = i
		goto i
	}
	goto L
r:
	aj = l4
	goto s
t:
	ak = E + 16
	goto u
v:
	al = 3
	goto w
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	ap = 28076628
	*(*int32)(unsafe.Add(a, _consts[224])) = ap
	aq = ap
	goto E
F:
	ar = an
	goto G
}
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, g, A, B, h, C, D, o, d, E, F, G, c, H, I int32
	var J, p, K, L, q, r, s, N, i, t, O, f, P, u, Q, R int32
	var e, v, S, T, j, k, U, w, V, W, l, X, x, Y, y, Z int32
	var aa, ab int32
	var ac, ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if h != 0 {
		o = h
		d = h
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, l2, 0, l0+E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+L != c {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if w&65280 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	o = B
	d = 0
	goto d
b:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		f = c
		goto f
	}
	if q&255 == 10 {
		goto j
	}
	i = c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	f = i
f:
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(u))) = ac
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if N == 0 {
		f = s
		goto f
	}
	i = s
	goto k
i:
	ad = *(*int64)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
