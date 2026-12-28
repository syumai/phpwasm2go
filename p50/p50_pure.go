//go:build !arm64 && !amd64

package p50

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p44"
	"unsafe"
)

func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, cg, d, ch, ci, aS, aa, cj, aT, ck, cl, k, cm, aU, aV, c int32
	var cn, aW, F, co, aX, aY, cp, cq, cr, n, cs, aZ, a0, ct, h, cu int32
	var a1, o, G, a2, cv, cw, cx, a3, a4, ab, p, ac, q, ad, a5, cy int32
	var cz, ae, a6, a7, a8, af, ag, cA, cB, cC, r, a9, cD, ah, H, ai int32
	var ba, bb, bc, cE, bd, be, bf, bg, bh, aj, bi, bj, bk, bl, cF, bm int32
	var ak, bn, bo, cG, bp, cH, bq, br, cI, s, I, bs, bt, al, t, u int32
	var am, cJ, cK, bu, bv, bw, J, K, cL, cM, cN, bx, i, L, cO, by int32
	var cP, cQ, cR, e, an, v, bz, N, cS, bA, bB, ao, O, ap, aq, bC int32
	var bD, ar, bE, bF, bG, bH, bI, bJ, cT, cU, l, as, at, cV, P, cW int32
	var cX, cY, cZ, j, bK, c0, bL, c1, bM, c2, c3, c4, c5, c6, c7, Q int32
	var w, c8, bN, bO, R, c9, au, av, da, db, dc, bP, dd, de, bQ, aw int32
	var bR, ax, x, y, ay, df, dg, bS, bT, bU, S, T, dh, di, dj, f int32
	var dk, dl, dm, dn, do, bV, dp, bW, az, bX, aA, z, A, aB, dq, dr int32
	var bY, bZ, b0, U, V, ds, dt, du, b1, dv, dw, B, aC, b2, aD, aE int32
	var aF, W, b3, aG, aH, aI, b4, aJ, aK, aL, X, b5, aM, aN, dx, dy int32
	var b6, aO, b7, aP, C, D, aQ, dz, dA, b8, b9, ca, Y, Z, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, cb, cc, dM, cd, dN, dO, dP int32
	var ce, dQ, dR, cf, dS, dT, g int32
	var aR, dU, dV, dW, dX int64
	_, _, _, _, _ = cp, cu, da, db, dQ
	E = 0
	cg = m.G0
	d = cg - 32
	m.G0 = d
	ch = int32(*(*uint8)(unsafe.Add(b, _consts[0])))
	if ch != 1 {
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	if ci&1 != 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(b, _consts[2]))
	if aS != 0 {
		goto A
	}
	aa = 0
B:
	cj = *(*int32)(unsafe.Add(b, _consts[3]))
	aT = *(*int32)(unsafe.Add(b, _consts[4]))
	if aa != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8440944, 0)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return g
l:
	k = -1
	switch l0 {
	case 0, 1, 2, 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	default:
		g = k
		goto c
	}
A:
	aa = aS + 16
	goto B
C:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cj
	*(*int32)(unsafe.Add(b, uint32(d))) = aa
	m.StepsLeft = a - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8990510, d)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck == 0 {
		g = -1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	g = 0
	goto c
g:
	cu = base.B2i32(l0 == 3)
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l0&-2 != 2 {
		goto G
	}
	if l0 != 2 {
		goto m
	}
	cb = 58
	m.StepsLeft = a - 1
	cc = Fn24545(m, c, cb)
	b = m.M
	a = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	if dM == cb {
		goto H
	}
	cd = 0
I:
	if cd == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	m.T0[dO].(func(*base.Module, int32, int32, int32))(m, 2, 8977321, 0)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	g = k
	goto c
n:
	h = F
	goto g
J:
	if int32(1)<<(uint(aX)%32)&8388639 == 0 {
		goto n
	}
	n = F
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 1 {
		goto o
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(n+c-2))))
	aZ = cs - 9
	if base.B2i32(23 < uint32(aZ))|base.B2i32(int32(1)<<(uint(aZ)%32)&8388639 == 0) != 0 {
		goto o
	}
	n = n - 1
	goto K
E:
	aY = *(*int32)(unsafe.Add(b, _consts[5]))
	if aY != 0 {
		goto L
	}
M:
	m.StepsLeft = a - 1
	Fn87(m, 57531536)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
D:
	aU = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aU == 0 {
		g = k
		goto c
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if aV == 0 {
		g = k
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5042(m, aU, aV)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aW = 0
	F = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if F == aW {
		h = aW
		goto g
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(F+c-1))))
	aX = co - 9
	if uint32(aX) <= 23 {
		goto J
	}
	goto n
F:
	m.StepsLeft = a - 1
	Fn1383(m, l1)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto d
L:
	m.StepsLeft = a - 1
	cp = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, d+24, 4, 57531536)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto M
N:
	a0 = n - 1
	ct = 0
	*(*uint8)(unsafe.Add(b, uint32(a0+c))) = uint8(ct)
	h = a0
	goto g
o:
	goto N
G:
	if l0 == 3 {
		goto O
	}
	o = a1
P:
	G = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != G {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = h
	if uint32(h) < 5 {
		goto p
	}
	a3 = 8974041
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a4 != 0 {
		goto S
	}
	a8 = a3
T:
	af = a8
	ag = 0
q:
	m.StepsLeft = a - 1
	cA = Fn24439(m, ag)
	b = m.M
	a = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	cC = Fn24439(m, cB)
	b = m.M
	a = m.StepsLeft
	if cA-cC != 0 {
		goto p
	}
	r = c + 1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(r-1))))
	if a9 != 32 {
		goto V
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cD == 32 {
		goto r
	}
	ah = r
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = ah + 1
	ai = int32(*(*int8)(unsafe.Add(b, uint32(ah))))
	ba = ai & 255
	if base.B2i32(ba == 32)|base.B2i32(4294967290 < uint32(ai-14)) != 0 {
		ah = H
		goto W
	}
	bb = 1
	switch ba - 43 {
	case 0:
		bc = bb
		goto s
	default:
	case 2:
		goto X
	}
	bd = H - 1
	be = ai
	bf = bb
Y:
	bg = 0
	bh = be - 48
	if uint32(bh) <= 9 {
		goto Z
	}
	ak = bg
aa:
	if bf != 0 {
		goto ab
	}
	bn = ak
ac:
	bo = bn
ad:
	m.StepsLeft = a - 1
	Fn1383(m, bo)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, _consts[6]))
	if bp != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(b, _consts[6])) = c
	goto d
O:
	o = 0
	goto P
ag:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32, int32, int32))(m, 2, 8501745, 0)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g = k
	goto c
R:
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(G+c))))
	switch a2 - 10 {
	case 0, 3:
		goto ah
	case 1, 2:
		goto ai
	default:
	}
	if a2 == 0 {
		goto ag
	}
ai:
	G = G + 1
	goto Q
ah:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	m.T0[cw].(func(*base.Module, int32, int32, int32))(m, 2, 8764402, 0)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	g = k
	goto c
p:
	bq = 58
	m.StepsLeft = a - 1
	br = Fn24545(m, c, bq)
	b = m.M
	a = m.StepsLeft
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if cI == bq {
		goto aj
	}
	s = 0
ak:
	if s == 0 {
		goto t
	}
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(I)
	bs = 8695073
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bt == I {
		J = bs
		K = I
		goto h
	}
	al = c + 1
	t = bs
	u = bt
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if am == 0 {
		goto am
	}
	if u == am {
		goto u
	}
	m.StepsLeft = a - 1
	cJ = Fn24439(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cK = Fn24439(m, am)
	b = m.M
	a = m.StepsLeft
	if cJ == cK {
		goto u
	}
	J = t
	K = u
h:
	m.StepsLeft = a - 1
	cL = Fn24439(m, K)
	b = m.M
	a = m.StepsLeft
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	cN = Fn24439(m, cM)
	b = m.M
	a = m.StepsLeft
	if cL-cN == 0 {
		goto an
	}
	bQ = 8638271
	aw = 0
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bR == aw {
		S = bQ
		T = aw
		goto i
	}
	ax = c + 1
	x = bQ
	y = bR
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ay == 0 {
		goto ap
	}
	if y == ay {
		goto v
	}
	m.StepsLeft = a - 1
	df = Fn24439(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dg = Fn24439(m, ay)
	b = m.M
	a = m.StepsLeft
	if df == dg {
		goto v
	}
	S = x
	T = y
i:
	m.StepsLeft = a - 1
	dh = Fn24439(m, T)
	b = m.M
	a = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	dj = Fn24439(m, di)
	b = m.M
	a = m.StepsLeft
	if dh-dj == 0 {
		goto aq
	}
	bW = 8589576
	az = 0
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bX == az {
		U = bW
		V = az
		goto j
	}
	aA = c + 1
	z = bW
	A = bX
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aB == 0 {
		goto as
	}
	if A == aB {
		goto w
	}
	m.StepsLeft = a - 1
	dq = Fn24439(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dr = Fn24439(m, aB)
	b = m.M
	a = m.StepsLeft
	if dq == dr {
		goto w
	}
	U = z
	V = A
j:
	m.StepsLeft = a - 1
	ds = Fn24439(m, V)
	b = m.M
	a = m.StepsLeft
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	du = Fn24439(m, dt)
	b = m.M
	a = m.StepsLeft
	if ds-du == 0 {
		goto at
	}
	b6 = 8677636
	aO = 0
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b7 == aO {
		Y = b6
		Z = aO
		goto k
	}
	aP = c + 1
	C = b6
	D = b7
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aQ == 0 {
		goto av
	}
	if D == aQ {
		goto x
	}
	m.StepsLeft = a - 1
	dz = Fn24439(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn24439(m, aQ)
	b = m.M
	a = m.StepsLeft
	if dz == dA {
		goto x
	}
	Y = C
	Z = D
k:
	m.StepsLeft = a - 1
	dB = Fn24439(m, Z)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	dD = Fn24439(m, dC)
	b = m.M
	a = m.StepsLeft
	if dB-dD != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1383(m, 401)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
b:
	dF = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if dF != c {
		goto t
	}
	dG = 58
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(dG)
t:
	if o != 0 {
		goto aw
	}
ax:
	m.StepsLeft = a - 1
	Fn1384(m, l0, d+24)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto d
S:
	ab = c + 1
	p = a3
	ac = 4
	q = a4
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	a5 = 0
	if base.B2i32(ad == a5)|base.B2i32(ac == a5) != 0 {
		af = p
		ag = q
		goto q
	}
	if q != ad {
		goto az
	}
aA:
	ae = 1
	a6 = p + ae
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if a7 != 0 {
		ab = ab + ae
		p = a6
		ac = ac - ae
		q = a7
		goto ay
	}
	a8 = a6
	goto T
az:
	m.StepsLeft = a - 1
	cy = Fn24439(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cz = Fn24439(m, ad)
	b = m.M
	a = m.StepsLeft
	if cy != cz {
		af = p
		ag = q
		goto q
	}
	goto aA
r:
	r = r + 1
	goto U
aB:
	bo = 200
	goto ad
V:
	if a9 == 0 {
		goto aB
	}
	goto r
s:
	cE = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	bd = H
	be = cE
	bf = bc
	goto Y
X:
	bc = 0
	goto s
Z:
	aj = bd + 1
	bi = bh
	bj = bg
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = 10
	bl = bj*bk - bi
	cF = int32(*(*int8)(unsafe.Add(b, uint32(aj))))
	bm = cF - 48
	if uint32(bm) < uint32(bk) {
		aj = aj + 1
		bi = bm
		bj = bl
		goto aC
	}
	ak = bl
	goto aa
ab:
	bn = 0 - ak
	goto ac
ae:
	m.StepsLeft = a - 1
	Fn4984(m, bp)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto af
aj:
	s = br
	goto ak
aD:
	J = bv
	K = I
	goto h
am:
	J = t
	K = u
	goto h
u:
	bu = 1
	bv = t + bu
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if bw != 0 {
		al = al + bu
		t = bv
		u = bw
		goto al
	}
	goto aD
an:
	bx = s + 1
	i = h + c - bx
	L = bx
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cO == 32 {
		goto aF
	}
	m.StepsLeft = a - 1
	cP = Fn5041(m, L)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = cP
	cR = m.G0
	e = cR - 48
	m.G0 = e
	an = d + 20
	v = *(*int32)(unsafe.Add(b, uint32(an)))
	if v == 0 {
		j = E
		goto e
	}
	bz = *(*int32)(unsafe.Add(b, _consts[7]))
	if bz != 0 {
		goto aG
	}
	N = 8932481
aH:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cS == 0 {
		j = E
		goto e
	}
	bA = 8973679
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bB == 0 {
		goto aI
	}
	ao = v + 1
	O = bA
	ap = 4
	aq = bB
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 0
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if base.B2i32(ap == bC)|(base.B2i32(aq != bD)|base.B2i32(bD == bC)) != 0 {
		bG = O
		bH = aq
		goto aK
	}
	ar = 1
	bE = O + ar
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if bF != 0 {
		ao = ao + ar
		O = bE
		ap = ap - ar
		aq = bF
		goto aJ
	}
	bG = bE
	bH = 0
aK:
	bI = bG
	bJ = bH
aL:
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if bJ-cT != 0 {
		j = E
		goto e
	}
	m.StepsLeft = a - 1
	cU = Fn24561(m, v, 8925208)
	b = m.M
	a = m.StepsLeft
	if cU != 0 {
		j = E
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn24553(m, N)
	b = m.M
	a = m.StepsLeft
	if 4294967287 <= uint32(i) {
		goto aM
	}
	as = i + 9
	aR = base.I64_extend_i32_u(l) + base.I64_extend_i32_u(as)
	if 4294967296 <= uint64(aR) {
		goto aN
	}
	if aR == 4294967295 {
		goto aO
	}
	m.StepsLeft = a - 1
	at = Fn5032(m, base.I32_wrap_i64(aR)+1)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if i != 0 {
		goto aP
	}
aQ:
	P = i + at
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	*(*uint8)(unsafe.Add(b, uint32(P)+8)) = uint8(cW)
	dU = *(*int64)(unsafe.Add(b, _consts[9]))
	*(*int64)(unsafe.Add(b, uint32(P))) = dU
	if l != 0 {
		goto aR
	}
aS:
	cX = 0
	*(*uint8)(unsafe.Add(b, uint32(P+l+9))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(b, uint32(an)))
	m.StepsLeft = a - 1
	Fn4984(m, cY)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(an))) = at
	j = as + l
e:
	m.G0 = e + 48
	c3 = *(*int32)(unsafe.Add(b, _consts[10]))
	if c3 == 0 {
		goto aT
	}
aU:
	if j == 0 {
		goto aV
	}
	Q = j + 15
	m.StepsLeft = a - 1
	w = Fn5032(m, Q)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bN = 14
	bO = j + bN
	if uint32(j) <= 4294967280 {
		goto aW
	}
	R = bO
aX:
	if R != 0 {
		goto aY
	}
aZ:
	c9 = 0
	*(*uint8)(unsafe.Add(b, uint32(R+w))) = uint8(c9)
	au = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	av = Fn24557(m, w, Q)
	b = m.M
	a = m.StepsLeft
	if av == Q {
		goto a0
	}
	m.StepsLeft = a - 1
	db = Fn24552(m, w+av, au, Q-av)
	b = m.M
	a = m.StepsLeft
a1:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = bO
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = w
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bP = au
a2:
	m.StepsLeft = a - 1
	Fn4984(m, bP)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = 0
	*(*uint8)(unsafe.Add(b, _consts[11])) = uint8(de)
	goto b
aF:
	by = 1
	i = i - by
	L = L + by
	goto aE
aO:
	bM = 1
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = bM
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = -4294967295
	m.StepsLeft = a - 1
	Fn4519(m, bM, 8982894, e+32)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = as
	bL = 1
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = bL
	m.StepsLeft = a - 1
	Fn4519(m, bL, 8982894, e+16)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 9
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = i
	bK = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = bK
	m.StepsLeft = a - 1
	Fn4519(m, bK, 8982894, e)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	N = bz
	goto aH
aI:
	bI = bA
	bJ = 0
	goto aL
aP:
	base.MemoryCopy(m, at, v, i)
	goto aQ
aR:
	base.MemoryCopy(m, P+9, N, l)
	goto aS
aT:
	c4 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	c5 = Fn5041(m, c4)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[10])) = c5
	goto aU
aV:
	c7 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bP = c7
	goto a2
aW:
	R = bN
	goto aX
aY:
	base.MemoryCopy(m, w, int32(9033697), R)
	goto aZ
a0:
	m.StepsLeft = a - 1
	da = Fn24553(m, au)
	b = m.M
	a = m.StepsLeft
	goto a1
a3:
	S = bT
	T = aw
	goto i
ap:
	S = x
	T = y
	goto i
v:
	bS = 1
	bT = x + bS
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if bU != 0 {
		ax = ax + bS
		x = bT
		y = bU
		goto ao
	}
	goto a3
aq:
	m.StepsLeft = a - 1
	f = Fn5009(m)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 98784247808
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	dl = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+39)) = uint8(dl)
	dV = *(*int64)(unsafe.Add(b, _consts[12]))
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = dV
	dW = *(*int64)(unsafe.Add(b, _consts[13]))
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = dW
	dX = *(*int64)(unsafe.Add(b, _consts[14]))
	*(*int64)(unsafe.Add(b, uint32(f)+31)) = dX
	m.StepsLeft = a - 1
	Fn337(m, f, 8973670)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if dn&64 != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(b, uint32(f)))
	bV = do - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4984(m, f)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
a4:
	U = bZ
	V = az
	goto j
as:
	U = z
	V = A
	goto j
w:
	bY = 1
	bZ = z + bY
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if b0 != 0 {
		aA = aA + bY
		z = bZ
		A = b0
		goto ar
	}
	goto a4
at:
	b1 = *(*int32)(unsafe.Add(b, _consts[15]))
	if base.B2i32(b1 == 201)|base.B2i32(4294967195 < uint32(b1-400)) != 0 {
		goto b
	}
	if o != 0 {
		goto a5
	}
	dw = *(*int32)(unsafe.Add(b, _consts[16]))
	if dw < 1001 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, _consts[17]))
	if B == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	b2 = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if base.B2i32(aC == 0)|base.B2i32(aC != b2) != 0 {
		aG = aC
		aH = b2
		goto y
	}
	aD = B + 1
	aE = 8899176
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if W == 0 {
		aG = W
		aH = aF
		goto y
	}
	b3 = 1
	if W == aF {
		aD = aD + b3
		aE = aE + b3
		goto a6
	}
	aG = W
	aH = aF
y:
	if aG-aH == 0 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	b4 = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(aI == 0)|base.B2i32(aI != b4) != 0 {
		aM = aI
		aN = b4
		goto z
	}
	aJ = B + 1
	aK = 8835031
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if X == 0 {
		aM = X
		aN = aL
		goto z
	}
	b5 = 1
	if X == aL {
		aJ = aJ + b5
		aK = aK + b5
		goto a7
	}
	aM = X
	aN = aL
z:
	if aM-aN == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1383(m, 303)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
a5:
	m.StepsLeft = a - 1
	Fn1383(m, o)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn1383(m, 302)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
a8:
	Y = b9
	Z = aO
	goto k
av:
	Y = C
	Z = D
	goto k
x:
	b8 = 1
	b9 = C + b8
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if ca != 0 {
		aP = aP + b8
		C = b9
		D = ca
		goto au
	}
	goto a8
aw:
	m.StepsLeft = a - 1
	Fn1383(m, o)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto ax
m:
	ce = *(*int32)(unsafe.Add(b, _consts[5]))
	if ce != 0 {
		goto a9
	}
ba:
	if l0 == 3 {
		goto bb
	}
	cf = 0
bc:
	m.StepsLeft = a - 1
	Fn1385(m, c, h, cf)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto d
H:
	cd = cc
	goto I
a9:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	m.StepsLeft = a - 1
	dQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, d+24, l0, 57531536)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto ba
bb:
	cf = a1
	goto bc
}
func Fn1600(m *base.Module, l0 int32, l1 int32) {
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
	cA = Fn4558(m)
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
	jL = Fn4603(m, gX, 0, i+8)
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
	Fn698(m, 1, 8483857, 0)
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
	hl = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hl
	m.StepsLeft = b - 1
	hm = Fn4603(m, cA, 0, i+8)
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
	Fn4567(m, hQ)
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
	hT = *(*int32)(unsafe.Add(a, _consts[21]))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4<<2)+uint32(_consts[22])))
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
	hO = Fn4605(m, hN, aK)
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC<<2)+uint32(_consts[22])))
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
	Fn4565(m, c)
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
	aQ = Fn5035(m, aj, 1, 24)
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
	h3 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn4565(m, c)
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
	aV = Fn5035(m, as, 1, 24)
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
	iB = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ga = Fn5020(m)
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
	i5 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn4984(m, d4)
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
	jv = *(*int32)(unsafe.Add(a, _consts[21]))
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB<<2)+uint32(_consts[22])))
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
	jF = Fn4605(m, jE, aW)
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
	i6 = Fn5033(m, ca, gc<<2)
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
	a7 = Fn5035(m, aI, 1, 24)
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
	jA = *(*int32)(unsafe.Add(a, _consts[20]))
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
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bL, c, av, bM, bN, bO, bP, bQ, bR, i, aw, T, ax, ay, bS int32
	var bT, bU, az, aA, U, aB, aC, aD, bV, bW, d, V, aE, bX, aF, bY int32
	var e, F, aG, aH, bZ, b0, b1, b2, ae, b3, b4, aI, aJ, b5, af, b6 int32
	var b7, aK, b8, b9, ca, aL, cb, cc, cd, aM, ce, cf, cg, aN, ch, ci int32
	var cj, aO, ck, s, aP, G, cl, cm, cn, aQ, y, ag, H, j, k, co int32
	var cp, I, aR, cq, l, aS, cr, aT, cs, aU, aV, aW, aX, ct, aY, aZ int32
	var J, K, L, ah, cu, cv, cw, cx, a0, W, ai, t, f, g, cy, cz int32
	var cA, a1, z, a2, a3, cB, u, cC, v, cD, cE, a4, a5, cF, a6, a7 int32
	var a8, a9, cG, ba, bb, cH, A, N, O, cI, cJ, cK, cL, bc, bd, be int32
	var bf, cM, n, o, P, X, Y, aj, p, w, cN, Q, cO, cP, bg, cQ int32
	var bh, cR, bi, bj, cS, bk, bl, x, cT, Z, cU, cV, bm, cW, B, ak int32
	var aa, al, bn, am, cX, an, cY, cZ, bo, c0, ab, bp, bq, br, ao, ap int32
	var c1, c2, c3, bs, c4, bt, bu, bv, c5, R, ac, c6, c7, bw, c8, aq int32
	var bx, ar, ad, c9, da, db, by, dc, bz, bA, bB, dd, h, q, de, df int32
	var dg, S, dh, di, C, dj, bC, bD, bE, bF, dk, dl, as, at, dm, bG int32
	var dn, do, au, bH, dp, dq, D, E, bI, dr, ds, dt, du, bJ, dv, bK int32
	var dw, dx int32
	_, _, _, _ = cI, cY, c2, da
	r = 0
	bL = m.G0
	c = bL - 320
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if av == r {
		goto r
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bO&64 == 0 {
		goto s
	}
t:
	if av == 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	aP = 4
	m.StepsLeft = b - 1
	G = Fn5040(m, int32(uint32(s+aP)>>2), aP)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(256))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aQ = r
	y = r
	ag = cm
	H = cn
	j = 131072
	k = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto w
	}
	if y == 0 {
		goto x
	}
	ah = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	Fn4557(m, c+276, cu, ah, ah)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a0 = ah
	W = 0
	ai = cw
	t = cx
	f = j
	g = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto z
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cy&4 != 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = cA
	z = cz
	a2 = W
	a3 = t + 24
B:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if cB == 0 {
		n = f
		o = g
		goto d
	}
	if z == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(s) < uint32(cH) {
		n = f
		o = g
		goto d
	}
	A = z
	N = f
	O = g
D:
	m.StepsLeft = b - 1
	cI = Fn4589(m, c+276, A, t)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if z != 0 {
		n = N
		o = O
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cK&64 != 0 {
		n = N
		o = O
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = cL - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		n = N
		o = O
		goto d
	}
	bd = A
	be = N
	bf = O
E:
	m.StepsLeft = b - 1
	Fn4984(m, bd)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	n = be
	o = bf
d:
	a0 = z
	W = a2
	ai = ai - 1
	t = a3
	f = n
	g = o
	goto y
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bM&64 == 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bN + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 1
	goto t
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bJ&64 != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = dv - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bK
	if bK == 0 {
		goto F
	}
	if bJ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, l2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = bR
	aw = bQ + 1
	T = r
	ax = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = aw - 1
	if ay == 0 {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bS&4 != 0 {
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = bU
	aA = T
	U = bT
	aB = i + 24
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC == 0 {
		i = aB
		aw = ay
		T = aA
		ax = U
		goto G
	}
	if U != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aD = Fn4719(m, az)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	d = aD
	V = aD
	aE = bW
K:
	if aE&255 == 6 {
		goto L
	}
	m.StepsLeft = b - 1
	aF = Fn4725(m, i)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = aF
	F = aF
M:
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	switch aG {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aJ = 16
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	af = Fn1654(m, l1, V+aJ, aG, F+aJ, b5, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if af == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	b7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if b7&64 != 0 {
		goto P
	}
	aK = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
g:
	if d == 0 {
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b9&64 != 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = ca - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
h:
	if e == 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cc&64 != 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = cd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
H:
	az = T
	aA = T + 1
	U = ax
	aB = i + 16
	goto I
J:
	d = 0
	V = U
	aE = aC
	goto K
a:
	m.StepsLeft = b
	return
L:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	F = bX
	goto M
k:
	if d == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cf&64 != 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cg - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
i:
	if e == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci&64 != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = cj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto g
O:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(V)+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	ae = Fn1653(m, l1, b1, F+16, b2, 1, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if b4&64 != 0 {
		goto S
	}
	aI = 262
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	goto g
N:
	aH = 0
	m.StepsLeft = b - 1
	Fn24279(m, aH, 2, 8649678, aH)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b0&64 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto g
S:
	aI = 6
	goto T
P:
	aK = 6
	goto Q
w:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if co&4 != 0 {
		goto U
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = cp
	aR = H + 24
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cq == 0 {
		J = y
		K = j
		L = k
		goto f
	}
	if I == 0 {
		goto W
	}
	l = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if l == 0 {
		goto X
	}
	if uint32(s) < uint32(l) {
		J = y
		K = j
		L = k
		goto f
	}
	aT = G + l&-4
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 1
	aV = 3
	*(*int32)(unsafe.Add(a, uint32(aT))) = int32(int64(cs) | int64(aU<<(uint(l&aV)%32)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	aX = c + aW&252
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = int32(int64(ct) | int64(aU<<(uint(aW&aV)%32)))
	if uint32(l) < uint32(j) {
		goto Y
	}
	aY = j
Z:
	if uint32(k) < uint32(l) {
		goto aa
	}
	aZ = k
ab:
	J = y
	K = aY
	L = aZ
f:
	aQ = I
	y = J
	ag = ag - 1
	H = aR
	j = K
	k = L
	goto v
U:
	I = aQ
	aR = H + 16
	goto V
W:
	J = 1
	K = j
	L = k
	goto f
X:
	aS = 0
	m.StepsLeft = b - 1
	Fn24279(m, aS, 2, 8649678, aS)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	J = y
	K = j
	L = k
	goto f
Y:
	aY = l
	goto Z
aa:
	aZ = l
	goto ab
l:
	if uint32(X) <= uint32(Y) {
		goto ac
	}
	bI = c + 276
	if P == bI {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn4984(m, G)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dt&64 != 0 {
		goto af
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
x:
	P = l2
	X = j
	Y = k
	goto l
z:
	P = c + 276
	X = f
	Y = g
	goto l
A:
	a1 = W
	z = a0
	a2 = W + 1
	a3 = t + 16
	goto B
C:
	m.StepsLeft = b - 1
	u = Fn4719(m, a1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(s) < uint32(v) {
		goto ag
	}
	a5 = G + v&-4
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = 1
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(cF) | int64(a6<<(uint(v&a7)%32)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	a9 = c + a8&252
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(cG) | int64(a6<<(uint(a8&a7)%32)))
	if uint32(v) < uint32(f) {
		goto ah
	}
	ba = f
ai:
	if uint32(g) < uint32(v) {
		goto aj
	}
	bb = g
ak:
	A = u
	N = ba
	O = bb
	goto D
ag:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cD&64 != 0 {
		n = f
		o = g
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 == 0 {
		bd = u
		be = f
		bf = g
		goto E
	}
	n = f
	o = g
	goto d
ah:
	ba = v
	goto ai
aj:
	bb = v
	goto ak
ac:
	aj = l1 + 16
	p = 0
	w = r
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(s-X) {
		goto am
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aq != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dn&64 != 0 {
		au = 6
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = do + 1
	au = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	bH = c + 276
	if P != bH {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4616(m, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4984(m, G)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
e:
	p = D + 1
	w = E
	goto al
am:
	cN = *(*int32)(unsafe.Add(a, _consts[21]))
	if cN != 0 {
		goto ao
	}
	bi = p + aj
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cS = *(*int32)(unsafe.Add(a, uint32(c+bj&252)))
	if int32(uint32(cS)>>(uint(bj&3)%32))&1 == 0 {
		D = p
		E = w
		goto e
	}
	bk = s - p
	if uint32(Y) < uint32(bk) {
		goto ap
	}
	bl = bk
aq:
	x = bl
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(X) {
		D = p
		E = w
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+x&-4)))
	if int32(uint32(cT)>>(uint(x&3)%32))&1 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Z = Fn4554(m, P, bi, x)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto n
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if cU == 6 {
		goto as
	}
	m.StepsLeft = b - 1
	bm = Fn4725(m, Z)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	B = bm
	ak = bm
at:
	aa = p - w
	al = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if al != 0 {
		goto au
	}
	an = aa
av:
	m.StepsLeft = b - 1
	cY = Fn5065(m, c+264, an, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+264))
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = an
	bp = c0
	bq = bo
aw:
	if aa != 0 {
		goto ax
	}
ay:
	br = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ab
	ao = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ap = ao + ab
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(c1) <= uint32(ap) {
		goto az
	}
	bt = ab
	bu = br
aA:
	if ao != 0 {
		goto aB
	}
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = ap
	R = p + x
	ac = R - 1
	if B == 0 {
		D = ac
		E = R
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if c6&64 != 0 {
		D = ac
		E = R
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		D = ac
		E = R
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, B)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	D = ac
	E = R
	goto e
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if Q != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	bh = c + 276
	if P != bh {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4616(m, bh)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto j
aD:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if cO&64 != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = cP - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4984(m, Q)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	goto aE
ap:
	bl = Y
	goto aq
n:
	x = x - 1
	goto ar
as:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = 0
	ak = cV
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bn + aa
	cX = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(am) < uint32(cX) {
		ab = am
		bp = bn
		bq = al
		goto aw
	}
	an = am
	goto av
ax:
	base.MemoryCopy(m, bp+bq+16, aj+w, aa)
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn5065(m, c+264, ap, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+264))
	c4 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = c4
	bu = bs
	goto aA
aB:
	bv = 16
	base.MemoryCopy(m, bt+bu+bv, ak+bv, ao)
	goto aC
an:
	bx = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = s - w
	ad = bx + ar
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(c9) <= uint32(ad) {
		goto aF
	}
	bz = aq
	bA = bx
aG:
	if ar != 0 {
		goto aH
	}
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+ad)+16)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(c)+264))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(de) <= uint32(q) {
		goto aJ
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if df&64 != 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	S = Fn5037(m, h, 1, q, 24)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	di = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = di & -513
	as = S
q:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = q
	at = as
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if dm&64 != 0 {
		goto aL
	}
	bG = 262
aM:
	au = bG
	goto m
aF:
	m.StepsLeft = b - 1
	da = Fn5065(m, c+264, ad, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = by
	bA = dc
	goto aG
aH:
	base.MemoryCopy(m, bz+bA+16, aj+w, ar)
	goto aI
aJ:
	at = h
	goto aK
p:
	m.StepsLeft = b - 1
	C = Fn5032(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) < uint32(bC) {
		goto aN
	}
	bD = bC
aO:
	bE = bD + 1
	if bE != 0 {
		goto aP
	}
aQ:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dk&64 != 0 {
		as = C
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dl - 1
	as = C
	goto q
aN:
	bD = q
	goto aO
aP:
	bF = 16
	base.MemoryCopy(m, C+bF, h+bF, bE)
	goto aQ
aL:
	bG = 6
	goto aM
ad:
	m.StepsLeft = b - 1
	Fn4616(m, bI)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
F:
	m.StepsLeft = b - 1
	Fn4699(m, l2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	db = Fn5065(m, l1, ac, 0)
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
	do = Fn5065(m, l1, ai, 0)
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
	dJ = Fn5065(m, l1, au, 0)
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
	aB = *(*int32)(unsafe.Add(a, _consts[23]))
	bT = *(*int32)(unsafe.Add(a, _consts[24]))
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
	b6 = Fn4821(m, d, e+-32, e+-36, e+-40)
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
	b2 = Fn4447(m, b1, d, aK)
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
	h = Fn4498(m, e+-32, 0, 8801491, e+-48)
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
	cC = Fn4551(m, aY, h, 8903830, 3)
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
	Fn4984(m, cE)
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
	Fn2905(m, K, l1, a2, a2, I, L, o, l7)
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
	Fn4984(m, I)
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
	Fn24279(m, aR, 8192, 8998915, aR)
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
	cm = Fn4551(m, i+16, cl, 8903830, 3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aU = cm
ar:
	m.StepsLeft = b - 1
	Fn4984(m, i)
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
	cj = Fn4552(m, p, ch, i+16, ci, 8903827, 6)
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
	l = Fn5032(m, F&-8+24)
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
	ct = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cy = Fn4552(m, p, cw, cx, h, 8903827, 6)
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
	cA = Fn4552(m, l2, l3, aY, h, 8903830, 3)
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
	cR = Fn5065(m, l1, P, 0)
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
	cW = Fn5065(m, l1, S, 0)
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
	c2 = Fn5065(m, l1, V, 0)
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
	dg = Fn5065(m, l1, af, 0)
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
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+18)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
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
	Fn4527(m, 8651415, c)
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
	dQ = Fn5065(m, l1, ay, 0)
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
	n = Fn4720(m, d0)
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
	Fn4984(m, n)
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
	dz = Fn5065(m, l1, ar, 0)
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
	Fn24566(m, n)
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
func Fn5219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cZ = *(*int32)(unsafe.Add(a, _consts[29]))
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
	a7 = Fn5201(m, l, l0)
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
	a9 = Fn5076(m, l0)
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
	Fn5202(m, j)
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
	Fn5202(m, cU)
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
	e2 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[30]))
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
	a6 = Fn5076(m, l0)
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
	bb = 8975481
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ay = Fn24553(m, bb)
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
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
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
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[31]))))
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
	dr = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ak = Fn5201(m, d, l1)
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
	dA = *(*int32)(unsafe.Add(a, _consts[29]))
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
	b8 = Fn5215(m, e)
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
	Fn5202(m, e)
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
	r = Fn5210(m, bn, ae)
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
	bo = Fn24553(m, l1)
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
	bs = Fn24553(m, r)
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
	df = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bi = Fn5076(m, l1)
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
	aB = Fn5075(m, l0, J-l0)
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
	bE = Fn5090(m, aI, J)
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
	Fn5202(m, d)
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
	bI = Fn5215(m, e)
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
	bL = Fn5215(m, d)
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
	dx = *(*int32)(unsafe.Add(a, _consts[30]))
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
	cS = Fn5215(m, c)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dH = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dL = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dQ = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dJ = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dN = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dY = *(*int32)(unsafe.Add(a, _consts[32]))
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
	d0 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dS = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dU = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dW = *(*int32)(unsafe.Add(a, _consts[32]))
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
	d7 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	d9 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	d5 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ec = *(*int32)(unsafe.Add(a, _consts[32]))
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
	eW = *(*int32)(unsafe.Add(a, _consts[32]))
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
	eT = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ej = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ee = *(*int32)(unsafe.Add(a, _consts[32]))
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
	et = *(*int32)(unsafe.Add(a, _consts[29]))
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
	eg = *(*int32)(unsafe.Add(a, _consts[32]))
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
	el = *(*int32)(unsafe.Add(a, _consts[32]))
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
		er = Fn24553(m, al)
		a = m.M
		b = m.StepsLeft
		aL = er + 2
		goto bx
	}
	ep = *(*int32)(unsafe.Add(a, _consts[32]))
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
	es = Fn24553(m, ct)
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
	Fn5202(m, aZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bj = Fn6678(m, n, c+32, c+44, n, n, c+20, l2, -1, n, n, l7)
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
	aj = Fn6678(m, c+28, ag, ag, c+26, c+27, c+20, l2, ah, ai, l6, l7)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 233, aV, aV)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn6627(m, x)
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
	Fn11761(m, dd, 9076928, 0)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8664053)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 127, ac, ac)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8664053)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 126, ad, ad)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
y:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8664053)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524554, ae, ae)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8664053)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524554, av, av)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, ak, 8664053)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 156, al, al)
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
	bF = Fn6680(m, c, c+20, bD, bE, ap)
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
	bH = Fn6662(m, c, I+1)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, an, 8664053)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 195, ao, ao)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aq = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, aq, 8664053)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524295, ar, ar)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, aD, 8747301)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, w, aE, aE)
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
	bT = Fn6678(m, c+44, i, i, c+43, i, c+36, p, -1, i, i, i)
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
	S = Fn6602(m, 57157460)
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
	Fn6627(m, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto h
O:
	m.StepsLeft = b - 1
	Fn6668(m, s, f, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto P
V:
	m.StepsLeft = b - 1
	c6 = Fn6562(m, d, c+44, e)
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
	a0 = Fn6434(m, 3)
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
	Fn6433(m, g, a4, C)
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
	cP = Fn6429(m, B, j, e)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aX = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524301, aX, aX)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6432(m, B)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 215, aT, aT)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 214, aS, aS)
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
	aN = Fn6635(m, t, t, cf, e)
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
	U = Fn6434(m, 2)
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
	ci = Fn6429(m, h, 0, aN)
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
	cr = Fn6635(m, cp, y+12, cq, e)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 144, aL, aL)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aD:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 106, aM, aM)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8857454)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524301, aP, aP)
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
	Fn6432(m, h)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 232, aU, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = b - 1
	W = Fn6434(m, f)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8635054)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aW = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524301, aW, aW)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
