package p17

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p11"
	"unsafe"
)

func Fn106(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, c, bb, ap, bc, U, n, V, o, W, bd, aq, G, X, be, bf int32
	var H, Y, bg, bh, I, ar, Z, e, as, at, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, aa, au, av, bu, g, J, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, p, bF, bG, aw, bH, bI, k, ax, bJ, ay int32
	var bK, w, bL, d, az, l, x, aA, ab, ac, bM, aB, bN, aC, bO, bP int32
	var bQ, K, aD, bR, aE, bS, q, aF, y, bT, L, ad, bU, bV, N, ae int32
	var bW, bX, aG, af, aH, bY, bZ, b0, f, b1, aI, b2, b3, b4, b5, b6 int32
	var z, b7, b8, ag, b9, aJ, ca, A, cb, cc, cd, ah, ce, cf, cg, h int32
	var ch, O, ci, P, cj, aK, Q, ck, ai, r, aL, aM, aN, aO, aj, aP int32
	var aQ, aR, ak, aS, aT, cl, B, s, C, cm, aU, cn, j, co, D, cp int32
	var cq, aV, cr, aW, cs, aX, ct, aY, al, cu, t, cv, cw, cx, i, cy int32
	var R, cz, S, cA, aZ, T, cB, am, u, a0, a1, a2, a3, an, a4, a5 int32
	var a6, ao, a7, a8, cC, E, v, F, cD, a9, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM int64
	_, _, _, _ = bp, bB, cf, cw
	ba = m.G0
	c = ba - 32
	m.G0 = c
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bb != 0 {
		goto c
	}
	ap = l0 + 128
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if bc == 0 {
		goto x
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if bK != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	l = az + w*12
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x == d {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if w != aA {
		goto y
	}
	K = x
z:
	if 4294967293 < uint32(K-1) {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if aD == 255 {
		goto p
	}
	bR = aD - 1
	*(*uint8)(unsafe.Add(a, uint32(K)+10)) = uint8(bR)
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aE != 255 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aF) < uint32(q) {
		goto C
	}
	y = aF
D:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bT&4 != 0 {
		goto E
	}
	N = q
	ae = q*24 + 8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == y {
		af = y
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+ae))))
	if bX != 0 {
		aG = N
		goto q
	}
	N = N + 1
	ae = ae + 24
	goto F
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cH != 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	if cI != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn109(m, l0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto w
G:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 6
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if cv == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = t
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cF&64 == 0 {
		goto G
	}
	goto r
s:
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cu + 1
	goto d
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ce == 0 {
		goto I
	}
	j = ah
J:
	co = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	D = Fn777(m, co, U, j, 1, ap)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j == cq {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV&64 != 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = cr - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto e
	}
	if aV&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
e:
	if D == 11295328 {
		goto b
	}
	if D == ap {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aX
	if aY&65280 == 0 {
		goto d
	}
	al = aX
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	V = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if uint32(o) < uint32(V) {
		goto L
	}
	W = o
M:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = bd & 4
	if aq != 0 {
		goto N
	}
	H = o
	Y = o*24 + 8
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == W {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+Y))))
	if bh != 0 {
		I = H
		goto t
	}
	H = H + 1
	Y = Y + 24
	goto O
o:
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if as != 0 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = U + bt
	au = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if au == 12 {
		goto Q
	}
	g = aa
	J = au
R:
	if J == 0 {
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bv == 0 {
		goto S
	}
	if J == 10 {
		k = g
		goto f
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bx&128 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	p = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 111669149697
	cK = *(*int64)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	bH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bH&33554431 == aw {
		k = g
		goto f
	}
	m.StepsLeft = b - 1
	Fn3172(m, p+24, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	k = g
f:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ax
	if ay&65280 == 0 {
		goto d
	}
	al = ax
	goto s
L:
	W = V
	goto M
n:
	Z = 0
	goto o
t:
	if uint32(V) <= uint32(I) {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != 0 {
		goto U
	}
	Z = ar + I*24
	goto o
N:
	G = o
	X = o<<4 | 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == W {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+X))))
	if bf != 0 {
		I = G
		goto t
	}
	G = G + 1
	X = X + 16
	goto V
U:
	Z = ar + I<<4
	goto o
P:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto W
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bk != 1 {
		goto m
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	if bl&16 != 0 {
		goto m
	}
X:
	bm = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bp = Fn4664(m, bo, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8429765, c+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
W:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bi&2 != 0 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bj != 0 {
		goto X
	}
	goto m
a:
	m.StepsLeft = b
	return
Q:
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	g = av
	J = bu
	goto R
S:
	if J != 10 {
		k = g
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	k = bw + 8
	goto f
T:
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bB = Fn4664(m, bA, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8429653, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bY) <= uint32(aH) {
		goto Z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = b0 + aH*24
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b1 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aI != 0 {
		goto aa
	}
ab:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b5 != 1 {
		goto u
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b6 == 10 {
		goto u
	}
	m.StepsLeft = b - 1
	z = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 111669149697
	cM = *(*int64)(unsafe.Add(a, uint32(f)))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = z
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ag
	if aJ&65280 != 0 {
		goto ac
	}
ad:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != 0 {
		goto ae
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cd
	goto b
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	goto Y
y:
	ab = aA
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == ab {
		m.StepsLeft = b - 1
		Fn4431(m, w)
		a = m.M
		b = m.StepsLeft
		bQ = *(*int32)(unsafe.Add(a, uint32(l)))
		K = bQ
		goto z
	}
	ac = az + ab*12
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if d != bM {
		bP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
		ab = bP
		goto af
	}
	if 4294967293 < uint32(x-1) {
		goto v
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if aB == 255 {
		goto v
	}
	bN = aB - 1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(bN)
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aC != 255 {
		goto ag
	}
ah:
	cL = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cL
	m.StepsLeft = b - 1
	Fn4431(m, w)
	a = m.M
	b = m.StepsLeft
	goto k
ag:
	bO = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bO)
	goto ah
A:
	bS = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bS)
	goto B
C:
	y = q
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = af
	goto k
q:
	af = aG
	goto l
E:
	L = q
	ad = q<<4 | 8
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == y {
		af = y
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+ad))))
	if bV != 0 {
		aG = L
		goto q
	}
	L = L + 1
	ad = ad + 16
	goto ai
Z:
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(bZ)
	goto b
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	b3 = Fn4295(m, b2, aI, 1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto b
	}
	goto ab
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca + 1
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = A
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cb&64 != 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	goto b
I:
	m.StepsLeft = b - 1
	cf = Fn4664(m, ah, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h&3 == 0 {
		r = h
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ch == 0 {
		goto aj
	}
	O = h + 1
	if O&3 == 0 {
		r = O
		goto g
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ci == 0 {
		B = O
		goto h
	}
	P = h + 2
	if P&3 == 0 {
		r = P
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cj == 0 {
		B = P
		goto h
	}
	aK = 3
	Q = h + aK
	if Q&aK == 0 {
		r = Q
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ck == 0 {
		B = Q
		goto h
	}
	ai = h + 4
	if ai&3 != 0 {
		B = ai
		goto h
	}
	r = ai
g:
	aL = r - 5
	aM = r - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 4
	aO = aL + aN
	aj = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = aj
		goto ak
	}
	aR = aO
	ak = aj
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	aT = aR + aS
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cl != 0 {
		aR = aT
		ak = ak + aS
		goto al
	}
	B = aT
h:
	s = B - h
am:
	m.StepsLeft = b - 1
	C = Fn4873(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	aU = C + 16
	if s != 0 {
		goto an
	}
ao:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aU))) = uint8(cn)
	j = C
	goto J
aj:
	s = 0
	goto am
an:
	base.MemoryCopy(m, aU, h, s)
	goto ao
K:
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
H:
	m.StepsLeft = b - 1
	cw = Fn4664(m, t, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i&3 == 0 {
		u = i
		goto i
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cy == 0 {
		goto ap
	}
	R = i + 1
	if R&3 == 0 {
		u = R
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cz == 0 {
		E = R
		goto j
	}
	S = i + 2
	if S&3 == 0 {
		u = S
		goto i
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cA == 0 {
		E = S
		goto j
	}
	aZ = 3
	T = i + aZ
	if T&aZ == 0 {
		u = T
		goto i
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cB == 0 {
		E = T
		goto j
	}
	am = i + 4
	if am&3 != 0 {
		E = am
		goto j
	}
	u = am
i:
	a0 = u - 5
	a1 = u - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 4
	a3 = a0 + a2
	an = a1 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	a5 = -2139062144
	if (16843008-a4|a4)&a5 == a5 {
		a0 = a3
		a1 = an
		goto aq
	}
	a6 = a3
	ao = an
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	a8 = a6 + a7
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cC != 0 {
		a6 = a8
		ao = ao + a7
		goto ar
	}
	E = a8
j:
	v = E - i
as:
	m.StepsLeft = b - 1
	F = Fn4873(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	a9 = F + 16
	if v != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(v+a9))) = uint8(cE)
	goto b
ap:
	v = 0
	goto as
at:
	base.MemoryCopy(m, a9, i, v)
	goto au
}
func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aZ, c, a0, d, a1, R, a2, S, a3, A, a4, a5, T, U, a6 int32
	var a7, V, W, X, Y, a8, a9, Z, aa, ba, ab, bb, ac, bc, B, bd int32
	var ad, ae, C, be, af, ag, ah, ai, bf, aj, bg, ak, bh, q, bi, al int32
	var am, an, bj, bk, ao, ap, aq, ar, bl, bm, D, bn, as, at, bo, r int32
	var e, k, au, l, bp, g, bq, br, bs, bt, av, bu, bv, bw, aw, h int32
	var bx, by, bz, bA, ax, bB, ay, bC, az, aA, s, bD, bE, E, aB, bF int32
	var bG, F, G, bH, aC, H, aD, t, u, bI, aE, bJ, bK, aF, I, aG int32
	var J, aH, K, aI, bL, bM, bN, bO, bP, bQ, aJ, bR, aK, aL, bS, bT int32
	var v, i, aM, bU, bV, L, N, bW, aN, O, aO, w, x, bX, aP, bY int32
	var bZ, aQ, P, aR, Q, aS, y, b0, b1, b2, b3, b4, j, z, n, aT int32
	var b5, aU, o, aV, b6, aW, b7, b8, p, aX, b9, aY, ca, cb int32
	_, _ = bF, bU
	f = 0
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if a1 == 4 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if Z == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if 0 <= ba {
		goto g
	}
	ab = 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb != ab {
		goto x
	}
	B = l0 + 48
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bd == 6 {
		goto y
	}
	ae = 1
	m.StepsLeft = b - 1
	C = Fn678(m, B, ae)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C != 0 {
		r = C
		goto e
	}
	af = 9
	ag = B
	ah = ae
	ai = 4
z:
	m.StepsLeft = b - 1
	Fn661(m, af, ah, 0, ai, ag)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	au = c + 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = m.G0
	g = bp - 32
	m.G0 = g
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 2 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if br&16 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bs = Fn703(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		j = -1
		goto c
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if av == 0 {
		goto l
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 2 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+av)))
	aw = bw + 12
A:
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	if h != 0 {
		goto B
	}
C:
	if l2 != 0 {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bL == 4 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	m.StepsLeft = b - 1
	Fn4375(m, 8529405, g+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = -1
c:
	m.G0 = g + 32
	if j != -1 {
		goto F
	}
	if k == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aX&64 != 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto b
	}
	if aX&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
e:
	e = r
	k = 0
	goto h
w:
	R = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != R {
		goto H
	}
	A = l0 + 48
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 == 4 {
		goto I
	}
	T = 1
	U = 0
	m.StepsLeft = b - 1
	a6 = Fn685(m, A, c+8, T)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		e = U
		k = U
		goto h
	}
	V = A
	W = 9
	X = T
J:
	Y = 0
	m.StepsLeft = b - 1
	Fn661(m, W, X, Y, Y, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
H:
	S = 1
	m.StepsLeft = b - 1
	Fn660(m, S, S)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		V = f
		W = R
		X = f
		goto J
	}
a:
	m.StepsLeft = b
	return
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	r = 0
	goto e
g:
	aj = 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bg != aj {
		goto K
	}
	q = l0 + 48
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bi - 4 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
	an = 1
	m.StepsLeft = b - 1
	bj = Fn692(m, q, c+12, c+8, an)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto N
	}
	ao = 9
	ap = q
	aq = an
	ar = 28
O:
	m.StepsLeft = b - 1
	Fn661(m, ao, aq, 0, ar, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
x:
	ac = 1
	m.StepsLeft = b - 1
	Fn660(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = ab
	ag = f
	ah = f
	ai = 0
	goto z
y:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	r = ad
	goto e
m:
	m.StepsLeft = b - 1
	at = Fn4564(m, as)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	e = at
	k = 1
	goto h
n:
	if D != 0 {
		r = D
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = bn
	goto m
N:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = bm
	goto n
K:
	ak = 1
	m.StepsLeft = b - 1
	Fn660(m, ak, ak)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ao = aj
	ap = f
	aq = f
	ar = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	as = am
	goto m
M:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	D = al
	goto n
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bQ&1 == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if aJ == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, uint32(bR+aJ)))
	if aK != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	bS = Fn700(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	v = bS
p:
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aM == 0 {
		goto S
	}
	L = aM
T:
	N = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(N+(bW|L)<<2)))
	if aN == -1 {
		goto q
	}
	O = aN + N
	aO = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aO == i {
		Q = O
		goto r
	}
	w = O
	x = aO
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bX != L) != 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aP != bY {
		goto s
	}
	m.StepsLeft = b - 1
	bZ = Fn6380(m, x+16, i+16, aP)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		Q = w
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aQ == -1 {
		goto q
	}
	P = aQ + N
	aR = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aR != i {
		w = P
		x = aR
		goto U
	}
	Q = P
r:
	aS = Q
V:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if b0 == 11 {
		goto W
	}
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	j = 0
	goto c
l:
	aw = d + 312
	goto A
B:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bx == 4 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		goto Z
	}
	F = aB
aa:
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(G+(bH|F)<<2)))
	if aC == -1 {
		goto t
	}
	H = aC + G
	aD = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aD == e {
		J = H
		goto u
	}
	t = H
	u = aD
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(bI != F) != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aE != bJ {
		goto v
	}
	m.StepsLeft = b - 1
	bK = Fn6380(m, u+16, e+16, aE)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		J = t
		goto u
	}
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aF == -1 {
		goto t
	}
	I = aF + G
	aG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aG != e {
		t = I
		u = aG
		goto ab
	}
	J = I
u:
	aH = J
ac:
	K = aH
ad:
	if K != 0 {
		goto P
	}
	goto C
Y:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if by&4 != 0 {
		goto ae
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = ay + (bC|l)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == -1 {
		goto i
	}
	s = aA + ay
	bD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == bD {
		goto ag
	}
ah:
	az = s + 12
	goto af
ai:
	K = E
	goto ad
j:
	goto ai
i:
	E = 0
	goto j
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bz) <= uint32(l) {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = bA + l<<4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bB != 0 {
		E = ax
		goto j
	}
	goto i
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bE == 0 {
		E = s
		goto j
	}
	goto ah
Z:
	m.StepsLeft = b - 1
	bF = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bG
	goto aa
t:
	aH = 0
	goto ac
D:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = aI
	j = aI
	goto c
E:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	m.StepsLeft = b - 1
	Fn4375(m, 8529360, g)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = -1
	goto c
o:
	v = d + 132
	goto p
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 0 {
		v = aL
		goto p
	}
	goto R
S:
	m.StepsLeft = b - 1
	bU = Fn4386(m, i)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = bV
	goto T
q:
	aS = 0
	goto V
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	m.StepsLeft = b - 1
	b2 = Fn3103(m, y, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		j = -1
		goto c
	}
	goto X
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
aj:
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto d
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 0 {
		goto ak
	}
	if k == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aV&64 != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto f
	}
	if aV&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
ak:
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT&64 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto d
	}
	if aT&128 == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn6405(m, n)
	a = m.M
	b = m.StepsLeft
	goto d
al:
	m.StepsLeft = b - 1
	Fn6405(m, o)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	m.StepsLeft = b - 1
	Fn6405(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn308(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ae, i, af, c, ag, C, j, d, ah, f, ai, D, r, aj, E int32
	var F, ak, al, am, an, e, g, s, k, l, G, H, I, ao, ap, J int32
	var K, t, u, L, N, O, P, aq, ar, v, as, Q, R, S, n, T int32
	var U, at, au, w, av, o, x, V, W, X, aw, ax, h, Y, Z, y int32
	var p, z, ay, az, aA, A, B, aa, aB, aC, aD, ab, aE, aF, ac, ad int32
	var aG int32
	_, _, _ = ag, aj, ak
	q = l2
	ae = l3
	i = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = base.B2i32(l1 < i)
	if l1 < i {
		goto d
	}
	C = 2
e:
	if l1 < i {
		goto f
	}
	j = l1
g:
	m.StepsLeft = b - 1
	d = Fn304(m, l0, C, j, c+12, c+11, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 9999 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if am == 1 {
		goto i
	}
	e = l4
j:
	if 0 <= f {
		goto k
	}
	if 4294967292 < uint32(f) {
		goto l
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I - f
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J == 0 {
		goto n
	}
	K = 2
	t = e + K
	u = d + K
	L = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(L)
	N = 1
	O = t + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 0 {
		t = O
		u = u + N
		L = P
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = O
	Y = aq
p:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ae)
	if Y&1 != 0 {
		goto q
	}
	Z = 43
r:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(Z)
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 10 <= y {
		goto s
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aE)
	aF = y + 48
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aF)
a:
	ac = d - 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(1) << (uint(ad) % 32)
	m.StepsLeft = b - 1
	Fn293(m, ac)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG == d {
		goto t
	}
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return l4
d:
	C = i
	goto e
f:
	j = 17
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ai != 0 {
		goto v
	}
	D = 8593637
w:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = base.B2i32(r == 73)
	if r == 73 {
		goto x
	}
	E = 8593637
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if r == 73 {
		goto z
	}
	F = 8536348
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	m.StepsLeft = b - 1
	ak = Fn6362(m, l4, j+1, 8429042, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
v:
	D = 8566904
	goto w
x:
	E = D
	goto y
z:
	F = 8538843
	goto A
i:
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(an)
	e = l4 + 1
	goto j
n:
	ax = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	h = e + 3
	Y = int32(uint32(f) >> 31)
	goto p
B:
	if l == 0 {
		X = g
		goto c
	}
	if k == d {
		goto C
	}
	w = g
D:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(q)
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w + 1
	x = d + av
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		X = o
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	W = 1
	o = o + W
	x = x + W
	goto E
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	ar = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	v = e + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(as)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + R
	S = v + R
	if Q < -1 {
		v = S
		goto F
	}
	n = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + n
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if U != 0 {
		goto H
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	goto a
I:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f - 1
	goto m
k:
	if uint32(j) < uint32(f) {
		goto I
	}
	g = e
	s = f
	k = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == 0 {
		goto B
	}
	if l != 0 {
		goto K
	}
	G = 48
L:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	H = 1
	g = g + H
	s = s - H
	k = k + base.B2i32(l != 0)
	goto J
K:
	G = l
	goto L
H:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	n = n + 1
	goto G
c:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aw)
	goto a
C:
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	w = g + 1
	goto D
q:
	Z = 45
	goto r
s:
	p = h + 2
	z = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 10 <= uint32(z) {
		goto N
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = p
	B = aA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto a
	}
	aa = 10
	aB = base.I32_rem_s(B, aa)
	aC = aB + 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = base.I32_div_s(aD, aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	A = A - 1
	B = ab
	goto O
N:
	ay = base.I32_div_u_s(z, int32(10))
	p = p + 1
	z = ay
	goto M
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto u
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aM, c, aN, aO, F, aP, G, H, aQ, Y, I, J, K, Z, aa int32
	var ab, L, ac, N, g, ad, aR, aS, aT, aU, aV, aW, aX, ae, k, d int32
	var e, O, af, aY, aZ, a0, a1, a2, a3, a4, a5, ag, h, P, l, a6 int32
	var ah, ai, n, Q, R, aj, a7, ak, S, al, o, T, U, am, a8, an int32
	var p, q, a9, ba, bb, ao, bc, ap, bd, be, bf, bg, r, bh, bi, aq int32
	var bj, ar, bk, as, at, au, bl, av, s, bm, bn, bo, i, bp, aw, ax int32
	var bq, ay, V, br, bs, bt, bu, az, t, bv, aA, bw, aB, bx, by, bz int32
	var bA, bB, u, bC, bD, bE, bF, bG, bH, bI, bJ, W, v, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, w, bU, x, bV, bW, bX, bY, bZ, b0 int32
	var b1, y, b2, b3, aC, b4, aD, b5, z, b6, b7, aE, b8, b9, aF, aG int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aH, ck, cl, cm, cn, f int32
	var co, cp, aI, cq, cr, cs, ct, cu, A, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, B, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, aJ, cS, cT, C, cU, cV, cW, cX, cY, cZ, D, c0, c1, aK, c2 int32
	var c3, c4, c5, j, c6, c7, c8, c9, da, db, dc, dd, aL, de, X int32
	var df, dg int64
	_ = ba
	E = 0
	aM = m.G0
	c = aM - 32
	m.G0 = c
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aN != 1 {
		g = E
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aO != 0 {
		g = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(aP)+316))
	if F == G {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H != aQ {
		g = E
		goto c
	}
	Y = 16
	I = 0
	if H == I {
		N = I
		goto i
	}
	J = F + Y
	K = G + Y
	Z = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aa == ab {
		goto p
	}
	N = aa - ab
i:
	g = base.B2i32(N == 0)
c:
	m.StepsLeft = b - 1
	ad = Fn580(m, 128)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	ae = ad
r:
	k = l3
	d = 0
	e = ae
	O = l5 + 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 != d {
		goto t
	}
	if l4 != 0 {
		goto u
	}
	w = e
v:
	if l6 == 0 {
		f = w
		goto j
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bU&64 != 0 {
		goto w
	}
	if l10 == 0 {
		f = w
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(b1)+312))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if b2&64 == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	aC = Fn569(m, y)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(aD)
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(b5)+324))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if b6&64 == aD {
		goto z
	}
A:
	m.StepsLeft = b - 1
	aE = Fn569(m, z)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = 0
	*(*uint16)(unsafe.Add(a, uint32(aE)+2)) = uint16(b9)
	aF = 516
	aG = 128
	m.StepsLeft = b - 1
	ca = Fn580(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn573(m, aF, aC, ca)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn570(m, l7)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cg = Fn582(m, aG, cc, ce)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ci = Fn573(m, aF, aE, cg)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aH = ci
B:
	m.StepsLeft = b - 1
	ck = Fn572(m, 258, aH)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cm = Fn585(m, w, ck)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = cm
j:
	if g != 0 {
		goto C
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if cu&64 != 0 {
		goto D
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cD == 8 {
		goto E
	}
	if l8 != 0 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if c0&64 == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	aK = Fn569(m, D)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(c3)
	m.StepsLeft = b - 1
	c4 = Fn573(m, 516, aK, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	j = c4
d:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l9)+5)))
	if c6&576 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	c9 = Fn572(m, 278, j)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	db = Fn585(m, l11, c9)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	X = db
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return X
n:
	g = 1
	goto c
p:
	L = 1
	ac = Z - L
	if ac != 0 {
		J = J + L
		K = K + L
		Z = ac
		goto o
	}
	N = I
	goto i
a:
	m.StepsLeft = b
	return 0
q:
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+316))
	m.StepsLeft = b - 1
	aU = Fn569(m, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn585(m, ad, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = aW
	goto r
b:
	m.StepsLeft = b - 1
	Fn592(m, e)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn592(m, aL)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	X = aL
	goto k
t:
	af = k + 8
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aY == 0 {
		goto J
	}
	aq = 0
	if base.B2i32(int32(1)<<(uint(d)%32)&l12 == aq)|base.B2i32(31 < uint32(d)) == aq {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bC&64 == 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	bE = Fn569(m, u)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn572(m, 256, bE)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn585(m, e, bG)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	W = bI
l:
	k = k + 16
	d = d + 1
	e = W
	O = O + 4
	goto s
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(d) < uint32(aZ) {
		goto N
	}
	m.StepsLeft = b - 1
	a2 = Fn554(m, c+16, l1, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if a4 == 11 {
		goto O
	}
	m.StepsLeft = b - 1
	bf = Fn568(m, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	r = bf
g:
	m.StepsLeft = b - 1
	bh = Fn585(m, e, r)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	W = bh
	goto l
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn670(m, a0, l1, d+1, 8506394)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = a5 + 8
	h = ag
	P = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if l != 3 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h = a6
	P = P + 24
	goto P
R:
	m.StepsLeft = b - 1
	q = Fn566(m, p+P)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn591(m, ag, q)
	a = m.M
	b = m.StepsLeft
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bb == 0 {
		r = q
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bc - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		r = q
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4546(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = q
	goto g
e:
	goto R
S:
	p = 12
	goto e
T:
	p = 24
	goto e
U:
	if l&128 != 0 {
		goto V
	}
	S = 8
	al = int32(uint32(l) >> (uint(S) % 32))
	o = al<<2 + S
	T = al
	U = h + S
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		p = o
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if am != 0 {
		goto X
	}
	an = o
Y:
	o = an
	T = T - 1
	U = U + 4
	goto W
Q:
	switch l + -64 {
	case 0, 1:
		goto T
	case 2:
		goto S
	default:
	}
	goto U
V:
	ah = 12
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = ai<<2 + ah
	Q = ai
	R = h + ah
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		p = n
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if aj != 0 {
		goto aa
	}
	ak = n
ab:
	n = ak
	Q = Q - 1
	R = R + 4
	goto Z
aa:
	m.StepsLeft = b - 1
	a7 = Fn590(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = a7 + n
	goto ab
X:
	m.StepsLeft = b - 1
	a8 = Fn590(m, am)
	a = m.M
	b = m.StepsLeft
	an = a8 + o
	goto Y
K:
	df = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = df
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bj
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ar) <= uint32(d) {
		goto ac
	}
	as = d
ad:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if at == 0 {
		goto f
	}
	au = at + as*20
	bl = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bl&33554431 == 0 {
		goto f
	}
	av = au + 4
	s = c + 16
	m.StepsLeft = b - 1
	bm = Fn3141(m, av, s)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dg
	m.StepsLeft = b - 1
	i = Fn4658(m, c+8, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aw == 10 {
		goto ae
	}
	ay = s
	V = aw
af:
	switch V {
	case 0:
		az = 8463158
		goto m
	default:
	case 2:
		goto ag
	case 3:
		goto ah
	case 8:
		goto ai
	}
	m.StepsLeft = b - 1
	bu = Fn656(m, V)
	a = m.M
	b = m.StepsLeft
	t = bu
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 16
	m.StepsLeft = b - 1
	Fn672(m, l1, d+1, 8456682, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aA&64 != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = bw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto b
	}
	if aA&128 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	by = Fn568(m, c+16)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bA = Fn585(m, e, by)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	W = bA
	goto l
ac:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bk&64 == 0 {
		goto f
	}
	as = ar
	goto ad
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	ay = ax + 8
	V = bq
	goto af
m:
	t = az
	goto h
ah:
	az = 8477279
	goto m
ag:
	t = 8481381
	goto h
ai:
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	t = bt + 16
	goto h
aj:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto b
L:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bD + 1
	goto M
u:
	v = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bK&64 == 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	bM = Fn569(m, v)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn572(m, 256, bM)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bQ = Fn572(m, 258, bO)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bS = Fn585(m, e, bQ)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	w = bS
	goto v
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bL + 1
	goto al
w:
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bV&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	bX = Fn569(m, x)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bZ = Fn572(m, 256, bX)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aH = bZ
	goto B
am:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	goto an
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b3 + 1
	goto y
z:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b7 + 1
	goto A
C:
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+320))
	m.StepsLeft = b - 1
	aI = Fn569(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(aI)+2)) = uint16(cr)
	m.StepsLeft = b - 1
	cs = Fn573(m, 516, aI, f)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	j = cs
	goto d
D:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cv&64 == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	cx = Fn569(m, A)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cz = Fn572(m, 256, cx)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn573(m, 516, cz, f)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	j = cB
	goto d
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cw + 1
	goto ap
E:
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+88))
	m.StepsLeft = b - 1
	cG = Fn569(m, cF)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cI = Fn572(m, 256, cG)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cK&64 == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	cM = Fn569(m, B)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cO = Fn576(m, 768, cI, cM, f)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	j = cO
	goto d
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
	goto ar
F:
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+84))
	m.StepsLeft = b - 1
	aJ = Fn569(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(cT)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if cU&64 == 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	cW = Fn569(m, C)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cY = Fn576(m, 770, aJ, cW, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	j = cY
	goto d
as:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cV + 1
	goto at
G:
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c1 + 1
	goto H
I:
	m.StepsLeft = b - 1
	c7 = Fn585(m, l11, j)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	X = c7
	goto k
}
func Fn1094(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aD, g, F, G, aE, s, aF, aG, H, I, aH, l, t, u, aI int32
	var aJ, J, K, L, aK, N, aL, aM, O, P, Q, R, S, T, U, aN int32
	var aO, V, aP, aQ, n, aR, W, aS, X, aT, aU, e, c, aV, aW, aX int32
	var aY, aZ, j, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, a9, ba, Y int32
	var bb, v, Z, aa, w, ab, ac, bc, ad, ae, bd, be, bf, bg, bh, k int32
	var x, o, af, p, y, h, ag, ah, ai, z, aj, ak, A, bi, bj, al int32
	var bk, bl, am, B, bm, bn, bo, bp, bq, an, ao, br, bs, ap, bt, aq int32
	var bu, bv, bw, bx, by, bz, d, ar, bA, bB, as, bC, bD int32
	var bE, bF, at, bG, f, C, au, bH, bI, q, bJ, bK, bL, av, aw, ax int64
	var bM, ay, az, bN, bO, bP, bQ, bR, bS, bT, bU, D, bV, bW, bX, aA int64
	var bY, bZ, E, b0, b1, aB, b2, b3, b4, b5, aC, b6 int64
	_ = bd
	r = 0
	aD = m.G0
	g = aD - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto l
	}
	s = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF == 6 {
		goto m
	}
	H = 1
	m.StepsLeft = b - 1
	I = Fn678(m, s, H)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if I != 0 {
		l = I
		goto d
	}
	O = H
	P = s
	Q = 4
n:
	R = 9
	S = O
	T = P
	U = Q
o:
	m.StepsLeft = b - 1
	Fn661(m, R, S, 0, U, T)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	aU = m.G0
	e = aU - 32
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn955(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	m.StepsLeft = b - 1
	Fn937(m, c, base.I64_extend_i32_s(X))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aZ - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	bg = Fn931(m, bG, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	k = bg
f:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	x = e + 24
	o = e + 16
	af = 0
	if f&3 != 0 {
		p = af
		goto g
	}
	bH = base.I64_rem_s(f, int64(100))
	if bH != 0 {
		p = 1
		goto g
	}
	bI = base.I64_rem_s(f, int64(400))
	p = base.B2i32(bI == 0)
g:
	q = f - 1
	if q&3 != 0 {
		y = af
		goto h
	}
	bJ = base.I64_rem_s(q, int64(100))
	if bJ != 0 {
		y = 1
		goto h
	}
	bK = base.I64_rem_s(q, int64(400))
	y = base.B2i32(bK == 0)
h:
	m.StepsLeft = b - 1
	bL = Fn943(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	av = 1
	m.StepsLeft = b - 1
	aw = Fn940(m, f, av, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn940(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto r
	}
	h = base.I32_wrap_i64(aw)
s:
	ag = 1
	if p != 0 {
		goto t
	}
	ah = ag
u:
	if C <= 2 {
		goto v
	}
	ai = ah
w:
	z = base.I32_wrap_i64(bL) + ai
	if base.B2i32(h < 5)|base.B2i32(8-h < z) == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = f
i:
	bM = *(*int64)(unsafe.Add(a, uint32(o)))
	if f == bM {
		goto y
	}
z:
	switch aT - 66 {
	case 0:
		goto A
	default:
		ar = 0
	case 5, 6:
		goto B
	case 7:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 19:
		goto F
	case 21:
		goto G
	case 23:
		goto H
	case 24:
		goto I
	case 34, 40:
		goto J
	case 37, 38:
		goto K
	case 39:
		goto L
	case 43, 44:
		goto M
	case 45:
		goto N
	case 49:
		goto O
	case 50:
		goto P
	case 53:
		goto Q
	case 55:
		goto R
	case 56:
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn964(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	m.G0 = e + 32
	if ar == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	goto c
j:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = aS
	goto e
V:
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	m.StepsLeft = b - 1
	aR = Fn6225(m, n)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto W
	}
	bF = *(*int64)(unsafe.Add(a, uint32(n)))
	at = bF
X:
	m.G0 = n + 16
	W = base.I32_wrap_i64(at)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	X = W
	goto e
k:
	V = 0
	m.StepsLeft = b - 1
	Fn6150(m, V, 2, 8443465, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aO == 1 {
		goto j
	}
	goto k
l:
	G = 1
	m.StepsLeft = b - 1
	Fn660(m, G, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		R = G
		S = r
		T = r
		U = 0
		goto o
	}
b:
	m.StepsLeft = b
	return
d:
	t = 1
	if F != t {
		goto Z
	}
	L = t
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aK != 1 {
		goto k
	}
	if L != 0 {
		goto V
	}
	goto j
m:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	l = aG
	goto d
ab:
	N = 2
	m.StepsLeft = b - 1
	aL = Fn685(m, u, g+12, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto Y
	}
	O = N
	P = u
	Q = 1
	goto n
Z:
	u = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aI - 1 {
	case 0:
		J = t
		K = 0
	default:
		goto ab
	case 3:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	L = J
	goto aa
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	J = 0
	K = aJ
	goto ad
W:
	m.StepsLeft = b - 1
	bE = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	at = bE
	goto X
p:
	m.StepsLeft = b - 1
	i = Fn963(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 + a9*3600
	ba = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ba
	m.StepsLeft = b - 1
	Y = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v < 0 {
		goto ae
	}
	Z = 43
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 3600
	w = base.I32_div_s(v, aa)
	ab = 31
	ac = w >> (uint(ab) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w ^ ac - ac
	bc = base.I32_div_s(base.I32_extend16_s(v-w*aa), int32(60))
	ad = base.I32_extend16_s(bc)
	ae = ad >> (uint(ab) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad ^ ae - ae
	m.StepsLeft = b - 1
	bd = Fn864(m, Y, 9, 8515961, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	k = i
	goto f
q:
	m.StepsLeft = b - 1
	j = Fn963(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + a2*3600
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	a5 = Fn4881(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	k = j
	goto f
ae:
	Z = 45
	goto af
r:
	h = 7
	goto s
t:
	ah = 2
	goto u
v:
	ai = ag
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(o))) = q
	aj = 0
	if base.B2i32(y&base.B2i32(h == 6) == aj)&base.B2i32(h != 5) != aj {
		*(*int64)(unsafe.Add(a, uint32(x))) = 52
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 53
	goto i
y:
	if p != 0 {
		goto ag
	}
	ak = 365
ah:
	if ax == 0 {
		goto ai
	}
	A = base.I32_wrap_i64(ax)
aj:
	if ak-z < 4-A {
		goto ak
	}
	bi = base.I32_div_s(h+z-A+6, int32(7))
	az = base.I64_extend_i32_s(bi) - base.I64_extend_i32_u(base.B2i32(4 < h))
al:
	*(*int64)(unsafe.Add(a, uint32(x))) = az
	goto z
ag:
	ak = 367
	goto ah
ai:
	A = 7
	goto aj
ak:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = f + ay
	az = ay
	goto al
a:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	ar = 1
	goto T
am:
	d = 0
	goto a
F:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+176))
	d = bz
	goto a
I:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	d = by
	goto a
C:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = bx
	goto a
O:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = bw
	goto a
L:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = bv
	goto a
B:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = bu
	goto a
K:
	ap = 12
	aC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bt = base.I32_rem_s(base.I32_wrap_i64(aC), ap)
	b6 = base.I64_rem_s(aC, int64(12))
	if b6 == 0 {
		goto an
	}
	aq = bt
ao:
	d = aq
	goto a
A:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+176))
	an = base.I32_rem_s(bq, int32(86400))
	if an < -3600 {
		goto ap
	}
	ao = 36000
aq:
	br = base.I32_div_s(ao+an*10, int32(864))
	bs = base.I32_rem_s(base.I32_extend16_s(br), int32(1000))
	d = bs
	goto a
N:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = bp
	goto a
H:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	d = bo
	goto a
R:
	b4 = *(*int64)(unsafe.Add(a, uint32(c)))
	b5 = base.I64_rem_s(b4, int64(100))
	d = base.I32_wrap_i64(b5)
	goto a
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&3 != 0 {
		goto am
	}
	bm = base.I32_rem_s(B, int32(100))
	if bm != 0 {
		d = 1
		goto a
	}
	bn = base.I32_rem_s(B, int32(400))
	d = base.B2i32(bn == 0)
	goto a
P:
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if E&3 == 0 {
		goto ar
	}
as:
	am = 9024336
at:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(am+base.I32_wrap_i64(b0)<<2))))
	d = base.I32_wrap_i64(b3)
	goto a
M:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = bl
	goto a
G:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = bk
	goto a
S:
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&3 == 0 {
		goto au
	}
av:
	al = 9024208
aw:
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(al+base.I32_wrap_i64(bV)<<2))))
	d = base.I32_wrap_i64(bW + bZ - 1)
	goto a
Q:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bU = Fn941(m, bR, bS, bT, 0)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bU)
	goto a
E:
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	bO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bQ = Fn941(m, bN, bO, bP, 1)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bQ)
	goto a
J:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = bj
	goto a
au:
	bX = base.I64_rem_s(D, int64(400))
	aA = 0
	bY = base.I64_rem_s(D, int64(100))
	if base.B2i32(bX == aA)|base.B2i32(bY != aA) != 0 {
		al = 9024144
		goto aw
	}
	goto av
ar:
	b1 = base.I64_rem_s(E, int64(400))
	aB = 0
	b2 = base.I64_rem_s(E, int64(100))
	if base.B2i32(b1 == aB)|base.B2i32(b2 != aB) != 0 {
		am = 9024272
		goto at
	}
	goto as
ap:
	ao = 900000
	goto aq
an:
	aq = ap
	goto ao
U:
	as = 0
	m.StepsLeft = b - 1
	Fn6150(m, as, 2, 8459318, as)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, e, q, g, aJ, z, aK, aL, V, aM, aN, h, A, aO, aP int32
	var W, aQ, aR, B, X, aS, Y, aT, Z, C, D, aU, aa, aV, r, E int32
	var aW, ab, aX, v, F, aY, ac, aZ, i, j, k, w, x, ad, ae, af int32
	var ag, ah, a0, ai, aj, ak, a1, a2, a3, a4, a5, al, a6, f, a7, a8 int32
	var s, a9, ba, bb, am, an, ao, bc, G, ap, bd, be, bf, bg, bh, aq int32
	var ar, as, at, bi, bj, H, I, J, K, bk int32
	var c, L, bl, au, av, N, bm, aw, t, O, bn, ax, y, P, bo, ay float64
	var l, n, o, az, aA, aB, bp, Q, aC, aD, aE, bq, R, br, bs, S float64
	var aF, bt, u, aG, p float64
	var aH, aI, bu, bv, T, bw, bx int64
	U = 0
	c = float64(0)
	d = m.G0
	e = d + -64
	m.G0 = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-7) <= 4294967289 {
		goto o
	}
	z = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 4 {
		goto p
	}
	V = 1
	m.StepsLeft = b - 1
	aM = Fn685(m, z, d+-44, V)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		ad = z
		ae = V
		goto f
	}
q:
	h = 1
	if g == h {
		goto g
	}
	A = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO == 4 {
		goto r
	}
	W = 2
	m.StepsLeft = b - 1
	aQ = Fn685(m, A, d+-48, W)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		ad = A
		ae = W
		goto f
	}
s:
	if uint32(g) < 3 {
		goto g
	}
	B = l0 + 80
	X = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aS - X {
	case 0:
		Z = X
		av = c
		goto h
	default:
	case 4:
		goto t
	}
	Y = 3
	m.StepsLeft = b - 1
	L = Fn688(m, B, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if base.F64_eq(L, L) != 0 {
		au = L
		goto i
	}
	w = B
	x = Y
d:
	H = 21
	I = w
	J = x
	K = 9
j:
	m.StepsLeft = b - 1
	Fn661(m, K, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn660(m, 1, 6)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		H = 0
		I = U
		J = U
		K = q
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if ai != 0 {
		goto u
	}
	R = aD
v:
	if aj == 0 {
		S = aC
		goto l
	}
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn319(m, 8468221, 19)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = bs
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 3 <= uint32(a4) {
		goto x
	}
	aH = 9223372036854775807
	aI = 9218868437227405311
	if base.B2i32(uint64(base.I64_reinterpret_f64(Q)&aH) <= uint64(aI))&base.B2i32(uint64(base.I64_reinterpret_f64(R)&aH) <= uint64(aI)) == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	al = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn955(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = al
	if ak != 0 {
		goto z
	}
	aF = aE
A:
	bw = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	m.StepsLeft = b - 1
	Fn937(m, f, bw)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn1042(m, f, R, Q, base.F64_sub(float64(90), S), 1, d+-8, d+-16, d+-24, d+-32, d+-40)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn956(m, f)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bf != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	as = d + -8
E:
	bt = *(*float64)(unsafe.Add(a, uint32(as)))
	u = base.F64_add(aF, bt)
	if base.F64_gt(u, float64(24))|base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	p = u
G:
	if base.F64_le(p, float64(24))&base.F64_ge(p, float64(0)) == 0 {
		goto H
	}
	switch aq - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto b
	}
m:
	m.StepsLeft = b - 1
	bp = Fn319(m, 8491832, 21)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = af
	aj = ag
	ak = ah
	Q = bp
	aC = az
	aD = aA
	aE = aB
	goto k
g:
	af = q
	ag = 1
	ah = h
	az = c
	aA = c
	aB = c
	goto m
f:
	H = 0
	I = ad
	J = ae
	K = 9
	goto j
p:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	goto q
r:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	goto s
h:
	if g == 3 {
		goto K
	}
	C = l0 + 96
	D = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aU - D {
	case 0:
		r = q
		t = c
		goto L
	default:
	case 4:
		goto M
	}
	aa = 4
	m.StepsLeft = b - 1
	N = Fn688(m, C, aa)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_ne(N, N) != 0 {
		w = C
		x = aa
		goto d
	}
	aw = N
N:
	r = 0
	t = aw
L:
	if uint32(g) < 5 {
		i = r
		j = D
		k = h
		l = c
		n = t
		o = c
		goto c
	}
	E = l0 + 112
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aW - 1 {
	case 0:
		v = D
		y = c
		goto O
	default:
	case 4:
		goto P
	}
	ab = 5
	m.StepsLeft = b - 1
	O = Fn688(m, E, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if base.F64_ne(O, O) != 0 {
		w = E
		x = ab
		goto d
	}
	ax = O
Q:
	v = 0
	y = ax
O:
	if g != 6 {
		i = r
		j = v
		k = h
		l = y
		n = t
		o = c
		goto c
	}
	F = l0 + 128
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aY - 1 {
	case 0:
		i = r
		j = v
		k = h
		l = y
		n = t
		o = c
		goto c
	default:
	case 4:
		goto R
	}
	ac = 6
	m.StepsLeft = b - 1
	P = Fn688(m, F, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if base.F64_ne(P, P) != 0 {
		w = F
		x = ac
		goto d
	}
	ay = P
S:
	i = r
	j = v
	k = 0
	l = y
	n = t
	o = ay
c:
	if Z == 0 {
		ai = i
		aj = j
		ak = k
		Q = av
		aC = l
		aD = n
		aE = o
		goto k
	}
	af = i
	ag = j
	ah = k
	az = l
	aA = n
	aB = o
	goto m
i:
	Z = 0
	av = au
	goto h
t:
	bl = *(*float64)(unsafe.Add(a, uint32(B)))
	au = bl
	goto i
K:
	i = q
	j = 1
	k = h
	l = c
	n = c
	o = c
	goto c
M:
	bm = *(*float64)(unsafe.Add(a, uint32(C)))
	aw = bm
	goto N
P:
	bn = *(*float64)(unsafe.Add(a, uint32(E)))
	ax = bn
	goto Q
R:
	bo = *(*float64)(unsafe.Add(a, uint32(F)))
	ay = bo
	goto S
u:
	m.StepsLeft = b - 1
	bq = Fn319(m, 8491854, 22)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = bq
	goto v
w:
	m.StepsLeft = b - 1
	br = Fn319(m, 8468202, 18)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	S = br
	goto l
x:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8540369, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch a9 - 1 {
	case 0, 1:
		goto T
	case 2:
		goto U
	default:
		T = 0
	}
n:
	m.G0 = s + 16
	aF = base.F64_div(base.F64_convert_i64_s(T), float64(3600))
	goto A
U:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	bu = *(*int64)(unsafe.Add(a, uint32(f)+176))
	an = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ao = s + 12
	bc = m.G0
	G = bc - 16
	m.G0 = G
	if an == am {
		goto e
	}
	m.StepsLeft = b - 1
	ap = Fn930(m, an, bu, G+8)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto e
	}
	if ao != 0 {
		goto V
	}
e:
	m.G0 = G + 16
	bv = int64(*(*int32)(unsafe.Add(a, uint32(s)+12)))
	T = bv
	goto n
T:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+68))
	T = base.I64_extend_i32_s(ba + bb*3600)
	goto n
V:
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if l2 != 0 {
		goto W
	}
	ar = d + -24
X:
	bx = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bx)
	goto b
W:
	ar = d + -32
	goto X
D:
	as = d + -16
	goto E
F:
	aG = float64(24)
	p = base.F64_sub(u, base.F64_mul(base.F64_floor(base.F64_div(u, aG)), aG))
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = p
	goto b
I:
	at = base.I32_trunc_sat_f64_s(p)
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(p, base.F64_convert_i32_s(at)), float64(60)))
	m.StepsLeft = b - 1
	bi = Fn4348(m, 0, 8516068, e)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	goto b
}
func Fn1218(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, c, aC, C, aD, n, aE, aF, D, aG, aH, o, aI, E, aJ int32
	var p, aK, F, aL, G, H, I, J, K, L, N, O, P, aM, aN, aO int32
	var Q, aP, e, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, f int32
	var R, S, T, a1, U, V, W, a2, l, X, Y, Z, a3, a4, a5, a6 int32
	var a7, a8, a9, g, aa, ab, ac, ba, ad, ae, af, bb, bc, bd, be, bf int32
	var bg, bh, h, ag, ah, ai, bi, aj, ak, al, bj, bk, bl, bm, bn, bo int32
	var bp, i, am, an, ao, bq, ap, aq, ar, br, bs, bt int32
	var bu, q, j, bv, r, k float64
	var bw, s, bx, as, t, by, at, u, bz, au, v, bA, av, w, bB, aw int64
	var x, bC, ax, y, bD, ay, z, bE, az, A, bF, aA int64
	B = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC != 3 {
		goto i
	}
	n = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 4 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	aG = Fn685(m, n, c+44, D)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto c
	}
	I = n
	J = D
	K = 0
k:
	L = K
	N = I
	O = J
	P = 9
l:
	m.StepsLeft = b - 1
	Fn661(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto m
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		goto n
	}
	m.StepsLeft = b - 1
	Q = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn955(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Q
	bw = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	m.StepsLeft = b - 1
	Fn937(m, e, bw)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn955(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	aV = Fn1042(m, e, k, j, float64(-0.5833333333333334), 1, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	switch aV + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = s
	f = c + 12
	if uint64(s-2147483648) <= 18446744069414584319 {
		goto q
	}
	if f != 0 {
		goto r
	}
	as = s
s:
	S = base.I32_wrap_i64(as)
t:
	T = S
u:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8481392, 7, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = t
	if uint64(t-2147483648) <= 18446744069414584319 {
		goto v
	}
	if f != 0 {
		goto w
	}
	at = t
x:
	V = base.I32_wrap_i64(at)
y:
	W = V
z:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8408139, 6, W)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = u
	l = c + 12
	if uint64(u-2147483648) <= 18446744069414584319 {
		goto A
	}
	if l != 0 {
		goto B
	}
	au = u
C:
	Y = base.I32_wrap_i64(au)
D:
	Z = Y
E:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8406970, 7, Z)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn1042(m, e, k, j, float64(-6), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + 1 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = v
	g = c + 12
	if uint64(v-2147483648) <= 18446744069414584319 {
		goto H
	}
	if g != 0 {
		goto I
	}
	av = v
J:
	ab = base.I32_wrap_i64(av)
K:
	ac = ab
L:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8454997, 20, ac)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	if uint64(w-2147483648) <= 18446744069414584319 {
		goto M
	}
	if g != 0 {
		goto N
	}
	aw = w
O:
	ae = base.I32_wrap_i64(aw)
P:
	af = ae
Q:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8499098, 18, af)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	bc = Fn1042(m, e, k, j, float64(-12), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	switch bc + 1 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = x
	h = c + 12
	if uint64(x-2147483648) <= 18446744069414584319 {
		goto T
	}
	if h != 0 {
		goto U
	}
	ax = x
V:
	ah = base.I32_wrap_i64(ax)
W:
	ai = ah
X:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8455018, 23, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = y
	if uint64(y-2147483648) <= 18446744069414584319 {
		goto Y
	}
	if h != 0 {
		goto Z
	}
	ay = y
aa:
	ak = base.I32_wrap_i64(ay)
ab:
	al = ak
ac:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8499117, 21, al)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	bk = Fn1042(m, e, k, j, float64(-18), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch bk + 1 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = z
	i = c + 12
	if uint64(z-2147483648) <= 18446744069414584319 {
		goto af
	}
	if i != 0 {
		goto ag
	}
	az = z
ah:
	an = base.I32_wrap_i64(az)
ai:
	ao = an
aj:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8455042, 27, ao)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = A
	if uint64(A-2147483648) <= 18446744069414584319 {
		goto ak
	}
	if i != 0 {
		goto al
	}
	aA = A
am:
	aq = base.I32_wrap_i64(aA)
an:
	ar = aq
ao:
	m.StepsLeft = b - 1
	Fn710(m, l1, 8499139, 25, ar)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn956(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn956(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
i:
	C = 3
	m.StepsLeft = b - 1
	Fn660(m, C, C)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		L = 0
		N = B
		O = B
		P = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
c:
	o = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 5 {
		goto ap
	}
	E = 2
	m.StepsLeft = b - 1
	q = Fn688(m, o, E)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if base.F64_ne(q, q) != 0 {
		G = o
		H = E
		goto aq
	}
	j = q
ar:
	p = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aK == 5 {
		goto as
	}
	F = 3
	m.StepsLeft = b - 1
	r = Fn688(m, p, F)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if base.F64_eq(r, r) != 0 {
		k = r
		goto d
	}
	G = p
	H = F
aq:
	I = G
	J = H
	K = 20
	goto k
j:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aF
	goto c
ap:
	bu = *(*float64)(unsafe.Add(a, uint32(o)))
	j = bu
	goto ar
as:
	bv = *(*float64)(unsafe.Add(a, uint32(p)))
	k = bv
	goto d
m:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8479922, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8479922, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8481392, 7, 1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8408139, 6, 1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8481392, 7, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8408139, 6, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
q:
	R = 0
	if f == R {
		S = R
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	T = 0
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bx = *(*int64)(unsafe.Add(a, uint32(d)+176))
	as = bx
	goto s
v:
	U = 0
	if f == U {
		V = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	W = 0
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	by = *(*int64)(unsafe.Add(a, uint32(d)+176))
	at = by
	goto x
A:
	X = 0
	if l == X {
		Y = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	Z = 0
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bz = *(*int64)(unsafe.Add(a, uint32(d)+176))
	au = bz
	goto C
G:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8454997, 20, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8499098, 18, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
F:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8454997, 20, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8499098, 18, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto f
H:
	aa = 0
	if g == aa {
		ab = aa
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	ac = 0
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(d)+176))
	av = bA
	goto J
M:
	ad = 0
	if g == ad {
		ae = ad
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	af = 0
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bB = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aw = bB
	goto O
S:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8455018, 23, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8499117, 21, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto g
R:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8455018, 23, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8499117, 21, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto g
T:
	ag = 0
	if h == ag {
		ah = ag
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	ai = 0
	goto X
U:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bC = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ax = bC
	goto V
Y:
	aj = 0
	if h == aj {
		ak = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	al = 0
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ay = bD
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8455042, 27, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8499139, 25, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto h
ad:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8455042, 27, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8499139, 25, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto h
af:
	am = 0
	if i == am {
		an = am
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ao = 0
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bE = *(*int64)(unsafe.Add(a, uint32(d)+176))
	az = bE
	goto ah
ak:
	ap = 0
	if i == ap {
		aq = ap
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ar = 0
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bF = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aA = bF
	goto am
}
func Fn1282(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, aw, J, K, w, x, ax, ay, L, N, O, P int32
	var l, y, az, n, aA, aB, aC, aD, Q, z, aE, R, S, T, o, aF int32
	var aG, U, aH, c, aI, aJ, aK, aL, p, aM, e, V, i, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, W, A, aX, q, aY, B, aZ, a0, C int32
	var f, a1, j, a2, a3, X, a4, a5, a6, a7, g, a8, Y, a9, ba, bb int32
	var bc, Z, aa, bd, be, d, bf, r, bg, s, bh, ab, t, bi, D, h int32
	var ac, ad, ae, af, E, ag, ah, ai, F, aj, ak, bj, k, al, bk, am int32
	var bl, bm, an, bn, bo, bp, bq, br, bs, bt, bu, u, G, H, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, v, bG, I, bH, ao, bI, bJ int32
	var bK, bL int32
	var bM, bN, ap, aq, bO, bP, bQ int64
	_, _, _, _ = aT, aU, aV, bK
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if ar != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if at != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	if base.B2i32(aw != 0) == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J != 0 {
		goto u
	}
	K = 11295648
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	if w == 0 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto x
	}
y:
	K = w + 32
	goto v
f:
	m.StepsLeft = b
	return
b:
	U = 0
	aH = m.G0
	c = aH - 320
	m.G0 = c
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if aI != 0 {
		I = U
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if aJ&1 != 0 {
		I = U
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if aK == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	if aL == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	p = Fn1327(m, 0, c+312)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = p
	V = e + 14
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	if 4294967282 <= uint32(e) {
		goto z
	}
	if V == -1 {
		goto A
	}
	m.StepsLeft = b - 1
	i = Fn4873(m, e+15)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(i)+6)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bN
	if e != 0 {
		goto B
	}
C:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i+14))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	m.StepsLeft = b - 1
	Fn1334(m, 1, c+48)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
D:
	aR = 0
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(aR)
l:
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	if aS == 0 {
		goto c
	}
	aT = 11203644
	ap = *(*int64)(unsafe.Add(a, _consts[17]))
	aq = 0
	*(*int64)(unsafe.Add(a, _consts[17])) = aq
	aU = 11203652
	bO = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, _consts[18])) = aq
	aV = 11203660
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	W = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = W
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ap
	A = base.I32_wrap_i64(ap)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	if aX&4 == W {
		goto E
	}
	m.StepsLeft = b - 1
	q = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.MemoryCopy(m, q, A, int32(156))
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if aZ&64 != 0 {
		C = q
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	C = q
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j = 0
	m.StepsLeft = b - 1
	Fn3107(m, C, f, a1, j, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	X = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn697(m, c+48)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if g == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y == 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ba&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	bc = 1
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(bc)
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if Z == 0 {
		goto o
	}
	aa = -1
	m.StepsLeft = b - 1
	bd = m.T0[Z].(func(*base.Module, int32) int32)(m, 11203368)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	switch bd - 1 {
	case 0:
		goto H
	case 1:
		goto o
	case 2:
		goto I
	default:
		v = aa
	}
h:
	m.StepsLeft = b - 1
	Fn1331(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	I = v
k:
	m.G0 = c + 320
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if base.B2i32(I != -1)&(bJ^1) != 0 {
		goto f
	}
	bK = 11203004
	bL = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bL | 2
	goto f
j:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aF&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[22])) = T
	goto j
t:
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[8])) = au
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	T = av
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[8])) = N
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	if O == -1 {
		goto J
	}
	R = O
K:
	S = R
L:
	T = S
	goto p
u:
	L = J
M:
	N = L
	goto q
N:
	ay = *(*int32)(unsafe.Add(a, uint32(x)+104))
	L = ay
	goto M
w:
	N = 0
	goto q
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ax != 1 {
		goto N
	}
	goto y
J:
	P = 11295648
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if l == 0 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if y != 0 {
		goto Q
	}
R:
	P = l + 32
	goto O
S:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB == 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aC != 149 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aD != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	if Q != 0 {
		z = Q
		goto r
	}
i:
	z = n
r:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+20))
	R = aE
	goto K
P:
	S = 0
	goto L
Q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if az != 1 {
		goto S
	}
	goto R
T:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+68))
	z = aA
	goto r
A:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967295
	m.StepsLeft = b - 1
	Fn4367(m, ao, 8567614, c+16)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 60129542145
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8567614, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
B:
	base.MemoryCopy(m, i+14, p, e)
	goto C
E:
	C = A
	goto n
F:
	m.StepsLeft = b - 1
	Fn4270(m, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto g
G:
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
I:
	bF = 0
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(bF)
	v = aa
	goto h
o:
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	if d != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bk
	am = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = am
	m.StepsLeft = b - 1
	bl = Fn862(m, am, 255, 8523581, c+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	an = bl
V:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = an
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32, int32))(m, c+312, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[30]))
	br = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	Fn74(m, 11203368, bq, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bt != 0 {
		goto W
	}
s:
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	bD = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[bD].(func(*base.Module, int32, int32))(m, 0, bC)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = 0
	goto h
H:
	v = 0
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = d
	if d&3 == 0 {
		h = d
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bf == 0 {
		goto X
	}
	r = d + 1
	if r&3 == 0 {
		h = r
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bg == 0 {
		k = r
		goto e
	}
	s = d + 2
	if s&3 == 0 {
		h = s
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bh == 0 {
		k = s
		goto e
	}
	ab = 3
	t = d + ab
	if t&ab == 0 {
		h = t
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi == 0 {
		k = t
		goto e
	}
	D = d + 4
	if D&3 != 0 {
		k = D
		goto e
	}
	h = D
d:
	ac = h - 5
	ad = h - 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	E = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = E
		goto Y
	}
	ai = af
	F = E
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bj != 0 {
		ai = ak
		F = F + aj
		goto Z
	}
	k = ak
e:
	al = k - d
aa:
	an = al
	goto V
X:
	al = 0
	goto aa
W:
	bu = m.G0
	u = bu - 16
	m.G0 = u
	G = c + 48
	m.StepsLeft = b - 1
	H = Fn1327(m, 14, u+12)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bw
	bP = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(H))) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(H)+6)) = bQ
	m.G0 = u + 16
	bx = *(*int32)(unsafe.Add(a, _consts[29]))
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32, int32))(m, G, bx)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4827(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, c, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, H, q int32
	var r, s, I, t, J, u, v, K, ar, as, at, au, w, L, N, av int32
	var aw, ax, O, ay, az, aA, aB, aC, aD, aE, g, h, aF, P, Q, aG int32
	var R, j, S, aH, k, aI, aJ, x, aK, aL, y, z, A, aM, aN, T int32
	var aO, aP, aQ, aR, U, V, aS, B, aT, aU, aV, l, W, X, aW, C int32
	var Y, Z, aX, aY, e, aZ, a0, aa, ab, a1, a2, a3, a4, ac, a5, a6 int32
	var a7, a8, D, ad, a9, ba, E, bb, bc, bd, be, f, n, bf, bg, bh int32
	var bi, bj, bk, F, bl, bm, ae, bn, bo, bp, bq, br, af, ag, i int32
	var o int64
	_ = ap
	G = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ah&32 != 0 {
		i = G
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ai = Fn1285(m, p)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		i = G
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	if am == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an | 32768
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao == 0 {
		goto g
	}
	ap = 11203004
	aq = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aq | 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(r-s) <= uint32(q) {
		goto n
	}
	w = q
	L = H
	N = s
o:
	if w != 0 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = aw + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(O) <= uint32(ay-1) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	if az == 0 {
		goto h
	}
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	i = 2
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aB&16 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aD&1 != 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D&1 == 0 {
		E = D
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad == 0 {
		E = D
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = ba
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E & -2
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l0+32, l1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be | 4096
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm | 8192
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ae == 0 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bn&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, ae)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = br | 1
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = af
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	i = ag
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto x
	}
	t = 16384
y:
	J = s - r + q
	if J != 0 {
		goto z
	}
	u = 16384
A:
	if uint32(u) < uint32(t) {
		goto B
	}
	v = u
C:
	m.StepsLeft = b - 1
	K = Fn4877(m, H, 1, r, v)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = au
	L = K
	N = at
	goto o
x:
	t = (I + 4095) & -4096
	goto y
z:
	u = (J + 4095) & -4096
	goto A
B:
	v = t
	goto C
p:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, L+N, av, w)
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC | 1
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl | 16384
	ag = F
	goto w
k:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1288(m, l1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj
	F = 2
	goto e
u:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi | 4096
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	if bh != 0 {
		F = 1
		goto e
	}
	goto k
c:
	m.StepsLeft = b - 1
	Fn4547(m, d+-48)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if n != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	i = f
	goto b
l:
	f = 2
	n = e
	goto c
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	h = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	P = h + 16
	if g != 0 {
		goto E
	}
F:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+P))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aG
	R = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	if aH&R == Q {
		y = S
		goto m
	}
	m.StepsLeft = b - 1
	k = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, k, aJ, int32(156))
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aK&64 != 0 {
		y = k
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	y = k
m:
	z = 1
	A = 0
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = d + -32
	m.StepsLeft = b - 1
	Fn3107(m, y, aM, aN, d+-48, 2, T, A, z)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, d+-16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aR == 0 {
		f = A
		n = z
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U&32768 == 0 {
		e = z
		goto f
	}
	V = 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U&-40961 | V
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 16
	B = 0
	m.StepsLeft = b - 1
	Fn6150(m, B, V, 8504879, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[31]))
	if aU == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	l = aV
H:
	if l == 0 {
		e = B
		goto f
	}
	W = 0
	if W < l {
		goto I
	}
	X = W
J:
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	C = aW
	Y = X + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = Y - 1
	if Z == 0 {
		e = B
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if l0 != aX {
		C = C + 4
		Y = Z
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY & -8193
	e = 1
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aZ - 2 {
	case 0:
		f = A
		n = e
		goto c
	case 1:
		goto l
	default:
	case 4:
		goto L
	}
	m.StepsLeft = b - 1
	Fn4563(m, d+-48)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
L:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a1 = Fn4882(m, aa+16, ab)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = a4
	ac = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a5 | ac
	f = ac
	n = e
	goto c
E:
	base.MemoryCopy(m, P, aE, g)
	goto F
G:
	l = 0
	goto H
I:
	X = l
	goto J
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg | 4096
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	switch f - 1 {
	case 0:
		F = f
		goto e
	case 1:
		goto k
	default:
		goto v
	}
}
func Fn1542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, C, an, ao, ap, aq, l, D, S, ar, as, n, at, au, u, av int32
	var T, o, aw, ax, U, g, ay, az, aA, aB, aC, aD, c, e, h, E int32
	var i, aE, F, aF, aG, G, V, H, I, aH, J, aI, aJ, aK, v, w int32
	var x, W, X, f, aL, p, q, aM, aN, aO, Y, aP, aQ, Z, aa, ab int32
	var ac, ad, j, d, k, K, L, r, aR, y, aS, aT, ae, aU, aV, N int32
	var z, af, O, ag, ah, aW, A, P, ai, aj, aX, Q, aY, ak, s, B int32
	var t, aZ, a0, al, a1, am, a2, a3 int32
	R = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch C {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	o = C << 3
	if 32769 <= uint32(o) {
		goto l
	}
	U = R - (o+15)&-16
	m.G0 = U
	g = U
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if az&64 == 0 {
		goto n
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = g
	e = 0
	h = aC
	E = aD
	i = ay & 512
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto q
	}
	W = C - 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = Fn4886(m, W, X, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i | 22
	aa = W*X + e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ab = aa + f
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(Z)
	ac = 16
	ad = l0 + ac
	j = c
	d = ab + ac
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j - 8
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != 0 {
		goto s
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if 0 <= N {
		goto t
	}
	A = 0 - N
	P = d - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 10
	aj = base.I32_div_u_s(A, ai)
	aX = A - aj*ai | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	Q = P - 1
	if 9 < uint32(A) {
		A = aj
		P = Q
		goto u
	}
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aY)
	ak = Q
v:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	s = ak
b:
	if k != g {
		goto w
	}
	if 32769 <= uint32(o) {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	if am == 0 {
		goto z
	}
	if al&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
d:
	m.G0 = R
	m.StepsLeft = b
	return
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = ap
	D = aq
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if S != 6 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if at&64 != 0 {
		u = n
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
	u = n
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	av = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if av&64 != 0 {
		goto C
	}
	T = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = T
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	goto d
E:
	l = ao<<1&8 ^ 24 + l
	D = D - 1
	goto A
B:
	if S == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ar = Fn4570(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		u = ar
		goto h
	}
a:
	m.StepsLeft = b
	return
C:
	T = 6
	goto D
l:
	m.StepsLeft = b - 1
	aw = Fn4873(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = aw
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA + 1
	goto o
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch aE {
	case 0:
		v = c
		w = e
		x = i
		goto g
	default:
	case 4:
		goto F
	case 6:
		goto G
	}
	m.StepsLeft = b - 1
	J = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	v = c + 8
	w = e + aJ
	x = i & aK & 512
g:
	c = v
	e = w
	h = h + (aB<<1&8 ^ 24)
	E = E - 1
	i = x
	goto p
H:
	v = c + 8
	w = H
	x = i
	goto g
F:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	H = e + base.B2i32(G <= V)
	I = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto H
	}
	aH = base.I32_div_s(I, int32(10))
	H = H + 1
	I = aH
	goto I
G:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = c + 8
	w = e + aF
	x = i & aG & 512
	goto g
r:
	p = c - 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(p+8) {
		goto K
	}
	if uint32(o) < 32769 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
K:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aM == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aN&64 != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	p = p - 8
	goto J
s:
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = d - L
	if L != 0 {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if aR == 0 {
		s = r
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if aS&64 != 0 {
		s = r
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = aT - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae != 0 {
		s = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, y)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	s = r
	goto b
L:
	base.MemoryCopy(m, r, K+16, L)
	goto M
t:
	z = N
	af = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = af - 1
	ag = 10
	ah = base.I32_div_u_s(z, ag)
	aW = z - ah*ag | 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aW)
	if 9 < uint32(z) {
		z = ah
		af = O
		goto N
	}
	ak = O
	goto v
w:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s - B
	if B == 1 {
		goto O
	}
	if B == 0 {
		j = k
		d = t
		goto f
	}
	base.MemoryCopy(m, t, ad, B)
	j = k
	d = t
	goto f
O:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	j = k
	d = t
	goto f
x:
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4546(m, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, H, bB, bC, ax, bD, q, i, bE, cP, d, I, J, j, ay, eO int32
	var cQ, az, bF, aA, eP, cR, aB, bG, aC, eQ, bH, aD, bI, aE, eR, cS int32
	var cT, r, s, ah, cU, eS, aF, bJ, eT, cV, cW, cX, cY, bK, cZ, bL int32
	var K, L, aG, c0, eU, c1, c2, c3, c4, c5, eV, f, N, k, aH, eW int32
	var c6, aI, bM, aJ, eX, c7, aK, bN, aL, eY, bO, aM, bP, aN, eZ, c8 int32
	var c9, t, u, ai, da, e0, aO, bQ, e1, db, dc, dd, de, bR, df, bS int32
	var O, P, aP, dg, e2, dh, di, Q, e3, bT, bU, bV, dj, dk, dl, bW int32
	var dm, bX, e4, aj, aQ, aR, bY, e5, dn, do, v, ak, e6, e7, e8, e9 int32
	var dp, aS, dq, bZ, dr, aT, fa, fb, ds, b0, fc, dt, aU, fd, w, du int32
	var c, R, S, l, aV, fe, dv, aW, b1, aX, ff, dw, aY, b2, aZ, fg int32
	var b3, a0, b4, a1, fh, dx, dy, x, y, al, dz, fi, a2, b5, fj, dA int32
	var dB, dC, dD, b6, dE, b7, T, U, a3, dF, fk, dG, dH, dI, dJ, dK int32
	var fl, g, V, n, a4, fm, dL, a5, b8, a6, fn, dM, a7, b9, a8, fo int32
	var ca, a9, cb, ba, fp, dN, dO, z, A, am, dP, fq, bb, cc, fr, dQ int32
	var dR, dS, dT, cd, dU, ce, W, X, bc, dV, fs, dW, dX, Y, ft, cf int32
	var cg, ch, dY, dZ, d0, ci, d1, cj, fu, an, bd, be, ck, fv, d2, d3 int32
	var B, ao, fw, fx, fy, fz, d4, bf, cl, cm, d5, fA, cn, d6, fB, co int32
	var cp, cq, d7, d8, d9, cr, ea, cs, fC, ap, fD, eb, fE, fF, fG, fH int32
	var aq, e, Z, o, bg, fI, ec, bh, ct, bi, fJ, ed, bj, cu, bk, fK int32
	var cv, bl, cw, bm, fL, ee, ef, C, D, ar, eg, fM, bn, cx, fN, eh int32
	var ei, ej, ek, cy, el, cz, aa, ab, bo, em, fO, en, eo, ep, eq, er int32
	var fP, h, ac, p, bp, fQ, es, bq, cA, br, fR, et, bs, cB, bt, fS int32
	var cC, bu, cD, bv, fT, eu, ev, E, F, as, ew, fU, bw, cE, fV, ex int32
	var ey, ez, eA, cF, eB, cG, ad, ae, bx, eC, fW, eD, eE, af, fX, cH int32
	var cI, cJ, eF, eG, eH, cK, eI, cL, fY, at, by, bz, cM, fZ, eJ, eK int32
	var G, au, f0, f1, f2, f3, eL, bA, cN, av, aw, f4, eM, f5, cO, f6 int32
	var f7, f8, eN int32
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l2) < uint32(ag) {
		goto O
	}
	if uint32(ag) < uint32(l2) {
		goto g
	}
	co = 0
	if ag == co {
		cs = co
		goto x
	}
	cp = l0 + 16
	cq = l1
	d7 = ag
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if d8 == d9 {
		goto Q
	}
	cs = d8 - d9
x:
	if cs != 0 {
		goto g
	}
	fC = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fC + 1
	if 2 <= uint32(l4) {
		goto R
	}
	if l4 == 0 {
		goto S
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	fH = *(*int32)(unsafe.Add(b, uint32(fG<<2)+uint32(_consts[36])))
	eN = fH
T:
	m.StepsLeft = a
	return eN
y:
	m.StepsLeft = a
	return l0
g:
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f7&64 != 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = f8 + 1
	goto y
U:
	aq = 0
	e = q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bA = e
		goto r
	case 1:
		goto W
	default:
	}
	eq = i - e
	if uint32(eq) < uint32(l2) {
		goto h
	}
	er = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == er)&base.B2i32(1023 < uint32(eq)) == er {
		goto X
	}
	fY = m.G0
	at = fY - 1024
	m.G0 = at
	if uint32(i-e) <= uint32(l2-1) {
		goto s
	}
	by = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if by == 1024 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(by+at))) = l2 + 1
	by = by + 4
	goto Y
O:
	H = l2 - 2
	bB = 1
	bC = l1 + bB
	ax = l2 - bB
	bD = l1 + ax
	q = l0 + 16
	i = ag + q
	bE = i - l2
	cP = bE + bB
	if l2 == l4 {
		goto U
	}
	d = q
	I = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		aS = d
		goto t
	case 1:
		goto ab
	default:
	}
	c4 = i - d
	if uint32(c4) < uint32(l2) {
		goto i
	}
	c5 = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == c5)&base.B2i32(1023 < uint32(c4)) == c5 {
		goto ac
	}
	e4 = m.G0
	aj = e4 - 1024
	m.G0 = aj
	if uint32(i-d) <= uint32(l2-1) {
		goto u
	}
	aQ = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aQ == 1024 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(aQ+aj))) = l2 + 1
	aQ = aQ + 4
	goto ad
af:
	if I == 0 {
		goto g
	}
	bZ = l4 - l2
	if uint32(l2) < uint32(l4) {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ds = fb + bZ*I
	m.StepsLeft = a - 1
	b0 = Fn4873(m, ds&-8+24)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(b0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(b0))) = 94489280513
	dt = ds
	aU = b0
ah:
	*(*int32)(unsafe.Add(b, uint32(aU)+12)) = dt
	fd = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = q + fd
	du = w + (0 - l2)
	c = q
	R = aU + 16
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bf = c
		goto v
	case 1:
		goto aj
	default:
	}
	dJ = w - c
	if uint32(dJ) < uint32(l2) {
		goto k
	}
	dK = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == dK)&base.B2i32(1023 < uint32(dJ)) == dK {
		goto ak
	}
	fu = m.G0
	an = fu - 1024
	m.G0 = an
	if uint32(w-c) <= uint32(l2-1) {
		goto w
	}
	bd = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bd == 1024 {
		goto am
	}
	*(*int32)(unsafe.Add(b, uint32(bd+an))) = l2 + 1
	bd = bd + 4
	goto al
i:
	goto af
z:
	d = l2 + dq
	I = I + 1
	goto aa
t:
	if aS == 0 {
		goto i
	}
	dq = aS
	goto z
ab:
	J = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	j = i - d
	ay = 0
	if base.B2i32(d&3 == ay)|base.B2i32(j == ay) == ay {
		goto an
	}
	r = d
	s = j
	ah = base.B2i32(j != ay)
l:
	if ah == 0 {
		goto A
	}
	cU = J & 255
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(cU == eS)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	cZ = r
	bL = s
ap:
	if bL == 0 {
		goto A
	}
	K = cZ
	L = bL
a:
	aG = K
	c0 = L
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if J&255 == eU {
		goto ar
	}
	c1 = 1
	c2 = c0 - c1
	if c2 != 0 {
		aG = aG + c1
		c0 = c2
		goto aq
	}
A:
	c3 = 0
as:
	aS = c3
	goto t
an:
	eO = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if eO == J&255 {
		goto at
	}
	cQ = 1
	az = j - cQ
	bF = 0
	aA = d + cQ
	if base.B2i32(aA&3 == bF)|base.B2i32(az == bF) != 0 {
		r = aA
		s = az
		ah = base.B2i32(az != bF)
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if eP == J&255 {
		K = aA
		L = az
		goto a
	}
	cR = 2
	aB = j - cR
	bG = 0
	aC = d + cR
	if base.B2i32(aC&3 == bG)|base.B2i32(aB == bG) != 0 {
		r = aC
		s = aB
		ah = base.B2i32(aB != bG)
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if eQ == J&255 {
		K = aC
		L = aB
		goto a
	}
	bH = 3
	aD = j - bH
	bI = 0
	aE = d + bH
	if base.B2i32(aE&bH == bI)|base.B2i32(aD == bI) != 0 {
		r = aE
		s = aD
		ah = base.B2i32(aD != bI)
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if eR == J&255 {
		K = aE
		L = aD
		goto a
	}
	cS = 4
	cT = j - cS
	r = d + cS
	s = cT
	ah = base.B2i32(cT != 0)
	goto l
at:
	K = d
	L = j
	goto a
ao:
	aF = r
	bJ = s
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eT = *(*int32)(unsafe.Add(b, uint32(aF)))
	cV = eT ^ cU*16843009
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		K = aF
		L = bJ
		goto a
	}
	cX = 4
	cY = aF + cX
	bK = bJ - cX
	if 3 < uint32(bK) {
		aF = cY
		bJ = bK
		goto au
	}
	cZ = cY
	bL = bK
	goto ap
ar:
	c3 = aG
	goto as
ac:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	f = d
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(f) {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	k = cP - f
	aH = 0
	if base.B2i32(f&3 == aH)|base.B2i32(k == aH) == aH {
		goto aw
	}
	t = f
	u = k
	ai = base.B2i32(k != aH)
m:
	if ai == 0 {
		goto B
	}
	da = N & 255
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(da == e0)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	df = t
	bS = u
ay:
	if bS == 0 {
		goto B
	}
	O = df
	P = bS
b:
	aP = O
	dg = P
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if N&255 == e2 {
		goto aA
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aP = aP + dh
		dg = di
		goto az
	}
B:
	Q = 0
aB:
	if Q == 0 {
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(Q+ax))))
	if e3 == eV {
		goto aC
	}
aD:
	f = Q + 1
	goto av
aw:
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eW == N&255 {
		goto aE
	}
	c6 = 1
	aI = k - c6
	bM = 0
	aJ = f + c6
	if base.B2i32(aJ&3 == bM)|base.B2i32(aI == bM) != 0 {
		t = aJ
		u = aI
		ai = base.B2i32(aI != bM)
		goto m
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eX == N&255 {
		O = aJ
		P = aI
		goto b
	}
	c7 = 2
	aK = k - c7
	bN = 0
	aL = f + c7
	if base.B2i32(aL&3 == bN)|base.B2i32(aK == bN) != 0 {
		t = aL
		u = aK
		ai = base.B2i32(aK != bN)
		goto m
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if eY == N&255 {
		O = aL
		P = aK
		goto b
	}
	bO = 3
	aM = k - bO
	bP = 0
	aN = f + bO
	if base.B2i32(aN&bO == bP)|base.B2i32(aM == bP) != 0 {
		t = aN
		u = aM
		ai = base.B2i32(aM != bP)
		goto m
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if eZ == N&255 {
		O = aN
		P = aM
		goto b
	}
	c8 = 4
	c9 = k - c8
	t = f + c8
	u = c9
	ai = base.B2i32(c9 != 0)
	goto m
aE:
	O = f
	P = k
	goto b
ax:
	aO = t
	bQ = u
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(aO)))
	db = e1 ^ da*16843009
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		O = aO
		P = bQ
		goto b
	}
	dd = 4
	de = aO + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aO = de
		bQ = bR
		goto aF
	}
	df = de
	bS = bR
	goto ay
aA:
	Q = aP
	goto aB
aC:
	bT = 0
	if H == bT {
		bX = bT
		goto C
	}
	bU = bC
	bV = Q + 1
	dj = H
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(bU))))
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	if dk == dl {
		goto aH
	}
	bX = dk - dl
C:
	if bX == 0 {
		dq = Q
		goto z
	}
	goto aD
aH:
	bW = 1
	dm = dj - bW
	if dm != 0 {
		bU = bU + bW
		bV = bV + bW
		dj = dm
		goto aG
	}
	bX = bT
	goto C
aI:
	aS = dp
	goto t
D:
	m.G0 = aj + 1024
	goto aI
u:
	dp = 0
	goto D
ae:
	aR = l2
	bY = l1
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR != 0 {
		goto aK
	}
	do = i - l2
	v = d
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(do) < uint32(v) {
		goto u
	}
	ak = 0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ak {
		dp = v
		goto D
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ak))))
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(v+ak))))
	if e6 == e7 {
		ak = ak + 1
		goto aM
	}
	if v == do {
		goto u
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(v+l2))))
	e9 = *(*int32)(unsafe.Add(b, uint32(aj+e8<<2)))
	v = v + e9
	goto aL
aK:
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	*(*int32)(unsafe.Add(b, uint32(aj+e5<<2))) = aR
	dn = 1
	aR = aR - dn
	bY = bY + dn
	goto aJ
ag:
	dr = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aT = Fn4886(m, I, bZ, dr&-8+24)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto j
	}
	if aT == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(b, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aT))) = 94489280513
	dt = dr + bZ*I
	aU = aT
	goto ah
j:
	m.StepsLeft = a
	return 0
aN:
	m.StepsLeft = a
	return 0
aO:
	if uint32(c) < uint32(w) {
		goto aP
	}
	d6 = R
aQ:
	fB = 0
	*(*uint8)(unsafe.Add(b, uint32(d6))) = uint8(fB)
	m.StepsLeft = a
	return aU
k:
	goto aO
E:
	cm = cl - c
	if cm != 0 {
		goto aR
	}
aS:
	d5 = cm + R
	if l4 != 0 {
		goto aT
	}
aU:
	fA = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fA + 1
	c = l2 + cl
	R = d5 + l4
	goto ai
v:
	if bf == 0 {
		goto k
	}
	cl = bf
	goto E
aj:
	S = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	l = w - c
	aV = 0
	if base.B2i32(c&3 == aV)|base.B2i32(l == aV) == aV {
		goto aV
	}
	x = c
	y = l
	al = base.B2i32(l != aV)
n:
	if al == 0 {
		goto F
	}
	dz = S & 255
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if base.B2i32(dz == fi)|base.B2i32(uint32(y) < 4) == 0 {
		goto aW
	}
	dE = x
	b7 = y
aX:
	if b7 == 0 {
		goto F
	}
	T = dE
	U = b7
c:
	a3 = T
	dF = U
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if S&255 == fk {
		goto aZ
	}
	dG = 1
	dH = dF - dG
	if dH != 0 {
		a3 = a3 + dG
		dF = dH
		goto aY
	}
F:
	dI = 0
a0:
	bf = dI
	goto v
aV:
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if fe == S&255 {
		goto a1
	}
	dv = 1
	aW = l - dv
	b1 = 0
	aX = c + dv
	if base.B2i32(aX&3 == b1)|base.B2i32(aW == b1) != 0 {
		x = aX
		y = aW
		al = base.B2i32(aW != b1)
		goto n
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if ff == S&255 {
		T = aX
		U = aW
		goto c
	}
	dw = 2
	aY = l - dw
	b2 = 0
	aZ = c + dw
	if base.B2i32(aZ&3 == b2)|base.B2i32(aY == b2) != 0 {
		x = aZ
		y = aY
		al = base.B2i32(aY != b2)
		goto n
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if fg == S&255 {
		T = aZ
		U = aY
		goto c
	}
	b3 = 3
	a0 = l - b3
	b4 = 0
	a1 = c + b3
	if base.B2i32(a1&b3 == b4)|base.B2i32(a0 == b4) != 0 {
		x = a1
		y = a0
		al = base.B2i32(a0 != b4)
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if fh == S&255 {
		T = a1
		U = a0
		goto c
	}
	dx = 4
	dy = l - dx
	x = c + dx
	y = dy
	al = base.B2i32(dy != 0)
	goto n
a1:
	T = c
	U = l
	goto c
aW:
	a2 = x
	b5 = y
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fj = *(*int32)(unsafe.Add(b, uint32(a2)))
	dA = fj ^ dz*16843009
	dB = -2139062144
	if (16843008-dA|dA)&dB != dB {
		T = a2
		U = b5
		goto c
	}
	dC = 4
	dD = a2 + dC
	b6 = b5 - dC
	if 3 < uint32(b6) {
		a2 = dD
		b5 = b6
		goto a2
	}
	dE = dD
	b7 = b6
	goto aX
aZ:
	dI = a3
	goto a0
ak:
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	g = c
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(du) < uint32(g) {
		goto k
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	n = du + 1 - g
	a4 = 0
	if base.B2i32(g&3 == a4)|base.B2i32(n == a4) == a4 {
		goto a4
	}
	z = g
	A = n
	am = base.B2i32(n != a4)
o:
	if am == 0 {
		goto G
	}
	dP = V & 255
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if base.B2i32(dP == fq)|base.B2i32(uint32(A) < 4) == 0 {
		goto a5
	}
	dU = z
	ce = A
a6:
	if ce == 0 {
		goto G
	}
	W = dU
	X = ce
d:
	bc = W
	dV = X
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if V&255 == fs {
		goto a8
	}
	dW = 1
	dX = dV - dW
	if dX != 0 {
		bc = bc + dW
		dV = dX
		goto a7
	}
G:
	Y = 0
a9:
	if Y == 0 {
		goto k
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(Y+ax))))
	if ft == fl {
		goto ba
	}
bb:
	g = Y + 1
	goto a3
a4:
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if fm == V&255 {
		goto bc
	}
	dL = 1
	a5 = n - dL
	b8 = 0
	a6 = g + dL
	if base.B2i32(a6&3 == b8)|base.B2i32(a5 == b8) != 0 {
		z = a6
		A = a5
		am = base.B2i32(a5 != b8)
		goto o
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if fn == V&255 {
		W = a6
		X = a5
		goto d
	}
	dM = 2
	a7 = n - dM
	b9 = 0
	a8 = g + dM
	if base.B2i32(a8&3 == b9)|base.B2i32(a7 == b9) != 0 {
		z = a8
		A = a7
		am = base.B2i32(a7 != b9)
		goto o
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if fo == V&255 {
		W = a8
		X = a7
		goto d
	}
	ca = 3
	a9 = n - ca
	cb = 0
	ba = g + ca
	if base.B2i32(ba&ca == cb)|base.B2i32(a9 == cb) != 0 {
		z = ba
		A = a9
		am = base.B2i32(a9 != cb)
		goto o
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if fp == V&255 {
		W = ba
		X = a9
		goto d
	}
	dN = 4
	dO = n - dN
	z = g + dN
	A = dO
	am = base.B2i32(dO != 0)
	goto o
bc:
	W = g
	X = n
	goto d
a5:
	bb = z
	cc = A
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fr = *(*int32)(unsafe.Add(b, uint32(bb)))
	dQ = fr ^ dP*16843009
	dR = -2139062144
	if (16843008-dQ|dQ)&dR != dR {
		W = bb
		X = cc
		goto d
	}
	dS = 4
	dT = bb + dS
	cd = cc - dS
	if 3 < uint32(cd) {
		bb = dT
		cc = cd
		goto bd
	}
	dU = dT
	ce = cd
	goto a6
a8:
	Y = bc
	goto a9
ba:
	cf = 0
	if H == cf {
		cj = cf
		goto H
	}
	cg = bC
	ch = Y + 1
	dY = H
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if dZ == d0 {
		goto bf
	}
	cj = dZ - d0
H:
	if cj == 0 {
		cl = Y
		goto E
	}
	goto bb
bf:
	ci = 1
	d1 = dY - ci
	if d1 != 0 {
		cg = cg + ci
		ch = ch + ci
		dY = d1
		goto be
	}
	cj = cf
	goto H
bg:
	bf = d4
	goto v
I:
	m.G0 = an + 1024
	goto bg
w:
	d4 = 0
	goto I
am:
	be = l2
	ck = l1
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be != 0 {
		goto bi
	}
	d3 = w - l2
	B = c
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d3) < uint32(B) {
		goto w
	}
	ao = 0
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ao {
		d4 = B
		goto I
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ao))))
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(B+ao))))
	if fw == fx {
		ao = ao + 1
		goto bk
	}
	if B == d3 {
		goto w
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(B+l2))))
	fz = *(*int32)(unsafe.Add(b, uint32(an+fy<<2)))
	B = B + fz
	goto bj
bi:
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	*(*int32)(unsafe.Add(b, uint32(an+fv<<2))) = be
	d2 = 1
	be = be - d2
	ck = ck + d2
	goto bh
aR:
	base.MemoryCopy(m, R, c, cm)
	goto aS
aT:
	base.MemoryCopy(m, d5, l3, l4)
	goto aU
aP:
	cn = w - c
	if cn != 0 {
		goto bl
	}
bm:
	d6 = cn + R
	goto aQ
bl:
	base.MemoryCopy(m, R, c, cn)
	goto bm
Q:
	cr = 1
	ea = d7 - cr
	if ea != 0 {
		cp = cp + cr
		cq = cq + cr
		d7 = ea
		goto P
	}
	cs = co
	goto x
R:
	m.StepsLeft = a - 1
	ap = Fn4876(m, l4, 1, 24)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(ap)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ap))) = 94489280513
	eb = ap + 16
	if l4 != 0 {
		goto bn
	}
bo:
	fE = 0
	*(*uint8)(unsafe.Add(b, uint32(eb+l4))) = uint8(fE)
	m.StepsLeft = a
	return ap
bn:
	base.MemoryCopy(m, eb, l3, l4)
	goto bo
S:
	fF = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a
	return fF
bp:
	if aq != 0 {
		eN = aq
		goto T
	}
	goto g
h:
	goto bp
J:
	if aq == 0 {
		goto bq
	}
	cO = aq
br:
	if l2 != 0 {
		goto bs
	}
bt:
	f6 = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = f6 + 1
	aq = cO
	e = l2 + cN
	goto V
r:
	if bA == 0 {
		goto h
	}
	cN = bA
	goto J
W:
	Z = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	o = i - e
	bg = 0
	if base.B2i32(e&3 == bg)|base.B2i32(o == bg) == bg {
		goto bu
	}
	C = e
	D = o
	ar = base.B2i32(o != bg)
p:
	if ar == 0 {
		goto K
	}
	eg = Z & 255
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if base.B2i32(eg == fM)|base.B2i32(uint32(D) < 4) == 0 {
		goto bv
	}
	el = C
	cz = D
bw:
	if cz == 0 {
		goto K
	}
	aa = el
	ab = cz
e:
	bo = aa
	em = ab
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if Z&255 == fO {
		goto by
	}
	en = 1
	eo = em - en
	if eo != 0 {
		bo = bo + en
		em = eo
		goto bx
	}
K:
	ep = 0
bz:
	bA = ep
	goto r
bu:
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fI == Z&255 {
		goto bA
	}
	ec = 1
	bh = o - ec
	ct = 0
	bi = e + ec
	if base.B2i32(bi&3 == ct)|base.B2i32(bh == ct) != 0 {
		C = bi
		D = bh
		ar = base.B2i32(bh != ct)
		goto p
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if fJ == Z&255 {
		aa = bi
		ab = bh
		goto e
	}
	ed = 2
	bj = o - ed
	cu = 0
	bk = e + ed
	if base.B2i32(bk&3 == cu)|base.B2i32(bj == cu) != 0 {
		C = bk
		D = bj
		ar = base.B2i32(bj != cu)
		goto p
	}
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if fK == Z&255 {
		aa = bk
		ab = bj
		goto e
	}
	cv = 3
	bl = o - cv
	cw = 0
	bm = e + cv
	if base.B2i32(bm&cv == cw)|base.B2i32(bl == cw) != 0 {
		C = bm
		D = bl
		ar = base.B2i32(bl != cw)
		goto p
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if fL == Z&255 {
		aa = bm
		ab = bl
		goto e
	}
	ee = 4
	ef = o - ee
	C = e + ee
	D = ef
	ar = base.B2i32(ef != 0)
	goto p
bA:
	aa = e
	ab = o
	goto e
bv:
	bn = C
	cx = D
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = *(*int32)(unsafe.Add(b, uint32(bn)))
	eh = fN ^ eg*16843009
	ei = -2139062144
	if (16843008-eh|eh)&ei != ei {
		aa = bn
		ab = cx
		goto e
	}
	ej = 4
	ek = bn + ej
	cy = cx - ej
	if 3 < uint32(cy) {
		bn = ek
		cx = cy
		goto bB
	}
	el = ek
	cz = cy
	goto bw
by:
	ep = bo
	goto bz
X:
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	h = e
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(h) {
		goto h
	}
	ac = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	p = cP - h
	bp = 0
	if base.B2i32(h&3 == bp)|base.B2i32(p == bp) == bp {
		goto bD
	}
	E = h
	F = p
	as = base.B2i32(p != bp)
q:
	if as == 0 {
		goto L
	}
	ew = ac & 255
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(ew == fU)|base.B2i32(uint32(F) < 4) == 0 {
		goto bE
	}
	eB = E
	cG = F
bF:
	if cG == 0 {
		goto L
	}
	ad = eB
	ae = cG
f:
	bx = ad
	eC = ae
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if ac&255 == fW {
		goto bH
	}
	eD = 1
	eE = eC - eD
	if eE != 0 {
		bx = bx + eD
		eC = eE
		goto bG
	}
L:
	af = 0
bI:
	if af == 0 {
		goto h
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(af+ax))))
	if fX == fP {
		goto bJ
	}
bK:
	h = af + 1
	goto bC
bD:
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if fQ == ac&255 {
		goto bL
	}
	es = 1
	bq = p - es
	cA = 0
	br = h + es
	if base.B2i32(br&3 == cA)|base.B2i32(bq == cA) != 0 {
		E = br
		F = bq
		as = base.B2i32(bq != cA)
		goto q
	}
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if fR == ac&255 {
		ad = br
		ae = bq
		goto f
	}
	et = 2
	bs = p - et
	cB = 0
	bt = h + et
	if base.B2i32(bt&3 == cB)|base.B2i32(bs == cB) != 0 {
		E = bt
		F = bs
		as = base.B2i32(bs != cB)
		goto q
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if fS == ac&255 {
		ad = bt
		ae = bs
		goto f
	}
	cC = 3
	bu = p - cC
	cD = 0
	bv = h + cC
	if base.B2i32(bv&cC == cD)|base.B2i32(bu == cD) != 0 {
		E = bv
		F = bu
		as = base.B2i32(bu != cD)
		goto q
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if fT == ac&255 {
		ad = bv
		ae = bu
		goto f
	}
	eu = 4
	ev = p - eu
	E = h + eu
	F = ev
	as = base.B2i32(ev != 0)
	goto q
bL:
	ad = h
	ae = p
	goto f
bE:
	bw = E
	cE = F
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fV = *(*int32)(unsafe.Add(b, uint32(bw)))
	ex = fV ^ ew*16843009
	ey = -2139062144
	if (16843008-ex|ex)&ey != ey {
		ad = bw
		ae = cE
		goto f
	}
	ez = 4
	eA = bw + ez
	cF = cE - ez
	if 3 < uint32(cF) {
		bw = eA
		cE = cF
		goto bM
	}
	eB = eA
	cG = cF
	goto bF
bH:
	af = bx
	goto bI
bJ:
	cH = 0
	if H == cH {
		cL = cH
		goto M
	}
	cI = bC
	cJ = af + 1
	eF = H
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if eG == eH {
		goto bO
	}
	cL = eG - eH
M:
	if cL == 0 {
		cN = af
		goto J
	}
	goto bK
bO:
	cK = 1
	eI = eF - cK
	if eI != 0 {
		cI = cI + cK
		cJ = cJ + cK
		eF = eI
		goto bN
	}
	cL = cH
	goto M
bP:
	bA = eL
	goto r
N:
	m.G0 = at + 1024
	goto bP
s:
	eL = 0
	goto N
Z:
	bz = l2
	cM = l1
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bz != 0 {
		goto bR
	}
	eK = i - l2
	G = e
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eK) < uint32(G) {
		goto s
	}
	au = 0
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == au {
		eL = G
		goto N
	}
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+au))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(G+au))))
	if f0 == f1 {
		au = au + 1
		goto bT
	}
	if G == eK {
		goto s
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(G+l2))))
	f3 = *(*int32)(unsafe.Add(b, uint32(at+f2<<2)))
	G = G + f3
	goto bS
bR:
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	*(*int32)(unsafe.Add(b, uint32(at+fZ<<2))) = bz
	eJ = 1
	bz = bz - eJ
	cM = cM + eJ
	goto bQ
bq:
	av = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aw = Fn4873(m, av&-8+24)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(aw)+12)) = av
	*(*int32)(unsafe.Add(b, uint32(aw)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aw))) = 94489280513
	eM = aw + 16
	if av != 0 {
		goto bU
	}
bV:
	f5 = 0
	*(*uint8)(unsafe.Add(b, uint32(eM+av))) = uint8(f5)
	cO = aw
	goto br
bU:
	base.MemoryCopy(m, eM, q, av)
	goto bV
bs:
	base.MemoryCopy(m, cO+(cN-q)+16, l3, l2)
	goto bt
}
func Fn1768(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, c, N, aT, A, B, aU, O, aV, aW, ae, aX, aY, aZ, a0 int32
	var P, af, a1, a2, ag, ah, ai, a3, a4, aj, a5, ak, al, am, a6, p int32
	var a7, an, Q, ao, k, R, C, ap, aq, S, D, E, T, U, ar, a8 int32
	var F, d, l, as, q, a9, at, au, G, V, H, ba, av, aw, ax, I int32
	var W, J, bb, ay, az, X, e, K, bc, bd, Y, aA, be, bf, bg, bh int32
	var bi, bj, bk, f, bl, bm, r, aB, Z, bn, aC, bo, aD, aE, aF, s int32
	var aa, aG, bp, g, bq, aH, h, t, i, br, aI, aJ, bs, n, ab, bt int32
	var bu, bv, aK, aL, aM, u, ac, L, bw, bx, by, o, bz, bA, bB, v int32
	var aN, ad, bC, aO, bD, aP, aQ, aR, bE, bF, w, x, y, z, bG int32
	var bH int64
	j = 0
	aS = m.G0
	c = aS - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967292 {
		goto n
	}
	A = l0 + 48
	B = 9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU != 7 {
		goto o
	}
	O = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto p
	}
	ae = 2
	m.StepsLeft = b - 1
	aX = Fn685(m, O, c+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	w = O
	x = j
	y = ae
	z = B
c:
	m.StepsLeft = b - 1
	Fn661(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn660(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		w = j
		x = j
		y = j
		z = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	w = A
	x = 6
	y = 1
	z = B
	goto c
g:
	if N == 2 {
		goto q
	}
	P = l0 + 80
	af = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - af {
	case 0:
		ag = af
		ah = j
		goto h
	default:
	case 3:
		goto r
	}
	ai = 3
	m.StepsLeft = b - 1
	a3 = Fn685(m, P, c+8, ai)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	aj = 0
t:
	if N != 4 {
		p = 0
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a5 - 2 {
	case 0:
		goto u
	case 1:
		p = 1
		goto d
	default:
	}
	ak = 4
	al = l0 + 96
	m.StepsLeft = b - 1
	am = Fn682(m, al, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am == 2 {
		w = al
		x = 2
		y = ak
		z = B
		goto c
	}
	p = base.B2i32(am != 0)
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if aj == 0 {
		k = an
		R = p
		goto v
	}
	Q = an
	ao = p
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	k = Q
	R = ao
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < C {
		goto x
	}
	if C < 0 {
		goto y
	}
	D = C
z:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 0 {
		goto A
	}
	if uint32(E+D) <= uint32(k) {
		U = E
		goto B
	}
	T = k - D
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	U = T
B:
	if U <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ar = Fn4409(m, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(F)+20))
	as = *(*int32)(unsafe.Add(a, uint32(F)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if a9&4 != 0 {
		goto E
	}
	if as == l {
		goto F
	}
	ax = l * 24
	I = d
	W = ax
	J = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		X = d + ax
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if bb != 0 {
		goto H
	}
	ay = J
I:
	az = 24
	I = I + az
	W = W - az
	J = ay
	goto G
p:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	goto g
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	Q = a0
	ao = 0
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	aj = ag
	goto t
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	ag = 0
	ah = a2
	goto h
s:
	w = P
	x = 1
	y = ai
	z = B
	goto c
u:
	p = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
y:
	ap = k + C
	aq = 0
	if aq < ap {
		goto J
	}
	S = aq
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	D = S
	goto z
J:
	S = ap
	goto K
A:
	T = k - D + E
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
f:
	aa = 0
	aG = d + l<<4
	if R&(base.B2i32(q != aa)|at) == aa {
		goto L
	}
	u = s
	ac = (s - d) >> 4
	L = aa
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aG {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bw != 0 {
		goto N
	}
	aR = L
O:
	u = u + 16
	ac = ac + 1
	L = aR
	goto M
E:
	at = base.B2i32(as != l)
	if at == 0 {
		goto P
	}
	au = l << 4
	G = d
	V = au
	H = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		s = d + au
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if ba != 0 {
		goto R
	}
	av = H
S:
	aw = 16
	G = G + aw
	V = V - aw
	H = av
	goto Q
P:
	s = d + q<<4
	goto f
R:
	if !(q <= H) {
		av = H + 1
		goto S
	}
	s = G
	goto f
e:
	e = X
	K = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d+l*24 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bc != 0 {
		goto U
	}
	aF = K
V:
	e = e + 24
	K = aF
	goto T
F:
	X = d + q*24
	goto e
H:
	if !(q <= J) {
		ay = J + 1
		goto I
	}
	X = I
	goto e
U:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd <= K {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aA != 0 {
		goto W
	}
	if R != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bj = Fn4452(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bj
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bl == 0 {
		goto j
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(bm != 10)|base.B2i32(aB != 1) == 0 {
		goto Y
	}
	aD = aB
	aE = r
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
j:
	aF = K + 1
	goto V
W:
	m.StepsLeft = b - 1
	be = Fn4439(m, Y, aA, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	goto i
X:
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bh = Fn4450(m, Y, bg, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto i
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if aC&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aD = bo
	aE = Z
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bF + (i - bE)
	goto b
L:
	m.StepsLeft = b - 1
	Fn4415(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = s
	t = bq + aH<<4
	i = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aG {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(br) <= uint32(i) {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aI != 0 {
		goto ab
	}
	aL = t
	aM = i
ac:
	h = h + 16
	t = aL
	i = aM
	goto aa
ab:
	if aI != 10 {
		n = h
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs != 1 {
		n = h
		goto l
	}
	n = aJ + 8
l:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bt != 0 {
		goto ad
	}
	aK = ab
ae:
	bH = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = t + 16
	aM = i + 1
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = bv
	goto ae
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= L {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn4450(m, by, ac, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA == 0 {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(bB != 10)|base.B2i32(aN != 1) == 0 {
		goto af
	}
	aP = aN
	aQ = v
ag:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
m:
	aR = L + 1
	goto O
af:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if aO&65280 == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	aP = bD
	aQ = ad
	goto ag
}
func Fn1772(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, k, p, am, x, an, y, v, h, ao, K, L, ap, N, z, aq int32
	var ar, as, at, O, w, au, av, aw, d, P, ax, ay, e, q, az, aA int32
	var aB, aC, Q, aD, aE, R, A, B, C, aF, aG, D, aH, S, aI, aJ int32
	var aK, aL, aM, aN, T, aO, f, aP, aQ, aR, U, aS, V, aT, E, l int32
	var r, n, W, X, aU, o, F, aV, aW, aX, Y, Z, aa, ab, c, aY int32
	var aZ, a0, a1, i, G, ac, ad, a2, j, g, a3, ae, a4, af, ag, a5 int32
	var s, a6, a7, a8, a9, ba, bb, bc, bd, ah, be, ai, bf, bg, bh, bi int32
	var bj, bk, aj, ak, bl, bm, t, H, I, J, bn, bo, bp, bq int32
	var u, br, bs, bt int64
	_, _ = bj, bo
	al = m.G0
	k = al - 32
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if am&8 != 0 {
		goto k
	}
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return
k:
	x = 0
	m.StepsLeft = b - 1
	Fn661(m, 10, p, x, x, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	y = l0 + 48
	v = 0
	h = y
	u = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != p {
		goto n
	}
	if 33554432 <= uint64(u) {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if p != 2 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ax == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ay != 0 {
		goto c
	}
	e = d
	q = y
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az&4 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = R
	B = aE * 24
	C = R + 20
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if S&65280 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
	goto a
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ao == 7 {
		av = *(*int32)(unsafe.Add(a, uint32(h)))
		br = int64(*(*uint32)(unsafe.Add(a, uint32(av)+24)))
		v = v + 1
		h = h + 16
		u = u + br
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 10 {
		goto u
	}
	N = h
	z = K
v:
	switch z {
	case 0:
		O = 8463158
		goto g
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	at = Fn656(m, z)
	a = m.M
	b = m.StepsLeft
	w = at
d:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	m.StepsLeft = b - 1
	Fn667(m, v+1, 8455953, k+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	z = ap
	goto v
g:
	w = O
	goto d
x:
	O = 8477279
	goto g
w:
	w = 8481381
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	w = as + 16
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554432
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8397851, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ&4 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	c = Fn4409(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4417(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = a1
	G = a0 * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto B
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ac == 0 {
		goto h
	}
	if ac != 10 {
		j = i
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a2 != 1 {
		j = i
		goto i
	}
	j = ad + 8
i:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a3 != 0 {
		goto C
	}
D:
	if g != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bj = Fn4452(m, c, j)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
h:
	aj = 24
	i = i + aj
	G = G - aj
	goto A
p:
	e = P
	q = l0 - -64
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aA != aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if Q&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
	goto a
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aF != 0 {
		goto F
	}
G:
	D = 24
	A = A + D
	B = B - D
	C = C + D
	goto s
F:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		goto c
	}
	goto G
e:
	I = l0 - -64
	J = p - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto I
	}
	if H == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bq + 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ak
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bm + (n - bl)
	t = f
	H = ak
	goto e
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK != aL {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aM == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&192 != 0 {
		goto f
	}
	T = 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO == T {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		t = d
		H = T
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn4409(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4415(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = 4
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = aR << (uint(U) % 32)
	l = aT
	r = aS + V<<(uint(U)%32)
	n = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto J
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if W != 10 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if aU != 1 {
		o = l
		goto j
	}
	o = X + 8
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aV != 0 {
		goto M
	}
	Y = F
N:
	bs = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	Z = r + 16
	aa = n + 1
O:
	ab = 16
	E = E - ab
	l = l + ab
	r = Z
	n = aa
	goto K
L:
	if W != 0 {
		o = l
		goto j
	}
	Z = r
	aa = n
	goto O
M:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aX
	goto N
B:
	t = c
	H = 0
	goto e
C:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
	goto D
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af + 1
	bt = *(*int64)(unsafe.Add(a, uint32(j)))
	ag = af * 24
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ag + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(s))) = bt
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8 & -17
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a9&64 == 0 {
		goto Q
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb == 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		bd = Fn4387(m, g+16, bc)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bd
	}
P:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ah
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = (ah | be) << 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(ai+bf)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bh+ai))) = ag
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 1
	goto h
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + 1
	goto R
I:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bo = Fn1769(m, t, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	I = I + 16
	J = J - 1
	goto H
}
func Fn1775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, e, C, Y, aI, Z, D, aa, aJ, r, aK, ab, ac, ad, aL int32
	var ae, s, c, f, t, aM, aN, af, ag, E, d, ah, u, aO, aP, aQ int32
	var ai, i, aj, ak, v, aR, aS, aT, aU, p, q, aV, aW, F, aX, al int32
	var G, H, I, am, an, ao, J, ap, K, aY, aZ, a0, a1, a2, a3, a4 int32
	var L, a5, a6, a7, aq, a8, a9, g, ba, N, ar, as, bb, bc, bd, w int32
	var x, O, be, bf, n, o, y, at, P, z, bg, bh, bi, j, au, av int32
	var aw, bj, bk, bl, Q, ax, ay, A, bm, bn, R, h, az, B, bo, bp int32
	var bq, aA, k, aB, aC, S, aD, br, aE, aF, aG, bs, bt, bu, bv, bw int32
	var T, bx, by, bz, U, V, W, X, bA int32
	var bB, bC, bD, bE float64
	_, _ = a6, by
	l = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-4) <= 4294967292 {
		goto p
	}
	D = l0 + 48
	aa = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto q
	}
	if C == 1 {
		ae = l
		goto i
	}
	r = l0 - -64
	if C != 3 {
		s = l
		c = r
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aK - 2 {
	case 0:
		ae = r
		goto i
	case 1:
		s = 1
		c = r
		goto e
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn682(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ad == 2 {
		U = ac
		V = 2
		W = ab
		X = aa
		goto f
	}
	s = base.B2i32(ad != 0)
	c = r
e:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn4409(m, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	m.StepsLeft = b - 1
	Fn4415(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = 4
	as = ba + N<<(uint(ar)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&ar == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto j
	}
	w = as
	x = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 4
	w = w + 16
	x = x + 1
	goto t
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn661(m, X, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn660(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		Z = 0
		U = Z
		V = Z
		W = l
		X = Y
		goto f
	}
a:
	m.StepsLeft = b
	return
q:
	U = D
	V = 6
	W = 1
	X = aa
	goto f
i:
	s = 0
	c = ae
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto d
v:
	R = af
	h = ag
	az = l
	B = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bo&4 != 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aA = bq
	k = bp
	aB = B
	aC = h + 24
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 0 {
		goto g
	}
	if S == 10 {
		goto z
	}
	aE = h
	aF = S
A:
	aG = aF & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != bs {
		goto g
	}
	if 4 <= uint32(aG) {
		goto B
	}
C:
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	T = 4
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	by = Fn4452(m, bx, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	R = R - 1
	h = aC
	az = k
	B = aB
	goto w
s:
	m.StepsLeft = b - 1
	aM = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto v
	}
	E = af
	d = ag
	ah = l
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aO&4 != 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aQ
	i = aP
	aj = u
	ak = d + 24
G:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aR - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
h:
	m.StepsLeft = b - 1
	a0 = Fn4601(m, c, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
b:
	E = E - 1
	d = ak
	ah = i
	u = aj
	goto E
F:
	ai = u
	i = ah
	aj = u + 1
	ak = d + 16
	goto G
c:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	L = 4
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a6 = Fn4452(m, a5, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
L:
	bE = *(*float64)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(bE, base.F64_convert_i32_s(a2)) != 0 {
		goto b
	}
	goto c
J:
	if v != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == q {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if aV <= 57 {
		goto M
	}
N:
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if F != aX {
		goto b
	}
	al = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = p + al
	I = q + al
	am = F
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an == ao {
		goto P
	}
	K = an - ao
m:
	if K == 0 {
		goto c
	}
	goto b
I:
	switch v - 4 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto h
	}
H:
	switch v - 4 {
	case 0:
	case 1:
		goto L
	default:
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == aT {
		goto c
	}
	goto b
Q:
	bD = *(*float64)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bD, base.F64_convert_i32_s(aU)) != 0 {
		goto c
	}
	goto b
R:
	bB = *(*float64)(unsafe.Add(a, uint32(c)))
	bC = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bB, bC) != 0 {
		goto c
	}
	goto b
S:
	m.StepsLeft = b - 1
	aY = Fn4630(m, p, q)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	goto b
M:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if aW < 58 {
		goto S
	}
	goto N
P:
	J = 1
	ap = am - J
	if ap != 0 {
		H = H + J
		I = I + J
		am = ap
		goto O
	}
	K = G
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a3&64 != 0 {
		L = 6
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
	L = 262
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + (A - bm)
	goto d
u:
	A = N + t
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	be = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	n = as
	o = bf
	y = N
	at = 0
	P = be
	z = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		A = y
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j = bh
	au = z
	av = bi
	aw = o + 24
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bj != 0 {
		goto W
	}
	ax = n
	ay = y
X:
	n = ax
	o = aw
	y = ay
	at = j
	P = P - 1
	z = au
	goto T
U:
	j = at
	au = z + 1
	av = z
	aw = o + 16
	goto V
W:
	if j != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	Q = 4
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ax = n + 16
	ay = y + 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bk&64 != 0 {
		Q = 6
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
	Q = 262
	goto o
x:
	aA = B
	k = az
	aB = B + 1
	aC = h + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	aF = br
	goto A
B:
	m.StepsLeft = b - 1
	bt = Fn4607(m, c, aE)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto g
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bv&64 != 0 {
		T = 6
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
	T = 262
	goto k
}
func Fn1785(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aA, d, aB, N, aC, l, O, aD, s, aE, P, Q, aF, aG, aH int32
	var o, aI, R, t, p, S, aJ, T, aK, i, c, aL, U, aM, V, aN int32
	var W, aO, aP, aQ, aR, X, aS, aT, f, aU, Y, Z, u, q, v, aV int32
	var w, aW, aX, aa, aY, ab, g, aZ, ac, a0, j, n, k, x, ad, a1 int32
	var a2, ae, a3, a4, af, ag, ah, ai, a5, a6, a7, h, a8, aj, ak, y int32
	var r, z, a9, ba, al, am, A, B, bb, bc, bd, be, an, bf, ao, bg int32
	var C, bh, bi, e, D, bj, ap, bk, aq, bl, ar, bm, bn, bo, bp, as int32
	var bq, at, br, bs, bt, au, bu, av, bv, aw, ax, E, F, bw, bx, by int32
	var bz, ay, bA, az, G, bB, bC, H, I, J, K, bD int32
	var bE, bF, bG int64
	L = 0
	aA = m.G0
	d = aA - 16
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aB != 3 {
		goto e
	}
	l = l0 + 48
	O = 9
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD != 7 {
		goto f
	}
	s = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 4 {
		goto g
	}
	Q = 2
	m.StepsLeft = b - 1
	aF = Fn685(m, s, d+12, Q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = aH
i:
	if uint32(o-33554433) < 4227858431 {
		goto j
	}
	R = o >> 31
	t = o ^ R - R
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if t <= S {
		goto k
	}
	i = l0 + 80
	c = t - S
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aL != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	V = Fn4409(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aO&4 != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ba < 0 {
		goto o
	}
	C = W
p:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e = bi
	D = bh * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bv <= 0 {
		goto a
	}
	aw = 0
	if aw < c {
		goto s
	}
	ax = aw
t:
	E = ax
	F = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bx = Fn4454(m, bw, i)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if bx == -1 {
		goto v
	}
	az = 1
	E = E - az
	F = F - az
	goto u
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn661(m, I, J, 0, H, K)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto a
e:
	N = 3
	m.StepsLeft = b - 1
	Fn660(m, N, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		H = 0
		I = 1
		J = L
		K = L
		goto c
	}
b:
	m.StepsLeft = b
	return
f:
	H = 6
	I = O
	J = 1
	K = l
	goto c
g:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	o = P
	goto i
h:
	H = 0
	I = O
	J = Q
	K = s
	goto c
j:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8475912, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto a
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if T&65280 == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + c
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	G = y + aj
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = G
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	bC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bC + (G - bB)
	goto a
n:
	m.StepsLeft = b - 1
	aP = Fn4416(m, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == -1 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT < 0 {
		goto y
	}
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ab = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	j = a0
	n = aZ + ac<<(uint(ab)%32)
	k = ac
	x = aY << (uint(ab) % 32)
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = k
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ai
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a6 + (k - a5)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a7 <= ai {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ak = 0
	if ak < c {
		goto C
	}
	y = ak
D:
	r = a8 + aj<<4
	z = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto w
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = a9
	*(*int64)(unsafe.Add(a, uint32(r))) = bG
	r = r + 16
	z = z - 1
	goto E
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aR == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aS - c
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = 0
	if Z < c {
		goto F
	}
	u = Z
G:
	q = aU + Y<<4
	v = u
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	w = Y + u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aX + (w - aW)
	goto z
F:
	u = c
	goto G
I:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aV
	*(*int64)(unsafe.Add(a, uint32(q))) = bE
	q = q + 16
	v = v - 1
	goto H
B:
	ad = j + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a1 != 0 {
		goto J
	}
	af = n
	ag = k
K:
	ah = 16
	j = j + ah
	n = af
	k = ag
	x = x - ah
	goto A
J:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if a2 != 0 {
		goto L
	}
M:
	bF = *(*int64)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(n))) = bF
	af = n + 16
	ag = k + 1
	goto K
L:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
	goto M
C:
	y = c
	goto D
o:
	al = 0
	if al < c {
		goto N
	}
	am = al
O:
	A = am
	B = c
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	C = bg
	goto p
N:
	am = c
	goto O
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bc = Fn4454(m, bb, i)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != -1 {
		ao = 1
		A = A - ao
		B = B - ao
		goto P
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if be == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf - B
	goto a
r:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bj == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if bk != 0 {
		goto R
	}
S:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bo = Fn4454(m, ar, e)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	as = bo
U:
	if as != -1 {
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if bq != 0 {
		goto V
	}
W:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bs <= 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if bt == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bu - c
	goto a
d:
	av = 24
	e = e + av
	D = D - av
	goto q
R:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bl + 1
	goto S
T:
	m.StepsLeft = b - 1
	bm = Fn4441(m, ar, ap, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	as = bm
	goto U
V:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = br - 1
	goto W
s:
	ax = c
	goto t
v:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if bz == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA - F
	goto a
}
func Fn1788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, av, d, R, S, aw, h, T, ax, B, ay, az, U, aA, aB, C int32
	var D, E, F, aC, f, V, aD, W, aE, t, X, aF, aG, aH, G, aI int32
	var aJ, H, c, u, Y, aK, aL, aM, Z, aa, v, ab, ac, i, aN, w int32
	var aO, aP, aQ, ad, aR, aS, aT, aU, aV, o, aW, ae, aX, j, aY, af int32
	var aZ, ag, a0, a1, a2, a3, g, a4, a5, a6, a7, a8, ah, ai, aj, a9 int32
	var ak, ba, bb, bc, bd, be, e, I, al, am, bf, an, x, k, y, ao int32
	var bg, bh, p, ap, aq, l, n, J, bi, z, ar, K, bj, bk, q, r int32
	var bl, A, bm, bn, L, N, bo, O, as, P, at, bp, bq, br, bs, bt int32
	var Q, bu, bv, bw, au, bx int32
	var by, bz, bA, bB int64
	_, _, _, _, _ = a0, a2, bo, bq, bs
	s = 0
	av = m.G0
	d = av - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-3) <= 4294967293 {
		goto m
	}
	h = l0 + 48
	T = 9
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax != 7 {
		goto n
	}
	if R == 1 {
		goto f
	}
	B = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay == 4 {
		goto o
	}
	U = 2
	m.StepsLeft = b - 1
	aA = Fn685(m, B, d+44, U)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto f
	}
	C = T
	D = B
	E = U
	F = 0
h:
	m.StepsLeft = b - 1
	Fn661(m, C, E, 0, F, D)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(V) <= 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if t == 2 {
		goto q
	}
	switch t&-9 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 4:
		goto t
	case 5:
		goto u
	}
	g = 625
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if a4 == 0 {
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a5&192 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 != 1 {
		goto g
	}
	ah = f
	ai = 1
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	ak = a9<<5 + 32
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if ba&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bd = Fn4873(m, ak)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
x:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(I)+20))
	am = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bf&4 != 0 {
		goto y
	}
	aq = 0
	l = am
	n = aq
	J = aq
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(J) {
		K = n
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bi != 0 {
		goto A
	}
	ar = n
B:
	l = l + 24
	n = ar
	J = J + 1
	goto z
m:
	S = 1
	m.StepsLeft = b - 1
	Fn660(m, S, 2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		C = S
		D = s
		E = s
		F = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
n:
	C = T
	D = h
	E = 1
	F = 6
	goto h
o:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = az
	goto f
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if W&65280 == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
	goto c
q:
	X = 0
	m.StepsLeft = b - 1
	Fn4405(m, d, V, X, X)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = aI
	c = aJ
	u = s
	Y = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4463(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
e:
	H = H - 1
	c = ab
	u = aa
	Y = v
	goto C
d:
	if o == 0 {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW != 10 {
		j = c
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aX != 1 {
		j = c
		goto j
	}
	j = ae + 8
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aY != 0 {
		goto E
	}
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a2 = Fn4450(m, ag, Z, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
H:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aU = Fn4449(m, d, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = aU
	goto d
D:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aK&4 != 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = aM
	aa = u
	v = aL
	ab = c + 24
J:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 6 {
		goto H
	}
	if ac == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn4570(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn4449(m, d, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i == 0 {
		o = w
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aP&64 != 0 {
		o = w
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		o = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = w
	goto d
I:
	Z = u
	aa = u + 1
	v = Y
	ab = c + 16
	goto J
E:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
	goto F
G:
	m.StepsLeft = b - 1
	a0 = Fn4439(m, ag, v, j)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
t:
	g = 623
	goto b
u:
	if t&8 != 0 {
		goto K
	}
	g = 621
	goto b
s:
	if t&8 != 0 {
		goto L
	}
	g = 617
	goto b
r:
	g = 613
	goto b
L:
	g = 615
	goto b
K:
	g = 619
	goto b
g:
	m.StepsLeft = b - 1
	a7 = Fn4433(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = a7
	ai = 0
	goto v
w:
	m.StepsLeft = b - 1
	bb = Fn4825(m, ak)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = bb
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(e+K<<5)+8)) = 0
	m.StepsLeft = b - 1
	Fn68(m, e, K, 32, g, 611)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	if bk != 0 {
		goto k
	}
	q = e + 56
	r = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q-16))))
	if bl == 0 {
		goto k
	}
	A = q - 24
	m.StepsLeft = b - 1
	bm = m.T0[g].(func(*base.Module, int32, int32) int32)(m, r, A)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto N
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+24))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto O
	}
	O = r
P:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(N) < uint32(L) {
		goto Q
	}
	P = A
R:
	at = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if at == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bs = Fn4459(m, as, at)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Q = O
l:
	q = q + 32
	r = Q
	goto M
y:
	an = 0
	x = am
	k = an
	y = an
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(y) {
		K = k
		goto i
	}
	ao = x + 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bg != 0 {
		goto U
	}
	ap = k
V:
	x = x + 16
	k = ap
	y = y + 1
	goto T
U:
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	by = *(*int64)(unsafe.Add(a, uint32(x)))
	p = e + k<<5
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(p))) = by
	ap = k + 1
	goto V
A:
	z = e + n<<5
	bz = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(z))) = bB
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	ar = n + 1
	goto B
k:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if bv&128 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
X:
	if ai == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
	goto c
N:
	Q = A
	goto l
O:
	O = A
	goto P
Q:
	P = r
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	bq = Fn4462(m, as, bp)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Q = O
	goto l
W:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aq, n, d, e, ar, r, s, F, G, as, at, au, av, aw, ax int32
	var H, I, t, k, u, y, ay, az, aA, g, J, K, L, aB, aC, N int32
	var aD, O, aE, P, aF, aG, aH, aI, aJ, aK, z, aL, o, aM, Q, aN int32
	var aO, R, aP, aQ, aR, aS, S, aT, aU, T, U, aV, aW, aX, v, w int32
	var aY, aZ, V, p, a0, W, A, X, a1, Y, a2, a3, Z, aa, ab, ac int32
	var a4, a5, ad, a6, a7, f, a8, ae, a9, ba, B, q, l, C, h, af int32
	var i, x, bb, bc, bd, j, ag, ah, ai, be, bf, bg, bh, D, aj, ak int32
	var al, am, an, bi, bj, ao, ap, bk, c int32
	E = 0
	aq = m.G0
	n = aq - 16
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e == E {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 1 {
		goto h
	}
	T = 0
	if base.B2i32(uint32(l2) <= uint32(e))&base.B2i32(T < l2) == T {
		goto i
	}
	m.StepsLeft = b - 1
	aW = Fn4409(m, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = aW
	v = e + 31
	w = int32(uint32(v)>>3) & 536870908
	if 262176 <= uint32(v) {
		goto j
	}
	V = n - (w+15)&1073741808
	m.G0 = V
	p = V
k:
	if w != 0 {
		goto l
	}
m:
	a0 = base.B2i32(uint32(int32(uint32(e)>>1)) < uint32(l2))
	if uint32(int32(uint32(e)>>1)) < uint32(l2) {
		goto n
	}
	W = l2
o:
	A = W
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = -1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Y = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, r, 0, e-1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a3 != 0 {
		goto s
	}
	Z = p + int32(uint32(Y)>>3)&536870908
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = int32(1) << (uint(Y) % 32)
	if aa&ab == 0 {
		goto t
	}
	ac = X + 1
	if uint32(ac) < 50 {
		X = ac
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 50
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn4371(m, a4, 8414534, n)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
s:
	ad = 0
	if 262176 <= uint32(v) {
		ap = ad
		goto c
	}
	c = ad
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		c = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F-int32(uint32(F)>>1)) <= uint32(e) {
		goto d
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, r, G, e-1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if av != 0 {
		c = G
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = 0
	I = H
	t = H
	k = ax
	u = E
	y = aw
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ay&4 != 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = az
	J = aA
	K = t
	L = k + 24
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aB != 0 {
		goto x
	}
	O = u
y:
	I = g
	t = K
	k = L
	u = O
	y = y - 1
	goto u
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aE&4 == 0 {
		goto e
	}
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	R = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, r, Q, aN-1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if aQ != 0 {
		c = Q
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+R<<4)+8)))
	if aS == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	c = 1
	goto a
v:
	g = I
	J = t
	K = t + 1
	L = k + 16
	goto w
x:
	if u != at {
		O = u + 1
		goto y
	}
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l3))) = J
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC&64 == 0 {
		N = 1
		aD = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = aD + N
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	c = 1
	goto a
A:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU
	c = 1
	goto a
B:
	S = 1
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + S
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	c = S
	goto a
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 0
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, r, P, aF-1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if aJ != 0 {
		c = P
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = aK + aH*24
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aL == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if o == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	c = 1
	goto a
i:
	U = 0
	m.StepsLeft = b - 1
	Fn668(m, 2, 8567158, U)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	c = U
	goto a
j:
	m.StepsLeft = b - 1
	aY = Fn4873(m, w)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	p = aY
	goto k
l:
	base.MemoryFill(m, p, int32(0), w)
	goto m
n:
	W = e - l2
	goto o
c:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	c = ap
	goto a
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4415(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = 0
	q = B
	l = ba
	C = a9
	h = ae
	af = B
	i = a8 + ae<<4
	x = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bj + (h - bi)
	ao = 1
	if uint32(v) < 262176 {
		c = ao
		goto a
	}
	ap = ao
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(ab) | int64(aa))
	A = A - 1
	goto p
D:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bb&4 != 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	j = bc
	ag = x
	ah = bd
	ai = l + 24
F:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if be != 0 {
		goto G
	}
	al = q
	am = h
	an = i
H:
	q = al
	l = ai
	C = C - 1
	h = am
	af = j
	i = an
	x = ag
	goto C
E:
	j = af
	ag = x + 1
	ah = x
	ai = l + 16
	goto F
G:
	bf = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(q)>>3)&536870908)))
	if int32(uint32(bf)>>(uint(q)%32))&1 != a0 {
		goto I
	}
	aj = h
	ak = i
J:
	al = q + 1
	am = aj
	an = ak
	goto H
I:
	if j != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	D = 4
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	aj = h + 1
	ak = i + 16
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bg&64 != 0 {
		D = 6
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bh + 1
	D = 262
	goto f
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, au, av, bh, bi, bj, bk, bl, bm, bn, G, H, I, J, K, L int32
	var N, s, t, u, v, w, x, y, k, p, z, l, q, n, A, r int32
	var aw, ax, ay, bo, bp, O, B, az, bq, br, bs, aA, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, P, ak, al, Q, aH, c, d, e, g, f, h int32
	var i, am, bt, bu, bv, j, bw, bx, by, aI, an, bz, bA, bB, aJ, aK int32
	var aL, R, S, C, ao, bC, aM, bD, aN, aO, bE, bF, bG, bH, aP, ap int32
	var bI, bJ, bK, D, T, U, aq, aQ, aR, aS, bL, bM, bN, aT, ar, bO int32
	var bP, bQ, o, E, V, bR, bS, bT, as, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, at, a9, ba, bb, bc, bd, be, bf int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, bg int32
	F = 0
	if base.B2i32(l1 == F)|base.B2i32(l2 == F) == F {
		goto p
	}
	bg = F
q:
	m.StepsLeft = b
	return bg
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = au & 1
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = bi
	H = bh
	I = bl
	J = bm
	K = bk
	L = bj
	N = bn
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = s
	z = v
	l = t
	q = w
	n = y
	A = u
	r = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		ah = s
		ai = t
		aj = u
		P = v
		ak = w
		al = x
		Q = y
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 0
	if base.B2i32(ax == ay)|base.B2i32(r == ay) != 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(n+aw))))
	if bo != bp {
		goto s
	}
	O = n + 1
	if uint32(O) < uint32(ax) {
		goto t
	}
	if uint32(l) < uint32(O) {
		Z = p
		aa = z
		ab = l
		ac = q
		ad = n
		ae = A
		af = r
		ag = 2
		goto a
	}
	B = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = p + B
	if B != O {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aA = 0
	aB = az
	aC = aA
	aD = l + (n ^ -1)
	aE = bs
	aF = aA
w:
	aG = 1
	p = aB
	z = aC
	l = aD
	q = q + aG
	n = aF
	A = aE
	r = r - aG
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	bg = ag
	goto q
b:
	Z = W
	aa = g
	ab = X
	ac = f
	ad = i
	ae = Y
	af = h
	ag = 2
	goto a
x:
	Z = be
	aa = g
	ab = 0
	ac = f
	ad = i
	ae = bf
	af = h
	ag = 2
	goto a
h:
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	at = 1
	a9 = e - at
	ba = d - at
	bb = c + at
	if am == 0 {
		goto z
	}
	bc = 1
	bd = 0
	G = bb
	H = ba
	I = a9
	J = bd
	K = f + bc
	L = h - bc
	N = bd
	goto c
i:
	am = base.B2i32(uint32(i) <= uint32(g))
	if am == 0 {
		goto A
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = bv
B:
	if base.B2i32(j != 32)&base.B2i32(j != 9)|(k|av) == 0 {
		goto C
	}
	if au&2 != 0 {
		goto D
	}
E:
	if base.B2i32(64 < uint32(j-62))&base.B2i32(28 <= uint32(j-33)) != 0 {
		goto j
	}
	if 1 < uint32(e) {
		D = c
		T = d
		U = e
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF == 0 {
		D = c
		T = d
		U = e
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bG+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bH = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	aP = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = ap + aP
	T = d + (bJ ^ -1)
	U = bK
k:
	if T == 0 {
		be = D
		bf = U
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
	aq = 1
	aQ = U - aq
	aR = T - aq
	aS = D + aq
	if uint32(i) <= uint32(g) {
		aZ = aS
		a0 = aR
		a1 = aQ
		a2 = k
		goto l
	}
	a5 = aS
	a6 = aR
	a7 = aQ
	a8 = k
H:
	s = a5
	t = a6
	u = a7
	v = g + 1
	w = f
	x = h
	y = i
	k = a8
	goto d
f:
	if base.B2i32(uint32(P) < uint32(Q))|al != 0 {
		c = ah
		d = ai
		e = aj
		g = P
		f = ak
		h = al
		i = Q
		goto i
	}
	aH = 0
	Z = ah
	aa = P
	ab = ai
	ac = ak
	ad = Q
	ae = aj
	af = aH
	ag = aH
	goto a
I:
	ah = p
	ai = l
	aj = A
	P = z
	ak = q
	al = r
	Q = n
	goto f
g:
	goto I
s:
	c = p
	d = l
	e = A
	g = z
	f = q
	h = r
	i = n
	goto i
t:
	aB = p
	aC = z
	aD = l
	aE = A
	aF = O
	goto w
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+B))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(br)
	B = B + 1
	goto u
e:
	goto y
A:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt+g))))
	j = bu
	goto B
C:
	if 1 < uint32(e) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bx+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	by = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	aI = c + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = an + aI
	H = d + (bA ^ -1)
	I = bB
	J = g
	K = f
	L = h
	N = i
	goto c
m:
	if d == 0 {
		be = c
		bf = e
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto e
	}
	aK = 1
	aL = 0
	R = aL
	S = aL
	C = aK
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h-aK != S {
		goto M
	}
N:
	if C != 0 {
		s = c
		t = d
		u = e
		v = g
		w = f
		x = h
		y = i
		k = C
		goto d
	}
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aI, bz, an)
	goto K
n:
	R = aN
	S = S + 1
	C = aO
	goto L
O:
	if base.B2i32(ao != 32)&base.B2i32(ao != 9)|R != 0 {
		goto e
	}
	aN = 0
	aO = C + 1
	goto n
M:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aJ+R))))
	if ao != bC {
		goto O
	}
	aM = R + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) < uint32(bD) {
		aN = aM
		aO = C
		goto n
	}
	goto N
l:
	a3 = 1
	a4 = 0
	s = aZ
	t = a0
	u = a1
	v = a4
	w = f + a3
	x = h - a3
	y = a4
	k = a2
	goto d
j:
	if 3 < uint32(e) {
		o = c
		E = d
		V = e
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bL == 0 {
		o = c
		E = d
		V = e
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bM+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bN = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bN)
	aT = c + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = ar + aT
	E = d + (bP ^ -1)
	V = bQ
o:
	if uint32(E) < 3 {
		W = o
		X = E
		Y = V
		goto b
	}
	bR = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bT)
	as = 3
	aU = V - as
	aV = E - as
	aW = o + as
	aX = 0
	aY = k - base.B2i32(k != aX)
	if am == aX {
		a5 = aW
		a6 = aV
		a7 = aU
		a8 = aY
		goto H
	}
	aZ = aW
	a0 = aV
	a1 = aU
	a2 = aY
	goto l
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bE) <= uint32(e) {
		goto j
	}
	goto E
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aP, bI, ap)
	goto G
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aT, bO, ar)
	goto Q
z:
	G = bb
	H = ba
	I = a9
	J = g + 1
	K = f
	L = h
	N = i
	goto c
}
func Fn1990(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aS, c, O, aT, P, s, al, Q, n, t, aU, am, an, R, S int32
	var ao, ap, aV, aW, aq, u, ar, v, as, aX, aY, at, T, au, av, aw int32
	var aZ, o, ax, w, U, a0, a1, ay, az, aA, aB, a2, a3, x, y, z int32
	var A, B, a4, C, h, V, a5, a6, a7, D, aC, W, aD, a8, a9, ba int32
	var E, X, aE, bb, aF, F, bc, Y, bd, be, bf, G, d, Z, e, bg int32
	var bh, H, bi, aG, aH, bj, aI, bk, bl, bm, bn, bo, bp, I, J, bq int32
	var j, k, i, aa, g, p, br, aJ, K, aK, aL, ab, aM, bs, bt, bu int32
	var bv, bw, ac, aN, bx, ad, by, bz, bA, bB, bC, L, bD, bE, aO, ae int32
	var af, ag, N, ah, ai, aj, bF, bG, q, aP, bH, bI, bJ, bK, bL, bM int32
	var f, bN, bO, aQ, bP, bQ, bR, bS, bT, bU, r, ak, bV, bW, bX, bY int32
	var bZ, aR int64
	_, _, _ = bB, bT, bX
	l = 0
	aS = m.G0
	c = aS - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(O) {
		goto o
	}
	P = 1
	if O == 0 {
		C = P
		h = l
		goto d
	}
	s = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 8 {
		goto p
	}
	at = al
q:
	T = 1
	au = 0
	if at&255 == T {
		o = au
		goto e
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[39]))
	if aw == av {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	x = s
	y = aZ + 16
	z = T
	A = au
	B = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, B, z, y, A, x)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto s
	}
t:
	D = V - 16
	if C != 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < aE {
		aF = aE
		goto j
	}
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn660(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		x = l
		y = l
		z = l
		A = l
		B = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	ax = 0
	if o != 0 {
		goto v
	}
	w = ax
w:
	if O != 2 {
		C = P
		h = w
		goto d
	}
	U = l0 - -64
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a0 - 1 {
	case 0:
		ay = ax
		az = P
		goto k
	default:
	case 3:
		goto x
	}
	aA = 0
	aB = 2
	m.StepsLeft = b - 1
	a2 = Fn685(m, U, c+44, aB)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		C = aA
		h = w
		goto d
	}
	x = U
	y = aA
	z = aB
	A = 1
	B = 9
	goto f
p:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	if n == 0 {
		o = Q
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if t == n {
		o = Q
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if aU&1 != 0 {
		goto y
	}
	aq = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(u == n)
	if u == n {
		v = ar
		goto g
	}
	if u != 0 {
		aq = u
		goto z
	}
	v = ar
g:
	as = v
A:
	if as != 0 {
		goto B
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	at = aY
	goto q
y:
	am = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if am == 0 {
		goto C
	}
	an = am + 1
	R = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = an - 1
	ao = 0
	ap = base.B2i32(S != ao)
	if S == ao {
		v = ap
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+288))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+R)))
	if aW != n {
		an = S
		R = R + 4
		goto D
	}
	v = ap
	goto g
C:
	as = 0
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	o = aX
	goto e
r:
	x = s
	y = av
	z = T
	A = 19
	B = 9
	goto f
v:
	w = o - 16
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay
	C = az
	h = w
	goto d
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	ay = a1
	az = 0
	goto k
s:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if a5 != 1 {
		bZ = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bZ
		a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
		goto t
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8477036, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
j:
	F = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(V-8))))
	if bc != 1 {
		i = F
		aa = aF
		g = F
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(V-12)))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	G = be
	d = 0
	Z = bf
	e = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto F
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if bh == 0 {
		j = d
		k = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(H-22))))
	if bi != 0 {
		j = d
		k = e
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H-20)))
	if aG == 0 {
		j = d
		k = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		j = d
		k = e
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H-52)))
	if bj&65 != 1 {
		j = d
		k = e
		goto b
	}
	aI = H - 56
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	bl = m.T0[aH].(func(*base.Module, int32) int32)(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		j = d
		k = e
		goto b
	}
	if d == 0 {
		goto G
	}
	I = d
H:
	*(*int32)(unsafe.Add(a, uint32(I+e<<2))) = aI
	J = e + 1
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if J == bq {
		i = I
		aa = J
		g = J
		goto h
	}
	j = I
	k = J
b:
	G = G + (bd<<1&8 ^ 24)
	d = j
	Z = Z - 1
	e = k
	goto E
u:
	aC = -1
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if W == 0 {
		E = aC
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD == 0 {
		E = aC
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	E = a9
l:
	if E <= 0 {
		goto I
	}
	X = E
J:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aF = X
	goto j
I:
	X = 64
	goto J
h:
	m.StepsLeft = b - 1
	p = Fn4876(m, aa, 16, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ <= g {
		L = F
		goto i
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if h != 0 {
		goto K
	}
	aK = 0
L:
	if g != 0 {
		goto M
	}
	aL = aK
N:
	ab = 0
	aM = aJ - g
	if base.B2i32(p == ab)|base.B2i32(aM <= ab) == ab {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 3
	ac = -1
Q:
	if 0 <= ac {
		L = ac
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ad = bx
S:
	if g != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if i != 0 {
		goto V
	}
W:
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	bB = Fn498(m, bA, 8509065, ad)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
F:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = d
	aa = bg
	g = e
	goto h
G:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bo = Fn4876(m, bn, 4, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	I = bo
	goto H
i:
	m.StepsLeft = b - 1
	bD = Fn4409(m, g+L)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	aO = 0
	if aO < g {
		goto X
	}
	ae = aO
Y:
	af = i
	ag = ae
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+35)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	bV = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = bV + ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 56
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bX = Fn4451(m, bW, c+8)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	af = af + 4
	ag = ag - 1
	goto Z
K:
	aK = c + 24
	goto L
M:
	aL = c + 8
	goto N
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, p, aM, aL)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ac = bv
	goto Q
O:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bs&1 != 0 {
		goto ab
	}
	goto P
R:
	ad = 3
	goto S
T:
	if ad == 7 {
		L = 0
		goto i
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto W
X:
	ae = g
	goto Y
aa:
	N = p + 8
	ah = L
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto ad
	}
	f = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if f == 0 {
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bN&32 != 0 {
		goto ae
	}
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if bP == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + 56
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bT = Fn4451(m, bS, c+8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
m:
	N = N + 16
	ah = ah - 1
	goto ac
ad:
	ai = i
	aj = ae
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 0 {
		goto ai
	}
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+35)) = uint8(aP)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bH&32 == aP {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+34)))
	if bI != 0 {
		goto n
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+34)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	Fn1956(m, bK, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
n:
	ai = ai + 4
	aj = aj - 1
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
ae:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+34)) = uint8(bO)
	goto af
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ | aQ
	goto m
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, j, Z, C, aa, ab, D, l, ac, ad, c, v, E, ae, af int32
	var ag, F, d, ah, ai, aj, G, ak, H, al, am, an, ao, I, ap, aq int32
	var ar, J, as, at, au, av, aw, ax, K, ay, az, aA, L, aB, aC, aD int32
	var aE, aF, aG, aH, aI, w, k, x, e, N, aJ, q, g, O, h, r int32
	var aK, s, aL, P, t, aM, aN, f, aO, aP, aQ, aR, aS, aT, aU, Q int32
	var aV, aW, R, aX, aY, aZ, n, a0, a1, S, o, a2, y, a3, a4, T int32
	var U, i, p, a5, V, W, z, a6, a7, a8, a9, u, ba, bb, bc, bd int32
	var A, be, bf, bg, bh, bi, B, bj int32
	if uint32(l2) <= uint32(l1) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 47 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bc)+72)) = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bd - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto l
	default:
		B = l1
	}
h:
	m.StepsLeft = b
	return B
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 1
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn2191(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
k:
	j = l1 + 1
	if uint32(l2) <= uint32(j) {
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ab - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	case 58:
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Q
	i = j
c:
	p = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(p) {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a5 != 47 {
		goto r
	}
	V = 0
	W = p + 1
	m.StepsLeft = b - 1
	z = Fn2186(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z == 0 {
		u = V
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn2187(m, l0, W, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		p = z
		goto p
	}
	m.StepsLeft = b - 1
	Fn2191(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	u = V
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2159(m, ba, 9230784)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = C
	i = l2
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = D
	if uint32(l2) <= uint32(l) {
		T = l2
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 != 58 {
		goto u
	}
	S = l + 1
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(l2) {
		goto w
	}
	y = l2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+44)) = y
	T = y
t:
	U = T
y:
	i = U
	goto c
e:
	if n == 0 {
		goto d
	}
	i = n
	goto c
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = R
	m.StepsLeft = b - 1
	aY = Fn2199(m, l0, d+1, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	c = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto B
	default:
	}
	if v != 64 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = c + 1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = K
	m.StepsLeft = b - 1
	ay = Fn2200(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
	goto e
o:
	D = l1 + 2
	m.StepsLeft = b - 1
	l = Fn2196(m, l0, D, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l != 0 {
		goto s
	}
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	if c == j {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c
	aE = 9230784
	aF = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aE, 4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = aG
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if k != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn2191(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	E = Fn2197(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	c = E
	goto A
C:
	if v != 58 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = F
	d = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aj - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto z
	default:
	case 4:
		goto H
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto I
	case 31:
		goto J
	}
	m.StepsLeft = b - 1
	au = Fn2198(m, l0, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	i = d
	goto c
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = I
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = d + 1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = J
	m.StepsLeft = b - 1
	as = Fn2200(m, l0, J, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
	goto e
H:
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = G
	m.StepsLeft = b - 1
	H = Fn2184(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		B = G
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn2199(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
	goto e
G:
	m.StepsLeft = b - 1
	ah = Fn2198(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		i = l2
		goto c
	}
	goto f
I:
	d = d + 1
	goto F
D:
	m.StepsLeft = b - 1
	Fn2193(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
E:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = 0
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	g = 1
	if base.B2i32(k == N)|base.B2i32(x == N)|base.B2i32(uint32(e) <= uint32(x)) != 0 {
		f = g
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(O)
	h = q + 12
	m.StepsLeft = b - 1
	r = Fn2181(m, h, x, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(r == O)|base.B2i32(uint32(e) <= uint32(r)) != 0 {
		f = g
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2178(m, h, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn2181(m, h, r+1, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(s == 0)|base.B2i32(uint32(e) <= uint32(s)) != 0 {
		f = g
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL != 46 {
		f = g
		goto b
	}
	P = 1
	m.StepsLeft = b - 1
	Fn2178(m, h, k+P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn2181(m, h, s+P, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(t == 0)|base.B2i32(uint32(e) <= uint32(t)) != 0 {
		f = g
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2178(m, h, k+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn2181(m, h, t+1, e)
	a = m.M
	b = m.StepsLeft
	if aN != e {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2178(m, h, k+3)
	a = m.M
	b = m.StepsLeft
	f = 0
b:
	m.G0 = q + 16
	if f == 0 {
		i = c
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 9230784, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 0
	i = c
	goto c
u:
	U = l
	goto y
K:
	o = o + 1
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((a2-48)&255) <= 9 {
		goto K
	}
	y = o
	goto x
q:
	u = l2
	goto g
r:
	u = p
	goto g
l:
	m.StepsLeft = b - 1
	A = Fn2190(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bf = Fn2187(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn2188(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = bh
	goto h
}
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, v, w, aq, k, x, ar, y, z, A, B, as, at, au, l, av int32
	var aw, h, n, ax, ay, az, o, p, q, r, i, d, j, g, C, c int32
	var aA, aB, e, D, aC, E, F, aD, G, H, I, aE, aF, aG, J, aH int32
	var K, L, N, O, aI, s, aJ, P, aK, Q, R, S, T, U, V, aL int32
	var W, aM, X, Y, Z, aa, aN, aO, aP, ab, ac, ad, aQ, ae, af, ag int32
	var ah, aR, aS, aT, ai, t, aj, aU, ak, al, am, an, aV, aW, aX, ao int32
	var aY, ap, u int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if v != 0 {
		goto j
	}
k:
	o = f
	p = f
	q = f
	r = 0
g:
	i = r
	d = o
	j = p
	g = v
	C = q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch i {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
	T = 255
	U = 161
	V = g&T - U
	if base.B2i32(uint32(V) <= 93)&base.B2i32(uint32(U) < uint32((j+1)&T)) == 0 {
		goto m
	}
	ab = V*94 + j&255
	ac = ab - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	if C == 0 {
		ai = 10771984
		goto h
	}
	if uint32(ab) < 7372 {
		ai = 10743136
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aQ) < uint32(ae+af) {
		goto n
	}
	ah = ae << 2
	if ah != 0 {
		goto o
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS + aT
c:
	i = 0
	goto d
f:
	m.StepsLeft = b
	return u
i:
	ap = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	u = ap
	goto f
a:
	m.StepsLeft = b
	return 15
q:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(l) {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aw) <= uint32(av) {
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if ay != h {
		goto r
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(az)
	o = f
	p = n
	q = h
	r = 2
	goto g
j:
	w = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aq != w {
		goto q
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == k {
		u = w
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ar) < uint32(y+z) {
		goto s
	}
	B = y << 2
	if B != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + au
	goto k
s:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(A)
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, as+z<<2, x, B)
	goto u
r:
	o = n
	p = n
	q = h
	r = 1
	goto g
v:
	m.StepsLeft = b
	return 1
b:
	goto v
l:
	K = 255
	L = g & K
	N = d + 95
	if base.B2i32(L != 142)|base.B2i32(62 < uint32(N&K)) == 0 {
		goto w
	}
	if base.B2i32(L == 143)&base.B2i32(uint32(N&255) <= 93) != 0 {
		goto x
	}
	Q = g
	R = 0
	S = d
y:
	i = 2
	j = S
	g = Q
	C = R
	goto d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c) {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(aA) {
		u = 15
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= e {
		goto A
	}
	E = 255
	if base.B2i32(161 < uint32((e+1)&E))|base.B2i32(253 < uint32((e+112)&E)) == 0 {
		goto B
	}
	if uint32(l2) <= uint32(c+1) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = 1
	d = aH
	g = e
	goto d
z:
	m.StepsLeft = b
	return 0
A:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+D<<2))) = e
	goto e
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aD) < uint32(G+H) {
		goto D
	}
	I = G << 2
	if I != 0 {
		goto E
	}
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF + aG
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aE+H<<2, F, I)
	goto F
C:
	J = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	m.StepsLeft = b
	return J
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aI+O<<2))) = d&255 + 65216
	goto c
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) <= uint32(s)) {
		P = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = s + P
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		Q = d
		R = P
		S = aK
		goto y
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	goto i
m:
	if 0 <= base.I32_extend8_s(j) {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aM) < uint32(X+Y) {
		goto I
	}
	aa = X << 2
	if aa != 0 {
		goto J
	}
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO + aP
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL - 1
	goto H
I:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aN+Y<<2, W, aa)
	goto K
h:
	t = *(*int32)(unsafe.Add(a, uint32(ai+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t == 2097151 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+ao<<2))) = t
	goto c
n:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ag)
	goto a
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aR+af<<2, ad, ah)
	goto p
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aU) < uint32(ak+al) {
		goto M
	}
	an = ak << 2
	if an != 0 {
		goto N
	}
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + aX
	goto c
M:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(am)
	goto a
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aV+al<<2, aj, an)
	goto O
}
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, q, r, ac, h, s, ad, t, u, v, w, ae, af, ag, ah, x int32
	var ai, aj, ak, y, z, i, j, A, d, al, am, c, B, an, C, ao int32
	var D, ap, E, F, G, aq, ar, as, H, I, f, J, k, l, g, at int32
	var K, au, L, N, O, P, av, aw, ax, e, ay, Q, az, R, S, T int32
	var U, aA, aB, aC, V, aD, n, aE, W, aF, X, Y, Z, aa, aG, aH int32
	var aI, ab, aJ, o int32
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto g
	}
h:
	y = p
	z = 0
i:
	i = z
	j = y
	A = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = A & 255
	if uint32(J) < 160 {
		goto j
	}
	k = 193
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if uint32(f) < 127 {
		goto l
	}
	l = 65
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	g = base.I32_extend8_s(f)
	if base.B2i32(g < -3)|base.B2i32(192 < uint32((f-127)&255)) == 0 {
		goto n
	}
	e = f - l + (J-k)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if 11104 <= uint32(e) {
		goto o
	}
	if uint32(e-8836) <= 1879 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 2097151 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+ab<<2))) = n
c:
	i = 0
	goto f
e:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 15
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ah) {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ak
	z = 1
	goto i
g:
	r = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ac != r {
		goto r
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(h)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == h {
		o = r
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) < uint32(t+u) {
		goto t
	}
	w = t << 2
	if w != 0 {
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ag
	goto h
t:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(v)
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ae+u<<2, s, w)
	goto v
s:
	x = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	o = x
	goto e
w:
	m.StepsLeft = b
	return 1
d:
	goto w
x:
	i = 1
	j = H
	A = c
	goto f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(d) {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(am) <= uint32(al) {
		o = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) <= 128 {
		goto z
	}
	if uint32((c+95)&255) <= 62 {
		goto A
	}
	if base.B2i32(c == 224)|base.B2i32(uint32(c) < 160)|base.B2i32(c == 252) == 0 {
		goto B
	}
	H = d + 1
	if uint32(H) < uint32(l2) {
		goto x
	}
	I = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	m.StepsLeft = b
	return I
y:
	m.StepsLeft = b
	return 0
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+B<<2))) = c
	goto b
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ao+C<<2))) = c + 65216
	goto b
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ap) < uint32(E+F) {
		goto C
	}
	G = E << 2
	if G != 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+F<<2, D, G)
	goto E
j:
	k = 129
	goto k
l:
	l = 64
	goto m
n:
	if 0 <= g {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(L+N) {
		goto H
	}
	P = L << 2
	if P != 0 {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at - 1
	goto G
H:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(O)
	goto a
I:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+N<<2, K, P)
	goto J
o:
	if 0 <= g {
		goto K
	}
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(az) < uint32(R+S) {
		goto M
	}
	U = R << 2
	if U != 0 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto c
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay - 1
	goto L
M:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
	goto a
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+S<<2, Q, U)
	goto O
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+V<<2))) = e + 48508
	goto c
q:
	if 0 <= g {
		goto P
	}
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aF) < uint32(X+Y) {
		goto R
	}
	aa = X << 2
	if aa != 0 {
		goto S
	}
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH + aI
	goto c
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE - 1
	goto Q
R:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
S:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aG+Y<<2, W, aa)
	goto T
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, h, l, g, S, e, T, n, aM, U, V, aN, aO, W, aP int32
	var aQ, B, aR, aS, w, q, d, X, o, C, Y, aT, aU, D, aV, aW int32
	var Z, aX, aY, aZ, a0, aa, ab, ac, a1, ad, x, ae, a2, f, a3, af int32
	var E, r, y, ag, ah, a4, ai, a5, a6, j, s, a7, F, k, aj, i int32
	var z, a8, a9, ak, al, am, ba, bb, t, bc, bd, be, an, bf, bg, bh int32
	var ao, bi, G, H, ap, aq, ar, I, as, bj, bk, bl, J, bm, bn, bo int32
	var at, bp, K, au, bq, br, bs, A, bt, bu, bv, av, bw, aw, bx, by int32
	var bz, ax, bA, bB, ay, u, p, bC, az, aA, bD, aB, aC, bE, aD, aE int32
	var bF, bG, aF, aG, v, L, N, bH, bI, aH, bJ, aI, bK, bL, aJ, O int32
	var aK, P, Q, bM, R int32
	var bN, bO int64
	_, _ = aM, bt
	aL = m.G0
	c = aL - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c + 16384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = l1
	h = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = c
	l = c
	g = c
	S = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = l3
	X = g + (l-g)&-4
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(X) {
		goto v
	}
w:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aZ)
	if uint32(o) < uint32(X) {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	m.StepsLeft = b - 1
	br = Fn2481(m, g, (bq-g)>>2, c+16388)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = br
h:
	if g == c {
		R = A
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn2270(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = A
i:
	m.G0 = c + 16416
	m.StepsLeft = b
	return R
y:
	R = 2
	goto i
z:
	m.StepsLeft = b - 1
	bv = Fn2470(m, d)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	if av != 0 {
		goto A
	}
	aw = 2
B:
	switch aw&255&255 - 3 {
	case 0:
		P = l
		Q = g
		goto j
	case 1:
		goto C
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if uint32(l) < uint32(bJ) {
		goto D
	}
	m.StepsLeft = b - 1
	aI = Fn2479(m, g, c, c+16408, c+16404, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aI == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	aJ = aI
	O = bL
E:
	aK = O + 4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = aK
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	P = aK
	Q = aJ
j:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	l = P
	g = Q
	S = bM
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	T = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = T & 255
	if 0 <= T {
		goto F
	}
	if n&224 == 192 {
		goto G
	}
	if n&240 == 224 {
		goto H
	}
	if n&248 == 240 {
		goto I
	}
	w = e + 1
g:
	q = w
	d = 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = q
	if uint32(d) <= 1114111 {
		goto z
	}
	A = 12
	goto h
F:
	aM = base.B2i32(h-e <= 0)
	if h-e <= 0 {
		goto J
	}
	U = e + 1
K:
	if h-e <= 0 {
		goto L
	}
	V = n
M:
	q = U
	d = V
	goto d
J:
	U = h
	goto K
L:
	V = 2097151
	goto M
G:
	if h-e < 2 {
		w = h
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 2
	d = n<<6&1984 | aN&127
	goto d
H:
	if h-e < 3 {
		w = h
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	W = 127
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 3
	d = aO&W | (n<<12&61440 | aP&W<<6)
	goto d
I:
	if h-e < 4 {
		w = h
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	B = 127
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	q = e + 4
	d = aQ&B | (n<<18&1835008 | aR&B<<12 | aS&B<<6)
	goto d
v:
	C = o + 4
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	aT = Fn2470(m, Y)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	D = aU << 3
	if D+9995600 != 9995600 {
		goto N
	}
	if 11171 < uint32(Y-44032) {
		o = C
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if aY&36 == 0 {
		o = C
		goto f
	}
l:
	goto w
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[51]))))
	if aV&aW != 0 {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[52]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(Z) < uint32(aX) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	o = C
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	aa = 2
	ab = c + 16388
	ac = 0
	a1 = m.G0
	ad = 16
	x = a1 - ad
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 821
	ae = x + 12
	a2 = m.G0
	f = a2 - ad
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	E = ac
	r = af
	y = g
	ag = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ai = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ag, f+4, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto P
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	K = 2
n:
	au = 16
	m.G0 = f + au
	m.G0 = x + au
	A = K
	goto h
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 0
	r = j
	y = bp
	goto m
R:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		J = r
		goto o
	}
	as = r - 8
	if I == as {
		J = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, I, as, r)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bl
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	bn = Fn2469(m, l0, bm, ab)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	K = bn
	goto n
O:
	if uint32(g+(a0-g)>>(uint(aa)%32)<<(uint(aa)%32)) <= uint32(y) {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y + 4
	E = 1
	ag = ah
	goto m
a:
	m.StepsLeft = b
	return 0
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = a6
	s = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(j) {
		goto Q
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a7 != 0 {
		goto S
	}
	F = j - 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, aj, F, j+8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc == 2097151 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((t-k)>>3) < uint32(bd) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	an = Fn2469(m, l0, be, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		K = an
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	G = k
	H = k + (s - ao)
r:
	ap = G + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	j = ap
	s = H
	goto p
S:
	G = j
	H = s
	goto r
T:
	i = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(k) < uint32(i)) {
		al = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
		am = al + 8
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
		j = am
		goto p
	}
	z = i - 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if uint32(a8) <= uint32(a9) {
		i = z
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(i)))
	bO = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	*(*int64)(unsafe.Add(a, uint32(z))) = bN
	if uint32(i) < uint32(F) {
		goto U
	}
	ak = z
V:
	i = ak
	goto s
U:
	ak = i + 8
	goto V
q:
	G = t
	H = s
	goto r
k:
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = v
	P = v
	Q = aG
	goto j
C:
	if 1114110 < uint32(d) {
		u = 9394976
		goto e
	}
	if uint32(d) <= 210041 {
		goto X
	}
	if uint32(d) < 917505 {
		goto b
	}
	if uint32(d) <= 983040 {
		goto Y
	}
	if uint32(d) < 1048573 {
		goto b
	}
	ay = 9395200
	if uint32(d) < 1048577 {
		u = ay
		goto e
	}
	if uint32(d) < 1114109 {
		goto b
	}
	if d != 1114110 {
		u = ay
		goto e
	}
b:
	u = 9394976
e:
	p = u
c:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	az = bC << 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[53]))))
	if aA != 0 {
		goto Z
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = aB
	aC = aB
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if uint32(bE) < uint32(l+aD<<2) {
		goto ab
	}
	aF = l
	aG = g
ac:
	v = aF
	L = 0
	N = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if uint32(bH) <= uint32(L) {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	aH = 4
	v = v + aH
	L = L + 1
	N = N + aH
	goto ad
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[55]))))
	aw = bw
	goto B
X:
	if uint32(d) <= 83526 {
		goto ae
	}
	if uint32(d) < 90368 {
		goto b
	}
	if uint32(d) <= 101874 {
		goto af
	}
	if uint32(d) < 110576 {
		goto b
	}
	ax = 2
	bA = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32))+uint32(_consts[56])))
	p = bA<<(uint(ax)%32) + 9394976
	goto c
ae:
	if uint32(d) <= 57344 {
		goto ag
	}
	if uint32(d) < 63743 {
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[57]))))
	p = by<<2 + 9394976
	goto c
ag:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[58]))))
	p = bx<<2 + 9394976
	goto c
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[59]))))
	p = bz<<2 + 9394976
	goto c
Y:
	if uint32(d) <= 917999 {
		goto ah
	}
	if d != 983040 {
		goto b
	}
	u = 9395200
	goto e
ah:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[60]))))
	p = bB<<2 + 9394976
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = aA
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[61]))))
	aC = bD<<2 + 10080400
	goto aa
ab:
	m.StepsLeft = b - 1
	aE = Fn2479(m, g, c, c+16408, c+16404, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aE == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	aF = bG
	aG = aE
	goto ac
D:
	aJ = g
	O = l
	goto E
}
func Fn2787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, g, L, aw, B, ax, ay, N, O, az, h, z, C, D int32
	var P, aA, Q, aB, R, E, aC, aD, S, aE, aF, T, U, V, W, i int32
	var j, k, l, aG, n, X, aH, F, G, Y, Z, aa, ab, aI, H, ac int32
	var o, p, aJ, aK, aL, aM, aN, ad, ae, aO, q, aP, aQ, r, aR, aS int32
	var aT, aU, aV, af, aW, ag, ah, s, aX, aY, aZ, t, a0, a1, a2, a3 int32
	var ai, a4, aj, a5, u, a6, a7, v, a8, ak, al, a9, ba, bb, am, bc int32
	var an, bd, w, be, bf, bg, bh, bi, I, f, x, bj, bk, bl, ao, bm int32
	var ap, bn, bo, aq, bp, y, bq, br, ar, bs, bt, bu, bv int32
	var J, bw, as, K, A float64
	var at, au, av int64
	_ = aS
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-7) <= 4294967289 {
		goto t
	}
	B = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto u
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn678(m, B, N)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if O != 0 {
		h = O
		goto k
	}
	i = B
	j = 4
	k = 9
	l = N
c:
	m.StepsLeft = b - 1
	Fn661(m, k, l, 0, j, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H != 0 {
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aN&16 != 0 {
		q = 0
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	if ad != 0 {
		q = ad
		goto f
	}
	m.StepsLeft = b - 1
	ae = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ae
	q = ae
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aP&1 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	r = Fn3020(m, h+16, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r + 16
	m.StepsLeft = b - 1
	aS = Fn4346(m, e+-20, 8429118, e+-48)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aU&64 != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	af = aV - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	ag = 0
	if base.F64_lt(A, float64(0))|base.F64_ge(A, float64(1.844674407370955e+13)) == ag {
		goto w
	}
	ah = ag
x:
	if o == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aX != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4548(m, s+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
m:
	if p == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a0 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4548(m, t+8)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 6
	a3 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a3
n:
	ai = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	u = Fn798(m, h+ai, a4, 8, int32(uint32(aj)>>1)&2|aj<<3&ai, a5, ah, q, e+-32, e+-24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, q)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn1603(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ak != 0 {
		goto A
	}
	al = 8436672
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8569144, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ba&64 != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	am = bb - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if an != 0 {
		goto C
	}
D:
	if u == 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if y == 0 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bq&64 != 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	ar = br - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, y)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+64)))
	bv = bu | 16
	*(*uint16)(unsafe.Add(a, uint32(u)+64)) = uint16(bv)
	goto e
o:
	aI = *(*int32)(unsafe.Add(a, _consts[63]))
	H = Y
	ac = ab
	o = Z
	p = aa
	A = base.F64_convert_i32_s(aI)
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Y = d
	Z = F
	aa = G
	ab = l1 + 8
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	X = l1 + 8
	if R != 0 {
		Y = n
		Z = z
		aa = C
		ab = X
		goto o
	}
	if uint64(base.I64_reinterpret_f64(K)&9223372036854775807) < 9218868437227405312 {
		H = n
		ac = X
		o = z
		p = C
		A = K
		goto l
	}
	m.StepsLeft = b - 1
	Fn668(m, 4, 8478572, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
t:
	L = 1
	m.StepsLeft = b - 1
	Fn660(m, L, 6)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		i = d
		j = d
		k = L
		l = d
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
	if g == 1 {
		F = d
		G = d
		goto j
	}
	z = l0 - -64
	if uint32(g) < 3 {
		F = z
		G = d
		goto j
	}
	C = l0 + 80
	if g == 3 {
		F = z
		G = C
		goto j
	}
	D = l0 + 96
	P = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aA - P {
	case 0:
		R = P
		K = float64(0)
		goto p
	default:
	case 4:
		goto F
	}
	Q = 4
	m.StepsLeft = b - 1
	J = Fn688(m, D, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		as = J
		goto q
	}
	i = D
	j = 21
	k = 9
	l = Q
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	h = ay
	goto k
p:
	if uint32(g) < 5 {
		n = d
		goto d
	}
	E = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 4 {
		goto G
	}
	S = 5
	m.StepsLeft = b - 1
	aE = Fn685(m, E, e+-28, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto r
	}
	i = E
	j = d
	k = 9
	l = S
	goto c
q:
	R = 0
	K = as
	goto p
F:
	bw = *(*float64)(unsafe.Add(a, uint32(D)))
	as = bw
	goto q
r:
	T = 6
	if g != T {
		n = d
		goto d
	}
	U = l0 + 128
	V = 9
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if W == V {
		goto H
	}
	if W == 1 {
		n = d
		goto d
	}
	i = U
	j = 15
	k = V
	l = T
	goto c
G:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aD
	goto r
H:
	n = U
	goto d
v:
	aK = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	aL = Fn84(m, H, 8398808, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = aL
	goto f
w:
	at = base.I64_trunc_sat_f64_u(base.F64_mul(A, float64(1e+06)))
	au = 1000000
	av = base.I64_div_u_s(at, au)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = at - av*au
	ah = e + -16
	goto x
y:
	m.StepsLeft = b - 1
	Fn758(m, s, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto m
z:
	m.StepsLeft = b - 1
	Fn760(m, t)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto n
A:
	al = ak + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn4827(m, an)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
E:
	if o == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if be != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4548(m, w+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 4
	bi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bi
s:
	I = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(p == I)|base.B2i32(f == I) == I {
		goto J
	}
	if f == 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bn&64 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = bo - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	goto e
I:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn758(m, w, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto s
J:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bj != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4548(m, x+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ao
	bm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bm&64 != 0 {
		goto L
	}
	ap = 262
M:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ap
	goto b
K:
	m.StepsLeft = b - 1
	Fn761(m, x, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
L:
	ap = 6
	goto M
}
func Fn2791(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, gO, p, bq, gP, cB, gQ, gR, br, gS, gT, gU, gV, cC, cD, cE int32
	var cF, bs, W, gW, gX, cG, cH, gY, bt, gZ, cI, bu, g0, g1, cJ, g2 int32
	var g3, cK, bv, g4, g5, cL, cM, g6, X, Y, Z, aa, g7, bw, g8, f int32
	var s, g9, bx, ha, cN, x, t, hb, cO, cP, ab, A, ax, hc, ay, by int32
	var az, hd, aA, bz, aB, he, cQ, aC, bA, aD, hf, cR, B, C, ac, hg int32
	var aE, bB, hh, cS, cT, cU, cV, bC, cW, bD, L, N, aF, cX, hi, cY int32
	var cZ, ad, hj, aG, hk, c0, aH, bE, aI, hl, c1, aJ, bF, aK, hm, bG int32
	var aL, bH, aM, hn, c2, c3, D, E, ae, ho, aN, bI, hp, c4, c5, c6 int32
	var c7, bJ, c8, bK, O, P, aO, c9, hq, da, db, aP, bL, dc, dd, F int32
	var hr, e, hs, g, l, ht, u, de, bM, df, hu, dg, aQ, af, dh, hv int32
	var bN, di, dj, dk, aR, hw, dl, dm, bO, dn, hx, do, aS, ag, dp, hy int32
	var bP, dq, dr, ds, aT, hz, dt, du, bQ, dv, hA, dw, aU, ah, dx, hB int32
	var bR, dy, dz, dA, aV, hC, dB, dC, bS, dD, hD, dE, aW, ai, dF, hE int32
	var bT, dG, dH, dI, hF, dJ, hG, dK, q, y, G, bU, dL, dM, dN, dO int32
	var bV, dP, dQ, dR, bW, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, aX, aY, bX, bY, bZ, d7, d8, hH, Q, R, aj, b0 int32
	var d9, b1, ea, eb, ec, ed, ee, ef, h, hI, eg, hJ, eh, hK, ei, hL int32
	var ej, hM, ek, hN, el, hO, em, hP, hQ, en, eo, ep, n, eq, b2, er int32
	var hR, es, aZ, ak, et, hS, b3, eu, ev, ew, a0, hT, ex, ey, b4, ez int32
	var hU, eA, a1, al, eB, hV, b5, eC, eD, eE, a2, hW, eF, eG, b6, eH int32
	var hX, eI, a3, am, eJ, hY, b7, eK, eL, eM, a4, hZ, eN, eO, b8, eP int32
	var h0, eQ, a5, an, eR, h1, b9, eS, eT, eU, h2, c, H, h3, eV, h4 int32
	var i, j, h5, v, eW, ca, eX, h6, eY, a6, ao, eZ, h7, cb, e0, e1 int32
	var e2, a7, h8, e3, e4, cc, e5, h9, e6, a8, ap, e7, ia, cd, e8, e9 int32
	var fa, a9, ib, fb, fc, ce, fd, ic, fe, ba, aq, ff, id, cf, fg, fh int32
	var fi, bb, ie, fj, fk, cg, fl, ig, fm, bc, ar, fn, ih, ch, fo, fp int32
	var fq, ii, fr, ij, fs, r, z, I, ci, ft, fu, fv, fw, cj, fx, fy int32
	var fz, ck, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, bd, be, cl, cm, cn, fP, fQ, ik, S, T, as, co, fR, cp, fS int32
	var fT, fU, fV, fW, fX, k, il, fY, im, fZ, in, f0, io, f1, ip, f2 int32
	var iq, f3, ir, f4, is, it, f5, f6, f7, o, f8, cq, f9, iu, ga, bf int32
	var at, gb, iv, cr, gc, gd, ge, bg, iw, gf, gg, cs, gh, ix, gi, bh int32
	var au, gj, iy, ct, gk, gl, gm, bi, iz, gn, gp, cu, gq, iA, gr, bj int32
	var av, gs, iB, cv, gt, gu, gv, bk, iC, gw, gx, cw, gy, iD, gz, bl int32
	var aw, gA, iE, cx, gB, gC, gD, iF, d, J, iG, gE, iH, iI, iJ, bm int32
	var U, iK, iL, iM, gF, iN, gG, cy, iO, gH, iP, gI, iQ, K, iR, bn int32
	var iS, gJ, bo, gK, iT, w, iU, gL, iV, cz, gM, iW, iX, iY, cA, iZ int32
	var i0, i1, gN int32
	var bp, i2, i3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hy, hB, hE, hS, hV, hY, h1, h7, ia, id, ih, iv, iy, iB, iE
	V = 0
	gO = m.G0
	p = gO - 80
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bq-5) <= 4294967292 {
		goto H
	}
	cB = l0 + 48
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gQ == 9 {
		goto I
	}
J:
	cC = 1
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	if cD != 0 {
		goto K
	}
	cE = 9
L:
	if cD != 0 {
		goto M
	}
	cF = 14
N:
	X = cE
	Y = cB
	Z = cC
	aa = cF
i:
	m.StepsLeft = b - 1
	Fn661(m, X, Z, 0, aa, Y)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto c
	}
t:
	m.G0 = p + 80
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto c
	}
	if s != 0 {
		goto O
	}
	gJ = V
	bo = 0
P:
	gK = *(*int32)(unsafe.Add(a, uint32(p)+76))
	iT = m.G0
	w = iT - 80
	m.G0 = w
	if gK&1|bo == 0 {
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if iU == 0 {
		goto u
	}
	gL = 0
	m.StepsLeft = b - 1
	Fn2961(m, W, gL, 2, 1, 49, 8461695, gL)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto c
	}
	cA = -1
v:
	m.G0 = w + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	m.StepsLeft = b - 1
	Fn2956(m, W)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto c
	}
	goto t
w:
	g8 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	f = bw + 16
	s = g8
	goto n
H:
	m.StepsLeft = b - 1
	Fn660(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP == 0 {
		X = 1
		Y = V
		Z = V
		aa = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
x:
	bs = l0 - -64
	W = *(*int32)(unsafe.Add(a, uint32(br)+16))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gW == 6 {
		goto Q
	}
	cG = 2
	m.StepsLeft = b - 1
	cH = Fn678(m, bs, cG)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto c
	}
	if cH != 0 {
		bt = cH
		goto y
	}
	X = 9
	Y = bs
	Z = cG
	aa = 4
	goto i
I:
	gR = *(*int32)(unsafe.Add(a, _consts[65]))
	br = *(*int32)(unsafe.Add(a, uint32(cB)))
	gS = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gR == gS {
		goto x
	}
	gT = *(*int32)(unsafe.Add(a, _consts[66]))
	gU = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gT == gU {
		goto x
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto c
	}
	goto J
K:
	cE = cC
	goto L
M:
	cF = 0
	goto N
y:
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bq == 2 {
		goto R
	}
	bu = l0 + 80
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if g0 == 4 {
		goto S
	}
	cJ = 3
	m.StepsLeft = b - 1
	g2 = Fn685(m, bu, p+76, cJ)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto c
	}
	if g2 != 0 {
		goto z
	}
	X = 9
	Y = bu
	Z = cJ
	aa = 0
	goto i
Q:
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = gX
	goto y
R:
	cI = 0
	f = cI
	s = cI
	goto n
z:
	if bq != 4 {
		goto T
	}
	bv = l0 + 96
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if g4 == 6 {
		goto U
	}
	cL = 4
	m.StepsLeft = b - 1
	cM = Fn678(m, bv, cL)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto c
	}
	if cM != 0 {
		bw = cM
		goto w
	}
	X = 9
	Y = bv
	Z = cL
	aa = 4
	goto i
S:
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = g1
	goto z
T:
	cK = 0
	f = cK
	s = cK
	goto n
U:
	g5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = g5
	goto w
V:
	m.StepsLeft = b - 1
	Fn2956(m, W)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8416913, p)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto t
O:
	bx = p + 12
	ha = m.G0
	cN = 16
	x = ha - cN
	m.G0 = x
	t = p + cN
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hb == 91 {
		goto W
	}
	aG = 0
	if base.B2i32(f&3 == aG)|base.B2i32(s == aG) == aG {
		goto X
	}
	D = f
	E = s
	ae = base.B2i32(s != aG)
j:
	if ae == 0 {
		goto A
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(58 == ho)|base.B2i32(uint32(E) < 4) == 0 {
		goto Y
	}
	c8 = D
	bK = E
Z:
	if bK == 0 {
		goto A
	}
	O = c8
	P = bK
g:
	aO = O
	c9 = P
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if 58 == hq {
		goto ab
	}
	da = 1
	db = c9 - da
	if db != 0 {
		aO = aO + da
		c9 = db
		goto aa
	}
A:
	aP = 0
ac:
	if aP == 0 {
		goto B
	}
	bL = f
	dc = aP
	dd = aP + 1
ad:
	m.StepsLeft = b - 1
	F = Fn6377(m, dd, 0, 10)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto c
	}
	if 65535 < uint32(F) {
		goto B
	}
	m.StepsLeft = b - 1
	e = Fn4882(m, bL, dc-bL)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto c
	}
	g = p + 24
	l = 0
	ht = m.G0
	u = ht - 16
	switch int32(1) {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 5
	H = -1
d:
	if 0 < H {
		goto ag
	}
	i = p + 20
	j = 0
	h5 = m.G0
	v = h5 - 16
	switch j {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 5
	J = -1
e:
	if 0 < J {
		goto aj
	}
	m.StepsLeft = b - 1
	iI = Fn802(m, e, x+12, x+8)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto c
	}
	if iI == 0 {
		goto ak
	}
	gG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(gG)))
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if iO == 1 {
		goto al
	}
	gI = -1
am:
	m.StepsLeft = b - 1
	Fn801(m, gG)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto c
	}
	K = gI
f:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto c
	}
	bn = K
o:
	m.G0 = x + 16
	if bn == -1 {
		goto V
	}
	iS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = iS
	bo = t
	goto P
B:
	bn = -1
	goto o
W:
	cO = -1
	cP = 1
	ab = f + cP
	A = s - cP
	ax = 0
	if base.B2i32(ab&3 == ax)|base.B2i32(A == ax) == ax {
		goto an
	}
	B = ab
	C = A
	ac = base.B2i32(A != ax)
k:
	if ac == 0 {
		goto C
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(93 == hg)|base.B2i32(uint32(C) < 4) == 0 {
		goto ao
	}
	cW = B
	bD = C
ap:
	if bD == 0 {
		goto C
	}
	L = cW
	N = bD
h:
	aF = L
	cX = N
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if 93 == hi {
		goto ar
	}
	cY = 1
	cZ = cX - cY
	if cZ != 0 {
		aF = aF + cY
		cX = cZ
		goto aq
	}
C:
	ad = 0
as:
	if ad == 0 {
		bn = cO
		goto o
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hj != 58 {
		bn = cO
		goto o
	}
	bL = ab
	dc = ad
	dd = ad + 2
	goto ad
an:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if hc == 93 {
		goto at
	}
	ay = A - 1
	by = 0
	az = f + 2
	if base.B2i32(az&3 == by)|base.B2i32(ay == by) != 0 {
		B = az
		C = ay
		ac = base.B2i32(ay != by)
		goto k
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if hd == 93 {
		L = az
		N = ay
		goto h
	}
	aA = A - 2
	bz = 0
	gN = 3
	aB = f + gN
	if base.B2i32(aB&gN == bz)|base.B2i32(aA == bz) != 0 {
		B = aB
		C = aA
		ac = base.B2i32(aA != bz)
		goto k
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if he == 93 {
		L = aB
		N = aA
		goto h
	}
	cQ = 3
	aC = A - cQ
	bA = 0
	aD = f + 4
	if base.B2i32(aD&cQ == bA)|base.B2i32(aC == bA) != 0 {
		B = aD
		C = aC
		ac = base.B2i32(aC != bA)
		goto k
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if hf == 93 {
		L = aD
		N = aC
		goto h
	}
	cR = A - 4
	B = f + 5
	C = cR
	ac = base.B2i32(cR != 0)
	goto k
at:
	L = ab
	N = A
	goto h
ao:
	aE = B
	bB = C
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aE)))
	cS = hh ^ 1566399837
	cT = -2139062144
	if (16843008-cS|cS)&cT != cT {
		L = aE
		N = bB
		goto h
	}
	cU = 4
	cV = aE + cU
	bC = bB - cU
	if 3 < uint32(bC) {
		aE = cV
		bB = bC
		goto au
	}
	cW = cV
	bD = bC
	goto ap
ar:
	ad = aF
	goto as
X:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hk == 58 {
		goto av
	}
	c0 = 1
	aH = s - c0
	bE = 0
	aI = f + c0
	if base.B2i32(aI&3 == bE)|base.B2i32(aH == bE) != 0 {
		D = aI
		E = aH
		ae = base.B2i32(aH != bE)
		goto j
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if hl == 58 {
		O = aI
		P = aH
		goto g
	}
	c1 = 2
	aJ = s - c1
	bF = 0
	aK = f + c1
	if base.B2i32(aK&3 == bF)|base.B2i32(aJ == bF) != 0 {
		D = aK
		E = aJ
		ae = base.B2i32(aJ != bF)
		goto j
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if hm == 58 {
		O = aK
		P = aJ
		goto g
	}
	bG = 3
	aL = s - bG
	bH = 0
	aM = f + bG
	if base.B2i32(aM&bG == bH)|base.B2i32(aL == bH) != 0 {
		D = aM
		E = aL
		ae = base.B2i32(aL != bH)
		goto j
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hn == 58 {
		O = aM
		P = aL
		goto g
	}
	c2 = 4
	c3 = s - c2
	D = f + c2
	E = c3
	ae = base.B2i32(c3 != 0)
	goto j
av:
	O = f
	P = s
	goto g
Y:
	aN = D
	bI = E
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aN)))
	c4 = hp ^ 976894522
	c5 = -2139062144
	if (16843008-c4|c4)&c5 != c5 {
		O = aN
		P = bI
		goto g
	}
	c6 = 4
	c7 = aN + c6
	bJ = bI - c6
	if 3 < uint32(bJ) {
		aN = c7
		bI = bJ
		goto aw
	}
	c8 = c7
	bK = bJ
	goto Z
ab:
	aP = aO
	goto ac
a:
	H = c
	goto d
af:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dJ == 58 {
		goto ax
	}
	dK = e
ay:
	q = 0
	y = dK
	G = -1
	bU = dJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 0
	if base.B2i32(bU&255 == 58)&base.B2i32(G < dL) == dL {
		goto aA
	}
	bW = 1
	dS = 0
	*(*uint16)(unsafe.Add(a, uint32(u|q&7<<(uint(bW)%32)))) = uint16(dS)
	dT = y + bW
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dU == dS {
		goto aB
	}
	if q != 7 {
		en = dT
		eo = q
		ep = dU
		goto D
	}
aC:
	H = 0
	goto d
ae:
	de = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bM = de - 48
	if 9 < uint32(bM) {
		c = l
		goto a
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(df-48) {
		goto aD
	}
	if de == 48 {
		c = l
		goto a
	}
	hu = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	dg = 48
	aQ = hu - dg
	af = 10
	dh = bM*af + df - dg
	hv = base.B2i32(uint32(aQ) < uint32(af))
	if uint32(aQ) < uint32(af) {
		goto aE
	}
	bN = dh
aF:
	if 255 < uint32(bN) {
		c = l
		goto a
	}
	if uint32(aQ) < uint32(af) {
		goto aG
	}
	di = 2
aH:
	dj = bN
	dk = di
aI:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dj)
	aR = e + dk
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if hw != 46 {
		c = l
		goto a
	}
	dl = aR + 1
	dm = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	bO = dm - 48
	if 9 < uint32(bO) {
		c = l
		goto a
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(aR)+2)))
	if 9 < uint32(dn-48) {
		goto aJ
	}
	if dm == 48 {
		c = l
		goto a
	}
	hx = int32(*(*int8)(unsafe.Add(a, uint32(aR)+3)))
	do = 48
	aS = hx - do
	ag = 10
	dp = bO*ag + dn - do
	hy = base.B2i32(uint32(aS) < uint32(ag))
	if uint32(aS) < uint32(ag) {
		goto aK
	}
	bP = dp
aL:
	if 255 < uint32(bP) {
		c = l
		goto a
	}
	if uint32(aS) < uint32(ag) {
		goto aM
	}
	dq = 2
aN:
	dr = bP
	ds = dq
aO:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dr)
	aT = ds + dl
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hz != 46 {
		c = l
		goto a
	}
	dt = aT + 1
	du = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	bQ = du - 48
	if 9 < uint32(bQ) {
		c = l
		goto a
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(aT)+2)))
	if 9 < uint32(dv-48) {
		goto aP
	}
	if du == 48 {
		c = l
		goto a
	}
	hA = int32(*(*int8)(unsafe.Add(a, uint32(aT)+3)))
	dw = 48
	aU = hA - dw
	ah = 10
	dx = bQ*ah + dv - dw
	hB = base.B2i32(uint32(aU) < uint32(ah))
	if uint32(aU) < uint32(ah) {
		goto aQ
	}
	bR = dx
aR:
	if 255 < uint32(bR) {
		c = l
		goto a
	}
	if uint32(aU) < uint32(ah) {
		goto aS
	}
	dy = 2
aT:
	dz = bR
	dA = dy
aU:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dz)
	aV = dA + dt
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if hC != 46 {
		c = l
		goto a
	}
	dB = aV + 1
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	bS = dC - 48
	if 9 < uint32(bS) {
		c = l
		goto a
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if uint32(dD-48) <= 9 {
		goto aV
	}
	dH = 1
	dI = bS
aW:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dI)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dH+dB))))
	H = base.B2i32(hF == 0)
	goto d
aD:
	dj = bM
	dk = 1
	goto aI
aE:
	bN = aQ + dh*af
	goto aF
aG:
	di = 3
	goto aH
aJ:
	dr = bO
	ds = 1
	goto aO
aK:
	bP = aS + dp*ag
	goto aL
aM:
	dq = 3
	goto aN
aP:
	dz = bQ
	dA = 1
	goto aU
aQ:
	bR = aU + dx*ah
	goto aR
aS:
	dy = 3
	goto aT
aV:
	if dC == 48 {
		c = l
		goto a
	}
	hD = int32(*(*int8)(unsafe.Add(a, uint32(aV)+3)))
	dE = 48
	aW = hD - dE
	ai = 10
	dF = bS*ai + dD - dE
	hE = base.B2i32(uint32(aW) < uint32(ai))
	if uint32(aW) < uint32(ai) {
		goto aX
	}
	bT = dF
aY:
	if 255 < uint32(bT) {
		c = l
		goto a
	}
	if uint32(aW) < uint32(ai) {
		goto aZ
	}
	dG = 2
a0:
	dH = dG
	dI = bT
	goto aW
aX:
	bT = aW + dF*ai
	goto aY
aZ:
	dG = 3
	goto a0
ax:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hG == 58 {
		dK = e + 1
		goto ay
	}
	H = 0
	goto d
a1:
	n = 0
	eq = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	b2 = eq - 48
	if 9 < uint32(b2) {
		c = n
		goto a
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	if 9 < uint32(er-48) {
		goto a2
	}
	if eq == 48 {
		c = n
		goto a
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	es = 48
	aZ = hR - es
	ak = 10
	et = b2*ak + er - es
	hS = base.B2i32(uint32(aZ) < uint32(ak))
	if uint32(aZ) < uint32(ak) {
		goto a3
	}
	b3 = et
a4:
	if 255 < uint32(b3) {
		c = n
		goto a
	}
	if uint32(aZ) < uint32(ak) {
		goto a5
	}
	eu = 2
a6:
	ev = b3
	ew = eu
a7:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ev)
	a0 = R + ew
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hT != 46 {
		c = n
		goto a
	}
	ex = a0 + 1
	ey = int32(*(*int8)(unsafe.Add(a, uint32(ex))))
	b4 = ey - 48
	if 9 < uint32(b4) {
		c = n
		goto a
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(a0)+2)))
	if 9 < uint32(ez-48) {
		goto a8
	}
	if ey == 48 {
		c = n
		goto a
	}
	hU = int32(*(*int8)(unsafe.Add(a, uint32(a0)+3)))
	eA = 48
	a1 = hU - eA
	al = 10
	eB = b4*al + ez - eA
	hV = base.B2i32(uint32(a1) < uint32(al))
	if uint32(a1) < uint32(al) {
		goto a9
	}
	b5 = eB
ba:
	if 255 < uint32(b5) {
		c = n
		goto a
	}
	if uint32(a1) < uint32(al) {
		goto bb
	}
	eC = 2
bc:
	eD = b5
	eE = eC
bd:
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(eD)
	a2 = eE + ex
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if hW != 46 {
		c = n
		goto a
	}
	eF = a2 + 1
	eG = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	b6 = eG - 48
	if 9 < uint32(b6) {
		c = n
		goto a
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(a2)+2)))
	if 9 < uint32(eH-48) {
		goto be
	}
	if eG == 48 {
		c = n
		goto a
	}
	hX = int32(*(*int8)(unsafe.Add(a, uint32(a2)+3)))
	eI = 48
	a3 = hX - eI
	am = 10
	eJ = b6*am + eH - eI
	hY = base.B2i32(uint32(a3) < uint32(am))
	if uint32(a3) < uint32(am) {
		goto bf
	}
	b7 = eJ
bg:
	if 255 < uint32(b7) {
		c = n
		goto a
	}
	if uint32(a3) < uint32(am) {
		goto bh
	}
	eK = 2
bi:
	eL = b7
	eM = eK
bj:
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(eL)
	a4 = eM + eF
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hZ != 46 {
		c = n
		goto a
	}
	eN = a4 + 1
	eO = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	b8 = eO - 48
	if 9 < uint32(b8) {
		c = n
		goto a
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(a4)+2)))
	if uint32(eP-48) <= 9 {
		goto bk
	}
	eT = 1
	eU = b8
bl:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(eU)
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+eN))))
	c = base.B2i32(h2 == 0)
	goto a
D:
	q = q + 1
	y = en
	G = eo
	bU = ep
	goto az
bm:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	en = bX + 1
	eo = G
	ep = hQ
	goto D
p:
	if aj < 0 {
		goto q
	}
	d9 = 1
	b1 = u + aj<<(uint(d9)%32)
	ea = (Q-aj)<<(uint(d9)%32) + 2
	if ea != 0 {
		goto bn
	}
bo:
	if 6 < Q {
		goto q
	}
	eb = 1
	ec = 7 - Q
	if ec <= eb {
		goto bp
	}
	ed = ec
bq:
	ee = ed << 1
	if ee == 0 {
		goto q
	}
	base.MemoryFill(m, b1, int32(0), ee)
q:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	h = 8
	hI = ef<<(uint(h)%32) | int32(uint32(ef)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(hI)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	hJ = eg<<(uint(h)%32) | int32(uint32(eg)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(hJ)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	hK = eh<<(uint(h)%32) | int32(uint32(eh)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hK)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	hL = ei<<(uint(h)%32) | int32(uint32(ei)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(hL)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	hM = ej<<(uint(h)%32) | int32(uint32(ej)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(hM)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	hN = ek<<(uint(h)%32) | int32(uint32(ek)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(hN)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(u)+12)))
	hO = el<<(uint(h)%32) | int32(uint32(el)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(hO)
	em = int32(*(*uint16)(unsafe.Add(a, uint32(u)+14)))
	hP = em<<(uint(h)%32) | int32(uint32(em)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(hP)
	if b0 == 0 {
		goto a1
	}
	H = 1
	goto d
l:
	*(*uint16)(unsafe.Add(a, uint32(u|q&7<<1))) = uint16(aX)
	bX = y + aY
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY == 0 {
		goto br
	}
	bZ = 0
	if q == 7 {
		c = bZ
		goto a
	}
	if bY == 58 {
		goto bm
	}
	if base.B2i32(G < 0)&base.B2i32(uint32(q) <= 5)|base.B2i32(bY != 46) != 0 {
		c = bZ
		goto a
	}
	d7 = 1
	d8 = q + d7
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(u|d8&7<<(uint(d7)%32)))) = uint16(hH)
	Q = d8
	R = y
	aj = G
	b0 = bZ
	goto p
E:
	dW = 4
	dX = dV + bV<<(uint(dW)%32)
	dY = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	dZ = dY - 48
	if 10 <= uint32(dZ) {
		goto bs
	}
	d1 = dZ
bt:
	d2 = dX<<(uint(dW)%32) + d1
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	d4 = d3 - 48
	if 10 <= uint32(d4) {
		goto bu
	}
	d6 = d4
bv:
	aX = d2<<4 + d6
	aY = 4
	goto l
bw:
	dV = dR - 87
	goto E
aA:
	dM = base.I32_extend8_s(bU)
	dN = dM - 48
	if 10 <= uint32(dN) {
		goto bx
	}
	bV = dN
by:
	dP = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	dQ = dP - 48
	if uint32(dQ) < 10 {
		dV = dQ
		goto E
	}
	dR = dP | 32
	if uint32(dR-97) <= 5 {
		goto bw
	}
	aX = bV
	aY = 1
	goto l
bx:
	dO = dM | 32
	if 5 < uint32(dO-97) {
		goto aC
	}
	bV = dO - 87
	goto by
aB:
	Q = q
	R = dT
	aj = q
	b0 = bW
	goto p
bz:
	aX = d2
	aY = 3
	goto l
bA:
	aX = dX
	aY = 2
	goto l
bs:
	d0 = dY | 32
	if 5 < uint32(d0-97) {
		goto bA
	}
	d1 = d0 - 87
	goto bt
bu:
	d5 = d3 | 32
	if 5 < uint32(d5-97) {
		goto bz
	}
	d6 = d5 - 87
	goto bv
br:
	if base.B2i32(q == 7)|base.B2i32(0 <= G) != 0 {
		Q = q
		R = y
		aj = G
		b0 = 1
		goto p
	}
	H = 0
	goto d
bn:
	base.MemoryCopy(m, b1-Q<<1+14, b1, ea)
	goto bo
bp:
	ed = eb
	goto bq
a2:
	ev = b2
	ew = 1
	goto a7
a3:
	b3 = aZ + et*ak
	goto a4
a5:
	eu = 3
	goto a6
a8:
	eD = b4
	eE = 1
	goto bd
a9:
	b5 = a1 + eB*al
	goto ba
bb:
	eC = 3
	goto bc
be:
	eL = b6
	eM = 1
	goto bj
bf:
	b7 = a3 + eJ*am
	goto bg
bh:
	eK = 3
	goto bi
bk:
	if eO == 48 {
		c = n
		goto a
	}
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(a4)+3)))
	eQ = 48
	a5 = h0 - eQ
	an = 10
	eR = b8*an + eP - eQ
	h1 = base.B2i32(uint32(a5) < uint32(an))
	if uint32(a5) < uint32(an) {
		goto bB
	}
	b9 = eR
bC:
	if 255 < uint32(b9) {
		c = n
		goto a
	}
	if uint32(a5) < uint32(an) {
		goto bD
	}
	eS = 2
bE:
	eT = eS
	eU = b9
	goto bl
bB:
	b9 = a5 + eR*an
	goto bC
bD:
	eS = 3
	goto bE
ag:
	h3 = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(h3)
	eV = 8
	h4 = (F<<(uint(eV)%32) | int32(uint32(F)>>(uint(eV)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 32
	K = 0
	goto f
b:
	J = d
	goto e
ai:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fr == 58 {
		goto bF
	}
	fs = e
bG:
	r = 0
	z = fs
	I = -1
	ci = fr
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 0
	if base.B2i32(ci&255 == 58)&base.B2i32(I < ft) == ft {
		goto bI
	}
	ck = 1
	fA = 0
	*(*uint16)(unsafe.Add(a, uint32(v|r&7<<(uint(ck)%32)))) = uint16(fA)
	fB = z + ck
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fC == fA {
		goto bJ
	}
	if r != 7 {
		f5 = fB
		f6 = r
		f7 = fC
		goto F
	}
bK:
	J = 0
	goto e
ah:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ca = eW - 48
	if 9 < uint32(ca) {
		d = j
		goto b
	}
	eX = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(eX-48) {
		goto bL
	}
	if eW == 48 {
		d = j
		goto b
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	eY = 48
	a6 = h6 - eY
	ao = 10
	eZ = ca*ao + eX - eY
	h7 = base.B2i32(uint32(a6) < uint32(ao))
	if uint32(a6) < uint32(ao) {
		goto bM
	}
	cb = eZ
bN:
	if 255 < uint32(cb) {
		d = j
		goto b
	}
	if uint32(a6) < uint32(ao) {
		goto bO
	}
	e0 = 2
bP:
	e1 = cb
	e2 = e0
bQ:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e1)
	a7 = e + e2
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if h8 != 46 {
		d = j
		goto b
	}
	e3 = a7 + 1
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	cc = e4 - 48
	if 9 < uint32(cc) {
		d = j
		goto b
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(a7)+2)))
	if 9 < uint32(e5-48) {
		goto bR
	}
	if e4 == 48 {
		d = j
		goto b
	}
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(a7)+3)))
	e6 = 48
	a8 = h9 - e6
	ap = 10
	e7 = cc*ap + e5 - e6
	ia = base.B2i32(uint32(a8) < uint32(ap))
	if uint32(a8) < uint32(ap) {
		goto bS
	}
	cd = e7
bT:
	if 255 < uint32(cd) {
		d = j
		goto b
	}
	if uint32(a8) < uint32(ap) {
		goto bU
	}
	e8 = 2
bV:
	e9 = cd
	fa = e8
bW:
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(e9)
	a9 = fa + e3
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ib != 46 {
		d = j
		goto b
	}
	fb = a9 + 1
	fc = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	ce = fc - 48
	if 9 < uint32(ce) {
		d = j
		goto b
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(a9)+2)))
	if 9 < uint32(fd-48) {
		goto bX
	}
	if fc == 48 {
		d = j
		goto b
	}
	ic = int32(*(*int8)(unsafe.Add(a, uint32(a9)+3)))
	fe = 48
	ba = ic - fe
	aq = 10
	ff = ce*aq + fd - fe
	id = base.B2i32(uint32(ba) < uint32(aq))
	if uint32(ba) < uint32(aq) {
		goto bY
	}
	cf = ff
bZ:
	if 255 < uint32(cf) {
		d = j
		goto b
	}
	if uint32(ba) < uint32(aq) {
		goto b0
	}
	fg = 2
b1:
	fh = cf
	fi = fg
b2:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(fh)
	bb = fi + fb
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ie != 46 {
		d = j
		goto b
	}
	fj = bb + 1
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	cg = fk - 48
	if 9 < uint32(cg) {
		d = j
		goto b
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(bb)+2)))
	if uint32(fl-48) <= 9 {
		goto b3
	}
	fp = 1
	fq = cg
b4:
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fq)
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(fp+fj))))
	J = base.B2i32(ii == 0)
	goto e
bL:
	e1 = ca
	e2 = 1
	goto bQ
bM:
	cb = a6 + eZ*ao
	goto bN
bO:
	e0 = 3
	goto bP
bR:
	e9 = cc
	fa = 1
	goto bW
bS:
	cd = a8 + e7*ap
	goto bT
bU:
	e8 = 3
	goto bV
bX:
	fh = ce
	fi = 1
	goto b2
bY:
	cf = ba + ff*aq
	goto bZ
b0:
	fg = 3
	goto b1
b3:
	if fk == 48 {
		d = j
		goto b
	}
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bb)+3)))
	fm = 48
	bc = ig - fm
	ar = 10
	fn = cg*ar + fl - fm
	ih = base.B2i32(uint32(bc) < uint32(ar))
	if uint32(bc) < uint32(ar) {
		goto b5
	}
	ch = fn
b6:
	if 255 < uint32(ch) {
		d = j
		goto b
	}
	if uint32(bc) < uint32(ar) {
		goto b7
	}
	fo = 2
b8:
	fp = fo
	fq = ch
	goto b4
b5:
	ch = bc + fn*ar
	goto b6
b7:
	fo = 3
	goto b8
bF:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ij == 58 {
		fs = e + 1
		goto bG
	}
	J = 0
	goto e
b9:
	o = 0
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cq = f8 - 48
	if 9 < uint32(cq) {
		d = o
		goto b
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	if 9 < uint32(f9-48) {
		goto ca
	}
	if f8 == 48 {
		d = o
		goto b
	}
	iu = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	ga = 48
	bf = iu - ga
	at = 10
	gb = cq*at + f9 - ga
	iv = base.B2i32(uint32(bf) < uint32(at))
	if uint32(bf) < uint32(at) {
		goto cb
	}
	cr = gb
cc:
	if 255 < uint32(cr) {
		d = o
		goto b
	}
	if uint32(bf) < uint32(at) {
		goto cd
	}
	gc = 2
ce:
	gd = cr
	ge = gc
cf:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gd)
	bg = T + ge
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iw != 46 {
		d = o
		goto b
	}
	gf = bg + 1
	gg = int32(*(*int8)(unsafe.Add(a, uint32(gf))))
	cs = gg - 48
	if 9 < uint32(cs) {
		d = o
		goto b
	}
	gh = int32(*(*int8)(unsafe.Add(a, uint32(bg)+2)))
	if 9 < uint32(gh-48) {
		goto cg
	}
	if gg == 48 {
		d = o
		goto b
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(bg)+3)))
	gi = 48
	bh = ix - gi
	au = 10
	gj = cs*au + gh - gi
	iy = base.B2i32(uint32(bh) < uint32(au))
	if uint32(bh) < uint32(au) {
		goto ch
	}
	ct = gj
ci:
	if 255 < uint32(ct) {
		d = o
		goto b
	}
	if uint32(bh) < uint32(au) {
		goto cj
	}
	gk = 2
ck:
	gl = ct
	gm = gk
cl:
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(gl)
	bi = gm + gf
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if iz != 46 {
		d = o
		goto b
	}
	gn = bi + 1
	gp = int32(*(*int8)(unsafe.Add(a, uint32(gn))))
	cu = gp - 48
	if 9 < uint32(cu) {
		d = o
		goto b
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(bi)+2)))
	if 9 < uint32(gq-48) {
		goto cm
	}
	if gp == 48 {
		d = o
		goto b
	}
	iA = int32(*(*int8)(unsafe.Add(a, uint32(bi)+3)))
	gr = 48
	bj = iA - gr
	av = 10
	gs = cu*av + gq - gr
	iB = base.B2i32(uint32(bj) < uint32(av))
	if uint32(bj) < uint32(av) {
		goto cn
	}
	cv = gs
co:
	if 255 < uint32(cv) {
		d = o
		goto b
	}
	if uint32(bj) < uint32(av) {
		goto cp
	}
	gt = 2
cq:
	gu = cv
	gv = gt
cr:
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(gu)
	bk = gv + gn
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iC != 46 {
		d = o
		goto b
	}
	gw = bk + 1
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	cw = gx - 48
	if 9 < uint32(cw) {
		d = o
		goto b
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(bk)+2)))
	if uint32(gy-48) <= 9 {
		goto cs
	}
	gC = 1
	gD = cw
ct:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(gD)
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(gC+gw))))
	d = base.B2i32(iF == 0)
	goto b
F:
	r = r + 1
	z = f5
	I = f6
	ci = f7
	goto bH
cu:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	f5 = cl + 1
	f6 = I
	f7 = it
	goto F
r:
	if as < 0 {
		goto s
	}
	fR = 1
	cp = v + as<<(uint(fR)%32)
	fS = (S-as)<<(uint(fR)%32) + 2
	if fS != 0 {
		goto cv
	}
cw:
	if 6 < S {
		goto s
	}
	fT = 1
	fU = 7 - S
	if fU <= fT {
		goto cx
	}
	fV = fU
cy:
	fW = fV << 1
	if fW == 0 {
		goto s
	}
	base.MemoryFill(m, cp, int32(0), fW)
s:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	k = 8
	il = fX<<(uint(k)%32) | int32(uint32(fX)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(il)
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	im = fY<<(uint(k)%32) | int32(uint32(fY)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(im)
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	in = fZ<<(uint(k)%32) | int32(uint32(fZ)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(in)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	io = f0<<(uint(k)%32) | int32(uint32(f0)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(io)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	ip = f1<<(uint(k)%32) | int32(uint32(f1)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ip)
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	iq = f2<<(uint(k)%32) | int32(uint32(f2)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(iq)
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	ir = f3<<(uint(k)%32) | int32(uint32(f3)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ir)
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	is = f4<<(uint(k)%32) | int32(uint32(f4)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(is)
	if co == 0 {
		goto b9
	}
	J = 1
	goto e
m:
	*(*uint16)(unsafe.Add(a, uint32(v|r&7<<1))) = uint16(bd)
	cl = z + be
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if cm == 0 {
		goto cz
	}
	cn = 0
	if r == 7 {
		d = cn
		goto b
	}
	if cm == 58 {
		goto cu
	}
	if base.B2i32(I < 0)&base.B2i32(uint32(r) <= 5)|base.B2i32(cm != 46) != 0 {
		d = cn
		goto b
	}
	fP = 1
	fQ = r + fP
	ik = 0
	*(*uint16)(unsafe.Add(a, uint32(v|fQ&7<<(uint(fP)%32)))) = uint16(ik)
	S = fQ
	T = z
	as = I
	co = cn
	goto r
G:
	fE = 4
	fF = fD + cj<<(uint(fE)%32)
	fG = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	fH = fG - 48
	if 10 <= uint32(fH) {
		goto cA
	}
	fJ = fH
cB:
	fK = fF<<(uint(fE)%32) + fJ
	fL = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	fM = fL - 48
	if 10 <= uint32(fM) {
		goto cC
	}
	fO = fM
cD:
	bd = fK<<4 + fO
	be = 4
	goto m
cE:
	fD = fz - 87
	goto G
bI:
	fu = base.I32_extend8_s(ci)
	fv = fu - 48
	if 10 <= uint32(fv) {
		goto cF
	}
	cj = fv
cG:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	fy = fx - 48
	if uint32(fy) < 10 {
		fD = fy
		goto G
	}
	fz = fx | 32
	if uint32(fz-97) <= 5 {
		goto cE
	}
	bd = cj
	be = 1
	goto m
cF:
	fw = fu | 32
	if 5 < uint32(fw-97) {
		goto bK
	}
	cj = fw - 87
	goto cG
bJ:
	S = r
	T = fB
	as = r
	co = ck
	goto r
cH:
	bd = fK
	be = 3
	goto m
cI:
	bd = fF
	be = 2
	goto m
cA:
	fI = fG | 32
	if 5 < uint32(fI-97) {
		goto cI
	}
	fJ = fI - 87
	goto cB
cC:
	fN = fL | 32
	if 5 < uint32(fN-97) {
		goto cH
	}
	fO = fN - 87
	goto cD
cz:
	if base.B2i32(r == 7)|base.B2i32(0 <= I) != 0 {
		S = r
		T = z
		as = I
		co = 1
		goto r
	}
	J = 0
	goto e
cv:
	base.MemoryCopy(m, cp-S<<1+14, cp, fS)
	goto cw
cx:
	fV = fT
	goto cy
ca:
	gd = cq
	ge = 1
	goto cf
cb:
	cr = bf + gb*at
	goto cc
cd:
	gc = 3
	goto ce
cg:
	gl = cs
	gm = 1
	goto cl
ch:
	ct = bh + gj*au
	goto ci
cj:
	gk = 3
	goto ck
cm:
	gu = cu
	gv = 1
	goto cr
cn:
	cv = bj + gs*av
	goto co
cp:
	gt = 3
	goto cq
cs:
	if gx == 48 {
		d = o
		goto b
	}
	iD = int32(*(*int8)(unsafe.Add(a, uint32(bk)+3)))
	gz = 48
	bl = iD - gz
	aw = 10
	gA = cw*aw + gy - gz
	iE = base.B2i32(uint32(bl) < uint32(aw))
	if uint32(bl) < uint32(aw) {
		goto cJ
	}
	cx = gA
cK:
	if 255 < uint32(cx) {
		d = o
		goto b
	}
	if uint32(bl) < uint32(aw) {
		goto cL
	}
	gB = 2
cM:
	gC = gB
	gD = cx
	goto ct
cJ:
	cx = bl + gA*aw
	goto cK
cL:
	gB = 3
	goto cM
aj:
	iG = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(iG)
	gE = 8
	iH = (F<<(uint(gE)%32) | int32(uint32(F)>>(uint(gE)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(iH)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16
	K = 0
	goto f
ak:
	bm = -1
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if U == 0 {
		K = bm
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U + 16
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432317, x)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if iL&64 != 0 {
		K = bm
		goto f
	}
	iM = *(*int32)(unsafe.Add(a, uint32(U)))
	gF = iM - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = gF
	if gF != 0 {
		K = bm
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, U)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto c
	}
	K = bm
	goto f
al:
	i2 = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(t))) = i3
	gH = 8
	iP = (F<<(uint(gH)%32) | int32(uint32(F)>>(uint(gH)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(iP)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16
	gI = 0
	goto am
u:
	cz = 0
	base.MemoryFill(m, w+12, cz, int32(68))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = gK
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = gZ
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bt + 16
	gM = 8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = gJ
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = bo
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(base.B2i32(bo != cz))
	m.StepsLeft = b - 1
	iW = Fn3032(m, W, 7, cz, w+gM)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto c
	}
	if iW != 0 {
		cA = -1
		goto v
	}
	iY = *(*int32)(unsafe.Add(a, uint32(w)+72))
	cA = iY
	goto v
}
func Fn3027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, k, bd, be, r, l, bf, af, i, ag, bg, bh, bi, bj, bk, s int32
	var bl, bm, bn, bo, ah, n, bp, ai, aj, ak, bq, al, br, am, an, ao int32
	var ap, h, K, aq, L, o, N, ar, O, t, bs, bt, as, bu, at, bv int32
	var c, p, u, P, bw, v, au, bx, by, bz, av, aw, ax, ay, w, x int32
	var Q, R, az, bA, bB, bC, bD, bE, S, d, aA, aB, T, aC, y, aD int32
	var aE, bF, bG, bH, bI, z, U, bJ, bK, bL, bM, aF, aG, aH, aI, V int32
	var aJ, A, aK, aL, bN, bO, e, aM, aN, W, aO, B, aP, aQ, bP, bQ int32
	var bR, bS, f, aR, aS, X, aT, C, aU, aV, bT, bU, g, aW, aX, Y int32
	var aY, D, aZ, a0, bV, bW, bX, bY, E, Z, F, aa, bZ, b0, b1, b2 int32
	var ab, ac, a1, a2, a3, b3, G, a4, b4, b5, b6, b7, b8, H, a5, a6 int32
	var a7, a8, b9, ca, a9, cb, cc, ad, cd, q, ba, ae, I, J, ce, cf int32
	var cg, ch, j int32
	var bb int64
	bc = m.G0
	k = bc - 16
	m.G0 = k
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	F = E - Z
	if F < l1 {
		goto v
	}
w:
	j = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
e:
	j = -1
	goto b
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ba == 0 {
		j = q
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if ae == 0 {
		j = q
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(ae)))
	if I == 0 {
		j = q
		goto b
	}
	J = 0
	ce = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(I)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, ae, 8, J, J, J, ce, cf, J)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	j = q
	goto b
g:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (cd^bd)&8 == 0 {
		j = ad
		goto b
	}
	q = ad
	goto f
x:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cc + a9
	ad = 0
	goto g
h:
	ad = -1
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aa == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(bZ) <= uint32(b0-E) {
		goto i
	}
	if Z < E {
		goto y
	}
	ab = F
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ab
	ac = ab
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = a1 - ac
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(a3) <= uint32(a2) {
		goto B
	}
	G = a1 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if b4&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	b7 = Fn4887(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = b7
D:
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = H
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a6 = a5
	a7 = G - a5
	a8 = H
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	a9 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, l0, a6+a8, a7)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 0 <= a9 {
		goto x
	}
	goto h
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	m.StepsLeft = b - 1
	l = Fn4884(m, r)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if uint32(l1) < uint32(r) {
		goto F
	}
	af = r
G:
	i = k + 8
	ag = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bg&8 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if af <= bh-bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	s = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, r)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s < 0 {
		goto I
	}
	if s == 0 {
		goto j
	}
	ah = 0
	m.StepsLeft = b - 1
	n = Fn1340(m, l0, l, s, ah, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n != ai {
		goto J
	}
K:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	al = 2
	an = int32(uint32(bq)>>(uint(al)%32)) & al
L:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = 2048
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao | ap
	K = i
	L = l0 + 8
	N = ag
	O = 0
	h = K
	aq = L
	o = N
	ar = O
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == 0 {
		at = ar
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	as = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, t, h, o, 0, an)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if as != 2 {
		at = as
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	K = o
	L = t + 24
	N = h
	O = 2
	h = K
	aq = L
	o = N
	ar = O
	goto M
a:
	m.StepsLeft = b
	return 0
F:
	af = l1
	goto G
N:
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	q = -1
	goto f
O:
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto w
c:
	goto O
j:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if br&8 != 0 {
		goto P
	}
	am = 1
Q:
	an = am
	goto L
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bm != bn {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aj != 0 {
		goto R
	}
	ak = i
S:
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	goto K
R:
	ak = aj
	goto S
P:
	am = 2
	goto Q
T:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bv&-2049 | ao&ap
	switch at {
	case 0:
		goto U
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
d:
	if 0 < s {
		i = h
		ag = o
		goto H
	}
	goto c
k:
	goto T
U:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bS = bR | 520
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bS)
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto W
	}
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 0 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY == 0 {
		D = Y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Y
	D = Y
n:
	if D == 0 {
		goto Z
	}
	a0 = D
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bV
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto X
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM != 0 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aO == 0 {
		B = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	B = W
o:
	if B == 0 {
		goto ad
	}
	aQ = B
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bP
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if P == 0 {
		w = p
		x = u
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bw) <= uint32(u-p) {
		w = p
		x = u
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if v < p {
		goto ag
	}
	av = v
	aw = p
	ax = u
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	ay = aw - av
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ay
	w = ay
	x = ax
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(x-w) < uint32(Q) {
		goto ai
	}
	z = Q
	U = w
aj:
	if z != 0 {
		goto ak
	}
	aF = U
	aG = 0
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aG + aF
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 0 {
		goto am
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == 0 {
		A = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = V
	A = V
q:
	if A == 0 {
		goto an
	}
	aL = A
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bN
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
ag:
	au = p - v
	if au != 0 {
		goto aq
	}
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	av = bz
	aw = by
	ax = bx
	goto ah
aq:
	base.MemoryCopy(m, P, v+P, au)
	goto ar
ai:
	R = Q + x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bA&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	bD = Fn4887(m, az, R)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	S = bD
at:
	if S == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = S
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = bI
	U = bH
	goto aj
as:
	m.StepsLeft = b - 1
	bB = Fn4879(m, az, R)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = bB
	goto at
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto au
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC == 0 {
		y = T
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = T
	y = T
s:
	if y == 0 {
		goto av
	}
	aE = y
aw:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bF
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto r
au:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	y = aB
	goto s
av:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD == 0 {
		goto ax
	}
	aE = aD
	goto aw
ak:
	if z != 0 {
		goto ay
	}
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = bL
	aG = bM
	goto al
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, bJ+U, bK, z)
	goto az
am:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	A = aI
	goto q
an:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 0 {
		goto ap
	}
	aL = aK
	goto ao
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	B = aN
	goto o
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	goto ae
W:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aT == 0 {
		C = X
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = X
	C = X
t:
	if C == 0 {
		goto aB
	}
	aV = C
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bT
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn1343(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto V
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	C = aS
	goto t
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aU == 0 {
		goto aD
	}
	aV = aU
	goto aC
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	D = aX
	goto n
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aZ == 0 {
		goto ab
	}
	a0 = aZ
	goto aa
i:
	ac = E
	goto A
y:
	if F != 0 {
		goto aE
	}
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ab = b1 - b2
	goto z
aE:
	base.MemoryCopy(m, aa, aa+Z, F)
	goto aF
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a6 = ac
	a7 = a2
	a8 = b3
	goto E
C:
	m.StepsLeft = b - 1
	b5 = Fn4879(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	H = b5
	goto D
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, au, d, av, I, C, aw, J, ax, ay, az, aA, aB, v, aC, w int32
	var aD, K, x, aE, D, q, L, N, O, P, E, Q, R, S, F, T int32
	var U, aF, t, V, aG, aH, aI, r, aJ, W, X, l, i, e, j, aK int32
	var Y, aL, aM, Z, aN, aa, aO, ab, aP, ac, n, aQ, aR, aS, aT, s int32
	var aU, aV, aW, c, aX, aY, aZ, a0, a1, ad, a2, a3, a4, ae, a5, f int32
	var G, a6, a7, a8, a9, ba, af, bb, bc, bd, ag, o, be, bf, bg, bh int32
	var bi, bj, y, bk, bl, bm, bn, bo, bp, bq, br, ah, bs, bt, z, bu int32
	var H, bv, bw, bx, by, bz, ai, aj, bA, bB, bC, bD, ak, bE, al, am int32
	var bF, an, bG, ao, bH, bI, bJ, g, h, ap, aq, bK, p, k, bL, bM int32
	var ar, bN, u, bO, bP, as, bQ, at, A int32
	_, _, _, _, _ = a3, bn, bp, bs, bB
	B = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	if l3 != 0 {
		goto r
	}
	C = B
s:
	if l0 != 0 {
		goto t
	}
u:
	J = 0
	m.StepsLeft = b - 1
	Fn4375(m, 8389667, J)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = J
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
r:
	if l2&65536 != 0 {
		goto v
	}
	I = B
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	C = I
	goto s
v:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = av
	goto w
x:
	if l2&1 != 0 {
		goto y
	}
	l = l0
	i = B
	e = l2
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	m.StepsLeft = b - 1
	j = Fn3058(m, l, d+12, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if j == 0 {
		goto A
	}
	if e&256 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aM != 0 {
		goto j
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn2960(m, j, l4, e, 2, 1, 44, 8428694, Z)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = Z
	k = i
c:
	if k == 0 {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bL&64 != 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = bM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	if base.B2i32(l3 == 0)|p != 0 {
		A = p
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		goto B
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bO&64 != 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	as = bP - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
k:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = at
	A = at
	goto f
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aw != 0 {
		goto x
	}
	goto u
a:
	m.StepsLeft = b
	return 0
y:
	if C != 0 {
		goto C
	}
	if l0&3 == 0 {
		q = l0
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aB == 0 {
		goto D
	}
	v = l0 + 1
	if v&3 == 0 {
		q = v
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aC == 0 {
		t = v
		goto e
	}
	w = l0 + 2
	if w&3 == 0 {
		q = w
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aD == 0 {
		t = w
		goto e
	}
	K = 3
	x = l0 + K
	if x&K == 0 {
		q = x
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aE == 0 {
		t = x
		goto e
	}
	D = l0 + 4
	if D&3 != 0 {
		t = D
		goto e
	}
	q = D
d:
	L = q - 5
	N = q - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	E = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = E
		goto E
	}
	S = P
	F = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aF != 0 {
		S = U
		F = F + T
		goto F
	}
	t = U
e:
	V = t - l0
G:
	aG = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	aH = Fn1388(m, l0, V, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = aH
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if aJ != 0 {
		p = 0
		k = r
		goto c
	}
	if r != 0 {
		goto I
	}
	W = l0
J:
	if r != 0 {
		goto K
	}
	X = l2
L:
	l = W
	i = r
	e = X
	goto z
C:
	ay = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = az
	goto H
D:
	V = 0
	goto G
I:
	W = r + 16
	goto J
K:
	X = l2&-16386 | 16384
	goto L
A:
	Y = 0
	m.StepsLeft = b - 1
	Fn2957(m, 8520934, l4, e, 21, 8498468, Y)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = Y
	k = i
	goto c
j:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aO == 0 {
		goto M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	n = l2 & 2048
	if n != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	aS = Fn4881(m, ac)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = aS
O:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	c = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, aU, l1, e&-9, l3, l4)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn2966(m, s)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if a1&1 != 0 {
		goto l
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn2960(m, j, l4, e, 2, 1, 41, 8422121, ad)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn3023(m, c, 3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ap = ad
	aq = i
Q:
	m.StepsLeft = b - 1
	Fn6405(m, s)
	a = m.M
	b = m.StepsLeft
	p = ap
	k = aq
	goto c
M:
	ab = 0
	m.StepsLeft = b - 1
	Fn2960(m, j, l4, e, 2, 1, 40, 8459125, ab)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = ab
	k = i
	goto c
N:
	m.StepsLeft = b - 1
	aQ = Fn4903(m, ac)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = aQ
	goto O
R:
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	p = g
	k = h
	goto c
b:
	if n == 0 {
		goto R
	}
	ap = g
	aq = h
	goto Q
P:
	if e&8 != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn2966(m, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = 0
	h = i
	goto b
S:
	m.StepsLeft = b - 1
	Fn2965(m, s, l4, 8461374)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto T
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	ae = 0
	if base.B2i32(l3 == ae)|base.B2i32(i == ae) != 0 {
		f = i
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a5 != 0 {
		f = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	f = 0
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if G != 0 {
		goto U
	}
	if n == 0 {
		goto n
	}
V:
	m.StepsLeft = b - 1
	a6 = Fn4903(m, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = a6
W:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	if l4 == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bb|n != 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, _consts[62]))
	if l4 == bc {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3063(m, c, l4)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
h:
	if e&16 != 0 {
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if ak == 0 {
		g = c
		h = f
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bE&1 != 0 {
		g = c
		h = f
		goto b
	}
	al = 97
	m.StepsLeft = b - 1
	am = Fn6385(m, l1, al)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bF == al {
		goto Y
	}
	an = 0
Z:
	if an == 0 {
		g = c
		h = f
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bG != 0 {
		g = c
		h = f
		goto b
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	m.StepsLeft = b - 1
	bH = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, ao, 1, d+8)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		g = c
		h = f
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bJ
	g = c
	h = f
	goto b
n:
	m.StepsLeft = b - 1
	a9 = Fn4881(m, l)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = a9
	goto W
aa:
	m.StepsLeft = b - 1
	Fn4827(m, G)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto n
U:
	if n == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6405(m, G)
	a = m.M
	b = m.StepsLeft
	goto V
X:
	ag = int32(uint32(e)>>5) & 1
	o = d + 8
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if ag&2 != 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if bf == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	z = 0
i:
	switch z {
	case 0:
		g = c
		h = f
		goto b
	case 1:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn2960(m, j, l4, e, 2, 1, 6, 8432356, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bB = Fn3023(m, c, 3)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = 0
	h = f
	goto b
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(bu)+96))
	if H != 0 {
		goto ac
	}
	if n == 0 {
		goto q
	}
ad:
	m.StepsLeft = b - 1
	bv = Fn4903(m, l)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ai = bv
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+96)) = ai
	g = aj
	h = f
	goto b
o:
	z = 2
	goto i
p:
	if ag != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bi = Fn914(m, 0, 2097152)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	y = bi
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bk = Fn3049(m, c, y, -1, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bp = Fn3023(m, c, 3)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = 0
	m.StepsLeft = b - 1
	bs = Fn3042(m, br, ah, ah)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	z = 1
	goto i
af:
	m.StepsLeft = b - 1
	bg = Fn2925(m, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	y = bg
	goto ag
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	bn = Fn3023(m, bm, 3)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	z = 3
	goto i
q:
	m.StepsLeft = b - 1
	by = Fn4881(m, l)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ai = by
	goto ae
ai:
	m.StepsLeft = b - 1
	Fn4827(m, H)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto q
ac:
	if n == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn6405(m, H)
	a = m.M
	b = m.StepsLeft
	goto ad
Y:
	an = am
	goto Z
B:
	A = 0
	goto f
}
func Fn3115(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Z, b, r, p, B, n, s, e, C, D, t, f, aa, E, F int32
	var ab, ac, ad, ae, o, af, G, H, u, v, I, ag, J, ah, ai, w int32
	var K, L, h, d, g, i, q, N, k, aj, ak, x, al, am, an, ao int32
	var ap, aq, ar, as, at, l, O, P, Q, R, S, T, au, U, av, aw int32
	var ax, V, W, y, X, z, Y, ay, A, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int64
	_, _ = ab, ah
	j = 0
	Z = m.G0
	b = Z - 224
	m.G0 = b
	r = j
	p = j
	B = -1
	n = j
	s = j
	e = j
	C = j
	D = j
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B != 1 {
		goto g
	}
	h = r
	d = p
	g = n
	i = s
	q = C
	N = D
h:
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	x = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn152(m, d)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4871(m, d)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4356(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 224
	m.StepsLeft = c
	return S
a:
	ax = int32(m.ExcTag)
	aH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = c
	return 0
b:
	goto j
d:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if T&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	U = au - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	if T&128 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	av = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(av)
	m.StepsLeft = c - 1
	Fn4827(m, l)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
c:
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn157(m, d)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn152(m, d)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn4871(m, d)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = h
	O = d
	P = g
	Q = i
	R = q
	S = 0
	goto d
n:
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn4547(m, b+184)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
g:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(t)
	m.StepsLeft = c - 1
	f = Fn4873(m, l1&-8+24)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	E = f + 16
	if l1 != 0 {
		goto p
	}
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(F)
	ab = 11294984
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = c - 1
	o = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, 8460130, 2)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ac
	if o == 0 {
		l = f
		O = o
		P = n
		Q = f
		R = t
		S = -1
		goto d
	}
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(G)
	H = 11295648
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	if u == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto t
	}
u:
	H = u + 32
	goto r
p:
	base.MemoryCopy(m, E, l0, l1)
	goto q
v:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	ah = 11295584
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[70])) = w
	K = b + 12
	L = 0
	if 0|base.B2i32(K == L) == L {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto v
e:
	goto x
s:
	J = 0
	goto e
t:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I|base.B2i32(ag != 1) != 0 {
		J = I
		goto e
	}
	goto u
y:
	h = f
	d = o
	g = ai
	i = f
	q = t
	N = 0
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	goto y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	k = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn3195(m, d, b+184)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ak != 0 {
		goto n
	}
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, 8)) = 1
	goto c
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, 8)) = ao
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, 0)) = aG
	goto c
m:
	m.StepsLeft = c - 1
	Fn6405(m, l)
	a = m.M
	c = m.StepsLeft
	goto b
k:
	V = int32(aH)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 12
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(Y == z)|base.B2i32(X == z) == z {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if A != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn6208(m, y, W)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay == X {
		goto C
	}
	A = 0
D:
	goto A
C:
	A = Y
	goto D
B:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	r = aC
	p = aD
	B = A
	n = aE
	s = aB
	e = aA
	C = az
	D = W
	goto f
}
func Fn3191(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, c, d, ag, H, k, v, w, f, l, ah, ai, n, aj, g int32
	var x, o, I, ak, al, J, am, K, y, L, an, ao, N, ap, h, aq int32
	var ar, as, at, z, au, O, av, aw, ax, ay, az, aA, aB, p, aC, aD int32
	var aE, P, aF, aG, Q, aH, R, aI, aJ, S, A, T, aK, B, aL, aM int32
	var U, i, C, D, E, q, aN, aO, aP, aQ, V, aR, aS, aT, r, aU int32
	var aV, aW, W, aX, aY, X, aZ, a0, a1, a2, Y, a3, a4, a5, s, a6 int32
	var a7, a8, Z, a9, ba, bb, bc, bd, be, bf, bg, t, bh, bi, bj, aa int32
	var bk, F, bl, bm, ab, bn, bo, j, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, u, by, bz, bA, ac, bB, ad, ae, G int32
	_, _, _, _, _ = aw, aP, a1, bb, bt
	e = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 2 {
		goto o
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aM&4 != 0 {
		G = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = e
	C = 8
	D = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == i {
		ad = e
		goto k
	}
	E = l0 + D
	q = E + 56
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(i) < uint32(aO) {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = aY + C
	m.StepsLeft = b - 1
	aZ = Fn783(m, c, X-8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto r
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba == 11 {
		goto s
	}
m:
	F = E + 48
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	ab = E + 52
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if bo&2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 778
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bq
l:
	i = i + 1
	C = C + 20
	D = D + 16
	goto p
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return G
n:
	G = 0 - ae
	goto d
c:
	ae = base.B2i32(uint32(k) < uint32(H))
	goto n
k:
	G = 0 - ad
	goto d
e:
	ad = base.B2i32(uint32(i) < uint32(U))
	goto k
t:
	bt = 11295648
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn671(m, bw, k+1, 8506394, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bB == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = 11296016
f:
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = e
	v = e
	w = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == H {
		ae = e
		goto n
	}
	f = l0 + w
	l = f + 56
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+68))
	n = ai + v
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if aj != 64 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(n+8)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x&255 == 11 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aK
	if x&65280 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
b:
	k = k + 1
	v = v + 28
	w = w + 16
	goto u
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	I = o & 1
	if I != 0 {
		goto w
	}
	J = o
x:
	if J != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+36))
	y = K
	L = K & 1
z:
	if L != 0 {
		goto A
	}
	N = y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = N + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq != 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if O&65280 != 0 {
		goto D
	}
E:
	aw = 11295648
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aA = Fn3103(m, c, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aF == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = 11296016
g:
	if aA == -1 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = S
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = T
	if A&65280 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	goto b
w:
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto x
y:
	y = o
	L = I
	goto z
a:
	m.StepsLeft = b
	return 0
A:
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+y)))
	N = ao
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	*(*int32)(unsafe.Add(a, uint32(f+52))) = ar
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 1
	goto E
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
q:
	aP = 11295648
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn671(m, aS, i+1, 8506394, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW == 1 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aX == 149 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = W
	*(*int32)(unsafe.Add(a, uint32(r))) = 11296016
h:
	goto e
r:
	a1 = 11295648
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn671(m, a4, i+1, 8447710, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a6 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a8 == 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a9 == 149 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = Z
	*(*int32)(unsafe.Add(a, uint32(s))) = 11296016
i:
	goto e
s:
	bb = 11295648
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bf = Fn3103(m, c, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if bh == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if bk == 149 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aa
	*(*int32)(unsafe.Add(a, uint32(t))) = 11296016
j:
	if bf == -1 {
		goto e
	}
	goto m
	goto m
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, f, aD, x, aE, aF, p, U, V, aG, aH, c, aI, W, aJ, X int32
	var e, Y, aK, aL, r, aM, s, aN, aO, j, aP, y, aQ, aR, d, z int32
	var aS, aT, aU, aV, k, Z, aW, aX, aa, ab, aY, A, B, ac, aZ, ad int32
	var C, ae, t, u, a0, af, a1, a2, ag, D, ah, E, F, ai, a3, a4 int32
	var a5, aj, ak, a6, a7, G, al, a8, l, a9, ba, bb, bc, H, bd, be int32
	var I, am, bf, J, bg, an, bh, bi, bj, ao, K, L, bk, bl, bm, g int32
	var bn, bo, N, bp, bq, br, bs, bt, ap, bu, O, bv, h, bw, bx, v int32
	var P, by, aq, bz, q, bA, Q, bB, bC, R, ar, bD, n, bE, bF, bG int32
	var bH, as, bI, bJ, bK, bL, bM, bN, i, bO, at, au, av, aw, bP, S int32
	var ax, bQ, w, bR, ay, bS, o, bT, az, bU, bV, bW, bX, T, bY, aA int32
	var bZ, aB, b0, b1, b2 int32
	var b3 int64
	_, _ = aU, ba
	aC = m.G0
	f = aC - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aE == 12 {
		goto r
	}
	p = x
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aG == 0 {
		goto t
	}
	c = V
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch aI - 8 {
	case 0:
		X = p
		goto e
	default:
	case 2:
		goto v
	}
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, p, bi, l1, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
x:
	i = 11295328
f:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	at = 0
	if base.B2i32(bO == at)|base.B2i32(i == at) != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if au&65280 == 0 {
		w = i
		goto g
	}
	if au&255 == 10 {
		goto y
	}
	S = i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bQ + 1
	w = S
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bR
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(ay))) = b3
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az == 0 {
		goto A
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bV&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, o)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
d:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = l0 + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if bY == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn4546(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return b2 + 56
r:
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	p = aF
	goto s
t:
	m.StepsLeft = b - 1
	Fn3171(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		c = 11295328
		goto u
	}
a:
	m.StepsLeft = b
	return 0
c:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bG == 10 {
		goto B
	}
	as = c
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bF, as, bI+bJ)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = bM
	goto f
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bn == 0 {
		h = g
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bo == 10 {
		goto D
	}
	O = g
E:
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bv
	h = O
j:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw == 10 {
		goto F
	}
	v = c
G:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	by = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if aq&65280 == 0 {
		q = h
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bz + 1
	q = h
k:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + bC
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if ar&65280 == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
	goto b
l:
	L = ao + e
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bk == 0 {
		n = e
		goto c
	}
	if K == 0 {
		g = L
		goto i
	}
	m.StepsLeft = b - 1
	bl = Fn3390(m, K, L, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	i = bl
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aK + aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y != aM {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto H
	}
	if s < 0 {
		goto I
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if bg&33554431 != 0 {
		goto J
	}
	an = 0
K:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = bh
	K = an
	goto l
v:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if aJ != 8 {
		goto w
	}
	X = W + 8
	goto e
H:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = s
	K = aN
	goto l
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aP) {
		goto L
	}
	d = e
	z = Y
M:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if aS != 0 {
		goto m
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aT&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto N
	}
O:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	if a3 != 0 {
		n = d
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a4&128 == 0 {
		n = d
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a5 == 10 {
		goto P
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 == 0 {
		l = c
		goto n
	}
	G = c
Q:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
	l = G
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	ba = Fn4439(m, a9, j, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + be
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if am&65280 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	goto b
L:
	m.StepsLeft = b - 1
	y = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if y == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = y
	z = aR
	goto M
N:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Z) {
		goto R
	}
	A = k
S:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(ac|aZ)<<2)))
	if ad == -1 {
		goto o
	}
	C = ad + B
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == j {
		E = C
		goto p
	}
	t = C
	u = ae
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(a0 != ac) != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if af != a1 {
		goto q
	}
	m.StepsLeft = b - 1
	a2 = Fn6380(m, u+16, j+16, af)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		E = t
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag == -1 {
		goto o
	}
	D = ag + B
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != j {
		t = D
		u = ah
		goto T
	}
	E = D
p:
	F = E
U:
	if F != 0 {
		g = F
		goto i
	}
	goto O
R:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aW&64 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z - 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = aX
W:
	m.StepsLeft = b - 1
	ab = Fn4433(m, aa)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	A = ab
	goto S
V:
	aa = k
	goto W
o:
	F = 0
	goto U
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = aj + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if a6 != 0 {
		G = ak
		goto Q
	}
	l = ak
	goto n
J:
	an = J
	goto K
D:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bp != 0 {
		goto X
	}
	ap = N + 8
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bu == 0 {
		h = ap
		goto j
	}
	O = ap
	goto E
X:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	bs = Fn3174(m, g, c, 8, int32(uint32(br)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = bs
	goto k
F:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bx + 8
	goto G
B:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bH + 8
	goto C
y:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = av + 8
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bP == 0 {
		w = aw
		goto g
	}
	S = aw
	goto z
A:
	m.StepsLeft = b - 1
	Fn4546(m, o)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, k, al, l, am, an, c, d, p, ao, x, ap, y, aq, ar, z int32
	var r, as, A, at, B, au, av, C, D, aw, E, ax, F, h, ay, az int32
	var G, aA, H, I, aB, J, aC, aD, K, L, i, aE, N, s, aF, O int32
	var aG, P, aH, aI, Q, aJ, aK, aL, R, q, aM, aN, n, aO, aP, aQ int32
	var aR, e, aS, o, aT, aU, aV, aW, f, S, aX, T, aY, U, aZ, a0 int32
	var V, W, a1, X, a2, Y, a3, a4, Z, aa, j, a5, ab, t, a6, ac int32
	var a7, a8, a9, ad, ba, bb, ae, bc, bd, be, af, u, bf, bg, v, bh int32
	var ag, bi, ah, bj, bk, bl, w, bm, ai, bn, aj, bo, bp, bq, g int32
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if am != 6 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an != 6 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = D & aw & 512
	if D&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto f
	}
	F = p + r
	m.StepsLeft = b - 1
	h = Fn4877(m, d, 1, F, 24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = az & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aA + 1
	if H != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G | E
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aB
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		g = l1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		q = c
		goto d
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aQ = Fn4570(m, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = aQ
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aS == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	aV = Fn4570(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aV
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto u
	}
	aa = S + W
	m.StepsLeft = b - 1
	j = Fn4873(m, aa&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ab = j + 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = a6 + 1
	if ac != 0 {
		goto x
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a7&a8&512 | 22
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bd&64 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	af = be - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto c
	}
	u = f
j:
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bh == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bm == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
l:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bq
	goto b
d:
	m.StepsLeft = b - 1
	Fn4827(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = l1
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ao
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto z
	}
	y = 262
A:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		g = l1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		q = d
		goto d
	}
	g = l1
	goto b
z:
	y = 6
	goto A
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + as
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&64 != 0 {
		goto B
	}
	B = 262
C:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		g = l1
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		q = c
		goto d
	}
	g = l1
	goto b
B:
	B = 6
	goto C
f:
	L = p + r
	m.StepsLeft = b - 1
	i = Fn4873(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	N = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aF + 1
	if O != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E | 22
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH&64 != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		g = l1
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = l1
		goto b
	}
	q = c
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	I = 16
	base.MemoryCopy(m, h+p+I, c+I, H)
	goto q
D:
	base.MemoryCopy(m, N, d+16, s)
	goto E
F:
	base.MemoryCopy(m, N+s, c+16, O)
	goto G
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aO&64 != 0 {
		e = n
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aT&64 != 0 {
		f = o
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	f = o
	goto h
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aX
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY&64 != 0 {
		goto H
	}
	U = 262
I:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		u = e
		goto j
	}
	goto c
H:
	U = 6
	goto I
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = l0 + a1
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2&64 != 0 {
		goto J
	}
	Y = 262
K:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Y
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		u = f
		goto j
	}
	goto c
J:
	Y = 6
	goto K
v:
	base.MemoryCopy(m, ab, e+16, t)
	goto w
x:
	base.MemoryCopy(m, ab+t, f+16, ac)
	goto y
}
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, f, c, d, aq, s, ar, as, z, A, at, au, B, av, C, p int32
	var aw, D, ax, ay, az, aA, aB, aC, E, F, j, aD, t, q, k, aE int32
	var aF, G, aG, aH, H, u, I, aI, J, l, K, L, N, O, P, Q int32
	var R, S, T, aJ, U, v, V, W, w, aK, aL, X, Y, aM, Z, aN int32
	var aO, aP, aa, aQ, ab, aR, aS, aT, ac, n, ad, aU, ae, aV, af, aW int32
	var aX, ag, aY, aZ, a0, a1, g, a2, ah, a3, ai, a4, aj, a5, ak, al int32
	var a6, h, i, a7, o, a8, am, a9, ba, bb, bc, bd, e, x, be, bf int32
	var bg, an, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, y int32
	var bu, ao, r int32
	var bv int64
	_, _, _, _, _ = bd, bi, bk, bo, bq
	ap = m.G0
	f = ap - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&536872960 == 0 {
		goto h
	}
	if s&2048 != 0 {
		goto l
	}
	z = s
m:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A|base.B2i32(z&536870912 == 0) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3150(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	B = au
o:
	if B == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if av&64 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = C - 48
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	D = aw - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if D == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C-44)))
	if ay&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac != 0 {
		goto t
	}
u:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aY&8 != 0 {
		goto v
	}
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a1 == 0 {
		h = l0
		i = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai == 26 {
		goto y
	}
	ak = g
	al = ai
z:
	if al&-1008 != 0 {
		h = l0
		i = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = l0
	i = l1
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a7&32 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ba&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bc&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = c
e:
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if bt != 0 {
		goto C
	}
	r = i + 28
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return r
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	if aa != 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ab = aQ
F:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aS == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	goto s
l:
	m.StepsLeft = b - 1
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(d)+4))
		z = as
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	B = A
	goto o
p:
	m.StepsLeft = b - 1
	Fn4270(m, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aD) < uint32(j) {
		goto I
	}
	if F&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + j*28
g:
	U = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(j) < uint32(U) {
		goto J
	}
K:
	w = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if w&1 != 0 {
		goto L
	}
	X = w
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	Y = *(*int32)(unsafe.Add(a, _consts[77]))
	if Y == 1718 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO | 131072
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = Z
	i = aN
	goto b
I:
	if F&262144 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aE&1 == 0 {
		goto O
	}
P:
	G = t << 4
	aG = *(*int32)(unsafe.Add(a, uint32(q)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+60))
	H = aG + aH
	if k == H {
		goto Q
	}
	l = c + G
	K = 0
	L = k - t
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + (H-k)<<4
	O = 40
	P = l + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = Q
	R = 32
	bv = *(*int64)(unsafe.Add(a, uint32(l+R)))
	*(*int64)(unsafe.Add(a, uint32(N+R))) = bv
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	S = K | Q
	T = L + 1
	if T != 0 {
		l = l - 16
		K = S
		L = T
		goto R
	}
	if S&65280 == 0 {
		goto i
	}
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ | 524288
i:
	goto g
O:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + k*28
	goto P
Q:
	u = c + G + 41
	I = k - t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI != 0 {
		goto S
	}
	J = I + 1
	if J != 0 {
		u = u - 16
		I = J
		goto T
	}
	goto i
J:
	v = j<<4 + c + 56
	V = j - U
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	W = V + 1
	if W != 0 {
		v = v + 16
		V = W
		goto U
	}
	goto K
L:
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	X = aL
	goto M
N:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aM | 1
	goto f
E:
	ab = aa
	goto F
G:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto H
t:
	n = c + 48
	ad = ac
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aU == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	ag = ad - 1
	if ag != 0 {
		n = n + 16
		ad = ag
		goto V
	}
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = l0
	i = l1
	goto b
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if a4&2 == 0 {
		h = l0
		i = l1
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = a5
	goto z
A:
	m.StepsLeft = b - 1
	Fn4270(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
B:
	bd = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[74])) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[79])) = bf
	*(*int32)(unsafe.Add(a, _consts[78])) = x
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = bg - e
	if an == 16384 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, _consts[80]))
	if 31 < uint32(bm) {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, _consts[81]))
	if an == bn {
		bo = 11296748
		bp = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
		*(*int32)(unsafe.Add(a, _consts[82])) = e
		bq = 11296752
		br = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = br + 1
		goto e
	}
k:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
W:
	bh = *(*int32)(unsafe.Add(a, _consts[83]))
	if 31 < uint32(bh) {
		goto k
	}
	bi = 11296756
	bj = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int32)(unsafe.Add(a, _consts[84])) = e
	bk = 11296760
	bl = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bl + 1
	goto e
C:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if bu == 149 {
		r = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = y
	ao = 11296016
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	r = ao
	goto f
}
func Fn3624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, c, R, S, T, h, U, t, V, u, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, k, al, am, l int32
	var v, an, ao, ap, aq, ar, as, w, at, au, av, x, aw, y, ax, ay int32
	var az, z, n, aA, o, aB, aC, d, A, aD, aE, aF, aG, B, aH, aI int32
	var aJ, C, aK, g, aL, D, f, aM, aN, E, F, aO, p, aP, G, aQ int32
	var H, aR, aS, aT, aU, aV, aW, aX, aY, e, q, aZ, a0, a1, I, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, J int32
	var bi, bj, r, bk, K, bl, L, bm, bn, bo, bp, bq, s, br, N, bs int32
	var O, bt, bu, bv, bw int32
	_, _, _, _, _ = aY, a3, a5, a9, bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3621(m, l0+P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if S != 0 {
		goto m
	}
	switch c + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ag != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ah != 62 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ai != 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	if aj != 1718 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + am
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
f:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bs - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bv + 28
a:
	m.StepsLeft = b
	return 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bw
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	if uint32(c-1) <= 4294967293 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto d
p:
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 2
	goto b
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	goto b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto r
	}
	w = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = av + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aw & 776
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay != 1 {
		goto t
	}
	z = x
u:
	n = z << 4
	aA = *(*int32)(unsafe.Add(a, _consts[79]))
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(aA-o) < uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = o + n
	d = o
	A = y | 1114112
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aD&16 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aF = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = aF
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		f = C
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn4873(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		f = g
		goto i
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
i:
	if f&1 != 0 {
		goto B
	}
	E = f
C:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[2])) = d
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	if F == 1718 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV | 131072
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aX&4 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = d
e:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if bh == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if bi != 149 {
		goto F
	}
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bl - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bo&6 == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bp)+8)) = 0
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + as
	goto s
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = az + x
	goto u
v:
	m.StepsLeft = b - 1
	aB = Fn3126(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	A = y | 1376256
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn3123(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+f)))
	E = aN
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aP == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
k:
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b
	return aU | 1
E:
	aY = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[74])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[79])) = a0
	*(*int32)(unsafe.Add(a, _consts[78])) = q
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a1 - e
	if I == 16384 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	if 31 < uint32(a7) {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if I == a8 {
		a9 = 11296748
		ba = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
		*(*int32)(unsafe.Add(a, _consts[82])) = e
		bb = 11296752
		bc = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = bc + 1
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[83]))
	if 31 < uint32(a2) {
		goto l
	}
	a3 = 11296756
	a4 = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, _consts[84])) = e
	a5 = 11296760
	a6 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = a6 + 1
	goto e
F:
	*(*int32)(unsafe.Add(a, _consts[26])) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11296016
	goto G
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, c, aa, l, F, G, av, aw, ax, ay, az, j, x, aA int32
	var aB, aC, aD, h, aE, aF, aG, aH, ab, H, aI, aJ, e, aK, aL, aM int32
	var aN, I, J, aO, K, aP, aQ, y, L, aR, aS, aT, z, aU, aV, aW int32
	var t, aX, ac, aY, aZ, n, a0, a1, a2, a3, a4, ad, a5, a6, a7, a8 int32
	var k, u, a9, ba, bb, bc, bd, o, g, ae, be, bf, p, bg, bh, i int32
	var N, O, bi, A, af, v, bj, P, Q, ag, ah, q, B, bk, bl, ai int32
	var r, bm, bn, bo, bp, bq, f, aj, br, bs, R, S, bt, ak, T, al int32
	var C, D, bu, am, bv, bw, an, U, ao, V, W, bx, by, s, bz, bA int32
	var bB, ap, bC, aq, bD, ar, as, E, bE, bF, X, bG, Y, bH, bI, Z int32
	var w int32
	var bJ int64
	_, _ = aB, br
	at = m.G0
	d = at - 48
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + au
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aa - 7 {
	case 0:
		k = l0
		goto k
	default:
		j = l0
		x = aa
	case 3:
		goto w
	}
x:
	switch x - 6 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if uint32(x) <= 2 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 == 0 {
		goto B
	}
	p = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bg - 4 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	m.StepsLeft = b - 1
	bn = Fn3167(m, g, p, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	switch bn - 4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a9) < 2 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	ba = Fn4433(m, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bc&64 != 0 {
		o = k
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bd - 1
	o = k
	goto c
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if G == 7 {
		k = F
		goto k
	}
	if 2 < uint32(G) {
		j = F
		x = G
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if av == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aw = Fn3168(m, l)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
J:
	m.StepsLeft = b - 1
	ay = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
		o = F
		goto c
	}
a:
	m.StepsLeft = b
	return
z:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	if l1 == 0 {
		goto l
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 11295328
m:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	m.StepsLeft = b - 1
	e = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, H, 2, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e == 11295328 {
		goto K
	}
	if e == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU != 1 {
		t = e
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(e))) = bJ
	m.StepsLeft = b - 1
	Fn4869(m, z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = e
g:
	if t == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
h:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aB = Fn4252(m, l1, 2, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3147(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
M:
	m.StepsLeft = b - 1
	Fn3370(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto N
l:
	if l2 != 1 {
		H = l1
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aH == 1 {
		goto O
	}
	ab = 0
P:
	H = l1 + ab
	goto m
O:
	ab = 16
	goto P
K:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411189, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
L:
	if I == 0 {
		goto n
	}
	if e == c {
		y = e
		L = I
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if K&65280 == 0 {
		y = c
		L = K
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = c
	L = aQ
o:
	if L&255 == 8 {
		t = y
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411189, d+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	t = y
	goto g
A:
	if x == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	n = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	if a1 != 2 {
		o = j
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		o = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, n)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l1 == 0 {
		goto p
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a6 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
Q:
	m.StepsLeft = b - 1
	Fn3165(m, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto b
B:
	m.StepsLeft = b - 1
	ae = Fn4451(m, g, 11295328)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		w = ae
		goto e
	}
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
q:
	if Z != 0 {
		w = Z
		goto e
	}
	goto I
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bz&4 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = aq + (bD|s)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		goto U
	}
	E = as + aq
	bE = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if s == bE {
		goto V
	}
r:
	ar = E + 12
	goto T
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj == 0 {
		goto W
	}
	R = aj
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(S+(bt|R)<<2)))
	if ak == -1 {
		goto s
	}
	T = ak + S
	al = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if al == f {
		V = T
		goto t
	}
	C = T
	D = al
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(bu != R) != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != bv {
		goto u
	}
	m.StepsLeft = b - 1
	bw = Fn6380(m, D+16, f+16, am)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		V = C
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if an == -1 {
		goto s
	}
	U = an + S
	ao = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if ao != f {
		C = U
		D = ao
		goto Y
	}
	V = U
t:
	W = V
Z:
	if W != 0 {
		w = W
		goto e
	}
	m.StepsLeft = b - 1
	bx = Fn3156(m, g, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = bx
	goto q
F:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bm + 8
	goto C
E:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < N {
		f = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N <= 47 {
		goto aa
	}
ab:
	A = i + 16
	af = d + 44
	v = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	P = base.B2i32(bj == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(A+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	ag = O - P
	ah = 10
	if base.B2i32(ah < ag)|base.B2i32(ag == ah)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	B = P + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	if O == B {
		goto ad
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	ai = (bl - 48) & 255
	if 9 < uint32(ai) {
		r = v
		goto d
	}
	q = q*10 + ai
	B = B + 1
	goto ac
D:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bh
	goto i
aa:
	if N != 45 {
		f = i
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bi-58)&255) < 246 {
		f = i
		goto f
	}
	goto ab
ae:
	if r != 0 {
		goto i
	}
	f = i
	goto f
d:
	goto ae
ad:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 45 {
		goto af
	}
	if q < 0 {
		r = v
		goto d
	}
ag:
	r = 1
	goto d
af:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0 - q
	goto ag
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bq
	goto i
H:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = bp
	goto f
W:
	m.StepsLeft = b - 1
	br = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = bs
	goto X
s:
	W = 0
	goto Z
j:
	m.StepsLeft = b - 1
	bH = Fn3154(m, g, Y)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Z = bH
	goto q
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bA) <= uint32(s) {
		Y = s
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = bB + s<<4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bC == 0 {
		Y = s
		goto j
	}
	w = ap
	goto e
ah:
	if X != 0 {
		w = X
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = bG
	goto j
v:
	goto ah
U:
	X = 0
	goto v
V:
	bF = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bF == 0 {
		X = E
		goto v
	}
	goto r
	goto r
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, l, ao, p, C, D, ap, c, q, E, aq, d, F, G, ar, f int32
	var as, at, H, i, I, au, J, av, h, aw, K, ax, ay, az, aA, r int32
	var aB, aC, aD, aE, s, aF, L, aG, N, aH, aI, t, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, u, aS, O, aT, P, aU, aV, Q, aW, g, aX int32
	var aY, R, j, S, aZ, T, a0, v, k, U, a1, a2, a3, V, a4, a5 int32
	var a6, a7, n, a8, a9, W, ba, bb, bc, bd, w, be, X, bf, Y, bg int32
	var bh, bi, Z, bj, bk, bl, bm, bn, x, bo, aa, bp, ab, bq, br, bs int32
	var bt, bu, bv, y, bw, ac, bx, ad, by, bz, bA, ae, bB, af, ag, bC int32
	var ah, z, bD, bE, bF, bG, ai, o, bH, bI, aj, bJ, bK, A, bL, ak int32
	var bM, al, bN, bO, bP, am, bQ, B, bR, bS, bT, e int32
	var bU, bV, bW, bX int64
	_ = aM
	an = m.G0
	l = an - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto o
	}
	c = p
	q = C
p:
	if q&255 == 10 {
		goto q
	}
	d = c
	F = q
r:
	switch F&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af == 10 {
		goto u
	}
	ah = d
	z = af
v:
	switch z {
	case 0:
		ai = 8463158
		goto e
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	bG = Fn656(m, z)
	a = m.M
	b = m.StepsLeft
	o = bG
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, l)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = aj
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+12)) = -1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bL == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bM - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	if bP != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bQ != 1 {
		e = am
		goto b
	}
	B = am
g:
	m.StepsLeft = b - 1
	bR = Fn3194(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
o:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	c = D
	q = ap
	goto p
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bT
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	if aK == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bt = Fn3647(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bw == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4546(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
h:
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	if bA != 0 {
		goto c
	}
	if bt != 0 {
		goto A
	}
	e = l1 + 28
	goto b
s:
	if c != d {
		goto B
	}
	m.StepsLeft = b - 1
	f = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	H = f
	i = f + 8
	I = 2
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = bV
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aw) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	K = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		r = K
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aA
i:
	m.StepsLeft = b - 1
	aB = Fn4429(m, r, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	e = l1 + 28
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	d = E + 8
	F = aq
	goto r
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	i = d
	I = ar + 1
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	r = h
	goto i
z:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(aL) < 1073741824 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn4279(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO == 0 {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP&6 != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
k:
	if c != d {
		goto G
	}
	m.StepsLeft = b - 1
	g = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	R = g
	j = g + 8
	S = 2
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(T))) = bX
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) < 2 {
		n = v
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a1&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	V = a3
J:
	m.StepsLeft = b - 1
	a4 = Fn4433(m, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	n = a7
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	m.StepsLeft = b - 1
	W = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bk = Fn4429(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+12)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bo == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bs + 28
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Q
	j = d
	S = aW + 1
	goto H
I:
	V = k
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+12)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if be == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if bi != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bj == 1 {
		B = Z
		goto g
	}
	e = Z
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bB == 1 {
		B = ae
		goto g
	}
	e = ae
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	z = bC
	goto v
e:
	o = ai
	goto d
x:
	ai = 8477279
	goto e
w:
	o = 8481381
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	o = bF + 16
	goto d
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g, c, d, ax, s, ay, t, az, aA, E, F, G, aB, aC, u int32
	var H, aD, aE, I, aF, aG, aH, J, K, h, aI, v, n, i, aJ, aK int32
	var L, aL, aM, N, w, O, aN, P, j, Q, R, S, T, U, V, W int32
	var X, Y, aO, aP, Z, x, aa, ab, y, aQ, aR, ac, aS, z, aT, o int32
	var aU, aV, ad, aW, ae, aX, af, aY, aZ, a0, a1, k, A, a2, p, a3 int32
	var a4, ag, a5, ah, a6, ai, a7, a8, a9, ba, bb, bc, aj, bd, be, bf int32
	var q, ak, l, al, bg, am, bh, an, bi, bj, ao, B, bk, bl, bm, e int32
	var C, bn, bo, bp, ap, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, f, bE, aq, bF, ar, bG, as, bH, at, au, bI, bJ, D int32
	var bK, av, r int32
	var bL int64
	_, _, _, _, _ = bm, br, bt, bx, bz
	aw = m.G0
	g = aw - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay != 0 {
		goto m
	}
	t = 536870912
n:
	if s&(t|2048) == 0 {
		goto g
	}
	if s&2048 != 0 {
		goto o
	}
	E = s
p:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = 0
	if F|base.B2i32(E&t == G) == G {
		goto q
	}
	u = F
r:
	if u == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 != 0 {
		goto s
	}
	I = H
t:
	if I&255 != 0 {
		q = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	q = g
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto u
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B&134479872 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = c
c:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bC != 0 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bD == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = bE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar == 26 {
		goto y
	}
	at = f
	au = ar
z:
	if au&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, at)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
b:
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if bJ != 0 {
		goto A
	}
	r = l1 + 28
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aF == 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 != 0 {
		goto C
	}
	k = g
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if a2&260 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if p == 0 {
		goto e
	}
	if p&1 != 0 {
		goto E
	}
	ag = p
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a5 == 1 {
		goto G
	}
	ah = 11200352
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ag + a6<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a7 == 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn140(m, c, ai)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	if bb == c {
		goto I
	}
J:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if be == 1 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	q = k
	goto h
m:
	t = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
		E = aA
		goto p
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn3150(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	u = aC
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	I = aE
	goto t
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG != 0 {
		goto M
	}
	J = 0
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	K = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aI) < uint32(h) {
		goto O
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aP&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + h*28
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(h) < uint32(Z) {
		goto P
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y&1 != 0 {
		goto R
	}
	ac = y
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if aT&260 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if o == 0 {
		goto f
	}
	if o&1 != 0 {
		goto T
	}
	ad = o
U:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aW == 1 {
		goto V
	}
	ae = 11200352
W:
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ad + aX<<2
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	if aY == 3 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn140(m, c, af)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	r = aS | 1
	goto d
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aH
	goto N
O:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aJ&1 == 0 {
		goto X
	}
Y:
	L = v << 4
	aL = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+60))
	N = aL + aM
	if i == N {
		goto Z
	}
	j = c + L
	Q = 0
	R = i - v
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = j + (N-i)<<4
	T = 40
	U = j + T
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S+T))) = V
	W = 32
	bL = *(*int64)(unsafe.Add(a, uint32(j+W)))
	*(*int64)(unsafe.Add(a, uint32(S+W))) = bL
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	X = Q | V
	Y = R + 1
	if Y != 0 {
		j = j - 16
		Q = X
		R = Y
		goto aa
	}
	if X&65280 == 0 {
		goto j
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO | 524288
j:
	goto i
X:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + i*28
	goto Y
Z:
	w = c + L + 41
	O = i - v
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aN != 0 {
		goto ab
	}
	P = O + 1
	if P != 0 {
		w = w - 16
		O = P
		goto ac
	}
	goto j
P:
	x = h<<4 + c + 56
	aa = h - Z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ab = aa + 1
	if ab != 0 {
		x = x + 16
		aa = ab
		goto ad
	}
	goto Q
R:
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y)))
	ac = aR
	goto S
T:
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+o)))
	ad = aV
	goto U
V:
	ae = 11200356
	goto W
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + a1
	goto D
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+p)))
	ag = a4
	goto F
G:
	ah = 11200356
	goto H
I:
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	if bc != 0 {
		goto ae
	}
	aj = k
af:
	m.StepsLeft = b - 1
	Fn144(m, c, aj)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto J
ae:
	aj = 0
	goto af
K:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
u:
	l = c + 48
	al = ak
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bg == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bh - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	ao = al - 1
	if ao != 0 {
		l = l + 16
		al = ao
		goto ag
	}
	goto v
w:
	if B&134217728 != 0 {
		goto ah
	}
ai:
	if B&262144 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	goto c
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto ai
aj:
	bm = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[74])) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, _consts[79])) = bo
	*(*int32)(unsafe.Add(a, _consts[78])) = C
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = bp - e
	if ap == 16384 {
		goto ak
	}
	bv = *(*int32)(unsafe.Add(a, _consts[80]))
	if 31 < uint32(bv) {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, _consts[81]))
	if ap == bw {
		bx = 11296748
		by = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = by
		*(*int32)(unsafe.Add(a, _consts[82])) = e
		bz = 11296752
		bA = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = bA + 1
		goto c
	}
l:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
ak:
	bq = *(*int32)(unsafe.Add(a, _consts[83]))
	if 31 < uint32(bq) {
		goto l
	}
	br = 11296756
	bs = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	*(*int32)(unsafe.Add(a, _consts[84])) = e
	bt = 11296760
	bu = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bu + 1
	goto c
x:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
y:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bG&2 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = as
	au = bH
	goto z
A:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if bK == 149 {
		r = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = D
	av = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	r = av
	goto d
}
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, ag, s, F, bf, bg, ah, bh, h, bi, bj, bk, i, ai, G, bl int32
	var aj, bm, ak, al, t, bn, bo, j, am, an, bp, k, ao, c, bq, br int32
	var bs, ap, bt, bu, H, aq, bv, ar, I, as, u, v, bw, J, bx, K int32
	var L, N, at, au, av, O, aw, P, ax, Q, ay, l, by, bz, R, az int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aA, aB, bK, aC, aD, w int32
	var aE, bL, aF, bM, n, bN, bO, bP, bQ, bR, bS, e, bT, bU, o, aG int32
	var S, bV, aH, bW, aI, aJ, x, T, bX, bY, aK, bZ, f, b0, b1, b2 int32
	var p, aL, U, b3, aM, b4, aN, aO, y, b5, b6, q, aP, aQ, b7, z int32
	var aR, d, b8, b9, ca, aS, cb, cc, V, aT, cd, aU, W, aV, A, B int32
	var ce, X, cf, Y, Z, aa, aW, aX, aY, ab, aZ, ac, a0, ad, a1, C int32
	var cg, ae, ch, a2, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a3, a4 int32
	var cs, a5, a6, D, a7, ct, a8, cu, E, cv, cw, a9, cx, g, cy, cz int32
	var r, ba, af, cA, bb, cB, bc, bd int32
	var cC int64
	_, _, _, _, _, _ = bt, bB, bF, cb, cj, cn
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = be & 4
	if l2 != 0 {
		goto q
	}
	if ag != 0 {
		goto r
	}
	y = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(b5) <= uint32(y) {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = b6 + y*24
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aP == 12 {
		goto t
	}
	z = q
	aR = aP
u:
	if aR&255 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if d != 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	a9 = Fn4448(m, l0, cw, z)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if a9 == 0 {
		goto b
	}
	g = a9
w:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if cy == 0 {
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(cz != 10)|base.B2i32(ba != 1) == 0 {
		goto x
	}
	bc = ba
	bd = r
y:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
b:
	y = y + 1
	goto s
c:
	m.StepsLeft = b
	return
q:
	if ag != 0 {
		goto z
	}
	t = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bn) <= uint32(t) {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = bo + t*24
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if am == 12 {
		goto B
	}
	k = j
	ao = am
C:
	if ao&255 != 0 {
		goto D
	}
E:
	t = t + 1
	goto A
z:
	s = 0
	F = 8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bf) <= uint32(s) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = bg + F
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bh != 0 {
		goto G
	}
H:
	s = s + 1
	F = F + 16
	goto F
G:
	m.StepsLeft = b - 1
	h = Fn4453(m, l0, s, ah-8)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bj == 0 {
		goto i
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(bk != 10)|base.B2i32(ai != 1) == 0 {
		goto I
	}
	ak = ai
	al = i
J:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
i:
	goto H
a:
	m.StepsLeft = b
	return
I:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if aj&65280 == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = bm
	al = G
	goto J
B:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	k = an
	ao = bp
	goto C
D:
	c = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c != 0 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	bR = Fn4453(m, l0, bQ, k)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
L:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bT == 0 {
		goto j
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(bU != 10)|base.B2i32(aG != 1) == 0 {
		goto M
	}
	aI = aG
	aJ = o
N:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
j:
	goto E
K:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq == 0 {
		goto O
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap&12 != 0 {
		goto Q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(H+(aq|bv)<<2)))
	if ar == -1 {
		goto e
	}
	I = ar + H
	as = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if as == c {
		l = I
		goto k
	}
	u = I
	v = as
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(bw != aq) != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != bx {
		goto l
	}
	K = 0
	if J == K {
		P = K
		goto m
	}
	L = v + 16
	N = c + 16
	at = J
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if au == av {
		goto T
	}
	P = au - av
m:
	if P == 0 {
		l = u
		goto k
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ax == -1 {
		goto e
	}
	Q = ax + H
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if ay != c {
		u = Q
		v = ay
		goto R
	}
	l = Q
k:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if by == 12 {
		goto U
	}
	R = l
V:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if az != 0 {
		goto W
	}
X:
	n = R
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bN
	e = n
	goto L
O:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bs = Fn4387(m, c+16, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	goto P
f:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bH&64 == 0 {
		goto Z
	}
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA + aB
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bK + aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = aA * 24
	w = aC + aD
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aE
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = aC + (aE|bL)<<2
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	n = w
	goto Y
e:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bD) < uint32(bE) {
		goto f
	}
	m.StepsLeft = b - 1
	bF = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
ab:
	m.StepsLeft = b - 1
	bB = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
Q:
	if ap&8 == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bt = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
T:
	O = 1
	aw = at - O
	if aw != 0 {
		L = L + O
		N = N + O
		at = aw
		goto S
	}
	P = K
	goto m
U:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	R = bz
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto X
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ & -17
	goto aa
M:
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if aH&65280 == 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = bW
	aJ = S
	goto N
r:
	x = 0
	T = 8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bX) <= uint32(x) {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = bY + T
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bZ == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn4448(m, l0, x, aK-8)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if b1 == 0 {
		goto d
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(b2 != 10)|base.B2i32(aL != 1) == 0 {
		goto ad
	}
	aN = aL
	aO = p
ae:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
d:
	x = x + 1
	T = T + 16
	goto ac
ad:
	U = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if aM&65280 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = b4
	aO = U
	goto ae
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	z = aQ
	aR = b7
	goto u
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 == 0 {
		goto af
	}
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aS&12 != 0 {
		goto ah
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(V+(aT|cd)<<2)))
	if aU == -1 {
		goto g
	}
	W = aU + V
	aV = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aV == d {
		C = W
		goto n
	}
	A = W
	B = aV
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(ce != aT) != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != cf {
		goto o
	}
	Y = 0
	if X == Y {
		ac = Y
		goto p
	}
	Z = B + 16
	aa = d + 16
	aW = X
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aX == aY {
		goto ak
	}
	ac = aX - aY
p:
	if ac == 0 {
		C = A
		goto n
	}
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a0 == -1 {
		goto g
	}
	ad = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a1 != d {
		A = ad
		B = a1
		goto ai
	}
	C = ad
n:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cg != 12 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if ch != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if a2 != 0 {
		goto al
	}
am:
	E = ae
an:
	cC = *(*int64)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(E))) = cC
	g = E
	goto w
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	ca = Fn4387(m, d+16, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ca
	goto ag
h:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cp&64 == 0 {
		goto ao
	}
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a3 + a4
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cs + a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = a3 * 24
	D = a5 + a6
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a7
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = a5 + (a7|ct)<<2
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(a8))) = a6
	E = D
	goto an
g:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cl) < uint32(cm) {
		goto h
	}
	m.StepsLeft = b - 1
	cn = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto h
aq:
	m.StepsLeft = b - 1
	cj = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto g
ah:
	if aS&8 == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cb = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto h
ak:
	ab = 1
	aZ = aW - ab
	if aZ != 0 {
		Z = Z + ab
		aa = aa + ab
		aW = aZ
		goto aj
	}
	ac = Y
	goto p
al:
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto am
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cr & -17
	goto ap
x:
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if bb&65280 == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	bc = cB
	bd = af
	goto y
}
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, au, L, n, av, i, N, aw, ax, c, ay, h, az, o int32
	var O, aA, t, P, aB, Q, aC, R, S, aD, T, aE, aF, U, aG, aH int32
	var V, aI, W, aJ, X, aK, Y, Z, aa, g, aL, ab, u, v, aM, f int32
	var aN, aO, w, x, p, y, aP, z, A, B, ac, ad, ae, C, af, D int32
	var ag, aQ, aR, aS, aT, ah, aU, ai, aV, aW, aX, aY, aZ, E, aj, a0 int32
	var a1, F, ak, a2, a3, q, G, a4, e, a5, a6, al, a7, j, am, an int32
	var ao, a8, a9, r, s, ba, H, bb, bc, I, J, ap, bd, aq, be, ar int32
	var as, bf, K, bg, at, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	_ = aS
	k = m.G0
	d = k + -64
	m.G0 = d
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) < uint32(au) {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto h
	}
	if l3 == 32 {
		goto q
	}
	m.StepsLeft = b - 1
	a1 = Fn242(m, E, 8452841, 23, 0)
	a = m.M
	b = m.StepsLeft
	F = a1
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	q = a3
	G = a2 << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if a4 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != l2 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	al = Fn4404(m, 11200600, a6)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	j = a7
u:
	if j == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = l3 & am
	if an|F == 0 {
		goto v
	}
	if am&128 == 0 {
		goto w
	}
x:
	if an == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if as == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	K = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, e, l3, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	if F == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
c:
	at = 16
	q = q + at
	G = G - at
	goto s
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1+12+l<<2)))
	n = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(n) < uint32(av) {
		goto A
	}
	l = l + 1
	goto o
b:
	n = n + 1
	goto z
i:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8405016, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8527635, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8401198, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8404972, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = *(*int32)(unsafe.Add(a, uint32(L+12+n<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N != 0 {
		goto E
	}
F:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn4691(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn4626(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	O = Fn4404(m, 11200600, h)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	t = aA
H:
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = aB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto e
	}
	if P&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	if t == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if R&l3|base.B2i32(l4&R == 0) != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&64 != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	if S&128 == 0 {
		goto l
	}
	goto i
E:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aw == 3 {
		goto D
	}
	goto F
a:
	m.StepsLeft = b
	return
G:
	t = 0
	goto H
I:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
l:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
k:
	aE = *(*int32)(unsafe.Add(a, _consts[87]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	U = int32(uint32(aF)>>30) & 2
	if o != 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aS = Fn247(m, l0, c, 0, U, l2, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah&64 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto b
	}
	if ah&128 != 0 {
		goto i
	}
	goto l
J:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	V = Fn247(m, l0, c, aG, U, l2, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&64 != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	if W&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	Y = V + 32
	Z = 0
	aa = Z
	g = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aL) <= uint32(g) {
		goto b
	}
	ab = o + 12 + g<<2
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v == 258 {
		goto C
	}
	if v == 549 {
		goto M
	}
	if aa&1 != 0 {
		goto B
	}
	ag = ab
N:
	m.StepsLeft = b - 1
	Fn4681(m, V+g*24+40, ag, 1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aa = base.B2i32(v == 549)
	g = g + 1
	goto L
K:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
M:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aN&64 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(Y+g*24))) = f
	w = g
	x = Y
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		ag = u + 12
		goto N
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p == 0 {
		goto m
	}
	if f == p {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != aP {
		goto m
	}
	z = 0
	if y == z {
		D = z
		goto n
	}
	A = p + 16
	B = f + 16
	ac = y
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ad == ae {
		goto S
	}
	D = ad - ae
n:
	if D == 0 {
		goto j
	}
m:
	w = w - 1
	x = x + 24
	goto Q
O:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
	goto P
S:
	C = 1
	af = ac - C
	if af != 0 {
		A = A + C
		B = B + C
		ac = af
		goto R
	}
	D = z
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = K
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8531687, k+-16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bo
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8504038, k+-32)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bh = Fn245(m, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bk = Fn245(m, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8570950, k+-48)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return
q:
	aj = 1
	m.StepsLeft = b - 1
	a0 = Fn242(m, E, 8452841, 23, l2-aj+aj)
	a = m.M
	b = m.StepsLeft
	F = a0
	goto r
t:
	j = 0
	goto u
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	r = a9
	s = a8 << 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if ba == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == e {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bb != bc {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == J {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ap != bd {
		goto d
	}
	aq = 16
	m.StepsLeft = b - 1
	be = Fn6380(m, I+aq, J+aq, ap)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto g
	}
d:
	ar = 16
	r = r + ar
	s = s - ar
	goto U
V:
	if s != 0 {
		goto T
	}
	goto x
g:
	goto V
}
func Fn4752(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, d, j, g, Z, aa, aV, ab, ac, aW, ad, ae, aX, t, u, aY int32
	var aZ, p, af, v, w, a0, ag, a1, e, ah, k, a2, a3, ai, a4, x int32
	var aj, a5, a6, l, n, a7, ak, a8, a9, ba, bb, c, bc, bd, al, be int32
	var bf, am, h, bg, bh, bi, y, q, z, bj, bk, f, A, o, bl, an int32
	var B, C, D, ao, ap, aq, E, ar, F, as, at, G, H, I, J, bm int32
	var bn, au, av, K, bo, aw, ax, ay, L, N, O, P, bp, bq, az, aA int32
	var Q, R, aB, S, br, aC, T, U, V, aD, aE, aF, W, aG, X, r int32
	var bs, bt, bu, aH, i, bv, aI, Y, aJ, s, aK, bw, bx, by, bz, aL int32
	var bA, bB, aM, aN, bC, aO, bD, bE, aP, bF, aQ, bG, bH, bI, bJ, aR int32
	var bK, bL, bM, bN, bO, aS, bP, bQ, bR, aT, bS, bT, bU, bV int32
	_ = bh
	aU = m.G0
	d = aU - 80
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	switch g - 2 {
	case 0:
		goto r
	case 1:
		goto h
	case 2:
		goto s
	default:
	}
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	if Z != 0 {
		p = Z
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = aa
	t = aa
	u = 11295056
i:
	m.StepsLeft = b - 1
	Fn4405(m, t, 8, 2809, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	p = aZ
e:
	af = j + 16
	v = l0 + 12
	w = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(a0) {
		goto u
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = *(*int32)(unsafe.Add(a, _consts[90]))
	if ad != 0 {
		p = ad
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = ae
	t = ae
	u = 11295064
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, _consts[91]))
	if ab != 0 {
		p = ab
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		*(*int32)(unsafe.Add(a, _consts[91])) = ac
		t = ac
		u = 11295060
		goto i
	}
a:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8481034, d)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487098, d+32)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah != 0 {
		goto x
	}
	ai = e + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	x = Fn6381(m, ai, 92, a4)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto y
	}
z:
	if x != 0 {
		goto A
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a9&64 == 0 {
		goto B
	}
C:
	if j != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8411322, d+48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = e
b:
	if base.B2i32(g != 4) == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	al = Fn4626(m, c, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if g != 1 {
		f = al
		goto c
	}
	bf = m.G0
	am = 16
	h = bf - am
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + am
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn4637(m, c, h+12, h+8)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = 10216832
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bj == y {
		goto F
	}
G:
	q = q + 8
	goto E
x:
	k = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		c = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
	c = k
	goto b
y:
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = aj
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ai + a5 - aj
	goto z
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	l = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	n = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ak = n + 16
	if l != 0 {
		goto H
	}
I:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+l))) = uint8(a8)
	c = n
	goto b
H:
	base.MemoryCopy(m, ak, a6, l)
	goto I
B:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
	goto C
c:
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	if c == A {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o == bl {
		goto J
	}
K:
	if o == 3 {
		goto L
	}
	aw = o
M:
	if aw != 2 {
		goto d
	}
	ax = c + 16
	ay = 8422795
	if ax == ay {
		goto N
	}
	L = ax
	N = ay
	O = 2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto P
	}
	P = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[94]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[94]))))
	if az == aA {
		L = L + P
		N = N + P
		O = O - P
		goto O
	}
	Q = az - aA
k:
	if Q != 0 {
		goto d
	}
f:
	switch g - 1 - 1 {
	case 0:
		goto Q
	case 1:
		goto h
	case 2:
		goto R
	default:
		r = 8505864
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn4365(m, 8192, r, d+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
d:
	if j != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aP = Fn4404(m, 11295068, f)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = base.B2i32(bF&g != 0)
U:
	if aQ == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4777(m, g, e, c, f)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bH&64 == 0 {
		goto V
	}
W:
	bJ = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	aR = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aR
	m.StepsLeft = b - 1
	bL = Fn4436(m, p, f, d - -64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto v
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bN&64 != 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = bO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
m:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bQ&64 != 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
n:
	v = v + 4
	w = w + 1
	goto t
D:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		f = c
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	f = c
	goto c
X:
	if z != 0 {
		goto w
	}
	f = al
	goto c
Y:
	m.G0 = h + 16
	goto X
j:
	goto Y
F:
	m.StepsLeft = b - 1
	bk = Fn4594(m, bi, y, z, y)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto j
	}
	goto G
J:
	an = 16
	B = 0
	if o == B {
		F = B
		goto o
	}
	C = c + an
	D = A + an
	ao = o
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap == aq {
		goto aa
	}
	F = ap - aq
o:
	if F == 0 {
		goto f
	}
	goto K
aa:
	E = 1
	ar = ao - E
	if ar != 0 {
		C = C + E
		D = D + E
		ao = ar
		goto Z
	}
	F = B
	goto o
L:
	as = c + 16
	at = 8408626
	if as == at {
		goto ab
	}
	G = as
	H = at
	I = 3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto ad
	}
	J = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[94]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[94]))))
	if au == av {
		G = G + J
		H = H + J
		I = I - J
		goto ac
	}
	K = au - av
p:
	if K == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = bo
	goto M
ab:
	K = 0
	goto p
ad:
	K = 0
	goto p
N:
	Q = 0
	goto k
P:
	Q = 0
	goto k
R:
	r = 8560480
	goto g
Q:
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	if c == R {
		goto d
	}
	aB = 8560535
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != br {
		r = aB
		goto g
	}
	aC = 16
	T = 0
	if S == T {
		X = T
		goto q
	}
	U = c + aC
	V = R + aC
	aD = S
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE == aF {
		goto af
	}
	X = aE - aF
q:
	if X != 0 {
		r = aB
		goto g
	}
	goto d
af:
	W = 1
	aG = aD - W
	if aG != 0 {
		U = U + W
		V = V + W
		aD = aG
		goto ae
	}
	X = T
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = bt + bu + 1
	m.StepsLeft = b - 1
	i = Fn4873(m, aH&-8+24)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aH
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = aI
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = af + s
	if uint32(aK) < uint32(af+aJ) {
		goto ah
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+aJ))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = Y + bz
	bA = 92
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = bB + 1
	if aM != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	aN = Fn4404(m, 11295068, i)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = base.B2i32(bC&g != 0)
al:
	if aO != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(bx)
	s = s + 1
	goto ag
ai:
	base.MemoryCopy(m, aL+1, f+16, aM)
	goto aj
ak:
	aO = 0
	goto al
am:
	m.StepsLeft = b - 1
	Fn4777(m, g, e, c, i)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto an
T:
	aQ = 0
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
	goto W
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, p, aa, ab, h, l, q, ac, ad, x, y, z, ae, af, ag int32
	var ah, ai, aj, A, B, ak, al, am, an, i, n, ao, ap, aq, ar, as int32
	var f, C, at, e, D, au, r, E, av, aw, F, ax, ay, j, az, aA int32
	var G, H, s, aB, aC, aD, aE, I, t, g, aF, aG, J, K, u, aH int32
	var aI, aJ, L, d, aK, aL, N, O, P, o, aM, aN, c, v, aO, Q int32
	var aP, aQ, aR, aS, k, aT, R, S, T, U, w, aU, aV, aW, aX, aY int32
	var aZ, V, W, a0 float64
	var X int64
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	i = an
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	f = l0 + 16
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	at = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = at
	D = C
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != D {
		goto j
	}
	if l1 != 0 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	V = base.F64_mul(base.F64_add(aZ, base.F64_convert_i32_s(aD)), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(l0)+192)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	I = aE
	W = V
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(base.F64_gt(base.F64_add(base.F64_convert_i32_s(I), float64(0.9)), W) == t)|base.B2i32(g == t) == t {
		goto l
	}
	d = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967807
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	base.MemoryFill(m, l0+20, v, int32(120))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 4294967297
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Q = aO<<21 + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Q
	base.MemoryFill(m, c+368, v, int32(2112))
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32, int32))(m, l0+256, f, 4)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	k = aS
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = aP ^ aT
	S = k + 12
	T = R ^ S
	U = 16711935
	w = base.I32_rotr(T&U, int32(8)) | base.I32_rotr(T, int32(24))&U
	if w&2097151 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aU == w {
		aV = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(S))) = aV ^ R
		k = w
		goto o
	}
b:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if Z == 2812 {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l1 != 0 {
		goto r
	}
s:
	if B == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	if l2 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = ab
	l = 0
	q = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ac&4 != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = l
	y = ad
	z = h + 24
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ae != 0 {
		goto w
	}
x:
	h = z
	l = x
	q = q - 1
	goto t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn4466(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l1 != 0 {
		goto y
	}
z:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	goto q
u:
	x = l + 1
	y = l
	z = h + 16
	goto v
w:
	m.StepsLeft = b - 1
	Fn6405(m, y<<3)
	a = m.M
	b = m.StepsLeft
	goto x
a:
	m.StepsLeft = b
	return
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn4463(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn6405(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 2813
	goto z
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto s
h:
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[97]))
	if (ao-1)&n != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(ap) < uint32(n) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4829(m, l0, ar, n)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = aq
	goto g
j:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	E = 16711935
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_rotr(r, int32(24))&E | base.I32_rotr(r&E, int32(8)) ^ (av ^ (e + 12))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aw - F
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = ax + F
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = au
	D = ay
	goto i
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	Fn4829(m, l0, aW, 2097152)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if j == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	G = az ^ (aA ^ (j + 12))
	H = 16711935
	s = base.I32_rotr(G&H, int32(8)) | base.I32_rotr(G, int32(24))&H
	if s&2097151 != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB != s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = s
	m.StepsLeft = b - 1
	Fn4829(m, l0, j, 2097152)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
l:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	J = aF ^ (aG ^ (g + 12))
	K = 16711935
	u = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
	if u&2097151 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = u
	m.StepsLeft = b - 1
	Fn4829(m, l0, g, 2097152)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = L
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	I = L
	W = a0
	goto k
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = aK ^ aL
	O = N ^ (d + 12)
	P = 16711935
	o = base.I32_rotr(O&P, int32(8)) | base.I32_rotr(O, int32(24))&P
	if o&2097151 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM != o {
		goto b
	}
	base.MemoryFill(m, d, int32(0), int32(2480))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN ^ N
	d = o
	goto m
}
func Fn4866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, n, L, f, y, z, r, aD, aE, i, g, j, o, h, aF, s int32
	var N, k, t, p, O, P, aG, u, Q, R, q, aH, S, T, U, V int32
	var aI, v, W, l, aJ, aK, aL, X, Y, A, aM, Z, aa, aN, aO, B int32
	var ab, aP, C, aQ, aR, aS, ac, ad, aT, aU, aV, ae, aW, af, aX, D int32
	var ag, ah, d, ai, aj, ak, aY, al, am, aZ, a0, a1, an, a2, a3, c int32
	var e, w, ao, a4, ap, a5, a6, a7, a8, a9, aq, ba, bb, ar, as, at int32
	var au, x, E, F, av, aw, bc, ax, G, H, ay, I, J, K, az, aA int32
	var bd, be, aB, bf int32
	_ = aH
	aC = m.G0
	n = aC - 16
	m.G0 = n
	L = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	f = L
	y = L
	z = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(r) < uint32(l1) {
		v = y
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+368))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = aD
	g = 0
	j = -1
	o = f + 372
	h = 512
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == -1 {
		goto m
	}
	s = base.I32_ctz(i ^ -1)
	N = s + g
	k = 0
	t = o
	p = (i + 1) & i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	R = base.I32_ctz(p)
	q = R - s + k
	if uint32(l1) <= uint32(q) {
		goto p
	}
	U = j
	V = h
q:
	i = p - 1 | p
	g = k + g
	j = U
	o = t
	h = V
	goto e
b:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = n + 16
	m.StepsLeft = b
	return aB
c:
	if base.B2i32(uint32(z) < 3)|base.B2i32(7 < uint32(l1)) != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if a4 != c {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a5 != c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ao
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = c
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = c
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = bb
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar - l1
	as = c + 368
	if l1 == 1 {
		goto t
	}
	at = e & 31
	au = 5
	x = int32(uint32(e) >> (uint(au) % 32))
	E = l1 + e - 1
	F = int32(uint32(E) >> (uint(au) % 32))
	if x != F {
		goto u
	}
	I = -1
	J = x
	K = I << (uint(at) % 32) & int32(uint32(I)>>(uint(E^I)%32))
g:
	az = 2
	aA = as + J<<(uint(az)%32)
	bd = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd | K
	*(*int32)(unsafe.Add(a, uint32(c+e<<(uint(az)%32))+432)) = l1 | 1073741824
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if be == e {
		goto v
	}
w:
	aB = c + e<<12
	goto f
h:
	c = f
	e = j
	w = r
	goto c
i:
	m.StepsLeft = b - 1
	Fn4835(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn4834(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto b
d:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v == W {
		goto j
	}
	f = W
	y = v
	z = z + 1
	goto l
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	v = aI
	goto d
m:
	if g != 480 {
		aF = *(*int32)(unsafe.Add(a, uint32(o)))
		i = aF
		g = g + 32
		o = o + 4
		goto e
	}
	if 0 < j {
		goto h
	}
	v = y
	goto d
o:
	O = k + g
	if O-480 != 0 {
		goto A
	}
	P = 0
B:
	if P != 0 {
		goto C
	}
	u = g + s
	Q = 512 - u
	if base.B2i32(uint32(Q) < uint32(l1))|base.B2i32(uint32(h) <= uint32(Q)) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	if j <= 0 {
		goto z
	}
	goto h
A:
	P = base.B2i32(uint32(O+32) < uint32(aE))
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	k = k + 32
	t = t + 4
	p = aG
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1 + u
	c = f
	e = u
	w = r
	goto c
p:
	if R-(l1+s)+k == 0 {
		c = f
		e = N
		w = r
		goto c
	}
	aH = base.B2i32(uint32(q) < uint32(h))
	if uint32(q) < uint32(h) {
		goto E
	}
	S = h
F:
	if uint32(q) < uint32(h) {
		goto G
	}
	T = j
H:
	U = T
	V = S
	goto q
E:
	S = q
	goto F
G:
	T = N
	goto H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if l != 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(uint32(aa) <= uint32(Z))&base.B2i32(2097151 < uint32(Z-aa)) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aN = Fn4828(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(ab&1 == 0)&base.B2i32(uint32(aP-C) <= 2097151) != 0 {
		goto x
	}
	if base.B2i32(2097151 < uint32(B-C))&base.B2i32(uint32(C) <= uint32(B)) != 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[98]))
	if aQ != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	m.StepsLeft = b - 1
	Fn4832(m, n)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	ac = aS
K:
	if ac&255 != 0 {
		aB = 0
		goto f
	}
k:
	m.StepsLeft = b - 1
	ad = Fn4867(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ad == 0 {
		goto L
	}
	af = ad
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	D = aX + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = D
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(D) < uint32(ag) {
		goto N
	}
	ah = D
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ah
	d = af
P:
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ak = aj + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ak
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aY <= aj {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = d
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967807
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = 1073741825
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a1 + an
	c = d
	e = ai
	w = 511
	goto c
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aJ - 1
	if l&2097151 != 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = aK ^ (aL ^ (l + 12))
	Y = 16711935
	A = base.I32_rotr(X&Y, int32(8)) | base.I32_rotr(X, int32(24))&Y
	if A&2097151 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM != A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = A
	d = l
	goto P
a:
	m.StepsLeft = b
	return 0
J:
	ac = ab
	goto K
L:
	m.StepsLeft = b - 1
	aU = Fn4828(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn4867(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ae == 0 {
		goto i
	}
	af = ae
	goto M
N:
	ah = ag
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ak
	goto R
r:
	ar = w
	goto s
t:
	J = int32(uint32(e) >> 5)
	K = int32(1) << (uint(e) % 32)
	goto g
u:
	av = x << 2
	aw = as + av
	bc = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(int64(bc) | int64(ax<<(uint(at)%32)))
	G = c + av + 372
	H = x ^ ax + F
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		ay = -1
		J = F
		K = int32(uint32(ay) >> (uint(E^ay) % 32))
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	G = G + 4
	H = H - 1
	goto S
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + e
	goto w
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a5, c, a6, i, Y, j, a7, k, a8, a9, Z, ba, aa, ab, ac int32
	var bb, l, ad, n, bc, o, bd, be, ae, bf, af, ag, ah, bg, p, ai int32
	var q, bh, r, bi, bj, aj, bk, ak, al, am, an, bl, bm, bn, bo, bp int32
	var ao, s, ap, d, t, aq, ar, bq, u, br, bs, e, as, v, at, au int32
	var bt, w, f, x, av, y, bu, z, bv, bw, aw, bx, ax, ay, az, by int32
	var A, bz, B, bA, C, bB, bC, bD, aA, D, bE, bF, E, aB, aC, bG int32
	var bH, F, aD, G, bI, H, bJ, bK, aE, bL, aF, aG, aH, aI, bM, bN int32
	var bO, I, bP, J, bQ, K, bR, bS, bT, L, aJ, bU, bV, aK, bW, aL int32
	var bX, aM, g, N, aN, O, bY, P, bZ, b0, aO, b1, aP, aQ, aR, aS int32
	var b2, Q, aT, R, b3, S, b4, b5, aU, b6, aV, aW, aX, b7, b8, b9 int32
	var aY, h, T, aZ, U, ca, V, cb, cc, a0, cd, a1, a2, a3, a4, ce int32
	var W int32
	var cf float64
	_, _, _, _, _, _, _, _, _, _ = a8, bd, bi, bv, bB, bJ, bR, bZ, b4, cb
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32(X) <= 6 {
		goto d
	}
	aK = -1
	if X != 8 {
		W = aK
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	if bX&16 == 0 {
		W = aK
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	g = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto e
	}
	P = g
f:
	m.StepsLeft = b - 1
	bZ = Fn4905(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = P
	aQ = aO
	aR = b1
g:
	if g != 0 {
		goto h
	}
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aP
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aT + 2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(b3) {
		aV = Q
		aW = R
		aX = aT
		goto k
	}
	S = R
l:
	m.StepsLeft = b - 1
	b4 = Fn4905(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = aU
	aW = S
	aX = b6
k:
	b7 = 14906
	*(*uint16)(unsafe.Add(a, uint32(aV+aX)+16)) = uint16(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = aW
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	h = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto m
	}
	V = h
n:
	m.StepsLeft = b - 1
	cb = Fn4905(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = V
	a2 = a0
	a3 = cd
o:
	if h != 0 {
		goto p
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = a1
r:
	W = 0
c:
	m.StepsLeft = b
	return W
d:
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch a6 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Y + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(a7) {
		aa = i
		ab = j
		ac = Y
		goto y
	}
	k = j
z:
	m.StepsLeft = b - 1
	a8 = Fn4905(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = Z
	ab = k
	ac = ba
y:
	*(*int32)(unsafe.Add(a, uint32(aa+ac)+16)) = 1280070990
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ab
b:
	m.G0 = c + 32
	goto r
w:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bA) {
		aA = A
		D = B
		goto B
	}
	C = B
C:
	m.StepsLeft = b - 1
	bB = Fn4905(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = bD
	D = C
B:
	bE = 39
	*(*uint8)(unsafe.Add(a, uint32(aA+D+15))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l2) < uint32(aB) {
		goto D
	}
	aC = aB
E:
	m.StepsLeft = b - 1
	Fn4906(m, l0, E+16, aC)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l2) < uint32(bH) {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bQ) {
		L = J
		aJ = I
		goto I
	}
	K = J
J:
	m.StepsLeft = b - 1
	bR = Fn4905(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = K
	aJ = bT
I:
	bU = 39
	*(*uint8)(unsafe.Add(a, uint32(L+aJ+15))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = L
	goto b
u:
	ao = c + 31
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < 0 {
		goto K
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bs)
	e = s
	as = ao
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = as - 1
	at = 10
	au = base.I32_div_u_s(e, at)
	bt = e - au*at | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bt)
	if 9 < uint32(e) {
		e = au
		as = v
		goto L
	}
	w = v
M:
	f = ao - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto N
	}
	z = f
O:
	m.StepsLeft = b - 1
	bv = Fn4905(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = z
	az = bx
P:
	if f != 0 {
		goto Q
	}
R:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ay
	goto b
v:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	Fn4907(m, l0, cf, bo, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ai + 5
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bh) {
		ak = p
		al = q
		am = ai
		goto T
	}
	r = q
U:
	m.StepsLeft = b - 1
	bi = Fn4905(m, l0, r, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = r
	am = bk
T:
	an = ak + am
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(an)+20)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = al
	goto b
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = ad + 4
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(bc) {
		af = l
		ag = n
		ah = ad
		goto W
	}
	o = n
X:
	m.StepsLeft = b - 1
	bd = Fn4905(m, l0, o, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae
	ag = o
	ah = bf
W:
	*(*int32)(unsafe.Add(a, uint32(af+ah)+16)) = 1702195828
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ag
	goto b
x:
	k = 4
	goto z
a:
	m.StepsLeft = b
	return 0
V:
	o = 4
	goto X
S:
	r = 5
	goto U
K:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ap)
	d = ap - s
	t = c + 30
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 10
	ar = base.I32_div_u_s(d, aq)
	bq = d - ar*aq | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	u = t - 1
	if 9 < uint32(d) {
		d = ar
		t = u
		goto Y
	}
	br = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(br)
	w = u
	goto M
N:
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = av + f
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bu) {
		ax = x
		ay = y
		az = av
		goto P
	}
	z = y
	goto O
Q:
	base.MemoryCopy(m, ax+az+16, w, f)
	goto R
A:
	C = 1
	goto C
D:
	aC = l2
	goto E
F:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aD + 3
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bI) {
		aF = F
		aG = G
		aH = aD
		goto aa
	}
	H = G
ab:
	m.StepsLeft = b - 1
	bJ = Fn4905(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = aE
	aG = H
	aH = bL
aa:
	aI = aF + aH
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	*(*uint8)(unsafe.Add(a, uint32(aI)+18)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(aI)+16)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aG
	goto G
Z:
	H = 3
	goto ab
H:
	K = 1
	goto J
e:
	aN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aN + g
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bY) {
		aP = O
		aQ = N
		aR = aN
		goto g
	}
	P = O
	goto f
h:
	aS = 16
	base.MemoryCopy(m, aQ+aR+aS, aM+aS, g)
	goto i
j:
	S = 2
	goto l
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aZ + h
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(ca) {
		a1 = U
		a2 = T
		a3 = aZ
		goto o
	}
	V = U
	goto n
p:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, aY+a4, h)
	goto q
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aj, N, p, ak, O, q, r, o, k, P, x, y, s, al, Q, am int32
	var an, ao, ap, z, c, d, aq, A, e, ar, as, t, at, au, R, av int32
	var aw, B, S, ax, T, ay, U, az, V, f, g, W, h, aA, aB, u int32
	var aC, aD, X, aE, aF, C, Y, aG, Z, aH, aa, aI, ab, aJ, i, j int32
	var l, n, aK, aL, ac, aM, aN, D, ad, aO, E, F, v, aP, aQ, aR int32
	var G, aS, H, I, J, ae, af, ag, K, ah, L, w, ai int32
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(l0) < uint32(aj) {
		goto i
	}
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+129)))
	if ak&2 != 0 {
		ai = 0
		goto g
	}
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	m.StepsLeft = b
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	q = O + p
	r = *(*int32)(unsafe.Add(a, uint32(N+92)))
	o = r - p
	k = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if l1 != 0 {
		goto l
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+60)))
	if aO != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aS-k) < uint32(o) {
		goto d
	}
	H = 0
	if o == H {
		L = H
		goto h
	}
	I = q
	J = k
	ae = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af == ag {
		goto o
	}
	L = af - ag
h:
	if L != 0 {
		goto c
	}
	w = k + o
e:
	ai = w - k
	goto g
i:
	N = l2 + l0<<2
	p = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if p != -1 {
		goto k
	}
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if P&655360 == 0 {
		goto p
	}
	c = q
	d = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+O) <= uint32(c) {
		w = d
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aq) <= uint32(d) {
		goto d
	}
	A = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P&524288 != 0 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = e
	j = aJ
	l = A
	n = c + 1
a:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[104]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8+10263568+j&127<<1))))
	ac = aL * 12
	if i == j {
		c = n
		d = l
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	if i == aM+j {
		c = n
		d = l
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[106]))))
	D = aN<<2 + 10226144
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(i) < uint32(ad) {
		goto c
	}
	if i != ad {
		D = D + 4
		goto r
	}
	c = n
	d = l
	goto f
p:
	x = q
	y = p - r
	s = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		w = k + o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(al) <= uint32(s) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q+am))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ao))))
	if an != ap {
		goto c
	}
	z = 1
	x = x + z
	y = y + z
	s = s + z
	goto s
q:
	if uint32(e) < 192 {
		f = e
		g = A
		goto b
	}
	if e&32 == 0 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	t = as & 63
	if e&16 == 0 {
		goto u
	}
	if e&8 == 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = 63
	S = aw & B
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	T = ax & B
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	U = ay & B
	if e&4 == 0 {
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	V = 6
	f = az&63 | (e<<30&1073741824 | t<<24 | U<<18 | T<<12 | S<<(uint(V)%32))
	g = d + V
b:
	W = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h) < 192 {
		i = f
		j = h
		l = g
		n = W
		goto a
	}
	if h&32 == 0 {
		goto x
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	u = aB & 63
	if h&16 == 0 {
		goto y
	}
	if h&8 == 0 {
		goto z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = 63
	Y = aF & C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = aG & C
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = aH & C
	if h&4 == 0 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ab = 6
	i = f
	j = aI&63 | (h<<30&1073741824 | u<<24 | aa<<18 | Z<<12 | Y<<(uint(ab)%32))
	l = g
	n = c + ab
	goto a
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = e<<6&1984 | ar&63
	g = d + 2
	goto b
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = at&63 | (e<<12&61440 | t<<6)
	g = d + 3
	goto b
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	R = 63
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = au&R | (e<<18&1835008 | t<<12 | av&R<<6)
	g = d + 4
	goto b
w:
	f = e<<24&50331648 | t<<18 | U<<12 | T<<6 | S
	g = d + 5
	goto b
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = f
	j = h<<6&1984 | aA&63
	l = g
	n = c + 2
	goto a
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aC&63 | (h<<12&61440 | u<<6)
	l = g
	n = c + 3
	goto a
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 63
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aD&X | (h<<18&1835008 | u<<12 | aE&X<<6)
	l = g
	n = c + 4
	goto a
A:
	i = f
	j = h<<24&50331648 | u<<18 | aa<<12 | Z<<6 | Y
	l = g
	n = c + 5
	goto a
m:
	E = q
	F = p - r
	v = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		w = k + o
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aP) <= uint32(v) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ != aR {
		goto c
	}
	G = 1
	E = E + G
	F = F + G
	v = v + G
	goto B
o:
	K = 1
	ah = ae - K
	if ah != 0 {
		I = I + K
		J = J + K
		ae = ah
		goto n
	}
	L = H
	goto h
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, c, d, K, L, N, o, z, O, P, aQ, aR, aS, aT, aU, Q int32
	var R, A, S, T, B, aV, aW, aX, U, V, i, C, W, X, p, aY int32
	var Y, Z, e, j, aZ, aa, a0, a1, a2, a3, q, a4, ab, D, ac, a5 int32
	var a6, a7, a8, a9, ad, ae, E, af, ag, ah, ba, bb, bc, bd, be, ai int32
	var aj, r, ak, al, bf, bg, bh, bi, am, an, ao, ap, F, aq, bj, bk int32
	var ar, as, s, at, au, t, bl, av, aw, f, k, bm, ax, bn, bo, bp int32
	var bq, u, br, ay, G, bs, bt, bu, az, aA, aB, aC, bv, bw, bx, by int32
	var v, bz, w, bA, aD, x, bB, H, g, aE, aF, aG, aH, I, aI, aJ int32
	var aK, J, aL, aM, bC, l, h, n, bD, aN, bE, bF, bG, bH, aO, y int32
	_, _, _, _, _, _ = a7, ba, bc, bs, bv, bF
	aP = m.G0
	c = aP - 16
	m.G0 = c
	d = l7 & 512
	K = l7 & 256
	if l3 != 0 {
		goto k
	}
	if K != 0 {
		goto l
	}
	ar = 0
	if ar < l5 {
		goto m
	}
	as = ar
n:
	s = l2
	at = as + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at - 1
	if au != 0 {
		goto p
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	az = l4 - l5
	if uint32(az) <= uint32(l4) {
		goto q
	}
	aA = 0
r:
	aB = aA + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = aB - 1
	if aC == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn4452(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[98]))
	if bx == 0 {
		aB = aC
		goto s
	}
c:
	y = -1
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return y
b:
	if l6 != 0 {
		goto t
	}
u:
	bH = *(*int32)(unsafe.Add(a, _consts[98]))
	if bH != 0 {
		goto v
	}
	aO = 0
w:
	y = aO
	goto f
k:
	if K != 0 {
		goto x
	}
	U = 0
	if U < l5 {
		goto y
	}
	V = U
z:
	i = l2
	C = l3
	W = V + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W - 1
	if X != 0 {
		goto B
	}
	if d == 0 {
		goto b
	}
	ad = l4 - l5
	if uint32(ad) <= uint32(l4) {
		goto C
	}
	ae = 0
D:
	E = l3 + l5<<2
	af = ae + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af - 1
	if ag == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if ah != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	bc = Fn4452(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[98]))
	if be == 0 {
		E = E + 4
		af = ag
		goto E
	}
	goto c
x:
	L = 0
	if L < l5 {
		goto H
	}
	N = L
I:
	o = l2
	z = l3
	O = N + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P != 0 {
		goto K
	}
	if d == 0 {
		goto b
	}
	Q = l4 - l5
	if uint32(Q) <= uint32(l4) {
		goto L
	}
	R = 0
M:
	A = l3 + l5<<2
	S = R + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S - 1
	if T == 0 {
		goto b
	}
	B = -1
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4979(m, l0, 0, B, B, aV, 1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[98]))
	if aX == 0 {
		A = A + 4
		S = T
		goto N
	}
	y = B
	goto f
H:
	N = l5
	goto I
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4979(m, l0, l1, aQ, aR, aS, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[98]))
	if aU == 0 {
		o = o + 8
		z = z + 4
		O = P
		goto J
	}
	goto c
a:
	m.StepsLeft = b
	return 0
L:
	R = Q
	goto M
y:
	V = l5
	goto z
B:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p == -1 {
		goto O
	}
	Y = l1 + p
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = Z - p
	if 2 <= uint32(e) {
		goto P
	}
	if p == Z {
		goto Q
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[36])))
	q = a3
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a4&64 != 0 {
		goto R
	}
	ab = 262
S:
	D = ab
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	a7 = Fn4452(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a9 == 0 {
		i = i + 8
		C = C + 4
		W = X
		goto A
	}
	goto c
O:
	if d != 0 {
		D = 1
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	D = 6
	goto h
P:
	m.StepsLeft = b - 1
	j = Fn4876(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aa = j + 16
	if e != 0 {
		goto V
	}
W:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aa))) = uint8(a0)
	q = j
	goto g
V:
	base.MemoryCopy(m, aa, Y, e)
	goto W
Q:
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	q = a1
	goto g
R:
	ab = 6
	goto S
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4983(m, l0, ac, c, base.B2i32(a5 == -1))
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto U
C:
	ae = ad
	goto D
F:
	m.StepsLeft = b - 1
	ba = Fn4436(m, l0, ah, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto G
l:
	ai = 0
	if ai < l5 {
		goto X
	}
	aj = ai
Y:
	r = l2
	ak = aj + 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = ak - 1
	if al != 0 {
		goto aa
	}
	if d == 0 {
		goto b
	}
	am = l4 - l5
	if uint32(am) <= uint32(l4) {
		goto ab
	}
	an = 0
ac:
	ao = an + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ao - 1
	if ap == 0 {
		goto b
	}
	F = -1
	aq = 0
	m.StepsLeft = b - 1
	Fn4979(m, l0, aq, F, F, aq, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[98]))
	if bk == 0 {
		ao = ap
		goto ad
	}
	y = F
	goto f
X:
	aj = l5
	goto Y
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(r+4)))
	m.StepsLeft = b - 1
	Fn4979(m, l0, l1, bf, bg, 0, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[98]))
	if bi == 0 {
		r = r + 8
		ak = al
		goto Z
	}
	goto c
ab:
	an = am
	goto ac
m:
	as = l5
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto ae
	}
	av = l1 + t
	aw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	f = aw - t
	if 2 <= uint32(f) {
		goto af
	}
	if t == aw {
		goto ag
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[36])))
	u = bq
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if br&64 != 0 {
		goto ah
	}
	ay = 262
ai:
	G = ay
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	m.StepsLeft = b - 1
	bs = Fn4452(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[98]))
	if bu == 0 {
		s = s + 8
		at = au
		goto o
	}
	goto c
ae:
	if d != 0 {
		G = 1
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	G = 6
	goto j
af:
	m.StepsLeft = b - 1
	k = Fn4876(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ax = k + 16
	if f != 0 {
		goto aj
	}
ak:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ax))) = uint8(bn)
	u = k
	goto i
aj:
	base.MemoryCopy(m, ax, av, f)
	goto ak
ag:
	bo = *(*int32)(unsafe.Add(a, _consts[35]))
	u = bo
	goto i
ah:
	ay = 6
	goto ai
q:
	aA = az
	goto r
t:
	if l6&3 == 0 {
		g = l6
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if by == 0 {
		goto al
	}
	v = l6 + 1
	if v&3 == 0 {
		g = v
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bz == 0 {
		l = v
		goto e
	}
	w = l6 + 2
	if w&3 == 0 {
		g = w
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bA == 0 {
		l = w
		goto e
	}
	aD = 3
	x = l6 + aD
	if x&aD == 0 {
		g = x
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bB == 0 {
		l = x
		goto e
	}
	H = l6 + 4
	if H&3 != 0 {
		l = H
		goto e
	}
	g = H
d:
	aE = g - 5
	aF = g - 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 4
	aH = aE + aG
	I = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = I
		goto am
	}
	aK = aH
	J = I
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	aM = aK + aL
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bC != 0 {
		aK = aM
		J = J + aL
		goto an
	}
	l = aM
e:
	h = l - l6
ao:
	m.StepsLeft = b - 1
	n = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aN = n + 16
	if h != 0 {
		goto ap
	}
aq:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aN))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	bF = Fn4444(m, l0, 8537404, 4, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto u
al:
	h = 0
	goto ao
ap:
	base.MemoryCopy(m, aN, l6, h)
	goto aq
v:
	aO = -1
	goto w
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, c, bn, bo, bp, bq, br, bs, i, bt, j, bu, aa, k, bv, r int32
	var d, ab, ac, ad, ae, s, af, ag, ah, t, ai, aj, bw, g, h, u int32
	var ak, v, bx, w, by, bz, al, bA, am, an, ao, bB, ap, l, x, aq int32
	var y, bC, z, bD, bE, ar, bF, as, at, au, av, bG, A, bH, B, bI int32
	var C, bJ, bK, bL, aw, D, bM, bN, ax, ay, az, bO, aA, bP, E, bQ int32
	var aB, aC, bR, aD, n, bS, bT, bU, bV, F, e, aE, aF, bW, bX, G int32
	var aG, H, bY, I, bZ, b0, aH, b1, aI, aJ, aK, aL, b2, b3, b4, J int32
	var aM, K, b5, L, b6, b7, aN, b8, aO, aP, aQ, aR, b9, ca, cb, cc int32
	var cd, ce, aS, o, N, aT, O, cf, P, cg, ch, aU, ci, aV, aW, aX int32
	var aY, cj, ck, aZ, p, Q, a0, R, cl, S, cm, cn, a1, co, a2, a3 int32
	var a4, a5, cp, cq, a6, cr, f, T, q, U, a7, V, cs, W, ct, cu int32
	var a8, cv, a9, ba, bb, bc, cw, cx, cy, bd, cz, X, be, Y, cA, Z int32
	var cB, cC, bf, cD, bg, bh, bi, bj, cE, cF, cG, bk, cH, bl, cI int32
	var cJ int64
	var cK float64
	_, _, _, _, _, _, _, _, _ = by, bD, bJ, bZ, b6, cg, cm, ct, cB
	bm = m.G0
	c = bm - 32
	m.G0 = c
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bn == 11 {
		goto h
	}
i:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if br != 0 {
		goto j
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ax&4 != 0 {
		goto l
	}
	ay = 8503326
m:
	if ax&1 != 0 {
		goto n
	}
	az = ay
o:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if bO&32 != 0 {
		goto p
	}
	aA = 8593637
q:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if bP&33554431 == 0 {
		goto f
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cJ
	m.StepsLeft = b - 1
	E = Fn4662(m, c+24)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	e = E
	aE = 0
	aF = E + 16
r:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8578771, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bX - 2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	}
	m.StepsLeft = b - 1
	a6 = Fn4570(m, l2)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	f = a6
	T = a6
y:
	q = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto z
	}
	W = q
A:
	m.StepsLeft = b - 1
	ct = Fn4905(m, l0, W, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = W
	bb = cv
B:
	if q != 0 {
		goto C
	}
D:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ba
	if f == 0 {
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cx&64 != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = cy - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = be + 3
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(cA) {
		bg = be
		bh = X
		bi = Y
		goto F
	}
	Z = Y
G:
	m.StepsLeft = b - 1
	cB = Fn4905(m, l0, Z, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = cD
	bh = bf
	bi = Z
F:
	bj = bg + bh
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(bj)+18)) = uint8(cE)
	cF = int32(*(*uint16)(unsafe.Add(a, _consts[108])))
	*(*uint16)(unsafe.Add(a, uint32(bj)+16)) = uint16(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = bi
	if aE != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bk&64 != 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = cH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto c
	}
	if bk&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	bp = Fn702(m, l2, l1, bo)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == -1 {
		goto c
	}
	goto i
a:
	m.StepsLeft = b
	return
j:
	if l3&3 == 0 {
		d = l3
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bs == 0 {
		goto I
	}
	i = l3 + 1
	if i&3 == 0 {
		d = i
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bt == 0 {
		g = i
		goto e
	}
	j = l3 + 2
	if j&3 == 0 {
		d = j
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bu == 0 {
		g = j
		goto e
	}
	aa = 3
	k = l3 + aa
	if k&aa == 0 {
		d = k
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bv == 0 {
		g = k
		goto e
	}
	r = l3 + 4
	if r&3 != 0 {
		g = r
		goto e
	}
	d = r
d:
	ab = d - 5
	ac = d - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	s = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = s
		goto J
	}
	ah = ae
	t = s
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bw != 0 {
		ah = aj
		t = t + ai
		goto K
	}
	g = aj
e:
	h = g - l3
L:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto M
	}
	w = h
N:
	m.StepsLeft = b - 1
	by = Fn4905(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = w
	an = al
	ao = bA
O:
	if h != 0 {
		goto P
	}
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = am
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto R
	}
	z = l
S:
	m.StepsLeft = b - 1
	bD = Fn4905(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = z
	at = ar
	au = bF
T:
	if l != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = as
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bI) {
		aw = A
		D = B
		goto X
	}
	C = B
Y:
	m.StepsLeft = b - 1
	bJ = Fn4905(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = bL
	D = C
X:
	bM = 10
	*(*uint8)(unsafe.Add(a, uint32(aw+D+15))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = D
	goto k
I:
	h = 0
	goto L
M:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = ak + h
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(bx) {
		am = v
		an = u
		ao = ak
		goto O
	}
	w = v
	goto N
P:
	base.MemoryCopy(m, an+ao+16, l3, h)
	goto Q
R:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aq + l
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bC) {
		as = y
		at = x
		au = aq
		goto T
	}
	z = y
	goto S
U:
	av = 16
	base.MemoryCopy(m, at+au+av, ap+av, l)
	goto V
W:
	C = 1
	goto Y
l:
	ay = 8480352
	goto m
n:
	az = 8518399
	goto o
p:
	aA = 8579361
	goto q
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aB == 10 {
		goto Z
	}
	aD = l2
	n = aB
aa:
	if n == 0 {
		goto ab
	}
	if n == 8 {
		goto ac
	}
	m.StepsLeft = b - 1
	bV = Fn656(m, n)
	a = m.M
	b = m.StepsLeft
	F = bV
g:
	e = 0
	aE = 1
	aF = F
	goto r
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	n = bR
	goto aa
ab:
	F = 8463158
	goto g
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(aD)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	F = bU + 16
	goto g
v:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 0
	T = cq
	goto y
t:
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+244))
	p = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto ad
	}
	S = p
ae:
	m.StepsLeft = b - 1
	cm = Fn4905(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = S
	a4 = co
af:
	if p != 0 {
		goto ag
	}
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = a3
	goto b
s:
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+240))
	o = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto ai
	}
	P = o
aj:
	m.StepsLeft = b - 1
	cg = Fn4905(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = aU
	aW = P
	aX = ci
ak:
	if o != 0 {
		goto al
	}
am:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = aW
	goto b
u:
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	Fn4907(m, l0, cK, cc, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
x:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto an
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aM + 6
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(b5) {
		aO = aM
		aP = J
		aQ = K
		goto ao
	}
	L = K
ap:
	m.StepsLeft = b - 1
	b6 = Fn4905(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = b8
	aP = aN
	aQ = L
ao:
	aR = aO + aP
	b9 = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(aR)+20)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = aQ
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = aG + 5
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(bY) {
		aI = aG
		aJ = G
		aK = H
		goto ar
	}
	I = H
as:
	m.StepsLeft = b - 1
	bZ = Fn4905(m, l0, I, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = b1
	aJ = aH
	aK = I
ar:
	aL = aI + aJ
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(aL)+20)) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aK
	goto b
aq:
	I = 5
	goto as
an:
	L = 6
	goto ap
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aT + o
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(cf) {
		aV = N
		aW = O
		aX = aT
		goto ak
	}
	P = O
	goto aj
al:
	aY = 16
	base.MemoryCopy(m, aV+aX+aY, aS+aY, o)
	goto am
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = a0 + p
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(cl) {
		a2 = Q
		a3 = R
		a4 = a0
		goto af
	}
	S = R
	goto ae
ag:
	a5 = 16
	base.MemoryCopy(m, a2+a4+a5, aZ+a5, p)
	goto ah
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = a7 + q
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(cs) {
		a9 = U
		ba = V
		bb = a7
		goto B
	}
	W = V
	goto A
C:
	bc = 16
	base.MemoryCopy(m, a9+bb+bc, T+bc, q)
	goto D
E:
	Z = 3
	goto G
H:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bc, h, ab, ac, bd, A, ad, ae, af, be, bf, B, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, bg, bh, d, C, f, aq, bi, bj, ar int32
	var bk, k, D, bl, bm, bn, bo, s, l, bp, as, at, E, F, au, av int32
	var bq, br, aw, t, ax, u, ay, bs, n, bt, bu, az, bv, aA, bw, G int32
	var aB, e, aC, g, H, i, aD, bx, by, I, J, bz, aE, K, aF, v int32
	var w, bA, aG, bB, bC, aH, L, aI, N, aJ, bD, bE, bF, bG, aK, O int32
	var x, aL, bH, bI, P, Q, aM, bJ, aN, bK, o, bL, aO, bM, aP, aQ int32
	var bN, aR, bO, bP, R, bQ, bR, aS, bS, S, bT, bU, aT, bV, aU, aV int32
	var bW, bX, aW, aX, bY, bZ, b0, c, b1, b2, b3, p, b4, b5, b6, b7 int32
	var aY, b8, aZ, b9, ca, a0, cb, cc, q, a1, cd, ce, T, U, cf, a2 int32
	var cg, ch, ci, a3, cj, ck, cl, cm, a4, cn, V, j, a5, co, cp, W int32
	var X, cq, a6, Y, a7, y, z, cr, a8, cs, ct, a9, Z, ba, aa, bb int32
	var cu int64
	_, _, _, _ = bn, bx, bZ, co
	r = 0
	bc = m.G0
	h = bc - 32
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-3) <= 4294967293 {
		goto v
	}
	A = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 6 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bf
j:
	ag = 0
	if ab == 1 {
		d = ag
		goto g
	}
	ah = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 8 {
		goto x
	}
	if ai == 1 {
		d = ag
		goto g
	}
	aj = ah
	ak = 2
	al = 19
y:
	am = 9
	an = al
	ao = aj
	ap = ak
z:
	m.StepsLeft = b - 1
	Fn661(m, am, ap, 0, an, ao)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if f == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	if base.B2i32(k == D)|base.B2i32(d == D) == D {
		goto B
	}
	e = k
C:
	if d != 0 {
		goto D
	}
	aC = C - 12
E:
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bE = Fn5526(m, h+12, B)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == -1 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = bG & 7
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = 0
	if aK&1|base.B2i32(O == x) != 0 {
		goto k
	}
	if base.B2i32(x == 0)|base.B2i32(3 < uint32(aK)) != 0 {
		P = aL
		goto l
	}
	m.StepsLeft = b - 1
	bH = Fn4616(m, x, O)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bI = Fn4616(m, O, x)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		P = aL
		goto l
	}
k:
	P = 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P == 0 {
		goto G
	}
	if Q&512 != 0 {
		goto H
	}
	if d == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aN != 0 {
		goto I
	}
J:
	o = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = o + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if bM != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = 0
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(aP&4 == aQ)|base.B2i32(uint32(bN) < 1073741824) == aQ {
		goto L
	}
	if aP&1 == 0 {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
x:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = bh
	goto g
v:
	ac = 1
	m.StepsLeft = b - 1
	Fn660(m, ac, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		am = ac
		an = r
		ao = r
		ap = r
		goto z
	}
b:
	m.StepsLeft = b
	return
w:
	ae = 1
	if ad == ae {
		B = r
		goto j
	}
	m.StepsLeft = b - 1
	af = Fn678(m, A, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if af != 0 {
		B = af
		goto j
	}
	aj = A
	ak = ae
	al = 5
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq != 0 {
		goto M
	}
N:
	ar = 0
	m.StepsLeft = b - 1
	Fn4371(m, ar, 8410174, ar)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
M:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[113]))
	if bi == bj {
		goto a
	}
	goto N
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
O:
	if c == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cm) < 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn4279(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if a4 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if V == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 == 0 {
		goto P
	}
	W = a5
Q:
	X = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(X+(cq|W)<<2)))
	if a6 == -1 {
		goto n
	}
	Y = a6 + X
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a7 == j {
		aa = Y
		goto o
	}
	y = Y
	z = a7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(cr != W) != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a8 != cs {
		goto p
	}
	m.StepsLeft = b - 1
	ct = Fn6380(m, z+16, j+16, a8)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		aa = y
		goto o
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if a9 == -1 {
		goto n
	}
	Z = a9 + X
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if ba != j {
		y = Z
		z = ba
		goto R
	}
	aa = Z
o:
	bb = aa
S:
	if bb == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if b1 == 0 {
		goto O
	}
	if c == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if b2 == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	p = Fn4297(m, c, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b5&8 != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b7 | 8
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if b8&64 != 0 {
		goto T
	}
	aZ = 262
U:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aZ
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+212))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = 0
	m.StepsLeft = b - 1
	Fn3107(m, b9, c, ca, l1, 1, h+16, a0, a0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cc != 10 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 - 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if a2&65280 == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cg + 1
h:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ch & -9
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 == 0 {
		goto W
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ck&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
X:
	bY = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	bZ = Fn498(m, bY, 8455345, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto a
B:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bl&16 != 0 {
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s != l {
		goto Z
	}
	n = k
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(C-12)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bu == az {
		G = n
		goto q
	}
	if n != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	aA = Fn4404(m, az+88, bt)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto ad
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	G = bw
q:
	aB = G
ae:
	e = aB
	goto C
Y:
	bm = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	bn = Fn498(m, bm, 8426421, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
Z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bp&1 != 0 {
		goto af
	}
	aw = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(t == l)
	if t == l {
		u = ax
		goto i
	}
	if t != 0 {
		aw = t
		goto ag
	}
	u = ax
i:
	ay = u
ah:
	if ay == 0 {
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bs
	goto aa
af:
	as = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if as == 0 {
		goto ai
	}
	at = as + 1
	E = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = at - 1
	au = 0
	av = base.B2i32(F != au)
	if F == au {
		u = av
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+288))
	br = *(*int32)(unsafe.Add(a, uint32(bq+E)))
	if br != l {
		at = F
		E = E + 4
		goto aj
	}
	u = av
	goto i
ai:
	ay = 0
	goto ah
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bv&4 != 0 {
		G = n
		goto q
	}
	goto ac
ad:
	aB = 0
	goto ae
D:
	aC = d + 16
	goto E
F:
	if d != 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if bD != 0 {
		goto f
	}
	goto c
ak:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H == 0 {
		c = d
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD == 0 {
		goto al
	}
	I = aD
am:
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(J+(bz|I)<<2)))
	if aE == -1 {
		goto r
	}
	K = aE + J
	aF = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aF == i {
		N = K
		goto s
	}
	v = K
	w = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bA != I) != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aG != bB {
		goto t
	}
	m.StepsLeft = b - 1
	bC = Fn6380(m, w+16, i+16, aG)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		N = v
		goto s
	}
t:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aH == -1 {
		goto r
	}
	L = aH + J
	aI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aI != i {
		v = L
		w = aI
		goto an
	}
	N = L
s:
	aJ = N
ao:
	if aJ == 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
al:
	m.StepsLeft = b - 1
	bx = Fn4386(m, i)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = by
	goto am
r:
	aJ = 0
	goto ao
G:
	if Q&16 == 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
H:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aM == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	if Q&16 == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bP == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if R&1 != 0 {
		goto ap
	}
	aS = R
aq:
	if aS != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4331(m, g)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if S&1 != 0 {
		goto ar
	}
	aT = S
as:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = aT + bV<<4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if aV == 12 {
		goto at
	}
	aW = aV
au:
	if aW&255 != 0 {
		goto av
	}
	aX = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	goto a
I:
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bK != 0 {
		goto m
	}
	goto J
L:
	m.StepsLeft = b - 1
	aR = Fn4279(m, o)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if aR != 0 {
		o = aR
		goto K
	}
	goto a
ap:
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+R)))
	aS = bR
	goto aq
ar:
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+S)))
	aT = bU
	goto as
at:
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	aW = bX
	goto au
av:
	aX = 3
	goto aw
T:
	aZ = 6
	goto U
V:
	cu = *(*int64)(unsafe.Add(a, uint32(q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(l1))) = cu
	m.StepsLeft = b - 1
	Fn4869(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto h
W:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto a
P:
	m.StepsLeft = b - 1
	co = Fn4386(m, j)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = cp
	goto Q
n:
	bb = 0
	goto S
}
func Fn5554(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aN, b, aO, aP, aQ, f, K, aR, aS, L, aT, N, O, aU, aV, j int32
	var aW, P, Q, aX, aY, R, g, k, aZ, a0, a1, S, a2, T, U, V int32
	var W, l, a3, a4, a5, X, a6, Y, Z, a7, t, aa, a8, a9, u, ba int32
	var bb, ab, bc, ac, ad, ae, bd, be, bf, bg, bh, bi, n, o, bj, bk int32
	var v, af, w, bl, x, bm, bn, ag, bo, ah, ai, p, aj, y, bp, bq int32
	var br, ak, bs, al, am, bt, an, bu, ao, z, q, A, ap, B, bv, C int32
	var bw, bx, aq, by, r, ar, as, at, au, D, bz, bA, bB, av, bC, aw int32
	var ax, ay, bD, bE, bF, bG, az, bH, E, aA, F, bI, G, bJ, bK, aB int32
	var bL, aC, aD, aE, aF, bM, bN, bO, s, bP, bQ, bR, aG, bS, H, aH int32
	var bT, d, e, bU, bV, bW, i, bX, bY, h, bZ, aI, aJ, aK, aL, b0 int32
	var b1, I, J, b2, aM int32
	var b3 int64
	_, _, _, _, _, _, _, _, _, _ = aU, a0, a4, ba, bm, bq, bw, bA, bJ, bP
	aN = m.G0
	b = aN - 32
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aO != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if f == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = 12
	O = b + 24
	m.StepsLeft = c - 1
	aU = Fn4905(m, O, N, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	Q = aW + j
	aX = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aX
	b3 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = b3
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = g + P
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aZ) <= uint32(k) {
		goto g
	}
	T = j
	U = N
h:
	if g != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	l = g + 14
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(a3) <= uint32(l) {
		goto k
	}
	Y = W
	Z = k
l:
	a7 = 23840
	*(*uint16)(unsafe.Add(a, uint32(Z+Y)+16)) = uint16(a7)
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if a9 != 0 {
		goto m
	}
	s = g + 15
	if uint32(aa) <= uint32(s) {
		goto n
	}
	aG = t
o:
	bS = 10
	*(*uint8)(unsafe.Add(a, uint32(s+aG+15))) = uint8(bS)
	H = s
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+H)+16)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bU) <= uint32(e) {
		goto q
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bV&64 != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bW != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	i = Fn4877(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bY & -513
	I = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	J = I
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b2&64 != 0 {
		goto s
	}
	aM = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn659(m)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K != 0 {
		goto u
	}
v:
	L = 0
	m.StepsLeft = c - 1
	Fn4371(m, L, 8410174, L)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aS = *(*int32)(unsafe.Add(a, _consts[113]))
	if aR == aS {
		goto b
	}
	goto v
g:
	m.StepsLeft = c - 1
	a0 = Fn4905(m, O, k, 0)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = a2
	goto h
i:
	V = 16
	base.MemoryCopy(m, T+U+V, R+V, g)
	goto j
k:
	m.StepsLeft = c - 1
	a4 = Fn4905(m, b+24, l, 0)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = a6
	goto l
m:
	u = g + 17
	if uint32(aa) <= uint32(u) {
		goto w
	}
	ac = t
	ad = l
x:
	ae = ad + ac
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+18)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[117])))
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = u
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	m.StepsLeft = c - 1
	Fn4908(m, b+24, 8582661, b+16)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = 0
	o = 32
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if uint32(bk) <= uint32(n) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	an = b + 24
	m.StepsLeft = c - 1
	Fn4908(m, an, 8579635, b)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ao+o)))
	if z != 0 {
		goto A
	}
	az = ao
B:
	m.StepsLeft = c - 1
	Fn5329(m, an, az+o+8)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aA + 3
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(F) < uint32(bI) {
		aC = E
		aD = F
		aE = aA
		goto D
	}
	G = F
E:
	m.StepsLeft = c - 1
	bJ = Fn4905(m, b+24, G, 0)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = G
	aE = bL
D:
	aF = aC + aE
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+18)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aD
	n = n + 1
	o = o + 24
	goto y
w:
	m.StepsLeft = c - 1
	ba = Fn4905(m, b+24, u, 0)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	ad = bc
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = af + 4
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(w) < uint32(bl) {
		ah = v
		ai = af
		p = w
		goto G
	}
	x = w
H:
	m.StepsLeft = c - 1
	bm = Fn4905(m, b+24, x, 0)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	ai = bo
	p = x
G:
	*(*int32)(unsafe.Add(a, uint32(ah+ai)+16)) = 175972384
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	y = p + 2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bp) <= uint32(y) {
		goto I
	}
	al = aj
	am = p
J:
	bt = 2685
	*(*uint16)(unsafe.Add(a, uint32(am+al)+16)) = uint16(bt)
	H = y
	goto p
F:
	x = 4
	goto H
I:
	m.StepsLeft = c - 1
	bq = Fn4905(m, b+24, y, 0)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = bs
	goto J
A:
	q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 0 {
		goto K
	}
	C = q
L:
	m.StepsLeft = c - 1
	bw = Fn4905(m, b+24, C, 0)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	r = C
	ar = aq
	as = by
M:
	if q != 0 {
		goto N
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = r
	D = r + 3
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bz) <= uint32(D) {
		goto P
	}
	aw = au
	ax = r
Q:
	ay = ax + aw
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+18)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = bG
	goto B
K:
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ap + q
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(B) < uint32(bv) {
		r = B
		ar = A
		as = ap
		goto M
	}
	C = B
	goto L
N:
	at = 16
	base.MemoryCopy(m, ar+as+at, z+at, q)
	goto O
P:
	m.StepsLeft = c - 1
	bA = Fn4905(m, b+24, D, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = av
	ax = bC
	goto Q
C:
	G = 3
	goto E
n:
	m.StepsLeft = c - 1
	bP = Fn4905(m, b+24, s, 0)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = bR
	goto o
q:
	J = d
	goto r
c:
	m.StepsLeft = c - 1
	h = Fn4873(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(aI) {
		goto R
	}
	aJ = aI
S:
	aK = aJ + 1
	if aK != 0 {
		goto T
	}
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b0&64 != 0 {
		I = h
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 - 1
	I = h
	goto d
R:
	aJ = e
	goto S
T:
	aL = 16
	base.MemoryCopy(m, h+aL, d+aL, aK)
	goto U
s:
	aM = 6
	goto t
}
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ed, c, bS, ee, ef, eg, eh, bT, J, K, ei, bU, bV, av, aw, bW int32
	var bX, ej, ek, bY, W, bZ, X, b0, el, Y, em, b1, b2, ax, en, eo int32
	var ep, eq, Z, er, es, et, eu, ay, ev, b3, ew, ex, ey, b4, ez, eA int32
	var eB, eC, b5, L, N, eD, b6, b7, az, aA, b8, b9, eE, eF, ca, aa int32
	var cb, ab, cc, eG, ac, eH, cd, ce, aB, eI, eJ, eK, eL, aC, eM, ad int32
	var O, eN, cf, cg, aD, aE, ch, ci, eO, eP, cj, ae, ck, af, cl, cm int32
	var eQ, eR, eS, eT, d, t, eU, eV, eW, ag, eX, eY, B, eZ, cn, co int32
	var aF, aG, l, e, P, cp, e0, e1, e2, e3, e4, e5, e6, e7, u, cq int32
	var C, e8, cr, aH, e9, cs, aI, fa, ct, aJ, fb, cu, aK, fc, cv, aL int32
	var fd, cw, cx, fe, aM, cy, ff, cz, cA, ah, fg, aN, fh, fi, aO, fj int32
	var ai, cB, cC, fk, cD, aP, fl, cE, aQ, aR, n, f, Q, cF, fm, fn int32
	var fo, fp, fq, fr, fs, ft, v, cG, D, fu, cH, aS, fv, cI, aT, fw int32
	var cJ, aU, fx, cK, aV, fy, cL, aW, fz, cM, cN, fA, aX, cO, fB, cP int32
	var cQ, aj, fC, aY, fD, fE, aZ, fF, ak, cR, fG, cS, fH, cT, a0, a1 int32
	var cU, o, g, R, cV, fI, fJ, fK, fL, fM, fN, fO, fP, w, cW, E int32
	var fQ, cX, a2, fR, cY, a3, fS, cZ, a4, fT, c0, a5, fU, c1, a6, fV int32
	var c2, c3, fW, a7, c4, fX, c5, c6, al, fY, a8, fZ, f0, a9, f1, am int32
	var c7, c8, f2, c9, ba, f3, da, bb, bc, p, h, S, db, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, x, dc, F, gc, dd, bd, gd, de, be, ge, df int32
	var bf, gf, dg, bg, gg, dh, bh, gh, di, dj, gi, bi, dk, gj, dl, dm int32
	var an, gk, bj, gl, gm, bk, gn, ao, dn, gp, do, gq, dp, bl, bm, dq int32
	var q, i, T, dr, gr, gs, gt, gu, gv, gw, gx, gy, y, ds, G, gz int32
	var dt, bn, gA, du, bo, gB, dv, bp, gC, dw, bq, gD, dx, br, gE, dy int32
	var dz, gF, bs, dA, gG, dB, dC, ap, gH, bt, gI, gJ, bu, gK, aq, dD int32
	var dE, gL, dF, bv, gM, dG, bw, bx, r, j, U, dH, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, z, dI, H, gV, dJ, by, gW, dK, bz, gX, dL, bA int32
	var gY, dM, bB, gZ, dN, bC, g0, dO, dP, g1, bD, dQ, g2, dR, dS, ar int32
	var g3, bE, g4, g5, bF, g6, as, dT, g7, dU, g8, dV, bG, bH, dW, s int32
	var k, V, dX, g9, ha, hb, hc, hd, he, hf, hg, A, dY, I, hh, dZ int32
	var bI, hi, d0, bJ, hj, d1, bK, hk, d2, bL, hl, d3, bM, hm, d4, d5 int32
	var hn, bN, d6, ho, d7, d8, at, hp, bO, hq, hr, bP, hs, au, d9, ht int32
	var ea, eb, hu, bQ, hv, hw, hx, hy, hz, hA, ec, hB, hC, hD, bR, hE int32
	var hF, hG int32
	_ = eS
	ed = m.G0
	c = ed - 128
	m.G0 = c
	if l2 != 0 {
		goto al
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b4
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 116
	m.StepsLeft = b - 1
	eA = Fn698(m, ez, 8462645, c)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == -1 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b5 = *(*int32)(unsafe.Add(a, uint32(eC)))
	L = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	N = *(*int32)(unsafe.Add(a, _consts[122]))
	if L != N {
		goto am
	}
	cd = b5
	ce = L
an:
	aB = c + 80
	m.StepsLeft = b - 1
	eI = Fn5677(m, aB, ce, cd)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aB
	aC = aB
m:
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	ad = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	if ad == O {
		goto n
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if eN&1 != 0 {
		goto ao
	}
	cj = ad
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ck = base.B2i32(ae == O)
	if ae == O {
		af = ck
		goto c
	}
	if ae != 0 {
		cj = ae
		goto ap
	}
	af = ck
c:
	cl = af
aq:
	if cl != 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if cm != 0 {
		goto ar
	}
as:
	eR = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	eS = Fn498(m, eR, 8507645, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
al:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	bS = 16
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 120
	m.StepsLeft = b - 1
	ef = Fn698(m, ee, 8463225, c+bS)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == -1 {
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bT = *(*int32)(unsafe.Add(a, uint32(eh)))
	J = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	K = *(*int32)(unsafe.Add(a, _consts[122]))
	if J != K {
		goto at
	}
	b1 = bT
	b2 = J
au:
	ax = c + 80
	m.StepsLeft = b - 1
	en = Fn5677(m, ax, b2, b1)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ax
	Z = ax
av:
	er = *(*int32)(unsafe.Add(a, uint32(Z)))
	es = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	et = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	eu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eu
	ay = c + 96
	ev = *(*int32)(unsafe.Add(a, _consts[125]))
	b3 = c + 32
	m.StepsLeft = b - 1
	ew = Fn708(m, ay, ev, 2, b3, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, b3)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ew == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ay
	aC = ay
	goto m
a:
	m.StepsLeft = b
	return
aw:
	ep = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ep + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Z = eq
	goto av
at:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if ei&1 != 0 {
		goto ax
	}
	bY = J
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	bZ = base.B2i32(W == K)
	if W == K {
		X = bZ
		goto d
	}
	if W != 0 {
		bY = W
		goto ay
	}
	X = bZ
d:
	b0 = X
az:
	el = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(el)))
	if b0 == 0 {
		goto aw
	}
	em = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	b1 = Y
	b2 = em
	goto au
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(J)+272))
	if bU == 0 {
		goto aA
	}
	bV = bU + 1
	av = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bV - 1
	bW = 0
	bX = base.B2i32(aw != bW)
	if aw == bW {
		X = bX
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J)+288))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+av)))
	if ek != K {
		bV = aw
		av = av + 4
		goto aB
	}
	X = bX
	goto d
aA:
	b0 = 0
	goto az
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eK + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aC = eL
	goto m
am:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if eD&1 != 0 {
		goto aD
	}
	ca = L
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	cb = base.B2i32(aa == N)
	if aa == N {
		ab = cb
		goto e
	}
	if aa != 0 {
		ca = aa
		goto aE
	}
	ab = cb
e:
	cc = ab
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ac = *(*int32)(unsafe.Add(a, uint32(eG)))
	if cc == 0 {
		goto aC
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	cd = ac
	ce = eH
	goto an
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+272))
	if b6 == 0 {
		goto aG
	}
	b7 = b6 + 1
	az = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = b7 - 1
	b8 = 0
	b9 = base.B2i32(aA != b8)
	if aA == b8 {
		ab = b9
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(L)+288))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+az)))
	if eF != N {
		b7 = aA
		az = az + 4
		goto aH
	}
	ab = b9
	goto e
aG:
	cc = 0
	goto aF
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = d - 88
	m.StepsLeft = b - 1
	Fn5678(m, t)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eV = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d-84))) = ag
	*(*int32)(unsafe.Add(a, uint32(t))) = eV
	eX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(d-80))) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*uint8)(unsafe.Add(a, uint32(d-68))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d-72))) = -1
	*(*int32)(unsafe.Add(a, uint32(d-76))) = eY
	B = d - 36
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	co = cn + 44
	aF = 8452541
	aG = 14
	l = 5381
	e = ag
	P = ag
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = aG + P
	if 8 <= uint32(cp) {
		goto aJ
	}
	C = aF - P
	switch cp - 1 {
	case 0:
		goto aK
	case 1:
		cv = l
		aL = C
		goto o
	case 2:
		goto aL
	case 3:
		ct = l
		aJ = C
		goto p
	case 4:
		goto aM
	case 5:
		cr = l
		aH = C
		goto q
	case 6:
		goto aN
	default:
		aM = l
	}
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(co)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cz = cy + (ff|aM)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == -1 {
		goto aQ
	}
	ah = cA + cy
	fg = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if fg != aM|-2147483648 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if aN == 0 {
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if fh != aG {
		goto f
	}
	m.StepsLeft = b - 1
	fi = Fn6380(m, aN+16, aF, aG)
	a = m.M
	b = m.StepsLeft
	if fi == 0 {
		aO = ah
		goto r
	}
f:
	cz = ah + 12
	goto aP
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+272))
	if cf == 0 {
		goto aR
	}
	cg = cf + 1
	aD = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = cg - 1
	ch = 0
	ci = base.B2i32(aE != ch)
	if aE == ch {
		af = ci
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+288))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+aD)))
	if eP != O {
		cg = aE
		aD = aD + 4
		goto aS
	}
	af = ci
	goto c
aR:
	cl = 0
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4547(m, cm)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto as
aT:
	if aO != 0 {
		goto aU
	}
	ai = 0
aV:
	cB = d + -64
	*(*int32)(unsafe.Add(a, uint32(cB))) = ai
	cC = 0
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if fk != l1 {
		goto aW
	}
	cD = cC
aX:
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD
	aP = 0
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	cE = fl + 44
	aQ = 8452556
	aR = 12
	n = 5381
	f = aP
	Q = aP
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = aR + Q
	if 8 <= uint32(cF) {
		goto aZ
	}
	D = aQ - Q
	switch cF - 1 {
	case 0:
		goto a0
	case 1:
		cL = n
		aW = D
		goto s
	case 2:
		goto a1
	case 3:
		cJ = n
		aU = D
		goto t
	case 4:
		goto a2
	case 5:
		cH = n
		aS = D
		goto u
	case 6:
		goto a3
	default:
		aX = n
	}
a4:
	cO = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cP = cO + (fB|aX)<<2
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == -1 {
		goto a6
	}
	aj = cQ + cO
	fC = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fC != aX|-2147483648 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if aY == 0 {
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if fD != aR {
		goto g
	}
	m.StepsLeft = b - 1
	fE = Fn6380(m, aY+16, aQ, aR)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		aZ = aj
		goto v
	}
g:
	cP = aj + 12
	goto a5
aJ:
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))))
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))))
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))))
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))))
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))))
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))))
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))))
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))))
	u = 33
	cq = 8
	l = e0 + (e1+(e2+(e3+(e4+(e5+(e6+(e7+l*u)*u)*u)*u)*u)*u)*u)*u
	e = e + cq
	P = P - cq
	goto aI
w:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	aM = fe + cw*33
	goto aO
o:
	fd = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	cw = fd + cv*33
	cx = aL + 1
	goto w
x:
	fc = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	cv = fc + cu*33
	aL = aK + 1
	goto o
p:
	fb = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	cu = fb + ct*33
	aK = aJ + 1
	goto x
y:
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	ct = fa + cs*33
	aJ = aI + 1
	goto p
q:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	cs = e9 + cr*33
	aI = aH + 1
	goto y
aN:
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))))
	cr = e8 + l*33
	aH = aF - P + 1
	goto q
aK:
	cw = l
	cx = C
	goto w
aL:
	cu = l
	aK = C
	goto x
aM:
	cs = l
	aI = C
	goto y
r:
	goto aT
aQ:
	aO = 0
	goto r
aU:
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	ai = fj
	goto aV
aW:
	cD = ai
	goto aX
a7:
	if aZ != 0 {
		goto a8
	}
	ak = aP
a9:
	cR = d - 60
	*(*int32)(unsafe.Add(a, uint32(cR))) = ak
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if fG != l1 {
		goto ba
	}
	cS = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	cT = fH + 44
	a0 = 8458779
	a1 = 15
	cU = 0
	o = 5381
	g = cU
	R = cU
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = a1 + R
	if 8 <= uint32(cV) {
		goto bd
	}
	E = a0 - R
	switch cV - 1 {
	case 0:
		goto be
	case 1:
		c1 = o
		a6 = E
		goto z
	case 2:
		goto bf
	case 3:
		cZ = o
		a4 = E
		goto A
	case 4:
		goto bg
	case 5:
		cX = o
		a2 = E
		goto B
	case 6:
		goto bh
	default:
		a7 = o
	}
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	c5 = c4 + (fX|a7)<<2
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == -1 {
		goto bk
	}
	al = c6 + c4
	fY = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if fY != a7|-2147483648 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if a8 == 0 {
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if fZ != a1 {
		goto h
	}
	m.StepsLeft = b - 1
	f0 = Fn6380(m, a8+16, a0, a1)
	a = m.M
	b = m.StepsLeft
	if f0 == 0 {
		a9 = al
		goto C
	}
h:
	c5 = al + 12
	goto bj
aZ:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))))
	fn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))))
	fo = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))))
	fp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))))
	fr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))))
	fs = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
	ft = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
	v = 33
	cG = 8
	n = fm + (fn+(fo+(fp+(fq+(fr+(fs+(ft+n*v)*v)*v)*v)*v)*v)*v)*v
	f = f + cG
	Q = Q - cG
	goto aY
D:
	fA = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	aX = fA + cM*33
	goto a4
s:
	fz = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	cM = fz + cL*33
	cN = aW + 1
	goto D
E:
	fy = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	cL = fy + cK*33
	aW = aV + 1
	goto s
t:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	cK = fx + cJ*33
	aV = aU + 1
	goto E
F:
	fw = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	cJ = fw + cI*33
	aU = aT + 1
	goto t
u:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	cI = fv + cH*33
	aT = aS + 1
	goto F
a3:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
	cH = fu + n*33
	aS = aQ - Q + 1
	goto u
a0:
	cM = n
	cN = D
	goto D
a1:
	cK = n
	aV = D
	goto E
a2:
	cI = n
	aT = D
	goto F
v:
	goto a7
a6:
	aZ = 0
	goto v
a8:
	fF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = fF
	goto a9
ba:
	cS = ak
	goto bb
bl:
	if a9 != 0 {
		goto bm
	}
	am = cC
bn:
	c7 = d - 56
	*(*int32)(unsafe.Add(a, uint32(c7))) = am
	c8 = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if f2 != l1 {
		goto bo
	}
	c9 = c8
bp:
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	ba = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	da = f3 + 44
	bb = 8458763
	bc = 15
	p = 5381
	h = ba
	S = ba
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = bc + S
	if 8 <= uint32(db) {
		goto br
	}
	F = bb - S
	switch db - 1 {
	case 0:
		goto bs
	case 1:
		dh = p
		bh = F
		goto G
	case 2:
		goto bt
	case 3:
		df = p
		bf = F
		goto H
	case 4:
		goto bu
	case 5:
		dd = p
		bd = F
		goto I
	case 6:
		goto bv
	default:
		bi = p
	}
bw:
	dk = *(*int32)(unsafe.Add(a, uint32(da)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dl = dk + (gj|bi)<<2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm == -1 {
		goto by
	}
	an = dm + dk
	gk = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if gk != bi|-2147483648 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bj == 0 {
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if gl != bc {
		goto i
	}
	m.StepsLeft = b - 1
	gm = Fn6380(m, bj+16, bb, bc)
	a = m.M
	b = m.StepsLeft
	if gm == 0 {
		bk = an
		goto J
	}
i:
	dl = an + 12
	goto bx
bd:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))))
	fK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))))
	fN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))))
	fO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))))
	fP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
	w = 33
	cW = 8
	o = fI + (fJ+(fK+(fL+(fM+(fN+(fO+(fP+o*w)*w)*w)*w)*w)*w)*w)*w
	g = g + cW
	R = R - cW
	goto bc
K:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(c3))))
	a7 = fW + c2*33
	goto bi
z:
	fV = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	c2 = fV + c1*33
	c3 = a6 + 1
	goto K
L:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	c1 = fU + c0*33
	a6 = a5 + 1
	goto z
A:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	c0 = fT + cZ*33
	a5 = a4 + 1
	goto L
M:
	fS = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	cZ = fS + cY*33
	a4 = a3 + 1
	goto A
B:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	cY = fR + cX*33
	a3 = a2 + 1
	goto M
bh:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
	cX = fQ + o*33
	a2 = a0 - R + 1
	goto B
be:
	c2 = o
	c3 = E
	goto K
bf:
	c0 = o
	a5 = E
	goto L
bg:
	cY = o
	a3 = E
	goto M
C:
	goto bl
bk:
	a9 = 0
	goto C
bm:
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	am = f1
	goto bn
bo:
	c9 = am
	goto bp
bz:
	if bk != 0 {
		goto bA
	}
	ao = ba
bB:
	dn = d - 52
	*(*int32)(unsafe.Add(a, uint32(dn))) = ao
	gp = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if gp != l1 {
		goto bC
	}
	do = 0
bD:
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	gq = *(*int32)(unsafe.Add(a, uint32(B)))
	dp = gq + 44
	bl = 8458795
	bm = 13
	dq = 0
	q = 5381
	i = dq
	T = dq
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = bm + T
	if 8 <= uint32(dr) {
		goto bF
	}
	G = bl - T
	switch dr - 1 {
	case 0:
		goto bG
	case 1:
		dx = q
		br = G
		goto N
	case 2:
		goto bH
	case 3:
		dv = q
		bp = G
		goto O
	case 4:
		goto bI
	case 5:
		dt = q
		bn = G
		goto P
	case 6:
		goto bJ
	default:
		bs = q
	}
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dB = dA + (gG|bs)<<2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == -1 {
		goto bM
	}
	ap = dC + dA
	gH = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if gH != bs|-2147483648 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bt == 0 {
		goto j
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if gI != bm {
		goto j
	}
	m.StepsLeft = b - 1
	gJ = Fn6380(m, bt+16, bl, bm)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		bu = ap
		goto Q
	}
j:
	dB = ap + 12
	goto bL
br:
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))))
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))))
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[152]))))
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[153]))))
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))))
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[155]))))
	ga = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[156]))))
	gb = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))))
	x = 33
	dc = 8
	p = f4 + (f5+(f6+(f7+(f8+(f9+(ga+(gb+p*x)*x)*x)*x)*x)*x)*x)*x
	h = h + dc
	S = S - dc
	goto bq
R:
	gi = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	bi = gi + di*33
	goto bw
G:
	gh = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	di = gh + dh*33
	dj = bh + 1
	goto R
S:
	gg = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dh = gg + dg*33
	bh = bg + 1
	goto G
H:
	gf = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	dg = gf + df*33
	bg = bf + 1
	goto S
T:
	ge = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	df = ge + de*33
	bf = be + 1
	goto H
I:
	gd = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	de = gd + dd*33
	be = bd + 1
	goto T
bv:
	gc = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))))
	dd = gc + p*33
	bd = bb - S + 1
	goto I
bs:
	di = p
	dj = F
	goto R
bt:
	dg = p
	bg = F
	goto S
bu:
	de = p
	be = F
	goto T
J:
	goto bz
by:
	bk = 0
	goto J
bA:
	gn = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = gn
	goto bB
bC:
	do = ao
	goto bD
bN:
	if bu != 0 {
		goto bO
	}
	aq = c8
bP:
	dD = d - 48
	*(*int32)(unsafe.Add(a, uint32(dD))) = aq
	dE = 0
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if gL != l1 {
		goto bQ
	}
	dF = dE
bR:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF
	bv = 0
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	dG = gM + 44
	bw = 8458809
	bx = 11
	r = 5381
	j = bv
	U = bv
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bx + U
	if 8 <= uint32(dH) {
		goto bT
	}
	H = bw - U
	switch dH - 1 {
	case 0:
		goto bU
	case 1:
		dN = r
		bC = H
		goto U
	case 2:
		goto bV
	case 3:
		dL = r
		bA = H
		goto V
	case 4:
		goto bW
	case 5:
		dJ = r
		by = H
		goto W
	case 6:
		goto bX
	default:
		bD = r
	}
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	dR = dQ + (g2|bD)<<2
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS == -1 {
		goto b0
	}
	ar = dS + dQ
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if g3 != bD|-2147483648 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bE == 0 {
		goto k
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if g4 != bx {
		goto k
	}
	m.StepsLeft = b - 1
	g5 = Fn6380(m, bE+16, bw, bx)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		bF = ar
		goto X
	}
k:
	dR = ar + 12
	goto bZ
bF:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[158]))))
	gs = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))))
	gt = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[160]))))
	gu = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))))
	gv = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[163]))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[164]))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))))
	y = 33
	ds = 8
	q = gr + (gs+(gt+(gu+(gv+(gw+(gx+(gy+q*y)*y)*y)*y)*y)*y)*y)*y
	i = i + ds
	T = T - ds
	goto bE
Y:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	bs = gF + dy*33
	goto bK
N:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	dy = gE + dx*33
	dz = br + 1
	goto Y
Z:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	dx = gD + dw*33
	br = bq + 1
	goto N
O:
	gC = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	dw = gC + dv*33
	bq = bp + 1
	goto Z
aa:
	gB = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dv = gB + du*33
	bp = bo + 1
	goto O
P:
	gA = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	du = gA + dt*33
	bo = bn + 1
	goto aa
bJ:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))))
	dt = gz + q*33
	bn = bl - T + 1
	goto P
bG:
	dy = q
	dz = G
	goto Y
bH:
	dw = q
	bq = G
	goto Z
bI:
	du = q
	bo = G
	goto aa
Q:
	goto bN
bM:
	bu = 0
	goto Q
bO:
	gK = *(*int32)(unsafe.Add(a, uint32(bu)))
	aq = gK
	goto bP
bQ:
	dF = aq
	goto bR
b1:
	if bF != 0 {
		goto b2
	}
	as = bv
b3:
	dT = d - 44
	*(*int32)(unsafe.Add(a, uint32(dT))) = as
	g7 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if g7 != l1 {
		goto b4
	}
	dU = 0
b5:
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	g8 = *(*int32)(unsafe.Add(a, uint32(B)))
	dV = g8 + 44
	bG = 8405780
	bH = 11
	dW = 0
	s = 5381
	k = dW
	V = dW
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = bH + V
	if 8 <= uint32(dX) {
		goto b7
	}
	I = bG - V
	switch dX - 1 {
	case 0:
		goto b8
	case 1:
		d3 = s
		bM = I
		goto ab
	case 2:
		goto b9
	case 3:
		d1 = s
		bK = I
		goto ac
	case 4:
		goto ca
	case 5:
		dZ = s
		bI = I
		goto ad
	case 6:
		goto cb
	default:
		bN = s
	}
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	d7 = d6 + (ho|bN)<<2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d8 == -1 {
		goto ce
	}
	at = d8 + d6
	hp = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if hp != bN|-2147483648 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bO == 0 {
		goto l
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if hq != bH {
		goto l
	}
	m.StepsLeft = b - 1
	hr = Fn6380(m, bO+16, bG, bH)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		bP = at
		goto ae
	}
l:
	d7 = at + 12
	goto cd
bT:
	gN = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))))
	gO = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[167]))))
	gP = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[168]))))
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[169]))))
	gR = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[170]))))
	gS = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))))
	gT = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[172]))))
	gU = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))))
	z = 33
	dI = 8
	r = gN + (gO+(gP+(gQ+(gR+(gS+(gT+(gU+r*z)*z)*z)*z)*z)*z)*z)*z
	j = j + dI
	U = U - dI
	goto bS
af:
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	bD = g1 + dO*33
	goto bY
U:
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	dO = g0 + dN*33
	dP = bC + 1
	goto af
ag:
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	dN = gZ + dM*33
	bC = bB + 1
	goto U
V:
	gY = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	dM = gY + dL*33
	bB = bA + 1
	goto ag
ah:
	gX = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	dL = gX + dK*33
	bA = bz + 1
	goto V
W:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	dK = gW + dJ*33
	bz = by + 1
	goto ah
bX:
	gV = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))))
	dJ = gV + r*33
	by = bw - U + 1
	goto W
bU:
	dO = r
	dP = H
	goto af
bV:
	dM = r
	bB = H
	goto ag
bW:
	dK = r
	bz = H
	goto ah
X:
	goto b1
b0:
	bF = 0
	goto X
b2:
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	as = g6
	goto b3
b4:
	dU = as
	goto b5
cf:
	if bP != 0 {
		goto cg
	}
	au = dE
ch:
	d9 = d - 40
	*(*int32)(unsafe.Add(a, uint32(d9))) = au
	ht = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ht != l1 {
		goto ci
	}
	ea = 0
cj:
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hu = *(*int32)(unsafe.Add(a, uint32(eb)))
	bQ = *(*int32)(unsafe.Add(a, uint32(hu)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)+256))
	m.StepsLeft = b - 1
	hw = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, bQ, eb, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hw
	hz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ec)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hB)+24)) = bQ
	hC = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hC)+28)) = 4
	hD = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(hD)+32)) = bR
	hE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hE)+36)) = bR
	hF = *(*int32)(unsafe.Add(a, _consts[1]))
	if hF == bR {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5678(m, t)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto b
b7:
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[174]))))
	ha = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[175]))))
	hb = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[176]))))
	hc = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[177]))))
	hd = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[178]))))
	he = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[179]))))
	hf = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[180]))))
	hg = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))))
	A = 33
	dY = 8
	s = g9 + (ha+(hb+(hc+(hd+(he+(hf+(hg+s*A)*A)*A)*A)*A)*A)*A)*A
	k = k + dY
	V = V - dY
	goto b6
ai:
	hn = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	bN = hn + d4*33
	goto cc
ab:
	hm = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	d4 = hm + d3*33
	d5 = bM + 1
	goto ai
aj:
	hl = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	d3 = hl + d2*33
	bM = bL + 1
	goto ab
ac:
	hk = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	d2 = hk + d1*33
	bL = bK + 1
	goto aj
ak:
	hj = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	d1 = hj + d0*33
	bK = bJ + 1
	goto ac
ad:
	hi = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	d0 = hi + dZ*33
	bJ = bI + 1
	goto ak
cb:
	hh = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))))
	dZ = hh + s*33
	bI = bG - V + 1
	goto ad
b8:
	d4 = s
	d5 = I
	goto ai
b9:
	d2 = s
	bL = I
	goto aj
ca:
	d0 = s
	bJ = I
	goto ak
ae:
	goto cf
ce:
	bP = 0
	goto ae
cg:
	hs = *(*int32)(unsafe.Add(a, uint32(bP)))
	au = hs
	goto ch
ci:
	ea = au
	goto cj
}
func Fn5707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, d, y, av, aw, ax, ay, az, z, aA, L, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, i, h, N, aK, aL, aM, aN, aO, aP, e, j int32
	var aQ, O, P, A, B, Q, R, aR, aS, S, n, T, o, U, V, f int32
	var aT, aU, W, X, C, D, Y, Z, aV, aW, aa, p, ab, q, ac, aX int32
	var aY, aZ, a0, ad, a1, a2, a3, a4, a5, a6, k, a7, a8, E, a9, ba int32
	var bb, bc, bd, ae, be, r, bf, bg, bh, F, bi, bj, s, bk, bl, bm int32
	var af, bn, ag, G, bo, H, bp, bq, br, bs, ah, bt, bu, bv, g, l int32
	var bw, ai, aj, I, J, ak, al, bx, by, am, t, an, u, ao, K, bz int32
	var bA, bB, bC, ap, bD, v, bE, aq, bF, ar, bG, as, at, w, bH, bI int32
	var x, bJ, bK, bL, bM int32
	_, _ = ay, aZ
	au = m.G0
	c = au - 192
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = d - 48
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av != -1 {
		goto l
	}
	switch l3 - 1 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	default:
	case 7, 8:
		goto p
	case 9, 10:
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	m.StepsLeft = b - 1
	br = Fn698(m, bq, 8535708, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto c
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	ay = Fn519(m, ax, 0, 8495260, c+112)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d-120))) = at
	*(*int32)(unsafe.Add(a, uint32(d-112))) = 776
	if l3 != 4 {
		goto r
	}
	x = as
s:
	*(*int32)(unsafe.Add(a, uint32(d-104))) = x
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d-100))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)+256))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, x, w, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-96))) = bL
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = l3
	bE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = v
	at = bG
	w = ar
	goto h
c:
	v = 0
	goto d
i:
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	if g == l {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bw&1 != 0 {
		goto t
	}
	am = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(t == l)
	if t == l {
		u = an
		goto e
	}
	if t != 0 {
		am = t
		goto u
	}
	u = an
e:
	ao = u
v:
	if ao != 0 {
		goto j
	}
	v = g
	goto d
w:
	ah = d - 40
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt | i&65535
	m.StepsLeft = b - 1
	bu = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(d-16))) = bu
	goto c
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = d - 40
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 188
	m.StepsLeft = b - 1
	bk = Fn698(m, bj, 8538839, c+96)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bm == 11296320 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(d-28)))
	if G != 0 {
		goto z
	}
A:
	H = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if H == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	goto c
p:
	ad = d - 40
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+84))) = d - 36
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 180
	m.StepsLeft = b - 1
	a2 = Fn698(m, a1, 8463238, c - -64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if 5 <= uint32(a4) {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[124]))
	k = c + 128
	if k != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[183])) = a6
	*(*int32)(unsafe.Add(a, _consts[184])) = 1
	E = d - 32
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	ba = Fn4974(m, a9)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[184])) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[183])) = bd
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if ae == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(d-24))) = be
	r = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bf&64 == 0 {
		goto E
	}
	F = ae
F:
	*(*int32)(unsafe.Add(a, uint32(d-28))) = r
	bi = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bi + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 184
	m.StepsLeft = b - 1
	aM = Fn698(m, aL, 8578508, c+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	j = *(*int32)(unsafe.Add(a, _consts[185]))
	if e == j {
		v = e
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aQ&1 != 0 {
		goto G
	}
	S = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(n == j)
	if n == j {
		o = T
		goto f
	}
	if n != 0 {
		S = n
		goto H
	}
	o = T
f:
	U = o
I:
	if U != 0 {
		v = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if V == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	f = Fn3112(m, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if e != f {
		goto K
	}
L:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if aX != 0 {
		g = f
		goto i
	}
k:
	aY = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = b - 1
	aZ = Fn498(m, aY, 8489280, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 128
	m.StepsLeft = b - 1
	aI = Fn698(m, aH, 8461891, c+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+128))
	h = 1
	if uint32(h) < uint32(int32(uint32(i)>>(uint(h)%32))&h+i&h+int32(uint32(i)>>2)&h+int32(uint32(i)>>3)&h) {
		goto M
	}
	N = 0
N:
	if N == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn668(m, 2, 8534163, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
m:
	z = d - 40
	*(*int64)(unsafe.Add(a, uint32(z))) = -4294967296
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = d - 36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 188
	m.StepsLeft = b - 1
	aB = Fn698(m, aA, 8462657, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD < 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if -2 < aF {
		goto c
	}
	m.StepsLeft = b - 1
	Fn668(m, 3, 8563136, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
O:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
M:
	N = -1
	goto N
G:
	O = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if O == 0 {
		goto P
	}
	P = O + 1
	A = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = P - 1
	Q = 0
	R = base.B2i32(B != Q)
	if B == Q {
		o = R
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+A)))
	if aS != j {
		P = B
		A = A + 4
		goto Q
	}
	o = R
	goto f
P:
	U = 0
	goto I
J:
	g = e
	goto i
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aU&1 != 0 {
		goto R
	}
	aa = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(p == f)
	if p == f {
		q = ab
		goto g
	}
	if p != 0 {
		aa = p
		goto S
	}
	q = ab
g:
	ac = q
T:
	if ac == 0 {
		goto k
	}
	goto L
R:
	W = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if W == 0 {
		goto U
	}
	X = W + 1
	C = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = X - 1
	Y = 0
	Z = base.B2i32(D != Y)
	if D == Y {
		q = Z
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+C)))
	if aW != f {
		X = D
		C = C + 4
		goto V
	}
	q = Z
	goto g
U:
	ac = 0
	goto T
B:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8540719, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a8
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bh
	goto F
x:
	m.StepsLeft = b - 1
	af = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, af, ag, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	goto y
z:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
	goto A
j:
	K = c + 128
	bz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.StepsLeft = b - 1
	bB = Fn5677(m, K, g, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = K
	ap = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(y))) = 4
	as = bD
	at = ap
	w = K
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if ai == 0 {
		goto W
	}
	aj = ai + 1
	I = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aj - 1
	ak = 0
	al = base.B2i32(J != ak)
	if J == ak {
		u = al
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+288))
	by = *(*int32)(unsafe.Add(a, uint32(bx+I)))
	if by != l {
		aj = J
		I = I + 4
		goto X
	}
	u = al
	goto e
W:
	ao = 0
	goto v
r:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	x = bI
	goto s
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, aS, i, d, c5, j, k, aT, aU, aV, l, aW, aX, c6, c7, c8 int32
	var c9, aY, n, o, aZ, a0, a1, p, a2, a3, a4, q, r, a5, a6, a7 int32
	var s, a8, a9, t, u, ba, bb, bc, v, bd, be, bf, w, x, bg, bh int32
	var bi, y, bj, bk, bl, z, A, bm, bn, bo, B, bp, bq, C, D, br int32
	var bs, bt, E, bu, bv, F, G, bw, bx, by, H, bz, bA, bB, I, J int32
	var bC, bD, bE, K, bF, bG, L, N, e, f, h, O, da, P, db, bH int32
	var Q, R, S, bI, bJ, bK, T, bL, U, dc, V, W, bM, bN, bO, X int32
	var bP, bQ, Y, Z, bR, bS, bT, aa, bU, bV, ab, ac, bW, bX, bY, ad int32
	var bZ, b0, ae, af, b1, b2, b3, ag, b4, b5, ah, ai, b6, b7, b8, aj int32
	var b9, ca, ak, al, cb, cc, cd, am, ce, cf, an, ao, cg, ch, ci, ap int32
	var cj, ck, aq, ar, cl, cm, cn, as, co, cp, at, au, cq, cr, cs, av int32
	var ct, cu, aw, ax, cv, cw, cx, ay, cy, cz, az, aA, cA, cB, cC, aB int32
	var cD, cE, aC, aD, cF, cG, cH, aE, cI, cJ, aF, aG, cK, cL, cM, aH int32
	var cN, cO, aI, aJ, cP, cQ, cR, aK, cS, cT, aL, aM, cU, cV, cW, aN int32
	var cX, cY, cZ, aO, aP, c0, c1, c2, aQ, c3, c4, c, aR int32
	var dd, de, df, dg, dh, di, dj, dk, dl int64
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 8 {
		goto w
	}
	d = 0
	switch g - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = d
		f = d
		h = d
	case 3:
		goto z
	case 4:
		goto A
	case 7:
		goto B
	case 9:
		goto C
	}
b:
	O = 8
	da = *(*int32)(unsafe.Add(b, _consts[5]))
	P = *(*int32)(unsafe.Add(b, uint32(da)+140))
	if l1 == P {
		c = O
		goto a
	}
	db = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if db == g {
		goto D
	}
E:
	if g == 8 {
		goto F
	}
G:
	if h != 0 {
		goto H
	}
I:
	if e != 0 {
		goto J
	}
K:
	if f != 0 {
		goto L
	}
M:
	if e != 0 {
		goto N
	}
O:
	if f != 0 {
		goto P
	}
Q:
	if e != 0 {
		goto R
	}
S:
	if f != 0 {
		goto T
	}
U:
	if e != 0 {
		goto V
	}
W:
	if f != 0 {
		goto X
	}
Y:
	if e != 0 {
		goto Z
	}
aa:
	if f != 0 {
		goto ab
	}
ac:
	if e != 0 {
		goto ad
	}
ae:
	if f != 0 {
		goto af
	}
ag:
	if e != 0 {
		goto ah
	}
ai:
	if f != 0 {
		goto aj
	}
ak:
	if e != 0 {
		goto al
	}
am:
	cZ = -1
	if f == 0 {
		aR = cZ
		goto d
	}
	aO = l1 + 16
	aP = 8559613
	c0 = 6
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if c1 == c2 {
		goto ao
	}
	c4 = c1 - c2
ap:
	if c4 != 0 {
		aR = cZ
		goto d
	}
aq:
	c = 184
a:
	*(*int32)(unsafe.Add(b, _consts[187])) = c
	aR = 0
d:
	m.StepsLeft = a
	return aR
e:
	c = 72
	goto a
f:
	c = 24
	goto a
g:
	c = 88
	goto a
h:
	c = 64
	goto a
i:
	c = 128
	goto a
j:
	c = 136
	goto a
k:
	c = 144
	goto a
l:
	c = 152
	goto a
m:
	c = 160
	goto a
n:
	c = 168
	goto a
o:
	c = 176
	goto a
p:
	c = 40
	goto a
c:
	e = N
	f = 0
	h = L
	goto b
ar:
	I = aY
	J = 8538388
	bC = 10
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bD == bE {
		goto at
	}
	bG = bD - bE
au:
	if bG == 0 {
		goto p
	}
	L = d
	N = 1
	goto c
q:
	c = 56
	goto a
av:
	dj = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dj == 6005344831030120268 {
		goto q
	}
	bB = 0
	L = bB
	N = bB
	goto c
r:
	c = 16
	goto a
aw:
	di = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if di != 5496996620749197132 {
		goto av
	}
	goto r
s:
	c = 48
	goto a
ax:
	F = bf
	G = 8533048
	bw = 7
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	by = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bx == by {
		goto az
	}
	bA = bx - by
aA:
	if bA != 0 {
		e = d
		f = d
		h = d
		goto b
	}
	goto s
t:
	c = 0
	goto a
aB:
	dh = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dh != 5643649473072025420 {
		goto aw
	}
	goto t
x:
	bl = l1 + 16
	z = bl
	A = 8444838
	bm = 3
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bn == bo {
		goto aD
	}
	bq = bn - bo
aE:
	if bq == 0 {
		goto g
	}
	C = bl
	D = 8433615
	br = 3
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bs == bt {
		goto aG
	}
	bv = bs - bt
aH:
	if bv == 0 {
		goto s
	}
	e = d
	f = d
	h = d
	goto b
A:
	bf = l1 + 16
	w = bf
	x = 8534623
	bg = 7
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bh == bi {
		goto aJ
	}
	bk = bh - bi
aK:
	if bk != 0 {
		goto ax
	}
	goto g
z:
	a4 = l1 + 16
	q = a4
	r = 8448960
	a5 = 6
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a6 == a7 {
		goto aM
	}
	a9 = a6 - a7
aN:
	if a9 == 0 {
		goto f
	}
	t = a4
	u = 8469755
	ba = 6
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bb == bc {
		goto aP
	}
	be = bb - bc
aQ:
	if be == 0 {
		goto p
	}
	e = d
	f = 1
	h = d
	goto b
B:
	aY = l1 + 16
	n = aY
	o = 8535866
	aZ = 10
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if a0 == a1 {
		goto aS
	}
	a3 = a0 - a1
aT:
	if a3 != 0 {
		goto ar
	}
	goto f
aU:
	c6 = *(*int32)(unsafe.Add(b, uint32(l1+16)))
	if c6 == 1852797539 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c7 == 1852990827 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c8 == 1818845549 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c9 == 1937204590 {
		goto q
	}
	L = 1
	N = 0
	goto c
u:
	c = 80
	goto a
w:
	aS = 32
	dd = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dd == 5211884408034250572 {
		c = aS
		goto a
	}
	i = l1 + 16
	de = *(*int64)(unsafe.Add(b, uint32(i)))
	if de == 8751735916204352883 {
		c = aS
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(i)))
	if df == 8532476796144481633 {
		goto u
	}
	dg = *(*int64)(unsafe.Add(b, uint32(i)))
	if dg != 5642819307433316172 {
		goto aB
	}
	goto e
C:
	j = l1 + 16
	k = 8523690
	aT = 12
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aU == aV {
		goto aW
	}
	aX = aU - aV
aX:
	if aX != 0 {
		e = d
		f = d
		h = d
		goto b
	}
	goto u
y:
	c5 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c5 != 1752462689 {
		goto aU
	}
	c = 32
	goto a
aW:
	l = 1
	aW = aT - l
	if aW != 0 {
		j = j + l
		k = k + l
		aT = aW
		goto aV
	}
	aX = 0
	goto aX
aS:
	p = 1
	a2 = aZ - p
	if a2 != 0 {
		n = n + p
		o = o + p
		aZ = a2
		goto aR
	}
	a3 = 0
	goto aT
aM:
	s = 1
	a8 = a5 - s
	if a8 != 0 {
		q = q + s
		r = r + s
		a5 = a8
		goto aL
	}
	a9 = 0
	goto aN
aP:
	v = 1
	bd = ba - v
	if bd != 0 {
		t = t + v
		u = u + v
		ba = bd
		goto aO
	}
	be = 0
	goto aQ
aJ:
	y = 1
	bj = bg - y
	if bj != 0 {
		w = w + y
		x = x + y
		bg = bj
		goto aI
	}
	bk = 0
	goto aK
aD:
	B = 1
	bp = bm - B
	if bp != 0 {
		z = z + B
		A = A + B
		bm = bp
		goto aC
	}
	bq = 0
	goto aE
aG:
	E = 1
	bu = br - E
	if bu != 0 {
		C = C + E
		D = D + E
		br = bu
		goto aF
	}
	bv = 0
	goto aH
az:
	H = 1
	bz = bw - H
	if bz != 0 {
		F = F + H
		G = G + H
		bw = bz
		goto ay
	}
	bA = 0
	goto aA
at:
	K = 1
	bF = bC - K
	if bF != 0 {
		I = I + K
		J = J + K
		bC = bF
		goto as
	}
	bG = 0
	goto au
D:
	bH = 16
	Q = 0
	if g == Q {
		U = Q
		goto v
	}
	R = l1 + bH
	S = P + bH
	bI = g
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bJ == bK {
		goto aZ
	}
	U = bJ - bK
v:
	if U == 0 {
		c = O
		goto a
	}
	goto E
aZ:
	T = 1
	bL = bI - T
	if bL != 0 {
		R = R + T
		S = S + T
		bI = bL
		goto aY
	}
	U = Q
	goto v
F:
	dk = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dk == 5928236110638960460 {
		c = O
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if dl == 5783560171632938828 {
		goto h
	}
	goto G
H:
	dc = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if dc == 1885566325 {
		goto h
	}
	goto I
J:
	V = l1 + 16
	W = 8563353
	bM = 10
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bN == bO {
		goto a1
	}
	bQ = bN - bO
a2:
	if bQ == 0 {
		goto i
	}
	goto K
a1:
	X = 1
	bP = bM - X
	if bP != 0 {
		V = V + X
		W = W + X
		bM = bP
		goto a0
	}
	bQ = 0
	goto a2
L:
	Y = l1 + 16
	Z = 8563309
	bR = 6
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bS == bT {
		goto a4
	}
	bV = bS - bT
a5:
	if bV == 0 {
		goto i
	}
	goto M
a4:
	aa = 1
	bU = bR - aa
	if bU != 0 {
		Y = Y + aa
		Z = Z + aa
		bR = bU
		goto a3
	}
	bV = 0
	goto a5
N:
	ab = l1 + 16
	ac = 8562731
	bW = 10
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bX == bY {
		goto a7
	}
	b0 = bX - bY
a8:
	if b0 == 0 {
		goto j
	}
	goto O
a7:
	ad = 1
	bZ = bW - ad
	if bZ != 0 {
		ab = ab + ad
		ac = ac + ad
		bW = bZ
		goto a6
	}
	b0 = 0
	goto a8
P:
	ae = l1 + 16
	af = 8562651
	b1 = 6
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if b2 == b3 {
		goto ba
	}
	b5 = b2 - b3
bb:
	if b5 == 0 {
		goto j
	}
	goto Q
ba:
	ag = 1
	b4 = b1 - ag
	if b4 != 0 {
		ae = ae + ag
		af = af + ag
		b1 = b4
		goto a9
	}
	b5 = 0
	goto bb
R:
	ah = l1 + 16
	ai = 8562225
	b6 = 10
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b7 == b8 {
		goto bd
	}
	ca = b7 - b8
be:
	if ca == 0 {
		goto k
	}
	goto S
bd:
	aj = 1
	b9 = b6 - aj
	if b9 != 0 {
		ah = ah + aj
		ai = ai + aj
		b6 = b9
		goto bc
	}
	ca = 0
	goto be
T:
	ak = l1 + 16
	al = 8562068
	cb = 6
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if cc == cd {
		goto bg
	}
	cf = cc - cd
bh:
	if cf == 0 {
		goto k
	}
	goto U
bg:
	am = 1
	ce = cb - am
	if ce != 0 {
		ak = ak + am
		al = al + am
		cb = ce
		goto bf
	}
	cf = 0
	goto bh
V:
	an = l1 + 16
	ao = 8561675
	cg = 10
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if ch == ci {
		goto bj
	}
	ck = ch - ci
bk:
	if ck == 0 {
		goto l
	}
	goto W
bj:
	ap = 1
	cj = cg - ap
	if cj != 0 {
		an = an + ap
		ao = ao + ap
		cg = cj
		goto bi
	}
	ck = 0
	goto bk
X:
	aq = l1 + 16
	ar = 8561597
	cl = 6
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if cm == cn {
		goto bm
	}
	cp = cm - cn
bn:
	if cp == 0 {
		goto l
	}
	goto Y
bm:
	as = 1
	co = cl - as
	if co != 0 {
		aq = aq + as
		ar = ar + as
		cl = co
		goto bl
	}
	cp = 0
	goto bn
Z:
	at = l1 + 16
	au = 8561161
	cq = 10
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cr == cs {
		goto bp
	}
	cu = cr - cs
bq:
	if cu == 0 {
		goto m
	}
	goto aa
bp:
	av = 1
	ct = cq - av
	if ct != 0 {
		at = at + av
		au = au + av
		cq = ct
		goto bo
	}
	cu = 0
	goto bq
ab:
	aw = l1 + 16
	ax = 8561109
	cv = 6
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if cw == cx {
		goto bs
	}
	cz = cw - cx
bt:
	if cz == 0 {
		goto m
	}
	goto ac
bs:
	ay = 1
	cy = cv - ay
	if cy != 0 {
		aw = aw + ay
		ax = ax + ay
		cv = cy
		goto br
	}
	cz = 0
	goto bt
ad:
	az = l1 + 16
	aA = 8560863
	cA = 10
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if cB == cC {
		goto bv
	}
	cE = cB - cC
bw:
	if cE == 0 {
		goto n
	}
	goto ae
bv:
	aB = 1
	cD = cA - aB
	if cD != 0 {
		az = az + aB
		aA = aA + aB
		cA = cD
		goto bu
	}
	cE = 0
	goto bw
af:
	aC = l1 + 16
	aD = 8560821
	cF = 6
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if cG == cH {
		goto by
	}
	cJ = cG - cH
bz:
	if cJ == 0 {
		goto n
	}
	goto ag
by:
	aE = 1
	cI = cF - aE
	if cI != 0 {
		aC = aC + aE
		aD = aD + aE
		cF = cI
		goto bx
	}
	cJ = 0
	goto bz
ah:
	aF = l1 + 16
	aG = 8560000
	cK = 10
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cL == cM {
		goto bB
	}
	cO = cL - cM
bC:
	if cO == 0 {
		goto o
	}
	goto ai
bB:
	aH = 1
	cN = cK - aH
	if cN != 0 {
		aF = aF + aH
		aG = aG + aH
		cK = cN
		goto bA
	}
	cO = 0
	goto bC
aj:
	aI = l1 + 16
	aJ = 8559956
	cP = 6
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if cQ == cR {
		goto bE
	}
	cT = cQ - cR
bF:
	if cT == 0 {
		goto o
	}
	goto ak
bE:
	aK = 1
	cS = cP - aK
	if cS != 0 {
		aI = aI + aK
		aJ = aJ + aK
		cP = cS
		goto bD
	}
	cT = 0
	goto bF
al:
	aL = l1 + 16
	aM = 8559636
	cU = 10
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cV == cW {
		goto bH
	}
	cY = cV - cW
bI:
	if cY == 0 {
		goto aq
	}
	goto am
bH:
	aN = 1
	cX = cU - aN
	if cX != 0 {
		aL = aL + aN
		aM = aM + aN
		cU = cX
		goto bG
	}
	cY = 0
	goto bI
ao:
	aQ = 1
	c3 = c0 - aQ
	if c3 != 0 {
		aO = aO + aQ
		aP = aP + aQ
		c0 = c3
		goto an
	}
	c4 = 0
	goto ap
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bk, c, L, e, bl, f, bm, g, o, d, q, r, Z, aa, ab int32
	var ac, s, ad, ae, af, t, N, u, ag, ah, ai, aj, j, v, ak, w int32
	var x, al, am, an, y, ao, ap, z, O, A, aq, ar, as, k, B, at int32
	var C, D, au, av, aw, E, ax, ay, F, P, G, az, aA, aB, l, Q int32
	var aC, aD, aE, bn, h, R, aF, bo, H, bp, aG, aH, aI, bq, aJ, aK int32
	var aL, I, br, S, T, aM, aN, aO, aP, n, U, aQ, bs, aR, bt, aS int32
	var bu, aT, bv, aU, bw, bx, V, aV int32
	var p, aW, J, aX, aY, W, aZ, a0, a1, K, a2, a3, a4, a5, a6, a7 int64
	var by, a8, a9, ba, bz, bA, X, bb, Y, bc, bd, be, bf, bg, bh, bi int64
	var bj int64
	i = 0
	bk = m.G0
	c = bk - 4128
	m.G0 = c
	if l0 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	L = c + 28
	if l3 != 0 {
		goto i
	}
	e = L
j:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto k
	}
	f = L
l:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 != 0 {
		goto m
	}
	g = L
n:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = c - ((bl+(bm+o))<<3+15)&-16
	m.G0 = d
	if o == 0 {
		j = i
		goto a
	}
	if o != 1 {
		goto o
	}
	u = i
	ag = i
p:
	ah = *(*int32)(unsafe.Add(a, uint32(g+4+ag<<2)))
	if l0 <= ah {
		j = u
		goto a
	}
	ai = d + u<<3
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	j = u + aj
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 0 {
		k = j
		goto b
	}
	ak = 0
	if v != 1 {
		goto q
	}
	A = j
	aq = ak
r:
	ar = *(*int32)(unsafe.Add(a, uint32(f+4+aq<<2)))
	if l0 <= ar {
		k = A
		goto b
	}
	as = d + A<<3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	k = A + 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		l = k
		goto c
	}
	at = 0
	if B != 1 {
		goto s
	}
	G = k
	az = at
t:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4+az<<2)))
	if l0 <= aA {
		l = G
		goto c
	}
	aB = d + G<<3
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	l = G + 1
c:
	Q = -1
	if l4 == 0 {
		I = Q
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 999999999 < uint32(aC) {
		goto u
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	if p < 0 {
		I = 0
		goto d
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aE = c + 24
	bn = m.G0
	h = bn - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	if p|int64(-9223372036854775807-1) == 0 {
		goto e
	}
	if uint64(p) < 2 {
		goto f
	}
	R = 16
	aF = h + R
	bo = m.G0
	H = bo - R
	m.G0 = H
	bp = m.G0
	aG = bp - R
	m.G0 = aG
	aW = 3087900671
	J = 3671234140
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(J) {
		goto w
	}
	W = J
x:
	aZ = -4 - W*-1266874889709551616
	a0 = 4000000000
	a1 = base.I64_div_u_s(aZ, a0)
	K = a1
	a2 = aZ - a1*a0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(K) {
		goto z
	}
	a5 = K
A:
	a6 = a5 + W<<32
	*(*int64)(unsafe.Add(a, uint32(H))) = a6
	a7 = 9223372036
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a7
	aH = 16
	m.G0 = aG + aH
	*(*int64)(unsafe.Add(a, uint32(aF))) = a6
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = a7
	m.G0 = H + aH
	by = *(*int64)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	a9 = 0
	if a8 == a9 {
		goto B
	}
	aI = base.B2i32(uint64(a8) < uint64(a9))
C:
	if aI != 0 {
		goto e
	}
f:
	ba = 0
	m.StepsLeft = b - 1
	Fn6422(m, h, 1000000000, ba, p, ba)
	a = m.M
	b = m.StepsLeft
	bz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bA
	m.G0 = h + 48
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = 0
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = X - bb&1
	if bq|base.B2i32(Y^bb != X)|base.B2i32(Y < X) != 0 {
		I = 2147483647
		goto d
	}
	aJ = 2147483647
	bc = 2147483647
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	be = bd + base.I64_extend_i32_u(aC)
	bf = base.I64_div_u_s(be, int64(1000000))
	if uint64(bc) <= uint64(bf) {
		goto D
	}
	bg = bf
E:
	bh = 0
	bi = base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(bd))) + Y
	bj = bh - bi&1
	if bj < bh {
		goto F
	}
	aK = base.I32_wrap_i64(bg)
G:
	if bi^bj != 0 {
		goto H
	}
	aL = aK
I:
	I = aL
d:
	m.StepsLeft = b - 1
	br = Fn6220(m, d, l, I)
	a = m.M
	b = m.StepsLeft
	if br < 0 {
		V = Q
		goto g
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if l != 0 {
		goto J
	}
	aU = 0
K:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	V = aU + (bw + bx)
g:
	aV = V
L:
	m.G0 = c + 4128
	m.StepsLeft = b
	return aV
h:
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	aV = -1
	goto L
i:
	e = l3
	goto j
k:
	f = l2
	goto l
m:
	g = l1
	goto n
o:
	q = i
	r = g + 8
	Z = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if aa < l0 {
		goto N
	}
	s = q
O:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad < l0 {
		goto P
	}
	t = s
Q:
	N = Z + 2
	if o&-2 != N {
		q = t
		r = r + 8
		Z = N
		goto M
	}
	if o&1 == 0 {
		j = t
		goto a
	}
	u = t
	ag = N
	goto p
N:
	ab = d + q<<3
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	s = q + ac
	goto O
P:
	ae = d + s<<3
	af = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	t = s + af
	goto Q
q:
	w = j
	x = f + 8
	al = ak
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(x-4)))
	if am < l0 {
		goto S
	}
	y = w
T:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if ao < l0 {
		goto U
	}
	z = y
V:
	O = al + 2
	if v&-2 != O {
		w = z
		x = x + 8
		al = O
		goto R
	}
	if v&1 == 0 {
		k = z
		goto b
	}
	A = z
	aq = O
	goto r
S:
	an = d + w<<3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	y = w + 1
	goto T
U:
	ap = d + y<<3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	z = y + 1
	goto V
s:
	C = k
	D = e + 8
	au = at
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if av < l0 {
		goto X
	}
	E = C
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if ax < l0 {
		goto Z
	}
	F = E
aa:
	P = au + 2
	if B&-2 != P {
		C = F
		D = D + 8
		au = P
		goto W
	}
	if B&1 == 0 {
		l = F
		goto c
	}
	G = F
	az = P
	goto t
X:
	aw = d + C<<3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	E = C + 1
	goto Y
Z:
	ay = d + E<<3
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	F = E + 1
	goto aa
u:
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	V = Q
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	goto f
w:
	aX = J - 1
	aY = aW + 4000000000
	if uint64(aY) < 4294967296 {
		aW = aY
		J = aX
		goto v
	}
	W = aX
	goto x
z:
	a3 = K - 1
	a4 = a2 + 4000000000
	if uint64(a4) < 4294967296 {
		K = a3
		a2 = a4
		goto y
	}
	a5 = a3
	goto A
B:
	aI = base.B2i32(uint64(by) < uint64(p))
	goto C
D:
	bg = bc
	goto E
F:
	aK = aJ
	goto G
H:
	aL = aJ
	goto I
J:
	T = c + 32
	if l3 != 0 {
		goto ab
	}
	aM = T
ac:
	if l2 != 0 {
		goto ad
	}
	aN = T
ae:
	if l1 != 0 {
		goto af
	}
	aO = T
ag:
	aP = l
	n = d
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(n+6))))
	if U&1 != 0 {
		goto ai
	}
aj:
	if U&2 != 0 {
		goto ak
	}
al:
	if U&512 != 0 {
		goto am
	}
an:
	aT = aP - 1
	if aT != 0 {
		aP = aT
		n = n + 8
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = bv
	goto K
ab:
	aM = l3 + 4
	goto ac
ad:
	aN = l2 + 4
	goto ae
af:
	aO = l1 + 4
	goto ag
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aO+aQ<<2))) = bs
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aN+aR<<2))) = bt
	goto al
am:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aM+aS<<2))) = bu
	goto an
}
func Fn6328(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, q, r, R, k, s, S, h, T, U, t, f, u int32
	var l, V, W int32
	var c, X, d, Y, v, w, Z, aa, ab, ac, ad, n, o, ae, x, af int64
	var ag, ah, y, aK, z, ai int64
	var aj, ak, A, al, B, am, aL, aM, an, ao, ap, C, aq, ar, as, at float64
	var aN, aO, au, av, e, D, E, aw, aP, aQ, F, aR, aS, aT, aU, aV float64
	var aW, ax, G, H, I, ay, aX, aY, aZ, az, aA, aB, a0, a1, i, J float64
	var a2, a3, a4, a5, a6, K, aC, L, aD, g, p, aE, aF, aG, aH, aI float64
	var aJ, j float64
	N = 0
	c = base.I64_reinterpret_f64(l1)
	X = 52
	O = 2047
	P = base.I32_wrap_i64(int64(uint64(c)>>(uint(X)%64))) & O
	Q = P - 1086
	d = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(d) >> (uint(X) % 64)))
	if base.B2i32(4294967167 < uint32(Q))&base.B2i32(4294965250 <= uint32(q-O)) != 0 {
		o = d
		f = N
		goto d
	}
	Y = 1
	v = c << (uint(Y) % 64)
	if 18437736874454810623 <= uint64(v-Y) {
		goto f
	}
	Z = 1
	if 18437736874454810623 <= uint64(d<<(uint(Z)%64)-Z) {
		goto g
	}
	if d < 0 {
		goto h
	}
	n = d
	U = q
	t = N
i:
	if uint32(Q) <= 4294967167 {
		goto j
	}
	if U != 0 {
		o = n
		f = t
		goto d
	}
	o = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	f = t
d:
	ae = -134217728
	an = base.F64_reinterpret_i64(c & ae)
	x = o - 4604531861337669632
	af = o - x&-4503599627370496
	ao = base.F64_reinterpret_i64((af + 2147483648) & -4294967296)
	u = base.I32_wrap_i64(int64(uint64(x)>>45)) & 127 << 5
	ap = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	C = base.F64_add(base.F64_mul(ao, ap), float64(-1))
	aq = *(*float64)(unsafe.Add(a, _consts[189]))
	ar = base.F64_mul(C, aq)
	as = base.F64_mul(C, ar)
	ag = 52
	at = base.F64_convert_i64_s(x >> (uint(ag) % 64))
	aN = *(*float64)(unsafe.Add(a, _consts[190]))
	aO = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	au = base.F64_add(base.F64_mul(at, aN), aO)
	av = base.F64_mul(ap, base.F64_sub(base.F64_reinterpret_i64(af), ao))
	e = base.F64_add(C, av)
	D = base.F64_add(au, e)
	E = base.F64_add(as, D)
	aw = base.F64_mul(aq, e)
	aP = *(*float64)(unsafe.Add(a, _consts[192]))
	aQ = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	F = base.F64_mul(e, aw)
	aR = *(*float64)(unsafe.Add(a, _consts[194]))
	aS = *(*float64)(unsafe.Add(a, _consts[195]))
	aT = *(*float64)(unsafe.Add(a, _consts[196]))
	aU = *(*float64)(unsafe.Add(a, _consts[197]))
	aV = *(*float64)(unsafe.Add(a, _consts[198]))
	aW = *(*float64)(unsafe.Add(a, _consts[199]))
	ax = base.F64_add(base.F64_add(base.F64_add(as, base.F64_sub(D, E)), base.F64_add(base.F64_mul(av, base.F64_add(ar, aw)), base.F64_add(base.F64_add(base.F64_mul(at, aP), aQ), base.F64_add(e, base.F64_sub(au, D))))), base.F64_mul(base.F64_mul(e, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(e, aR), aS)), base.F64_add(base.F64_mul(e, aT), aU))), base.F64_add(base.F64_mul(e, aV), aW))))
	G = base.F64_add(E, ax)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & ae)
	I = base.F64_mul(an, H)
	ah = base.I64_reinterpret_f64(I)
	l = base.I32_wrap_i64(int64(uint64(ah)>>(uint(ag)%64))) & 2047
	if uint32(l-969) < 63 {
		V = l
		goto e
	}
	if uint32(l) <= 968 {
		goto k
	}
	if uint32(l) < 1033 {
		V = 0
		goto e
	}
	if ah < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aY = Fn6315(m, f, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aY
a:
	m.StepsLeft = b
	return j
f:
	aj = float64(1)
	if base.B2i32(v == 0)|base.B2i32(d == 4607182418800017408) != 0 {
		j = aj
		goto a
	}
	w = d << 1
	if base.B2i32(uint64(v) < 18437736874454810625)&base.B2i32(uint64(w) <= 18437736874454810624) == 0 {
		goto m
	}
	if w == 9214364837600034816 {
		j = aj
		goto a
	}
	if base.B2i32(c < 0)^base.B2i32(uint64(w) < 9214364837600034816) != 0 {
		goto n
	}
	ak = base.F64_mul(l1, l1)
o:
	m.StepsLeft = b
	return ak
m:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
n:
	ak = float64(0)
	goto o
g:
	A = base.F64_mul(l0, l0)
	if d < 0 {
		goto p
	}
	B = A
q:
	if 0 <= c {
		j = B
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), B)
p:
	r = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(r) < 1023 {
		k = 0
		goto b
	}
	if 1075 < uint32(r) {
		k = 2
		goto b
	}
	aa = 1
	ab = aa << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ab-aa)&c != 0 {
		k = 0
		goto b
	}
	if c&ab == 0 {
		goto r
	}
	R = 1
s:
	k = R
b:
	if k == 1 {
		goto t
	}
	al = A
u:
	B = al
	goto q
r:
	R = 2
	goto s
t:
	al = base.F64_neg(A)
	goto u
h:
	s = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(s) < 1023 {
		h = 0
		goto c
	}
	if 1075 < uint32(s) {
		h = 2
		goto c
	}
	ac = 1
	ad = ac << (uint(base.I64_extend_i32_u(1075-s)) % 64)
	if (ad-ac)&c != 0 {
		h = 0
		goto c
	}
	if c&ad == 0 {
		goto v
	}
	S = 1
w:
	h = S
c:
	if h == 0 {
		goto x
	}
	if h == 1 {
		goto y
	}
	T = 0
z:
	n = base.I64_reinterpret_f64(l0) & 9223372036854775807
	U = q & 2047
	t = T
	goto i
v:
	S = 2
	goto w
x:
	am = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(am, am)
y:
	T = 262144
	goto z
j:
	if base.B2i32(uint32(P) < 958)|base.B2i32(n == 4607182418800017408) != 0 {
		j = float64(1)
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(n)) {
		m.StepsLeft = b - 1
		aM = Fn6315(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aM
	}
	m.StepsLeft = b - 1
	aL = Fn6315(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aL
e:
	aZ = *(*float64)(unsafe.Add(a, _consts[200]))
	az = *(*float64)(unsafe.Add(a, _consts[201]))
	aA = base.F64_add(base.F64_mul(I, aZ), az)
	aB = base.F64_sub(aA, az)
	a0 = *(*float64)(unsafe.Add(a, _consts[202]))
	a1 = *(*float64)(unsafe.Add(a, _consts[203]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, an), H), base.F64_mul(l1, base.F64_add(base.F64_add(ax, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(aB, a0), base.F64_add(base.F64_mul(aB, a1), I)))
	J = base.F64_mul(i, i)
	a2 = *(*float64)(unsafe.Add(a, _consts[204]))
	a3 = *(*float64)(unsafe.Add(a, _consts[205]))
	a4 = *(*float64)(unsafe.Add(a, _consts[206]))
	a5 = *(*float64)(unsafe.Add(a, _consts[207]))
	y = base.I64_reinterpret_f64(aA)
	W = base.I32_wrap_i64(y) << 4 & 2032
	a6 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[208])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, a2), a3)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a4), a5)), base.F64_add(a6, i)))
	aK = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[209])))
	z = aK + (y+base.I64_extend_i32_u(f))<<45
	if V == 0 {
		goto A
	}
	aJ = base.F64_reinterpret_i64(z)
	j = base.F64_add(base.F64_mul(aJ, K), aJ)
	goto a
k:
	if f != 0 {
		goto B
	}
	ay = float64(1)
C:
	m.StepsLeft = b
	return ay
B:
	ay = float64(-1)
	goto C
l:
	m.StepsLeft = b - 1
	aX = Fn6315(m, f, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aX
A:
	if y&2147483648 == 0 {
		goto D
	}
	ai = z + 4602678819172646912
	L = base.F64_reinterpret_i64(ai)
	aD = base.F64_mul(L, K)
	g = base.F64_add(aD, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) != 0 {
		goto E
	}
	aH = g
F:
	aI = base.F64_mul(aH, float64(2.2250738585072014e-308))
G:
	m.StepsLeft = b
	return aI
D:
	aC = base.F64_reinterpret_i64(z - 4544132024016830464)
	aI = base.F64_mul(base.F64_add(base.F64_mul(aC, K), aC), float64(5.486124068793689e+303))
	goto G
E:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	p = float64(1)
I:
	aE = base.F64_add(g, p)
	aF = base.F64_sub(base.F64_add(aE, base.F64_add(base.F64_add(aD, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(p, aE)))), p)
	if base.F64_eq(aF, float64(0)) != 0 {
		goto J
	}
	aG = aF
K:
	aH = aG
	goto F
H:
	p = float64(-1)
	goto I
J:
	aG = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto K
}
func Fn6401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, al, am, aR, b8, c, an, ao, aS, b9, aT, aU, aV, ap, aW, aX int32
	var aq, aY, aZ, a0, ca, a1, a2, cb, a3, a4, a5, ar, a6, a7, as, a8 int32
	var a9, cc, cd, at, au, ba, bb, ce, cf, bc, cg, bd, be, bf, bg, bh int32
	var bi, bj, Q, av, bk, bl, bm, R, S, bn, ch, f, bo, bp, T, U int32
	var ci, bq, k, br, cj, bs, bt, bu, aw, v, V, W, o, w, bv, bw int32
	var ax, x, y, z, A, bx, ay, B, X, Y, p, C, by, bz, az, D int32
	var E, F, G, bA, g, H, bB, I, bC, q, ck, Z, r, J, aA, aB int32
	var aC, bD, bE, bF, aD, bG, aE, bH, bI, bJ, bK, bL, h, i, e, d int32
	var K, cl, bM, aa, aF, ab, cm, bN, ac, aG, ad, cn, aH, ae, aI, af int32
	var co, bO, bP, l, n, L, bQ, cp, ag, aJ, cq, bR, bS, bT, bU, aK int32
	var bV, aL, s, t, ah, bW, cr, bX, bY, N, aM, u, aN, bZ, b0, aO int32
	var cs, b1, b2, b3, ai, b4, b5, aj, aP, ct, b6, b7, O, cu, cv, aQ int32
	var P int32
	var ak int64
	_ = ck
	j = 0
	al = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	am = al & 255
	if am == j {
		goto l
	}
	m.StepsLeft = a - 1
	aR = Fn6385(m, l0, al)
	b = m.M
	a = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if b8 == al&255 {
		goto m
	}
	c = 0
n:
	if c == 0 {
		P = j
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if an == 0 {
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ao == 0 {
		P = j
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if aS == 0 {
		goto p
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if a0 == 0 {
		P = j
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if ca == 0 {
		goto q
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if cc == 0 {
		P = j
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if cd == 0 {
		goto r
	}
	ch = m.G0
	f = ch - 1056
	m.G0 = f
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(f)+1048)) = ak
	*(*int64)(unsafe.Add(b, uint32(f)+1040)) = ak
	*(*int64)(unsafe.Add(b, uint32(f)+1032)) = ak
	*(*int64)(unsafe.Add(b, uint32(f)+1024)) = ak
	bo = -1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bp != 0 {
		goto s
	}
	bt = j
t:
	bu = 1
	g = bt
	H = -1
	bB = bu
	I = bo
	bC = bu
u:
	q = 1
	ck = base.B2i32(uint32(I+q) < uint32(H+q))
	if uint32(I+q) < uint32(H+q) {
		goto v
	}
	Z = bC
w:
	if uint32(I+q) < uint32(H+q) {
		goto x
	}
	r = I
y:
	J = r + 1
	aA = 0
	if J == aA {
		aE = aA
		goto i
	}
	aB = l1
	aC = l1 + Z
	bD = J
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if bE == bF {
		goto A
	}
	aE = bE - bF
i:
	if aE != 0 {
		goto B
	}
	bJ = Z
	bK = g - Z
C:
	bL = 1
	h = g | 63
	i = 0
	e = c
	d = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(d-e) {
		u = d
		goto j
	}
	K = 0
	if base.B2i32(d&3 == K)|base.B2i32(h == K) == K {
		goto D
	}
	l = d
	n = h
	L = base.B2i32(h != K)
d:
	if L == 0 {
		goto k
	}
	bQ = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(bQ == cp)|base.B2i32(uint32(n) < 4) == bQ {
		goto E
	}
	bV = l
	aL = n
F:
	if aL == 0 {
		goto k
	}
	s = bV
	t = aL
b:
	ah = s
	bW = t
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 0 == cr {
		goto H
	}
	bX = 1
	bY = bW - bX
	if bY != 0 {
		ah = ah + bX
		bW = bY
		goto G
	}
k:
	N = 0
I:
	if N != 0 {
		goto J
	}
	aM = d + h
K:
	if N == 0 {
		u = aM
		goto j
	}
	if uint32(N-e) < uint32(g) {
		aQ = K
		goto e
	}
	u = aM
j:
	aN = 0
	bZ = e + g
	b0 = 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(bZ-b0))))
	cs = *(*int32)(unsafe.Add(b, uint32(f+1024+int32(uint32(aO)>>3)&28)))
	if int32(uint32(cs)>>(uint(aO)%32))&b0 == aN {
		i = aN
		e = bZ
		d = u
		goto c
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(f+aO<<2)))
	if b1 != g {
		goto L
	}
	if uint32(i) < uint32(J) {
		goto M
	}
	ai = i
N:
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ai))))
	if b4 != 0 {
		goto O
	}
P:
	O = r
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(O+1) <= uint32(i) {
		goto R
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(O+l1))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(O+e))))
	if cu == cv {
		O = O - 1
		goto Q
	}
	i = bK
	e = e + bJ
	d = u
	goto c
l:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return P
m:
	c = aR
	goto n
o:
	m.StepsLeft = a
	return c
p:
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aT = 8
	aU = b9<<(uint(aT)%32) | ao
	aV = am<<(uint(aT)%32) | an
	if aU == aV {
		goto S
	}
	ap = c
	aW = aU
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = ap + 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap+2))))
	if aq == 0 {
		goto U
	}
	aY = aW<<8&65280 | aq
	if aY != aV {
		ap = aX
		aW = aY
		goto T
	}
U:
	if aq != 0 {
		goto V
	}
	aZ = 0
W:
	m.StepsLeft = a
	return aZ
S:
	m.StepsLeft = a
	return c
V:
	aZ = aX
	goto W
q:
	a1 = 8
	a2 = 16
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	a3 = 24
	a4 = a0<<(uint(a1)%32) | ao<<(uint(a2)%32) | cb<<(uint(a3)%32)
	a5 = an<<(uint(a2)%32) | am<<(uint(a3)%32) | aS<<(uint(a1)%32)
	if a4 == a5 {
		goto X
	}
	ar = c
	a6 = a4
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = ar + 1
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+3))))
	if as == 0 {
		goto Z
	}
	a8 = (a6 | as) << 8
	if a8 != a5 {
		ar = a7
		a6 = a8
		goto Y
	}
Z:
	if as != 0 {
		goto aa
	}
	a9 = 0
ab:
	m.StepsLeft = a
	return a9
X:
	m.StepsLeft = a
	return c
aa:
	a9 = a7
	goto ab
r:
	at = c + 3
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	ba = 0
	bb = base.B2i32(au != ba)
	if au == ba {
		R = bb
		S = at
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	bc = 24
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	bd = 8
	be = ce<<16 | cf<<(uint(bc)%32) | cg<<(uint(bd)%32) | au
	bf = *(*int32)(unsafe.Add(b, uint32(l1)))
	bg = 16711935
	bh = base.I32_rotr(bf&bg, bd) | base.I32_rotr(bf, bc)&bg
	if be == bh {
		R = bb
		S = at
		goto f
	}
	bi = be
	bj = at
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = bj + 1
	av = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bk = 0
	bl = base.B2i32(av != bk)
	if av == bk {
		R = bl
		S = Q
		goto f
	}
	bm = bi<<8 | av
	if bm != bh {
		bi = bm
		bj = Q
		goto ac
	}
	R = bl
	S = Q
f:
	if R != 0 {
		goto ad
	}
	bn = 0
ae:
	m.StepsLeft = a
	return bn
ad:
	bn = S - 3
	goto ae
e:
	m.G0 = f + 1056
	P = aQ
	goto a
af:
	aw = 1
	v = 0
	V = aw
	W = aw
	o = bo
	w = aw
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(o+l1+V))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(W+l1))))
	if bv == bw {
		goto ah
	}
	if uint32(bw) < uint32(bv) {
		goto ai
	}
	ax = 1
	x = v + ax
	y = v
	z = ax
	A = ax
g:
	bx = A + x
	if uint32(bx) < uint32(k) {
		v = x
		V = A
		W = bx
		o = y
		w = z
		goto ag
	}
	ay = 1
	B = 0
	X = ay
	Y = ay
	p = -1
	C = ay
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(p+l1+X))))
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(Y+l1))))
	if by == bz {
		goto ak
	}
	if uint32(by) < uint32(bz) {
		goto al
	}
	az = 1
	D = B + az
	E = B
	F = az
	G = az
h:
	bA = G + D
	if uint32(bA) < uint32(k) {
		B = D
		X = G
		Y = bA
		p = E
		C = F
		goto aj
	}
	g = k
	H = E
	bB = F
	I = y
	bC = z
	goto u
s:
	T = 0
	U = bp
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(T+c))))
	if ci == 0 {
		aQ = j
		goto e
	}
	bq = 1
	k = T + bq
	*(*int32)(unsafe.Add(b, uint32(f+U&255<<2))) = k
	br = f + 1024 + int32(uint32(U)>>3)&28
	cj = *(*int32)(unsafe.Add(b, uint32(br)))
	*(*int32)(unsafe.Add(b, uint32(br))) = int32(int64(cj) | int64(bq<<(uint(U)%32)))
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(T+(l1+1)))))
	if bs != 0 {
		T = k
		U = bs
		goto am
	}
	if 2 <= uint32(k) {
		goto af
	}
	bt = k
	goto t
ah:
	if V != w {
		x = v
		y = o
		z = w
		A = V + 1
		goto g
	}
	x = v + w
	y = o
	z = w
	A = 1
	goto g
ai:
	x = W
	y = o
	z = W - o
	A = 1
	goto g
ak:
	if X != C {
		D = B
		E = p
		F = C
		G = X + 1
		goto h
	}
	D = B + C
	E = p
	F = C
	G = 1
	goto h
al:
	D = Y
	E = p
	F = Y - p
	G = 1
	goto h
v:
	Z = bB
	goto w
x:
	r = H
	goto y
A:
	aD = 1
	bG = bD - aD
	if bG != 0 {
		aB = aB + aD
		aC = aC + aD
		bD = bG
		goto z
	}
	aE = aA
	goto i
B:
	bH = g + (r ^ -1)
	if uint32(bH) < uint32(r) {
		goto an
	}
	bI = bH
ao:
	bJ = bI + 1
	bK = 0
	goto C
an:
	bI = r
	goto ao
D:
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cl == 0 {
		goto ap
	}
	bM = 1
	aa = h - bM
	aF = 0
	ab = d + bM
	if base.B2i32(ab&3 == aF)|base.B2i32(aa == aF) != 0 {
		l = ab
		n = aa
		L = base.B2i32(aa != aF)
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cm == 0 {
		s = ab
		t = aa
		goto b
	}
	bN = 2
	ac = h - bN
	aG = 0
	ad = d + bN
	if base.B2i32(ad&3 == aG)|base.B2i32(ac == aG) != 0 {
		l = ad
		n = ac
		L = base.B2i32(ac != aG)
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cn == 0 {
		s = ad
		t = ac
		goto b
	}
	aH = 3
	ae = h - aH
	aI = 0
	af = d + aH
	if base.B2i32(af&aH == aI)|base.B2i32(ae == aI) != 0 {
		l = af
		n = ae
		L = base.B2i32(ae != aI)
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if co == 0 {
		s = af
		t = ae
		goto b
	}
	bO = 4
	bP = h - bO
	l = d + bO
	n = bP
	L = base.B2i32(bP != 0)
	goto d
ap:
	s = d
	t = h
	goto b
E:
	ag = l
	aJ = n
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = *(*int32)(unsafe.Add(b, uint32(ag)))
	bR = cq ^ 0
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		s = ag
		t = aJ
		goto b
	}
	bT = 4
	bU = ag + bT
	aK = aJ - bT
	if 3 < uint32(aK) {
		ag = bU
		aJ = aK
		goto aq
	}
	bV = bU
	aL = aK
	goto F
H:
	N = ah
	goto I
J:
	aM = N
	goto K
L:
	b2 = g - b1
	if uint32(i) < uint32(b2) {
		goto ar
	}
	b3 = i
as:
	i = aN
	e = e + b3
	d = u
	goto c
ar:
	b3 = b2
	goto as
at:
	i = 0
	e = aj + (bL - J)
	d = u
	goto c
M:
	ai = J
	goto N
O:
	b5 = b4
	aj = e + ai
	aP = ai + (l1 + bL)
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ct != b5&255 {
		goto at
	}
	b6 = 1
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if b7 != 0 {
		b5 = b7
		aj = aj + b6
		aP = aP + b6
		goto au
	}
	goto P
R:
	aQ = e
	goto e
}
func Fn6409(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if base.B2i32(l3|h == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if h == i {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	s = aW
	av = n
	K = l
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = bb
	j = bc | base.I64_extend_i32_u(base.B2i32(bd|be != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	s = 16 - aY
	av = a7
	K = a8
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
