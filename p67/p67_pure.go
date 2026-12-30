package p67

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p61"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, af, be, ag, bf, bg, bh, bi, bj, bk, H, j, ah, z, ai, aj int64
	var bl, c, ak, al, am, an, q, bm, A, bn, bo, I, J, bp, k, bq int32
	var ao, l, br, h, bs, K, bt, bu, bv, bw, ap, bx, by, g, bz, bA int32
	var bB, bC, bD, bE, s, aq, ar, bF, bG, bH, L, bI, B, bJ, d, bK int32
	var n, C, as, N, bL, O, at, P, Q, bM, au, bN, av, t, aw, u int32
	var D, ax, R, bO, S, ay, T, U, bP, az, bQ, aA, v, aB, aC, bR int32
	var bS, bT, bU, bV, bW, aD, bX, bY, bZ, b0, b1, aE, aF, aG, b2, b3 int32
	var aH, aI, aJ, b4, b5, r, E, aK, V, b6, W, aL, X, Y, b7, aM int32
	var b8, aN, w, aO, b9, aP, ca, cb, cc, aQ, cd, ce, cf, cg, o, ch int32
	var aR, aS, ci, F, cj, ck, e, cl, Z, cm, aa, cn, aT, co, aU, cp int32
	var cq, aV, cr, cs, p, ab, aW, ct, aX, cu, cv, aY, cw, aZ, cx, cy int32
	var a0, cz, cA, G, cB, cC, cD, a1, cE, a2, cF, cG, a3, cH, ac, a4 int32
	var cI, cJ, cK, ad, x, cL, cM, y, a5, cN, a6, cO, cP, cQ, cR, cS int32
	var cT, cU, a7, f, a8, a9, cV, cW, ba, cX, ae, bb, bc, bd, cY, cZ int32
	_, _, _, _, _, _ = bh, bX, cz, cJ, cS, cU
	i = 0
	bl = m.G0
	c = bl - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	ak = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	al = l0
	am = ak
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(al) {
		goto n
	}
	an = 16
	q = c + an
	bm = m.G0
	A = bm - an
	m.G0 = A
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(bo) <= uint32(bn) {
		J = 0
		goto o
	}
	m.StepsLeft = b - 1
	I = Fn61(m, q, A+8)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		J = I
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(A)+8))
	be = int64(uint64(af) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(q)+8)) = uint32(be)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_wrap_i64(af) & 7
	J = I
o:
	m.G0 = A + 16
	if J == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bp == 1 {
		goto r
	}
	g = c + 16
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch bz {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	case 5:
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = bE
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	aq = s
w:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ar) < uint32(aq) {
		goto x
	}
p:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = bG
	am = bF
	goto q
y:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = c + 32
	bI = int32(*(*int8)(unsafe.Add(a, uint32(c)+43)))
	if bI < 0 {
		goto z
	}
	B = L
A:
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	bj = *(*int64)(unsafe.Add(a, _consts[0]))
	if bj != 0 {
		j = i
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bK&1 != 0 {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = 15840
	*(*int32)(unsafe.Add(a, _consts[4])) = 15841
	n = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = n
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	C = 8875927
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	as = Fn24548(m, C, 61)
	a = m.M
	b = m.StepsLeft
	if C == as {
		goto B
	}
	N = as - C
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))))
	if bL != 0 {
		t = n
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	if O == 0 {
		t = n
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at == 0 {
		t = n
		goto c
	}
	P = at
	Q = O + 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bM = Fn24558(m, C, P, N)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto D
	}
E:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if av != 0 {
		P = av
		Q = Q + 4
		goto C
	}
	t = n
c:
	aw = t
F:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = base.B2i32(aw != u)
	D = 8875927
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn24548(m, D, 61)
	a = m.M
	b = m.StepsLeft
	if D == ax {
		goto G
	}
	R = ax - D
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	if bO != 0 {
		v = u
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if S == 0 {
		v = u
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if ay == 0 {
		v = u
		goto d
	}
	T = ay
	U = S + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bP = Fn24558(m, D, T, R)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto I
	}
J:
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if aA != 0 {
		T = aA
		U = U + 4
		goto H
	}
	v = u
d:
	aB = v
K:
	if aB != 0 {
		goto L
	}
M:
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aC
	base.MemoryCopy(m, int32(57531304), int32(57527208), int32(148))
	base.MemoryFill(m, int32(57531456), aC, int32(424))
	m.StepsLeft = b - 1
	Fn4559(m, 57531768, 8, 507, 1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, 9145408)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 56374048
	*(*int32)(unsafe.Add(a, _consts[11])) = 56373952
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bT
	bU = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, 57527208)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != -1 {
		goto N
	}
	aH = -1
O:
	aI = aH
P:
	if aI != 0 {
		j = i
		goto b
	}
	aJ = 0
	m.StepsLeft = b - 1
	b4 = Fn769(m, aJ, 56374144, aJ, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		j = i
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(r)
	E = 8875927
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aK = Fn24548(m, E, 61)
	a = m.M
	b = m.StepsLeft
	if E == aK {
		goto Q
	}
	V = aK - E
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	if b6 != 0 {
		w = r
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	if W == 0 {
		w = r
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL == 0 {
		w = r
		goto e
	}
	X = aL
	Y = W + 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b7 = Fn24558(m, E, X, V)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto S
	}
T:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aN != 0 {
		X = aN
		Y = Y + 4
		goto R
	}
	w = r
e:
	aO = w
U:
	if aO != 0 {
		goto V
	}
W:
	aP = 0
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aP)
	ca = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ca)
	if B == aP {
		goto h
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cb == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, _consts[20]))
	if cc == 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn24331(m)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	j = i
b:
	m.G0 = d + 48
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ah
	f = c + 4
	if base.B2i32(j == ah) == a7 {
		goto Z
	}
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bb == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ai = base.I64_extend_i32_u(bb) | base.I64_extend_i32_u(ae)<<32
ac:
	aj = ai
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd != 0 {
		goto ae
	}
af:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(L)+11)))
	if cY < 0 {
		goto ag
	}
ah:
	m.G0 = c + 48
	m.StepsLeft = b
	return aj
n:
	goto y
r:
	k = c + 4
	m.StepsLeft = b - 1
	Fn66(m, k, q)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ao = 32
	l = c + ao
	br = m.G0
	h = br - ao
	m.G0 = h
	bs = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if bs < 0 {
		goto ai
	}
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bw
	bg = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bg
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ap)
	m.G0 = h + 32
	bx = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	if bx < 0 {
		goto ak
	}
al:
	goto p
a:
	m.StepsLeft = b
	return 0
ai:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(h))) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	bt = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if bt < K {
		goto am
	}
an:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bv
	bf = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bf
	goto aj
am:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn24569(m, bu)
	a = m.M
	b = m.StepsLeft
	goto an
ak:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn24569(m, by)
	a = m.M
	b = m.StepsLeft
	goto al
v:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	s = bD + 4
	goto g
u:
	m.StepsLeft = b - 1
	bi = Fn55(m, g)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	s = bC + base.I32_wrap_i64(bi)
	goto g
t:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	s = bB + 8
	goto g
s:
	m.StepsLeft = b - 1
	bh = Fn55(m, g)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = bA
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	goto p
z:
	B = bH
	goto A
B:
	aw = 0
	goto F
ao:
	t = au + 1
	goto c
D:
	au = P + N
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bN == 61 {
		goto ao
	}
	goto E
G:
	aB = 0
	goto K
ap:
	v = az + 1
	goto d
I:
	az = T + R
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bQ == 61 {
		goto ap
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, _consts[21])) = 8633935
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[22])) = 57527356
	aD = 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aD
	bX = 57531596
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bY | aD
	m.StepsLeft = b - 1
	bZ = Fn24287(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == -1 {
		goto aq
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(aE)
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(aE)
	aF = 0
	aG = 8980891
	m.StepsLeft = b - 1
	b2 = Fn24556(m, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn882(m, 8883313, aG, b2, aF)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aH = aF
	goto O
aq:
	m.StepsLeft = b - 1
	Fn24299(m)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aI = -1
	goto P
Q:
	aO = 0
	goto U
ar:
	w = aM + 1
	goto e
S:
	aM = X + V
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if b8 == 61 {
		goto ar
	}
	goto T
V:
	b9 = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(b9)
	goto W
h:
	cU = 57655312
	bk = *(*int64)(unsafe.Add(a, _consts[27]))
	H = bk + 1
	*(*int64)(unsafe.Add(a, _consts[0])) = H
	*(*int64)(unsafe.Add(a, _consts[27])) = H
	j = H
	goto b
as:
	m.StepsLeft = b - 1
	cS = Fn4599(m, 57623672, 8497380, 12, d+16)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto h
X:
	m.StepsLeft = b - 1
	aQ = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aQ
	m.StepsLeft = b - 1
	Fn4559(m, aQ, 8, 15842, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cf
	o = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ch == 0 {
		goto as
	}
	aR = 44
	m.StepsLeft = b - 1
	aS = Fn24548(m, o, aR)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ci == aR {
		goto at
	}
	F = 0
au:
	if F == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	if 19 < uint32(ck) {
		goto j
	}
	m.StepsLeft = b - 1
	e = Fn934(m, o, F-o, 1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Z = F + 1
	cm = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	aa = Fn24321(m, cm, 8563134, d+12, 9)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aa < 0 {
		goto av
	}
	aV = 16
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = m.G0
	p = cs - aV
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e + aV
	m.StepsLeft = b - 1
	ab = Fn24368(m, aa, p+8, 1, p+4)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = ct
ax:
	m.G0 = p + 16
	m.StepsLeft = b - 1
	cu = Fn24363(m, aa)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto ay
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a1&64 != 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto f
	}
	if a1&128 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
f:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = 16
	cH = m.G0
	ac = cH - a3
	m.G0 = ac
	m.StepsLeft = b - 1
	a4 = Fn24380(m, cG+a3, ac+12, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	if a4 == -1 {
		goto aA
	}
	cI = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	cJ = Fn24377(m, a4, cI)
	a = m.M
	b = m.StepsLeft
aB:
	m.G0 = ac + 16
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = 57655288
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(ad)))
	if x == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	cL = Fn24549(m, x+4, cK+16)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		ad = x
		goto aC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	m.StepsLeft = b - 1
	Fn24569(m, x)
	a = m.M
	b = m.StepsLeft
aD:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if a5&64 != 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto k
	}
	if a5&128 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4986(m, y)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn755(m, d+16, 7)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	o = Z
	goto i
aF:
	m.StepsLeft = b - 1
	Fn4702(m, d+16)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto Y
j:
	goto aF
at:
	F = aS
	goto au
av:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aT&64 != 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = co - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto l
	}
	if aT&128 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn755(m, d+16, 6)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	o = Z
	goto i
aG:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	goto l
aw:
	if ab == 76 {
		goto aH
	}
	aW = ab
aI:
	*(*int32)(unsafe.Add(a, _consts[30])) = aW
	aX = -1
	goto ax
aH:
	aW = 8
	goto aI
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aY&64 != 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = cw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto m
	}
	if aY&128 != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
m:
	if cv != aX {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, _consts[20]))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a0
	m.StepsLeft = b - 1
	cz = Fn4591(m, cy, a0, d+32)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cB&64 == 0 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	Fn757(m, d+16, G)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	o = Z
	goto i
aJ:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	goto m
aK:
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cC + 1
	goto aL
az:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
aA:
	*(*int32)(unsafe.Add(a, _consts[30])) = 44
	goto aB
aE:
	m.StepsLeft = b - 1
	Fn24569(m, y)
	a = m.M
	b = m.StepsLeft
	goto k
Z:
	m.StepsLeft = b - 1
	Fn63(m, f, base.I64_extend_i32_u(int32(0))|base.I64_extend_i32_u(int32(1))<<3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn73(m, f, 10)
	a = m.M
	b = m.StepsLeft
	z = j
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = base.I32_wrap_i64(z)
	if !(128 <= uint64(z)) {
		ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba + 1
		cX = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*uint8)(unsafe.Add(a, uint32(ba+cX))) = uint8(a8)
		goto aa
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a9 + 1
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = a8 | 128
	*(*uint8)(unsafe.Add(a, uint32(a9+cV))) = uint8(cW)
	z = int64(uint64(z) >> 7)
	goto aM
ab:
	if ae == 0 {
		ai = 0
		goto ac
	}
	m.StepsLeft = b - 1
	Fn24569(m, ae)
	a = m.M
	b = m.StepsLeft
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	aj = 0
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn24569(m, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto af
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn24569(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto ah
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bM, f, bN, bO, c, d, g, h, ar, as, at, i, au, av, j, k int32
	var aw, ax, ay, l, az, aA, bP, n, o, aB, aC, aD, p, aE, aF, bQ int32
	var bR, bS, q, r, aG, aH, aI, s, aJ, aK, bT, bU, bV, bW, t, u int32
	var aL, aM, aN, v, aO, aP, bX, bY, bZ, b0, b1, w, x, aQ, aR, aS int32
	var y, aT, aU, b2, b3, b4, b5, b6, z, A, aV, aW, aX, B, aY, aZ int32
	var b7, b8, b9, ca, cb, C, D, a0, a1, a2, E, a3, a4, cc, cd, ce int32
	var cf, cg, F, G, a5, a6, a7, H, a8, a9, ch, ci, cj, ck, cl, I int32
	var J, ba, bb, bc, K, bd, be, cm, cn, co, cp, L, N, bf, bg, bh int32
	var O, bi, bj, cq, cr, cs, ct, cu, cv, cw, cx, cy, P, Q, bk, bl int32
	var bm, R, bn, bo, cz, cA, cB, cC, S, T, bp, bq, br, U, bs, bt int32
	var cD, cE, cF, cG, cH, V, W, bu, bv, bw, X, bx, by, cI, cJ, cK int32
	var cL, cM, Y, Z, cN, aa, ab, ac, bz, bA, bB, ad, bC, ae, cO, cP int32
	var af, cQ, ag, ah, ai, bD, bE, bF, aj, bG, ak, cR, cS, cT, cU, al int32
	var cV, am, an, ao, bH, bI, bJ, ap, bK, aq, cW, cX, cY, cZ, c0, c1 int32
	var e, bL, c2, c3, c4, c5, c6, c7 int32
	bM = m.G0
	f = bM - 16
	m.G0 = f
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if bN != 95 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if bO != 95 {
		goto b
	}
	c = l2 + 16
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch d - 5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	}
c:
	Y = *(*int32)(unsafe.Add(b, _consts[31]))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)+100))
	if Z != l2 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = m.G0
	e = c1 - 32
	m.G0 = e
	bL = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if bL&8192 == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c3 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = c3
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c2
	m.StepsLeft = a - 1
	Fn4521(m, l3, 8691169, e+16)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c
	W = 8674851
	bu = 11
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bv == bw {
		goto v
	}
	by = bv - bw
w:
	if by != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn779(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 256)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
p:
	S = c
	T = 8663163
	bp = 13
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bq == br {
		goto y
	}
	bt = bq - br
z:
	if bt != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
A:
	L = c
	N = 8567334
	bf = 11
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bg == bh {
		goto C
	}
	bj = bg - bh
D:
	if bj == 0 {
		goto E
	}
	P = c
	Q = 8663205
	bk = 11
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bl == bm {
		goto G
	}
	bo = bl - bm
H:
	if bo != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
I:
	I = c
	J = 8648847
	ba = 10
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bb == bc {
		goto K
	}
	be = bb - bc
L:
	if be != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
o:
	F = c
	G = 8803026
	a5 = 12
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if a6 == a7 {
		goto N
	}
	a9 = a6 - a7
O:
	if a9 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn779(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
k:
	C = c
	D = 8622014
	a0 = 6
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if a1 == a2 {
		goto Q
	}
	a4 = a1 - a2
R:
	if a4 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
S:
	w = c
	x = 8455094
	aQ = 7
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aR == aS {
		goto U
	}
	aU = aR - aS
V:
	if aU == 0 {
		goto W
	}
	z = c
	A = 8454888
	aV = 7
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aW == aX {
		goto Y
	}
	aZ = aW - aX
Z:
	if aZ != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 12)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
j:
	q = c
	r = 8458219
	aG = 5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aH == aI {
		goto ab
	}
	aK = aH - aI
ac:
	if aK == 0 {
		goto ad
	}
	t = c
	u = 8456217
	aL = 5
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aM == aN {
		goto af
	}
	aP = aM - aN
ag:
	if aP != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn774(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
l:
	n = c
	o = 8696693
	aB = 7
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aC == aD {
		goto ai
	}
	aF = aC - aD
aj:
	if aF != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
m:
	j = c
	k = 8459703
	aw = 10
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ax == ay {
		goto al
	}
	aA = ax - ay
am:
	if aA != 0 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
n:
	g = c
	h = 8459691
	ar = 11
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if as == at {
		goto ao
	}
	av = as - at
ap:
	if av != 0 {
		goto A
	}
	goto d
ao:
	i = 1
	au = ar - i
	if au != 0 {
		g = g + i
		h = h + i
		ar = au
		goto an
	}
	av = 0
	goto ap
al:
	l = 1
	az = aw - l
	if az != 0 {
		j = j + l
		k = k + l
		aw = az
		goto ak
	}
	aA = 0
	goto am
a:
	m.StepsLeft = a
	return
ai:
	p = 1
	aE = aB - p
	if aE != 0 {
		n = n + p
		o = o + p
		aB = aE
		goto ah
	}
	aF = 0
	goto aj
ab:
	s = 1
	aJ = aG - s
	if aJ != 0 {
		q = q + s
		r = r + s
		aG = aJ
		goto aa
	}
	aK = 0
	goto ac
ad:
	m.StepsLeft = a - 1
	Fn774(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
af:
	v = 1
	aO = aL - v
	if aO != 0 {
		t = t + v
		u = u + v
		aL = aO
		goto ae
	}
	aP = 0
	goto ag
U:
	y = 1
	aT = aQ - y
	if aT != 0 {
		w = w + y
		x = x + y
		aQ = aT
		goto T
	}
	aU = 0
	goto V
W:
	m.StepsLeft = a - 1
	Fn774(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn778(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
Y:
	B = 1
	aY = aV - B
	if aY != 0 {
		z = z + B
		A = A + B
		aV = aY
		goto X
	}
	aZ = 0
	goto Z
Q:
	E = 1
	a3 = a0 - E
	if a3 != 0 {
		C = C + E
		D = D + E
		a0 = a3
		goto P
	}
	a4 = 0
	goto R
N:
	H = 1
	a8 = a5 - H
	if a8 != 0 {
		F = F + H
		G = G + H
		a5 = a8
		goto M
	}
	a9 = 0
	goto O
K:
	K = 1
	bd = ba - K
	if bd != 0 {
		I = I + K
		J = J + K
		ba = bd
		goto J
	}
	be = 0
	goto L
C:
	O = 1
	bi = bf - O
	if bi != 0 {
		L = L + O
		N = N + O
		bf = bi
		goto B
	}
	bj = 0
	goto D
E:
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 130)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if cu&32 == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(cv-12))))
	if cw&2 == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = cx
	m.StepsLeft = a - 1
	Fn4519(m, 8192, 8789043, f)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
G:
	R = 1
	bn = bk - R
	if bn != 0 {
		P = P + R
		Q = Q + R
		bk = bn
		goto F
	}
	bo = 0
	goto H
y:
	U = 1
	bs = bp - U
	if bs != 0 {
		S = S + U
		T = T + U
		bp = bs
		goto x
	}
	bt = 0
	goto z
v:
	X = 1
	bx = bu - X
	if bx != 0 {
		V = V + X
		W = W + X
		bu = bx
		goto u
	}
	by = 0
	goto w
e:
	af = *(*int32)(unsafe.Add(b, uint32(Y)+268))
	if af != l2 {
		goto aq
	}
ar:
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
q:
	cN = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if d != cN {
		goto e
	}
	aa = 0
	if d == aa {
		ae = aa
		goto f
	}
	ab = c
	ac = Z + 16
	bz = d
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bA == bB {
		goto at
	}
	ae = bA - bB
f:
	if ae != 0 {
		goto e
	}
	goto r
at:
	ad = 1
	bC = bz - ad
	if bC != 0 {
		ab = ab + ad
		ac = ac + ad
		bz = bC
		goto as
	}
	ae = aa
	goto f
g:
	al = *(*int32)(unsafe.Add(b, uint32(Y)+272))
	if l2 != al {
		goto au
	}
av:
	m.StepsLeft = a - 1
	Fn774(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn775(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn777(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn776(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
aq:
	cQ = *(*int32)(unsafe.Add(b, uint32(af)+12))
	if d != cQ {
		goto g
	}
	ag = 0
	if d == ag {
		ak = ag
		goto h
	}
	ah = c
	ai = af + 16
	bD = d
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if bE == bF {
		goto ax
	}
	ak = bE - bF
h:
	if ak != 0 {
		goto g
	}
	goto ar
ax:
	aj = 1
	bG = bD - aj
	if bG != 0 {
		ah = ah + aj
		ai = ai + aj
		bD = bG
		goto aw
	}
	ak = ag
	goto h
au:
	cV = *(*int32)(unsafe.Add(b, uint32(al)+12))
	if d != cV {
		goto b
	}
	am = 0
	if d == am {
		aq = am
		goto i
	}
	an = c
	ao = al + 16
	bH = d
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if bI == bJ {
		goto az
	}
	aq = bI - bJ
i:
	if aq != 0 {
		goto b
	}
	goto av
az:
	ap = 1
	bK = bH - ap
	if bK != 0 {
		an = an + ap
		ao = ao + ap
		bH = bK
		goto ay
	}
	aq = am
	goto i
aA:
	c5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c6 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = c6
	*(*int32)(unsafe.Add(b, uint32(e))) = c5
	m.StepsLeft = a - 1
	Fn4521(m, l3, 8820682, e)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if bL&536870912 != 0 {
		goto aA
	}
	m.G0 = e + 32
	goto b
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, ay, c, az, w, I, x, U, aA, aB, aC, aD, aE, V, aF, W int32
	var aG, aH, aI, g, J, aJ, e, X, h, Y, y, Z, aa, aK, f, z int32
	var aL, aM, aN, aO, j, k, ab, ac, aP, l, n, ad, aQ, o, ae, aR int32
	var p, K, A, aS, aT, af, ag, aU, aV, ah, L, aW, aX, q, r, aY int32
	var ai, aZ, a0, B, a1, aj, ak, N, O, a2, a3, al, s, i, am, an int32
	var C, P, ao, ap, Q, aq, ar, as, a4, at, au, D, R, E, av, F int32
	var a5, a6, S, G, a7, a8, H, a9, ba, bb, aw, T, bc, bd, t, u int32
	var be, ax, bf, bg, bh, d int32
	v = 0
	ay = m.G0
	c = ay - 4256
	m.G0 = c
	if l0 == v {
		d = v
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn24556(m, l0)
	b = m.M
	a = m.StepsLeft
	if az != l1 {
		d = v
		goto a
	}
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = l0 + w
	x = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if base.B2i32(uint32(x-48) < 10)|base.B2i32(uint32(x|32-97) < 26) == 0 {
		goto n
	}
o:
	w = w + 1
	goto m
a:
	m.G0 = c + 4256
	m.StepsLeft = a
	return d
p:
	if base.B2i32(x != 58)|base.B2i32(w < 2) != 0 {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(I+1))))
	if aA != 47 {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(I+2))))
	if aB != 47 {
		goto f
	}
	m.StepsLeft = a - 1
	aC = Fn3209(m, l0, c+156, 128)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 57120464 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(b, uint32(c)+156))
	m.StepsLeft = a - 1
	V = Fn1450(m, aE)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if V != 0 {
		d = V
		goto a
	}
i:
	d = 0
	goto a
n:
	U = x - 43
	if base.B2i32(3 < uint32(U))|base.B2i32(U == 1) != 0 {
		goto p
	}
	goto o
f:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if W != 46 {
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	switch aG - 46 {
	case 0:
		goto q
	case 1:
		goto d
	default:
	}
j:
	if base.B2i32(l2 == 0)|base.B2i32(W == 47) != 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if aI == 0 {
		goto d
	}
	g = l1 + 1
	J = 4094
	aJ = base.B2i32(uint32(J) < uint32(l1))
	e = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if X == 0 {
		goto g
	}
	h = 0
	Y = X
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = Y & 255
	if base.B2i32(uint32(y-48) < 10)|base.B2i32(uint32(y|32-97) < 26) == 0 {
		goto s
	}
t:
	aa = 1
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(e+h+aa))))
	h = h + aa
	Y = aK
	goto r
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	bg = Fn1450(m, l0)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	d = bg
	goto a
q:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if aH == 47 {
		goto d
	}
	goto j
u:
	B = 0
	a1 = *(*int32)(unsafe.Add(b, _consts[32]))
	if base.B2i32(a1 != B) == 0 {
		d = B
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[33]))
	if aj != 0 {
		goto v
	}
	ak = 57623824
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(ak)))
	if N == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(b, uint32(N)+12))
	if O != 0 {
		goto y
	}
z:
	ak = N + 32
	goto w
g:
	goto u
A:
	f = e + h
	z = 1
	if base.B2i32(y != 58)|base.B2i32(h < 2) != 0 {
		j = f
		k = z
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	if aL != 47 {
		j = f
		k = z
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(f+2))))
	if aM != 47 {
		j = f
		k = z
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	if base.B2i32(aN != 46)|base.B2i32(h != 2) == 0 {
		goto B
	}
C:
	j = f + 3
	k = 0
e:
	ab = 58
	m.StepsLeft = a - 1
	ac = Fn24548(m, j, ab)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if aP == ab {
		goto D
	}
	l = 0
E:
	if l != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	o = Fn24556(m, e)
	b = m.M
	a = m.StepsLeft
	if aJ|base.B2i32(4096 < uint32(o))|base.B2i32(4094 < uint32(o+g)) != 0 {
		goto g
	}
	if o != 0 {
		goto G
	}
H:
	ae = c + 160 + o
	aR = 47
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(aR)
	if g != 0 {
		goto I
	}
J:
	p = 0
K:
	K = c + 160
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = K
	if k != 0 {
		goto L
	}
	m.StepsLeft = a - 1
	A = Fn3209(m, K, c+156, 128)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if A == 0 {
		e = p
		goto c
	}
	if A != 57120464 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(b, uint32(c)+156))
	af = aT
N:
	m.StepsLeft = a - 1
	ag = Fn1450(m, af)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ag == 0 {
		e = p
		goto c
	}
	d = ag
	goto a
s:
	Z = y - 43
	if base.B2i32(3 < uint32(Z))|base.B2i32(Z == 1) != 0 {
		goto A
	}
	goto t
B:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	if aO == 46 {
		j = f
		k = z
		goto e
	}
	goto C
D:
	l = ac
	goto E
F:
	if uint32(J) < uint32(l1) {
		goto k
	}
	n = l - e
	if 4096 < n {
		goto k
	}
	if 4294963199 < uint32(n+(l1-J)) {
		goto O
	}
k:
	e = l + 1
	goto c
O:
	if n != 0 {
		goto P
	}
Q:
	ad = c + 160 + n
	aQ = 47
	*(*uint8)(unsafe.Add(b, uint32(ad))) = uint8(aQ)
	if g != 0 {
		goto R
	}
S:
	p = l + 1
	goto K
P:
	base.MemoryCopy(m, c+160, e, n)
	goto Q
R:
	base.MemoryCopy(m, ad+1, l0, g)
	goto S
G:
	base.MemoryCopy(m, c+160, e, o)
	goto H
I:
	base.MemoryCopy(m, ae+1, l0, g)
	goto J
M:
	aV = *(*int32)(unsafe.Add(b, uint32(A)))
	ah = *(*int32)(unsafe.Add(b, uint32(aV)+12))
	if ah == 0 {
		e = p
		goto c
	}
	L = c + 160
	m.StepsLeft = a - 1
	aW = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, L, 2, c+8, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[34]))
	if a0 == 0 {
		e = p
		goto c
	}
	goto i
L:
	af = K
	goto N
T:
	m.StepsLeft = a - 1
	q = Fn24556(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn5034(m, q&-8+24)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(r))) = 94489280513
	ai = r + 16
	if q != 0 {
		goto U
	}
V:
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(q+ai))) = uint8(aZ)
	d = r
	goto a
U:
	base.MemoryCopy(m, ai, L, q)
	goto V
l:
	if s == 0 {
		d = B
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if i == 0 {
		d = B
		goto a
	}
	am = 1
	an = i - am
	C = 0
	P = s + 15
	ao = -2 - l1
	ap = c + 160 | am
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 1
	aq = ao + Q
	ar = C + Q
	as = ap - Q
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(P+i))))
	if a4 == 47 {
		goto X
	}
	if C != an {
		C = ar
		P = P - 1
		ao = aq
		ap = as
		goto W
	}
X:
	at = 0
	if base.B2i32(C == an)|base.B2i32(4093 < uint32(l1))|base.B2i32(4095 < uint32(i-aq)) != 0 {
		d = at
		goto a
	}
	au = i - ar + 1
	if au != 0 {
		goto Y
	}
Z:
	if g != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = c + 160
	D = at
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = c + 160 + D
	E = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 26) == 0 {
		goto ad
	}
ae:
	D = D + 1
	goto ac
v:
	al = aj
af:
	s = al
	goto l
ag:
	a3 = *(*int32)(unsafe.Add(b, uint32(O)+104))
	al = a3
	goto af
x:
	s = 0
	goto l
y:
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if a2 != 1 {
		goto ag
	}
	goto z
Y:
	base.MemoryCopy(m, c+160, s+16, au)
	goto Z
aa:
	base.MemoryCopy(m, as+i, l0, g)
	goto ab
ah:
	F = c + 160
	if base.B2i32(E != 58)|base.B2i32(D < 2) != 0 {
		H = F
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(R+1))))
	if a5 != 47 {
		H = F
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(R+2))))
	if a6 != 47 {
		H = F
		goto h
	}
	S = 0
	m.StepsLeft = a - 1
	G = Fn3209(m, F, c+156, 128)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if G == 0 {
		d = S
		goto a
	}
	if G != 57120464 {
		goto ai
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+156))
	H = a8
h:
	m.StepsLeft = a - 1
	a9 = Fn1450(m, H)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	d = a9
	goto a
ad:
	av = E - 43
	if base.B2i32(3 < uint32(av))|base.B2i32(av == 1) != 0 {
		goto ah
	}
	goto ae
ai:
	bb = *(*int32)(unsafe.Add(b, uint32(G)))
	aw = *(*int32)(unsafe.Add(b, uint32(bb)+12))
	if aw == 0 {
		d = S
		goto a
	}
	T = c + 160
	m.StepsLeft = a - 1
	bc = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, G, T, 2, c+8, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 0 {
		d = S
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn24556(m, T)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn5034(m, t&-8+24)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(b, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(u))) = 94489280513
	ax = u + 16
	if t != 0 {
		goto aj
	}
ak:
	bf = 0
	*(*uint8)(unsafe.Add(b, uint32(t+ax))) = uint8(bf)
	d = u
	goto a
aj:
	base.MemoryCopy(m, ax, T, t)
	goto ak
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var ag, aL, j, ah, k, f, g, aM, ai, ac, aj, aN, z, q, G, aO int32
	var aP, aQ, aR, H, aS, ak, I, aT, aU, A, l, J, aV, al, aW, aX int32
	var B, aY, aZ, a0, a1, a2, u, v, w, a3, h, r, b, c, d, a4 int32
	var am, K, a5, a6, n, C, L, ad, a7, a8, a9, an, ba, ao, bb, bc int32
	var bd, be, bf, bg, ap, N, bh, bi, o, D, O, bj, aq, bk, bl, ar int32
	var bm, as, bn, bo, bp, bq, br, bs, at, au, av, aw, ax, ae, P, Q int32
	var R, S, T, s, i, x, t, y, U, ay, az, bt, aA, aB, V, bu int32
	var bv, p, E, W, bw, af, bx, by, F, aC, bz, aD, bA, bB, aE, bC int32
	var bD, bE, bF, aF, X, Y, Z, aa, ab, aG, aH, aI, aJ, aK, bG int32
	ag = 0
	aL = m.G0
	j = aL - 16
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	if l2 != 0 {
		goto l
	}
	ah = ag
m:
	if ah == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch a4 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		P = d
		Q = b
		R = r
		S = c
		T = h
	}
d:
	s = P
	i = Q
	x = R
	t = S
	y = T
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(x) <= 2 {
		goto r
	}
	if 3 < uint32(y) {
		p = s
		E = t
		W = y
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aB == 0 {
		p = s
		E = t
		W = y
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(t) < uint32(V) {
		X = s
		Y = i
		Z = x
		aa = t
		ab = y
		goto b
	}
	if V != 0 {
		goto s
	}
t:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = s + V
	E = t - bu
	W = bv
e:
	if uint32(E) < 4 {
		X = p
		Y = i
		Z = x
		aa = E
		ab = W
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(af)%32)))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = 4
	aC = i + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 255
	bA = int32(*(*uint8)(unsafe.Add(a, uint32((by<<(uint(F)%32)|int32(uint32(bz)>>(uint(F)%32)))&aD)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = i + af
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32((bB<<(uint(af)%32)|int32(uint32(bC)>>6))&aD)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(bF)
	aF = 3
	s = p + F
	i = i + aF
	x = x - aF
	t = E - F
	y = W - F
	goto q
c:
	m.StepsLeft = e
	return 2
l:
	ah = l1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch aM {
	case 0:
		u = f
		v = g
		w = k
		goto a
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	u = f
	v = g
	w = k
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = e
	return a3
v:
	if 3 < uint32(k) {
		A = f
		l = g
		J = k
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == 0 {
		A = f
		l = g
		J = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < uint32(I) {
		goto c
	}
	if I != 0 {
		goto w
	}
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = f - aT
	l = I + g
	J = aU
f:
	if uint32(A) <= 3 {
		goto y
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	al = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(al)%32)))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	B = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32((aX<<(uint(B)%32)|int32(uint32(aY)>>(uint(B)%32)))&255)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	a1 = 61
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0<<(uint(al)%32)&252)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = A - B
	v = l + B
	w = J - B
	goto a
u:
	if 3 < uint32(k) {
		z = f
		q = g
		G = k
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		z = f
		q = g
		G = k
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < uint32(ac) {
		goto c
	}
	if ac != 0 {
		goto z
	}
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = f - aj
	q = aj + g
	G = aN
g:
	if uint32(z) <= 3 {
		goto B
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>2))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aR = 15677
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aR)
	H = 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ<<(uint(H)%32)&240)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = z - H
	v = q + H
	w = G - H
	goto a
z:
	base.MemoryCopy(m, g, ai, ac)
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
	u = z
	v = q
	w = G
	goto a
w:
	base.MemoryCopy(m, g, ak, I)
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
	u = A
	v = l
	w = J
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG
	*(*int32)(unsafe.Add(a, uint32(l4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = e
	return bG
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	aG = X
	aH = Z
	aI = Y
	aJ = aa
	aK = ab
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ae = 4
	P = at + ae
	Q = b + av
	R = r + ax
	S = au - ae
	T = aw - ae
	goto d
p:
	if r == 0 {
		goto C
	}
	if 3 < uint32(h) {
		o = d
		D = c
		O = h
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap == 0 {
		o = d
		D = c
		O = h
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) < uint32(N) {
		goto c
	}
	if N != 0 {
		goto D
	}
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = d + N
	D = c - bh
	O = bi
j:
	if uint32(D) < 4 {
		X = o
		Y = b
		Z = r
		aa = D
		ab = O
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aq = 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aq)%32)))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	ar = 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	as = 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32((bl<<(uint(ar)%32)|int32(uint32(bm)>>(uint(ar)%32)))&as)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32((bo<<(uint(aq)%32)|int32(uint32(bp)>>6))&as)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bs)
	at = o
	au = D
	av = 1
	aw = O
	ax = -1
	goto i
o:
	if uint32(r) < 2 {
		P = d
		Q = b
		R = r
		S = c
		T = h
		goto d
	}
	if 3 < uint32(h) {
		n = d
		C = c
		L = h
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am == 0 {
		n = d
		C = c
		L = h
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) < uint32(K) {
		goto c
	}
	if K != 0 {
		goto F
	}
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = d + K
	C = c - a5
	L = a6
k:
	if uint32(C) < 4 {
		X = n
		Y = b
		Z = r
		aa = C
		ab = L
		goto b
	}
	ad = 2
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ad)%32)))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	an = 4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ao = 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32((a9<<(uint(an)%32)|int32(uint32(ba)>>(uint(an)%32)))&ao)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32((bc<<(uint(ad)%32)|int32(uint32(bd)>>6))&ao)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(bg)
	at = n
	au = C
	av = ad
	aw = L
	ax = -2
	goto i
F:
	base.MemoryCopy(m, d, am, K)
	goto G
C:
	P = d
	Q = b
	R = 0
	S = c
	T = h
	goto d
D:
	base.MemoryCopy(m, d, ap, N)
	goto E
H:
	aG = s
	aH = 0
	aI = ay
	aJ = t
	aK = y
	goto h
r:
	U = 0
I:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ay = i + U
	if x == U {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(l0+37+az))) = uint8(bt)
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + aA
	U = U + aA
	goto I
s:
	base.MemoryCopy(m, s, aB, V)
	goto t
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aF, b, aG, aH, v, d, V, W, n, X, o, Y, Z, w, x, aa int32
	var y, ab, z, aI, A, j, B, aJ, p, aK, aL, C, e, ac, ad, q int32
	var ae, r, af, ag, D, E, ah, F, ai, G, aM, H, k, I, aN, s int32
	var aO, aP, aj, ak, J, g, h, al, K, am, aQ, aR, aS, an, ao, L int32
	var ap, i, f, N, aq, ar, t, as, u, at, au, O, P, av, Q, aw int32
	var R, aT, S, l, T, aU, U, aV, ax, ay, aW, aX, aY, aZ int32
	var a0, az, a1, aA, a2, a3, aB, a4, aC, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, aD, bD, aE, bE int64
	_ = aK
	aF = m.G0
	b = aF - 608
	m.G0 = b
	if uint32(l1) <= 64 {
		goto i
	}
	C = 0
	base.MemoryFill(m, b+192, C, int32(176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 7640891576939301192
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 274877906948
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1
	e = b + 128
	if l3 == C {
		s = C
		goto c
	}
	ac = -1
	ad = 0
	if base.B2i32(e == ad)|base.B2i32(l2 == ad) != 0 {
		s = ac
		goto c
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if a3 != 0 {
		s = ac
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(q+l3) < 129 {
		H = l2
		k = l3
		I = q
		goto e
	}
	ae = b + 224
	r = 128 - q
	if r != 0 {
		goto j
	}
k:
	aB = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aB + 128
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = a4 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aB)))
	m.StepsLeft = c - 1
	Fn2088(m, e, ae)
	a = m.M
	c = m.StepsLeft
	af = 0
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = af
	ag = l2 + r
	D = l3 - r
	if uint32(D) < 129 {
		H = ag
		k = D
		I = af
		goto e
	}
	E = ag
	ah = D
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aC + 128
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = a5 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aC)))
	m.StepsLeft = c - 1
	Fn2088(m, e, E)
	a = m.M
	c = m.StepsLeft
	F = 128
	ai = E + F
	G = ah - F
	if uint32(F) < uint32(G) {
		E = ai
		ah = G
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+224))
	H = ai
	k = G
	I = aM
e:
	if k != 0 {
		goto m
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = aN + k
	s = 0
c:
	if s < 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aO = Fn2089(m, e, b - -64, 64)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO < 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	aj = 32
	ak = l0 + aj
	J = l1 - aj
	if 65 <= uint32(J) {
		goto o
	}
	ap = ak
	i = J
p:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	base.MemoryFill(m, b+432, int32(0), int32(176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = -4942790177534073029
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_extend_i32_u(i|16842752) ^ 7640891576956012808
	f = b + 368
	N = 64
	aq = -1
	ar = 0
	if base.B2i32(f == ar)|base.B2i32(b == ar) != 0 {
		U = aq
		goto f
	}
	bC = *(*int64)(unsafe.Add(a, uint32(f)+80))
	if bC != 0 {
		U = aq
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(t+N) < 129 {
		S = b
		l = N
		T = t
		goto g
	}
	as = b + 464
	u = 128 - t
	if u != 0 {
		goto q
	}
r:
	aD = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aD + 128
	bD = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = bD + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aD)))
	m.StepsLeft = c - 1
	Fn2088(m, f, as)
	a = m.M
	c = m.StepsLeft
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = at
	au = b + u
	O = N - u
	if uint32(O) < 129 {
		S = au
		l = O
		T = at
		goto g
	}
	P = au
	av = O
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aE + 128
	bE = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = bE + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aE)))
	m.StepsLeft = c - 1
	Fn2088(m, f, P)
	a = m.M
	c = m.StepsLeft
	Q = 128
	aw = P + Q
	R = av - Q
	if uint32(Q) < uint32(R) {
		P = aw
		av = R
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+224))
	S = aw
	l = R
	T = aT
g:
	if l != 0 {
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+224))
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = aU + l
	U = 0
f:
	if U < 0 {
		goto v
	}
	ax = b + 368
	ay = b - -64
	m.StepsLeft = c - 1
	aW = Fn2089(m, ax, ay, i)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn2097(m, ax, 240)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aW < 0 {
		goto a
	}
	if i != 0 {
		goto w
	}
a:
	m.StepsLeft = c - 1
	Fn2097(m, b+128, 240)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	m.G0 = b + 608
	m.StepsLeft = c
	return
i:
	if l1 == 0 {
		goto x
	}
	v = 0
	base.MemoryFill(m, b+192, v, int32(176))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -4942790177534073029
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(l1|16842752) ^ 7640891576956012808
	d = b + 128
	if l3 == v {
		p = v
		goto d
	}
	V = -1
	W = 0
	if base.B2i32(d == W)|base.B2i32(l2 == W) != 0 {
		p = V
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if a0 != 0 {
		p = V
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(n+l3) < 129 {
		A = l2
		j = l3
		B = n
		goto h
	}
	X = b + 224
	o = 128 - n
	if o != 0 {
		goto y
	}
z:
	az = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = az + 128
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = a1 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(az)))
	m.StepsLeft = c - 1
	Fn2088(m, d, X)
	a = m.M
	c = m.StepsLeft
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = Y
	Z = l2 + o
	w = l3 - o
	if uint32(w) < 129 {
		A = Z
		j = w
		B = Y
		goto h
	}
	x = Z
	aa = w
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aA + 128
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = a2 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aA)))
	m.StepsLeft = c - 1
	Fn2088(m, d, x)
	a = m.M
	c = m.StepsLeft
	y = 128
	ab = x + y
	z = aa - y
	if uint32(y) < uint32(z) {
		x = ab
		aa = z
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+224))
	A = ab
	j = z
	B = aI
h:
	if j != 0 {
		goto B
	}
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aJ + j
	p = 0
d:
	if p < 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aK = Fn2089(m, d, l0, l1)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
x:
	m.StepsLeft = c - 1
	Fn2097(m, b+128, 240)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if aH != 0 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -1
	goto a
b:
	m.StepsLeft = c
	return
D:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = -1
	goto E
y:
	base.MemoryCopy(m, n+X, l2, o)
	goto z
B:
	base.MemoryCopy(m, d+B+96, A, j)
	goto C
j:
	base.MemoryCopy(m, q+ae, l2, r)
	goto k
m:
	base.MemoryCopy(m, e+I+96, H, k)
	goto n
o:
	g = b + 464
	h = ak
	al = J
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	base.MemoryFill(m, b+432, int32(0), int32(176))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = bp
	K = 64
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 7640891576939301192
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = K
	am = b + 368
	m.StepsLeft = c - 1
	aQ = Fn2089(m, am, b - -64, K)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn2097(m, am, 240)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aQ < 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(h))) = bt
	an = 32
	ao = h + an
	L = al - an
	if 64 < uint32(L) {
		h = ao
		al = L
		goto F
	}
	ap = ao
	i = L
	goto p
q:
	base.MemoryCopy(m, t+as, b, u)
	goto r
t:
	base.MemoryCopy(m, f+T+96, S, l)
	goto u
v:
	m.StepsLeft = c - 1
	Fn2097(m, f, 240)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto a
w:
	base.MemoryCopy(m, ap, ay, i)
	goto a
}
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, o, x, y, p, z, c, aE, aF, I, J, aG, K, q, L, r int32
	var N, aH, s, O, P, aI, aJ, t, aK, aL, aM, Q, aN, R, aO, S int32
	var d, T, U, aP, V, aQ, aR, aS, W, aT, aU, aV, aW, A, aX, aY int32
	var aZ, e, a0, B, a1, a2, X, a3, Y, h, a4, C, u, i, a5, a6 int32
	var Z, a7, a8, aa, D, ab, a9, ac, j, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, ba, bb, am, E, an, ao, F, bc, bd, ap, aq, be, bf, bg int32
	var k, ar, bh, as, bi, bj, at, au, l, bk, av, bl, aw, bm, bn, ax int32
	var bo, bp, bq, G, v, ay, br, n, bs, az, bt, bu, bv, bw, bx, f int32
	var H, by, bz, bA, aA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, w, bN, bO, aB, aC, g int32
	var bP, bQ int64
	_, _, _, _, _ = bx, bC, bE, bI, bK
	aD = m.G0
	o = aD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto l
	}
	t = 0
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[32])) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aM&16 != 0 {
		goto n
	}
	Q = 216
o:
	aN = *(*int32)(unsafe.Add(a, uint32(aL+Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aN
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = R
	aO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if t != 0 {
		goto p
	}
	S = 7
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = S
	if t != 0 {
		goto r
	}
	d = 10715036
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if aO&64 != 0 {
		goto t
	}
	T = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = T
	U = x & 134217728
	if U == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aP == 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aS) < 2 {
		goto w
	}
	m.StepsLeft = b - 1
	W = Fn4588(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = W
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aU&64 != 0 {
		A = W
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV - 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = aW
f:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4626(m, A, aX, 303)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4477(m, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a0 == 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
	if y != 0 {
		goto y
	}
	k = o
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[36]))
	if ar != 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	as = bh
B:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[32])) = bj
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 0 {
		goto C
	}
D:
	if U != 0 {
		goto E
	}
F:
	if k != o {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4702(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	G = 1
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	if v == 0 {
		g = G
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ay == 0 {
		g = G
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if x&131072|base.B2i32(br == 1) != 0 {
		g = G
		goto b
	}
	if x&2097152 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	az = bs - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az == 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bu&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4685(m, n)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
c:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bw&4 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = l0
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = *(*int32)(unsafe.Add(a, _consts[34]))
	if bN != 0 {
		goto I
	}
	g = w + 28 | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
l:
	m.StepsLeft = b - 1
	c = Fn4563(m, z)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = l0 + 48
	J = 4
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = I
	L = K
	r = aG + K<<(uint(J)%32)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int64)(unsafe.Add(a, uint32(q)))
	N = 8
	aH = *(*int32)(unsafe.Add(a, uint32(q+N)))
	*(*int32)(unsafe.Add(a, uint32(r+N))) = aH
	*(*int64)(unsafe.Add(a, uint32(r))) = bP
	s = L + 1
	O = 16
	P = q + O
	if P != I+z<<(uint(J)%32) {
		q = P
		L = s
		r = r + O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ - aI + s
	t = c
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	Q = 220
	goto o
p:
	S = 775
	goto q
r:
	d = t
	goto s
t:
	T = 6
	goto u
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aR
	goto e
w:
	A = d
	goto f
x:
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if B&1 != 0 {
		goto K
	}
	X = B
L:
	if X == 0 {
		goto M
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(a4) < uint32(h) {
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bb&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + h*28
h:
	am = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(h) < uint32(am) {
		goto P
	}
Q:
	F = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if F&1 != 0 {
		goto R
	}
	ap = F
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
	aq = *(*int32)(unsafe.Add(a, _consts[38]))
	if aq == 1727 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bf | 131072
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto g
K:
	a1 = *(*int32)(unsafe.Add(a, _consts[39]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+B)))
	X = a2
	goto L
M:
	m.StepsLeft = b - 1
	Fn3337(m, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto N
O:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if a5&1 == 0 {
		goto U
	}
V:
	Z = C << 4
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	aa = a7 + a8
	if i == aa {
		goto W
	}
	j = l0 + Z
	ad = 0
	ae = i - C
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = j + (aa-i)<<4
	ag = 40
	ah = j + ag
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(af+ag))) = ai
	aj = 32
	bQ = *(*int64)(unsafe.Add(a, uint32(j+aj)))
	*(*int64)(unsafe.Add(a, uint32(af+aj))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ak = ad | ai
	al = ae + 1
	if al != 0 {
		j = j - 16
		ad = ak
		ae = al
		goto X
	}
	if ak&65280 == 0 {
		goto i
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ba | 524288
i:
	goto h
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6 + i*28
	goto V
W:
	D = l0 + Z + 41
	ab = i - C
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 != 0 {
		goto Y
	}
	ac = ab + 1
	if ac != 0 {
		D = D - 16
		ab = ac
		goto Z
	}
	goto i
P:
	E = h<<4 + l0 + 56
	an = h - am
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ao = an + 1
	if ao != 0 {
		E = E + 16
		an = ao
		goto aa
	}
	goto Q
R:
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+F)))
	ap = bd
	goto S
T:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = be | 1
	goto b
y:
	k = y
	goto z
A:
	as = ar
	goto B
C:
	au = at
	l = l0 + 48
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bk == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bl - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4701(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	ax = au - 1
	if ax != 0 {
		au = ax
		l = l + 16
		goto ab
	}
	goto D
E:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3342(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4424(m, n)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
H:
	bx = 57623816
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, _consts[37])) = by
	bz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, _consts[41])) = bz
	*(*int32)(unsafe.Add(a, _consts[40])) = H
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = bA - f
	if aA == 16384 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	if 31 < uint32(bG) {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, _consts[43]))
	if aA == bH {
		bI = 57624924
		bJ = *(*int32)(unsafe.Add(a, _consts[44]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
		*(*int32)(unsafe.Add(a, _consts[44])) = f
		bK = 57624928
		bL = *(*int32)(unsafe.Add(a, _consts[42]))
		*(*int32)(unsafe.Add(a, _consts[42])) = bL + 1
		goto d
	}
k:
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
ac:
	bB = *(*int32)(unsafe.Add(a, _consts[45]))
	if 31 < uint32(bB) {
		goto k
	}
	bC = 57624932
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bD
	*(*int32)(unsafe.Add(a, _consts[46])) = f
	bE = 57624936
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bF + 1
	goto d
I:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if bO != 149 {
		goto ad
	}
	aC = w
ae:
	g = aC | 1
	goto b
ad:
	*(*int32)(unsafe.Add(a, _consts[47])) = w
	aB = 57624192
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	aC = aB
	goto ae
}
func Fn4472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, g, c, f, D, a2, a3, a4, a5, ah, ai, a6, a7, E, F, a8 int32
	var aj, G, ak, t, u, a9, al, ba, bb, am, H, an, I, J, bc, bd int32
	var be, o, p, ao, ap, K, L, aq, bf, ar, h, bg, N, as, v, at int32
	var au, O, bh, bi, q, av, aw, bj, bk, P, ax, ay, w, az, aA, x int32
	var aB, Q, aC, aD, j, bl, bm, bn, bo, R, aE, s, S, k, aF, bp int32
	var bq, aG, br, T, bs, bt, y, bu, bv, aH, aI, e, i, bw, bx, by int32
	var bz, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, bJ, aJ, l, bK, bL int32
	var bM, z, bN, aK, bO, bP, bQ, bR, bS, bT, bU, bV, aL, aM, bW, V int32
	var bX, bY, bZ, b0, b1, W, b2, aN, aO, b3, X, b4, b5, b6, b7, b8 int32
	var Y, b9, ca, cb, aP, r, aQ, cc, cd, aR, aS, ce, Z, aT, cf, cg int32
	var aa, ab, ch, aU, ac, aV, A, B, ci, aW, cj, ck, aX, ad, aY, ae int32
	var af, cl, cm, cn, co, cp, ag, cq, cr, n, cs, ct, cu, C, cv, aZ int32
	var cw, cx, cy, a0, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var d int32
	_, _, _ = a6, cf, cD
	a1 = m.G0
	g = a1 - 48
	m.G0 = g
	c = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if l3 == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != a2 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = a3
	S = a4
E:
	if 16 <= s {
		aI = s
		e = S
		goto F
	}
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto f
	}
	k = S
m:
	aF = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if bp&2 != 0 {
		d = aF
		goto b
	}
	m.StepsLeft = b - 1
	bq = Fn4456(m, k)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		y = 1
		goto g
	}
	aG = 0
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	T = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if T == c {
		y = aG
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bs&-1073741824 == 1073741824 {
		goto G
	}
H:
	y = 1
g:
	if y != 0 {
		d = aF
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if bv&33554431 != 0 {
		goto I
	}
	aH = 0
J:
	aI = bu
	e = aH
F:
	i = c + aI
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bw == 0 {
		goto K
	}
	if e == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aN&7296 == 0 {
		goto d
	}
	if aN&128 != 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	if aO == 0 {
		goto L
	}
	X = aO
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if X == b4 {
		goto N
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if b5&8 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	m.StepsLeft = b - 1
	b8 = Fn4447(m, b7, X)
	a = m.M
	b = m.StepsLeft
	Y = b8
n:
	if Y != 0 {
		d = i
		goto b
	}
h:
	d = 0
b:
	m.G0 = g + 48
	m.StepsLeft = b
	return d
o:
	d = 57623520
	goto b
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if a0&8192 != 0 {
		goto Q
	}
	if a0&32768 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cA = Fn4466(m, c, l1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto p
	}
	d = 57623520
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ | 1
	m.StepsLeft = b - 1
	cw = Fn4472(m, n, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cy & -2
	d = cw
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r != 0 {
		goto S
	}
T:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+200))
	if cm != 0 {
		goto U
	}
V:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cq) < 1073741824 {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	m.StepsLeft = b - 1
	n = Fn4433(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	if cr == 0 {
		c = n
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+19)))
	if cu&64 == 0 {
		c = n
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn4451(m, n, l1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aZ&1 != 0 {
		c = n
		goto c
	}
	goto R
i:
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto e
f:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+200))
	if cb != 0 {
		goto W
	}
	aP = 57623520
X:
	d = aP
	goto b
q:
	if D != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4448(m, o, f, l1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto f
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if a5 != 0 {
		goto Y
	}
Z:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bc != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bd == 0 {
		goto i
	}
	if D != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4445(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
aa:
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&14 == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, _consts[48]))
	if ao == 0 {
		goto ab
	}
	h = ao
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bg == h {
		goto j
	}
	if p&8 != 0 {
		goto ad
	}
ae:
	if p&4 != 0 {
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+32))
	P = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if h == 0 {
		goto ag
	}
	ax = 1
	if P == h {
		Q = ax
		goto r
	}
	ay = P
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if h != w {
		goto ai
	}
	az = 0
aj:
	if az != 0 {
		ay = w
		goto ah
	}
	if w != 0 {
		Q = ax
		goto r
	}
	aA = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if x != 0 {
		goto al
	}
	aB = 0
am:
	if aB != 0 {
		aA = x
		goto ak
	}
	Q = base.B2i32(x != 0)
r:
	aC = Q
an:
	if aC == 0 {
		goto q
	}
j:
	aD = p
	j = o
ao:
	if aD&16 != 0 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if bn != 0 {
		goto aq
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bo&33554431 != 0 {
		goto ar
	}
	R = 0
as:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto at
	}
au:
	s = aE
	S = R
	goto E
Y:
	ah = f + 88
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == 0 {
		goto av
	}
	E = ai
aw:
	F = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F+(a8|E)<<2)))
	if aj == -1 {
		goto s
	}
	G = aj + F
	ak = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ak == l1 {
		I = G
		goto t
	}
	t = G
	u = ak
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(a9 != E) != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if al != ba {
		goto u
	}
	m.StepsLeft = b - 1
	bb = Fn24543(m, u+16, l1+16, al)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		I = t
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am == -1 {
		goto s
	}
	H = am + F
	an = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if an != l1 {
		t = H
		u = an
		goto ax
	}
	I = H
t:
	J = I
ay:
	if J != 0 {
		goto aa
	}
	goto Z
av:
	m.StepsLeft = b - 1
	a6 = Fn4540(m, l1)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = a7
	goto aw
s:
	J = 0
	goto ay
a:
	m.StepsLeft = b
	return 0
ab:
	ap = 57623824
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ap)))
	if K == 0 {
		goto aA
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != 0 {
		goto aB
	}
aC:
	ap = K + 32
	goto az
aD:
	h = ar
	goto ac
v:
	goto aD
aA:
	ar = 0
	goto v
aB:
	aq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aq|base.B2i32(bf != 1) != 0 {
		ar = aq
		goto v
	}
	goto aC
ad:
	N = 0
	if base.B2i32(h == N)|base.B2i32(h == f) != 0 {
		q = N
		goto k
	}
	as = f
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if h != v {
		goto aF
	}
	at = 0
aG:
	if at != 0 {
		as = v
		goto aE
	}
	if v == 0 {
		q = N
		goto k
	}
	m.StepsLeft = b - 1
	au = Fn4558(m, h+88, l1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if bh&4 == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bi == h {
		q = O
		goto k
	}
w:
	q = 0
k:
	if q != 0 {
		goto aH
	}
aI:
	if p&1 != 0 {
		goto j
	}
	goto ae
aF:
	at = v
	goto aG
aH:
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = 16
	if base.B2i32(av&aw == 0)|p&aw != 0 {
		aD = av
		j = q
		goto ao
	}
	goto aI
af:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bj != f {
		goto i
	}
	goto q
ag:
	aC = 0
	goto an
ai:
	az = w
	goto aj
al:
	aB = base.B2i32(P != x)
	goto am
ap:
	if D != 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bl
	m.StepsLeft = b - 1
	Fn4519(m, 8, 8803152, g+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
aq:
	if l3 == 0 {
		k = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	k = j
	goto m
ar:
	R = j
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto au
G:
	m.StepsLeft = b - 1
	bt = Fn4428(m, T)
	a = m.M
	b = m.StepsLeft
	if bt == c {
		y = aG
		goto g
	}
	goto H
I:
	aH = k
	goto J
d:
	d = i
	goto b
K:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+200))
	if by == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bz = Fn4451(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bB&1 != 0 {
		goto x
	}
	U = 0
	if e == U {
		d = U
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bC&1 == 0 {
		d = U
		goto b
	}
x:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bD) < 1073741824 {
		goto y
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bE&4 == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+200))
	if bG != 0 {
		goto aJ
	}
	aJ = 0
aK:
	m.StepsLeft = b - 1
	l = Fn4433(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if l == 0 {
		goto o
	}
	if aJ == 0 {
		c = l
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+19)))
	if bM&64 == 0 {
		c = l
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn4451(m, l, l1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK&1 != 0 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK | 1
	m.StepsLeft = b - 1
	bO = Fn4472(m, l, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ & -2
	d = bO
	goto b
y:
	if l2 == 2 {
		goto aL
	}
	if e != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
aJ:
	m.StepsLeft = b - 1
	bH = Fn4451(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	aJ = bJ & 1
	goto aK
aL:
	if e != 0 {
		goto aO
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bT
	m.StepsLeft = b - 1
	Fn4519(m, 2, 8838392, g+16)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bV != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
aO:
	m.StepsLeft = b - 1
	Fn4460(m, e, l1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = 57623520
	goto b
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL&7296 != 0 {
		goto aP
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b2&33554431 != 0 {
		goto d
	}
	goto aN
aP:
	if aL&128 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, _consts[48]))
	if aM == 0 {
		goto aQ
	}
	V = aM
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if V == bX {
		goto aS
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bY&8 == 0 {
		goto aT
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	m.StepsLeft = b - 1
	b1 = Fn4447(m, b0, V)
	a = m.M
	b = m.StepsLeft
	W = b1
z:
	if W != 0 {
		d = i
		goto b
	}
	goto h
aQ:
	m.StepsLeft = b - 1
	bW = Fn3254(m)
	a = m.M
	b = m.StepsLeft
	V = bW
	goto aR
aS:
	W = 1
	goto z
aT:
	W = 0
	goto z
L:
	m.StepsLeft = b - 1
	b3 = Fn3254(m)
	a = m.M
	b = m.StepsLeft
	X = b3
	goto M
N:
	Y = 1
	goto n
O:
	Y = 0
	goto n
W:
	aP = 0
	goto X
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= uint32(aQ) {
		goto aU
	}
	Z = r
aV:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == 0 {
		goto aW
	}
	aa = aT
aX:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ab+(ch|aa)<<2)))
	if aU == -1 {
		goto A
	}
	ac = aU + ab
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if aV == l1 {
		ae = ac
		goto B
	}
	A = ac
	B = aV
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(ci != aa) != 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aW != cj {
		goto C
	}
	m.StepsLeft = b - 1
	ck = Fn24543(m, B+16, l1+16, aW)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		ae = A
		goto B
	}
C:
	aX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aX == -1 {
		goto A
	}
	ad = aX + ab
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if aY != l1 {
		A = ad
		B = aY
		goto aY
	}
	ae = ad
B:
	af = ae
aZ:
	if af != 0 {
		d = af
		goto b
	}
	goto T
aU:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cc&64 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ - 1
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = cd
a1:
	m.StepsLeft = b - 1
	aS = Fn4588(m, aR)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	Z = aS
	goto aV
a0:
	aR = r
	goto a1
aW:
	m.StepsLeft = b - 1
	cf = Fn4540(m, l1)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = cg
	goto aX
A:
	af = 0
	goto aZ
U:
	m.StepsLeft = b - 1
	cn = Fn4451(m, c, l1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if cp&1 == 0 {
		d = 0
		goto b
	}
	goto V
Q:
	m.StepsLeft = b - 1
	Fn4465(m, ag, l1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d = 57623520
	goto b
p:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cC == 0 {
		goto a2
	}
a3:
	if l2 == 2 {
		goto a4
	}
D:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cJ = Fn4591(m, cI, l1, 57623504)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	d = cJ
	goto b
a2:
	m.StepsLeft = b - 1
	cD = Fn4438(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto a3
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	m.StepsLeft = b - 1
	Fn4519(m, 2, 8838392, g)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn4775(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, e, b, Y, t, u, Z, aa, ab, ac, v, ad, w, ae, af, x int32
	var ag, y, ah, z, ai, aj, d, ak, al, am, an, ao, A, ap, B, aq int32
	var ar, as, C, D, g, at, au, i, av, E, aw, ax, j, ay, F, az int32
	var aA, aB, aC, o, l, f, aD, G, aE, H, I, p, J, aF, aG, K int32
	var h, aH, k, q, aI, aJ, L, aK, r, aL, aM, aN, aO, N, O, aP int32
	var P, aQ, aR, aS, aT, aU, Q, aV, R, S, aW, aX, aY, aZ, a0, T int32
	var U, a1, V, s, a2, a3, a4, a5, W, n, a6 int32
	var a7, a8 float64
	var a9, ba int64
	_ = aE
	X = m.G0
	e = X - 32
	m.G0 = e
	b = l0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch Y - 2 {
	case 0, 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5, 7:
		goto g
	case 6:
		goto r
	case 8:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
c:
	m.G0 = e + 32
	m.StepsLeft = c
	return
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto c
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 10 {
		goto v
	}
	V = b
	s = T
w:
	switch s {
	case 0:
		W = 8620815
		goto h
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = c - 1
	a5 = Fn688(m, s)
	a = m.M
	c = m.StepsLeft
	n = a5
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	m.StepsLeft = c - 1
	Fn4527(m, 8518348, e)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
g:
	goto u
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if aP != 0 {
		goto A
	}
	R = N
	S = O
B:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+72))
	m.StepsLeft = c - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, R, e+8, 19)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	ba = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	goto f
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aO + 8
	goto f
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4519(m, 2, 8860458, 0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	aa = Fn4776(m, Z, e+28, e+8)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	switch aa - 4 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 == 0 {
		goto E
	}
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	Fn4519(m, 8192, 8793317, 0)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[34]))
	if ao != 0 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = as & 64
	if C != 0 {
		goto H
	}
	D = 262
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto J
	}
	if C != 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(ax) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB & -513
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	o = am
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = aC + 15 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((f-97)&255) <= 25 {
		goto N
	}
	if uint32((f-65)&255) <= 25 {
		goto O
	}
	if 9 < uint32((f-48)&255) {
		goto b
	}
	if f == 57 {
		goto P
	}
	I = f + 1
Q:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	if f != 57 {
		goto b
	}
	p = 2
j:
	J = o - 1
	if J != 0 {
		o = J
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = aG + 1
	m.StepsLeft = c - 1
	h = Fn5034(m, K&-8+24)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if q != 0 {
		goto R
	}
S:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(h+q+17))) = uint8(aI)
	aJ = int32(base.Ui32(int32(3228001)) >> (uint(p<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aJ)
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if L&64 != 0 {
		goto k
	}
	if L&128 != 0 {
		goto T
	}
	m.StepsLeft = c - 1
	Fn4986(m, k)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
b:
	goto c
p:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(a7, float64(1))
	goto c
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 1
	if t <= u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	r = 4
	goto e
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ag == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4986(m, ai)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(a8, float64(1))
	r = 5
	goto e
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ac == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4986(m, ae)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x != 2147483647 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	r = 5
	goto e
a:
	m.StepsLeft = c
	return
E:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	goto F
G:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto V
	}
	m.StepsLeft = c - 1
	Fn4986(m, d)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = c - 1
	Fn24569(m, d)
	a = m.M
	c = m.StepsLeft
	goto b
H:
	D = 6
	goto I
J:
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	goto b
K:
	m.StepsLeft = c - 1
	i = Fn5034(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if g != 0 {
		goto W
	}
X:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto i
W:
	base.MemoryCopy(m, E, d+16, g)
	goto X
L:
	m.StepsLeft = c - 1
	j = Fn5034(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	F = j + 16
	if g != 0 {
		goto Y
	}
Z:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA - 1
	goto i
Y:
	base.MemoryCopy(m, F, d+16, g)
	goto Z
N:
	aD = base.B2i32(f == 122)
	if f == 122 {
		goto aa
	}
	G = f + 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	if aD == 0 {
		goto b
	}
	p = 0
	goto j
aa:
	G = 97
	goto ab
O:
	aE = base.B2i32(f == 90)
	if f == 90 {
		goto ac
	}
	H = f + 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	if f == 90 {
		p = 1
		goto j
	}
	goto b
ac:
	H = 65
	goto ad
P:
	I = 48
	goto Q
R:
	base.MemoryCopy(m, h+17, k+16, q)
	goto S
T:
	m.StepsLeft = c - 1
	Fn24569(m, k)
	a = m.M
	c = m.StepsLeft
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	m.StepsLeft = c - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, b, b, e+8)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	R = Q
	S = aV
	goto B
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	s = a1
	goto w
h:
	n = W
	goto d
y:
	W = 8667609
	goto h
x:
	n = 8681756
	goto d
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	n = a4 + 16
	goto d
}
func Fn4846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, al, f, am, an, O, o, y, z, k, A, g, ao, P, ap, aq int32
	var ar, B, as, Q, at, au, av, aw, R, ax, ay, az, p, S, aA, aB int32
	var q, aC, C, r, c, aD, aE, D, aF, aG, d, T, E, aH, aI, s int32
	var U, aJ, V, aK, aL, aM, aN, aO, W, aP, X, Y, aQ, Z, F, aR int32
	var aS, aT, aU, aa, t, aV, aW, ab, aX, h, aY, ac, l, G, H, aZ int32
	var u, ad, n, a0, I, J, ae, af, i, v, a1, a2, ag, j, a3, a4 int32
	var a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, ah, bm, ai, bn, bo, bp, bq, br, bs, bt, x int32
	var e, aj, K, ak, bu, L float64
	_, _, _, _, _, _, _ = aK, a4, a6, a9, bc, bf, bs
	N = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if am == 1 {
		goto n
	}
o:
	O = l1 + 12
	o = N
	y = O
	z = N
	k = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) < uint32(A) {
		goto q
	}
	S = 0
	if k == S {
		x = S
		goto e
	}
	if A == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn4563(m, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aC) <= uint32(q) {
		x = 1
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(O+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = r + 8
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aD == 258 {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aW != 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if h != 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bj = Fn4606(m, bi, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto b
	}
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if bl == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4701(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = 0
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
n:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8591965, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
q:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto x
	}
y:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	B = g + 8
	m.StepsLeft = b - 1
	Fn4841(m, B)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 258 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	p = base.B2i32(az == 64) & k
g:
	o = g
	y = y + 4
	z = z + 1
	k = p
	goto p
x:
	if o != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8467180, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ao&65534 == 64 {
		goto C
	}
	P = 4
D:
	ap = *(*int32)(unsafe.Add(a, uint32(o+P)))
	*(*int32)(unsafe.Add(a, _consts[50])) = ap
	goto B
C:
	P = 20
	goto D
z:
	Q = g + 12
	m.StepsLeft = b - 1
	Fn4841(m, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if au != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if aw != 64 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		p = k
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ax == 64 {
		p = k
		goto g
	}
j:
	p = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10715036
	x = 1
	goto e
b:
	q = q + 1
	goto s
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	bs = Fn4608(m, bq, br, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if aE == 7 {
		goto F
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 10 {
		goto G
	}
	Z = c
	F = X
H:
	switch F {
	case 0:
		aa = 8620815
		goto k
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	aU = Fn688(m, F)
	a = m.M
	b = m.StepsLeft
	t = aU
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8602378, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = aG
	T = 0
	E = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aH&4 != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aI
	U = d + 24
N:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aM = Fn4606(m, V, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto f
	}
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aO == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
l:
	d = U
	T = s
	E = E - 1
	goto L
M:
	s = T
	U = d + 16
	goto N
O:
	m.StepsLeft = b - 1
	aK = Fn4592(m, V, s, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto P
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	F = aQ
	goto H
k:
	t = aa
	goto h
J:
	aa = 8667609
	goto k
I:
	t = 8681756
	goto h
K:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	t = aT + 16
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	goto v
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch aY - 1 {
	case 0:
		goto i
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto E
	case 4:
		goto S
	case 5:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8690523, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bf = Fn4608(m, be, 1, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bc = Fn4608(m, bb, 0, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
S:
	e = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		goto U
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto V
	}
	w = base.I32_trunc_sat_f64_s(e)
	L = e
m:
	if base.F64_ne(L, base.F64_convert_i32_s(w)) != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a9 = Fn4608(m, a8, w, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if G <= 47 {
		goto W
	}
X:
	u = l + 16
	ad = f + 12
	n = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = base.B2i32(a0 == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(u+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	ae = H - I
	af = 10
	if base.B2i32(af < ae)|base.B2i32(ae == af)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	v = I + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	if H == v {
		goto Z
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	ag = (a2 - 48) & 255
	if 9 < uint32(ag) {
		j = n
		goto c
	}
	i = i*10 + ag
	v = v + 1
	goto Y
d:
	m.StepsLeft = b - 1
	a6 = Fn4592(m, ac, l, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
W:
	if G != 45 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((aZ-58)&255) < 246 {
		goto d
	}
	goto X
aa:
	if j == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a4 = Fn4608(m, ac, a3, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
c:
	goto aa
Z:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a1 == 45 {
		goto ab
	}
	if i < 0 {
		j = n
		goto c
	}
ac:
	j = 1
	goto c
ab:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - i
	goto ac
U:
	w = 0
	L = e
	goto m
V:
	aj = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aj)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ad
	}
	ak = K
ae:
	bu = *(*float64)(unsafe.Add(a, uint32(h)+8))
	w = base.I32_trunc_sat_f64_u(ak)
	L = bu
	goto m
ad:
	ak = base.F64_add(base.F64_ceil(K), aj)
	goto ae
}
func Fn5762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var h, a, i, j, f, d, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, e, aM, g, aN, aO, aP int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, p, r, x, z, F, H, J, L, O, Q, S, U, W, aa, ac
	_, _, _, _, _, _, _, _, _, _ = ae, ag, ai, ak, am, ao, aq, as, aC, aF
	h = m.G0
	a = h - 1424
	m.G0 = a
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+28)))
	if i&8 != 0 {
		goto d
	}
	j = 0
	*(*uint8)(unsafe.Add(c, uint32(a)+416)) = uint8(j)
	if l5 != 0 {
		goto e
	}
	f = 9076941
f:
	if l4 != 0 {
		goto g
	}
	d = 9076941
h:
	switch l1 {
	case 0:
		goto d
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
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	default:
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 15:
		goto u
	case 17:
		goto v
	case 19:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 37:
		goto N
	case 38:
		goto O
	case 39:
		goto P
	}
	m.StepsLeft = b - 1
	aA = Fn5079(m, 9076290)
	c = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
c:
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if aM == 0 {
		goto Q
	}
R:
	if l3 != 0 {
		goto S
	}
	g = l2
T:
	m.StepsLeft = b - 1
	Fn5763(m, l0, g, l1, e, l4, l5)
	c = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(c, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, e)
	c = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	m.G0 = a + 1424
	m.StepsLeft = b
	return
e:
	f = l5
	goto f
g:
	d = l4
	goto h
b:
	aE = int32(*(*uint8)(unsafe.Add(c, uint32(a)+416)))
	if aE == 0 {
		goto U
	}
V:
	aH = 0
	*(*uint8)(unsafe.Add(c, uint32(a)+1415)) = uint8(aH)
	m.StepsLeft = b - 1
	aI = Fn5079(m, a+416)
	c = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(a)+412)) = aI
	m.StepsLeft = b - 1
	aK = Fn5098(m, a+412)
	c = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = aK
	goto c
j:
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = d
	m.StepsLeft = b - 1
	aC = Fn24523(m, a+416, 1000, 9046627, a+16)
	c = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
L:
	m.StepsLeft = b - 1
	ay = Fn5079(m, 9040010)
	c = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto c
K:
	m.StepsLeft = b - 1
	aw = Fn5079(m, 9057203)
	c = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto c
J:
	m.StepsLeft = b - 1
	au = Fn5079(m, 9039521)
	c = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	goto c
I:
	*(*int32)(unsafe.Add(c, uint32(a)+400)) = d
	m.StepsLeft = b - 1
	as = Fn24523(m, a+416, 1000, 9046382, a+400)
	c = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(c, uint32(a)+384)) = d
	m.StepsLeft = b - 1
	aq = Fn24523(m, a+416, 1000, 9046574, a+384)
	c = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(c, uint32(a)+368)) = d
	m.StepsLeft = b - 1
	ao = Fn24523(m, a+416, 1000, 9041772, a+368)
	c = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(c, uint32(a)+352)) = d
	m.StepsLeft = b - 1
	am = Fn24523(m, a+416, 1000, 9041808, a+352)
	c = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(c, uint32(a)+336)) = d
	m.StepsLeft = b - 1
	ak = Fn24523(m, a+416, 1000, 9041845, a+336)
	c = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(c, uint32(a)+320)) = d
	m.StepsLeft = b - 1
	ai = Fn24523(m, a+416, 1000, 9058334, a+320)
	c = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(c, uint32(a)+308)) = f
	*(*int32)(unsafe.Add(c, uint32(a)+304)) = d
	m.StepsLeft = b - 1
	ag = Fn24523(m, a+416, 1000, 9044832, a+304)
	c = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(c, uint32(a)+292)) = f
	*(*int32)(unsafe.Add(c, uint32(a)+288)) = d
	m.StepsLeft = b - 1
	ae = Fn24523(m, a+416, 1000, 9047494, a+288)
	c = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(c, uint32(a)+272)) = d
	m.StepsLeft = b - 1
	ac = Fn24523(m, a+416, 1000, 9039849, a+272)
	c = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(c, uint32(a)+256)) = d
	m.StepsLeft = b - 1
	aa = Fn24523(m, a+416, 1000, 9042856, a+256)
	c = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Y = Fn5079(m, 9039229)
	c = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto c
y:
	*(*int32)(unsafe.Add(c, uint32(a)+240)) = d
	m.StepsLeft = b - 1
	W = Fn24523(m, a+416, 1000, 9051474, a+240)
	c = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(c, uint32(a)+224)) = d
	m.StepsLeft = b - 1
	U = Fn24523(m, a+416, 1000, 9037430, a+224)
	c = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(c, uint32(a)+208)) = d
	m.StepsLeft = b - 1
	S = Fn24523(m, a+416, 1000, 9044986, a+208)
	c = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(c, uint32(a)+192)) = d
	m.StepsLeft = b - 1
	Q = Fn24523(m, a+416, 1000, 9039669, a+192)
	c = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
O:
	*(*int32)(unsafe.Add(c, uint32(a)+176)) = d
	m.StepsLeft = b - 1
	O = Fn24523(m, a+416, 1000, 9053517, a+176)
	c = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(c, uint32(a)+164)) = f
	*(*int32)(unsafe.Add(c, uint32(a)+160)) = d
	m.StepsLeft = b - 1
	L = Fn24523(m, a+416, 1000, 9045882, a+160)
	c = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(c, uint32(a)+144)) = d
	m.StepsLeft = b - 1
	J = Fn24523(m, a+416, 1000, 9045025, a+144)
	c = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(c, uint32(a)+132)) = f
	*(*int32)(unsafe.Add(c, uint32(a)+128)) = d
	m.StepsLeft = b - 1
	H = Fn24523(m, a+416, 1000, 9044633, a+128)
	c = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(c, uint32(a)+112)) = d
	m.StepsLeft = b - 1
	F = Fn24523(m, a+416, 1000, 9052160, a+112)
	c = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	D = Fn5079(m, 9052192)
	c = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto c
q:
	m.StepsLeft = b - 1
	B = Fn5079(m, 9058372)
	c = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto c
p:
	*(*int32)(unsafe.Add(c, uint32(a)+96)) = d
	m.StepsLeft = b - 1
	z = Fn24523(m, a+416, 1000, 9047470, a+96)
	c = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(c, uint32(a)+80)) = d
	m.StepsLeft = b - 1
	x = Fn24523(m, a+416, 1000, 9047604, a+80)
	c = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	v = Fn5079(m, 9053834)
	c = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
	goto c
n:
	m.StepsLeft = b - 1
	t = Fn5079(m, 9053317)
	c = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
m:
	*(*int32)(unsafe.Add(c, uint32(a)+64)) = d
	m.StepsLeft = b - 1
	r = Fn24523(m, a+416, 1000, 9046655, a - -64)
	c = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(c, uint32(a)+48)) = d
	m.StepsLeft = b - 1
	p = Fn24523(m, a+416, 1000, 9056831, a+48)
	c = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(c, uint32(a)+36)) = f
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = d
	m.StepsLeft = b - 1
	n = Fn24523(m, a+416, 1000, 9072578, a+32)
	c = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	k = Fn5079(m, 9038036)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto c
	}
a:
	m.StepsLeft = b
	return
U:
	*(*int32)(unsafe.Add(c, uint32(a))) = l1
	m.StepsLeft = b - 1
	aF = Fn24523(m, a+416, 1000, 9057963, a)
	c = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto V
Q:
	*(*int32)(unsafe.Add(c, uint32(l0)+40)) = l1
	goto R
S:
	g = l3
	goto T
}
func Fn6155(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, s, t, ax, ay, az, aA, R, S, aB, T, aC, aD, U, V int32
	var aE, w, l, W, aF, aG, aH, aI, aJ, X, aK, aL, aM, aN, Y, aO int32
	var j, Z, aP, o, aa, aQ, ab, aR, aS, aT, ac, aU, k, ad, aV, p int32
	var ae, aW, af, aX, aY, aZ, a0, a1, ag, a2, ah, a3, x, C, D, d int32
	var E, h, F, n, G, e, H, I, J, i, ai, a4, q, aj, a5, ak int32
	var a6, a7, a8, K, a9, al, ba, bb, bc, am, bd, be, an, ao, ap, L int32
	var bf, aq, bg, bh, y, bi, ar, z, f, u, bj, N, O, P, v, bk int32
	var bl, bm, bn, Q, A, as, bo, at, r, au, bp, av, bq, br, bs, bt int32
	var bu, B, bv, g, bw, bx int32
	_, _, _ = aC, aM, bj
	aw = m.G0
	c = aw - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ax != 60 {
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ay != 33 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if az != 91 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	R = 3
	S = t + R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = aB + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if T != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aC = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	w = U
	l = V
	W = aE
n:
	if W&255 != 67 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if aF != 68 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aG != 65 {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if aH != 84 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aI != 65 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aJ != 91 {
		goto c
	}
	X = 6
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l + X
	aK = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aK + X
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if aL == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Y = Fn6076(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y == 2097152 {
		goto q
	}
	j = Y
r:
	if j <= 255 {
		goto s
	}
	if base.B2i32(uint32(j) < 55296)|base.B2i32(uint32(j-57344) < 8190)|base.B2i32(uint32(j-65536) < 1048576) != 0 {
		goto d
	}
t:
	Z = 0
	m.StepsLeft = b - 1
	Fn6070(m, l0, 63, Z)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = Z
b:
	bw = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
m:
	w = s
	l = S
	W = T
	goto n
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	aM = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aQ == 10 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aS + 1
v:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aa + aT
	m.StepsLeft = b - 1
	ac = Fn6076(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ac == 2097152 {
		goto w
	}
	k = ac
x:
	if k <= 255 {
		goto y
	}
	if base.B2i32(uint32(k) < 55296)|base.B2i32(uint32(k-57344) < 8190)|base.B2i32(uint32(k-65536) < 1048576) != 0 {
		goto e
	}
z:
	ad = 0
	m.StepsLeft = b - 1
	Fn6070(m, l0, 63, ad)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = ad
	goto b
q:
	j = 65533
	goto r
s:
	if 31 < j {
		goto d
	}
	if base.B2i32(int32(1)<<(uint(j)%32)&9728 == 0)|base.B2i32(13 < uint32(j)) != 0 {
		goto t
	}
	goto d
u:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ab
	aR = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aR + ab
	goto v
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aW == 10 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aY + 1
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ae + aZ
	m.StepsLeft = b - 1
	a0 = Fn6076(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ag = 100
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	ah = m.T0[a2].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ah != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = 0
	goto b
w:
	k = 65533
	goto x
y:
	if 31 < k {
		goto e
	}
	if base.B2i32(int32(1)<<(uint(k)%32)&9728 == 0)|base.B2i32(13 < uint32(k)) != 0 {
		goto z
	}
	goto e
A:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = af
	aX = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aX + af
	goto B
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn6067(m, l0, 1, 63, 3, d, B, B, B, 9043554, c+16)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = d
	goto b
C:
	if aA&8 != 0 {
		goto D
	}
	x = 10000000
E:
	D = k
	E = ah
	F = 0
	G = ag
	H = j
	J = a0
	C = D
	d = E
	h = F
	n = G
	e = H
	I = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 2097152 {
		goto G
	}
	i = I
H:
	if i <= 255 {
		goto I
	}
	if base.B2i32(uint32(i) < 55296)|base.B2i32(uint32(i-57344) < 8190) != 0 {
		goto g
	}
	if 1048576 <= uint32(i-65536) {
		goto f
	}
g:
	if h+5 < n {
		goto J
	}
	if 0 < n {
		goto K
	}
	L = 1
L:
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	aq = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if aq != 0 {
		ar = L
		z = aq
		goto i
	}
	m.StepsLeft = b - 1
	Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = d
	goto b
D:
	x = 1000000000
	goto E
M:
	ai = 93
	if base.B2i32(e != ai)|base.B2i32(C != ai)|base.B2i32(i != 62) != 0 {
		goto g
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(a4)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a5 == 10 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = a7 + 1
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aj + a8
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		g = d
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a9 != 0 {
		g = d
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)+100))
	if al == 0 {
		goto j
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if ba&64 != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, bb, d, h)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = d
	goto b
G:
	i = 65533
	goto H
I:
	if 31 < i {
		goto M
	}
	if 13 < uint32(i) {
		goto f
	}
	if int32(1)<<(uint(i)%32)&9728 != 0 {
		goto g
	}
	goto f
N:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = ak
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = a6 + ak
	goto O
j:
	am = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if am == 0 {
		g = d
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, bd, d, h)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = d
	goto b
i:
	if uint32(e) <= 127 {
		goto P
	}
	f = h + z
	u = 0
	if base.B2i32(f == u)|base.B2i32(e < u) != 0 {
		Q = u
		goto k
	}
	if 128 <= uint32(e) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	Q = 1
k:
	A = Q
h:
	as = A + h
R:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bo
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bp == 10 {
		goto S
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = br + 1
T:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = at + au
	m.StepsLeft = b - 1
	bs = Fn6076(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	D = i
	E = z
	F = as
	G = ar
	H = C
	J = bs
	C = D
	d = E
	h = F
	n = G
	e = H
	I = J
	goto F
J:
	ar = n
	z = d
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = 9055473
	y = 0
	m.StepsLeft = b - 1
	Fn6067(m, l0, 1, 63, 3, y, y, y, y, 8527715, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = d
	goto b
K:
	if uint32(x) <= uint32(n) {
		goto U
	}
	an = 1
	ao = int32(uint32(n+an) >> (uint(an) % 32))
	if x-ao < n {
		goto V
	}
	ap = ao + n
W:
	L = ap
	goto L
V:
	ap = x
	goto W
P:
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(e)
	as = h + 1
	goto R
Q:
	bj = base.B2i32(uint32(e) < 2048)
	if uint32(e) < 2048 {
		goto X
	}
	if uint32(e) < 65536 {
		goto Y
	}
	if 1114111 < uint32(e) {
		Q = 0
		goto k
	}
	N = 240
	O = 18
	P = 1
	v = 12
l:
	bk = N | int32(uint32(e)>>(uint(O)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bk)
	bl = int32(uint32(e)>>(uint(v)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bl)
	if uint32(e) < 2048 {
		goto Z
	}
	bm = int32(uint32(e)>>(uint(v-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bm)
	if P == 0 {
		goto aa
	}
	bn = int32(uint32(e)>>(uint(v-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bn)
	A = f + 4 - f
	goto h
X:
	N = 192
	O = 6
	P = u
	v = 0
	goto l
Y:
	N = 224
	O = 12
	P = u
	v = 6
	goto l
Z:
	A = f + 2 - f
	goto h
aa:
	A = f + 3 - f
	goto h
S:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = av
	bq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bq + av
	goto T
}
func Fn6588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ap, g, aq, ar, I, as, at, au, av, aw, ax, ay, J, az, K int32
	var aA, L, aB, aC, aD, N, aE, f, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, O, aO, aP, aQ, P, aR, aS, Q, aT, R, aU, aV, S, aW, aX int32
	var aY, T, aZ, a0, v, n, a1, d, e, a2, j, a3, U, a4, a5, w int32
	var a6, V, h, a7, x, a8, k, a9, y, ba, l, W, i, bb, X, o int32
	var bc, bd, be, bf, bg, bh, Y, bi, q, bj, bk, bl, bm, bn, bo, Z int32
	var bp, r, bq, br, bs, bt, bu, bv, aa, bw, s, bx, by, bz, bA, bB int32
	var bC, bD, bE, z, t, u, ab, ac, ad, ae, A, B, C, bF, bG, bH int32
	var bI, af, ag, ah, ai, bJ, bK, aj, bL, ak, al, am, D, E, F, bM int32
	var bN, bO, bP, bQ, G, H, an, bR, p int32
	var ao int64
	_, _, _, _, _, _, _ = aF, a0, be, bl, bs, bz, bH
	c = 0
	ap = m.G0
	g = ap - 16
	m.G0 = g
	if l2|(l0|l1) == c {
		goto p
	}
	if l1 != 0 {
		goto q
	}
r:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn6581(m, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto e
	}
s:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8676490)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 102, J, J)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = c
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
p:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8676490)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 524550, I, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		p = c
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	if l0 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	L = Fn6566(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L != 0 {
		f = L
		goto f
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8676490)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 524301, N, N)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = c
	goto c
q:
	m.StepsLeft = b - 1
	at = Fn6580(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto s
	}
	goto r
f:
	m.StepsLeft = b - 1
	aF = Fn11719(m, 64)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn11774(m, 57626148, 3122)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[54]))
	if aJ == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, _consts[55]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 1 {
		goto u
	}
g:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8676490)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 786704, O, O)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	an = c
v:
	m.StepsLeft = b - 1
	Fn6565(m, f)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	p = an
	goto c
t:
	m.StepsLeft = b - 1
	K = Fn6579(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto f
	}
	p = c
	goto c
u:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP == 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8676490)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 102, T, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = c
h:
	an = H
	goto v
b:
	a0 = 57157176
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[56])) = v + 1
	if v == 0 {
		H = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	n = 0
	a1 = m.G0
	d = a1 - 32
	m.G0 = d
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	m.StepsLeft = b - 1
	e = Fn6558(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e == 0 {
		G = c
		goto i
	}
	m.StepsLeft = b - 1
	j = Fn11759(m, 8, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	U = 0
	if j == U {
		D = n
		E = c
		F = U
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a4 == 0 {
		h = c
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a5 == 0 {
		h = c
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn11759(m, 8, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	V = 0
	if w == V {
		D = n
		E = c
		F = V
		goto j
	}
	h = w
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 == 0 {
		k = n
		goto l
	}
	m.StepsLeft = b - 1
	x = Fn11759(m, 8, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	if x != 0 {
		k = x
		goto l
	}
	al = n
	am = c
y:
	D = al
	E = am
	F = h
j:
	m.StepsLeft = b - 1
	Fn11763(m, F, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, D, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, E, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, j, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6565(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = c
i:
	m.G0 = d + 32
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	H = G
	goto h
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aQ == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn6262(m, g+12, 10806416, 1344, 4, 3125, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if P != 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	if Q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	m.StepsLeft = b - 1
	R = Fn6255(m, Q, g+4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = aV
A:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if aW == 0 {
		goto b
	}
	goto x
z:
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	S = aS*24 + 57121488
	goto A
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a9 == 0 {
		l = c
		goto m
	}
	m.StepsLeft = b - 1
	y = Fn11759(m, 8, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	if y != 0 {
		l = y
		goto m
	}
	ak = 0
B:
	al = k
	am = ak
	goto y
m:
	W = *(*int32)(unsafe.Add(a, _consts[57]))
	if W == 0 {
		goto C
	}
	X = W
D:
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	o = Fn6255(m, X, h)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto E
	}
F:
	bd = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	be = Fn6253(m, bd, h)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[57]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bh == 0 {
		goto n
	}
	u = n
	ab = o
	ac = 1
	ad = base.B2i32(o == 0)
G:
	if ad == 0 {
		goto H
	}
I:
	if ac != 0 {
		goto o
	}
	ae = u<<2 - 4
	A = ae + d
	B = ae + (d + 16)
	C = u + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, _consts[57]))
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bH = Fn6254(m, bF, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if af != 0 {
		goto K
	}
L:
	ag = 4
	ah = 1
	ai = C - ah
	if uint32(ah) < uint32(ai) {
		A = A - ag
		B = B - ag
		C = ai
		goto J
	}
o:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8461050)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 524303, aj, aj)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ak = l
	goto B
C:
	m.StepsLeft = b - 1
	i = Fn6249(m, 3126, 3127)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if i != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[57])) = i
	if i == 0 {
		goto o
	}
	X = i
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 3131
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 3130
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 3128
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 3129
	goto N
n:
	if k != 0 {
		goto O
	}
P:
	if l != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	aa = 3
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	bw = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	s = Fn6255(m, bw, j)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	if s != 0 {
		goto S
	}
T:
	by = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bz = Fn6253(m, by, j)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[57]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if bC != 0 {
		z = aa
		t = s
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bD & -14
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = bE
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	goto F
d:
	u = z
	ab = t
	ac = c
	ad = base.B2i32(t == 0)
	goto G
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	bi = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	q = Fn6255(m, bi, k)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	if q != 0 {
		goto U
	}
V:
	bk = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bl = Fn6253(m, bk, k)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[57]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bo != 0 {
		z = Y
		t = q
		goto d
	}
	goto P
U:
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	bp = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	r = Fn6255(m, bp, l)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if r != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bs = Fn6253(m, br, l)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[57]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	if bv != 0 {
		z = Z
		t = r
		goto d
	}
	goto R
W:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	goto T
H:
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(af))) = C - 2
	goto L
}
func Fn6603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, j, Z, aa, bc, bd, ab, ac, be, ad, bf, ae, af, ag, bg, ah int32
	var k, E, F, ai, aj, ak, al, v, G, bh, am, n, w, p, x, an int32
	var ao, e, bi, ap, aq, h, ar, as, at, bj, au, d, f, H, av, I int32
	var bk, aw, ax, bl, bm, J, K, ay, L, q, i, az, N, r, o, O int32
	var aA, bn, aB, P, aC, aD, aE, aF, y, aG, z, bo, bp, bq, aH, br int32
	var Q, aI, aJ, aK, R, aL, aM, bs, aN, aO, aP, aQ, S, s, A, g int32
	var T, l, B, U, aR, aS, aT, aU, V, aV, aW, bt, aX, aY, aZ, a0 int32
	var a1, a2, a3, C, a4, D, a5, bu, a6, a7, bv, a8, a9, W, ba, bw int32
	var t, bx, by, bz, bA, X, u, Y, c int32
	bb = m.G0
	j = bb - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aa == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bc = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto o
	}
	c = bc
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ab == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto q
	}
	if ab == 5 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = bf
s:
	if ae != -4 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	k = af + 4
	E = ag
g:
	F = -2
	switch E + 1 {
	case 0:
		c = F
		goto a
	default:
	case 2:
		goto t
	case 3, 11:
		goto u
	case 4:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if bx != 2048 {
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if by&16 == 0 {
		goto h
	}
	if l1 == 0 {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l1
	c = F
	goto a
o:
	m.StepsLeft = b
	return 0
r:
	ah = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	k = l0
	E = ah
	goto g
f:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = l0
	E = bg
	goto g
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ac == 1 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be != 0 {
		ae = ac
		goto s
	}
	c = -1
	goto a
q:
	c = -1
	goto a
c:
	Y = 0
	if base.B2i32(l1 == Y)|base.B2i32(u == Y) == Y {
		goto y
	}
z:
	c = u
	goto a
u:
	if l1 != 0 {
		goto A
	}
	q = 0
B:
	i = 0
	az = 1
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	r = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if r == i {
		g = i
		T = i
		l = i
		B = az
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	if o == 0 {
		g = i
		T = i
		l = i
		B = az
		goto i
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aA = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	if bn&aA == 0 {
		goto C
	}
	aB = 255
	if 4294967168 < uint32(O) {
		s = aA
		A = aB
		goto d
	}
	P = 0
	if O != -128 {
		s = P
		A = aB
		goto d
	}
	if 2 <= uint32(o) {
		goto D
	}
	S = P
E:
	s = S
	A = 0 - S
d:
	g = o
	T = s
	l = A
	B = o + s
i:
	if q == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(l)
	if g == 0 {
		goto k
	}
	aR = 1
	aS = l & aR
	aT = g + r
	aU = T + U + g
	if g&aR != 0 {
		goto F
	}
	aY = aS
	aZ = aT
	a0 = aU
	a1 = g
G:
	if g == 1 {
		goto k
	}
	a2 = 2
	a3 = aY
	C = a0 - a2
	a4 = a1
	D = aZ - a2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(D+a5))))
	a6 = 255
	a7 = a3 + (bu^l)&a6
	*(*uint8)(unsafe.Add(a, uint32(C+a5))) = uint8(a7)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a8 = 8
	a9 = (bv^l)&a6 + int32(uint32(a7)>>(uint(a8)%32))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a9)
	W = 2
	ba = a4 - W
	if ba != 0 {
		a3 = int32(uint32(a9) >> (uint(a8) % 32))
		C = C - W
		a4 = ba
		D = D - W
		goto H
	}
k:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bw + B
j:
	c = B
	goto a
v:
	if l1 != 0 {
		goto I
	}
	n = 0
J:
	w = 0
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p == w {
		L = w
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x <= 0 {
		d = x
		f = w
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an&8 == 0 {
		goto K
	}
	d = x
	f = an & 7
b:
	H = d + 1
	if n == 0 {
		ay = H
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(f)
	I = av + 1
	if d <= 0 {
		J = I
		K = H
		goto m
	}
	if d != 0 {
		goto M
	}
N:
	aw = d + I
	ax = aw - 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bm = bl & (int32(255) << (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bm)
	J = aw
	K = H
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	ay = K
L:
	L = ay
l:
	c = L
	goto a
t:
	v = -1
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == v {
		c = v
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bh == -4 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if G != 0 {
		goto O
	}
	if am == 0 {
		c = v
		goto a
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(G)
	X = j + 11
	u = 1
	goto c
x:
	ai = -1
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ak == 0 {
		c = ai
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if al != 0 {
		X = ak
		u = al
		goto c
	}
	c = ai
	goto a
w:
	c = 0
	goto a
O:
	if am <= 0 {
		goto n
	}
	c = v
	goto a
I:
	n = j + 12
	goto J
P:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bj)
	au = 1
	J = at + au
	K = au
	goto m
K:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e = x
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+(ao-1)))))
	if bi != 0 {
		goto R
	}
	ap = 1
	if ap < e {
		e = e - ap
		goto Q
	}
	if n != 0 {
		goto P
	}
	L = 1
	goto l
R:
	aq = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e+ao-aq))))
	if h&aq != 0 {
		d = e
		f = w
		goto b
	}
	ar = 2
	if h&ar != 0 {
		goto S
	}
	if h&4 != 0 {
		d = e
		f = ar
		goto b
	}
	if h&8 != 0 {
		goto T
	}
	if h&16 != 0 {
		goto U
	}
	if h&32 != 0 {
		goto V
	}
	if h&64 != 0 {
		goto W
	}
	if h != 0 {
		goto X
	}
	as = 0
Y:
	d = e
	f = as
	goto b
S:
	d = e
	f = 1
	goto b
T:
	d = e
	f = 3
	goto b
U:
	d = e
	f = 4
	goto b
V:
	d = e
	f = 5
	goto b
W:
	d = e
	f = 6
	goto b
X:
	as = 7
	goto Y
M:
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	base.MemoryCopy(m, I, bk, d)
	goto N
A:
	q = j + 12
	goto B
C:
	s = base.B2i32(O < 0)
	A = i
	goto d
D:
	aC = o - 1
	aD = 3
	aE = aC & aD
	aF = 0
	if uint32(aD) <= uint32(o-2) {
		goto Z
	}
	aJ = aF
	aK = 1
aa:
	R = aK + r
	aL = aJ
	aM = aE
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aN = aL | bs
	aO = 1
	aP = aM - aO
	if aP != 0 {
		R = R + aO
		aL = aN
		aM = aP
		goto ab
	}
	aQ = aN
ac:
	S = base.B2i32(aQ != 0)
	goto E
Z:
	y = P
	aG = aF
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	aH = 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z+aH))))
	Q = aG | bo | bp | bq | br
	aI = y + aH
	if aC&-4 != aI {
		y = aI
		aG = Q
		goto ad
	}
	if aE == 0 {
		aQ = Q
		goto ac
	}
	aJ = Q
	aK = y + 5
	goto aa
F:
	V = 1
	aV = aU - V
	aW = aT - V
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aS + (bt ^ l&255)
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(aX)
	aY = int32(uint32(aX) >> 8)
	aZ = aW
	a0 = aV
	a1 = g - V
	goto G
h:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	X = bA
	u = bz
	goto c
y:
	base.MemoryCopy(m, l1, X, u)
	goto z
}
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, D, E, F, G, H, I, J, K, L, N, O, h, P, Q int32
	var R, S, T, i, U, V, W, X, Y, Z, j, aa, ab, k, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, n, ak, al, am, o, an, ao, ap, aq int32
	var p, q, ar, as, at, au, f, av, aw, r, ax, ay, az, aA, aB, s int32
	var aC, aD, aE, aF, t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, u int32
	var aQ, aR, aS, aT, v, aU, w, aV, aW, aX, aY, aZ, a0, x, a1, a2 int32
	var a3, a4, y, a5, a6, a7, g, a8, a9, ba, z, bb, bc, bd, A, be int32
	var bf, bg, bh, bi, bj, B, bk, bl, bm, bn, bo, C, bp, d, bq int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	e = 1
	switch l1 - 4097 {
	case 0:
		goto n
	case 1, 6:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4, 7:
		goto r
	case 5:
		goto s
	case 8, 10:
		goto t
	case 9:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	default:
	}
	switch l1 - 1 {
	case 0:
		goto y
	case 1:
		goto j
	case 2, 3, 8, 9:
		goto z
	case 4, 6, 10:
		d = e
		goto e
	default:
	case 12:
		goto h
	}
b:
	d = -2
e:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 1
h:
	bq = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l3))) = bq
	goto c
d:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l2
	m.StepsLeft = a
	return 1
j:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 148, C, C)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
z:
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	bm = *(*int32)(unsafe.Add(b, uint32(bl)))
	if bm != 912 {
		d = e
		goto e
	}
	goto j
x:
	bh = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if bh != 1 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = l2
	goto c
v:
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if a8 != 4 {
		goto B
	}
	if l3 == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(l3))) = bf
	bg = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a
	return bg
u:
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if a2 != 4 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn11763(m, a6, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	g = 0
	if base.B2i32(l3 == g)|base.B2i32(l2 <= g) == g {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(c)+44)) = 0
	goto c
r:
	aR = *(*int32)(unsafe.Add(b, uint32(c)+20))
	switch aR - 4 {
	case 0, 2:
		goto F
	default:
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
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 156, v, v)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
y:
	aH = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	aI = Fn8315(m, l3, aH)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if aK != -1 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l3
	goto c
t:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if aD != 4 {
		goto H
	}
	if l1 == 4107 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l3
	goto c
w:
	if uint32(l2-6) <= 4294967291 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	goto c
q:
	if l3 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ao <= 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l3)))
	aq = *(*int32)(unsafe.Add(b, uint32(ap)))
	p = aq & 1
K:
	if p == 0 {
		goto k
	}
	q = 0
	ar = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ar != 1 {
		f = q
		goto l
	}
	as = *(*int32)(unsafe.Add(b, uint32(l3)))
	at = *(*int32)(unsafe.Add(b, uint32(as)))
	if at != 1 {
		f = q
		goto l
	}
	au = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	f = base.B2i32(au == 0)
l:
	if f == 0 {
		goto L
	}
k:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 101, r, r)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
p:
	if l2 <= 511 {
		goto M
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	goto c
o:
	R = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if R != 6 {
		goto N
	}
	if l1 == 4103 {
		goto O
	}
	if l2 < -3 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if W == -1 {
		goto f
	}
	if l2 != -2 {
		goto m
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	if X != 32 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 146, j, j)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(l3))) = Q
	goto c
n:
	if 5 < uint32(l2-1) {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	E = Fn8315(m, D, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	if l2 == 6 {
		goto P
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J == 912 {
		goto g
	}
	if l2 != 4 {
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if K&6 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if L != 0 {
		goto i
	}
Q:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 57193876
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l2
	goto c
g:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 144, h, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
P:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G&48 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if H == 0 {
		goto Q
	}
	goto i
N:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 146, i, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
O:
	V = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(l3))) = V
	goto c
m:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	k = Fn8598(m, ab)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k <= 0 {
		goto R
	}
	if l2 == -1 {
		goto S
	}
	if l2 < 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ah <= l2 {
		goto f
	}
T:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 164, n, n)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
R:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 143, l, l)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
S:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if k < ag {
		goto T
	}
	goto f
M:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 120, o, o)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
L:
	ay = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6515(m, ay)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l3
	goto c
J:
	p = 0
	goto K
I:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 165, s, s)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 141, t, t)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
G:
	aL = *(*int32)(unsafe.Add(b, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(b, uint32(aL)))
	aN = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aM == aN {
		d = e
		goto e
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 145, u, u)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
F:
	if l1 == 4104 {
		goto U
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if aV != -1 {
		goto V
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l3
	goto c
U:
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = w
	goto c
V:
	aW = *(*int32)(unsafe.Add(b, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(b, uint32(aW)))
	aY = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aX == aY {
		d = e
		goto e
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 152, x, x)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto d
D:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 141, y, y)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = l3
	goto c
B:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 141, z, z)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 786690, A, A)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
A:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8618221)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 141, B, B)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	t := m.StepsLeft
	a := m.M
	var U, I, h, u, v, V, J, W, K, X, L, Y, N, O, g, p int32
	var q, r, s, H, Z, w, x, aa, y, c, ab, z, ac, A, ad, i int32
	var ae, af, ag, ah, ai, j, aj, ak, al, am, an, k, ao, ap, aq, ar int32
	var as, l, at, B, C, au, D, d, av, E, aw, F, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, P, aI, aJ, aK, aL, aM, G, aN, e int32
	var aO, n, aP, f, aQ, b, aR, Q, o, aS, aT, aU, aV, aW, R, aX int32
	var aY, aZ, a0, a1, S, a2, a3, a4, a5, a6, T int32
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 16711935
	u = 8
	v = 24
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	N = 1
	O = Y >> (uint(N) % 32)
	g = l2
	p = X ^ (base.I32_rotr(L&h, u) | base.I32_rotr(L, v)&h)
	q = U ^ (base.I32_rotr(I&h, u) | base.I32_rotr(I, v)&h)
	r = V ^ (base.I32_rotr(J&h, u) | base.I32_rotr(J, v)&h)
	s = W ^ (base.I32_rotr(K&h, u) | base.I32_rotr(K, v)&h)
	H = O - N
	for {
		t--
		if t < 0 {
			t = base.StepsOut(m, t)
		}
		Z = *(*int32)(unsafe.Add(a, uint32(g+28)))
		w = 255
		x = 2
		aa = *(*int32)(unsafe.Add(a, uint32(p&w<<(uint(x)%32))+uint32(_consts[58])))
		y = 6
		c = 1020
		ab = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(y)%32))&c)+uint32(_consts[59])))
		z = 14
		ac = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(z)%32))&c)+uint32(_consts[60])))
		A = 22
		ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(A)%32))&c)+uint32(_consts[61])))
		i = Z ^ (aa ^ (ab ^ (ac ^ ad)))
		ae = *(*int32)(unsafe.Add(a, uint32(g+24)))
		af = *(*int32)(unsafe.Add(a, uint32(q&w<<(uint(x)%32))+uint32(_consts[58])))
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(y)%32))&c)+uint32(_consts[59])))
		ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(z)%32))&c)+uint32(_consts[60])))
		ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(A)%32))&c)+uint32(_consts[61])))
		j = ae ^ (af ^ (ag ^ (ah ^ ai)))
		aj = *(*int32)(unsafe.Add(a, uint32(g+20)))
		ak = *(*int32)(unsafe.Add(a, uint32(r&w<<(uint(x)%32))+uint32(_consts[58])))
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(y)%32))&c)+uint32(_consts[59])))
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(z)%32))&c)+uint32(_consts[60])))
		an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(A)%32))&c)+uint32(_consts[61])))
		k = aj ^ (ak ^ (al ^ (am ^ an)))
		ao = *(*int32)(unsafe.Add(a, uint32(g+16)))
		ap = *(*int32)(unsafe.Add(a, uint32(s&w<<(uint(x)%32))+uint32(_consts[58])))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(y)%32))&c)+uint32(_consts[59])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(z)%32))&c)+uint32(_consts[60])))
		as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(A)%32))&c)+uint32(_consts[61])))
		l = ao ^ (ap ^ (aq ^ (ar ^ as)))
		if H != 0 {
			at = *(*int32)(unsafe.Add(a, uint32(g+44)))
			B = 255
			C = 2
			au = *(*int32)(unsafe.Add(a, uint32(l&B<<(uint(C)%32))+uint32(_consts[58])))
			D = 6
			d = 1020
			av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(D)%32))&d)+uint32(_consts[59])))
			E = 14
			aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(E)%32))&d)+uint32(_consts[60])))
			F = 22
			ax = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(F)%32))&d)+uint32(_consts[61])))
			ay = *(*int32)(unsafe.Add(a, uint32(g+40)))
			az = *(*int32)(unsafe.Add(a, uint32(i&B<<(uint(C)%32))+uint32(_consts[58])))
			aA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(D)%32))&d)+uint32(_consts[59])))
			aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(E)%32))&d)+uint32(_consts[60])))
			aC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(F)%32))&d)+uint32(_consts[61])))
			aD = *(*int32)(unsafe.Add(a, uint32(g+36)))
			aE = *(*int32)(unsafe.Add(a, uint32(j&B<<(uint(C)%32))+uint32(_consts[58])))
			aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(D)%32))&d)+uint32(_consts[59])))
			aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(E)%32))&d)+uint32(_consts[60])))
			aH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(F)%32))&d)+uint32(_consts[61])))
			P = g + 32
			aI = *(*int32)(unsafe.Add(a, uint32(P)))
			aJ = *(*int32)(unsafe.Add(a, uint32(k&B<<(uint(C)%32))+uint32(_consts[58])))
			aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(D)%32))&d)+uint32(_consts[59])))
			aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(E)%32))&d)+uint32(_consts[60])))
			aM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(F)%32))&d)+uint32(_consts[61])))
			g = P
			p = aI ^ (aJ ^ (aK ^ (aL ^ aM)))
			q = at ^ (au ^ (av ^ (aw ^ ax)))
			r = ay ^ (az ^ (aA ^ (aB ^ aC)))
			s = aD ^ (aE ^ (aF ^ (aG ^ aH)))
			H = H - 1
			continue
		}
		break
		break
	}
	G = l2 + O<<5
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	e = 255
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k&e)+uint32(_consts[62]))))
	n = 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(n)%32))&e)+uint32(_consts[62]))))
	f = 24
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(f)%32)))+uint32(_consts[62]))))
	b = 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(b)%32))&e)+uint32(_consts[62]))))
	Q = aN ^ (aO | (aP<<(uint(n)%32) | aQ<<(uint(f)%32) | aR<<(uint(b)%32)))
	o = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(Q&o, b) | base.I32_rotr(Q, f)&o
	aS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j&e)+uint32(_consts[62]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(n)%32))&e)+uint32(_consts[62]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(f)%32)))+uint32(_consts[62]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(b)%32))&e)+uint32(_consts[62]))))
	R = aS ^ (aT | (aU<<(uint(n)%32) | aV<<(uint(f)%32) | aW<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(R&o, b) | base.I32_rotr(R, f)&o
	aX = *(*int32)(unsafe.Add(a, uint32(G+b)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i&e)+uint32(_consts[62]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(n)%32))&e)+uint32(_consts[62]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(f)%32)))+uint32(_consts[62]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(b)%32))&e)+uint32(_consts[62]))))
	S = aX ^ (aY | (aZ<<(uint(n)%32) | a0<<(uint(f)%32) | a1<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.I32_rotr(S&o, b) | base.I32_rotr(S, f)&o
	a2 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l&e)+uint32(_consts[62]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(n)%32))&e)+uint32(_consts[62]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(f)%32)))+uint32(_consts[62]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(b)%32))&e)+uint32(_consts[62]))))
	T = a2 ^ (a3 | (a4<<(uint(n)%32) | a5<<(uint(f)%32) | a6<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_rotr(T&o, b) | base.I32_rotr(T, f)&o
	m.StepsLeft = t
	return
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, ab, aX, aY, ac int64
	var t, u, aZ, a0, a1, a2, ad, e, ae, af, f, l, a3, a4, ag, n int32
	var ah, a5, a6, o, p, c, g, ai, G, aj, ak, H, I, al, v, J int32
	var K, a7, L, am, an, a8, a9, ao, ap, ba, bb, N, w, aq, ar, bc int32
	var bd, q, x, y, as, at, z, au, be, r, av, O, A, bf, B, bg int32
	var aw, bh, bi, bj, bk, ax, bl, bm, h, ay, az, bn, bo, P, Q, R int32
	var C, S, T, i, j, aA, aB, bp, D, aC, U, bq, br, aD, bs, bt int32
	var bu, bv, aE, bw, bx, V, aF, W, X, by, bz, Y, Z, s, aG, aH int32
	var bA, aI, aJ, aK, aL, k, aM, aN, bB, aO, bC, aP, aQ, aR, bD, bE int32
	var aS, E, aT, F, aa, bF, bG, aU, d, aV int32
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ab = aW + base.I64_extend_i32_u(l3)
	if uint64(ab) <= 68719476704 {
		goto c
	}
	aV = -1
d:
	m.StepsLeft = b
	return aV
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if aZ == 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+388)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = aY
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ac
	e = 16
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = e & 15
	if af != 0 {
		goto h
	}
	o = l1
	p = l2
	c = l3
	g = e
i:
	ai = 16711935
	G = base.I32_rotr(ae, int32(24))&ai | base.I32_rotr(ae&ai, int32(8))
	if (o|p)&3 != 0 {
		goto j
	}
	ar = 0
	if base.B2i32(g == ar)|base.B2i32(uint32(c) < 16) == ar {
		goto k
	}
	q = g
l:
	if 3072 <= uint32(c) {
		goto m
	}
	Q = o
	R = p
	C = c
	S = G
n:
	T = C & 4080
	if T != 0 {
		goto o
	}
	Y = Q
	Z = R
	s = C
	aG = S
p:
	if s == 0 {
		d = q
		goto b
	}
	aH = l0 + 16
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l0, aH, t)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aI = 1
	aJ = aG + aI
	aK = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(aJ&aK, int32(8)) | base.I32_rotr(aJ, int32(24))&aK
	aL = 0
	if s != aI {
		goto q
	}
	F = aL
	aa = q
r:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F+aH))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Y+F))))
	aU = bF ^ bG
	*(*uint8)(unsafe.Add(a, uint32(Z+F))) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(l0+380+aa))) = uint8(aU)
	d = aa + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = d
	aV = 0
	goto d
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	e = a0
	goto g
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = ad
		m.StepsLeft = b
		return ad
	}
a:
	m.StepsLeft = b
	return 0
h:
	if l3 == 0 {
		d = e
		goto b
	}
	f = 0
	l = af
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16+l))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	ag = a3 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(f+(l0+e+380)))) = uint8(ag)
	n = f + 1
	if l == 15 {
		goto t
	}
	if f != l3-1 {
		f = n
		l = (l + 1) & 15
		goto s
	}
t:
	ah = e + n
	if l != 15 {
		d = ah
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	o = l1 + n
	p = l2 + n
	c = l3 - n
	g = 0
	goto i
j:
	if c == 0 {
		d = g
		goto b
	}
	aj = l0 + 380
	ak = l0 + 16
	H = o
	I = p
	al = c
	v = 0
	J = g
	K = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto v
	}
	an = K
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+ak))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = a8 ^ a9
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(J+aj))) = uint8(ao)
	ap = J + 1
	if ap == 48 {
		goto x
	}
	N = ap
y:
	w = 1
	aq = al - w
	if aq != 0 {
		H = H + w
		I = I + w
		al = aq
		v = (v + w) & 15
		J = N
		K = an
		goto u
	}
	d = N
	goto b
v:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l0, ak, t)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = K + 1
	am = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(L&am, int32(8)) | base.I32_rotr(L, int32(24))&am
	an = L
	goto w
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, aj, 48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = 0
	goto y
k:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, g)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = 0
	goto l
m:
	x = o
	y = p
	as = c
	at = G
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 0
	au = at
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, t)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = au + 1
	av = 16711935
	O = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(r&av, O) | base.I32_rotr(r, int32(24))&av
	A = z + y
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = z + x
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bf ^ bg
	aw = 4
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(B+aw)))
	*(*int32)(unsafe.Add(a, uint32(A+aw))) = bh ^ bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(B+O)))
	*(*int32)(unsafe.Add(a, uint32(A+O))) = bj ^ bk
	ax = 12
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(B+ax)))
	*(*int32)(unsafe.Add(a, uint32(A+ax))) = bl ^ bm
	h = z + 16
	if h != 3072 {
		z = h
		au = r
		goto A
	}
	ay = h + y
	az = 3072
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, ay-az, az)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	P = as - 3072
	if 3071 < uint32(P) {
		x = h + x
		y = ay
		as = P
		at = r
		goto z
	}
	Q = h + x
	R = h + y
	C = P
	S = r
	goto n
o:
	i = Q
	j = R
	aA = C
	aB = S
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, t)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	D = aB + 1
	aC = 16711935
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(D&aC, U) | base.I32_rotr(D, int32(24))&aC
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bq ^ br
	aD = 4
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(i+aD)))
	*(*int32)(unsafe.Add(a, uint32(j+aD))) = bs ^ bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(i+U)))
	*(*int32)(unsafe.Add(a, uint32(j+U))) = bu ^ bv
	aE = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(i+aE)))
	*(*int32)(unsafe.Add(a, uint32(j+aE))) = bw ^ bx
	V = 16
	aF = i + V
	W = j + V
	X = aA - V
	if 15 < uint32(X) {
		i = aF
		j = W
		aA = X
		aB = D
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, W-T, T)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Y = aF
	Z = W
	s = X
	aG = D
	goto p
q:
	k = aL
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = Z + k
	aN = l0 + k
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	aO = Y + k
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = bB ^ bC
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aP)
	aQ = k + (l0 + q)
	*(*uint8)(unsafe.Add(a, uint32(aQ+380))) = uint8(aP)
	aR = 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aN+17))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aR))))
	aS = bD ^ bE
	*(*uint8)(unsafe.Add(a, uint32(aM+aR))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(aQ+381))) = uint8(aS)
	E = k + 2
	if s&-2 != E {
		k = E
		goto C
	}
	aT = E + q
	if s&1 == 0 {
		d = aT
		goto b
	}
	F = E
	aa = aT
	goto r
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, Z, aV, aW, aa int64
	var u, v, aX, aY, aZ, a0, ab, e, ac, ad, f, l, ae, a1, a2, n int32
	var af, a3, a4, o, p, c, g, ag, H, ah, ai, I, J, aj, w, K int32
	var L, a5, N, ak, al, am, a6, a7, an, a8, a9, O, x, ao, ap, ba int32
	var bb, q, r, y, aq, ar, bc, bd, z, as, be, s, at, P, A, bf int32
	var B, bg, au, bh, bi, bj, bk, av, bl, bm, h, Q, C, R, D, S int32
	var aw, bn, bo, i, j, ax, ay, bp, E, az, T, bq, br, aA, bs, bt int32
	var bu, bv, aB, bw, bx, U, aC, aD, V, W, X, t, aE, aF, by, aG int32
	var aH, aI, aJ, k, aK, aL, aM, aN, aO, bz, bA, aP, aQ, bB, bC, F int32
	var aR, G, Y, aS, bD, bE, d, aT int32
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Z = aU + base.I64_extend_i32_u(l3)
	if uint64(Z) <= 68719476704 {
		goto c
	}
	aT = -1
d:
	m.StepsLeft = b
	return aT
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Z
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if aX == 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+388)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = aW
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aa
	e = 16
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = e & 15
	if ad != 0 {
		goto h
	}
	o = l1
	p = l2
	c = l3
	g = e
i:
	ag = 16711935
	H = base.I32_rotr(ac, int32(24))&ag | base.I32_rotr(ac&ag, int32(8))
	if (o|p)&3 != 0 {
		goto j
	}
	ap = 0
	if base.B2i32(g == ap)|base.B2i32(uint32(c) < 16) == ap {
		goto k
	}
	q = g
l:
	if 3072 <= uint32(c) {
		goto m
	}
	C = o
	R = p
	D = c
	S = H
n:
	aw = D & 4080
	if aw != 0 {
		goto o
	}
	W = C
	X = R
	t = D
	aE = S
p:
	if t == 0 {
		d = q
		goto b
	}
	aF = l0 + 16
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, aF, u)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aG = 1
	aH = aE + aG
	aI = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(aH&aI, int32(8)) | base.I32_rotr(aH, int32(24))&aI
	aJ = 0
	if t != aG {
		goto q
	}
	G = aJ
	Y = q
r:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(W+G))))
	*(*uint8)(unsafe.Add(a, uint32(l0+380+Y))) = uint8(aS)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G+aF))))
	bE = aS ^ bD
	*(*uint8)(unsafe.Add(a, uint32(X+G))) = uint8(bE)
	d = Y + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = d
	aT = 0
	goto d
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	e = aY
	goto g
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		ab = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = ab
		m.StepsLeft = b
		return ab
	}
a:
	m.StepsLeft = b
	return 0
h:
	if l3 == 0 {
		d = e
		goto b
	}
	f = 0
	l = ad
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	*(*uint8)(unsafe.Add(a, uint32(f+(l0+e+380)))) = uint8(ae)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16+l))))
	a2 = ae ^ a1
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(a2)
	n = f + 1
	if l == 15 {
		goto t
	}
	if f != l3-1 {
		f = n
		l = (l + 1) & 15
		goto s
	}
t:
	af = e + n
	if l != 15 {
		d = af
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, af)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	o = l1 + n
	p = l2 + n
	c = l3 - n
	g = 0
	goto i
j:
	if c == 0 {
		d = g
		goto b
	}
	ah = l0 + 380
	ai = l0 + 16
	I = o
	J = p
	aj = c
	w = 0
	K = g
	L = H
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto v
	}
	al = L
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(K+ah))) = uint8(am)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w+ai))))
	a7 = am ^ a6
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(a7)
	an = K + 1
	if an == 48 {
		goto x
	}
	O = an
y:
	x = 1
	ao = aj - x
	if ao != 0 {
		I = I + x
		J = J + x
		aj = ao
		w = (w + x) & 15
		K = O
		L = al
		goto u
	}
	d = O
	goto b
v:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, ai, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = L + 1
	ak = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(N&ak, int32(8)) | base.I32_rotr(N, int32(24))&ak
	al = N
	goto w
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, ah, 48)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	O = 0
	goto y
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	q = 0
	goto l
m:
	r = o
	y = p
	aq = c
	ar = H
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, r, 3072)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = 0
	as = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, u)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = as + 1
	at = 16711935
	P = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(s&at, P) | base.I32_rotr(s, int32(24))&at
	A = z + y
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = z + r
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bf ^ bg
	au = 4
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(B+au)))
	*(*int32)(unsafe.Add(a, uint32(A+au))) = bh ^ bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(B+P)))
	*(*int32)(unsafe.Add(a, uint32(A+P))) = bj ^ bk
	av = 12
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(B+av)))
	*(*int32)(unsafe.Add(a, uint32(A+av))) = bl ^ bm
	h = z + 16
	if h != 3072 {
		z = h
		as = s
		goto A
	}
	Q = aq - 3072
	if 3071 < uint32(Q) {
		r = h + r
		y = h + y
		aq = Q
		ar = s
		goto z
	}
	C = h + r
	R = h + y
	D = Q
	S = s
	goto n
o:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, C, aw)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	i = C
	j = R
	ax = D
	ay = S
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, u)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	E = ay + 1
	az = 16711935
	T = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(E&az, T) | base.I32_rotr(E, int32(24))&az
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bq ^ br
	aA = 4
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(i+aA)))
	*(*int32)(unsafe.Add(a, uint32(j+aA))) = bs ^ bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(i+T)))
	*(*int32)(unsafe.Add(a, uint32(j+T))) = bu ^ bv
	aB = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(i+aB)))
	*(*int32)(unsafe.Add(a, uint32(j+aB))) = bw ^ bx
	U = 16
	aC = i + U
	aD = j + U
	V = ax - U
	if 15 < uint32(V) {
		i = aC
		j = aD
		ax = V
		ay = E
		goto B
	}
	W = aC
	X = aD
	t = V
	aE = E
	goto p
q:
	k = aJ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = k + (l0 + q)
	aL = W + k
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aK+380))) = uint8(aM)
	aN = X + k
	aO = l0 + k
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	bA = aM ^ bz
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bA)
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aP))))
	*(*uint8)(unsafe.Add(a, uint32(aK+381))) = uint8(aQ)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+17))))
	bC = aQ ^ bB
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(bC)
	F = k + 2
	if t&-2 != F {
		k = F
		goto C
	}
	aR = F + q
	if t&1 == 0 {
		d = aR
		goto b
	}
	G = F
	Y = aR
	goto r
}
func Fn11784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, aG, c, aH, aI, aJ, aK, aL, aM, L, aN, aO, aP, aQ, aR, N int32
	var aS, y, O, P, Q, R, aT, aU, aV, S, z, aW, T, aX, U, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, V, bc, bd int32
	var A, be, bf, bg, bh, bi, bj, W, bk, bl, bm, bn, bo, X, bp, k int32
	var bq, br, B, bs, Y, Z, bt, bu, bv, aa, bw, r, bx, s, by, bz int32
	var bA, ab, bB, ac, bC, bD, bE, bF, bG, bH, bI, ad, bJ, bK, bL, bM int32
	var bN, ae, bO, f, bP, af, bQ, ag, bR, ah, ai, bS, bT, bU, bV, g int32
	var C, d, bW, t, bX, bY, l, bZ, b0, aj, b1, ak, b2, D, b3, b4 int32
	var b5, al, b6, am, an, u, b7, ao, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ap, ck, p, aq, E, cl, cm, ar, v, w, as, F int32
	var cn, G, at, H, I, co, au, cp, av, q, aw, x, cq, ax, e, cr int32
	var cs, ct, ay, cu, az, cv, aA, cw, aB, cx, cy, cz, cA, cB, aC, cC int32
	var aD, cD, J, h, cE, K, cF, cG, cH, aE, cI, cJ, cK, cL, cM, cN int32
	var aF, i, j, cO, cP, cQ, n int32
	var cR, cS, cT, cU int64
	_, _, _ = ba, bl, bq
	o = 0
	aG = m.G0
	c = aG - 256
	m.G0 = c
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(b, uint32(aH)+16))
	m.StepsLeft = a - 1
	aJ = Fn6585(m, aI)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 21 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(b, uint32(aO)+20))
	if aP == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(b, uint32(y)+4))
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	Q = *(*int32)(unsafe.Add(b, uint32(O)+8))
	R = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if R == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	aT = Fn6642(m, R)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	S = aV
	z = aT
o:
	aW = *(*int32)(unsafe.Add(b, uint32(S)))
	T = c + 156
	if T != 0 {
		goto p
	}
q:
	U = c + 152
	aY = *(*int32)(unsafe.Add(b, uint32(c)+156))
	if U != 0 {
		goto r
	}
s:
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+152))
	m.StepsLeft = a - 1
	a1 = Fn6585(m, a0)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 162 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+152))
	m.StepsLeft = a - 1
	a8 = Fn6584(m, c+160, 80, a7, 0)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		n = o
		goto d
	}
u:
	m.StepsLeft = a - 1
	ba = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bc = *(*int32)(unsafe.Add(b, uint32(V)+24))
	bd = *(*int32)(unsafe.Add(b, uint32(V)+28))
	m.StepsLeft = a - 1
	A = Fn8469(m, bc, c+160, bd)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A != 0 {
		k = A
		goto i
	}
	bf = *(*int32)(unsafe.Add(b, uint32(c)+152))
	m.StepsLeft = a - 1
	bg = Fn6585(m, bf)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bi = Fn6577(m, bg)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn8039(m, bi)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if W != 0 {
		k = W
		goto i
	}
	m.StepsLeft = a - 1
	bl = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8806325)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 118, X, X)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	n = o
d:
	m.G0 = c + 256
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8806325)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 121, L, L)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = o
	goto d
m:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8806325)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 101, N, N)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = o
	goto d
n:
	S = y
	z = 1
	goto o
p:
	aX = *(*int32)(unsafe.Add(b, uint32(aW)))
	*(*int32)(unsafe.Add(b, uint32(T))) = aX
	goto q
r:
	aZ = *(*int32)(unsafe.Add(b, uint32(aY)))
	*(*int32)(unsafe.Add(b, uint32(U))) = aZ
	goto s
t:
	m.StepsLeft = a - 1
	a3 = Fn6575(m, l5)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a5 = Fn6584(m, c+160, 80, a3, 0)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 <= a5 {
		goto u
	}
	n = o
	goto d
i:
	m.StepsLeft = a - 1
	bq = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn8598(m, k)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(k)))
	if B <= 0 {
		goto j
	}
	if l5 != 0 {
		goto v
	}
	if base.B2i32(Y != 809)&base.B2i32(2 <= uint32(Y-982)) != 0 {
		goto k
	}
	v = 8956975
	w = 0
	m.StepsLeft = a - 1
	Fn24381(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	as = Fn24548(m, v, 61)
	b = m.M
	a = m.StepsLeft
	if v == as {
		goto w
	}
	F = as - v
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[63]))))
	if cn != 0 {
		q = w
		goto e
	}
	G = *(*int32)(unsafe.Add(b, _consts[9]))
	if G == 0 {
		q = w
		goto e
	}
	at = *(*int32)(unsafe.Add(b, uint32(G)))
	if at == 0 {
		q = w
		goto e
	}
	H = at
	I = G + 4
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	co = Fn24558(m, v, H, F)
	b = m.M
	a = m.StepsLeft
	if co == 0 {
		goto y
	}
z:
	av = *(*int32)(unsafe.Add(b, uint32(I)))
	if av != 0 {
		H = av
		I = I + 4
		goto x
	}
	q = w
e:
	aw = q
A:
	if aw != 0 {
		goto k
	}
	x = c + 16
	cq = m.G0
	ax = 96
	e = cq - ax
	m.G0 = e
	m.StepsLeft = a - 1
	cr = Fn7095(m, l1, l2, Q, P, z, k, ax, e)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto B
	}
	ay = 0
C:
	m.G0 = e + 96
	if ay != 0 {
		J = 32
		goto g
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, az, 8806325)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 107, aA, aA)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	i = az
	j = 0
c:
	m.StepsLeft = a - 1
	Fn6424(m, c+16, 64)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8683(m, i)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, A)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	n = j
	goto d
j:
	aF = 0
	i = aF
	j = aF
	goto c
g:
	m.StepsLeft = a - 1
	h = Fn8682(m)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	K = 0
	m.StepsLeft = a - 1
	cF = Fn8679(m, h, c+16, J, k, K)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		i = h
		j = K
		goto c
	}
	cH = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aE = *(*int32)(unsafe.Add(b, uint32(cH)+20))
	cI = *(*int32)(unsafe.Add(b, uint32(aE)+8))
	cJ = *(*int32)(unsafe.Add(b, uint32(aE)))
	m.StepsLeft = a - 1
	cK = Fn8680(m, h, cI, cJ)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		i = h
		j = K
		goto c
	}
	m.StepsLeft = a - 1
	cM = Fn8681(m, h, l3, l4)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	i = h
	j = base.B2i32(cM != 0)
	goto c
v:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(b, uint32(Z)+28))
	bu = *(*int32)(unsafe.Add(b, uint32(Z)+24))
	bv = *(*int32)(unsafe.Add(b, uint32(c)+156))
	aa = 0
	bw = m.G0
	r = bw - 16
	m.G0 = r
	bx = *(*int32)(unsafe.Add(b, uint32(bv)+4))
	m.StepsLeft = a - 1
	s = Fn6673(m, 57163056, bx)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if s == 0 {
		goto D
	}
	ac = r + 12
	bC = *(*int32)(unsafe.Add(b, uint32(s)))
	if ac != 0 {
		goto E
	}
F:
	bE = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	bF = Fn6585(m, bE)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 69 {
		goto G
	}
	bK = *(*int32)(unsafe.Add(b, uint32(s)))
	bL = *(*int32)(unsafe.Add(b, uint32(bK)+4))
	m.StepsLeft = a - 1
	bM = Fn6673(m, 57162936, bL)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ae = bM
H:
	m.StepsLeft = a - 1
	Fn7092(m, s)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = ae
I:
	m.G0 = r + 16
	if f == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if ah != 0 {
		goto K
	}
	g = 163
L:
	C = 0
	if g <= 987 {
		goto M
	}
	switch g - 1102 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	}
	switch g - 988 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	switch g - 1193 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		t = C
	}
h:
	m.StepsLeft = a - 1
	bX = Fn6577(m, t)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn8469(m, bu, bX, bt)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if l == 0 {
		goto V
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	if D != 0 {
		goto W
	}
X:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8901923)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 114, al, al)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	p = l
f:
	aq = p
	E = -1
Y:
	m.StepsLeft = a - 1
	Fn8447(m, aq)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7091(m, f)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ar = 0
	if ar <= E {
		J = E
		goto g
	}
	i = ar
	j = 0
	goto c
D:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8615987)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 524550, ab, ab)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = aa
	goto I
E:
	bD = *(*int32)(unsafe.Add(b, uint32(bC)))
	*(*int32)(unsafe.Add(b, uint32(ac))) = bD
	goto F
G:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8615987)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 524550, ad, ad)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ae = aa
	goto H
J:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, af, 8901923)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 524556, ag, ag)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	p = af
	goto f
K:
	ai = c + 252
	if ai != 0 {
		goto Z
	}
aa:
	bT = *(*int32)(unsafe.Add(b, uint32(c)+252))
	m.StepsLeft = a - 1
	bU = Fn6585(m, bT)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = bU
	goto L
Z:
	bS = *(*int32)(unsafe.Add(b, uint32(ah)))
	*(*int32)(unsafe.Add(b, uint32(ai))) = bS
	goto aa
b:
	bW = *(*int32)(unsafe.Add(b, uint32(d)))
	t = bW
	goto h
U:
	d = 10904400
	goto b
T:
	d = 10904392
	goto b
Q:
	d = 10904384
	goto b
P:
	d = 10904376
	goto b
O:
	d = 10904368
	goto b
N:
	d = 10904360
	goto b
S:
	d = 10904352
	goto b
R:
	d = 10904344
	goto b
ab:
	d = 10904336
	goto b
ac:
	d = 10904328
	goto b
ad:
	d = 10904320
	goto b
ae:
	d = 10904312
	goto b
af:
	d = 10904304
	goto b
ag:
	d = 10904296
	goto b
M:
	switch g - 797 {
	case 0:
		goto ag
	case 1:
		goto af
	case 2:
		goto ae
	case 3:
		goto ad
	case 4:
		goto ac
	case 5, 6, 7, 8, 9, 10, 11, 12:
		t = C
		goto h
	case 13:
		goto ab
	default:
	}
	if g != 163 {
		t = C
		goto h
	}
	d = 10904288
	goto b
V:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, aj, 8901923)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 524557, ak, ak)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = aj
	goto f
ah:
	am = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if am != 0 {
		goto ai
	}
	ao = 0
aj:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8901923)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = ao
	m.StepsLeft = a - 1
	Fn11757(m, 35, 114, 8994910, c)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	p = l
	goto f
W:
	b3 = *(*int32)(unsafe.Add(b, uint32(D)))
	if b3 == 4 {
		goto ah
	}
	goto X
ak:
	cb = *(*int32)(unsafe.Add(b, uint32(an)+8))
	cc = *(*int32)(unsafe.Add(b, uint32(an)))
	cd = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	ce = Fn6642(m, cd)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cg = Fn7095(m, l1, l2, cb, cc, ce, l, u, c+16)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if 0 < cg {
		aq = l
		E = u
		goto Y
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8901923)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 786691, ap, ap)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	p = l
	goto f
ai:
	an = *(*int32)(unsafe.Add(b, uint32(D)+4))
	m.StepsLeft = a - 1
	u = Fn6642(m, am)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if 4294967250 < uint32(u-65) {
		goto ak
	}
	ao = u
	goto aj
k:
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(b, uint32(aB)+24))
	cy = *(*int32)(unsafe.Add(b, uint32(aB)+28))
	m.StepsLeft = a - 1
	cz = Fn8024(m, l1, l2, Q, P, 3, z, B, c+16, k, cx, cy)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		J = B
		goto g
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, aC, 8806325)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 107, aD, aD)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	i = aC
	j = 0
	goto c
w:
	aw = 0
	goto A
al:
	q = au + 1
	goto e
y:
	au = H + F
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cp == 61 {
		goto al
	}
	goto z
B:
	cR = *(*int64)(unsafe.Add(b, uint32(e)+88))
	*(*int64)(unsafe.Add(b, uint32(x)+24)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(e)+80))
	*(*int64)(unsafe.Add(b, uint32(x)+16)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(e)+72))
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(e)+64))
	*(*int64)(unsafe.Add(b, uint32(x))) = cU
	m.StepsLeft = a - 1
	Fn6424(m, e, 96)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ay = 1
	goto C
}
func Fn11791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ai, g, aj, d, ak, F, al, am, f, an, ao, ap, aq, ar, as int32
	var v, c, at, w, G, au, H, av, I, aw, ax, J, ay, h, K, az int32
	var L, aA, aB, aC, j, N, k, O, l, aD, aE, x, n, o, aF, aG int32
	var y, aH, aI, aJ, aK, z, aL, aM, A, aN, aO, P, aP, p, q, aQ int32
	var aR, B, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4 int32
	var r, a5, a6, R, C, a7, a8, a9, S, ba, bb, bc, bd, T, be, bf int32
	var s, bg, bh, U, V, bi, bj, bk, t, bl, bm, W, X, bn, bo, bp int32
	var u, bq, br, Y, bs, e, bt, bu, bv, Z int32
	var D, aa, ab, ac, bw, ad, ae, E, af, ag, ah, bx, by int64
	i = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	m.StepsLeft = b - 1
	d = Fn6677(m, i, g+12, l2, 57367728)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	if l0 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	al = Fn11810(m, 2097152)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn11760(m, 808, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f)+688)) = 304000000000
	*(*int32)(unsafe.Add(a, uint32(f)+680)) = 1
	ao = 255
	*(*uint8)(unsafe.Add(a, uint32(f)+768)) = uint8(ao)
	m.StepsLeft = b - 1
	D = Fn6325(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+800)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+696)) = D
	aa = D + 304000000000
	if uint64(aa) < uint64(D) {
		goto m
	}
	ab = aa
n:
	*(*int64)(unsafe.Add(a, uint32(f)+704)) = ab
	m.StepsLeft = b - 1
	aq = Fn6290(m, 2, f, f+728)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		v = f
		goto o
	}
	m.StepsLeft = b - 1
	Fn11763(m, f, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	v = 0
o:
	if v == 0 {
		e = i
		goto b
	}
	c = v
p:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = w >> 8
	if base.B2i32(G == 3)|base.B2i32(G == 254)|base.B2i32(w == 256) == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	au = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = au
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if av != 2 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	J = aw<<8 | ax | 50331648
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = J
	ay = m.G0
	h = ay + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	m.StepsLeft = b - 1
	K = Fn11809(m, h, 57368288, 7)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if K != 0 {
		j = K
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn11809(m, h, 57368736, 167)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if L != 0 {
		j = L
		goto e
	}
	m.StepsLeft = b - 1
	aB = Fn11809(m, h, 57379424, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = aB
e:
	m.G0 = h - -64
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = j
	if j == 0 {
		e = c
		goto b
	}
	N = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k == N {
		x = N
		goto f
	}
	O = 0
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == O {
		x = O
		goto f
	}
	if 32 < uint32(l) {
		e = c
		goto b
	}
	if l != 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	x = aE
f:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = x
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n == 0 {
		y = i
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		y = i
		goto g
	}
	if 512 < uint32(o) {
		e = c
		goto b
	}
	if o != 0 {
		goto v
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	y = aG
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if base.B2i32(ac == 0) == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bw = Fn6325(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ad = bw
y:
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+40))
	if ae == 0 {
		goto z
	}
	E = ae * 1000000000
A:
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = E
	af = *(*int64)(unsafe.Add(a, uint32(c)+696))
	ag = af + E
	if uint64(ag) < uint64(af) {
		goto B
	}
	ah = ag
C:
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = ah
	aI = *(*int32)(unsafe.Add(a, uint32(c)+672))
	m.StepsLeft = b - 1
	Fn7823(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = aK
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	aL = *(*int32)(unsafe.Add(a, uint32(c)+668))
	m.StepsLeft = b - 1
	Fn8248(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if A != 0 {
		goto D
	}
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if p == 0 {
		B = z
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		B = z
		goto h
	}
	if 32 < uint32(q) {
		e = c
		goto b
	}
	if q != 0 {
		goto F
	}
G:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	B = aR
h:
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = B
	aS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	aU = Fn11792(m, c+736, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		e = c
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	aX = Fn11792(m, c+656, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		e = c
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	a0 = Fn11792(m, c+660, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		e = c
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*uint32)(unsafe.Add(a, uint32(c)+748)) = uint32(bx)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = a2
	Q = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+740))
	m.StepsLeft = b - 1
	Fn11763(m, a3, 9076941, Q)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if r != 0 {
		goto H
	}
	R = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = R
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != 0 {
		goto J
	}
	S = 0
K:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	bb = Fn11792(m, c+772, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		e = c
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*uint32)(unsafe.Add(a, uint32(c)+784)) = uint32(by)
	bd = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = bd
	T = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+760))
	m.StepsLeft = b - 1
	Fn11763(m, be, 9076941, T)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if s != 0 {
		goto L
	}
	U = Q
	V = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = U
	bi = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*uint8)(unsafe.Add(a, uint32(c)+768)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn11763(m, bj, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if t != 0 {
		goto N
	}
	W = T
	X = 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = W
	m.StepsLeft = b - 1
	Fn6656(m, d, 57367728)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
i:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp
	Z = c
P:
	m.G0 = g + 16
	m.StepsLeft = b
	return Z
b:
	m.StepsLeft = b - 1
	Fn6656(m, d, 57367728)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if l0 != 0 {
		goto Q
	}
j:
	m.StepsLeft = b - 1
	Fn11812(m, e)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
R:
	Z = 0
	goto P
a:
	m.StepsLeft = b
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		c = F
		goto p
	}
	goto l
m:
	ab = -1
	goto n
c:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8413470)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn11757(m, 20, u, Y, Y)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = c
	goto b
q:
	u = 254
	goto c
r:
	u = 259
	goto c
s:
	u = 137
	goto c
t:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	base.MemoryCopy(m, c+588, aD, l)
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	base.MemoryCopy(m, c+72, aF, o)
	goto w
x:
	ad = ac * 1000000000
	goto y
z:
	E = 3000000000
	goto A
B:
	ah = -1
	goto C
D:
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	P = Fn7430(m, g+8, aO, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = P
	if P == 0 {
		e = c
		goto b
	}
	goto E
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	base.MemoryCopy(m, c+624, aQ, q)
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	R = a6
	goto I
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 == 1 {
		a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
		S = a9
		goto K
	}
	u = 271
	goto c
L:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	U = bg
	V = bh
	goto M
N:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	W = bl
	X = bm
	goto O
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bu == e {
		goto R
	}
	goto j
	goto j
}
func Fn12466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, aU, q, A, B, V, W, X, Y, C, Z, aa, aV, aW, ab int32
	var ac, ad, ae, af, ag, ah, r, aX, aY, D, E, F, ai, aZ, a0, aj int32
	var ak, G, al, am, h, an, k, s, a1, ao, H, ap, t, aq, ar, d int32
	var a2, i, I, as, at, a3, l, a4, a5, au, u, a6, J, K, L, av int32
	var aw, n, j, v, a7, ax, N, ay, w, az, aA, e, a8, O, P, aB int32
	var a9, ba, aC, aD, Q, R, aE, S, bb, bc, bd, be, c, x, aF, aG int32
	var T, aH, bf, aI, aJ, bg, aK, aL, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, o, bz, bA, bB, bC, aM int32
	var bD, aN, bE, aO, aP, p, bF, aQ, aR, U, aS, y, bG, f int32
	var aT int64
	_, _, _, _ = a2, a8, bt, bv
	g = l2
	z = 0
	if l1 != 0 {
		goto q
	}
	q = z
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A != 0 {
		goto s
	}
	C = z
t:
	Z = l0 + 424
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if aa != 0 {
		goto u
	}
	ac = l0 + 428
	ad = l0 + 432
v:
	ae = 57637052
	af = *(*int32)(unsafe.Add(a, uint32(ac)))
	if af == 0 {
		G = ae
		goto e
	}
	ag = ad
	ah = af
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if C != aX {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aY
	E = l1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == ai {
		goto y
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[64]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[64]))))
	if aZ != a0 {
		goto i
	}
z:
	aj = 1
	D = D + aj
	E = E + aj
	goto x
q:
	m.StepsLeft = b - 1
	aU = Fn24556(m, l1)
	a = m.M
	b = m.StepsLeft
	q = aU & 1073741823
	goto r
s:
	B = l1 + 1
	V = A
	W = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = (W + V&223) * -1640531535
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Y != 0 {
		B = B + 1
		V = Y
		W = X
		goto A
	}
	C = X
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	aW = base.I32_rem_u_s(C, aV)
	ab = aa + aW<<3
	ac = ab
	ad = ab + 4
	goto v
e:
	al = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if al != 0 {
		goto B
	}
	if l4 != 0 {
		goto j
	}
	l = 0
k:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[64]))))
	a5 = base.I32_rem_u_s(q+a4, int32(23))
	au = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[65])))
	if au == 0 {
		goto C
	}
	u = au
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	J = a6
	K = l1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L == av {
		goto F
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[64]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[64]))))
	if a9 != ba {
		goto G
	}
H:
	aC = 1
	J = J + aC
	K = K + aC
	goto E
I:
	G = ae
	goto e
i:
	ak = ah - 1
	if ak != 0 {
		ag = r
		ah = ak
		goto w
	}
	goto I
y:
	if F != 0 {
		goto z
	}
	G = r
	goto e
a:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return 0
l:
	if aS != 0 {
		f = y
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bG != 0 {
		f = y
		goto a
	}
	goto f
m:
	if U == 0 {
		goto f
	}
	aS = aR
	y = U
	goto l
j:
	S = q + 41
	aT = base.I64_extend_i32_u(S)
	if l0 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bd = Fn12237(m, aT)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	c = bd
K:
	if c == 0 {
		goto f
	}
	if S != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	x = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	aF = q + 1
	if aF != 0 {
		goto N
	}
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aG != 0 {
		goto P
	}
	aK = x
Q:
	m.StepsLeft = b - 1
	aL = Fn12468(m, Z, aK, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if c == aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	f = c
	goto a
g:
	aE = 0
	if base.B2i32(l4 == aE)|base.B2i32(5 < R) != 0 {
		aR = base.B2i32(l4 != aE)
		U = Q
		goto m
	}
	goto j
S:
	at = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a3&2 == at {
		aS = at
		y = i
		goto l
	}
	l = i
	goto k
B:
	am = 0
	h = al
	an = am
	k = am
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	if g == s {
		t = 4
		goto n
	}
	if base.B2i32(g != -2) == 0 {
		goto U
	}
	H = 0
	if H <= s {
		d = H
		goto c
	}
	ap = 1
	if 4294967293 < uint32(s) {
		t = ap
		goto n
	}
	if g < -2-s {
		d = H
		goto c
	}
	t = ap
n:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l3 == aq&3 {
		goto V
	}
	ar = 1
	d = int32(uint32(l3&aq)>>(uint(ar)%32))&ar + t
c:
	a2 = base.B2i32(uint32(k) < uint32(d))
	if uint32(k) < uint32(d) {
		goto W
	}
	i = an
X:
	if uint32(k) < uint32(d) {
		goto Y
	}
	I = k
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as != 0 {
		h = as
		an = i
		k = I
		goto T
	}
	if l4 != 0 {
		Q = i
		R = I
		goto g
	}
	if i != 0 {
		goto S
	}
	l = 0
	goto k
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a1 != 0 {
		goto aa
	}
	ao = 0
ab:
	d = ao
	goto c
aa:
	ao = 6
	goto ab
V:
	d = t | 2
	goto c
W:
	i = h
	goto X
Y:
	I = d
	goto Z
C:
	aR = 0
	U = l
	goto m
ac:
	Q = l
	R = 0
	goto g
G:
	aD = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if aD != 0 {
		u = aD
		goto D
	}
	goto ac
F:
	if L != 0 {
		goto H
	}
	aw = l
	n = 0
	j = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	if g == v {
		w = 4
		goto o
	}
	if base.B2i32(g != -2) == 0 {
		goto ae
	}
	N = 0
	if N <= v {
		e = N
		goto d
	}
	ay = 1
	if 4294967293 < uint32(v) {
		w = ay
		goto o
	}
	if g < -2-v {
		e = N
		goto d
	}
	w = ay
o:
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l3 == az&3 {
		goto af
	}
	aA = 1
	e = int32(uint32(l3&az)>>(uint(aA)%32))&aA + w
d:
	a8 = base.B2i32(uint32(n) < uint32(e))
	if uint32(n) < uint32(e) {
		goto ag
	}
	O = aw
ah:
	if uint32(n) < uint32(e) {
		goto ai
	}
	P = n
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aB != 0 {
		aw = O
		n = P
		j = aB
		goto ad
	}
	Q = O
	R = P
	goto g
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a7 != 0 {
		goto ak
	}
	ax = 0
al:
	e = ax
	goto d
ak:
	ax = 6
	goto al
af:
	e = w | 2
	goto d
ag:
	O = j
	goto ah
ai:
	P = e
	goto aj
J:
	m.StepsLeft = b - 1
	bb = Fn12251(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc == 0 {
		c = bb
		goto K
	}
b:
	m.StepsLeft = b
	return 0
L:
	base.MemoryFill(m, c, int32(0), S)
	goto M
N:
	base.MemoryCopy(m, x, l1, aF)
	goto O
P:
	T = x
	aH = aG
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aH&255)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bf)
	aI = T + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if aJ != 0 {
		T = aI
		aH = aJ
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = bg
	goto Q
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(bi) <= uint32(c) {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bj) <= uint32(c) {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(bl) {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
h:
	o = 0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if bz != 0 {
		f = o
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bA != 0 {
		f = o
		goto a
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < bC {
		goto ao
	}
ap:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(aM)
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = bD + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if aN == aM {
		f = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn12290(m, aN, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	if aP == 0 {
		f = o
		goto a
	}
	p = aP
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	bF = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bF + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if aQ != 0 {
		p = aQ
		goto aq
	}
	f = o
	goto a
p:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bn != 0 {
		goto ar
	}
	bp = *(*int32)(unsafe.Add(a, _consts[66]))
	if bp != 0 {
		goto as
	}
at:
	bx = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	goto h
an:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto h
ar:
	m.StepsLeft = b - 1
	Fn12231(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto h
as:
	bq = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = 57636660
	bu = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = bu - br
	bv = 57636696
	bw = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = bw - 1
	goto at
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto ap
}
func Fn12899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, d, V, t, aP, aQ, r, W, X, aR, E, aS, Y, Z, aa int32
	var u, F, ab, G, H, aT, I, ac, aU, ad, aV, aW, ae, aX, af, ag int32
	var aY, J, aZ, a0, K, ah, a1, a2, a3, ai, L, a4, g, o, s, a5 int32
	var h, aj, ak, al, am, an, ao, a6, a7, a8, ap, a9, v, aq, ba, ar int32
	var bb, bc, bd, be, bf, bg, p, w, bh, i, x, N, bi, j, O, c int32
	var bj, as, bk, bl, bm, bn, bo, bp, P, bq, br, bs, bt, Q, y, at int32
	var bu, z, bv, au, bw, A, bx, av, aw, by, bz, bA, B, ax, ay, bB int32
	var C, bC, k, bD, az, R, bE, aA, aB, l, bF, bG, S, bH, T, aC int32
	var aD, bI, aE, aF, bJ, bK, aG, aH, bL, U, aI, bM, n, bN, bO, bP int32
	var bQ, aJ, bR, aK, aL, bS, aM, bT, bU, bV, bW, bX, bY, bZ, aN, b0 int32
	var b1, b2, aO, b3, b4, f int32
	var q int64
	_, _, _ = be, by, bV
	e = 0
	D = m.G0
	d = D + -64
	m.G0 = d
	if l2 == e {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V&33562624 != 0 {
		f = e
		goto b
	}
	t = l3 + l4*48 + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if aP&80 != 0 {
		f = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aQ != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ag != 0 {
		goto p
	}
q:
	J = V & 1
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aZ != 0 {
		f = e
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a0 == 44 {
		goto r
	}
	g = l2
	o = e
s:
	s = 0
	a5 = m.G0
	h = a5 - 32
	m.G0 = h
	aj = l3 + l4*48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+20))))
	if ak&64 != 0 {
		p = s
		goto c
	}
	al = 8
	am = aj + al
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = an & 1
	if ak&al != 0 {
		goto t
	}
	if ao != 0 {
		p = s
		goto c
	}
u:
	if an&3 == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	ap = 0
	if base.B2i32(a8&64 == ap)|base.B2i32(l4 <= ap) != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	v = l3 + 20
	aq = l4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ba != a9 {
		goto w
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bb&64 != 0 {
		p = s
		goto c
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7902
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 7826
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	bd = 3
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(bd)
	m.StepsLeft = b - 1
	be = Fn12416(m, h+4, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	p = bg
c:
	m.G0 = h + 32
	if p == 0 {
		f = o
		goto b
	}
	if J != 0 {
		goto x
	}
y:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bC | 16777216
	k = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = 0
	m.StepsLeft = b - 1
	R = Fn12856(m, bD, g, az, az)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aA = -1
	aB = 1
	if R != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	bL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bL
	U = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)+44))
	if aI != 0 {
		U = aI
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bM
	m.StepsLeft = b - 1
	n = Fn13065(m, D+-56, R)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bO == 0 {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if bY != 0 {
		goto E
	}
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = k + bZ&8
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	m.StepsLeft = b - 1
	b1 = Fn12813(m, l0, b0, n)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = b1
	aO = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if aO != 0 {
		k = aO
		goto z
	}
	f = o + 1
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return f
o:
	r = l1
	W = e
	X = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aR != 0 {
		f = e
		goto b
	}
	E = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aS&E != 0 {
		goto G
	}
	Y = X
H:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aa = base.B2i32(Z != 136) & base.B2i32(Z != 139)
	if aa != 0 {
		goto I
	}
	u = Y
J:
	if aa != 0 {
		goto K
	}
	F = W
L:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if ab != 0 {
		r = ab
		W = F
		X = u
		goto F
	}
	if F == 0 {
		J = u
		goto h
	}
	G = l1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < aT {
		goto N
	}
O:
	af = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if af != 0 {
		G = af
		goto M
	}
	J = u
	goto h
G:
	Y = E
	goto H
I:
	u = E
	goto J
K:
	F = 1
	goto L
N:
	I = H + 8
	ac = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	ad = Fn12454(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ad == 0 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if aW != 7828 {
		f = e
		goto b
	}
Q:
	ae = ac + 1
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae < aX {
		I = I + 16
		ac = ae
		goto P
	}
	goto O
a:
	m.StepsLeft = b
	return 0
p:
	aY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aY == 0 {
		f = e
		goto b
	}
	goto q
r:
	K = l2
	ah = e
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	a2 = Fn12899(m, l0, l1, a1, l3, l4)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ai = a2 + ah
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a4 == 44 {
		K = L
		ah = ai
		goto R
	}
	g = L
	o = ai
	goto s
t:
	if ao == 0 {
		p = s
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if a6 == a7 {
		goto u
	}
	p = s
	goto c
w:
	ar = aq - 1
	if ar != 0 {
		v = v + 48
		aq = ar
		goto v
	}
	goto d
x:
	w = 0
	bh = m.G0
	i = bh - 32
	m.G0 = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(N)+34)))
	if w < bi {
		goto S
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	if bw == 0 {
		A = w
		goto i
	}
	C = 0
f:
	m.G0 = i + 32
	if C == 0 {
		f = o
		goto b
	}
	goto y
j:
	m.StepsLeft = b - 1
	Fn12436(m, x, ay)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	C = ax
	goto f
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bx != 0 {
		B = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 7886
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0
	if g == av {
		B = aw
		goto k
	}
	m.StepsLeft = b - 1
	by = Fn12416(m, i+4, g)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	B = bA
k:
	if A == 0 {
		C = B
		goto f
	}
	ax = B
	ay = A
	goto j
S:
	j = w
	O = w
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c = Fn12251(m, x, 52)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if c != 0 {
		goto U
	}
	z = j
V:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	if bv == 0 {
		A = z
		goto i
	}
	au = 0
	if z != 0 {
		ax = au
		ay = z
		goto j
	}
	C = au
	goto f
U:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	bk = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(bk)
	bl = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(O)
	bm = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm
	if j == as {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bq <= P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	Q = j + P<<4
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = c
	y = j
l:
	at = O + 1
	bu = int32(*(*int16)(unsafe.Add(a, uint32(N)+34)))
	if at < bu {
		j = y
		O = at
		goto T
	}
	z = y
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bo = Fn12798(m, bn, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	y = bo
	goto l
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bs = Fn12867(m, br, j, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	y = bs
	goto l
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12232(m, b3, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	f = o
	goto b
E:
	if n == 0 {
		f = o
		goto b
	}
	goto m
A:
	l = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bF & -4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch bG - 168 {
	case 0:
	default:
	case 4:
		goto Z
	}
g:
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn12894(m, bK, aA, aB)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 0 {
		l = aG
		goto Y
	}
	goto B
Z:
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH <= 0 {
		goto g
	}
	T = 8
	aC = S
	aD = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T+aC)))
	m.StepsLeft = b - 1
	Fn12894(m, bI, aA, aB)
	a = m.M
	b = m.StepsLeft
	aE = aD + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE < bJ {
		T = T + 16
		aC = aF
		aD = aE
		goto aa
	}
	goto g
D:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bP != 50 {
		goto n
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if bQ&16 == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = 32
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bR | aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bS | aK
n:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if aM == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 7886
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0
	m.StepsLeft = b - 1
	bV = Fn12416(m, D+-28, n)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if bX == 0 {
		goto m
	}
	goto e
	goto e
}
func Fn13147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, c, f, ay, az, R, i, aA, S, aB, T, U, aC, e, D int32
	var aD, aE, aF, aG, j, V, E, aH, aI, aJ, aK, k, W, F, aL, X int32
	var p, aM, Y, l, G, q, Z, aa, aN, aO, aP, H, I, aQ, ab, r int32
	var ac, J, aR, aS, aT, aU, n, ad, s, aV, aW, aX, aY, o, ae, aZ int32
	var a0, af, K, a1, a2, a3, a4, a5, a6, ag, a7, a8, a9, ba, ah, d int32
	var L, t, bb, u, bc, v, ai, g, aj, bd, w, x, y, be, bf, bg int32
	var N, O, ak, al, P, am, an, bh, ao, ap, aq, z, bi, bj, A, bk int32
	var ar, Q, bl, as, bm, bn, bo, B, at, au, bp, bq, br, bs, av, aw int32
	var bt, bu, ax, bv int32
	_, _, _, _, _ = aE, aI, aS, aZ, bm
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay == 0 {
		i = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if az == l3 {
		i = f
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != 0 {
		f = R
		goto h
	}
	i = 0
d:
	if base.B2i32(l3 == 0)|base.B2i32(l4 == h) != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if aA&128 == 0 {
		goto i
	}
	X = l2 + 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(p)+55)))
	if aM&3 != 2 {
		X = p + 20
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(p)+50)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Y + l
	G = Y + 1
	if l != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aV <= s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	o = aY + s*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o))) = 64796
	ae = s
n:
	m.StepsLeft = b - 1
	aZ = Fn12834(m, c, 71, 11, 2, 0, 8682941, -1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if af != 0 {
		goto o
	}
	K = l0
p:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+27)))
	a2 = a1 | 2
	*(*uint16)(unsafe.Add(a, uint32(K)+27)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+83)))
	if a5 != 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ag = a6 + ae*20
r:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a3
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	a8 = Fn12987(m, C, a7, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if 0 < ba {
		goto s
	}
t:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	br = Fn12875(m, C, bq, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if av != 0 {
		goto u
	}
	ax = 0
v:
	m.StepsLeft = b - 1
	Fn12802(m, l0, a8, br, ax, 2, i)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if S == 0 {
		goto w
	}
	U = S - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(U)
	aC = *(*int32)(unsafe.Add(a, uint32(l0+U&255<<2)+132))
	e = aC
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aD <= D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = aG + D*20
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(j))) = 144
z:
	E = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aH <= E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = E + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	k = aK + E*20
	W = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k))) = 29
B:
	if e == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(F) {
		goto b
	}
	aL = F + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0+F<<2)+132)) = e
	goto b
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = aB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = T
	e = T
	goto x
y:
	m.StepsLeft = b - 1
	aE = Fn12430(m, c, 144, l4, e, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
A:
	m.StepsLeft = b - 1
	aI = Fn12430(m, c, 29, h, 0, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
k:
	q = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = -1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aa == 0 {
		r = Z
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+q<<1))))
	H = aN
	I = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aQ == aP {
		goto E
	}
	ab = I + 1
	if aa != ab {
		H = H + 2
		I = ab
		goto D
	}
	r = Z
e:
	ac = q + G
	J = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aR <= J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = J + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n = aU + J*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(n))) = 95
G:
	ad = q + 1
	if ad != l {
		q = ad
		goto C
	}
	goto l
E:
	r = I
	goto e
F:
	m.StepsLeft = b - 1
	aS = Fn12430(m, c, 95, l4, r, ac)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto G
m:
	m.StepsLeft = b - 1
	aW = Fn12418(m, c, 28, h, 0, G, l)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = aW
	goto n
o:
	K = af
	goto p
q:
	ag = 57637072
	goto r
s:
	ah = 0
	d = ah
	L = ah
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t+d*12)+5)))
	if bb != 69 {
		goto f
	}
	u = base.I32_extend16_s(d)
	if u < 0 {
		A = u
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if bc&32 == 0 {
		A = u
		goto c
	}
	if d&65535 == 0 {
		goto I
	}
	v = 0
	if 3 <= uint32(d-1) {
		goto J
	}
	ak = v
	al = v
K:
	P = t + ak*12 + 10
	am = al
	an = L & 3
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	ao = 1
	ap = int32(uint32(bh^-1)>>5)&ao + am
	aq = an - ao
	if aq != 0 {
		P = P + 12
		am = ap
		an = aq
		goto L
	}
	z = ap
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t+u*12)+10)))
	if bi&32 == 0 {
		goto M
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+36)))
	A = bj + (d - z)
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = bk + base.I32_extend16_s(A)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bl <= Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Q + 1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	B = bo + Q*20
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(B))) = 88
f:
	at = 1
	au = d + at
	bp = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if au < bp {
		d = au
		L = L + at
		goto H
	}
	goto t
I:
	z = 0
	goto g
J:
	ai = v
	g = t + 46
	aj = v
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g-36))))
	w = -1
	x = 5
	y = 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(g-24))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(g-12))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	N = int32(uint32(bd^w)>>(uint(x)%32))&y + aj + int32(uint32(be^w)>>(uint(x)%32))&y + int32(uint32(bf^w)>>(uint(x)%32))&y + int32(uint32(bg^w)>>(uint(x)%32))&y
	O = ai + 4
	if d&2147450876 != O {
		ai = O
		g = g + 48
		aj = N
		goto O
	}
	if d&3 == 0 {
		z = N
		goto g
	}
	ak = O
	al = N
	goto K
M:
	A = z
	goto c
N:
	as = 0
	m.StepsLeft = b - 1
	bm = Fn12430(m, c, 88, ar, as, as)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
u:
	aw = 0
	m.StepsLeft = b - 1
	bt = Fn12856(m, C, av, aw, aw)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ax = bt
	goto v
}
func Fn14071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var af, d, B, ag, e, ah, ai, C, D, aj, ak, al, q, r, am, an int32
	var ao, ap, h, aq, ar, as, at, s, E, t, j, k, u, au, av, l int32
	var aw, v, F, G, w, n, o, x, ax, ay, H, I, J, az, aA, aB int32
	var K, aC, aD, aE, L, aF, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var O, a5, a6, a7, a8, a9, P, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, Q, bl, bm, bn, R, bo, S, p, g, f, i, y, T, U int32
	var bp, V, bq, W, br, X, bs, z, A, Y, bt, bu, bv, Z, bw, bx int32
	var by, aa, bz, bA, bB, ab, bC, bD, bE, ac, bF, bG, bH, ad, bI, ae int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, c int32
	var bS, bT, bU float64
	af = m.G0
	d = af - 128
	m.G0 = d
	B = 1
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	switch ag - B {
	case 0, 9:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4, 5:
		goto k
	case 6, 7:
		goto l
	case 8:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	default:
		c = B
	}
a:
	m.G0 = d + 128
	m.StepsLeft = a
	return c
E:
	m.StepsLeft = a - 1
	bQ = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8895398, 3, l2)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	c = bQ
	goto a
D:
	m.StepsLeft = a - 1
	bO = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8890740, 11, l2)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	c = bO
	goto a
n:
	bU = *(*float64)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	ad = Fn2404(m, bU, d)
	b = m.M
	a = m.StepsLeft
	bI = 0
	*(*uint8)(unsafe.Add(b, uint32(d+ad))) = uint8(bI)
	m.StepsLeft = a - 1
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, ad, l2)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if ae != 0 {
		c = ae
		goto a
	}
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	bM = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, bK, bL, l2)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	c = bM
	goto a
m:
	m.StepsLeft = a - 1
	ab = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8981151, 2, l2)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if ab != 0 {
		c = ab
		goto a
	}
	bD = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	ac = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, bD, bE, l2)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if ac != 0 {
		c = ac
		goto a
	}
	m.StepsLeft = a - 1
	bG = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8976542, 2, l2)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	c = bG
	goto a
l:
	m.StepsLeft = a - 1
	Z = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9004481, 4, l2)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if Z != 0 {
		c = Z
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	aa = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, bx, by, l2)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if aa != 0 {
		c = aa
		goto a
	}
	m.StepsLeft = a - 1
	bA = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9004447, 1, l2)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = bA
	goto a
k:
	m.StepsLeft = a - 1
	R = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9025824, 1, l2)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if R != 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = p
	f = p
	i = p
	y = S - 1
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(p+S) {
		goto G
	}
	if g == f {
		goto d
	}
	m.StepsLeft = a - 1
	Y = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, f, i-f, l2)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if Y != 0 {
		c = Y
		goto a
	}
d:
	m.StepsLeft = a - 1
	bu = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9025824, 1, l2)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	c = bu
	goto a
h:
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, bj, bk, l2)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if Q != 0 {
		c = Q
		goto a
	}
	m.StepsLeft = a - 1
	bm = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9004600, 1, l2)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	c = bm
	goto a
g:
	bf = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	bh = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, bf, bg, l2)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	c = bh
	goto a
i:
	m.StepsLeft = a - 1
	P = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8908419, 1, l2)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if P != 0 {
		c = P
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	bd = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, bb, bc, l2)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	c = bd
	goto a
j:
	m.StepsLeft = a - 1
	O = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9014465, 1, l2)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if O != 0 {
		c = O
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	a8 = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, a6, a7, l2)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	c = a8
	goto a
C:
	m.StepsLeft = a - 1
	a3 = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8389356, 1, l2)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	c = a3
	goto a
B:
	m.StepsLeft = a - 1
	a1 = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8389528, 1, l2)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	c = a1
	goto a
A:
	m.StepsLeft = a - 1
	aZ = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9004447, 1, l2)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	c = aZ
	goto a
z:
	m.StepsLeft = a - 1
	aX = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9004600, 1, l2)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	c = aX
	goto a
y:
	m.StepsLeft = a - 1
	aV = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8820859, 1, l2)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	c = aV
	goto a
x:
	m.StepsLeft = a - 1
	aT = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8820960, 1, l2)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = aT
	goto a
w:
	m.StepsLeft = a - 1
	aR = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8980946, 1, l2)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = aR
	goto a
v:
	m.StepsLeft = a - 1
	aP = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8925915, 1, l2)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	c = aP
	goto a
u:
	m.StepsLeft = a - 1
	aN = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8927040, 1, l2)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	c = aN
	goto a
t:
	m.StepsLeft = a - 1
	aL = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8924959, 3, l2)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = aL
	goto a
s:
	m.StepsLeft = a - 1
	aJ = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8980885, 4, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	c = aJ
	goto a
r:
	bT = *(*float64)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	L = Fn2404(m, bT, d)
	b = m.M
	a = m.StepsLeft
	aF = 0
	*(*uint8)(unsafe.Add(b, uint32(d+L))) = uint8(aF)
	m.StepsLeft = a - 1
	N = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, L, l2)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if N != 0 {
		c = N
		goto a
	}
	m.StepsLeft = a - 1
	aH = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 9014327, 1, l2)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	goto a
q:
	bS = *(*float64)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	K = Fn2404(m, bS, d)
	b = m.M
	a = m.StepsLeft
	aC = 0
	*(*uint8)(unsafe.Add(b, uint32(d+K))) = uint8(aC)
	m.StepsLeft = a - 1
	aD = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, K, l2)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	c = aD
	goto a
p:
	at = 11093
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(at)
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	E = d | 2
	if s != 0 {
		goto H
	}
	av = 48
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(av)
	l = 1
I:
	aw = 45
	*(*uint8)(unsafe.Add(b, uint32(d+l+2))) = uint8(aw)
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	F = l + 3
	G = d + F
	if v != 0 {
		goto J
	}
	if 124-l == 0 {
		goto K
	}
	ay = 48
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(ay)
	H = 1
L:
	I = H
M:
	J = I + F
	az = 0
	*(*uint8)(unsafe.Add(b, uint32(d+J))) = uint8(az)
	m.StepsLeft = a - 1
	aA = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, J, l2)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = aA
	goto a
o:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(e) <= 127 {
		goto N
	}
	if uint32(e) <= 2047 {
		goto O
	}
	if uint32(e) <= 65535 {
		goto P
	}
	if 1114111 < uint32(e) {
		h = 0
		goto c
	}
	q = 63
	r = 128
	am = e&q | r
	*(*uint8)(unsafe.Add(b, uint32(d)+3)) = uint8(am)
	an = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(an)
	ao = int32(uint32(e)>>6)&q | r
	*(*uint8)(unsafe.Add(b, uint32(d)+2)) = uint8(ao)
	ap = int32(uint32(e)>>12)&q | r
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(ap)
	h = 4
c:
	aq = 0
	*(*uint8)(unsafe.Add(b, uint32(d|h))) = uint8(aq)
	m.StepsLeft = a - 1
	ar = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, h, l2)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	c = ar
	goto a
N:
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	h = 1
	goto c
O:
	ah = e&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(ah)
	ai = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ai)
	h = 2
	goto c
P:
	C = 63
	D = 128
	aj = e&C | D
	*(*uint8)(unsafe.Add(b, uint32(d)+2)) = uint8(aj)
	ak = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ak)
	al = int32(uint32(e)>>6)&C | D
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(al)
	h = 3
	goto c
b:
	m.StepsLeft = a
	return 0
H:
	t = s
	j = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto R
	}
	k = s
	u = j + (E - 1)
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		l = j
		goto I
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(k&15)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(au)
	k = int32(uint32(k) >> 4)
	u = u - 1
	goto S
R:
	t = int32(uint32(t) >> 4)
	j = j + 1
	goto Q
J:
	w = v
	n = 0
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w != 0 {
		goto U
	}
	o = v
	x = n + (G - 1)
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		H = n
		goto L
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(o&15)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(ax)
	o = int32(uint32(o) >> 4)
	x = x - 1
	goto V
U:
	w = int32(uint32(w) >> 4)
	n = n + 1
	goto T
K:
	I = 0
	goto M
G:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if T != 34 {
		goto W
	}
	if g != f {
		goto X
	}
e:
	m.StepsLeft = a - 1
	X = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8820916, 1, l2)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if X != 0 {
		c = X
		goto a
	}
	z = g
f:
	A = 1
	g = g + A
	f = z
	i = i + A
	y = y - A
	goto F
W:
	if T != 92 {
		z = f
		goto f
	}
	m.StepsLeft = a - 1
	U = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, f, i-f+1, l2)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if U != 0 {
		c = U
		goto a
	}
	if y != 0 {
		z = g
		goto f
	}
	m.StepsLeft = a - 1
	V = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8820916, 1, l2)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
	c = V
	goto a
X:
	m.StepsLeft = a - 1
	W = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, f, i-f, l2)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if W != 0 {
		c = W
		goto a
	}
	goto e
	goto e
}
func Fn15132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bM, c, h, d, bN, bO, bP, bQ, bR, af, bS, bT, n, bU, ag int32
	var ah, ai, aj, bV, v, ak, al, am, an, ao, O, bW, w, ap, aq, ar int32
	var as, at, bX, P, bY, Q, au, av, aw, bZ, b0, b1, R, ax, ay, az int32
	var aA, x, aB, b2, aC, o, b3, b4, aD, b5, i, b6, b7, b8, aE, S int32
	var aF, aG, y, aH, b9, z, aI, aJ, aK, aL, ca, A, aM, aN, aO, aP int32
	var p, cb, T, aQ, cc, B, aR, aS, aT, aU, aV, aW, aX, cd, ce, aY int32
	var aZ, C, a0, U, a1, cf, D, a2, a3, a4, a5, a6, a7, V, a8, cg int32
	var E, a9, ba, bb, bc, bd, ch, F, be, ci, j, k, bf, g, q, cj int32
	var e, W, ck, X, Y, cl, cm, l, bg, cn, r, G, co, Z, bh, bi int32
	var bj, bk, cp, cq, aa, s, H, cr, bl, bm, I, cs, ab, ac, bn, bo int32
	var ct, bp, cu, bq, cv, J, ad, br, cw, bs, bt, cx, cy, bu, cz, bv int32
	var bw, bx, by, K, bz, bA, L, bB, t, cA, cB, bC, bD, bE, bF, cC int32
	var cD, bG, ae, bH, bI, bJ, cE, cF, cG, N, cH, cI, cJ, cK, cL, u int32
	var cM, bK, cN, bL int64
	f = 0
	bM = m.G0
	c = bM - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if d == f {
		u = f
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bN == 0 {
		u = f
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1668702578, l1, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		u = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	af = Fn14993(m, l1, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if af != 0 {
		u = f
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(n+3) < uint32(bU) {
		goto k
	}
	ai = 0
	aj = n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aj
	if ai != 65536 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(v+1) < uint32(bV) {
		goto n
	}
	am = 0
	an = v
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = an
	ao = am & 65535
	O = ao & 4095
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(w+1) < uint32(bW) {
		goto p
	}
	ar = 0
	as = w
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = as
	at = ar & 65535
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bX) < uint32(O<<2+at) {
		goto r
	}
	P = n - bT + at
	if base.I32_extend16_s(ao) < 0 {
		goto s
	}
	aA = P
	x = f
t:
	aB = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = c + 12
	m.StepsLeft = b - 1
	o = Fn14968(m, h, 4, aB, b2*3, aB, aC)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b4 != 0 {
		N = f
		goto f
	}
	aD = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m.StepsLeft = b - 1
	i = Fn14915(m, h, 4, aD, b5, aD, aC)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b7 != 0 {
		N = i
		goto f
	}
	if O == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = b8 << 2
	S = o + aE
	aF = S + aE
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aA
	aH = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(z+1) < uint32(b9) {
		goto w
	}
	aK = 0
	aL = z
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aL
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(A+1) < uint32(ca) {
		goto y
	}
	aO = 0
	aP = A
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aP
	p = aO & 65535
	if base.I32_extend16_s(p) < 0 {
		goto A
	}
	aX = p & 4095
	cd = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(cd) <= uint32(aX) {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = aY
	C = ce + aY*aX<<2
C:
	a0 = 0
	if base.B2i32(p&16384 == a0)|base.B2i32(aZ == a0) != 0 {
		F = C
		goto g
	}
	U = S
	a1 = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(D+1) < uint32(cf) {
		goto E
	}
	a4 = 0
	a5 = D
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(U))) = base.I32_extend16_s(a4&65535) << 2
	a6 = a1 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a6) < uint32(a7) {
		U = U + 4
		a1 = a6
		goto D
	}
	if a7 == 0 {
		F = C
		goto g
	}
	V = aF
	a8 = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(E+1) < uint32(cg) {
		goto H
	}
	bb = 0
	bc = E
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(V))) = base.I32_extend16_s(bb&65535) << 2
	bd = a8 + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bd) < uint32(ch) {
		V = V + 4
		a8 = bd
		goto G
	}
	F = C
g:
	be = 0
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if ci == be {
		goto J
	}
	j = 0
	k = 65536
	bf = be
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(j+F)))
	if g == 0 {
		l = k
		goto c
	}
	q = 0
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(cj+j)))
	if e == q {
		r = q
		goto d
	}
	if e == g {
		l = k
		goto c
	}
	if p&16384 == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+S)))
	if e <= X {
		r = q
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+aF)))
	if Y <= e {
		r = q
		goto d
	}
	if e < g {
		goto M
	}
	m.StepsLeft = b - 1
	cm = Fn14944(m, k, Y-e, Y-g)
	a = m.M
	b = m.StepsLeft
	l = cm
c:
	bg = bf + 1
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bg) < uint32(cn) {
		j = j + 4
		k = l
		bf = bg
		goto K
	}
	r = l
d:
	G = r
N:
	if G != 0 {
		goto O
	}
P:
	by = aH + 1
	if by != O {
		y = y + aK&65535
		aH = by
		goto v
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if K == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bA = 0
	if K != 1 {
		goto Q
	}
	bH = bA
R:
	bI = bH << 2
	bJ = bz + bI
	cE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cF = *(*int32)(unsafe.Add(a, uint32(bI+i)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cE + (cF+512)>>10
h:
	m.StepsLeft = b - 1
	Fn15016(m, l0+108, 9281, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	N = i
f:
	if x != -1 {
		goto S
	}
i:
	m.StepsLeft = b - 1
	Fn14912(m, h, N)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14912(m, h, o)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn14995(m, l1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = cL
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return 0
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = 16711935
	ai = base.I32_rotr(ag&ah, int32(8)) | base.I32_rotr(ag, int32(24))&ah
	aj = n + 4
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto j
n:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	al = 8
	am = ak<<(uint(al)%32) | int32(uint32(ak)>>(uint(al)%32))
	an = v + 2
	goto o
p:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aq = 8
	ar = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	as = w + 2
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	goto j
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(P) < uint32(au-Q) {
		goto T
	}
	av = au
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = av
	aw = 0
	m.StepsLeft = b - 1
	bZ = Fn15134(m, l1, c, aw, aw)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = bY - Q
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(ax) < uint32(ay-R) {
		goto V
	}
	az = ay
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = az
	aA = b1 - R
	x = bZ
	goto t
T:
	av = Q + P
	goto U
V:
	az = R + ax
	goto W
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	N = i
	goto f
w:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aJ = 8
	aK = aI<<(uint(aJ)%32) | int32(uint32(aI)>>(uint(aJ)%32))
	aL = z + 2
	goto x
y:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aN = 8
	aO = aM<<(uint(aN)%32) | int32(uint32(aM)>>(uint(aN)%32))
	aP = A + 2
	goto z
A:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb == 0 {
		F = o
		goto g
	}
	T = o
	aQ = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(B+1) < uint32(cc) {
		goto Y
	}
	aT = 0
	aU = B
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_extend16_s(aT&65535) << 2
	aV = aQ + 1
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aV) < uint32(aW) {
		T = T + 4
		aQ = aV
		goto X
	}
	aZ = aW
	C = o
	goto C
Y:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aS = 8
	aT = aR<<(uint(aS)%32) | int32(uint32(aR)>>(uint(aS)%32))
	aU = B + 2
	goto Z
E:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	a3 = 8
	a4 = a2<<(uint(a3)%32) | int32(uint32(a2)>>(uint(a3)%32))
	a5 = D + 2
	goto F
H:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	ba = 8
	bb = a9<<(uint(ba)%32) | int32(uint32(a9)>>(uint(ba)%32))
	bc = E + 2
	goto I
J:
	G = 65536
	goto N
L:
	W = 0
	if base.B2i32(base.B2i32(e < g)&base.B2i32(W < e) == W)&(base.B2i32(e <= g)|base.B2i32(W <= e)) != 0 {
		r = q
		goto d
	}
	m.StepsLeft = b - 1
	ck = Fn14944(m, k, e, g)
	a = m.M
	b = m.StepsLeft
	l = ck
	goto c
M:
	m.StepsLeft = b - 1
	cl = Fn14944(m, k, e-X, g-X)
	a = m.M
	b = m.StepsLeft
	l = cl
	goto c
O:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(y) < uint32(bh-Z) {
		goto aa
	}
	bi = bh
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bi
	if p&8192 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	aa = 0
	s = aG
	H = x
ad:
	if s != 0 {
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bl = cr
af:
	bm = 0
	m.StepsLeft = b - 1
	I = Fn15136(m, l1, bl, bm, bm)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if base.B2i32(H == 0)|base.B2i32(I == 0) != 0 {
		goto e
	}
	if H != -1 {
		goto ag
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if cv == 0 {
		goto e
	}
	J = i
	ad = I
	br = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = int64(*(*int32)(unsafe.Add(a, uint32(ad))))
	bL = cN * base.I64_extend_i32_s(G)
	*(*int32)(unsafe.Add(a, uint32(J))) = cw + base.I32_wrap_i64(int64(uint64(bL+bL>>63+32768)>>16))
	bs = 4
	bt = br + 1
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if uint32(bt) < uint32(cx) {
		J = J + bs
		ad = ad + bs
		br = bt
		goto ah
	}
e:
	if aa != -1 {
		goto ai
	}
aj:
	bu = co - Z
	m.StepsLeft = b - 1
	Fn14912(m, h, I)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bu) < uint32(bw-bv) {
		goto ak
	}
	bx = bw
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bx
	goto P
aa:
	bi = Z + y
	goto ab
ac:
	bj = 0
	m.StepsLeft = b - 1
	bk = Fn15134(m, l1, c+4, bj, bj)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = bk
	s = cq
	H = bk
	goto ad
ae:
	bl = s
	goto af
ag:
	if s == 0 {
		goto e
	}
	ab = H
	ac = I
	bn = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if uint32(bo) < uint32(ct) {
		goto an
	}
ao:
	bq = bn - 1
	if bq != 0 {
		ab = ab + 2
		ac = ac + 4
		bn = bq
		goto am
	}
	goto e
an:
	bp = i + bo<<2
	cu = *(*int32)(unsafe.Add(a, uint32(bp)))
	cM = int64(*(*int32)(unsafe.Add(a, uint32(ac))))
	bK = cM * base.I64_extend_i32_s(G)
	*(*int32)(unsafe.Add(a, uint32(bp))) = cu + base.I32_wrap_i64(int64(uint64(bK+bK>>63+32768)>>16))
	goto ao
ai:
	m.StepsLeft = b - 1
	Fn14912(m, h, aa)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aj
ak:
	bx = bv + bu
	goto al
Q:
	L = i
	bB = bA
	t = bz
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = 512
	bD = 10
	*(*int32)(unsafe.Add(a, uint32(t))) = cA + (cB+bC)>>(uint(bD)%32)
	bE = 4
	bF = t + bE
	cC = *(*int32)(unsafe.Add(a, uint32(bF)))
	cD = *(*int32)(unsafe.Add(a, uint32(L+bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cC + (cD+bC)>>(uint(bD)%32)
	bG = 8
	ae = bB + 2
	if K&-2 != ae {
		L = L + bG
		bB = ae
		t = t + bG
		goto ap
	}
	if K&1 == 0 {
		goto h
	}
	bH = ae
	goto R
S:
	m.StepsLeft = b - 1
	Fn14912(m, h, x)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn16338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, aW, aX, f, aY, aZ, ae, q, a0, a1, a2, a3, a4, a5, a6 int32
	var af, J, ag, e, a7, K, r, a8, ah, s, a9, t, ba, L, N, ai int32
	var aj, u, bb, ak, O, bc, al, bd, am, be, bf, an, bg, n, g, h int32
	var ao, ap, bh, aq, ar, as, at, v, w, au, av, aw, x, y, k, ax int32
	var ay, P, az, o, i, aA, Q, z, R, l, bi, A, bj, aB, bk, B int32
	var bl, bm, bn, bo, bp, bq, aC, C, S, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, aD, bA, p, aE, aF, bB, D, d, aG, E, T, aH, aI, U int32
	var aJ, aK, bC, V, aL, F, W, aM, bD, aN, aO, aP, X, bE, bF, bG int32
	var aQ, bH, bI, G, bJ, bK, aR, bL, bM, aS, aT, bN, bO, bP, bQ, H int32
	var bR, bS, bT, bU, aU, aV, I, Y, bV, bW, bX, bY, bZ, b0, Z, aa int32
	var ab, b1, ac, ad, b2, b3, b4, b5 int32
	_, _, _, _ = be, bH, bT, bZ
	j = 0
	m.StepsLeft = a - 1
	c = Fn16096(m, l1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
h:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72])))
	q = -4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn16104(m, 2, c)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn16104(m, a3, c)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn16104(m, a5, c)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = 64
	if l2 <= af {
		goto l
	}
	J = l2
m:
	if 4096 <= J {
		goto n
	}
	ag = J
o:
	if l2 != 0 {
		goto p
	}
	e = 128
q:
	m.StepsLeft = a - 1
	Fn16104(m, e, c)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if uint32(l3-3) < 4294967294 {
		goto r
	}
	K = l3
s:
	if ae != 0 {
		goto t
	}
	r = K
u:
	m.StepsLeft = a - 1
	Fn16104(m, r, c)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = e - 1
	s = base.I32_div_s(ah+aZ, e)
	m.StepsLeft = a - 1
	Fn16104(m, s, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = base.I32_div_s(aY+ah, e)
	m.StepsLeft = a - 1
	Fn16104(m, t, c)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = r - 2
	switch L {
	case 0, 2:
		goto v
	default:
		n = 0
		g = j
		h = j
		ao = j
		ap = j
	}
w:
	m.StepsLeft = a - 1
	Fn16331(m, l0, c)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aq = 0
	if aq < t {
		goto x
	}
	ar = aq
y:
	as = 0
	if as < s {
		goto z
	}
	at = as
A:
	v = j
	w = j
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w != ar {
		goto C
	}
	switch r - 2 {
	case 0, 2:
		goto D
	default:
	}
E:
	if h == 0 {
		ac = n
		ad = g
		goto F
	}
	Z = n
	aa = g
	ab = h
d:
	m.StepsLeft = a - 1
	Fn4986(m, ab)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ac = Z
	ad = aa
F:
	if ad != 0 {
		goto G
	}
e:
	if ac == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4986(m, ac)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
f:
	m.G0 = f + 16
	b4 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	m.T0[b4].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto i
k:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[73]))))
	m.StepsLeft = a - 1
	Fn16103(m, a0, c)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = q + 1
	goto j
l:
	J = af
	goto m
n:
	ag = 4096
	goto o
p:
	e = ag
	goto q
r:
	K = 2
	goto s
t:
	r = K + 2
	goto u
v:
	N = 0
	if ae != 0 {
		goto H
	}
	ai = N
I:
	aj = e << (uint(ai) % 32) * e
	m.StepsLeft = a - 1
	u = Fn5047(m, aj, 1)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	ak = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_u(aj), float32(1.02))) + 12
	m.StepsLeft = a - 1
	O = Fn5047(m, ak, 1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if O == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	al = Fn16115(m, c)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	am = s * t
	m.StepsLeft = a - 1
	be = Fn16114(m, c, al+am<<3)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn5047(m, am<<6, 1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if an == 0 {
		Z = N
		aa = O
		ab = u
		goto d
	}
	n = an
	g = O
	h = u
	ao = ak
	ap = al
	goto w
H:
	ai = 2
	goto I
J:
	Z = N
	aa = 0
	ab = u
	goto d
x:
	ar = t
	goto y
z:
	at = s
	goto A
C:
	au = e * w
	av = au + e
	aw = 0
	x = aw
	y = aw
	k = v
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == at {
		v = k
		w = w + 1
		goto B
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if av < ax {
		goto L
	}
	ay = ax
M:
	P = e * y
	az = P + e
	o = 0
	i = au
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i < ay {
		goto O
	}
	switch L {
	case 0, 2:
		goto P
	default:
		H = k
	}
b:
	x = x + e<<2
	y = y + 1
	k = H
	goto K
L:
	ay = av
	goto M
O:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if az < aA {
		goto Q
	}
	Q = aA
R:
	switch L {
	case 0, 2:
		goto S
	default:
	}
	C = P
	S = x
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q <= C {
		aD = o
		goto g
	}
	br = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72])))
	if br != 0 {
		goto U
	}
	bw = *(*int32)(unsafe.Add(b, uint32(l0)))
	bx = *(*int32)(unsafe.Add(b, uint32(bw+i<<2)))
	by = int32(*(*uint8)(unsafe.Add(b, uint32(bx+C))))
	m.StepsLeft = a - 1
	Fn16103(m, by, c)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
V:
	C = C + 1
	S = S + 4
	goto T
Q:
	Q = az
	goto R
g:
	o = aD
	i = i + 1
	goto N
S:
	z = P
	R = x
	l = o
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q <= z {
		aD = l
		goto g
	}
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72])))
	if bi != 0 {
		goto X
	}
	bo = *(*int32)(unsafe.Add(b, uint32(l0)))
	bp = *(*int32)(unsafe.Add(b, uint32(bo+i<<2)))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(bp+z))))
	*(*uint8)(unsafe.Add(b, uint32(l+h))) = uint8(bq)
	aC = l + 1
Y:
	z = z + 1
	R = R + 4
	l = aC
	goto W
X:
	A = l + h
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[74])))
	aB = 2
	bk = *(*int32)(unsafe.Add(b, uint32(bj+i<<(uint(aB)%32))))
	B = *(*int32)(unsafe.Add(b, uint32(bk+R)))
	*(*uint8)(unsafe.Add(b, uint32(A+3))) = uint8(B)
	bl = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(A+aB))) = uint8(bl)
	bm = int32(uint32(B) >> 16)
	*(*uint8)(unsafe.Add(b, uint32(A+1))) = uint8(bm)
	bn = int32(uint32(B)>>24) & 127
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(bn)
	aC = l + 4
	goto Y
U:
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[74])))
	bt = *(*int32)(unsafe.Add(b, uint32(bs+i<<2)))
	bu = *(*int32)(unsafe.Add(b, uint32(bt+S)))
	m.StepsLeft = a - 1
	Fn16105(m, bu, c)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto V
P:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = ao
	bA = m.G0
	p = bA - 16
	m.G0 = p
	aE = 12
	aF = f + aE
	bB = *(*int32)(unsafe.Add(b, uint32(aF)))
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = bB
	D = m.G0
	d = D + -64
	m.G0 = d
	aG = -2
	E = p + aE
	T = 0
	if base.B2i32(E == T)|base.B2i32(h == T)&base.B2i32(o != T) != 0 {
		G = aG
		goto c
	}
	aH = *(*int32)(unsafe.Add(b, uint32(E)))
	if aH != 0 {
		goto Z
	}
	aI = 1
aa:
	if aI == 0 {
		G = aG
		goto c
	}
	U = 0
	*(*int32)(unsafe.Add(b, uint32(E))) = U
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = U
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = 0
	aJ = 8
	m.StepsLeft = a - 1
	aK = Fn13393(m, D+-56, -1, aJ, 15, aJ, U)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aK != 0 {
		G = aK
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = V
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = h
	aL = V
	F = o
	W = aH
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aL == 0 {
		goto ac
	}
	aM = W
ad:
	bD = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if bD == 0 {
		goto ae
	}
	if F != 0 {
		goto af
	}
	aN = 4
ag:
	aO = F
	aP = aN
ah:
	m.StepsLeft = a - 1
	X = Fn13397(m, D+-56, aP)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if X == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*int32)(unsafe.Add(b, uint32(E))) = bG - g
	if X != 1 {
		goto aj
	}
	aQ = 0
ak:
	m.StepsLeft = a - 1
	bH = Fn13394(m, D+-56)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = aQ
c:
	m.G0 = d - -64
	bJ = *(*int32)(unsafe.Add(b, uint32(p)+12))
	*(*int32)(unsafe.Add(b, uint32(aF))) = bJ
	m.G0 = p + 16
	if G != 0 {
		goto al
	}
	aR = n + k<<3
	m.StepsLeft = a - 1
	bL = Fn16115(m, c)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aR))) = bL
	aS = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(aR)+4)) = aS
	aT = k + 1
	m.StepsLeft = a - 1
	bN = Fn16112(m, g, aS, c)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 0 < bN {
		H = aT
		goto b
	}
	bP = *(*int32)(unsafe.Add(b, _consts[30]))
	*(*int32)(unsafe.Add(b, uint32(f))) = bP
	m.StepsLeft = a - 1
	Fn15760(m, 2, 8673816, f)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	H = aT
	goto b
Z:
	aI = g
	goto aa
ac:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = W
	aM = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = F
	aO = 0
	aP = 4
	goto ah
af:
	aN = 0
	goto ag
ai:
	bF = *(*int32)(unsafe.Add(b, uint32(d)+24))
	aL = bF
	F = aO
	W = aM
	goto ab
aj:
	aQ = X
	goto ak
al:
	m.StepsLeft = a - 1
	Fn15759(m, 8648448, 0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	H = k
	goto b
D:
	m.StepsLeft = a - 1
	bR = Fn16115(m, c)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bT = Fn16114(m, c, ap)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aU = 0
	if aU < v {
		goto am
	}
	aV = aU
an:
	I = n
	Y = aV
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y != 0 {
		goto ap
	}
	m.StepsLeft = a - 1
	bZ = Fn16114(m, c, bR)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto E
am:
	aV = v
	goto an
ap:
	bV = *(*int32)(unsafe.Add(b, uint32(I)))
	m.StepsLeft = a - 1
	Fn16105(m, bV, c)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, uint32(I+4)))
	m.StepsLeft = a - 1
	Fn16105(m, bX, c)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	I = I + 8
	Y = Y - 1
	goto ao
G:
	m.StepsLeft = a - 1
	Fn4986(m, ad)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aG, k, o, p, aH, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, R, q, aI, S, aJ, aK, aL, aM, aN, aO, aP, aQ, T, aR int32
	var aS, r, U, aT, aU, s, aV, aW, c, aX, d, dn, V, do, aY, dp int32
	var aZ, dq, a0, dr, a1, ds, a2, dt, a3, a4, a5, a6, W, X, t, e int32
	var a7, u, a8, v, w, x, a9, ba, bb, du, Y, bc, Z, bd, dv, aa int32
	var be, ab, ac, bf, bg, bh, bi, bj, bk, bl, bm, bn, dw, ad, bo, bp int32
	var bq, y, br, bs, dx, bt, l, bu, ae, dy, dz, dA, dB, dC, f, bv int32
	var z, A, B, bw, af, bx, by, bz, ag, bA, bB, bC, bD, ah, ai, bE int32
	var bF, bG, bH, bI, bJ, bK, aj, bL, bM, bN, bO, bP, C, bQ, bR, bS int32
	var bT, ak, bU, al, dD, dE, dF, dG, am, D, bV, bW, an, bX, bY, bZ int32
	var b0, b1, b2, b3, ao, b4, b5, b6, E, ap, b7, F, b8, b9, g, ca int32
	var h, dH, aq, dI, cb, dJ, cc, dK, cd, dL, ce, dM, cf, dN, cg, ch int32
	var ci, cj, ar, as, at, i, ck, G, cl, H, I, J, cm, cn, co, dO int32
	var au, cp, av, cq, dP, aw, cr, ax, ay, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, dQ, az, cB, cC, cD, K, cE, cF, dR, cG, n, dS, j, cH int32
	var L, N, O, cI, aA, cJ, cK, cL, aB, cM, cN, cO, cP, aC, aD, cQ int32
	var cR, cS, cT, cU, cV, cW, aE, cX, cY, cZ, c0, c1, P, c2, c3, c4 int32
	var c5, aF, c6, c7, c8, dT, dU, c9, da int32
	_, _, _, _, _, _, _, _ = db, df, dh, dl, dy, dA, dD, dF
	Q = 0
	aG = 2
	k = l5 + l4<<(uint(aG)%32)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = k + o<<(uint(aG)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l4 <= o {
		goto h
	}
	m.StepsLeft = b - 1
	dh = Fn16566(m, l5, l2, l4, aH, o)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dl = Fn16566(m, p, l2, l4, dj, dk)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
i:
	if l4 != 0 {
		goto j
	}
k:
	t = l1 - l4
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		l = Q
		goto b
	}
	a7 = l4 << 2
	u = l2 + a7
	a8 = 0
	if e != 1 {
		goto l
	}
	bj = u
	bk = u
	bl = k
	bm = a8
m:
	bn = *(*int32)(unsafe.Add(a, uint32(bl)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	ad = bn + dw
	bo = ad + bm
	*(*int32)(unsafe.Add(a, uint32(bj))) = bo
	bp = base.B2i32(uint32(ad) < uint32(bn)) | base.B2i32(uint32(bo) < uint32(ad))
n:
	if bp == 0 {
		l = Q
		goto b
	}
	if t < e {
		goto o
	}
	bq = t
p:
	y = l2 + (a7 + e<<2)
	br = bq - e + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = br - 1
	if bs == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	bt = dx + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt == 0 {
		y = y + 4
		br = bs
		goto q
	}
	l = Q
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 <= ae {
		goto s
	}
	m.StepsLeft = b - 1
	dA = Fn16566(m, l5, l3, l4, bu, ae)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
t:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = dC + l4
	if f == 0 {
		goto d
	}
	bv = 0
	if f != 1 {
		goto u
	}
	bI = l2
	bJ = l2
	bK = l5
	aj = bv
v:
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	bN = bL - bM
	*(*int32)(unsafe.Add(a, uint32(bI))) = bN - aj
	bO = base.B2i32(uint32(bL) < uint32(bM)) | base.B2i32(uint32(bN) < uint32(aj))
w:
	if bO == 0 {
		goto d
	}
	if l1 < f {
		goto x
	}
	bP = l1
y:
	C = l2 + f<<2
	bQ = bP ^ -1 + f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 1
	bS = bQ + bR
	if bS == 0 {
		ak = bR
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bT - 1
	if bT == 0 {
		C = C + 4
		bQ = bS
		goto z
	}
d:
	ak = 0
A:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 <= al {
		goto B
	}
	m.StepsLeft = b - 1
	dF = Fn16566(m, l5, l3, l4, bU, al)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
C:
	if l4 != 0 {
		goto D
	}
E:
	at = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == at {
		n = at
		goto c
	}
	ck = l4 << 2
	G = l3 + ck
	cl = 0
	if i != 1 {
		goto F
	}
	cw = G
	cx = G
	cy = k
	cz = cl
G:
	cA = *(*int32)(unsafe.Add(a, uint32(cy)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	az = cA + dQ
	cB = az + cz
	*(*int32)(unsafe.Add(a, uint32(cw))) = cB
	cC = base.B2i32(uint32(az) < uint32(cA)) | base.B2i32(uint32(cB) < uint32(az))
H:
	if cC == 0 {
		n = at
		goto c
	}
	if t < i {
		goto I
	}
	cD = t
J:
	K = l3 + (ck + i<<2)
	cE = cD - i + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = cE - 1
	if cF == 0 {
		n = 1
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	cG = dR + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG == 0 {
		K = K + 4
		cE = cF
		goto K
	}
	n = 0
c:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = dS + l4
	if j == 0 {
		goto e
	}
	cH = 0
	if j != 1 {
		goto L
	}
	cU = l3
	cV = l3
	cW = p
	aE = cH
M:
	cX = *(*int32)(unsafe.Add(a, uint32(cV)))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)))
	cZ = cX - cY
	*(*int32)(unsafe.Add(a, uint32(cU))) = cZ - aE
	c0 = base.B2i32(uint32(cX) < uint32(cY)) | base.B2i32(uint32(cZ) < uint32(aE))
N:
	if c0 == 0 {
		goto e
	}
	if l1 < j {
		goto O
	}
	c1 = l1
P:
	P = l3 + j<<2
	c2 = c1 ^ -1 + j
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c2 + c3
	if c4 == 0 {
		aF = c3
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c5 - 1
	if c5 == 0 {
		P = P + 4
		c2 = c4
		goto Q
	}
e:
	aF = 0
R:
	if base.B2i32(l == ak)&base.B2i32(aF == n) == 0 {
		goto S
	}
	c7 = l1 - 1
	c8 = c7 << 2
	dT = *(*int32)(unsafe.Add(a, uint32(l2+c8)))
	if dT != 0 {
		goto T
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3+c8)))
	if dU != 0 {
		goto U
	}
	c9 = c7
V:
	da = c9
W:
	m.StepsLeft = b
	return da
h:
	m.StepsLeft = b - 1
	db = Fn16566(m, l5, aH, o, l2, l4)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	df = Fn16566(m, p, dd, de, l2, l4)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = l4 - 1
	if q == 0 {
		goto X
	}
	aI = q & 7
	if aI == 0 {
		goto Y
	}
	S = l2
	aJ = aI
	aK = R
	aL = l5
	aM = q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	aN = 1
	aO = aM - aN
	aP = 4
	aQ = S + aP
	T = aL + aP
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = aJ - aN
	if aS != 0 {
		S = aQ
		aJ = aS
		aK = aR
		aL = T
		aM = aO
		goto Z
	}
	r = aQ
	U = aR
	aT = T
	aU = aO
aa:
	if uint32(l4-2) < 7 {
		W = r
		X = U
		goto f
	}
	s = 0
	aV = U
	aW = aU
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = r + s
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	aX = 4
	d = s + aT
	dn = *(*int32)(unsafe.Add(a, uint32(d+aX)))
	*(*int32)(unsafe.Add(a, uint32(c+aX))) = dn
	V = 8
	do = *(*int32)(unsafe.Add(a, uint32(d+V)))
	*(*int32)(unsafe.Add(a, uint32(c+V))) = do
	aY = 12
	dp = *(*int32)(unsafe.Add(a, uint32(d+aY)))
	*(*int32)(unsafe.Add(a, uint32(c+aY))) = dp
	aZ = 16
	dq = *(*int32)(unsafe.Add(a, uint32(d+aZ)))
	*(*int32)(unsafe.Add(a, uint32(c+aZ))) = dq
	a0 = 20
	dr = *(*int32)(unsafe.Add(a, uint32(d+a0)))
	*(*int32)(unsafe.Add(a, uint32(c+a0))) = dr
	a1 = 24
	ds = *(*int32)(unsafe.Add(a, uint32(d+a1)))
	*(*int32)(unsafe.Add(a, uint32(c+a1))) = ds
	a2 = 28
	dt = *(*int32)(unsafe.Add(a, uint32(d+a2)))
	*(*int32)(unsafe.Add(a, uint32(c+a2))) = dt
	a3 = 32
	a4 = s + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(d+a3)))
	a6 = aW - V
	if a6 != 0 {
		s = a4
		aV = a5
		aW = a6
		goto ab
	}
	W = r + a4
	X = a5
f:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto k
X:
	W = l2
	X = R
	goto f
Y:
	r = l2
	U = R
	aT = l5
	aU = q
	goto aa
l:
	v = u
	w = u
	x = k
	a9 = e & -2
	ba = a8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = bb + du
	bc = ba + Y
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	Z = 4
	bd = *(*int32)(unsafe.Add(a, uint32(x+Z)))
	dv = *(*int32)(unsafe.Add(a, uint32(w+Z)))
	aa = bd + dv
	be = aa + (base.B2i32(uint32(Y) < uint32(bb)) | base.B2i32(uint32(bc) < uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(v+Z))) = be
	ab = base.B2i32(uint32(aa) < uint32(bd)) | base.B2i32(uint32(be) < uint32(aa))
	ac = 8
	bf = v + ac
	bg = x + ac
	bh = w + ac
	bi = a9 - 2
	if bi != 0 {
		v = bf
		w = bh
		x = bg
		a9 = bi
		ba = ab
		goto ac
	}
	if e&1 == 0 {
		bp = ab
		goto n
	}
	bj = bf
	bk = bh
	bl = bg
	bm = ab
	goto m
o:
	bq = e
	goto p
r:
	l = 1
	goto b
s:
	m.StepsLeft = b - 1
	dy = Fn16566(m, l5, bu, ae, l3, l4)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto t
u:
	z = l2
	A = l2
	B = l5
	bw = f & -2
	af = bv
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = bx - by
	*(*int32)(unsafe.Add(a, uint32(z))) = bz - af
	ag = 4
	bA = *(*int32)(unsafe.Add(a, uint32(A+ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(B+ag)))
	bC = bA - bB
	bD = base.B2i32(uint32(bx) < uint32(by)) | base.B2i32(uint32(bz) < uint32(af))
	*(*int32)(unsafe.Add(a, uint32(z+ag))) = bC - bD
	ah = base.B2i32(uint32(bA) < uint32(bB)) | base.B2i32(uint32(bC) < uint32(bD))
	ai = 8
	bE = z + ai
	bF = B + ai
	bG = A + ai
	bH = bw - 2
	if bH != 0 {
		z = bE
		A = bG
		B = bF
		bw = bH
		af = ah
		goto ad
	}
	if f&1 == 0 {
		bO = ah
		goto w
	}
	bI = bE
	bJ = bG
	bK = bF
	aj = ah
	goto v
x:
	bP = f
	goto y
B:
	m.StepsLeft = b - 1
	dD = Fn16566(m, l5, bU, al, l3, l4)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto C
D:
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	D = l4 - 1
	if D == 0 {
		goto ae
	}
	bV = D & 7
	if bV == 0 {
		goto af
	}
	bW = l5
	an = l3
	bX = bV
	bY = am
	bZ = D
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	b0 = 1
	b1 = bZ - b0
	b2 = 4
	b3 = an + b2
	ao = bW + b2
	b4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b5 = bX - b0
	if b5 != 0 {
		bW = ao
		an = b3
		bX = b5
		bY = b4
		bZ = b1
		goto ag
	}
	b6 = ao
	E = b3
	ap = b4
	b7 = b1
ah:
	if uint32(l4-2) < 7 {
		ar = E
		as = ap
		goto g
	}
	F = 0
	b8 = ap
	b9 = b7
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = E + F
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	ca = 4
	h = b6 + F
	dH = *(*int32)(unsafe.Add(a, uint32(h+ca)))
	*(*int32)(unsafe.Add(a, uint32(g+ca))) = dH
	aq = 8
	dI = *(*int32)(unsafe.Add(a, uint32(h+aq)))
	*(*int32)(unsafe.Add(a, uint32(g+aq))) = dI
	cb = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(h+cb)))
	*(*int32)(unsafe.Add(a, uint32(g+cb))) = dJ
	cc = 16
	dK = *(*int32)(unsafe.Add(a, uint32(h+cc)))
	*(*int32)(unsafe.Add(a, uint32(g+cc))) = dK
	cd = 20
	dL = *(*int32)(unsafe.Add(a, uint32(h+cd)))
	*(*int32)(unsafe.Add(a, uint32(g+cd))) = dL
	ce = 24
	dM = *(*int32)(unsafe.Add(a, uint32(h+ce)))
	*(*int32)(unsafe.Add(a, uint32(g+ce))) = dM
	cf = 28
	dN = *(*int32)(unsafe.Add(a, uint32(h+cf)))
	*(*int32)(unsafe.Add(a, uint32(g+cf))) = dN
	cg = 32
	ch = F + cg
	ci = *(*int32)(unsafe.Add(a, uint32(h+cg)))
	cj = b9 - aq
	if cj != 0 {
		F = ch
		b8 = ci
		b9 = cj
		goto ai
	}
	ar = E + ch
	as = ci
g:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	goto E
ae:
	ar = l3
	as = am
	goto g
af:
	b6 = l5
	E = l3
	ap = am
	b7 = D
	goto ah
F:
	H = G
	I = G
	J = k
	cm = i & -2
	cn = cl
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	au = co + dO
	cp = cn + au
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	av = 4
	cq = *(*int32)(unsafe.Add(a, uint32(J+av)))
	dP = *(*int32)(unsafe.Add(a, uint32(I+av)))
	aw = cq + dP
	cr = aw + (base.B2i32(uint32(au) < uint32(co)) | base.B2i32(uint32(cp) < uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(H+av))) = cr
	ax = base.B2i32(uint32(aw) < uint32(cq)) | base.B2i32(uint32(cr) < uint32(aw))
	ay = 8
	cs = H + ay
	ct = J + ay
	cu = I + ay
	cv = cm - 2
	if cv != 0 {
		H = cs
		I = cu
		J = ct
		cm = cv
		cn = ax
		goto aj
	}
	if i&1 == 0 {
		cC = ax
		goto H
	}
	cw = cs
	cx = cu
	cy = ct
	cz = ax
	goto G
I:
	cD = i
	goto J
L:
	L = l3
	N = l3
	O = p
	cI = j & -2
	aA = cH
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	cL = cJ - cK
	*(*int32)(unsafe.Add(a, uint32(L))) = cL - aA
	aB = 4
	cM = *(*int32)(unsafe.Add(a, uint32(N+aB)))
	cN = *(*int32)(unsafe.Add(a, uint32(O+aB)))
	cO = cM - cN
	cP = base.B2i32(uint32(cJ) < uint32(cK)) | base.B2i32(uint32(cL) < uint32(aA))
	*(*int32)(unsafe.Add(a, uint32(L+aB))) = cO - cP
	aC = base.B2i32(uint32(cM) < uint32(cN)) | base.B2i32(uint32(cO) < uint32(cP))
	aD = 8
	cQ = L + aD
	cR = O + aD
	cS = N + aD
	cT = cI - 2
	if cT != 0 {
		L = cQ
		N = cS
		O = cR
		cI = cT
		aA = aC
		goto ak
	}
	if j&1 == 0 {
		c0 = aC
		goto N
	}
	cU = cQ
	cV = cS
	cW = cR
	aE = aC
	goto M
O:
	c1 = j
	goto P
S:
	c6 = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(l2+c6))) = l - ak
	*(*int32)(unsafe.Add(a, uint32(l3+c6))) = n - aF
	m.StepsLeft = b
	return l1 + 1
T:
	da = l1
	goto W
U:
	c9 = l1
	goto V
}
func Fn16764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, U, V, aP, g, G, W, X, Y, aQ, aR, u, v, aS, w, aT int32
	var H, Z, c, e, aU, h, I, l, p, aV, J, i, K, aW, aa, ab int32
	var ac, ad, aX, d, x, y, q, r, aY, ae, z, af, aZ, a0, A, L int32
	var B, C, N, ag, ah, ai, a1, O, a2, aj, n, ak, al, P, am, f int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, a3, a4, a5, Q, D, a6 int32
	var o, ax, ay, R, az, S, E, aA, aB, T, aC, F, aD, s, aE, a7 int32
	var aF, aG, a8, aH, aI, a9, ba, bb, bc, bd, be, aJ, bf, aK, bg, j int32
	var aL, aM, bh, aN, k, bi, bj, aO int32
	_ = a4
	t = 0
	U = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	V = l1 + 16
	m.StepsLeft = a - 1
	aP = Fn24556(m, V)
	b = m.M
	a = m.StepsLeft
	if U == aP {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn700(m, l3, 8650105, 0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	aO = -1
m:
	m.StepsLeft = a
	return aO
n:
	if base.B2i32(W != 48)|base.B2i32(uint32(G) < 2) != 0 {
		goto i
	}
	u = 0
	switch base.I32_rotl(l2, int32(31)) {
	case 0, 8:
		goto o
	case 1:
		goto p
	default:
		c = l2
		e = u
	case 4:
		goto q
	}
b:
	aU = m.G0
	h = aU - 16
	m.G0 = h
	if 37 <= c {
		goto r
	}
	I = 23130976
s:
	l = g + e + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l-1))))
	if base.B2i32(5 <= uint32(p-9))&base.B2i32(p != 32) == 0 {
		goto u
	}
	if p != 45 {
		goto v
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	J = aV
	i = l + 1
w:
	K = J & 255
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(I+K))))
	if c != 0 {
		goto x
	}
	aa = 10
y:
	if aa <= aW {
		goto z
	}
	if c != 0 {
		d = c
		x = K
		y = i
		goto f
	}
	if J&255 != 48 {
		goto A
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ac = ab & 223
	if ac == 88 {
		goto B
	}
	if ac != 66 {
		goto C
	}
	ad = 2
D:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	d = ad
	x = aX
	y = i + 2
f:
	q = y
	r = x
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(r-9) < 5 {
		goto j
	}
	switch r - 32 {
	case 0, 16:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto F
	default:
	}
	if r == 0 {
		goto G
	}
F:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 0
	ae = 1
	m.StepsLeft = a - 1
	z = Fn24556(m, q-ae)
	b = m.M
	a = m.StepsLeft
	af = z + ae
	if 32513 <= uint32(af) {
		goto H
	}
	A = h - (z+16)&-16
	m.G0 = A
	if z == 0 {
		n = A
		ak = A
		goto I
	}
	L = A
J:
	B = L
	C = r
	N = t
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(C == 32)|base.B2i32(uint32(C-9) < 5) == 0 {
		goto L
	}
	O = B
M:
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(q+N))))
	aj = N + 1
	if z != aj {
		B = O
		C = a2
		N = aj
		goto K
	}
	n = L
	ak = O
I:
	al = *(*int32)(unsafe.Add(b, uint32(d*20)+uint32(_consts[75])))
	P = 16
	am = int32(uint32(al) >> (uint(P) % 32))
	f = ak - n
	an = int32(uint32(f) >> (uint(P) % 32))
	ao = am * an
	ap = 65535
	aq = f & ap
	ar = am * aq
	as = al & ap
	at = ar + as*an + int32(uint32(as*aq)>>(uint(P)%32))
	if uint32(at) < uint32(ar) {
		goto N
	}
	au = ao
O:
	av = 2
	aw = int32(uint32(au+int32(uint32(at)>>16))>>(uint(av)%32))&134217727 + av
	a3 = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a3 < aw {
		goto P
	}
Q:
	Q = 0
	D = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	a6 = m.G0
	o = a6 - 656
	m.G0 = o
	if d&(d-1) == Q {
		goto R
	}
	if uint32(f) <= 1999 {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = 0
	aF = o + 16
	aG = o + 12
	a8 = *(*int32)(unsafe.Add(b, uint32(d*20)+uint32(_consts[76])))
	aH = base.I32_div_u_s(f, a8)
	aI = aH << 2
	m.StepsLeft = a - 1
	a9 = Fn16532(m, aG, aI+260)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn16634(m, aF, a9, aH+1, d)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bd = Fn16532(m, aG, aI+132)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn16746(m, D, n, f, aF+bb*20, bd)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if aK == 0 {
		j = aJ
		goto d
	}
	m.StepsLeft = a - 1
	Fn16533(m, aK)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = aJ
d:
	m.G0 = o + 656
	if p == 45 {
		goto T
	}
	aL = j
U:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = aL
	aM = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if aM == 0 {
		k = Q
		goto c
	}
	m.StepsLeft = a - 1
	Fn16533(m, aM)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	k = Q
c:
	m.G0 = h + 16
	if k != -1 {
		aO = t
		goto m
	}
	if l3 == 0 {
		goto V
	}
	m.StepsLeft = a - 1
	Fn700(m, l3, 8650105, 0)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
k:
	g = V
	G = U
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	X = W - 9
	if base.B2i32(23 < uint32(X))|base.B2i32(int32(1)<<(uint(X)%32)&8388639 == 0) != 0 {
		goto n
	}
	Y = 1
	g = g + Y
	G = G - Y
	goto W
l:
	m.StepsLeft = a - 1
	Fn4529(m, 8650098, 0)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
i:
	c = l2
	e = 0
	goto b
g:
	if H|32 != 98 {
		c = l2
		e = u
		goto b
	}
	Z = 2
	c = Z
	e = Z
	goto b
p:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	H = aT
	goto g
h:
	if w|32 == 111 {
		goto X
	}
	switch l2 {
	case 0, 2:
		H = w
		goto g
	default:
		c = l2
		e = u
		goto b
	}
q:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	w = aS
	goto h
o:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	if v|32 == 120 {
		goto Y
	}
	switch l2 {
	case 0:
		w = v
		goto h
	case 1:
		c = l2
		e = u
		goto b
	case 2:
		H = v
		goto g
	default:
	}
	if l2 != 8 {
		goto i
	}
	w = v
	goto h
Y:
	c = 16
	e = 2
	goto b
X:
	c = 8
	e = 2
	goto b
G:
	aN = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = aN
	k = aN
	goto c
Z:
	k = -1
	goto c
r:
	if 62 < uint32(c) {
		goto Z
	}
	I = 23131184
	goto s
u:
	l = l + 1
	goto t
v:
	J = p
	i = l
	goto w
x:
	aa = c
	goto y
z:
	k = -1
	goto c
A:
	d = 10
	x = K
	y = i
	goto f
B:
	ad = 16
	goto D
C:
	d = 8
	x = ab
	y = i + 1
	goto f
j:
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	q = q + 1
	r = aY
	goto E
H:
	m.StepsLeft = a - 1
	aZ = Fn16532(m, h+12, af)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	L = aZ
	goto J
L:
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(C+I))))
	if !(d <= ag) {
		*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(ag)
		O = B + 1
		goto M
	}
	ah = -1
	ai = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if ai == 0 {
		k = ah
		goto c
	}
	m.StepsLeft = a - 1
	Fn16533(m, ai)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = ah
	goto c
N:
	au = ao + 65536
	goto O
P:
	m.StepsLeft = a - 1
	a4 = Fn16525(m, l0, aw)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto Q
R:
	if f <= 0 {
		j = t
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(d*20)+uint32(_consts[77])))
	ay = 0
	R = n + f - 1
	az = ay
	S = ay
	E = t
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aB = int32(int64(aA<<(uint(S)%32)) | int64(az))
	T = ax + S
	if 32 <= T {
		goto ab
	}
	F = aB
	aD = T
	s = E
ac:
	aE = R - 1
	if uint32(n) <= uint32(aE) {
		R = aE
		az = F
		S = aD
		E = s
		goto aa
	}
	if F == 0 {
		j = s
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(D+s<<2))) = F
	j = s + 1
	goto d
ab:
	*(*int32)(unsafe.Add(b, uint32(D+E<<2))) = aB
	aC = T - 32
	F = int32(uint32(aA) >> (uint(ax-aC) % 32))
	aD = aC
	s = E + 1
	goto ac
S:
	m.StepsLeft = a - 1
	a7 = Fn16745(m, D, n, f, d)
	b = m.M
	a = m.StepsLeft
	j = a7
	goto d
T:
	aL = 0 - j
	goto U
V:
	m.StepsLeft = a - 1
	Fn4529(m, 8650098, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, aL, G, aM, H, i, aN, aO, aP, I, J, aQ, K, u, aR int32
	var aS, aT, aU, L, k, aV, v, aW, N, O, aX, aY, aZ, P, a0, a1 int32
	var d, j, f, a2, c, a3, w, a4, a5, Q, R, a6, S, T, U, V int32
	var x, y, a7, z, W, X, Y, a8, Z, aa, ab, ac, A, a9, ba, bb int32
	var bc, g, bd, be, bf, bg, ad, bh, ae, af, ag, ah, bi, bj, bk, bl int32
	var ai, aj, B, l, bm, ak, al, bn, bo, am, n, bp, an, ao, bq, o int32
	var br, ap, aq, bs, bt, bu, bv, ar, as, bw, at, bx, by, p, au, av int32
	var q, bz, aw, ax, bA, h, ay, bB, bC, az, bD, bE, r, aA, s, aB int32
	var aC, bF, aD, bG, t, aE, aF, aG, aH, aI, bH, C, bI, bJ, bK, bL int32
	var bM, bN, D, E, F, aJ, bO int32
	aK = m.G0
	e = aK - 32
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aL != 2 {
		goto l
	}
	H = 1
	i = l0 + 48
	m.StepsLeft = b - 1
	aN = Fn16774(m, i, e+28, H)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto m
	}
	v = l0 - -64
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW == 4 {
		goto n
	}
	O = 2
	m.StepsLeft = b - 1
	aX = Fn717(m, v, e+24, O)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	P = aZ
p:
	if P < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn16763(m, l1, e+20)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a3 < 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch Q {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if Q <= 0 {
		goto u
	}
	U = 1
v:
	V = U
w:
	x = V
d:
	if x < 0 {
		goto x
	}
	y = c + 36
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 23095920
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	m.StepsLeft = b - 1
	Fn16640(m, y, j, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	z = 0
y:
	W = c + 36
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	switch X {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if X <= 0 {
		goto B
	}
	ab = 1
C:
	ac = ab
D:
	A = ac
e:
	if 0 <= A {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn16595(m, c+36, f)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto F
	}
	g = ba
G:
	if 1 < uint32(g) {
		goto H
	}
	if g != 0 {
		goto I
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd <= 0 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = bg
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
f:
	m.StepsLeft = b - 1
	Fn16519(m, c+36)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN ^ (0 - z) + z
L:
	m.G0 = c + 48
g:
	m.G0 = e + 32
	m.StepsLeft = b
	return
b:
	aJ = 0
	m.StepsLeft = b - 1
	Fn693(m, E, D, aJ, aJ, F)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto g
l:
	G = 2
	m.StepsLeft = b - 1
	Fn692(m, G, G)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		D = 0
		E = 1
		F = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	D = 1
	E = H
	F = i
	goto b
m:
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	if aP != 0 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I == 10 {
		goto M
	}
	K = i
	u = I
N:
	switch u {
	case 0:
		L = 8620815
		goto i
	default:
	case 2:
		goto O
	case 3:
		goto P
	case 8:
		goto Q
	}
	m.StepsLeft = b - 1
	aU = Fn688(m, u)
	a = m.M
	b = m.StepsLeft
	k = aU
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, e+16)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto h
M:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	u = aQ
	goto N
i:
	k = L
	goto c
P:
	L = 8667609
	goto i
O:
	k = 8681756
	goto c
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	k = aT + 16
	goto c
n:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	P = N
	goto p
o:
	D = O
	E = 9
	F = v
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	m.StepsLeft = b - 1
	Fn700(m, 2, 8418868, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto g
r:
	w = c + 36
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 23095920
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b - 1
	Fn16639(m, w, j, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0 - a5
	z = f & 1
	goto y
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(f) < uint32(S) {
		V = 1
		goto w
	}
	if uint32(S) < uint32(f) {
		goto R
	}
	T = 0
S:
	x = T
	goto d
s:
	if f != 0 {
		goto T
	}
	R = 0
U:
	x = R
	goto d
T:
	R = -1
	goto U
R:
	T = -1
	goto S
u:
	U = -1
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto L
H:
	ae = c + 24
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 23095920
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	af = c + 12
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 23095920
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = ag + 2
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bi < ah {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aj = ai
	B = ai
W:
	*(*int64)(unsafe.Add(a, uint32(aj+ag<<2))) = 0
	l = B
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak == 0 {
		l = l + 4
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(B+al<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bn + al
	if g&1 != 0 {
		goto Y
	}
Z:
	o = int32(uint32(g) >> 1)
	m.StepsLeft = b - 1
	Fn16722(m, d, c+36, o, c+12)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = ap + 2
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs < aq {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = bv
ab:
	as = 2
	*(*int64)(unsafe.Add(a, uint32(ar+ap<<(uint(as)%32)))) = 0
	if g&as != 0 {
		goto ac
	}
ad:
	h = int32(uint32(g) >> 2)
	if h == 0 {
		goto j
	}
	ay = c + 12
	m.StepsLeft = b - 1
	Fn16722(m, ay, d, h, c+36)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bC != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn16526(m, c+24, c+12)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
af:
	if h == 1 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aA - h
	if uint32(aA) < uint32(h) {
		goto ag
	}
k:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(r+aC<<2-4)))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC - base.B2i32(bF == aD)
	m.StepsLeft = b - 1
	Fn16723(m, c+24, d, c+12, h-1, aD, c+36)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
j:
	t = c + 24
	aE = g - o&1431655765
	aF = 858993459
	aG = int32(uint32(aE)>>2)&aF + aE&aF
	aH = (int32(uint32(aG)>>4) + aG) & 252645135
	aI = int32(uint32(aH)>>8) + aH
	m.StepsLeft = b - 1
	Fn16663(m, t, t, g-(h+o+(int32(uint32(aI)>>16)+aI)&63))
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	C = c + 12
	m.StepsLeft = b - 1
	Fn16721(m, C, g)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16652(m, d, t, C)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16519(m, t)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16519(m, C)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto f
I:
	m.StepsLeft = b - 1
	Fn16639(m, d, c+36, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(f) < uint32(Z) {
		ac = 1
		goto D
	}
	if uint32(Z) < uint32(f) {
		goto ah
	}
	aa = 0
ai:
	A = aa
	goto e
z:
	if f != 0 {
		goto aj
	}
	Y = 0
ak:
	A = Y
	goto e
aj:
	Y = -1
	goto ak
ah:
	aa = -1
	goto ai
B:
	ab = -1
	goto C
E:
	g = f
	goto G
J:
	m.StepsLeft = b - 1
	be = Fn16525(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ad = be
	goto K
V:
	m.StepsLeft = b - 1
	bj = Fn16525(m, c+36, ah)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aj = bj
	B = bl
	goto W
Y:
	m.StepsLeft = b - 1
	Fn16526(m, c+24, c+36)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = am
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	an = bp + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an == 0 {
		n = n + 4
		goto al
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(am+ao<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bq + ao
	goto Z
aa:
	m.StepsLeft = b - 1
	bt = Fn16525(m, d, aq)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ar = bt
	goto ab
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bw != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn16526(m, c+24, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
an:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	av = o + au - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if uint32(av) < uint32(au) {
		goto ao
	}
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(p+ax<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bA + ax
	goto ad
am:
	at = c + 24
	m.StepsLeft = b - 1
	Fn16594(m, at, at, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto an
ao:
	q = p + 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = bz + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw == 0 {
		q = q + 4
		goto aq
	}
	goto ap
ae:
	az = c + 24
	m.StepsLeft = b - 1
	Fn16594(m, az, az, ay)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto af
ag:
	s = r + 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aB - 1
	if aB == 0 {
		s = s + 4
		goto ar
	}
	goto k
	goto k
}
func Fn16875(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, c, Y, Z, aa, ab, ac, n, ad, h, ae, o, af, p, ag, ah int32
	var ai, aj, ak, q, al, r, am, s, an, t, ao, u, ap, bV, bk, bW int32
	var bl, bm, bn, bX, bY, bo, bp, bq, v, aq, d, ar, as, at, au, av int32
	var i, aw, w, ax, x, ay, j, az, y, aA, z, aB, A, aC, B, aD int32
	var e, aE, C, aF, D, aG, aH, aI, aJ, aK, E, aL, F, aM, G, aN int32
	var H, aO, I, aP, k, aQ, f, aR, aS, aT, aU, aV, J, aW, K, aX int32
	var L, aY, N, aZ, O, a0, P, a1, l, a2, Q, a3, g, a4, R, a5 int32
	var S, a6, a7, a8, a9, ba, T, bb, U, bc, V, bd, W, be, X, bf int32
	var bg, br, bZ, b0, b1, bs, bt, bu, b2, b3, b4, bv, bw, bx, bh, by int32
	var b5, b6, b7, bz, bA, bB, b8, b9, ca, bC, bD, bE, bi, bF, cb, cc int32
	var cd, bG, bH, bI, bJ, ce, cf, cg, bK, bL, bM, bj, bN, ch, ci, cj int32
	var bO, bP, bQ, ck, cl, cm, bR, bS, bT int32
	bU = m.G0
	c = bU + -64
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn24721(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	ad = aa
	ae = -16
	af = ab
	ag = Z
	ai = ac
	ak = ac
	al = aa
	am = Z
	an = Y
	ao = Y
	ap = ab
	n = ad
	h = ae
	o = af
	p = ag
	ah = ai
	aj = ak
	q = al
	r = am
	s = an
	t = ao
	u = ap
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))))
			bk = 2
			bW = *(*int32)(unsafe.Add(a, uint32(c+bV<<(uint(bk)%32))))
			bl = bW + (n ^ o ^ p + ah)
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))))
			bn = 32
			bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
			bY = *(*int32)(unsafe.Add(a, uint32(c+bX<<(uint(bk)%32))))
			bo = bY + (aj + (q | (r ^ -1) ^ u)) + 1352829926
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))))
			bq = 10
			ad = o
			ae = h + 1
			af = int32(int64(bl<<(uint(bm)%32))+int64(s)) + int32(uint32(bl)>>(uint(bn-bm)%32))
			ag = base.I32_rotl(n, bq)
			ai = s
			ak = t
			al = u
			am = base.I32_rotl(q, bq)
			an = p
			ao = r
			ap = int32(int64(bo<<(uint(bp)%32))+int64(t)) + int32(uint32(bo)>>(uint(bn-bp)%32))
			n = ad
			h = ae
			o = af
			p = ag
			ah = ai
			aj = ak
			q = al
			r = am
			s = an
			t = ao
			u = ap
			continue
		}
		break
		break
	}
	aq = n
	ar = 16
	at = ah
	av = aj
	aw = q
	ax = s
	ay = t
	az = p
	aA = o
	aB = u
	aC = r
	v = aq
	d = ar
	as = at
	au = av
	i = aw
	w = ax
	x = ay
	j = az
	y = aA
	z = aB
	A = aC
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		bj = 2
		bN = int32(uint32(d)>>(uint(bj)%32)) & 1073741820
		ch = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[82])))
		ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))))
		cj = *(*int32)(unsafe.Add(a, uint32(c+ci<<(uint(bj)%32))))
		bO = ch + (cj + ((i^z)&A ^ i + au))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))))
		bQ = 32
		ck = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[85])))
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
		cm = *(*int32)(unsafe.Add(a, uint32(c+cl<<(uint(bj)%32))))
		bR = ck + (cm + ((v^j)&y ^ j + as))
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
		bT = 10
		aq = y
		ar = d + 1
		at = w
		av = x
		aw = z
		ax = j
		ay = A
		az = base.I32_rotl(v, bT)
		aA = int32(int64(bR<<(uint(bS)%32))+int64(w)) + int32(uint32(bR)>>(uint(bQ-bS)%32))
		aB = int32(int64(bO<<(uint(bP)%32))+int64(x)) + int32(uint32(bO)>>(uint(bQ-bP)%32))
		aC = base.I32_rotl(i, bT)
		v = aq
		d = ar
		as = at
		au = av
		i = aw
		w = ax
		x = ay
		j = az
		y = aA
		z = aB
		A = aC
		continue
		break
	}
	aD = v
	aE = 32
	aF = j
	aG = A
	aI = as
	aK = au
	aL = i
	aM = y
	aN = w
	aO = x
	aP = z
	B = aD
	e = aE
	C = aF
	D = aG
	aH = aI
	aJ = aK
	E = aL
	F = aM
	G = aN
	H = aO
	I = aP
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		bi = 2
		bF = int32(uint32(e)>>(uint(bi)%32)) & 1073741820
		cb = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[82])))
		cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))))
		cd = *(*int32)(unsafe.Add(a, uint32(c+cc<<(uint(bi)%32))))
		bG = -1
		bH = cb + (cd + (I | (E ^ bG) ^ D + aJ))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))))
		bJ = 32
		ce = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[85])))
		cf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))))
		cg = *(*int32)(unsafe.Add(a, uint32(c+cf<<(uint(bi)%32))))
		bK = ce + (cg + (F | (B ^ bG) ^ C + aH))
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))))
		bM = 10
		aD = F
		aE = e + 1
		aF = base.I32_rotl(B, bM)
		aG = base.I32_rotl(E, bM)
		aI = G
		aK = H
		aL = I
		aM = int32(int64(bK<<(uint(bL)%32))+int64(G)) + int32(uint32(bK)>>(uint(bJ-bL)%32))
		aN = C
		aO = D
		aP = int32(int64(bH<<(uint(bI)%32))+int64(H)) + int32(uint32(bH)>>(uint(bJ-bI)%32))
		B = aD
		e = aE
		C = aF
		D = aG
		aH = aI
		aJ = aK
		E = aL
		F = aM
		G = aN
		H = aO
		I = aP
		continue
		break
	}
	aQ = B
	aR = 48
	aT = aH
	aV = aJ
	aW = E
	aX = G
	aY = H
	aZ = C
	a0 = F
	a1 = I
	a2 = D
	k = aQ
	f = aR
	aS = aT
	aU = aV
	J = aW
	K = aX
	L = aY
	N = aZ
	O = a0
	P = a1
	l = a2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		bh = 2
		by = int32(uint32(f)>>(uint(bh)%32)) & 1073741820
		b5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[82])))
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))))
		b7 = *(*int32)(unsafe.Add(a, uint32(c+b6<<(uint(bh)%32))))
		bz = b5 + (b7 + ((l^J)&P ^ l + aU))
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
		bB = 32
		b8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
		b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
		ca = *(*int32)(unsafe.Add(a, uint32(c+b9<<(uint(bh)%32))))
		bC = b8 + (ca + ((k^O)&N ^ k + aS))
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
		bE = 10
		aQ = O
		aR = f + 1
		aT = K
		aV = L
		aW = P
		aX = N
		aY = l
		aZ = base.I32_rotl(k, bE)
		a0 = int32(int64(bC<<(uint(bD)%32))+int64(K)) + int32(uint32(bC)>>(uint(bB-bD)%32))
		a1 = int32(int64(bz<<(uint(bA)%32))+int64(L)) + int32(uint32(bz)>>(uint(bB-bA)%32))
		a2 = base.I32_rotl(J, bE)
		k = aQ
		f = aR
		aS = aT
		aU = aV
		J = aW
		K = aX
		L = aY
		N = aZ
		O = a0
		P = a1
		l = a2
		continue
		break
	}
	a3 = k
	a4 = 64
	a5 = l
	a6 = P
	a8 = aS
	ba = aU
	bb = J
	bc = O
	bd = K
	be = L
	bf = N
	Q = a3
	g = a4
	R = a5
	S = a6
	a7 = a8
	a9 = ba
	T = bb
	U = bc
	V = bd
	W = be
	X = bf
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 80 {
			bg = 2
			br = int32(uint32(g)>>(uint(bg)%32)) & 1073741820
			bZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
			b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))))
			b1 = *(*int32)(unsafe.Add(a, uint32(c+b0<<(uint(bg)%32))))
			bs = bZ + (b1 + (S ^ T ^ R + a9))
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))))
			bu = 32
			b2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[85])))
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))))
			b4 = *(*int32)(unsafe.Add(a, uint32(c+b3<<(uint(bg)%32))))
			bv = b2 + (b4 + (Q | (X ^ -1) ^ U + a7))
			bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))))
			bx = 10
			a3 = U
			a4 = g + 1
			a5 = base.I32_rotl(T, bx)
			a6 = int32(int64(bs<<(uint(bt)%32))+int64(W)) + int32(uint32(bs)>>(uint(bu-bt)%32))
			a8 = V
			ba = W
			bb = S
			bc = int32(int64(bv<<(uint(bw)%32))+int64(V)) + int32(uint32(bv)>>(uint(bu-bw)%32))
			bd = X
			be = R
			bf = base.I32_rotl(Q, bx)
			Q = a3
			g = a4
			R = a5
			S = a6
			a7 = a8
			a9 = ba
			T = bb
			U = bc
			V = bd
			W = be
			X = bf
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U + ac + T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + Y + S
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V + Z + a9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + aa + W
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + ab + R
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn16993(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, q, g, w, x, l, k, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, G, am, an, ao, H, d, y, z, n, I, h, ap int32
	var aq, ar, as, at, au, t, av, J, aw, K, ax, L, ay, N, O, az int32
	var aA, aB, P, e, A, B, o, i, aC, aD, aE, aF, Q, aG, aH, aI int32
	var C, aJ, R, aK, aL, aM, aN, aO, S, aP, aQ, f, D, E, p, j int32
	var aR, aS, aT, aU, aV, aW, r, aX, T, aY, u, aZ, F, a0, U, V int32
	var a1, v, W, a2, X, s, Y, a3, a4, a5 int32
	Z = m.G0
	c = Z - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn24721(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	q = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if q == 32 {
			break
		}
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		*(*int32)(unsafe.Add(a, uint32(c+128+q))) = a5
		q = q + 4
		continue
		break
	}
	g = -64
	w = c
	x = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			l = c + 128
			k = 2
			aa = *(*int32)(unsafe.Add(a, uint32(w)))
			ab = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))))
			ac = *(*int32)(unsafe.Add(a, uint32(ab<<(uint(k)%32)+l)))
			ad = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))))
			ae = *(*int32)(unsafe.Add(a, uint32(ad<<(uint(k)%32)+l)))
			af = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))))
			ag = *(*int32)(unsafe.Add(a, uint32(af<<(uint(k)%32)+l)))
			ah = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))))
			ai = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(k)%32)+l)))
			aj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[92]))))
			ak = *(*int32)(unsafe.Add(a, uint32(aj<<(uint(k)%32)+l)))
			al = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))))
			G = *(*int32)(unsafe.Add(a, uint32(al<<(uint(k)%32)+l)))
			am = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
			an = *(*int32)(unsafe.Add(a, uint32(am<<(uint(k)%32)+l)))
			ao = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))))
			H = *(*int32)(unsafe.Add(a, uint32(ao<<(uint(k)%32)+l)))
			*(*int32)(unsafe.Add(a, uint32(l+(x^-1)&7<<(uint(k)%32)))) = aa + base.I32_rotl(ac, int32(21)) + base.I32_rotl(ae&ag^(ai&ak^G&an)^G&H^H, int32(25))
			g = g + k
			w = w + 4
			x = x + 1
			continue
		}
		break
		break
	}
	d = -64
	y = 0
	z = 23193536
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			n = c + 128
			I = -1
			h = 2
			ap = *(*int32)(unsafe.Add(a, uint32(z)))
			aq = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
			ar = *(*int32)(unsafe.Add(a, uint32(c+aq<<(uint(h)%32))))
			as = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))))
			at = *(*int32)(unsafe.Add(a, uint32(as<<(uint(h)%32)+n)))
			au = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
			t = *(*int32)(unsafe.Add(a, uint32(au<<(uint(h)%32)+n)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))))
			J = *(*int32)(unsafe.Add(a, uint32(av<<(uint(h)%32)+n)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))))
			K = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(h)%32)+n)))
			ax = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))))
			L = *(*int32)(unsafe.Add(a, uint32(ax<<(uint(h)%32)+n)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))))
			N = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(h)%32)+n)))
			O = L & N
			az = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
			aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(h)%32)+n)))
			aB = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))))
			P = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(h)%32)+n)))
			*(*int32)(unsafe.Add(a, uint32(n+(y^I)&7<<(uint(h)%32)))) = ap + (ar + base.I32_rotl(at, int32(21))) + base.I32_rotl(t&(J&(K^I))^J&L^O&t^N&K^aA&t^P&t^O^P, int32(25))
			d = d + h
			y = y + 1
			z = z + 4
			continue
		}
		break
		break
	}
	e = -64
	A = 23193728
	B = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			o = c + 128
			i = 2
			aC = *(*int32)(unsafe.Add(a, uint32(A)))
			aD = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))))
			aE = *(*int32)(unsafe.Add(a, uint32(c+aD<<(uint(i)%32))))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+o)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))))
			aH = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+o)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))))
			C = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+o)))
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))))
			R = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+o)))
			aK = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[90]))))
			aL = *(*int32)(unsafe.Add(a, uint32(aK<<(uint(i)%32)+o)))
			aM = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))))
			aN = *(*int32)(unsafe.Add(a, uint32(aM<<(uint(i)%32)+o)))
			aO = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))))
			S = *(*int32)(unsafe.Add(a, uint32(aO<<(uint(i)%32)+o)))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))))
			aQ = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(i)%32)+o)))
			*(*int32)(unsafe.Add(a, uint32(o+(B^-1)&7<<(uint(i)%32)))) = aC + (aE + (base.I32_rotl(Q&aH^C&(Q&R)^aL&R^aN&C^S&C^S, int32(25)) + base.I32_rotl(aQ, int32(21))))
			e = e + i
			A = A + 4
			B = B + 1
			continue
		}
		break
		break
	}
	f = -64
	D = 0
	E = 23193920
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			p = c + 128
			j = 2
			aR = *(*int32)(unsafe.Add(a, uint32(E)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(j)%32))))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+p)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))))
			r = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+p)))
			aX = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))))
			T = *(*int32)(unsafe.Add(a, uint32(aX<<(uint(j)%32)+p)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))))
			u = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+p)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))))
			F = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(j)%32)+p)))
			a0 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
			U = *(*int32)(unsafe.Add(a, uint32(a0<<(uint(j)%32)+p)))
			V = U & r
			a1 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))))
			v = *(*int32)(unsafe.Add(a, uint32(a1<<(uint(j)%32)+p)))
			W = u & r
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))))
			X = *(*int32)(unsafe.Add(a, uint32(a2<<(uint(j)%32)+p)))
			*(*int32)(unsafe.Add(a, uint32(p+(D^-1)&7<<(uint(j)%32)))) = aR + (aT + base.I32_rotl(aV, int32(21))) + base.I32_rotl(r&T^u&(F&T)^V&F^U&u^v&W^v&F^v&u^v&r^X&r^V^W^X, int32(25))
			f = f + j
			D = D + 1
			E = E + 4
			continue
		}
		break
		break
	}
	s = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if s != 32 {
			Y = l0 + s
			a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
			a4 = *(*int32)(unsafe.Add(a, uint32(c+128+s)))
			*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + a4
			s = s + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn17724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aj, bp, l, bq, ak, al, n, w, br, am, q, bs, r, x, bt int32
	var N, O, an, y, ao, bu, P, ap, bv, bw, Q, R, aq, z, bx, ar int32
	var by, bz, as, at, bA, au, S, av, aw, T, ax, ay, U, V, bB, az int32
	var aA, aB, aC, W, aD, e, f, bC, aE, bD, aF, bE, aG, bF, aH, bG int32
	var aI, bH, aJ, bI, aK, bJ, aL, aM, aN, aO, X, A, aP, B, h, Y int32
	var Z, bK, bL, aQ, bM, aa, C, bN, ab, s, bO, aR, aS, d, aT, bP int32
	var o, bQ, bR, bS, bT, bU, bV, bW, D, aU, aV, aW, E, aX, ac, aY int32
	var bX, aZ, i, bY, bZ, a0, F, a1, t, u, a2, c, p, v, j, b0 int32
	var b1, b2, b3, b4, G, b5, a3, b6, a4, a5, ad, a6, a7, b7, ae, a8 int32
	var a9, b8, ba, b9, bb, ca, H, bc, bd, be, k, cb, cc, cd, ce, cf int32
	var I, cg, bf, ch, bg, bh, af, bi, bj, ci, ag, bk, bl, cj, bm, ck int32
	var bn, cl, J, ah, K, ai, cm, cn, co, bo, cp, cq, g, cr, cs, ct int32
	var cu int32
	_, _ = cr, ct
	L = l5
	if l2 == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj < l2 {
		goto p
	}
	at = aj
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at - l2
	if l4 != 0 {
		goto r
	}
s:
	if uint32(L) <= 1 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 1 < uint32(l4) {
		T = S
		goto u
	}
	av = S
	aw = S + 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	T = av
u:
	ax = l2 & 7
	if ax == 0 {
		goto w
	}
	ay = ax
	U = T
	V = l1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(bB)
	az = 2
	aA = U + az
	aB = V + az
	aC = ay - 1
	if aC != 0 {
		ay = aC
		U = aA
		V = aB
		goto x
	}
	W = aA
	aD = aB
y:
	if 7 <= uint32((l2-1)&2147483647) {
		goto z
	}
	aO = W
A:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
c:
	m.StepsLeft = b
	return 1
p:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = bq - ak
	n = al >> 1
	if n < -1 {
		goto k
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if w&16 == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = w & 2
	if am != 0 {
		goto B
	}
	q = br
C:
	if n == -1 {
		goto D
	}
	if n < q {
		goto E
	}
	an = q
F:
	y = an
G:
	if y <= 1023 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	ao = w | -32
I:
	bu = ao & 65519
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bu)
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = l2 + n
	bv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if bw&2 != 0 {
		goto J
	}
	Q = bv << 1
K:
	if Q < ap {
		goto L
	}
	R = Q
M:
	if R <= 256 {
		goto N
	}
	aq = R
O:
	m.StepsLeft = b - 1
	z = Fn17198(m, P, aq)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	if z == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z + al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + (bp - ak)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bz&2 != 0 {
		goto Q
	}
	as = by
R:
	at = as - n
	goto q
B:
	q = 29
	goto C
D:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if am != 0 {
		goto S
	}
	r = bs
T:
	if q <= 0 {
		O = r
		goto l
	}
	x = r
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if bt == 0 {
		O = x
		goto l
	}
	N = x + 2
	if uint32(N) < uint32(r+q<<1) {
		x = N
		goto U
	}
	O = N
l:
	y = (O - r) >> 1
	goto G
S:
	r = l + 6
	goto T
E:
	an = n
	goto F
H:
	ao = w&31 | y<<5
	goto I
J:
	Q = 58
	goto K
L:
	R = ap
	goto M
N:
	aq = 256
	goto O
d:
	m.StepsLeft = b
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	m.StepsLeft = b
	return 0
Q:
	as = 29
	goto R
V:
	X = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(l2 == X)|base.B2i32(A&64512 != 55296) != 0 {
		B = X
		h = A
		goto m
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aP&64512 != 56320 {
		B = X
		h = A
		goto m
	}
	B = 2
	h = A<<10 + aP - 56613888
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = Y - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if bK&64512 != 56320 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Z) <= uint32(bL) {
		goto b
	}
	aQ = Y - 4
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if bM&64512 != 55296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) <= uint32(bN) {
		E = aa
		goto e
	}
	ab = C - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ab
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if s&64512 != 56320 {
		d = s
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= uint32(bO) {
		d = s
		goto f
	}
	aR = C - 4
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if aS&64512 != 55296 {
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aR
	d = s + aS<<10 - 56613888
f:
	if d&-1024 == 55296 {
		E = aa
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if uint32(d) < uint32(bP) {
		E = aa
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(d) <= 65535 {
		goto W
	}
	if uint32(d) <= 1114111 {
		goto X
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	D = bW - 1
g:
	aU = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+D<<(uint(aU)%32)))))
	if 64511 < uint32(aV) {
		goto Y
	}
	aW = 0
Z:
	E = aW
e:
	if uint32(l4) < uint32(E&255) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(h) < 65536 {
		goto aa
	}
	ac = 2
ab:
	aY = ac << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX + aY
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = aX
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = aZ - 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(i+aY))) = uint16(bY)
	if i != bX {
		aZ = i
		goto ac
	}
	if 65535 < uint32(h) {
		goto ad
	}
	a0 = h
ae:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a0)
	if uint32(l4) <= 1 {
		goto af
	}
ag:
	if l2 <= B {
		goto c
	}
	F = B
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 1
	t = F + a1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1+F<<(uint(a1)%32)))))
	if u&64512 != 55296 {
		c = u
		p = t
		goto h
	}
	if l2 == t {
		c = u
		p = t
		goto h
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+t<<1))))
	if a2&64512 != 56320 {
		c = u
		p = t
		goto h
	}
	c = u<<10 + a2 - 56613888
	p = F + 2
h:
	if l2 <= p {
		g = L
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto ai
	}
	if c&-1024 == 55296 {
		K = 1
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(c) <= 65535 {
		goto aj
	}
	if uint32(c) <= 1114111 {
		goto ak
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = cl - 1
i:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(cb+J<<1))))
	if uint32(ah) < 64512 {
		K = ah
		goto n
	}
	g = int32(uint32(ah) >> 1)
a:
	if uint32(c) <= 65535 {
		goto al
	}
	m.StepsLeft = b - 1
	ct = Fn17723(m, l0, c, g&255, l6)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
o:
	if p < l2 {
		F = p
		goto ah
	}
	goto c
r:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(l4) < uint32(bA) {
		goto V
	}
	goto s
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = au
	aw = au + l2<<1
	goto v
w:
	W = T
	aD = l1
	goto y
z:
	e = W
	f = aD
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bC)
	aE = 2
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f+aE))))
	*(*uint16)(unsafe.Add(a, uint32(e+aE))) = uint16(bD)
	aF = 4
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(f+aF))))
	*(*uint16)(unsafe.Add(a, uint32(e+aF))) = uint16(bE)
	aG = 6
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(f+aG))))
	*(*uint16)(unsafe.Add(a, uint32(e+aG))) = uint16(bF)
	aH = 8
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f+aH))))
	*(*uint16)(unsafe.Add(a, uint32(e+aH))) = uint16(bG)
	aI = 10
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(f+aI))))
	*(*uint16)(unsafe.Add(a, uint32(e+aI))) = uint16(bH)
	aJ = 12
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(f+aJ))))
	*(*uint16)(unsafe.Add(a, uint32(e+aJ))) = uint16(bI)
	aK = 14
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+aK))))
	*(*uint16)(unsafe.Add(a, uint32(e+aK))) = uint16(bJ)
	aL = 16
	aM = e + aL
	aN = f + aL
	if aN != l1+l2<<1 {
		e = aM
		f = aN
		goto am
	}
	aO = aM
	goto A
W:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR+int32(uint32(d)>>5)&134217726))))
	D = bS + d&63
	goto g
X:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if !(bT <= d) {
		m.StepsLeft = b - 1
		bV = Fn17628(m, o, d)
		a = m.M
		b = m.StepsLeft
		D = bV
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	D = bU - 2
	goto g
Y:
	aW = int32(uint32(aV) >> (uint(aU) % 32))
	goto Z
aa:
	ac = 1
	goto ab
ad:
	bZ = h&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(i+2))) = uint16(bZ)
	a0 = int32(uint32(h)>>10) - 10304
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + ac<<1
	goto ag
ai:
	j = *(*int32)(unsafe.Add(a, uint32(v)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(c) <= 65535 {
		goto an
	}
	if uint32(c) <= 1114111 {
		goto ao
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	H = ca - 1
j:
	bc = 1
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b0+H<<(uint(bc)%32)))))
	if 64511 < uint32(bd) {
		goto ap
	}
	be = 0
aq:
	g = be
	goto a
an:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>5)&134217726))))
	H = b2 + c&63
	goto j
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b3 <= c {
		goto ar
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if b5 != 0 {
		goto as
	}
	a3 = 2040
at:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(G+c>>14<<1+a3))))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(G+int32(uint32(c)>>8)&62+b6<<1))))
	a5 = a4 & 65535
	ad = int32(uint32(c) >> 4)
	a6 = ad & 31
	if 0 <= a4 {
		goto au
	}
	ae = 1
	a8 = 2
	a9 = G + a5&32767<<(uint(ae)%32) + ad&24<<(uint(ae)%32) + int32(uint32(a6)>>(uint(a8)%32))&6
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = ad & 7 << (uint(ae) % 32)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a9+ba)+2)))
	bb = b8<<(uint(ba+a8)%32)&196608 | b9
av:
	H = bb + c&15
	goto j
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	H = b4 - 2
	goto j
as:
	a3 = 128
	goto at
au:
	a7 = 1
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(G+a6<<(uint(a7)%32)+a5<<(uint(a7)%32)))))
	bb = b7
	goto av
ap:
	be = int32(uint32(bd) >> (uint(bc) % 32))
	goto aq
n:
	ai = 0
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	if uint32(K) < uint32(cm) {
		g = ai
		goto a
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+22)))
	if uint32(cn) <= uint32(K) {
		g = ai
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bo = co + K&65534
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cp&128 == 0 {
		g = ai
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bo-2))))
	g = cq
	goto a
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc+int32(uint32(c)>>5)&134217726))))
	J = cd + c&63
	goto i
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ce <= c {
		goto aw
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if cg != 0 {
		goto ax
	}
	bf = 2040
ay:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(I+c>>14<<1+bf))))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(c)>>8)&62+ch<<1))))
	bh = bg & 65535
	af = int32(uint32(c) >> 4)
	bi = af & 31
	if 0 <= bg {
		goto az
	}
	ag = 1
	bk = 2
	bl = I + bh&32767<<(uint(ag)%32) + af&24<<(uint(ag)%32) + int32(uint32(bi)>>(uint(bk)%32))&6
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	bm = af & 7 << (uint(ag) % 32)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bl+bm)+2)))
	bn = cj<<(uint(bm+bk)%32)&196608 | ck
aA:
	J = bn + c&15
	goto i
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = cf - 2
	goto i
ax:
	bf = 128
	goto ay
az:
	bj = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(I+bi<<(uint(bj)%32)+bh<<(uint(bj)%32)))))
	bn = ci
	goto aA
al:
	m.StepsLeft = b - 1
	cr = Fn17725(m, l0, c, g&255, l6)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	goto o
	goto o
}
func Fn18467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var n, g, v, Q, w, x, R, be, y, S, T, U, V, W, X, c int32
	var d, Y, bf, Z, bg, aa, bh, ab, bi, ac, bj, ad, bk, ae, bl, af int32
	var bm, o, ag, bn, bo, bp, bq, ah, p, q, ai, aj, ak, z, al, br int32
	var A, am, bs, bt, h, an, ao, bu, ap, aq, bv, ar, as, bw, at, au int32
	var bx, av, r, aw, ax, ay, az, aA, aB, B, aC, by, aD, C, aE, aF int32
	var aG, aH, j, D, aI, k, l, E, aJ, aK, aL, i, aM, aN, aO, F int32
	var aP, G, H, bz, aQ, aR, aS, aT, aU, aV, s, e, f, aW, bA, aX int32
	var bB, aY, bC, aZ, bD, a0, bE, a1, bF, a2, bG, t, bH, a3, a4, bI int32
	var I, bJ, a5, J, bK, u, a6, a7, a8, bL, a9, bM, bN, K, ba, L int32
	var N, bb, O, bO, P, bc, bd, bP, bQ, bR int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = l3 - n
	if g <= 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp + g
	bq = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bq | 2048
	ah = 1
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p <= ah {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	if n < 0 {
		goto b
	}
	q = ah
i:
	if g == 1 {
		j = l2
		D = q
		aI = 0
		goto j
	}
	ai = l3 + (n ^ -1)
	aj = 3
	ak = ai & aj
	if uint32(aj) <= uint32(g-2) {
		goto k
	}
	az = l2
	aA = q
l:
	aB = ak
	B = az
	aC = aA
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if by != 0 {
		goto n
	}
	C = aC
o:
	aE = 1
	aF = aB - aE
	if aF != 0 {
		aB = aF
		B = B + aE
		aC = C
		goto m
	}
	aG = C
p:
	aH = g - 1
	j = l2 + aH
	D = aG
	aI = aH
j:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g - aI
	E = l - 1
	if E == 0 {
		goto q
	}
	a4 = E << 2
	bI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[99])))
	I = int32(uint32(bI*int32(uint32(k)>>(uint(E)%32))) >> 17)
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[100])))
	if k != I*bJ {
		goto r
	}
	a5 = D
s:
	J = int32(uint32(I*6554) >> 16)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I+J*-10)+uint32(_consts[101]))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a5 + bK
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	a6 = 1 - l
	if u-a6 <= 0 {
		goto a
	}
	a7 = 1
	a8 = 2
	bL = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(a8)%32))+uint32(_consts[100])))
	a9 = l << (uint(a8) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[100])))
	bN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[99])))
	K = j + a7
	ba = J
	L = l0 + 9
	N = u - a7
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	O = int32(uint32(int32(uint32(bb)>>(uint(l)%32))*bN) >> 17)
	bO = ba + (bb-O*bM)*bL
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bO)
	if N <= 0 {
		goto a
	}
	P = 1
	bc = L + P
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(O)
	bd = N - P
	if 0 < l+bd {
		K = K + P
		ba = O
		L = bc
		N = bd
		goto t
	}
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bQ == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bR | 32
d:
	m.StepsLeft = b
	return
g:
	v = l0 + 9
	if l2 != v {
		goto u
	}
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bn == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bo | 2080
	m.StepsLeft = b
	return
u:
	if l3 <= 0 {
		goto e
	}
	Q = l3 & 7
	if Q == 0 {
		goto w
	}
	w = l2
	x = v
	R = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(be)
	y = 1
	S = w + y
	T = x + y
	U = R - y
	if U != 0 {
		w = S
		x = T
		R = U
		goto x
	}
	V = S
	W = T
	X = l3 & -8
y:
	if uint32(l3) < 8 {
		goto e
	}
	c = V
	d = W
	Y = X + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bf)
	Z = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+Z))))
	*(*uint8)(unsafe.Add(a, uint32(d+Z))) = uint8(bg)
	aa = 2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+aa))))
	*(*uint8)(unsafe.Add(a, uint32(d+aa))) = uint8(bh)
	ab = 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab))))
	*(*uint8)(unsafe.Add(a, uint32(d+ab))) = uint8(bi)
	ac = 4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ac))))
	*(*uint8)(unsafe.Add(a, uint32(d+ac))) = uint8(bj)
	ad = 5
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	*(*uint8)(unsafe.Add(a, uint32(d+ad))) = uint8(bk)
	ae = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	*(*uint8)(unsafe.Add(a, uint32(d+ae))) = uint8(bl)
	af = 7
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	*(*uint8)(unsafe.Add(a, uint32(d+af))) = uint8(bm)
	o = 8
	ag = Y - o
	if o < ag {
		c = c + o
		d = d + o
		Y = ag
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	goto v
w:
	V = l2
	W = v
	X = l3
	goto y
k:
	h = l2
	an = q
	ao = ai & -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bu != 0 {
		goto B
	}
	aq = an
C:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if bv != 0 {
		goto D
	}
	as = aq
E:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if bw != 0 {
		goto F
	}
	au = as
G:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if bx != 0 {
		goto H
	}
	r = au
I:
	aw = 4
	ax = h + aw
	ay = ao - aw
	if ay != 0 {
		h = ax
		an = r
		ao = ay
		goto A
	}
	if ak == 0 {
		aG = r
		goto p
	}
	az = ax
	aA = r
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bt)
	m.StepsLeft = b
	return
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bs | 32
	goto f
J:
	if p == 1 {
		goto b
	}
	if 0 < l3 {
		goto K
	}
L:
	if p == 0 {
		goto f
	}
	goto b
h:
	if n < 0 {
		goto J
	}
	q = p
	goto i
K:
	z = l2
	al = l3 + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br != 0 {
		goto N
	}
	A = 1
	am = al - A
	if A < am {
		z = z + A
		al = am
		goto M
	}
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
B:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	aq = ap
	goto C
D:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	as = ar
	goto E
F:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = at
	au = at
	goto G
H:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	r = av
	goto I
n:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD
	C = aD
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bP)
	goto a
q:
	if 5 <= uint32(k) {
		goto O
	}
	if k == 0 {
		goto P
	}
	aL = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL
P:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	aM = l0 + 9
	aN = i & 7
	if aN == 0 {
		goto R
	}
	aO = j
	F = aM
	aP = aN
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = aO + G
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bz)
	aQ = F + G
	aR = aP - G
	if aR != 0 {
		aO = H
		F = aQ
		aP = aR
		goto S
	}
	aS = H
	aT = aQ
	aU = i & -8
T:
	if uint32(i) < 8 {
		goto a
	}
	aV = aU + 8
	s = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aT + s
	f = aS + s
	aW = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f+aW))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bA)
	aX = 2
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+aX))))
	*(*uint8)(unsafe.Add(a, uint32(e+aW))) = uint8(bB)
	aY = 3
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+aX))) = uint8(bC)
	aZ = 4
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(e+aY))) = uint8(bD)
	a0 = 5
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	*(*uint8)(unsafe.Add(a, uint32(e+aZ))) = uint8(bE)
	a1 = 6
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	*(*uint8)(unsafe.Add(a, uint32(e+a0))) = uint8(bF)
	a2 = 7
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f+a2))))
	*(*uint8)(unsafe.Add(a, uint32(e+a1))) = uint8(bG)
	t = 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	*(*uint8)(unsafe.Add(a, uint32(e+a2))) = uint8(bH)
	a3 = aV - t
	if t < a3 {
		aV = a3
		s = s + t
		goto U
	}
	goto a
O:
	aJ = 5
	if k != aJ {
		goto V
	}
	aK = D + aJ
W:
	aL = aK
	goto Q
V:
	aK = 7
	goto W
R:
	aS = j
	aT = aM
	aU = i
	goto T
r:
	a5 = 1
	goto s
}
func Fn19184(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, be, e, B, u, d, Q, q, aj, bf, bg, bh, bi, bj, R, S int32
	var T, C, k, l, f, r, g, bk, h, p, ak, bl, bm, al, bn, am int32
	var bo, bp, an, ao, bq, ap, br, bs, v, U, aq, bt, b, bu, V, ar int32
	var as, at, au, bv, av, w, aw, W, ax, X, o, ay, Y, Z, D, az int32
	var E, x, aA, bw, aB, bx, by, aC, bz, F, bA, aD, bB, bC, aE, bD int32
	var bE, bF, bG, bH, aF, bI, aG, bJ, aa, G, ab, aH, aI, aJ, ac, bK int32
	var bL, aK, bM, bN, aL, bO, bP, bQ, aM, aN, bR, ad, aO, aP, aQ, y int32
	var bS, aR, s, aS, aT, bT, ae, bU, aU, bV, aV, aW, aX, aY, bW, aZ int32
	var a0, a1, H, I, J, bX, bY, bZ, b0, b1, a2, j, n, i, t, a3 int32
	var b2, a4, b3, b4, af, ag, b5, a5, a6, b6, a7, K, b7, a8, ah, a9 int32
	var ba, b8, b9, ca, cb, ai, bb, bc, bd, z, L, N, O, P int32
	A = 0
	be = m.G0
	e = be - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Q = d + 48
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bf != 0 {
		goto u
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+36)))
	if base.B2i32(bg != 1)|base.B2i32(uint32(q) <= uint32(B)) != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bh) <= uint32(aj) {
		goto j
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+37)))
	R = bj
	S = A
	T = 2
k:
	C = T
	k = B
	l = R
	f = aj
	r = S
	g = u
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch C {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aR = 93
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aS = s - 33
	if base.B2i32(uint32(aR) < uint32((l+223)&254))|base.B2i32(uint32(aR) < uint32(aS&255)) == 0 {
		goto x
	}
	aZ = 65535
	if int32(1)<<(uint(s)%32)&134266880 != 0 {
		goto y
	}
	a0 = 0
z:
	if base.B2i32(uint32(aS&255) < 94)|a0 != 0 {
		H = aZ
		I = k
		J = l
		goto l
	}
	a1 = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	H = aZ
	I = a1
	J = l<<8 | s | 65536
l:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d)+52)))
	if bX < 2 {
		j = H
		n = I
		i = J
		t = r
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(bY)
	j = H
	n = I
	i = J
	t = r
d:
	if uint32(j) <= 65533 {
		goto A
	}
	if 65536 <= uint32(j) {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 256 <= uint32(i) {
		goto C
	}
	bb = 1
	bc = i
D:
	*(*uint8)(unsafe.Add(a, uint32(ai)+37)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(ai)+36)) = uint8(bb)
	if j == 65534 {
		goto E
	}
	bd = 12
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd
	z = n
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
m:
	m.G0 = e + 16
	m.StepsLeft = c
	return
u:
	R = A
	S = B
	T = 1
	goto k
j:
	R = A
	S = A
	T = 0
	goto k
f:
	C = 0
	k = L
	l = N
	f = O
	r = P
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	z = k
	goto e
H:
	if aP < 0 {
		goto I
	}
	a2 = p
J:
	j = a2
	n = y
	i = p
	t = h
	goto d
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+37)) = uint8(aP)
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0)+36)) = uint8(b1)
	z = y
	goto e
L:
	aP = base.I32_extend8_s(p)
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(aQ)
	y = h + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if bS == aQ {
		goto H
	}
	if uint32(q) <= uint32(y) {
		goto K
	}
	C = 2
	k = y
	l = p
	r = h
	goto h
M:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(ad)
	aO = h + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	j = p
	n = aO
	i = p
	t = h
	goto d
w:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	v = e + 8
	U = 0
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(q) <= uint32(aq) {
		goto c
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(g)+36)))
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = aq
	ar = bu
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = V + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(g)+36)))
	bv = au + as
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(au+(g+37)))) = uint8(at)
	av = int32(*(*int8)(unsafe.Add(a, uint32(at)+uint32(_consts[102]))))
	if av == 0 {
		E = U
		goto i
	}
	w = ar<<5 + av
	aw = 0
	W = 74
	ax = aw
	X = aw
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = (W + X) >> 1
	if ax == o {
		E = U
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[103])))
	if ay <= w {
		goto P
	}
	Y = o
	Z = X
Q:
	if Z != Y {
		W = Y
		ax = o
		X = Z
		goto O
	}
	E = U
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
R:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(g)+36)))
	if aa < 2 {
		goto c
	}
	G = base.I32_extend8_s(aa - bt)
	ab = base.I32_extend8_s(aa - 1)
	if ab <= G {
		goto S
	}
	aH = G - ab
	*(*uint8)(unsafe.Add(a, uint32(g)+254)) = uint8(aH)
	aI = 0
	aJ = aI - base.I32_extend8_s(aH)
	if aJ == aI {
		ac = G
		goto n
	}
	base.MemoryCopy(m, g+222, g+38, aJ)
	ac = G
n:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bL - ac
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bM != 0 {
		goto o
	}
	if aK <= 0 {
		goto T
	}
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = bQ
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bR)
	goto m
v:
	if uint32(q) <= uint32(k) {
		z = k
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = k
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bk) <= uint32(f) {
		goto G
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch p - 10 {
	case 0, 3:
		goto M
	default:
		goto L
	case 4:
		goto X
	case 5:
		goto Y
	case 17:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 1
	l = p
	r = h
	g = br
	goto h
Z:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bq)
	ap = h + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	j = 65535
	n = ap
	i = 14
	t = h
	goto d
aa:
	z = q
	goto e
p:
	ao = h + 1
	if ao != q {
		h = ao
		goto W
	}
	goto aa
X:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if bp == 0 {
		goto Z
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(an)
	goto p
Y:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(ak)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if bl == ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bm)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = 15
	*(*uint8)(unsafe.Add(a, uint32(al)+37)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(al)+256)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + am
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bo)+36)) = uint8(am)
	goto m
q:
	switch int32(1) {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[104]))))
	aA = base.I32_extend8_s(x)
	switch x - 1 {
	case 0, 1:
		goto ad
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto ae
	case 15:
		goto af
	default:
	}
	if x == 255 {
		goto b
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aF = 1
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<(uint(aF)%32))+uint32(_consts[105]))))
	if int32(uint32(bI)>>(uint(aA)%32))&aF == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(x)
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG <= 0 {
		goto ag
	}
	switch aG - 18 {
	case 0:
		goto R
	case 1:
		goto r
	default:
		goto c
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto q
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if D == 0 {
		goto c
	}
	if D == 255 {
		goto g
	}
	goto q
aj:
	E = w
	goto i
ak:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))))
	if uint32(D-1) < 2 {
		goto ah
	}
	if D != 255 {
		goto al
	}
	goto aj
P:
	if w <= ay {
		goto ak
	}
	Y = W
	Z = o
	goto Q
al:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(q) <= uint32(az) {
		goto ai
	}
	V = az
	ar = w
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 19
	goto r
ab:
	if o != 48 {
		goto b
	}
	goto a
ac:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))))
	switch F - 1 {
	case 0, 32:
		goto s
	case 1:
		goto am
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto an
	case 15:
		goto ao
	case 16:
		goto ap
	case 33:
		goto aq
	default:
	}
	if F == 255 {
		goto b
	}
an:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bG == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(F)
	goto a
ad:
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = 1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<(uint(aC)%32))+uint32(_consts[105]))))
	if int32(uint32(bz)>>(uint(aA)%32))&aC == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(x)
	goto a
af:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if bw == 0 {
		goto g
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if aB <= 1 {
		goto ar
	}
as:
	bx = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bx)
	goto a
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aB)
	goto as
aq:
	bF = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(bF)
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(F)
	goto a
am:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE == 0 {
		goto b
	}
	goto s
ap:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if bC == 0 {
		goto g
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if aE <= 1 {
		goto at
	}
au:
	bD = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bD)
	goto a
ao:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if bA == 0 {
		goto g
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if aD <= 1 {
		goto av
	}
aw:
	bB = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bB)
	goto a
av:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aD)
	goto aw
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aE)
	goto au
ag:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bJ)
	goto c
S:
	ac = ab
	goto n
o:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK <= 0 {
		L = aM
		N = l
		O = f
		P = r
		goto f
	}
	aN = aM
	goto V
T:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if bN == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+256)) = 2
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = bs + (bO - r)
	*(*uint8)(unsafe.Add(a, uint32(aL)+36)) = uint8(bP)
	goto U
x:
	aT = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+52)))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(Q+bT))))
	if 32 <= ae {
		goto ax
	}
	aU = 2
	bV = *(*int32)(unsafe.Add(a, uint32(d+ae<<(uint(aU)%32))))
	aV = l
	aW = aU
	aX = bV
	aY = s
ay:
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aV)
	m.StepsLeft = c - 1
	bW = Fn19108(m, aX, e+13, aW)
	a = m.M
	c = m.StepsLeft
	H = bW
	I = aT
	J = l<<8 | s
	goto l
ax:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(s)
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = ae + 96
	aW = 3
	aX = bU
	aY = l
	goto ay
y:
	a0 = base.B2i32(uint32(s) <= 31)
	goto z
I:
	a2 = 65535
	goto J
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a3 != 0 {
		goto az
	}
aA:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	L = n
	N = i
	O = f + 2
	P = t
	goto f
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(i) < 256 {
		goto aB
	}
	a4 = -2
aC:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(a3+(f-b2)<<1))) = a4 + n - b3
	goto aA
aB:
	a4 = -1
	goto aC
B:
	b4 = int32(uint32(j+67043328)>>10) - 10240
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(b4)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if af == 0 {
		goto aD
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(i) < 256 {
		goto aE
	}
	a6 = -2
aF:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = a6 + n - b6
	*(*int32)(unsafe.Add(a, uint32(af+(f-a5)<<1))) = a7
	K = f + 2
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(K) < uint32(b7) {
		goto aG
	}
	a8 = K
aH:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+65)))
	ba = 1
	b8 = a9 + ba
	*(*uint8)(unsafe.Add(a, uint32(ah)+65)) = uint8(b8)
	b9 = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ah+a9<<(uint(ba)%32)+116))) = uint16(b9)
	L = n
	N = i
	O = a8
	P = t
	goto f
t:
	L = n
	N = i
	O = f + 4
	P = t
	goto f
aG:
	cb = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(af+(K-a5)<<1))) = a7
	goto t
aI:
	ca = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(ca)
	goto t
aD:
	ag = f + 2
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ag) < uint32(b5) {
		goto aI
	}
	a8 = ag
	goto aH
aE:
	a6 = -1
	goto aF
C:
	*(*uint8)(unsafe.Add(a, uint32(ai)+38)) = uint8(i)
	bb = 2
	bc = int32(uint32(i) >> 8)
	goto D
E:
	bd = 10
	goto F
}
func Fn20463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, h, aS, c, aT, aU, aV, W, X, Y, aW, aX, g, aY, aZ int32
	var a0, a1, Z, a2, aa, ab, ac, y, z, k, A, a3, ad, a4, n, ae int32
	var a5, a6, af, a7, a8, ag, a9, ba, bb, bc, bd, be, ah, bf, B, bg int32
	var C, ai, aj, ak, D, E, F, al, am, bh, an, ao, ap, aq, p, G int32
	var ar, bi, bj, bk, bl, bm, as, at, bn, bo, au, bp, bq, br, bs, q int32
	var r, bt, d, av, bu, bv, bw, bx, by, bz, bA, aw, bB, ax, bC, bD int32
	var s, bE, ay, az, bF, bG, bH, bI, aA, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, aB, j, bR, bS, bT, bU, aC, bV, bW, aD, bX, bY, bZ, aE, b0 int32
	var b1, b2, b3, b4, b5, b6, H, b7, aF, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, aG, aH, aI, t, I, ch, ci, cj, ck, o, J, cl, cm, cn int32
	var i, co, aJ, u, e, l, K, cp, L, cq, cr, cs, v, ct, aK, aL int32
	var N, cu, cv, cw, w, cx, aM, aN, O, cy, cz, cA, x, cB, aO, cC int32
	var cD, cE, P, Q, aP, cF, cG, cH, R, S, cI, T, aQ, cJ, cK, U int32
	var cL, cM, V int32
	_, _, _, _, _, _, _, _, _ = bc, bn, bp, br, bz, bO, cd, cJ, cL
	f = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = m.G0
	c = aS - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	m.StepsLeft = b - 1
	Fn17177(m, l4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aU {
		V = f
		goto h
	}
	if l3 == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+208))
	X = l3 << 30 >> 31 & 3
	if l3&4 != 0 {
		goto s
	}
	Y = X
t:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+60))
	m.StepsLeft = b - 1
	g = m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, W, l1, l2, Y, l6)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aZ {
		V = f
		goto h
	}
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 23198628
	if g != 0 {
		goto u
	}
v:
	q = 0
	r = f
w:
	bt = m.G0
	d = bt - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 55444700
	av = 57648520
	bu = *(*int32)(unsafe.Add(a, _consts[108]))
	if bu != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, _consts[108]))
	if bv != 0 {
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bw == 0 {
		goto x
	}
y:
	by = *(*int32)(unsafe.Add(a, _consts[108]))
	if by != 0 {
		goto c
	}
	bz = 57644176
	bA = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = av
	*(*int32)(unsafe.Add(a, _consts[111])) = bA
	*(*int32)(unsafe.Add(a, _consts[108])) = av
c:
	aw = h + 368
	m.StepsLeft = b - 1
	Fn20318(m, aw, l1, l2, d, l6)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ax = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ax < bC {
		o = ax
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if s != 0 {
		goto z
	}
A:
	aA = 57648520
	bJ = *(*int32)(unsafe.Add(a, _consts[108]))
	if bJ != 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, _consts[108]))
	if bK != 0 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bL == 0 {
		goto B
	}
C:
	bN = *(*int32)(unsafe.Add(a, _consts[108]))
	if bN != 0 {
		goto e
	}
	bO = 57644176
	bP = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aA
	*(*int32)(unsafe.Add(a, _consts[111])) = bP
	*(*int32)(unsafe.Add(a, _consts[108])) = aA
e:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+400)))
	if bQ != 0 {
		goto f
	}
	aB = 0
	m.StepsLeft = b - 1
	j = Fn20518(m, 1, aB, aB, l6)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bS <= 0 {
		goto D
	}
	if j == 0 {
		goto f
	}
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < b5 {
		goto f
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+400)) = uint8(b6)
f:
	H = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if H < b7 {
		o = H
		goto d
	}
	aF = 57648520
	b8 = *(*int32)(unsafe.Add(a, _consts[108]))
	if b8 != 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[108]))
	if b9 != 0 {
		goto g
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ca == 0 {
		goto E
	}
F:
	cc = *(*int32)(unsafe.Add(a, _consts[108]))
	if cc != 0 {
		goto g
	}
	cd = 57644176
	ce = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aF
	*(*int32)(unsafe.Add(a, _consts[111])) = ce
	*(*int32)(unsafe.Add(a, _consts[108])) = aF
g:
	m.StepsLeft = b - 1
	Fn20318(m, aw, l1, l2, d, l6)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aH = 0
	if aH < cg {
		goto G
	}
	aI = aH
H:
	if aI == 0 {
		goto I
	}
	t = aG
J:
	m.StepsLeft = b - 1
	I = Fn17080(m, 4)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if I != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.StepsLeft = b - 1
	m.T0[cj].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 55444700
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		i = o
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = b - 1
	m.T0[cm].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	i = o
i:
	m.G0 = d + 16
	co = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < co {
		U = f
		goto j
	}
	if i != 0 {
		goto L
	}
	T = q
	aQ = r
M:
	if 0 < T {
		goto N
	}
k:
	U = T
j:
	m.StepsLeft = b - 1
	cL = Fn17194(m, c+80)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	V = U
h:
	m.G0 = c + 144
	m.StepsLeft = b
	return V
a:
	m.StepsLeft = b
	return 0
u:
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23198628
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Z == 0 {
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = a2
P:
	if aa <= 0 {
		goto Q
	}
	ac = 0
	y = ac
	z = ac
	k = f
	A = f
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ad = Fn17344(m, a3, k)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	n = a4
T:
	if y < n {
		goto U
	}
	aj = y
	ak = A
V:
	D = aj
	E = z
	F = ak
W:
	al = k + 1
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am == 0 {
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bh
Y:
	if al < an {
		y = D
		z = E
		k = al
		A = F
		goto R
	}
	ao = D
	ap = E
	aq = F
Z:
	p = ao
	G = aq
	ar = base.B2i32(ap&255 != 0)
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bl <= 0 {
		goto ab
	}
	au = f
ac:
	m.StepsLeft = b - 1
	bp = Fn17194(m, c+16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	U = au
	goto j
r:
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 23198628
	goto v
s:
	Y = X | 24
	goto t
O:
	aa = 0
	goto P
Q:
	ab = 0
	p = ab
	G = f
	ar = ab
	goto aa
S:
	n = 0
	goto T
U:
	ae = c + 80
	m.StepsLeft = b - 1
	a5 = Fn20397(m, g, k, ae)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto l
	}
	af = c + 16
	m.StepsLeft = b - 1
	a7 = Fn20398(m, g, k, af)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+208))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+404))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, ag, af, a9, ae)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
l:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ah = Fn17344(m, be, k)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto ad
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = bf
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bg {
		goto af
	}
	if base.I32_popcnt(B) != 1 {
		goto ag
	}
	C = 1
	switch base.I32_ctz(B) - C {
	case 0, 3:
		D = n
		E = C
		F = C
		goto W
	case 1, 4:
		goto ah
	default:
	}
ag:
	ai = 0
ai:
	aj = n
	ak = ai
	goto V
ad:
	B = 0
	goto ae
af:
	ao = n
	ap = z
	aq = A
	goto Z
ah:
	ai = 2
	goto ai
X:
	an = 0
	goto Y
aj:
	m.StepsLeft = b - 1
	br = Fn17194(m, c+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	q = p
	r = G
	goto w
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if as < 0 {
		goto ak
	}
	at = as >> 5
al:
	if (ar|base.B2i32(p != at-l2))&1 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bn = Fn17176(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	au = p
	goto ac
ak:
	at = bm
	goto al
x:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	bx = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(bx)
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ay < 0 {
		goto am
	}
	az = ay >> 5
an:
	if bD != az-l2 {
		goto ao
	}
ap:
	t = s
	goto J
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto A
am:
	az = bE
	goto an
ao:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+400)))
	if bF == 0 {
		goto aq
	}
	goto ap
B:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	bM = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(bM)
	goto C
D:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	m.StepsLeft = b - 1
	aC = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, l6)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bW {
		goto b
	}
	aD = aC
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn20450(m, h, aD)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	m.StepsLeft = b - 1
	aE = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, l6)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if b1 <= 0 {
		aD = aE
		goto ar
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	cb = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(cb)
	goto F
G:
	aI = aG
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 55444700
	i = H
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	o = I
	goto d
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		R = q
		S = r
		goto m
	}
	u = q
	e = 0
	l = aJ
	K = r
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e < cp {
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	R = u
	S = K
m:
	m.StepsLeft = b - 1
	Fn17095(m, i)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	T = R
	aQ = S
	goto M
at:
	L = 0
	if e < L {
		v = L
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cq <= e {
		v = L
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+e<<2)))
	v = cs
n:
	if v != 0 {
		goto au
	}
	aK = -1
av:
	if u <= aK {
		goto aw
	}
	P = u
	Q = K
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if aP != 0 {
		u = P
		e = e + 1
		l = aP
		K = Q
		goto as
	}
	R = P
	S = Q
	goto m
au:
	ct = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aK = ct
	goto av
aw:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	N = 0
	if e < N {
		w = N
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if cu <= e {
		w = N
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+e<<2)))
	w = cw
o:
	if w != 0 {
		goto ay
	}
	aM = -1
az:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	O = 0
	if e < O {
		x = O
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if cy <= e {
		x = O
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+e<<2)))
	x = cA
p:
	if x == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if aO == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	m.StepsLeft = b - 1
	Fn17187(m, c+80, 1, c+16, -1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cD
aA:
	P = aM
	Q = 0
	goto ax
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = cx
	goto az
q:
	m.StepsLeft = b - 1
	Fn17177(m, c+80)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aA
N:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aQ
	m.StepsLeft = b - 1
	cJ = Fn17176(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn20481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, A, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, B, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, r, aT, aU, C, aV, aW, k, aX, aY, D, aZ, E int32
	var F, G, a0, a1, a2, e, d, H, I, a3, a4, J, a5, K, g, a6 int32
	var s, a7, l, L, N, a8, a9, ba, bb, bc, bd, be, bf, O, P, bg int32
	var bh, Q, h, R, t, bi, n, S, T, bj, bk, bl, bm, bn, bo, bp int32
	var bq, U, V, br, bs, bt, bu, W, bv, X, Y, bw, bx, by, bz, bA int32
	var i, Z, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aa int32
	var bO, bP, j, ab, u, bQ, o, ac, ad, bR, bS, bT, bU, bV, bW, bX int32
	var ae, bY, bZ, b0, b1, b2, b3, f, b4, b5, b6, b7, p, b8, v, b9 int32
	var w, ca, af, ag, cb, ah, ai, cc, x, cd, aj, ak, ce, y, cf, z int32
	var cg, q, ch, ci, al int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = as, aG, aR, a0, ba, bc, bg, bl, bn, br, bw, by, bG, bU, b4, b6
	am = m.G0
	c = am - 16
	m.G0 = c
	if l5 != 0 {
		goto k
	}
l:
	switch l1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
c:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(bX) {
		goto d
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l2, l3, ae, c+8, c+4, c+12)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < b1 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = b2 + b3
	switch l1 {
	case 0, 1, 3, 5:
		goto u
	case 2, 4, 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	case 16:
		goto F
	default:
	}
b:
	if l5 == 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ci != 0 {
		goto G
	}
	al = 1
H:
	*(*int32)(unsafe.Add(a, uint32(l5))) = al
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return l4
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto l
m:
	bA = m.G0
	i = bA - 80
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 0
	Z = 57648556
	bB = *(*int32)(unsafe.Add(a, _consts[112]))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, _consts[112]))
	if bC != 0 {
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bD == 0 {
		goto I
	}
J:
	bF = *(*int32)(unsafe.Add(a, _consts[112]))
	if bF != 0 {
		goto e
	}
	bG = 57644176
	bH = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = Z
	*(*int32)(unsafe.Add(a, _consts[113])) = bH
	*(*int32)(unsafe.Add(a, _consts[112])) = Z
e:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if bI == 0 {
		goto K
	}
L:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if 0 < bL {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	m.StepsLeft = b - 1
	aa = Fn20302(m, l2)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aa == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	j = i + 12
	ab = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(j))) = 23198628
	u = *(*int32)(unsafe.Add(a, uint32(i+ab)))
	if u == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	o = Fn17121(m, u)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if o <= 1023 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	ad = ac | -32
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o + 1
R:
	bR = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	Fn20455(m, bS, j, l4)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bU = Fn17194(m, j)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bW
h:
	m.G0 = i + 80
	goto c
t:
	a2 = m.G0
	e = a2 - 400
	m.G0 = e
	d = e + 80
	H = e + 144
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	if H == I {
		goto S
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 128
T:
	m.StepsLeft = b - 1
	J = Fn20302(m, l2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if J != 0 {
		goto U
	}
V:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if O < 0 {
		goto W
	}
	P = O >> 5
X:
	if 0 < P {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 55445280
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	h = e + 16
	R = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(h))) = 23198628
	t = *(*int32)(unsafe.Add(a, uint32(e+R)))
	if t == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	n = Fn17121(m, t)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if n <= 1023 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	T = S | -32
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n + 1
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, Q, h, d)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bn = Fn17194(m, h)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if U < 0 {
		goto ad
	}
	V = U >> 5
ae:
	if 0 < V {
		goto af
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bt&1 != 0 {
		goto ag
	}
ah:
	W = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if X < W {
		goto ai
	}
	Y = X >> 5
aj:
	m.StepsLeft = b - 1
	bw = Fn17191(m, l4, W, Y, 55445312, 0, -1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	by = Fn17194(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.G0 = e + 400
	goto d
s:
	r = 0
	m.StepsLeft = b - 1
	aT = Fn17085(m, l2, 55445732, 55442828, r)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		k = r
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if C == 0 {
		k = r
		goto j
	}
	m.StepsLeft = b - 1
	aV = Fn20311(m, C)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = aV
j:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aX&1 != 0 {
		goto ak
	}
al:
	D = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if E < D {
		goto am
	}
	F = E >> 5
an:
	if k != 0 {
		goto ao
	}
	G = 55445224
ap:
	m.StepsLeft = b - 1
	a0 = Fn17191(m, l4, D, F, G, 0, -1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	aR = Fn17200(m, l4, l2+4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
q:
	m.StepsLeft = b - 1
	Fn20482(m, l0, l2, 16, 32, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn20482(m, l0, l2, 2, 4, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = 57648556
	aB = *(*int32)(unsafe.Add(a, _consts[112]))
	if aB != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[112]))
	if aC != 0 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aD == 0 {
		goto aq
	}
ar:
	aF = *(*int32)(unsafe.Add(a, _consts[112]))
	if aF != 0 {
		goto f
	}
	aG = 57644176
	aH = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = B
	*(*int32)(unsafe.Add(a, _consts[113])) = aH
	*(*int32)(unsafe.Add(a, _consts[112])) = B
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if aI == 0 {
		goto as
	}
at:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aL {
		goto au
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	m.StepsLeft = b - 1
	Fn20462(m, aN, l2, 4, l3, l4)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = 57648556
	an = *(*int32)(unsafe.Add(a, _consts[112]))
	if an != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[112]))
	if ao != 0 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ap == 0 {
		goto av
	}
aw:
	ar = *(*int32)(unsafe.Add(a, _consts[112]))
	if ar != 0 {
		goto g
	}
	as = 57644176
	at = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = A
	*(*int32)(unsafe.Add(a, _consts[113])) = at
	*(*int32)(unsafe.Add(a, _consts[112])) = A
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if au == 0 {
		goto ax
	}
ay:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ax {
		goto az
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	m.StepsLeft = b - 1
	Fn20462(m, az, l2, 2, l3, l4)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
av:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(aq)
	goto aw
ax:
	m.StepsLeft = b - 1
	av = Fn20458(m, l0+320, c+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+532)) = av
		goto ay
	}
a:
	m.StepsLeft = b
	return 0
az:
	m.StepsLeft = b - 1
	Fn17177(m, l4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
aq:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(aE)
	goto ar
as:
	m.StepsLeft = b - 1
	aJ = Fn20458(m, l0+320, c+12)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = aJ
	goto at
au:
	m.StepsLeft = b - 1
	Fn17177(m, l4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
ak:
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aY)
	goto al
am:
	F = aZ
	goto an
ao:
	G = k
	goto ap
S:
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a3)
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	g = e + 16
	a6 = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23198628
	s = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if s == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	l = Fn17121(m, s)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if l <= 1023 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	N = L | -32
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, K, g, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bc = Fn17194(m, g)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	goto V
aA:
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a7)
	goto aD
aB:
	N = L&31 | l<<5
	goto aC
W:
	P = bf
	goto X
Y:
	m.StepsLeft = b - 1
	bg = Fn17176(m, l4, d, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto i
Z:
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bi)
	goto ac
aa:
	T = S&31 | n<<5
	goto ab
ad:
	V = bq
	goto ae
af:
	m.StepsLeft = b - 1
	br = Fn17176(m, l4, d, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
ag:
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bu)
	goto ah
ai:
	Y = bv
	goto aj
I:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	bE = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(bE)
	goto J
K:
	m.StepsLeft = b - 1
	bJ = Fn20458(m, l0+320, i+76)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = bJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn17177(m, l4)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
N:
	m.StepsLeft = b - 1
	Fn17177(m, l4)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto h
O:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(bQ)
	goto R
P:
	ad = ac&31 | o<<5
	goto Q
F:
	q = 0
	m.StepsLeft = b - 1
	Fn20484(m, f, q, q, q, q, l4, c+12)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
E:
	z = 0
	m.StepsLeft = b - 1
	Fn20484(m, f, z, 1, z, z, l4, c+12)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
B:
	y = 0
	m.StepsLeft = b - 1
	Fn20484(m, f, 1, y, y, y, l4, c+12)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
A:
	aj = 1
	ak = 0
	m.StepsLeft = b - 1
	Fn20484(m, f, aj, aj, ak, ak, l4, c+12)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
D:
	x = 0
	m.StepsLeft = b - 1
	Fn20484(m, f, x, x, x, 1, l4, c+12)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
C:
	ah = 0
	ai = 1
	m.StepsLeft = b - 1
	Fn20484(m, f, ah, ai, ah, ai, l4, c+12)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
z:
	af = 1
	ag = 0
	m.StepsLeft = b - 1
	Fn20484(m, f, af, ag, ag, af, l4, c+12)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
y:
	w = 1
	m.StepsLeft = b - 1
	Fn20484(m, f, w, w, 0, w, l4, c+12)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
x:
	v = 1
	m.StepsLeft = b - 1
	Fn20484(m, f, v, 0, v, v, l4, c+12)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
w:
	p = 1
	m.StepsLeft = b - 1
	Fn20484(m, f, p, p, p, p, l4, c+12)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	b6 = Fn20483(m, l0, f, 1, l4, c+12)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	b4 = Fn20483(m, l0, f, 0, l4, c+12)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
G:
	al = 2
	goto H
}
func Fn20492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, aO, b, aP, f, aQ, C, D, Z, aR, aa, ab, ac, ad, ae, E int32
	var F, q, aS, c, aT, aU, G, v, aV, af, H, I, o, aW, J, ag int32
	var aX, ah, aY, ai, aj, K, ak, L, al, aZ, w, am, an, r, ao, N int32
	var a0, O, ap, a1, aq, ar, P, as, a2, at, g, h, i, s, au, av int32
	var aw, Q, x, a3, e, a4, ax, ay, R, a5, az, S, T, t, aA, a6 int32
	var aB, U, aC, y, aD, aE, u, aF, aG, aH, a7, aI, z, V, A, j int32
	var k, l, n, aJ, aK, aL, a8, aM, W, X, a9, ba, aN, B int32
	var bb, Y int64
	p = 0
	aO = m.G0
	b = aO - 32
	m.G0 = b
	if l2 != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < 0 {
		goto l
	}
	D = C >> 5
m:
	if D <= f {
		goto n
	}
	if uint32(D) <= uint32(f) {
		goto o
	}
	Z = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto p
	}
	aa = aR
q:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f<<(uint(Z)%32)+aa))))
	if ab&65503 == 90 {
		goto r
	}
	switch ab - 43 {
	case 0:
		ac = Z
		goto f
	default:
	case 2:
		goto s
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	B = p
d:
	m.G0 = b + 32
	m.StepsLeft = d
	return B
j:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aP)
	goto k
l:
	D = aQ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	B = p
	goto d
f:
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	ae = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55356824
	E = 0
	F = b + 20
	q = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aS = m.G0
	c = aS - 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	bb = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if G < E {
		goto t
	}
	v = G >> 5
u:
	if v <= q {
		g = E
		h = ad
		i = p
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G&2 != 0 {
		goto v
	}
	af = aV
w:
	H = q<<1 + af
	I = q
	o = p
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(I) < uint32(v) {
		goto y
	}
	J = 65535
z:
	if J == 58 {
		goto A
	}
	ai = o << 2
	aj = c + ai
	K = *(*int32)(unsafe.Add(a, uint32(aj)))
	if K == -1 {
		goto c
	}
	ak = J - 48
	if 10 <= uint32(ak&65535) {
		goto B
	}
	L = ak
C:
	if L < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = K + 1
	al = c + 16 + ai
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ*10 + L
	w = o + base.B2i32(0 < K)
g:
	am = I + 1
	if v <= am {
		goto c
	}
	an = 2
	if w <= an {
		H = H + an
		I = am
		o = w
		goto x
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 24 <= N {
		goto E
	}
	O = N * 3600000
	ap = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 != 2 {
		g = r
		h = ap
		i = O
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 59 < aq {
		g = r
		h = ap
		i = O
		goto a
	}
	ar = r + 3
	P = aq*60000 + O
	as = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 != 2 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 59 < at {
		goto G
	}
	g = r + 6
	h = 2
	i = at*1000 + P
a:
	if h < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g + q
	s = i
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if au == -1 {
		goto J
	}
	if au == -1 {
		X = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	aN = 0
K:
	B = aN
	goto d
s:
	ac = -1
	goto f
p:
	aa = l0 + 6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f + 1
	B = p
	goto d
t:
	v = aU
	goto u
v:
	af = l0 + 6
	goto w
y:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	J = aW
	goto z
A:
	if o == 0 {
		goto L
	}
	ah = c + o<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aY != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	w = o
	goto g
L:
	ag = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX != 0 {
		w = ag
		goto g
	}
	g = 0
	h = -1
	i = ag
	goto a
B:
	L = -1
	goto C
D:
	ao = 0
	g = ao
	h = -1
	i = ao
	goto a
E:
	a0 = base.I32_div_u_s(N, int32(10))
	g = 1
	h = 0
	i = a0 * 3600000
	goto a
F:
	g = ar
	h = as
	i = P
	goto a
G:
	g = ar
	h = as
	i = P
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = q
	s = 0
	goto I
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a9
	if l2 != 0 {
		goto M
	}
N:
	aN = X * ac
	goto K
J:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 3 < av-f {
		X = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 55356824
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	aw = 0
	Q = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a3 = m.G0
	e = a3 - 32
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ay = base.I32_extend16_s(ax)
	if ay < aw {
		goto O
	}
	R = ay >> 5
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax&2 != 0 {
		goto Q
	}
	az = a5
R:
	S = x<<1 + az
	T = e
	t = aw
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aA = t + x
	if base.B2i32(R <= aA)|base.B2i32(uint32(R) <= uint32(aA)) != 0 {
		y = t
		goto h
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aB = a6 - 48
	if 10 <= uint32(aB&65535) {
		goto T
	}
	U = aB
U:
	if U < 0 {
		y = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	aC = t + 1
	if aC != 6 {
		S = S + 2
		T = T + 4
		t = aC
		goto S
	}
	y = 6
h:
	if 0 < y {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = x
	aL = 0
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a8 != -1 {
		W = s
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM <= av {
		W = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	W = aL
i:
	X = W
	goto e
O:
	R = a4
	goto P
Q:
	az = l0 + 6
	goto R
T:
	U = -1
	goto U
Y:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = A + x
	aK = 60
	aL = ((k*aK+l)*aK + n) * 1000
	goto X
V:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = 10
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = aF + aG*u
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = aF*u + aE
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	V = z*u + aG
	A = y
Z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = 0
	switch A - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	default:
		k = j
		l = j
		n = j
	}
b:
	if base.B2i32(base.B2i32(23 < k)|base.B2i32(59 < l) == 0)&base.B2i32(n < 60) != 0 {
		goto Y
	}
	aJ = A - 1
	if 0 < aJ {
		A = aJ
		goto Z
	}
	goto W
af:
	k = V
	l = aI
	n = a7 + aD*u
	goto b
ae:
	k = z
	l = aH
	n = aD + aE*u
	goto b
ad:
	k = V
	l = aI
	n = j
	goto b
ac:
	k = z
	l = aH
	n = j
	goto b
ab:
	k = V
	l = j
	n = j
	goto b
aa:
	k = z
	l = j
	n = j
	goto b
M:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ba)
	goto N
}
func Fn20823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, a1, c, aa, a2, ab, n, u, a3, a4, a5, a6, a7, o, ac, ad int32
	var ae, v, af, w, ag, x, ah, y, ai, z, aj, A, ak, B, al, C int32
	var am, D, an, E, ao, F, ap, aq, a8, a9, ba, p, bb, ar, bc, bd int32
	var G, as, H, at, au, h, d, I, i, J, av, aw, ax, K, L, N int32
	var O, ay, e, be, az, aA, aB, aC, aD, aE, aF, f, P, aG, aH, aI int32
	var aJ, aK, bf, bg, bh, bi, aL, bj, q, aM, bk, bl, Q, R, S, T int32
	var aN, U, aO, V, aP, aQ, bm, W, r, s, aR, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, aS, bz, aT, bA, bB, bC, X, bD, bE int32
	var bF, aU, bG, bH, aV, bI, bJ, bK, j int32
	var Y, aW, g, k, Z, aX, bL, aY, aZ, l, a0 float64
	_ = be
	t = 0
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t < aa {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if a2 == 0 {
		goto h
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if ac < 2 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ae < ad {
		goto j
	}
	v = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if af < v {
		goto l
	}
	w = af
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ag < w {
		goto n
	}
	x = ag
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ah < x {
		goto p
	}
	y = ah
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if ai < y {
		goto r
	}
	z = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aj < z {
		goto t
	}
	A = aj
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ak < A {
		goto v
	}
	B = ak
w:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if al < B {
		goto x
	}
	C = al
y:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if am < C {
		goto z
	}
	D = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if an < D {
		goto B
	}
	E = an
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if ao < E {
		goto D
	}
	F = ao
E:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ap < F {
		goto F
	}
	aq = ap
G:
	if ac < aq {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = a8
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bj {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aM <= 1 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if q < Q {
		goto J
	}
	R = q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if S < R {
		goto L
	}
	T = S
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aN < T {
		goto N
	}
	U = aN
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aO < U {
		goto P
	}
	V = aO
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aP < V {
		goto R
	}
	aQ = aP
S:
	if aM < aQ {
		W = Q
		r = S
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g = base.F64_convert_i32_s(bm)
T:
	k = base.F64_mul(base.F64_add(base.F64_convert_i32_s(aL), float64(-2.440588e+06)), float64(8.64e+07))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if bt <= 1 {
		goto U
	}
V:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a0 = base.F64_sub(base.F64_sub(base.F64_add(k, g), base.F64_convert_i32_s(bv)), base.F64_convert_i32_s(bw))
W:
	*(*float64)(unsafe.Add(a, uint32(l0)+232)) = a0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	ab = aa
	n = t
	u = l0 + 128
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 2 <= a3 {
		goto Y
	}
	o = ab
Z:
	if o <= 0 {
		goto aa
	}
ab:
	if 0 < o {
		goto b
	}
	goto i
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+180))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32, int32, int32))(m, l0, n, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = a7
		goto Z
	}
a:
	m.StepsLeft = b
	return
aa:
	if uint32(n) < 23 {
		ab = o
		n = n + 1
		u = u + 4
		goto X
	}
	goto ab
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+184))
	m.StepsLeft = b - 1
	p = m.T0[ba].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if ar != -1 {
		goto ac
	}
ad:
	aK = 5
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+172))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, l0, aK, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aL = bh
	goto H
j:
	v = ad
	goto k
l:
	w = v
	goto m
n:
	x = w
	goto o
p:
	y = x
	goto q
r:
	z = y
	goto s
t:
	A = z
	goto u
v:
	B = A
	goto w
x:
	C = B
	goto y
z:
	D = C
	goto A
B:
	E = D
	goto C
D:
	F = E
	goto E
F:
	aq = F
	goto G
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = p + 4
	as = ar
	H = t
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = p + H*384
	au = 0
	h = 24
	d = au
	I = G
	i = as
	J = au
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = base.B2i32(31 < i) << 2
	aw = *(*int32)(unsafe.Add(a, uint32(av+(at+J<<5))))
	if aw == -1 {
		goto ah
	}
	ax = aw
	K = av + I
	L = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+128+ax<<2)))
	if N == 0 {
		goto aj
	}
	if L < N {
		goto ak
	}
	O = L
al:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != -1 {
		ax = ay
		K = K + 4
		L = O
		goto ai
	}
	e = O
am:
	be = base.B2i32(d < e)
	if d < e {
		goto an
	}
	az = h
ao:
	if d < e {
		goto ap
	}
	aA = d
aq:
	if base.B2i32(i < 32)|base.B2i32(e <= d) != 0 {
		f = az
		P = aA
		goto f
	}
	if h == 5 {
		goto ar
	}
	aB = d
as:
	aC = i & 31
	aD = base.B2i32(aC != 5) | base.B2i32(bc < bd)
	if aD != 0 {
		goto at
	}
	aE = aB
au:
	if aD != 0 {
		goto av
	}
	aF = h
aw:
	f = aF
	P = aE
f:
	aG = J + 1
	aH = *(*int32)(unsafe.Add(a, uint32(at+aG<<5)))
	if aH != -1 {
		h = f
		d = P
		I = I + 32
		i = aH
		J = aG
		goto ag
	}
	aI = H + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(p+aI*384)))
	if aJ != -1 {
		goto ax
	}
ay:
	if f != 24 {
		aK = f
		goto ae
	}
	goto ad
ah:
	e = 0
	goto am
aj:
	f = h
	P = d
	goto f
ak:
	O = N
	goto al
an:
	az = i
	goto ao
ap:
	aA = e
	goto aq
ar:
	aB = e
	goto as
at:
	aE = e
	goto au
av:
	aF = aC
	goto aw
ax:
	if f == 24 {
		G = G + 384
		as = aJ
		H = aI
		goto af
	}
	goto ay
e:
	if W < q {
		goto az
	}
	s = W
aA:
	if r < s {
		goto aB
	}
	aR = r
aC:
	if aR == 0 {
		Y = float64(0)
		goto g
	}
	if s <= r {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Y = base.F64_add(base.F64_convert_i32_s(bo), base.F64_convert_i32_u((0-bp&1)&12))
g:
	aW = float64(60)
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(Y, aW), base.F64_convert_i32_s(bq)), aW), base.F64_convert_i32_s(br)), float64(1000)), base.F64_convert_i32_s(bs))
	goto T
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	W = bk
	r = bl
	goto e
J:
	R = Q
	goto K
L:
	T = R
	goto M
N:
	U = T
	goto O
P:
	V = U
	goto Q
R:
	aQ = V
	goto S
az:
	s = q
	goto aA
aB:
	aR = s
	goto aC
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = base.F64_convert_i32_s(bn)
	goto g
aE:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if bx != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	aS = Fn20824(m, l0, k, g, l1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Z = base.F64_sub(base.F64_add(k, g), base.F64_convert_i32_s(aS))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+24))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aT, Z, 0, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aX = float64(0)
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < X {
		j = X
		l = aX
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bD+bE == aS {
		goto aH
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if bF == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	bG = Fn20801(m, l0, Z, c, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV <= 0 {
		goto aJ
	}
	aY = float64(0)
aK:
	if bG != 0 {
		goto aL
	}
	aZ = float64(0)
aM:
	j = aV
	l = aZ
c:
	if 0 < j {
		goto b
	}
	a0 = l
	goto W
U:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if bu < 2 {
		goto aE
	}
	goto V
aN:
	m.StepsLeft = b - 1
	bI = Fn20824(m, l0, k, g, l1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = bK
	l = base.F64_sub(base.F64_add(k, g), base.F64_convert_i32_s(bI))
	goto c
aF:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if by != 2 {
		goto aN
	}
	goto aG
aH:
	j = X
	l = Z
	goto c
aI:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	j = aU
	l = aX
	goto c
aJ:
	aY = bL
	goto aK
aL:
	aZ = aY
	goto aM
}
func Fn20932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aX, c, aY, j, u, aZ, a0, a1, a2, a3, T, a4, U, a5, a6 int32
	var a7, a8, a9, ba, V, W, bb, X, Y, d, bc, bd, p, e, be, x int32
	var q, bf, bg, y, bh, Z, bi, aa, ab, bj, bk, bl, bm, bn, bo, z int32
	var A, bp, ac, l, B, ad, bq, C, br, D, ae, bs, af, bt, ag, E int32
	var bu, bv, F, G, bw, ah, n, H, ai, bx, I, by, J, aj, bz, ak int32
	var bA, al, K, bB, bC, L, am, bD, an, v, k, f, bE, ao, bF, bG int32
	var bH, bI, N, ap, aq, ar, bJ, as, at, bK, bL, au, av, bM, aw, bN int32
	var bO, ax, ay, az, bP, aA, aB, O, aC, g, aD, o, aE, aF, aG, P int32
	var bQ, aH, Q, bR, R, aI, aJ, bS, aK, r, s, aL, t, h, aM, aN int32
	var aO, i, aP, aQ, bT, bU, aR, aS, aT, bV, aU, aV, bW, bX, bY, bZ int32
	var b0, S, aW, b1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a5, a7, bj, bl, bB, bH, bK, bN, bQ, bR, bT, bW, bY
	w = 0
	aX = m.G0
	c = aX - 144
	m.G0 = c
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	j = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(j)+3204)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	u = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l2, u, c+12)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 1 {
		goto l
	}
m:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	bb = *(*int32)(unsafe.Add(a, uint32(W)+3204))
	if V < bb {
		goto n
	}
o:
	m.G0 = c + 144
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	T = Fn17192(m, c+80, l2, u, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+3204))
	*(*int32)(unsafe.Add(a, uint32(j)+3204)) = U + 1
	m.StepsLeft = b - 1
	a5 = Fn17202(m, j+4+U<<6, T)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn17194(m, T)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+3204))
	if ba < 50 {
		u = a9 + u
		goto k
	}
	goto m
n:
	X = 0
	Y = W
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d = Fn17188(m, c+80, Y+X<<6+4)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+88))
	p = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if p < 0 {
		goto q
	}
	e = p >> 5
r:
	if e != 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if z < 0 {
		goto t
	}
	A = z >> 5
u:
	if 0 < A {
		goto v
	}
w:
	E = 1
f:
	if E != 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	bH = Fn17232(m, l0, d, 0, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	bY = Fn17194(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	S = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = S
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	b1 = *(*int32)(unsafe.Add(a, uint32(aW)+3204))
	if S < b1 {
		X = S
		Y = aW
		goto p
	}
	goto o
x:
	N = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = 0
	aq = f & 2147483646
	if base.B2i32(l4&1 == ap)|base.B2i32(aq != 64) == ap {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	az = N << 2
	bP = *(*int32)(unsafe.Add(a, uint32(ay+az+8)))
	if bP == 0 {
		goto d
	}
	aA = 3
	aB = ay + N
	O = int32(*(*int8)(unsafe.Add(a, uint32(aB+88))))
	if O <= aA {
		goto z
	}
	aC = O
A:
	g = int32(*(*int8)(unsafe.Add(a, uint32(aB+72))))
	aD = g & 255
	if aD == 69 {
		goto B
	}
	o = O
C:
	aE = f - 56
	aF = base.B2i32(f == 63) | base.B2i32(uint32(aE) < 7) | base.B2i32(aq == 64)
	if aF != 0 {
		goto D
	}
	aG = o
E:
	if aF|base.B2i32(l3 == 0) != 0 {
		r = aG
		goto h
	}
	switch aD - 99 {
	case 0, 2:
		r = o
		goto h
	default:
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k+8))))
	bQ = base.B2i32(base.I32_extend16_s(P) <= 0)
	if base.I32_extend16_s(P) <= 0 {
		goto F
	}
	aH = o
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l3+4+az)))
	bR = base.B2i32(0 < Q)
	if 0 < Q {
		goto H
	}
	R = o
I:
	if 0 < Q {
		goto J
	}
	aI = e
K:
	if base.I32_extend16_s(P) <= 0 {
		goto L
	}
	aJ = aI
M:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(N+(l3+84)))))
	if o != bS {
		goto N
	}
	aK = e
O:
	r = aK
h:
	if base.B2i32(4294967288 < uint32(f-63))|base.B2i32(4294967286 < uint32(f-27))|base.B2i32(4294967281 < uint32(f-43)) == 0 {
		goto P
	}
Q:
	s = q
i:
	if s&65535 == 69 {
		goto R
	}
	aL = s
S:
	if r < 3 {
		goto T
	}
	t = s
U:
	if 6 < uint32(aE) {
		i = t
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[116]))))
	if h == 0 {
		i = t
		goto b
	}
	if l4&2 != 0 {
		goto V
	}
	if g&65535 == h {
		goto W
	}
	if base.B2i32(g != 104)|base.B2i32(h != 75) == 0 {
		goto X
	}
	if base.B2i32(g != 72)|base.B2i32(h != 107) == 0 {
		goto Y
	}
	if base.B2i32(g != 107)|base.B2i32(h != 72) == 0 {
		goto Z
	}
	aM = 104
	if h == aM {
		goto aa
	}
	aN = t
ab:
	if g == 75 {
		goto ac
	}
	aO = t
ad:
	i = aO
b:
	if p&1 != 0 {
		goto ae
	}
	aP = p & 30
af:
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aP)
	if r <= 0 {
		goto d
	}
	aQ = r + 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(i)
	m.StepsLeft = b - 1
	bT = Fn17175(m, d, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aR = 1
	aS = aQ - aR
	if uint32(aR) < uint32(aS) {
		aQ = aS
		goto ag
	}
d:
	aT = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if aU < aT {
		goto ah
	}
	aV = aU >> 5
ai:
	m.StepsLeft = b - 1
	bW = Fn17232(m, l0, d, aT, aV)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto e
aj:
	if 2 <= e {
		goto ak
	}
al:
	v = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 86 {
		goto c
	}
	k = v<<4 + 55463520
	f = v
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if q != bE {
		goto ao
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(k+16))))
	if bF == q {
		goto ap
	}
aq:
	if 0 <= f {
		goto x
	}
	goto c
g:
	m.StepsLeft = b - 1
	bB = Fn17232(m, l0, d, 0, e)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if F < 0 {
		goto as
	}
	G = F >> 5
at:
	if 0 < G {
		goto au
	}
av:
	K = 1
j:
	if K == 0 {
		goto aj
	}
	goto g
q:
	e = bd
	goto r
s:
	be = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if p&2 != 0 {
		goto aw
	}
	x = be
ax:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if q != 39 {
		goto ar
	}
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23198628
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	y = c + 12
	m.StepsLeft = b - 1
	Fn20924(m, bg, y, c+76)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Z = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if aa < Z {
		goto ay
	}
	ab = aa >> 5
az:
	m.StepsLeft = b - 1
	bj = Fn17232(m, l0, y, Z, ab)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn17194(m, y)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
aw:
	x = c + 86
	goto ax
ay:
	ab = bi
	goto az
t:
	A = bo
	goto u
v:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z&2 != 0 {
		goto aA
	}
	ac = bp
aB:
	l = bn + 20
	B = ac
	ad = A
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	switch bq - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto aD
	default:
	}
	C = 0
	br = *(*int32)(unsafe.Add(a, uint32(l-8)))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l-12))))
	if D < C {
		goto aE
	}
	ae = D >> 5
aF:
	if ae == 0 {
		E = C
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if D&2 != 0 {
		goto aG
	}
	af = bs
aH:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bt != 46 {
		E = C
		goto f
	}
aD:
	ag = ad - 1
	if ag != 0 {
		l = l - -64
		B = B + 2
		ad = ag
		goto aC
	}
	goto w
aA:
	ac = d + 6
	goto aB
aE:
	ae = br
	goto aF
aG:
	af = l - 10
	goto aH
as:
	G = bv
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto aI
	}
	ah = bw
aJ:
	n = bu + 20
	H = ah
	ai = G
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	switch bx - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto aL
	default:
	}
	I = 0
	by = *(*int32)(unsafe.Add(a, uint32(n-8)))
	J = int32(*(*int16)(unsafe.Add(a, uint32(n-12))))
	if J < I {
		goto aM
	}
	aj = J >> 5
aN:
	if aj == 0 {
		K = I
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if J&2 != 0 {
		goto aO
	}
	ak = bz
aP:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if bA != 46 {
		K = I
		goto j
	}
aL:
	al = ai - 1
	if al != 0 {
		n = n - -64
		H = H + 2
		ai = al
		goto aK
	}
	goto av
aI:
	ah = d + 6
	goto aJ
aM:
	aj = by
	goto aN
aO:
	ak = n - 10
	goto aP
ak:
	L = x + 2
	am = e - 1
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if q != bD {
		goto c
	}
	an = am - 1
	if an != 0 {
		L = L + 2
		am = an
		goto aQ
	}
	goto al
ao:
	ao = f + 1
	if ao != 86 {
		k = k + 16
		f = ao
		goto an
	}
	goto c
ap:
	bG = int32(*(*int16)(unsafe.Add(a, uint32(k+26))))
	if bG <= e {
		v = f + 1
		goto am
	}
	goto aq
y:
	ar = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117])))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))))
	if as < ar {
		goto aR
	}
	at = as >> 5
aS:
	m.StepsLeft = b - 1
	bK = Fn17232(m, d, l1+4576, ar, at)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	av = int32(*(*int8)(unsafe.Add(a, uint32(au)+102)))
	if av <= 0 {
		goto d
	}
	bM = int32(*(*int8)(unsafe.Add(a, uint32(au)+86)))
	aw = av
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bM)
	m.StepsLeft = b - 1
	bN = Fn17175(m, d, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ax = aw - 1
	if ax != 0 {
		aw = ax
		goto aT
	}
	goto d
aR:
	at = bJ
	goto aS
z:
	aC = aA
	goto A
B:
	o = aC
	goto C
D:
	aG = e
	goto E
F:
	aH = e
	goto G
H:
	R = aH
	goto I
J:
	aI = R
	goto K
L:
	aJ = R
	goto M
N:
	aK = aJ
	goto O
P:
	if uint32(f-10) < 4294967289 {
		goto aU
	}
	if g == 89 {
		s = g
		goto i
	}
	goto Q
aU:
	s = g
	goto i
R:
	aL = 101
	goto S
T:
	t = aL
	goto U
V:
	i = h
	goto b
W:
	i = h
	goto b
X:
	i = 75
	goto b
Y:
	i = 107
	goto b
Z:
	i = 72
	goto b
aa:
	aN = aM
	goto ab
ac:
	aO = aN
	goto ad
ae:
	aP = 2
	goto af
ah:
	aV = bV
	goto ai
}
func Fn20957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bI, c, bJ, bK, ao, ap, F, h, g, G, aq, ar, bL, as, H int32
	var at, au, i, av, I, bM, aw, J, bN, ax, k, ay, az, K, aA, bO int32
	var L, aB, aC, aD, N, l, aE, bP, aF, aG, n, o, bQ, aH, aI, aJ int32
	var p, e, bR, aK, bS, aL, q, r, O, bT, aM, P, bU, aN, s, aO int32
	var aP, Q, aQ, bV, R, aR, aS, aT, S, t, aU, bW, aV, aW, u, v int32
	var bX, bY, bZ, T, b0, b1, w, aX, b2, aY, aZ, b3, a0, a1, a2, U int32
	var a3, a4, a5, V, a6, b4, b5, W, b6, b7, a7, b8, a8, a9, b9, ca int32
	var X, cb, Y, ba, cc, bb, bc, Z, x, cd, bd, be, ce, bf, cf, cg int32
	var ch, ci, f, aa, cj, ab, bg, ck, y, bh, cl, ac, z, ad, bi, bj int32
	var bk, A, cm, bl, cn, co, cp, cq, bm, ae, cr, j, cs, af, ct, cu int32
	var cv, B, bn, bo, cw, cx, cy, cz, bp, cA, cB, cC, cD, cE, cF, cG int32
	var d, C, bq, ag, cH, cI, br, ah, cJ, cK, bs, ai, cL, cM, bt, aj int32
	var cN, cO, bu, cP, ak, bv, cQ, bw, cR, bx, by, bz, bA, al, cS, bB int32
	var am, cT, cU, cV, cW, bC, D, bD, bE, cX, cY, bF, E, bG, bH, cZ int32
	var c0, c1, c2, c3, c4, c5, c6 int32
	var c7 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bX, b4, b9, cg, cn, cy, cC, cF, cV, c1, c3, c5
	an = 0
	bI = m.G0
	c = bI - 512
	m.G0 = c
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bJ&1 != 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bK {
		goto d
	}
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+452)) = uint16(ao)
	ap = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = ap
	*(*uint16)(unsafe.Add(a, uint32(c)+388)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ap
	F = c + 208 | 8
	h = an
	g = an
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	aq = G >> 5
	ar = 59
	if h < 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G < 0 {
		goto m
	}
	H = aq
n:
	if h < H {
		goto o
	}
	at = H
p:
	au = as
	i = at
q:
	if G < 0 {
		goto r
	}
	av = aq
s:
	I = av - i
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aw&2 != 0 {
		goto t
	}
	J = bM
u:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = base.I32_extend16_s(aw)
	if ax < 0 {
		goto v
	}
	k = ax >> 5
w:
	if i < k {
		goto x
	}
	ay = k
y:
	az = 0
	if az <= i {
		goto z
	}
	K = az
A:
	aA = 0
	bO = m.G0
	L = bO - 16
	m.G0 = L
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(ar)
	aB = k - K
	if I < aB {
		goto B
	}
	aC = aB
C:
	aD = 0
	if aD <= I {
		goto D
	}
	N = aD
E:
	if N <= 0 {
		n = aA
		goto e
	}
	l = J + K<<1
	aE = N << 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ar == bP {
		goto G
	}
	aF = 2
	aG = aE - aF
	if aG != 0 {
		l = l + aF
		aE = aG
		goto F
	}
	n = aA
e:
	m.G0 = L + 16
	if n != 0 {
		goto H
	}
	o = -1
I:
	if o == -1 {
		goto J
	}
	aJ = o
K:
	p = aJ - h
	m.StepsLeft = b - 1
	e = Fn17192(m, c+320, l2, h, p)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = 61
	bS = *(*int32)(unsafe.Add(a, uint32(c)+328))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(c)+324)))
	if aL < 0 {
		goto L
	}
	q = aL >> 5
M:
	r = q >> 31 & q
	O = q - r
	bT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aM&2 != 0 {
		goto N
	}
	P = bT
O:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = base.I32_extend16_s(aM)
	if aN < 0 {
		goto P
	}
	s = aN >> 5
Q:
	if r < s {
		goto R
	}
	aO = s
S:
	aP = 0
	if aP <= r {
		goto T
	}
	Q = aP
U:
	aQ = 0
	bV = m.G0
	R = bV - 16
	m.G0 = R
	*(*uint16)(unsafe.Add(a, uint32(R)+14)) = uint16(aK)
	aR = s - Q
	if O < aR {
		goto V
	}
	aS = aR
W:
	aT = 0
	if aT <= O {
		goto X
	}
	S = aT
Y:
	if S <= 0 {
		u = aQ
		goto f
	}
	t = P + Q<<1
	aU = S << 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aK == bW {
		goto aa
	}
	aV = 2
	aW = aU - aV
	if aW != 0 {
		t = t + aV
		aU = aW
		goto Z
	}
	u = aQ
f:
	m.G0 = R + 16
	if u != 0 {
		goto ab
	}
	v = -1
ac:
	if v == -1 {
		goto ad
	}
	T = c + 448
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if b0&1 != 0 {
		goto ae
	}
af:
	w = int32(*(*int16)(unsafe.Add(a, uint32(c)+324)))
	aX = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(c)+452)))
	if aY < aX {
		goto ag
	}
	aZ = aY >> 5
ah:
	if v <= -2 {
		goto ai
	}
	a0 = v + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	a2 = w >> 5
	if w < 0 {
		goto aj
	}
	U = a2
ak:
	if a0 < U {
		goto al
	}
	a3 = U
am:
	a4 = a2
	a5 = a1
	V = a3
an:
	if w < 0 {
		goto ao
	}
	a6 = a4
ap:
	m.StepsLeft = b - 1
	b4 = Fn17230(m, T, aX, aZ, e, V, a6-V)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	W = c + 384
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if b6&1 != 0 {
		goto aq
	}
ar:
	a7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+388)))
	if a8 < a7 {
		goto as
	}
	a9 = a8 >> 5
at:
	m.StepsLeft = b - 1
	b9 = Fn17230(m, W, a7, a9, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
au:
	X = c + 448
	cb = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(X)+4)))
	if Y&2 != 0 {
		goto av
	}
	ba = cb
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 0 {
		goto ax
	}
	bb = Y >> 5
ay:
	m.StepsLeft = b - 1
	bc = Fn17137(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	if uint32(bc) <= 1 {
		goto az
	}
	Z = bc
aA:
	if g != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	bf = Fn17080(m, 12)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if bf != 0 {
		f = bf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b - 1
	cg = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	c3 = Fn17194(m, c+384)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c5 = Fn17194(m, c+448)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
d:
	m.G0 = c + 512
	m.StepsLeft = b
	return
h:
	E = bF
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if bH != 0 {
		goto aD
	}
i:
	m.StepsLeft = b - 1
	Fn17095(m, E)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bG != 0 {
		E = bG
		goto aC
	}
	m.StepsLeft = b - 1
	c1 = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
aE:
	D = C
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if bE != 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	Fn17095(m, D)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if bD != 0 {
		D = bD
		goto aF
	}
	goto c
l:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	au = bL
	i = 0
	goto q
m:
	H = as
	goto n
o:
	at = h
	goto p
r:
	av = au
	goto s
t:
	J = l2 + 6
	goto u
v:
	k = bN
	goto w
x:
	ay = i
	goto y
z:
	K = ay
	goto A
B:
	aC = I
	goto C
D:
	N = aC
	goto E
G:
	n = l
	goto e
H:
	o = (n - J) >> 1
	goto I
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aH < 0 {
		goto aI
	}
	aI = aH >> 5
aJ:
	aJ = aI
	goto K
aI:
	aI = bQ
	goto aJ
a:
	m.StepsLeft = b
	return
L:
	q = bS
	goto M
N:
	P = e + 6
	goto O
P:
	s = bU
	goto Q
R:
	aO = r
	goto S
T:
	Q = aO
	goto U
V:
	aS = O
	goto W
X:
	S = aS
	goto Y
aa:
	u = t
	goto f
ab:
	v = (u - P) >> 1
	goto ac
ad:
	m.StepsLeft = b - 1
	bX = Fn17176(m, c+448, e, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17177(m, c+384)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto au
ae:
	b1 = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(b1)
	goto af
ag:
	aZ = b2
	goto ah
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	a4 = w >> 5
	a5 = b3
	V = 0
	goto an
aj:
	U = a1
	goto ak
al:
	a3 = a0
	goto am
ao:
	a6 = a5
	goto ap
aq:
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(b7)
	goto ar
as:
	a9 = b8
	goto at
av:
	ba = c + 454
	goto aw
ax:
	bb = cc
	goto ay
az:
	Z = 1
	goto aA
j:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+388)))
	if bq&1 != 0 {
		goto aK
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+392))
	ak = base.I32_extend16_s(bq)
	if ak < 0 {
		goto aL
	}
	bv = ak >> 5
aM:
	if bv != 0 {
		goto aN
	}
	bx = 65535
aO:
	by = bx & 65535
	if uint32(by) <= 127 {
		goto aP
	}
	al = 38
aQ:
	if al == 38 {
		goto aR
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	bB = cS + al<<2
	am = *(*int32)(unsafe.Add(a, uint32(bB)))
	if d == am {
		goto b
	}
	if am != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(bB))) = d
	if d != 0 {
		cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = cU + 1
	}
b:
	m.StepsLeft = b - 1
	cV = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bC = o + 1
	if bC != 0 {
		h = bC
		g = C
		goto k
	}
	goto aE
g:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(cj)
	c7 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = c7
	ab = c + 448
	bg = 92
	ck = m.G0
	y = ck - 16
	m.G0 = y
	bh = 0
	if base.B2i32(F == bh)|0 == bh {
		goto aU
	}
aV:
	m.G0 = y + 16
	co = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	if cq != 0 {
		goto aW
	}
	bm = co + cp
aX:
	m.StepsLeft = b - 1
	ae = Fn17529(m, c+4, l1+4, l1+22, bm, c+208)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	m.StepsLeft = b - 1
	j = Fn20958(m, ae, l4)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == af {
		goto aY
	}
	if af != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = cu + 1
	}
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cv {
		goto a1
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cF = Fn17525(m, ae)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = cE
	C = f
	goto j
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	d = ci
	C = g
	goto j
a3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	bF = g
	goto h
aB:
	x = g
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cd == Z {
		goto a2
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bd != 0 {
		x = bd
		goto a4
	}
	m.StepsLeft = b - 1
	be = Fn17080(m, 12)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if be == 0 {
		goto a3
	}
	f = be
	goto g
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ac < 0 {
		goto a5
	}
	z = ac >> 5
a6:
	if aa < z {
		goto a7
	}
	ad = z
a8:
	bi = z - ad
	if p < bi {
		goto a9
	}
	bj = bi
ba:
	bk = 0
	if bk <= p {
		goto bb
	}
	A = bk
bc:
	if A <= bg {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	m.StepsLeft = b - 1
	cn = Fn17136(m, F, bg, A, y+12)
	a = m.M
	b = m.StepsLeft
	goto aV
a5:
	z = cl
	goto a6
a7:
	ad = aa
	goto a8
a9:
	bj = p
	goto ba
bb:
	A = bj
	goto bc
bd:
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if ac&2 != 0 {
		goto bf
	}
	bl = cm
bg:
	m.StepsLeft = b - 1
	Fn17108(m, ad<<1+bl, F, A)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	bl = c + 454
	goto bg
aW:
	bm = 9076941
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn17593(m, af)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto a0
a1:
	if g != 0 {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	cy = Fn17525(m, ae)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn17095(m, f)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cC = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
bh:
	B = g
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn17095(m, B)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if bn != 0 {
		B = bn
		goto bl
	}
	goto bi
bm:
	m.StepsLeft = b - 1
	Fn17593(m, bo)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto bn
bj:
	m.StepsLeft = b - 1
	Fn17593(m, bp)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto bk
aK:
	switch l3 {
	case 0, 2:
		goto bo
	case 1:
	default:
		goto b
	}
bp:
	ai = -40
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	bt = cL + cM<<2
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if d == aj {
		goto br
	}
	if aj != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(bt))) = d
	if d != 0 {
		cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = cO + 1
	}
br:
	bu = ai + 4
	if bu != 0 {
		ai = bu
		goto bq
	}
	goto b
bo:
	ag = -64
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[122])))
	br = cH + cI<<2
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	if d == ah {
		goto bv
	}
	if ah != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(br))) = d
	if d != 0 {
		cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = cK + 1
	}
bv:
	bs = ag + 4
	if bs != 0 {
		ag = bs
		goto bu
	}
	if l3 == 0 {
		goto b
	}
	goto bp
bw:
	m.StepsLeft = b - 1
	Fn17593(m, ah)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn17593(m, aj)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto bt
aL:
	bv = cP
	goto aM
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if ak&2 != 0 {
		goto by
	}
	bw = cQ
bz:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	bx = cR
	goto aO
by:
	bw = c + 390
	goto bz
aP:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[123]))))
	if bz == 255 {
		goto bA
	}
	bA = bz
bB:
	al = base.I32_extend8_s(bA)
	goto aQ
bA:
	bA = 38
	goto bB
aR:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	bF = C
	goto h
aS:
	m.StepsLeft = b - 1
	Fn17593(m, am)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aT
aG:
	m.StepsLeft = b - 1
	Fn17593(m, bE)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn17593(m, bH)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn21584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ae, af, O, P, ag, a2, ah, ai, aj, u, n, ak, o, p, al, d int32
	var q, a3, am, a4, a5, a6, v, a7, an, w, ao, ap, a8, g, aq, ar int32
	var a9, as, ba, at, h, e, r, s, Q, x, R, au, av, aw, S, ax int32
	var y, ay, az, T, aA, z, aB, aC, A, aD, aE, U, aF, aG, V, B int32
	var aH, W, C, D, E, f, X, F, aI, i, c, j, G, k, Y, aJ int32
	var aK, aL, aM, Z, H, aN, aO, aa, aP, I, aQ, aR, J, aS, ab, ac int32
	var aT, aU, ad, bb, aV, bc, bd, be, K, bf, aW, L, aX, aY, bg, l int32
	var aZ, a0, bh, a1, bi, N, t int32
	ae = 0
	af = 1
	switch int32(uint32(l4)>>(uint(af)%32))&5 - af {
	case 0:
		goto k
	case 1, 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	if l3 < l1 {
		goto o
	}
	O = l0
	P = l2
	ag = l1 + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(P))) = uint16(a2)
	ah = 2
	ai = 1
	aj = ag - ai
	if ai < aj {
		O = O + ah
		P = P + ah
		ag = aj
		goto p
	}
	m.StepsLeft = a
	return l1
q:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 15
	m.StepsLeft = a
	return l1
o:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 15
	m.StepsLeft = a
	return l1
n:
	C = l0
	D = l1
	E = l3
	f = ae
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	F = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	if base.B2i32(D == X)|base.B2i32(F&64512 != 55296) != 0 {
		i = X
		c = F
		goto e
	}
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(C)+2)))
	if aI&64512 != 56320 {
		i = X
		c = F
		goto e
	}
	i = 2
	c = F<<10 + aI - 56613888
e:
	j = D - i
	G = C + i<<1
	if c&-4 == 8204 {
		N = E
		t = f
		goto a
	}
	switch c - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		N = E
		t = f
		goto a
	default:
	}
	k = E - i
	if k < 0 {
		goto s
	}
	if uint32(c) <= 55295 {
		goto t
	}
	if uint32(c) <= 65535 {
		goto u
	}
	if 1114111 < uint32(c) {
		K = 3796
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[124]))))
	be = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(c)>>4)&126+bd<<1)+uint32(_consts[125]))))
	K = c&31 + be<<2
b:
	bf = int32(*(*int16)(unsafe.Add(b, uint32(K<<1)+uint32(_consts[125]))))
	aW = bf >> 13
	if aW == -4 {
		goto v
	}
	l = c + aW
f:
	if uint32(l) <= 65535 {
		goto w
	}
	a0 = l2 + f<<1
	bh = int32(uint32(l)>>10) - 10304
	*(*uint16)(unsafe.Add(b, uint32(a0))) = uint16(bh)
	a1 = 2
	bi = l&1023 | 56320
	*(*uint16)(unsafe.Add(b, uint32(a0+a1))) = uint16(bi)
	N = k
	t = f + a1
a:
	if 0 < j {
		C = G
		D = j
		E = N
		f = t
		goto r
	}
	m.StepsLeft = a
	return t
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = l0 + 2
	e = l1
	r = l2
	s = l3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(h-2))))
	if Q&65532 == 8204 {
		V = r
		B = s
		goto g
	}
	switch Q - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		V = r
		B = s
		goto g
	default:
	}
	x = s - 1
	if s <= 0 {
		goto y
	}
	*(*uint16)(unsafe.Add(b, uint32(r))) = uint16(Q)
	V = r + 2
	B = x
g:
	aH = 1
	if aH < e {
		h = h + 2
		e = e - aH
		r = V
		s = B
		goto x
	}
	W = B
h:
	m.StepsLeft = a
	return l3 - W
k:
	if l3 < l1 {
		goto q
	}
	u = 0
	n = ae
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 1
	o = u + ak
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0+u<<(uint(ak)%32)))))
	if p&64512 != 55296 {
		d = p
		q = o
		goto c
	}
	if l1 == o {
		d = p
		q = o
		goto c
	}
	al = int32(*(*uint16)(unsafe.Add(b, uint32(l0+o<<1))))
	if al&64512 != 56320 {
		d = p
		q = o
		goto c
	}
	d = p<<10 + al - 56613888
	q = u + 2
c:
	if uint32(d) <= 55295 {
		goto A
	}
	if uint32(d) <= 65535 {
		goto B
	}
	if 1114111 < uint32(d) {
		v = 3796
		goto d
	}
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[124]))))
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>4)&126+a5<<1)+uint32(_consts[125]))))
	v = d&31 + a6<<2
d:
	a7 = int32(*(*int16)(unsafe.Add(b, uint32(v<<1)+uint32(_consts[125]))))
	an = a7 >> 13
	if an == -4 {
		goto C
	}
	g = d + an
i:
	if uint32(g) <= 65535 {
		goto D
	}
	ar = l2 + n<<1
	a9 = int32(uint32(g)>>10) - 10304
	*(*uint16)(unsafe.Add(b, uint32(ar))) = uint16(a9)
	as = 2
	ba = g&1023 | 56320
	*(*uint16)(unsafe.Add(b, uint32(ar+as))) = uint16(ba)
	at = n + as
E:
	if q < l1 {
		u = q
		n = at
		goto z
	}
	m.StepsLeft = a
	return l1
A:
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[125]))))
	v = d&31 + a3<<2
	goto d
B:
	if uint32(d) < 56320 {
		goto F
	}
	am = 0
G:
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>4)&268435454+am)+uint32(_consts[125]))))
	v = d&31 + a4<<2
	goto d
F:
	am = 640
	goto G
C:
	w = -156
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[126])))
	ap = ao & 2097151
	if ap == d {
		goto I
	}
	if ap <= d {
		goto J
	}
K:
	g = d
	goto i
I:
	a8 = *(*int32)(unsafe.Add(b, uint32(int32(uint32(ao)>>19)&8188)+uint32(_consts[127])))
	g = a8 & 2097151
	goto i
J:
	if w != 0 {
		w = w + 4
		goto H
	}
	goto K
D:
	aq = 1
	*(*uint16)(unsafe.Add(b, uint32(l2+n<<(uint(aq)%32)))) = uint16(g)
	at = n + aq
	goto E
y:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 15
	if e < 2 {
		goto L
	}
	if e&1 != 0 {
		goto M
	}
	R = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	au = 65535
	av = 65532
	aw = h + 2
	S = x - base.B2i32(uint32((R-8239)&au) < 65531)&base.B2i32(uint32((R-8298)&au) < uint32(av))&base.B2i32(R&av != 8204)
	ax = e - 1
N:
	if e == 2 {
		W = S
		goto h
	}
	y = aw
	ay = ax + 2
	az = S
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint16)(unsafe.Add(b, uint32(y))))
	aA = 8239
	z = 65535
	aB = 65531
	aC = 8298
	A = 65532
	aD = 8204
	aE = 2
	U = int32(*(*uint16)(unsafe.Add(b, uint32(y+aE))))
	aF = az - base.B2i32(uint32((T-aA)&z) < uint32(aB))&base.B2i32(uint32((T-aC)&z) < uint32(A))&base.B2i32(T&A != aD) - base.B2i32(uint32((U-aA)&z) < uint32(aB))&base.B2i32(uint32((U-aC)&z) < uint32(A))&base.B2i32(U&A != aD)
	aG = ay - aE
	if 3 < aG {
		y = y + 4
		ay = aG
		az = aF
		goto O
	}
	W = aF
	goto h
L:
	m.StepsLeft = a
	return l3 - x
M:
	aw = h
	S = x
	ax = e
	goto N
s:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 15
	if j <= 0 {
		ad = k
		goto j
	}
	if j&1 != 0 {
		goto P
	}
	aL = G
	aM = j
	Z = k
Q:
	if i+1 == D {
		ad = Z
		goto j
	}
	H = aL
	aN = aM + 2
	aO = Z
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(H))))
	aP = 8239
	I = 65535
	aQ = 65531
	aR = 8298
	J = 65532
	aS = 8204
	ab = 2
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(H+ab))))
	aT = aO - base.B2i32(uint32((aa-aP)&I) < uint32(aQ))&base.B2i32(uint32((aa-aR)&I) < uint32(J))&base.B2i32(aa&J != aS) - base.B2i32(uint32((ac-aP)&I) < uint32(aQ))&base.B2i32(uint32((ac-aR)&I) < uint32(J))&base.B2i32(ac&J != aS)
	aU = aN - ab
	if ab < aU {
		H = H + 4
		aN = aU
		aO = aT
		goto R
	}
	ad = aT
j:
	m.StepsLeft = a
	return l3 - ad
P:
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	aJ = 65535
	aK = 65532
	aL = G + 2
	aM = j - 1
	Z = k - base.B2i32(uint32((Y-8239)&aJ) < 65531)&base.B2i32(uint32((Y-8298)&aJ) < uint32(aK))&base.B2i32(Y&aK != 8204)
	goto Q
t:
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[125]))))
	K = c&31 + bb<<2
	goto b
u:
	if uint32(c) < 56320 {
		goto S
	}
	aV = 0
T:
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(c)>>4)&268435454+aV)+uint32(_consts[125]))))
	K = c&31 + bc<<2
	goto b
S:
	aV = 640
	goto T
v:
	L = -156
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = *(*int32)(unsafe.Add(b, uint32(L)+uint32(_consts[126])))
	aY = aX & 2097151
	if aY == c {
		goto V
	}
	if aY <= c {
		goto W
	}
X:
	l = c
	goto f
V:
	bg = *(*int32)(unsafe.Add(b, uint32(int32(uint32(aX)>>19)&8188)+uint32(_consts[127])))
	l = bg & 2097151
	goto f
W:
	if L != 0 {
		L = L + 4
		goto U
	}
	goto X
w:
	aZ = 1
	*(*uint16)(unsafe.Add(b, uint32(l2+f<<(uint(aZ)%32)))) = uint16(l)
	N = k
	t = f + aZ
	goto a
}
func Fn21610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, j, ah, p, ai, x, aj, y, c, ak, al, am, z, an int32
	var ao, ap, A, aq, B, g, ar, as, f, at, C, D, au, av, aw, E int32
	var ax, F, G, ay, az, aA, aB, aC, aD, aE, aF, q, aG, aH, aI, aJ int32
	var H, aK, aL, aM, aN, aO, aP, aQ, aR, aS, I, J, aT, h, aU, aV int32
	var k, aW, aX, aY, K, aZ, a0, L, a1, a2, a3, a4, N, a5, a6, a7 int32
	var O, a8, P, Q, r, a9, ba, d, bb, l, bc, s, t, bd, e, R int32
	var be, bf, bg, bh, bi, bj, S, T, U, V, bk, bl, bm, bn, W, bo int32
	var bp, X, bq, Y, br, bs, u, bt, Z, bu, bv, bw, bx, i, by, bz int32
	var bA, bB, bC, aa, bD, n, o, bE, ab, bF, bG, bH, ac int32
	var v, w, ad int64
	_, _, _, _, _, _ = am, aB, aE, aX, a4, bA
	m.StepsLeft = b - 1
	Fn18197(m, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn18197(m, j-16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = j - 8
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if ai != 0 {
		goto t
	}
	y = 0
	c = j - 12
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if y < ak {
		i = y
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[128]))
	if al == 2 {
		goto f
	}
	am = 57650504
	z = 0
	an = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if an == z {
		goto u
	}
v:
	ap = *(*int32)(unsafe.Add(a, _consts[128]))
	if ap == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, _consts[128]))
	if aq != 1 {
		B = z
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	x = 0
	m.StepsLeft = b - 1
	Fn4525(m, x, 8764008, x)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < by {
		goto x
	}
	aa = i
y:
	bD = m.G0
	n = bD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m.StepsLeft = b - 1
	o = Fn21572(m, aa, n+12)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto z
	}
A:
	m.G0 = n + 16
	m.StepsLeft = b - 1
	ab = Fn17080(m, 168)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ab == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bG = Fn21576(m, ab)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
C:
	*(*int32)(unsafe.Add(a, uint32(j-4))) = ac
	m.StepsLeft = b
	return
h:
	J = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if J < aT {
		i = J
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn17080(m, 28)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if h == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 3458764513820540928
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 55482408
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 281471625854447
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aV {
		goto i
	}
	m.StepsLeft = b - 1
	k = Fn17080(m, 152)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if k != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	m.StepsLeft = b - 1
	K = Fn17118(m, 9076941)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if K != 0 {
		goto G
	}
	L = 0
H:
	if L == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn17716(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < a2 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a3 == 2 {
		goto j
	}
	a4 = 57650484
	N = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if a5 == N {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a7 == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a8 != 1 {
		P = N
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	if I <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	i = 0
	goto b
M:
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn17080(m, 152)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[131])) = g
	m.StepsLeft = b - 1
	f = Fn17080(m, 152)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if f == 0 {
		goto P
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(f))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 52
	*(*int32)(unsafe.Add(a, _consts[132])) = f
	F = *(*int32)(unsafe.Add(a, _consts[131]))
	if F != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	G = f
R:
	m.StepsLeft = b - 1
	ay = Fn17666(m, G)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[130])) = aS
	*(*int32)(unsafe.Add(a, _consts[128])) = 2
	goto h
u:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	ao = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(ao)
	goto v
g:
	goto M
w:
	A = 1
	*(*int32)(unsafe.Add(a, _consts[128])) = A
	B = A
	goto g
N:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(g))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 52
	goto O
Q:
	m.StepsLeft = b - 1
	aB = Fn18420(m, F, 28673, 10, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aE = Fn18420(m, aD, 28673, 11, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[131]))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aG {
		goto S
	}
	m.StepsLeft = b - 1
	Fn17716(m, q)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	Fn17716(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn17852(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = aQ
	m.StepsLeft = b - 1
	Fn17098(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[134])) = 10915
	*(*int32)(unsafe.Add(a, _consts[135])) = 13739
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	C = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = C
	D = *(*int32)(unsafe.Add(a, _consts[131]))
	if D == C {
		goto l
	}
	m.StepsLeft = b - 1
	au = Fn17666(m, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 0
	E = *(*int32)(unsafe.Add(a, _consts[132]))
	if E != 0 {
		G = E
		goto R
	}
	goto l
S:
	if q != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[131])) = 0
	H = *(*int32)(unsafe.Add(a, _consts[132]))
	if H != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
	goto m
T:
	m.StepsLeft = b - 1
	aH = Fn17666(m, q)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	aK = Fn17666(m, H)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto W
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	i = 0
	goto b
E:
	m.StepsLeft = b - 1
	aX = Fn17655(m, k, 0, 1114111)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto F
G:
	L = a0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bu {
		goto X
	}
	i = h
	goto b
e:
	Z = 0
	goto n
o:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bs {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bt + 1
	Z = u
	goto n
d:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[137])) = br
	*(*int32)(unsafe.Add(a, _consts[129])) = 2
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
	goto d
j:
	Y = *(*int32)(unsafe.Add(a, _consts[137]))
	if Y <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	goto e
Y:
	if P == 0 {
		goto j
	}
	Q = 0
	m.StepsLeft = b - 1
	r = Fn17374(m, Q, 8419329, 8507492, 13732, Q, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ba {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn17080(m, 32)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if d != 0 {
		goto Z
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = X
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if X < bq {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto d
J:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(a6)
	goto K
k:
	goto Y
L:
	O = 1
	*(*int32)(unsafe.Add(a, _consts[129])) = O
	P = O
	goto k
aa:
	m.StepsLeft = b - 1
	Fn17098(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[134])) = 10915
	*(*int32)(unsafe.Add(a, _consts[138])) = 13733
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ad
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < bc {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	s = 0
	if r == s {
		e = s
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if t == 0 {
		e = s
		goto r
	}
	m.StepsLeft = b - 1
	bd = Fn17355(m, t)
	a = m.M
	b = m.StepsLeft
	e = bd + t
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	R = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(e == R)|base.B2i32(R < be) != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf != 944111087 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bg != 2 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bh != 0 {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bi != 0 {
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if bj == 0 {
		goto ab
	}
c:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	V = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
q:
	*(*int32)(unsafe.Add(a, _consts[136])) = d
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk <= 0 {
		goto aa
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	Fn17095(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto p
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != 0 {
		goto ah
	}
ai:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if T != 0 {
		goto aj
	}
ak:
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if U == 0 {
		goto q
	}
	V = e + U
	goto ac
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e + S
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + T
	goto ak
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn17082(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn17363(m, W)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto ag
X:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	i = 0
	goto b
x:
	bz = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	bA = Fn526(m, bz, 8547716, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = bC
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 805306368
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bE | 16
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	ac = 0
	goto C
}
func Fn21845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, h, C, bQ, bR, bS, bT, at, bU, bV, au, U, D, av, aw, E int32
	var ax, ay, az, V, aA, p, aB, aC, bW, aD, aE, aF, aG, aH, bX, bY int32
	var bZ, b0, b1, b2, aI, b3, aJ, W, b4, X, b5, Y, b6, aK, Z, F int32
	var f, d, j, G, aL, k, aM, aN, b7, b8, aO, b9, ca, cb, aP, aQ int32
	var aR, aS, aT, cc, aa, cd, c, ce, cf, ab, s, cg, aU, ch, aV, aW int32
	var ci, cj, ck, aX, t, g, e, l, aY, u, aZ, a0, H, a1, cl, ac int32
	var I, cm, a2, v, cn, w, J, co, ad, ae, a3, K, a4, cp, a5, cq int32
	var cr, cs, a6, af, a7, a8, a9, ba, ag, bb, bc, ah, ct, bd, be, ai int32
	var cu, aj, ak, al, bf, am, i, bg, an, bh, L, cv, bi, x, cw, y int32
	var N, cx, ao, ap, bj, O, bk, cy, cz, bl, bm, cA, cB, bn, aq, P int32
	var bo, bp, Q, bq, br, bs, ar, bt, q, bu, bv, cC, bw, bx, by, bz int32
	var bA, bB, cD, cE, cF, cG, cH, cI, cJ, cK, cL, bC, cM, bD, bE, cN int32
	var cO, bF, cP, bG, cQ, bH, bI, cR, cS, n, cT, bJ, bK, cU, bL, bM int32
	var cV, cW, cX, cY, bN, cZ, bO, o, z, A, r, R, S, B, as, bP int32
	var c0, c1, c2, c3 int32
	_, _, _, _, _, _, _, _, _ = bS, bZ, b1, cF, cH, cK, cN, cR, c0
	T = m.G0
	h = T + -64
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 == 0 {
		goto p
	}
	at = 2147483647
	bU = m.G0
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	U = base.I32_extend16_s(au)
	if U < 0 {
		goto q
	}
	D = U >> 5
r:
	if l3 < D {
		goto s
	}
	av = D
t:
	aw = 0
	if aw <= l3 {
		goto u
	}
	E = aw
v:
	if au&17 == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23198628
	aB = T + -60
	aC = l1 + E<<1 + 6
y:
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bW)
	aD = 0
	aF = aD
	aG = aD
	aH = aC
z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(bU-16)+12)) = aH
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, l6, h, l8)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b1 = Fn17194(m, h)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
A:
	aI = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aI < b3 {
		goto d
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	W = base.I32_extend16_s(aJ)
	if aJ&17 != 0 {
		X = aI
		goto g
	}
	if W&2 != 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	X = b4
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if W < 0 {
		goto C
	}
	Y = W >> 5
D:
	if Y <= l2 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l5 != 0 {
		goto F
	}
	aK = 32
G:
	Z = l6 + 6
	F = Y
	f = l2
	d = l2
	j = X
	G = base.B2i32(b6&aK == 0)
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = j + d<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if l4|base.B2i32(k != 46) == 0 {
		goto I
	}
	if uint32(k) < 223 {
		o = j
		goto b
	}
	aT = 0
	if base.B2i32(base.B2i32(k == 962)|base.B2i32(8203 < uint32(k)) == aT)&base.B2i32(k != 223)|base.B2i32(8205 < uint32(k)) == aT {
		goto J
	}
	if k&63488 != 55296 {
		o = j
		goto b
	}
	if k&1024 == 0 {
		goto K
	}
	if f == d {
		goto e
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aL-2))))
	if cW&64512 == 55296 {
		o = j
		goto b
	}
e:
	cX = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = cX | 128
	m.StepsLeft = b - 1
	Fn17228(m, l6, d, 65533)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if bN&17 != 0 {
		o = 0
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if bN&2 != 0 {
		goto L
	}
	bO = cZ
M:
	o = bO
b:
	z = F
	A = f
	r = d + 1
	R = o
	S = G
f:
	if r < z {
		F = z
		f = A
		d = r
		j = R
		G = S
		goto H
	}
	B = A
	as = r
N:
	if as <= B {
		goto O
	}
	bP = 0
P:
	if bP != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c0 = Fn21853(m, l0, l6, B, as-B, l5, l7, l8)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	*(*int32)(unsafe.Add(a, uint32(l7))) = c2 | c3
d:
	m.G0 = h - -64
	m.StepsLeft = b
	return l6
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, l1, l6, l8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT == 0 {
		goto A
	}
a:
	m.StepsLeft = b
	return 0
q:
	D = bV
	goto r
s:
	av = l3
	goto t
u:
	E = av
	goto v
Q:
	if uint32(p) <= 1023 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	aE = 65512
S:
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(aE)
	aF = p
	aG = V
	aH = V
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23198628
	az = T + -60
	V = ay + E<<1
	aA = D - E
	if at < aA {
		goto T
	}
	p = aA
U:
	if 0 <= p {
		goto Q
	}
	aB = az
	aC = V
	goto y
w:
	if U&2 != 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ax != 0 {
		ay = ax
		goto h
	}
	goto x
V:
	ay = l1 + 6
	goto h
T:
	p = at
	goto U
R:
	aE = p<<5 | 8
	goto S
B:
	X = l6 + 6
	goto g
C:
	Y = b5
	goto D
E:
	B = l2
	as = l2
	goto N
F:
	aK = 16
	goto G
I:
	aM = d - f
	m.StepsLeft = b - 1
	aN = Fn21853(m, l0, l6, f, aM, l5, l7, l8)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = aO
	b9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b8 | b9
	ca = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aO < ca {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if aP&2 != 0 {
		goto W
	}
	aQ = cb
X:
	if aP&17 != 0 {
		goto Y
	}
	aR = aQ
Z:
	aS = f + aN + 1
	z = F - aM + aN
	A = aS
	r = aS
	R = aR
	S = G
	goto f
W:
	aQ = Z
	goto X
Y:
	aR = 0
	goto Z
J:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l7)+8)) = uint8(cc)
	if G == 0 {
		o = j
		goto b
	}
	aa = 0
	cd = m.G0
	c = cd - 128
	m.G0 = c
	ce = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aa < ce {
		n = aa
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l6)+4)))
	if ab < 0 {
		goto aa
	}
	s = ab >> 5
ab:
	if uint32(d) < uint32(s) {
		goto ac
	}
	aV = 0
ad:
	m.StepsLeft = b - 1
	aW = Fn17198(m, l6, aV+s)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aW == 0 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if ck&2 != 0 {
		goto af
	}
	aX = cj
ag:
	t = d
	g = d
	e = s
	l = aW
	aY = aa
	u = aX
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	a0 = t + aZ
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l+t<<(uint(aZ)%32)))))
	if 2 <= uint32(H-8204) {
		goto ai
	}
	bd = 1
	aj = g
	ak = e - bd
	al = bd
i:
	bf = a0
	am = aj
	i = ak
	bg = l
	an = al
	bh = u
aj:
	if am < i {
		t = bf
		g = am
		e = i
		l = bg
		aY = an
		u = bh
		goto ah
	}
	if i < -1 {
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if L&16 == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	bi = L & 2
	if bi != 0 {
		goto ak
	}
	x = cv
al:
	if i == -1 {
		goto am
	}
	if i < x {
		goto an
	}
	bj = x
ao:
	O = bj
ap:
	if O <= 1023 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = O
	bk = L | -32
ar:
	cy = bk & 65519
	*(*uint16)(unsafe.Add(a, uint32(l6)+4)) = uint16(cy)
j:
	if an == 0 {
		n = i
		goto c
	}
	cz = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 23198628
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = 2147483647
	cA = m.G0
	cB = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	aq = base.I32_extend16_s(bn)
	if aq < 0 {
		goto as
	}
	P = aq >> 5
at:
	if f < P {
		goto au
	}
	bo = P
av:
	bp = 0
	if bp <= f {
		goto aw
	}
	Q = bp
ax:
	if bn&17 == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	bu = c + 4
	bv = l6 + Q<<1 + 6
aA:
	cC = 1
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(cC)
	bw = 0
	by = bw
	bz = bw
	bA = bv
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(cA-16)+12)) = bA
	bB = c - -64
	cD = *(*int32)(unsafe.Add(a, uint32(bl)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, c, bB, l8)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cH = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < cJ {
		goto aC
	}
	bC = 0
	cM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if bD < bC {
		goto aD
	}
	bE = bD >> 5
aE:
	m.StepsLeft = b - 1
	cN = Fn17230(m, l6, f, 2147483647, c - -64, bC, bE)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if bF&1 != 0 {
		goto aF
	}
	bG = bF
aG:
	cQ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bH = base.I32_extend16_s(bG)
	if bH < 0 {
		goto aH
	}
	bI = bH >> 5
aI:
	m.StepsLeft = b - 1
	cR = Fn17194(m, c - -64)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	n = bI
c:
	m.G0 = c + 128
	cT = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < cT {
		goto d
	}
	bJ = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if bK&17 != 0 {
		goto aJ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if bK&2 != 0 {
		goto aK
	}
	bL = cU
aL:
	z = n
	A = f
	r = d
	R = bL
	S = bJ
	goto f
aa:
	s = cf
	goto ab
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if ab&2 != 0 {
		goto aM
	}
	aU = cg
aN:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+aU))))
	aV = base.B2i32(ch == 223)
	goto ad
aM:
	aU = l6 + 6
	goto aN
ae:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	n = s
	goto c
af:
	aX = 29
	goto ag
aO:
	ai = 1
	cu = 963
	*(*uint16)(unsafe.Add(a, uint32(l+g<<(uint(ai)%32)))) = uint16(cu)
	aj = g + ai
	ak = e
	al = ai
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	n = e
	goto c
aQ:
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(l+g<<(uint(be)%32)))) = uint16(H)
	aj = g + be
	ak = e
	al = aY
	goto i
ai:
	if H == 962 {
		goto aO
	}
	if H != 223 {
		goto aQ
	}
	a1 = 1
	cl = 115
	*(*uint16)(unsafe.Add(a, uint32(l+g<<(uint(a1)%32)))) = uint16(cl)
	ac = g + a1
	if t != g {
		goto aR
	}
	if e == u {
		goto aS
	}
	af = l
	a7 = u
aT:
	a8 = af + ac<<1
	a9 = e - ac
	if a9 <= 0 {
		goto k
	}
	ba = a9 << 1
	if ba == 0 {
		goto k
	}
	base.MemoryCopy(m, a8+2, a8, ba)
k:
	ag = af
	bb = a7
	bc = t + 2
aU:
	ah = 1
	ct = 115
	*(*uint16)(unsafe.Add(a, uint32(ag+ac<<(uint(ah)%32)))) = uint16(ct)
	bf = bc
	am = g + 2
	i = e + ah
	bg = ag
	an = ah
	bh = bb
	goto aj
aR:
	ag = l
	bb = u
	bc = a0
	goto aU
aS:
	if e < -1 {
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if I&16 == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	a2 = I & 2
	if a2 != 0 {
		goto aV
	}
	v = cm
aW:
	if e == -1 {
		goto aX
	}
	if e < v {
		goto aY
	}
	a3 = v
aZ:
	K = a3
a0:
	if K <= 1023 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = K
	a4 = I | -32
a2:
	cp = a4 & 65519
	*(*uint16)(unsafe.Add(a, uint32(l6)+4)) = uint16(cp)
l:
	m.StepsLeft = b - 1
	a5 = Fn17198(m, l6, e+1)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a5 == 0 {
		goto aP
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if cs&2 != 0 {
		goto a3
	}
	a6 = cr
a4:
	af = a5
	a7 = a6
	goto aT
aV:
	v = 29
	goto aW
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if a2 != 0 {
		goto a5
	}
	w = cn
a6:
	if v <= 0 {
		ae = w
		goto m
	}
	J = w
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if co == 0 {
		ae = J
		goto m
	}
	ad = J + 2
	if uint32(ad) < uint32(w+v<<1) {
		J = ad
		goto a7
	}
	ae = ad
m:
	K = (ae - w) >> 1
	goto a0
a5:
	w = l6 + 6
	goto a6
aY:
	a3 = e
	goto aZ
a1:
	a4 = I&31 | K<<5
	goto a2
a3:
	a6 = 29
	goto a4
ak:
	x = 29
	goto al
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if bi != 0 {
		goto a8
	}
	y = cw
a9:
	if x <= 0 {
		ap = y
		goto n
	}
	N = y
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cx == 0 {
		ap = N
		goto n
	}
	ao = N + 2
	if uint32(ao) < uint32(y+x<<1) {
		N = ao
		goto ba
	}
	ap = ao
n:
	O = (ap - y) >> 1
	goto ap
a8:
	y = l6 + 6
	goto a9
an:
	bj = i
	goto ao
aq:
	bk = L&31 | O<<5
	goto ar
as:
	P = cB
	goto at
au:
	bo = f
	goto av
aw:
	Q = bo
	goto ax
bb:
	if uint32(q) <= 1023 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	bx = 65512
bd:
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(bx)
	by = q
	bz = ar
	bA = ar
	goto aB
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	bs = c + 4
	ar = br + Q<<1
	bt = P - Q
	if bm < bt {
		goto be
	}
	q = bt
bf:
	if 0 <= q {
		goto bb
	}
	bu = bs
	bv = ar
	goto aA
ay:
	if aq&2 != 0 {
		goto bg
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if bq != 0 {
		br = bq
		goto o
	}
	goto az
bg:
	br = l6 + 6
	goto o
be:
	q = bm
	goto bf
bc:
	bx = q<<5 | 8
	goto bd
aC:
	m.StepsLeft = b - 1
	cK = Fn17194(m, bB)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	n = i
	goto c
aD:
	bE = cM
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	bG = cP
	goto aG
aH:
	bI = cQ
	goto aI
aJ:
	z = n
	A = f
	r = d
	R = 0
	S = bJ
	goto f
aK:
	bL = Z
	goto aL
K:
	bM = d + 1
	if bM == F {
		goto e
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(j+bM<<1))))
	if cV&64512 != 56320 {
		goto e
	}
	o = j
	goto b
L:
	bO = Z
	goto M
O:
	bP = B
	goto P
}
func Fn21982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aE, d, aF, aG, aH, aI, aJ, J, K, f, e, s, c, L, aK, t int32
	var N, aL, n, O, u, P, Q, R, g, o, v, S, l, w, aM, T int32
	var U, V, aN, i, aO, aP, aQ, W, x, X, Y, Z, y, aa, p, ab int32
	var z, ac, A, ad, ae, af, ag, B, ah, q, ai, C, aj, D, ak, al int32
	var am, an, E, ao, r, ap, F, aq, G, ar, as, at, au, aR, aS, aT int32
	var aU, aV, aW, aX, k, j, h, av, aw, aY, H, ax, ay, aZ, a0, I int32
	var az, aA, aB, aC, aD int32
	aE = m.G0
	d = aE - 16
	m.G0 = d
	aF = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aF
	aG = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aG
	aH = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	aI = Fn21898(m, l2, d+12, d+8, l1+base.B2i32(aH != 0))
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	if aI != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if J != 0 {
		goto q
	}
	K = 0
r:
	f = l0
	e = l1
	s = K
	c = J
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 0 {
		goto s
	}
	t = c << 1
	if uint32(c) <= 1119 {
		n = t + 55540176
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = t + 55526032
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = t + 55511184
		goto g
	}
	N = *(*int32)(unsafe.Add(b, _consts[140]))
	if uint32(c) < uint32(N) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(b, _consts[141]))
	if uint32(aL) <= uint32(c) {
		goto i
	}
	n = (c-N)<<1 + 55593104
g:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if O != 0 {
		g = O
		goto a
	}
t:
	switch c - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto x
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		i = g
		goto d
	}
	o = 11553
	v = 55593568
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 11647 {
		goto z
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if c == aN {
		i = o
		goto d
	}
	o = o + 1
	v = v + 2
	goto y
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
A:
	K = 1
	goto r
q:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	goto A
j:
	f = aC
	e = aD
	s = 0
	goto h
k:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aB
	aC = az
	aD = aA
	goto j
l:
	m.StepsLeft = a - 1
	aZ = Fn21898(m, l2, d+12, d+8, j+2)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	if aZ != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*uint8)(unsafe.Add(b, uint32(I)+1)) = uint8(ay)
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(aY)
	az = k
	aA = j
	aB = I + 2
	goto k
B:
	ay = H + 126
	goto l
C:
	ax = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*uint8)(unsafe.Add(b, uint32(ax))) = uint8(i)
	az = f
	aA = e
	aB = ax + 1
	goto k
b:
	av = int32(uint32(h)>>8) & 255
	if uint32(av) < 95 {
		goto D
	}
	aw = 177
E:
	aY = int32(uint32(av+511)>>1) + aw
	H = h & 255
	if h&256 == 0 {
		goto B
	}
	ay = H - base.B2i32(uint32(H) < 96) + 32
	goto l
c:
	au = 0
	if base.B2i32(c == au)|i == au {
		goto F
	}
	if uint32(i) <= 255 {
		goto C
	}
	k = f
	j = e
	h = i
	goto b
G:
	if c == 169 {
		goto H
	}
	if c == 174 {
		goto I
	}
	if uint32(c-8252) <= 4701 {
		goto J
	}
	if uint32(c-127359) <= 1340 {
		goto K
	}
	if 1542 < uint32(c-1042477) {
		goto c
	}
	an = c - 983040
	E = 37
	ao = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = ao
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E <= r {
		goto N
	}
	ap = r + (E - 1)
	F = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(ap&-2)+uint32(_consts[142]))))
	if an < aq {
		goto O
	}
	if uint32(an) <= uint32(aq) {
		G = F
		goto m
	}
	r = F + 1
	goto M
P:
	aQ = *(*int32)(unsafe.Add(b, uint32(f)))
	if aQ != 8419 {
		goto c
	}
	if c == 48 {
		goto Q
	}
	W = c + 10549
R:
	if c == 35 {
		goto S
	}
	x = W
T:
	X = 65535
	Y = 94
	Z = base.I32_div_u_s(x&X, Y)
	k = f + 4
	j = e - 1
	h = (Z<<8 | (x - Z*Y) + 8481) & X
	goto b
n:
	aO = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aO
	aP = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aP
	goto f
s:
	if e == 0 {
		goto n
	}
	L = 1
	aK = *(*int32)(unsafe.Add(b, uint32(f)))
	f = f + 4
	e = e - L
	s = L
	c = aK
	goto h
d:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) != 0 {
		goto G
	}
	if e != 0 {
		goto P
	}
	if l3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = c
	goto n
U:
	g = 0
	goto a
w:
	g = 8780
	goto a
v:
	g = 8562
	goto a
u:
	g = 8561
	goto a
V:
	P = 65535
	Q = 94
	R = base.I32_div_u_s(u&P, Q)
	i = (R<<8 | (u - R*Q) + 32545) & P
	goto d
i:
	u = c - 57344
	if uint32(u) <= 1879 {
		goto V
	}
	goto t
W:
	g = 8541
	goto a
x:
	if c == 65293 {
		goto W
	}
	if c != 65340 {
		goto U
	}
	g = 8512
	goto a
z:
	S = 0
	l = S
	w = 55594096
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 376 {
		i = S
		goto d
	}
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if aM != c {
		l = l + 1
		w = w + 2
		goto X
	}
	T = 65535
	U = 94
	V = base.I32_div_u_s(l&T, U)
	i = (l - V*U + V<<8 + 31009) & T
	goto d
Q:
	W = 10607
	goto R
S:
	x = 10596
	goto T
H:
	k = f
	j = e
	h = 37464
	goto b
I:
	k = f
	j = e
	h = 37469
	goto b
J:
	y = 63
	aa = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = aa
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y <= p {
		goto aa
	}
	ab = p + (y - 1)
	z = int32(uint32(ab) >> 1)
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(ab&-2)+uint32(_consts[143]))))
	if c < ac {
		goto ab
	}
	if uint32(c) <= uint32(ac) {
		A = z
		goto o
	}
	p = z + 1
	goto Z
ac:
	if A < 0 {
		goto c
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(A<<1)+uint32(_consts[144]))))
	ae = 94
	af = base.I32_div_u_s(ad, ae)
	k = f
	j = e
	h = af<<8 + (ad-af*ae+33)&65535 + 8448
	goto b
o:
	goto ac
aa:
	A = -1
	goto o
ab:
	y = z
	aa = p
	goto Y
K:
	ag = c - 65536
	B = 169
	ah = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = ah
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= q {
		goto af
	}
	ai = q + (B - 1)
	C = int32(uint32(ai) >> 1)
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(ai&-2)+uint32(_consts[145]))))
	if ag < aj {
		goto ag
	}
	if uint32(ag) <= uint32(aj) {
		D = C
		goto p
	}
	q = C + 1
	goto ae
ah:
	if D < 0 {
		goto c
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(D<<1)+uint32(_consts[146]))))
	al = 94
	am = base.I32_div_u_s(ak, al)
	k = f
	j = e
	h = am<<8 + (ak-am*al+33)&65535 + 8448
	goto b
p:
	goto ah
af:
	D = -1
	goto p
ag:
	B = C
	ah = q
	goto ad
ai:
	if G < 0 {
		goto c
	}
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(G<<1)+uint32(_consts[147]))))
	as = 94
	at = base.I32_div_u_s(ar, as)
	k = f
	j = e
	h = at<<8 + (ar-at*as+33)&65535 + 8448
	goto b
m:
	goto ai
N:
	G = -1
	goto m
O:
	E = F
	ao = r
	goto L
F:
	aR = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aR
	aS = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aS
	m.StepsLeft = a - 1
	Fn22145(m, c, 14038, l2)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aU
	aV = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aV
	m.StepsLeft = a - 1
	aW = Fn21898(m, l2, d+12, d+8, e)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	if aW == 0 {
		aC = f
		aD = e
		goto j
	}
	goto f
D:
	aw = 113
	goto E
}
func Fn22229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, aJ, k, ab, y, z, ac, ad, aK, aL, ae, aM, aN, aO, aP, aQ int32
	var l, aR, aS, af, c, n, o, A, g, ag, ah, ai, B, aj, d, ak int32
	var h, C, al, p, D, am, an, E, aT, aU, aV, aW, aX, aY, aZ, F int32
	var G, H, I, J, a0, K, e, ao, L, ap, N, O, P, s, aq, ar int32
	var Q, R, t, S, a1, f, as, a2, a3, at, a4, au, T, U, q, av int32
	var aw, a5, a6, u, v, V, ax, ay, w, W, az, aA, aB, a7, i, aC int32
	var X, a8, Y, Z, aa, a9, ba, bb, bc, bd, aD, aE, j int32
	var aF, x, be, bf, bg, bh, aG, bi int64
	var bj, aH float32
	var aI float64
	r = 0
	aJ = m.G0
	k = aJ - 512
	m.G0 = k
	switch l4 {
	case 0:
		j = r
		goto b
	case 1:
		goto l
	default:
	}
	if l2 != 1 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aP != 0 {
		goto f
	}
g:
	aQ = *(*int32)(unsafe.Add(b, uint32(l3)))
	j = aQ
b:
	m.G0 = k + 512
	m.StepsLeft = a
	return j
f:
	l = l4 << 5
	if 32769 <= uint32(l) {
		goto m
	}
	af = k - (l+15)&-16
	m.G0 = af
	c = af
n:
	n = r
	o = r
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 == o {
		goto p
	}
	i = c + n<<5
	aC = 0
	*(*int32)(unsafe.Add(b, uint32(i)+24)) = aC
	*(*int64)(unsafe.Add(b, uint32(i)+16)) = 0
	X = *(*int32)(unsafe.Add(b, uint32(l3+o<<2)))
	*(*int32)(unsafe.Add(b, uint32(i))) = X
	a8 = *(*int32)(unsafe.Add(b, uint32(X)+40))
	if a8 == aC {
		goto h
	}
	Y = l2
	Z = l1
	aa = l0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(aa)))
	ba = *(*int32)(unsafe.Add(b, uint32(Z)))
	bb = *(*int32)(unsafe.Add(b, uint32(X)+40))
	m.StepsLeft = a - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, a9, ba)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	if bc == 0 {
		goto r
	}
s:
	aD = 4
	Y = Y - 1
	Z = Z + aD
	aa = aa + aD
	goto q
l:
	if l5 == 0 {
		goto g
	}
	ab = l2<<2 - 4
	y = l0 + ab
	z = l1 + ab
	ac = l2 + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = ac - 1
	if ad == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(b, uint32(z)))
	aL = *(*int32)(unsafe.Add(b, uint32(y)))
	ae = 4
	aM = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	aN = Fn22245(m, aL, aK, aM)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if aN != 0 {
		y = y - ae
		z = z - ae
		ac = ad
		goto t
	}
	j = r
	goto b
c:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	aR = Fn5034(m, l)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	c = aR
	goto n
p:
	A = l2
	g = n
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto v
	}
	ai = A - 1
	B = 2
	aj = ai << (uint(B) % 32)
	d = *(*int32)(unsafe.Add(b, uint32(l0+aj)))
	ak = 3
	h = *(*int32)(unsafe.Add(b, uint32(l1+aj)))
	C = d + B
	al = h - B
	p = c
	D = g
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 0 {
		goto x
	}
	H = 0
	I = g
	J = c + 8
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I != 0 {
		goto z
	}
	K = H
	e = g
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 1
	if base.B2i32(l5|base.B2i32(uint32(ao) < uint32(e)) != ao)|base.B2i32(uint32(e) <= uint32(K)) != 0 {
		goto B
	}
	L = K
	ap = e
	N = e
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = N<<5 - 32
	P = ap
	s = N
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = P << 5
	ar = c + aq
	Q = P
	R = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		K = L
		e = s
		goto A
	}
	t = Q - 1
	S = R - 32
	a1 = *(*int32)(unsafe.Add(b, uint32(R+ar-24)))
	if a1 == 0 {
		Q = t
		R = S
		goto E
	}
	f = ar + S
	as = f + 8
	a2 = *(*int32)(unsafe.Add(b, uint32(f)))
	a3 = *(*int32)(unsafe.Add(b, uint32(a2)+32))
	m.StepsLeft = a - 1
	at = m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f+4, as, k, 128, f+24)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	au = f + 16
	T = at
	U = k - 4 + at<<2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T != 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(as)))
	L = L + base.B2i32(a6 == 0)
	ap = t
	N = s
	goto C
i:
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	j = aB
	goto b
H:
	aA = 0
	if uint32(l) < 32769 {
		j = aA
		goto b
	}
	aB = aA
	goto i
B:
	w = c + 28
	W = e
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != 0 {
		goto J
	}
	if e != 0 {
		A = ai
		g = e
		goto u
	}
	goto H
K:
	u = 1
	v = 0
	V = c + 48
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != u {
		goto M
	}
	ay = *(*int32)(unsafe.Add(b, uint32(c+v<<5)))
	if uint32(l) <= 32768 {
		j = ay
		goto b
	}
	aB = ay
	goto i
v:
	ag = 1
	if uint32(g) <= uint32(ag) {
		goto N
	}
	ah = g
O:
	goto K
N:
	ah = ag
	goto O
x:
	am = p + 8
	*(*int32)(unsafe.Add(b, uint32(am))) = h
	an = p + 4
	*(*int32)(unsafe.Add(b, uint32(an))) = d
	E = *(*int32)(unsafe.Add(b, uint32(p)))
	if E == 56177744 {
		goto P
	}
	if E == 55510024 {
		goto Q
	}
	if base.B2i32(E != 55510072)|base.B2i32(uint32(h) < 2) != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aY != 255 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if aZ != 254 {
		goto a
	}
	F = al
	G = C
j:
	*(*int32)(unsafe.Add(b, uint32(an))) = G
	*(*int32)(unsafe.Add(b, uint32(am))) = F
a:
	p = p + 32
	D = D - 1
	goto w
P:
	if uint32(h) < 3 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aT != 239 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if aU != 187 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aV == 191 {
		F = h - ak
		G = d + ak
		goto j
	}
	goto a
Q:
	if uint32(h) < 2 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aW != 254 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if aX == 255 {
		F = al
		G = C
		goto j
	}
	goto a
z:
	a0 = *(*int32)(unsafe.Add(b, uint32(J)))
	H = H + base.B2i32(a0 == 0)
	I = I - 1
	J = J + 32
	goto y
d:
	O = O - 32
	P = t
	s = av
	goto D
G:
	q = *(*int32)(unsafe.Add(b, uint32(U)))
	if q == -1 {
		goto R
	}
	if 65535 < uint32(q) {
		x = 40
		goto e
	}
	if uint32(q-33) < 15 {
		x = 6
		goto e
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(int32(uint32(q)>>3)&536870908)+uint32(_consts[148])))
	if int32(uint32(a5)>>(uint(q)%32))&1 != 0 {
		goto S
	}
	aF = 1
T:
	x = aF
e:
	be = *(*int64)(unsafe.Add(b, uint32(au)))
	*(*int64)(unsafe.Add(b, uint32(au))) = x + be
	T = T - 1
	U = U - 4
	goto F
R:
	if l5 == 0 {
		x = 1000
		goto e
	}
	av = s - 1
	if uint32(av) <= uint32(t) {
		goto d
	}
	aw = O - aq - S
	if aw == 0 {
		goto d
	}
	base.MemoryCopy(m, f, f+32, aw)
	goto d
S:
	aF = 30
	goto T
M:
	bf = *(*int64)(unsafe.Add(b, uint32(V)))
	bg = *(*int64)(unsafe.Add(b, uint32(c+v<<5)+16))
	if uint64(bf) < uint64(bg) {
		goto U
	}
	ax = v
V:
	u = u + 1
	v = ax
	V = V + 32
	goto L
U:
	ax = u
	goto V
J:
	az = w - 12
	bh = *(*int64)(unsafe.Add(b, uint32(az)))
	bj = *(*float32)(unsafe.Add(b, uint32(w)))
	aI = base.F64_mul(base.F64_convert_i64_u(bh), base.F64_promote_f32(bj))
	if base.F64_lt(aI, float64(1.8446744073709552e+19)) != 0 {
		goto W
	}
	aG = -1
X:
	*(*int64)(unsafe.Add(b, uint32(az))) = aG
	w = w + 32
	W = W - 1
	goto I
W:
	aG = base.I64_trunc_sat_f64_u(aI)
	goto X
k:
	n = aE
	o = o + 1
	goto o
h:
	if l6 != 0 {
		goto Y
	}
	aH = float32(1)
Z:
	*(*float32)(unsafe.Add(b, uint32(i)+28)) = aH
	aE = n + 1
	goto k
r:
	if l5 != 0 {
		aE = n
		goto k
	}
	bi = *(*int64)(unsafe.Add(b, uint32(i)+16))
	*(*int64)(unsafe.Add(b, uint32(i)+16)) = bi + 500
	goto s
Y:
	aH = base.F32_demote_f64(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(o), float64(0.3)), base.F64_convert_i32_u(l4)), float64(1)))
	goto Z
}
func Fn22257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aR, c, ai, aS, O, aT, aU, aj, ak, aV, P, al, am, aW, aX int32
	var Q, an, ao, ap, aY, B, C, D, E, aZ, a0, F, w, a1, q, a2 int32
	var aq, G, ar, a3, as, at, x, R, a4, a5, a6, au, av, n, S, r int32
	var a7, a8, a9, ba, aw, ax, H, d, i, I, bb, ay, az, s, bc, aA int32
	var f, j, T, aB, aC, U, V, W, J, X, Y, Z, aD, o, bd, aa int32
	var be, bf, bg, aE, aF, h, ab, ac, g, K, L, bh, aG, p, bi, ad int32
	var bj, bk, aH, bl, aI, aJ, aK, aL, t, y, k, e, ae, aM, z, bm int32
	var af, aN, ag, ah, u, v, bn, bo, aO, bp, N, aP, l, bq, br, bs int32
	var bt, bu, aQ, bv int32
	var bw int64
	A = 0
	aR = m.G0
	c = aR - 1072
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai&-2 != 2 {
		goto m
	}
	O = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 6 {
		goto n
	}
	aj = 1
	m.StepsLeft = b - 1
	ak = Fn710(m, O, aj)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ak != 0 {
		P = ak
		goto h
	}
	B = O
	C = aj
	D = 9
	E = 4
f:
	m.StepsLeft = b - 1
	Fn693(m, D, C, 0, E, B)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	m.G0 = c + 1072
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn22198(m, F, 3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn22256(m, aX, c+4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P + 16
	G = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bw = *(*int64)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	ar = Fn5034(m, G+17)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(bw, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	as = ar + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + as
	at = G
	x = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto p
	}
	N = c + 8
	aP = 0
	l = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bq - l - 16
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(aP)
	if w != 56177744 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bs == 4 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bt | 512
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bu&64 != 0 {
		goto q
	}
	aQ = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	m.StepsLeft = b - 1
	Fn4986(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = a0
	goto e
m:
	m.StepsLeft = b - 1
	Fn692(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		B = A
		C = A
		D = 1
		E = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	al = l0 - -64
	am = 9
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW != 7 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if ai == 2 {
		F = A
		goto e
	}
	Q = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an == 6 {
		goto s
	}
	if an == 1 {
		F = A
		goto e
	}
	ao = 3
	m.StepsLeft = b - 1
	ap = Fn710(m, Q, ao)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ap != 0 {
		F = ap
		goto e
	}
	B = Q
	C = ao
	D = am
	E = 5
	goto f
n:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aU
	goto h
t:
	B = al
	C = 2
	D = am
	E = 6
	goto f
p:
	R = c + 560
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+40, c+36, R+x<<2, 127-x, c+44)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	au = a5 + x
	av = au << 2
	n = av + R
	*(*int32)(unsafe.Add(a, uint32(n))) = 38
	if x != 0 {
		goto u
	}
	S = -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = S + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(S+c+564)))
	if a7 != 38 {
		S = r
		goto v
	}
	if av == r {
		goto w
	}
	if r != 0 {
		goto x
	}
y:
	aw = r
	ax = c + 560 + r
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = ax
	i = aw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = c + 48 + i
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb == 35 {
		goto B
	}
	aJ = 0
	aK = d + 4
	if base.B2i32(H == aJ)|base.B2i32(aK != n) == aJ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 38
	aL = aK
D:
	k = 4
	e = aL
b:
	ae = -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	z = ae + aM
	bm = *(*int32)(unsafe.Add(a, uint32(ae+e+aM)))
	if bm != 38 {
		ae = z
		goto E
	}
	af = k + i
	aN = z + e
	if uint32(aN) <= uint32(e) {
		goto F
	}
	if z != 0 {
		goto G
	}
H:
	ag = aN
	ah = z + af
I:
	if uint32(ag) < uint32(n) {
		d = ag
		i = ah
		goto A
	}
	u = 0
	v = ah
c:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32, int32, int32, int32))(m, c+48, v>>2, c+8, base.B2i32(H == 0))
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aO = u
J:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = bp
	x = aO
	goto o
u:
	aw = 0
	ax = R
	goto z
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, c+560, au, c+8, base.B2i32(a8 == 0))
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aO = 0
	goto J
x:
	base.MemoryCopy(m, c+48, c+560, r)
	goto y
d:
	base.MemoryCopy(m, I, d, t)
	k = t
	e = y
	goto b
K:
	if f == 0 {
		k = f
		e = j
		goto b
	}
	t = f
	y = j
	goto d
L:
	if g != 0 {
		t = g
		y = h
		goto d
	}
	k = g
	e = h
	goto b
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != 120 {
		goto M
	}
	aA = 12
	f = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + d
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = 0
	if base.B2i32(base.B2i32(uint32(T-48) < 10)|base.B2i32(uint32(T-97) < 6) == aB)&base.B2i32(5 < uint32(T-65)) == aB {
		goto O
	}
	aC = 0
	if base.B2i32(H == aC)|base.B2i32(j != n) == aC {
		goto P
	}
Q:
	if uint32(f>>2-12) < 4294967288 {
		goto K
	}
	W = 0
	J = d + aA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(j) {
		goto S
	}
	aD = q + aq<<2
	o = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(aD) {
		goto U
	}
V:
	if uint32(o) < uint32(aD) {
		goto W
	}
	if f != 0 {
		t = f
		y = j
		goto d
	}
	k = f
	e = j
	goto b
X:
	aF = 0
	h = s + d + 8
	if base.B2i32(H == aF)|base.B2i32(h != n) == aF {
		goto Y
	}
Z:
	g = s + 8
	if uint32(g>>2-13) < 4294967286 {
		goto L
	}
	K = 0
	L = d + 8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < uint32(h) {
		goto ab
	}
	aG = q + aq<<2
	p = q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(aG) {
		goto ad
	}
ae:
	if uint32(p) < uint32(aG) {
		goto af
	}
	if g != 0 {
		t = g
		y = h
		goto d
	}
	k = g
	e = h
	goto b
M:
	az = ay
	s = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32(az-48) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s+d+12)))
	az = bc
	s = s + 4
	goto ag
O:
	f = f + 4
	goto N
ah:
	if U == 0 {
		u = V
		v = i
		goto c
	}
	base.MemoryCopy(m, c+560, d, U)
	u = V
	v = i
	goto c
P:
	U = n - d
	V = U >> 2
	if V < 12 {
		goto ah
	}
	goto Q
S:
	X = W << 4
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(Y) <= 57 {
		Z = X - 48
		goto j
	}
	if 97 <= uint32(Y) {
		Z = X - 87
		goto j
	}
	Z = X - 55
j:
	W = Z + Y
	J = J + 4
	goto R
k:
	o = o + 16
	goto T
U:
	bd = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aa = W - bd
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aa) < uint32(be) {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(bf) < uint32(aa) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	goto V
W:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 59 {
		goto ai
	}
	aE = 0
aj:
	aL = d + aE + f
	goto D
ai:
	aE = 4
	goto aj
ak:
	if ab == 0 {
		u = ac
		v = i
		goto c
	}
	base.MemoryCopy(m, c+560, d, ab)
	u = ac
	v = i
	goto c
Y:
	ab = n - d
	ac = ab >> 2
	if ac < 13 {
		goto ak
	}
	goto Z
al:
	if g != 0 {
		t = g
		y = h
		goto d
	}
	k = g
	e = h
	goto b
ab:
	if 429496729 < uint32(K) {
		goto al
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	K = bh + K*10 - 48
	L = L + 4
	goto aa
l:
	p = p + 16
	goto ac
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ad = K - bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ad) < uint32(bj) {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(bk) < uint32(ad) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	goto ae
af:
	aH = 4
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl == 59 {
		goto am
	}
	aI = 0
an:
	k = aH
	e = d + aI + s + 8
	goto b
am:
	aI = aH
	goto an
C:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 38
	u = 1
	v = i
	goto c
F:
	ag = e
	ah = af
	goto I
G:
	base.MemoryCopy(m, c+48+af, e, z)
	goto H
q:
	aQ = 6
	goto r
}
func Fn23017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aL, b9, c, ca, cb, cc, cd, ce, cf, cg, ch, ci, aM, cj, ck, X int32
	var cl, cm, cn, Y, Z, co, cp, cq, f, cr, cs, ct, aN, aa, cu, cv int32
	var cw, aO, cx, E, s, cy, cz, cA, cB, cC, aP, cD, i, cE, cF, cG int32
	var cH, cI, aQ, cJ, cK, aR, aS, aT, t, aU, ab, cL, cM, cN, ac, aV int32
	var aW, cO, cP, cQ, cR, cS, cT, cU, cV, aX, aY, aZ, F, G, p, cW int32
	var j, ad, H, a0, u, ae, a1, a2, af, a3, ag, ah, ai, a4, a5, a6 int32
	var aj, a7, a8, cX, cY, v, a9, ba, bb, I, J, k, cZ, l, ak, bc int32
	var bd, c0, al, K, be, w, am, bf, bg, an, bh, bi, bj, ao, ap, bk int32
	var bl, bm, aq, bn, bo, bp, c1, c2, L, bq, br, bs, N, O, n, c3 int32
	var o, ar, bt, bu, c4, as, P, bv, x, at, bw, bx, au, by, av, q int32
	var c5, y, aw, Q, bz, bA, bB, bC, bD, bE, bF, z, R, S, c6, c7 int32
	var c8, c9, da, ax, ay, bG, bH, bI, az, bJ, bK, db, dc, aA, bL, bM int32
	var bN, T, A, g, dd, r, aB, bO, de, aC, bP, bQ, B, df, aD, C int32
	var dg, bR, aE, aF, bS, e, d, D, bT, bU, aG, dh, bV, U, bW, di int32
	var dj, bX, bY, bZ, b0, b1, dk, dl, dm, dn, V, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, aH, aI, b2 int32
	var b3, b4, aJ, b5, b6, dG, dH, b7, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, W, dS, dT, h int32
	var aK, b8, dU int64
	_, _, _, _, _, _, _, _, _, _ = ca, cc, cj, cl, cs, cz, cJ, df, di, dl
	aL = 0
	b9 = m.G0
	c = b9 - 1328
	m.G0 = c
	m.StepsLeft = a - 1
	ca = Fn3193(m, l0, aL, aL)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 4294967292 < uint32(l2-19) {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l5
	m.StepsLeft = a - 1
	cc = Fn4500(m, c+32, 0, 8402868, c+16)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	cf = Fn3211(m, ce, 2, c+304, 0)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn4986(m, ch)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if cf != 0 {
		goto h
	}
	if l8 == 0 {
		goto b
	}
	aM = 0
	m.StepsLeft = a - 1
	cj = Fn4500(m, l8, aM, 8617929, aM)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
b:
	h = -1
c:
	m.G0 = c + 1328
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
h:
	switch l2 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	}
	switch l2 - 16 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	b7 = -1
	if l8 == 0 {
		h = b7
		goto c
	}
	m.StepsLeft = a - 1
	dI = Fn5043(m, 8684685)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = dI
	h = b7
	goto c
d:
	m.StepsLeft = a - 1
	dS = Fn5043(m, W)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = dS
	goto b
e:
	if l8 == 0 {
		goto b
	}
	W = 8796168
	goto d
i:
	W = 8770945
	goto d
j:
	if l8 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	dQ = Fn5043(m, 8684354)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = dQ
	goto b
k:
	if l8 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	dO = Fn5043(m, 8684337)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = dO
	goto b
l:
	if l8 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	dM = Fn5043(m, 8684337)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = dM
	goto b
A:
	m.StepsLeft = a - 1
	dK = Fn23018(m, c+240, 32, l6)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = dK
	h = 0
	goto c
t:
	if uint32(l4) <= 15 {
		goto l
	}
	aA = c + 32
	*(*int64)(unsafe.Add(b, uint32(aA)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(aA)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(b, uint32(aA))) = 0
	bL = 1024
	if uint32(bL) <= uint32(l1) {
		goto B
	}
	bM = l1
C:
	bN = l1
	T = bM
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = c + 304
	m.StepsLeft = a - 1
	g = Fn3180(m, l0, A, T)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if g != 0 {
		goto E
	}
	e = c + 240
	d = c + 32
	D = c + 56
	bT = *(*int32)(unsafe.Add(b, uint32(d)))
	bU = 63
	aG = bT & bU
	dh = 128
	*(*uint8)(unsafe.Add(b, uint32(D+aG))) = uint8(dh)
	bV = aG + 1
	U = aG ^ bU
	if 7 < uint32(U) {
		goto F
	}
	if U != 0 {
		goto G
	}
H:
	bW = 64
	m.StepsLeft = a - 1
	di = Fn3230(m, d, D, bW)
	b = m.M
	a = m.StepsLeft
	dj = *(*int32)(unsafe.Add(b, uint32(d)))
	bX = 0
	bY = bW
	bZ = dj
I:
	b0 = bY - 8
	if b0 != 0 {
		goto J
	}
K:
	b1 = bZ << 3
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = b1
	*(*int32)(unsafe.Add(b, uint32(d))) = b1
	dk = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+84)) = dk
	m.StepsLeft = a - 1
	dl = Fn3230(m, d, D, 64)
	b = m.M
	a = m.StepsLeft
	dm = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dm)
	dn = *(*int32)(unsafe.Add(b, uint32(d)+8))
	V = 8
	do = int32(uint32(dn) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(b, uint32(d)+10)))
	*(*uint8)(unsafe.Add(b, uint32(e)+2)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+11)))
	*(*uint8)(unsafe.Add(b, uint32(e)+3)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*uint8)(unsafe.Add(b, uint32(e)+4)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(b, uint32(d)+12))
	dt = int32(uint32(ds) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(b, uint32(e)+5)) = uint8(dt)
	du = int32(*(*uint16)(unsafe.Add(b, uint32(d)+14)))
	*(*uint8)(unsafe.Add(b, uint32(e)+6)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	*(*uint8)(unsafe.Add(b, uint32(e)+7)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(b, uint32(d)+16))
	*(*uint8)(unsafe.Add(b, uint32(e)+8)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(b, uint32(d)+16))
	dy = int32(uint32(dx) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(b, uint32(e)+9)) = uint8(dy)
	dz = int32(*(*uint16)(unsafe.Add(b, uint32(d)+18)))
	*(*uint8)(unsafe.Add(b, uint32(e)+10)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(d)+19)))
	*(*uint8)(unsafe.Add(b, uint32(e)+11)) = uint8(dA)
	dB = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*uint8)(unsafe.Add(b, uint32(e)+12)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(b, uint32(d)+20))
	dD = int32(uint32(dC) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(b, uint32(e)+13)) = uint8(dD)
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(d)+22)))
	*(*uint8)(unsafe.Add(b, uint32(e)+14)) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(d)+23)))
	*(*uint8)(unsafe.Add(b, uint32(e)+15)) = uint8(dF)
	m.StepsLeft = a - 1
	Fn24541(m, d, 152)
	b = m.M
	a = m.StepsLeft
	aH = e
	aI = l3
	b2 = 16
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if b3 == b4 {
		goto M
	}
	b6 = b3 - b4
N:
	if b6 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	dG = Fn23018(m, e, 16, l6)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = dG
	h = 0
	goto c
u:
	if uint32(l4) <= 19 {
		goto k
	}
	L = c + 32
	*(*int32)(unsafe.Add(b, uint32(L)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(L)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(L))) = -1167088121787636991
	bq = 1024
	if uint32(bq) <= uint32(l1) {
		goto O
	}
	br = l1
P:
	bs = l1
	N = br
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = c + 304
	m.StepsLeft = a - 1
	n = Fn3180(m, l0, O, N)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if n != 0 {
		goto R
	}
	av = c + 240
	q = c + 32
	c5 = m.G0
	y = c5 - 16
	m.G0 = y
	aw = *(*int32)(unsafe.Add(b, uint32(q)+20))
	Q = 16711935
	bz = 8
	bA = 24
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = base.I32_rotr(aw&Q, bz) | base.I32_rotr(aw, bA)&Q
	bB = *(*int32)(unsafe.Add(b, uint32(q)+24))
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = base.I32_rotr(bB&Q, bz) | base.I32_rotr(bB, bA)&Q
	bC = 56
	bD = int32(uint32(aw)>>3) & 63
	if uint32(bD) < uint32(bC) {
		goto S
	}
	bE = 120
T:
	m.StepsLeft = a - 1
	Fn1552(m, q, 9700592, bE-bD)
	b = m.M
	a = m.StepsLeft
	bF = 8
	m.StepsLeft = a - 1
	Fn1552(m, q, y+bF, bF)
	b = m.M
	a = m.StepsLeft
	z = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z != 20 {
		goto V
	}
	m.StepsLeft = a - 1
	Fn24541(m, q, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = y + 16
	ax = av
	ay = l3
	bG = 20
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bH == bI {
		goto X
	}
	bK = bH - bI
Y:
	if bK != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	db = Fn23018(m, av, 20, l6)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = db
	h = 0
	goto c
v:
	if uint32(l4) <= 31 {
		goto Z
	}
	v = c + 32
	*(*int64)(unsafe.Add(b, uint32(v)+32)) = 0
	*(*int64)(unsafe.Add(b, uint32(v)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(b, uint32(v)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(b, uint32(v))) = -4942790177982912921
	a9 = 1024
	if uint32(a9) <= uint32(l1) {
		goto aa
	}
	ba = l1
ab:
	bb = l1
	I = ba
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = c + 304
	m.StepsLeft = a - 1
	k = Fn3180(m, l0, J, I)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if k != 0 {
		goto ad
	}
	bi = c + 240
	bj = 32
	m.StepsLeft = a - 1
	Fn24718(m, bi, c+bj, bj)
	b = m.M
	a = m.StepsLeft
	ao = bi
	ap = l3
	bk = 32
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bl == bm {
		goto af
	}
	bo = bl - bm
ag:
	if bo == 0 {
		goto A
	}
	if l8 == 0 {
		goto b
	}
	bp = 8684337
ah:
	m.StepsLeft = a - 1
	c1 = Fn5043(m, bp)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = c1
	goto b
w:
	if uint32(l4) <= 63 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn24719(m, c+32, 7640891576956012808, -4942790177534073029, 4354685564936845355, -6534734903238641935, 5840696475078001361, -7276294671716946913, 2270897969802886507, 6620516959819538809)
	b = m.M
	a = m.StepsLeft
	aX = 1024
	if uint32(aX) <= uint32(l1) {
		goto ai
	}
	aY = l1
aj:
	aZ = l1
	F = aY
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = c + 304
	m.StepsLeft = a - 1
	p = Fn3180(m, l0, G, F)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if p != 0 {
		goto al
	}
	ag = c + 240
	m.StepsLeft = a - 1
	Fn24720(m, ag, c+32, 64)
	b = m.M
	a = m.StepsLeft
	ah = ag
	ai = l3
	a4 = 64
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if a5 == a6 {
		goto an
	}
	a8 = a5 - a6
ao:
	if a8 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	cX = Fn23018(m, ag, 64, l6)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = cX
	h = 0
	goto c
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = l5
	m.StepsLeft = a - 1
	cl = Fn4500(m, c+32, 0, 8402868, c)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(b, uint32(c)+32))
	Y = 0
	m.StepsLeft = a - 1
	Z = Fn3214(m, cn, 8808683, Y, Y, Y)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn4986(m, cp)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn3199(m, Z, -1)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cs = Fn3174(m, Z, 3)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aN == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	aa = Fn7118(m, f+16, aN)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aa == 0 {
		goto ap
	}
	E = 0
	m.StepsLeft = a - 1
	s = Fn10823(m, aa, E, E, E, E, 134)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cz = Fn6331(m, aa)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if cB&64 != 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(b, uint32(f)))
	aP = cC - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = aP
	if aP != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
m:
	if s == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	i = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if i != 0 {
		goto ar
	}
as:
	m.StepsLeft = a - 1
	Fn8248(m, s)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if l8 == 0 {
		goto b
	}
	W = 8783615
	goto d
x:
	X = 57193876
	goto f
y:
	X = 57194140
	goto f
z:
	X = 57194668
	goto f
ap:
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if cv&64 != 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(b, uint32(f)))
	aO = cw - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = aO
	if aO != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
n:
	if l8 == 0 {
		goto b
	}
	goto i
aq:
	if l8 != 0 {
		goto i
	}
	goto b
at:
	aQ = 0
	m.StepsLeft = a - 1
	cJ = Fn3193(m, l0, aQ, aQ)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aR = 1024
	if uint32(aR) <= uint32(l1) {
		goto au
	}
	aS = l1
av:
	aT = l1
	t = aS
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto o
	}
	aU = c + 304
	m.StepsLeft = a - 1
	ab = Fn3180(m, l0, aU, t)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if ab == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	cM = Fn8459(m, i, aU, ab)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto p
	}
	ac = aT - ab
	if uint32(ac) < uint32(t) {
		goto ax
	}
	aV = t
ay:
	aT = ac
	t = aV
	goto aw
ar:
	m.StepsLeft = a - 1
	cF = Fn8457(m, i, X)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto at
	}
	m.StepsLeft = a - 1
	Fn8452(m, i)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto as
au:
	aS = aR
	goto av
az:
	m.StepsLeft = a - 1
	Fn8248(m, s)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8452(m, i)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cU = Fn23018(m, l3, l4, l6)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = cU
	h = 0
	goto c
p:
	m.StepsLeft = a - 1
	Fn8248(m, s)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8452(m, i)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if l8 == 0 {
		goto b
	}
	W = 8684354
	goto d
aA:
	aW = 0
	m.StepsLeft = a - 1
	cO = Fn7608(m, i, l3, l4, s, aW, aW)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 1 {
		goto az
	}
	goto p
o:
	goto aA
ax:
	aV = ac
	goto ay
ai:
	aY = aX
	goto aj
al:
	j = c + 32
	aK = *(*int64)(unsafe.Add(b, uint32(j)+64))
	b8 = aK + base.I64_extend_i32_u(p)<<3
	*(*int64)(unsafe.Add(b, uint32(j)+64)) = b8
	ad = int32(uint32(base.I32_wrap_i64(aK))>>3) & 127
	if uint64(b8) < uint64(aK) {
		goto aB
	}
aC:
	H = 128 - ad
	if uint32(p) < uint32(H) {
		goto aD
	}
	a0 = c + 112
	if H != 0 {
		goto aE
	}
aF:
	m.StepsLeft = a - 1
	Fn16845(m, j, a0)
	b = m.M
	a = m.StepsLeft
	u = H
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(p) <= uint32(u+127) {
		goto aH
	}
	m.StepsLeft = a - 1
	Fn16845(m, j, G+u)
	b = m.M
	a = m.StepsLeft
	u = u + 128
	goto aG
aI:
	af = aZ - p
	if uint32(af) < uint32(F) {
		goto aJ
	}
	a3 = F
aK:
	aZ = af
	F = a3
	goto ak
aB:
	dU = *(*int64)(unsafe.Add(b, uint32(j)+72))
	*(*int64)(unsafe.Add(b, uint32(j)+72)) = dU + 1
	goto aC
q:
	a2 = p - ae
	if a2 != 0 {
		goto aL
	}
aM:
	goto aI
aD:
	ae = 0
	a1 = ad
	goto q
aE:
	base.MemoryCopy(m, ad+a0, G, H)
	goto aF
aH:
	ae = u
	a1 = 0
	goto q
aL:
	base.MemoryCopy(m, j+a1+80, G+ae, a2)
	goto aM
aJ:
	a3 = af
	goto aK
an:
	aj = 1
	a7 = a4 - aj
	if a7 != 0 {
		ah = ah + aj
		ai = ai + aj
		a4 = a7
		goto am
	}
	a8 = 0
	goto ao
Z:
	if l8 == 0 {
		goto b
	}
	bp = 8684354
	goto ah
aa:
	ba = a9
	goto ab
ad:
	l = c + 32
	ak = *(*int32)(unsafe.Add(b, uint32(l)+32))
	bc = 3
	bd = ak + k<<(uint(bc)%32)
	*(*int32)(unsafe.Add(b, uint32(l)+32)) = bd
	c0 = *(*int32)(unsafe.Add(b, uint32(l)+36))
	*(*int32)(unsafe.Add(b, uint32(l)+36)) = c0 + base.B2i32(uint32(bd) < uint32(ak)) + int32(uint32(k)>>29)
	al = int32(uint32(ak)>>(uint(bc)%32)) & 63
	K = 64 - al
	if uint32(k) < uint32(K) {
		goto aN
	}
	be = c + 72
	if K != 0 {
		goto aO
	}
aP:
	m.StepsLeft = a - 1
	Fn16839(m, l, be)
	b = m.M
	a = m.StepsLeft
	w = K
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(w+63) {
		goto aR
	}
	m.StepsLeft = a - 1
	Fn16839(m, l, J+w)
	b = m.M
	a = m.StepsLeft
	w = w - -64
	goto aQ
aS:
	an = bb - k
	if uint32(an) < uint32(I) {
		goto aT
	}
	bh = I
aU:
	bb = an
	I = bh
	goto ac
r:
	bg = k - am
	if bg != 0 {
		goto aV
	}
aW:
	goto aS
aN:
	am = 0
	bf = al
	goto r
aO:
	base.MemoryCopy(m, al+be, J, K)
	goto aP
aR:
	am = w
	bf = 0
	goto r
aV:
	base.MemoryCopy(m, l+bf+40, J+am, bg)
	goto aW
aT:
	bh = an
	goto aU
af:
	aq = 1
	bn = bk - aq
	if bn != 0 {
		ao = ao + aq
		ap = ap + aq
		bk = bn
		goto ae
	}
	bo = 0
	goto ag
O:
	br = bq
	goto P
R:
	o = c + 32
	ar = *(*int32)(unsafe.Add(b, uint32(o)+20))
	bt = 3
	bu = ar + n<<(uint(bt)%32)
	*(*int32)(unsafe.Add(b, uint32(o)+20)) = bu
	c4 = *(*int32)(unsafe.Add(b, uint32(o)+24))
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = c4 + base.B2i32(uint32(bu) < uint32(ar)) + int32(uint32(n)>>29)
	as = int32(uint32(ar)>>(uint(bt)%32)) & 63
	P = 64 - as
	if uint32(n) < uint32(P) {
		goto aX
	}
	bv = c + 60
	if P != 0 {
		goto aY
	}
aZ:
	m.StepsLeft = a - 1
	Fn1555(m, o, bv)
	b = m.M
	a = m.StepsLeft
	x = P
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n) <= uint32(x+63) {
		goto a1
	}
	m.StepsLeft = a - 1
	Fn1555(m, o, O+x)
	b = m.M
	a = m.StepsLeft
	x = x - -64
	goto a0
a2:
	au = bs - n
	if uint32(au) < uint32(N) {
		goto a3
	}
	by = N
a4:
	bs = au
	N = by
	goto Q
s:
	bx = n - at
	if bx != 0 {
		goto a5
	}
a6:
	goto a2
aX:
	at = 0
	bw = as
	goto s
aY:
	base.MemoryCopy(m, as+bv, O, P)
	goto aZ
a1:
	at = x
	bw = 0
	goto s
a5:
	base.MemoryCopy(m, o+bw+28, O+at, bx)
	goto a6
a3:
	by = au
	goto a4
S:
	bE = bC
	goto T
V:
	R = av + z
	S = q + z
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(S)+3)))
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(c6)
	c7 = int32(*(*uint16)(unsafe.Add(b, uint32(S)+2)))
	*(*uint8)(unsafe.Add(b, uint32(R+1))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(b, uint32(S)))
	c9 = int32(uint32(c8) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(R+2))) = uint8(c9)
	da = *(*int32)(unsafe.Add(b, uint32(S)))
	*(*uint8)(unsafe.Add(b, uint32(R+3))) = uint8(da)
	z = z + 4
	goto U
X:
	az = 1
	bJ = bG - az
	if bJ != 0 {
		ax = ax + az
		ay = ay + az
		bG = bJ
		goto W
	}
	bK = 0
	goto Y
B:
	bM = bL
	goto C
E:
	r = c + 32
	aB = *(*int32)(unsafe.Add(b, uint32(r)))
	bO = (aB + g) & 536870911
	*(*int32)(unsafe.Add(b, uint32(r))) = bO
	de = *(*int32)(unsafe.Add(b, uint32(r)+4))
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = de + base.B2i32(uint32(bO) < uint32(aB)) + int32(uint32(g)>>29)
	aC = aB & 63
	if aC != 0 {
		goto a7
	}
	aD = A
	C = g
a8:
	if uint32(C) < 64 {
		goto a9
	}
	m.StepsLeft = a - 1
	dg = Fn3230(m, r, aD, C&-64)
	b = m.M
	a = m.StepsLeft
	bR = dg
	aE = C & 63
ba:
	if aE == 0 {
		goto g
	}
	base.MemoryCopy(m, c+56, bR, aE)
g:
	aF = bN - g
	if uint32(aF) < uint32(T) {
		goto bb
	}
	bS = T
bc:
	bN = aF
	T = bS
	goto D
a7:
	bP = c + 56
	bQ = bP + aC
	B = 64 - aC
	if uint32(g) < uint32(B) {
		goto bd
	}
	if B != 0 {
		goto be
	}
bf:
	m.StepsLeft = a - 1
	df = Fn3230(m, r, bP, 64)
	b = m.M
	a = m.StepsLeft
	aD = A + B
	C = g - B
	goto a8
bd:
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, bQ, A, g)
	goto g
be:
	base.MemoryCopy(m, bQ, A, B)
	goto bf
a9:
	bR = aD
	aE = C
	goto ba
bb:
	bS = aF
	goto bc
F:
	bX = bV
	bY = U
	bZ = bT
	goto I
G:
	base.MemoryFill(m, bV+D, int32(0), U)
	goto H
J:
	base.MemoryFill(m, bX+D, int32(0), b0)
	goto K
M:
	aJ = 1
	b5 = b2 - aJ
	if b5 != 0 {
		aH = aH + aJ
		aI = aI + aJ
		b2 = b5
		goto L
	}
	b6 = 0
	goto N
}
func Fn23027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, br, c, am, bs, bt, bu, an, bv, bw, e, i, ao, ap, bx, by int32
	var aq, bz, bA, q, ar, as, P, at, au, bB, bC, Q, bD, bE, av, aw int32
	var bF, ax, u, v, bG, R, S, bH, ay, az, bI, aA, w, x, bJ, T int32
	var U, bK, aB, aC, aD, aE, bL, bM, aF, bN, bO, aG, bP, aH, y, z int32
	var bQ, V, W, bR, aI, aJ, aK, aL, bS, bT, aM, bU, bV, bW, j, k int32
	var l, X, aN, aO, aP, Y, A, aQ, aR, Z, B, aS, aT, aa, C, aU int32
	var f, g, r, h, bX, D, E, ab, ac, aV, ad, aW, aX, ae, F, G int32
	var H, n, o, p, I, J, aY, aZ, af, a0, a1, a2, K, s, bY, bZ int32
	var a3, a4, b0, b1, b2, a5, b3, b4, b5, b6, b7, ag, ah, L, a6, b8 int32
	var a7, a8, N, O, b9, ai, aj, ca, a9, ba, bb, bc, cb, cc, cd, bd int32
	var ce, cf, cg, ch, ci, cj, ck, be, bf, cl, cm, cn, bg, co, cp, cq int32
	var bh, cr, t, cs, ct, cu, bi, cv, cw, bj, cx, cy, cz, bk, cA, cB int32
	var cC, cD, cE, cF, cG, cH, bl, cI, cJ, cK, bm, cL, cM, bn, cN, bo int32
	var cO, cP, cQ, cR, cS, ak, bp, cT, cU, cV, cW, cX, bq, d int32
	_, _, _, _, _, _, _, _, _, _, _ = bz, bD, bN, bU, b3, ce, co, cA, cL, cO, cW
	al = 0
	br = m.G0
	c = br - 1168
	m.G0 = c
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if am&16 != 0 {
		d = al
		goto a
	}
	if am&4 != 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	Fn23013(m, bu, an+16, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	base.MemoryFill(m, c+656, int32(0), int32(512))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 101 <= uint32(i) {
		goto p
	}
	if i == 0 {
		goto e
	}
	base.MemoryCopy(m, c+656, e+16, i)
e:
	aw = c + 756
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = 7
	u = bF & 511
	v = ax
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto r
	}
	if u == 0 {
		goto h
	}
	R = aw
	S = ax
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto h
	}
	bH = 55
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bH)
	ay = 1
	R = R + ay
	S = S - ay
	goto s
a:
	m.G0 = c + 1168
	m.StepsLeft = b
	return d
o:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bs != 0 {
		d = al
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = base.B2i32(bt == 0)
	goto a
b:
	m.StepsLeft = b
	return 0
p:
	if 257 <= uint32(i) {
		goto t
	}
	q = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = q + (e + i)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar-85))))
	if as == 0 {
		goto v
	}
	if as != 47 {
		goto w
	}
	P = q + i - 101
	if P < 156 {
		goto x
	}
v:
	at = 2
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au == 0 {
		d = at
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC + Q
	m.StepsLeft = b - 1
	bD = Fn4500(m, au, 4096, 8465321, c+Q)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	d = at
	goto a
t:
	ao = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		d = ao
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = by + aq
	m.StepsLeft = b - 1
	bz = Fn4500(m, ap, 4096, 8465321, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	d = ao
	goto a
x:
	if P != 0 {
		goto y
	}
z:
	av = 100 - q
	if av == 0 {
		goto e
	}
	base.MemoryCopy(m, c+656, ar-84, av)
	goto e
w:
	q = q + 1
	goto u
y:
	base.MemoryCopy(m, c+1001, e+16, P)
	goto z
A:
	az = c + 780
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = 11
	w = bI
	x = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto C
	}
	if w == 0 {
		goto D
	}
	T = az
	U = aA
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		aC = -1
		goto i
	}
	bK = 55
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bK)
	aB = 1
	T = T + aB
	U = U - aB
	goto E
r:
	bG = u&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(v+(aw-1)))) = uint8(bG)
	u = int32(uint32(u) >> 3)
	v = v - 1
	goto q
h:
	goto A
F:
	if aC == -1 {
		goto G
	}
	aG = c + 792
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = 11
	y = bP
	z = aH
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto I
	}
	if y == 0 {
		goto J
	}
	V = aG
	W = aH
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		aJ = -1
		goto j
	}
	bR = 55
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bR)
	aI = 1
	V = V + aI
	W = W - aI
	goto K
C:
	bJ = w&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(x+(az-1)))) = uint8(bJ)
	w = int32(uint32(w) >> 3)
	x = x - 1
	goto B
i:
	goto F
D:
	aC = 0
	goto i
G:
	aD = 2
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		d = aD
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + aF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bM + aF
	m.StepsLeft = b - 1
	bN = Fn4500(m, aE, 4096, 8465406, c+32)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	d = aD
	goto a
L:
	if aJ == -1 {
		goto M
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint8)(unsafe.Add(a, uint32(c)+812)) = uint8(bW)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if j == 0 {
		goto k
	}
	k = c + 813
	l = j + 16
	X = 99
	if (k^l)&3 != 0 {
		goto N
	}
	aN = 0
	if base.B2i32(l&3 == aN)|0 == aN {
		goto O
	}
	f = l
	g = X
	r = 1
	h = k
d:
	if r == 0 {
		K = f
		s = h
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bX == 0)|base.B2i32(uint32(g) < 4) != 0 {
		F = f
		G = h
		H = g
		goto l
	}
	D = f
	E = h
	ab = g
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = -2139062144
	if (16843008-ac|ac)&aV != aV {
		n = D
		o = E
		p = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	ad = 4
	aW = E + ad
	aX = D + ad
	ae = ab - ad
	if 3 < uint32(ae) {
		D = aX
		E = aW
		ab = ae
		goto P
	}
	F = aX
	G = aW
	H = ae
l:
	if H == 0 {
		K = F
		s = G
		goto f
	}
	n = F
	o = G
	p = H
c:
	I = n
	J = o
	aY = p
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aZ)
	if aZ == 0 {
		K = I
		s = J
		goto f
	}
	af = 1
	a0 = J + af
	a1 = I + af
	a2 = aY - af
	if a2 != 0 {
		I = a1
		J = a0
		aY = a2
		goto Q
	}
	K = a1
	s = a0
f:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bY)
	m.StepsLeft = b - 1
	bZ = Fn24556(m, K)
	a = m.M
	b = m.StepsLeft
	if uint32(bZ+(s-k)) < 100 {
		goto k
	}
	a3 = 2
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		d = a3
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b2 + a5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b1 + a5
	m.StepsLeft = b - 1
	b3 = Fn4500(m, a4, 4096, 8465003, c+128)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	d = a3
	goto a
I:
	bQ = y&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(z+(aG-1)))) = uint8(bQ)
	y = int32(uint32(y) >> 3)
	z = z - 1
	goto H
j:
	goto L
J:
	aJ = 0
	goto j
M:
	aK = 2
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == 0 {
		d = aK
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e + aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bT + aM
	m.StepsLeft = b - 1
	bU = Fn4500(m, aL, 4096, 8465586, c+48)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	d = aK
	goto a
k:
	b5 = 12336
	*(*uint16)(unsafe.Add(a, uint32(c)+919)) = uint16(b5)
	*(*int64)(unsafe.Add(a, uint32(c)+804)) = 2314885530818453536
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	*(*uint8)(unsafe.Add(a, uint32(c)+917)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(c)+913)) = b7
	ag = c + 656
	ah = 512
	L = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	a7 = c + 804
	a8 = 7
	N = L
	O = a8
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto U
	}
	if N == 0 {
		goto V
	}
	ai = a7
	aj = a8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 0 {
		ba = -1
		goto m
	}
	ca = 55
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ca)
	a9 = 1
	ai = ai + a9
	aj = aj - a9
	goto W
N:
	F = l
	G = k
	H = X
	goto l
O:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aO)
	if aO == 0 {
		goto X
	}
	aP = 98
	Y = c + 814
	A = j + 17
	if base.B2i32(A&3 == 0)|0 != 0 {
		f = A
		g = aP
		r = 1
		h = Y
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aQ)
	if aQ == 0 {
		n = A
		o = Y
		p = aP
		goto c
	}
	aR = 97
	Z = c + 815
	B = j + 18
	if base.B2i32(B&3 == 0)|0 != 0 {
		f = B
		g = aR
		r = 1
		h = Z
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aS)
	if aS == 0 {
		n = B
		o = Z
		p = aR
		goto c
	}
	aT = 96
	aa = c + 816
	C = j + 19
	if base.B2i32(C&3 == 0)|0 != 0 {
		f = C
		g = aT
		r = 1
		h = aa
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aU)
	if aU == 0 {
		n = C
		o = aa
		p = aT
		goto c
	}
	f = j + 20
	g = 95
	r = 1
	h = c + 817
	goto d
X:
	n = l
	o = k
	p = X
	goto c
S:
	a6 = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ag = ag + a6
	ah = ah - a6
	L = L + b8
	goto R
Y:
	if ba == -1 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	cj = Fn3184(m, ci, c+656, 512)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj != 512 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+104))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cr != 0 {
		goto ab
	}
ac:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	cR = cQ & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cS != 2 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cT = *(*int32)(unsafe.Add(a, uint32(bp)+180))
	if ak == cT {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bp)+184))
	if ak == cU {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cV == 0 {
		goto ad
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bh
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bq
	d = bq
	goto a
U:
	b9 = N&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(O+(a7-1)))) = uint8(b9)
	N = int32(uint32(N) >> 3)
	O = O - 1
	goto T
m:
	goto Y
V:
	ba = 0
	goto m
Z:
	bb = 2
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bc == 0 {
		d = bb
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cd + bd
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cc + bd
	m.StepsLeft = b - 1
	ce = Fn4500(m, bc, 4096, 8465492, c - -64)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	d = bb
	goto a
aa:
	be = 2
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bf == 0 {
		d = be
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bg = 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cn + bg
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cm + bg
	m.StepsLeft = b - 1
	co = Fn4500(m, bf, 4096, 8604608, c+112)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	d = be
	goto a
ab:
	t = 2
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ct = Fn23008(m, l0, cs, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if ct == -1 {
		d = t
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	cv = Fn22996(m, l0, bi, bi)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv == -1 {
		goto ae
	}
	m.StepsLeft = b - 1
	cC = Fn22991(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cG = Fn3200(m, cC, cE, cF, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	if cG != 0 {
		goto af
	}
	bn = c + 144
	base.MemoryFill(m, bn, int32(0), int32(512))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cO = Fn3184(m, cN, bn, (bo+511)&-512-bo)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto ac
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj == 0 {
		d = t
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cz + bk
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cy + bk
	m.StepsLeft = b - 1
	cA = Fn4500(m, bj, 4096, 8779583, c+80)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	d = t
	goto a
af:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == 0 {
		d = t
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bm = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cK + bm
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cJ + bm
	m.StepsLeft = b - 1
	cL = Fn4500(m, bl, 4096, 8604689, c+96)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	d = t
	goto a
ad:
	m.StepsLeft = b - 1
	cW = Fn3174(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto n
	goto n
}
func Fn23213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, a3, e, U, i, a4, j, a5, a6, V, a7, W, X, Y, Z int32
	var a8, aa, k, a9, l, ba, bb, ab, bc, ac, ad, ae, af, bd, ag, be int32
	var bf, d, bg, g, n, ah, o, bh, p, bi, bj, ai, bk, aj, ak, al int32
	var am, bl, q, bm, r, bn, s, bo, bp, bq, t, an, br, bs, ao, bt int32
	var ap, bu, aq, u, bv, v, bw, w, bx, by, bz, x, ar, bA, bB, bC int32
	var as, y, at, z, bD, A, bE, bF, au, bG, av, aw, ax, ay, bH, bI int32
	var bJ, bK, bL, bM, bN, B, az, C, bO, D, bP, bQ, aA, bR, aB, aC int32
	var aD, aE, bS, bT, bU, E, h, F, aF, G, bV, H, bW, bX, aG, bY int32
	var aH, aI, aJ, aK, bZ, I, aL, J, b0, K, b1, b2, aM, b3, aN, aO int32
	var aP, aQ, b4, b5, b6, f, L, b7, b8, N, O, aR, P, b9, Q, ca int32
	var cb, aS, cc, aT, aU, aV, aW, cd, ce, cf, cg, R, aX, S, ch, T int32
	var ci, cj, aY, ck, aZ, a0, a1, cl, cm int32
	var cn, co, cp, cq int64
	_, _, _, _, _, _, _, _, _, _, _ = a5, ba, bi, bo, bx, bE, bP, bW, b1, ca, ci
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn5070(m, l0, 9030797, c+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 == 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = aa + 11
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(a9) {
		ac = e
		ad = k
		ae = aa
		goto f
	}
	l = k
g:
	m.StepsLeft = b - 1
	ba = Fn5067(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	ad = l
	ae = bc
f:
	af = ac + ae
	bd = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(af)+23)) = bd
	co = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = co
	ag = ad
h:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ag
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf&33554431 == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cp
	m.StepsLeft = b - 1
	d = Fn4821(m, c+8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto i
	}
	p = g
j:
	m.StepsLeft = b - 1
	bi = Fn5067(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = p
	ak = ai
	al = bk
k:
	if g != 0 {
		goto l
	}
m:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aj
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(bn) {
		t = r
		an = q
		goto o
	}
	s = r
p:
	m.StepsLeft = b - 1
	bo = Fn5067(m, l0, s, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s
	an = bq
o:
	br = 32
	*(*uint8)(unsafe.Add(a, uint32(t+an+15))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao&64 != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bt - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto c
	}
	if ao&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq&100663296 != 0 {
		goto r
	}
	as = aq
s:
	if as&134217728 != 0 {
		goto t
	}
u:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	m.StepsLeft = b - 1
	Fn5070(m, l0, 8838626, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	if bM&8 != 0 {
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bN == 1 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = b6
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if base.B2i32(2 <= uint32(L-63))&base.B2i32(L != 164) == 0 {
		goto x
	}
y:
	f = f + 28
	goto w
a:
	m.StepsLeft = b
	return
d:
	if e == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = U + 11
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(a4) {
		W = e
		X = i
		Y = U
		goto A
	}
	j = i
B:
	m.StepsLeft = b - 1
	a5 = Fn5067(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = V
	X = j
	Y = a7
A:
	Z = W + Y
	a8 = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(Z)+23)) = a8
	cn = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = cn
	ag = X
	goto h
z:
	j = 11
	goto B
e:
	l = 11
	goto g
i:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = ah + g
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(bh) {
		aj = o
		ak = n
		al = ah
		goto k
	}
	p = o
	goto j
l:
	am = 16
	base.MemoryCopy(m, ak+al+am, d+am, g)
	goto m
n:
	s = 1
	goto p
q:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
r:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bv + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(bw) {
		x = v
		ar = u
		goto D
	}
	w = v
E:
	m.StepsLeft = b - 1
	bx = Fn5067(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w
	ar = bz
D:
	bA = 38
	*(*uint8)(unsafe.Add(a, uint32(x+ar+15))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = x
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = bC
	goto s
C:
	w = 1
	goto E
t:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = at + 3
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bD) {
		av = y
		aw = z
		ax = at
		goto G
	}
	A = z
H:
	m.StepsLeft = b - 1
	bE = Fn5067(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = A
	ax = bG
G:
	ay = av + ax
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+18)) = uint8(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, _consts[157])))
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aw
	goto u
F:
	A = 3
	goto H
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = aX + 2
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(ch) {
		aZ = R
		a0 = aX
		a1 = S
		goto J
	}
	T = S
K:
	m.StepsLeft = b - 1
	ci = Fn5067(m, l0, T, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = aY
	a0 = ck
	a1 = T
J:
	cl = 23840
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0)+16)) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = a1
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = az + 3
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bO) {
		aB = C
		aC = B
		aD = az
		goto M
	}
	D = C
N:
	m.StepsLeft = b - 1
	bP = Fn5067(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = D
	aC = aA
	aD = bR
M:
	aE = aC + aD
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	*(*uint8)(unsafe.Add(a, uint32(aE)+18)) = uint8(bS)
	bT = int32(*(*uint16)(unsafe.Add(a, _consts[159])))
	*(*uint16)(unsafe.Add(a, uint32(aE)+16)) = uint16(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = aB
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != 0 {
		goto O
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = aL + 9
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(b0) {
		aN = I
		aO = aL
		aP = J
		goto Q
	}
	K = J
R:
	m.StepsLeft = b - 1
	b1 = Fn5067(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = aM
	aO = b3
	aP = K
Q:
	aQ = aN + aO
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+24)) = uint8(b4)
	cq = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = cq
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = aP
	goto b
L:
	D = 3
	goto N
O:
	h = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto S
	}
	H = h
T:
	m.StepsLeft = b - 1
	bW = Fn5067(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bY
	aI = H
	aJ = aG
U:
	if h != 0 {
		goto V
	}
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aI
	goto b
S:
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aF + h
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bV) {
		aH = aF
		aI = G
		aJ = F
		goto U
	}
	H = G
	goto T
V:
	aK = 16
	base.MemoryCopy(m, aH+aJ+aK, E+aK, h)
	goto W
P:
	K = 9
	goto R
X:
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aR + 3
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(b9) {
		aT = O
		aU = P
		aV = aR
		goto Z
	}
	Q = P
aa:
	m.StepsLeft = b - 1
	ca = Fn5067(m, l0, Q, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = aS
	aU = Q
	aV = cc
Z:
	aW = aT + aV
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	*(*uint8)(unsafe.Add(a, uint32(aW)+18)) = uint8(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, _consts[159])))
	*(*uint16)(unsafe.Add(a, uint32(aW)+16)) = uint16(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = aU
	m.StepsLeft = b - 1
	Fn23258(m, l0, N)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
ab:
	if L == 64 {
		goto ac
	}
	N = 0
ad:
	goto X
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b7 == l3+1 {
		goto ab
	}
	goto y
ac:
	b8 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	N = b8
	goto ad
Y:
	Q = 3
	goto aa
I:
	T = 2
	goto K
}
func Fn24348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, n, aa, j, k, ab, v, w, aR, ac, ad, ae, o, p, aS int32
	var af, ag, ah, q, r, K, ai, x, y, aj, aT, ak, al, am, z, A int32
	var an, B, s, ao, L, N, ap, e, O, aq, C, f, P, aU, D, ar int32
	var E, l, F, Q, as, at, au, d, av, g, R, aw, S, ax, aV, ay int32
	var az, aA, i, aB, aC, c, aD, aW, aX, aY, aZ, G, aE, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, aF, H, t, aG, aH, aI, T, a8, aJ, U, a9 int32
	var aK, V, W, aL, aM, aN, X, ba, aO, aP, I int32
	var J, Y, Z, u int64
	h = 0
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	aa = 1
	j = n - (l1<<(uint(aa)%32)|aa)*48
	m.G0 = j
	if l1 != 0 {
		goto i
	}
	E = h
j:
	if 0 <= l2 {
		goto k
	}
	F = E
l:
	Q = j - F<<5
	m.G0 = Q
	m.StepsLeft = b - 1
	as = Fn24370(m, j, Q, F, n+12)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto m
	}
	if l1 == 0 {
		goto f
	}
	at = l1 & 7
	au = 0
	if 8 <= uint32(l1) {
		goto n
	}
	aw = au
o:
	S = aw<<3 + l0 + 6
	ax = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aV)
	ay = ax - 1
	if ay != 0 {
		S = S + 8
		ax = ay
		goto p
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if az == 0 {
		goto q
	}
	aA = az
	i = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	aC = 1
	if uint32(aC) < uint32((aB-aC)&255) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(i+8))))
	switch aD {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7:
		goto t
	case 8:
		goto u
	default:
	}
	if aD == 64 {
		goto v
	}
t:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aZ = aY | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aZ)
a:
	aF = aA - 1
	if aF != 0 {
		aA = aF
		i = i + 32
		goto r
	}
q:
	if l1 == 0 {
		goto w
	}
	H = 0
	if l1 != 1 {
		goto x
	}
	aL = H
	aM = H
y:
	aN = l0 + aM<<3
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if X&8192 != 0 {
		goto z
	}
	aO = X
A:
	I = aL + base.B2i32(aO != 0)
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return I
c:
	I = -1
	goto b
m:
	if F != 0 {
		goto B
	}
	aP = 58
C:
	*(*int32)(unsafe.Add(a, _consts[30])) = aP
	goto c
D:
	*(*int32)(unsafe.Add(a, _consts[30])) = 52
	goto c
i:
	if l1 != 1 {
		goto E
	}
	ai = h
	x = h
	y = h
F:
	aj = l0 + ai<<3
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aT < 0 {
		z = x
		A = y
		goto d
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if ak == 0 {
		z = x
		A = y
		goto d
	}
	al = ak & 65023
	am = 0
	z = base.B2i32(al == am) | x
	A = base.B2i32(al != am) | y
d:
	an = 1
	if base.B2i32(A&an == 0)&(z&an) != 0 {
		goto D
	}
	B = l0
	s = 0
	ao = l1
	J = base.I64_extend_i32_u(l0)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L < 0 {
		D = s
		goto e
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(B+4))))
	ap = N & 1
	if ap != 0 {
		goto H
	}
	C = s
I:
	if N&2 != 0 {
		goto J
	}
	if base.B2i32(N&65023 == 0)|ap != 0 {
		D = C
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 52
	goto c
E:
	k = l0
	ab = h
	v = h
	w = h
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if aR < 0 {
		o = v
		p = w
		goto g
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if ac == 0 {
		o = v
		p = w
		goto g
	}
	ad = ac & 65023
	ae = 0
	o = base.B2i32(ad == ae) | v
	p = base.B2i32(ad != ae) | w
g:
	aS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aS < 0 {
		q = o
		r = p
		goto h
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k+12))))
	if af == 0 {
		q = o
		r = p
		goto h
	}
	ag = af & 65023
	ah = 0
	q = base.B2i32(ag == ah) | o
	r = base.B2i32(ag != ah) | p
h:
	K = ab + 2
	if l1&-2 != K {
		k = k + 16
		ab = K
		v = q
		w = r
		goto K
	}
	if l1&1 == 0 {
		z = q
		A = r
		goto d
	}
	ai = K
	x = q
	y = r
	goto F
L:
	E = D
	goto j
e:
	ar = ao - 1
	if ar != 0 {
		B = B + 8
		s = D
		ao = ar
		J = J + 8
		goto G
	}
	goto L
H:
	e = j + s*48
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+9)) = O
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = O
	C = s + aq
	goto I
J:
	f = j + C*48
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+9)) = P
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = P
	D = C + 1
	goto e
k:
	l = j + E*48
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l))) = u
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(l2) * 1000000
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = u
	F = E + 1
	goto l
n:
	d = l0
	av = au
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d+62))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+54))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+46))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+38))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+30))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+22))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(g)
	R = av + 8
	if l1&-8 != R {
		d = d - -64
		av = R
		goto M
	}
	if at == 0 {
		goto f
	}
	aw = R
	goto o
v:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	a7 = a6 | 8192
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a7)
	goto a
s:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if aB == 1 {
		goto N
	}
	a3 = G | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if a4&1 == 0 {
		goto a
	}
	a5 = G | 8194
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a5)
	goto a
u:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aX = aW | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aX)
	goto a
N:
	aE = 1
	a0 = G | aE
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if a1&aE == 0 {
		goto a
	}
	a2 = G | 8193
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a2)
	goto a
w:
	I = 0
	goto b
x:
	t = l0 + 14
	aG = H
	aH = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = t - 8
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if T&8192 != 0 {
		goto P
	}
	aJ = T
Q:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if U&8192 != 0 {
		goto R
	}
	aK = U
S:
	V = aG + base.B2i32(aJ != 0) + base.B2i32(aK != 0)
	W = aH + 2
	if l1&-2 != W {
		t = t + 16
		aG = V
		aH = W
		goto O
	}
	if l1&1 == 0 {
		I = V
		goto b
	}
	aL = V
	aM = W
	goto y
P:
	a8 = T & 65533
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(a8)
	aJ = 1
	goto Q
R:
	a9 = U & 65533
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(a9)
	aK = 1
	goto S
z:
	ba = X & 65533
	*(*uint16)(unsafe.Add(a, uint32(aN)+6)) = uint16(ba)
	aO = 1
	goto A
B:
	aP = as
	goto C
}