au:
	m.StepsLeft = b - 1
	Fn6433(m, B, j, e)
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
	Fn6432(m, ab)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto l
n:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8880397)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, aa, a6, a6)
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
	D = Fn11757(m, C, 9076928, 0)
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
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, dv, u, dw, dx, dy, dz, bw, bx, dA, dB, by, bz, dC, dD, dE int32
	var R, dF, dG, bA, dH, v, dI, dJ, dK, dL, dM, bB, ag, ah, ai, dN int32
	var bC, dO, aj, S, bD, bE, bF, ak, bG, bH, al, am, bI, bJ, an, ao int32
	var bK, ap, aq, bL, ar, as, bM, bN, bO, bP, bQ, bR, bS, bT, dP, at int32
	var bU, bV, au, bW, av, aw, bX, ax, ay, bY, az, aA, bZ, b0, aB, dQ int32
	var dR, aC, dS, b1, aD, b2, b3, dT, dU, b4, dV, b5, aE, b6, x, aF int32
	var aG, r, aH, aI, aJ, G, T, U, e, dW, f, dX, c, dY, d, dZ int32
	var V, D, b7, y, H, aK, b8, d0, d1, E, aL, aM, aN, d2, b9, d3 int32
	var aO, W, ca, cb, cc, aP, cd, ce, aQ, aR, cf, cg, aS, aT, ch, aU int32
	var aV, ci, aW, aX, cj, ck, cl, cm, cn, co, cp, cq, d4, aY, cr, cs int32
	var aZ, ct, a0, a1, cu, a2, a3, cv, a4, a5, cw, cx, z, cy, A, cz int32
	var d5, cA, cB, cC, d6, cD, cE, cF, a6, cG, B, a7, d7, cH, d8, cI int32
	var d9, cJ, ea, eb, cK, ec, X, cL, w, ed, Y, ee, cM, cN, ef, eg int32
	var eh, cO, ei, ej, I, cP, a8, ek, a9, J, Z, ba, bb, bc, bd, cQ int32
	var el, em, cR, en, eo, cS, cT, cU, cV, be, ep, eq, aa, er, es, et int32
	var cW, eu, ev, bf, cX, cY, cZ, ew, K, ab, ac, c0, h, ex, c1, c2 int32
	var bg, bh, c3, bi, bj, c4, ey, bk, ez, c5, c6, c7, eA, eB, c8, eC int32
	var C, q, eD, ad, bl, bm, c9, eE, eF, eG, eH, eI, da, eJ, eK, eL int32
	var bn, bo, db, eM, eN, eO, eP, dc, eQ, dd, eR, eS, de, bp, L, ae int32
	var eT, eU, F, N, df, O, eV, eW, af, eX, eY, bq, eZ, dg, dh, e0 int32
	var e1, di, e2, dj, e3, e4, dk, e5, e6, dl, e7, dm, e8, e9, P, Q int32
	var dn, br, bs, fa, fb, fc, fd, s, t, do, i, k, l, j, n, o int32
	var p, fe, ff, fg, dp, dq, bt, fh, dr, fi, ds, dt, bu, fj, du, fk int32
	var fl, bv int32
	_ = d0
	g = 0
	dv = m.G0
	u = dv - 16
	m.G0 = u
	dw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	dx = *(*int32)(unsafe.Add(b, uint32(dw)+4))
	if dx == g {
		goto d
	}
	dy = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(b, uint32(dy)+4))
	if dz == 0 {
		goto d
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l3|base.B2i32(l2 == bw)|base.B2i32(bx == l2) == bw {
		goto s
	}
	if l2 != 0 {
		goto d
	}
	by = 1
	if l3 != by {
		goto d
	}
	bz = *(*int32)(unsafe.Add(b, uint32(l5)))
	if bx == bz {
		b6 = by
		goto k
	}
	dC = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	dD = Fn6918(m, l0, l1, bz, dC, l6)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bv = dD
l:
	m.G0 = u + 16
	m.StepsLeft = a
	return bv
b:
	m.StepsLeft = a - 1
	Fn8066(m, l)
	b = m.M
	a = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, o, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, p, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if j != 0 {
		goto t
	}
u:
	if i != 0 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	Fn11761(m, n, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	bv = k
	goto l
f:
	T = G + l3
	U = T << 2
	m.StepsLeft = a - 1
	e = Fn11757(m, U, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn11757(m, U, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11757(m, U+4, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn11757(m, U, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	V = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = V
	if base.B2i32(d == V)|(base.B2i32(e == V)|base.B2i32(f == V)) != 0 {
		s = g
		t = c
		goto c
	}
	D = l3 + aH
	if D == 0 {
		goto y
	}
	b7 = 0
	y = b7
	H = g
	aK = b7
	b8 = g
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d0 = base.B2i32(uint32(l3) <= uint32(H))
	if uint32(l3) <= uint32(H) {
		goto A
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(l5+y)))
	E = d1
B:
	aL = 0
	aM = *(*int32)(unsafe.Add(b, uint32(E)+4))
	aN = aM - 1
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(E)+16)))
	if d2&4 != 0 {
		goto C
	}
	if aM == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(E)))
	aY = *(*int32)(unsafe.Add(b, uint32(d4+aN<<2)))
	cr = 0
	cs = 16
	aZ = int32(uint32(aY) >> (uint(cs) % 32))
	if aZ != 0 {
		goto E
	}
	ct = cr
F:
	if aZ != 0 {
		goto G
	}
	a0 = aY
H:
	a1 = int32(uint32(a0) >> 8)
	if a1 != 0 {
		goto I
	}
	cu = 0
J:
	if a1 != 0 {
		goto K
	}
	a2 = a0
L:
	a3 = int32(uint32(a2) >> 4)
	if a3 != 0 {
		goto M
	}
	cv = 0
N:
	if a3 != 0 {
		goto O
	}
	a4 = a2
P:
	a5 = int32(uint32(a4) >> 2)
	if a5 != 0 {
		goto Q
	}
	cw = 0
R:
	if a5 != 0 {
		goto S
	}
	cx = a4
T:
	z = aN<<5 | base.B2i32(aY != cr) | ct | cu | cv | cw + base.B2i32(1 < uint32(cx))
m:
	if 1999 < uint32(z) {
		A = 6
		goto e
	}
	if 799 < uint32(z) {
		A = 5
		goto e
	}
	if 299 < uint32(z) {
		A = 4
		goto e
	}
	if 69 < uint32(z) {
		A = 3
		goto e
	}
	if 19 < uint32(z) {
		goto U
	}
	cy = 1
V:
	A = cy
e:
	*(*int32)(unsafe.Add(b, uint32(y+e))) = A
	cz = y + c
	*(*int32)(unsafe.Add(b, uint32(cz+4))) = 0
	if uint32(l3) <= uint32(H) {
		goto W
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(l5+y)))
	cA = d5
X:
	cB = y + f
	m.StepsLeft = a - 1
	cC = Fn6914(m, cA, A, cB)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(cz))) = cC
	if cC == 0 {
		goto n
	}
	cD = 1
	cE = int32(int64(cD<<(uint(A-cD)%32)) + int64(b8))
	cF = *(*int32)(unsafe.Add(b, uint32(cB)))
	if uint32(aK) < uint32(cF) {
		goto Y
	}
	a6 = aK
Z:
	cG = H + 1
	if D != cG {
		y = y + 4
		H = cG
		aK = a6
		b8 = cE
		goto z
	}
	B = a6
	a7 = cE
aa:
	if G == 0 {
		K = T
		ab = B
		goto g
	}
	if x == 0 {
		goto ab
	}
	cJ = 0
	*(*int32)(unsafe.Add(b, uint32(u)+12)) = cJ
	if aG == cJ {
		goto ac
	}
	X = l3 << 2
	cL = *(*int32)(unsafe.Add(b, uint32(x)+12))
	*(*int32)(unsafe.Add(b, uint32(e+X))) = cL
	m.StepsLeft = a - 1
	w = Fn6914(m, l2, cL, u+12)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if uint32(Y) <= uint32(B) {
		goto ad
	}
	if uint32(Y) < uint32(G*r) {
		goto ae
	}
	I = T
af:
	if uint32(l3) < uint32(I) {
		goto ag
	}
	cZ = B
ah:
	m.StepsLeft = a - 1
	Fn11761(m, w, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	K = I
	ab = cZ
g:
	ac = 0
	c0 = a7 << 2
	m.StepsLeft = a - 1
	h = Fn11757(m, c0+4, 9076928, ac)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if h == 0 {
		s = ac
		t = c
		goto c
	}
	c1 = 0
	c2 = h + c0
	*(*int32)(unsafe.Add(b, uint32(c2))) = c1
	if D != 0 {
		goto ai
	}
	c7 = h
aj:
	if c2 != c7 {
		goto ak
	}
	C = 0
	m.StepsLeft = a - 1
	q = Fn8069(m, l0)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if q == 0 {
		goto al
	}
	if D != 0 {
		goto am
	}
an:
	eQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	dd = *(*int32)(unsafe.Add(b, uint32(eQ)+112))
	if dd == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	m.StepsLeft = a - 1
	eR = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a7, h, l6)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	de = ab - 1
	if 0 <= de {
		goto ao
	}
ap:
	m.StepsLeft = a - 1
	fa = Fn8083(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 0 {
		goto h
	}
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
k:
	x = g
	aF = g
	aG = b6
	r = g
	aH = g
	aI = g
	aJ = g
	G = 0
	goto f
d:
	if l2 == 0 {
		goto aq
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if R == 0 {
		goto ar
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if v == 0 {
		goto i
	}
	dI = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if dI == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(b, uint32(dJ)))
	m.StepsLeft = a - 1
	dL = Fn8082(m, l0, R, dK, l6)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(b, uint32(v)+4))
	ag = 0
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	ai = ah - 1
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if dN&4 != 0 {
		goto as
	}
	if ah == 0 {
		goto at
	}
	dP = *(*int32)(unsafe.Add(b, uint32(l2)))
	at = *(*int32)(unsafe.Add(b, uint32(dP+ai<<2)))
	bU = 0
	bV = 16
	au = int32(uint32(at) >> (uint(bV) % 32))
	if au != 0 {
		goto au
	}
	bW = bU
av:
	if au != 0 {
		goto aw
	}
	av = at
ax:
	aw = int32(uint32(av) >> 8)
	if aw != 0 {
		goto ay
	}
	bX = 0
az:
	if aw != 0 {
		goto aA
	}
	ax = av
aB:
	ay = int32(uint32(ax) >> 4)
	if ay != 0 {
		goto aC
	}
	bY = 0
aD:
	if ay != 0 {
		goto aE
	}
	az = ax
aF:
	aA = int32(uint32(az) >> 2)
	if aA != 0 {
		goto aG
	}
	bZ = 0
aH:
	if aA != 0 {
		goto aI
	}
	b0 = az
aJ:
	aB = ai<<5 | base.B2i32(at != bU) | bW | bX | bY | bZ + base.B2i32(1 < uint32(b0))
o:
	dQ = base.I32_div_u_s(aB, bB)
	dR = *(*int32)(unsafe.Add(b, uint32(v)+20))
	aC = *(*int32)(unsafe.Add(b, uint32(v)+8))
	dS = *(*int32)(unsafe.Add(b, uint32(v)+12))
	b1 = dS - 1
	if dR == aC<<(uint(b1)%32) {
		goto aK
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, b4, b4)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aL:
	i = 0
	k = g
	l = g
	j = g
	n = g
	o = g
	p = g
	goto b
s:
	m.StepsLeft = a - 1
	dA = Fn6918(m, l0, l1, l2, 0, l6)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB == 0 {
		bv = dA
		goto l
	}
a:
	m.StepsLeft = a
	return 0
aq:
	b6 = 1
	goto k
ar:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bA = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 113, bA, bA)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aL
i:
	b5 = 0
	aE = 1
	x = b5
	aF = aE
	aG = b5
	r = g
	aH = aE
	aI = g
	aJ = R
	G = aE
	goto f
as:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 0 < bC {
		goto aM
	}
	bS = ag
aN:
	if ah != 0 {
		goto aO
	}
	bT = 0
aP:
	aB = bT
	goto o
aM:
	dO = *(*int32)(unsafe.Add(b, uint32(l2)))
	aj = dO
	S = ai
	bD = ag
	bE = bC
	bF = ag
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S != 0 {
		goto aR
	}
	ak = -1
aS:
	bG = 0
	bH = 16
	al = *(*int32)(unsafe.Add(b, uint32(aj)))
	am = int32(uint32(al) >> (uint(bH) % 32))
	if am != 0 {
		goto aT
	}
	bI = bG
aU:
	bJ = 0
	if am != 0 {
		goto aV
	}
	an = al
aW:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto aX
	}
	bK = bJ
aY:
	if ao != 0 {
		goto aZ
	}
	ap = an
a0:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto a1
	}
	bL = 0
a2:
	if aq != 0 {
		goto a3
	}
	ar = ap
a4:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto a5
	}
	bM = 0
a6:
	if as != 0 {
		goto a7
	}
	bN = ar
a8:
	if S != 0 {
		goto a9
	}
	bO = bI | base.B2i32(al != bJ) | bK | bL | bM + base.B2i32(1 < uint32(bN))
ba:
	bP = (ak^-1)&32 + bD + bO
	bQ = 1
	bR = bE - bQ
	if bR != 0 {
		aj = aj + 4
		S = S - bQ
		bD = bP
		bE = bR
		bF = ak
		goto aQ
	}
	bS = bP
	goto aN
aR:
	ak = bF
	goto aS
aT:
	bI = bH
	goto aU
aV:
	an = am
	goto aW
aX:
	bK = 8
	goto aY
aZ:
	ap = ao
	goto a0
a1:
	bL = 4
	goto a2
a3:
	ar = aq
	goto a4
a5:
	bM = 2
	goto a6
a7:
	bN = as
	goto a8
a9:
	bO = bG
	goto ba
aO:
	bT = bS
	goto aP
at:
	aB = 0
	goto o
au:
	bW = bV
	goto av
aw:
	av = au
	goto ax
ay:
	bX = 8
	goto az
aA:
	ax = aw
	goto aB
aC:
	bY = 4
	goto aD
aE:
	az = ay
	goto aF
aG:
	bZ = 2
	goto aH
aI:
	b0 = aA
	goto aJ
aK:
	aD = 1
	b2 = dQ + aD
	if uint32(b2) < uint32(aC) {
		goto bb
	}
	b3 = aC
bc:
	x = v
	aF = g
	aG = aD
	r = bB
	aH = g
	aI = aD << (uint(b1) % 32)
	aJ = R
	G = b3
	goto f
bb:
	b3 = b2
	goto bc
c:
	do = 0
	i = do
	k = do
	l = s
	j = t
	n = d
	o = e
	p = f
	goto b
x:
	s = g
	t = 0
	goto c
n:
	s = 0
	t = c
	goto c
y:
	B = 0
	a7 = g
	goto aa
A:
	E = l2
	goto B
C:
	b9 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if 0 < b9 {
		goto bd
	}
	cp = aL
be:
	if aM != 0 {
		goto bf
	}
	cq = 0
bg:
	z = cq
	goto m
bd:
	d3 = *(*int32)(unsafe.Add(b, uint32(E)))
	aO = d3
	W = aN
	ca = aL
	cb = b9
	cc = aL
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != 0 {
		goto bi
	}
	aP = -1
bj:
	cd = 0
	ce = 16
	aQ = *(*int32)(unsafe.Add(b, uint32(aO)))
	aR = int32(uint32(aQ) >> (uint(ce) % 32))
	if aR != 0 {
		goto bk
	}
	cf = cd
bl:
	cg = 0
	if aR != 0 {
		goto bm
	}
	aS = aQ
bn:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto bo
	}
	ch = cg
bp:
	if aT != 0 {
		goto bq
	}
	aU = aS
br:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto bs
	}
	ci = 0
bt:
	if aV != 0 {
		goto bu
	}
	aW = aU
bv:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto bw
	}
	cj = 0
bx:
	if aX != 0 {
		goto by
	}
	ck = aW
bz:
	if W != 0 {
		goto bA
	}
	cl = cf | base.B2i32(aQ != cg) | ch | ci | cj + base.B2i32(1 < uint32(ck))
bB:
	cm = (aP^-1)&32 + ca + cl
	cn = 1
	co = cb - cn
	if co != 0 {
		aO = aO + 4
		W = W - cn
		ca = cm
		cb = co
		cc = aP
		goto bh
	}
	cp = cm
	goto be
bi:
	aP = cc
	goto bj
bk:
	cf = ce
	goto bl
bm:
	aS = aR
	goto bn
bo:
	ch = 8
	goto bp
bq:
	aU = aT
	goto br
bs:
	ci = 4
	goto bt
bu:
	aW = aV
	goto bv
bw:
	cj = 2
	goto bx
by:
	ck = aX
	goto bz
bA:
	cl = cd
	goto bB
bf:
	cq = cp
	goto bg
D:
	z = 0
	goto m
E:
	ct = cs
	goto F
G:
	a0 = aZ
	goto H
I:
	cu = 8
	goto J
K:
	a2 = a1
	goto L
M:
	cv = 4
	goto N
O:
	a4 = a3
	goto P
Q:
	cw = 2
	goto R
S:
	cx = a5
	goto T
U:
	cy = 2
	goto V
W:
	cA = l2
	goto X
Y:
	a6 = cF
	goto Z
ab:
	if aF != 0 {
		K = T
		ab = B
		goto g
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, cH, 8617741)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cI = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, cI, cI)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	s = cH
	t = c
	goto c
ac:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cK = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, cK, cK)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
ad:
	*(*int32)(unsafe.Add(b, uint32(X+c))) = w
	*(*int32)(unsafe.Add(b, uint32(X+f))) = Y
	ee = *(*int32)(unsafe.Add(b, uint32(x)+16))
	*(*int32)(unsafe.Add(b, uint32(X+d))) = ee
	cM = l3 + 1
	*(*int32)(unsafe.Add(b, uint32(c+cM<<2))) = 0
	K = cM
	ab = B
	goto g
ae:
	cN = base.I32_div_u_s(Y+r-1, r)
	ef = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if !(uint32(ef) < uint32(cN)) {
		I = cN + l3
		goto af
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, cO, cO)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, w, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
ag:
	cP = 2
	a8 = l3 << (uint(cP) % 32)
	ek = *(*int32)(unsafe.Add(b, uint32(x)+16))
	a9 = c + a8
	J = a8 + f
	Z = ek
	ba = a8 + d
	bb = l3
	bc = w
	bd = B
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bb) < uint32(I-1) {
		goto bD
	}
	cS = *(*int32)(unsafe.Add(b, uint32(u)+12))
	*(*int32)(unsafe.Add(b, uint32(J))) = cS
	cT = cS
bE:
	cU = a9 + 4
	cV = 0
	*(*int32)(unsafe.Add(b, uint32(cU))) = cV
	m.StepsLeft = a - 1
	be = Fn11757(m, cT, 9076928, cV)
	b = m.M
	a = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a9))) = be
	if be == 0 {
		goto bF
	}
	aa = *(*int32)(unsafe.Add(b, uint32(J)))
	if aa != 0 {
		goto bG
	}
bH:
	er = *(*int32)(unsafe.Add(b, uint32(Z)))
	if er == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(b, uint32(ba))) = Z
	if uint32(bd) < uint32(aa) {
		goto bJ
	}
	bf = bd
bK:
	cX = 4
	cY = bb + 1
	if I != cY {
		a9 = cU
		J = J + cX
		Z = Z + aI<<(uint(cP)%32)
		ba = ba + cX
		bb = cY
		bc = bc + r
		bd = bf
		goto bC
	}
	cZ = bf
	goto ah
bD:
	*(*int32)(unsafe.Add(b, uint32(J))) = r
	cQ = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if !(uint32(cQ) < uint32(r)) {
		*(*int32)(unsafe.Add(b, uint32(u)+12)) = cQ - r
		cT = r
		goto bE
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cR = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, cR, cR)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, w, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
bF:
	m.StepsLeft = a - 1
	Fn11761(m, w, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
bG:
	base.MemoryCopy(m, be, bc, aa)
	goto bH
bI:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cW = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, cW, cW)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, w, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	s = 0
	t = c
	goto c
bJ:
	bf = aa
	goto bK
ai:
	bg = h
	bh = c1
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = bh << 2
	*(*int32)(unsafe.Add(b, uint32(d+c3))) = bg
	bi = bg
	bj = 1
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c4 = Fn8069(m, l0)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bi))) = c4
	if c4 == 0 {
		goto bN
	}
	bk = bi + 4
	ez = *(*int32)(unsafe.Add(b, uint32(c3+e)))
	c5 = 1
	if int32(uint32(bj)>>(uint(ez-c5)%32)) == 0 {
		bi = bk
		bj = bj + c5
		goto bM
	}
	c6 = bh + 1
	if c6 != D {
		bg = bk
		bh = c6
		goto bL
	}
	c7 = bk
	goto aj
bN:
	i = h
	k = 0
	l = ac
	j = c
	n = d
	o = e
	p = f
	goto b
ak:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c8 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786691, c8, c8)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	i = h
	k = 0
	l = ac
	j = c
	n = d
	o = e
	p = f
	goto b
al:
	i = h
	k = C
	l = 0
	j = c
	n = d
	o = e
	p = f
	goto b
am:
	ad = 0
bO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = ad << 2
	bm = *(*int32)(unsafe.Add(b, uint32(d+bl)))
	c9 = *(*int32)(unsafe.Add(b, uint32(bm)))
	if uint32(ad) < uint32(l3) {
		goto bP
	}
	m.StepsLeft = a - 1
	eH = Fn8070(m, c9, aJ)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
bQ:
	da = *(*int32)(unsafe.Add(b, uint32(bl+e)))
	if uint32(da) < 2 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(b, uint32(bm)))
	m.StepsLeft = a - 1
	eK = Fn8089(m, l0, q, eJ, l6)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		i = h
		k = C
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	bn = bm
	bo = 2
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = bn + 4
	eM = *(*int32)(unsafe.Add(b, uint32(db)))
	eN = *(*int32)(unsafe.Add(b, uint32(bn)))
	m.StepsLeft = a - 1
	eO = Fn8088(m, l0, eM, eN, q, l6)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO != 0 {
		goto bS
	}
	i = h
	k = C
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
bP:
	eE = *(*int32)(unsafe.Add(b, uint32(l4+bl)))
	m.StepsLeft = a - 1
	eF = Fn8070(m, c9, eE)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto bQ
	}
	i = h
	k = C
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
p:
	dc = ad + 1
	if dc != D {
		ad = dc
		goto bO
	}
	goto an
bS:
	if int32(uint32(bo)>>(uint(da-1)%32)) == 0 {
		bn = db
		bo = bo + 1
		goto bR
	}
	goto p
h:
	i = h
	k = 1
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
bT:
	if br == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	fc = Fn8090(m, l0, l1, l6)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 0 {
		goto h
	}
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
ao:
	bp = 0
	L = de
	ae = 1
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	eT = Fn8089(m, l0, l1, l1, l6)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto q
	}
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
bV:
	if bs == 0 {
		goto bT
	}
	goto ap
q:
	if K != 0 {
		goto bW
	}
	br = bp
	bs = ae
bX:
	if 0 < L {
		bp = br
		L = L - 1
		ae = bs
		goto bU
	}
	goto bV
bW:
	F = bp
	N = 0
	df = K
	O = ae
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = *(*int32)(unsafe.Add(b, uint32(N+f)))
	if uint32(eV) <= uint32(L) {
		P = F
		Q = O
		goto j
	}
	eW = *(*int32)(unsafe.Add(b, uint32(N+c)))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(eW+L))))
	if af == 0 {
		P = F
		Q = O
		goto j
	}
	if int32(uint32(af&128)>>7) != F {
		goto bZ
	}
	bq = F
b0:
	eZ = *(*int32)(unsafe.Add(b, uint32(N+d)))
	dg = base.I32_extend8_s(af) >> 7
	dh = *(*int32)(unsafe.Add(b, uint32(eZ+(af^dg-dg)&254<<1)))
	if O != 0 {
		goto b1
	}
	dm = 0
	m.StepsLeft = a - 1
	e8 = Fn8088(m, l0, l1, l1, dh, l6)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		i = h
		k = dm
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
	P = bq
	Q = dm
j:
	dn = df - 1
	if dn != 0 {
		F = P
		N = N + 4
		df = dn
		O = Q
		goto bY
	}
	br = P
	bs = Q
	goto bX
bZ:
	if O != 0 {
		goto b2
	}
	m.StepsLeft = a - 1
	eX = Fn8090(m, l0, l1, l6)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		i = h
		k = 0
		l = q
		j = c
		n = d
		o = e
		p = f
		goto b
	}
b2:
	bq = base.B2i32(F == 0)
	goto b0
b1:
	m.StepsLeft = a - 1
	e0 = Fn8070(m, l1, dh)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		goto b3
	}
	di = 0
	e2 = *(*int32)(unsafe.Add(b, uint32(l0)))
	dj = *(*int32)(unsafe.Add(b, uint32(e2)+208))
	if dj != 0 {
		goto b4
	}
	dk = 1
b5:
	if dk != 0 {
		P = bq
		Q = di
		goto j
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8617741)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dl = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 163, dl, dl)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	i = h
	k = di
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
b3:
	i = h
	k = 0
	l = q
	j = c
	n = d
	o = e
	p = f
	goto b
b4:
	m.StepsLeft = a - 1
	e3 = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l6)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	dk = e3
	goto b5
t:
	dp = *(*int32)(unsafe.Add(b, uint32(j)))
	if dp != 0 {
		goto b6
	}
b7:
	m.StepsLeft = a - 1
	Fn11761(m, j, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto u
b6:
	dq = dp
	bt = j + 4
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11761(m, dq, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, uint32(bt)))
	if dr != 0 {
		dq = dr
		bt = bt + 4
		goto b8
	}
	goto b7
v:
	ds = *(*int32)(unsafe.Add(b, uint32(i)))
	if ds != 0 {
		goto b9
	}
r:
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto w
b9:
	dt = ds
	bu = i + 4
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8067(m, dt)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(b, uint32(bu)))
	if du != 0 {
		dt = du
		bu = bu + 4
		goto ca
	}
	goto r
	goto r
}
func Fn10134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, eA, c, n, eB, d, I, t, bk, eC, eD, bl, J, h, bm, i int32
	var K, bn, L, bo, bp, bq, br, bs, bt, bu, bv, N, bw, bx, eE, eF int32
	var by, bz, O, bA, bB, bC, bD, P, bE, bF, eG, Q, R, S, T, j int32
	var U, bG, bH, eH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, V, bR, bS int32
	var eI, bT, eJ, eK, bU, bV, W, bW, bX, bY, bZ, X, b0, b1, eL, b2 int32
	var b3, o, Y, Z, b4, eM, u, b5, b6, b7, b8, b9, ca, cb, aa, cc int32
	var cd, eN, ce, ab, cf, cg, eO, ac, ch, v, ci, eP, cj, ck, ad, cl int32
	var cm, eQ, eR, ae, af, e, ag, k, ah, cn, ai, co, cp, cq, cr, cs int32
	var ct, cu, cv, aj, cw, cx, eS, eT, cy, cz, ak, cA, cB, cC, cD, al int32
	var cE, cF, eU, cG, am, an, ao, l, ap, aq, cH, cI, eV, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, ar, cR, cS, eW, eX, eY, cT, cU, as, cV, cW int32
	var cX, cY, at, cZ, c0, eZ, c1, c2, c3, c4, p, au, av, c5, e0, w int32
	var c6, c7, c8, c9, da, db, dc, aw, dd, de, e1, df, ax, dg, dh, e2 int32
	var ay, di, x, dj, e3, dk, dl, az, dm, dn, e4, e5, aA, do, aB, dp int32
	var e6, e7, e8, aC, dq, dr, e9, y, aD, z, aE, ds, fa, fb, dt, aF int32
	var du, dv, fc, dw, dx, fd, fe, dy, aG, dz, dA, ff, dB, dC, dD, aH int32
	var aI, aJ, dE, fg, dF, dG, A, dH, fh, dI, dJ, aK, aL, aM, dK, q int32
	var B, aN, C, dL, aO, aP, dM, dN, dO, fi, fj, D, aQ, dP, fk, fl int32
	var dQ, aR, dR, dS, fm, dT, dU, fn, fo, dV, aS, dW, dX, fp, dY, aT int32
	var aU, f, dZ, fq, g, d0, aV, d1, d2, fr, d3, fs, aW, d4, aX, d5 int32
	var ft, d6, fu, aY, d7, d8, aZ, d9, fv, ea, fw, a0, eb, a1, ec, fx int32
	var ed, fy, a2, ee, a3, ef, fz, eg, fA, a4, eh, a5, ei, fB, ej, fC int32
	var a6, ek, a7, el, fD, em, fE, a8, en, a9, eo, fF, ep, eq, ba, er int32
	var fG, es, et, E, eu, fH, ev, fI, ew, r, F, bb, G, ex, bc, bd int32
	var ey, ez, H, fJ, fK int32
	var fL, fM, fN, fO, be, bf, bg, fP, fQ, fR, fS, bh, bi, bj int64
	s = 0
	eA = m.G0
	c = eA - 576
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l5)))
	eB = *(*int32)(unsafe.Add(b, uint32(n)+32))
	d = *(*int32)(unsafe.Add(b, uint32(n)+40))
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(s)
	I = *(*int32)(unsafe.Add(b, uint32(n)+48))
	t = *(*int32)(unsafe.Add(b, uint32(n)+44))
	if eB == 1454 {
		goto e
	}
	bk = 5365
f:
	m.StepsLeft = a - 1
	eC = Fn10131(m, l3, bk, c+15, l2, d, l4, l5)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		H = s
		goto b
	}
	bl = d << 9
	J = l3 + bl
	h = c + 16
	bm = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	i = 0
	K = 10934592
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = h + i
	L = 2
	bo = l3 + i
	bp = int32(*(*uint16)(unsafe.Add(b, uint32(bo+L))))
	bq = bm + i
	br = int32(*(*uint16)(unsafe.Add(b, uint32(bq))))
	bs = int32(*(*uint16)(unsafe.Add(b, uint32(bq+L))))
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(bo))))
	bu = bp*br + bs*bt
	bv = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bu)*5039)>>24))*62207 + bu
	N = base.I32_extend16_s(bv - 3329)
	bw = 0
	if bw < N {
		goto h
	}
	bx = bw
i:
	eE = int32(uint32(N)>>15)&bv | bx
	*(*uint16)(unsafe.Add(b, uint32(bn+L))) = uint16(eE)
	eF = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	by = bp * bs
	bz = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(by)*5039)>>24))*62207 + by
	O = base.I32_extend16_s(bz - 3329)
	bA = 0
	if bA < O {
		goto j
	}
	bB = bA
k:
	bC = eF*((int32(uint32(O)>>15)&bz|bB)&65535) + bt*br
	bD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bC)*5039)>>24))*62207 + bC
	P = base.I32_extend16_s(bD - 3329)
	bE = 0
	if bE < P {
		goto l
	}
	bF = bE
m:
	eG = int32(uint32(P)>>15)&bD | bF
	*(*uint16)(unsafe.Add(b, uint32(bn))) = uint16(eG)
	if uint32(i) < 508 {
		i = i + 4
		K = K + 2
		goto g
	}
	if 2 <= d {
		goto n
	}
o:
	b2 = 10934848
	b3 = 2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = b3 << 1
	Y = b2
	Z = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = Y + 2
	eM = int32(*(*uint16)(unsafe.Add(b, uint32(Y)+2)))
	u = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = u + (h + o)
	b6 = h + u
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(b6))))
	b8 = int32(*(*uint16)(unsafe.Add(b, uint32(b5))))
	b9 = 3329
	ca = (b7 - b8 + b9) * eM
	cb = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ca)*5039)>>24))*62207 + ca
	aa = base.I32_extend16_s(cb - b9)
	cc = 0
	if cc < aa {
		goto s
	}
	cd = cc
t:
	eN = int32(uint32(aa)>>15)&cb | cd
	*(*uint16)(unsafe.Add(b, uint32(b5))) = uint16(eN)
	ce = b7 + b8
	ab = base.I32_extend16_s(ce - 3329)
	cf = 0
	if cf < ab {
		goto u
	}
	cg = cf
v:
	eO = int32(uint32(ab)>>15)&ce | cg
	*(*uint16)(unsafe.Add(b, uint32(b6))) = uint16(eO)
	ac = u + 2
	if uint32(h+ac) < uint32(h+(Z+o)) {
		u = ac
		goto r
	}
	ch = ac + o
	if ch-2 < 510 {
		Y = b4
		Z = ch
		goto q
	}
	if o < 256 {
		b2 = b4
		b3 = o
		goto p
	}
	v = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = h + v
	eP = int32(*(*uint16)(unsafe.Add(b, uint32(ci))))
	cj = eP * 3303
	ck = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cj)*5039)>>24))*62207 + cj
	ad = base.I32_extend16_s(ck - 3329)
	cl = 0
	if cl < ad {
		goto x
	}
	cm = cl
y:
	eQ = int32(uint32(ad)>>15)&ck | cm
	*(*uint16)(unsafe.Add(b, uint32(ci))) = uint16(eQ)
	if uint32(v) < 510 {
		v = v + 2
		goto w
	}
	if 0 < d {
		goto z
	}
A:
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+552)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+544)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+536)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+528)) = fO
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	aA = l3
	do = d + 1
	aB = e5
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+560)) = uint8(aB)
	dp = c + 528
	m.StepsLeft = a - 1
	e6 = Fn10130(m, aA, dp, l4, l5)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto C
	}
	aC = 1
	dq = aB + aC
	dr = do - aC
	if aC < dr {
		aA = aA + 512
		do = dr
		aB = dq
		goto B
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+528, 33)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	y = 0
	aD = d
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = z + (y + (l3 + d<<9))
	ds = z + (l3 + y)
	fa = int32(*(*uint16)(unsafe.Add(b, uint32(ds))))
	fb = int32(*(*uint16)(unsafe.Add(b, uint32(aE))))
	dt = fa + fb
	aF = base.I32_extend16_s(dt - 3329)
	du = 0
	if du < aF {
		goto F
	}
	dv = du
G:
	fc = int32(uint32(aF)>>15)&dt | dv
	*(*uint16)(unsafe.Add(b, uint32(aE))) = uint16(fc)
	dw = 2
	dx = aE + dw
	fd = int32(*(*uint16)(unsafe.Add(b, uint32(ds+dw))))
	fe = int32(*(*uint16)(unsafe.Add(b, uint32(dx))))
	dy = fd + fe
	aG = base.I32_extend16_s(dy - 3329)
	dz = 0
	if dz < aG {
		goto H
	}
	dA = dz
I:
	ff = int32(uint32(aG)>>15)&dy | dA
	*(*uint16)(unsafe.Add(b, uint32(dx))) = uint16(ff)
	dB = z + 4
	if dB != 512 {
		z = dB
		goto E
	}
	dC = 1
	if dC < aD {
		y = y + 512
		aD = aD - dC
		goto D
	}
	dD = -1
	aH = d
	aI = J
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = aI + aJ
	fg = int32(*(*uint16)(unsafe.Add(b, uint32(dE))))
	dF = fg << (uint(t) % 32)
	dG = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dF)*5039) >> 24))
	A = int32(int64(dG*-3329) + int64(dF))
	dH = 31
	fh = (int32(uint32(1664-A|A)>>(uint(dH)%32)) + dG + int32(uint32(4993-A|A)>>(uint(dH)%32))) & int32(int64(dD<<(uint(t)%32))^int64(dD))
	*(*uint16)(unsafe.Add(b, uint32(dE))) = uint16(fh)
	dI = aJ + 2
	if dI != 512 {
		aJ = dI
		goto K
	}
	dJ = 1
	if dJ < aH {
		aH = aH - dJ
		aI = aI + 512
		goto J
	}
	if 0 < d {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(b, uint32(c)+560)) = uint8(dq)
	fP = *(*int64)(unsafe.Add(b, uint32(l2)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+552)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+544)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+536)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+528)) = fS
	m.StepsLeft = a - 1
	fi = Fn10130(m, l3, c+528, l4, l5)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		H = s
		goto b
	}
	D = 0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = c + 16 + D
	dP = l3 + D
	fk = int32(*(*uint16)(unsafe.Add(b, uint32(dP))))
	fl = int32(*(*uint16)(unsafe.Add(b, uint32(aQ))))
	dQ = fk + fl
	aR = base.I32_extend16_s(dQ - 3329)
	dR = 0
	if dR < aR {
		goto O
	}
	dS = dR
P:
	fm = int32(uint32(aR)>>15)&dQ | dS
	*(*uint16)(unsafe.Add(b, uint32(aQ))) = uint16(fm)
	dT = 2
	dU = aQ + dT
	fn = int32(*(*uint16)(unsafe.Add(b, uint32(dP+dT))))
	fo = int32(*(*uint16)(unsafe.Add(b, uint32(dU))))
	dV = fn + fo
	aS = base.I32_extend16_s(dV - 3329)
	dW = 0
	if dW < aS {
		goto Q
	}
	dX = dW
R:
	fp = int32(uint32(aS)>>15)&dV | dX
	*(*uint16)(unsafe.Add(b, uint32(dU))) = uint16(fp)
	dY = D + 4
	if dY != 512 {
		D = dY
		goto N
	}
	aT = l1
	aU = -16
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c + 16 + aU
	dZ = f + 30
	fq = int32(*(*uint16)(unsafe.Add(b, uint32(dZ))))
	g = int32(*(*int8)(unsafe.Add(b, uint32(aT))))
	d0 = fq + g>>31&1665
	aV = base.I32_extend16_s(d0 - 3329)
	d1 = 0
	if d1 < aV {
		goto T
	}
	d2 = d1
U:
	fr = int32(uint32(aV)>>15)&d0 | d2
	*(*uint16)(unsafe.Add(b, uint32(dZ))) = uint16(fr)
	d3 = f + 16
	fs = int32(*(*uint16)(unsafe.Add(b, uint32(d3))))
	aW = 0
	d4 = fs + (aW-g&1)&1665
	aX = base.I32_extend16_s(d4 - 3329)
	if aW < aX {
		goto V
	}
	d5 = aW
W:
	ft = int32(uint32(aX)>>15)&d4 | d5
	*(*uint16)(unsafe.Add(b, uint32(d3))) = uint16(ft)
	d6 = f + 18
	fu = int32(*(*uint16)(unsafe.Add(b, uint32(d6))))
	aY = 0
	d7 = 1
	d8 = fu + (aY-int32(uint32(g)>>(uint(d7)%32))&d7)&1665
	aZ = base.I32_extend16_s(d8 - 3329)
	if aY < aZ {
		goto X
	}
	d9 = aY
Y:
	fv = int32(uint32(aZ)>>15)&d8 | d9
	*(*uint16)(unsafe.Add(b, uint32(d6))) = uint16(fv)
	ea = f + 20
	fw = int32(*(*uint16)(unsafe.Add(b, uint32(ea))))
	a0 = 0
	eb = fw + (a0-int32(uint32(g)>>2)&1)&1665
	a1 = base.I32_extend16_s(eb - 3329)
	if a0 < a1 {
		goto Z
	}
	ec = a0
aa:
	fx = int32(uint32(a1)>>15)&eb | ec
	*(*uint16)(unsafe.Add(b, uint32(ea))) = uint16(fx)
	ed = f + 22
	fy = int32(*(*uint16)(unsafe.Add(b, uint32(ed))))
	a2 = 0
	ee = fy + (a2-int32(uint32(g)>>3)&1)&1665
	a3 = base.I32_extend16_s(ee - 3329)
	if a2 < a3 {
		goto ab
	}
	ef = a2
ac:
	fz = int32(uint32(a3)>>15)&ee | ef
	*(*uint16)(unsafe.Add(b, uint32(ed))) = uint16(fz)
	eg = f + 24
	fA = int32(*(*uint16)(unsafe.Add(b, uint32(eg))))
	a4 = 0
	eh = fA + (a4-int32(uint32(g)>>4)&1)&1665
	a5 = base.I32_extend16_s(eh - 3329)
	if a4 < a5 {
		goto ad
	}
	ei = a4
ae:
	fB = int32(uint32(a5)>>15)&eh | ei
	*(*uint16)(unsafe.Add(b, uint32(eg))) = uint16(fB)
	ej = f + 26
	fC = int32(*(*uint16)(unsafe.Add(b, uint32(ej))))
	a6 = 0
	ek = fC + (a6-int32(uint32(g)>>5)&1)&1665
	a7 = base.I32_extend16_s(ek - 3329)
	if a6 < a7 {
		goto af
	}
	el = a6
ag:
	fD = int32(uint32(a7)>>15)&ek | el
	*(*uint16)(unsafe.Add(b, uint32(ej))) = uint16(fD)
	em = f + 28
	fE = int32(*(*uint16)(unsafe.Add(b, uint32(em))))
	a8 = 0
	en = fE + (a8-int32(uint32(g)>>6)&1)&1665
	a9 = base.I32_extend16_s(en - 3329)
	if a8 < a9 {
		goto ah
	}
	eo = a8
ai:
	fF = int32(uint32(a9)>>15)&en | eo
	*(*uint16)(unsafe.Add(b, uint32(em))) = uint16(fF)
	ep = aU + 16
	if uint32(ep) < 496 {
		aT = aT + 1
		aU = ep
		goto S
	}
	eq = -1
	ba = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = c + 16 + ba
	fG = int32(*(*uint16)(unsafe.Add(b, uint32(er))))
	es = fG << (uint(I) % 32)
	et = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(es)*5039) >> 24))
	E = int32(int64(et*-3329) + int64(es))
	eu = 31
	fH = (int32(uint32(1664-E|E)>>(uint(eu)%32)) + et + int32(uint32(4993-E|E)>>(uint(eu)%32))) & int32(int64(eq<<(uint(I)%32))^int64(eq))
	*(*uint16)(unsafe.Add(b, uint32(er))) = uint16(fH)
	ev = ba + 2
	if ev != 512 {
		ba = ev
		goto aj
	}
	fI = *(*int32)(unsafe.Add(b, uint32(n)+28))
	ew = 0
	r = ew
	F = l0 + fI
	bb = ew
	bh = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int64(*(*uint16)(unsafe.Add(b, uint32(c+16+bb))))
	G = r + I
	if G <= 63 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(F))) = bi<<(uint(base.I64_extend_i32_u(r))%64) | bh
	ex = F + 8
	if G == 64 {
		goto am
	}
	bc = ex
	bj = int64(uint64(bi) >> (uint(base.I64_extend_i32_u(64-r)) % 64))
	bd = G + -64
c:
	ey = 2
	ez = bb + ey
	if uint32(ez-ey) < 510 {
		r = bd
		F = bc
		bb = ez
		bh = bj
		goto ak
	}
	H = 1
b:
	m.StepsLeft = a - 1
	Fn6422(m, c+528, 33)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+16, 512)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.G0 = c + 576
	m.StepsLeft = a
	return H
e:
	bk = 5364
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	bx = N
	goto i
j:
	bB = O
	goto k
l:
	bF = P
	goto m
n:
	Q = bm
	R = l3
	S = d
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 512
	j = T
	U = 10934592
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = h + j
	bH = bG - 510
	eH = int32(*(*uint16)(unsafe.Add(b, uint32(bH))))
	bI = R + j
	bJ = 2
	bK = int32(*(*uint16)(unsafe.Add(b, uint32(bI+bJ))))
	bL = Q + j
	bM = int32(*(*uint16)(unsafe.Add(b, uint32(bL))))
	bN = int32(*(*uint16)(unsafe.Add(b, uint32(bL+bJ))))
	bO = int32(*(*uint16)(unsafe.Add(b, uint32(bI))))
	bP = eH + (bK*bM + bN*bO)
	bQ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bP)*5039)>>24))*62207 + bP
	V = base.I32_extend16_s(bQ - 3329)
	bR = 0
	if bR < V {
		goto ap
	}
	bS = bR
aq:
	eI = int32(uint32(V)>>15)&bQ | bS
	*(*uint16)(unsafe.Add(b, uint32(bH))) = uint16(eI)
	bT = bG - 512
	eJ = int32(*(*uint16)(unsafe.Add(b, uint32(bT))))
	eK = int32(*(*uint16)(unsafe.Add(b, uint32(U))))
	bU = bN * bK
	bV = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bU)*5039)>>24))*62207 + bU
	W = base.I32_extend16_s(bV - 3329)
	bW = 0
	if bW < W {
		goto ar
	}
	bX = bW
as:
	bY = eJ + bM*bO + eK*((int32(uint32(W)>>15)&bV|bX)&65535)
	bZ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bY)*5039)>>24))*62207 + bY
	X = base.I32_extend16_s(bZ - 3329)
	b0 = 0
	if b0 < X {
		goto at
	}
	b1 = b0
au:
	eL = int32(uint32(X)>>15)&bZ | b1
	*(*uint16)(unsafe.Add(b, uint32(bT))) = uint16(eL)
	if uint32(j-512) < 508 {
		j = j + 4
		U = U + 2
		goto ao
	}
	if 2 < S {
		Q = Q + T
		R = R + T
		S = S - 1
		goto an
	}
	goto o
ap:
	bS = V
	goto aq
ar:
	bX = W
	goto as
at:
	b1 = X
	goto au
s:
	cd = aa
	goto t
u:
	cg = ab
	goto v
x:
	cm = ad
	goto y
z:
	eR = *(*int32)(unsafe.Add(b, uint32(l5)+36))
	ae = d
	af = eR
	e = J
	ag = bl
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	ah = 10934592
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = k + (l3 + ag)
	ai = 2
	co = l3 + k
	cp = int32(*(*uint16)(unsafe.Add(b, uint32(co+ai))))
	cq = k + af
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(cq))))
	cs = int32(*(*uint16)(unsafe.Add(b, uint32(cq+ai))))
	ct = int32(*(*uint16)(unsafe.Add(b, uint32(co))))
	cu = cp*cr + cs*ct
	cv = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cu)*5039)>>24))*62207 + cu
	aj = base.I32_extend16_s(cv - 3329)
	cw = 0
	if cw < aj {
		goto ax
	}
	cx = cw
ay:
	eS = int32(uint32(aj)>>15)&cv | cx
	*(*uint16)(unsafe.Add(b, uint32(cn+ai))) = uint16(eS)
	eT = int32(*(*uint16)(unsafe.Add(b, uint32(ah))))
	cy = cp * cs
	cz = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cy)*5039)>>24))*62207 + cy
	ak = base.I32_extend16_s(cz - 3329)
	cA = 0
	if cA < ak {
		goto az
	}
	cB = cA
aA:
	cC = eT*((int32(uint32(ak)>>15)&cz|cB)&65535) + ct*cr
	cD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cC)*5039)>>24))*62207 + cC
	al = base.I32_extend16_s(cD - 3329)
	cE = 0
	if cE < al {
		goto aB
	}
	cF = cE
aC:
	eU = int32(uint32(al)>>15)&cD | cF
	*(*uint16)(unsafe.Add(b, uint32(cn))) = uint16(eU)
	if uint32(k) < 508 {
		k = k + 4
		ah = ah + 2
		goto aw
	}
	cG = af + 512
	if base.B2i32(d == 1) == 0 {
		goto aD
	}
	c2 = cG
aE:
	c3 = 10934848
	c4 = 2
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = c4 << 1
	au = c3
	av = 0
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = au + 2
	e0 = int32(*(*uint16)(unsafe.Add(b, uint32(au)+2)))
	w = av
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c6 = w + (e + p)
	c7 = e + w
	c8 = int32(*(*uint16)(unsafe.Add(b, uint32(c7))))
	c9 = int32(*(*uint16)(unsafe.Add(b, uint32(c6))))
	da = 3329
	db = (c8 - c9 + da) * e0
	dc = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(db)*5039)>>24))*62207 + db
	aw = base.I32_extend16_s(dc - da)
	dd = 0
	if dd < aw {
		goto aI
	}
	de = dd
aJ:
	e1 = int32(uint32(aw)>>15)&dc | de
	*(*uint16)(unsafe.Add(b, uint32(c6))) = uint16(e1)
	df = c8 + c9
	ax = base.I32_extend16_s(df - 3329)
	dg = 0
	if dg < ax {
		goto aK
	}
	dh = dg
aL:
	e2 = int32(uint32(ax)>>15)&df | dh
	*(*uint16)(unsafe.Add(b, uint32(c7))) = uint16(e2)
	ay = w + 2
	if uint32(e+ay) < uint32(e+(av+p)) {
		w = ay
		goto aH
	}
	di = ay + p
	if di-2 < 510 {
		au = c5
		av = di
		goto aG
	}
	if p < 256 {
		c3 = c5
		c4 = p
		goto aF
	}
	x = 0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = e + x
	e3 = int32(*(*uint16)(unsafe.Add(b, uint32(dj))))
	dk = e3 * 3303
	dl = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dk)*5039)>>24))*62207 + dk
	az = base.I32_extend16_s(dl - 3329)
	dm = 0
	if dm < az {
		goto aN
	}
	dn = dm
aO:
	e4 = int32(uint32(az)>>15)&dl | dn
	*(*uint16)(unsafe.Add(b, uint32(dj))) = uint16(e4)
	if uint32(x) < 510 {
		x = x + 2
		goto aM
	}
	if 1 < ae {
		ae = ae - 1
		af = c2
		e = e + 512
		ag = ag + 512
		goto av
	}
	goto A
ax:
	cx = aj
	goto ay
az:
	cB = ak
	goto aA
aB:
	cF = al
	goto aC
aD:
	am = l3
	an = cG
	ao = d
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	ap = 10934592
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = l + e
	cH = 2
	cI = aq + cH
	eV = int32(*(*uint16)(unsafe.Add(b, uint32(cI))))
	cJ = l + am
	cK = int32(*(*uint16)(unsafe.Add(b, uint32(cJ+514))))
	cL = l + an
	cM = int32(*(*uint16)(unsafe.Add(b, uint32(cL))))
	cN = int32(*(*uint16)(unsafe.Add(b, uint32(cL+cH))))
	cO = int32(*(*uint16)(unsafe.Add(b, uint32(cJ+512))))
	cP = eV + (cK*cM + cN*cO)
	cQ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cP)*5039)>>24))*62207 + cP
	ar = base.I32_extend16_s(cQ - 3329)
	cR = 0
	if cR < ar {
		goto aR
	}
	cS = cR
aS:
	eW = int32(uint32(ar)>>15)&cQ | cS
	*(*uint16)(unsafe.Add(b, uint32(cI))) = uint16(eW)
	eX = int32(*(*uint16)(unsafe.Add(b, uint32(aq))))
	eY = int32(*(*uint16)(unsafe.Add(b, uint32(ap))))
	cT = cN * cK
	cU = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cT)*5039)>>24))*62207 + cT
	as = base.I32_extend16_s(cU - 3329)
	cV = 0
	if cV < as {
		goto aT
	}
	cW = cV
aU:
	cX = eX + cO*cM + eY*((int32(uint32(as)>>15)&cU|cW)&65535)
	cY = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cX)*5039)>>24))*62207 + cX
	at = base.I32_extend16_s(cY - 3329)
	cZ = 0
	if cZ < at {
		goto aV
	}
	c0 = cZ
aW:
	eZ = int32(uint32(at)>>15)&cY | c0
	*(*uint16)(unsafe.Add(b, uint32(aq))) = uint16(eZ)
	if uint32(l) < 508 {
		l = l + 4
		ap = ap + 2
		goto aQ
	}
	c1 = an + 512
	if 2 < ao {
		am = am + 512
		an = c1
		ao = ao - 1
		goto aP
	}
	c2 = c1
	goto aE
aR:
	cS = ar
	goto aS
aT:
	cW = as
	goto aU
aV:
	c0 = at
	goto aW
aI:
	de = aw
	goto aJ
aK:
	dh = ax
	goto aL
aN:
	dn = az
	goto aO
C:
	m.StepsLeft = a - 1
	Fn6422(m, dp, 33)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	H = s
	goto b
F:
	dv = aF
	goto G
H:
	dA = aG
	goto I
L:
	aK = d
	aL = l0
	aM = J
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dK = 0
	q = dK
	B = aL
	aN = dK
	be = 0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int64(*(*uint16)(unsafe.Add(b, uint32(aN+aM))))
	C = q + t
	if C <= 63 {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(B))) = bf<<(uint(base.I64_extend_i32_u(q))%64) | be
	dL = B + 8
	if C == 64 {
		goto a0
	}
	aO = dL
	bg = int64(uint64(bf) >> (uint(base.I64_extend_i32_u(64-q)) % 64))
	aP = C + -64
d:
	dM = 2
	dN = aN + dM
	if uint32(dN-dM) < 510 {
		q = aP
		B = aO
		aN = dN
		be = bg
		goto aY
	}
	dO = 1
	if dO < aK {
		aK = aK - dO
		aL = t<<5 + aL
		aM = aM + 512
		goto aX
	}
	goto M
aZ:
	aO = B
	bg = bf<<(uint(base.I64_extend_i32_u(q))%64) | be
	aP = C
	goto d
a0:
	aO = dL
	bg = 0
	aP = 0
	goto d
O:
	dS = aR
	goto P
Q:
	dX = aS
	goto R
T:
	d2 = aV
	goto U
V:
	d5 = aX
	goto W
X:
	d9 = aZ
	goto Y
Z:
	ec = a1
	goto aa
ab:
	ef = a3
	goto ac
ad:
	ei = a5
	goto ae
af:
	el = a7
	goto ag
ah:
	eo = a9
	goto ai
al:
	bc = F
	bj = bi<<(uint(base.I64_extend_i32_u(r))%64) | bh
	bd = G
	goto c
am:
	bc = ex
	bj = 0
	bd = 0
	goto c
}
func Fn10620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn11757(m, (s+g<<1+bY+bZ)<<10+Y+1024, 9076928, 0)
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
	Fn6422(m, c, 1024)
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
	bT = Fn11757(m, W, 9076928, 0)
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
	f = Fn8449(m)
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
	eT = Fn10048(m, f, eS, h+16, c+1252)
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
	eW = Fn8451(m, f, eV, 0)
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
	eY = Fn8457(m, f, h+48, 64)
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
	e0 = Fn8457(m, f, H, X)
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
	e2 = Fn8462(m, f, ci, 64)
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
	e6 = Fn10052(m, Z, c+1024, I, f, e4, e5)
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
	Fn10056(m, c+1252, c+1220, c+1244)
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
	Fn10045(m, c+1244, t, u, Y)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	q = 0
	fx = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	fy = Fn8451(m, f, fx, q)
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
	fA = Fn8457(m, f, cj, 64)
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
	fC = Fn8457(m, f, u, Y)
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
	fE = Fn8457(m, f, em, em)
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
	fG = Fn8462(m, f, en, I)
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
	Fn11761(m, u, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8450(m, f)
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
	fP = int64(*(*uint32)(unsafe.Add(b, uint32(K<<(uint(ck)%32)+10933312+aM<<2))))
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
	fR = int64(*(*uint32)(unsafe.Add(b, uint32(O<<(uint(cH)%32)+10933312+a1<<2))))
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
	fV = int64(*(*uint32)(unsafe.Add(b, uint32(S<<(uint(dh)%32)+10933312+bl<<2))))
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
	fq = *(*int32)(unsafe.Add(b, uint32(bz&510<<(uint(dK)%32)+10933312+(bC^-1)<<2)))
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
	Fn11763(m, bX, X, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 9032546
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
	Fn12604(m, l0, 8797401, c+112)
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
	Fn12604(m, l0, 8419782, c+144)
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
	Fn12604(m, l0, 8420078, c+128)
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
	Fn12281(m, v)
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
	aQ = Fn12566(m, d)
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
	aR = Fn12644(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aR != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 9032520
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
	Fn12604(m, l0, 8420194, c+32)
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
	Fn12604(m, l0, 8420103, c+16)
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
	Fn12604(m, l0, 8798646, c)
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
	Fn12604(m, l0, 8800072, c+96)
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
	Fn12604(m, l0, 8575419, c+80)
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
	cE = Fn12605(m, l0, aW, c+184, l3)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 9033856
	m.StepsLeft = b - 1
	Fn12698(m, l0, aW, 5, l1)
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
	Fn12604(m, l0, 8662848, a3)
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
	Fn12604(m, l0, 8419683, c+48)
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
	Fn12604(m, l0, 8718575, a2)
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
	Fn12604(m, l0, 8552065, c - -64)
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
	Fn12603(m, l0, 0, a8, cV)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ag
al:
	m.StepsLeft = b - 1
	Fn12698(m, l0, a8, 3, l1)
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
	bd = Fn12605(m, l0, bb, c+184, dC)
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
	Fn12604(m, l0, 8486130, 0)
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
	Fn12698(m, l0, bb, 5, l1)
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
func Fn12914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn12916(m, l0, bB, ad, 16)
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
	Fn12911(m, l0, n, A, a9, 1)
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
	ar = Fn12452(m, l0, cs)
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
	cA = Fn12832(m, c, 86, V, bk, bk, bg, -2)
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
	bH = Fn12428(m, c, 81, l1, D, 0)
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
	Fn12911(m, l0, ae, h, 0, 1)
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
	Fn12911(m, l0, n, aV, 0, 1)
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
	bY = Fn12428(m, c, 127, aT, aS, 0)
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
	b6 = Fn12428(m, c, 185, a0, aZ, 0)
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
	cd = Fn13085(m, l0, l3, ba, al, n, aj)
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
	ch = Fn12428(m, c, 98, e, I, S)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cl = Fn12416(m, c, 140, bc, S, e, I)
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
	cF = Fn12428(m, c, 166, 0, s, bl)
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
	cR = *(*int32)(unsafe.Add(a, _consts[33]))
	if cR != 0 {
		goto aw
	}
ax:
	cZ = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn12229(m, l, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aw:
	cS = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = 57636660
	cW = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = cW - cT
	cX = 57636696
	cY = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cY - 1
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
	Fn12980(m, X, c, bo)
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
	dg = Fn12428(m, p, 16, aC, bq, bq)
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
	Fn12834(m, L, dl, aD+dm)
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
	bu = 57637072
	goto v
}
func Fn13037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bs = Fn12235(m, bm)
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))))
	if K == as {
		goto R
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[39]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[39]))))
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
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[40]))))
	if L == at {
		goto T
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[39]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[39]))))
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
	bq = Fn12249(m, c, bm)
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
	ce = Fn12466(m, d+24, Z, j)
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
	Fn12288(m, a7, 8395762, 0)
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
	aO = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bV = Fn24553(m, e)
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
	aW = Fn12412(m, c, 8419662, d)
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
	au = Fn12412(m, c, 8797133, d+16)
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
	l = 8751589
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
	bG = Fn24553(m, l)
	a = m.M
	b = m.StepsLeft
	N = bG + 1
	bn = base.I64_extend_i32_u(N)
	if c != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	bJ = Fn12235(m, bn)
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
	bH = Fn12249(m, c, bn)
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a2&255)+uint32(_consts[39]))))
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[39]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[39]))))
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
	aM = 57637052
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
	Fn12256(m, 4, d+44)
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
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	if cn != 0 {
		goto aS
	}
aT:
	cv = *(*int32)(unsafe.Add(a, _consts[34]))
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
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 57636660
	cs = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = cs - cp
	ct = 57636696
	cu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cu - 1
	goto aT
Z:
	A = bc
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, _consts[33]))
	if cx != 0 {
		goto aV
	}
aW:
	cF = *(*int32)(unsafe.Add(a, _consts[34]))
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
	cy = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 57636660
	cC = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = cC - cz
	cD = 57636696
	cE = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cE - 1
	goto aW
r:
	cP = *(*int32)(unsafe.Add(a, _consts[33]))
	if cP != 0 {
		goto aX
	}
aY:
	cX = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn12229(m, c, g)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = 57636660
	cU = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = cU - cR
	cV = 57636696
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = cW - 1
	goto aY
p:
	c7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if c7 != 0 {
		goto aZ
	}
a0:
	df = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn12229(m, c, f)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = 57636660
	dc = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = dc - c9
	dd = 57636696
	de = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = de - 1
	goto a0
}
func Fn13387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var A, fZ, rI, f0, rJ, a6, a7, rK, rL, f1, rM, rN, rO, cK, a8, rP int32
	var rQ, rR, rS, f2, a9, af, cL, rT, h, e, f3, f4, f5, cM, aS, ba int32
	var f6, rU, rV, f7, rW, rX, bb, f8, cN, f9, ga, gb, ag, gc, gd, bc int32
	var ge, rY, bd, gf, gg, rZ, r0, r1, r2, cO, cP, gh, be, bf, ah, E int32
	var cQ, gi, gj, F, bg, gk, gl, gm, bh, gn, gp, gq, gr, r3, r4, G int32
	var gs, cR, gt, r5, r6, gu, gv, bi, gw, r, k, r7, bj, B, gx, gy int32
	var cS, bk, gz, H, bl, gA, gB, gC, bm, gD, gE, gF, gG, r8, r9, I int32
	var gH, cT, gI, sa, sb, gJ, gK, bn, ai, sc, gL, gM, cU, sd, gN, gO int32
	var gP, se, gQ, sf, sg, gR, gS, gT, gU, gV, sh, gW, J, bo, gX, gY int32
	var gZ, bp, g0, g1, g2, g3, si, sj, K, g4, cV, g5, sk, sl, g6, g7 int32
	var bq, g8, g9, sm, ha, cW, sn, br, hb, so, aj, hc, hd, bs, sp, sq int32
	var sr, cX, cY, cZ, he, hf, bt, hg, hh, c0, ss, c1, st, bu, hi, hj int32
	var su, sv, sw, c2, sx, hk, sy, sz, c3, hl, hm, hn, c4, c5, bv, ho int32
	var bw, hp, sA, sB, sC, sD, sE, c6, ak, hq, c7, hr, c8, hs, c9, ht int32
	var da, hu, sF, sG, hv, hw, hx, sH, sI, l, hy, hz, sJ, hA, sK, hB int32
	var sL, hC, sM, hD, sN, hE, sO, hF, sP, hG, sQ, hH, sR, hI, sS, hJ int32
	var sT, hK, sU, hL, sV, sW, bx, hM, aT, hN, hO, db, sX, hP, hQ, hR int32
	var al, hS, aU, dc, hT, hU, hV, hW, hX, hY, hZ, dd, h0, h1, by, h2 int32
	var h3, h4, am, de, sY, i, f, h5, h6, h7, df, aV, bz, h8, sZ, s0 int32
	var h9, s1, s2, bA, ia, dg, ib, ic, id, an, ie, ig, bB, ih, s3, bC int32
	var ii, ij, s4, s5, s6, s7, dh, di, ik, bD, bE, ao, L, dj, il, im int32
	var N, bF, in, io, ip, bG, iq, ir, is, it, s8, s9, O, iu, dk, iv int32
	var ta, tb, iw, ix, bH, iy, s, n, tc, bI, C, iz, iA, dl, bJ, iB int32
	var P, bK, iC, iD, iE, bL, iF, iG, iH, iI, td, te, Q, iJ, dm, iK int32
	var tf, tg, iL, iM, bM, ap, th, iN, iO, dn, ti, iP, iQ, iR, tj, iS int32
	var tk, tl, iT, iU, iV, iW, iX, tm, iY, R, bN, iZ, i0, i1, bO, i2 int32
	var i3, i4, i5, tn, to, S, i6, do, i7, tp, tq, i8, i9, bP, ja, jb int32
	var tr, jc, dp, ts, bQ, jd, tt, aq, je, jf, bR, tu, tv, tw, dq, dr int32
	var ds, jg, jh, bS, ji, jj, dt, tx, du, ty, bT, jk, jl, tz, tA, tB int32
	var dv, tC, jm, tD, tE, dw, jn, jo, jp, dx, dy, bU, jq, bV, jr, tF int32
	var tG, tH, tI, tJ, dz, ar, js, dA, jt, dB, ju, dC, jv, dD, jw, tK int32
	var tL, jx, jy, jz, tM, tN, o, jA, jB, tO, jC, tP, jD, tQ, jE, tR int32
	var jF, tS, jG, tT, jH, tU, jI, tV, jJ, tW, jK, tX, jL, tY, jM, tZ int32
	var jN, t0, t1, bW, jO, aW, jP, jQ, dE, t2, jR, jS, jT, as, jU, aX int32
	var dF, jV, jW, jX, jY, jZ, j0, j1, dG, j2, j3, bX, j4, j5, j6, dH int32
	var T, dI, t3, j7, j8, j9, ka, t, dJ, dK, dL, dM, dN, kb, at, bY int32
	var kc, t4, t5, kd, t6, t7, t8, t9, ua, ub, uc, ud, ke, ue, kf, kg int32
	var kh, ki, kj, kk, kl, km, kn, dO, bZ, dP, uf, ko, kp, kq, kr, u int32
	var dQ, dR, dS, dT, dU, ks, au, b0, kt, ug, uh, ku, ui, uj, uk, ul int32
	var um, un, uo, up, kv, uq, kw, kx, ky, kz, kA, kB, kC, kD, kE, av int32
	var dV, ur, j, g, kF, kG, kH, dW, aY, b1, kI, us, ut, kJ, uu, uv int32
	var b2, kK, dX, kL, kM, kN, aw, kO, kP, b3, kQ, uw, b4, kR, kS, ux int32
	var uy, uz, uA, dY, dZ, kT, b5, b6, ax, U, d0, kU, kV, V, b7, kW int32
	var kX, kY, b8, kZ, k0, k1, k2, uB, uC, W, k3, d1, k4, uD, uE, k5 int32
	var k6, b9, k7, v, p, uF, ca, D, k8, k9, d2, cb, la, X, cc, lb int32
	var lc, ld, cd, le, lf, lg, lh, uG, uH, Y, li, d3, lj, uI, uJ, lk int32
	var ll, ce, ay, uK, lm, ln, d4, uL, lo, lp, lq, uM, lr, uN, uO, ls int32
	var lt, lu, lv, lw, uP, lx, Z, cf, ly, lz, lA, cg, lB, lC, lD, lE int32
	var uQ, uR, aa, lF, d5, lG, uS, uT, lH, lI, ch, lJ, lK, uU, lL, d6 int32
	var uV, ci, lM, uW, az, lN, lO, cj, uX, uY, uZ, d7, d8, d9, lP, lQ int32
	var ck, lR, lS, ea, u0, eb, u1, cl, lT, lU, u2, u3, u4, ec, u5, lV int32
	var u6, u7, ed, lW, lX, lY, ee, ef, cm, lZ, cn, l4, u8, u9, va, vb int32
	var vc, eg, aA, l5, eh, l6, ei, l7, ej, l8, ek, l9, vd, ve, ma, mb int32
	var mc, vf, vg, q, md, me, vh, mf, vi, mg, vj, mh, vk, mi, vl, mj int32
	var vm, mk, vn, ml, vo, mm, vp, mn, vq, mo, vr, mp, vs, mq, vt, vu int32
	var co, mr, aZ, ms, mt, el, vv, mu, mv, mw, aB, mx, a0, em, my, mz int32
	var mA, mB, mC, mD, mE, en, mF, mG, cp, mH, mI, mJ, vw, vx, vy, vz int32
	var vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, mK, d, eo int32
	var mL, vN, ep, mM, vO, mN, eq, cq, vP, mO, mP, mQ, vQ, mR, vR, vS int32
	var mS, er, cr, vT, mT, mU, mV, vU, mW, vV, vW, mX, mY, vX, mZ, es int32
	var cs, m0, m1, vY, m2, vZ, v0, m3, v1, m4, v2, m5, aC, v3, m6, v4 int32
	var m7, v5, m8, v6, m9, na, v7, v8, v9, wa, wb, et, ct, wc, nb, nc int32
	var nd, wd, ne, we, wf, nf, wg, wh, wi, ng, wj, nh, wk, wl, eu, wm int32
	var ni, ev, ew, nj, ex, wn, nk, ey, nl, nm, nn, wo, no, wp, wq, np int32
	var nq, wr, nr, cu, ez, ws, ns, eA, eB, nt, nu, wt, nv, wu, wv, nw int32
	var nx, ny, cv, ab, ww, eC, eD, nz, nA, nB, wx, nC, wy, wz, nD, nE int32
	var nF, nG, nH, eE, cw, nI, eF, nJ, nK, cx, eG, nL, eH, nM, nN, wA int32
	var nO, wB, wC, nP, nQ, nR, eI, ac, wD, eJ, eK, nS, nT, nU, wE, nV int32
	var wF, wG, nW, nX, wH, wI, a1, nY, nZ, wJ, cy, eL, wK, n0, n1, n2 int32
	var n3, wL, n4, wM, wN, n5, n6, wO, wP, eM, aD, eN, eO, a2, n7, n8 int32
	var n9, wQ, oa, wR, wS, ob, eP, aE, oc, od, oe, wT, of, wU, wV, og int32
	var eQ, aF, eR, oh, oi, oj, wW, ok, wX, wY, ol, om, eS, cz, on, eT int32
	var wZ, oo, eU, op, oq, w0, or, w1, w2, os, ot, ou, eV, ov, eW, eX int32
	var ow, ox, oy, eY, aG, eZ, e0, w, e1, oz, oA, aH, a3, oB, w3, oC int32
	var cA, w4, oD, oE, e2, oF, oG, w5, oH, w6, w7, oI, oJ, w8, e3, oK int32
	var x, w9, oL, oM, oN, e4, oO, oP, xa, oQ, xb, xc, oR, oS, xd, e5 int32
	var oT, cB, xe, oU, e6, e7, oV, oW, xf, oX, xg, xh, oY, oZ, aI, e8 int32
	var e9, o0, o1, o2, xi, o3, xj, xk, o4, xl, xm, o5, o6, fa, fb, o7 int32
	var o8, xn, o9, xo, xp, pa, pb, aJ, fc, fd, pc, pd, pe, xq, pf, xr int32
	var xs, pg, xt, xu, ph, fe, ff, pi, pj, xv, pk, xw, xx, pl, pm, aK int32
	var fg, fh, pn, po, pp, xy, pq, xz, xA, pr, xB, xC, aL, ps, xD, pt int32
	var pu, pv, pw, px, py, pz, pA, fi, fj, pB, pC, pD, fk, aM, fl, fm int32
	var y, fn, pE, pF, aN, a4, pG, xE, pH, cC, xF, pI, pJ, fo, pK, pL int32
	var xG, pM, xH, xI, pN, pO, xJ, fp, pP, z, xK, pQ, pR, pS, fq, pT int32
	var pU, xL, pV, xM, xN, pW, pX, xO, fr, pY, cD, xP, pZ, fs, ft, p0 int32
	var p1, xQ, p2, xR, xS, p3, p4, aO, fu, fv, p5, p6, p7, xT, p8, xU int32
	var xV, p9, xW, xX, qa, qb, fw, fx, qc, qd, xY, qe, xZ, x0, qf, qg int32
	var aP, fy, fz, qh, qi, qj, x1, qk, x2, x3, ql, x4, x5, qm, fA, fB int32
	var qn, qo, x6, qp, x7, x8, qq, qr, aQ, fC, fD, qs, qt, qu, x9, qv int32
	var ya, yb, qw, yc, yd, aR, qx, ye, qy, qz, qA, qB, qC, qD, qE, qF int32
	var qG, yf, yg, fE, yh, qH, fF, fG, qI, fH, yi, qJ, fI, qK, qL, qM int32
	var yj, qN, yk, yl, qO, qP, ym, qQ, fJ, qR, fK, yn, qS, fL, fM, qT int32
	var qU, yo, qV, yp, yq, qW, qX, qY, cE, ad, yr, fN, fO, qZ, q0, q1 int32
	var ys, q2, yt, yu, q3, q4, q5, q6, q7, fP, cF, q8, fQ, q9, ra, fR int32
	var rb, fS, rc, fT, rd, re, yv, rf, yw, yx, rg, rh, ri, fU, ae, yy int32
	var fV, fW, rj, rk, rl, yz, rm, yA, yB, rn, ro, yC, yD, a5, rp, rq int32
	var yE, cG, fX, yF, rr, rs, rt, ru, yG, rv, yH, yI, rw, rx, yJ, fY int32
	var ry, rz, rA, c, yK, rB, rC, rD, yL, yM, rE, yN, yO, rF, yP, yQ int32
	var rG, yR, rH int32
	var cH, cI, cJ int64
	_, _, _, _, _, _, _, _ = rY, s3, ue, uq, uw, wj, xD, ye
	A = l2
	fZ = 0
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if fZ < rI {
		goto W
	}
	er = A + 5
E:
	if base.B2i32(l1 == 0)|base.B2i32(uint32(er) < uint32(A+4)) != 0 {
		goto X
	}
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if 14 <= cr {
		goto Z
	}
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	mZ = int32(int64(vX) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(mZ)
	es = mZ
	cs = cr + 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = cs
	if 9 <= cs {
		goto ab
	}
	if cs <= 0 {
		goto F
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m3 + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m3+v1))) = uint8(es)
F:
	m4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(m4)
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m5 + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = (v2-aC)&7 + aC
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m5+v3))) = uint8(A)
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m6 + aC
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m7 = 8
	v5 = int32(uint32(A) >> (uint(m7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m6+v4))) = uint8(v5)
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m8 + aC
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m9 = A ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(m8+v6))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = na + aC
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v8 = int32(uint32(m9) >> (uint(m7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(na+v7))) = uint8(v8)
	if A != 0 {
		goto ac
	}
ad:
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wb + A
G:
	fY = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = l0 + fY
	rz = 0
	*(*uint16)(unsafe.Add(a, uint32(ry+152))) = uint16(rz)
	*(*uint16)(unsafe.Add(a, uint32(ry+148))) = uint16(rz)
	rA = fY + 8
	if rA != 1144 {
		fY = rA
		goto ae
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = 0
	yK = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(yK)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = c
	if l3 != 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aD
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eO = eN + 65280
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if 12 <= aD {
		goto ah
	}
	eP = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	aE = aD + 5
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aE
	if 12 <= aE {
		goto aj
	}
	eQ = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	aF = aE + 5
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aF
	eR = d + 65533
	if 13 <= aF {
		goto al
	}
	om = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	eS = aF + 4
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = eS
	cz = eS
	on = om
	eT = -1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[48]))))
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+wZ<<2)+2686)))
	eU = int32(int64(on) | int64(oo<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(eU)
	if 14 <= cz {
		goto ao
	}
	ou = eU
	eV = cz + 3
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = eV
	ov = eT + 1
	if d != ov {
		cz = eV
		on = ou
		eT = ov
		goto an
	}
	eW = 0
	if eW <= eN {
		goto aq
	}
ar:
	fi = 0
	if fi <= a2 {
		goto as
	}
at:
	qG = 0
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	if yf == qG {
		goto au
	}
	fE = qG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	qH = yh + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(qH+2))))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(qH))))
	if fG == 0 {
		goto aw
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[50]))))
	fJ = qQ << 2
	qR = T + fJ
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1030)))
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1028)))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	fM = int32(int64(yn) | int64(qS<<(uint(fL)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fM)
	if 16-fK < fL {
		goto ax
	}
	cE = fM
	ad = fK + fL
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = ad
	if 236 <= uint32((qQ-28)&255) {
		goto az
	}
	cF = ad
	q8 = cE
aA:
	fQ = fG - 1
	if uint32(fG) < 257 {
		goto aB
	}
	q9 = int32(uint32(fQ)>>7) + 11140224
aC:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	fR = ra << 2
	rb = bZ + fR
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(rb)+2)))
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(rb))))
	fT = int32(int64(q8) | int64(rc<<(uint(cF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fT)
	if 16-fS < cF {
		goto aD
	}
	fU = fT
	ae = cF + fS
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = ae
	if uint32(ra) < 4 {
		rp = ae
		goto aF
	}
	yy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[51])))
	fV = fQ - yy
	fW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[52])))
	if 16-fW < ae {
		goto aG
	}
	yD = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(yD)
	a5 = ae + fW
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = a5
	rp = a5
aF:
	rq = fE + 3
	yE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	if uint32(rq) < uint32(yE) {
		fE = rq
		goto av
	}
	cG = rp
aH:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1026)))
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1024)))
	rs = int32(int64(yF) | int64(rr<<(uint(cG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(rs)
	if 16-fX < cG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = fX + cG
aJ:
	goto G
aK:
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	eM = int32(int64(wP) | int64(eq<<(uint(cq)%32)))
	aD = cq + 3
	goto H
X:
	et = l3 + 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if 14 <= ct {
		goto aL
	}
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	wi = int32(int64(wh) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(wi)
	ng = ct + 3
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = ng
	wj = 11140736
	nh = 0
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	if wk == nh {
		goto aN
	}
	eu = nh
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	ni = wm + eu
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ni+2))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ni))))
	if ew == 0 {
		goto aP
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[50]))))
	cu = nr << 2
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[53]))))
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[54]))))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	eB = int32(int64(ws) | int64(ns<<(uint(eA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(eB)
	if 16-ez < eA {
		goto aQ
	}
	cv = eB
	ab = ez + eA
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = ab
	if 236 <= uint32((nr-28)&255) {
		goto aS
	}
	cw = ab
	nI = cv
aT:
	eF = ew - 1
	if uint32(ew) < 257 {
		goto aU
	}
	nJ = int32(uint32(eF)>>7) + 11140224
aV:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ))))
	cx = nK << 2
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[55]))))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[56]))))
	eH = int32(int64(nI) | int64(nL<<(uint(cw)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(eH)
	if 16-eG < cw {
		goto aW
	}
	eI = eH
	ac = cw + eG
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = ac
	if uint32(nK) < 4 {
		nY = ac
		goto aY
	}
	wD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[51])))
	eJ = eF - wD
	eK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[52])))
	if 16-eK < ac {
		goto aZ
	}
	wI = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(wI)
	a1 = ac + eK
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = a1
	nY = a1
aY:
	nZ = eu + 3
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	if uint32(nZ) < uint32(wJ) {
		eu = nZ
		goto aO
	}
	cy = nY
a0:
	eL = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	n0 = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	n1 = int32(int64(wK) | int64(n0<<(uint(cy)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(n1)
	if 16-eL < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = eL + cy
a2:
	goto G
W:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rJ = *(*int32)(unsafe.Add(a, uint32(f0)+44))
	if rJ == 2 {
		goto a3
	}
a4:
	af = l0 + 2840
	cL = 0
	rT = m.G0
	h = rT - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 2461016260608
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = -1
	cM = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if cL < cM {
		goto a5
	}
	f9 = cL
	ga = f5
a6:
	gb = f9
	ag = ga
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 1
	gd = gb + gc
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = gd
	bc = 2
	ge = ag + gc
	rY = base.B2i32(ag < bc)
	if ag < bc {
		goto a8
	}
	bd = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+gd<<(uint(bc)%32)))) = bd
	gf = bd << 2
	gg = 1
	*(*uint16)(unsafe.Add(a, uint32(e+gf))) = uint16(gg)
	rZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+(l0+5208)))) = uint8(rZ)
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = r0 - gg
	if f4 != 0 {
		goto ba
	}
bb:
	if ag < bc {
		goto bc
	}
	cO = ag
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if cP < 2 {
		gb = cP
		ag = cO
		goto a7
	}
	gh = cP
	be = cO
be:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = be
	bf = l0 + 5208
	ah = l0 + 2908
	E = int32(uint32(gh) >> 1)
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah+E<<2)))
	gi = E << 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if gj < gi {
		bi = E
		goto g
	}
	F = gi
	bg = E
	gk = gj
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(e+cQ<<2))))
	if gk <= F {
		G = F
		goto h
	}
	gm = F | 1
	bh = 2
	gn = *(*int32)(unsafe.Add(a, uint32(ah+gm<<(uint(bh)%32))))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(e+gn<<(uint(bh)%32)))))
	gq = *(*int32)(unsafe.Add(a, uint32(ah+F<<(uint(bh)%32))))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(e+gq<<(uint(bh)%32)))))
	if uint32(gr) <= uint32(gp) {
		goto bh
	}
bi:
	G = gm
h:
	gs = 2
	cR = *(*int32)(unsafe.Add(a, uint32(ah+G<<(uint(gs)%32))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(e+cR<<(uint(gs)%32)))))
	if uint32(gl) < uint32(gt) {
		goto bj
	}
	if gt != gl {
		goto I
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+cQ))))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+bf))))
	if uint32(r6) < uint32(r5) {
		goto I
	}
	bi = bg
g:
	*(*int32)(unsafe.Add(a, uint32(ah+bi<<2))) = cQ
	gw = 1
	if gw < E {
		E = E - gw
		goto bf
	}
	r = l0 + 5208
	k = l0 + 2908
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	bj = r7
	B = cM
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 1
	gy = bj - gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = gy
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bk = *(*int32)(unsafe.Add(a, uint32(k+bj<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bk
	if bj < 3 {
		bn = gx
		goto i
	}
	gz = 2
	H = gz
	bl = 1
	gA = gy
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(e+bk<<(uint(gz)%32)))))
	if gA <= H {
		I = H
		goto j
	}
	gC = H | 1
	bm = 2
	gD = *(*int32)(unsafe.Add(a, uint32(k+gC<<(uint(bm)%32))))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(e+gD<<(uint(bm)%32)))))
	gF = *(*int32)(unsafe.Add(a, uint32(k+H<<(uint(bm)%32))))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(e+gF<<(uint(bm)%32)))))
	if uint32(gG) <= uint32(gE) {
		goto bm
	}
bn:
	I = gC
j:
	gH = 2
	cT = *(*int32)(unsafe.Add(a, uint32(k+I<<(uint(gH)%32))))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(e+cT<<(uint(gH)%32)))))
	if uint32(gB) < uint32(gI) {
		goto bo
	}
	if gI != gB {
		goto J
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(r+bk))))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(cT+r))))
	if uint32(sb) < uint32(sa) {
		goto J
	}
	bn = bl
i:
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(k+bn<<(uint(ai)%32)))) = bk
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	gL = 1
	gM = sc - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = gM
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+gM<<(uint(ai)%32)))) = cS
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	gN = sd - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = gN
	*(*int32)(unsafe.Add(a, uint32(k+gN<<(uint(ai)%32)))) = cU
	gO = e + B<<(uint(ai)%32)
	gP = e + cU<<(uint(ai)%32)
	se = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	gQ = e + cS<<(uint(ai)%32)
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	sg = se + sf
	*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(sg)
	gR = B + r
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(r+cS))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cU+r))))
	if uint32(gT) < uint32(gS) {
		goto bp
	}
	gU = gT
bq:
	gV = 1
	sh = gU + gV
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(sh)
	*(*uint16)(unsafe.Add(a, uint32(gP)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(gQ)+2)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = B
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if gW < 2 {
		bq = gV
		goto k
	}
	J = 2
	bo = 1
	gX = gW
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if gX <= J {
		K = J
		goto l
	}
	gZ = J | 1
	bp = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(k+gZ<<(uint(bp)%32))))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+g0<<(uint(bp)%32)))))
	g2 = *(*int32)(unsafe.Add(a, uint32(k+J<<(uint(bp)%32))))
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+g2<<(uint(bp)%32)))))
	if uint32(g3) <= uint32(g1) {
		goto bs
	}
bt:
	K = gZ
l:
	g4 = 2
	cV = *(*int32)(unsafe.Add(a, uint32(k+K<<(uint(g4)%32))))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+cV<<(uint(g4)%32)))))
	if uint32(gY) < uint32(g5) {
		goto bu
	}
	if g5 != gY {
		goto K
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(r+cV))))
	if uint32(sl) < uint32(sk) {
		goto K
	}
	bq = bo
k:
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(k+bq<<2))) = B
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if g8 < g9 {
		bj = g9
		B = B + g8
		goto bk
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	ha = sm - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = ha
	cW = 2
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+ha<<(uint(cW)%32)))) = sn
	br = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	so = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(br)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(br)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cH
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	sq = *(*int32)(unsafe.Add(a, uint32(k+sp<<(uint(cW)%32))))
	sr = 0
	*(*uint16)(unsafe.Add(a, uint32(bs+sq<<(uint(cW)%32))+2)) = uint16(sr)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if 571 < cX {
		goto m
	}
	cY = l0 + 2876
	cZ = cX<<2 + l0 + 2912
	he = 0
	hf = cX - 572
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hg = 2
	hh = bt << (uint(hg) % 32)
	c0 = bs + hh
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(c0)+2)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bs+ss<<(uint(hg)%32))+2)))
	st = base.B2i32(aj <= c1)
	if aj <= c1 {
		goto bw
	}
	bu = c1 + 1
bx:
	*(*uint16)(unsafe.Add(a, uint32(c0)+2)) = uint16(bu)
	if hd < bt {
		goto L
	}
	hi = 1
	hj = cY + bu<<(uint(hi)%32)
	su = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	sv = su + hi
	*(*uint16)(unsafe.Add(a, uint32(hj))) = uint16(sv)
	if hc <= bt {
		goto by
	}
	c2 = 0
bz:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = sx + hk*(c2+bu)
	if hb == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(hb+hh)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = sy + (c2+sz)*hk
L:
	c3 = he + st
	hl = hf + 1
	if hl != 0 {
		cZ = cZ + 4
		he = c3
		hf = hl
		goto bv
	}
	if c3 == 0 {
		goto m
	}
	hm = aj << 1
	hn = cY + hm
	c4 = c3
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = l0 + hm + 2878
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = c5 - 2
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(c5-4))))
	if ho == 0 {
		c5 = bv
		goto bB
	}
	bw = 2
	hp = 1
	sA = ho - hp
	*(*uint16)(unsafe.Add(a, uint32(bv-bw))) = uint16(sA)
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	sC = sB + bw
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(sC)
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(hn))))
	sE = sD - hp
	*(*uint16)(unsafe.Add(a, uint32(hn))) = uint16(sE)
	if bw < c4 {
		c4 = c4 - bw
		goto bA
	}
	if aj == 0 {
		goto m
	}
	c6 = 573
	ak = aj
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(cY+ak<<1))))
	if hq != 0 {
		goto bD
	}
	hw = c6
bE:
	hx = ak - 1
	if hx != 0 {
		c6 = hw
		ak = hx
		goto bC
	}
m:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	l = 1
	hy = sI << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(hy)
	hz = (sH + hy) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(hz)
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	hA = (hz + sJ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(hA)
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	hB = (hA + sK) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(hB)
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	hC = (hB + sL) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(hC)
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	hD = (hC + sM) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hD)
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	hE = (hD + sN) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(hE)
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	hF = (hE + sO) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(hF)
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	hG = (hF + sP) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(hG)
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	hH = (hG + sQ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(hH)
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	hI = (hH + sR) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(hI)
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	hJ = (hI + sS) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hJ)
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	hK = (sT + hJ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(hK)
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	hL = (sU + hK) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(hL)
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	sW = (hL + sV) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(sW)
	if 0 <= be {
		goto bF
	}
bG:
	am = l0 + 2852
	de = 0
	sY = m.G0
	i = sY - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 2461016260608
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	h5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = -1
	df = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if de < df {
		goto bH
	}
	ib = de
	ic = h7
bI:
	id = ib
	an = ic
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = 1
	ig = id + ie
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = ig
	bB = 2
	ih = an + ie
	s3 = base.B2i32(an < bB)
	if an < bB {
		goto bK
	}
	bC = 0
bL:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+ig<<(uint(bB)%32)))) = bC
	ii = bC << 2
	ij = 1
	*(*uint16)(unsafe.Add(a, uint32(f+ii))) = uint16(ij)
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+(l0+5208)))) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = s5 - ij
	if h6 != 0 {
		goto bM
	}
bN:
	if an < bB {
		goto bO
	}
	dh = an
bP:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if di < 2 {
		id = di
		an = dh
		goto bJ
	}
	ik = di
	bD = dh
bQ:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bD
	bE = l0 + 5208
	ao = l0 + 2908
	L = int32(uint32(ik) >> 1)
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao+L<<2)))
	il = L << 1
	im = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if im < il {
		bH = L
		goto n
	}
	N = il
	bF = L
	in = im
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(f+dj<<2))))
	if in <= N {
		O = N
		goto o
	}
	ip = N | 1
	bG = 2
	iq = *(*int32)(unsafe.Add(a, uint32(ao+ip<<(uint(bG)%32))))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(f+iq<<(uint(bG)%32)))))
	is = *(*int32)(unsafe.Add(a, uint32(ao+N<<(uint(bG)%32))))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(f+is<<(uint(bG)%32)))))
	if uint32(it) <= uint32(ir) {
		goto bT
	}
bU:
	O = ip
o:
	iu = 2
	dk = *(*int32)(unsafe.Add(a, uint32(ao+O<<(uint(iu)%32))))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(f+dk<<(uint(iu)%32)))))
	if uint32(io) < uint32(iv) {
		goto bV
	}
	if iv != io {
		goto M
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(bE+dj))))
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(dk+bE))))
	if uint32(tb) < uint32(ta) {
		goto M
	}
	bH = bF
n:
	*(*int32)(unsafe.Add(a, uint32(ao+bH<<2))) = dj
	iy = 1
	if iy < L {
		L = L - iy
		goto bR
	}
	s = l0 + 5208
	n = l0 + 2908
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	bI = tc
	C = df
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	iA = bI - iz
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = iA
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bJ = *(*int32)(unsafe.Add(a, uint32(n+bI<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bJ
	if bI < 3 {
		bM = iz
		goto p
	}
	iB = 2
	P = iB
	bK = 1
	iC = iA
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(f+bJ<<(uint(iB)%32)))))
	if iC <= P {
		Q = P
		goto q
	}
	iE = P | 1
	bL = 2
	iF = *(*int32)(unsafe.Add(a, uint32(n+iE<<(uint(bL)%32))))
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(f+iF<<(uint(bL)%32)))))
	iH = *(*int32)(unsafe.Add(a, uint32(n+P<<(uint(bL)%32))))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(f+iH<<(uint(bL)%32)))))
	if uint32(iI) <= uint32(iG) {
		goto bY
	}
bZ:
	Q = iE
q:
	iJ = 2
	dm = *(*int32)(unsafe.Add(a, uint32(n+Q<<(uint(iJ)%32))))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(f+dm<<(uint(iJ)%32)))))
	if uint32(iD) < uint32(iK) {
		goto b0
	}
	if iK != iD {
		goto N
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ))))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(dm+s))))
	if uint32(tg) < uint32(tf) {
		goto N
	}
	bM = bK
p:
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(n+bM<<(uint(ap)%32)))) = bJ
	th = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	iN = 1
	iO = th - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = iO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+iO<<(uint(ap)%32)))) = dl
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	iP = ti - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = iP
	*(*int32)(unsafe.Add(a, uint32(n+iP<<(uint(ap)%32)))) = dn
	iQ = f + C<<(uint(ap)%32)
	iR = f + dn<<(uint(ap)%32)
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	iS = f + dl<<(uint(ap)%32)
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	tl = tj + tk
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(tl)
	iT = C + s
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(s+dl))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dn+s))))
	if uint32(iV) < uint32(iU) {
		goto b1
	}
	iW = iV
b2:
	iX = 1
	tm = iW + iX
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(tm)
	*(*uint16)(unsafe.Add(a, uint32(iR)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(iS)+2)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = C
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if iY < 2 {
		bP = iX
		goto r
	}
	R = 2
	bN = 1
	iZ = iY
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	if iZ <= R {
		S = R
		goto s
	}
	i1 = R | 1
	bO = 2
	i2 = *(*int32)(unsafe.Add(a, uint32(n+i1<<(uint(bO)%32))))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i2<<(uint(bO)%32)))))
	i4 = *(*int32)(unsafe.Add(a, uint32(n+R<<(uint(bO)%32))))
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i4<<(uint(bO)%32)))))
	if uint32(i5) <= uint32(i3) {
		goto b4
	}
b5:
	S = i1
s:
	i6 = 2
	do = *(*int32)(unsafe.Add(a, uint32(n+S<<(uint(i6)%32))))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+do<<(uint(i6)%32)))))
	if uint32(i0) < uint32(i7) {
		goto b6
	}
	if i7 != i0 {
		goto O
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(s+do))))
	if uint32(tq) < uint32(tp) {
		goto O
	}
	bP = bN
r:
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(n+bP<<2))) = C
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if ja < jb {
		bI = jb
		C = C + ja
		goto bW
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	jc = tr - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = jc
	dp = 2
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+jc<<(uint(dp)%32)))) = ts
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	tt = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	je = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(am)))
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cI
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	tv = *(*int32)(unsafe.Add(a, uint32(n+tu<<(uint(dp)%32))))
	tw = 0
	*(*uint16)(unsafe.Add(a, uint32(bR+tv<<(uint(dp)%32))+2)) = uint16(tw)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if 571 < dq {
		goto t
	}
	dr = l0 + 2876
	ds = dq<<2 + l0 + 2912
	jg = 0
	jh = dq - 572
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ds)))
	ji = 2
	jj = bS << (uint(ji) % 32)
	dt = bR + jj
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+2)))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bR+tx<<(uint(ji)%32))+2)))
	ty = base.B2i32(aq <= du)
	if aq <= du {
		goto b8
	}
	bT = du + 1
b9:
	*(*uint16)(unsafe.Add(a, uint32(dt)+2)) = uint16(bT)
	if jf < bS {
		goto P
	}
	jk = 1
	jl = dr + bT<<(uint(jk)%32)
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	tA = tz + jk
	*(*uint16)(unsafe.Add(a, uint32(jl))) = uint16(tA)
	if je <= bS {
		goto ca
	}
	dv = 0
cb:
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = tC + jm*(dv+bT)
	if jd == 0 {
		goto P
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(jd+jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = tD + (dv+tE)*jm
P:
	dw = jg + ty
	jn = jh + 1
	if jn != 0 {
		ds = ds + 4
		jg = dw
		jh = jn
		goto b7
	}
	if dw == 0 {
		goto t
	}
	jo = aq << 1
	jp = dr + jo
	dx = dw
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = l0 + jo + 2878
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = dy - 2
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(dy-4))))
	if jq == 0 {
		dy = bU
		goto cd
	}
	bV = 2
	jr = 1
	tF = jq - jr
	*(*uint16)(unsafe.Add(a, uint32(bU-bV))) = uint16(tF)
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	tH = tG + bV
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(tH)
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	tJ = tI - jr
	*(*uint16)(unsafe.Add(a, uint32(jp))) = uint16(tJ)
	if bV < dx {
		dx = dx - bV
		goto cc
	}
	if aq == 0 {
		goto t
	}
	dz = 573
	ar = aq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(dr+ar<<1))))
	if js != 0 {
		goto cf
	}
	jy = dz
cg:
	jz = ar - 1
	if jz != 0 {
		dz = jy
		ar = jz
		goto ce
	}
t:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	o = 1
	jA = tN << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(jA)
	jB = (tM + jA) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(jB)
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	jC = (jB + tO) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(jC)
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	jD = (jC + tP) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(jD)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	jE = (jD + tQ) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(jE)
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	jF = (jE + tR) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(jF)
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	jG = (jF + tS) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(jG)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	jH = (jG + tT) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(jH)
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	jI = (jH + tU) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(jI)
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	jJ = (jI + tV) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(jJ)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	jK = (jJ + tW) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(jK)
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	jL = (jK + tX) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(jL)
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	jM = (tY + jL) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+26)) = uint16(jM)
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	jN = (tZ + jM) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(jN)
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	t1 = (jN + t0) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(t1)
	if 0 <= bD {
		goto ch
	}
ci:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	T = l0 + 148
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	t3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(T+dI<<2+6))) = uint16(t3)
	j7 = 0
	if j7 <= dI {
		goto cj
	}
ck:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2442)))
	bZ = l0 + 2440
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	uf = 65535
	*(*uint16)(unsafe.Add(a, uint32(bZ+dP<<2+6))) = uint16(uf)
	ko = 0
	if ko <= dP {
		goto cl
	}
cm:
	av = l0 + 2864
	dV = 0
	ur = m.G0
	j = ur - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 2461016260608
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	kF = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = -1
	dW = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	if dV < dW {
		goto cn
	}
	kL = dV
	kM = kH
co:
	kN = kL
	aw = kM
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = 1
	kP = kN + kO
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = kP
	b3 = 2
	kQ = aw + kO
	uw = base.B2i32(aw < b3)
	if aw < b3 {
		goto cq
	}
	b4 = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kP<<(uint(b3)%32)))) = b4
	kR = b4 << 2
	kS = 1
	*(*uint16)(unsafe.Add(a, uint32(g+kR))) = uint16(kS)
	ux = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+(l0+5208)))) = uint8(ux)
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = uy - kS
	if kG != 0 {
		goto cs
	}
ct:
	if aw < b3 {
		goto cu
	}
	dY = aw
cv:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if dZ < 2 {
		kN = dZ
		aw = dY
		goto cp
	}
	kT = dZ
	b5 = dY
cw:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b5
	b6 = l0 + 5208
	ax = l0 + 2908
	U = int32(uint32(kT) >> 1)
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax+U<<2)))
	kU = U << 1
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if kV < kU {
		b9 = U
		goto u
	}
	V = kU
	b7 = U
	kW = kV
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(g+d0<<2))))
	if kW <= V {
		W = V
		goto v
	}
	kY = V | 1
	b8 = 2
	kZ = *(*int32)(unsafe.Add(a, uint32(ax+kY<<(uint(b8)%32))))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(g+kZ<<(uint(b8)%32)))))
	k1 = *(*int32)(unsafe.Add(a, uint32(ax+V<<(uint(b8)%32))))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(g+k1<<(uint(b8)%32)))))
	if uint32(k2) <= uint32(k0) {
		goto cz
	}
cA:
	W = kY
v:
	k3 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(ax+W<<(uint(k3)%32))))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+d1<<(uint(k3)%32)))))
	if uint32(kX) < uint32(k4) {
		goto cB
	}
	if k4 != kX {
		goto Q
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(b6+d0))))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(d1+b6))))
	if uint32(uE) < uint32(uD) {
		goto Q
	}
	b9 = b7
u:
	*(*int32)(unsafe.Add(a, uint32(ax+b9<<2))) = d0
	k7 = 1
	if k7 < U {
		U = U - k7
		goto cx
	}
	v = l0 + 5208
	p = l0 + 2908
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	ca = uF
	D = dW
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = 1
	k9 = ca - k8
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = k9
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	cb = *(*int32)(unsafe.Add(a, uint32(p+ca<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = cb
	if ca < 3 {
		ce = k8
		goto w
	}
	la = 2
	X = la
	cc = 1
	lb = k9
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(g+cb<<(uint(la)%32)))))
	if lb <= X {
		Y = X
		goto x
	}
	ld = X | 1
	cd = 2
	le = *(*int32)(unsafe.Add(a, uint32(p+ld<<(uint(cd)%32))))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(g+le<<(uint(cd)%32)))))
	lg = *(*int32)(unsafe.Add(a, uint32(p+X<<(uint(cd)%32))))
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(g+lg<<(uint(cd)%32)))))
	if uint32(lh) <= uint32(lf) {
		goto cE
	}
cF:
	Y = ld
x:
	li = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(p+Y<<(uint(li)%32))))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(g+d3<<(uint(li)%32)))))
	if uint32(lc) < uint32(lj) {
		goto cG
	}
	if lj != lc {
		goto R
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(v+cb))))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(d3+v))))
	if uint32(uJ) < uint32(uI) {
		goto R
	}
	ce = cc
w:
	ay = 2
	*(*int32)(unsafe.Add(a, uint32(p+ce<<(uint(ay)%32)))) = cb
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	lm = 1
	ln = uK - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = ln
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+ln<<(uint(ay)%32)))) = d2
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	lo = uL - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = lo
	*(*int32)(unsafe.Add(a, uint32(p+lo<<(uint(ay)%32)))) = d4
	lp = g + D<<(uint(ay)%32)
	lq = g + d4<<(uint(ay)%32)
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(lq))))
	lr = g + d2<<(uint(ay)%32)
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(lr))))
	uO = uM + uN
	*(*uint16)(unsafe.Add(a, uint32(lp))) = uint16(uO)
	ls = D + v
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(v+d2))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d4+v))))
	if uint32(lu) < uint32(lt) {
		goto cH
	}
	lv = lu
cI:
	lw = 1
	uP = lv + lw
	*(*uint8)(unsafe.Add(a, uint32(ls))) = uint8(uP)
	*(*uint16)(unsafe.Add(a, uint32(lq)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(lr)+2)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = D
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if lx < 2 {
		ch = lw
		goto y
	}
	Z = 2
	cf = 1
	ly = lx
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(lp))))
	if ly <= Z {
		aa = Z
		goto z
	}
	lA = Z | 1
	cg = 2
	lB = *(*int32)(unsafe.Add(a, uint32(p+lA<<(uint(cg)%32))))
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(g+lB<<(uint(cg)%32)))))
	lD = *(*int32)(unsafe.Add(a, uint32(p+Z<<(uint(cg)%32))))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(g+lD<<(uint(cg)%32)))))
	if uint32(lE) <= uint32(lC) {
		goto cK
	}
cL:
	aa = lA
z:
	lF = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(p+aa<<(uint(lF)%32))))
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(g+d5<<(uint(lF)%32)))))
	if uint32(lz) < uint32(lG) {
		goto cM
	}
	if lG != lz {
		goto S
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(v+d5))))
	if uint32(uT) < uint32(uS) {
		goto S
	}
	ch = cf
y:
	lJ = 1
	*(*int32)(unsafe.Add(a, uint32(p+ch<<2))) = D
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if lJ < lK {
		ca = lK
		D = D + lJ
		goto cC
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	lL = uU - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = lL
	d6 = 2
	uV = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+lL<<(uint(d6)%32)))) = uV
	ci = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(ci)))
	uW = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(av)))
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cJ
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	uY = *(*int32)(unsafe.Add(a, uint32(p+uX<<(uint(d6)%32))))
	uZ = 0
	*(*uint16)(unsafe.Add(a, uint32(cj+uY<<(uint(d6)%32))+2)) = uint16(uZ)
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if 571 < d7 {
		goto A
	}
	d8 = l0 + 2876
	d9 = d7<<2 + l0 + 2912
	lP = 0
	lQ = d7 - 572
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d9)))
	lR = 2
	lS = ck << (uint(lR) % 32)
	ea = cj + lS
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(ea)+2)))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(cj+u0<<(uint(lR)%32))+2)))
	u1 = base.B2i32(az <= eb)
	if az <= eb {
		goto cO
	}
	cl = eb + 1
cP:
	*(*uint16)(unsafe.Add(a, uint32(ea)+2)) = uint16(cl)
	if lO < ck {
		goto T
	}
	lT = 1
	lU = d8 + cl<<(uint(lT)%32)
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	u3 = u2 + lT
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(u3)
	if lN <= ck {
		goto cQ
	}
	ec = 0
cR:
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = u5 + lV*(ec+cl)
	if lM == 0 {
		goto T
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(lM+lS)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = u6 + (ec+u7)*lV
T:
	ed = lP + u1
	lW = lQ + 1
	if lW != 0 {
		d9 = d9 + 4
		lP = ed
		lQ = lW
		goto cN
	}
	if ed == 0 {
		goto A
	}
	lX = az << 1
	lY = d8 + lX
	ee = ed
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = l0 + lX + 2878
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = ef - 2
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(ef-4))))
	if lZ == 0 {
		ef = cm
		goto cT
	}
	cn = 2
	l4 = 1
	u8 = lZ - l4
	*(*uint16)(unsafe.Add(a, uint32(cm-cn))) = uint16(u8)
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	va = u9 + cn
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(va)
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	vc = vb - l4
	*(*uint16)(unsafe.Add(a, uint32(lY))) = uint16(vc)
	if cn < ee {
		ee = ee - cn
		goto cS
	}
	if az == 0 {
		goto A
	}
	eg = 573
	aA = az
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+aA<<1))))
	if l5 != 0 {
		goto cV
	}
	mb = eg
cW:
	mc = aA - 1
	if mc != 0 {
		eg = mb
		aA = mc
		goto cU
	}
A:
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	q = 1
	md = vg << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(md)
	me = (vf + md) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(me)
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	mf = (me + vh) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(mf)
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	mg = (mf + vi) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(mg)
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	mh = (mg + vj) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(mh)
	vk = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	mi = (mh + vk) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(mi)
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	mj = (mi + vl) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(mj)
	vm = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	mk = (mj + vm) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(mk)
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ml = (mk + vn) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(ml)
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	mm = (ml + vo) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(mm)
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	mn = (mm + vp) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+22)) = uint16(mn)
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	mo = (mn + vq) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(mo)
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	mp = (vr + mo) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+26)) = uint16(mp)
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	mq = (vs + mp) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(mq)
	vt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	vu = (mq + vt) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(vu)
	if 0 <= b5 {
		goto cX
	}
cY:
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2746)))
	if vx != 0 {
		d = 18
		goto a
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2690)))
	if vy != 0 {
		d = 17
		goto a
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2742)))
	if vz != 0 {
		d = 16
		goto a
	}
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2694)))
	if vA != 0 {
		d = 15
		goto a
	}
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2738)))
	if vB != 0 {
		d = 14
		goto a
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2698)))
	if vC != 0 {
		d = 13
		goto a
	}
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2734)))
	if vD != 0 {
		d = 12
		goto a
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2702)))
	if vE != 0 {
		d = 11
		goto a
	}
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2730)))
	if vF != 0 {
		d = 10
		goto a
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2706)))
	if vG != 0 {
		d = 9
		goto a
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2726)))
	if vH != 0 {
		d = 8
		goto a
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2710)))
	if vI != 0 {
		d = 7
		goto a
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2722)))
	if vJ != 0 {
		d = 6
		goto a
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2714)))
	if vK != 0 {
		d = 5
		goto a
	}
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2718)))
	if vL != 0 {
		d = 4
		goto a
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2686)))
	if vM != 0 {
		goto cZ
	}
	mK = 2
c0:
	d = mK
a:
	eo = 3
	mL = vw + d*eo
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = mL + 17
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	ep = int32(uint32(vN+10) >> (uint(eo) % 32))
	mM = int32(uint32(mL+27) >> (uint(eo) % 32))
	if uint32(ep) <= uint32(mM) {
		er = ep
		goto E
	}
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if vO == 4 {
		er = ep
		goto E
	}
	if uint32(A+4) <= uint32(mM) {
		goto c1
	}
	mN = 0
c2:
	if mN != 0 {
		goto Y
	}
	eq = l3 + 4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if cq < 14 {
		goto aK
	}
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	mO = int32(int64(vP) | int64(eq<<(uint(cq)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(mO)
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mP + mQ
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mP+vQ))) = uint8(mO)
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mR + mQ
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(mR+vR))) = uint8(vS)
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	eM = int32(uint32(eq&65535) >> (uint(16-mS) % 32))
	aD = mS - 13
	goto H
a3:
	a6 = -201342849
	a7 = fZ
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6&1 == 0 {
		goto U
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a7+148))))
	if rK == 0 {
		goto U
	}
	a9 = 0
B:
	*(*int32)(unsafe.Add(a, uint32(f0)+44)) = a9
	goto a4
c4:
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+184)))
	if rM != 0 {
		goto b
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+188)))
	if rN != 0 {
		goto b
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if rO != 0 {
		goto b
	}
	cK = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = l0 + cK
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(a8+276))))
	if rP != 0 {
		goto b
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(a8+280))))
	if rQ != 0 {
		goto b
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(a8+284))))
	if rR != 0 {
		goto b
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(a8+288))))
	if rS != 0 {
		goto b
	}
	f2 = cK + 16
	if f2 != 896 {
		cK = f2
		goto c5
	}
	a9 = 0
	goto B
U:
	if a6&2 == 0 {
		goto c6
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a7+152))))
	if rL != 0 {
		a9 = 0
		goto B
	}
c6:
	f1 = a7 + 8
	if f1 != 128 {
		a6 = int32(uint32(a6) >> 2)
		a7 = f1
		goto c3
	}
	goto c4
b:
	a9 = 1
	goto B
a5:
	aS = cL
	ba = e
	f6 = f5
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if rU != 0 {
		goto c8
	}
	rX = 0
	*(*uint16)(unsafe.Add(a, uint32(ba+2))) = uint16(rX)
	bb = f6
c9:
	f8 = aS + 1
	if cM != f8 {
		aS = f8
		ba = ba + 4
		f6 = bb
		goto c7
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if 1 < cN {
		gh = cN
		be = bb
		goto be
	}
	f9 = cN
	ga = bb
	goto a6
c8:
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	f7 = rV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = f7
	*(*int32)(unsafe.Add(a, uint32(l0+2908+f7<<2))) = aS
	rW = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+(l0+5208)))) = uint8(rW)
	bb = aS
	goto c9
a8:
	bd = ge
	goto a9
ba:
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(f4+gf)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = r1 - r2
	goto bb
bc:
	cO = ge
	goto bd
da:
	bi = G
	goto g
bh:
	if gp != gr {
		G = F
		goto h
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(gn+bf))))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+gq))))
	if uint32(r4) < uint32(r3) {
		G = F
		goto h
	}
	goto bi
bj:
	bi = bg
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(ah+bg<<2))) = cR
	gu = G << 1
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if gu <= gv {
		F = gu
		bg = G
		gk = gv
		goto bg
	}
	goto da
db:
	bn = I
	goto i
bm:
	if gE != gG {
		I = H
		goto j
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(gD+r))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+gF))))
	if uint32(r9) < uint32(r8) {
		I = H
		goto j
	}
	goto bn
bo:
	bn = bl
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(k+bl<<2))) = cT
	gJ = I << 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if gJ <= gK {
		H = gJ
		bl = I
		gA = gK
		goto bl
	}
	goto db
bp:
	gU = gS
	goto bq
dc:
	bq = K
	goto k
bs:
	if g1 != g3 {
		K = J
		goto l
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(r+g0))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(r+g2))))
	if uint32(sj) < uint32(si) {
		K = J
		goto l
	}
	goto bt
bu:
	bq = bo
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(k+bo<<2))) = cV
	g6 = K << 1
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if g6 <= g7 {
		J = g6
		bo = K
		gX = g7
		goto br
	}
	goto dc
bw:
	bu = aj
	goto bx
by:
	sw = *(*int32)(unsafe.Add(a, uint32(so+(bt-hc)<<2)))
	c2 = sw
	goto bz
bD:
	c7 = c6
	hr = hq
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = l0 + 2904 + c7<<2
	hs = c7
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = hs - 1
	ht = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hd < ht {
		c8 = c8 - 4
		hs = c9
		goto de
	}
	da = bs + ht<<2
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(da)+2)))
	if hu != ak {
		goto df
	}
dg:
	hv = hr - 1
	if hv != 0 {
		c7 = c9
		hr = hv
		goto dd
	}
	hw = c9
	goto bE
df:
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = sF + sG*(ak-hu)
	*(*uint16)(unsafe.Add(a, uint32(da)+2)) = uint16(ak)
	goto dg
bF:
	bx = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = e + bx<<2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(hM)+2)))
	if aT != 0 {
		goto di
	}
dj:
	if bx != be {
		bx = bx + 1
		goto dh
	}
	goto bG
di:
	hN = 1
	hO = h + aT<<(uint(hN)%32)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(hO))))
	sX = db + hN
	*(*uint16)(unsafe.Add(a, uint32(hO))) = uint16(sX)
	hP = aT & 3
	hQ = 0
	if 4 <= uint32(aT) {
		goto dk
	}
	hY = db
	hZ = hQ
dl:
	dd = hY
	h0 = hZ
	h1 = hP
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	h2 = h0 | dd&by
	h3 = h1 - by
	if h3 != 0 {
		dd = int32(uint32(dd) >> (uint(by) % 32))
		h0 = h2 << (uint(by) % 32)
		h1 = h3
		goto dm
	}
	h4 = h2
dn:
	*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(h4)
	goto dj
dk:
	hR = aT & 65532
	al = db
	hS = hQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	dc = 2
	hT = int32(uint32(al)>>3)&aU | (int32(uint32(al)>>(uint(dc)%32))&aU|(al&dc|(hS|al&aU)<<(uint(dc)%32)))<<(uint(aU)%32)
	hU = hT << (uint(aU) % 32)
	hV = 4
	hW = int32(uint32(al) >> (uint(hV) % 32))
	hX = hR - hV
	if hX != 0 {
		hR = hX
		al = hW
		hS = hU
		goto do
	}
	if hP == 0 {
		h4 = hT
		goto dn
	}
	hY = hW
	hZ = hU
	goto dl
bH:
	aV = de
	bz = f
	h8 = h7
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if sZ != 0 {
		goto dq
	}
	s2 = 0
	*(*uint16)(unsafe.Add(a, uint32(bz+2))) = uint16(s2)
	bA = h8
dr:
	ia = aV + 1
	if df != ia {
		aV = ia
		bz = bz + 4
		h8 = bA
		goto dp
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if 1 < dg {
		ik = dg
		bD = bA
		goto bQ
	}
	ib = dg
	ic = bA
	goto bI
dq:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	h9 = s0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = h9
	*(*int32)(unsafe.Add(a, uint32(l0+2908+h9<<2))) = aV
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+(l0+5208)))) = uint8(s1)
	bA = aV
	goto dr
bK:
	bC = ih
	goto bL
bM:
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+ii)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = s6 - s7
	goto bN
bO:
	dh = ih
	goto bP
ds:
	bH = O
	goto n
bT:
	if ir != it {
		O = N
		goto o
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(iq+bE))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+is))))
	if uint32(s9) < uint32(s8) {
		O = N
		goto o
	}
	goto bU
bV:
	bH = bF
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(ao+bF<<2))) = dk
	iw = O << 1
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if iw <= ix {
		N = iw
		bF = O
		in = ix
		goto bS
	}
	goto ds
dt:
	bM = Q
	goto p
bY:
	if iG != iI {
		Q = P
		goto q
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(iF+s))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(s+iH))))
	if uint32(te) < uint32(td) {
		Q = P
		goto q
	}
	goto bZ
b0:
	bM = bK
	goto p
N:
	*(*int32)(unsafe.Add(a, uint32(n+bK<<2))) = dm
	iL = Q << 1
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if iL <= iM {
		P = iL
		bK = Q
		iC = iM
		goto bX
	}
	goto dt
b1:
	iW = iU
	goto b2
du:
	bP = S
	goto r
b4:
	if i3 != i5 {
		S = R
		goto s
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(s+i2))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(s+i4))))
	if uint32(to) < uint32(tn) {
		S = R
		goto s
	}
	goto b5
b6:
	bP = bN
	goto r
O:
	*(*int32)(unsafe.Add(a, uint32(n+bN<<2))) = do
	i8 = S << 1
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if i8 <= i9 {
		R = i8
		bN = S
		iZ = i9
		goto b3
	}
	goto du
b8:
	bT = aq
	goto b9
ca:
	tB = *(*int32)(unsafe.Add(a, uint32(tt+(bS-je)<<2)))
	dv = tB
	goto cb
cf:
	dA = dz
	jt = js
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = l0 + 2904 + dA<<2
	ju = dA
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = ju - 1
	jv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if jf < jv {
		dB = dB - 4
		ju = dC
		goto dw
	}
	dD = bR + jv<<2
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(dD)+2)))
	if jw != ar {
		goto dx
	}
dy:
	jx = jt - 1
	if jx != 0 {
		dA = dC
		jt = jx
		goto dv
	}
	jy = dC
	goto cg
dx:
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = tK + tL*(ar-jw)
	*(*uint16)(unsafe.Add(a, uint32(dD)+2)) = uint16(ar)
	goto dy
ch:
	bW = 0
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = f + bW<<2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(jO)+2)))
	if aW != 0 {
		goto dA
	}
dB:
	if bW != bD {
		bW = bW + 1
		goto dz
	}
	goto ci
dA:
	jP = 1
	jQ = i + aW<<(uint(jP)%32)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jQ))))
	t2 = dE + jP
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(t2)
	jR = aW & 3
	jS = 0
	if 4 <= uint32(aW) {
		goto dC
	}
	j0 = dE
	j1 = jS
dD:
	dG = j0
	j2 = j1
	j3 = jR
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1
	j4 = j2 | dG&bX
	j5 = j3 - bX
	if j5 != 0 {
		dG = int32(uint32(dG) >> (uint(bX) % 32))
		j2 = j4 << (uint(bX) % 32)
		j3 = j5
		goto dE
	}
	j6 = j4
dF:
	*(*uint16)(unsafe.Add(a, uint32(jO))) = uint16(j6)
	goto dB
dC:
	jT = aW & 65532
	as = dE
	jU = jS
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	dF = 2
	jV = int32(uint32(as)>>3)&aX | (int32(uint32(as)>>(uint(dF)%32))&aX|(as&dF|(jU|as&aX)<<(uint(dF)%32)))<<(uint(aX)%32)
	jW = jV << (uint(aX) % 32)
	jX = 4
	jY = int32(uint32(as) >> (uint(jX) % 32))
	jZ = jT - jX
	if jZ != 0 {
		jT = jZ
		as = jY
		jU = jW
		goto dG
	}
	if jR == 0 {
		j6 = jV
		goto dF
	}
	j0 = jY
	j1 = jW
	goto dD
cj:
	if dH != 0 {
		goto dH
	}
	j8 = 138
dI:
	if dH != 0 {
		goto dJ
	}
	j9 = 3
dK:
	ka = l0 + 2684
	t = dH
	dJ = j7
	dK = l0 + 154
	dL = -1
	dM = j9
	dN = j8
	kb = dI + 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	bY = dJ + 1
	if base.B2i32(t != at)|base.B2i32(dN <= bY) == 0 {
		goto dM
	}
	if bY < dM {
		goto dN
	}
	if t != 0 {
		goto dO
	}
	if dJ <= 9 {
		goto dP
	}
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	ud = uc + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(ud)
C:
	ke = 0
	if at == ke {
		goto dQ
	}
	ue = base.B2i32(at == t)
	if at == t {
		goto dR
	}
	kf = 4
dS:
	if at == t {
		goto dT
	}
	kg = 7
dU:
	kh = kf
	ki = kg
dV:
	kj = ke
	kk = t
	kl = kh
	km = ki
dW:
	kn = kb - 1
	if kn != 0 {
		t = at
		dJ = kj
		dK = dK + 4
		dL = kk
		dM = kl
		dN = km
		kb = kn
		goto dL
	}
	goto ck
dH:
	j8 = 7
	goto dI
dJ:
	j9 = 4
	goto dK
dM:
	kj = bY
	kk = dL
	kl = dM
	km = dN
	goto dW
dN:
	kc = ka + t<<2
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	t5 = t4 + bY
	*(*uint16)(unsafe.Add(a, uint32(kc))) = uint16(t5)
	goto C
dO:
	if t != dL {
		goto dX
	}
dY:
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	t9 = t8 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(t9)
	goto C
dX:
	kd = ka + t<<2
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(kd))))
	t7 = t6 + 1
	*(*uint16)(unsafe.Add(a, uint32(kd))) = uint16(t7)
	goto dY
dP:
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	ub = ua + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(ub)
	goto C
dQ:
	kh = 3
	ki = 138
	goto dV
dR:
	kf = 3
	goto dS
dT:
	kg = 6
	goto dU
cl:
	if dO != 0 {
		goto dZ
	}
	kp = 138
d0:
	if dO != 0 {
		goto d1
	}
	kq = 3
d2:
	kr = l0 + 2684
	u = dO
	dQ = ko
	dR = l0 + 2446
	dS = -1
	dT = kq
	dU = kp
	ks = dP + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	b0 = dQ + 1
	if base.B2i32(u != au)|base.B2i32(dU <= b0) == 0 {
		goto d4
	}
	if b0 < dT {
		goto d5
	}
	if u != 0 {
		goto d6
	}
	if dQ <= 9 {
		goto d7
	}
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	up = uo + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(up)
D:
	kv = 0
	if au == kv {
		goto d8
	}
	uq = base.B2i32(au == u)
	if au == u {
		goto d9
	}
	kw = 4
ea:
	if au == u {
		goto eb
	}
	kx = 7
ec:
	ky = kw
	kz = kx
ed:
	kA = kv
	kB = u
	kC = ky
	kD = kz
ee:
	kE = ks - 1
	if kE != 0 {
		u = au
		dQ = kA
		dR = dR + 4
		dS = kB
		dT = kC
		dU = kD
		ks = kE
		goto d3
	}
	goto cm
dZ:
	kp = 7
	goto d0
d1:
	kq = 4
	goto d2
d4:
	kA = b0
	kB = dS
	kC = dT
	kD = dU
	goto ee
d5:
	kt = kr + u<<2
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	uh = ug + b0
	*(*uint16)(unsafe.Add(a, uint32(kt))) = uint16(uh)
	goto D
d6:
	if u != dS {
		goto ef
	}
eg:
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	ul = uk + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(ul)
	goto D
ef:
	ku = kr + u<<2
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(ku))))
	uj = ui + 1
	*(*uint16)(unsafe.Add(a, uint32(ku))) = uint16(uj)
	goto eg
d7:
	um = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	un = um + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(un)
	goto D
d8:
	ky = 3
	kz = 138
	goto ed
d9:
	kw = 3
	goto ea
eb:
	kx = 6
	goto ec
cn:
	aY = dV
	b1 = g
	kI = kH
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	us = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if us != 0 {
		goto ei
	}
	uv = 0
	*(*uint16)(unsafe.Add(a, uint32(b1+2))) = uint16(uv)
	b2 = kI
ej:
	kK = aY + 1
	if dW != kK {
		aY = kK
		b1 = b1 + 4
		kI = b2
		goto eh
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if 1 < dX {
		kT = dX
		b5 = b2
		goto cw
	}
	kL = dX
	kM = b2
	goto co
ei:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	kJ = ut + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = kJ
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kJ<<2))) = aY
	uu = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+(l0+5208)))) = uint8(uu)
	b2 = aY
	goto ej
cq:
	b4 = kQ
	goto cr
cs:
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(kG+kR)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = uz - uA
	goto ct
cu:
	dY = kQ
	goto cv
ek:
	b9 = W
	goto u
cz:
	if k0 != k2 {
		W = V
		goto v
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+b6))))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(b6+k1))))
	if uint32(uC) < uint32(uB) {
		W = V
		goto v
	}
	goto cA
cB:
	b9 = b7
	goto u
Q:
	*(*int32)(unsafe.Add(a, uint32(ax+b7<<2))) = d1
	k5 = W << 1
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if k5 <= k6 {
		V = k5
		b7 = W
		kW = k6
		goto cy
	}
	goto ek
el:
	ce = Y
	goto w
cE:
	if lf != lh {
		Y = X
		goto x
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(le+v))))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(v+lg))))
	if uint32(uH) < uint32(uG) {
		Y = X
		goto x
	}
	goto cF
cG:
	ce = cc
	goto w
R:
	*(*int32)(unsafe.Add(a, uint32(p+cc<<2))) = d3
	lk = Y << 1
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if lk <= ll {
		X = lk
		cc = Y
		lb = ll
		goto cD
	}
	goto el
cH:
	lv = lt
	goto cI
em:
	ch = aa
	goto y
cK:
	if lC != lE {
		aa = Z
		goto z
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+lB))))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(v+lD))))
	if uint32(uR) < uint32(uQ) {
		aa = Z
		goto z
	}
	goto cL
cM:
	ch = cf
	goto y
S:
	*(*int32)(unsafe.Add(a, uint32(p+cf<<2))) = d5
	lH = aa << 1
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if lH <= lI {
		Z = lH
		cf = aa
		ly = lI
		goto cJ
	}
	goto em
cO:
	cl = az
	goto cP
cQ:
	u4 = *(*int32)(unsafe.Add(a, uint32(uW+(ck-lN)<<2)))
	ec = u4
	goto cR
cV:
	eh = eg
	l6 = l5
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = l0 + 2904 + eh<<2
	l7 = eh
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = l7 - 1
	l8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if lO < l8 {
		ei = ei - 4
		l7 = ej
		goto eo
	}
	ek = cj + l8<<2
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+2)))
	if l9 != aA {
		goto ep
	}
eq:
	ma = l6 - 1
	if ma != 0 {
		eh = ej
		l6 = ma
		goto en
	}
	mb = ej
	goto cW
ep:
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = vd + ve*(aA-l9)
	*(*uint16)(unsafe.Add(a, uint32(ek)+2)) = uint16(aA)
	goto eq
cX:
	co = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = g + co<<2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(mr)+2)))
	if aZ != 0 {
		goto es
	}
et:
	if co != b5 {
		co = co + 1
		goto er
	}
	goto cY
es:
	ms = 1
	mt = j + aZ<<(uint(ms)%32)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(mt))))
	vv = el + ms
	*(*uint16)(unsafe.Add(a, uint32(mt))) = uint16(vv)
	mu = aZ & 3
	mv = 0
	if 4 <= uint32(aZ) {
		goto eu
	}
	mD = el
	mE = mv
ev:
	en = mD
	mF = mE
	mG = mu
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 1
	mH = mF | en&cp
	mI = mG - cp
	if mI != 0 {
		en = int32(uint32(en) >> (uint(cp) % 32))
		mF = mH << (uint(cp) % 32)
		mG = mI
		goto ew
	}
	mJ = mH
ex:
	*(*uint16)(unsafe.Add(a, uint32(mr))) = uint16(mJ)
	goto et
eu:
	mw = aZ & 65532
	aB = el
	mx = mv
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	em = 2
	my = int32(uint32(aB)>>3)&a0 | (int32(uint32(aB)>>(uint(em)%32))&a0|(aB&em|(mx|aB&a0)<<(uint(em)%32)))<<(uint(a0)%32)
	mz = my << (uint(a0) % 32)
	mA = 4
	mB = int32(uint32(aB) >> (uint(mA) % 32))
	mC = mw - mA
	if mC != 0 {
		mw = mC
		aB = mB
		mx = mz
		goto ey
	}
	if mu == 0 {
		mJ = my
		goto ex
	}
	mD = mB
	mE = mz
	goto ev
cZ:
	mK = 3
	goto c0
c1:
	mN = l1
	goto c2
Z:
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	mT = int32(int64(vT) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mU + mV
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mU+vU))) = uint8(mT)
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mW + mV
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(mW+vV))) = uint8(vW)
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	mY = int32(uint32(l3&65535) >> (uint(16-mX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(mY)
	es = mY
	cs = mX - 13
	goto aa
ab:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m0 + m1
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m0+vY))) = uint8(es)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m2 + m1
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(m2+vZ))) = uint8(v0)
	goto F
ac:
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, v9+wa, l1, A)
	goto ad
aL:
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	nb = int32(int64(wc) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nc + nd
	wd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nc+wd))) = uint8(nb)
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ne + nd
	we = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(ne+we))) = uint8(wf)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	wg = int32(uint32(et&65535) >> (uint(16-nf) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(wg)
	ng = nf - 13
	goto aM
aN:
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	cy = wl
	goto a0
aP:
	nj = ev << 2
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[62]))))
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[63]))))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	nl = int32(int64(wn) | int64(nk<<(uint(ey)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nl)
	if !(16-ex < ey) {
		a1 = ex + ey
		goto f
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nm + nn
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nm+wo))) = uint8(nl)
	no = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = no + nn
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(no+wp))) = uint8(wq)
	np = 16
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	wr = int32(uint32(nk) >> (uint(np-nq) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(wr)
	a1 = ex + nq - np
	goto f
aQ:
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nt + nu
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nt+wt))) = uint8(eB)
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nv + nu
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(nv+wu))) = uint8(wv)
	nw = 16
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	ny = int32(uint32(ns) >> (uint(nw-nx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(ny)
	cv = ny
	ab = ez + nx - nw
	goto aR
aS:
	ww = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[64])))
	eC = ev - ww
	eD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[65])))
	if 16-eD < ab {
		goto ez
	}
	nG = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nG)
	nH = nG
	eE = ab + eD
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = eE
	cw = eE
	nI = nH
	goto aT
ez:
	nz = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nz)
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nA + nB
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nA+wx))) = uint8(nz)
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nC + nB
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(nC+wy))) = uint8(wz)
	nD = 16
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	nF = int32(uint32(eC&65535) >> (uint(nD-nE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nF)
	nH = nF
	eE = nE + eD - nD
	goto eA
aU:
	nJ = eF + 11139968
	goto aV
aW:
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nM + nN
	wA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nM+wA))) = uint8(eH)
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nO + nN
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(nO+wB))) = uint8(wC)
	nP = 16
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	nR = int32(uint32(nL) >> (uint(nP-nQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nR)
	eI = nR
	ac = nQ + eG - nP
	goto aX
aZ:
	nS = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(nS)
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nT + nU
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nT+wE))) = uint8(nS)
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nV + nU
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(nV+wF))) = uint8(wG)
	nW = 16
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	wH = int32(uint32(eJ&65535) >> (uint(nW-nX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(wH)
	a1 = nX + eK - nW
	goto f
a1:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n2 + n3
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n2+wL))) = uint8(n1)
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n4 + n3
	wM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(n4+wM))) = uint8(wN)
	n5 = 16
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	wO = int32(uint32(n0) >> (uint(n5-n6) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(wO)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = n6 + eL - n5
	goto a2
ah:
	n7 = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(n7)
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n8 + n9
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n8+wQ))) = uint8(n7)
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oa + n9
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(oa+wR))) = uint8(wS)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	eP = int32(uint32(eO&65535) >> (uint(16-ob) % 32))
	aE = ob - 11
	goto ai
aj:
	oc = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(oc)
	od = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = od + oe
	wT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(od+wT))) = uint8(oc)
	of = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = of + oe
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(of+wU))) = uint8(wV)
	og = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	eQ = int32(uint32(a2&65535) >> (uint(16-og) % 32))
	aF = og - 11
	goto ak
al:
	oh = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(oh)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oi + oj
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oi+wW))) = uint8(oh)
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ok + oj
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(ok+wX))) = uint8(wY)
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	om = int32(uint32(eR&65535) >> (uint(16-ol) % 32))
	eS = ol - 12
	goto am
ao:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = op + oq
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(op+w0))) = uint8(eU)
	or = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = or + oq
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(or+w1))) = uint8(w2)
	os = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	ot = int32(uint32(oo) >> (uint(16-os) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(ot)
	ou = ot
	eV = os - 13
	goto ap
aq:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if eX != 0 {
		goto eB
	}
	ow = 3
eC:
	if eX != 0 {
		goto eD
	}
	ox = 138
eE:
	oy = l0 + 2684
	eY = ow
	aG = eW
	eZ = ox
	e0 = -1
	w = eX
	e1 = eW
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = 1
	oA = e1 + oz
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(T+oA<<2)+2)))
	a3 = aG + oz
	if base.B2i32(w != aH)|base.B2i32(eZ <= a3) == 0 {
		goto eG
	}
	if a3 < eY {
		goto eH
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if w != 0 {
		goto eI
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	if aG <= 9 {
		goto eJ
	}
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fe = int32(int64(o5) | int64(ph<<(uint(x)%32)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-ff < x {
		goto eK
	}
	aK = ff + x
	fg = fe
eL:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aK
	fh = aG + 65526
	if 10 <= aK {
		goto eM
	}
	xC = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xC)
	aL = aK + 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aL
eN:
	ps = 0
	if aH == ps {
		goto eO
	}
	xD = base.B2i32(w == aH)
	if w == aH {
		goto eP
	}
	pt = 7
eQ:
	if w == aH {
		goto eR
	}
	pu = 4
eS:
	pv = pt
	pw = pu
eT:
	px = pw
	py = ps
	pz = pv
	pA = w
eU:
	if eN != e1 {
		eY = px
		aG = py
		eZ = pz
		e0 = pA
		w = aH
		e1 = oA
		goto eF
	}
	goto ar
eB:
	ow = 4
	goto eC
eD:
	ox = 7
	goto eE
eG:
	px = eY
	py = a3
	pz = eZ
	pA = e0
	goto eU
eH:
	oB = oy + w<<2
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	oC = a3
	cA = w3
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	oE = int32(int64(w4) | int64(oD<<(uint(cA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(oE)
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(oB)+2)))
	if 16-e2 < cA {
		goto eW
	}
	e3 = e2 + cA
eX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = e3
	oK = oC - 1
	if oK != 0 {
		oC = oK
		cA = e3
		goto eV
	}
	goto eN
eW:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF + oG
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oF+w5))) = uint8(oE)
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oH + oG
	w6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(oH+w6))) = uint8(w7)
	oI = 16
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	w8 = int32(uint32(oD) >> (uint(oI-oJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(w8)
	e3 = e2 + oJ - oI
	goto eX
eI:
	if e0 == w {
		goto eY
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	oL = oy + w<<2
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(oL))))
	oN = int32(int64(w9) | int64(oM<<(uint(x)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(oN)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(oL)+2)))
	if 16-e4 < x {
		goto eZ
	}
	e5 = e4 + x
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = e5
	oT = aG
	cB = e5
e1:
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	e6 = int32(int64(xe) | int64(oU<<(uint(cB)%32)))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-e7 < cB {
		goto e2
	}
	aI = e7 + cB
	e8 = e6
e3:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aI
	e9 = oT + 65533
	if 15 <= aI {
		goto e4
	}
	xm = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xm)
	aL = aI + 2
	goto c
eY:
	oT = a3
	cB = x
	goto e1
eZ:
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oO + oP
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oO+xa))) = uint8(oN)
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oQ + oP
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+xb))) = uint8(xc)
	oR = 16
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xd = int32(uint32(oM) >> (uint(oR-oS) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xd)
	e5 = e4 + oS - oR
	goto e0
e2:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(e6)
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oV + oW
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oV+xf))) = uint8(e6)
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oX + oW
	xg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(oX+xg))) = uint8(xh)
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	oZ = 16
	aI = e7 + oY - oZ
	e8 = int32(uint32(oU) >> (uint(oZ-oY) % 32))
	goto e3
e4:
	o0 = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o1 + o2
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o1+xi))) = uint8(o0)
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o3 + o2
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(o3+xj))) = uint8(xk)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xl = int32(uint32(e9&65535) >> (uint(16-o4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xl)
	aL = o4 - 14
	goto c
eJ:
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fa = int32(int64(o5) | int64(o6<<(uint(x)%32)))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fb < x {
		goto e5
	}
	aJ = fb + x
	fc = fa
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aJ
	fd = aG + 65534
	if 14 <= aJ {
		goto e7
	}
	xu = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xu)
	aL = aJ + 3
	goto c
e5:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fa)
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o7 + o8
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o7+xn))) = uint8(fa)
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o9 + o8
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(o9+xo))) = uint8(xp)
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	pb = 16
	aJ = fb + pa - pb
	fc = int32(uint32(o6) >> (uint(pb-pa) % 32))
	goto e6
e7:
	pc = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(pc)
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pd + pe
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pd+xq))) = uint8(pc)
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pf + pe
	xr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(pf+xr))) = uint8(xs)
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xt = int32(uint32(fd&65535) >> (uint(16-pg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xt)
	aL = pg - 13
	goto c
eK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fe)
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi + pj
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pi+xv))) = uint8(fe)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pk + pj
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(pk+xw))) = uint8(xx)
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	pm = 16
	aK = ff + pl - pm
	fg = int32(uint32(ph) >> (uint(pm-pl) % 32))
	goto eL
eM:
	pn = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(pn)
	po = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = po + pp
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(po+xy))) = uint8(pn)
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pq + pp
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(pq+xz))) = uint8(xA)
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xB = int32(uint32(fh&65535) >> (uint(16-pr) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xB)
	aL = pr - 9
	goto c
eO:
	pv = 138
	pw = 3
	goto eT
eP:
	pt = 6
	goto eQ
eR:
	pu = 3
	goto eS
as:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+2)))
	if fj != 0 {
		goto e8
	}
	pB = 3
e9:
	if fj != 0 {
		goto fa
	}
	pC = 138
fb:
	pD = l0 + 2684
	fk = pB
	aM = fi
	fl = pC
	fm = -1
	y = fj
	fn = fi
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = 1
	pF = fn + pE
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+pF<<2)+2)))
	a4 = aM + pE
	if base.B2i32(y != aN)|base.B2i32(fl <= a4) == 0 {
		goto fd
	}
	if a4 < fk {
		goto fe
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if y != 0 {
		goto ff
	}
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	if aM <= 9 {
		goto fg
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fA = int32(int64(qa) | int64(qm<<(uint(z)%32)))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fB < z {
		goto fh
	}
	aQ = fB + z
	fC = fA
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aQ
	fD = aM + 65526
	if 10 <= aQ {
		goto fj
	}
	yd = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(yd)
	aR = aQ + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aR
fk:
	qx = 0
	if aN == qx {
		goto fl
	}
	ye = base.B2i32(y == aN)
	if y == aN {
		goto fm
	}
	qy = 7
fn:
	if y == aN {
		goto fo
	}
	qz = 4
fp:
	qA = qy
	qB = qz
fq:
	qC = qB
	qD = qx
	qE = qA
	qF = y
fr:
	if a2 != fn {
		fk = qC
		aM = qD
		fl = qE
		fm = qF
		y = aN
		fn = pF
		goto fc
	}
	goto at
e8:
	pB = 4
	goto e9
fa:
	pC = 7
	goto fb
fd:
	qC = fk
	qD = a4
	qE = fl
	qF = fm
	goto fr
fe:
	pG = pD + y<<2
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	pH = a4
	cC = xE
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	pJ = int32(int64(xF) | int64(pI<<(uint(cC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(pJ)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(pG)+2)))
	if 16-fo < cC {
		goto ft
	}
	fp = fo + cC
fu:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = fp
	pP = pH - 1
	if pP != 0 {
		pH = pP
		cC = fp
		goto fs
	}
	goto fk
ft:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pK + pL
	xG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pK+xG))) = uint8(pJ)
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pM + pL
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(pM+xH))) = uint8(xI)
	pN = 16
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xJ = int32(uint32(pI) >> (uint(pN-pO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xJ)
	fp = fo + pO - pN
	goto fu
ff:
	if fm == y {
		goto fv
	}
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	pQ = pD + y<<2
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(pQ))))
	pS = int32(int64(xK) | int64(pR<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(pS)
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(pQ)+2)))
	if 16-fq < z {
		goto fw
	}
	fr = fq + z
fx:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = fr
	pY = aM
	cD = fr
fy:
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fs = int32(int64(xP) | int64(pZ<<(uint(cD)%32)))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-ft < cD {
		goto fz
	}
	aO = ft + cD
	fu = fs
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aO
	fv = pY + 65533
	if 15 <= aO {
		goto fB
	}
	xX = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xX)
	aR = aO + 2
	goto d
fv:
	pY = a4
	cD = z
	goto fy
fw:
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pT + pU
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pT+xL))) = uint8(pS)
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pV + pU
	xM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(pV+xM))) = uint8(xN)
	pW = 16
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xO = int32(uint32(pR) >> (uint(pW-pX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xO)
	fr = fq + pX - pW
	goto fx
fz:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fs)
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p0 + p1
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p0+xQ))) = uint8(fs)
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p2 + p1
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(p2+xR))) = uint8(xS)
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	p4 = 16
	aO = ft + p3 - p4
	fu = int32(uint32(pZ) >> (uint(p4-p3) % 32))
	goto fA
fB:
	p5 = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(p5)
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p6 + p7
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p6+xT))) = uint8(p5)
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p8 + p7
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(p8+xU))) = uint8(xV)
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	xW = int32(uint32(fv&65535) >> (uint(16-p9) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(xW)
	aR = p9 - 14
	goto d
fg:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fw = int32(int64(qa) | int64(qb<<(uint(z)%32)))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fx < z {
		goto fC
	}
	aP = fx + z
	fy = fw
fD:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = aP
	fz = aM + 65534
	if 14 <= aP {
		goto fE
	}
	x5 = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(x5)
	aR = aP + 3
	goto d
fC:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fw)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qd
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qc+xY))) = uint8(fw)
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qe + qd
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(qe+xZ))) = uint8(x0)
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	qg = 16
	aP = fx + qf - qg
	fy = int32(uint32(qb) >> (uint(qg-qf) % 32))
	goto fD
fE:
	qh = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qi + qj
	x1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qi+x1))) = uint8(qh)
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qk + qj
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(qk+x2))) = uint8(x3)
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	x4 = int32(uint32(fz&65535) >> (uint(16-ql) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(x4)
	aR = ql - 13
	goto d
fh:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(fA)
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qn + qo
	x6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qn+x6))) = uint8(fA)
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qp + qo
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(qp+x7))) = uint8(x8)
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	qr = 16
	aQ = fB + qq - qr
	fC = int32(uint32(qm) >> (uint(qr-qq) % 32))
	goto fi
fj:
	qs = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qt + qu
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qt+x9))) = uint8(qs)
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv + qu
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(qv+ya))) = uint8(yb)
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	yc = int32(uint32(fD&65535) >> (uint(16-qw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(yc)
	aR = qw - 9
	goto d
fl:
	qA = 138
	qB = 3
	goto fq
fm:
	qy = 6
	goto fn
fo:
	qz = 3
	goto fp
au:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	cG = yg
	goto aH
aw:
	qI = T + fF<<2
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(qI)+2)))
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	qK = int32(int64(yi) | int64(qJ<<(uint(fI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(qK)
	if !(16-fH < fI) {
		a5 = fH + fI
		goto e
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qL + qM
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qL+yj))) = uint8(qK)
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qN + qM
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(qN+yk))) = uint8(yl)
	qO = 16
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	ym = int32(uint32(qJ) >> (uint(qO-qP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(ym)
	a5 = fH + qP - qO
	goto e
ax:
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qT + qU
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qT+yo))) = uint8(fM)
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qV + qU
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(qV+yp))) = uint8(yq)
	qW = 16
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	qY = int32(uint32(qS) >> (uint(qW-qX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(qY)
	cE = qY
	ad = fK + qX - qW
	goto ay
az:
	yr = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[64])))
	fN = fF - yr
	fO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[65])))
	if 16-fO < ad {
		goto fF
	}
	q6 = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(q6)
	q7 = q6
	fP = ad + fO
fG:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = fP
	cF = fP
	q8 = q7
	goto aA
fF:
	qZ = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q0 + q1
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(q0+ys))) = uint8(qZ)
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q2 + q1
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+yt))) = uint8(yu)
	q3 = 16
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	q5 = int32(uint32(fN&65535) >> (uint(q3-q4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(q5)
	q7 = q5
	fP = q4 + fO - q3
	goto fG
aB:
	q9 = fQ + 11139968
	goto aC
aD:
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	re = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rd + re
	yv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rd+yv))) = uint8(fT)
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rf + re
	yw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(rf+yw))) = uint8(yx)
	rg = 16
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	ri = int32(uint32(rc) >> (uint(rg-rh) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(ri)
	fU = ri
	ae = rh + fS - rg
	goto aE
aG:
	rj = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(rj)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rk + rl
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rk+yz))) = uint8(rj)
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rm + rl
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(rm+yA))) = uint8(yB)
	rn = 16
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	yC = int32(uint32(fV&65535) >> (uint(rn-ro) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(yC)
	a5 = ro + fW - rn
	goto e
aI:
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ru = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rt + ru
	yG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rt+yG))) = uint8(rs)
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rv + ru
	yH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(rv+yH))) = uint8(yI)
	rw = 16
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	yJ = int32(uint32(rr) >> (uint(rw-rx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(yJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = rx + fX - rw
	goto aJ
af:
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if 9 <= rB {
		goto fH
	}
	if rB <= 0 {
		goto V
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rF + 1
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(rF+yP))) = uint8(yQ)
V:
	rG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint16(rG)
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = rG
	rH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = (yR-rH)&7 + rH
	goto ag
fH:
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rC + rD
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(rC+yL))) = uint8(yM)
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rE + rD
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(rE+yN))) = uint8(yO)
	goto V
}
func Fn13417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = Fn24545(m, l2, x)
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
	A = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if A != 0 {
		goto i
	}
	E = l1
j:
	n = E
	o = 0
b:
	m.StepsLeft = a - 1
	T = Fn24439(m, o)
	b = m.M
	a = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	V = Fn24439(m, U)
	b = m.M
	a = m.StepsLeft
	if T-V != 0 {
		goto k
	}
	L = 16
l:
	m.StepsLeft = a - 1
	g = Fn3212(m, L+l1, l2, l3|48, l4, l5)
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
	ai = Fn3172(m, g, 3)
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
	Fn3111(m, l0, l5, 8, 36, 9026413, 0)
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
	i = 8975462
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
	R = Fn24439(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn24439(m, k)
	b = m.M
	a = m.StepsLeft
	if R != S {
		n = c
		o = d
		goto b
	}
	goto p
k:
	F = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if F != 0 {
		goto q
	}
	J = l1
r:
	t = J
	u = 0
e:
	m.StepsLeft = a - 1
	Y = Fn24439(m, u)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	aa = Fn24439(m, Z)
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
	p = 8926775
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
	W = Fn24439(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn24439(m, r)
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
	*(*int32)(unsafe.Add(b, _consts[68])) = 52
	m.StepsLeft = a - 1
	v = Fn5005(m)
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
	Fn4984(m, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3111(m, l0, l5, l3, 21, 8779437, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dk, p, dl, aF, dm, dn, do, dp, dq, bn, bo, bp, aG, aH, am, i int32
	var aI, dr, ds, dt, du, dv, bq, an, br, bs, u, bt, bu, bv, bw, bx int32
	var q, n, v, by, y, bz, w, dw, dx, bA, dy, dz, ao, dA, bB, dB int32
	var r, bC, bD, bE, c, d, f, aJ, bF, e, g, z, dC, bG, dD, bH int32
	var bI, bJ, aK, aL, aM, A, B, C, ap, aN, D, dE, bK, dF, E, F int32
	var bL, G, dG, bM, dH, aO, bN, aP, H, dI, bO, dJ, bP, bQ, bR, aQ int32
	var aR, aS, I, J, K, aq, aT, L, dK, bS, dL, N, O, bT, P, dM int32
	var bU, dN, aU, bV, aV, Q, dO, bW, dP, bX, bY, bZ, aW, aX, aY, R int32
	var S, T, ar, aZ, U, dQ, b0, dR, V, W, b1, X, dS, b2, dT, a0 int32
	var b3, a1, Y, dU, b4, dV, b5, b6, b7, a2, a3, a4, Z, aa, ab, as int32
	var a5, ac, dW, b8, dX, ad, ae, b9, af, dY, ca, dZ, a6, cb, a7, l int32
	var o, cc, a8, cd, ce, cf, s, h, j, x, cg, ch, ci, cj, ck, a9 int32
	var ba, bb, cl, bc, cm, ag, cn, co, cp, cq, cr, at, cs, ct, bd, cu int32
	var cv, cw, au, cx, cy, be, ah, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var bf, bg, bh, cI, bi, cJ, ai, cK, cL, cM, cN, cO, av, cP, cQ, bj int32
	var cR, cS, cT, aw, cU, cV, bk, aj, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var ak, c4, ax, c5, t, d0, bl, c6, ay, az, c7, aA, c8, aB, c9, k int32
	var da, bm, d1, db, aC, al, dc, d2, d3, d4, d5, dd, d6, de, df, aD int32
	var aE, d7, dg, dh, di, dj int32
	var d8, d9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR
	_, _, _, _, _, _, _, _ = dS, dT, dU, dV, dW, dX, dY, dZ
	dk = m.G0
	p = dk - 432
	m.G0 = p
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dl
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	m.StepsLeft = b - 1
	dm = Fn14965(m, l1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	if dm == 0 {
		goto j
	}
	dh = l1
	di = p
	dj = aF
k:
	*(*int32)(unsafe.Add(a, uint32(dh)+92)) = dj
	m.G0 = di + 432
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn15030(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bn = dq << 3
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[69])))
	if bo != 5531 {
		goto l
	}
	aB = l0
	c9 = l1
	k = p
	da = aF
m:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	d1 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(k)+224)) = d1
	d8 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(k)+216)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(k)+208)) = d9
	db = k + 208
	aC = bm
	al = bm
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dc = Fn15031(m, db, aB, k+428, k+424)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+424))
	if 1 < uint32(d3) {
		aD = aC
		aE = al
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+428))
	m.StepsLeft = b - 1
	Fn14906(m, d5, dd, k)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	if dd == 0 {
		aD = aC
		aE = al
		goto d
	}
	de = 1
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if aC&255 == 0 {
		goto o
	}
	if df == al {
		aD = de
		aE = al
		goto d
	}
	dg = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(aB)+32)) = uint8(dg)
	dh = c9
	di = k
	dj = da
	goto k
l:
	bp = 8
	aG = l0
	aH = l1
	am = bn + 22152416
	i = p
	aI = bo
	dr = aF
	ds = p - 4
	dt = p | bp
	du = p + 204
	dv = p + 208 | bp
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[73]))))
	if bq == 0 {
		goto f
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	br = an & 2
	if br != 0 {
		goto r
	}
	bs = 500
s:
	u = aG + bs
	bt = 1
	bu = an & bt
	bv = 0
	bw = bq
	bx = aI + 22146880
	q = bv
	n = bv
	v = bt
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bw
	y = bx + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = by & 255
	if bz != 32 {
		goto v
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	by = d0
	y = y + 1
	goto u
w:
	aB = aG
	c9 = aH
	k = i
	da = dr
	goto m
f:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c8 != 5531 {
		am = am + 8
		aI = c8
		goto q
	}
	goto w
r:
	bs = 48
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = an << 1 & 2
	goto f
x:
	bl = 1
	c6 = -4
	ay = *(*int32)(unsafe.Add(a, uint32(i+208+h<<(uint(bl)%32)&c6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i+j<<(uint(bl)%32)&c6)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = az
	if (base.B2i32(ay <= az)^an)&bl|base.B2i32(az == ay) != 0 {
		aA = t
		goto e
	}
	c7 = base.I32_div_s(az+ay, int32(2))
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c7
	aA = t
	goto e
v:
	if bz != 124 {
		goto y
	}
	ce = y
	cf = n
z:
	s = ce
	h = q
	j = cf
	x = 0
c:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cg != 0 {
		bw = cg
		bx = s
		q = h
		n = j
		v = x
		goto t
	}
	if h|j == 0 {
		goto f
	}
	if uint32(h) < 2 {
		goto g
	}
	ch = 1
	if h != 2 {
		goto A
	}
	be = ch
B:
	ah = du + be<<2
	cz = be
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = ah + 4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cC <= cB {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC
	cD = cz - 1
	if cD != 0 {
		ah = ah - 4
		cz = cD
		goto C
	}
g:
	if 2 <= uint32(j) {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+216))
	*(*int32)(unsafe.Add(a, uint32(u)+216)) = c3 + 1
	ak = u + c3*28 + 220
	if j == 0 {
		goto E
	}
	if h != 0 {
		t = ak
		goto h
	}
	ax = ak
F:
	c5 = *(*int32)(unsafe.Add(a, uint32(i+j<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	aA = ax
	goto e
h:
	goto x
y:
	m.StepsLeft = b - 1
	w = Fn15031(m, y-1, aG, i+428, i+424)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+424))
	if 1 < uint32(dx) {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+428))
	if bA == 0 {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	m.StepsLeft = b - 1
	dy = Fn14907(m, aH, bA, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	if dy != 0 {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+110)))
	if uint32(dA) < 3 {
		s = w
		h = q
		j = n
		x = v
		goto c
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+108)))
	if bB == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ao)+120))
	r = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	bC = r + 12
	bD = 0
	bE = -1
	c = bD
	d = bE
	f = bE
	aJ = bD
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	e = f + bF
	g = int32(*(*uint16)(unsafe.Add(a, uint32(dB+aJ<<(uint(bF)%32)))))
	if g <= e {
		l = c
		o = d
		goto a
	}
	if br != 0 {
		goto I
	}
	if bu != 0 {
		goto J
	}
	if (g-f)&1 != 0 {
		goto K
	}
	a2 = e
	a3 = c
	a4 = d
L:
	if f == g-1 {
		l = a3
		o = a4
		goto a
	}
	Z = a2
	aa = a3
	ab = a4
	as = bC + a2<<3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = Z + 1
	ac = *(*int32)(unsafe.Add(a, uint32(as-8)))
	dW = base.B2i32(ac < aa)
	if ac < aa {
		goto N
	}
	b8 = ab
O:
	dX = base.B2i32(ab < 0)
	if ab < 0 {
		goto P
	}
	ad = b8
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(as)))
	if ac < aa {
		goto R
	}
	b9 = aa
S:
	if ab < 0 {
		goto T
	}
	af = b9
U:
	dY = base.B2i32(ae < af)
	if ae < af {
		goto V
	}
	ca = ad
W:
	dZ = base.B2i32(ad < 0)
	if ad < 0 {
		goto X
	}
	a6 = ca
Y:
	if ae < af {
		goto Z
	}
	cb = af
aa:
	if ad < 0 {
		goto ab
	}
	a7 = cb
ac:
	if a5 != g {
		Z = Z + 2
		aa = a7
		ab = a6
		as = as + 16
		goto M
	}
	l = a7
	o = a6
a:
	cc = aJ + 1
	if cc != bB {
		c = l
		d = o
		f = g
		aJ = cc
		goto H
	}
	a8 = l
ad:
	if v != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i+n<<2))) = a8
	ce = w
	cf = n + 1
	goto z
G:
	a8 = 0
	goto ad
I:
	if bu != 0 {
		goto af
	}
	if (g-f)&1 != 0 {
		goto ag
	}
	aQ = e
	aR = c
	aS = d
ah:
	if f == g-1 {
		l = aR
		o = aS
		goto a
	}
	I = aQ
	J = aR
	K = aS
	aq = r + aQ<<3
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = I + 1
	L = *(*int32)(unsafe.Add(a, uint32(aq)))
	dK = base.B2i32(L < J)
	if L < J {
		goto aj
	}
	bS = K
ak:
	dL = base.B2i32(K < 0)
	if K < 0 {
		goto al
	}
	N = bS
am:
	O = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if L < J {
		goto an
	}
	bT = J
ao:
	if K < 0 {
		goto ap
	}
	P = bT
aq:
	dM = base.B2i32(O < P)
	if O < P {
		goto ar
	}
	bU = N
as:
	dN = base.B2i32(N < 0)
	if N < 0 {
		goto at
	}
	aU = bU
au:
	if O < P {
		goto av
	}
	bV = P
aw:
	if N < 0 {
		goto ax
	}
	aV = bV
ay:
	if aT != g {
		I = I + 2
		J = aV
		K = aU
		aq = aq + 16
		goto ai
	}
	l = aV
	o = aU
	goto a
af:
	if (g-f)&1 != 0 {
		goto az
	}
	aK = e
	aL = c
	aM = d
aA:
	if f == g-1 {
		l = aL
		o = aM
		goto a
	}
	A = aK
	B = aL
	C = aM
	ap = r + aK<<3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = A + 1
	D = *(*int32)(unsafe.Add(a, uint32(ap)))
	dE = base.B2i32(B < D)
	if B < D {
		goto aC
	}
	bK = C
aD:
	dF = base.B2i32(C < 0)
	if C < 0 {
		goto aE
	}
	E = bK
aF:
	F = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if B < D {
		goto aG
	}
	bL = B
aH:
	if C < 0 {
		goto aI
	}
	G = bL
aJ:
	dG = base.B2i32(G < F)
	if G < F {
		goto aK
	}
	bM = E
aL:
	dH = base.B2i32(E < 0)
	if E < 0 {
		goto aM
	}
	aO = bM
aN:
	if G < F {
		goto aO
	}
	bN = G
aP:
	if E < 0 {
		goto aQ
	}
	aP = bN
aR:
	if aN != g {
		A = A + 2
		B = aP
		C = aO
		ap = ap + 16
		goto aB
	}
	l = aP
	o = aO
	goto a
az:
	z = *(*int32)(unsafe.Add(a, uint32(r+e<<3)))
	dC = base.B2i32(c < z)
	if c < z {
		goto aS
	}
	bG = d
aT:
	dD = base.B2i32(d < 0)
	if d < 0 {
		goto aU
	}
	bH = bG
aV:
	if c < z {
		goto aW
	}
	bI = c
aX:
	if d < 0 {
		goto aY
	}
	bJ = bI
aZ:
	aK = f + 2
	aL = bJ
	aM = bH
	goto aA
aS:
	bG = e
	goto aT
aU:
	bH = e
	goto aV
aW:
	bI = z
	goto aX
aY:
	bJ = z
	goto aZ
aC:
	bK = A
	goto aD
aE:
	E = A
	goto aF
aG:
	bL = D
	goto aH
aI:
	G = D
	goto aJ
aK:
	bM = aN
	goto aL
aM:
	aO = aN
	goto aN
aO:
	bN = F
	goto aP
aQ:
	aP = F
	goto aR
ag:
	H = *(*int32)(unsafe.Add(a, uint32(r+e<<3)))
	dI = base.B2i32(H < c)
	if H < c {
		goto a0
	}
	bO = d
a1:
	dJ = base.B2i32(d < 0)
	if d < 0 {
		goto a2
	}
	bP = bO
a3:
	if H < c {
		goto a4
	}
	bQ = c
a5:
	if d < 0 {
		goto a6
	}
	bR = bQ
a7:
	aQ = f + 2
	aR = bR
	aS = bP
	goto ah
a0:
	bO = e
	goto a1
a2:
	bP = e
	goto a3
a4:
	bQ = H
	goto a5
a6:
	bR = H
	goto a7
aj:
	bS = I
	goto ak
al:
	N = I
	goto am
an:
	bT = L
	goto ao
ap:
	P = L
	goto aq
ar:
	bU = aT
	goto as
at:
	aU = aT
	goto au
av:
	bV = O
	goto aw
ax:
	aV = O
	goto ay
J:
	if (g-f)&1 != 0 {
		goto a8
	}
	aW = e
	aX = c
	aY = d
a9:
	if f == g-1 {
		l = aX
		o = aY
		goto a
	}
	R = aW
	S = aX
	T = aY
	ar = bC + aW<<3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = R + 1
	U = *(*int32)(unsafe.Add(a, uint32(ar-8)))
	dQ = base.B2i32(S < U)
	if S < U {
		goto bb
	}
	b0 = T
bc:
	dR = base.B2i32(T < 0)
	if T < 0 {
		goto bd
	}
	V = b0
be:
	W = *(*int32)(unsafe.Add(a, uint32(ar)))
	if S < U {
		goto bf
	}
	b1 = S
bg:
	if T < 0 {
		goto bh
	}
	X = b1
bi:
	dS = base.B2i32(X < W)
	if X < W {
		goto bj
	}
	b2 = V
bk:
	dT = base.B2i32(V < 0)
	if V < 0 {
		goto bl
	}
	a0 = b2
bm:
	if X < W {
		goto bn
	}
	b3 = X
bo:
	if V < 0 {
		goto bp
	}
	a1 = b3
bq:
	if aZ != g {
		R = R + 2
		S = a1
		T = a0
		ar = ar + 16
		goto ba
	}
	l = a1
	o = a0
	goto a
a8:
	Q = *(*int32)(unsafe.Add(a, uint32(r+e<<3)+4))
	dO = base.B2i32(c < Q)
	if c < Q {
		goto br
	}
	bW = d
bs:
	dP = base.B2i32(d < 0)
	if d < 0 {
		goto bt
	}
	bX = bW
bu:
	if c < Q {
		goto bv
	}
	bY = c
bw:
	if d < 0 {
		goto bx
	}
	bZ = bY
by:
	aW = f + 2
	aX = bZ
	aY = bX
	goto a9
br:
	bW = e
	goto bs
bt:
	bX = e
	goto bu
bv:
	bY = Q
	goto bw
bx:
	bZ = Q
	goto by
bb:
	b0 = R
	goto bc
bd:
	V = R
	goto be
bf:
	b1 = U
	goto bg
bh:
	X = U
	goto bi
bj:
	b2 = aZ
	goto bk
bl:
	a0 = aZ
	goto bm
bn:
	b3 = W
	goto bo
bp:
	a1 = W
	goto bq
K:
	Y = *(*int32)(unsafe.Add(a, uint32(r+e<<3)+4))
	dU = base.B2i32(Y < c)
	if Y < c {
		goto bz
	}
	b4 = d
bA:
	dV = base.B2i32(d < 0)
	if d < 0 {
		goto bB
	}
	b5 = b4
bC:
	if Y < c {
		goto bD
	}
	b6 = c
bE:
	if d < 0 {
		goto bF
	}
	b7 = b6
bG:
	a2 = f + 2
	a3 = b7
	a4 = b5
	goto L
bz:
	b4 = e
	goto bA
bB:
	b5 = e
	goto bC
bD:
	b6 = Y
	goto bE
bF:
	b7 = Y
	goto bG
N:
	b8 = Z
	goto O
P:
	ad = Z
	goto Q
R:
	b9 = ac
	goto S
T:
	af = ac
	goto U
V:
	ca = a5
	goto W
X:
	a6 = a5
	goto Y
Z:
	cb = ae
	goto aa
ab:
	a7 = ae
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(i+208+q<<2))) = a8
	cd = 1
	s = w
	h = q + cd
	j = n
	x = cd
	goto c
A:
	ci = 1
	cj = h - ci
	ck = -2
	a9 = i + 208
	ba = ck
	bb = dv
	cl = ch
	bc = -1
	cm = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = a9
	cn = bc
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = ag + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cp < cq {
		goto bJ
	}
bK:
	at = bb
	cs = ba
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(at)))
	bd = at - 4
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ct < cu {
		goto bM
	}
bN:
	cw = 8
	au = 2
	cx = cl + au
	cy = cm + au
	if cy != cj&ck {
		a9 = a9 + cw
		ba = ba - au
		bb = bb + cw
		cl = cx
		bc = bc - au
		cm = cy
		goto bH
	}
	if cj&ci == 0 {
		goto g
	}
	be = cx
	goto B
bJ:
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	*(*int32)(unsafe.Add(a, uint32(co))) = cq
	cr = cn + 1
	if cr != 0 {
		ag = ag - 4
		cn = cr
		goto bI
	}
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(bd))) = ct
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	cv = cs + 1
	if cv != 0 {
		at = bd
		cs = cv
		goto bL
	}
	goto bN
D:
	cE = 1
	if j != 2 {
		goto bO
	}
	bk = cE
bP:
	aj = ds + bk<<2
	cW = bk
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = aj + 4
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cZ <= cY {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ
	c0 = cW - 1
	if c0 != 0 {
		aj = aj - 4
		cW = c0
		goto bQ
	}
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+216))
	*(*int32)(unsafe.Add(a, uint32(u)+216)) = c1 + 1
	c2 = u + c1*28 + 220
	if h == 0 {
		ax = c2
		goto F
	}
	t = c2
	goto h
bO:
	cF = 1
	cG = j - cF
	cH = -2
	bf = i
	bg = cH
	bh = dt
	cI = cE
	bi = -1
	cJ = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = bf
	cK = bi
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = ai + 4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cM < cN {
		goto bT
	}
bU:
	av = bh
	cP = bg
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	bj = av - 4
	cR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cQ < cR {
		goto bW
	}
bX:
	cT = 8
	aw = 2
	cU = cI + aw
	cV = cJ + aw
	if cV != cG&cH {
		bf = bf + cT
		bg = bg - aw
		bh = bh + cT
		cI = cU
		bi = bi - aw
		cJ = cV
		goto bR
	}
	if cG&cF == 0 {
		goto i
	}
	bk = cU
	goto bP
bT:
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN
	cO = cK + 1
	if cO != 0 {
		ai = ai - 4
		cK = cO
		goto bS
	}
	goto bU
bW:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cQ
	*(*int32)(unsafe.Add(a, uint32(av))) = cR
	cS = cP + 1
	if cS != 0 {
		av = bj
		cP = cS
		goto bV
	}
	goto bX
E:
	c4 = *(*int32)(unsafe.Add(a, uint32(i+208+h<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(ak))) = c4
	aA = ak
	goto e
bY:
	dg = 1
	goto p
d:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if d7 != 0 {
		db = dc
		aC = aD
		al = aE
		goto n
	}
	goto bY
o:
	aD = de
	aE = df
	goto d
}
func Fn15675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, aE, b, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, D, aF, aG, ah, g, h, i, j, k, l, n, o int32
	var p, q, r, z, ai, E, d, aj, aH, aI, v, F, A, aJ, aK, G int32
	var aL, aM, H, aN, aO, aP, aQ, ak, w, aR, aS, aT, aU, al, I, aV int32
	var aW, aX, aY, aZ, am, a0, a1, J, a2, t, a3, a4, an, ao, a5, ap int32
	var a6, a7, a8, a9, ba, bb, bc, bd, B, aq, s, be, K, bf, bg, bh int32
	var bi, f, bj, ar, bk, as, at, bl, bm, bn, bo, au, bp, bq, br, bs int32
	var av, aw, bt, bu, bv, bw, bx, ax, by, bz, bA, C, bB, bC, ay, az int32
	var L, aA, N, aB, bD, O, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, u, x, bS, bT, y, aC, bU, aD, P int32
	var bV, bW int64
	e = 0
	aE = m.G0
	b = aE - 304
	m.G0 = b
	Q = -1
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q != 1 {
		goto j
	}
	g = R
	h = S
	i = T
	j = V
	k = W
	l = X
	n = Y
	o = Z
	p = aa
	q = ab
	r = ac
	z = ad
	ai = 1
k:
	E = ai
	d = U
	aj = ae
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == 0 {
		goto l
	}
	if aj == 0 {
		goto m
	}
n:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if bd != 0 {
		y = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s = z & 1
	if s == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	C = Fn14967(m, B, aq, b+224, b+16)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if C == 0 {
		goto p
	}
	u = C
	x = C
c:
	if u&255 != 64 {
		y = x
		goto b
	}
	P = u
f:
	m.G0 = b + 304
	m.StepsLeft = c
	return P
q:
	P = 0
	goto f
d:
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l1
	if base.B2i32(l1 == 0)|base.B2i32(uint32(l2) < 4) != 0 {
		P = 8
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ag = 2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af + ag
	D = af + 4
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D-ag))))
	ah = aF | aG<<8
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ah
	if ah == 0 {
		goto d
	}
	g = l0 + 540
	h = l1 + l2
	i = l0 + 544
	j = l2 - 2
	k = b + 228
	l = b + 232
	n = l0 + 100
	o = b + 200
	p = b + 204
	q = l0 + 300
	r = b + 234
	z = base.B2i32(l3 == e)
	ai = 0
	goto k
g:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aD = bU - 1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aD
	if aD == 0 {
		goto d
	}
	E = 0
	d = aC
	goto e
b:
	aC = y
	goto g
p:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = bT
	y = C
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	*(*int32)(unsafe.Add(a, uint32(aw+K<<2))) = f
	u = 0
	x = d
	goto c
a:
	bC = int32(m.ExcTag)
	bW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bC == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	m.StepsLeft = c
	return 0
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(h) < uint32(aH+8) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	v = 2
	F = aI + v
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = F
	A = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F-A))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F-v))))
	G = 8
	aL = aJ | aK<<(uint(G)%32)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	H = aM + v
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = H
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(H-v))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(H-A))))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	aP = aO | aN<<(uint(G)%32)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ak = 4
	w = aQ + ak
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w-A))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w-3))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w-ak))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w-v))))
	al = aR | (aS<<16 | aT<<24 | aU<<(uint(G)%32))
	if uint32(j) <= uint32(al-A) {
		aC = d
		goto g
	}
	I = l1 + al
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = I
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV | aW<<8
	aX = 22250112
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[74]))
	if aY == 0 {
		y = d
		goto b
	}
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if a0 == a1 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ap = a5 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a6 != 0 {
		goto u
	}
	y = d
	goto b
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	a2 = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(a2)
	t = b + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(t)+164)) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+176)) = J
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	an = b + 12
	ao = 0
	if 0|base.B2i32(an == ao) == ao {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = 1
	aj = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	a7 = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	m.StepsLeft = c - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, a8, b+24)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	goto n
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+100))
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = c - 1
	f = Fn14908(m, bh, bi, b+248)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ar != 0 {
		u = ar
		x = d
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
	bV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(f))) = bV
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if as == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	if at == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if au != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	Fn14910(m, bn, f)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+248))
	u = br
	x = d
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	av = K + 1
	m.StepsLeft = c - 1
	aw = Fn14966(m, bf, 4, K, av, bs, b+244)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	bu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bu == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+100))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if ax != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	Fn14910(m, bw, f)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	u = bA
	x = d
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	m.T0[au].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(s)
	m.StepsLeft = c - 1
	m.T0[ax].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto B
s:
	ay = int32(bW)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 12
	N = 0
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if base.B2i32(aB == N)|base.B2i32(aA == N) == N {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if O != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn24341(m, L, az)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if bD == aA {
		goto F
	}
	O = 0
G:
	goto D
F:
	O = aB
	goto G
E:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+271)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Q = O
	R = bP
	S = bE
	T = bO
	U = bQ
	V = bI
	W = bH
	X = bF
	Y = bN
	Z = bL
	aa = bK
	ab = bJ
	ac = bG
	ad = bM
	ae = az
	goto i
}
func Fn16180(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn16121(m, l0, 8538290)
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
	Fn16121(m, l0, 8635601)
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
	Fn16121(m, l0, 8537095)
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
	Fn16121(m, l0, 8536328)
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
		E = x*12 + g<<1&508 + 23086036
		goto d
	}
	E = x*24 + g<<2 + 23085928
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
		E = x*12 + g<<1&508 + 23086000
		goto d
	}
	E = x*24 + g<<2 + 23085856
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
func Fn16623(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dp = Fn16530(m, i+12, U)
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
	Fn16531(m, cN)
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
	cQ = Fn16523(m, l0, c)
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
	c5 = Fn16530(m, i+12, au)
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
	da = Fn16523(m, l0, l+1)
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
	dm = Fn16523(m, l0, z)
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
func Fn16706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, dy, t, E, aW, aX, ag, dz, u, ah, aY, c, dA, aZ, ai, a0 int32
	var dB, dC, h, aj, F, a1, ak, a2, a3, a4, a5, a6, a7, a8, a9, al int32
	var ba, bb, G, am, bc, bd, be, H, bf, v, bg, w, dD, an, bh, bi int32
	var bj, bk, bl, bm, ao, ap, dE, aq, bn, bo, dF, bp, dG, I, bq, dH int32
	var br, bs, dI, bt, bu, bv, bw, bx, d, dJ, x, J, dK, ar, as, by int32
	var at, au, K, bz, bA, bB, av, bC, bD, bE, bF, bG, bH, aw, bI, bJ int32
	var bK, L, ax, bL, N, bM, bN, j, bO, k, dL, ay, dM, bP, dN, bQ int32
	var dO, bR, dP, bS, dQ, bT, dR, bU, bV, bW, bX, bY, bZ, O, az, s int32
	var b0, b1, b2, b3, aA, b4, b5, b6, b7, b8, b9, aB, ca, cb, aC, P int32
	var cc, cd, ce, cf, Q, l, cg, n, dS, aD, dT, ch, dU, ci, dV, cj int32
	var dW, ck, dX, cl, dY, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var aE, cx, cy, cz, cA, cB, aF, cC, cD, cE, aG, R, cF, cG, S, cH int32
	var o, cI, p, dZ, aH, d0, cJ, d1, cK, d2, cL, d3, cM, d4, cN, d5 int32
	var cO, cP, cQ, cR, d6, aI, aJ, T, U, cS, e, y, f, z, i, A int32
	var B, C, cT, V, d7, d8, cU, d9, aK, cV, ea, cW, cX, eb, cY, cZ int32
	var c0, c1, c2, c3, g, ec, W, D, ed, aL, X, c4, ee, ef, aM, c5 int32
	var c6, eg, Y, Z, aN, eh, aa, ab, c7, aO, aP, ac, c8, c9, aQ, da int32
	var db, dc, dd, de, df, dg, aR, dh, di, dj, ad, aS, dk, dl, dm, ae int32
	var q, dn, r, ei, aT, ej, do, ek, dp, el, dq, em, dr, en, ds, eo int32
	var dt, du, dv, dw, aU, aV, dx, ep int32
	var eq, er, es int64
	af = 0
	dy = m.G0
	t = dy - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	E = *(*int32)(unsafe.Add(a, uint32(l2+l3<<2-4)))
	if uint32(E) < 256 {
		goto j
	}
	aW = 9
k:
	if uint32(E) < 16777216 {
		goto l
	}
	aX = 25
m:
	if uint32(E) < 65536 {
		goto n
	}
	ag = aX
o:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(ag)%32)))+uint32(_consts[75]))))
	u = dz + l3<<5 + ag - 33
	ah = 23104928
	aY = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = aY + 1
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dA) < uint32(u) {
		ah = ah + 4
		aY = c
		goto p
	}
	if 2 <= uint32(c) {
		goto q
	}
	O = l5 + l4<<2
	if l4 != 0 {
		goto r
	}
s:
	T = u - 1
	U = O
d:
	cS = 0
	y = l0
	z = l5
	A = T
	C = cS
	e = y
	f = z
	i = A
	B = C
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = 1
	V = i - cT
	d7 = *(*int32)(unsafe.Add(a, uint32(l2+int32(uint32(V)>>3)&536870908)))
	if int32(uint32(d7)>>(uint(V)%32))&cT == 0 {
		goto t
	}
	if uint32(i) <= uint32(c) {
		goto u
	}
	aK = i + (cS - c)
	cV = l2 + int32(uint32(aK)>>3)&536870908
	ea = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = int32(uint32(ea) >> (uint(aK) % 32))
	cX = 32 - aK&31
	if uint32(cX) < uint32(c) {
		goto v
	}
	cY = cW
w:
	cZ = c
	c0 = cY
x:
	if uint32(c) < uint32(i) {
		goto y
	}
	c1 = i
z:
	c2 = 0
	c3 = -1
	g = c0 & int32(int64(c3<<(uint(cZ)%32))^int64(c3))
	if g&255 == c2 {
		goto A
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g&(0-g))+uint32(_consts[75]))))
	aL = ec - 2
B:
	X = c1 - aL
	if 2 <= uint32(X) {
		goto C
	}
	c5 = X
D:
	c6 = i - X
	if c5 != 0 {
		goto E
	}
	Y = f
	Z = e
	aN = B ^ 1
F:
	m.StepsLeft = b - 1
	Fn16643(m, Y, Z, U+int32(uint32(int32(uint32(g)>>(uint(aL)%32)))>>1)*l4<<2, l4)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if c6 != 0 {
		y = Y
		z = Z
		A = c6
		C = aN
		e = y
		f = z
		i = A
		B = C
		goto e
	}
	aa = Y
	ab = Z
	c7 = base.B2i32(aN != 0)
G:
	aO = 0
	if base.B2i32(l4 == aO)|base.B2i32(c7 == aO) == aO {
		goto H
	}
I:
	dx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dx != 0 {
		goto J
	}
f:
	m.G0 = t + 16
	m.StepsLeft = b
	return
j:
	aW = 1
	goto k
l:
	aX = 17
	goto m
n:
	ag = aW
	goto o
q:
	aZ = c - 1
	ai = l4 << (uint(aZ) % 32) << 2
	if uint32(ai) <= 32512 {
		goto K
	}
	m.StepsLeft = b - 1
	dB = Fn16530(m, t+12, ai)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	h = dB
L:
	if l4 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn16705(m, l5, l1, l4)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aq = h
	bn = int32(int64(int32(-1)<<(uint(aZ)%32)) + int64(int32(1)))
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = aq + l4<<2
	m.StepsLeft = b - 1
	Fn16643(m, bo, aq, l5, l4)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bp = bn + 1
	if bp != 0 {
		aq = bo
		bn = bp
		goto O
	}
	if uint32(u) <= uint32(c) {
		goto P
	}
	I = u - c
	bq = l2 + int32(uint32(I)>>3)&536870908
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = int32(uint32(dH) >> (uint(I) % 32))
	bs = 32 - I&31
	if uint32(bs) < uint32(c) {
		goto Q
	}
	bt = br
R:
	bu = I
	bv = c
	bw = bt
S:
	bx = -1
	d = bw & int32(int64(bx<<(uint(bv)%32))^int64(bx))
	if d&255 == 0 {
		goto T
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d&(0-d))+uint32(_consts[75]))))
	ar = dJ - 2
U:
	as = bu + ar
	if l4 == 0 {
		T = as
		U = h
		goto d
	}
	by = 1
	at = h + int32(uint32(int32(uint32(d)>>(uint(ar)%32)))>>(uint(by)%32))*l4<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	K = l4 - by
	if K == 0 {
		goto V
	}
	bz = K & 7
	if bz == 0 {
		goto W
	}
	bA = at
	bB = bz
	av = l0
	bC = au
	bD = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC
	bE = 1
	bF = bD - bE
	bG = 4
	bH = av + bG
	aw = bA + bG
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	bJ = bB - bE
	if bJ != 0 {
		bA = aw
		bB = bJ
		av = bH
		bC = bI
		bD = bF
		goto X
	}
	bK = aw
	L = bH
	ax = bI
	bL = bF
Y:
	if 7 <= uint32(l4-2) {
		goto Z
	}
	bY = ax
	bZ = L
aa:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	T = as
	U = h
	goto d
K:
	a0 = t - (ai+15)&-16
	m.G0 = a0
	h = a0
	goto L
a:
	m.StepsLeft = b
	return
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = l4 - 1
	if F == 0 {
		goto ab
	}
	a1 = F & 7
	if a1 == 0 {
		goto ac
	}
	ak = h
	a2 = a1
	a3 = aj
	a4 = F
	a5 = l1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	a6 = 1
	a7 = a4 - a6
	a8 = 4
	a9 = ak + a8
	al = a5 + a8
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	bb = a2 - a6
	if bb != 0 {
		ak = a9
		a2 = bb
		a3 = ba
		a4 = a7
		a5 = al
		goto ad
	}
	G = a9
	am = ba
	bc = a7
	bd = al
ae:
	if uint32(l4-2) < 7 {
		ao = G
		ap = am
		goto g
	}
	be = am
	H = 0
	bf = bc
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = G + H
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	bg = 4
	w = H + bd
	dD = *(*int32)(unsafe.Add(a, uint32(w+bg)))
	*(*int32)(unsafe.Add(a, uint32(v+bg))) = dD
	an = 8
	eq = *(*int64)(unsafe.Add(a, uint32(w+an)))
	*(*int64)(unsafe.Add(a, uint32(v+an))) = eq
	bh = 16
	er = *(*int64)(unsafe.Add(a, uint32(w+bh)))
	*(*int64)(unsafe.Add(a, uint32(v+bh))) = er
	bi = 24
	es = *(*int64)(unsafe.Add(a, uint32(w+bi)))
	*(*int64)(unsafe.Add(a, uint32(v+bi))) = es
	bj = 32
	bk = H + bj
	bl = *(*int32)(unsafe.Add(a, uint32(w+bj)))
	bm = bf - an
	if bm != 0 {
		be = bl
		H = bk
		bf = bm
		goto af
	}
	ao = G + bk
	ap = bl
g:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	goto N
ab:
	ao = h
	ap = aj
	goto g
ac:
	G = h
	am = aj
	bc = F
	bd = l1
	goto ae
P:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = u - c
	bv = u
	bw = dG
	goto S
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	bt = int32(int64(dI<<(uint(bs)%32)) | int64(br))
	goto R
b:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(x&(0-x))+uint32(_consts[75]))))
	ar = J + dK
	goto U
ag:
	if d&16711680 != 0 {
		goto ah
	}
	if d != 0 {
		goto ai
	}
	x = 0
	J = 30
	goto b
T:
	if d&65280 == 0 {
		goto ag
	}
	x = int32(uint32(d) >> 8)
	J = 6
	goto b
ah:
	x = int32(uint32(d) >> 16)
	J = 14
	goto b
ai:
	x = int32(uint32(d) >> 24)
	J = 22
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	T = as
	U = h
	goto d
W:
	bK = at
	L = l0
	ax = au
	bL = K
	goto Y
Z:
	N = 0
	bM = ax
	bN = bL
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = L + N
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	bO = 4
	k = bK + N
	dL = *(*int32)(unsafe.Add(a, uint32(k+bO)))
	*(*int32)(unsafe.Add(a, uint32(j+bO))) = dL
	ay = 8
	dM = *(*int32)(unsafe.Add(a, uint32(k+ay)))
	*(*int32)(unsafe.Add(a, uint32(j+ay))) = dM
	bP = 12
	dN = *(*int32)(unsafe.Add(a, uint32(k+bP)))
	*(*int32)(unsafe.Add(a, uint32(j+bP))) = dN
	bQ = 16
	dO = *(*int32)(unsafe.Add(a, uint32(k+bQ)))
	*(*int32)(unsafe.Add(a, uint32(j+bQ))) = dO
	bR = 20
	dP = *(*int32)(unsafe.Add(a, uint32(k+bR)))
	*(*int32)(unsafe.Add(a, uint32(j+bR))) = dP
	bS = 24
	dQ = *(*int32)(unsafe.Add(a, uint32(k+bS)))
	*(*int32)(unsafe.Add(a, uint32(j+bS))) = dQ
	bT = 28
	dR = *(*int32)(unsafe.Add(a, uint32(k+bT)))
	*(*int32)(unsafe.Add(a, uint32(j+bT))) = dR
	bU = 32
	bV = N + bU
	bW = *(*int32)(unsafe.Add(a, uint32(k+bU)))
	bX = bN - ay
	if bX != 0 {
		N = bV
		bM = bW
		bN = bX
		goto aj
	}
	bY = bW
	bZ = L + bV
	goto aa
r:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = l4 - 1
	if s != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = d6
	aJ = l0
h:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	goto s
ak:
	b0 = l4 - 2
	b1 = s & 7
	if b1 == 0 {
		goto al
	}
	b2 = b1
	b3 = az
	aA = O
	b4 = s
	b5 = l1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b3
	b6 = 1
	b7 = b4 - b6
	b8 = 4
	b9 = aA + b8
	aB = b5 + b8
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	cb = b2 - b6
	if cb != 0 {
		b2 = cb
		b3 = ca
		aA = b9
		b4 = b7
		b5 = aB
		goto am
	}
	aC = ca
	P = b9
	cc = b7
	cd = aB
an:
	if 7 <= uint32(b0) {
		goto ao
	}
	cq = aC
	cr = P
ap:
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = s & 7
	if ct == 0 {
		goto aq
	}
	cu = l1
	cv = ct
	cw = cs
	aE = l0
	cx = s
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cw
	cy = 1
	cz = cx - cy
	cA = 4
	cB = aE + cA
	aF = cu + cA
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	cD = cv - cy
	if cD != 0 {
		cu = aF
		cv = cD
		cw = cC
		aE = cB
		cx = cz
		goto ar
	}
	cE = aF
	aG = cC
	R = cB
	cF = cz
as:
	if uint32(b0) < 7 {
		aI = aG
		aJ = R
		goto h
	}
	cG = aG
	S = 0
	cH = cF
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = R + S
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	cI = 4
	p = cE + S
	dZ = *(*int32)(unsafe.Add(a, uint32(p+cI)))
	*(*int32)(unsafe.Add(a, uint32(o+cI))) = dZ
	aH = 8
	d0 = *(*int32)(unsafe.Add(a, uint32(p+aH)))
	*(*int32)(unsafe.Add(a, uint32(o+aH))) = d0
	cJ = 12
	d1 = *(*int32)(unsafe.Add(a, uint32(p+cJ)))
	*(*int32)(unsafe.Add(a, uint32(o+cJ))) = d1
	cK = 16
	d2 = *(*int32)(unsafe.Add(a, uint32(p+cK)))
	*(*int32)(unsafe.Add(a, uint32(o+cK))) = d2
	cL = 20
	d3 = *(*int32)(unsafe.Add(a, uint32(p+cL)))
	*(*int32)(unsafe.Add(a, uint32(o+cL))) = d3
	cM = 24
	d4 = *(*int32)(unsafe.Add(a, uint32(p+cM)))
	*(*int32)(unsafe.Add(a, uint32(o+cM))) = d4
	cN = 28
	d5 = *(*int32)(unsafe.Add(a, uint32(p+cN)))
	*(*int32)(unsafe.Add(a, uint32(o+cN))) = d5
	cO = 32
	cP = S + cO
	cQ = *(*int32)(unsafe.Add(a, uint32(p+cO)))
	cR = cH - aH
	if cR != 0 {
		cG = cQ
		S = cP
		cH = cR
		goto at
	}
	aI = cQ
	aJ = R + cP
	goto h
al:
	aC = az
	P = O
	cc = s
	cd = l1
	goto an
ao:
	ce = aC
	cf = cc
	Q = af
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = P + Q
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	cg = 4
	n = Q + cd
	dS = *(*int32)(unsafe.Add(a, uint32(n+cg)))
	*(*int32)(unsafe.Add(a, uint32(l+cg))) = dS
	aD = 8
	dT = *(*int32)(unsafe.Add(a, uint32(n+aD)))
	*(*int32)(unsafe.Add(a, uint32(l+aD))) = dT
	ch = 12
	dU = *(*int32)(unsafe.Add(a, uint32(n+ch)))
	*(*int32)(unsafe.Add(a, uint32(l+ch))) = dU
	ci = 16
	dV = *(*int32)(unsafe.Add(a, uint32(n+ci)))
	*(*int32)(unsafe.Add(a, uint32(l+ci))) = dV
	cj = 20
	dW = *(*int32)(unsafe.Add(a, uint32(n+cj)))
	*(*int32)(unsafe.Add(a, uint32(l+cj))) = dW
	ck = 24
	dX = *(*int32)(unsafe.Add(a, uint32(n+ck)))
	*(*int32)(unsafe.Add(a, uint32(l+ck))) = dX
	cl = 28
	dY = *(*int32)(unsafe.Add(a, uint32(n+cl)))
	*(*int32)(unsafe.Add(a, uint32(l+cl))) = dY
	cm = 32
	cn = Q + cm
	co = *(*int32)(unsafe.Add(a, uint32(n+cm)))
	cp = cf - aD
	if cp != 0 {
		ce = co
		cf = cp
		Q = cn
		goto au
	}
	cq = co
	cr = P + cn
	goto ap
aq:
	cE = l1
	aG = cs
	R = l0
	cF = s
	goto as
t:
	m.StepsLeft = b - 1
	Fn16705(m, f, e, l4)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cU = base.B2i32(B == 0)
	if V != 0 {
		y = f
		z = e
		A = V
		C = cU
		e = y
		f = z
		i = A
		B = C
		goto e
	}
	aa = f
	ab = e
	c7 = cU
	goto G
u:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cZ = i
	c0 = d9
	goto x
v:
	eb = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	cY = int32(int64(eb<<(uint(cX)%32)) | int64(cW))
	goto w
y:
	c1 = c
	goto z
c:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32((c2-D)&D)+uint32(_consts[75]))))
	aL = ed + W
	goto B
av:
	if g&16711680 != 0 {
		goto aw
	}
	if g != 0 {
		goto ax
	}
	W = 30
	D = 0
	goto c
A:
	if g&65280 == 0 {
		goto av
	}
	W = 6
	D = int32(uint32(g) >> 8)
	goto c
aw:
	W = 14
	D = int32(uint32(g) >> 16)
	goto c
ax:
	W = 22
	D = int32(uint32(g) >> 24)
	goto c
C:
	c4 = X
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16705(m, f, e, l4)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16705(m, e, f, l4)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aM = c4 - 2
	if 1 < uint32(aM) {
		c4 = aM
		goto ay
	}
	c5 = aM
	goto D
E:
	m.StepsLeft = b - 1
	Fn16705(m, f, e, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Y = e
	Z = f
	aN = B
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = l4 - 1
	if ac == 0 {
		aU = ab
		aV = aP
		goto i
	}
	c8 = ac & 7
	if c8 != 0 {
		goto az
	}
	dj = aa
	ad = ab
	aS = aP
	dk = ac
aA:
	if uint32(l4-2) < 7 {
		aU = ad
		aV = aS
		goto i
	}
	dl = aS
	dm = dk
	ae = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ad + ae
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	dn = 4
	r = dj + ae
	ei = *(*int32)(unsafe.Add(a, uint32(r+dn)))
	*(*int32)(unsafe.Add(a, uint32(q+dn))) = ei
	aT = 8
	ej = *(*int32)(unsafe.Add(a, uint32(r+aT)))
	*(*int32)(unsafe.Add(a, uint32(q+aT))) = ej
	do = 12
	ek = *(*int32)(unsafe.Add(a, uint32(r+do)))
	*(*int32)(unsafe.Add(a, uint32(q+do))) = ek
	dp = 16
	el = *(*int32)(unsafe.Add(a, uint32(r+dp)))
	*(*int32)(unsafe.Add(a, uint32(q+dp))) = el
	dq = 20
	em = *(*int32)(unsafe.Add(a, uint32(r+dq)))
	*(*int32)(unsafe.Add(a, uint32(q+dq))) = em
	dr = 24
	en = *(*int32)(unsafe.Add(a, uint32(r+dr)))
	*(*int32)(unsafe.Add(a, uint32(q+dr))) = en
	ds = 28
	eo = *(*int32)(unsafe.Add(a, uint32(r+ds)))
	*(*int32)(unsafe.Add(a, uint32(q+ds))) = eo
	dt = 32
	du = ae + dt
	dv = *(*int32)(unsafe.Add(a, uint32(r+dt)))
	dw = dm - aT
	if dw != 0 {
		dl = dv
		dm = dw
		ae = du
		goto aB
	}
	aU = ad + du
	aV = dv
i:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	goto I
az:
	c9 = aa
	aQ = ab
	da = c8
	db = aP
	dc = ac
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = db
	dd = 1
	de = dc - dd
	df = 4
	dg = aQ + df
	aR = c9 + df
	dh = *(*int32)(unsafe.Add(a, uint32(aR)))
	di = da - dd
	if di != 0 {
		c9 = aR
		aQ = dg
		da = di
		db = dh
		dc = de
		goto aC
	}
	dj = aR
	ad = dg
	aS = dh
	dk = de
	goto aA
J:
	m.StepsLeft = b - 1
	Fn16531(m, dx)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn18280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ad, J, ae, af, ag, l, n, o, x, i, g, ah, ai, aj, K int32
	var ak, al, p, y, am, z, h, an, ao, L, ap, aq, ar, q, A, as int32
	var B, c, at, au, av, N, aw, ax, r, C, ay, O, d, az, aA, P int32
	var aB, aC, aD, s, D, aE, Q, t, e, aF, aG, aH, R, aI, aJ, u int32
	var E, aK, S, f, aL, aM, T, aN, aO, aP, v, F, aQ, U, V, W int32
	var G, aR, X, aS, aT, aU, aV, H, Y, Z, aW, aa, aX, aY, I, ab int32
	var aZ, a0, a1, k, ac, j int32
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	if uint32(l0) <= 55295 {
		goto x
	}
	if uint32(l0) <= 65535 {
		goto y
	}
	if 1114111 < uint32(l0) {
		l = 3596
		goto e
	}
	if 919551 < uint32(l0) {
		l = 13368
		goto e
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[76]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+af<<1)+uint32(_consts[77]))))
	l = l0&31 + ag<<2
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[77]))))
	if n&8 == 0 {
		goto z
	}
	o = int32(uint32(n)>>3) & 8190
	x = o + 55325154
	i = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[78]))))
	if i&16384 != 0 {
		goto A
	}
	if i&128 == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i&127)+uint32(_consts[79]))))
	W = 2
	if i&256 != 0 {
		goto B
	}
	G = x + V<<1
C:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	X = aR & 15
	if X == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + 2
	m.StepsLeft = b
	return X
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55325078
	m.StepsLeft = b
	return 3
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55323504
	m.StepsLeft = b
	return 2
b:
	m.StepsLeft = b
	return j
d:
	if l0 == k {
		goto D
	}
	ac = w
E:
	j = ac ^ k
	goto b
x:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[77]))))
	l = l0&31 + ad<<2
	goto e
y:
	if uint32(l0) < 56320 {
		goto F
	}
	J = 0
G:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+J)+uint32(_consts[77]))))
	l = l0&31 + ae<<2
	goto e
F:
	J = 640
	goto G
z:
	if n&2 == 0 {
		k = l0
		goto d
	}
	k = l0 + base.I32_extend16_s(n)>>7
	goto d
a:
	H = 0
	if base.B2i32(n&2 == H)|base.B2i32(i&16 == H) == H {
		goto H
	}
	if i&1 == 0 {
		k = l0
		goto d
	}
	if i&256 == 0 {
		goto I
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	k = a0<<16 | a1
	goto d
q:
	if l0 != 931 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn18281(m, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn18281(m, l1, l2, -1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if aU == 0 {
		goto a
	}
	m.StepsLeft = b
	return 962
A:
	if l4 != 3 {
		goto r
	}
	if l0 <= 295 {
		goto J
	}
	switch l0 - 296 {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto s
	case 8:
		goto f
	default:
		goto q
	}
r:
	if base.B2i32(l0 != 304)|base.B2i32(l4 != 2) == 0 {
		goto K
	}
	if base.B2i32(l0 != 775)|base.B2i32(l4 != 2) != 0 {
		goto t
	}
	if l1 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, -1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if c < 0 {
		goto o
	}
	if c == 73 {
		j = w
		goto b
	}
	if 55296 <= uint32(c) {
		goto L
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[77]))))
	r = c&31 + ax<<2
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[77]))))
	if C&8 != 0 {
		goto M
	}
	O = C & 96
N:
	if O != 96 {
		goto o
	}
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if d < 0 {
		goto t
	}
	if d == 73 {
		goto P
	}
	if uint32(d) <= 55295 {
		goto Q
	}
	if uint32(d) <= 65535 {
		goto R
	}
	if 1114111 < uint32(d) {
		s = 3596
		goto h
	}
	if 919551 < uint32(d) {
		s = 13368
		goto h
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[76]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+aC<<1)+uint32(_consts[77]))))
	s = d&31 + aD<<2
h:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[77]))))
	if D&8 == 0 {
		goto S
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8190)+uint32(_consts[78]))))
	Q = int32(uint32(aE)>>7) & 96
T:
	if Q == 96 {
		goto O
	}
t:
	if base.B2i32(l0 != 73)|base.B2i32(l4 != 2) != 0 {
		goto u
	}
	t = 305
	if l1 == 0 {
		j = t
		goto b
	}
	m.StepsLeft = b - 1
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if e < 0 {
		j = t
		goto b
	}
	if e == 775 {
		goto U
	}
	if 55296 <= uint32(e) {
		goto V
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[77]))))
	u = e&31 + aJ<<2
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[77]))))
	if E&8 != 0 {
		goto W
	}
	S = E & 96
X:
	if S != 96 {
		j = t
		goto b
	}
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if f < 0 {
		j = t
		goto b
	}
	if f == 775 {
		goto u
	}
	if uint32(f) <= 55295 {
		goto Z
	}
	if uint32(f) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(f) {
		v = 3596
		goto j
	}
	if 919551 < uint32(f) {
		v = 13368
		goto j
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[76]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+aO<<1)+uint32(_consts[77]))))
	v = f&31 + aP<<2
j:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[77]))))
	if F&8 == 0 {
		goto ab
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8190)+uint32(_consts[78]))))
	U = int32(uint32(aQ)>>7) & 96
ac:
	if U == 96 {
		goto Y
	}
	j = t
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55325072
	m.StepsLeft = b
	return 3
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55325066
	m.StepsLeft = b
	return 3
s:
	if l1 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if g < 0 {
		goto k
	}
	if 55296 <= uint32(g) {
		goto ad
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[77]))))
	p = g&31 + al<<2
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[77]))))
	if y&8 != 0 {
		goto ae
	}
	z = y & 96
af:
	if z == 64 {
		goto w
	}
	if z != 96 {
		goto k
	}
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if h < 0 {
		goto k
	}
	if uint32(h) <= 55295 {
		goto ah
	}
	if uint32(h) <= 65535 {
		goto ai
	}
	if 1114111 < uint32(h) {
		q = 3596
		goto m
	}
	if 919551 < uint32(h) {
		q = 13368
		goto m
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[76]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+aq<<1)+uint32(_consts[77]))))
	q = h&31 + ar<<2
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[77]))))
	if A&8 == 0 {
		goto aj
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8190)+uint32(_consts[78]))))
	B = int32(uint32(as)>>7) & 96
ak:
	if B == 96 {
		goto ag
	}
	if B == 64 {
		goto w
	}
k:
	if l0 == 205 {
		goto p
	}
	if l0 != 296 {
		goto r
	}
	goto n
J:
	if uint32(l0-73) < 2 {
		goto s
	}
	switch l0 - 204 {
	case 0:
		goto v
	case 1:
		goto p
	default:
		goto a
	}
w:
	switch l0 - 73 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	switch l0 - 204 {
	case 0:
		goto v
	case 1:
		goto p
	default:
	}
	switch l0 - 296 {
	case 0:
		goto n
	default:
		j = w
		goto b
	case 6:
		goto an
	}
c:
	m.StepsLeft = b
	return 0
ad:
	if 65536 <= uint32(g) {
		goto ao
	}
	if uint32(g) < 56320 {
		goto ap
	}
	K = 0
aq:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+K)+uint32(_consts[77]))))
	p = g&31 + ak<<2
	goto l
ao:
	if 1114111 < uint32(g) {
		p = 3596
		goto l
	}
	if 919551 < uint32(g) {
		p = 13368
		goto l
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[76]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+ai<<1)+uint32(_consts[77]))))
	p = g&31 + aj<<2
	goto l
ap:
	K = 640
	goto aq
ae:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(y)>>3)&8190)+uint32(_consts[78]))))
	z = int32(uint32(am)>>7) & 96
	goto af
ah:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[77]))))
	q = h&31 + ao<<2
	goto m
ai:
	if uint32(h) < 56320 {
		goto ar
	}
	L = 0
as:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+L)+uint32(_consts[77]))))
	q = h&31 + ap<<2
	goto m
ar:
	L = 640
	goto as
aj:
	B = A & 96
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55325060
	m.StepsLeft = b
	return 2
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55325056
	m.StepsLeft = b
	return 2
al:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 55323504
	m.StepsLeft = b
	return 2
K:
	m.StepsLeft = b
	return 105
u:
	if l0 == 304 {
		goto f
	}
	goto q
U:
	if l0 != 304 {
		goto a
	}
	goto f
o:
	if l0 == 304 {
		goto f
	}
	goto a
L:
	if 65536 <= uint32(c) {
		goto at
	}
	if uint32(c) < 56320 {
		goto au
	}
	N = 0
av:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+N)+uint32(_consts[77]))))
	r = c&31 + aw<<2
	goto g
at:
	if 1114111 < uint32(c) {
		r = 3596
		goto g
	}
	if 919551 < uint32(c) {
		r = 13368
		goto g
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[76]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+au<<1)+uint32(_consts[77]))))
	r = c&31 + av<<2
	goto g
au:
	N = 640
	goto av
M:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8190)+uint32(_consts[78]))))
	O = int32(uint32(ay)>>7) & 96
	goto N
P:
	m.StepsLeft = b
	return 0
Q:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[77]))))
	s = d&31 + aA<<2
	goto h
R:
	if uint32(d) < 56320 {
		goto aw
	}
	P = 0
ax:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+P)+uint32(_consts[77]))))
	s = d&31 + aB<<2
	goto h
aw:
	P = 640
	goto ax
S:
	Q = D & 96
	goto T
V:
	if 65536 <= uint32(e) {
		goto ay
	}
	if uint32(e) < 56320 {
		goto az
	}
	R = 0
aA:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+R)+uint32(_consts[77]))))
	u = e&31 + aI<<2
	goto i
ay:
	if 1114111 < uint32(e) {
		u = 3596
		goto i
	}
	if 919551 < uint32(e) {
		u = 13368
		goto i
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[76]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+aG<<1)+uint32(_consts[77]))))
	u = e&31 + aH<<2
	goto i
az:
	R = 640
	goto aA
W:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8190)+uint32(_consts[78]))))
	S = int32(uint32(aK)>>7) & 96
	goto X
Z:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[77]))))
	v = f&31 + aM<<2
	goto j
aa:
	if uint32(f) < 56320 {
		goto aB
	}
	T = 0
aC:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+T)+uint32(_consts[77]))))
	v = f&31 + aN<<2
	goto j
aB:
	T = 640
	goto aC
ab:
	U = F & 96
	goto ac
B:
	G = x + V<<(uint(W)%32) + W
	goto C
H:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[79]))))
	Z = 0
	if i&256 == Z {
		goto aD
	}
	aa = x + Y<<2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	I = aX<<16 | aY
aE:
	if i&1024 != 0 {
		goto aF
	}
	ab = I
aG:
	m.StepsLeft = b
	return l0 + ab
aD:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(x+Y<<1))))
	I = aW
	goto aE
aF:
	ab = Z - I
	goto aG
I:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	k = aZ
	goto d
D:
	ac = -1
	goto E
}
func Fn18517(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	B = Fn18514(m, l0, U, l2)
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
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[82]))))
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
	hi = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[83])))
	bY = int32(uint32(hi*int32(uint32(ar)>>(uint(bU)%32))) >> 17)
	hj = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[84])))
	if ar != bY*hj {
		goto ae
	}
	fk = bT
af:
	bZ = int32(uint32(bY*6554) >> 16)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bY+bZ*-10)+uint32(_consts[85]))))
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
	hl = *(*int32)(unsafe.Add(a, uint32(fl<<(uint(fn)%32))+uint32(_consts[84])))
	fo = as << (uint(fn) % 32)
	hm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[84])))
	hn = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[83])))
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
	Fn18466(m, c, s, i, d)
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
	Fn17080(m, b6)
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
	Fn18520(m, l0, B, l2)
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
	Fn17080(m, hG)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[82]))))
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
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[82]))))
	ck = fJ
	goto aJ
az:
	if C == 0 {
		X = C
		goto aC
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[82]))))
	cn = fM
	goto aA
aD:
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(fO)
	Z = 1
	goto f
aE:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	fQ = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[84])))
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
	cy = Fn17078(m, cx)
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
	ct = Fn17078(m, cs<<2)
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
	cv = Fn17078(m, cu<<2)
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
	aC = 55388608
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
	gb = *(*int32)(unsafe.Add(a, uint32(cK<<2)+uint32(_consts[84])))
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
	aG = 55388608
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
	gh = *(*int32)(unsafe.Add(a, uint32(c1<<2)+uint32(_consts[84])))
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
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[82]))))
	dF = gs
	goto H
I:
	m.StepsLeft = b - 1
	br = Fn17078(m, dG)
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
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[82]))))
	dI = gx
	goto L
M:
	if aJ == 0 {
		goto bx
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[82]))))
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
	Fn17080(m, b5)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn17080(m, b7)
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
	Fn17080(m, hB)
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
func Fn19110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bP, c, bQ, bR, K, L, aw, ax, N, O, P, p, ay, Q, g, bS int32
	var az, bT, R, aA, S, aB, T, U, V, q, aC, W, X, bU, bV, e int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, aD, aE, b4, b5, b6, b7, aF, aG int32
	var Y, b8, b9, ca, aH, r, aI, j, cb, cc, aJ, cd, s, Z, k, ce int32
	var aK, cf, aL, cg, aM, ch, aN, aa, aO, t, aP, aQ, ci, cj, ck, aR int32
	var aS, cl, cm, cn, co, cp, cq, aT, u, v, aU, aV, ab, ac, cr, aW int32
	var ad, ae, aX, aY, aZ, a0, cs, a1, a2, ct, cu, a3, cv, cw, cx, a4 int32
	var h, cy, a5, cz, cA, af, a6, w, x, ag, a7, y, a8, cB, cC, a9 int32
	var cD, cE, ba, cF, cG, cH, cI, bb, cJ, cK, bc, i, cL, l, z, bd int32
	var be, cM, bf, cN, bg, bh, bi, cO, cP, cQ, A, ah, ai, aj, f, cR int32
	var bj, bk, bl, bm, bn, bo, bp, bq, cS, br, bs, B, ak, bt, cT, al int32
	var am, bu, C, D, bv, d, n, bw, E, o, an, bx, by, cU, cV, cW int32
	var cX, F, bz, bA, ao, G, ap, bB, bC, cY, cZ, aq, ar, c0, bD, H int32
	var c1, as, bE, at, bF, au, c2, c3, c4, c5, c6, bG, bH, I, bI, bJ int32
	var c7, bK, c8, c9, av, bL, da, db, dc, bM, bN, bO int32
	var dd, de, df, dg, J int64
	_ = c8
	bP = m.G0
	c = bP - 160
	m.G0 = c
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch bQ - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
a:
	m.G0 = c + 160
	m.StepsLeft = b
	return
g:
	ay = int32(uint32(N) >> 8)
	if ay != 0 {
		goto t
	}
u:
	Q = N & 255
	if 14 < uint32(Q) {
		goto h
	}
	g = l0 + 28
	if int32(1)<<(uint(Q)%32)&4879 != 0 {
		goto v
	}
	if Q != 14 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bS
	dd = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = de
	df = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = df
	az = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if az == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bT != 1 {
		goto x
	}
	R = l2 + O
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+4))))
	if base.B2i32(S == 0)|base.B2i32(S != aB) != 0 {
		W = S
		X = aB
		goto i
	}
	T = R + 1
	U = aA + 5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if q == 0 {
		W = q
		X = V
		goto i
	}
	aC = 1
	if q == V {
		T = T + aC
		U = U + aC
		goto y
	}
	W = q
	X = V
i:
	if W-X == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 8589934620
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bU)
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(bV)
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = dg
	m.StepsLeft = b - 1
	e = Fn19249(m, c+32, l3)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bX {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+69)))
	if bZ == 2 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn19252(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(ax)
	N = ax
	O = 32
	P = 1
	p = l0 + 200
	goto g
C:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(L)
	aw = base.B2i32(K&64 == 0)
	if aw|L&255 != 0 {
		N = L
		O = K << 2 & 252
		P = aw
		p = l0 + 200
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
s:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32(bR) < 3 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if K&65408 == 0 {
		goto C
	}
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l2 + ay
	goto u
b:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+202)))
	if da != 0 {
		goto D
	}
E:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bN = dc
F:
	bO = bN & 255
	if base.B2i32(bO != 219)&base.B2i32(bO != 12) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	goto a
v:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ck != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aR)
	aS = l2 + O
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2 + cn
	co = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + co
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l2 + cp
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aS + aR<<10
	cq = 20
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cq)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = c + 12
	if u == 0 {
		goto e
	}
	if aT == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if v == 0 {
		goto j
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	aV = 0
	ab = v + 4
	if ab == aV {
		ad = aV
		goto k
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if cr == 0 {
		ad = ac
		goto k
	}
	aW = 8
	ad = ac<<(uint(aW)%32) | int32(uint32(ac&65280)>>(uint(aW)%32))
k:
	ae = ad & 65535
	if uint32(ae) < uint32(aU) {
		goto G
	}
	aX = aU
H:
	aY = v + 6
	aZ = c + 14
	a0 = aX - 2
	if a0 != 0 {
		goto I
	}
J:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if cs == 0 {
		goto e
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	a2 = 8
	ct = a1<<(uint(a2)%32) | int32(uint32(a1)>>(uint(a2)%32))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(ct)
e:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if uint32(a3) <= 6 {
		goto K
	}
L:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+79)))
	a4 = 3
	h = cx & a4
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(h)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if base.B2i32(uint32(cy) < uint32(a4))|base.B2i32(2 <= uint32(h)) != 0 {
		i = h
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cz == 1 {
		goto M
	}
	if uint32(a5) <= 214 {
		i = h
		goto d
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+202)) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if P != 0 {
		goto N
	}
	bb = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bb + cH
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	cK = cJ<<8 | 255
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(cK)
	i = h
d:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = 0
	z = cL
	bd = -1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = base.I32_rotl(int32(-2), int32(uint32(l)>>2))
	cM = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cM == l-2147483647 {
		goto Q
	}
	bf = be
R:
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if cN == l - -2147483648 {
		goto S
	}
	bg = be
T:
	bh = bf & (bg & bd)
	bi = l + 2
	if bi != 128 {
		l = bi
		z = z + 8
		bd = bh
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = bh
	if P != 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if i&1 != 0 {
		goto U
	}
	A = 64
V:
	ah = A << 1
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aj = cQ + (ah + ai<<2)
	m.StepsLeft = b - 1
	f = Fn17078(m, aj)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	if f == 0 {
		goto W
	}
	if aj != 0 {
		goto X
	}
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ah != 0 {
		goto Z
	}
aa:
	bk = 1
	bl = A << (uint(bk) % 32)
	bm = f + bl
	bn = 2
	bo = int32(uint32(A) >> (uint(bk) % 32))
	bp = int32(uint32(cP-cO)>>(uint(bn)%32)) - bo
	bq = bp << (uint(bn) % 32)
	if bq != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bm + ai<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+204)))
	br = int32(uint32(cS+1) >> 6)
	if br != 0 {
		goto ad
	}
ae:
	d = c + 32
	base.MemoryFill(m, d, int32(255), int32(128))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bw)
	E = n + bw
	o = -1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	bx = int32(uint32(an)>>24) & 127
	by = d + bx
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if cU == 255 {
		goto ag
	}
ah:
	if 0 <= an {
		goto ai
	}
	if uint32(an&14680064) < 6291456 {
		goto l
	}
aj:
	if o == 254 {
		goto ak
	}
	E = E + 4
	o = o + 1
	goto af
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
c:
	m.StepsLeft = b
	return
al:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b2 != 0 {
		goto am
	}
	base.MemoryCopy(m, g, e+28, int32(184))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+69)))
	switch b4 - 1 {
	case 0:
		goto m
	case 1:
		goto an
	default:
		goto b
	}
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if b0 == 0 {
		goto al
	}
	goto B
am:
	m.StepsLeft = b - 1
	Fn19252(m, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	goto a
m:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+200)))
	if b6 == 12 {
		goto ao
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+69)))
	if b8 != 2 {
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+70)))
	if b9 != 1 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+71)))
	if ca != 2 {
		goto b
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if aH < 0 {
		goto b
	}
	r = aH & 255
	aI = r + 1
	m.StepsLeft = b - 1
	j = Fn17078(m, aI<<10)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	if j == 0 {
		goto ap
	}
	aJ = r << 10
	if aJ != 0 {
		goto aq
	}
ar:
	s = r << 24
	Z = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + Z
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if ce < 0 {
		goto at
	}
au:
	aK = k + 4
	cf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cf < 0 {
		goto av
	}
aw:
	aL = k + 8
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cg < 0 {
		goto ax
	}
ay:
	aM = k + 12
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ch < 0 {
		goto az
	}
aA:
	aN = Z + 16
	if aN != 1024 {
		Z = aN
		goto as
	}
	aa = r << 10
	aO = 256
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = j + aa
	J = -9191846837308358656
	*(*int64)(unsafe.Add(a, uint32(t))) = J
	*(*int64)(unsafe.Add(a, uint32(t+24))) = J
	*(*int64)(unsafe.Add(a, uint32(t+16))) = J
	aP = 8
	*(*int64)(unsafe.Add(a, uint32(t+aP))) = J
	aQ = aO - aP
	if aQ != 0 {
		aa = aa + 32
		aO = aQ
		goto aB
	}
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
aC:
	cj = 219
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cj)
	goto b
an:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(aE)+70)))
	if b5 < 2 {
		goto b
	}
	goto m
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+56))
	if aF&-2131755008 != -2139095040 {
		goto b
	}
	aG = int32(uint32(aF)>>24) & 127
	if aG == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aG)
	goto aC
ap:
	m.StepsLeft = b - 1
	Fn19252(m, e)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, j, cd, aJ)
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(aK))) = s
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(aM))) = s
	goto aA
j:
	cu = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cu)
	goto e
G:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ae)
	aX = ae
	goto H
I:
	base.MemoryCopy(m, aZ, aY, a0)
	goto J
n:
	bc = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(bc)
	i = bc
	goto d
K:
	if a3 != 6 {
		goto n
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if cv == 0 {
		goto n
	}
	goto L
M:
	if uint32(a5) <= 14 {
		i = h
		goto d
	}
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+202)) = uint8(cA)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a6 = 0
	w = l0 + 62
	x = a6
	ag = a6
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 2
	y = 1
	a8 = af + int32(uint32(ag)>>3)&536870910
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(af+x&56<<(uint(y)%32)+cB<<(uint(y)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w-a7))) = uint16(cC)
	a9 = 4
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(af+(x+a9)&60<<(uint(y)%32)+cD<<(uint(y)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cE)
	ba = x + 8
	if ba != 256 {
		w = w + a9
		x = ba
		ag = ag + a7
		goto aD
	}
	cF = 4095
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(cF)
	i = h
	goto d
N:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bb = cI
	goto O
Q:
	bf = -1
	goto R
S:
	bg = -1
	goto T
U:
	A = 1088
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
X:
	base.MemoryFill(m, f, int32(0), aj)
	goto Y
Z:
	base.MemoryCopy(m, f, bj, ah)
	goto aa
ab:
	base.MemoryCopy(m, bm+(ai-bp)<<2, bj+bl, bq)
	goto ac
ad:
	bs = 0
	B = bs
	ak = bs
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(f+B<<1))))
	if bt != bo {
		goto aF
	}
aG:
	if B != int32(uint32(br-1)>>4) {
		B = B + 1
		ak = ak + 32
		goto aE
	}
	goto ae
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	al = cT + ak
	am = -256
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if bu != 0 {
		goto aI
	}
aJ:
	bv = am + 16
	if bv != 0 {
		al = al + 2
		am = bv
		goto aH
	}
	goto aG
aI:
	C = am + (f + bt<<2)
	D = int32(uint32(bu) >> 4)
	*(*int32)(unsafe.Add(a, uint32(C+268))) = D + 3
	*(*int32)(unsafe.Add(a, uint32(C+264))) = D + 2
	*(*int32)(unsafe.Add(a, uint32(C+260))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(C+256))) = D
	goto aJ
o:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bH == 0 {
		goto b
	}
	I = 0
	bI = bH
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = c + 32
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(bJ+I))))
	if 64 <= c7 {
		goto aL
	}
	av = bI
aM:
	bL = I + 1
	if uint32(bL) < uint32(av&255) {
		I = bL
		bI = av
		goto aK
	}
	goto b
aN:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = o + 1
	bz = cX | int32(uint32(F)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
	bA = 255
	if uint32(F) <= 254 {
		goto aO
	}
	bD = bz
	H = bA
aP:
	c1 = bD | int32(uint32(H)>>5)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c1)
	if F <= H {
		goto aQ
	}
aR:
	goto o
ag:
	m.StepsLeft = b - 1
	Fn19111(m, n, d, bx)
	a = m.M
	b = m.StepsLeft
	goto ah
l:
	goto aN
ai:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	if cV < 0 {
		goto aj
	}
	goto l
ak:
	cW = 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cW)
	goto o
aO:
	ao = n + 1020
	G = bA
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bB = int32(uint32(ap)>>24) & 127
	bC = d + bB
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if cY == 255 {
		goto aT
	}
aU:
	if 0 <= ap {
		goto aV
	}
	if uint32(ap&14680064) < 6291456 {
		ar = G
		goto p
	}
aW:
	aq = G - 1
	if uint32(F) < uint32(aq) {
		ao = ao - 4
		G = aq
		goto aS
	}
	ar = aq
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bD = c0
	H = ar
	goto aP
aT:
	m.StepsLeft = b - 1
	Fn19111(m, n, d, bB)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	if cZ < 0 {
		goto aW
	}
	ar = G
	goto p
aQ:
	as = E
	bE = o
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	bF = int32(uint32(at)>>24) & 127
	au = d + bF
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if c2 == 255 {
		goto aY
	}
aZ:
	if 0 <= at {
		goto q
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	c4 = c3 | 64
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(c4)
	if at&12582912 != 0 {
		goto q
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c6 = c5 | 64
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c6)
q:
	bG = bE + 1
	if uint32(bG) < uint32(H) {
		as = as + 4
		bE = bG
		goto aX
	}
	goto aR
aY:
	m.StepsLeft = b - 1
	Fn19111(m, n, d, bF)
	a = m.M
	b = m.StepsLeft
	goto aZ
aL:
	bK = 0
	m.StepsLeft = b - 1
	c8 = Fn19112(m, g, bJ, I, bK, bK, g)
	a = m.M
	b = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	av = c9
	goto aM
a0:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bM != 1 {
		bN = bM
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 55402364
	goto a
D:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if db != 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 55402292
	goto E
}
func Fn19215(m *base.Module, l0 int32, l1 int32) {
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
	c3 = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[90])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(bT<<(uint(bU)%32))+uint32(_consts[91])))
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
func Fn19288(m *base.Module, l0 int32, l1 int32) {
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
	gh = Fn17209(m, aX, cr)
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
	Fn19302(m, l0, l1)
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
	cF = Fn17209(m, a0, cC)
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
	Fn19302(m, l0, l1)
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
	gJ = Fn17209(m, a1, cG)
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
	Fn19302(m, l0, l1)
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
	Fn18545(m, cT, base.I32_extend8_s(dd), 0, 1)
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
	Fn18545(m, d+56, base.I32_extend8_s(eI), aQ, 0)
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
	iK = Fn17209(m, ci, fQ)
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
	Fn19302(m, l0, l1)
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
	f4 = Fn17209(m, cl, f1)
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
	Fn19302(m, l0, l1)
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
	jb = Fn17209(m, cm, f5)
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
	Fn19302(m, l0, l1)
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
	gl = Fn17209(m, aZ, aY)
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
	gN = Fn17209(m, a3, a2)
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
	iO = Fn17209(m, ck, cj)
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
	jf = Fn17209(m, co, cn)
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
func Fn19714(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>4))+uint32(_consts[92]))))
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
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[92]))))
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
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>4))+uint32(_consts[92]))))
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
	bd = int32(uint32(aJ&240)>>4) + 23198528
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
	bd = z&15 + 8971421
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
	bh = int32(uint32(z)>>4) + 23198528
	bi = N & 7
	goto v
aD:
	if 239 < uint32(N) {
		goto aG
	}
	bh = N&15 + 8971421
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
	cS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bq)>>4))+uint32(_consts[93]))))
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
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[94]))))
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
	bI = int32(uint32(aR&240)>>4) + 23198528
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
	bI = B&15 + 8971421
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
	bM = int32(uint32(B)>>4) + 23198528
	bN = P & 7
	goto w
N:
	if 239 < uint32(P) {
		goto aP
	}
	bM = P&15 + 8971421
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
	bT = int32(uint32(R)>>4)&11 + 23198528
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
	bT = l&15 + 8971421
	goto aT
S:
	if uint32(H) <= 239 {
		goto aU
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[92]))))
	if int32(uint32(c7)>>(uint(H&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	goto x
aU:
	bV = H & 15
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[94]))))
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
func Fn19986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, cI, d, cJ, cK, bi, cL, bj, bk, cM, aq, ar, cN, as, n, bl int32
	var w, c, Q, f, cO, x, cP, bm, cQ, cR, cS, cT, cU, cV, y, cW int32
	var bn, cX, cY, cZ, bo, c0, c1, c2, bp, c3, c4, z, c5, c6, o, c7 int32
	var c8, c9, da, db, dc, bq, at, dd, de, p, df, dg, br, bs, au, dh int32
	var R, di, dj, dk, dl, dm, dn, bt, do, bu, dp, bv, av, dq, aw, bw int32
	var dr, bx, ds, dt, by, du, dv, dw, A, dx, dy, dz, dA, bz, bA, dB int32
	var bB, dC, bC, ax, dD, ay, bD, dE, bE, dF, S, bF, bG, dG, bH, bI int32
	var dH, bJ, T, az, bK, bL, aA, aB, dI, B, dJ, bM, aC, dK, h, dL int32
	var C, dM, aD, bN, aE, U, bO, D, bP, bQ, aF, V, W, X, Y, bR int32
	var bS, bT, Z, aa, aG, ab, bU, aH, dN, aI, ac, aJ, aK, E, ad, aL int32
	var aM, ae, bV, bW, bX, aN, aO, aP, aQ, aR, F, bY, bZ, b0, b1, b2 int32
	var dO, b3, b4, dP, dQ, dR, dS, dT, dU, dV, aS, af, dW, b5, b6, aT int32
	var ag, ah, b7, b8, dX, dY, dZ, d0, e, i, aU, q, d1, d2, d3, d4 int32
	var b9, d5, d6, d7, ca, d8, d9, G, ai, cb, ea, eb, ec, ed, cc, aj int32
	var cd, ee, ef, eg, eh, H, ce, ei, ej, cf, aV, aW, ek, el, em, ak int32
	var I, en, eo, al, ep, eq, er, es, et, eu, ev, ew, cg, aX, ex, ey int32
	var ez, aY, ch, aZ, a0, eA, eB, eC, am, ci, r, eD, g, eE, cj, ck int32
	var eF, eG, cl, eH, cm, cn, eI, eJ, co, eK, cp, cq, eL, eM, eN, s int32
	var an, J, eO, cr, t, eP, eQ, eR, eS, eT, eU, a1, eV, eW, eX, j int32
	var a2, cs, a3, eY, ao, eZ, a4, a5, e0, K, ct, a6, cu, e1, a7, ap int32
	var a8, cv, cw, cx, u, e2, cy, a9, e3, L, e4, ba, bb, cz, cA, bc int32
	var cB, bd, cC, cD, cE, cF, cG, N, be, e5, O, v, e6, e7, e8, e9 int32
	var fa, fb, bf, fc, fd, fe, bg, ff, fg, fh, fi, cH, fj, fk, fl, fm int32
	var bh, fn, fo, k, fp, fq, fr, l int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dm, dz, dT, dX, dZ, eq, ev, eL, eQ, e7, ff, fh, fj, fl, fn, fp
	P = 0
	cI = m.G0
	d = cI - 144
	m.G0 = d
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P < cJ {
		l = d
		goto b
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(cK) <= 31 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	l = d
b:
	m.G0 = l + 144
	m.StepsLeft = b
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = d
	goto b
H:
	bj = 1
	bk = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aq < bk {
		goto I
	}
	ar = aq >> 5
J:
	if uint32(ar) <= uint32(bk) {
		w = 65535
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aq&2 != 0 {
		goto K
	}
	as = cN
L:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(as+0))))
	if n&63488 != 55296 {
		w = n
		goto e
	}
	if n&1024 == 0 {
		goto M
	}
	w = n
e:
	c = w
N:
	if uint32(c) < 65536 {
		goto O
	}
	Q = 2
P:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cO != 0 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bn != 0 {
		goto R
	}
	if 1114112 <= uint32(c) {
		goto S
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+52))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	if c7 <= c {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if c&2096128 == 55296 {
		goto U
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(c)>>9)&8388604)))
	bq = dc + int32(uint32(c)>>5)&63
V:
	at = 2
	dd = *(*int32)(unsafe.Add(a, uint32(o+bq<<(uint(at)%32)+2176)))
	de = *(*int32)(unsafe.Add(a, uint32(db+dd<<(uint(at)%32)+c&31<<(uint(at)%32))))
	p = de
f:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(df) <= 31 {
		goto W
	}
	au = bj
X:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+457)))
	if dh != 0 {
		goto Y
	}
	e = l0
	i = d
Z:
	if p == 192 {
		goto aa
	}
	H = p
ab:
	ce = H & 207
	if au != 0 {
		goto ac
	}
	if ce == 199 {
		goto ad
	}
ae:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn19959(m, ei, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
o:
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+456)) = uint8(fr)
	l = i
	goto b
F:
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	if base.B2i32(cL == 0) == 0 {
		goto H
	}
	goto G
I:
	ar = cM
	goto J
K:
	as = l2 + 6
	goto L
M:
	if 1 == ar {
		w = n
		goto e
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(as+2))))
	if bl&64512 != 56320 {
		w = n
		goto e
	}
	c = n<<10 + bl - 56613888
	goto N
O:
	Q = bj
	goto P
Q:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c) <= 55295 {
		goto af
	}
	if uint32(c) <= 65535 {
		goto ag
	}
	if 1114112 <= uint32(c) {
		goto ah
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cS <= c {
		goto ai
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(c)>>10)&4194302)+uint32(_consts[97]))))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(c)>>4)&126+cU<<1))))
	y = c&31 + cV<<2
g:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(x+y<<1))))
	p = cW
	goto f
af:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(c)>>4)&268435454))))
	y = c&31 + cP<<2
	goto g
ag:
	if uint32(c) < 56320 {
		goto aj
	}
	bm = 0
ak:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(x+bm+int32(uint32(c)>>4)&268435454))))
	y = c&31 + cQ<<2
	goto g
aj:
	bm = 640
	goto ak
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = cR + 128
	goto g
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	y = cT
	goto g
R:
	if uint32(c) <= 55295 {
		goto al
	}
	if uint32(c) <= 65535 {
		goto am
	}
	if 1114111 < uint32(c) {
		z = 128
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if c1 <= c {
		goto an
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>10)&4194302)+uint32(_consts[97]))))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>4)&126+c3<<1))))
	z = c&31 + c4<<2
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(bn+z<<2)))
	p = c5
	goto f
al:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+int32(uint32(c)>>4)&268435454))))
	z = c&31 + cY<<2
	goto h
am:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c) < 56320 {
		goto ao
	}
	bo = 0
ap:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+bo+int32(uint32(c)>>4)&268435454))))
	z = c&31 + c0<<2
	goto h
ao:
	bo = 640
	goto ap
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	z = c2
	goto h
S:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	p = c6
	goto f
T:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	da = *(*int32)(unsafe.Add(a, uint32(c8+c9<<2-16)))
	p = da
	goto f
U:
	bq = int32(uint32(c)>>5) + 320
	goto V
W:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	br = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if br < 0 {
		goto aq
	}
	bs = br >> 5
ar:
	au = base.B2i32(Q < bs)
	goto X
aq:
	bs = dg
	goto ar
c:
	m.StepsLeft = b - 1
	fp = Fn17192(m, k+80)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	l = k
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bh
	m.StepsLeft = b - 1
	fn = Fn17192(m, d+16)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	k = d
	goto c
Y:
	m.StepsLeft = b - 1
	R = Fn17850(m, l4)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 23198628
	dj = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	m.StepsLeft = b - 1
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, l2, d+80, l4)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if bt&1 != 0 {
		goto as
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if bu&1 != 0 {
		k = d
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = base.I32_extend16_s(bt)
	if bv < 0 {
		goto at
	}
	av = bv >> 5
au:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aw = base.I32_extend16_s(bu)
	if aw < 0 {
		goto av
	}
	bw = aw >> 5
aw:
	if av != bw {
		k = d
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if aw&2 != 0 {
		goto ax
	}
	bx = dr
ay:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if dt&2 != 0 {
		goto az
	}
	by = ds
aA:
	m.StepsLeft = b - 1
	du = Fn24540(m, by, bx, av<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(du == 0) == 0 {
		k = d
		goto c
	}
aB:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if 32 <= uint32(dv) {
		goto aC
	}
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aS < 0 {
		goto aE
	}
	af = aS >> 5
aF:
	if base.B2i32(af <= Q)|base.B2i32(af <= 0) != 0 {
		goto p
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aS&2 != 0 {
		goto aG
	}
	b5 = dW
aH:
	b6 = af
	aT = b5
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	ah = 65535
	if base.B2i32(uint32((ag+21504)&ah) < 11172)|base.B2i32(uint32((ag-4519)&ah) < 28)|(base.B2i32(uint32((ag-4352)&ah) < 19)|base.B2i32(uint32((ag-4449)&ah) <= 20)) == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	k = d
	goto c
a:
	m.StepsLeft = b
	return
as:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if do&1 != 0 {
		goto aB
	}
	k = d
	goto c
at:
	av = dp
	goto au
av:
	bw = dq
	goto aw
ax:
	bx = d + 86
	goto ay
az:
	by = l2 + 6
	goto aA
p:
	m.StepsLeft = b - 1
	dZ = Fn17192(m, d+80)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	e = l0
	i = d
	goto Z
q:
	b8 = 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = b8
	m.StepsLeft = b - 1
	dX = Fn17192(m, d+b8)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	k = d
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 23198628
	dw = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(dw)
	A = d + 16
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	m.StepsLeft = b - 1
	dz = m.T0[dy].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, l1, A, l4)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bz = 0
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bA&1 != 0 {
		goto aK
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if bB&1 != 0 {
		S = bz
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = base.I32_extend16_s(bA)
	if bC < 0 {
		goto aL
	}
	ax = bC >> 5
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ay = base.I32_extend16_s(bB)
	if ay < 0 {
		goto aN
	}
	bD = ay >> 5
aO:
	if ax != bD {
		S = bz
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if ay&2 != 0 {
		goto aP
	}
	bE = dE
aQ:
	m.StepsLeft = b - 1
	dF = Fn17204(m, l1, bE, ax)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(dF != 0)
m:
	if S == 0 {
		goto q
	}
	bF = 0
	bG = 2147483647
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bH&2 != 0 {
		goto aR
	}
	bI = dG
aS:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = base.I32_extend16_s(bH)
	if bJ < 0 {
		goto aT
	}
	T = bJ >> 5
aU:
	if bF < T {
		goto aV
	}
	az = T
aW:
	bK = T - az
	if bG < bK {
		goto aX
	}
	bL = bK
aY:
	m.StepsLeft = b - 1
	aA = Fn17128(m, bI+az<<1, bL)
	a = m.M
	b = m.StepsLeft
	if 2 < aA {
		goto q
	}
	aB = 0
	dI = m.G0
	B = dI - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aB
	dJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dJ <= aB {
		goto aZ
	}
	b3 = aB
a0:
	m.G0 = B + 16
	if b3 != aA {
		bh = 27
		goto l
	}
	b4 = 16
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	dQ = Fn17853(m, dP)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		bh = b4
		goto l
	}
	if aA == 2 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	dT = Fn17192(m, d+16)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aD
aK:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	S = dB & 1
	goto m
aL:
	ax = dC
	goto aM
aN:
	bD = dD
	goto aO
aP:
	bE = d + 22
	goto aQ
aR:
	bI = l1 + 6
	goto aS
aT:
	T = dH
	goto aU
aV:
	az = bF
	goto aW
aX:
	bL = bG
	goto aY
aZ:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aC = base.I32_extend16_s(bM)
	if bM&17 != 0 {
		h = 0
		goto r
	}
	if aC&2 != 0 {
		h = l1 + 6
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = dK
r:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC < 0 {
		goto a3
	}
	C = aC >> 5
a4:
	dM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dM <= 0 {
		goto a5
	}
a6:
	dO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b3 = dO
	goto a0
a3:
	C = dL
	goto a4
a5:
	aD = 0
	if base.B2i32(d == aD)|base.B2i32(h == aD)&base.B2i32(C != aD)|base.B2i32(C < -1) != 0 {
		goto a7
	}
	bN = B + 12
	if d != 0 {
		goto a8
	}
	aE = 0
a9:
	if C < 0 {
		goto ba
	}
	if h != 0 {
		goto bb
	}
	bT = 0
bc:
	aI = d
	ac = bT
	aJ = h
	aK = P
bd:
	if uint32(ac) <= uint32(aJ) {
		aQ = aI
		aR = aK
		goto s
	}
	E = aI
	ad = aJ
	aL = aK
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = ad + 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ae&63488 == 55296 {
		goto bf
	}
	bW = ae
bg:
	bX = bW
	aN = aM
bh:
	if uint32(E) < uint32(aE) {
		goto bi
	}
	aO = E
	aP = aL + 1
bj:
	if uint32(aN) < uint32(ac) {
		E = aO
		ad = aN
		aL = aP
		goto be
	}
	aQ = aO
	aR = aP
s:
	F = (aQ-d)>>2 + aR
	if bN != 0 {
		goto bk
	}
bl:
	bY = 0
	if base.B2i32(l4 == bY)|base.B2i32(F < bY) != 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bZ {
		goto i
	}
	if F < 4 {
		goto bm
	}
	if F == 4 {
		goto bn
	}
	b1 = 15
bo:
	b2 = b1
bp:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b2
i:
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto i
a8:
	aE = d + 16
	goto a9
n:
	if aG == 0 {
		aQ = Z
		aR = ab
		goto s
	}
	bU = aa
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = bU + 2
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if dN != 0 {
		bU = aH
		goto bq
	}
	aI = Z
	ac = aH
	aJ = aa
	aK = ab
	goto bd
br:
	Z = d
	aa = h
	aG = base.B2i32(U != bO)
	ab = P
	goto n
ba:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	bO = 0
	if base.B2i32(U == bO)|base.B2i32(U&63488 == 55296) != 0 {
		goto br
	}
	D = d
	bP = U
	bQ = h
	aF = P
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) < uint32(aE) {
		goto bt
	}
	V = D
	W = aF + 1
bu:
	X = bQ + 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bR = 0
	bS = base.B2i32(Y != bR)
	if Y == bR {
		Z = V
		aa = X
		aG = bS
		ab = W
		goto n
	}
	if Y&63488 != 55296 {
		D = V
		bP = Y
		bQ = X
		aF = W
		goto bs
	}
	Z = V
	aa = X
	aG = bS
	ab = W
	goto n
bt:
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	V = D + 4
	W = aF
	goto bu
bb:
	bT = h + C<<1
	goto bc
bf:
	if ae&1024|base.B2i32(uint32(ac) <= uint32(aM)) != 0 {
		goto bv
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bV&64512 == 56320 {
		bX = ae<<10 + bV - 56613888
		aN = ad + 4
		goto bh
	}
bv:
	bW = 65533
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	aO = E + 4
	aP = aL
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(bN))) = F
	goto bl
bm:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(d+F<<2))) = b0
	if bZ == -124 {
		b2 = b0
		goto bp
	}
	goto i
bn:
	b1 = -124
	goto bo
a1:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 1 < uint32(dS-12441) {
		bh = b4
		goto l
	}
	goto a2
aE:
	af = dV
	goto aF
aG:
	b5 = l2 + 6
	goto aH
aJ:
	b7 = b6 - 1
	if b7 != 0 {
		b6 = b7
		aT = aT + 2
		goto aI
	}
	goto p
ac:
	if ce != 199 {
		goto bw
	}
	ch = e + 60
	aZ = int32(uint32(H) >> 13)
	a0 = 0
	if aZ < a0 {
		am = a0
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if eA <= aZ {
		am = a0
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+aZ<<2)))
	am = eC
t:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = 1
	ci = am
bx:
	m.StepsLeft = b - 1
	r = Fn17188(m, i+80, l2, Q)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	g = i + 16
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	cj = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cj < 0 {
		goto by
	}
	ck = int32(uint32(cj) >> 5)
bz:
	eF = ck & 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(eF)
	eG = 34
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(eG)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23198628
	cl = 0
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cm < cl {
		goto bA
	}
	cn = cm >> 5
bB:
	m.StepsLeft = b - 1
	eI = Fn17230(m, g, l1, cl, cn)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	co = 0
	eK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cp = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if cp < co {
		goto bC
	}
	cq = cp >> 5
bD:
	m.StepsLeft = b - 1
	eL = Fn17230(m, eI, r, co, cq)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17698(m, e+304, r)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	s = e + 60
	an = ci
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if J < 0 {
		goto bF
	}
	a1 = 0
	if J < a1 {
		j = a1
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if eV <= J {
		j = a1
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+J<<2)))
	j = eX
u:
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	if cs&1 != 0 {
		goto bG
	}
	a3 = 0
	eY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a2 < a3 {
		goto bH
	}
	ao = a2 >> 5
bI:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = base.I32_extend16_s(cs)
	if a4&2 != 0 {
		goto bJ
	}
	a5 = eZ
bK:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a4 < 0 {
		goto bL
	}
	K = a4 >> 5
bM:
	ct = 0
	if ct < K {
		goto bN
	}
	a6 = ct
bO:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cu&1 != 0 {
		N = 255
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = base.I32_extend16_s(cu)
	if a7 < 0 {
		goto bP
	}
	ap = a7 >> 5
bQ:
	if a3 < ap {
		goto bR
	}
	a8 = ap
bS:
	cv = ap - a8
	if ao < cv {
		goto bT
	}
	cw = cv
bU:
	cx = 0
	if cx <= ao {
		goto bV
	}
	u = cx
bW:
	if a5 == 0 {
		goto bX
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cy = K >> 31 & K << 1
	a9 = a5 + cy
	if a6 < 0 {
		goto bY
	}
	L = a6
bZ:
	e4 = base.B2i32(u < L)
	ba = base.B2i32(L < u) - e4
	if u < L {
		goto b0
	}
	bb = L
b1:
	if bb <= 0 {
		N = ba
		goto j
	}
	if a7&2 != 0 {
		goto b2
	}
	cz = e2
b3:
	cA = a8<<1 + cz
	if cA == a9 {
		N = ba
		goto j
	}
	bc = cA
	cB = bb + 1
	bd = a9
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if cC == cD {
		goto b5
	}
	N = int32(uint32(cC-cD)>>15) | 1
j:
	be = base.I32_extend8_s(N)
b6:
	if 0 <= be {
		cH = be
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e5 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if 524287 < O {
		goto w
	}
	m.StepsLeft = b - 1
	v = Fn17078(m, 88)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if v != 0 {
		goto b7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e9 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
x:
	m.StepsLeft = b - 1
	Fn17338(m, s, v, l4)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fb {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(an)+84)) = O
	bf = 0
	if O < bf {
		bg = bf
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fc <= O {
		bg = bf
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+O<<2)))
	bg = fe
y:
	*(*int32)(unsafe.Add(a, uint32(bg)+84)) = J
z:
	m.StepsLeft = b - 1
	fj = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fl = Fn17192(m, r)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto o
ad:
	cf = e + 60
	aV = int32(uint32(H) >> 13)
	aW = 0
	if aV < aW {
		ak = aW
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if ek <= aV {
		ak = aW
		goto A
	}
	el = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	em = *(*int32)(unsafe.Add(a, uint32(el+aV<<2)))
	ak = em
A:
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = 1
	goto o
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(c) <= 55295 {
		goto b8
	}
	if uint32(c) <= 65535 {
		goto b9
	}
	if 1114111 < uint32(c) {
		G = 128
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if d6 <= c {
		goto ca
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+int32(uint32(c)>>10)&4194302)+uint32(_consts[97]))))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+int32(uint32(c)>>4)&126+d8<<1))))
	G = c&31 + d9<<2
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d1+G<<2)))
	cb = 192
	if ai&cb != cb {
		goto cb
	}
	switch ai&15 - 10 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	case 3:
		cc = -1
		goto ce
	}
cb:
	cc = ai
ce:
	aj = cc
B:
	if (au^-1)&base.B2i32(aj&206 != 200) != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cd = Fn19987(m, e, c, aj, 1, l4)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn19959(m, ef, c, cd, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eh {
		l = i
		goto b
	}
	H = cd
	goto ab
b8:
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+int32(uint32(c)>>4)&268435454))))
	G = c&31 + d3<<2
	goto k
b9:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(c) < 56320 {
		goto cf
	}
	b9 = 0
cg:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4+b9+int32(uint32(c)>>4)&268435454))))
	G = c&31 + d5<<2
	goto k
cf:
	b9 = 640
	goto cg
ca:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	G = d7
	goto k
cd:
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aj = ed
	goto B
cc:
	ea = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+int32(uint32(ai)>>11)&2097148)))
	aj = eb
	goto B
bw:
	I = i + 80
	en = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(en)
	eo = 34
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(I))) = 23198628
	m.StepsLeft = b - 1
	al = Fn19985(m, e, I, H, l4)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eq = Fn17192(m, I)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < es {
		l = i
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn19959(m, et, c, al<<13|199, l4)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ev = Fn17657(m, e+84, c)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cg = e + 60
	aX = 0
	if al < aX {
		aY = aX
		goto C
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ex <= al {
		aY = aX
		goto C
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+al<<2)))
	aY = ez
C:
	ci = aY
	goto bx
by:
	ck = eE
	goto bz
bA:
	cn = eH
	goto bB
bC:
	cq = eK
	goto bD
ch:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = l3
	goto z
v:
	if cH != 0 {
		an = j
		goto bE
	}
	goto ch
d:
	m.StepsLeft = b - 1
	ff = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fh = Fn17192(m, r)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	l = i
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto d
bF:
	eO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eO {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if 524287 < cr {
		goto w
	}
	m.StepsLeft = b - 1
	t = Fn17078(m, 88)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if t != 0 {
		goto ci
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eS {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
D:
	m.StepsLeft = b - 1
	Fn17338(m, s, t, l4)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eU {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(an)+84)) = cr
	goto z
ci:
	m.StepsLeft = b - 1
	eQ = Fn17186(m, t+4, g)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = l3
	goto D
bG:
	cH = (a2 ^ -1) & 1
	goto v
bH:
	ao = eY
	goto bI
bJ:
	a5 = j + 10
	goto bK
bL:
	K = e0
	goto bM
bN:
	a6 = K
	goto bO
bP:
	ap = e1
	goto bQ
bR:
	a8 = a3
	goto bS
bT:
	cw = ao
	goto bU
bV:
	u = cw
	goto bW
bX:
	be = base.I32_extend8_s(base.B2i32(u != 0))
	goto b6
bY:
	m.StepsLeft = b - 1
	e3 = Fn17119(m, a9+cy)
	a = m.M
	b = m.StepsLeft
	L = e3
	goto bZ
b0:
	bb = u
	goto b1
b2:
	cz = i + 22
	goto b3
b5:
	cE = 2
	cF = 1
	cG = cB - cF
	if cF < cG {
		bc = bc + cE
		cB = cG
		bd = bd + cE
		goto b4
	}
	N = ba
	goto j
b7:
	m.StepsLeft = b - 1
	e7 = Fn17186(m, v+4, g)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = l3
	goto x
}
func Fn21252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bM, c, x, bN, q, bO, u, aC, bP, ad, aD, aE, aF, bQ, aG int32
	var ae, bR, af, y, ag, ah, bS, bT, aH, bU, bV, ai, bW, bX, aI, bY int32
	var bZ, J, aJ, b0, b1, aK, aL, b2, i, j, z, aj, aM, aN, aO, K int32
	var A, b3, aP, aQ, ak, al, aR, aS, b4, b5, aT, L, aU, N, aV, b6 int32
	var b7, aW, aX, aY, b8, b9, ca, k, l, am, aZ, a0, a1, cb, a2, an int32
	var cc, cd, ce, a3, a4, O, P, Q, R, a5, a6, a7, a8, a9, ao, ba int32
	var bb, ap, aq, ar, n, S, cf, T, cg, ch, as, bc, ci, at, bd, cj int32
	var be, ck, cl, cm, cn, co, cp, cq, cr, cs, B, au, U, ct, o, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, bf, cH, bg, cI int32
	var r, av, bh, bi, cJ, bj, cK, V, aw, bk, p, bl, cL, h, g, cM int32
	var bm, bn, bo, cN, cO, cP, cQ, cR, ax, bp, cS, cT, cU, cV, cW, f int32
	var ay, cX, W, cY, bq, br, cZ, c0, c1, c2, v, X, bs, c3, Y, c4 int32
	var c5, Z, d, c6, c7, bt, bu, c8, c9, aa, da, db, dc, bv, ab, dd int32
	var de, df, dg, bw, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, az, dB, dC, bx, dD, by, dE, dF int32
	var dG, bz, dH, dI, dJ, dK, bA, aA, bB, dL, dM, dN, dO, dP, ac, dQ int32
	var dR, w, dS, dT, dU, dV, bC, C, dW, dX, dY, bD, dZ, bE, D, bF int32
	var bG, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, s, eg, bH, eh, ei, ej, ek, el, aB, em, en, eo, ep, eq, bI int32
	var bJ, bK, E, F, G, H, I, er, t, es, et int32
	var bL int64
	var eu float64
	_, _, _, _, _, _, _, _, _, _, _, _ = cl, cv, cx, cV, c6, df, dj, dn, dr, dO, dQ, es
	e = 0
	bM = m.G0
	c = bM - 464
	m.G0 = c
	m.StepsLeft = b - 1
	x = Fn17525(m, c+260)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = q
	m.StepsLeft = b - 1
	Fn18195(m, q)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-7) <= 4294967289 {
		goto B
	}
	ad = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD != 6 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aG != 0 {
		ae = aG
		goto m
	}
	af = e
	y = 0
n:
	ag = 1
	if u == ag {
		goto h
	}
	ah = l0 - -64
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bS == 4 {
		goto D
	}
	aH = 2
	m.StepsLeft = b - 1
	bU = Fn715(m, ah, c+256, aH)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		a3 = aH
		a4 = ah
		goto o
	}
E:
	if uint32(u) < 3 {
		goto h
	}
	ai = l0 + 80
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bW == 4 {
		goto F
	}
	aI = 3
	m.StepsLeft = b - 1
	bY = Fn715(m, ai, c+252, aI)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		a3 = aI
		a4 = ai
		goto o
	}
G:
	if u == 3 {
		goto h
	}
	J = l0 + 96
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aJ - 6 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	if aJ == 1 {
		i = e
		j = e
		goto c
	}
I:
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn708(m, J, aK)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if aL != 0 {
		i = e
		j = aL
		goto c
	}
	E = 9
	F = aK
	G = J
	H = e
	I = 35
d:
	m.StepsLeft = b - 1
	Fn691(m, E, F, H, I, G)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	t = -1
b:
	m.StepsLeft = b - 1
	es = Fn17523(m, x)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et == 0 {
		m.G0 = c + 464
		m.StepsLeft = b
		return t
	}
a:
	m.StepsLeft = b
	return 0
B:
	aC = 1
	m.StepsLeft = b - 1
	Fn690(m, aC, 6)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	E = aC
	F = e
	G = e
	H = e
	I = 0
	goto d
p:
	E = 9
	F = bJ
	G = bK
	H = 0
	I = 5
	goto d
m:
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae + 16
	y = bR
	goto n
C:
	aE = 1
	if aD == aE {
		af = e
		y = 0
		goto n
	}
	m.StepsLeft = b - 1
	aF = Fn708(m, ad, 1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aF != 0 {
		ae = aF
		goto m
	}
	bJ = aE
	bK = ad
	goto p
q:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = n - 32
	m.StepsLeft = b - 1
	Fn18195(m, S)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	T = n - 24
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if cg != 0 {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bc = 0
	if base.B2i32(4294967293 < uint32(as))|base.B2i32(as&-132 == bc) == bc {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bd = 0
	if base.B2i32(4294967293 < uint32(at))|base.B2i32(at&-132 == bd) == bd {
		goto M
	}
	be = -2
	if base.B2i32(at == be)|base.B2i32(as != be) == 0 {
		goto N
	}
	if 157 <= uint32(y) {
		goto O
	}
	if y == 0 {
		goto P
	}
	B = af
Q:
	au = c + 28
	m.StepsLeft = b - 1
	U = Fn21858(m, B)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if U != 0 {
		goto R
	}
	o = B
S:
	m.StepsLeft = b - 1
	Fn17542(m, au, o)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn17530(m, x, au)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn17523(m, au)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+200)))
	if cz != 0 {
		goto r
	}
	switch y {
	case 0:
		goto i
	case 1:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	cA = Fn17544(m, x)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if cC != 0 {
		goto i
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	m.StepsLeft = b - 1
	Fn698(m, 1, 8752610, c+16)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
s:
	s = 0
e:
	if U != 0 {
		goto U
	}
V:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if bH != 0 {
		goto W
	}
X:
	if s == 0 {
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if ei != 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
t:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if aB == 0 {
		goto u
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+243)))
	if em&1 == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
u:
	eq = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < eq {
		goto Y
	}
	bI = 0
Z:
	t = bI
	goto b
v:
	ao = a9
	ba = a5
	bb = a6
	ap = a7
	aq = a8
	ar = 0
	goto q
f:
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = 0
	goto v
h:
	O = 0
	P = ag
	Q = e
	R = e
	goto f
o:
	E = 9
	F = a3
	G = a4
	H = e
	I = 0
	goto d
D:
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bT
	goto E
F:
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bX
	goto G
c:
	if uint32(u) < 5 {
		goto aa
	}
	z = l0 + 112
	aj = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aM == 8 {
		goto ab
	}
	aW = aM
ac:
	aX = 1
	switch aW&255 - aX {
	case 0:
		k = aj
		l = aX
		goto g
	default:
	case 3:
		goto ad
	}
	aY = 5
	m.StepsLeft = b - 1
	b8 = Fn715(m, z, c+248, aY)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto ae
	}
	k = aj
	l = 0
g:
	if u != 6 {
		O = k
		P = l
		Q = i
		R = j
		goto f
	}
	am = l0 + 128
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aZ != 6 {
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a2 == 0 {
		O = k
		P = l
		Q = i
		R = j
		goto f
	}
	an = a2
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an + 16
	ba = k
	bb = l
	ap = i
	aq = j
	ar = cc
	goto q
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	i = e
	j = b1
	goto c
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	i = b0
	j = e
	goto c
aa:
	O = 0
	P = ag
	Q = i
	R = j
	goto f
ae:
	cd = *(*int32)(unsafe.Add(a, _consts[100]))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	E = 8
	F = aY
	G = z
	H = ce + 16
	I = 0
	goto d
ab:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	K = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	if K == A {
		goto ah
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if b3&1 != 0 {
		goto ai
	}
	aT = K
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(L == A)
	if L == A {
		N = aU
		goto j
	}
	if L != 0 {
		aT = L
		goto aj
	}
	N = aU
j:
	aV = N
ak:
	if aV != 0 {
		goto al
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	aW = b7
	goto ac
ah:
	k = aO
	l = aN
	goto g
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if aP == 0 {
		goto am
	}
	aQ = aP + 1
	ak = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = aQ - 1
	aR = 0
	aS = base.B2i32(al != aR)
	if al == aR {
		N = aS
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+288))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+ak)))
	if b5 != A {
		aQ = al
		ak = ak + 4
		goto an
	}
	N = aS
	goto j
am:
	aV = 0
	goto ak
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b6
	l = aN
	goto g
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = ca
	k = aj
	l = 0
	goto g
af:
	if aZ == 1 {
		a5 = k
		a6 = l
		a7 = i
		a8 = j
		a9 = 0
		goto v
	}
	a0 = 6
	m.StepsLeft = b - 1
	a1 = Fn708(m, am, a0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if a1 == 0 {
		bJ = a0
		bK = am
		goto p
	}
	an = a1
	goto ag
K:
	m.StepsLeft = b - 1
	Fn18202(m, S, 1, 8737922)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	t = -1
	goto b
L:
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8705756)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	t = -1
	goto b
M:
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8705782)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	t = -1
	goto b
N:
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8862759)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	t = -1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	m.StepsLeft = b - 1
	cl = Fn4498(m, c+28, 0, 8484279, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn18201(m, 1, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4984(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	t = -1
	goto b
P:
	m.StepsLeft = b - 1
	cr = Fn21857(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	B = cr
	goto Q
R:
	o = U
	goto S
i:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	cF = Fn21250(m, ba, cE, bb, x, S, c+244, c+28, c+243)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == -1 {
		goto s
	}
	if ap|aq == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	bg = Fn21154(m, ap, aq, S, 4)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if bg == 0 {
		goto s
	}
	r = bg
aq:
	av = 0
	bh = base.B2i32(ao != av) & base.B2i32(ar != av)
	if bh == av {
		goto w
	}
	bi = n - 28
	m.StepsLeft = b - 1
	Fn18189(m, c+236, c+232, ao, ar, bi)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj <= 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn18201(m, bj, 8940214)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	s = r
	goto e
T:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cD != 67 {
		goto r
	}
	goto i
ao:
	bf = 0
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+243)))
	if cH&1 == bf {
		r = bf
		goto aq
	}
	goto ap
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+236))
	p = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bl = 0
	cL = m.G0
	h = cL - 288
	m.G0 = h
	g = n - 28
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl < cM {
		C = bl
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, _consts[101]))
	if bm != 0 {
		goto ar
	}
as:
	if V != -2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bk
	f = h + 20
	ay = base.B2i32(p == -1)
	cX = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	W = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if W == 0 {
		goto au
	}
	bq = -1
	br = base.B2i32(p == bq)
	if br&base.B2i32(ay == 0)|base.B2i32(p < bq) != 0 {
		goto x
	}
	if br|base.B2i32(ay == 0) != 0 {
		goto av
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(W+p<<1))))
	if cZ != 0 {
		goto x
	}
	v = p
	X = 8
y:
	if v <= 1023 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	bs = X | -32
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v + base.B2i32(ay != 0)
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c3
	m.StepsLeft = b - 1
	Y = Fn17078(m, 776)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if o == 0 {
		goto ay
	}
	if Y == 0 {
		goto az
	}
	aA = 0
	m.StepsLeft = b - 1
	bB = Fn17527(m, h+84, o, aA, aA, aA)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dM = Fn20957(m, Y, f, bB, g)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dO = Fn17523(m, bB)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ac = dM
l:
	m.StepsLeft = b - 1
	dQ = Fn17192(m, f)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	w = ac
A:
	if w == 0 {
		goto aA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < dS {
		goto aB
	}
	bC = w
aC:
	C = bC
k:
	m.G0 = h + 288
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	if bh != 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bE {
		goto aE
	}
aF:
	D = *(*int32)(unsafe.Add(a, uint32(T)))
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+244))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+243)))
	if d0 == 1 {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	m.StepsLeft = b - 1
	m.T0[d4].(func(*base.Module, int32, int32))(m, D, bG)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
aH:
	if r != 0 {
		goto aI
	}
aJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(n-20))) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(n-16))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(n-12))) = eb
	m.StepsLeft = b - 1
	ec = Fn5041(m, o)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n-8))) = ec
	s = r
	goto e
ar:
	bn = 0
	m.StepsLeft = b - 1
	bo = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, V, aw, o, bn, bn, bk, p, g)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bo != 0 {
		C = bo
		goto k
	}
	goto as
at:
	if o == 0 {
		goto aK
	}
	ax = 0
	m.StepsLeft = b - 1
	bp = Fn17527(m, h+84, o, ax, ax, ax)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cT = Fn21027(m, aw, V, bp)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn17523(m, bp)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	w = cT
	goto A
aK:
	m.StepsLeft = b - 1
	cO = Fn17521(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cQ = Fn21027(m, aw, V, cO)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	w = cQ
	goto A
au:
	cY = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cY)
	goto z
av:
	if p != -1 {
		v = p
		X = 8
		goto y
	}
	m.StepsLeft = b - 1
	c1 = Fn17119(m, W)
	a = m.M
	b = m.StepsLeft
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	v = c1
	X = c2
	goto y
x:
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(c0)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto z
aw:
	bs = X&31 | v<<5
	goto ax
ay:
	if Y == 0 {
		goto aL
	}
	c5 = m.G0
	Z = c5 - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	d = Fn18456(m, Y)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 55467236
	*(*int32)(unsafe.Add(a, uint32(d))) = 55465928
	m.StepsLeft = b - 1
	c6 = Fn17186(m, d+336, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+468)) = uint16(bt)
	bu = 23198628
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = bu
	*(*uint16)(unsafe.Add(a, uint32(d)+404)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = bu
	m.StepsLeft = b - 1
	c8 = Fn17521(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn17528(m, d+528, c8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+772)) = 0
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(d)+760)) = bL
	*(*int64)(unsafe.Add(a, uint32(d)+732)) = bL
	m.StepsLeft = b - 1
	Fn17175(m, d+400)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17175(m, d+464)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bv
	ab = Z + 12
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+108))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, bv, 1, ab)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bw = 1
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+108))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, bw, bw, ab)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+108))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 2, 1, ab)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+108))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 3, 1, ab)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if dt <= 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	dy = Fn20875(m, aa, g)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+732)) = dy
	m.StepsLeft = b - 1
	Fn20954(m, d, aa, g)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if az != 0 {
		goto aO
	}
aP:
	m.G0 = Z + 16
	ac = d
	goto l
aL:
	ac = 0
	goto l
aM:
	m.StepsLeft = b - 1
	du = Fn20511(m, aa)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dw = Fn20771(m, du, aa, g)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = dw
	goto aN
aO:
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+204))
	m.StepsLeft = b - 1
	bx = m.T0[dC].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+768)) = uint8(bx)
	if bx != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(d)+744)) = 4503599627370496
	bA = -1
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+756)) = bA
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+320))
	dE = *(*int32)(unsafe.Add(a, uint32(by)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+208))
	m.StepsLeft = b - 1
	eu = m.T0[dF].(func(*base.Module, int32) float64)(m, by)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+744)) = eu
	bz = *(*int32)(unsafe.Add(a, uint32(d)+320))
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+212))
	m.StepsLeft = b - 1
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bA = dJ
	goto aR
az:
	ac = 0
	goto l
aA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	C = 0
	goto k
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bC = 0
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn18201(m, bE, 8779049)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	s = r
	goto e
aD:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+236))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn21249(m, C, 1, dW, dX)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD <= 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn18201(m, bD, 8573110)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	s = r
	goto e
aG:
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)+68))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32, int32))(m, D, bG)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+243)) = uint8(d3)
	goto aH
aI:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+92))
	m.StepsLeft = b - 1
	m.T0[d7].(func(*base.Module, int32, int32))(m, D, r)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aJ
U:
	m.StepsLeft = b - 1
	Fn4984(m, U)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4984(m, bH)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto X
Y:
	bI = -1
	goto Z
}
func Fn22258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aX = Fn5032(m, U+17)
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
	cI = Fn24553(m, cH)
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
	cL = Fn21896(m, bn, bn, i, 1)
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
	br = Fn5032(m, bq+17)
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
	cX = Fn24553(m, cW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cY = Fn21896(m, bD, bD, i, cX+5)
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
	cB = Fn21896(m, bg, bg, i, be+1)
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
	cm = Fn21896(m, a5, a5, i, (e-d)>>2+1)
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
	cg = Fn21896(m, a4, a4, i, W+(e-d)>>2)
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
	cx = Fn21896(m, bf, bf, i, be+W)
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
	cJ = Fn21896(m, bm, bm, i, W+(e-d)>>2)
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
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[102]))))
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
	Fn22260(m, c+8, o, l3)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn21896(m, o, o, i, 2)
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
	Fn4984(m, dk)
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
	Fn22260(m, bW, aJ, l3)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	dt = Fn21896(m, aJ, aJ, i, k+3)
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
